package openid

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/sync/singleflight"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/egress"
)

const (
	keepDiscovery  = 10 * time.Minute
	maxErrorLength = 300
	maxSubject     = 255
	clockSkew      = 5 * time.Minute

	essentialClaims = `{"id_token":{"auth_time":{"essential":true}}}`
)

var ErrCancelled = errors.New("the person cancelled at the provider")

var (
	errEndpoints = errors.New("the provider names no usable endpoints")
	errPKCE      = errors.New("the provider does not support PKCE with S256")
	errClient    = errors.New("the provider supports no usable client authentication")
)

type Provider struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type Identity struct {
	Subject       string
	Email         string
	EmailVerified bool
	Name          string

	AuthenticatedAt *time.Time
}

type Client struct {
	http    *http.Client
	private egress.Origins
	keep    time.Duration

	flights singleflight.Group
	mu      sync.Mutex
	known   map[string]discovery
}

type discovery struct {
	provider    *oidc.Provider
	keysURL     string
	style       oauth2.AuthStyle
	namesIssuer bool
	readAt      time.Time
}

func New(private []string) *Client {
	return &Client{http: egress.NewBoundedClient(private), private: private, keep: keepDiscovery, known: map[string]discovery{}}
}

func (c *Client) ValidIssuer(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && len(raw) <= 300 && c.private.Permit(u) && u.RawQuery == "" && !strings.ContainsAny(raw, "?#")
}

func (c *Client) AuthorizationURL(ctx context.Context, p Provider, proof Proof, maxAge time.Duration) (string, error) {
	d, err := c.discover(ctx, p.Issuer)
	if err != nil {
		return "", printable(err)
	}
	return d.client(p).AuthCodeURL(proof.State, oidc.Nonce(proof.Nonce), oauth2.S256ChallengeOption(proof.Verifier),
		oauth2.SetAuthURLParam("max_age", strconv.Itoa(int(maxAge.Seconds()))), oauth2.SetAuthURLParam("claims", essentialClaims)), nil
}

func unreadable(r rune) bool {
	return unicode.IsControl(r) || r == utf8.RuneError
}

func (c *Client) Finish(ctx context.Context, p Provider, proof Proof, answer url.Values) (Identity, error) {
	d, err := c.discover(ctx, p.Issuer)
	if err != nil {
		return Identity{}, printable(err)
	}
	if issuer := answer.Get("iss"); issuer != p.Issuer && (issuer != "" || d.namesIssuer) {
		return Identity{}, fmt.Errorf("the answer comes from %s", shorten(issuer))
	}
	if code := answer.Get("error"); code == "access_denied" {
		return Identity{}, ErrCancelled
	} else if code != "" {
		return Identity{}, fmt.Errorf("the provider answered with the error %s", shorten(code))
	}
	tokens, err := d.client(p).Exchange(oidc.ClientContext(ctx, c.http), answer.Get("code"), oauth2.VerifierOption(proof.Verifier))
	if err != nil {
		return Identity{}, printable(err)
	}
	raw, _ := tokens.Extra("id_token").(string)
	return d.identify(ctx, p, proof, raw)
}

func (d discovery) identify(ctx context.Context, p Provider, proof Proof, raw string) (Identity, error) {
	token, err := d.provider.Verifier(&oidc.Config{ClientID: p.ClientID}).Verify(ctx, raw)
	if err != nil {
		return Identity{}, printable(err)
	}
	var claims claimSet
	if err := token.Claims(&claims); err != nil {
		return Identity{}, printable(err)
	}
	if name := claims.misspelled(); name != "" {
		return Identity{}, fmt.Errorf("the ID token has a claim spelled %s", shorten(name))
	}
	if subtle.ConstantTimeCompare([]byte(token.Nonce), []byte(proof.Nonce)) != 1 {
		return Identity{}, errors.New("the ID token belongs to another sign-in")
	}
	var party string
	if raw, named := claims["azp"]; named && json.Unmarshal(raw, &party) != nil || party != p.ClientID && (party != "" || len(token.Audience) > 1) {
		return Identity{}, errors.New("the ID token was issued to another client")
	}
	if token.Subject == "" || len(token.Subject) > maxSubject || strings.ContainsFunc(token.Subject, unreadable) {
		return Identity{}, errors.New("the ID token has no usable subject")
	}
	return Identity{
		Subject: token.Subject, Email: claims.text("email"), EmailVerified: string(claims["email_verified"]) == "true", Name: claims.text("name"),
		AuthenticatedAt: claims.authenticatedAt(time.Now()),
	}, nil
}

