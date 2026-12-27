package attached

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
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

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/egress"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/sealing"
)

const (
	Marker = "Parcel-Attached"

	maxAnswerBytes = 32 << 20
)

type reason string

const (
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
	unreachable:     "Parcel could not reach this endpoint. It has to answer over HTTPS with a valid certificate.",
	privateAddress:  "This endpoint is on a private network. Only the operator of this instance can allow that, with PARCEL_ATTACH_TRUSTED_ENDPOINTS.",
	endpointRefused: "The operator of this instance does not allow this endpoint.",
	accessDenied:    "The endpoint refused these credentials. They need permission to list the bucket and to read its files.",
	readRefused:     "These credentials can list the bucket, but the endpoint refused to let them read a file.",
	bucketNotFound:  "The endpoint has no bucket with this name.",
	wrongRegion:     "The bucket is in another region.",
	unexpected:      "The endpoint did not answer like an S3-compatible service.",
}

var fieldOf = map[reason]string{
	unreachable: "endpoint", privateAddress: "endpoint", endpointRefused: "endpoint", unexpected: "endpoint",
	accessDenied: "access_key_id", readRefused: "access_key_id", bucketNotFound: "bucket", wrongRegion: "region",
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

type boundedAnswers struct{ next *http.Client }

func (b boundedAnswers) Do(r *http.Request) (*http.Response, error) {
	answer, err := b.next.Do(r)
	if err == nil && (answer.StatusCode >= http.StatusMultipleChoices || r.URL.Query().Has("list-type")) {
		answer.Body = struct {
			io.Reader
			io.Closer
		}{io.LimitReader(answer.Body, maxAnswerBytes), answer.Body}
	}
	return answer, err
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
	return &remote{source: source, Client: s3.New(s3.Options{
		Region: source.Region, BaseEndpoint: &source.Endpoint, UsePathStyle: source.PathStyle, HTTPClient: boundedAnswers{client},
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

func (r *remote) list(ctx context.Context, token *string, limit int32) (*s3.ListObjectsV2Output, error) {
	in := &s3.ListObjectsV2Input{Bucket: &r.source.Bucket, ContinuationToken: token, MaxKeys: &limit, EncodingType: types.EncodingTypeUrl}
	if r.source.Prefix != "" {
		in.Prefix = &r.source.Prefix
	}
	out, err := r.ListObjectsV2(ctx, in)
	if err == nil && out.Name == nil && out.IsTruncated == nil {
		return nil, failure{unexpected}
	}
	return out, err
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

func (f file) same(other file) bool {
	return f.etag == other.etag && f.size == other.size && f.modified.Unix() == other.modified.Unix()
}

func (r *remote) decode(out *s3.ListObjectsV2Output, object types.Object) (file, error) {
	raw := aws.ToString(object.Key)
	if out.EncodingType == types.EncodingTypeUrl {
		decoded, err := url.QueryUnescape(raw)
		if err != nil {
			return file{}, failure{unexpected}
		}
		raw = decoded
	}
	key, found := strings.CutPrefix(raw, r.source.Prefix)
	if !found || object.LastModified == nil {
		return file{}, failure{unexpected}
	}
	return file{key: key, size: aws.ToInt64(object.Size), etag: normalized(object.ETag), modified: object.LastModified.Truncate(time.Second)}, nil
}

func changedAtSource(err error) bool {
	answer, ok := errors.AsType[*awshttp.ResponseError](err)
	return ok && slices.Contains([]int{http.StatusNotFound, http.StatusPreconditionFailed, http.StatusRequestedRangeNotSatisfiable}, answer.HTTPStatusCode())
}
