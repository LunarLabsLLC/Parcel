package httpapi_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/s3/s3test"
)

func TestObjectsOnS3Storage(t *testing.T) {
	t.Parallel()
	backend := s3test.Config(t)
	in := start(t,
		"PARCEL_STORAGE_DRIVER=s3", "PARCEL_S3_ENDPOINT="+backend.Endpoint, "PARCEL_S3_REGION="+backend.Region, "PARCEL_S3_BUCKET="+backend.Bucket,
		"PARCEL_S3_PREFIX=api", "PARCEL_S3_ACCESS_KEY_ID="+backend.AccessKey, "PARCEL_S3_SECRET_ACCESS_KEY="+backend.SecretKey,
		"PARCEL_S3_PATH_STYLE=true", "PARCEL_SPOOL_DIR="+backend.SpoolDir)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "hello parcel")
	owner.put("a.txt", "hello again")
	owner.refused(422, "checksum_mismatch", "PUT", owner.at("/objects/content?key=a.txt"), "bad", "X-Checksum-Sha256: "+sum("good"))
	if part := owner.want(206, "GET", owner.at("/objects/content?key=a.txt"), nil, "Range: bytes=6-"); string(part.body) != "again" {
		t.Errorf("range = %q", part.body)
	}
	upload := owner.begin("big.bin")
	first := bytes.Repeat([]byte("a"), partSize)
	parts := []object{owner.part(upload, 1, first), owner.part(upload, 2, []byte("bb"))}
	owner.want(200, "POST", upload+"/complete", object{"parts": parts})
	if across := owner.want(206, "GET", owner.at("/objects/content?key=big.bin"), nil, fmt.Sprintf("Range: bytes=%d-", partSize-2)); string(across.body) != "aabb" {
		t.Errorf("range across parts = %q", across.body)
	}
	owner.want(204, "DELETE", owner.begin("aborted.bin"), nil)
	for _, key := range []string{"a.txt", "big.bin"} {
		owner.want(204, "DELETE", owner.at("/objects?key="+key), nil)
	}
	in.sweep()
	if queued := in.count(`SELECT count(*) FROM storage_cleanup`); queued != 0 {
		t.Errorf("%d cleanup entries could not be finished", queued)
	}
}
