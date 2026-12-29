package instrumented_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/filesystem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/instrumented"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/storagetest"
)

func wrapped(t *testing.T) storage.Driver {
	t.Helper()
	d, err := filesystem.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return instrumented.Wrap(d, "filesystem", prometheus.NewRegistry())
}

func TestConformance(t *testing.T) { storagetest.Run(t, wrapped(t)) }

func TestDeletingCutsReadersOnlyWhenAsked(t *testing.T) {
	d := wrapped(t)
	if _, err := d.Put(t.Context(), "read", strings.NewReader("content")); err != nil {
		t.Fatal(err)
	}
	body, err := d.Open(t.Context(), "read", 0, storage.ToEnd)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	if err := d.Delete(t.Context(), "read", false); !errors.Is(err, storage.ErrInUse) {
		t.Errorf("delete while someone reads = %v, want ErrInUse", err)
	}
	if err := d.Delete(t.Context(), "read", true); err != nil {
		t.Errorf("delete that cuts readers = %v", err)
	}
	if rest, err := io.ReadAll(body); !errors.Is(err, storage.ErrGone) {
		t.Errorf("%q after the deletion: %v, want ErrGone", rest, err)
	}
}
