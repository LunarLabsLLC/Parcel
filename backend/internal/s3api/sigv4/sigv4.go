package sigv4

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/fault"
)

const (
	algorithm  = "AWS4-HMAC-SHA256"
	timeFormat = "20060102T150405Z"
	terminator = "aws4_request"

	maxSkew   = 15 * time.Minute
	maxExpiry = 7 * 24 * time.Hour

	contentHash     = "X-Amz-Content-Sha256"
	unsignedPayload = "UNSIGNED-PAYLOAD"
	signedChunks    = "STREAMING-AWS4-HMAC-SHA256-PAYLOAD"
	signedTrailer   = "STREAMING-AWS4-HMAC-SHA256-PAYLOAD-TRAILER"
	unsignedTrailer = "STREAMING-UNSIGNED-PAYLOAD-TRAILER"
)

var (
	ErrAnonymous    = fault.Denied("Sign the request with an S3 access key.")
	ErrTwoMethods   = fault.Invalid("Sign with either the Authorization header or query parameters, not both.")
	ErrUnsupported  = fault.BadRequest("This authorization mechanism is not supported. Use AWS4-HMAC-SHA256.")
	ErrMalformed    = fault.New(http.StatusBadRequest, "AuthorizationHeaderMalformed", "The Authorization header is not valid for AWS4-HMAC-SHA256.")
	ErrQuery        = fault.New(http.StatusBadRequest, "AuthorizationQueryParametersError", "The signature query parameters are not valid for AWS4-HMAC-SHA256.")
	ErrToken        = fault.New(http.StatusBadRequest, "InvalidToken", "This server does not issue session tokens. Sign with the access key alone.")
	ErrDate         = fault.Denied("The request needs an X-Amz-Date in the form 20060102T150405Z.")
	ErrSkewed       = fault.New(http.StatusForbidden, "RequestTimeTooSkewed", "The difference between the request time and the server time is too large.")
	ErrExpired      = fault.Denied("Request has expired")
	ErrNotYetValid  = fault.Denied("Request is not valid yet")
	ErrUnsigned     = fault.Denied("The Host header and every X-Amz header have to be part of the signature.")
	ErrMismatch     = fault.New(http.StatusForbidden, "SignatureDoesNotMatch", "The signature does not match this request. Check the secret access key, the signing method and any proxy that rewrites headers.")
	ErrPayload      = fault.BadRequest("X-Amz-Content-Sha256 has to be the SHA-256 of the body, UNSIGNED-PAYLOAD or a supported streaming value.")
	ErrContentHash  = fault.New(http.StatusBadRequest, "XAmzContentSHA256Mismatch", "The X-Amz-Content-Sha256 header does not match the body.")
	ErrLength       = fault.New(http.StatusLengthRequired, "MissingContentLength", "Streaming uploads need X-Amz-Decoded-Content-Length.")
	ErrIncomplete   = fault.New(http.StatusBadRequest, "IncompleteBody", "The body does not have the number of bytes the request announced.")
	ErrChunk        = fault.BadRequest("The aws-chunked body is not valid.")
	ErrTrailer      = fault.New(http.StatusBadRequest, "MalformedTrailerError", "The trailer has to carry exactly the checksum named in X-Amz-Trailer.")
	QueryParameters = []string{"X-Amz-Algorithm", "X-Amz-Credential", "X-Amz-Date", "X-Amz-Expires", "X-Amz-SignedHeaders", "X-Amz-Signature"}
)

type Claim struct {
	KeyID     string
	Presigned bool
	Lifetime  time.Duration

	at        string
	scope     string
	day       string
	region    string
	headers   []string
	signature []byte
	payload   string
	query     url.Values
	key       []byte
}

