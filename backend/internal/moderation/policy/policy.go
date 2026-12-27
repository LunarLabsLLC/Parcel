package policy

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const (
	Block      = "block"
	Allow      = "allow"
	Quarantine = "quarantine"
	Flag       = "flag"

	SniffBytes = 512

	maxPatterns = 200
)

type Policy struct {
	PublicExposure       string       `json:"public_exposure"`
	ExposureLimit        *string      `json:"public_exposure_limit"`
	Attestation          *Attestation `json:"hash_scan_attestation"`
	AttestationPermitted bool         `json:"attestation_permitted"`
	AttestationReason    Reason       `json:"attestation_reason"`
	Exposure             Exposure     `json:"exposure"`
	ScanPublic           bool         `json:"scan_public"`
	ScanPrivate          bool         `json:"scan_private"`
	PublicWithoutScan    string       `json:"public_without_scan"`
	MalwareAction        string       `json:"malware_action"`
	OversizeAction       string       `json:"oversize_action"`
	AllowedContentTypes  []string     `json:"allowed_content_types"`
	BlockedContentTypes  []string     `json:"blocked_content_types"`
	MaxObjectBytes       *int64       `json:"max_object_bytes"`
	RetentionDays        int          `json:"retention_days"`
	UpdatedAt            time.Time    `json:"updated_at"`
}

func (p Policy) CheckDeclaredType(contentType string) error {
	if matches(p.BlockedContentTypes, contentType) || (len(p.AllowedContentTypes) > 0 && !matches(p.AllowedContentTypes, contentType)) {
		return typeRefused()
	}
	return nil
}

func (p Policy) CheckContent(head []byte) error {
	if len(head) > 0 && matches(p.BlockedContentTypes, http.DetectContentType(head)) {
		return typeRefused()
	}
	return nil
}

func (p Policy) CheckSize(size int64) error {
	if p.MaxObjectBytes != nil && size > *p.MaxObjectBytes {
		return problem.New(http.StatusRequestEntityTooLarge, "object_too_large",
			fmt.Sprintf("This instance accepts files of at most %d bytes.", *p.MaxObjectBytes))
	}
	return nil
}

func typeRefused() error {
	return problem.New(http.StatusUnsupportedMediaType, "content_type_not_allowed", "This instance does not accept this type of file.")
}

func matches(patterns []string, contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(patterns, func(pattern string) bool {
		family, wildcard := strings.CutSuffix(pattern, "*")
		return pattern == mediaType || (wildcard && strings.HasPrefix(mediaType, family))
	})
}

type Store struct {
	pool     *pgxpool.Pool
	scanners []string
	matchers []scan.Scanner
	due      chan struct{}
}

func NewStore(pool *pgxpool.Pool, scanners []scan.Scanner) *Store {
	matchers := slices.DeleteFunc(slices.Clone(scanners), func(s scan.Scanner) bool { return s.Finds() != scan.KnownHash })
	names := make([]string, len(scanners))
	for i, scanner := range scanners {
		names[i] = scanner.Name()
	}
	return &Store{pool: pool, scanners: names, matchers: matchers, due: make(chan struct{}, 1)}
}

func (s *Store) Due() <-chan struct{} {
	return s.due
}

func (s *Store) Wake() {
	select {
	case s.due <- struct{}{}:
	default:
	}
}

func (s *Store) Current(ctx context.Context) (Policy, error) {
	return s.read(ctx, s.pool, "")
}

func (s *Store) Lock(ctx context.Context, tx pgx.Tx) (Policy, error) {
	return s.read(ctx, tx, "FOR SHARE")
}

func (s *Store) read(ctx context.Context, db database.Querier, suffix string) (Policy, error) {
	var p Policy
	err := db.QueryRow(ctx, `
		SELECT coalesce(scan_public, $1), scan_private, public_without_scan, malware_action, oversize_action,
			allowed_content_types, blocked_content_types, max_object_bytes, retention_days, updated_at,
			coalesce(public_exposure, public_exposure_limit, $2), public_exposure_limit, hash_scan_attestation, attestation_permitted
		FROM moderation_policy `+suffix, len(s.scanners) > 0, DefaultExposure).Scan(&p.ScanPublic, &p.ScanPrivate, &p.PublicWithoutScan, &p.MalwareAction, &p.OversizeAction,
		&p.AllowedContentTypes, &p.BlockedContentTypes, &p.MaxObjectBytes, &p.RetentionDays, &p.UpdatedAt,
		&p.PublicExposure, &p.ExposureLimit, &p.Attestation, &p.AttestationPermitted)
	if err != nil {
		return Policy{}, fmt.Errorf("read moderation policy: %w", err)
	}
	if p.ExposureLimit != nil {
		p.PublicExposure = strictest(p.PublicExposure, *p.ExposureLimit)
	}
	p.AttestationReason = attestationReason(p.AttestationPermitted)
	p.Exposure = s.exposure(ctx, p)
	return p, nil
}

