package openid

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"

	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid/openidtest"
)

const redirectURL = "https://parcel.test/api/v1/auth/providers/one/callback"

type setup struct {
	*openidtest.Provider
	t      *testing.T
	client *Client
}

func start(t *testing.T) setup {
	t.Helper()
	idp := openidtest.Start(t)
	return setup{Provider: idp, t: t, client: New([]string{idp.Issuer})}
}

func (s setup) provider() Provider {
	return Provider{Issuer: s.Issuer, ClientID: openidtest.ClientID, ClientSecret: openidtest.ClientSecret, RedirectURL: redirectURL}
}

func (s setup) authorize(proof Proof) url.Values {
	s.t.Helper()
	address, err := s.client.AuthorizationURL(s.t.Context(), s.provider(), proof, time.Hour)
	if err != nil {
		s.t.Fatal(err)
	}
	return s.Authorize(s.t, address).Query()
}

func (s setup) finish(proof Proof, answer url.Values) (Identity, error) {
	return s.client.Finish(s.t.Context(), s.provider(), proof, answer)
}

func (s setup) signIn() (Identity, error) {
	s.t.Helper()
	proof := ProofFor(rand.Text())
	return s.finish(proof, s.authorize(proof))
}

func (s setup) works() {
	s.t.Helper()
	if _, err := s.signIn(); err != nil {
		s.t.Errorf("a correct sign-in fails: %v", err)
	}
}

func (s setup) refuses(because string) {
	s.t.Helper()
	if identity, err := s.signIn(); err == nil || !strings.Contains(err.Error(), because) {
		s.t.Errorf("signed in as %+v with error %v, want one with %q", identity, err, because)
	}
}

func TestSignInReadsTheIdentity(t *testing.T) {
	t.Parallel()
	s := start(t)
	got, err := s.signIn()
	if want := (Identity{Subject: "person-1", Email: "mira@provider.test", EmailVerified: true, Name: "Mira"}); err != nil || got != want {
		t.Errorf("identity = %+v %v, want %+v", got, err, want)
	}
}

func TestForgedIDTokensAreRefused(t *testing.T) {
	t.Parallel()
	for name, attack := range map[string]struct {
		tamper  func(openidtest.Claims)
		because string
	}{
		"of another client":            {func(c openidtest.Claims) { c["aud"] = "another-client" }, "audience"},
		"of several clients":           {func(c openidtest.Claims) { c["aud"] = []string{openidtest.ClientID, "another-client"} }, "another client"},
		"given to another client":      {func(c openidtest.Claims) { c["azp"] = "another-client" }, "another client"},
		"of another issuer":            {func(c openidtest.Claims) { c["iss"] = "https://attacker.test" }, "different provider"},
		"that expired":                 {func(c openidtest.Claims) { c["exp"] = time.Now().Add(-time.Second).Unix() }, "expired"},
		"without an expiry":            {func(c openidtest.Claims) { delete(c, "exp") }, "expired"},
		"of the future":                {func(c openidtest.Claims) { c["nbf"] = time.Now().Add(time.Hour).Unix() }, "before the nbf"},
		"without a nonce":              {func(c openidtest.Claims) { delete(c, "nonce") }, "another sign-in"},
		"with another nonce":           {func(c openidtest.Claims) { c["nonce"] = "a-nonce-of-the-attacker" }, "another sign-in"},
		"without a subject":            {func(c openidtest.Claims) { delete(c, "sub") }, "no usable subject"},
		"with an endless subject":      {func(c openidtest.Claims) { c["sub"] = strings.Repeat("x", 256) }, "no usable subject"},
		"with a null character":        {func(c openidtest.Claims) { c["sub"] = "person\x00-1" }, "no usable subject"},
		"with half a character":        {func(c openidtest.Claims) { c["sub"] = "person\uFFFD" }, "no usable subject"},
		"with a party that is no text": {func(c openidtest.Claims) { c["azp"] = 7 }, "another client"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := start(t)
			s.Tamper(attack.tamper)
			s.refuses(attack.because)
			s.Tamper(nil)
			s.works()
		})
	}
}

func TestOnlyTrueMeansVerified(t *testing.T) {
	t.Parallel()
	s := start(t)
	for _, flag := range []any{"true", "false", "", 1, nil, []bool{true}, openidtest.Claims{"value": true}, false} {
		s.Tamper(func(c openidtest.Claims) { c["email_verified"] = flag })
		if got, err := s.signIn(); err != nil || got.EmailVerified || got.Subject != "person-1" {
			t.Errorf("email_verified %#v = %+v %v", flag, got, err)
		}
	}
	s.Tamper(func(c openidtest.Claims) { c["email"], c["name"] = 1, []string{"Mira"} })
	if got, err := s.signIn(); err != nil || got.Email != "" || got.Name != "" {
		t.Errorf("claims of the wrong type = %+v %v", got, err)
	}
}

func TestWhenThePersonSignedInAtTheProvider(t *testing.T) {
	t.Parallel()
	s := start(t)
	if got, err := s.signIn(); err != nil || got.AuthenticatedAt != nil {
		t.Errorf("without auth_time = %+v %v", got, err)
	}
	earlier, longAgo := time.Now().Add(-2*time.Hour).Unix(), time.Unix(0, 0).Unix()
	for _, c := range []struct {
		stated any
		want   int64
	}{
		{earlier, earlier}, {float64(earlier) + 0.5, earlier}, {"1", longAgo}, {nil, longAgo}, {-5, longAgo}, {1e300, longAgo},
		{time.Now().Add(time.Hour).Unix(), longAgo}, {time.Now().UnixMilli(), longAgo},
	} {
		s.Tamper(func(claims openidtest.Claims) { claims["auth_time"] = c.stated })
		if got, err := s.signIn(); err != nil || got.AuthenticatedAt == nil || got.AuthenticatedAt.Unix() != c.want {
			t.Errorf("auth_time %v = %v %v, want %d", c.stated, got.AuthenticatedAt, err, c.want)
		}
	}
	s.Tamper(func(claims openidtest.Claims) { claims["auth_time"] = time.Now().Add(time.Minute).Unix() })
	if got, err := s.signIn(); err != nil || got.AuthenticatedAt == nil || time.Since(*got.AuthenticatedAt).Abs() > 10*time.Second {
		t.Errorf("a clock that is a minute ahead = %+v %v", got, err)
	}
}

func TestClaimsAreSpelledExactly(t *testing.T) {
	t.Parallel()
	s := start(t)
	adds := func(claim string) {
		s.SignWith(func(payload []byte) string {
			return s.Keys()[0].Sign([]byte(strings.TrimSuffix(string(payload), "}") + "," + claim + "}"))
		})
	}
	for _, claim := range []string{
		`"SUB":"victim"`, `"Sub":"person-1"`, `"\u017Fub":"victim"`, `"ISS":"` + s.Issuer + `"`, `"AUD":"` + openidtest.ClientID + `"`,
		`"Exp":9999999999`, `"NONCE":"another"`, `"AZP":"` + openidtest.ClientID + `"`,
	} {
		adds(claim)
		s.refuses("spelled")
	}
	s.SignInAs(openidtest.Claims{"sub": "person-1", "email": "thief@provider.test", "email_verified": false, "name": "Mira"})
	adds(`"EMAIL_VERIFIED":true,"Email":"victim@provider.test","NAME":"Victim"`)
	want := Identity{Subject: "person-1", Email: "thief@provider.test", Name: "Mira"}
	if got, err := s.signIn(); err != nil || got != want {
		t.Errorf("identity = %+v %v, want %+v", got, err, want)
	}
}

func TestSeveralAudiencesNeedTheAuthorizedParty(t *testing.T) {
	t.Parallel()
	s := start(t)
	s.Tamper(func(c openidtest.Claims) {
		c["aud"], c["azp"] = []string{openidtest.ClientID, "another-client"}, openidtest.ClientID
	})
	s.works()
}

func TestOnlyPublishedSignaturesCount(t *testing.T) {
	t.Parallel()
	stranger := openidtest.NewKey(t, "first")
	encode := base64.RawURLEncoding.EncodeToString
	for name, sign := range map[string]func(s setup) func([]byte) string{
		"no signature": func(setup) func([]byte) string {
			return func(payload []byte) string {
				return encode([]byte(`{"alg":"none","typ":"JWT"}`)) + "." + encode(payload) + "."
			}
		},
		"the client secret as key": func(setup) func([]byte) string {
			return func(payload []byte) string {
				return openidtest.Sign(jose.HS256, []byte(openidtest.ClientSecret), payload)
			}
		},
		"the public key as shared secret": func(s setup) func([]byte) string {
			public := s.Keys()[0].Public()
			raw, err := public.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			return func(payload []byte) string { return openidtest.Sign(jose.HS256, raw, payload) }
		},
		"another key with the same ID": func(setup) func([]byte) string { return stranger.Sign },
		"a changed payload": func(s setup) func([]byte) string {
			return func(payload []byte) string {
				parts := strings.Split(s.Keys()[0].Sign(payload), ".")
				parts[1] = encode([]byte(strings.Replace(string(payload), "person-1", "person-2", 1)))
				return strings.Join(parts, ".")
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := start(t)
			s.SignWith(sign(s))
			s.refuses("")
			s.SignWith(nil)
			s.works()
		})
	}
}

