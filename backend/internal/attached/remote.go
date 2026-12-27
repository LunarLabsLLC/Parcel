package attached

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/middleware"
	smithyhttp "github.com/aws/smithy-go/transport/http"

	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/egress"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/sealing"
)

const (
	Marker = "Parcel-Attached"

	answerBytes = 64 << 10
	bytesPerKey = 4 << 10
	bytesPerTag = 64

	maxObjectBytes = 5 << 40
)

type reason string

const (
	unavailable     reason = "endpoint_unavailable"
	unreachable     reason = "unreachable"
	privateAddress  reason = "private_address"
	endpointRefused reason = "endpoint_refused"
	accessDenied    reason = "access_denied"
	readRefused     reason = "read_refused"
	bucketNotFound  reason = "bucket_not_found"
	wrongRegion     reason = "wrong_region"
	unexpected      reason = "unexpected_answer"
	tooManyObjects  reason = "too_many_objects"
	tooSlow         reason = "too_slow"
	sealedElsewhere reason = "credentials_unreadable"
)

var explanations = map[reason]string{
	unavailable:    "Parcel cannot use this endpoint. It has to be an S3-compatible service that the operator of this instance allows, and it has to answer with a valid certificate.",
	accessDenied:   "The endpoint refused these credentials. They need permission to list the bucket and to read its files.",
	readRefused:    "These credentials can list the bucket, but the endpoint refused to let them read a file.",
	bucketNotFound: "The endpoint has no bucket with this name.",
	wrongRegion:    "The bucket is in another region.",
}

var fieldOf = map[reason]string{
	unavailable: "endpoint", accessDenied: "access_key_id", readRefused: "access_key_id", bucketNotFound: "bucket", wrongRegion: "region",
}

func (r reason) public() reason {
	if slices.Contains([]reason{unreachable, privateAddress, endpointRefused, unexpected}, r) {
		return unavailable
	}
	return r
}

type failure struct{ reason reason }

func (f failure) Error() string { return "attached storage: " + string(f.reason) }

func reasonOf(err error) reason {
	if f, ok := errors.AsType[failure](err); ok {
		return f.reason
	}
	if errors.Is(err, sealing.ErrUnreadable) {
		return sealedElsewhere
	}
	if errors.Is(err, egress.ErrRefused) {
		return privateAddress
	}
	code := ""
	if api, ok := errors.AsType[smithy.APIError](err); ok {
		code = api.ErrorCode()
	}
	answer, answered := errors.AsType[*awshttp.ResponseError](err)
	switch {
	case !answered || answer.HTTPStatusCode() == 0:
		return unreachable
	case code == "NoSuchBucket" || answer.HTTPStatusCode() == http.StatusNotFound:
		return bucketNotFound
	case code == "AuthorizationHeaderMalformed" || code == "PermanentRedirect" || answer.HTTPStatusCode() == http.StatusMovedPermanently:
		return wrongRegion
	case answer.HTTPStatusCode() == http.StatusForbidden || answer.HTTPStatusCode() == http.StatusUnauthorized:
		return accessDenied
	}
	return unexpected
}

type guarded struct {
	http.RoundTripper
	source Source
}