func Read(r *http.Request, region string, now time.Time) (*Claim, error) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return nil, fault.Invalid("The query string is not valid.")
	}
	authorization := r.Header.Values("Authorization")
	presigned := slices.ContainsFunc(QueryParameters, query.Has)
	c := &Claim{Presigned: presigned, region: region, query: query}
	switch {
	case presigned && len(authorization) > 0:
		return nil, ErrTwoMethods
	case presigned:
		err = c.fromQuery(query, now)
	case len(authorization) == 0:
		return nil, ErrAnonymous
	default:
		err = c.fromHeader(r, authorization, now)
	}
	if err != nil {
		return nil, err
	}
	if query.Has("X-Amz-Security-Token") || r.Header.Get("X-Amz-Security-Token") != "" {
		return nil, ErrToken
	}
	if err := c.checkSignedHeaders(r); err != nil {
		return nil, err
	}
	return c, c.readPayloadKind(r, query)
}

func (c *Claim) fromHeader(r *http.Request, values []string, now time.Time) error {
	scheme, rest, _ := strings.Cut(values[0], " ")
	if scheme != algorithm {
		return ErrUnsupported
	}
	fields := map[string]string{}
	for field := range strings.SplitSeq(rest, ",") {
		name, value, found := strings.Cut(strings.TrimSpace(field), "=")
		if _, repeated := fields[name]; !found || repeated {
			return ErrMalformed
		}
		fields[name] = value
	}
	if len(values) != 1 || len(fields) != 3 {
		return ErrMalformed
	}
	at, err := c.readTime(r.Header.Values("X-Amz-Date"))
	if err != nil {
		return err
	}
	if now.Sub(at).Abs() > maxSkew {
		return ErrSkewed
	}
	return c.readFields(fields["Credential"], fields["SignedHeaders"], fields["Signature"], ErrMalformed)
}

func (c *Claim) fromQuery(query url.Values, now time.Time) error {
	for _, name := range QueryParameters {
		if len(query[name]) != 1 {
			return ErrQuery
		}
	}
	if query.Get("X-Amz-Algorithm") != algorithm {
		return ErrQuery
	}
	at, err := c.readTime(query["X-Amz-Date"])
	if err != nil {
		return err
	}
	seconds, err := strconv.ParseInt(query.Get("X-Amz-Expires"), 10, 64)
	if err != nil || seconds < 1 || seconds > int64(maxExpiry/time.Second) {
		return ErrQuery
	}
	if at.Sub(now) > maxSkew {
		return ErrNotYetValid
	}
	c.Lifetime = time.Duration(seconds) * time.Second
	if !now.Before(at.Add(c.Lifetime)) {
		return ErrExpired
	}
	return c.readFields(query.Get("X-Amz-Credential"), query.Get("X-Amz-SignedHeaders"), query.Get("X-Amz-Signature"), ErrQuery)
}

func (c *Claim) readTime(values []string) (time.Time, error) {
	if len(values) != 1 {
		return time.Time{}, ErrDate
	}
	at, err := time.Parse(timeFormat, values[0])
	if err != nil {
		return time.Time{}, ErrDate
	}
	c.at = values[0]
	return at, nil
}

func (c *Claim) readFields(credential, headers, signature string, malformed *fault.Fault) error {
	keyID, scope, _ := strings.Cut(credential, "/")
	parts := strings.Split(scope, "/")
	if keyID == "" || len(parts) != 4 || parts[2] != "s3" || parts[3] != terminator || parts[0] != c.at[:8] {
		return malformed
	}
	if parts[1] != c.region {
		wrong := *malformed
		wrong.Message = "The region " + strconv.Quote(parts[1]) + " is wrong; expecting " + strconv.Quote(c.region) + "."
		wrong.Region = c.region
		return &wrong
	}
	c.KeyID, c.scope, c.day = keyID, scope, parts[0]
	c.headers = strings.Split(headers, ";")
	for i, name := range c.headers {
		if name == "" || name != strings.ToLower(name) || (i > 0 && name <= c.headers[i-1]) {
			return malformed
		}
	}
	var err error
	if c.signature, err = hex.DecodeString(signature); err != nil || len(c.signature) != sha256.Size {
		return malformed
	}
	return nil
}

