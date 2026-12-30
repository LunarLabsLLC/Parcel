package filesystem

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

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

func TestAFileIsDeletedOnceNobodyReadsIt(t *testing.T) {
	dir := t.TempDir()
	d := open(t, dir)
	read := func(key string, length int64) io.ReadCloser {
		t.Helper()
		if _, err := d.Size(t.Context(), key); err != nil {
			if _, err := d.Put(t.Context(), key, strings.NewReader("content")); err != nil {
				t.Fatal(err)
			}
		}
		body, err := d.Open(t.Context(), key, 1, length)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { body.Close() })
		return body
	}
	first, second := read("read", storage.ToEnd), read("read", 3)
	for _, body := range []io.ReadCloser{first, second} {
		if err := d.Delete(t.Context(), "read", false); !errors.Is(err, storage.ErrInUse) {
			t.Fatalf("delete while someone reads = %v, want ErrInUse", err)
		}
		body.Close()
	}
	if err := d.Delete(t.Context(), "read", false); err != nil {
		t.Fatal(err)
	}

	cut, linked := read("cut", storage.ToEnd), read("linked", storage.ToEnd)
	backup := filepath.Join(t.TempDir(), "backup")
	if err := os.Link(filepath.Join(dir, objectsDir, "linked"), backup); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"cut", "linked"} {
		if err := d.Delete(t.Context(), key, true); err != nil {
			t.Fatal(err)
		}
	}
	if rest, err := io.ReadAll(cut); !errors.Is(err, storage.ErrGone) || len(rest) != 0 {
		t.Errorf("%q is still on the disk: %v", rest, err)
	}
	if rest, err := io.ReadAll(linked); err != nil || string(rest) != "ontent" {
		t.Errorf("a file with another name = %q %v", rest, err)
	}
	if kept, err := os.ReadFile(backup); err != nil || string(kept) != "content" {
		t.Errorf("the other name = %q %v", kept, err)
	}
	for _, key := range []string{"read", "cut", "linked"} {
		if _, err := d.Open(t.Context(), key, 0, storage.ToEnd); !errors.Is(err, storage.ErrNotFound) {
			t.Errorf("open %s after its deletion = %v, want ErrNotFound", key, err)
		}
	}
}

