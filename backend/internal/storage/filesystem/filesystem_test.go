package filesystem

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/storagetest"
)

func TestConformance(t *testing.T) {
	storagetest.Run(t, open(t, t.TempDir()))
}

func TestSymlinkCannotEscapeRoot(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	d := open(t, dir)
	secret := filepath.Join(outside, "secret")
	if err := os.WriteFile(secret, []byte("host file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, objectsDir, "link")); err != nil {
		t.Fatal(err)
	}
	if body, err := d.Open(t.Context(), "link/secret", 0, storage.ToEnd); err == nil {
		body.Close()
		t.Error("read a file outside the storage root through a symlink")
	}
	if _, err := d.Put(t.Context(), "link/planted", strings.NewReader("x")); err == nil {
		t.Error("wrote a file outside the storage root through a symlink")
	}
	if _, err := os.Stat(filepath.Join(outside, "planted")); err == nil {
		t.Error("planted file exists outside the storage root")
	}
}

func TestFailedWritesLeaveNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	d := open(t, dir)
	if _, err := d.Put(t.Context(), "k", storage.VerifySHA256(strings.NewReader("x"), make([]byte, 32))); err == nil {
		t.Fatal("expected a checksum error")
	}
	entries, err := os.ReadDir(filepath.Join(dir, tempDir))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("%d temp files left behind", len(entries))
	}
}

func TestOneCompletionWins(t *testing.T) {
	d := open(t, t.TempDir())
	contents := []string{strings.Repeat("large", 1<<20), "s"}
	for round := range 40 {
		key := fmt.Sprintf("object-%d", round)
		id, err := d.CreateMultipart(t.Context(), key)
		if err != nil {
			t.Fatal(err)
		}
		var group sync.WaitGroup
		results := make([]error, len(contents))
		parts := make([]storage.Part, len(contents))
		for i, content := range contents {
			if parts[i], _, err = d.PutPart(t.Context(), key, id, i+1, strings.NewReader(content)); err != nil {
				t.Fatal(err)
			}
		}
		for i := range contents {
			group.Go(func() { results[i] = d.CompleteMultipart(t.Context(), key, id, parts[i:i+1]) })
		}
		group.Wait()
		if (results[0] == nil) == (results[1] == nil) {
			t.Fatalf("round %d: %v", round, results)
		}
		winner := slices.Index(results, nil)
		if !errors.Is(results[1-winner], storage.ErrInvalidUpload) {
			t.Errorf("round %d: the other completion = %v", round, results[1-winner])
		}
		if size, err := d.Size(t.Context(), key); err != nil || size != int64(len(contents[winner])) {
			t.Fatalf("round %d: %d bytes stored, completion %d won: %v", round, size, winner, err)
		}
	}
}

func open(t *testing.T, dir string) *Driver {
	t.Helper()
	d, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}
