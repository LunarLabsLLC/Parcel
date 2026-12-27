package openid

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/egress"
)

type Check struct {
	Name   string  `json:"name"`
	Result string  `json:"result"`
	Reason *string `json:"reason"`
	Detail *string `json:"detail"`
}

const testCode = "parcel-connection-test"

var steps = [...]string{"read_discovery", "read_keys", "check_client"}

var explanations = map[string]string{
	"unreachable":         "The provider did not answer with a discovery document at this issuer.",
	"private_address":     "The provider is at a private address or without HTTPS. The operator can allow it in PARCEL_OIDC_PRIVATE_ORIGINS.",
	"issuer_mismatch":     "The provider calls itself by another issuer. Copy the issuer exactly, with or without the slash at its end.",
	"unusable_endpoints":  "The discovery document has no usable addresses for signing in.",
	"pkce_unsupported":    "The provider does not support PKCE with S256.",
	"client_auth_unknown": "The provider accepts neither client_secret_basic nor client_secret_post.",
	"no_signing_keys":     "The provider publishes no keys that Parcel can check signatures with.",
	"client_refused":      "The provider refused the client ID or the client secret.",
	"client_not_checked":  "The provider did not say whether the client ID and the client secret are right.",
}

func (c *Client) Test(ctx context.Context, p Provider) []Check {
	checks := make([]Check, len(steps))
	for i, name := range steps {
		checks[i] = Check{Name: name, Result: "not_run"}
	}
	settle := func(i int, reason string) bool {
		checks[i].Result = "passed"
		if reason != "" {
			detail := explanations[reason]
			checks[i].Result, checks[i].Reason, checks[i].Detail = "failed", &reason, &detail
		}
		return reason == ""
	}
	d, err := c.read(ctx, p.Issuer)
	if !settle(0, reasonOf(err)) || !settle(1, c.checkKeys(ctx, d.keysURL)) {
		return checks
	}
	settle(2, c.checkClient(ctx, d, p))
	return checks
}

func reasonOf(err error) string {
	_, mismatch := errors.AsType[*oidc.IssuerMismatchError](err)
	switch {
	case err == nil:
		return ""
	case errors.Is(err, egress.ErrRefused):
		return "private_address"
	case mismatch:
		return "issuer_mismatch"
	case errors.Is(err, errEndpoints):
		return "unusable_endpoints"
	case errors.Is(err, errPKCE):
		return "pkce_unsupported"
	case errors.Is(err, errClient):
		return "client_auth_unknown"
	}
	return "unreachable"
}

func (c *Client) checkKeys(ctx context.Context, address string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "no_signing_keys"
	}
	res, err := c.http.Do(req)
	if errors.Is(err, egress.ErrRefused) {
		return "private_address"
	}
	if err != nil {
		return "no_signing_keys"
	}
	defer res.Body.Close()
	var set struct {
		Keys []struct {
			Type string `json:"kty"`
			Use  string `json:"use"`
		} `json:"keys"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&set) != nil {
		return "no_signing_keys"
	}
	for _, key := range set.Keys {
		if key.Use != "enc" && (key.Type == "RSA" || key.Type == "EC" || key.Type == "OKP") {
			return ""
		}
	}
	return "no_signing_keys"
}

func (c *Client) checkClient(ctx context.Context, d discovery, p Provider) string {
	_, err := d.client(p).Exchange(oidc.ClientContext(ctx, c.http), testCode, oauth2.VerifierOption(ProofFor(testCode).Verifier))
	refused, answered := errors.AsType[*oauth2.RetrieveError](err)
	switch {
	case errors.Is(err, egress.ErrRefused):
		return "private_address"
	case !answered:
		return "client_not_checked"
	case refused.ErrorCode == "invalid_grant":
		return ""
	case refused.ErrorCode == "invalid_client" || refused.ErrorCode == "unauthorized_client":
		return "client_refused"
	}
	return "client_not_checked"
}
