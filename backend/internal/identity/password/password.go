package password

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	MinLength = 12
	MaxLength = 256

	memoryKiB = 64 * 1024
	passes    = 3
	lanes     = 1
	keyLength = 32
	saltBytes = 16
)

type Hasher struct {
	slots chan struct{}
	dummy string
}

func NewHasher() *Hasher {
	h := &Hasher{slots: make(chan struct{}, max(2, runtime.GOMAXPROCS(0)/2))}
	h.dummy = encode("", salt())
	return h
}

func Acceptable(value string) bool {
	n := utf8.RuneCountInString(value)
	return n >= MinLength && len(value) <= MaxLength
}

func (h *Hasher) Hash(ctx context.Context, value string) (string, error) {
	if err := h.acquire(ctx); err != nil {
		return "", err
	}
	defer h.release()
	return encode(value, salt()), nil
}

func (h *Hasher) Verify(ctx context.Context, encoded *string, value string) (bool, error) {
	if err := h.acquire(ctx); err != nil {
		return false, err
	}
	defer h.release()
	if encoded == nil {
		_, _ = verify(h.dummy, value)
		return false, nil
	}
	return verify(*encoded, value)
}

func (h *Hasher) acquire(ctx context.Context) error {
	select {
	case h.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *Hasher) release() { <-h.slots }

func salt() []byte {
	b := make([]byte, saltBytes)
	rand.Read(b)
	return b
}

func encode(value string, salt []byte) string {
	key := argon2.IDKey([]byte(value), salt, passes, memoryKiB, lanes, keyLength)
	b64 := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memoryKiB, passes, lanes, b64(salt), b64(key))
}

var errFormat = errors.New("stored password hash has an unknown format")

func verify(encoded, value string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errFormat
	}
	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil || time == 0 || threads == 0 {
		return false, errFormat
	}
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
	want, keyErr := base64.RawStdEncoding.DecodeString(parts[5])
	if saltErr != nil || keyErr != nil || len(want) == 0 {
		return false, errFormat
	}
	got := argon2.IDKey([]byte(value), salt, time, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