type NewAttestation struct {
	Service   string `json:"service"`
	Statement string `json:"statement"`
}

type Change struct {
	ExpectedUpdatedAt   *time.Time
	PublicExposure      *string
	SetAttestation      bool
	Attestation         *NewAttestation
	ScanPublic          *bool
	ScanPrivate         *bool
	PublicWithoutScan   *string
	MalwareAction       *string
	OversizeAction      *string
	AllowedContentTypes []string
	BlockedContentTypes []string
	SetMaxObjectBytes   bool
	MaxObjectBytes      *int64
	RetentionDays       *int
}

var patternFormat = regexp.MustCompile(`^[a-z0-9][a-z0-9!#$&^_.+-]*/(\*|[a-z0-9][a-z0-9!#$&^_.+-]*)$`)

func (c Change) check() error {
	var fields validate.Fields
	if c.ScanPublic == nil && c.ScanPrivate == nil && c.PublicWithoutScan == nil && c.MalwareAction == nil && c.OversizeAction == nil &&
		c.AllowedContentTypes == nil && c.BlockedContentTypes == nil && !c.SetMaxObjectBytes && c.RetentionDays == nil && c.PublicExposure == nil && !c.SetAttestation {
		fields.Add("body", "must change at least one field")
	}
	if c.ExpectedUpdatedAt == nil {
		fields.Add("expected_updated_at", "must be the updated_at of the policy you change")
	}
	for name, choice := range map[string]struct {
		value   *string
		allowed []string
	}{
		"public_exposure":     {c.PublicExposure, fromLooseToStrict},
		"public_without_scan": {c.PublicWithoutScan, []string{Block, Allow}},
		"malware_action":      {c.MalwareAction, []string{Quarantine, Flag}},
		"oversize_action":     {c.OversizeAction, []string{Flag, Allow}},
	} {
		if choice.value != nil && !slices.Contains(choice.allowed, *choice.value) {
			fields.Add(name, "must be one of "+strings.Join(choice.allowed, ", "))
		}
	}
	for name, patterns := range map[string][]string{"allowed_content_types": c.AllowedContentTypes, "blocked_content_types": c.BlockedContentTypes} {
		if len(patterns) > maxPatterns {
			fields.Add(name, fmt.Sprintf("must have at most %d entries", maxPatterns))
		}
		if slices.ContainsFunc(patterns, func(p string) bool { return len(p) > 255 || !patternFormat.MatchString(p) }) {
			fields.Add(name, "must contain lowercase media types such as image/png or image/*")
		}
	}
	if a := c.Attestation; a != nil {
		if a.Service != CloudflareCSAM {
			fields.Add("hash_scan_attestation", "must name the service "+CloudflareCSAM)
		}
		if a.Statement = strings.TrimSpace(a.Statement); utf8.RuneCountInString(a.Statement) < 10 || utf8.RuneCountInString(a.Statement) > 2000 {
			fields.Add("hash_scan_attestation", "must have a statement of 10 to 2000 characters")
		}
	}
	if c.MaxObjectBytes != nil && *c.MaxObjectBytes < 1 {
		fields.Add("max_object_bytes", "must be a positive number or null")
	}
	if c.RetentionDays != nil && (*c.RetentionDays < 1 || *c.RetentionDays > 3650) {
		fields.Add("retention_days", "must be from 1 to 3650")
	}
	return fields.Err()
}

