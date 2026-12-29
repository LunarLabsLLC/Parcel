package storagetest

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const partSize = 5 << 20

func Run(t *testing.T, d storage.Driver) {
	prefix := "conformance/" + rand.Text() + "/"

	t.Run("put, size, open, delete", func(t *testing.T) {
		ctx := t.Context()
		key := prefix + "deep/er/object with spaces+ünïcode"
		body := random(t, 300_000)
		written, err := d.Put(ctx, key, bytes.NewReader(body))
		must(t, err)
		if written.Size != int64(len(body)) || written.SHA256 != sha256.Sum256(body) {
			t.Fatalf("put reported size %d and a wrong digest or size", written.Size)
		}
		size, err := d.Size(ctx, key)
		must(t, err)
		if size != int64(len(body)) {
			t.Fatalf("size = %d, want %d", size, len(body))
		}
		expect(t, d, key, 0, storage.ToEnd, body)
		expect(t, d, key, 0, 1, body[:1])
		expect(t, d, key, 1000, 5000, body[1000:6000])
		expect(t, d, key, 299_000, storage.ToEnd, body[299_000:])
		must(t, d.Delete(ctx, key, false))
		must(t, d.Delete(ctx, key, true))
		if _, err := d.Size(ctx, key); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("size after delete: %v, want ErrNotFound", err)
		}
		for _, length := range []int64{storage.ToEnd, 1} {
			if _, err := d.Open(ctx, key, 0, length); !errors.Is(err, storage.ErrNotFound) {
				t.Fatalf("open %d bytes after delete: %v, want ErrNotFound", length, err)
			}
		}
	})

	t.Run("empty object", func(t *testing.T) {
		key := prefix + "empty"
		written, err := d.Put(t.Context(), key, strings.NewReader(""))
		must(t, err)
		if written.Size != 0 {
			t.Fatalf("size = %d", written.Size)
		}
		expect(t, d, key, 0, storage.ToEnd, nil)
	})

	t.Run("overwrite replaces content", func(t *testing.T) {
		key := prefix + "overwrite"
		_, err := d.Put(t.Context(), key, strings.NewReader("a longer first version"))
		must(t, err)
		_, err = d.Put(t.Context(), key, strings.NewReader("second"))
		must(t, err)
		expect(t, d, key, 0, storage.ToEnd, []byte("second"))
	})

	t.Run("failed upload stores nothing and keeps the old content", func(t *testing.T) {
		key := prefix + "atomic"
		_, err := d.Put(t.Context(), key, strings.NewReader("original"))
		must(t, err)
		broken := io.MultiReader(strings.NewReader("partial"), iotest.ErrReader(errors.New("connection lost")))
		if _, err := d.Put(t.Context(), key, broken); err == nil {
			t.Fatal("put accepted a broken body")
		}
		wrong := storage.VerifySHA256(strings.NewReader("tampered"), make([]byte, 32))
		if _, err := d.Put(t.Context(), key, wrong); !errors.Is(err, storage.ErrChecksumMismatch) {
			t.Fatalf("put with wrong checksum: %v, want ErrChecksumMismatch", err)
		}
		expect(t, d, key, 0, storage.ToEnd, []byte("original"))
	})

	t.Run("unsafe keys are rejected", func(t *testing.T) {
		for _, key := range []string{"", "/etc/passwd", "../escape", "a/../../b", "a/./b", "a//b", "a/", "nul\x00", `win\path`, "\xff\xfe", strings.Repeat("k", 1025)} {
			if _, err := d.Put(t.Context(), key, strings.NewReader("x")); !errors.Is(err, storage.ErrInvalidKey) {
				t.Errorf("put %q: %v, want ErrInvalidKey", key, err)
			}
			if _, err := d.Open(t.Context(), key, 0, storage.ToEnd); !errors.Is(err, storage.ErrInvalidKey) {
				t.Errorf("open %q: %v, want ErrInvalidKey", key, err)
			}
			if err := d.Delete(t.Context(), key, false); !errors.Is(err, storage.ErrInvalidKey) {
				t.Errorf("delete %q: %v, want ErrInvalidKey", key, err)
			}
		}
	})

	t.Run("multipart", func(t *testing.T) {
		ctx := t.Context()
		key := prefix + "multipart"
		first, second, last := random(t, partSize), random(t, partSize), []byte("tail")
		id, err := d.CreateMultipart(ctx, key)
		must(t, err)
		parts := make([]storage.Part, 3)
		var replaced storage.Part
		for _, upload := range []struct {
			number int
			body   []byte
		}{{3, last}, {1, random(t, partSize)}, {2, second}, {1, first}} {
			part, written, err := d.PutPart(ctx, key, id, upload.number, bytes.NewReader(upload.body))
			must(t, err)
			if written.SHA256 != sha256.Sum256(upload.body) {
				t.Fatalf("part %d digest is wrong", upload.number)
			}
			if upload.number == 1 {
				replaced = parts[0]
			}
			parts[upload.number-1] = part
		}
		for range 2 {
			if err := d.DeletePart(ctx, key, id, replaced); err != nil && !errors.Is(err, storage.ErrPartStays) {
				t.Fatal(err)
			}
		}
		if _, err := d.Size(ctx, key); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("object is visible before completion: %v", err)
		}
		must(t, d.CompleteMultipart(ctx, key, id, parts))
		expect(t, d, key, 0, storage.ToEnd, bytes.Join([][]byte{first, second, last}, nil))
		if err := d.CompleteMultipart(ctx, key, id, parts[2:]); !errors.Is(err, storage.ErrInvalidUpload) {
			t.Fatalf("second completion: %v, want ErrInvalidUpload", err)
		}
		must(t, d.AbortMultipart(ctx, key, id))
		expect(t, d, key, 2*partSize, storage.ToEnd, last)
	})

	t.Run("abort discards parts", func(t *testing.T) {
		ctx := t.Context()
		key := prefix + "aborted"
		id, err := d.CreateMultipart(ctx, key)
		must(t, err)
		part, _, err := d.PutPart(ctx, key, id, 1, strings.NewReader("x"))
		must(t, err)
		must(t, d.AbortMultipart(ctx, key, id))
		must(t, d.AbortMultipart(ctx, key, id))
		if err := d.CompleteMultipart(ctx, key, id, []storage.Part{part}); err == nil {
			t.Fatal("completed an aborted upload")
		}
		if _, err := d.Size(ctx, key); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("aborted upload left an object: %v", err)
		}
	})

	t.Run("canceled context stops a write", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := d.Put(ctx, prefix+"canceled", strings.NewReader("x")); err == nil {
			t.Fatal("put ignored a canceled context")
		}
	})

	t.Run("check", func(t *testing.T) { must(t, d.Check(t.Context())) })
}

func expect(t *testing.T, d storage.Driver, key string, offset, length int64, want []byte) {
	t.Helper()
	body, err := d.Open(t.Context(), key, offset, length)
	must(t, err)
	defer body.Close()
	got, err := io.ReadAll(body)
	must(t, err)
	if !bytes.Equal(got, want) {
		t.Fatalf("read %d bytes at offset %d, want %d matching bytes", len(got), offset, len(want))
	}
}

func random(t *testing.T, n int) []byte {
	t.Helper()
	b := make([]byte, n)
	rand.Read(b)
	return b
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
