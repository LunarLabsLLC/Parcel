package httpapi_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"testing"
)

const partSize = 5 << 20

func (tn tenant) begin(key string) string {
	tn.in.t.Helper()
	return tn.at("/multipart-uploads/" + tn.want(201, "POST", tn.at("/multipart-uploads"), object{"key": key, "metadata": object{"build": "7"}}).str("id"))
}

func (tn tenant) part(upload string, number int, content []byte) object {
	tn.in.t.Helper()
	r := tn.want(200, "PUT", fmt.Sprintf("%s/parts/%d", upload, number), content)
	return object{"number": number, "checksum_sha256": r.str("checksum_sha256")}
}

func TestMultipartUpload(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	first, second, last := bytes.Repeat([]byte("a"), partSize), bytes.Repeat([]byte("b"), partSize), []byte("the end")
	upload := owner.begin("big.bin")
	parts := make([]object, 3)
	var wg sync.WaitGroup
	for i, content := range [][]byte{first, second, last} {
		wg.Go(func() { parts[i] = owner.part(upload, i+1, content) })
	}
	wg.Wait()
	owner.part(upload, 2, []byte("a failed attempt"))
	parts[1] = owner.part(upload, 2, second)

	if listed := owner.want(200, "GET", upload, nil).items("parts", "checksum_sha256"); len(listed) != 3 {
		t.Errorf("parts = %v", listed)
	}
	size := float64(2*partSize + len(last))
	if bucket := owner.want(200, "GET", owner.at(""), nil); bucket.value("reserved_bytes") != size || bucket.value("used_bytes") != 0.0 {
		t.Errorf("bucket = %s", bucket.body)
	}
	owner.refused(404, "not_found", "GET", owner.at("/objects/content?key=big.bin"), nil)

	done := owner.want(200, "POST", upload+"/complete", object{"parts": parts})
	composite := sha256.New()
	for _, part := range parts {
		digest, _ := hex.DecodeString(part["checksum_sha256"].(string))
		composite.Write(digest)
	}
	if want := fmt.Sprintf(`"%x-3"`, composite.Sum(nil)); done.str("etag") != want || done.str("checksum_type") != "composite" || done.value("size") != size || done.str("metadata.build") != "7" {
		t.Errorf("object = %s, want etag %s", done.body, want)
	}
	got := owner.want(200, "GET", owner.at("/objects/content?key=big.bin"), nil)
	if !bytes.Equal(got.body, bytes.Join([][]byte{first, second, last}, nil)) || got.Header.Get("Repr-Digest") != "" {
		t.Error("the assembled object is wrong")
	}
	if across := owner.want(206, "GET", owner.at("/objects/content?key=big.bin"), nil, fmt.Sprintf("Range: bytes=%d-%d", partSize-2, partSize+1)); string(across.body) != "aabb" {
		t.Errorf("range across parts = %q", across.body)
	}
	if bucket := owner.want(200, "GET", owner.at(""), nil); bucket.value("reserved_bytes") != 0.0 || bucket.value("used_bytes") != size {
		t.Errorf("bucket = %s", bucket.body)
	}
	owner.refused(404, "not_found", "GET", upload, nil)
	owner.refused(404, "not_found", "POST", upload+"/complete", object{"parts": parts})
	in.sweep()
	if files := in.storedFiles(); files != 1 {
		t.Errorf("%d files after completing", files)
	}
}

