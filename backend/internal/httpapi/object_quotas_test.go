package httpapi_test

import (
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

const fullOfFiles = "The organization has as many files as its quota allows. Delete files, or ask the operator of this instance for more."

type uploads struct {
	tenant
	name string
	key  *client
	s3   s3Client
}

func (tn tenant) uploads() uploads {
	tn.in.t.Helper()
	_, token := tn.key(authz.Set{authz.ObjectRead, authz.ObjectWrite}, nil)
	return uploads{tenant: tn, name: tn.want(200, "GET", tn.at(""), nil).str("name"), key: tn.in.keyClient(token), s3: tn.s3(authz.S3Scopes, nil, nil)}
}

var ways = []string{"browser", "browser without a length", "API key", "share link", "signed URL", "browser in parts", "S3", "S3 presigned", "S3 copy", "S3 in parts"}

func (u uploads) send(way, key, content string) response {
	u.in.t.Helper()
	path := "/" + u.name + "/" + key
	switch way {
	case "browser":
		return u.client.send("PUT", u.file(key), content)
	case "browser without a length":
		return u.client.send("PUT", u.file(key), io.MultiReader(strings.NewReader(content)))
	case "API key":
		return u.key.send("PUT", u.file(key), content)
	case "share link":
		return u.client.send("POST", u.at("/shares?filename="+key), content)
	case "signed URL":
		return u.in.visitor().send("PUT", u.presign(object{"method": "PUT", "key": key}).str("url"), content)
	case "browser in parts":
		created := u.client.send("POST", u.at("/multipart-uploads"), object{"key": key})
		if created.StatusCode != 201 {
			return created
		}
		upload := u.at("/multipart-uploads/" + created.str("id"))
		part := u.client.send("PUT", upload+"/parts/1", content)
		if part.StatusCode != 200 {
			u.want(204, "DELETE", upload, nil)
			return part
		}
		return u.client.send("POST", upload+"/complete", object{"parts": []object{{"number": 1, "checksum_sha256": part.str("checksum_sha256")}}})
	case "S3":
		return u.s3.sign(signing{}, "PUT", path, content)
	case "S3 presigned":
		return u.s3.sign(presigned, "PUT", path, content)
	case "S3 copy":
		return u.s3.sign(signing{}, "PUT", path, "", "X-Amz-Copy-Source: /"+u.name+"/source-"+fmt.Sprint(len(content)))
	case "S3 in parts":
		created := u.s3.sign(signing{}, "POST", path+"?uploads", "")
		var started struct{ UploadId string }
		if created.StatusCode != 200 || xml.Unmarshal(created.body, &started) != nil {
			return created
		}
		upload := path + "?uploadId=" + started.UploadId
		part := u.s3.sign(signing{}, "PUT", path+"?partNumber=1&uploadId="+started.UploadId, content)
		if part.StatusCode != 200 {
			u.s3.okS3("DELETE", upload, "")
			return part
		}
		return u.s3.sign(signing{}, "POST", upload, "<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>"+part.Header.Get("ETag")+"</ETag></Part></CompleteMultipartUpload>")
	}
	u.in.t.Fatalf("no way to upload is called %s", way)
	return response{}
}

func (u uploads) isRefused(way, key, content, code, message string) {
	u.in.t.Helper()
	r := u.send(way, key, content)
	status, got := 507, ""
	if strings.HasPrefix(way, "S3") {
		status, code, got = 403, "QuotaExceeded", r.s3Code()
	} else if r.StatusCode >= 400 {
		got = r.str("code")
	}
	if r.StatusCode != status || got != code || !strings.Contains(string(r.body), message) {
		u.in.t.Errorf("%s = %d %s, want %d %s: %s", way, r.StatusCode, r.body, status, code, message)
	}
}

func (tn tenant) has(files, uploads float64) {
	tn.in.t.Helper()
	var total response
	tn.in.eventually(fmt.Sprintf("%v files and %v uploads", files, uploads), func() bool {
		total = tn.want(200, "GET", tn.within("/usage"), nil)
		return total.value("total.object_count") == files && total.value("total.reserved_objects") == uploads
	})
}

func TestEmptyFilesDoNotGetAroundTheQuota(t *testing.T) {
	t.Parallel()
	inOneProject := func(owner tenant) []tenant { return append(owner.siblings(2), owner) }
	inAll := func(owner tenant) []tenant { return owner.buckets(3) }
	for name, tc := range map[string]struct {
		limit   func(admin *client, owner tenant)
		code    string
		message string
		places  func(owner tenant) []tenant
	}{
		"bucket": {func(_ *client, owner tenant) { owner.want(200, "PATCH", owner.at(""), object{"quota_objects": 24}) }, "object_quota_exceeded",
			"The bucket has as many files as its quota allows. Delete files, or ask an owner of the organization for more.", func(owner tenant) []tenant { return []tenant{owner} }},
		"project, and nothing else": {func(admin *client, owner tenant) {
			admin.in.boot(withoutDefaults...)
			owner.limitProject(object{"quota_objects": 24})
		}, "project_object_quota_exceeded",
			"The project has as many files as its quota allows. Delete files, or ask an owner of the organization for more.", inOneProject},
		"organization, by its owners": {func(_ *client, owner tenant) { owner.limitOwn(object{"quota_objects": 24}) }, "organization_object_quota_exceeded",
			"The organization has as many files as its quota allows. Delete files, or ask an owner of the organization for more.", inAll},
		"organization, by the operator": {func(admin *client, owner tenant) { admin.limits(owner.org, limits{}, limits{files: 24}) }, "organization_object_quota_exceeded", fullOfFiles, inAll},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := start(t)
			admin := in.firstAccount()
			owner := in.tenant("olive")
			var places []uploads
			for _, place := range tc.places(owner) {
				places = append(places, place.uploads())
			}
			for _, place := range places {
				place.put("source-0", "")
			}
			tc.limit(admin, owner)
			var wg sync.WaitGroup
			for i := range 6 * len(ways) {
				place, way := places[i%len(places)], ways[i%len(ways)]
				wg.Go(func() {
					r := place.send(way, fmt.Sprint(i), "")
					if r.StatusCode >= 300 && !strings.Contains(string(r.body), tc.message) {
						t.Errorf("%s = %d %s", way, r.StatusCode, r.body)
					}
				})
			}
			wg.Wait()
			if stored := in.count(`SELECT count(*) FROM objects`); stored != 24 {
				t.Errorf("%d files are stored within a quota of 24", stored)
			}
			owner.has(24, 0)
			for i, way := range ways {
				places[i%len(places)].isRefused(way, "more", "", tc.code, tc.message)
			}
			owner.has(24, 0)
			in.adds()
			in.sweep()
			if stored := in.storedFiles(); stored != 24 {
				t.Errorf("%d files on disk", stored)
			}
		})
	}
}

