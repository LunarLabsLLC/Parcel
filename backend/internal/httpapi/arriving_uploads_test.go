package httpapi_test

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/filesystem"
)

func (u uploads) signedS3(path string) string {
	u.in.t.Helper()
	return u.s3.prepare(presigned, "PUT", "/"+u.name+"/"+path, "").URL.String()
}

func (u uploads) startS3(key string) string {
	u.in.t.Helper()
	var started struct{ UploadId string }
	if err := xml.Unmarshal(u.s3.okS3("POST", "/"+u.name+"/"+key+"?uploads", "").body, &started); err != nil {
		u.in.t.Fatal(err)
	}
	return key + "?uploadId=" + started.UploadId
}

func (in *instance) temporary() int {
	in.t.Helper()
	found, err := filepath.Glob(filepath.Join(in.files, "tmp", "*"))
	if err != nil {
		in.t.Fatal(err)
	}
	return len(found)
}

func TestArrivingBytesBelongToTheirRequest(t *testing.T) {
	t.Parallel()
	const old, arriving = 40_000, 50_000
	type step func(admin *client, place uploads) (held sending, meanwhile func())
	replace := func(overS3 bool, meanwhile func(admin *client, place uploads)) step {
		return func(admin *client, place uploads) (sending, func()) {
			place.put("a", strings.Repeat("o", old))
			if overS3 {
				return place.s3.hold(place.signedS3("a"), arriving, 4096), func() { meanwhile(admin, place) }
			}
			return place.hold(place.file("a"), arriving, 4096), func() { meanwhile(admin, place) }
		}
	}
	for name, tc := range map[string]struct {
		start  step
		used   float64
		status int
		stays  float64
	}{
		"abort": {func(_ *client, place uploads) (sending, func()) {
			upload := place.begin("a")
			return place.hold(upload+"/parts/1", arriving, 4096), func() { place.want(204, "DELETE", upload, nil) }
		}, 0, 404, 0},
		"abort over S3": {func(_ *client, place uploads) (sending, func()) {
			upload := place.startS3("a")
			return place.s3.hold(place.signedS3(upload+"&partNumber=1"), arriving, 4096), func() { place.s3.okS3("DELETE", "/"+place.name+"/"+upload, "") }
		}, 0, 404, 0},
		"complete": {func(_ *client, place uploads) (sending, func()) {
			upload := place.begin("a")
			part := place.part(upload, 1, make([]byte, partSize))
			return place.hold(upload+"/parts/2", arriving, 4096), func() { place.want(200, "POST", upload+"/complete", object{"parts": []object{part}}) }
		}, partSize, 404, partSize},
		"complete over S3": {func(_ *client, place uploads) (sending, func()) {
			upload := place.startS3("a")
			part := place.s3.okS3("PUT", "/"+place.name+"/"+upload+"&partNumber=1", strings.Repeat("x", partSize)).Header.Get("ETag")
			return place.s3.hold(place.signedS3(upload+"&partNumber=2"), arriving, 4096), func() {
				place.s3.okS3("POST", "/"+place.name+"/"+upload, "<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>"+part+"</ETag></Part></CompleteMultipartUpload>")
			}
		}, partSize, 404, partSize},
		"delete the old file":               {replace(false, func(_ *client, place uploads) { place.want(204, "DELETE", place.at("/objects?key=a"), nil) }), 0, 201, arriving},
		"delete the old file over S3":       {replace(true, func(_ *client, place uploads) { place.s3.okS3("DELETE", "/"+place.name+"/a", "") }), 0, 200, arriving},
		"make the old file smaller":         {replace(false, func(_ *client, place uploads) { place.put("a", "x") }), 1, 200, arriving},
		"make the old file smaller over S3": {replace(true, func(_ *client, place uploads) { place.s3.okS3("PUT", "/"+place.name+"/a", "x") }), 1, 200, arriving},
		"remove the old file as the operator": {replace(false, func(admin *client, place uploads) {
			admin.act(admin.onlyCase(""), object{"action": "remove", "owner_notice": "Removed."})
		}), 0, 201, arriving},
		"delete the bucket": {func(_ *client, place uploads) (sending, func()) {
			return place.hold(place.file("a"), arriving, 4096), func() { place.want(204, "DELETE", place.at(""), nil) }
		}, 0, 404, 0},
		"delete the bucket over S3": {func(_ *client, place uploads) (sending, func()) {
			return place.s3.hold(place.signedS3(place.startS3("a")+"&partNumber=1"), arriving, 4096), func() { place.want(204, "DELETE", place.at(""), nil) }
		}, 0, 404, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := start(t)
			admin := in.firstAccount()
			owner := in.tenant("olive")
			place := owner.siblings(1)[0].uploads()
			quota := 100_000 + int(tc.used)
			admin.limits(owner.org, limits{}, limits{quota, 2})
			owner.want(200, "PATCH", owner.at(""), object{"visibility": "public"})
			held, meanwhile := tc.start(admin, place)
			if name == "remove the old file as the operator" {
				place.publish()
				in.report(place.publicURL("a"), "illegal")
			}
			owner.in.eventually("the upload has its room", func() bool { return place.reserved() >= arriving && in.temporary() == 1 })
			meanwhile()
			owner.uses(tc.used, arriving)
			if tc.status == 201 {
				owner.has(0, 1)
			}
			full := strings.Repeat("x", quota-arriving-int(tc.used)+1)
			owner.refused(507, "organization_quota_exceeded", "PUT", owner.file("more"), full)
			owner.s3(authz.S3Scopes, nil, nil).refusedS3(403, "QuotaExceeded", signing{}, "PUT", "/files/more", full)
			if r := held.finish(arriving - 4096); r.StatusCode != tc.status {
				t.Errorf("the upload = %d %s, want %d", r.StatusCode, r.body, tc.status)
			}
			owner.uses(tc.stays, 0)
			in.sweep()
			owner.want(201, "PUT", owner.file("more"), strings.Repeat("x", quota-int(tc.stays)))
			if stored := in.storedBytes(); name != "remove the old file as the operator" && stored != int64(quota) {
				t.Errorf("%d bytes on disk, want %d", stored, quota)
			}
			in.adds()
		})
	}
}

