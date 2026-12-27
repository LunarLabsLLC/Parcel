package clamav_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/clamav"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/clamav/clamavtest"
)

const limit = 1 << 20

func subject(content string) *scan.Subject {
	return &scan.Subject{Size: int64(len(content)), Open: func(context.Context) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(content)), nil
	}}
}

func TestVerdicts(t *testing.T) {
	t.Parallel()
	large := strings.Repeat("0123456789abcdef", 12<<10)
	for name, tc := range map[string]struct {
		content, reply, label string
		tooLarge, fails       bool
	}{
		"clean":            {content: "hello"},
		"empty":            {content: ""},
		"several chunks":   {content: large},
		"marker at end":    {content: large + clamavtest.Marker, label: "Parcel.Synthetic"},
		"stream limit":     {content: "x", reply: "INSTREAM size limit exceeded. ERROR", tooLarge: true},
		"scan limit":       {content: "x", reply: "stream: Heuristics.Limits.Exceeded.MaxFileSize FOUND", tooLarge: true},
		"over own limit":   {content: strings.Repeat("x", limit+1), tooLarge: true},
		"unexpected error": {content: "x", reply: "stream: Can't allocate memory ERROR", fails: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fake := clamavtest.Start(t)
			if tc.reply != "" {
				fake.Reply.Store(tc.reply)
			}
			match, err := clamav.New(fake.Addr, limit).Scan(t.Context(), subject(tc.content))
			switch {
			case errors.Is(err, scan.ErrTooLarge) != tc.tooLarge, !tc.tooLarge && (err != nil) != tc.fails:
				t.Fatalf("error = %v", err)
			case (match != nil) != (tc.label != ""), match != nil && (match.Label != tc.label || match.Category != scan.Malware):
				t.Errorf("match = %+v, want label %q", match, tc.label)
			}
		})
	}
}

func TestOutageIsNeverClean(t *testing.T) {
	t.Parallel()
	fake := clamavtest.Start(t)
	fake.Down.Store(true)
	for name, address := range map[string]string{"closes at once": fake.Addr, "nothing listens": "127.0.0.1:1"} {
		scanner := clamav.New(address, limit)
		if match, err := scanner.Scan(t.Context(), subject("hello")); err == nil || match != nil {
			t.Errorf("%s: scan = %v, %v", name, match, err)
		}
		if _, err := scanner.Check(t.Context()); err == nil {
			t.Errorf("%s: check passed", name)
		}
	}
}

func TestUnreadableFileIsNeverClean(t *testing.T) {
	t.Parallel()
	broken := errors.New("disk is gone")
	unreadable := &scan.Subject{Size: 10, Open: func(context.Context) (io.ReadCloser, error) {
		return io.NopCloser(io.MultiReader(strings.NewReader("hello"), iotest.ErrReader(broken))), nil
	}}
	if match, err := clamav.New(clamavtest.Start(t).Addr, limit).Scan(t.Context(), unreadable); !errors.Is(err, broken) || match != nil {
		t.Errorf("scan = %v, %v", match, err)
	}
}

func TestRealClamd(t *testing.T) {
	t.Parallel()
	scanner := clamav.New(clamavtest.Address(t), 100<<20)
	if version, err := scanner.Check(t.Context()); err != nil || !strings.HasPrefix(version, "ClamAV") {
		t.Fatalf("version = %q, %v", version, err)
	}
	if match, err := scanner.Scan(t.Context(), subject("just text")); err != nil || match != nil {
		t.Errorf("clean file = %+v, %v", match, err)
	}
	match, err := scanner.Scan(t.Context(), subject(clamavtest.EICAR()))
	if err != nil || match == nil || match.Category != scan.Malware || !strings.Contains(strings.ToLower(match.Label), "eicar") {
		t.Errorf("EICAR = %+v, %v", match, err)
	}
	for name, size := range map[string]int{"over MaxFileSize": 3 << 20, "over StreamMaxLength": 9 << 20} {
		if match, err := scanner.Scan(t.Context(), subject(strings.Repeat("large text file ", size/16))); !errors.Is(err, scan.ErrTooLarge) {
			t.Errorf("%s = %+v, %v", name, match, err)
		}
	}
}