type claimSet map[string]json.RawMessage

var protocolClaims = []string{"iss", "sub", "aud", "azp", "exp", "iat", "nbf", "nonce", "at_hash", "_claim_names", "_claim_sources"}

func (c claimSet) misspelled() string {
	for name := range c {
		if !slices.Contains(protocolClaims, name) && slices.ContainsFunc(protocolClaims, func(exact string) bool { return strings.EqualFold(exact, name) }) {
			return name
		}
	}
	return ""
}

func (c claimSet) authenticatedAt(now time.Time) *time.Time {
	raw, named := c["auth_time"]
	if !named {
		return nil
	}
	var seconds float64
	at := time.Unix(0, 0)
	if json.Unmarshal(raw, &seconds) == nil && seconds > 0 && seconds < float64(now.Add(clockSkew).Unix()) {
		at = time.Unix(int64(seconds), 0)
	}
	if at.After(now) {
		at = now
	}
	return &at
}

func (c claimSet) text(name string) string {
	var value string
	if json.Unmarshal(c[name], &value) != nil {
		return ""
	}
	return value
}

func (d discovery) client(p Provider) *oauth2.Config {
	endpoint := d.provider.Endpoint()
	endpoint.AuthStyle = d.style
	return &oauth2.Config{
		ClientID: p.ClientID, ClientSecret: p.ClientSecret, RedirectURL: p.RedirectURL, Endpoint: endpoint,
		Scopes: []string{oidc.ScopeOpenID, "email", "profile"},
	}
}

func (c *Client) discover(ctx context.Context, issuer string) (discovery, error) {
	c.mu.Lock()
	found, ok := c.known[issuer]
	c.mu.Unlock()
	if ok && time.Since(found.readAt) < c.keep {
		return found, nil
	}
	fresh, err, _ := c.flights.Do(issuer, func() (any, error) {
		d, err := c.read(context.WithoutCancel(ctx), issuer)
		if err == nil {
			c.mu.Lock()
			c.known[issuer] = d
			c.mu.Unlock()
		}
		return d, err
	})
	if err != nil {
		return discovery{}, err
	}
	return fresh.(discovery), nil
}

func (c *Client) read(ctx context.Context, issuer string) (discovery, error) {
	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, c.http), issuer)
	if err != nil {
		return discovery{}, err
	}
	var metadata struct {
		Authorization string   `json:"authorization_endpoint"`
		Token         string   `json:"token_endpoint"`
		Keys          string   `json:"jwks_uri"`
		Challenges    []string `json:"code_challenge_methods_supported"`
		ClientAuth    []string `json:"token_endpoint_auth_methods_supported"`
		NamesIssuer   bool     `json:"authorization_response_iss_parameter_supported"`
	}
	if err := provider.Claims(&metadata); err != nil {
		return discovery{}, err
	}
	for _, endpoint := range []string{metadata.Authorization, metadata.Token, metadata.Keys} {
		if u, err := url.Parse(endpoint); err != nil || !c.private.Permit(u) {
			return discovery{}, errEndpoints
		}
	}
	if metadata.Challenges != nil && !slices.Contains(metadata.Challenges, "S256") {
		return discovery{}, errPKCE
	}
	d := discovery{provider: provider, keysURL: metadata.Keys, namesIssuer: metadata.NamesIssuer, readAt: time.Now()}
	switch {
	case metadata.ClientAuth == nil || slices.Contains(metadata.ClientAuth, "client_secret_basic"):
		d.style = oauth2.AuthStyleInHeader
	case slices.Contains(metadata.ClientAuth, "client_secret_post"):
		d.style = oauth2.AuthStyleInParams
	default:
		return discovery{}, errClient
	}
	return d, nil
}

func printable(err error) error {
	if refused, ok := errors.AsType[*oauth2.RetrieveError](err); ok {
		return fmt.Errorf("the token endpoint answered %d %s", refused.Response.StatusCode, shorten(refused.ErrorCode))
	}
	return errors.New(shorten(err.Error()))
}

func shorten(text string) string {
	if len(text) > maxErrorLength {
		text = text[:maxErrorLength]
	}
	return strings.ToValidUTF8(text, "")
}
