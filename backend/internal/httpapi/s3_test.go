package httpapi_test

import (
	"bytes"
	"cmp"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/checksum"
)

type s3Client struct {
	*client
	keyID, accessKey, secret string
}

func (tn tenant) s3(scopes, projectID, bucketID any) s3Client {
	tn.in.t.Helper()
	r := tn.want(201, "POST", "/orgs/"+tn.org+"/s3-keys", object{"name": "s3", "scopes": scopes, "project_id": projectID, "bucket_id": bucketID, "expires_at": nil})
	return s3Client{client: tn.in.visitor(), keyID: r.str("s3_key.id"), accessKey: r.str("s3_key.access_key_id"), secret: r.str("secret_access_key")}
}

func (c s3Client) sdk(change ...func(*s3.Options)) *s3.Client {
	return s3.New(s3.Options{
		Region: "us-east-1", BaseEndpoint: aws.String(s3Origin), HTTPClient: c.http, UsePathStyle: true, RetryMaxAttempts: 1,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenSupported, ResponseChecksumValidation: aws.ResponseChecksumValidationWhenSupported,
		Credentials: credentials.NewStaticCredentialsProvider(c.accessKey, c.secret, ""),
	}, change...)
}

type signing struct {
	at      time.Time
	expires time.Duration
}

var presigned = signing{expires: time.Minute}

func (c s3Client) prepare(s signing, method, path, body string, headers ...string) *http.Request {
	c.in.t.Helper()
	req := c.request(method, s3Origin+path, strings.NewReader(body), headers...)
	sum := sha256.Sum256([]byte(body))
	hash := hex.EncodeToString(sum[:])
	signer := v4.NewSigner(func(o *v4.SignerOptions) { o.DisableURIPathEscaping = true })
	identity := aws.Credentials{AccessKeyID: c.accessKey, SecretAccessKey: c.secret}
	if s.at.IsZero() {
		s.at = time.Now()
	}
	var err error
	if s.expires == 0 {
		req.Header.Set("X-Amz-Content-Sha256", hash)
		err = signer.SignHTTP(c.in.t.Context(), identity, req, hash, "s3", "us-east-1", s.at)
	} else {
		q := req.URL.Query()
		q.Set("X-Amz-Expires", fmt.Sprint(int(s.expires.Seconds())))
		req.URL.RawQuery = strings.ReplaceAll(q.Encode(), "+", "%20")
		var signed string
		if signed, _, err = signer.PresignHTTP(c.in.t.Context(), identity, req, "UNSIGNED-PAYLOAD", "s3", "us-east-1", s.at); err == nil {
			req.URL, err = url.Parse(signed)
		}
	}
	if err != nil {
		c.in.t.Fatal(err)
	}
	return req
}

func (c s3Client) sign(s signing, method, path, body string, headers ...string) response {
	c.in.t.Helper()
	return c.deliver(c.prepare(s, method, path, body, headers...))
}

func (c *client) deliver(req *http.Request) response {
	c.in.t.Helper()
	res, err := c.http.Do(req)
	if err != nil {
		c.in.t.Fatal(err)
	}
	defer res.Body.Close()
	received, err := io.ReadAll(res.Body)
	if err != nil {
		c.in.t.Fatal(err)
	}
	return response{t: c.in.t, Response: res, body: received}
}

func (r response) s3Code() string {
	var body struct {
		XMLName xml.Name `xml:"Error"`
		Code    string
		Message string
	}
	_ = xml.Unmarshal(r.body, &body)
	return body.Code
}

func (c s3Client) refusedS3(status int, code string, s signing, method, path, body string, headers ...string) response {
	c.in.t.Helper()
	r := c.sign(s, method, path, body, headers...)
	got := r.s3Code()
	if method == http.MethodHead {
		got = code
	}
	if r.StatusCode != status || got != code {
		c.in.t.Errorf("%s %s = %d %s, want %d %s: %s", method, path, r.StatusCode, got, status, code, r.body)
	}
	return r
}

func (c s3Client) multipart(key string) (partURL string) {
	c.in.t.Helper()
	var created struct{ UploadId string }
	if err := xml.Unmarshal(c.okS3("POST", "/files/"+key+"?uploads", "").body, &created); err != nil || created.UploadId == "" {
		c.in.t.Fatal("no upload was started", err)
	}
	return "/files/" + key + "?partNumber=1&uploadId=" + created.UploadId
}