func TestUploadsUnderWayCountAsFiles(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a", "old")
	admin.limits(owner.org, limits{}, limits{files: 4})
	refused := func() {
		t.Helper()
		owner.refused(507, "organization_object_quota_exceeded", "PUT", owner.file("new"), "")
		owner.refused(507, "organization_object_quota_exceeded", "POST", owner.at("/multipart-uploads"), object{"key": "a"})
	}
	first, second := owner.begin("parts"), owner.begin("parts")
	owner.has(1, 2)
	held := owner.hold(owner.file("held"), 5000, 4096)
	owner.has(1, 3)
	refused()
	part := owner.part(first, 1, []byte("x"))
	owner.want(200, "POST", first+"/complete", object{"parts": []object{part}})
	owner.has(2, 2)
	refused()
	replaces := owner.hold(owner.file("a"), 5000, 4096)
	owner.uses(4, 5000+5000)
	owner.has(2, 2)
	owner.refused(507, "organization_object_quota_exceeded", "PUT", owner.file("a"), "x")
	if r := replaces.finish(5000 - 4096); r.StatusCode != 200 {
		t.Errorf("replacement = %d %s", r.StatusCode, r.body)
	}
	owner.want(200, "PUT", owner.file("a"), strings.Repeat("y", 200))
	_ = held.body.CloseWithError(io.ErrUnexpectedEOF)
	<-held.answer
	owner.has(2, 1)
	owner.want(204, "DELETE", second, nil)
	owner.has(2, 0)

	owner.begin("forgotten")
	stuck := owner.hold(owner.file("stuck"), 5000, 4096)
	owner.has(2, 2)
	refused()
	in.exec(`UPDATE multipart_uploads SET expires_at = now()`)
	in.exec(`UPDATE upload_reservations SET expires_at = now()`)
	in.sweep()
	owner.has(2, 0)
	owner.put("b", "")
	owner.put("c", "")
	if r := stuck.finish(5000 - 4096); r.StatusCode != 507 || r.str("code") != "organization_object_quota_exceeded" {
		t.Errorf("an upload that lost its room = %d %s", r.StatusCode, r.body)
	}
	owner.want(204, "DELETE", owner.at("/objects?key=c"), nil)
	last := owner.hold(owner.file("last"), 5000, 4096)
	owner.has(3, 1)
	in.exec(`UPDATE upload_reservations SET expires_at = now()`)
	in.sweep()
	if r := last.finish(5000 - 4096); r.StatusCode != 201 {
		t.Errorf("an upload that lost its room and still fits = %d %s", r.StatusCode, r.body)
	}
	owner.has(4, 0)
	in.adds()
}

