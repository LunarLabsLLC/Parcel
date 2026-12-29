package httpapi_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/s3/s3test"
)

func onS3(t *testing.T) (in *instance, storedParts func() float64) {
	t.Helper()
	backend, away, prefix := s3test.Config(t), storageElsewhere(t), "api-"+rand.Text()
	in = start(t,
		"PARCEL_STORAGE_DRIVER=s3", "PARCEL_S3_ENDPOINT="+backend.Endpoint, "PARCEL_S3_REGION="+backend.Region, "PARCEL_S3_BUCKET="+backend.Bucket,
		"PARCEL_S3_PREFIX="+prefix, "PARCEL_S3_ACCESS_KEY_ID="+backend.AccessKey, "PARCEL_S3_SECRET_ACCESS_KEY="+backend.SecretKey,
		"PARCEL_S3_PATH_STYLE=true", "PARCEL_SPOOL_DIR="+backend.SpoolDir)
	if disk := os.Getenv("PARCEL_TEST_S3_DISK"); disk != "" {
		in.files = filepath.Join(disk, backend.Bucket, prefix)
	}
	type upload struct{ Key, ID string }
	seen := map[upload]bool{}
	return in, func() (total float64) {
		t.Helper()
		rows, err := in.pool.Query(t.Context(), `SELECT storage_key, storage_upload_id FROM multipart_uploads`)
		if err != nil {
			t.Fatal(err)
		}
		found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[upload])
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range found {
			seen[u] = true
		}
		for u := range seen {
			pages := s3.NewListPartsPaginator(away, &s3.ListPartsInput{Bucket: &away.bucket, Key: aws.String(prefix + "/" + u.Key), UploadId: &u.ID})
			for pages.HasMorePages() {
				page, err := pages.NextPage(t.Context())
				if _, gone := errors.AsType[*types.NoSuchUpload](err); gone {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				for _, part := range page.Parts {
					total += float64(aws.ToInt64(part.Size))
				}
			}
		}
		return total
	}
}

func TestObjectsOnS3Storage(t *testing.T) {
	t.Parallel()
	in, _ := onS3(t)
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
	if whole := owner.want(200, "GET", owner.file("big.bin"), nil); !bytes.Equal(whole.body, append(first, "bb"...)) {
		t.Errorf("%d other bytes", len(whole.body))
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

func TestADeletedFileOnS3StorageEndsItsDownloads(t *testing.T) {
	t.Parallel()
	in, _ := onS3(t)
	in.firstAccount()
	owner := in.tenant("olive")
	content := strings.Repeat("0123456789abcdef", 30<<16)
	owner.put("a", content)
	download := owner.download(owner.file("a"))
	owner.want(204, "DELETE", owner.at("/objects?key=a"), nil)
	in.exec(`UPDATE storage_cleanup SET not_before = now()`)
	in.sweep()
	if got, err := io.ReadAll(download); !errors.Is(err, io.ErrUnexpectedEOF) || !strings.HasPrefix(content, string(got)) {
		t.Errorf("%d bytes arrived: %v", len(got), err)
	}
	in.eventually("the log knows why", func() bool { return strings.Contains(in.logs.String(), "download of a deleted file ended") })
	in.adds()
}

var errAnswerLost = fmt.Errorf("the answer of the storage was lost: %w", io.ErrUnexpectedEOF)

type silentStorage struct {
	storage.Driver
	silent atomic.Bool
}

func (d *silentStorage) Put(ctx context.Context, key string, r io.Reader) (storage.Written, error) {
	written, err := d.Driver.Put(ctx, key, r)
	if err == nil && d.silent.Load() {
		err = errAnswerLost
	}
	return written, err
}

func TestAnUploadCountsWhenTheAnswerOfTheStorageIsLost(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	quiet := &silentStorage{}
	in.wrap = func(d storage.Driver) storage.Driver {
		quiet.Driver = d
		return quiet
	}
	in.boot()
	place := owner.uploads()
	quiet.silent.Store(true)
	for i, way := range []string{"browser", "S3"} {
		if r := place.send(way, "a", strings.Repeat("x", 30_000)); r.StatusCode != 500 {
			t.Errorf("%s = %d %s", way, r.StatusCode, r.body)
		}
		owner.deleting(float64(30_000 * (i + 1)))
	}
	if told := strings.Count(in.logs.String(), errAnswerLost.Error()); told != 2 {
		t.Errorf("the log tells %d of 2 failures of the storage", told)
	}
	if on := in.storedBytes(); on != 60_000 {
		t.Errorf("%d bytes on the disk", on)
	}
	quiet.silent.Store(false)
	in.sweep()
	owner.deleting(0)
	owner.refused(422, "checksum_mismatch", "PUT", owner.file("a"), "bad", "X-Checksum-Sha256: "+sum("good"))
	owner.deleting(0)
}

type heldRequest struct {
	method, query string
	taken, resume chan struct{}
	ended         chan error
}

func holdingStorage(t *testing.T, in *instance) (next *atomic.Pointer[heldRequest], aborted *atomic.Int64) {
	t.Helper()
	next, aborted = &atomic.Pointer[heldRequest]{}, &atomic.Int64{}
	endpoint := must[*url.URL](t)(url.Parse(in.env["PARCEL_S3_ENDPOINT"]))
	proxy := &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.Out.URL.Scheme, r.Out.URL.Host, r.Out.Host = endpoint.Scheme, endpoint.Host, r.In.Host
	}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "DELETE" && r.URL.Query().Has("uploadId") {
			aborted.Add(1)
		}
		held := next.Load()
		if held == nil || r.Method != held.method || !strings.Contains(r.URL.RawQuery, held.query) {
			proxy.ServeHTTP(w, r)
			return
		}
		next.Store(nil)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		close(held.taken)
		select {
		case <-held.resume:
			proxy.ServeHTTP(w, r)
		case <-r.Context().Done():
		}
		held.ended <- r.Context().Err()
	}))
	t.Cleanup(server.Close)
	in.boot("PARCEL_S3_ENDPOINT=" + server.URL)
	return next, aborted
}

