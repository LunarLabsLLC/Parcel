package httpapi_test

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type version struct {
	content string
	etag    string
	at      time.Time
}

type shelf struct {
	mu     sync.Mutex
	files  map[string]version
	outage http.HandlerFunc
}

func newShelf(t *testing.T, content string, keys ...string) (*shelf, object) {
	t.Helper()
	s := &shelf{files: map[string]version{}}
	for _, key := range keys {
		s.files[key] = version{content: content, etag: `"first-` + key + `"`, at: modified}
	}
	return s, pretender(t, s.answer)
}

func (s *shelf) change(change func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change()
}

func (s *shelf) breakDown(outage http.HandlerFunc) {
	s.change(func() { s.outage = outage })
}

func (s *shelf) store(key string, v version) {
	s.change(func() { s.files[key] = v })
}

func (s *shelf) page(q url.Values) listing {
	s.mu.Lock()
	defer s.mu.Unlock()
	limit, _ := strconv.Atoi(q.Get("max-keys"))
	after := cmp.Or(q.Get("continuation-token"), q.Get("start-after"))
	out := listing{Name: "files", Prefix: q.Get("prefix")}
	for _, key := range slices.Sorted(maps.Keys(s.files)) {
		if !strings.HasPrefix(key, out.Prefix) || key <= after {
			continue
		}
		if len(out.Contents) == limit {
			out.IsTruncated, out.NextContinuationToken = true, out.Contents[limit-1].Key
			break
		}
		f := s.files[key]
		out.Contents = append(out.Contents, entry{Key: key, LastModified: f.at, ETag: f.etag, Size: int64(len(f.content))})
	}
	return out
}

func (s *shelf) answer(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	outage := s.outage
	f, found := s.files[strings.TrimPrefix(r.URL.Path, "/files/")]
	s.mu.Unlock()
	switch {
	case outage != nil:
		outage(w, r)
	case r.URL.Query().Has("list-type"):
		answerXML(w, s.page(r.URL.Query()))
	case !found:
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
	default:
		w.Header().Set("ETag", f.etag)
		http.ServeContent(w, r, "", f.at, strings.NewReader(f.content))
	}
}

func (tn tenant) idOf(key string) string {
	tn.in.t.Helper()
	return tn.want(200, "GET", tn.at("/objects/metadata?key="+key), nil).str("id")
}

