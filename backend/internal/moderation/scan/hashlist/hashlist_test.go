package hashlist_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/hashlist"
)

func hash(content string) string {
	digest := sha256.Sum256([]byte(content))
	return hex.EncodeToString(digest[:])
}

func subject(content string) *scan.Subject {
	return &scan.Subject{Size: int64(len(content)), Open: func(context.Context) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(content)), nil
	}}
}

func write(t *testing.T, path, content string, at time.Time) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

func TestMatchesAndReloads(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "list.txt")
	now := time.Now()
	write(t, path, "# synthetic\n\n"+hash("one")+"\r\n"+strings.ToUpper(hash("two"))+"\n"+hash("one"), now)
	list, err := hashlist.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if detail, err := list.Check(t.Context()); err != nil || detail != "2 SHA-256 hashes" {
		t.Errorf("check = %q, %v", detail, err)
	}
	expect := func(content string, listed bool) {
		t.Helper()
		match, err := list.Scan(t.Context(), subject(content))
		if err != nil || (match != nil) != listed || (match != nil && match.Category != scan.KnownHash) {
			t.Errorf("%s = %+v, %v; want listed %v", content, match, err, listed)
		}
	}
	expect("one", true)
	expect("two", true)
	expect("three", false)

	write(t, path, hash("three"), now.Add(time.Minute))
	expect("one", false)
	expect("three", true)

	write(t, path, "not a hash", now.Add(2*time.Minute))
	if match, err := list.Scan(t.Context(), subject("three")); err == nil || match != nil {
		t.Errorf("a broken list answered %+v, %v", match, err)
	}
	if _, err := list.Check(t.Context()); err == nil {
		t.Error("a broken list passes the check")
	}
	write(t, path, hash("one"), now.Add(3*time.Minute))
	expect("one", true)
}

func TestRefusesBrokenLists(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := hashlist.Open(filepath.Join(dir, "missing")); err == nil {
		t.Error("a missing list was accepted")
	}
	for name, content := range map[string]string{
		"empty": "", "only notes": "# nothing\n", "md5": strings.Repeat("a", 32), "too long": hash("x") + "00",
		"other columns": hash("x") + ",category", "not hex": strings.Repeat("g", 64),
	} {
		path := filepath.Join(dir, "list")
		write(t, path, content, time.Now())
		_, err := hashlist.Open(path)
		if err == nil {
			t.Errorf("%s was accepted", name)
		} else if content != "" && strings.Contains(err.Error(), strings.TrimSpace(content)) {
			t.Errorf("%s: the error repeats the list: %v", name, err)
		}
	}
}
