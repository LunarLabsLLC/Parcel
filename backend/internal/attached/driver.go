package attached

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const keyPrefix = "attached/"

func newStorageKey(bucketID string) string {
	return path.Join(keyPrefix, bucketID, strings.ToLower(rand.Text()))
}

type Driver struct {
	storage.Driver
	Attached *Service
}

func (d Driver) Open(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error) {
	if !strings.HasPrefix(key, keyPrefix) {
		return d.Driver.Open(ctx, key, offset, length)
	}
	return d.Attached.open(ctx, key, offset, length)
}

func (d Driver) Size(ctx context.Context, key string) (int64, error) {
	if !strings.HasPrefix(key, keyPrefix) {
		return d.Driver.Size(ctx, key)
	}
	return d.Attached.size(ctx, key)
}

func (d Driver) Delete(ctx context.Context, key string) error {
	if !strings.HasPrefix(key, keyPrefix) {
		return d.Driver.Delete(ctx, key)
	}
	return nil
}

type indexed struct {
	bucketID string
	file
	*remote
}

func (s *Service) find(ctx context.Context, storageKey string) (indexed, error) {
	var found indexed
	var source Source
	var sealed []byte
	err := s.pool.QueryRow(ctx, `
		SELECT o.bucket_id::text, o.key, o.size, o.etag, o.updated_at, a.endpoint, a.region, a.remote_bucket, a.prefix, a.path_style, a.sealed_credentials
		FROM objects o JOIN bucket_attachments a ON a.bucket_id = o.bucket_id WHERE o.storage_key = $1`, storageKey).
		Scan(&found.bucketID, &found.key, &found.size, &found.etag, &found.modified,
			&source.Endpoint, &source.Region, &source.Bucket, &source.Prefix, &source.PathStyle, &sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return indexed{}, storage.ErrNotFound
	}
	if err != nil {
		return indexed{}, fmt.Errorf("find attached file: %w", err)
	}
	found.remote, err = s.reconnect(found.bucketID, source, sealed)
	if err != nil {
		return indexed{}, s.unavailable(ctx, found.bucketID, err)
	}
	return found, nil
}

func changed() error {
	return problem.New(http.StatusServiceUnavailable, "object_changed", "This file just changed in the attached storage. Try again.")
}

func (s *Service) unavailable(ctx context.Context, bucketID string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s.log.WarnContext(ctx, "an attached file could not be read", "bucket_id", bucketID, "reason", reasonOf(err))
	return problem.New(http.StatusBadGateway, "attachment_unavailable", "The attached storage of this bucket does not answer as expected. Try again later.")
}

func (s *Service) size(ctx context.Context, storageKey string) (int64, error) {
	f, err := s.find(ctx, storageKey)
	if err != nil {
		return 0, err
	}
	head, err := f.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &f.source.Bucket, Key: aws.String(f.source.Prefix + f.key)})
	if err != nil && !changedAtSource(err) {
		return 0, s.unavailable(ctx, f.bucketID, err)
	}
	if err == nil && head.LastModified != nil && f.same(file{size: aws.ToInt64(head.ContentLength), etag: normalized(head.ETag), modified: *head.LastModified}) {
		return f.size, nil
	}
	return 0, s.recheck(ctx, f)
}

func (s *Service) recheck(ctx context.Context, f indexed) error {
	now, err := f.lookUp(ctx, f.key)
	if err == nil && now != nil && now.same(f.file) {
		err = failure{unexpected}
	}
	if err != nil {
		return s.unavailable(ctx, f.bucketID, err)
	}
	var files []file
	if now != nil && now.indexable() {
		files = []file{*now}
	}
	if _, err := s.apply(ctx, f.bucketID, span{to: f.key, only: true}, files, position{}); err != nil && !errors.Is(err, problem.NotFound("bucket")) {
		return err
	}
	return changed()
}

func (s *Service) open(ctx context.Context, storageKey string, offset, length int64) (io.ReadCloser, error) {
	f, err := s.find(ctx, storageKey)
	if err != nil {
		return nil, err
	}
	if length < 0 {
		length = f.size - offset
	}
	if offset < 0 || length < 0 || offset+length > f.size {
		return nil, s.recheck(ctx, f)
	}
	if length == 0 {
		return http.NoBody, nil
	}
	in := &s3.GetObjectInput{Bucket: &f.source.Bucket, Key: aws.String(f.source.Prefix + f.key), IfMatch: &f.etag}
	contentRange := ""
	if length < f.size {
		in.Range = aws.String(fmt.Sprintf("bytes=%d-%d", offset, offset+length-1))
		contentRange = fmt.Sprintf("bytes %d-%d/%d", offset, offset+length-1, f.size)
	}
	out, err := f.GetObject(ctx, in)
	if err != nil && changedAtSource(err) {
		return nil, s.recheck(ctx, f)
	}
	if err != nil {
		return nil, s.unavailable(ctx, f.bucketID, err)
	}
	served := file{etag: normalized(out.ETag), size: f.size}
	if out.LastModified != nil {
		served.modified = *out.LastModified
	}
	if !served.same(f.file) || aws.ToInt64(out.ContentLength) != length || aws.ToString(out.ContentRange) != contentRange {
		out.Body.Close()
		return nil, s.recheck(ctx, f)
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(out.Body, length), out.Body}, nil
}
