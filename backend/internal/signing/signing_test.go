package signing

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

var (
	secret = strings.Repeat("a", 32)
	other  = strings.Repeat("b", 32)
	now    = time.Unix(1_800_000_000, 0)
)

func signer(t *testing.T, current, previous string) *Signer {
	t.Helper()
	s, err := New(current, previous)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestVerifyAcceptsOnlyTheSignedRequest(t *testing.T) {
	s := signer(t, secret, "")
	c := Claims{Method: http.MethodPut, BucketID: "bucket", Key: "a/b.png", ExpiresAt: now.Add(time.Minute), ContentType: "image/png", MaxSize: 100, Signer: "pcl_key"}
	if _, err := s.Verify(c.Method, c.BucketID, c.Key, "", s.Query(c), now); err != nil {
		t.Fatalf("valid URL rejected: %v", err)
	}
	for name, attempt := range map[string]func() error{
		"method":       func() error { _, err := s.Verify(http.MethodGet, c.BucketID, c.Key, "", s.Query(c), now); return err },
		"bucket":       func() error { _, err := s.Verify(c.Method, "victim", c.Key, "", s.Query(c), now); return err },
		"key":          func() error { _, err := s.Verify(c.Method, c.BucketID, "a/c.png", "", s.Query(c), now); return err },
		"expiry":       tamper(s, c, "expires", "1900000000"),
		"content type": tamper(s, c, "type", "text/html"),
		"max size":     tamper(s, c, "max", "999999"),
		"dropped max":  tamper(s, c, "max", ""),
		"signer":       tamper(s, c, "signer", "pcl_other"),
		"dropped key":  tamper(s, c, "signer", ""),
		"signature":    tamper(s, c, "signature", strings.Repeat("A", 43)),
		"missing":      tamper(s, c, "signature", ""),
	} {
		if err := attempt(); !errors.Is(err, ErrInvalid) {
			t.Errorf("changed %s: %v, want ErrInvalid", name, err)
		}
	}
	if _, err := s.Verify(c.Method, c.BucketID, c.Key, "", s.Query(c), now.Add(time.Minute)); !errors.Is(err, ErrExpired) {
		t.Errorf("expired URL: %v, want ErrExpired", err)
	}
}

func tamper(s *Signer, c Claims, param, value string) func() error {
	return func() error {
		q := s.Query(c)
		q.Set(param, value)
		_, err := s.Verify(c.Method, c.BucketID, c.Key, "", q, now)
		return err
	}
}

func TestFieldsCannotBleedIntoEachOther(t *testing.T) {
	s := signer(t, secret, "")
	c := Claims{Method: http.MethodPut, BucketID: "b", Key: "k", ContentType: "x\"\n\"y", ExpiresAt: now.Add(time.Minute)}
	q := s.Query(c)
	q.Set("type", "x")
	if _, err := s.Verify(c.Method, c.BucketID, "y\"\n\"k", "", q, now); !errors.Is(err, ErrInvalid) {
		t.Errorf("got %v, want ErrInvalid", err)
	}
}

func TestPreviewWorksForOneViewer(t *testing.T) {
	s := signer(t, secret, "")
	c := Claims{Method: http.MethodGet, BucketID: "b", Key: "k", ExpiresAt: now.Add(time.Minute)}
	added, preview := s.Query(c), c
	added.Set("preview", "1")
	preview.Viewer = "olive"
	issued, dropped := s.Query(preview), s.Query(preview)
	dropped.Del("preview")
	if got, err := s.Verify(c.Method, c.BucketID, c.Key, "olive", issued, now); err != nil || got.Viewer != "olive" {
		t.Errorf("preview URL = %+v, %v", got, err)
	}
	if _, err := s.Verify(c.Method, c.BucketID, c.Key, "olive", issued, c.ExpiresAt); !errors.Is(err, ErrExpired) {
		t.Errorf("expired preview: %v, want ErrExpired", err)
	}
	for name, attempt := range map[string]struct {
		viewer string
		q      url.Values
	}{
		"other viewer": {"bob", issued}, "no viewer": {"", issued}, "added": {"olive", added}, "added without viewer": {"", added},
		"dropped": {"olive", dropped}, "dropped without viewer": {"", dropped},
	} {
		if _, err := s.Verify(c.Method, c.BucketID, c.Key, attempt.viewer, attempt.q, now); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v, want ErrInvalid", name, err)
		}
	}
}

func TestViewerToken(t *testing.T) {
	s, expires := signer(t, secret, ""), now.Add(time.Minute)
	token := s.ViewerToken("olive", expires)
	if viewer, until, err := s.VerifyViewer(token, now); err != nil || viewer != "olive" || !until.Equal(expires) {
		t.Errorf("token = %q until %v, %v", viewer, until, err)
	}
	if viewer, _, err := signer(t, other, secret).VerifyViewer(token, now); err != nil || viewer != "olive" {
		t.Errorf("token signed with the previous key = %q, %v", viewer, err)
	}
	if _, _, err := s.VerifyViewer(token, expires); !errors.Is(err, ErrExpired) {
		t.Errorf("expired token: %v, want ErrExpired", err)
	}
	fields := strings.Split(token, ".")
	for name, forged := range map[string]string{
		"empty": "", "no signature": "olive." + fields[1] + ".", "other viewer": "bob." + fields[1] + "." + fields[2],
		"later expiry": "olive.1900000000." + fields[2], "extra field": token + ".x", "no viewer": "." + fields[1] + "." + fields[2],
		"other key": signer(t, other, "").ViewerToken("olive", expires),
	} {
		if _, _, err := s.VerifyViewer(forged, now); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v, want ErrInvalid", name, err)
		}
	}
}

func TestSecretRotation(t *testing.T) {
	c := Claims{Method: http.MethodGet, BucketID: "b", Key: "k", ExpiresAt: now.Add(time.Minute)}
	issued := signer(t, secret, "").Query(c)
	if _, err := signer(t, other, secret).Verify(c.Method, c.BucketID, c.Key, "", issued, now); err != nil {
		t.Errorf("URL signed with the previous key was rejected: %v", err)
	}
	if _, err := signer(t, other, "").Verify(c.Method, c.BucketID, c.Key, "", issued, now); !errors.Is(err, ErrInvalid) {
		t.Errorf("URL signed with a retired key: %v, want ErrInvalid", err)
	}
}

func TestUnlockToken(t *testing.T) {
	s, expires := signer(t, secret, ""), now.Add(time.Minute)
	token := s.UnlockToken("link", "key", expires)
	if !s.Unlocks(token, "link", "key", now) || !signer(t, other, secret).Unlocks(token, "link", "key", now) {
		t.Error("a fresh token does not work")
	}
	for name, works := range map[string]bool{
		"expired":          s.Unlocks(token, "link", "key", expires),
		"other link":       s.Unlocks(token, "other", "key", now),
		"changed link key": s.Unlocks(token, "link", "other", now),
		"longer lifetime":  s.Unlocks("9"+token, "link", "key", now),
		"empty":            s.Unlocks("", "link", "key", now),
		"viewer token":     s.Unlocks(s.ViewerToken("link", expires), "link", "key", now),
		"other key":        signer(t, other, "").Unlocks(token, "link", "key", now),
	} {
		if works {
			t.Errorf("%s token works", name)
		}
	}
}

func TestDeviceToken(t *testing.T) {
	s := signer(t, secret, "")
	d := Device{ID: "laptop", Email: "mira@example.test", PasswordSetAt: now.Add(-time.Hour + 123*time.Microsecond), ExpiresAt: now.Add(time.Minute)}
	token := s.DeviceToken(d)
	if strings.Contains(token, "mira") {
		t.Errorf("the token names its account: %s", token)
	}
	for name, by := range map[string]*Signer{"same key": s, "previous key": signer(t, other, secret)} {
		if got, ok := by.VerifyDevice(token, d.Email, now); !ok || got.ID != d.ID || !got.PasswordSetAt.Equal(d.PasswordSetAt) || !got.ExpiresAt.Equal(d.ExpiresAt) {
			t.Errorf("%s: %+v, %v", name, got, ok)
		}
	}
	fields := strings.Split(token, ".")
	changed := func(i int, value string) string {
		copied := slices.Clone(fields)
		copied[i] = value
		return strings.Join(copied, ".")
	}
	for name, forged := range map[string]string{
		"empty": "", "no signature": changed(3, ""), "another device": changed(0, "phone"), "another password": changed(1, "1"), "longer lifetime": changed(2, "1900000000"),
		"extra field": token + ".x", "other key": signer(t, other, "").DeviceToken(d), "viewer token": s.ViewerToken("laptop", d.ExpiresAt),
	} {
		if _, ok := s.VerifyDevice(forged, d.Email, now); ok {
			t.Errorf("%s works", name)
		}
	}
	if _, ok := s.VerifyDevice(token, "zoe@example.test", now); ok {
		t.Error("the token works for another account")
	}
	if _, ok := s.VerifyDevice(token, d.Email, d.ExpiresAt); ok {
		t.Error("the token works after its end")
	}
}