func TestTheStorageFinishesWhatASenderLeaves(t *testing.T) {
	t.Parallel()
	in, storedParts := onS3(t)
	next, aborted := holdingStorage(t, in)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.limitBucket(object{"quota_bytes": 20 * partSize})
	in.hurry(time.Hour, 1)
	leaves := func(method, query, target, body string) (finish func()) {
		t.Helper()
		held := &heldRequest{method: method, query: query, taken: make(chan struct{}), resume: make(chan struct{}), ended: make(chan error, 1)}
		resume := sync.OnceFunc(func() { close(held.resume) })
		t.Cleanup(resume)
		next.Store(held)
		ctx, leave := context.WithCancel(t.Context())
		defer leave()
		left := make(chan struct{})
		go func() {
			defer close(left)
			if res, err := owner.http.Do(owner.request(method, target, strings.NewReader(body), "Content-Type: application/json").WithContext(ctx)); err == nil {
				res.Body.Close()
				t.Errorf("%s %s = %d before its sender left", method, target, res.StatusCode)
			}
		}()
		<-held.taken
		leave()
		<-left
		return func() {
			t.Helper()
			resume()
			if err := <-held.ended; err != nil {
				t.Errorf("%s %s: the request to the storage ended with its sender: %v", method, target, err)
			}
			in.eventually("the upload ends", func() bool { return in.count(`SELECT count(*) FROM upload_reservations`) == 0 })
		}
	}
	holdsItsRoom := func(bytes float64) {
		t.Helper()
		in.exec(`UPDATE upload_reservations SET expires_at = now()`)
		in.eventually("the room is renewed", func() bool { return in.count(`SELECT count(*) FROM upload_reservations WHERE expires_at > now()`) == 1 })
		in.sweep()
		if reserved := owner.reserved(); reserved != bytes {
			t.Errorf("%v bytes reserved while the storage takes %v", reserved, bytes)
		}
	}
	content := strings.Repeat("x", 30_000)

	finish := leaves("PUT", "x-id=PutObject", owner.file("a"), content)
	holdsItsRoom(30_000)
	finish()
	owner.deleting(30_000)
	in.sweep()
	owner.deleting(0)

	upload := owner.begin("b")
	kept := owner.part(upload, 1, bytes.Repeat([]byte("x"), partSize))
	list := object{"parts": []object{kept}}
	finish = leaves("PUT", "partNumber=2", upload+"/parts/2", content)
	holdsItsRoom(partSize + 30_000)
	owner.refused(409, "part_in_progress", "POST", upload+"/complete", list)
	finish()
	if stored, reserved := storedParts(), owner.reserved(); stored != partSize+30_000 || reserved != stored {
		t.Errorf("%v bytes stored, %v reserved", stored, reserved)
	}

	aborted.Store(0)
	finish = leaves("POST", "uploads", owner.at("/multipart-uploads"), `{"key":"c"}`)
	release := in.holds(`buckets WHERE id = $1`, owner.bucket)
	finish()
	in.eventually("the storage has no upload that Parcel does not know", func() bool { return aborted.Load() == 1 })
	release()

	leaves("POST", "uploadId=", upload+"/complete", string(must[[]byte](t)(json.Marshal(list))))()
	owner.want(200, "POST", upload+"/complete", list)
	in.sweep()
	owner.uses(partSize, 0)
	in.addsUp()
}

