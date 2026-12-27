package openid

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
)

type Proof struct {
	State    string
	Nonce    string
	Verifier string
}

func ProofFor(browserSecret string) Proof {
	derive := func(purpose string) string {
		mac := hmac.New(sha256.New, []byte(browserSecret))
		mac.Write([]byte("parcel/sign-in/" + purpose))
		return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	}
	return Proof{State: derive("state"), Nonce: derive("nonce"), Verifier: derive("verifier")}
}

func (p Proof) Started(state string) bool {
	return subtle.ConstantTimeCompare([]byte(p.State), []byte(state)) == 1
}
