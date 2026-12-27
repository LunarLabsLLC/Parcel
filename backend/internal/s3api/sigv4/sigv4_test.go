package sigv4

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
)

const (
	exampleKeyID  = "AKIAIOSFODNN7EXAMPLE"
	exampleSecret = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
	exampleScope  = "Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request,"
	region        = "us-east-1"
)

var exampleTime = time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)

func parse(t *testing.T, raw string) *http.Request {
	t.Helper()
	r, err := http.ReadRequest(bufio.NewReader(strings.NewReader(raw)))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func request(t *testing.T, line, host string, headers ...string) *http.Request {
	t.Helper()
	return parse(t, line+" HTTP/1.1\r\nHost: "+host+"\r\n"+strings.Join(headers, "\r\n")+"\r\n\r\n")
}

func authenticate(r *http.Request, now time.Time) (*Claim, error) {
	claim, err := Read(r, region, now)
	if err != nil {
		return nil, err
	}
	return claim, claim.Verify(r, exampleSecret)
}

const emptySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func documentedRequests(t *testing.T) map[string]*http.Request {
	const virtual = "examplebucket.s3.amazonaws.com"
	date := "X-Amz-Date: 20130524T000000Z"
	return map[string]*http.Request{
		"get object": request(t, "GET /test.txt", virtual, "Range: bytes=0-9", "x-amz-content-sha256: "+emptySHA256, date,
			"Authorization: AWS4-HMAC-SHA256 "+exampleScope+"SignedHeaders=host;range;x-amz-content-sha256;x-amz-date,Signature=f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"),
		"put object": request(t, "PUT /test$file.text", virtual, "Date: Fri, 24 May 2013 00:00:00 GMT", date, "x-amz-storage-class: REDUCED_REDUNDANCY",
			"x-amz-content-sha256: 44ce7dd67c959e0d3524ffac1771dfbba87d2b6b4b4e99e42034a8b803f8b072",
			"Authorization: AWS4-HMAC-SHA256 "+exampleScope+"SignedHeaders=date;host;x-amz-content-sha256;x-amz-date;x-amz-storage-class,Signature=98ad721746da40c64f1a55b78f14c238d841ea1380cd77a1b5971af0ece108bd"),
		"bucket lifecycle": request(t, "GET /?lifecycle", virtual, date, "x-amz-content-sha256: "+emptySHA256,
			"Authorization: AWS4-HMAC-SHA256 "+exampleScope+"SignedHeaders=host;x-amz-content-sha256;x-amz-date,Signature=fea454ca298b7da1c68078a5d1bdbfbbe0d65c699e0f91ac7a200a0136783543"),
		"list objects": request(t, "GET /?max-keys=2&prefix=J", virtual, date, "x-amz-content-sha256: "+emptySHA256,
			"Authorization: AWS4-HMAC-SHA256 "+exampleScope+"SignedHeaders=host;x-amz-content-sha256;x-amz-date,Signature=34b48302e7b5fa45bde8084f4b7868a86f0a534bc59db6670ed5711ef69dc6f7"),
		"presigned get": request(t, "GET /test.txt?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=AKIAIOSFODNN7EXAMPLE%2F20130524%2Fus-east-1%2Fs3%2Faws4_request"+
			"&X-Amz-Date=20130524T000000Z&X-Amz-Expires=86400&X-Amz-SignedHeaders=host&X-Amz-Signature=aeeed9bbccd4d02ee5c0109b86d86835f995330da4c265957d157751f604d404", virtual),
	}
}

func TestAcceptsTheRequestsDocumentedByAWS(t *testing.T) {
	for name, r := range documentedRequests(t) {
		claim, err := authenticate(r, exampleTime)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if claim.KeyID != exampleKeyID || claim.Presigned != strings.HasPrefix(name, "presigned") {
			t.Errorf("%s: claim = %+v", name, claim)
		}
	}
}

func TestRefusesAnyChangeToASignedRequest(t *testing.T) {
	changes := map[string]func(*http.Request){
		"method":        func(r *http.Request) { r.Method = "DELETE" },
		"path":          func(r *http.Request) { r.URL.Path += "x" },
		"doubled slash": func(r *http.Request) { r.URL.Path = "/" + r.URL.Path },
		"host":          func(r *http.Request) { r.Host = "otherbucket.s3.amazonaws.com" },
		"added query": func(r *http.Request) {
			r.URL.RawQuery = strings.TrimPrefix(r.URL.RawQuery+"&acl", "&")
		},
		"signature": func(r *http.Request) {
			if q := r.URL.Query(); q.Has("X-Amz-Signature") {
				q.Set("X-Amz-Signature", strings.Repeat("0", 64))
				r.URL.RawQuery = q.Encode()
				return
			}
			before, _, _ := strings.Cut(r.Header.Get("Authorization"), "Signature=")
			r.Header.Set("Authorization", before+"Signature="+strings.Repeat("0", 64))
		},
		"longer expiry": func(r *http.Request) {
			if !strings.Contains(r.URL.RawQuery, "X-Amz-Expires=86400") {
				r.Method = "PUT"
			}
			r.URL.RawQuery = strings.Replace(r.URL.RawQuery, "X-Amz-Expires=86400", "X-Amz-Expires=86401", 1)
		},
	}
	for change, apply := range changes {
		for name, r := range documentedRequests(t) {
			if change == "method" && r.Method == "DELETE" || change == "longer expiry" && r.Method == "PUT" {
				continue
			}
			apply(r)
			if _, err := authenticate(r, exampleTime); !errors.Is(err, ErrMismatch) {
				t.Errorf("%s with changed %s = %v, want a mismatch", name, change, err)
			}
		}
	}
	signedHeader := documentedRequests(t)["get object"]
	signedHeader.Header.Set("Range", "bytes=0-99")
	if _, err := authenticate(signedHeader, exampleTime); !errors.Is(err, ErrMismatch) {
		t.Errorf("changed signed header = %v", err)
	}
	declaredHash := documentedRequests(t)["put object"]
	declaredHash.Header.Set("X-Amz-Content-Sha256", emptySHA256)
	if _, err := authenticate(declaredHash, exampleTime); !errors.Is(err, ErrMismatch) {
		t.Errorf("changed body hash = %v", err)
	}
	r := documentedRequests(t)["get object"]
	claim, err := Read(r, region, exampleTime)
	if err != nil {
		t.Fatal(err)
	}
	if err := claim.Verify(r, exampleSecret+"x"); !errors.Is(err, ErrMismatch) {
		t.Errorf("another secret = %v", err)
	}
	if _, err := claim.Body(r, r.Body); err == nil {
		t.Error("the body was readable without a verified signature")
	}
}

func TestRefusesMalformedAuthentication(t *testing.T) {
	const signed = "SignedHeaders=host;x-amz-content-sha256;x-amz-date,Signature=fea454ca298b7da1c68078a5d1bdbfbbe0d65c699e0f91ac7a200a0136783543"
	date, content := "X-Amz-Date: 20130524T000000Z", "X-Amz-Content-Sha256: "+emptySHA256
	auth := func(value string) string { return "Authorization: AWS4-HMAC-SHA256 " + value }
	good := documentedRequests(t)["presigned get"].URL.RawQuery
	replaced := func(from, to string) string { return "GET /test.txt?" + strings.Replace(good, from, to, 1) }
	cases := []struct {
		name    string
		line    string
		headers []string
		want    error
	}{
		{"anonymous", "GET /", nil, ErrAnonymous},
		{"signature version 2", "GET /", []string{"Authorization: AWS key:c2ln"}, ErrUnsupported},
		{"bearer token", "GET /", []string{"Authorization: Bearer pcl_x_y"}, ErrUnsupported},
		{"two methods", "GET /test.txt?" + good, []string{date, content, auth(exampleScope + signed)}, ErrTwoMethods},
		{"two headers", "GET /", []string{date, content, auth(exampleScope + signed), auth(exampleScope + signed)}, ErrMalformed},
		{"missing part", "GET /", []string{date, content, auth(signed)}, ErrMalformed},
		{"repeated part", "GET /", []string{date, content, auth(exampleScope + signed + ",Signature=00")}, ErrMalformed},
		{"no date", "GET /", []string{content, auth(exampleScope + signed)}, ErrDate},
		{"two dates", "GET /", []string{date, date, content, auth(exampleScope + signed)}, ErrDate},
		{"scope of another day", "GET /", []string{date, content, auth(strings.Replace(exampleScope, "20130524", "20130523", 1) + signed)}, ErrMalformed},
		{"scope of another service", "GET /", []string{date, content, auth(strings.Replace(exampleScope, "/s3/", "/sts/", 1) + signed)}, ErrMalformed},
		{"unsorted headers", "GET /", []string{date, content, auth(exampleScope + strings.Replace(signed, "host;x-amz-content-sha256", "x-amz-content-sha256;host", 1))}, ErrMalformed},
		{"host not signed", "GET /", []string{date, content, auth(exampleScope + strings.Replace(signed, "host;", "", 1))}, ErrUnsigned},
		{"date not signed", "GET /", []string{date, content, auth(exampleScope + strings.Replace(signed, ";x-amz-date", "", 1))}, ErrUnsigned},
		{"unsigned amz header", "GET /", []string{date, content, "X-Amz-Acl: private", auth(exampleScope + signed)}, ErrUnsigned},
		{"no content hash", "GET /", []string{date, auth(exampleScope + signed)}, ErrPayload},
		{"unknown content hash", "GET /", []string{date, "X-Amz-Content-Sha256: STREAMING-AWS4-ECDSA-P256-SHA256-PAYLOAD", auth(exampleScope + signed)}, ErrPayload},
		{"session token", "GET /", []string{date, content, "X-Amz-Security-Token: t", auth(exampleScope + signed)}, ErrToken},
		{"presigned session token", "GET /test.txt?" + good + "&X-Amz-Security-Token=t", nil, ErrToken},
		{"presigned without expiry", replaced("&X-Amz-Expires=86400", ""), nil, ErrQuery},
		{"presigned twice", "GET /test.txt?" + good + "&X-Amz-Expires=604800", nil, ErrQuery},
		{"presigned for too long", replaced("X-Amz-Expires=86400", "X-Amz-Expires=604801"), nil, ErrQuery},
		{"presigned for no time", replaced("X-Amz-Expires=86400", "X-Amz-Expires=0"), nil, ErrQuery},
		{"presigned with version 2", replaced("AWS4-HMAC-SHA256", "AWS-HMAC-SHA1"), nil, ErrQuery},
		{"presigned with unsigned header", "GET /test.txt?" + good, []string{"X-Amz-Meta-Owner: me"}, ErrUnsigned},
	}
	for _, tc := range cases {
		if _, err := Read(request(t, tc.line, "examplebucket.s3.amazonaws.com", tc.headers...), region, exampleTime); !errors.Is(err, tc.want) {
			t.Errorf("%s = %v, want %v", tc.name, err, tc.want)
		}
	}
	_, err := Read(documentedRequests(t)["get object"], "eu-central-1", exampleTime)
	if err == nil || !strings.Contains(err.Error(), `expecting "eu-central-1"`) {
		t.Errorf("another region = %v", err)
	}
}

func TestClock(t *testing.T) {
	cases := []struct {
		request string
		offset  time.Duration
		want    error
	}{
		{"get object", 15 * time.Minute, nil},
		{"get object", 15*time.Minute + time.Second, ErrSkewed},
		{"get object", -15 * time.Minute, nil},
		{"get object", -15*time.Minute - time.Second, ErrSkewed},
		{"presigned get", 24*time.Hour - time.Second, nil},
		{"presigned get", 24 * time.Hour, ErrExpired},
		{"presigned get", -15 * time.Minute, nil},
		{"presigned get", -15*time.Minute - time.Second, ErrNotYetValid},
	}
	for _, tc := range cases {
		if _, err := authenticate(documentedRequests(t)[tc.request], exampleTime.Add(tc.offset)); !errors.Is(err, tc.want) {
			t.Errorf("%s at %s = %v, want %v", tc.request, tc.offset, err, tc.want)
		}
	}
}

func TestAgreesWithTheAWSSigner(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	alphabet := []rune("abcXYZ019 -._~!$&'()*+,;=:@/%?#[]\"<>\\^`{|}äλ漢🎉")
	word := func() string {
		out := make([]rune, 1+random.IntN(12))
		for i := range out {
			out[i] = alphabet[random.IntN(len(alphabet))]
		}
		return string(out)
	}
	signer := v4.NewSigner(func(o *v4.SignerOptions) { o.DisableURIPathEscaping = true })
	credentials := aws.Credentials{AccessKeyID: exampleKeyID, SecretAccessKey: exampleSecret}
	now := time.Now().UTC().Truncate(time.Second)
	for i := range 500 {
		body := []byte(word())
		sum := sha256.Sum256(body)
		target := &url.URL{Scheme: "https", Host: "s3.example.test:9000", Path: "/bucket/" + word()}
		target.RawPath = Escape(target.Path, true)
		query := url.Values{}
		for range random.IntN(4) {
			query.Add(word(), word())
		}
		target.RawQuery = strings.ReplaceAll(query.Encode(), "+", "%20")
		r, err := http.NewRequestWithContext(t.Context(), http.MethodPut, target.String(), bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("X-Amz-Meta-Note", "two  spaces "+strings.Repeat("x", random.IntN(5)))
		r.Header.Set("X-Amz-Content-Sha256", hex.EncodeToString(sum[:]))
		if i%2 == 0 {
			err = signer.SignHTTP(context.Background(), credentials, r, hex.EncodeToString(sum[:]), "s3", region, now)
		} else {
			q := r.URL.Query()
			q.Set("X-Amz-Expires", "60")
			r.URL.RawQuery = strings.ReplaceAll(q.Encode(), "+", "%20")
			var signed string
			signed, _, err = signer.PresignHTTP(context.Background(), credentials, r, hex.EncodeToString(sum[:]), "s3", region, now)
			if err == nil {
				r.URL, err = url.Parse(signed)
			}
		}
		if err != nil {
			t.Fatal(err)
		}
		var wire bytes.Buffer
		if err := r.Write(&wire); err != nil {
			t.Fatal(err)
		}
		received := parse(t, wire.String())
		claim, err := authenticate(received, now)
		if err != nil {
			t.Fatalf("%s %q: %v", received.Method, received.RequestURI, err)
		}
		verified, err := claim.Body(received, received.Body)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := io.ReadAll(verified); err != nil || !bytes.Equal(got, body) {
			t.Fatalf("body = %q, %v", got, err)
		}
	}
}

func TestSignedBodyMustMatchItsHash(t *testing.T) {
	r := documentedRequests(t)["put object"]
	claim, err := authenticate(r, exampleTime)
	if err != nil {
		t.Fatal(err)
	}
	for content, want := range map[string]error{"Welcome to Amazon S3.": nil, "Welcome to Amazon S3!": ErrContentHash, "": ErrContentHash} {
		body, err := claim.Body(r, strings.NewReader(content))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadAll(body); !errors.Is(err, want) {
			t.Errorf("body %q = %v, want %v", content, err, want)
		}
	}
}

const (
	seed1 = "4f232c4386841ef735655705268965c44a0e4690baa4adea153f7db9fa80a0a9"
	seed2 = "106e2a8a18243abcf37539882f36619c00e2dfc72633413f02d3b74544bfeb8e"
)

func chunkedExample(t *testing.T, trailer bool) (*http.Request, string) {
	a := func(n int) string { return strings.Repeat("a", n) }
	headers := []string{"X-Amz-Date: 20130524T000000Z", "X-Amz-Storage-Class: REDUCED_REDUNDANCY", "Content-Encoding: aws-chunked", "X-Amz-Decoded-Content-Length: 66560"}
	if !trailer {
		return request(t, "PUT /examplebucket/chunkObject.txt", "s3.amazonaws.com", append(headers,
				"X-Amz-Content-Sha256: STREAMING-AWS4-HMAC-SHA256-PAYLOAD", "Content-Length: 66824",
				"Authorization: AWS4-HMAC-SHA256 "+exampleScope+"SignedHeaders=content-encoding;content-length;host;x-amz-content-sha256;x-amz-date;x-amz-decoded-content-length;x-amz-storage-class,Signature="+seed1)...),
			"10000;chunk-signature=ad80c730a21e5b8d04586a2213dd63b9a0e99e0e2307b0ade35a65485a288648\r\n" + a(65536) + "\r\n" +
				"400;chunk-signature=0055627c9e194cb4542bae2aa5492e3c1575bbb81b612b7d234b86a503ef5497\r\n" + a(1024) + "\r\n" +
				"0;chunk-signature=b6c6ea8a5354eaf15b3cb7646744f4275b71ea724fed81ceb9323e279d449df9\r\n\r\n"
	}
	return request(t, "PUT /examplebucket/chunkObject.txt", "s3.amazonaws.com", append(headers,
			"X-Amz-Content-Sha256: STREAMING-AWS4-HMAC-SHA256-PAYLOAD-TRAILER", "X-Amz-Trailer: x-amz-checksum-crc32c", "Content-Length: 66946",
			"Authorization: AWS4-HMAC-SHA256 "+exampleScope+"SignedHeaders=content-encoding;host;x-amz-content-sha256;x-amz-date;x-amz-decoded-content-length;x-amz-storage-class;x-amz-trailer,Signature="+seed2)...),
		"10000;chunk-signature=b474d8862b1487a5145d686f57f013e54db672cee1c953b3010fb58501ef5aa2\r\n" + a(65536) + "\r\n" +
			"400;chunk-signature=1c1344b170168f8e65b41376b44b20fe354e373826ccbbe2c1d40a8cae51e5c7\r\n" + a(1024) + "\r\n" +
			"0;chunk-signature=2ca2aba2005185cf7159c6277faf83795951dd77a3a99e6e65d5c9f85863f992\r\n" +
			"x-amz-checksum-crc32c:sOO8/Q==\r\n" +
			"x-amz-trailer-signature:d81f82fc3505edab99d459891051a732e8730629a2e4a59689829ca17fe2e435\r\n\r\n"
}

func readChunks(t *testing.T, trailer bool, change func(string) string) (Body, []byte, error) {
	t.Helper()
	r, raw := chunkedExample(t, trailer)
	claim, err := authenticate(r, exampleTime)
	if err != nil {
		t.Fatal(err)
	}
	if change != nil {
		changed := change(raw)
		if changed == raw {
			t.Fatal("the change did not apply")
		}
		raw = changed
	}
	body, err := claim.Body(r, iotestReader{strings.NewReader(raw)})
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(body)
	return body, content, err
}

type iotestReader struct{ source io.Reader }

func (r iotestReader) Read(p []byte) (int, error) {
	return r.source.Read(p[:min(len(p), 1021)])
}

func TestReadsTheChunkedUploadsDocumentedByAWS(t *testing.T) {
	for _, trailer := range []bool{false, true} {
		body, content, err := readChunks(t, trailer, nil)
		if err != nil || string(content) != strings.Repeat("a", 66560) || body.Length != 66560 {
			t.Errorf("trailer %v: %d bytes, length %d, %v", trailer, len(content), body.Length, err)
		}
		want := ""
		if trailer {
			want = "sOO8/Q=="
		}
		if got := body.Trailer.Get("X-Amz-Checksum-Crc32c"); got != want {
			t.Errorf("trailer = %q, want %q", got, want)
		}
	}
}

func TestRefusesTamperedChunks(t *testing.T) {
	replace := func(from, to string) func(string) string {
		return func(raw string) string { return strings.Replace(raw, from, to, 1) }
	}
	cases := []struct {
		name    string
		trailer bool
		change  func(string) string
		want    error
	}{
		{"changed byte", false, replace("\r\naa", "\r\nab"), ErrMismatch},
		{"changed byte in the second chunk", false, func(raw string) string {
			at := strings.Index(raw, "400;")
			return raw[:at] + strings.Replace(raw[at:], "\r\naa", "\r\nab", 1)
		}, ErrMismatch},
		{"changed chunk signature", false, replace("=ad80", "=ad81"), ErrMismatch},
		{"changed final signature", false, replace("=b6c6", "=b6c7"), ErrMismatch},
		{"dropped second chunk", false, func(raw string) string {
			from, to := strings.Index(raw, "400;"), strings.Index(raw, "0;chunk-signature=b6c6")
			return raw[:from] + raw[to:]
		}, ErrMismatch},
		{"missing final chunk", false, func(raw string) string { return raw[:strings.Index(raw, "0;chunk-signature=b6c6")] }, ErrIncomplete},
		{"cut inside a chunk", false, func(raw string) string { return raw[:5000] }, ErrIncomplete},
		{"no signature on a chunk", false, replace(";chunk-signature=ad80c730a21e5b8d04586a2213dd63b9a0e99e0e2307b0ade35a65485a288648", ""), ErrChunk},
		{"chunk larger than announced", false, replace("10000;", "7fffffffffff;"), ErrIncomplete},
		{"negative chunk size", false, replace("10000;", "-1;"), ErrChunk},
		{"bytes after the end", false, func(raw string) string { return raw + "x" }, ErrChunk},
		{"endless header line", false, func(raw string) string { return strings.Repeat("0", 1<<16) + raw }, ErrChunk},
		{"changed checksum trailer", true, replace("sOO8/Q==", "sOO8/A=="), ErrMismatch},
		{"changed trailer signature", true, replace("signature:d81f", "signature:d82f"), ErrMismatch},
		{"no trailer signature", true, replace("x-amz-trailer-signature:d81f82fc3505edab99d459891051a732e8730629a2e4a59689829ca17fe2e435\r\n", ""), ErrMismatch},
		{"no trailer", true, func(raw string) string { return raw[:strings.Index(raw, "x-amz-checksum")] + "\r\n" }, ErrTrailer},
		{"another trailer", true, replace("x-amz-checksum-crc32c:", "x-amz-checksum-crc32:"), ErrTrailer},
		{"extra trailer", true, replace("x-amz-checksum-crc32c:", "x-amz-meta-a:b\r\nx-amz-checksum-crc32c:"), ErrTrailer},
	}
	for _, tc := range cases {
		if _, _, err := readChunks(t, tc.trailer, tc.change); !errors.Is(err, tc.want) {
			t.Errorf("%s = %v, want %v", tc.name, err, tc.want)
		}
	}
}

func signedByUs(t *testing.T, headers map[string]string, now time.Time) (*Claim, *http.Request) {
	t.Helper()
	r, err := http.NewRequestWithContext(t.Context(), http.MethodPut, "https://s3.example.test/bucket/key", nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range headers {
		r.Header.Set(name, value)
	}
	signer := v4.NewSigner()
	if err := signer.SignHTTP(t.Context(), aws.Credentials{AccessKeyID: exampleKeyID, SecretAccessKey: exampleSecret}, r, headers["X-Amz-Content-Sha256"], "s3", region, now); err != nil {
		t.Fatal(err)
	}
	claim, err := authenticate(r, now)
	if err != nil {
		t.Fatal(err)
	}
	return claim, r
}

func TestUnsignedChunksWithTrailer(t *testing.T) {
	now := time.Now()
	headers := func(length int) map[string]string {
		return map[string]string{
			"X-Amz-Content-Sha256": unsignedTrailer, "X-Amz-Trailer": "x-amz-checksum-crc32", "X-Amz-Decoded-Content-Length": fmt.Sprint(length),
		}
	}
	cases := []struct {
		name, raw string
		length    int
		want      error
	}{
		{"complete", "5\r\nhello\r\n0\r\nx-amz-checksum-crc32:NhCmhg==\r\n\r\n", 5, nil},
		{"empty", "0\r\nx-amz-checksum-crc32:AAAAAA==\r\n\r\n", 0, nil},
		{"shorter than announced", "5\r\nhello\r\n0\r\nx-amz-checksum-crc32:NhCmhg==\r\n\r\n", 6, ErrIncomplete},
		{"longer than announced", "5\r\nhello\r\n0\r\nx-amz-checksum-crc32:NhCmhg==\r\n\r\n", 4, ErrIncomplete},
		{"signed chunk in an unsigned stream", "5;chunk-signature=00\r\nhello\r\n0\r\nx-amz-checksum-crc32:NhCmhg==\r\n\r\n", 5, ErrChunk},
		{"no trailer", "5\r\nhello\r\n0\r\n\r\n", 5, ErrTrailer},
		{"no line end after the data", "5\r\nhelloXX0\r\nx-amz-checksum-crc32:NhCmhg==\r\n\r\n", 5, ErrChunk},
	}
	for _, tc := range cases {
		claim, r := signedByUs(t, headers(tc.length), now)
		body, err := claim.Body(r, strings.NewReader(tc.raw))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadAll(body); !errors.Is(err, tc.want) {
			t.Errorf("%s = %v, want %v", tc.name, err, tc.want)
		}
	}
	for name, change := range map[string]map[string]string{
		"no decoded length": {"X-Amz-Content-Sha256": unsignedTrailer, "X-Amz-Trailer": "x-amz-checksum-crc32"},
		"no trailer name":   {"X-Amz-Content-Sha256": unsignedTrailer, "X-Amz-Decoded-Content-Length": "5"},
		"trailer that is no checksum": {
			"X-Amz-Content-Sha256": unsignedTrailer, "X-Amz-Decoded-Content-Length": "5", "X-Amz-Trailer": "x-amz-meta-owner",
		},
	} {
		claim, r := signedByUs(t, change, now)
		if _, err := claim.Body(r, strings.NewReader("")); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func FuzzChunkReader(f *testing.F) {
	f.Add("5\r\nhello\r\n0\r\nx-amz-checksum-crc32:NhCmhg==\r\n\r\n")
	f.Fuzz(func(t *testing.T, raw string) {
		c := &chunkReader{source: bufio.NewReader(strings.NewReader(raw)), expected: 5, trailer: http.Header{}, trailerName: "x-amz-checksum-crc32"}
		content, err := io.ReadAll(c)
		if len(content) > 5 || err == nil && len(content) != 5 {
			t.Fatalf("%d bytes, %v", len(content), err)
		}
	})
}
