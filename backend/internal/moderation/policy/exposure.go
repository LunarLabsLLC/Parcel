package policy

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

const (
	Allowed             = "allowed"
	RequiresHashScanner = "requires_hash_scanner"
	Disabled            = "disabled"

	DefaultExposure = RequiresHashScanner

	CloudflareCSAM = "cloudflare_csam"

	attested = "attested"
)

var fromLooseToStrict = []string{Allowed, RequiresHashScanner, Disabled}

func strictest(a, b string) string {
	return fromLooseToStrict[max(slices.Index(fromLooseToStrict, a), slices.Index(fromLooseToStrict, b))]
}

type Attestation struct {
	Service    string      `json:"service"`
	Statement  string      `json:"statement"`
	AttestedBy audit.Actor `json:"attested_by"`
	AttestedAt time.Time   `json:"attested_at"`
}

type Reason struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type Exposure struct {
	PublicLinks bool     `json:"public_links"`
	SignedLinks bool     `json:"signed_links"`
	Reasons     []Reason `json:"reasons"`

	hashesRequired bool
}

func (e Exposure) Serves(audience Audience) bool {
	switch audience {
	case Members, Preview:
		return true
	case PublicLink:
		return e.PublicLinks
	}
	return e.SignedLinks
}

func (s *Store) LinksOpen(ctx context.Context) error {
	current, err := s.Current(ctx)
	if err == nil && !current.Exposure.Serves(SignedLink) {
		err = ExposureBlocked()
	}
	return err
}

func ExposureBlocked() *problem.Error {
	return problem.Forbidden("public_exposure_blocked", "The operator of this instance does not allow public sharing at the moment.")
}

func attestationReason(permitted bool) Reason {
	if permitted {
		return Reason{"permitted_by_configuration", "PARCEL_CLOUDFLARE_ATTESTATION is permitted."}
	}
	return Reason{"forbidden_by_configuration", "PARCEL_CLOUDFLARE_ATTESTATION is forbidden, so nobody can attest on this instance. An earlier attestation opens nothing and can be withdrawn."}
}

func (s *Store) exposure(ctx context.Context, p Policy) Exposure {
	switch p.PublicExposure {
	case Allowed:
		return Exposure{PublicLinks: true, SignedLinks: true, Reasons: []Reason{
			{"allowed_by_policy", "public_exposure is allowed, so files are shared without a check against known hashes."},
		}}
	case Disabled:
		return Exposure{Reasons: []Reason{{"disabled_by_policy", "public_exposure is disabled."}}}
	}
	check, ready := s.hashCheck(ctx, p)
	e := Exposure{PublicLinks: ready, SignedLinks: ready, Reasons: []Reason{check}, hashesRequired: len(s.matchers) > 0 && p.ScanPublic}
	if !ready && p.Attestation != nil && p.AttestationPermitted {
		e.PublicLinks = true
		e.Reasons = append(e.Reasons, Reason{attested, fmt.Sprintf(
			"%s attested that %s checks public files. Parcel cannot verify this, and that service looks only at images that are already public. Signed links stay closed, because it never sees them.",
			p.Attestation.AttestedBy.Name, p.Attestation.Service)})
	}
	return e
}

func (s *Store) hashCheck(ctx context.Context, p Policy) (Reason, bool) {
	if len(s.matchers) == 0 {
		return Reason{"hash_scanner_missing", "No scanner compares files with known hashes. Set PARCEL_HASH_LIST_FILE. ClamAV does not count."}, false
	}
	if !p.ScanPublic {
		return Reason{"public_scans_off", "A hash scanner is configured, but scan_public is false, so nothing is checked."}, false
	}
	for _, matcher := range s.matchers {
		if _, err := matcher.Check(ctx); err != nil {
			return Reason{"hash_scanner_unavailable", matcher.Name() + " does not work: " + err.Error()}, false
		}
	}
	return Reason{"hash_scanner_ready", "Every file is compared with known hashes before it is shared."}, true
}