func TestMultipartRefusesBadParts(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	upload := owner.begin("big.bin")
	small, last := owner.part(upload, 1, []byte("small")), owner.part(upload, 2, []byte("last"))
	for name, parts := range map[string][]object{
		"none":           {},
		"never uploaded": {last, {"number": 9, "checksum_sha256": sum("x")}},
		"wrong checksum": {{"number": 2, "checksum_sha256": sum("x")}},
		"out of order":   {last, small},
		"small middle":   {small, last},
	} {
		owner.refused(422, "validation_failed", "POST", upload+"/complete", object{"parts": parts})
		if t.Failed() {
			t.Fatal(name)
		}
	}
	for _, number := range []string{"0", "10001", "x"} {
		owner.refused(422, "validation_failed", "PUT", upload+"/parts/"+number, "x")
	}
	owner.refused(422, "checksum_mismatch", "PUT", upload+"/parts/3", "x", "X-Checksum-Sha256: "+sum("y"))
	owner.refused(411, "length_required", "PUT", upload+"/parts/3", struct{ *strings.Reader }{strings.NewReader("x")})
	owner.refused(404, "not_found", "PUT", owner.at("/multipart-uploads/00000000-0000-0000-0000-000000000000/parts/1"), "x")
	owner.want(200, "POST", upload+"/complete", object{"parts": []object{last}})
	if got := owner.want(200, "GET", owner.at("/objects/content?key=big.bin"), nil); string(got.body) != "last" {
		t.Errorf("object = %q", got.body)
	}
}

func TestMultipartQuotaAbortAndExpiry(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.want(200, "PATCH", owner.at(""), object{"quota_bytes": 100})
	aborted, expired := owner.begin("aborted.bin"), owner.begin("expired.bin")
	owner.part(aborted, 1, bytes.Repeat([]byte("x"), 60))
	owner.refused(507, "quota_exceeded", "PUT", expired+"/parts/1", strings.Repeat("x", 60))
	owner.part(expired, 1, bytes.Repeat([]byte("x"), 40))
	owner.want(204, "DELETE", aborted, nil)
	owner.refused(404, "not_found", "PUT", aborted+"/parts/2", "x")

	in.exec(`UPDATE multipart_uploads SET expires_at = now() - interval '1 second'`)
	owner.refused(404, "not_found", "GET", expired, nil)
	if n := len(owner.want(200, "GET", owner.at("/multipart-uploads"), nil).items("data", "id")); n != 0 {
		t.Errorf("%d expired uploads are listed", n)
	}
	in.sweep()
	in.sweep()
	if bucket := owner.want(200, "GET", owner.at(""), nil); bucket.value("reserved_bytes") != 0.0 {
		t.Errorf("bucket = %s", bucket.body)
	}
	if files, rows := in.storedFiles(), in.count(`SELECT count(*) FROM multipart_uploads`); files != 0 || rows != 0 {
		t.Errorf("%d files and %d uploads left", files, rows)
	}
}

func TestMultipartCompletesOnce(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	upload := owner.begin("big.bin")
	part := owner.part(upload, 1, []byte("content"))
	statuses := make([]int, 4)
	var wg sync.WaitGroup
	for i := range statuses {
		wg.Go(func() {
			statuses[i] = owner.send("POST", upload+"/complete", object{"parts": []object{part}}).StatusCode
		})
	}
	wg.Wait()
	succeeded := 0
	for _, status := range statuses {
		if status == 200 {
			succeeded++
		} else if status != 404 && status != 409 {
			t.Errorf("status %d", status)
		}
	}
	in.sweep()
	if bucket := owner.want(200, "GET", owner.at(""), nil); succeeded != 1 || bucket.value("used_bytes") != 7.0 || bucket.value("reserved_bytes") != 0.0 {
		t.Errorf("statuses %v, bucket %s", statuses, bucket.body)
	}
	if got := owner.want(200, "GET", owner.at("/objects/content?key=big.bin"), nil); string(got.body) != "content" {
		t.Errorf("object = %q", got.body)
	}
}

func TestMultipartRecoversWhenOnlyTheDatabaseStepFailed(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	upload := owner.begin("big.bin")
	parts := object{"parts": []object{owner.part(upload, 1, []byte("content"))}}
	in.exec(`ALTER TABLE objects ADD CONSTRAINT outage CHECK (key <> 'big.bin') NOT VALID`)
	owner.refused(500, "internal_error", "POST", upload+"/complete", parts)
	in.exec(`ALTER TABLE objects DROP CONSTRAINT outage`)
	owner.want(200, "POST", upload+"/complete", parts)
	if got := owner.want(200, "GET", owner.at("/objects/content?key=big.bin"), nil); string(got.body) != "content" {
		t.Errorf("object = %q", got.body)
	}
}
