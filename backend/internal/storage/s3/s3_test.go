package s3_test

import (
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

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

func TestPartsThatAreLeftOutLoseTheirContent(t *testing.T) {
	cfg := s3test.Config(t)
	d := connect(t, cfg)
	const key, parts = "left-out", 1002
	id, err := d.CreateMultipart(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for worker := range 16 {
		group.Go(func() {
			for number := worker + 1; number <= parts; number += 16 {
				if _, _, err := d.PutPart(t.Context(), key, id, number, strings.NewReader("xx")); err != nil {
					t.Error(err)
				}
			}
		})
	}
	group.Wait()
	if err := d.CompleteMultipart(t.Context(), key, id, []storage.Part{{Number: 1, ETag: `"00000000000000000000000000000000"`}, {Number: 1001, ETag: `"0"`}}); !errors.Is(err, storage.ErrInvalidUpload) {
		t.Errorf("completing with other parts: %v, want ErrInvalidUpload", err)
	}
	stored := awss3.New(awss3.Options{
		BaseEndpoint: &cfg.Endpoint, Region: cfg.Region, UsePathStyle: true, Credentials: credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
	})
	var left []int32
	pages := awss3.NewListPartsPaginator(stored, &awss3.ListPartsInput{Bucket: &cfg.Bucket, Key: aws.String(cfg.Prefix + "/" + key), UploadId: &id})
	for pages.HasMorePages() {
		page, err := pages.NextPage(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range page.Parts {
			if aws.ToInt64(part.Size) > 1 {
				left = append(left, aws.ToInt32(part.PartNumber))
			}
		}
	}
	if !slices.Equal(left, []int32{1, 1001}) {
		t.Errorf("parts with content: %v, want 1 and 1001", left)
	}
	if err := d.AbortMultipart(t.Context(), key, id); err != nil {
		t.Error(err)
	}
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }
