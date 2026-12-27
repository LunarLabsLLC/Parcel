package sealing

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func vault(t *testing.T, secret, previous string) *Vault {
	t.Helper()
	v, err := New(secret, previous)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestSealedSecrets(t *testing.T) {
	first, second := strings.Repeat("a", 32), strings.Repeat("b", 32)
	v := vault(t, first, "")
	sealed := v.Seal("key-1", "the secret")
	if bytes.Contains(sealed, []byte("the secret")) || bytes.Equal(sealed, v.Seal("key-1", "the secret")) {
		t.Error("sealing leaks or repeats")
	}
	if got, err := v.Open("key-1", sealed); err != nil || got != "the secret" {
		t.Errorf("open = %q, %v", got, err)
	}
	if got, err := vault(t, second, first).Open("key-1", sealed); err != nil || got != "the secret" {
		t.Errorf("open after rotation = %q, %v", got, err)
	}
	tampered := bytes.Clone(sealed)
	tampered[len(tampered)-1] ^= 1
	for name, attempt := range map[string]func() (string, error){
		"another row":  func() (string, error) { return v.Open("key-2", sealed) },
		"another key":  func() (string, error) { return vault(t, second, "").Open("key-1", sealed) },
		"changed byte": func() (string, error) { return v.Open("key-1", tampered) },
		"nothing":      func() (string, error) { return v.Open("key-1", nil) },
	} {
		if got, err := attempt(); !errors.Is(err, ErrUnreadable) || got != "" {
			t.Errorf("%s = %q, %v", name, got, err)
		}
	}
	if _, err := New("", ""); err == nil {
		t.Error("a vault without a key was created")
	}
}
