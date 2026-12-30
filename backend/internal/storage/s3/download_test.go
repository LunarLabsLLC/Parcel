package s3_test

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/s3"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/s3/s3test"
)

func connect(t *testing.T, cfg s3.Config) *s3.Driver {
	t.Helper()
	d, err := s3.New(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestADownloadEndsWithItsObject(t *testing.T) {
	d := connect(t, s3test.Config(t))
	const size = 30 << 20
	content := bytes.Repeat([]byte("first"), size/5)
	store := func(key string, content []byte) {
		t.Helper()
		if _, err := d.Put(t.Context(), key, bytes.NewReader(content)); err != nil {
			t.Fatal(err)
		}
	}
	for name, tc := range map[string]struct {
		meanwhile func(key string)
		want      error
		whole     bool
	}{
		"nothing happens": {func(string) {}, nil, true},
		"deleted": {func(key string) {
			if err := d.Delete(t.Context(), key, false); err != nil {
				t.Fatal(err)
			}
		}, storage.ErrGone, false},
		"replaced": {func(key string) { store(key, bytes.Repeat([]byte("other"), size/5)) }, s3.ErrChanged, false},
	} {
		key := "download/" + rand.Text()
		store(key, content)
		body, err := d.Open(t.Context(), key, 0, int64(len(content)))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadFull(body, make([]byte, 5)); err != nil {
			t.Fatal(err)
		}
		tc.meanwhile(key)
		rest, err := io.ReadAll(body)
		if !errors.Is(err, tc.want) || (len(rest) == len(content)-5) != tc.whole {
			t.Errorf("%s: %d bytes arrived: %v", name, len(rest), err)
		}
		if !bytes.HasPrefix(content[5:], rest) {
			t.Errorf("%s: the download has bytes of another object", name)
		}
		if err := errors.Join(body.Close(), body.Close(), d.Delete(t.Context(), key, false)); err != nil {
			t.Error(err)
		}
	}
}

func TestASlowDownloadHoldsNoRequestOpen(t *testing.T) {
	content := make([]byte, 9<<20)
	rand.Read(content)
	type asked struct{ span, match string }
	requests, ended := make(chan asked, 100), make(chan struct{}, 100)
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- asked{r.Header.Get("Range"), r.Header.Get("If-Match")}
		w.Header().Set("ETag", `"tag"`)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(content))
		if len(requests) == 1 {
			<-r.Context().Done()
			ended <- struct{}{}
		}
	}))
	defer storage.Close()
	d := connect(t, s3.Config{Endpoint: storage.URL, Region: "eu", Bucket: "bucket", AccessKey: "key", SecretKey: "secret", UsePathStyle: true})
	d.RangeTime = 200 * time.Millisecond
	body, err := d.Open(t.Context(), "slow", 1, int64(len(content))-2)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	got := make([]byte, 10)
	if _, err := io.ReadFull(body, got); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("a reader that waits keeps its request open")
	}
	rest, err := io.ReadAll(body)
	if err != nil || !bytes.Equal(append(got, rest...), content[1:len(content)-1]) {
		t.Errorf("%d bytes arrived: %v", len(rest), err)
	}
	if first := <-requests; first != (asked{"bytes=1-8388608", ""}) {
		t.Errorf("first request = %+v", first)
	}
	for len(requests) > 0 {
		if next := <-requests; next.match != `"tag"` {
			t.Errorf("a later request = %+v", next)
		}
	}
}

func TestAFailedPutTellsWhatItSent(t *testing.T) {
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer storage.Close()
	d := connect(t, s3.Config{Endpoint: storage.URL, Region: "eu", Bucket: "bucket", AccessKey: "key", SecretKey: "secret", UsePathStyle: true, SpoolDir: t.TempDir()})
	if written, err := d.Put(t.Context(), "a", bytes.NewReader(make([]byte, 1000))); err == nil || written.Size != 1000 {
		t.Errorf("put = %d bytes, %v", written.Size, err)
	}
}

func TestStorageWithoutConditionsDoesNotMixObjects(t *testing.T) {
	const size = 9 << 20
	for name, answer := range map[string]http.HandlerFunc{
		"another object": func(w http.ResponseWriter, r *http.Request) {
			r.Header.Del("If-Match")
			w.Header().Set("ETag", `"`+rand.Text()+`"`)
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(make([]byte, size)))
		},
		"without ranges": func(w http.ResponseWriter, r *http.Request) {
			r.Header.Del("Range")
			w.Header().Set("ETag", `"tag"`)
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(make([]byte, size)))
		},
	} {
		storage := httptest.NewServer(answer)
		defer storage.Close()
		d := connect(t, s3.Config{Endpoint: storage.URL, Region: "eu", Bucket: "bucket", AccessKey: "key", SecretKey: "secret", UsePathStyle: true})
		body, err := d.Open(t.Context(), "a", 0, size)
		if err == nil {
			_, err = io.Copy(io.Discard, body)
			body.Close()
		}
		if !errors.Is(err, s3.ErrChanged) {
			t.Errorf("%s: %v, want ErrChanged", name, err)
		}
	}
}