func TestOpeningWaitsForADeletion(t *testing.T) {
	dir := t.TempDir()
	d := open(t, dir)
	for name, tc := range map[string]struct {
		meanwhile func() error
		want      error
	}{
		"deleted": {func() error { return os.Remove(filepath.Join(dir, objectsDir, "deleted")) }, storage.ErrNotFound},
		"kept":    {func() error { return nil }, nil},
	} {
		if _, err := d.Put(t.Context(), name, strings.NewReader("content")); err != nil {
			t.Fatal(err)
		}
		deletion, err := os.Open(filepath.Join(dir, objectsDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := syscall.Flock(int(deletion.Fd()), syscall.LOCK_EX); err != nil {
			t.Fatal(err)
		}
		opened := make(chan error)
		go func() {
			body, err := d.Open(t.Context(), name, 0, storage.ToEnd)
			if err == nil {
				body.Close()
			}
			opened <- err
		}()
		select {
		case err := <-opened:
			t.Errorf("%s: opened during the deletion: %v", name, err)
			continue
		case <-time.After(100 * time.Millisecond):
		}
		if err := tc.meanwhile(); err != nil {
			t.Fatal(err)
		}
		deletion.Close()
		if err := <-opened; !errors.Is(err, tc.want) {
			t.Errorf("%s: open = %v, want %v", name, err, tc.want)
		}
	}
}

func TestTemporaryFilesOfACrashAreDeleted(t *testing.T) {
	dir := t.TempDir()
	d := open(t, dir)
	written := func(name string, ago time.Duration) {
		t.Helper()
		if err := os.Chtimes(filepath.Join(dir, tempDir, name), time.Time{}, time.Now().Add(-ago)); err != nil {
			t.Fatal(err)
		}
	}
	left := func() []string {
		t.Helper()
		found, err := filepath.Glob(filepath.Join(dir, tempDir, "*"))
		if err != nil {
			t.Fatal(err)
		}
		for i := range found {
			found[i] = filepath.Base(found[i])
		}
		return found
	}
	body, arriving := io.Pipe()
	done := make(chan error)
	go func() {
		_, err := d.Put(t.Context(), "arriving", body)
		done <- err
	}()
	if _, err := arriving.Write([]byte("first ")); err != nil {
		t.Fatal(err)
	}
	upload := left()
	if len(upload) != 1 {
		t.Fatalf("temporary files = %q", upload)
	}
	written(upload[0], 2*abandonedAfter)
	for name, ago := range map[string]time.Duration{"fresh": 0, "quiet": abandonedAfter - time.Minute, "abandoned": abandonedAfter + time.Minute} {
		if err := os.WriteFile(filepath.Join(dir, tempDir, name), []byte("half"), 0o600); err != nil {
			t.Fatal(err)
		}
		written(name, ago)
	}
	if err := d.DeleteTemporary(t.Context()); err != nil {
		t.Fatal(err)
	}
	want := append([]string{"fresh", "quiet"}, upload...)
	slices.Sort(want)
	if got := left(); !slices.Equal(got, want) {
		t.Errorf("after the maintenance = %q, want %q", got, want)
	}
	open(t, dir)
	if got := left(); !slices.Equal(got, upload) {
		t.Errorf("after a start = %q, want %q", got, upload)
	}

	if _, err := arriving.Write([]byte("last")); err != nil {
		t.Fatal(err)
	}
	arriving.Close()
	if err := <-done; err != nil {
		t.Errorf("an upload that was arriving meanwhile: %v", err)
	}
	if size, err := d.Size(t.Context(), "arriving"); err != nil || size != int64(len("first last")) || len(left()) != 0 {
		t.Errorf("size = %d %v, left = %q", size, err, left())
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

func (d *Driver) leftovers(t *testing.T) []string {
	t.Helper()
	var left []string
	for _, dir := range []string{multipartDir, tempDir} {
		entries, err := fs.ReadDir(d.root.FS(), dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			left = append(left, entry.Name())
		}
	}
	return left
}

type atTheEnd func()

func (f atTheEnd) Read([]byte) (int, error) {
	f()
	return 0, io.EOF
}

func TestALatePartIsRefused(t *testing.T) {
	d := open(t, t.TempDir())
	for name, end := range map[string]func(id string, part storage.Part) error{
		"complete": func(id string, part storage.Part) error {
			return d.CompleteMultipart(t.Context(), "object", id, []storage.Part{part})
		},
		"abort": func(id string, _ storage.Part) error { return d.AbortMultipart(t.Context(), "object", id) },
	} {
		id, err := d.CreateMultipart(t.Context(), "object")
		if err != nil {
			t.Fatal(err)
		}
		part, _, err := d.PutPart(t.Context(), "object", id, 1, strings.NewReader("first"))
		if err != nil {
			t.Fatal(err)
		}
		late := io.MultiReader(strings.NewReader("late"), atTheEnd(func() {
			if err := end(id, part); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}))
		if _, _, err := d.PutPart(t.Context(), "object", id, 2, late); !errors.Is(err, storage.ErrInvalidUpload) {
			t.Errorf("%s: a late part = %v, want ErrInvalidUpload", name, err)
		}
		if left := d.leftovers(t); len(left) != 0 {
			t.Errorf("%s: %q stays on the disk", name, left)
		}
	}
}

func TestARepeatedCompletionRemovesTheParts(t *testing.T) {
	d := open(t, t.TempDir())
	id, err := d.CreateMultipart(t.Context(), "object")
	if err != nil {
		t.Fatal(err)
	}
	part, _, err := d.PutPart(t.Context(), "object", id, 1, strings.NewReader("content"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Put(t.Context(), "object", strings.NewReader("content")); err != nil {
		t.Fatal(err)
	}
	if err := d.CompleteMultipart(t.Context(), "object", id, []storage.Part{part}); !errors.Is(err, storage.ErrInvalidUpload) {
		t.Errorf("a repeated completion = %v, want ErrInvalidUpload", err)
	}
	if left := d.leftovers(t); len(left) != 0 {
		t.Errorf("%q stays on the disk", left)
	}
}

func TestAnInterruptedRemovalIsFinishedLater(t *testing.T) {
	d := open(t, t.TempDir())
	id, err := d.CreateMultipart(t.Context(), "object")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.PutPart(t.Context(), "object", id, 1, strings.NewReader("content")); err != nil {
		t.Fatal(err)
	}
	if err := d.endUpload(id); err != nil {
		t.Fatal(err)
	}
	if err := d.AbortMultipart(t.Context(), "object", id); err != nil {
		t.Error(err)
	}
	if left := d.leftovers(t); len(left) != 0 {
		t.Errorf("%q stays on the disk", left)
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
