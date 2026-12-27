package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"hash"
	"io"
)

type SeekableObject struct {
	ctx       context.Context
	driver    Driver
	key       string
	size      int64
	readEnd   int64
	offset    int64
	windowEnd int64
	body      io.ReadCloser
	failure   error
}

func NewSeekableObject(ctx context.Context, driver Driver, key string, size, readEnd int64) *SeekableObject {
	if readEnd <= 0 || readEnd > size {
		readEnd = size
	}
	return &SeekableObject{ctx: ctx, driver: driver, key: key, size: size, readEnd: readEnd}
}

func (o *SeekableObject) Read(p []byte) (int, error) {
	n, err := o.read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		o.failure = err
	}
	return n, err
}

func (o *SeekableObject) Failure() error {
	return o.failure
}

func (o *SeekableObject) read(p []byte) (int, error) {
	if o.offset >= o.size {
		return 0, io.EOF
	}
	if o.body == nil {
		o.windowEnd = o.readEnd
		if o.offset >= o.readEnd {
			o.windowEnd = o.size
		}
		body, err := o.driver.Open(o.ctx, o.key, o.offset, o.windowEnd-o.offset)
		if err != nil {
			return 0, err
		}
		o.body = body
	}
	n, err := o.body.Read(p)
	o.offset += int64(n)
	if err != io.EOF {
		return n, err
	}
	if o.offset < o.windowEnd {
		return n, io.ErrUnexpectedEOF
	}
	return n, o.Close()
}

func (o *SeekableObject) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += o.offset
	case io.SeekEnd:
		offset += o.size
	}
	if offset < 0 {
		return 0, errors.New("seek before start of object")
	}
	if offset != o.offset {
		if err := o.Close(); err != nil {
			return 0, err
		}
		o.offset = offset
	}
	return offset, nil
}

func (o *SeekableObject) Close() error {
	if o.body == nil {
		return nil
	}
	err := o.body.Close()
	o.body = nil
	return err
}

type verifyingReader struct {
	source   io.Reader
	hash     hash.Hash
	expected func() []byte
	mismatch error
}

func Verify(r io.Reader, h hash.Hash, expected func() []byte, mismatch error) io.Reader {
	return &verifyingReader{source: r, hash: h, expected: expected, mismatch: mismatch}
}

func VerifySHA256(r io.Reader, expected []byte) io.Reader {
	if expected == nil {
		return r
	}
	return Verify(r, sha256.New(), func() []byte { return expected }, ErrChecksumMismatch)
}

func (v *verifyingReader) Read(p []byte) (int, error) {
	n, err := v.source.Read(p)
	v.hash.Write(p[:n])
	if err == io.EOF && !bytes.Equal(v.hash.Sum(nil), v.expected()) {
		return n, v.mismatch
	}
	return n, err
}

func CopyHashed(ctx context.Context, dst io.Writer, src io.Reader) (Written, error) {
	hasher := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, hasher), contextReader{ctx, src})
	if err != nil {
		return Written{}, err
	}
	return Written{Size: n, SHA256: [32]byte(hasher.Sum(nil))}, nil
}

type contextReader struct {
	ctx    context.Context
	source io.Reader
}

func (c contextReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.source.Read(p)
}
