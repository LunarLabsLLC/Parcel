package s3test

import (
	"errors"
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/s3"
)

func Config(t testing.TB) s3.Config {
	t.Helper()
	endpoint := os.Getenv("PARCEL_TEST_S3_ENDPOINT")
	if endpoint == "" {
		if testing.Short() {
			t.Skip("integration test")
		}
		t.Fatal("PARCEL_TEST_S3_ENDPOINT is not set; run with -short to skip integration tests")
	}
	cfg := s3.Config{
		Endpoint:     endpoint,
		Region:       envOr("PARCEL_TEST_S3_REGION", "us-east-1"),
		Bucket:       envOr("PARCEL_TEST_S3_BUCKET", "parcel-test"),
		Prefix:       "nested/prefix",
		AccessKey:    os.Getenv("PARCEL_TEST_S3_ACCESS_KEY_ID"),
		SecretKey:    os.Getenv("PARCEL_TEST_S3_SECRET_ACCESS_KEY"),
		UsePathStyle: true,
		SpoolDir:     t.TempDir(),
	}
	client := awss3.New(awss3.Options{
		BaseEndpoint: aws.String(cfg.Endpoint),
		Region:       cfg.Region,
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		UsePathStyle: true,
	})
	if _, err := client.CreateBucket(t.Context(), &awss3.CreateBucketInput{Bucket: &cfg.Bucket}); err != nil {
		api, ok := errors.AsType[smithy.APIError](err)
		if !ok || (api.ErrorCode() != "BucketAlreadyOwnedByYou" && api.ErrorCode() != "BucketAlreadyExists") {
			t.Fatal(err)
		}
	}
	return cfg
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