func TestRoomInADeletedBucketComesBackAfterACrash(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 100_000)
	place := owner.siblings(1)[0]
	held := place.hold(place.file("a"), 90_000, 4096)
	part := place.hold(place.begin("parts")+"/parts/1", 5_000, 4096)
	owner.uses(0, 95_000)
	owner.want(204, "DELETE", place.at(""), nil)
	owner.uses(0, 95_000)
	in.sweep()
	owner.uses(0, 95_000)
	owner.want(204, "DELETE", owner.at(""), nil)
	owner.want(204, "DELETE", owner.within("/projects/"+owner.project), nil)
	owner.uses(0, 95_000)
	owner.refused(409, "organization_not_empty", "DELETE", owner.within(""), nil)
	in.exec(`UPDATE upload_reservations SET expires_at = now()`)
	in.sweep()
	owner.uses(0, 0)
	for late, left := range map[sending]int{held: 90_000 - 4096, part: 5_000 - 4096} {
		if r := late.finish(left); r.StatusCode != 404 {
			t.Errorf("an upload to a deleted bucket = %d %s", r.StatusCode, r.body)
		}
	}
	in.sweep()
	if stored := in.storedBytes(); stored != 0 {
		t.Errorf("%d bytes on disk", stored)
	}
	owner.want(204, "DELETE", owner.within(""), nil)
}

func TestTemporaryFilesOfACrashGoWithoutHarmToUploads(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	place := owner.uploads()
	size := 90_000
	arriving := []sending{
		place.hold(place.file("browser"), size, 4096),
		place.s3.hold(place.signedS3("s3"), size, 4096),
		place.hold(place.begin("parts")+"/parts/1", size, 4096),
		place.s3.hold(place.signedS3(place.startS3("s3-parts")+"&partNumber=1"), size, 4096),
	}
	owner.uses(0, float64(4*size))
	in.eventually("every upload has its file", func() bool { return in.temporary() == len(arriving) })
	if err := os.WriteFile(filepath.Join(in.files, "tmp", "crashed"), []byte(strings.Repeat("x", 100_000)), 0o600); err != nil {
		t.Fatal(err)
	}
	second, err := filesystem.New(in.files)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if n := in.temporary(); n != len(arriving) {
		t.Errorf("%d temporary files after a start, want those of %d uploads", n, len(arriving))
	}
	abandoned := filepath.Join(in.files, "tmp", "abandoned")
	if err := os.WriteFile(abandoned, []byte("half"), 0o600); err != nil {
		t.Fatal(err)
	}
	yesterday := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(abandoned, yesterday, yesterday); err != nil {
		t.Fatal(err)
	}
	in.sweep()
	if n := in.temporary(); n != len(arriving) {
		t.Errorf("%d temporary files after the maintenance, want those of %d uploads", n, len(arriving))
	}
	for i, upload := range arriving {
		if r := upload.finish(size - 4096); r.StatusCode >= 300 {
			t.Errorf("upload %d = %d %s", i, r.StatusCode, r.body)
		}
	}
	owner.uses(float64(2*size), float64(2*size))
	if stored := in.storedBytes(); stored != int64(4*size) {
		t.Errorf("%d bytes on disk", stored)
	}
}