func TestAnOutageOfTheStorageLosesNothing(t *testing.T) {
	t.Parallel()
	const page = "<html>Back soon</html>"
	says := func(status int, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		}
	}
	static := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"static"`)
		w.Header().Set("Content-Type", "text/html")
		r.Header.Del("If-Match")
		http.ServeContent(w, r, "", modified, strings.NewReader(page))
	}
	for name, outage := range map[string]func(*shelf) http.HandlerFunc{
		"404 of a proxy":       func(*shelf) http.HandlerFunc { return says(404, "no such app") },
		"404 of the storage":   func(*shelf) http.HandlerFunc { return says(404, "<Error><Code>NoSuchBucket</Code></Error>") },
		"page without a date":  func(*shelf) http.HandlerFunc { return says(200, page) },
		"static page":          func(*shelf) http.HandlerFunc { return static },
		"server error":         func(*shelf) http.HandlerFunc { return says(503, page) },
		"empty answer":         func(*shelf) http.HandlerFunc { return says(200, "") },
		"half of the requests": func(s *shelf) http.HandlerFunc { return halfBroken(s) },
		"answer to another question": func(*shelf) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Has("list-type") {
					answerXML(w, listing{Name: "files", Prefix: "elsewhere/"})
					return
				}
				w.WriteHeader(404)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			keys := []string{"a.txt", "b.txt", "c.txt"}
			files, source := newShelf(t, "content", keys...)
			in := start(t, trusting(source["endpoint"]))
			admin := in.firstAccount()
			owner := in.tenant("olive").attachTo(source)
			owner.synced("ready", 3)
			ids := map[string]string{}
			for _, key := range keys {
				ids[key] = owner.idOf(key)
			}
			in.report(owner.publicURL("a.txt"), "copyright")
			caseID := admin.onlyCase("")

			files.breakDown(outage(files))
			for range 2 {
				for _, key := range keys {
					owner.refused(502, "attachment_unavailable", "GET", owner.at("/objects/content?key="+key), nil)
				}
			}
			in.sync()
			files.breakDown(nil)

			for _, key := range keys {
				if r := owner.send("GET", owner.at("/objects/metadata?key="+key), nil); r.StatusCode != 200 || r.str("id") != ids[key] {
					t.Errorf("%s after the outage: %d %s", key, r.StatusCode, r.body)
				}
				if r := owner.send("GET", owner.at("/objects/content?key="+key), nil); r.StatusCode != 200 || string(r.body) != "content" {
					t.Errorf("%s after the outage: %d %q", key, r.StatusCode, r.body)
				}
			}
			owner.synced("ready", 3)
			if r := admin.want(200, "GET", moderated+"/cases/"+caseID, nil); r.str("content") != "in_bucket" || r.str("file.id") != ids["a.txt"] {
				t.Errorf("case after the outage: %s", r.body)
			}
		})
	}
}

func halfBroken(s *shelf) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("list-type") {
			answerXML(w, s.page(r.URL.Query()))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}
}

func TestAChangeAtTheSourceKeepsTheFile(t *testing.T) {
	t.Parallel()
	files, source := newShelf(t, "first", "deleted.txt", "flagged.txt", "read.txt", "synced.txt")
	in := start(t, withHashList(t, listed), trusting(source["endpoint"]))
	admin := in.firstAccount()
	admin.setPolicy(object{"scan_private": true})
	owner := in.tenant("olive").attachTo(source)
	owner.synced("ready", 4)
	in.scan()
	ids, cases := map[string]string{}, map[string]string{}
	for _, key := range []string{"deleted.txt", "flagged.txt", "read.txt", "synced.txt"} {
		if owner.state(key) != "clean" {
			t.Fatalf("%s is %s", key, owner.state(key))
		}
		ids[key] = owner.idOf(key)
		in.report(owner.publicURL(key), "copyright")
		cases[key] = in.text(`SELECT id::text FROM moderation_cases WHERE object_key = $1`, key)
	}
	in.exec(`UPDATE objects SET moderation_state = 'flagged' WHERE key = 'flagged.txt'`)

	second := version{content: "second version", etag: `"second"`, at: modified.Add(time.Hour)}
	files.store("read.txt", second)
	owner.refused(503, "object_changed", "GET", owner.at("/objects/content?key=read.txt"), nil)
	if r := owner.want(200, "GET", owner.at("/objects/content?key=read.txt"), nil); string(r.body) != second.content || r.Header.Get("ETag") != second.etag {
		t.Errorf("after the change: %q %v", r.body, r.Header)
	}
	files.store("synced.txt", second)
	files.store("flagged.txt", second)
	files.change(func() { delete(files.files, "deleted.txt") })
	owner.synced("ready", 3)

	for key, state := range map[string]string{"read.txt": "pending", "synced.txt": "pending", "flagged.txt": "flagged"} {
		if owner.idOf(key) != ids[key] || owner.state(key) != state {
			t.Errorf("%s = %s %s, want %s %s", key, owner.idOf(key), owner.state(key), ids[key], state)
		}
		r := admin.want(200, "GET", moderated+"/cases/"+cases[key], nil)
		if r.str("content") != "in_bucket" || r.str("status") != "open" || r.str("file.id") != ids[key] || r.value("file.size") != float64(len(second.content)) {
			t.Errorf("case of %s = %s", key, r.body)
		}
	}
	if r := admin.want(200, "GET", moderated+"/cases/"+cases["deleted.txt"], nil); r.str("content") != "deleted" {
		t.Errorf("case of the deleted file = %s", r.body)
	}
	files.change(func() { delete(files.files, "read.txt") })
	owner.refused(503, "object_changed", "GET", owner.at("/objects/content?key=read.txt"), nil)
	owner.refused(404, "not_found", "GET", owner.at("/objects/content?key=read.txt"), nil)
}

func (in *instance) text(query string, args ...any) string {
	in.t.Helper()
	var out string
	if err := in.pool.QueryRow(in.t.Context(), query, args...).Scan(&out); err != nil {
		in.t.Fatal(err)
	}
	return out
}

func TestAListingIsBoundedByWhatWasAsked(t *testing.T) {
	t.Parallel()
	var sent atomic.Int64
	files, source := newShelf(t, "content", "kept.txt")
	in := start(t, trusting(source["endpoint"]))
	in.firstAccount()
	owner := in.tenant("olive").attachTo(source)
	owner.synced("ready", 1)
	files.breakDown(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "<ListBucketResult><IsTruncated>false</IsTruncated>")
		for chunk := strings.Repeat("<Contents/>", 1<<10); sent.Load() < 31<<20; {
			n, err := io.WriteString(w, chunk)
			if sent.Add(int64(n)); err != nil {
				return
			}
		}
		_, _ = io.WriteString(w, "</ListBucketResult>")
	})
	source["name"] = "another"
	if r := owner.want(200, "POST", "/orgs/"+owner.org+"/projects/"+owner.project+"/attached-buckets/test", source); r.str("checks.0.result") != "failed" {
		t.Errorf("connection test = %s", r.body)
	}
	if bytes := sent.Load(); bytes > 16<<20 {
		t.Errorf("Parcel took %d MiB for one key", bytes>>20)
	}
	for name, count := range map[string]int{"one more than asked for": 1001, "far more": 30_000} {
		files.breakDown(func(w http.ResponseWriter, _ *http.Request) {
			var body strings.Builder
			body.WriteString("<ListBucketResult><IsTruncated>false</IsTruncated>")
			for i := range count {
				fmt.Fprintf(&body, "<Contents><Key>k%07d</Key><LastModified>2026-01-01T00:00:00Z</LastModified><ETag>e</ETag><Size>1</Size></Contents>", i)
			}
			body.WriteString("</ListBucketResult>")
			_, _ = io.WriteString(w, body.String())
		})
		in.sync()
		if r := owner.want(200, "GET", owner.at(""), nil); r.str("attachment.sync_state") != "failed" {
			t.Errorf("%s: %s", name, r.body)
		}
	}
	if n := in.count(`SELECT count(*) FROM objects`); n != 1 {
		t.Errorf("%d files after refused listings", n)
	}
}

func TestOnlyAFewConnectionTestsRunAtOnce(t *testing.T) {
	t.Parallel()
	arrived, release := make(chan struct{}, 64), make(chan struct{})
	source := pretender(t, func(w http.ResponseWriter, _ *http.Request) {
		arrived <- struct{}{}
		<-release
		answerXML(w, listing{})
	})
	in := start(t, trusting(source["endpoint"]))
	in.firstAccount()
	var group sync.WaitGroup
	const limit = 4
	first, second := in.tenant("olive"), in.tenant("bob")
	target := func(tn tenant) string {
		return "/orgs/" + tn.org + "/projects/" + tn.project + "/attached-buckets/test"
	}
	for range limit {
		group.Go(func() { first.want(200, "POST", target(first), source) })
	}
	for range limit {
		<-arrived
	}
	refused := make(chan response, 1)
	group.Go(func() { refused <- second.send("POST", target(second), source) })
	select {
	case r := <-refused:
		if r.StatusCode != 429 || r.str("code") != "rate_limited" {
			t.Errorf("one test too many = %d %s", r.StatusCode, r.body)
		}
	case <-arrived:
		t.Error("another connection test started")
	}
	close(release)
	group.Wait()
	second.want(200, "POST", target(second), source)
}

func TestSizesThatNoStorageHasAreSkipped(t *testing.T) {
	t.Parallel()
	source := pretender(t, func(w http.ResponseWriter, r *http.Request) {
		out := listed1("a", "b", "c", "d")
		for i, size := range []int64{1 << 62, 1 << 62, 5<<40 + 1} {
			out.Contents[i].Size = size
		}
		if r.URL.Query().Get("max-keys") == "1" {
			out = listing{}
		}
		answerXML(w, out)
	})
	in := start(t, trusting(source["endpoint"]))
	in.firstAccount()
	owner := in.tenant("olive").attachTo(source)
	if r := owner.synced("ready", 1); r.value("attachment.skipped_objects") != 3.0 || r.value("used_bytes") != 4.0 {
		t.Errorf("bucket = %s", r.body)
	}
}

func TestSeveralRangesGetTheWholeFile(t *testing.T) {
	t.Parallel()
	files, source := newShelf(t, "0123456789", "a.txt")
	in := start(t, trusting(source["endpoint"]))
	in.firstAccount()
	home := in.tenant("olive")
	home.put("a.txt", "0123456789")
	owner := home.attachTo(source)
	owner.synced("ready", 1)
	var reads atomic.Int64
	files.breakDown(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && !r.URL.Query().Has("list-type") {
			reads.Add(1)
		}
		w.Header().Set("ETag", `"first-a.txt"`)
		http.ServeContent(w, r, "", modified, strings.NewReader("0123456789"))
	})
	const many = "Range: bytes=0-0,2-3,5-5,7-7"
	for _, tn := range []tenant{home, owner} {
		if r := tn.want(200, "GET", tn.at("/objects/content?key=a.txt"), nil, many); string(r.body) != "0123456789" {
			t.Errorf("body = %q", r.body)
		}
	}
	if n := reads.Load(); n != 1 {
		t.Errorf("one request caused %d reads", n)
	}
	if r := owner.want(206, "GET", owner.at("/objects/content?key=a.txt"), nil, "Range: bytes=2-3"); string(r.body) != "23" {
		t.Errorf("one range = %q", r.body)
	}
}

func TestRedirectsOfAttachedStorageAreNotFollowed(t *testing.T) {
	t.Parallel()
	files, source := newShelf(t, "content", "a.txt")
	elsewhere := pretender(t, func(http.ResponseWriter, *http.Request) { t.Error("Parcel followed a redirect") })
	in := start(t, trusting(fmt.Sprint(source["endpoint"], ",", elsewhere["endpoint"])))
	in.firstAccount()
	owner := in.tenant("olive").attachTo(source)
	owner.synced("ready", 1)
	target := "/orgs/" + owner.org + "/projects/" + owner.project + "/attached-buckets"
	for _, status := range []int{301, 302, 303, 307, 308} {
		files.breakDown(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Amz-Bucket-Region", "eu-central-1")
			http.Redirect(w, r, elsewhere["endpoint"].(string)+r.URL.RequestURI(), status)
		})
		owner.refused(502, "attachment_unavailable", "GET", owner.at("/objects/content?key=a.txt"), nil)
		if r := owner.want(200, "POST", target+"/test", source); r.str("checks.0.result")+r.str("checks.1.result") == "passedpassed" {
			t.Errorf("%d: connection test = %s", status, r.body)
		}
		owner.synced("failed", 1)
	}
}