func (g guarded) RoundTrip(r *http.Request) (*http.Response, error) {
	if at := r.URL.Scheme + "://" + r.URL.Host; !strings.EqualFold(at, g.source.Endpoint) &&
		!strings.EqualFold(at, strings.Replace(g.source.Endpoint, "://", "://"+g.source.Bucket+".", 1)) {
		return nil, failure{endpointRefused}
	}
	answer, err := g.RoundTripper.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	query := r.URL.Query()
	if answer.StatusCode < http.StatusMultipleChoices && !query.Has("list-type") {
		return answer, nil
	}
	defer answer.Body.Close()
	keys, _ := strconv.Atoi(query.Get("max-keys"))
	limit := answerBytes + keys*bytesPerKey
	raw, err := io.ReadAll(io.LimitReader(answer.Body, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > limit || bytes.Count(raw, []byte("<"))+bytes.Count(raw, []byte("=")) > limit/bytesPerTag {
		return nil, failure{unexpected}
	}
	answer.Body = io.NopCloser(bytes.NewReader(raw))
	return answer, nil
}

type remote struct {
	*s3.Client
	source Source
}

func (s *Service) connect(source Source, c Credentials) (*remote, error) {
	client := s.publicOnly
	switch {
	case s.trusts(source.Endpoint):
		client = s.anyAddress
	case s.cfg.OnlyTrusted || !strings.HasPrefix(source.Endpoint, "https://"):
		return nil, failure{endpointRefused}
	}
	confined := *client
	confined.Transport = guarded{client.Transport, source}
	return &remote{source: source, Client: s3.New(s3.Options{
		Region: source.Region, BaseEndpoint: &source.Endpoint, UsePathStyle: source.PathStyle,
		HTTPClient:                  &confined,
		Credentials:                 credentials.NewStaticCredentialsProvider(c.AccessKeyID, c.SecretAccessKey, ""),
		RetryMaxAttempts:            2,
		RequestChecksumCalculation:  aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation:  aws.ResponseChecksumValidationWhenRequired,
		DisableS3ExpressSessionAuth: aws.Bool(true),
		APIOptions:                  []func(*middleware.Stack) error{smithyhttp.AddHeaderValue(Marker, "1")},
	})}, nil
}

func (s *Service) reconnect(bucketID string, source Source, sealed []byte) (*remote, error) {
	raw, err := s.vault.Open(bucketID, sealed)
	if err != nil {
		return nil, err
	}
	var c Credentials
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, sealing.ErrUnreadable
	}
	return s.connect(source, c)
}

type query struct {
	prefix string
	after  string
	token  *string
	limit  int32
}

func (r *remote) list(ctx context.Context, q query) (*s3.ListObjectsV2Output, error) {
	in := &s3.ListObjectsV2Input{Bucket: &r.source.Bucket, ContinuationToken: q.token, MaxKeys: &q.limit, EncodingType: types.EncodingTypeUrl}
	prefix := r.source.Prefix + q.prefix
	if prefix != "" {
		in.Prefix = &prefix
	}
	if q.after != "" && q.token == nil {
		in.StartAfter = aws.String(r.source.Prefix + q.after)
	}
	out, err := r.ListObjectsV2(ctx, in)
	if err != nil {
		return nil, err
	}
	echoed, err := decodeKey(out, out.Prefix)
	if err != nil || echoed != prefix && aws.ToString(out.Prefix) != prefix || out.IsTruncated == nil || len(out.Contents) > int(q.limit) {
		return nil, failure{unexpected}
	}
	return out, nil
}

func (r *remote) lookUp(ctx context.Context, key string) (*file, error) {
	out, err := r.list(ctx, query{prefix: key, limit: 1})
	if err != nil {
		return nil, err
	}
	if len(out.Contents) == 0 {
		if *out.IsTruncated {
			return nil, failure{unexpected}
		}
		return nil, nil
	}
	first, err := r.decode(out, out.Contents[0])
	if err != nil || first.key != key {
		return nil, err
	}
	return &first, nil
}

type file struct {
	key      string
	size     int64
	etag     string
	modified time.Time
}

func normalized(etag *string) string {
	return `"` + strings.Trim(aws.ToString(etag), `"`) + `"`
}

func validETag(etag string) bool {
	return len(etag) > 2 && len(etag) <= 256 && !strings.ContainsFunc(etag[1:len(etag)-1], func(r rune) bool { return r <= 0x20 || r > 0x7e || r == '"' })
}

func (f file) indexable() bool {
	return objects.CheckStoredKey(f.key) == "" && validETag(f.etag) && f.size >= 0 && f.size <= maxObjectBytes
}

func (f file) same(other file) bool {
	return f.etag == other.etag && f.size == other.size && f.modified.Unix() == other.modified.Unix()
}

func fileOf(etag *string, size *int64, modified *time.Time) file {
	return file{size: aws.ToInt64(size), etag: normalized(etag), modified: aws.ToTime(modified)}
}

func decodeKey(out *s3.ListObjectsV2Output, raw *string) (string, error) {
	if out.EncodingType != types.EncodingTypeUrl {
		return aws.ToString(raw), nil
	}
	decoded, err := url.QueryUnescape(aws.ToString(raw))
	if err != nil {
		return "", failure{unexpected}
	}
	return decoded, nil
}

func (r *remote) decode(out *s3.ListObjectsV2Output, object types.Object) (file, error) {
	raw, err := decodeKey(out, object.Key)
	key, found := strings.CutPrefix(raw, r.source.Prefix)
	if err != nil || !found || object.LastModified == nil {
		return file{}, failure{unexpected}
	}
	return file{key: key, size: aws.ToInt64(object.Size), etag: normalized(object.ETag), modified: object.LastModified.Truncate(time.Second)}, nil
}

func changedAtSource(err error) bool {
	answer, ok := errors.AsType[*awshttp.ResponseError](err)
	return ok && slices.Contains([]int{http.StatusNotFound, http.StatusPreconditionFailed, http.StatusRequestedRangeNotSatisfiable}, answer.HTTPStatusCode())
}
