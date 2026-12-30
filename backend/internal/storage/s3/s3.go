package s3

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const afterSender = 10 * time.Minute

type Config struct {
	Endpoint     string
	Region       string
	Bucket       string
	Prefix       string
	AccessKey    string
	SecretKey    string
	UsePathStyle bool
	SpoolDir     string
}

type Driver struct {
	RangeTime time.Duration

	client *s3.Client
	cfg    Config
}

var _ storage.Driver = (*Driver)(nil)

func New(ctx context.Context, cfg Config) (*Driver, error) {
	opts := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(cfg.Region)}
	if cfg.AccessKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")))
	}
	loaded, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("load S3 configuration: %w", err)
	}
	client := s3.NewFromConfig(loaded, func(o *s3.Options) {
		o.UsePathStyle = cfg.UsePathStyle
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		}
	})
	return &Driver{RangeTime: rangeTime, client: client, cfg: cfg}, nil
}

func (d *Driver) Put(ctx context.Context, key string, r io.Reader) (storage.Written, error) {
	if err := storage.ValidateKey(key); err != nil {
		return storage.Written{}, err
	}
	return d.spool(ctx, r, func(ctx context.Context, f *os.File, size int64) error {
		_, err := d.client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:        &d.cfg.Bucket,
			Key:           d.key(key),
			Body:          f,
			ContentLength: &size,
		})
		return err
	})
}

func (d *Driver) Open(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error) {
	if err := storage.ValidateKey(key); err != nil {
		return nil, err
	}
	if length > 0 {
		o := &download{driver: d, ctx: ctx, key: d.key(key), offset: offset, end: offset + length}
		if err := o.next(); err != nil {
			return nil, err
		}
		return o, nil
	}
	in := &s3.GetObjectInput{Bucket: &d.cfg.Bucket, Key: d.key(key)}
	if offset > 0 {
		in.Range = aws.String(fmt.Sprintf("bytes=%d-", offset))
	}
	out, err := d.client.GetObject(ctx, in)
	if err != nil {
		return nil, translate(err)
	}
	return out.Body, nil
}

func (d *Driver) Size(ctx context.Context, key string) (int64, error) {
	if err := storage.ValidateKey(key); err != nil {
		return 0, err
	}
	out, err := d.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &d.cfg.Bucket, Key: d.key(key)})
	if err != nil {
		return 0, translate(err)
	}
	return aws.ToInt64(out.ContentLength), nil
}

func (d *Driver) Delete(ctx context.Context, key string, _ bool) error {
	if err := storage.ValidateKey(key); err != nil {
		return err
	}
	_, err := d.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &d.cfg.Bucket, Key: d.key(key)})
	if err = translate(err); errors.Is(err, storage.ErrNotFound) {
		return nil
	}
	return err
}

func (d *Driver) CreateMultipart(ctx context.Context, key string) (string, error) {
	if err := storage.ValidateKey(key); err != nil {
		return "", err
	}
	ctx, stop := outlive(ctx)
	defer stop()
	out, err := d.client.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{Bucket: &d.cfg.Bucket, Key: d.key(key)})
	if err != nil {
		return "", translate(err)
	}
	return aws.ToString(out.UploadId), nil
}

func (d *Driver) PutPart(ctx context.Context, key, uploadID string, number int, r io.Reader) (storage.Part, storage.Written, error) {
	part := storage.Part{Number: number}
	written, err := d.spool(ctx, r, func(ctx context.Context, f *os.File, size int64) error {
		out, err := d.client.UploadPart(ctx, &s3.UploadPartInput{
			Bucket:        &d.cfg.Bucket,
			Key:           d.key(key),
			UploadId:      &uploadID,
			PartNumber:    aws.Int32(int32(number)),
			Body:          f,
			ContentLength: &size,
		})
		if err != nil {
			return err
		}
		part.ETag = aws.ToString(out.ETag)
		return nil
	})
	return part, written, err
}

func (d *Driver) DeletePart(context.Context, string, string, storage.Part) error {
	return storage.ErrPartStays
}