func (c *Claim) checkSignedHeaders(r *http.Request) error {
	if !slices.Contains(c.headers, "host") {
		return ErrUnsigned
	}
	for name := range r.Header {
		if strings.HasPrefix(name, "X-Amz-") && name != contentHash && !slices.Contains(c.headers, strings.ToLower(name)) {
			return ErrUnsigned
		}
	}
	return nil
}

func (c *Claim) readPayloadKind(r *http.Request, query url.Values) error {
	values := slices.Concat(r.Header.Values(contentHash), query[contentHash])
	if len(values) == 0 && c.Presigned {
		values = []string{unsignedPayload}
	}
	if len(values) != 1 {
		return ErrPayload
	}
	c.payload = values[0]
	switch c.payload {
	case unsignedPayload, signedChunks, signedTrailer, unsignedTrailer:
		return nil
	}
	if sum, err := hex.DecodeString(c.payload); err != nil || len(sum) != sha256.Size {
		return ErrPayload
	}
	return nil
}

func (c *Claim) Query() url.Values {
	return c.query
}

func (c *Claim) Link() string {
	if !c.Presigned {
		return ""
	}
	return hex.EncodeToString(c.signature)
}

func (c *Claim) Verify(r *http.Request, secret string) error {
	key := []byte("AWS4" + secret)
	for _, part := range []string{c.day, c.region, "s3", terminator} {
		key = sign(key, part)
	}
	expected := sign(key, strings.Join([]string{algorithm, c.at, c.scope, hexSHA256(c.canonicalRequest(r))}, "\n"))
	if !hmac.Equal(expected, c.signature) {
		return ErrMismatch
	}
	c.key = key
	return nil
}

func (c *Claim) canonicalRequest(r *http.Request) string {
	path := r.URL.Path
	if path == "" {
		path = "/"
	}
	var out strings.Builder
	out.WriteString(r.Method + "\n" + Escape(path, true) + "\n" + c.canonicalQuery() + "\n")
	for _, name := range c.headers {
		out.WriteString(name + ":" + canonicalHeader(r, name) + "\n")
	}
	out.WriteString("\n" + strings.Join(c.headers, ";") + "\n" + c.payload)
	return out.String()
}

func (c *Claim) canonicalQuery() string {
	type pair struct{ name, value string }
	var pairs []pair
	for name, values := range c.query {
		if c.Presigned && name == "X-Amz-Signature" {
			continue
		}
		for _, value := range values {
			pairs = append(pairs, pair{Escape(name, false), Escape(value, false)})
		}
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		if order := strings.Compare(a.name, b.name); order != 0 {
			return order
		}
		return strings.Compare(a.value, b.value)
	})
	encoded := make([]string, len(pairs))
	for i, p := range pairs {
		encoded[i] = p.name + "=" + p.value
	}
	return strings.Join(encoded, "&")
}

func canonicalHeader(r *http.Request, name string) string {
	values := r.Header.Values(name)
	switch {
	case name == "host":
		values = []string{r.Host}
	case name == "content-length" && len(values) == 0:
		values = []string{strconv.FormatInt(r.ContentLength, 10)}
	}
	collapsed := make([]string, len(values))
	for i, value := range values {
		collapsed[i] = strings.Join(strings.FieldsFunc(value, func(c rune) bool { return c == ' ' }), " ")
	}
	return strings.Join(collapsed, ",")
}

func Escape(value string, keepSlash bool) string {
	const digits = "0123456789ABCDEF"
	var out strings.Builder
	for i := range len(value) {
		b := value[i]
		switch {
		case 'a' <= b && b <= 'z', 'A' <= b && b <= 'Z', '0' <= b && b <= '9',
			b == '-', b == '.', b == '_', b == '~', b == '/' && keepSlash:
			out.WriteByte(b)
		default:
			out.WriteByte('%')
			out.WriteByte(digits[b>>4])
			out.WriteByte(digits[b&15])
		}
	}
	return out.String()
}

func sign(key []byte, message string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(message))
	return mac.Sum(nil)
}

func hexSHA256(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
