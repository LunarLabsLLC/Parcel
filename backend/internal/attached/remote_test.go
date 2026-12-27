package attached

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRequestsStayAtTheEndpoint(t *testing.T) {
	t.Parallel()
	var hosts []string
	recorder := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		hosts = append(hosts, r.URL.Host)
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("<ListBucketResult><IsTruncated>false</IsTruncated></ListBucketResult>"))}, nil
	})}
	const endpoint = "https://s3.trusted.example"
	s := &Service{publicOnly: recorder, anyAddress: recorder, cfg: config.Attachments{TrustedEndpoints: []string{endpoint}, OnlyTrusted: true}}
	for bucket, leaves := range map[string]bool{
		"files": false,
		"photos-e01234567890abcdef0123456789abcdef012345e10--op-s3":     true,
		"myaccesspo-o01ac5d28a6a232904e8xz5w8ijx1qzlbp3i3kuse10--op-s3": true,
	} {
		for _, pathStyle := range []bool{true, false} {
			hosts = nil
			from, err := s.connect(Source{Endpoint: endpoint, Region: "eu-central-1", Bucket: bucket, PathStyle: pathStyle}, Credentials{"x", "x"})
			if err != nil {
				t.Fatal(err)
			}
			_, err = from.list(t.Context(), query{limit: 1})
			for _, host := range hosts {
				if host != "s3.trusted.example" && host != bucket+".s3.trusted.example" {
					t.Errorf("a request for %s went to %s", bucket, host)
				}
			}
			var refused failure
			if leaves != errors.As(err, &refused) || !leaves && len(hosts) != 1 {
				t.Errorf("%s (path style %t) = %v, %d requests", bucket, pathStyle, err, len(hosts))
			}
		}
	}
}