type eventfulParts struct {
	storage.Driver
	stored     func() error
	completing func(complete func() error) error
	aborted    atomic.Int64
}

func (d *eventfulParts) CompleteMultipart(ctx context.Context, key, uploadID string, parts []storage.Part) error {
	complete := func() error { return d.Driver.CompleteMultipart(ctx, key, uploadID, parts) }
	if completing := d.completing; completing != nil {
		d.completing = nil
		return completing(complete)
	}
	return complete()
}

func (d *eventfulParts) AbortMultipart(ctx context.Context, key, uploadID string) error {
	d.aborted.Add(1)
	return d.Driver.AbortMultipart(ctx, key, uploadID)
}

func (d *eventfulParts) PutPart(ctx context.Context, key, uploadID string, number int, r io.Reader) (storage.Part, storage.Written, error) {
	part, written, err := d.Driver.PutPart(ctx, key, uploadID, number, r)
	if stored := d.stored; err == nil && stored != nil {
		d.stored = nil
		if err := stored(); err != nil {
			return storage.Part{Number: number}, storage.Written{}, err
		}
	}
	return part, written, err
}

func TestAnUploadTakesNoPartsWhileItCompletes(t *testing.T) {
	t.Parallel()
	in := start(t)
	parts := &eventfulParts{}
	in.wrap = func(d storage.Driver) storage.Driver {
		parts.Driver = d
		return parts
	}
	in.boot()
	in.firstAccount()
	owner := in.tenant("olive")
	place, upload := owner.uploads(), owner.begin("a.bin")
	first := strings.Repeat("a", partSize)
	s3 := "/" + place.name + "/a.bin?uploadId=" + path.Base(upload)
	busyS3 := func(r response) {
		t.Helper()
		if r.StatusCode != 503 || r.s3Code() != "SlowDown" {
			t.Errorf("through S3 = %d %s", r.StatusCode, r.body)
		}
	}
	refused := func() {
		t.Helper()
		owner.refused(409, "part_in_progress", "PUT", upload+"/parts/2", "late")
		busyS3(place.s3.sign(signing{}, "PUT", s3+"&partNumber=2", "late"))
	}

	saved := owner.part(upload, 1, []byte(first))
	list := object{"parts": []object{saved}}
	parts.stored = func() error {
		owner.refused(409, "part_in_progress", "POST", upload+"/complete", list)
		busyS3(place.s3.sign(signing{}, "POST", s3, "<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>"+md5Tag(first)+"</ETag></Part></CompleteMultipartUpload>"))
		owner.part(upload, 3, []byte(first))
		in.exec(`UPDATE upload_reservations SET expires_at = now()`)
		parts.completing = func(func() error) error { return storage.ErrInvalidUpload }
		owner.refused(409, "parts_changed", "POST", upload+"/complete", list)
		return nil
	}
	owner.part(upload, 2, []byte("tail"))

	parts.completing = func(func() error) error {
		refused()
		parts.completing = func(func() error) error { return storage.ErrInvalidUpload }
		owner.refused(409, "parts_changed", "POST", upload+"/complete", list)
		refused()
		return errAnswerLost
	}
	owner.refused(500, "internal_error", "POST", upload+"/complete", list)
	refused()
	if in.count(`SELECT count(*) FROM multipart_uploads WHERE cardinality(completing_until) = 1 AND completing_until[1] - now() BETWEEN '14 minutes' AND '15 minutes'`) != 1 {
		t.Error("a lost answer does not keep parts away for 15 minutes")
	}
	in.exec(`UPDATE multipart_uploads SET completing_until = ARRAY[now()]`)
	owner.part(upload, 2, []byte("other"))

	parts.completing = func(func() error) error {
		parts.completing = func(func() error) error { return errAnswerLost }
		owner.refused(500, "internal_error", "POST", upload+"/complete", list)
		return storage.ErrInvalidUpload
	}
	owner.refused(409, "parts_changed", "POST", upload+"/complete", list)
	refused()
	in.exec(`UPDATE multipart_uploads SET completing_until = ARRAY[now()]`)

	second := make(chan response, 1)
	reached, ended := make(chan struct{}), make(chan struct{})
	parts.completing = func(func() error) error {
		parts.completing = func(func() error) error {
			close(reached)
			<-ended
			return storage.ErrInvalidUpload
		}
		go func() { second <- owner.send("POST", upload+"/complete", list) }()
		<-reached
		return storage.ErrInvalidUpload
	}
	owner.refused(409, "parts_changed", "POST", upload+"/complete", list)
	refused()
	close(ended)
	if r := <-second; r.StatusCode != 409 || r.str("code") != "parts_changed" {
		t.Errorf("the second of two refused completions = %d %s", r.StatusCode, r.body)
	}
	owner.part(upload, 2, []byte("both were refused"))

	arriving := owner.startPart(upload, 2, 10)
	in.eventually("a part arrives", func() bool { return in.count(`SELECT count(*) FROM upload_reservations`) == 1 })
	tx := must[pgx.Tx](t)(in.pool.Begin(t.Context()))
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := tx.Exec(t.Context(), `SELECT FROM upload_reservations FOR UPDATE`); err != nil {
		t.Fatal(err)
	}
	waiting := func(requests int) {
		t.Helper()
		in.eventually(fmt.Sprint(requests, " requests wait for a lock"), func() bool {
			return in.count(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`) == requests
		})
	}
	saving, completing := make(chan response, 1), make(chan response, 1)
	parts.stored = func() error {
		if r := <-completing; r.StatusCode != 409 || r.str("code") != "part_in_progress" {
			t.Errorf("completing while a part is accepted = %d %s", r.StatusCode, r.body)
		}
		return nil
	}
	go func() { saving <- arriving.finish(9) }()
	waiting(1)
	go func() { completing <- owner.send("POST", upload+"/complete", list) }()
	waiting(2)
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if r := <-saving; r.StatusCode != 200 {
		t.Errorf("a part that was accepted first = %d %s", r.StatusCode, r.body)
	}

	parts.completing = func(func() error) error { return storage.ErrInvalidUpload }
	owner.refused(409, "parts_changed", "POST", upload+"/complete", list)
	owner.part(upload, 2, []byte("tail"))

	parts.completing = func(complete func() error) error {
		refused()
		return complete()
	}
	owner.want(200, "POST", upload+"/complete", list)
	owner.refused(404, "not_found", "PUT", upload+"/parts/2", "late")
	in.sweep()
	if on := in.storedBytes(); on != partSize || owner.reserved() != 0 {
		t.Errorf("%d bytes on the disk, %v reserved", on, owner.reserved())
	}
	in.addsUp()
}

func TestASlowCompletionKeepsPartsAway(t *testing.T) {
	t.Parallel()
	in := start(t)
	parts := &eventfulParts{}
	in.wrap = func(d storage.Driver) storage.Driver {
		parts.Driver = d
		return parts
	}
	in.boot()
	in.firstAccount()
	in.hurry(time.Hour, 1)
	owner := in.tenant("olive")
	upload := owner.begin("a")
	list := object{"parts": []object{owner.part(upload, 1, bytes.Repeat([]byte("a"), partSize))}}
	const ends = `SELECT count(*) FROM multipart_uploads WHERE cardinality(completing_until) = 1 AND completing_until[1] - now() > '14 minutes'`
	parts.completing = func(func() error) error {
		for range 2 {
			before := in.text(`SELECT completing_until[1]::text FROM multipart_uploads`)
			in.eventually("the lease is renewed", func() bool { return in.count(ends+` AND completing_until[1] > $1::timestamptz`, before) == 1 })
		}
		in.exec(`UPDATE multipart_uploads SET completing_until = '{}'`)
		in.eventually("a lost lease is renewed", func() bool { return in.count(ends) == 1 })
		owner.refused(409, "part_in_progress", "PUT", upload+"/parts/2", "late")
		return storage.ErrInvalidUpload
	}
	owner.refused(409, "parts_changed", "POST", upload+"/complete", list)
	time.Sleep(3 * in.app.API.Objects.Pace.Renewal)
	owner.part(upload, 2, []byte("tail"))

	var waited string
	parts.completing = func(complete func() error) error {
		if in.count(`SELECT count(*) FROM multipart_uploads WHERE completing_until[1] > $1::timestamptz + interval '15 minutes'`, waited) != 1 {
			t.Error("the lease of a completion began before it had the lock, so another one can have the same")
		}
		return complete()
	}
	release := in.holds(`buckets WHERE id = $1`, owner.bucket)
	completed := make(chan response, 1)
	go func() { completed <- owner.send("POST", upload+"/complete", list) }()
	in.wantWaiting(1)
	waited = in.text(`SELECT clock_timestamp()::text`)
	release()
	if r := <-completed; r.StatusCode != 200 {
		t.Errorf("complete = %d %s", r.StatusCode, r.body)
	}
	in.addsUp()
}

func TestAFileThatOutlivesItsUploadIsDeleted(t *testing.T) {
	t.Parallel()
	in := start(t)
	parts := &eventfulParts{}
	in.wrap = func(d storage.Driver) storage.Driver {
		parts.Driver = d
		return parts
	}
	in.boot()
	in.firstAccount()
	owner := in.tenant("olive")
	for _, answer := range []error{nil, errAnswerLost} {
		upload := owner.begin("a")
		kept := owner.part(upload, 1, []byte("late"))
		key := in.text(`SELECT storage_key FROM multipart_uploads`)
		parts.completing = func(func() error) error {
			owner.want(204, "DELETE", upload, nil)
			in.sweep()
			must[storage.Written](t)(parts.Put(t.Context(), key, strings.NewReader("late")))
			return answer
		}
		if r := owner.send("POST", upload+"/complete", object{"parts": []object{kept}}); r.StatusCode < 400 {
			t.Errorf("completing an upload that was aborted = %d %s", r.StatusCode, r.body)
		}
		if files := in.storedFiles(); files != 0 {
			t.Errorf("%d files that nobody counts after the storage answered %v", files, answer)
		}
	}
	in.addsUp()
}

func TestAFileIsKeptWhenItsUploadExpiresWhileItIsSaved(t *testing.T) {
	t.Parallel()
	in := start(t)
	parts := &eventfulParts{}
	in.wrap = func(d storage.Driver) storage.Driver {
		parts.Driver = d
		return parts
	}
	in.boot()
	in.firstAccount()
	owner := in.tenant("olive")
	upload := owner.begin("a")
	list := object{"parts": []object{owner.part(upload, 1, []byte("kept"))}}
	complete := func() chan response {
		answer := make(chan response, 1)
		go func() { answer <- owner.send("POST", upload+"/complete", list) }()
		return answer
	}
	reached, expired, held := make(chan struct{}), make(chan struct{}), make(chan func(), 1)
	parts.completing = func(func() error) error {
		close(reached)
		<-expired
		return errAnswerLost
	}
	failing := complete()
	<-reached
	parts.completing = func(assemble func() error) error {
		defer func() { held <- in.holds(`buckets WHERE id = $1`, owner.bucket) }()
		return assemble()
	}
	saving := complete()
	release := <-held
	in.wantWaiting(1)
	in.exec(`UPDATE multipart_uploads SET expires_at = now()`)
	close(expired)
	if r := <-failing; r.StatusCode != 500 {
		t.Errorf("the completion without an answer = %d %s", r.StatusCode, r.body)
	}
	release()
	if r := <-saving; r.StatusCode != 200 {
		t.Errorf("the completion that saves the file = %d %s", r.StatusCode, r.body)
	}
	in.sweep()
	if content := owner.want(200, "GET", owner.file("a"), nil).body; string(content) != "kept" {
		t.Errorf("the saved file is %q", content)
	}
	in.addsUp()
}

func TestAFinishedFileHidesNoParts(t *testing.T) {
	t.Parallel()
	if os.Getenv("PARCEL_TEST_S3_DISK") == "" {
		t.Skip("PARCEL_TEST_S3_DISK is not set")
	}
	in, _ := onS3(t)
	in.firstAccount()
	owner := in.tenant("olive")
	const files = 12
	for i := range files {
		upload := owner.begin(fmt.Sprint(i))
		kept := owner.part(upload, 1, []byte("x"))
		owner.part(upload, 2, make([]byte, partSize))
		late := owner.startPart(upload, 3, partSize)
		var group sync.WaitGroup
		group.Go(func() {
			if r := late.finish(partSize - 1); r.StatusCode != 200 && r.StatusCode != 404 && r.StatusCode != 409 {
				t.Errorf("a late part = %d %s", r.StatusCode, r.body)
			}
		})
		if r := owner.complete(upload, kept); r.StatusCode != 200 {
			t.Errorf("complete = %d %s", r.StatusCode, r.body)
		}
		group.Wait()
	}
	in.sweep()
	owner.uses(files, 0)
	if on := in.storedBytes(); on > 1<<20 {
		t.Errorf("%d bytes on the disk of the storage for %d files with one byte", on, files)
	}
	in.adds()
}

func TestPartsOnS3StorageCountUntilTheirUploadEnds(t *testing.T) {
	t.Parallel()
	in, storedParts := onS3(t)
	parts := &eventfulParts{}
	in.wrap = func(d storage.Driver) storage.Driver {
		parts.Driver = d
		return parts
	}
	in.boot()
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.limitBucket(object{"quota_bytes": 20 * partSize})
	counts := func(when string, bytes float64) {
		t.Helper()
		if stored, reserved := storedParts(), owner.reserved(); stored != bytes || reserved != bytes {
			t.Errorf("%s: the storage holds %v bytes and Parcel counts %v, want %v", when, stored, reserved, bytes)
		}
	}
	end := func() response {
		return owner.want(200, "POST", owner.within("/running-uploads/end"), object{"ids": strings.Fields(in.text(`SELECT string_agg(id::text, ' ') FROM upload_reservations`))})
	}
	first, second := strings.Repeat("a", partSize), strings.Repeat("b", partSize)
	upload, place := owner.begin("big.bin"), owner.uploads()

	owner.part(upload, 3, []byte("x"))
	for number := 4; number < 8; number++ {
		owner.refused(422, "validation_failed", "PUT", fmt.Sprintf("%s/parts/%d", upload, number), first[1:])
	}
	counts("after refused small parts", 1)
	other := owner.begin("other.bin")
	var accepted atomic.Int64
	var group sync.WaitGroup
	for number := range 12 {
		group.Go(func() {
			if owner.send("PUT", fmt.Sprintf("%s/parts/%d", other, number+1), "yy").StatusCode == 200 {
				accepted.Add(1)
			}
		})
	}
	group.Wait()
	counts("after twelve small parts at once", 3)
	if accepted.Load() != 1 {
		t.Errorf("%d of twelve small parts were accepted", accepted.Load())
	}

	saved := owner.part(upload, 1, []byte(first))
	owner.refused(422, "validation_failed", "PUT", upload+"/parts/1", "small")
	expire := func() { in.exec(`UPDATE upload_reservations SET expires_at = now()`) }
	for code, lose := range map[string]func(){"upload_ended": func() { end() }, "upload_timeout": func() { expire(); in.sweep() }} {
		replacing := owner.startPart(upload, 1, partSize)
		in.eventually("a part arrives", func() bool { return in.count(`SELECT count(*) FROM upload_reservations`) == 1 })
		lose()
		if r := replacing.finish(partSize - 1); !r.stopped(code) {
			t.Errorf("a part without room = %d %s, want %s", r.StatusCode, r.body, code)
		}
		counts("after a part without room", partSize+3)
	}

	lost, noAnswer := owner.begin("lost.bin"), func() error { return errAnswerLost }
	parts.stored = noAnswer
	owner.refused(500, "internal_error", "PUT", lost+"/parts/1", "x")
	owner.refused(422, "validation_failed", "PUT", lost+"/parts/2", "x")
	owner.part(lost, 4, []byte(first))
	owner.refused(422, "validation_failed", "PUT", lost+"/parts/2", "x")
	owner.part(lost, 1, []byte(first))
	owner.part(lost, 2, []byte("x"))
	parts.stored = func() error {
		expire()
		owner.part(lost, 3, []byte(first))
		return nil
	}
	owner.part(lost, 3, []byte(first))
	owner.want(204, "DELETE", lost, nil)
	in.sweep()
	counts("after an upload with a lost part", partSize+3)

	late := owner.begin("late.bin")
	parts.stored = func() error {
		owner.want(204, "DELETE", late, nil)
		in.sweep()
		parts.aborted.Store(0)
		return nil
	}
	owner.refused(404, "not_found", "PUT", late+"/parts/1", first)
	if parts.aborted.Load() != 1 {
		t.Error("the storage may keep a part that came after the end of its upload")
	}
	counts("after a late part", partSize+3)

	deleted := owner.siblings(1)[0]
	parts.stored = noAnswer
	deleted.refused(500, "internal_error", "PUT", deleted.begin("a")+"/parts/1", first)
	if r := admin.want(200, "POST", instanceOrganizations+"/"+owner.org+"/recount", nil); r.value("buckets_corrected") != 0.0 {
		t.Errorf("a recount with a lost part = %s", r.body)
	}
	deleted.want(204, "DELETE", deleted.at(""), nil)
	owner.deleting(partSize)
	in.sweep()
	owner.deleting(0)
	counts("after a deleted bucket", partSize+3)

	in.hurry(1<<40, 1)
	parts.stored = func() error {
		if r := end(); len(r.items("ended", "")) != 0 || len(r.items("not_running", "")) != 1 {
			t.Errorf("ending a part that has arrived = %s", r.body)
		}
		if running := owner.running(owner.client); len(running.items("data", "id")) != 0 {
			t.Errorf("a part that has arrived is running: %s", running.body)
		}
		return nil
	}
	owner.part(upload, 2, []byte(second))
	counts("after a part that was ended while it was stored", 2*partSize+3)

	parts.stored = func() error {
		owner.refused(409, "part_in_progress", "PUT", upload+"/parts/2", first)
		same := place.s3.sign(signing{}, "PUT", "/"+place.name+"/big.bin?partNumber=2&uploadId="+path.Base(upload), first)
		if same.StatusCode != 503 || same.s3Code() != "SlowDown" {
			t.Errorf("the same part through S3 = %d %s", same.StatusCode, same.body)
		}
		return nil
	}
	middle := owner.part(upload, 2, []byte(second))
	counts("after the same number twice at once", 2*partSize+3)

	in.exec(fmt.Sprintf(`ALTER TABLE multipart_parts ADD CONSTRAINT outage CHECK (size <> %d) NOT VALID`, partSize+1))
	owner.refused(500, "internal_error", "PUT", upload+"/parts/4", first+"c")
	counts("after a part that could not be saved", 3*partSize+4)
	in.exec(`ALTER TABLE multipart_parts DROP CONSTRAINT outage`)
	owner.part(upload, 4, []byte(first))
	if stored, reserved := storedParts(), owner.reserved(); stored != 3*partSize+3 || reserved != 3*partSize+4 {
		t.Errorf("after a smaller part in its place: %v stored, %v reserved", stored, reserved)
	}

	parts.stored = noAnswer
	owner.refused(500, "internal_error", "PUT", upload+"/parts/5", first)
	owner.part(upload, 5, []byte(first))
	parts.stored = func() error {
		expire()
		in.sweep()
		return nil
	}
	owner.refused(408, "upload_timeout", "PUT", upload+"/parts/6", first)
	if stored, reserved := storedParts(), owner.reserved(); stored != 5*partSize+3 || reserved != 5*partSize+4 {
		t.Errorf("after a lost answer and a lost room: %v stored, %v reserved", stored, reserved)
	}
	in.addsUp()

	tail := owner.want(200, "GET", upload, nil).value("parts").([]any)[2].(map[string]any)
	owner.want(200, "POST", upload+"/complete", object{"parts": []object{saved, middle, {"number": 3, "checksum_sha256": tail["checksum_sha256"]}}})
	if got := owner.want(200, "GET", owner.file("big.bin"), nil); string(got.body) != first+second+"x" {
		t.Errorf("the file has %d other bytes", len(got.body))
	}
	owner.want(204, "DELETE", other, nil)
	in.sweep()
	counts("after both uploads ended", 0)
	in.addsUp()
}
