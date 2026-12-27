package clamav

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan"
)

const (
	chunkBytes    = 64 << 10
	maxReplyBytes = 4 << 10
	dialTimeout   = 5 * time.Second
	checkTimeout  = 5 * time.Second

	limitLabel = "Heuristics.Limits.Exceeded"
)

type Scanner struct {
	address  string
	maxBytes int64
}

func New(address string, maxBytes int64) *Scanner {
	return &Scanner{address: address, maxBytes: maxBytes}
}

func (*Scanner) Name() string { return "clamav" }

func (*Scanner) Finds() string { return scan.Malware }

func (s *Scanner) Check(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	return s.exchange(ctx, "zVERSION\x00", nil)
}

func (s *Scanner) Scan(ctx context.Context, subject *scan.Subject) (*scan.Match, error) {
	if subject.Size > s.maxBytes {
		return nil, scan.ErrTooLarge
	}
	body, err := subject.Open(ctx)
	if err != nil {
		return nil, fmt.Errorf("open file to scan it: %w", err)
	}
	defer body.Close()
	reply, err := s.exchange(ctx, "zINSTREAM\x00", body)
	if err != nil {
		return nil, err
	}
	verdict := strings.TrimPrefix(reply, "stream: ")
	label, found := strings.CutSuffix(verdict, " FOUND")
	switch {
	case verdict == "OK":
		return nil, nil
	case strings.HasPrefix(reply, "INSTREAM size limit exceeded"), found && strings.HasPrefix(label, limitLabel):
		return nil, scan.ErrTooLarge
	case found:
		return &scan.Match{Category: scan.Malware, Label: label}, nil
	}
	return nil, fmt.Errorf("clamd answered %q", reply)
}

func (s *Scanner) exchange(ctx context.Context, command string, body io.Reader) (string, error) {
	conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, "tcp", s.address)
	if err != nil {
		return "", fmt.Errorf("reach clamd: %w", err)
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()
	sent := send(conn, command, body)
	if _, failed := errors.AsType[*readError](sent); failed {
		return "", sent
	}
	raw, err := io.ReadAll(io.LimitReader(conn, maxReplyBytes))
	if reply := strings.TrimSpace(string(bytes.Trim(raw, "\x00"))); reply != "" {
		return reply, nil
	}
	if err := errors.Join(ctx.Err(), sent, err); err != nil {
		return "", fmt.Errorf("talk to clamd: %w", err)
	}
	return "", errors.New("clamd closed the connection without an answer")
}

type readError struct{ error }

func (e *readError) Unwrap() error { return e.error }

func send(conn net.Conn, command string, body io.Reader) error {
	if _, err := io.WriteString(conn, command); err != nil || body == nil {
		return err
	}
	frame := make([]byte, 4+chunkBytes)
	for {
		n, err := body.Read(frame[4:])
		if err != nil && err != io.EOF {
			return &readError{fmt.Errorf("read file to scan it: %w", err)}
		}
		if n > 0 {
			binary.BigEndian.PutUint32(frame, uint32(n))
			if _, err := conn.Write(frame[:4+n]); err != nil {
				return err
			}
		}
		if err == io.EOF {
			_, err := conn.Write([]byte{0, 0, 0, 0})
			return err
		}
	}
}
