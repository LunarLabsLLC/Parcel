package sigv4

import (
	"bufio"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const trailerSignature = "x-amz-trailer-signature"

type Body struct {
	io.Reader
	Length  int64
	Trailer http.Header
}

func (c *Claim) Body(r *http.Request, source io.Reader) (Body, error) {
	if c.key == nil {
		return Body{}, errors.New("body requested before the signature was verified")
	}
	body := Body{Reader: source, Length: r.ContentLength}
	switch c.payload {
	case unsignedPayload:
		return body, nil
	case signedChunks, signedTrailer, unsignedTrailer:
	default:
		expected, err := hex.DecodeString(c.payload)
		if err != nil {
			return Body{}, ErrPayload
		}
		body.Reader = storage.Verify(source, sha256.New(), func() []byte { return expected }, ErrContentHash)
		return body, nil
	}
	length, err := strconv.ParseInt(r.Header.Get("X-Amz-Decoded-Content-Length"), 10, 64)
	if err != nil || length < 0 {
		return Body{}, ErrLength
	}
	chunks := &chunkReader{source: bufio.NewReader(source), expected: length, trailer: http.Header{}}
	if c.payload != unsignedTrailer {
		chunks.signer = c
		chunks.previous = hex.EncodeToString(c.signature)
		chunks.hash = sha256.New()
	}
	if c.payload != signedChunks {
		chunks.trailerName = strings.ToLower(strings.TrimSpace(r.Header.Get("X-Amz-Trailer")))
		if !strings.HasPrefix(chunks.trailerName, "x-amz-checksum-") {
			return Body{}, ErrTrailer
		}
	}
	return Body{Reader: chunks, Length: length, Trailer: chunks.trailer}, nil
}

type chunkReader struct {
	source      *bufio.Reader
	signer      *Claim
	previous    string
	signature   string
	hash        hash.Hash
	remaining   int64
	received    int64
	expected    int64
	trailerName string
	trailer     http.Header
	failure     error
}

func (c *chunkReader) Read(p []byte) (int, error) {
	if c.failure != nil || len(p) == 0 {
		return 0, c.failure
	}
	if c.remaining == 0 {
		if c.failure = c.startChunk(); c.failure != nil {
			return 0, c.failure
		}
	}
	n, err := c.source.Read(p[:min(int64(len(p)), c.remaining)])
	c.remaining -= int64(n)
	c.received += int64(n)
	if c.hash != nil {
		c.hash.Write(p[:n])
	}
	if errors.Is(err, io.EOF) {
		err = ErrIncomplete
	}
	if err == nil && c.remaining == 0 {
		err = c.endChunk()
	}
	c.failure = err
	return n, err
}

func (c *chunkReader) startChunk() error {
	line, err := c.line()
	if err != nil {
		return err
	}
	size, extension, signed := strings.Cut(line, ";")
	if signed != (c.signer != nil) {
		return ErrChunk
	}
	if signed {
		var found bool
		if c.signature, found = strings.CutPrefix(extension, "chunk-signature="); !found {
			return ErrChunk
		}
	}
	length, err := strconv.ParseUint(size, 16, 62)
	if err != nil {
		return ErrChunk
	}
	c.remaining = int64(length)
	if c.remaining > c.expected-c.received {
		return ErrIncomplete
	}
	if c.remaining > 0 {
		return nil
	}
	return c.finish()
}

func (c *chunkReader) endChunk() error {
	if line, err := c.line(); err != nil || line != "" {
		return errors.Join(err, ErrChunk)
	}
	return c.verifyChunk()
}

func (c *chunkReader) verifyChunk() error {
	if c.signer == nil {
		return nil
	}
	digest := hex.EncodeToString(c.hash.Sum(nil))
	c.hash.Reset()
	return c.verify("-PAYLOAD", c.signature, hexSHA256("")+"\n"+digest)
}

func (c *chunkReader) verify(kind, signature, content string) error {
	expected := hex.EncodeToString(sign(c.signer.key, strings.Join([]string{algorithm + kind, c.signer.at, c.signer.scope, c.previous, content}, "\n")))
	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return ErrMismatch
	}
	c.previous = expected
	return nil
}

func (c *chunkReader) finish() error {
	if err := c.verifyChunk(); err != nil {
		return err
	}
	if c.received != c.expected {
		return ErrIncomplete
	}
	if err := c.readTrailer(); err != nil {
		return err
	}
	if _, err := c.source.ReadByte(); err == nil {
		return ErrChunk
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return io.EOF
}

func (c *chunkReader) readTrailer() error {
	signature := ""
	for {
		line, err := c.line()
		if err != nil {
			return err
		}
		if line == "" {
			break
		}
		name, value, _ := strings.Cut(line, ":")
		name, value = strings.ToLower(strings.TrimSpace(name)), strings.TrimSpace(value)
		switch {
		case name == trailerSignature && c.signer != nil && signature == "":
			signature = value
		case name == c.trailerName && c.trailer.Get(name) == "" && value != "" && signature == "":
			c.trailer.Set(name, value)
		default:
			return ErrTrailer
		}
	}
	if c.trailerName == "" {
		return nil
	}
	value := c.trailer.Get(c.trailerName)
	if value == "" {
		return ErrTrailer
	}
	if c.signer == nil {
		return nil
	}
	return c.verify("-TRAILER", signature, hexSHA256(c.trailerName+":"+value+"\n"))
}

func (c *chunkReader) line() (string, error) {
	raw, err := c.source.ReadSlice('\n')
	switch {
	case errors.Is(err, bufio.ErrBufferFull):
		return "", ErrChunk
	case errors.Is(err, io.EOF):
		return "", ErrIncomplete
	case err != nil:
		return "", err
	}
	return strings.TrimSuffix(string(raw[:len(raw)-1]), "\r"), nil
}
