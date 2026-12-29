package s3_test

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/s3"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/s3/s3test"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/storagetest"
)

func TestConformance(t *testing.T) {
	cfg := s3test.Config(t)
	d, err := s3.New(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	storagetest.Run(t, d)
	id, err := d.CreateMultipart(t.Context(), "too-small")
	if err != nil {
		t.Fatal(err)
	}
	small := make([]storage.Part, 2)
	for i := range small {
		if small[i], _, err = d.PutPart(t.Context(), "too-small", id, i+1, strings.NewReader("x")); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.CompleteMultipart(t.Context(), "too-small", id, small); err != nil && !errors.Is(err, storage.ErrInvalidUpload) {
		t.Errorf("two small parts: %v, want ErrInvalidUpload where they are refused", err)
	}
	if err := errors.Join(d.AbortMultipart(t.Context(), "too-small", id), d.Delete(t.Context(), "too-small", false)); err != nil {
		t.Error(err)
	}
	for _, send := range []func(io.Reader) error{
		func(r io.Reader) error { _, err := d.Put(t.Context(), "spooled", r); return err },
		func(r io.Reader) error { _, _, err := d.PutPart(t.Context(), "spooled", "unknown", 1, r); return err },
	} {
		interrupted := errors.New("interrupted")
		if err := send(io.MultiReader(strings.NewReader("half"), readerFunc(func([]byte) (int, error) {
			named, err := os.ReadDir(cfg.SpoolDir)
			if err != nil || len(named) != 0 {
				t.Errorf("%d spool files would outlive a crash: %v", len(named), err)
			}
			return 0, interrupted
		}))); !errors.Is(err, interrupted) {
			t.Errorf("err = %v", err)
		}
	}
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }
