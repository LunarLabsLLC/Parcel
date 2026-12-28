package passkeytest

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
)

const (
	userPresent  = 0x01
	userVerified = 0x04
	attested     = 0x40

	idLength = 32
)

type Device struct {
	t *testing.T

	Origin     string
	RPID       string
	Challenge  string
	UserHandle string
	Unverified bool
	Forged     bool
	Count      uint32

	keys []key
}

type key struct {
	id      []byte
	private *ecdsa.PrivateKey
	user    string
}

type options struct {
	Challenge        string
	RPID             string `json:"rpId"`
	RP               struct{ ID string }
	User             struct{ ID string }
	AllowCredentials []struct{ ID string }
}

func New(t *testing.T, origin string) *Device {
	return &Device{t: t, Origin: origin}
}

func encode(raw []byte) string { return base64.RawURLEncoding.EncodeToString(raw) }

func (d *Device) read(raw any) options {
	d.t.Helper()
	encoded, err := json.Marshal(raw)
	if err != nil {
		d.t.Fatal(err)
	}
	var o options
	if err := json.Unmarshal(encoded, &o); err != nil {
		d.t.Fatal(err)
	}
	return o
}

func (d *Device) clientData(ceremony, challenge string) []byte {
	if d.Challenge != "" {
		challenge = d.Challenge
	}
	raw, err := json.Marshal(map[string]any{"type": ceremony, "challenge": challenge, "origin": d.Origin, "crossOrigin": false})
	if err != nil {
		d.t.Fatal(err)
	}
	return raw
}

func (d *Device) authenticatorData(rpID string, flags byte) []byte {
	if d.RPID != "" {
		rpID = d.RPID
	}
	if !d.Unverified {
		flags |= userVerified
	}
	hash := sha256.Sum256([]byte(rpID))
	return binary.BigEndian.AppendUint32(append(hash[:], flags|userPresent), d.Count)
}

func (d *Device) Create(raw any) map[string]any {
	d.t.Helper()
	o := d.read(raw)
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		d.t.Fatal(err)
	}
	point, err := private.PublicKey.Bytes()
	if err != nil {
		d.t.Fatal(err)
	}
	public, err := webauthncbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})
	if err != nil {
		d.t.Fatal(err)
	}
	created := key{id: make([]byte, idLength), private: private, user: o.User.ID}
	rand.Read(created.id)
	d.keys = append(d.keys, created)

	data := append(d.authenticatorData(o.RP.ID, attested), make([]byte, 16)...)
	data = append(binary.BigEndian.AppendUint16(data, idLength), created.id...)
	attestation, err := webauthncbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": append(data, public...)})
	if err != nil {
		d.t.Fatal(err)
	}
	return map[string]any{
		"id": encode(created.id), "rawId": encode(created.id), "type": "public-key", "authenticatorAttachment": "platform",
		"clientExtensionResults": map[string]any{},
		"response": map[string]any{
			"clientDataJSON": encode(d.clientData("webauthn.create", o.Challenge)), "attestationObject": encode(attestation), "transports": []string{"internal"},
		},
	}
}

func (d *Device) Sign(raw any) map[string]any {
	d.t.Helper()
	o := d.read(raw)
	chosen := d.keys[len(d.keys)-1]
	for _, k := range d.keys {
		for _, allowed := range o.AllowCredentials {
			if allowed.ID == encode(k.id) {
				chosen = k
			}
		}
	}
	data, client := d.authenticatorData(o.RPID, 0), d.clientData("webauthn.get", o.Challenge)
	digest := sha256.Sum256(client)
	signed := sha256.Sum256(append(bytes.Clone(data), digest[:]...))
	if d.Forged {
		signed[0] ^= 1
	}
	signature, err := ecdsa.SignASN1(rand.Reader, chosen.private, signed[:])
	if err != nil {
		d.t.Fatal(err)
	}
	user := chosen.user
	if d.UserHandle != "" {
		user = d.UserHandle
	}
	return map[string]any{
		"id": encode(chosen.id), "rawId": encode(chosen.id), "type": "public-key", "authenticatorAttachment": "platform",
		"clientExtensionResults": map[string]any{},
		"response": map[string]any{
			"clientDataJSON": encode(client), "authenticatorData": encode(data), "signature": encode(signature), "userHandle": user,
		},
	}
}
