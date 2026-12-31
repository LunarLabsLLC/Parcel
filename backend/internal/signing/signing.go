package signing

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

const MaxLifetime = 7 * 24 * time.Hour

type Claims struct {
	Method      string
	BucketID    string
	Key         string
	ExpiresAt   time.Time
	ContentType string
	MaxSize     int64
	Viewer      string
	Signer      string
}

type Signer struct {
	keys [][]byte
}

func New(secret, previous string) (*Signer, error) {
	keys, err := DeriveKeys("parcel/content-url/v1", secret, previous)
	return &Signer{keys: keys}, err
}

func DeriveKeys(purpose, secret, previous string) ([][]byte, error) {
	var keys [][]byte
	for _, master := range []string{secret, previous} {
		if master == "" {
			continue
		}
		key, err := hkdf.Key(sha256.New, []byte(master), nil, purpose, 32)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return nil, errors.New("deriving keys needs a secret key")
	}
	return keys, nil
}

func (s *Signer) Query(c Claims) url.Values {
	q := url.Values{
		"expires":   {strconv.FormatInt(c.ExpiresAt.Unix(), 10)},
		"signature": {base64.RawURLEncoding.EncodeToString(mac(s.keys[0], c))},
	}
	if c.ContentType != "" {
		q.Set("type", c.ContentType)
	}
	if c.MaxSize > 0 {
		q.Set("max", strconv.FormatInt(c.MaxSize, 10))
	}
	if c.Viewer != "" {
		q.Set("preview", "1")
	}
	if c.Signer != "" {
		q.Set("signer", c.Signer)
	}
	return q
}

var (
	ErrInvalid = errors.New("signature is missing or wrong")
	ErrExpired = errors.New("signed URL has expired")
)

func (s *Signer) Verify(method, bucketID, key, viewer string, q url.Values, now time.Time) (Claims, error) {
	if q.Has("preview") != (viewer != "") {
		return Claims{}, ErrInvalid
	}
	signature, err := base64.RawURLEncoding.DecodeString(q.Get("signature"))
	if err != nil || len(signature) != sha256.Size {
		return Claims{}, ErrInvalid
	}
	expires, err := strconv.ParseInt(q.Get("expires"), 10, 64)
	if err != nil {
		return Claims{}, ErrInvalid
	}
	c := Claims{Method: method, BucketID: bucketID, Key: key, ExpiresAt: time.Unix(expires, 0), ContentType: q.Get("type"), Viewer: viewer, Signer: q.Get("signer")}
	if raw := q.Get("max"); raw != "" {
		if c.MaxSize, err = strconv.ParseInt(raw, 10, 64); err != nil || c.MaxSize < 1 {
			return Claims{}, ErrInvalid
		}
	}
	for _, signingKey := range s.keys {
		if hmac.Equal(signature, mac(signingKey, c)) {
			if !now.Before(c.ExpiresAt) {
				return Claims{}, ErrExpired
			}
			return c, nil
		}
	}
	return Claims{}, ErrInvalid
}

func mac(key []byte, c Claims) []byte {
	fields := []string{
		"v1",
		c.Method,
		c.BucketID,
		strconv.FormatInt(c.ExpiresAt.Unix(), 10),
		strconv.FormatInt(c.MaxSize, 10),
		strconv.Quote(c.ContentType),
		strconv.Quote(c.Key),
	}
	if c.Viewer != "" {
		fields = append(fields, "preview", strconv.Quote(c.Viewer))
	}
	if c.Signer != "" {
		fields = append(fields, "signer", strconv.Quote(c.Signer))
	}
	return sum(key, fields...)
}

func (s *Signer) ViewerToken(viewer string, expiresAt time.Time) string {
	expires := strconv.FormatInt(expiresAt.Unix(), 10)
	return viewer + "." + expires + "." + base64.RawURLEncoding.EncodeToString(sum(s.keys[0], "viewer/v1", viewer, expires))
}

func (s *Signer) VerifyViewer(token string, now time.Time) (viewer string, expiresAt time.Time, err error) {
	fields := strings.Split(token, ".")
	if len(fields) != 3 || fields[0] == "" {
		return "", time.Time{}, ErrInvalid
	}
	expires, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return "", time.Time{}, ErrInvalid
	}
	signature, err := base64.RawURLEncoding.DecodeString(fields[2])
	if err != nil {
		return "", time.Time{}, ErrInvalid
	}
	for _, signingKey := range s.keys {
		if hmac.Equal(signature, sum(signingKey, "viewer/v1", fields[0], fields[1])) {
			expiresAt = time.Unix(expires, 0)
			if !now.Before(expiresAt) {
				return "", time.Time{}, ErrExpired
			}
			return fields[0], expiresAt, nil
		}
	}
	return "", time.Time{}, ErrInvalid
}

func (s *Signer) UnlockToken(link, linkKey string, expiresAt time.Time) string {
	expires := strconv.FormatInt(expiresAt.Unix(), 10)
	return expires + "." + base64.RawURLEncoding.EncodeToString(sum(s.keys[0], "unlock/v1", link, linkKey, expires))
}

func (s *Signer) Unlocks(token, link, linkKey string, now time.Time) bool {
	raw, encoded, _ := strings.Cut(token, ".")
	expires, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || !now.Before(time.Unix(expires, 0)) {
		return false
	}
	signature, err := base64.RawURLEncoding.DecodeString(encoded)
	return err == nil && slices.ContainsFunc(s.keys, func(key []byte) bool {
		return hmac.Equal(signature, sum(key, "unlock/v1", link, linkKey, raw))
	})
}

type Device struct {
	ID            string
	Email         string
	PasswordSetAt time.Time
	ExpiresAt     time.Time
}

func (s *Signer) DeviceToken(d Device) string {
	passwordSetAt, expires := strconv.FormatInt(d.PasswordSetAt.UnixMicro(), 10), strconv.FormatInt(d.ExpiresAt.Unix(), 10)
	signature := sum(s.keys[0], "device/v1", d.ID, passwordSetAt, expires, strconv.Quote(d.Email))
	return strings.Join([]string{d.ID, passwordSetAt, expires, base64.RawURLEncoding.EncodeToString(signature)}, ".")
}

func (s *Signer) VerifyDevice(token, email string, now time.Time) (Device, bool) {
	fields := strings.Split(token, ".")
	if len(fields) != 4 {
		return Device{}, false
	}
	signature, err := base64.RawURLEncoding.DecodeString(fields[3])
	if err != nil || !slices.ContainsFunc(s.keys, func(key []byte) bool {
		return hmac.Equal(signature, sum(key, "device/v1", fields[0], fields[1], fields[2], strconv.Quote(email)))
	}) {
		return Device{}, false
	}
	passwordSetAt, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return Device{}, false
	}
	expires, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil || !now.Before(time.Unix(expires, 0)) {
		return Device{}, false
	}
	return Device{ID: fields[0], Email: email, PasswordSetAt: time.UnixMicro(passwordSetAt), ExpiresAt: time.Unix(expires, 0)}, true
}

func sum(key []byte, fields ...string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(strings.Join(fields, "\n")))
	return h.Sum(nil)
}
