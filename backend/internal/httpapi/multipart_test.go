package httpapi_test

import (
	"bytes"
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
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
	composite := md5.New()
	for _, content := range [][]byte{first, second, last} {
		digest := md5.Sum(content)
		composite.Write(digest[:])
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
	owner.limitBucket(object{"quota_bytes": 100})
	aborted, expired := owner.begin("aborted.bin"), owner.begin("expired.bin")
	owner.part(aborted, 1, bytes.Repeat([]byte("x"), 60))
	owner.refused(507, "quota_exceeded", "PUT", expired+"/parts/1", strings.Repeat("x", 60))
	owner.part(expired, 1, bytes.Repeat([]byte("x"), 40))
	owner.want(204, "DELETE", aborted, nil)
	owner.refused(507, "quota_exceeded", "PUT", expired+"/parts/2", "x")
	in.sweep()
	owner.part(expired, 2, bytes.Repeat([]byte("x"), 60))
	owner.refused(404, "not_found", "PUT", aborted+"/parts/2", "")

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

func (in *instance) storedBytes() int64 {
	in.t.Helper()
	var total int64
	err := filepath.WalkDir(in.files, func(_ string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err == nil {
			total += info.Size()
		}
		return err
	})
	if err != nil {
		in.t.Fatal(err)
	}
	return total
}

func (tn tenant) reserved() float64 {
	tn.in.t.Helper()
	return tn.want(200, "GET", tn.at(""), nil).value("reserved_bytes").(float64)
}

func (tn tenant) settles(reserved float64, stored int64) {
	tn.in.t.Helper()
	for range 100 {
		if tn.reserved() == reserved && tn.in.storedBytes() == stored {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	tn.in.t.Fatalf("%v bytes reserved and %d stored, want %v and %d", tn.reserved(), tn.in.storedBytes(), reserved, stored)
}

type sending struct {
	body   *io.PipeWriter
	answer chan response
}

func (tn tenant) startPart(upload string, number, length int) sending {
	tn.in.t.Helper()
	return tn.hold(fmt.Sprintf("%s/parts/%d", upload, number), length, 1)
}

func (c *client) hold(target string, length, first int) sending {
	c.in.t.Helper()
	return c.holdAs("PUT", target, length, first)
}

func (c *client) holdAs(method, target string, length, first int, headers ...string) sending {
	c.in.t.Helper()
	reader, writer := io.Pipe()
	req := c.request(method, target, reader, headers...)
	req.ContentLength = int64(length)
	s := sending{body: writer, answer: make(chan response, 1)}
	go func() {
		res, err := c.http.Do(req)
		if err != nil {
			s.answer <- response{t: c.in.t, Response: &http.Response{}}
			return
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		s.answer <- response{t: c.in.t, Response: res, body: body}
	}()
	if _, err := io.WriteString(writer, strings.Repeat("x", first)); err != nil {
		c.in.t.Fatal(err)
	}
	return s
}

func (s sending) finish(rest int) response {
	_, _ = io.WriteString(s.body, strings.Repeat("x", rest))
	s.body.Close()
	return <-s.answer
}

func TestPartsAreReservedBeforeTheyAreStored(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.limitBucket(object{"quota_bytes": 100})
	upload := owner.begin("big.bin")
	slow := owner.startPart(upload, 1, 60)
	owner.settles(60, 1)
	owner.refused(507, "quota_exceeded", "PUT", upload+"/parts/2", strings.Repeat("y", 60))
	if _, err := io.WriteString(slow.body, strings.Repeat("x", 59)); err != nil {
		t.Fatal(err)
	}
	slow.body.Close()
	first := <-slow.answer
	if first.StatusCode != 200 || owner.reserved() != 60 || in.storedBytes() != 60 {
		t.Fatalf("first part = %d %s, %v reserved, %d stored", first.StatusCode, first.body, owner.reserved(), in.storedBytes())
	}

	owner.refused(507, "quota_exceeded", "PUT", upload+"/parts/1", strings.Repeat("z", 60))
	owner.refused(422, "checksum_mismatch", "PUT", upload+"/parts/2", strings.Repeat("y", 30), "X-Checksum-Sha256: "+sum("other"))
	broken := owner.startPart(upload, 3, 30)
	owner.settles(90, 61)
	_ = broken.body.CloseWithError(io.ErrUnexpectedEOF)
	<-broken.answer
	owner.settles(60, 60)
	last := owner.part(upload, 1, []byte(strings.Repeat("s", 40)))
	if owner.reserved() != 40 || in.storedBytes() != 40 {
		t.Errorf("after a smaller replacement: %v reserved, %d stored", owner.reserved(), in.storedBytes())
	}
	owner.want(200, "POST", upload+"/complete", object{"parts": []object{last}})
	if got := owner.want(200, "GET", owner.at("/objects/content?key=big.bin"), nil); string(got.body) != strings.Repeat("s", 40) || owner.reserved() != 0 {
		t.Errorf("object = %q, %v reserved", got.body, owner.reserved())
	}

	aborted := owner.begin("aborted.bin")
	late := owner.startPart(aborted, 1, 30)
	owner.settles(30, 41)
	owner.want(204, "DELETE", aborted, nil)
	_, _ = io.WriteString(late.body, strings.Repeat("x", 29))
	late.body.Close()
	if r := <-late.answer; r.StatusCode != 404 {
		t.Errorf("a part of an aborted upload = %d %s", r.StatusCode, r.body)
	}
	in.sweep()
	if owner.reserved() != 0 || in.storedBytes() != 40 {
		t.Errorf("after the abort: %v reserved, %d stored", owner.reserved(), in.storedBytes())
	}
}

func TestARefusedPartLeavesTheAcceptedOne(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.limitBucket(object{"quota_bytes": 100})
	upload := owner.begin("big.bin")
	slow := owner.startPart(upload, 1, 60)
	owner.settles(60, 1)
	owner.part(upload, 1, []byte("ten bytes."))
	owner.send("PUT", upload+"/parts/2", strings.Repeat("y", 45))
	_, _ = io.WriteString(slow.body, strings.Repeat("x", 59))
	slow.body.Close()
	<-slow.answer
	in.exec(`ALTER TABLE multipart_parts ADD CONSTRAINT outage CHECK (size <> 7) NOT VALID`)
	owner.refused(500, "internal_error", "PUT", upload+"/parts/2", "7 bytes")
	if stored := in.storedBytes(); stored != 60 || owner.reserved() != 60 {
		t.Errorf("after refused parts: %d bytes on disk, %v reserved", stored, owner.reserved())
	}
	checksum := owner.want(200, "GET", upload, nil).str("parts.0.checksum_sha256")
	owner.want(200, "POST", upload+"/complete", object{"parts": []object{{"number": 1, "checksum_sha256": checksum}}})
}

func TestParallelPartsStayWithinTheQuota(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	const quota, size = 10 << 20, 9 << 20
	owner.limitBucket(object{"quota_bytes": quota})
	upload := owner.begin("big.bin")
	for round := range 2 {
		var group sync.WaitGroup
		for number := range 6 {
			group.Go(func() {
				owner.send("PUT", fmt.Sprintf("%s/parts/%d", upload, number+1), bytes.Repeat([]byte{byte(number)}, size))
			})
		}
		group.Wait()
		if stored := in.storedBytes(); stored > quota || float64(stored) != owner.reserved() {
			t.Fatalf("round %d: %d MiB on disk, %v bytes reserved", round, stored>>20, owner.reserved())
		}
		for _, number := range owner.want(200, "GET", upload, nil).value("parts").([]any) {
			owner.part(upload, int(number.(map[string]any)["number"].(float64)), []byte("1"))
		}
	}
}

func (in *instance) leaveParts(content string) {
	in.t.Helper()
	uploads, err := filepath.Glob(filepath.Join(in.files, "multipart", "*"))
	if err != nil || len(uploads) != 0 {
		in.t.Fatalf("uploads on the disk: %q %v", uploads, err)
	}
	id := in.text(`SELECT coalesce((SELECT storage_upload_id FROM multipart_uploads), (SELECT storage_upload_id FROM storage_cleanup WHERE storage_upload_id IS NOT NULL), '')`)
	dir := filepath.Join(in.files, "multipart", id)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		in.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "1-"+sum(content)), []byte(content), 0o640); err != nil {
		in.t.Fatal(err)
	}
}

func TestLatePartsDoNotOutliveTheirUpload(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	const rounds, size = 60, 1 << 20
	owner.limitBucket(object{"quota_bytes": 4 * size})
	for round := range rounds {
		upload := owner.begin("big.bin")
		kept := owner.part(upload, 4, []byte("x"))
		late := make([]sending, 3)
		for i := range late {
			late[i] = owner.startPart(upload, i+1, size)
			if _, err := io.WriteString(late[i].body, strings.Repeat("x", size-2)); err != nil {
				t.Fatal(err)
			}
		}
		var group sync.WaitGroup
		for _, part := range late {
			group.Go(func() {
				_, _ = io.WriteString(part.body, "x")
				part.body.Close()
				if r := <-part.answer; r.StatusCode != 200 && r.StatusCode != 404 {
					t.Errorf("round %d: a late part = %d %s", round, r.StatusCode, r.body)
				}
			})
		}
		if r := owner.send("POST", upload+"/complete", object{"parts": []object{kept}}); r.StatusCode != 200 {
			t.Errorf("round %d: complete = %d %s", round, r.StatusCode, r.body)
		}
		group.Wait()
	}
	in.sweep()
	if left := in.storedBytes(); left > rounds || owner.reserved() != 0 {
		t.Errorf("%d KiB stay on the disk, %v bytes reserved", left>>10, owner.reserved())
	}
}

func TestACrashWhileCompletingLeavesNoParts(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	upload := owner.begin("big.bin")
	parts := object{"parts": []object{owner.part(upload, 1, []byte("content"))}}
	in.exec(`ALTER TABLE objects ADD CONSTRAINT outage CHECK (key <> 'big.bin') NOT VALID`)
	owner.refused(500, "internal_error", "POST", upload+"/complete", parts)
	in.exec(`ALTER TABLE objects DROP CONSTRAINT outage`)
	in.leaveParts("content")
	owner.want(200, "POST", upload+"/complete", parts)
	if left := in.storedBytes(); left != 7 {
		t.Errorf("assembled before the crash: %d bytes on the disk", left)
	}

	in.leaveParts("content")
	in.sweep()
	if left, waiting := in.storedBytes(), in.count(`SELECT count(*) FROM storage_cleanup`); left != 7 || waiting != 0 {
		t.Errorf("committed before the crash: %d bytes on the disk, %d cleanups wait", left, waiting)
	}

	upload = owner.begin("big.bin")
	owner.want(200, "POST", upload+"/complete", object{"parts": []object{owner.part(upload, 1, []byte("content"))}})
	in.leaveParts("content")
	owner.put("big.bin", "new")
	in.exec(`UPDATE storage_cleanup SET not_before = now()`)
	in.sweep()
	if left, waiting := in.storedBytes(), in.count(`SELECT count(*) FROM storage_cleanup`); left != 3 || waiting != 0 {
		t.Errorf("replaced before the cleanup: %d bytes on the disk, %d cleanups wait", left, waiting)
	}
}

type whileAborting struct {
	storage.Driver
	meanwhile func()
}

func (d *whileAborting) AbortMultipart(ctx context.Context, key, uploadID string) error {
	if meanwhile := d.meanwhile; meanwhile != nil {
		d.meanwhile = nil
		meanwhile()
	}
	return d.Driver.AbortMultipart(ctx, key, uploadID)
}

func TestAReplacementDuringTheCleanupIsCleanedUpToo(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	replaced := make(chan error, 1)
	during := &whileAborting{meanwhile: func() {
		tx, err := in.pool.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(t.Context(), `WITH gone AS (DELETE FROM objects) UPDATE storage_cleanup SET not_before = now() + interval '5 minutes'`); err != nil {
			t.Fatal(err)
		}
		go func() {
			for range 200 {
				if in.count(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`) > 0 {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			replaced <- tx.Commit(t.Context())
		}()
	}}
	in.wrap = func(d storage.Driver) storage.Driver {
		during.Driver = d
		return during
	}
	in.boot()
	upload := owner.begin("big.bin")
	owner.want(200, "POST", upload+"/complete", object{"parts": []object{owner.part(upload, 1, []byte("content"))}})
	in.sweep()
	if err := <-replaced; err != nil {
		t.Fatal(err)
	}
	in.sweep()
	if left := in.storedBytes(); left != 0 {
		t.Errorf("%d bytes of the replaced file stay on the disk", left)
	}
}

func TestMultipartCompletesOnlyANewObject(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("big.bin", "old")
	upload := owner.begin("big.bin")
	parts := object{"parts": []object{owner.part(upload, 1, []byte("content"))}}
	owner.refused(422, "validation_failed", "POST", upload+"/complete", parts, `If-None-Match: "etag"`)
	owner.refused(412, "object_exists", "POST", upload+"/complete", parts, "If-None-Match: *")
	if got := owner.want(200, "GET", owner.at("/objects/content?key=big.bin"), nil); string(got.body) != "old" {
		t.Errorf("object = %q", got.body)
	}
	owner.want(204, "DELETE", owner.at("/objects?key=big.bin"), nil)
	owner.want(200, "POST", upload+"/complete", parts, "If-None-Match: *")
	if got := owner.want(200, "GET", owner.at("/objects/content?key=big.bin"), nil); string(got.body) != "content" {
		t.Errorf("object = %q", got.body)
	}
}

func TestOnlyALonePartCanBeEmpty(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	key := owner.uploads().s3
	upload := owner.begin("rest")
	put := func(key s3Client, path string, number int, content string, headers ...string) response {
		return key.sign(signing{}, "PUT", strings.Replace(path, "partNumber=1", fmt.Sprintf("partNumber=%d", number), 1), content, headers...)
	}
	overS3, copied := key.multipart("s3"), key.multipart("copy")
	for name, send := range map[string]func(number int, content string) response{
		"browser": func(number int, content string) response {
			return owner.send("PUT", fmt.Sprintf("%s/parts/%d", upload, number), content)
		},
		"S3": func(number int, content string) response { return put(key, overS3, number, content) },
		"S3 copy": func(number int, content string) response {
			owner.send("PUT", owner.file("source"), content)
			return put(key, copied, number, "", "X-Amz-Copy-Source: /files/source")
		},
	} {
		start := in.count(`SELECT count(*) FROM multipart_parts`)
		refused := func(number int, content string) {
			t.Helper()
			if r := send(number, content); (r.StatusCode != 422 && r.StatusCode != 400) || !strings.Contains(string(r.body), "must be 1 for an empty part") {
				t.Errorf("%s: part %d with %d bytes = %d %s", name, number, len(content), r.StatusCode, r.body)
			}
		}
		stored := func(want int, contents ...string) {
			t.Helper()
			for i, content := range contents {
				if r := send(i+1, content); r.StatusCode != 200 {
					t.Errorf("%s: part %d with %d bytes = %d %s", name, i+1, len(content), r.StatusCode, r.body)
				}
			}
			if n := in.count(`SELECT count(*) FROM multipart_parts`) - start; n != want {
				t.Errorf("%s: %d parts, want %d", name, n, want)
			}
		}
		refused(2, "")
		refused(10_000, "")
		stored(0)
		stored(1, "")
		stored(1, "")
		refused(2, "x")
		stored(1)
		stored(2, "x", "x")
		refused(1, "")
		refused(2, "")
		stored(2)
	}
	in.adds()
}
