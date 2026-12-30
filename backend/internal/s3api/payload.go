package s3api

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"io"
	"net/http"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/checksum"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/fault"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const maxXMLBytes = 4 << 20

var errBadDigest = fault.New(http.StatusBadRequest, "BadDigest", "The body does not match the checksum you sent.")

type payload struct {
	io.Reader
	length    int64
	algorithm checksum.Algorithm
	sum       func() []byte
}

func (c *call) payload() (payload, error) {
	body, err := c.claim.Body(c.Request.Request, c.Stream())
	if err != nil {
		return payload{}, err
	}
	p := payload{Reader: body, length: body.Length}
	if encoded := c.Header.Get("Content-Md5"); encoded != "" {
		expected, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || len(expected) != md5.Size {
			return payload{}, fault.New(http.StatusBadRequest, "InvalidDigest", "Content-MD5 is not a base64 MD5 digest.")
		}
		p.Reader = storage.Verify(p.Reader, md5.New(), func() []byte { return expected }, errBadDigest)
	}
	for _, algorithm := range checksum.All {
		value := func() string { return c.Header.Get(algorithm.Header()) }
		if value() == "" && http.CanonicalHeaderKey(c.Header.Get("X-Amz-Trailer")) == algorithm.Header() {
			value = func() string { return body.Trailer.Get(algorithm.Header()) }
		} else if value() == "" {
			continue
		} else if _, ok := algorithm.Decode(value()); !ok {
			return payload{}, fault.BadRequest("The value of " + algorithm.Header() + " is not valid.")
		}
		if p.algorithm != "" {
			return payload{}, fault.BadRequest("Send only one checksum.")
		}
		p.algorithm, p.sum = algorithm, func() []byte {
			sum, _ := algorithm.Decode(value())
			return sum
		}
		p.Reader = storage.Verify(p.Reader, algorithm.New(), p.sum, errBadDigest)
	}
	named := c.Header.Get("X-Amz-Sdk-Checksum-Algorithm")
	if trailer := c.Header.Get("X-Amz-Trailer"); p.algorithm == "" && (named != "" || trailer != "") {
		return payload{}, fault.BadRequest("The announced checksum is missing or uses an algorithm this server does not support.")
	}
	return p, nil
}

func (c *call) upload() (payload, error) {
	p, err := c.payload()
	if err == nil && p.length < 0 {
		return payload{}, fault.New(http.StatusLengthRequired, "MissingContentLength", "You must provide the Content-Length HTTP header.")
	}
	return p, err
}

func (c *call) decode(into any) error {
	p, err := c.payload()
	if err != nil {
		return err
	}
	raw, err := io.ReadAll(io.LimitReader(p, maxXMLBytes+1))
	if _, ok := errors.AsType[*fault.Fault](err); ok {
		return err
	}
	if _, ok := errors.AsType[*problem.Error](err); ok {
		return err
	}
	if err != nil {
		return fault.New(http.StatusBadRequest, "IncompleteBody", "The body ended before all bytes arrived.")
	}
	if len(raw) > maxXMLBytes || xml.Unmarshal(raw, into) != nil {
		return malformedXML()
	}
	return nil
}

func malformedXML() error {
	return fault.New(http.StatusBadRequest, "MalformedXML", "The XML you provided was not well-formed or did not validate against our published schema.")
}