func (d *Driver) shrinkLeftOut(ctx context.Context, key, uploadID string, parts []storage.Part) error {
	pages := s3.NewListPartsPaginator(d.client, &s3.ListPartsInput{Bucket: &d.cfg.Bucket, Key: d.key(key), UploadId: &uploadID})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return translate(err)
		}
		for _, found := range page.Parts {
			_, listed := slices.BinarySearchFunc(parts, int(aws.ToInt32(found.PartNumber)), func(part storage.Part, number int) int { return part.Number - number })
			if listed || aws.ToInt64(found.Size) <= 1 {
				continue
			}
			if _, err := d.client.UploadPart(ctx, &s3.UploadPartInput{
				Bucket: &d.cfg.Bucket, Key: d.key(key), UploadId: &uploadID, PartNumber: found.PartNumber, Body: strings.NewReader("0"), ContentLength: aws.Int64(1),
			}); err != nil {
				return translate(err)
			}
		}
	}
	return nil
}

func (d *Driver) CompleteMultipart(ctx context.Context, key, uploadID string, parts []storage.Part) error {
	ctx, stop := outlive(ctx)
	defer stop()
	if err := d.shrinkLeftOut(ctx, key, uploadID, parts); err != nil {
		return err
	}
	completed := make([]types.CompletedPart, 0, len(parts))
	for _, part := range parts {
		completed = append(completed, types.CompletedPart{ETag: aws.String(part.ETag), PartNumber: aws.Int32(int32(part.Number))})
	}
	_, err := d.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:          &d.cfg.Bucket,
		Key:             d.key(key),
		UploadId:        &uploadID,
		MultipartUpload: &types.CompletedMultipartUpload{Parts: completed},
	})
	return translate(err)
}

func (d *Driver) AbortMultipart(ctx context.Context, key, uploadID string) error {
	_, err := d.client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{Bucket: &d.cfg.Bucket, Key: d.key(key), UploadId: &uploadID})
	if err = translate(err); errors.Is(err, storage.ErrInvalidUpload) || errors.Is(err, storage.ErrNotFound) {
		return nil
	}
	return err
}

func (d *Driver) Check(ctx context.Context) error {
	if _, err := d.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &d.cfg.Bucket}); err != nil {
		return fmt.Errorf("reach storage bucket: %w", err)
	}
	return nil
}

func (d *Driver) key(key string) *string {
	return aws.String(path.Join(d.cfg.Prefix, key))
}

func (d *Driver) DeleteTemporary(context.Context) error {
	return nil
}

func outlive(sender context.Context) (ctx context.Context, stop func()) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(sender))
	stays := context.AfterFunc(sender, func() { time.AfterFunc(afterSender, cancel) })
	return ctx, func() {
		stays()
		cancel()
	}
}

func (d *Driver) spool(ctx context.Context, r io.Reader, send func(ctx context.Context, f *os.File, size int64) error) (written storage.Written, err error) {
	f, err := os.CreateTemp(d.cfg.SpoolDir, "parcel-spool-*")
	if err != nil {
		return written, fmt.Errorf("create spool file: %w", err)
	}
	defer f.Close()
	if err = os.Remove(f.Name()); err != nil {
		return written, fmt.Errorf("unlink spool file: %w", err)
	}
	if written, err = storage.CopyHashed(ctx, f, r); err != nil {
		if errors.Is(err, syscall.ENOSPC) {
			return written, fmt.Errorf("%w: spool directory: %w", storage.ErrNoSpace, err)
		}
		return written, err
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return written, err
	}
	ctx, stop := outlive(ctx)
	defer stop()
	return written, translate(send(ctx, f, written.Size))
}

func translate(err error) error {
	api, ok := errors.AsType[smithy.APIError](err)
	if !ok {
		return err
	}
	switch code := api.ErrorCode(); {
	case slices.Contains([]string{"NoSuchKey", "NotFound"}, code):
		return storage.ErrNotFound
	case slices.Contains([]string{"NoSuchUpload", "InvalidPart", "InvalidPartOrder", "EntityTooSmall"}, code):
		return fmt.Errorf("%w: %s", storage.ErrInvalidUpload, code)
	case code == "PreconditionFailed":
		return ErrChanged
	default:
		return err
	}
}