func (s *Store) apply(ctx context.Context, tx pgx.Tx, c Change) (before, after Policy, err error) {
	if err := c.check(); err != nil {
		return before, after, err
	}
	if len(s.scanners) == 0 && ((c.ScanPublic != nil && *c.ScanPublic) || (c.ScanPrivate != nil && *c.ScanPrivate)) {
		return before, after, problem.Conflict("no_scanner_configured", "Set PARCEL_CLAMAV_ADDR or PARCEL_HASH_LIST_FILE before you turn on scanning.")
	}
	var attestation *Attestation
	if c.Attestation != nil {
		attestation = &Attestation{Service: c.Attestation.Service, Statement: c.Attestation.Statement, AttestedBy: audit.ActorFrom(ctx), AttestedAt: time.Now().UTC()}
	}
	if before, err = s.read(ctx, tx, "FOR UPDATE"); err != nil {
		return before, after, err
	}
	if !before.UpdatedAt.Equal(*c.ExpectedUpdatedAt) {
		conflict := problem.Conflict("policy_changed", "The moderation policy changed after you loaded it, so nothing was saved. Read it again, then decide.")
		conflict.Current.Policy = before
		return before, after, conflict
	}
	if limit := before.ExposureLimit; limit != nil && c.PublicExposure != nil && strictest(*c.PublicExposure, *limit) != *c.PublicExposure {
		return before, after, problem.Conflict("public_exposure_locked",
			"PARCEL_PUBLIC_EXPOSURE is "+*limit+". Here you can only choose something stricter.")
	}
	if attestation != nil && !before.AttestationPermitted {
		return before, after, problem.Conflict("attestation_forbidden", before.AttestationReason.Detail)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE moderation_policy SET scan_public = coalesce($1, scan_public), scan_private = coalesce($2, scan_private),
			public_without_scan = coalesce($3, public_without_scan), malware_action = coalesce($4, malware_action),
			oversize_action = coalesce($5, oversize_action), allowed_content_types = coalesce($6, allowed_content_types),
			blocked_content_types = coalesce($7, blocked_content_types),
			max_object_bytes = CASE WHEN $8 THEN $9 ELSE max_object_bytes END,
			retention_days = coalesce($10, retention_days), public_exposure = coalesce($11, public_exposure),
			hash_scan_attestation = CASE WHEN $12 THEN $13::jsonb ELSE hash_scan_attestation END`,
		c.ScanPublic, c.ScanPrivate, c.PublicWithoutScan, c.MalwareAction, c.OversizeAction, c.AllowedContentTypes, c.BlockedContentTypes,
		c.SetMaxObjectBytes, c.MaxObjectBytes, c.RetentionDays, c.PublicExposure, c.SetAttestation, attestation); err != nil {
		return before, after, fmt.Errorf("update moderation policy: %w", err)
	}
	after, err = s.read(ctx, tx, "")
	return before, after, err
}

func (s *Store) Update(ctx context.Context, c Change) (Policy, error) {
	var after Policy
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var before Policy
		var err error
		if before, after, err = s.apply(ctx, tx, c); err != nil {
			return err
		}
		if err := Queue(ctx, tx, after, ""); err != nil {
			return err
		}
		if c.SetAttestation && (after.Attestation != nil || before.Attestation != nil) {
			action, subject := "moderation.hash_scan_attest", after.Attestation
			if after.Attestation == nil {
				action, subject = "moderation.hash_scan_withdraw", before.Attestation
			}
			if err := record(ctx, tx, action, map[string]any{"attestation": subject}); err != nil {
				return err
			}
		}
		return record(ctx, tx, "moderation.policy_update", map[string]any{"before": before, "after": after})
	})
	if err != nil {
		return Policy{}, err
	}
	s.Wake()
	return after, nil
}

func record(ctx context.Context, tx pgx.Tx, action string, metadata map[string]any) error {
	return audit.Record(ctx, tx, audit.Entry{
		Action: action, Resource: audit.Resource{Type: "moderation_policy", Name: "Moderation policy"}, Metadata: metadata,
	})
}

func (s *Store) Start(ctx context.Context, exposureLimit string, attestationPermitted bool) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		before, err := s.read(ctx, tx, "FOR UPDATE")
		if err != nil {
			return err
		}
		changed, err := tx.Exec(ctx, `
			UPDATE moderation_policy SET public_exposure_limit = nullif($1, ''), attestation_permitted = $2, scanners = $3
			WHERE public_exposure_limit IS DISTINCT FROM nullif($1, '') OR attestation_permitted <> $2 OR scanners <> $3`,
			exposureLimit, attestationPermitted, s.scanners)
		if err != nil {
			return fmt.Errorf("apply configured limits: %w", err)
		}
		after, err := s.read(ctx, tx, "")
		if err != nil {
			return err
		}
		if err := Queue(ctx, tx, after, ""); err != nil || changed.RowsAffected() == 0 {
			return err
		}
		return record(ctx, tx, "moderation.policy_update", map[string]any{"before": before, "after": after, "scanners": s.scanners})
	})
}

func Queue(ctx context.Context, tx pgx.Tx, p Policy, bucketID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE objects o SET moderation_state = CASE WHEN o.moderation_state IN ('unscanned', 'clean') THEN 'pending' ELSE 'unscanned' END,
			scan_attempts = 0, scan_not_before = now()
		FROM buckets b
		WHERE b.id = o.bucket_id AND ($3 = '' OR b.id = nullif($3, '')::uuid)
			AND CASE WHEN o.moderation_state IN ('unscanned', 'pending', 'error')
					THEN (o.moderation_state = 'unscanned') = ($1 OR ($2 AND b.visibility = 'public'))
				ELSE o.moderation_state = 'clean' AND $4 AND NOT o.hash_checked AND ($1 OR b.visibility = 'public') END`,
		p.ScanPrivate, p.ScanPublic, bucketID, p.Exposure.hashesRequired)
	if err != nil {
		return fmt.Errorf("queue scans: %w", err)
	}
	return nil
}
