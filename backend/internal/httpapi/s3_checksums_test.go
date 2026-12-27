package httpapi_test

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/checksum"
)

func sumOf(a checksum.Algorithm, content string) string {
	h := a.New()
	h.Write([]byte(content))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func onePart(etag, sum string) string {
	return "<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>" + etag + "</ETag>" + sum + "</Part></CompleteMultipartUpload>"
}

func TestS3ChecksumsDoNotDependOnTheETag(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.tenant("alice")
	key := alice.s3(authz.S3Scopes, nil, nil)
	const content = "what the client sends"
	md5Sum := md5.Sum([]byte(content))
	reads := func(a checksum.Algorithm, path, value, kind, etag string) {
		t.Helper()
		for _, method := range []string{"GET", "HEAD"} {
			r := key.sign(signing{}, method, path, "", "X-Amz-Checksum-Mode: ENABLED")
			if r.StatusCode != 200 || r.Header.Get(a.Header()) != value || r.Header.Get("X-Amz-Checksum-Type") != kind || r.Header.Get("ETag") != etag {
				t.Errorf("%s %s: %d %v, want %s %s %s", method, path, r.StatusCode, r.Header, value, kind, etag)
			}
			for _, other := range checksum.All {
				if other != a && r.Header.Get(other.Header()) != "" {
					t.Errorf("%s %s has a checksum with %s too", method, path, other)
				}
			}
			if r := key.okS3(method, path, ""); r.Header.Get(a.Header()) != "" {
				t.Errorf("%s %s has a checksum nobody asked for", method, path)
			}
		}
	}
	for _, a := range checksum.All {
		value, single := sumOf(a, content), "/files/single-"+string(a)
		etag := fmt.Sprintf(`"%x"`, md5Sum)
		if r := key.sign(signing{}, "PUT", single, content, a.Header()+": "+value); r.StatusCode != 200 || r.Header.Get(a.Header()) != value || r.Header.Get("ETag") != etag {
			t.Errorf("%s: PUT = %d %v %s", a, r.StatusCode, r.Header, r.body)
		}
		key.refusedS3(400, "BadDigest", signing{}, "PUT", single, content, a.Header()+": "+sumOf(a, "something else"))
		reads(a, single, value, "FULL_OBJECT", etag)

		name := "/files/parts-" + string(a)
		created := key.sign(signing{}, "POST", name+"?uploads", "", "X-Amz-Checksum-Algorithm: "+string(a))
		_, rest, _ := strings.Cut(string(created.body), "<UploadId>")
		id, _, found := strings.Cut(rest, "</UploadId>")
		if !found {
			t.Fatalf("%s: create = %d %s", a, created.StatusCode, created.body)
		}
		at := name + "?uploadId=" + id
		part := key.sign(signing{}, "PUT", at+"&partNumber=1", content, a.Header()+": "+value).Header.Get("ETag")
		element := func(value string) string { return fmt.Sprintf("<Checksum%s>%s</Checksum%s>", a, value, a) }
		if listed := key.okS3("GET", at, ""); !strings.Contains(string(listed.body), element(value)) {
			t.Errorf("%s: parts = %s", a, listed.body)
		}
		key.refusedS3(400, "InvalidPart", signing{}, "POST", at, onePart(part, element(sumOf(a, "something else"))))

		sum, _ := base64.StdEncoding.DecodeString(value)
		wholeMD5 := md5.Sum(md5Sum[:])
		whole, kind, etag := sumOf(a, string(sum))+"-1", "COMPOSITE", fmt.Sprintf(`"%x-1"`, wholeMD5)
		if a == checksum.CRC64NVME {
			whole, kind = value, "FULL_OBJECT"
		}
		key.refusedS3(400, "BadDigest", signing{}, "POST", at, onePart(part, element(value)), a.Header()+": "+sumOf(a, "something else")+"-1")
		done := key.sign(signing{}, "POST", at, onePart(part, element(value)), a.Header()+": "+whole)
		if done.StatusCode != 200 || !strings.Contains(string(done.body), element(whole)) || !strings.Contains(string(done.body), "<ChecksumType>"+kind+"<") {
			t.Errorf("%s: complete = %d %s", a, done.StatusCode, done.body)
		}
		reads(a, name, whole, kind, etag)
	}
	if left := in.count(`SELECT count(*) FROM objects WHERE client_checksum IS NULL`); left != 0 {
		t.Errorf("%d objects without the checksum of the client", left)
	}
	key.okS3("PUT", "/files/single-CRC32", "without a checksum")
	reads(checksum.SHA256, "/files/single-CRC32", sumOf(checksum.SHA256, "without a checksum"), "FULL_OBJECT", fmt.Sprintf(`"%x"`, md5.Sum([]byte("without a checksum"))))
}

func TestARepeatedCompletionNamesTheSameUpload(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	key := in.tenant("alice").s3(authz.S3Scopes, nil, nil)
	upload := func() (at, etag string) {
		at = strings.Replace(key.multipart("big"), "partNumber=1&", "", 1)
		return at, key.okS3("PUT", at+"&partNumber=1", "content").Header.Get("ETag")
	}
	at, etag := upload()
	raw, err := hex.DecodeString(strings.Trim(etag, `"`))
	if err != nil || len(raw) != md5.Size {
		t.Fatalf("etag = %s", etag)
	}
	key.refusedS3(400, "InvalidPart", signing{}, "POST", at, onePart(strings.ToUpper(etag), ""))
	first := key.okS3("POST", at, onePart(etag, ""))
	if again := key.okS3("POST", at, onePart(strings.Trim(etag, `"`), "")); string(again.body) != string(first.body) {
		t.Errorf("first %s, then %s", first.body, again.body)
	}
	key.refusedS3(404, "NoSuchUpload", signing{}, "POST", at, onePart(`"another"`, ""))
	key.refusedS3(404, "NoSuchUpload", signing{}, "POST", "/files/big?uploadId=2f1c5c0e-7d8e-4a55-9d0a-0d6b8a5a8f11", onePart(etag, ""))
	aborted, same := upload()
	key.okS3("DELETE", aborted, "")
	key.refusedS3(404, "NoSuchUpload", signing{}, "POST", aborted, onePart(same, ""))
	key.okS3("PUT", "/files/big", "newer")
	key.refusedS3(404, "NoSuchUpload", signing{}, "POST", at, onePart(etag, ""))
}

func TestETagsOfAttachedFilesStayAsTheyAre(t *testing.T) {
	t.Parallel()
	files, source := newShelf(t, "content")
	tags := map[string]string{
		"kms.txt": `"b0GuS+/not:hex_AT-all=="`, "parts.txt": `"9b2cf535f27731c974343645a3985328-7"`, "plain.txt": `"9a0364b9e99bb480dd25e1f0284c8555"`,
		"upper.txt": `"9A0364B9E99BB480DD25E1F0284C8555"`, "wrong.txt": `"00000000000000000000000000000000"`,
	}
	for name, etag := range tags {
		files.store(name, version{content: "content", etag: etag, at: modified})
	}
	in := start(t, trusting(source["endpoint"]))
	in.firstAccount()
	owner := in.tenant("olive").attachTo(source)
	owner.synced("ready", float64(len(tags)))
	owner.synced("ready", float64(len(tags)))
	key := owner.s3(authz.S3Scopes, nil, nil)
	listing := strings.ReplaceAll(string(key.okS3("GET", "/elsewhere?list-type=2", "").body), "&#34;", `"`)
	for name, etag := range tags {
		if got := owner.want(200, "GET", owner.at("/objects/metadata?key="+name), nil); got.str("etag") != etag || got.value("checksum_sha256") != nil {
			t.Errorf("%s = %s", name, got.body)
		}
		for _, method := range []string{"GET", "HEAD"} {
			r := key.sign(signing{}, method, "/elsewhere/"+name, "", "X-Amz-Checksum-Mode: ENABLED")
			if r.StatusCode != 200 || r.Header.Get("ETag") != etag || r.Header.Get("X-Amz-Checksum-Type") != "" {
				t.Errorf("%s %s = %d %v", method, name, r.StatusCode, r.Header)
			}
		}
		if r := key.sign(signing{}, "GET", "/elsewhere/"+name, "", "If-None-Match: "+etag); r.StatusCode != 304 {
			t.Errorf("%s with its own ETag = %d", name, r.StatusCode)
		}
		if !strings.Contains(listing, "<ETag>"+etag+"</ETag>") {
			t.Errorf("%s is not listed with %s: %s", name, etag, listing)
		}
	}
}