func (c s3Client) okS3(method, path, body string) response {
	c.in.t.Helper()
	r := c.sign(signing{}, method, path, body)
	if r.StatusCode >= 300 {
		c.in.t.Fatalf("%s %s = %d: %s", method, path, r.StatusCode, r.body)
	}
	return r
}

func wantS3(t *testing.T, err error, status int, code string) {
	t.Helper()
	var api smithy.APIError
	var http *awshttp.ResponseError
	if !errors.As(err, &api) || !errors.As(err, &http) || api.ErrorCode() != code || http.HTTPStatusCode() != status {
		t.Errorf("error = %v, want %d %s", err, status, code)
	}
}

func must[T any](t *testing.T) func(T, error) T {
	return func(out T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
}

func TestS3Objects(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.tenant("alice")
	for _, pathStyle := range []bool{true, false} {
		ctx := t.Context()
		client := alice.s3(authz.S3Scopes, nil, nil).sdk(func(o *s3.Options) { o.UsePathStyle = pathStyle })
		bucket := aws.String("files")
		buckets := must[*s3.ListBucketsOutput](t)(client.ListBuckets(ctx, &s3.ListBucketsInput{}))
		if len(buckets.Buckets) != 1 || *buckets.Buckets[0].Name != "files" {
			t.Fatalf("buckets = %+v", buckets.Buckets)
		}
		must[*s3.HeadBucketOutput](t)(client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: bucket}))
		key, content := "reports/ä b+c&d=%2F (1).txt", "hello from an S3 client"
		stored := must[*s3.PutObjectOutput](t)(client.PutObject(ctx, &s3.PutObjectInput{
			Bucket: bucket, Key: &key, Body: strings.NewReader(content), ContentType: aws.String("text/plain; charset=utf-8"),
			CacheControl: aws.String("max-age=60"), Metadata: map[string]string{"Origin": "test"},
		}))
		if *stored.ETag != md5Tag(content) {
			t.Errorf("etag = %s", *stored.ETag)
		}
		get := &s3.GetObjectInput{Bucket: bucket, Key: &key, ChecksumMode: types.ChecksumModeEnabled}
		got := must[*s3.GetObjectOutput](t)(client.GetObject(ctx, get))
		body := must[[]byte](t)(io.ReadAll(got.Body))
		if string(body) != content || *got.ETag != *stored.ETag || *got.ContentType != "text/plain; charset=utf-8" || *got.CacheControl != "max-age=60" ||
			got.Metadata["origin"] != "test" || aws.ToString(got.ChecksumCRC32) != sumOf(checksum.CRC32, content) || *got.ContentLength != int64(len(content)) {
			t.Errorf("object = %q %+v", body, got)
		}
		viaREST := alice.want(200, "GET", alice.at("/objects/metadata?key="+url.QueryEscape(key)), nil)
		if viaREST.str("etag") != *stored.ETag || viaREST.str("cache_control") != "max-age=60" || viaREST.str("metadata.origin") != "test" {
			t.Errorf("the REST API sees %s", viaREST.body)
		}
		head := must[*s3.HeadObjectOutput](t)(client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: bucket, Key: &key}))
		if *head.ContentLength != int64(len(content)) || *head.ETag != *stored.ETag {
			t.Errorf("head = %+v", head)
		}

		for spec, want := range map[string]string{"bytes=0-4": "hello", "bytes=-6": "client", "bytes=6-": "from an S3 client"} {
			part := must[*s3.GetObjectOutput](t)(client.GetObject(ctx, &s3.GetObjectInput{Bucket: bucket, Key: &key, Range: &spec}))
			if body := must[[]byte](t)(io.ReadAll(part.Body)); string(body) != want {
				t.Errorf("range %s = %q", spec, body)
			}
		}
		_, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: bucket, Key: &key, Range: aws.String("bytes=900-901")})
		wantS3(t, err, 416, "InvalidRange")
		_, err = client.GetObject(ctx, &s3.GetObjectInput{Bucket: bucket, Key: &key, IfMatch: aws.String(`"other"`)})
		wantS3(t, err, 412, "PreconditionFailed")
		_, err = client.GetObject(ctx, &s3.GetObjectInput{Bucket: bucket, Key: &key, IfNoneMatch: stored.ETag})
		if status := new(awshttp.ResponseError); !errors.As(err, &status) || status.HTTPStatusCode() != 304 {
			t.Errorf("unchanged object = %v", err)
		}
		_, err = client.GetObject(ctx, &s3.GetObjectInput{Bucket: bucket, Key: aws.String("missing")})
		wantS3(t, err, 404, "NoSuchKey")

		put := func(change func(*s3.PutObjectInput)) error {
			input := &s3.PutObjectInput{Bucket: bucket, Key: &key, Body: strings.NewReader("second")}
			change(input)
			_, err := client.PutObject(ctx, input)
			return err
		}
		wantS3(t, put(func(p *s3.PutObjectInput) { p.IfNoneMatch = aws.String("*") }), 412, "PreconditionFailed")
		wantS3(t, put(func(p *s3.PutObjectInput) { p.IfMatch = aws.String(`"other"`) }), 412, "PreconditionFailed")
		wantS3(t, put(func(p *s3.PutObjectInput) { p.Key, p.IfMatch = aws.String("missing"), stored.ETag }), 404, "NoSuchKey")
		if err := put(func(p *s3.PutObjectInput) { p.IfMatch = stored.ETag }); err != nil {
			t.Error(err)
		}

		source := aws.String("files/" + url.PathEscape(key))
		copied := must[*s3.CopyObjectOutput](t)(client.CopyObject(ctx, &s3.CopyObjectInput{Bucket: bucket, Key: aws.String("copy.txt"), CopySource: source}))
		if *copied.CopyObjectResult.ETag != md5Tag("second") {
			t.Errorf("copy = %+v", copied.CopyObjectResult)
		}
		_, err = client.CopyObject(ctx, &s3.CopyObjectInput{Bucket: bucket, Key: &key, CopySource: source})
		wantS3(t, err, 400, "InvalidRequest")
		must[*s3.CopyObjectOutput](t)(client.CopyObject(ctx, &s3.CopyObjectInput{
			Bucket: bucket, Key: &key, CopySource: source, MetadataDirective: types.MetadataDirectiveReplace,
			ContentType: aws.String("text/csv"), Metadata: map[string]string{"round": "two"},
		}))
		head = must[*s3.HeadObjectOutput](t)(client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: bucket, Key: &key}))
		if *head.ContentType != "text/csv" || head.Metadata["round"] != "two" || *head.ETag != md5Tag("second") {
			t.Errorf("after a metadata change = %+v", head)
		}
		_, err = client.CopyObject(ctx, &s3.CopyObjectInput{Bucket: bucket, Key: aws.String("x"), CopySource: aws.String("files/none")})
		wantS3(t, err, 404, "NoSuchKey")

		for range 2 {
			must[*s3.DeleteObjectOutput](t)(client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: bucket, Key: &key}))
		}
		gone := must[*s3.DeleteObjectsOutput](t)(client.DeleteObjects(ctx, &s3.DeleteObjectsInput{Bucket: bucket, Delete: &types.Delete{
			Objects: []types.ObjectIdentifier{{Key: aws.String("copy.txt")}, {Key: aws.String("never-there")}, {Key: aws.String("v"), VersionId: aws.String("1")}},
		}}))
		if len(gone.Deleted) != 2 || len(gone.Errors) != 1 || *gone.Errors[0].Code != "NotImplemented" {
			t.Errorf("deleted = %+v, errors = %+v", gone.Deleted, gone.Errors)
		}
	}
	if n := in.count(`SELECT count(*) FROM objects`); n != 0 {
		t.Errorf("%d objects are left", n)
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE actor_type = 's3_key' AND action IN ('object.upload', 'object.update', 'object.delete')`); n != 12 {
		t.Errorf("%d audit events name the S3 key", n)
	}
	for _, secret := range []string{"hello from", "AWS4-HMAC-SHA256"} {
		if strings.Contains(in.logs.String(), secret) {
			t.Errorf("the log contains %q", secret)
		}
	}
	if !strings.Contains(in.logs.String(), `"route":"S3 GetObject"`) || strings.Contains(in.logs.String(), "copy.txt") {
		t.Error("requests are not logged by operation name")
	}
}

func TestS3Listing(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.tenant("alice")
	keys := []string{"a.txt", "dir one/1", "dir one/2", "dir one/sub/3", "dir+two/4", "z&.txt"}
	for _, key := range keys {
		alice.put(key, key)
	}
	client, ctx := alice.s3(authz.Set{authz.ObjectRead}, nil, nil).sdk(), t.Context()
	bucket := aws.String("files")

	for size := int32(1); size <= 7; size++ {
		var flat, top []string
		pages := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{Bucket: bucket, MaxKeys: &size, EncodingType: types.EncodingTypeUrl})
		for pages.HasMorePages() {
			page := must[*s3.ListObjectsV2Output](t)(pages.NextPage(ctx))
			if len(page.Contents) > int(size) || int(*page.KeyCount) != len(page.Contents) {
				t.Errorf("page of %d has %d keys, count %d", size, len(page.Contents), *page.KeyCount)
			}
			for _, o := range page.Contents {
				flat = append(flat, must[string](t)(url.QueryUnescape(*o.Key)))
			}
		}
		if !slices.Equal(flat, keys) {
			t.Errorf("pages of %d list %q", size, flat)
		}
		var marker *string
		for {
			page := must[*s3.ListObjectsOutput](t)(client.ListObjects(ctx, &s3.ListObjectsInput{Bucket: bucket, MaxKeys: &size, Delimiter: aws.String("/"), Marker: marker}))
			for _, o := range page.Contents {
				top = append(top, *o.Key)
			}
			for _, p := range page.CommonPrefixes {
				top = append(top, *p.Prefix)
			}
			if !*page.IsTruncated {
				break
			}
			marker = page.NextMarker
		}
		slices.Sort(top)
		if !slices.Equal(top, []string{"a.txt", "dir one/", "dir+two/", "z&.txt"}) {
			t.Errorf("pages of %d list folders %q", size, top)
		}
	}
	nested := must[*s3.ListObjectsV2Output](t)(client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket: bucket, Prefix: aws.String("dir one/"), Delimiter: aws.String("/"), StartAfter: aws.String("dir one/1"), FetchOwner: aws.Bool(true),
	}))
	if len(nested.Contents) != 1 || *nested.Contents[0].Key != "dir one/2" || *nested.Contents[0].ETag != md5Tag("dir one/2") || *nested.Contents[0].Owner.ID != alice.org ||
		len(nested.CommonPrefixes) != 1 || *nested.CommonPrefixes[0].Prefix != "dir one/sub/" {
		t.Errorf("nested = %+v", nested)
	}
	none := must[*s3.ListObjectsV2Output](t)(client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: bucket, MaxKeys: aws.Int32(0)}))
	if *none.IsTruncated || len(none.Contents) != 0 {
		t.Errorf("max-keys=0 = %+v", none)
	}
	raw := alice.s3(authz.Set{authz.ObjectRead}, nil, nil)
	raw.refusedS3(400, "InvalidArgument", signing{}, "GET", "/files?list-type=2&max-keys=-1", "")
	raw.refusedS3(400, "InvalidArgument", signing{}, "GET", "/files?list-type=3", "")
	raw.refusedS3(400, "InvalidArgument", signing{}, "GET", "/files?list-type=2&continuation-token=bogus", "")
	raw.refusedS3(400, "InvalidArgument", signing{}, "GET", "/files?encoding-type=base64", "")
	raw.refusedS3(400, "InvalidArgument", signing{}, "GET", "/files?prefix=a&prefix=b", "")
	raw.refusedS3(400, "InvalidArgument", signing{}, "GET", "/files?prefix=%FF", "")
}

func TestS3Multipart(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.tenant("alice")
	key := alice.s3(authz.S3Scopes, nil, nil)
	client, ctx := key.sdk(), t.Context()
	bucket, name := aws.String("files"), aws.String("big ä.bin")
	first, second := bytes.Repeat([]byte("abcdefgh"), 5<<17), []byte("the end")
	whole := slices.Concat(first, second)

	for _, tc := range []struct {
		algorithm types.ChecksumAlgorithm
		kind      types.ChecksumType
	}{{"", ""}, {types.ChecksumAlgorithmCrc32, types.ChecksumTypeComposite}, {types.ChecksumAlgorithmCrc32c, types.ChecksumTypeFullObject},
		{types.ChecksumAlgorithmCrc64nvme, types.ChecksumTypeFullObject}, {types.ChecksumAlgorithmSha1, ""}, {types.ChecksumAlgorithmSha256, types.ChecksumTypeComposite}} {
		created := must[*s3.CreateMultipartUploadOutput](t)(client.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{
			Bucket: bucket, Key: name, ContentType: aws.String("application/x-test"), Metadata: map[string]string{"k": "v"},
			ChecksumAlgorithm: tc.algorithm, ChecksumType: tc.kind,
		}, func(o *s3.Options) { o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired }))
		var parts []types.CompletedPart
		sums := md5.New()
		for i, content := range [][]byte{first, second} {
			out := must[*s3.UploadPartOutput](t)(client.UploadPart(ctx, &s3.UploadPartInput{
				Bucket: bucket, Key: name, UploadId: created.UploadId, PartNumber: aws.Int32(int32(i + 1)), Body: bytes.NewReader(content), ChecksumAlgorithm: tc.algorithm,
			}, func(o *s3.Options) { o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired }))
			sum := md5.Sum(content)
			sums.Write(sum[:])
			parts = append(parts, types.CompletedPart{
				PartNumber: aws.Int32(int32(i + 1)), ETag: out.ETag, ChecksumCRC32: out.ChecksumCRC32, ChecksumCRC32C: out.ChecksumCRC32C,
				ChecksumCRC64NVME: out.ChecksumCRC64NVME, ChecksumSHA1: out.ChecksumSHA1, ChecksumSHA256: out.ChecksumSHA256,
			})
		}
		listed := must[*s3.ListPartsOutput](t)(client.ListParts(ctx, &s3.ListPartsInput{Bucket: bucket, Key: name, UploadId: created.UploadId, MaxParts: aws.Int32(1)}))
		if len(listed.Parts) != 1 || !*listed.IsTruncated || *listed.NextPartNumberMarker != "1" || *listed.Parts[0].ETag != *parts[0].ETag {
			t.Errorf("%s: parts = %+v", tc.algorithm, listed)
		}
		uploads := must[*s3.ListMultipartUploadsOutput](t)(client.ListMultipartUploads(ctx, &s3.ListMultipartUploadsInput{Bucket: bucket, Prefix: aws.String("big")}))
		if len(uploads.Uploads) != 1 || *uploads.Uploads[0].UploadId != *created.UploadId || *uploads.Uploads[0].Key != *name {
			t.Errorf("%s: uploads = %+v", tc.algorithm, uploads.Uploads)
		}
		complete := func(parts []types.CompletedPart, change ...func(*s3.CompleteMultipartUploadInput)) (*s3.CompleteMultipartUploadOutput, error) {
			input := &s3.CompleteMultipartUploadInput{Bucket: bucket, Key: name, UploadId: created.UploadId, MultipartUpload: &types.CompletedMultipartUpload{Parts: parts}}
			for _, apply := range change {
				apply(input)
			}
			return client.CompleteMultipartUpload(ctx, input)
		}
		_, err := complete(nil)
		wantS3(t, err, 400, "MalformedXML")
		_, err = complete([]types.CompletedPart{parts[1], parts[0]})
		wantS3(t, err, 400, "InvalidPartOrder")
		wrong := slices.Clone(parts)
		wrong[0].ETag = parts[1].ETag
		_, err = complete(wrong)
		wantS3(t, err, 400, "InvalidPart")
		_, err = complete(parts, func(i *s3.CompleteMultipartUploadInput) { i.MpuObjectSize = aws.Int64(5) })
		wantS3(t, err, 400, "InvalidRequest")
		if tc.algorithm == types.ChecksumAlgorithmCrc32c {
			_, err = complete(parts, func(i *s3.CompleteMultipartUploadInput) { i.ChecksumCRC32C = aws.String("AAAAAA==") })
			wantS3(t, err, 400, "BadDigest")
			wrong = slices.Clone(parts)
			wrong[1].ChecksumCRC32C = aws.String("AAAAAA==")
			_, err = complete(wrong)
			wantS3(t, err, 400, "InvalidPart")
		}
		_, err = complete(parts, func(i *s3.CompleteMultipartUploadInput) { i.Key = aws.String("another key") })
		wantS3(t, err, 404, "NoSuchUpload")
		want := fmt.Sprintf(`"%x-2"`, sums.Sum(nil))
		for range 2 {
			done := must[*s3.CompleteMultipartUploadOutput](t)(complete(parts, func(i *s3.CompleteMultipartUploadInput) {
				i.MpuObjectSize = aws.Int64(int64(len(whole)))
				switch tc.algorithm {
				case types.ChecksumAlgorithmCrc32c:
					i.ChecksumType, i.ChecksumCRC32C = tc.kind, aws.String(sumOf(checksum.CRC32C, string(whole)))
				case types.ChecksumAlgorithmCrc64nvme:
					i.ChecksumType, i.ChecksumCRC64NVME = tc.kind, aws.String(sumOf(checksum.CRC64NVME, string(whole)))
				}
			}))
			if *done.ETag != want {
				t.Errorf("%s: etag = %s, want %s", tc.algorithm, *done.ETag, want)
			}
		}
		got := must[*s3.GetObjectOutput](t)(client.GetObject(ctx, &s3.GetObjectInput{Bucket: bucket, Key: name, ChecksumMode: types.ChecksumModeEnabled}))
		if body := must[[]byte](t)(io.ReadAll(got.Body)); !bytes.Equal(body, whole) || *got.ContentType != "application/x-test" || got.Metadata["k"] != "v" {
			t.Errorf("%s: read %d bytes, %+v", tc.algorithm, len(body), got)
		}
		if want := cmp.Or(tc.kind, types.ChecksumTypeComposite); tc.algorithm != "" && got.ChecksumType != want {
			t.Errorf("%s: checksum type = %s, want %s", tc.algorithm, got.ChecksumType, want)
		}
	}

	created := must[*s3.CreateMultipartUploadOutput](t)(client.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{Bucket: bucket, Key: aws.String("copied.bin")}))
	source := aws.String("files/" + url.PathEscape(*name))
	var parts []types.CompletedPart
	for i, span := range []string{fmt.Sprintf("bytes=0-%d", len(first)-1), fmt.Sprintf("bytes=%d-%d", len(first), len(whole)-1)} {
		out := must[*s3.UploadPartCopyOutput](t)(client.UploadPartCopy(ctx, &s3.UploadPartCopyInput{
			Bucket: bucket, Key: aws.String("copied.bin"), UploadId: created.UploadId, PartNumber: aws.Int32(int32(i + 1)), CopySource: source, CopySourceRange: &span,
		}))
		parts = append(parts, types.CompletedPart{PartNumber: aws.Int32(int32(i + 1)), ETag: out.CopyPartResult.ETag})
	}
	_, err := client.UploadPartCopy(ctx, &s3.UploadPartCopyInput{
		Bucket: bucket, Key: aws.String("copied.bin"), UploadId: created.UploadId, PartNumber: aws.Int32(3), CopySource: source, CopySourceRange: aws.String("bytes=0-99999999"),
	})
	wantS3(t, err, 416, "InvalidRange")
	must[*s3.CompleteMultipartUploadOutput](t)(client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket: bucket, Key: aws.String("copied.bin"), UploadId: created.UploadId, MultipartUpload: &types.CompletedMultipartUpload{Parts: parts},
	}))
	if body := key.okS3("GET", "/files/copied.bin", "").body; !bytes.Equal(body, whole) {
		t.Errorf("copied %d bytes", len(body))
	}

	small := must[*s3.CreateMultipartUploadOutput](t)(client.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{Bucket: bucket, Key: aws.String("small")}))
	at := "/files/small?uploadId=" + *small.UploadId
	one, two := key.okS3("PUT", at+"&partNumber=1", "a").Header.Get("ETag"), key.okS3("PUT", at+"&partNumber=2", "b").Header.Get("ETag")
	key.refusedS3(400, "EntityTooSmall", signing{}, "POST", at, "<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>"+one+
		"</ETag></Part><Part><PartNumber>2</PartNumber><ETag>"+two+"</ETag></Part></CompleteMultipartUpload>")
	key.refusedS3(400, "InvalidArgument", signing{}, "PUT", at+"&partNumber=10001", "a")
	key.okS3("DELETE", at, "")
	key.refusedS3(404, "NoSuchUpload", signing{}, "GET", at, "")
	if n := in.count(`SELECT count(*) FROM multipart_uploads`); n != 0 {
		t.Errorf("%d uploads are left", n)
	}
}

func TestS3RefusesWhatItCannotDo(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.tenant("alice")
	alice.put("doc.txt", "original")
	key := alice.s3(authz.S3Scopes, nil, nil)
	for _, tc := range []struct {
		status             int
		code, method, path string
		headers            []string
	}{
		{501, "NotImplemented", "PUT", "/files/doc.txt?tagging", nil},
		{501, "NotImplemented", "PUT", "/files/doc.txt?acl", nil},
		{501, "NotImplemented", "PUT", "/files/doc.txt?retention", nil},
		{501, "NotImplemented", "PUT", "/files/doc.txt?versionId=1", nil},
		{501, "NotImplemented", "DELETE", "/files/doc.txt?versionId=1", nil},
		{501, "NotImplemented", "DELETE", "/files/doc.txt?tagging", nil},
		{501, "NotImplemented", "DELETE", "/files/doc.txt", []string{`If-Match: "x"`}},
		{501, "NotImplemented", "DELETE", "/files", nil},
		{501, "NotImplemented", "PUT", "/files", []string{"X-Amz-Bucket-Object-Lock-Enabled: true"}},
		{409, "BucketAlreadyOwnedByYou", "PUT", "/files", []string{"X-Amz-Bucket-Object-Lock-Enabled: false"}},
		{404, "NoSuchKey", "GET", "/files/missing?tagging", nil},
		{501, "NotImplemented", "GET", "/files?policy", nil},
		{501, "NotImplemented", "PUT", "/files?versioning", nil},
		{501, "NotImplemented", "GET", "/files/doc.txt?partNumber=1", nil},
		{501, "NotImplemented", "GET", "/files/doc.txt?response-content-type=text/html", nil},
		{501, "NotImplemented", "PUT", "/files/doc.txt", []string{"X-Amz-Server-Side-Encryption: AES256"}},
		{501, "NotImplemented", "PUT", "/files/doc.txt", []string{"X-Amz-Tagging: a=b"}},
		{501, "NotImplemented", "PUT", "/files/doc.txt", []string{"X-Amz-Object-Lock-Mode: COMPLIANCE"}},
		{501, "NotImplemented", "PUT", "/files/doc.txt", []string{"X-Amz-Copy-Source: /files/doc.txt?versionId=1"}},
		{501, "NotImplemented", "PUT", "/files/doc.txt", []string{"Content-Encoding: gzip"}},
		{501, "NotImplemented", "PUT", "/files/doc.txt", []string{"Content-Disposition: inline"}},
		{501, "NotImplemented", "PUT", "/files/doc.txt", []string{`If-None-Match: "x"`}},
		{400, "AccessControlListNotSupported", "PUT", "/files/doc.txt", []string{"X-Amz-Acl: public-read"}},
		{400, "InvalidStorageClass", "PUT", "/files/doc.txt", []string{"X-Amz-Storage-Class: GLACIER"}},
		{409, "BucketAlreadyOwnedByYou", "PUT", "/files", nil},
		{404, "NoSuchBucket", "PUT", "/new-bucket", nil},
		{412, "PreconditionFailed", "PUT", "/files/copy.txt", []string{"X-Amz-Copy-Source: /files/doc.txt", `X-Amz-Copy-Source-If-Match: "other"`}},
		{501, "NotImplemented", "PUT", "/files/copy.txt", []string{"X-Amz-Copy-Source: /files/doc.txt", `X-Amz-Copy-Source-If-None-Match: "other"`}},
		{400, "InvalidDigest", "PUT", "/files/doc.txt", []string{"Content-MD5: zzz"}},
		{400, "BadDigest", "PUT", "/files/doc.txt", []string{"Content-MD5: " + base64.StdEncoding.EncodeToString(make([]byte, 16))}},
		{400, "BadDigest", "PUT", "/files/doc.txt", []string{"X-Amz-Checksum-Crc32: AAAAAA=="}},
		{400, "InvalidRequest", "PUT", "/files/doc.txt", []string{"X-Amz-Checksum-Crc32: nonsense"}},
		{400, "InvalidRequest", "PUT", "/files/doc.txt", []string{"X-Amz-Checksum-Crc32: AAAAAA==", "X-Amz-Checksum-Sha1: 2jmj7l5rSw0yVb/vlWAYkK/YBwk="}},
		{400, "InvalidRequest", "PUT", "/files/doc.txt", []string{"X-Amz-Sdk-Checksum-Algorithm: XXHASH64"}},
		{400, "InvalidRequest", "POST", "/files/doc.txt?uploads", []string{"X-Amz-Checksum-Algorithm: SHA256", "X-Amz-Checksum-Type: FULL_OBJECT"}},
		{400, "InvalidArgument", "PUT", "/files/a/../doc.txt", nil},
		{400, "InvalidArgument", "PUT", "/files/doc.txt", []string{"X-Amz-Meta-Bad.name: x"}},
		{400, "InvalidArgument", "PUT", "/files/doc.txt", []string{"Content-Type: nonsense"}},
	} {
		body := "replaced"
		if tc.method != "PUT" {
			body = ""
		}
		key.refusedS3(tc.status, tc.code, signing{}, tc.method, tc.path, body, tc.headers...)
	}
	if got := string(key.okS3("GET", "/files/doc.txt", "").body); got != "original" {
		t.Errorf("a refused request changed the object to %q", got)
	}
	if n := in.count(`SELECT count(*) FROM objects`); n != 1 {
		t.Errorf("%d objects exist", n)
	}
	for _, body := range []string{"", "not xml", "<Delete></Delete>", "<Delete>" + strings.Repeat("<Object><Key>a</Key></Object>", 1001) + "</Delete>"} {
		key.refusedS3(400, "MalformedXML", signing{}, "POST", "/files?delete", body)
	}
	missing := key.sign(signing{}, "GET", "/files/%3Cscript%3E", "")
	if !strings.Contains(string(missing.body), "&lt;script&gt;") || missing.Header.Get("Content-Type") != "application/xml" || missing.Header.Get("X-Amz-Request-Id") == "" {
		t.Errorf("error = %s %v", missing.body, missing.Header)
	}
}

func TestS3UploadsRespectQuotaAndPolicy(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_MAX_UPLOAD_BYTES=1048576")
	admin := in.firstAccount()
	alice := in.tenant("alice")
	alice.want(200, "PATCH", alice.at(""), object{"quota_bytes": 100})
	key := alice.s3(authz.S3Scopes, nil, nil)
	key.okS3("PUT", "/files/ok", strings.Repeat("x", 60))
	key.refusedS3(403, "QuotaExceeded", signing{}, "PUT", "/files/more", strings.Repeat("x", 60))
	key.refusedS3(403, "QuotaExceeded", signing{}, "PUT", "/files/copy", "", "X-Amz-Copy-Source: /files/ok")
	alice.want(200, "PATCH", alice.at(""), object{"quota_bytes": nil})
	key.refusedS3(400, "EntityTooLarge", signing{}, "PUT", "/files/huge", strings.Repeat("x", 1<<20+1))
	admin.want(200, "PATCH", "/admin/moderation/policy", object{
		"expected_updated_at": admin.want(200, "GET", "/admin/moderation/policy", nil).str("updated_at"), "blocked_content_types": []string{"text/html"},
	})
	key.refusedS3(400, "InvalidArgument", signing{}, "PUT", "/files/page", "<html></html>", "Content-Type: application/x-page")
	key.refusedS3(400, "InvalidArgument", signing{}, "PUT", "/files/page", "x", "Content-Type: text/html")
	if n := in.count(`SELECT count(*) FROM objects`); n != 1 {
		t.Errorf("%d objects exist", n)
	}
	limited := start(t, "PARCEL_RATE_LIMIT_PER_SECOND=5")
	limited.firstAccount()
	bob := limited.tenant("bob").s3(authz.S3Scopes, nil, nil)
	last := response{Response: &http.Response{}}
	for i := 0; i < 100 && last.StatusCode != 503; i++ {
		last = bob.sign(signing{}, "GET", "/files/none", "")
	}
	if last.StatusCode != 503 || last.s3Code() != "SlowDown" {
		t.Errorf("after too many requests = %d %s", last.StatusCode, last.body)
	}
}

func TestConditionalCompleteAssemblesNothingItRefuses(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.tenant("alice")
	alice.put("big", "in the way")
	key := alice.s3(authz.S3Scopes, nil, nil)
	at := strings.Replace(key.multipart("big"), "partNumber=1&", "", 1)
	parts, tags := map[int]string{1: strings.Repeat("1", 100), 2: strings.Repeat("2", 100), 3: strings.Repeat("3", 100)}, map[int]string{}
	upload := func(number int) {
		t.Helper()
		tags[number] = key.okS3("PUT", fmt.Sprintf("%s&partNumber=%d", at, number), parts[number]).Header.Get("ETag")
	}
	list := func(number int) string {
		return fmt.Sprintf("<CompleteMultipartUpload><Part><PartNumber>%d</PartNumber><ETag>%s</ETag></Part></CompleteMultipartUpload>", number, tags[number])
	}
	upload(1)
	upload(2)
	key.refusedS3(412, "PreconditionFailed", signing{}, "POST", at, list(1), "If-None-Match: *")
	key.refusedS3(412, "PreconditionFailed", signing{}, "POST", at, list(1), `If-Match: "another"`)
	upload(3)

	in.exec(`ALTER TABLE objects ADD CONSTRAINT outage CHECK (size <> 100) NOT VALID`)
	key.refusedS3(500, "InternalError", signing{}, "POST", at, list(1))
	in.exec(`ALTER TABLE objects DROP CONSTRAINT outage`)
	key.refusedS3(409, "OperationAborted", signing{}, "POST", at, list(2))
	key.okS3("POST", at, list(1))
	if got := key.okS3("GET", "/files/big", ""); string(got.body) != parts[1] {
		t.Errorf("the object has the bytes %.3q", got.body)
	}
}
