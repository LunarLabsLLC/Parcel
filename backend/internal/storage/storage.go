package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrNotFound         = errors.New("stored object not found")
	ErrInvalidKey       = errors.New("invalid storage key")
	ErrInvalidUpload    = errors.New("invalid multipart upload")
	ErrChecksumMismatch = errors.New("content does not match the expected checksum")
	ErrNoSpace          = errors.New("storage backend is full")
	ErrInUse            = errors.New("stored object is being read")
	ErrGone             = errors.New("stored object was deleted while it was read")
	ErrPartStays        = errors.New("a part stays stored until it is replaced or its upload ends")
)

type Written struct {
	Size   int64
	SHA256 [32]byte
}

type Part struct {
	Number int
	ETag   string
}

type Driver interface {
	Put(ctx context.Context, key string, r io.Reader) (Written, error)
	Open(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error)
	Size(ctx context.Context, key string) (int64, error)
	Delete(ctx context.Context, key string, cutReaders bool) error

	CreateMultipart(ctx context.Context, key string) (uploadID string, err error)
	PutPart(ctx context.Context, key, uploadID string, number int, r io.Reader) (Part, Written, error)
	DeletePart(ctx context.Context, key, uploadID string, part Part) error
	CompleteMultipart(ctx context.Context, key, uploadID string, parts []Part) error
	AbortMultipart(ctx context.Context, key, uploadID string) error

	DeleteTemporary(ctx context.Context) error
	Check(ctx context.Context) error
}

const ToEnd int64 = -1

const maxKeyBytes = 1024

func ValidateKey(key string) error {
	if key == "" || len(key) > maxKeyBytes || !utf8.ValidString(key) {
		return ErrInvalidKey
	}
	for _, r := range key {
		if unicode.IsControl(r) || r == '\\' {
			return ErrInvalidKey
		}
	}
	for segment := range strings.SplitSeq(key, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return ErrInvalidKey
		}
	}
	return nil
}
