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

type counted struct {
	io.Reader
	taken int
}

func (c *counted) Read(p []byte) (int, error) {
	n, err := c.Reader.Read(p)
	c.taken += n
	return n, err
}

func TestAListingIsNoLargerThanItsRequest(t *testing.T) {
	t.Parallel()
	const (
		endpoint = "https://s3.trusted.example"
		entry    = "<Contents><Key>a</Key><LastModified>2026-01-01T00:00:00Z</LastModified></Contents>"
	)
	page := func(prefix, content string) string {
		return "<ListBucketResult><Prefix>" + prefix + "</Prefix><IsTruncated>false</IsTruncated>" + content + "</ListBucketResult>"
	}
	name := func(size int) string { return "<Name>" + strings.Repeat("n", size) + "</Name>" }
	for title, tc := range map[string]struct {
		limit int32
		body  string
		fits  bool
	}{
		"one key":                      {1, page("dir/", entry), true},
		"two keys for one":             {1, page("dir/", entry+entry), false},
		"two keys for two":             {2, page("dir/", entry+entry), true},
		"another prefix":               {1, page("other/", entry), false},
		"no prefix":                    {1, page("", entry), false},
		"large for one key":            {1, page("dir/", name(answerBytes)), true},
		"too large for one key":        {1, page("dir/", name(answerBytes+bytesPerKey)), false},
		"too large for one, fits many": {1000, page("dir/", name(answerBytes+bytesPerKey)), true},
		"too large for many":           {1000, page("dir/", name(answerBytes+1000*bytesPerKey)), false},
		"bytes after the end":          {1, page("dir/", entry) + strings.Repeat("\n", answerBytes+bytesPerKey), false},
		"small elements":               {1, page("dir/", strings.Repeat("<a/>", 1100)), false},
		"small attributes":             {1, page("dir/", "<Owner"+strings.Repeat(" a=''", 1100)+"/>"), false},
	} {
		var body *counted
		client := &http.Client{Transport: roundTrip(func(*http.Request) (*http.Response, error) {
			body = &counted{Reader: strings.NewReader(tc.body)}
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(body)}, nil
		})}
		s := &Service{anyAddress: client, cfg: config.Attachments{TrustedEndpoints: []string{endpoint}, OnlyTrusted: true}}
		from, err := s.connect(Source{Endpoint: endpoint, Region: "eu-central-1", Bucket: "files", Prefix: "dir/"}, Credentials{"x", "x"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = from.list(t.Context(), query{limit: tc.limit}); (err == nil) != tc.fits {
			t.Errorf("%s: %v", title, err)
		}
		if most := answerBytes + int(tc.limit)*bytesPerKey + 1; body.taken > most {
			t.Errorf("%s: read %d bytes, at most %d are needed", title, body.taken, most)
		}
	}
}
