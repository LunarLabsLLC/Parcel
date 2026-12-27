package s3_test

import (
	"os"
	"testing"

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
	leftovers, err := os.ReadDir(cfg.SpoolDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(leftovers) != 0 {
		t.Errorf("%d spool files left behind", len(leftovers))
	}
}
