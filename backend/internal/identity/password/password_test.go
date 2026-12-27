package password

import (
	"context"
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	h := NewHasher()
	encoded, err := h.Hash(t.Context(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=65536,t=3,p=1$") {
		t.Errorf("unexpected parameters in %q", encoded)
	}
	for value, want := range map[string]bool{"correct horse battery": true, "correct horse batterz": false, "": false} {
		if got, err := h.Verify(t.Context(), &encoded, value); err != nil || got != want {
			t.Errorf("verify %q = %v, %v; want %v", value, got, err, want)
		}
	}
	if again, _ := h.Hash(t.Context(), "correct horse battery"); again == encoded {
		t.Error("two hashes of one password are equal, so the salt is not random")
	}
}

func TestVerifyWithoutStoredHash(t *testing.T) {
	if ok, err := NewHasher().Verify(t.Context(), nil, ""); ok || err != nil {
		t.Errorf("got %v, %v; an account without a password must never match", ok, err)
	}
}

func TestVerifyRejectsMalformedHashes(t *testing.T) {
	h := NewHasher()
	for _, encoded := range []string{"", "plaintext", "$argon2i$v=19$m=1,t=1,p=1$AAAA$AAAA", "$argon2id$v=19$m=1,t=0,p=0$AAAA$AAAA", "$argon2id$v=19$m=65536,t=3,p=1$AAAA$"} {
		if ok, err := h.Verify(t.Context(), &encoded, "x"); ok || err == nil {
			t.Errorf("%q was accepted", encoded)
		}
	}
}

func TestHashingWaitsForASlot(t *testing.T) {
	h := &Hasher{slots: make(chan struct{}, 1)}
	h.slots <- struct{}{}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := h.Hash(ctx, "x"); err == nil {
		t.Error("hash ran without a free slot")
	}
}
