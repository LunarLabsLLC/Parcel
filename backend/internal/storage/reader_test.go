package storage_test

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"testing"
	"testing/iotest"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/filesystem"
)

func TestSeekableObject(t *testing.T) {
	d, err := filesystem.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	body := make([]byte, 10_000)
	rand.Read(body)
	if _, err := d.Put(t.Context(), "k", bytes.NewReader(body)); err != nil {
		t.Fatal(err)
	}
	for _, readEnd := range []int64{0, 1, 4096, 10_000, 99_999} {
		if err := iotest.TestReader(storage.NewSeekableObject(t.Context(), d, "k", 10_000, readEnd), body); err != nil {
			t.Errorf("read end %d: %v", readEnd, err)
		}
	}
}

func TestSeekableObjectReportsTruncation(t *testing.T) {
	d, err := filesystem.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Put(t.Context(), "k", bytes.NewReader([]byte("short"))); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(storage.NewSeekableObject(t.Context(), d, "k", 100, 0)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("got %v, want ErrUnexpectedEOF", err)
	}
}