func TestEachQuotaStopsWhatNeedsMore(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	place := owner.uploads()
	for _, key := range []string{"a", "b", "c"} {
		owner.put(key, strings.Repeat("x", 100))
	}
	place.put("source-10", strings.Repeat("x", 10))
	upload := owner.begin("parts")
	part := owner.part(upload, 1, []byte(strings.Repeat("p", 50)))
	storageMessage, filesMessage := "This upload does not fit in the storage quota of the ", " has as many files as its quota allows."
	allowed := limits{}
	owners, operator := " Delete files, or ask an owner of the organization for more.", " Delete files, or ask the operator of this instance for more."
	for _, tc := range []struct {
		name                          string
		bucket, project, own, allowed limits
		code, message                 string
	}{
		{"organization has too many files", limits{}, limits{}, limits{}, limits{nil, 2}, "organization_object_quota_exceeded", "The organization" + filesMessage + operator},
		{"its owners allow fewer files", limits{}, limits{}, limits{nil, 2}, limits{nil, 3}, "organization_object_quota_exceeded", "The organization" + filesMessage + owners},
		{"project has too many files", limits{}, limits{nil, 2}, limits{}, limits{}, "project_object_quota_exceeded", "The project" + filesMessage + owners},
		{"bucket has too many files", limits{nil, 2}, limits{}, limits{}, limits{}, "object_quota_exceeded", "The bucket" + filesMessage + owners},
		{"organization is exactly full of files", limits{}, limits{}, limits{}, limits{1000, 5}, "organization_object_quota_exceeded", "The organization" + filesMessage + operator},
		{"all levels are full of files", limits{nil, 5}, limits{nil, 5}, limits{nil, 5}, limits{nil, 5}, "object_quota_exceeded", "The bucket" + filesMessage + owners},
		{"all but the bucket are full of files", limits{nil, 6}, limits{nil, 5}, limits{nil, 5}, limits{nil, 5}, "project_object_quota_exceeded", "The project" + filesMessage + owners},
		{"the owners allow as much as the operator", limits{}, limits{}, limits{nil, 5}, limits{nil, 5}, "organization_object_quota_exceeded", "The organization" + filesMessage + operator},
		{"project has less room for files", limits{nil, 4}, limits{nil, 2}, limits{nil, 3}, limits{nil, 3}, "project_object_quota_exceeded", "The project" + filesMessage + owners},
		{"organization has less room for files", limits{nil, 4}, limits{nil, 4}, limits{}, limits{nil, 3}, "organization_object_quota_exceeded", "The organization" + filesMessage + operator},
		{"storage comes before files", limits{nil, 2}, limits{nil, 2}, limits{}, limits{300, nil}, "organization_quota_exceeded", storageMessage + "organization." + operator},
		{"its owners allow less storage", limits{}, limits{}, limits{300, nil}, limits{301, nil}, "organization_quota_exceeded", storageMessage + "organization." + owners},
		{"project has too many bytes and room for files", limits{}, limits{300, 100}, limits{}, limits{1000, 100}, "project_quota_exceeded", storageMessage + "project." + owners},
		{"bucket has too many bytes and room for files", limits{300, 100}, limits{}, limits{}, limits{1000, 100}, "quota_exceeded", storageMessage + "bucket." + owners},
	} {
		admin.limits(owner.org, allowed, limits{})
		owner.want(200, "PATCH", owner.at(""), tc.bucket.object())
		owner.limitProject(tc.project.object())
		owner.limitOwn(tc.own.object())
		admin.limits(owner.org, limits{}, tc.allowed)
		allowed = tc.allowed
		for _, way := range ways {
			place.isRefused(way, "more", strings.Repeat("x", 10), tc.code, tc.message)
		}
		owner.want(200, "GET", owner.file("a"), nil)
		if full := strings.Contains(tc.name, "full of files") || tc.name == "the owners allow as much as the operator"; full {
			in.sweep()
			owner.want(200, "PUT", owner.file("a"), strings.Repeat("y", 100))
		} else {
			owner.refused(507, tc.code, "PUT", owner.file("a"), "y")
			owner.refused(507, tc.code, "PUT", upload+"/parts/2", "x")
		}
	}
	owner.want(200, "POST", upload+"/complete", object{"parts": []object{part}})
	for _, key := range []string{"a", "b", "c", "parts"} {
		owner.want(204, "DELETE", owner.at("/objects?key="+key), nil)
	}
	in.sweep()
	for _, way := range ways {
		if r := place.send(way, "fits-"+fmt.Sprint(slices.Index(ways, way)), strings.Repeat("x", 10)); r.StatusCode >= 300 {
			t.Errorf("%s below every quota = %d %s", way, r.StatusCode, r.body)
		}
	}
	in.adds()
}
