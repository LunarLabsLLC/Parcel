package scan

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
)

const (
	KnownHash = "known_hash"
	Malware   = "malware"
)

var ErrTooLarge = errors.New("file is too large or too deeply nested to scan")

type Subject struct {
	Size   int64
	SHA256 []byte
	Open   func(ctx context.Context) (io.ReadCloser, error)
}

func (s *Subject) FullSHA256(ctx context.Context) ([]byte, error) {
	if s.SHA256 != nil {
		return s.SHA256, nil
	}
	body, err := s.Open(ctx)
	if err != nil {
		return nil, fmt.Errorf("open file to hash it: %w", err)
	}
	defer body.Close()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, body); err != nil {
		return nil, fmt.Errorf("hash file: %w", err)
	}
	s.SHA256 = hasher.Sum(nil)
	return s.SHA256, nil
}

type Match struct {
	Category string
	Label    string
}

type Scanner interface {
	Name() string
	Finds() string
	Scan(ctx context.Context, subject *Subject) (*Match, error)
	Check(ctx context.Context) (detail string, err error)
}