func TestAlgorithmsNobodyMayUse(t *testing.T) {
	t.Parallel()
	for _, algorithm := range []string{"none", "HS256"} {
		s := start(t)
		s.Describe("id_token_signing_alg_values_supported", []string{algorithm, "ES256"})
		s.SignWith(func(payload []byte) string {
			if algorithm == "none" {
				encode := base64.RawURLEncoding.EncodeToString
				return encode([]byte(`{"alg":"none"}`)) + "." + encode(payload) + "."
			}
			return openidtest.Sign(jose.HS256, []byte(openidtest.ClientSecret), payload)
		})
		s.refuses("")
	}
}

func TestAnIDTokenWorksForItsOwnSignInOnly(t *testing.T) {
	t.Parallel()
	s := start(t)
	var stolen string
	s.SignWith(func(payload []byte) string {
		stolen = s.Keys()[0].Sign(payload)
		return stolen
	})
	s.works()
	s.SignWith(func([]byte) string { return stolen })
	s.refuses("another sign-in")
}

func TestACodeWorksInItsOwnSignInOnly(t *testing.T) {
	t.Parallel()
	s := start(t)
	attacker, victim := ProofFor("attacker"), ProofFor("victim")
	injected := s.authorize(victim)
	injected.Set("code", s.authorize(attacker).Get("code"))
	if identity, err := s.finish(victim, injected); err == nil || !strings.Contains(err.Error(), "invalid_grant") {
		t.Errorf("a code of someone else signed in as %+v: %v", identity, err)
	}
}

func TestProofsBelongToOneBrowser(t *testing.T) {
	t.Parallel()
	one, other := ProofFor("one"), ProofFor("other")
	if one != ProofFor("one") || one.State == other.State || one.Nonce == other.Nonce || one.Verifier == other.Verifier {
		t.Error("proofs do not follow the browser's secret")
	}
	if one.State == one.Nonce || one.Nonce == one.Verifier || one.State == one.Verifier || strings.Contains(one.State+one.Nonce, "one") {
		t.Error("state and nonce give the verifier or the secret away")
	}
	if !one.Started(one.State) || one.Started(other.State) || one.Started("") {
		t.Error("the state does not prove who started")
	}
}

func TestAnswersNameTheirProvider(t *testing.T) {
	t.Parallel()
	s := start(t)
	proof := ProofFor("browser")
	answer := s.authorize(proof)
	answer.Set("iss", "https://attacker.test")
	if _, err := s.finish(proof, answer); err == nil || !strings.Contains(err.Error(), "https://attacker.test") {
		t.Errorf("an answer of another provider: %v", err)
	}
	answer = s.authorize(proof)
	answer.Del("iss")
	if _, err := s.finish(proof, answer); err != nil {
		t.Errorf("a provider that does not promise iss: %v", err)
	}
	strict := start(t)
	strict.Describe("authorization_response_iss_parameter_supported", true)
	strict.works()
	answer = strict.authorize(proof)
	answer.Del("iss")
	if _, err := strict.finish(proof, answer); err == nil {
		t.Error("a missing iss passed although the provider promises one")
	}
}

func TestErrorsOfTheProvider(t *testing.T) {
	t.Parallel()
	s := start(t)
	proof := ProofFor("browser")
	if _, err := s.finish(proof, url.Values{"error": {"access_denied"}}); !errors.Is(err, ErrCancelled) {
		t.Errorf("access_denied = %v", err)
	}
	long := strings.Repeat("x", 5000)
	if _, err := s.finish(proof, url.Values{"error": {long}}); err == nil || errors.Is(err, ErrCancelled) || len(err.Error()) > 400 {
		t.Errorf("another error = %v", err)
	}
	s.RefuseWith("invalid_client")
	_, err := s.signIn()
	if err == nil || !strings.Contains(err.Error(), "invalid_client") || strings.Contains(err.Error(), openidtest.ClientSecret) ||
		strings.Contains(err.Error(), "text of the provider") {
		t.Errorf("a refused client = %v", err)
	}
}

func TestKeysAreCachedAndRotate(t *testing.T) {
	t.Parallel()
	s := start(t)
	first, second := s.Keys()[0], openidtest.NewKey(t, "second")
	for range 3 {
		s.works()
	}
	if n := s.KeyReads(); n != 1 {
		t.Errorf("the keys were read %d times for 3 sign-ins", n)
	}
	s.Publish(first, second)
	s.works()
	if n := s.KeyReads(); n != 2 {
		t.Errorf("the keys were read %d times after a rotation, want 2", n)
	}
	s.Publish(second)
	s.SignWith(first.Sign)
	s.works()
	s.client.keep = 0
	s.refuses("")
	s.SignWith(nil)
	s.works()
}

func TestDiscoveryIsStrict(t *testing.T) {
	t.Parallel()
	for name, broken := range map[string]struct {
		field   string
		value   any
		reason  string
		because string
	}{
		"another issuer":             {"issuer", "https://attacker.test", "issuer_mismatch", "issuer"},
		"a token endpoint over http": {"token_endpoint", "http://attacker.test/token", "unusable_endpoints", "endpoints"},
		"keys over http":             {"jwks_uri", "http://attacker.test/keys", "unusable_endpoints", "endpoints"},
		"a script to go to":          {"authorization_endpoint", "javascript:alert(1)", "unusable_endpoints", "endpoints"},
		"no token endpoint":          {"token_endpoint", "", "unusable_endpoints", "endpoints"},
		"only plain challenges":      {"code_challenge_methods_supported", []string{"plain"}, "pkce_unsupported", "PKCE"},
		"unknown authentication":     {"token_endpoint_auth_methods_supported", []string{"private_key_jwt"}, "client_auth_unknown", "client authentication"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := start(t)
			s.Describe(broken.field, broken.value)
			if address, err := s.client.AuthorizationURL(t.Context(), s.provider(), ProofFor("x"), time.Hour); err == nil || !strings.Contains(err.Error(), broken.because) {
				t.Errorf("AuthorizationURL = %q %v", address, err)
			}
			if got := s.test(s.provider()); got != "read_discovery failed "+broken.reason+", read_keys not_run, check_client not_run" {
				t.Errorf("Test = %s", got)
			}
		})
	}
}

func TestClientAuthenticationFollowsTheProvider(t *testing.T) {
	t.Parallel()
	for _, methods := range [][]string{{"client_secret_post"}, {"client_secret_basic"}, {"private_key_jwt", "client_secret_post"}} {
		s := start(t)
		s.Describe("token_endpoint_auth_methods_supported", methods)
		s.works()
	}
}

func TestPrivateAddressesNeedTheOperator(t *testing.T) {
	t.Parallel()
	var reached atomic.Bool
	internal := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Store(true) }))
	defer internal.Close()

	s := start(t)
	p := s.provider()
	p.Issuer = internal.URL
	if _, err := s.client.AuthorizationURL(t.Context(), p, ProofFor("x"), time.Hour); err == nil || !strings.Contains(err.Error(), "public internet") {
		t.Errorf("discovery at a private address: %v", err)
	}
	if got := s.test(p); got != "read_discovery failed private_address, read_keys not_run, check_client not_run" {
		t.Errorf("Test = %s", got)
	}

	s.Describe("jwks_uri", internal.URL+"/keys")
	s.refuses("public internet")
	if got := s.test(s.provider()); got != "read_discovery passed, read_keys failed private_address, check_client not_run" {
		t.Errorf("Test with private keys = %s", got)
	}

	s = start(t)
	s.Describe("token_endpoint", internal.URL+"/token")
	s.refuses("public internet")
	if got := s.test(s.provider()); got != "read_discovery passed, read_keys passed, check_client failed private_address" {
		t.Errorf("Test with a private token endpoint = %s", got)
	}

	s = start(t)
	s.RedirectEverything(internal.URL)
	if _, err := s.client.AuthorizationURL(t.Context(), s.provider(), ProofFor("x"), time.Hour); err == nil {
		t.Error("discovery follows redirects")
	}
	if reached.Load() {
		t.Error("a request reached the private address")
	}

	s.client = New(nil)
	if s.client.ValidIssuer(s.Issuer) {
		t.Error("an issuer over http is valid without the operator")
	}
	s.RedirectEverything("")
	if _, err := s.client.AuthorizationURL(t.Context(), s.provider(), ProofFor("x"), time.Hour); err == nil {
		t.Error("discovery over http works without the operator")
	}
}

func TestValidIssuer(t *testing.T) {
	t.Parallel()
	client := New([]string{"http://127.0.0.1:9000", "https://id.internal"})
	for issuer, want := range map[string]bool{
		"https://id.example.com": true, "https://id.example.com/": true, "https://id.example.com/realms/main": true,
		"https://id.internal": true, "http://127.0.0.1:9000/realms/main": true,

		"http://id.example.com": false, "http://127.0.0.1:9001": false, "https://me:secret@id.example.com": false, "https://id.example.com?x=1": false,
		"https://id.example.com?": false, "https://id.example.com#x": false, "id.example.com": false, "": false, "file:///etc/passwd": false,
		"https://" + strings.Repeat("a", 300) + ".test": false,
	} {
		if got := client.ValidIssuer(issuer); got != want {
			t.Errorf("ValidIssuer(%q) = %t, want %t", issuer, got, want)
		}
	}
}

func (s setup) test(p Provider) string {
	s.t.Helper()
	var out []string
	for _, check := range s.client.Test(s.t.Context(), p) {
		line := check.Name + " " + check.Result
		if (check.Reason != nil) != (check.Result == "failed") || (check.Detail != nil) != (check.Result == "failed") {
			s.t.Errorf("check = %+v", check)
		}
		if check.Reason != nil {
			line += " " + *check.Reason
			if *check.Detail == "" {
				s.t.Errorf("%s has no explanation", *check.Reason)
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, ", ")
}

func TestTryingAProvider(t *testing.T) {
	t.Parallel()
	s := start(t)
	if got := s.test(s.provider()); got != "read_discovery passed, read_keys passed, check_client passed" {
		t.Errorf("a working provider: %s", got)
	}
	wrong := s.provider()
	wrong.ClientSecret = "wrong"
	if got := s.test(wrong); got != "read_discovery passed, read_keys passed, check_client failed client_refused" {
		t.Errorf("a wrong secret: %s", got)
	}
	s.RefuseWith("invalid_request")
	if got := s.test(s.provider()); got != "read_discovery passed, read_keys passed, check_client failed client_not_checked" {
		t.Errorf("an unclear answer: %s", got)
	}
	s.Publish()
	if got := s.test(s.provider()); got != "read_discovery passed, read_keys failed no_signing_keys, check_client not_run" {
		t.Errorf("no keys: %s", got)
	}
	missing := s.provider()
	missing.Issuer += "/realms/none"
	if got := s.test(missing); got != "read_discovery failed unreachable, read_keys not_run, check_client not_run" {
		t.Errorf("no such provider: %s", got)
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGoogle(t *testing.T) {
	t.Parallel()
	const issuer = "https://accounts.google.com"
	s := start(t)
	s.Issuer = issuer
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	s.PublishAlso(jose.JSONWebKey{Key: private.Public(), KeyID: "google", Algorithm: "RS256", Use: "sig"})
	s.SignWith(func(payload []byte) string {
		return openidtest.Sign(jose.RS256, jose.JSONWebKey{Key: private, KeyID: "google"}, payload)
	})
	for field, value := range map[string]any{
		"issuer": issuer, "authorization_endpoint": issuer + "/o/oauth2/v2/auth", "token_endpoint": "https://oauth2.googleapis.com/token",
		"jwks_uri": "https://www.googleapis.com/keys", "id_token_signing_alg_values_supported": []string{"RS256"},
		"code_challenge_methods_supported":               []string{"plain", "S256"},
		"token_endpoint_auth_methods_supported":          []string{"client_secret_post", "client_secret_basic"},
		"authorization_response_iss_parameter_supported": true,
	} {
		s.Describe(field, value)
	}
	s.client = New(nil)
	s.client.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || !strings.HasSuffix(r.URL.Host, ".google.com") && !strings.HasSuffix(r.URL.Host, ".googleapis.com") {
			t.Errorf("a request to %s", r.URL)
		}
		answer := httptest.NewRecorder()
		s.Serve(answer, r)
		return answer.Result(), nil
	})
	if !s.client.ValidIssuer(issuer) {
		t.Error("Google's issuer is not valid")
	}
	s.works()
	s.Tamper(func(c openidtest.Claims) { c["iss"] = "https://accounts.google.com.attacker.test" })
	s.refuses("different provider")
}
