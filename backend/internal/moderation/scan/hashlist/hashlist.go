package hashlist

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan"
)

const retryBroken = 10 * time.Second

type digest [32]byte

func compare(a, b digest) int { return bytes.Compare(a[:], b[:]) }

type Scanner struct {
	path string

	mu       sync.Mutex
	modified time.Time
	size     int64
	loaded   time.Time
	digests  []digest
	failure  error
}

func Open(path string) (*Scanner, error) {
	s := &Scanner{path: path}
	_, err := s.current()
	return s, err
}

func (*Scanner) Name() string { return "hash_list" }

func (*Scanner) Finds() string { return scan.KnownHash }

func (s *Scanner) Check(context.Context) (string, error) {
	digests, err := s.current()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d SHA-256 hashes", len(digests)), nil
}

func (s *Scanner) Scan(ctx context.Context, subject *scan.Subject) (*scan.Match, error) {
	digests, err := s.current()
	if err != nil {
		return nil, err
	}
	sum, err := subject.FullSHA256(ctx)
	if err != nil {
		return nil, err
	}
	if _, found := slices.BinarySearchFunc(digests, digest(sum), compare); found {
		return &scan.Match{Category: scan.KnownHash, Label: "SHA-256 match"}, nil
	}
	return nil, nil
}

func (s *Scanner) current() ([]digest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	info, err := os.Stat(s.path)
	if err != nil {
		return nil, fmt.Errorf("find hash list: %w", err)
	}
	unchanged := info.ModTime().Equal(s.modified) && info.Size() == s.size
	if unchanged && (s.failure == nil || time.Since(s.loaded) < retryBroken) {
		return s.digests, s.failure
	}
	s.digests, s.failure = load(s.path)
	s.modified, s.size, s.loaded = info.ModTime(), info.Size(), time.Now()
	return s.digests, s.failure
}

func load(path string) ([]digest, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open hash list: %w", err)
	}
	defer file.Close()
	var digests []digest
	lines := bufio.NewScanner(file)
	for number := 1; lines.Scan(); number++ {
		line := bytes.TrimSpace(lines.Bytes())
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		var sum digest
		if n, err := hex.Decode(sum[:], line[:min(len(line), hex.EncodedLen(len(sum)))]); err != nil || n != len(sum) || len(line) != hex.EncodedLen(n) {
			return nil, fmt.Errorf("line %d of the hash list is not a SHA-256 hash", number)
		}
		digests = append(digests, sum)
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("read hash list: %w", err)
	}
	if len(digests) == 0 {
		return nil, errors.New("the hash list is empty")
	}
	slices.SortFunc(digests, compare)
	return slices.Compact(digests), nil
}
