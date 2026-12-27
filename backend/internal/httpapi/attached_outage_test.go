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
	for name, count := range map[string]int{"one more than asked for": 1001, "elements without end": 40_000} {
		files.breakDown(func(w http.ResponseWriter, _ *http.Request) {
			var body strings.Builder
			body.WriteString("<ListBucketResult><IsTruncated>false</IsTruncated>")
			for i := range count {
				fmt.Fprintf(&body, "<Contents><Key>k%07d</Key></Contents>", i)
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
