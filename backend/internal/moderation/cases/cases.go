package cases

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const (
	StatusOpen        = "open"
	StatusQuarantined = "quarantined"
	StatusDismissed   = "dismissed"
	StatusRemoved     = "removed"

	SourceScanner = "scanner"
	SourceReport  = "report"

	CategoryUnscannable = "unscannable"

	contentInBucket = "in_bucket"
	contentRetained = "retained"
	contentDeleted  = "deleted"
	contentNotFound = "not_found"

	sortSeverity = "severity"
	sortOldest   = "oldest"
	sortNewest   = "newest"

	detailReports = 100
	detailEvents  = 200
)

var (
	statuses = []string{StatusOpen, StatusQuarantined, StatusDismissed, StatusRemoved}
	sorts    = []string{sortSeverity, sortOldest, sortNewest}

	severities = []string{"critical", "high", "routine"}
	critical   = []string{"child_safety", "known_hash"}
	high       = []string{"malware", "phishing", "illegal"}
	routine    = []string{CategoryCopyright, "personal_data", CategoryUnscannable, "other"}
	categories = slices.Concat(critical, high, routine)
)

func rank(category string) int {
	switch {
	case slices.Contains(critical, category):
		return 0
	case slices.Contains(high, category):
		return 1
	}
	return 2
}

type Finding struct {
	Scanner string    `json:"scanner"`
	Label   string    `json:"label"`
	FoundAt time.Time `json:"found_at"`
}

type File struct {
	ID             string        `json:"id"`
	Size           int64         `json:"size"`
	ContentType    string        `json:"content_type"`
	ChecksumSHA256 *string       `json:"checksum_sha256"`
	ChecksumType   string        `json:"checksum_type"`
	BucketName     string        `json:"bucket_name"`
	ProjectID      string        `json:"project_id"`
	Visibility     *string       `json:"visibility"`
	State          *policy.State `json:"state"`
	Attached       bool          `json:"attached"`
	storageKey     string
	hashChecked    bool
	trusted        *bool
	membersOnly    bool
}

type Owner struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Slug      *string `json:"slug"`
	Suspended bool    `json:"suspended"`
}

func (o *Owner) resource() *audit.Resource {
	if o == nil {
		return nil
	}
	return &audit.Resource{Type: "organization", ID: &o.ID, Name: o.Name}
}

type Reach struct {
	Members     policy.Access `json:"members"`
	PublicLink  policy.Access `json:"public_link"`
	SignedLinks policy.Access `json:"signed_links"`
}

type Case struct {
	ID             string     `json:"id"`
	Status         string     `json:"status"`
	Category       string     `json:"category"`
	Severity       string     `json:"severity"`
	Source         string     `json:"source"`
	BucketID       string     `json:"bucket_id"`
	Key            string     `json:"key"`
	File           *File      `json:"file"`
	Organization   *Owner     `json:"organization"`
	Content        string     `json:"content"`
	ContentChanged bool       `json:"content_changed"`
	Reach          *Reach     `json:"reach"`
	Findings       []Finding  `json:"findings"`
	ReportCount    int        `json:"report_count"`
	LegalHold      bool       `json:"legal_hold"`
	RetainUntil    *time.Time `json:"retain_until"`
	OpenedAt       time.Time  `json:"opened_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	ResolvedAt     *time.Time `json:"resolved_at"`
}

type Detail struct {
	Case
	StorageKey *string       `json:"storage_key"`
	UploadedBy *audit.Event  `json:"uploaded_by"`
	Reports    []Report      `json:"reports"`
	Events     []audit.Event `json:"events"`
}

func (c Case) active() bool {
	return c.Status == StatusOpen || c.Status == StatusQuarantined
}

func (c Case) reach(p policy.Policy) *Reach {
	if c.Content != contentInBucket {
		return nil
	}
	reach := &Reach{Members: policy.Closed, PublicLink: policy.Closed, SignedLinks: policy.Closed}
	if !c.Organization.Suspended {
		access := func(audience policy.Audience) policy.Access {
			if c.File.membersOnly && audience != policy.Members {
				return policy.Closed
			}
			return p.Access(*c.File.State, c.File.hashChecked, audience)
		}
		reach = &Reach{Members: access(policy.Members), PublicLink: access(policy.PublicLink), SignedLinks: access(policy.SignedLink)}
	}
	if *c.File.Visibility == string(buckets.Private) {
		reach.PublicLink = policy.NoLink
	}
	return reach
}

type Service struct {
	pool   *pgxpool.Pool
	policy *policy.Store
	links  buckets.LinkPolicy
}

func New(pool *pgxpool.Pool, policyStore *policy.Store, links buckets.LinkPolicy) *Service {
	return &Service{pool: pool, policy: policyStore, links: links}
}

func (s *Service) addReach(ctx context.Context, p policy.Policy, found []Case) error {
	rules := map[string]buckets.LinkRules{}
	for i := range found {
		c := &found[i]
		if c.File != nil && c.File.trusted != nil {
			current, known := rules[c.BucketID]
			if !known {
				var err error
				if current, err = s.links.LinkRules(ctx, c.Organization.ID, c.File.ProjectID, c.BucketID); err != nil {
					return err
				}
				rules[c.BucketID] = current
			}
			c.File.membersOnly = current.CheckAttached(*c.File.trusted) != nil
		}
		c.Reach = c.reach(p)
	}
	return nil
}

const selectCases = `
	SELECT c.id::text, c.status, c.category, c.source, c.bucket_id::text, c.object_key, c.findings, c.report_count, c.legal_hold,
		c.retain_until, c.opened_at, c.updated_at, c.resolved_at, c.detached_at IS NOT NULL AND c.content_deleted_at IS NULL,
		coalesce(c.organization_id::text, ''), coalesce(org.name, c.organization_name, ''), org.slug, s.organization_id IS NOT NULL,
		coalesce(c.object_id::text, ''), coalesce(c.size, 0), coalesce(c.content_type, ''), encode(c.checksum_sha256, 'hex'),
		coalesce(c.checksum_type, ''), coalesce(c.bucket_name, ''), coalesce(c.project_id::text, ''), b.visibility, o.moderation_state,
		coalesce(c.storage_key, ''), coalesce(o.hash_checked, false),
		c.storage_key LIKE 'attached/%', a.trusted, c.content_changed
	FROM moderation_cases c
	LEFT JOIN objects o ON o.storage_key = c.storage_key
	LEFT JOIN buckets b ON b.id = c.bucket_id
	LEFT JOIN bucket_attachments a ON a.bucket_id = c.bucket_id
	LEFT JOIN organizations org ON org.id = c.organization_id
	LEFT JOIN organization_suspensions s ON s.organization_id = c.organization_id `

func scanCase(row pgx.CollectableRow) (Case, error) {
	var c Case
	var file File
	var owner Owner
	var retained bool
	var attached *bool
	err := row.Scan(&c.ID, &c.Status, &c.Category, &c.Source, &c.BucketID, &c.Key, &c.Findings, &c.ReportCount, &c.LegalHold,
		&c.RetainUntil, &c.OpenedAt, &c.UpdatedAt, &c.ResolvedAt, &retained, &owner.ID, &owner.Name, &owner.Slug, &owner.Suspended,
		&file.ID, &file.Size, &file.ContentType, &file.ChecksumSHA256, &file.ChecksumType, &file.BucketName, &file.ProjectID,
		&file.Visibility, &file.State, &file.storageKey, &file.hashChecked, &attached, &file.trusted, &c.ContentChanged)
	c.Severity = severities[rank(c.Category)]
	if file.storageKey == "" {
		c.Content = contentNotFound
		return c, err
	}
	file.Attached = attached != nil && *attached
	c.File, c.Organization = &file, &owner
	switch {
	case file.State != nil:
		c.Content = contentInBucket
	case retained:
		c.Content = contentRetained
	default:
		c.Content = contentDeleted
	}
	return c, err
}

type Filter struct {
	Status         string
	Categories     []string
	OrganizationID string
	Reference      string
	LegalHold      *bool
	Sort           string
}

type position struct {
	Sort string `json:"s"`
	Rank int    `json:"r"`
	paging.TimeCursor
}

func (f Filter) position(c Case) position {
	at := position{Sort: f.Sort, TimeCursor: paging.TimeCursor{At: c.OpenedAt, ID: c.ID}}
	if f.Sort == sortSeverity {
		at.Rank = rank(c.Category)
	}
	return at
}

func (s *Service) List(ctx context.Context, f Filter, page paging.Page) (paging.List[Case], error) {
	var fields validate.Fields
	if f.Status != "" && !slices.Contains(statuses, f.Status) {
		fields.Add("status", "must be one of "+strings.Join(statuses, ", "))
	}
	if slices.ContainsFunc(f.Categories, func(c string) bool { return !slices.Contains(categories, c) }) {
		fields.Add("category", "must be one of "+strings.Join(categories, ", "))
	}
	for name, id := range map[string]string{"organization_id": f.OrganizationID, "reference": f.Reference} {
		if id != "" && !validate.UUID(id) {
			fields.Add(name, "must be a UUID")
		}
	}
	if f.Sort = cmp.Or(f.Sort, sortSeverity); !slices.Contains(sorts, f.Sort) {
		fields.Add("sort", "must be one of "+strings.Join(sorts, ", "))
	}
	if err := fields.Err(); err != nil {
		return paging.List[Case]{}, err
	}
	after := position{Sort: f.Sort}
	if err := paging.Decode(page.Cursor, &after); err != nil {
		return paging.List[Case]{}, err
	}
	at, id, err := after.Position()
	if page.Cursor != "" && (err != nil || after.Sort != f.Sort) {
		return paging.List[Case]{}, paging.Malformed()
	}
	current, err := s.policy.Current(ctx)
	if err != nil {
		return paging.List[Case]{}, err
	}
	direction, beyond := "ASC", ">"
	if f.Sort == sortNewest {
		direction, beyond = "DESC", "<"
	}
	rows, err := s.pool.Query(ctx, selectCases+`
		CROSS JOIN LATERAL (SELECT CASE WHEN $1 <> 'severity' OR c.category = ANY ($2::text[]) THEN 0
			WHEN c.category = ANY ($3::text[]) THEN 1 ELSE 2 END AS place) ranked
		WHERE ($4 = '' OR c.status = $4) AND ($5::text[] IS NULL OR c.category = ANY ($5))
			AND ($6 = '' OR c.organization_id = nullif($6, '')::uuid)
			AND ($7::boolean IS NULL OR c.legal_hold = $7)
			AND ($8 = '' OR c.id = nullif($8, '')::uuid
				OR EXISTS (SELECT 1 FROM abuse_reports r WHERE r.case_id = c.id AND r.id = nullif($8, '')::uuid))
			AND ($9::timestamptz IS NULL OR (ranked.place, c.opened_at, c.id) `+beyond+` ($10, $9, $11::uuid))
		ORDER BY ranked.place `+direction+`, c.opened_at `+direction+`, c.id `+direction+`
		LIMIT $12`, f.Sort, critical, high, f.Status, f.Categories, f.OrganizationID, f.LegalHold, f.Reference,
		at, after.Rank, id, page.Limit+1)
	if err != nil {
		return paging.List[Case]{}, fmt.Errorf("list moderation cases: %w", err)
	}
	found, err := pgx.CollectRows(rows, scanCase)
	if err != nil {
		return paging.List[Case]{}, fmt.Errorf("read moderation cases: %w", err)
	}
	if err := s.addReach(ctx, current, found); err != nil {
		return paging.List[Case]{}, err
	}
	return paging.Cut(found, page.Limit, f.position), nil
}

func find(ctx context.Context, db database.Querier, caseID, suffix string) (Case, error) {
	if !validate.UUID(caseID) {
		return Case{}, problem.NotFound("case")
	}
	rows, err := db.Query(ctx, selectCases+`WHERE c.id = $1 `+suffix, caseID)
	if err != nil {
		return Case{}, fmt.Errorf("query moderation case: %w", err)
	}
	c, err := pgx.CollectExactlyOneRow(rows, scanCase)
	if errors.Is(err, pgx.ErrNoRows) {
		return Case{}, problem.NotFound("case")
	}
	return c, err
}

func (s *Service) Get(ctx context.Context, caseID string) (Detail, error) {
	c, err := find(ctx, s.pool, caseID, "")
	if err != nil {
		return Detail{}, err
	}
	current, err := s.policy.Current(ctx)
	if err != nil {
		return Detail{}, err
	}
	reached := []Case{c}
	if err := s.addReach(ctx, current, reached); err != nil {
		return Detail{}, err
	}
	detail := Detail{Case: reached[0]}
	if detail.Reports, err = s.reports(ctx, c.ID); err != nil {
		return Detail{}, err
	}
	if detail.Events, err = audit.About(ctx, s.pool, "moderation_case", c.ID, detailEvents); err != nil {
		return Detail{}, err
	}
	if c.File == nil {
		return detail, nil
	}
	detail.StorageKey = &c.File.storageKey
	uploads, err := audit.About(ctx, s.pool, "object", c.File.ID, detailEvents, "object.upload")
	if err != nil {
		return Detail{}, err
	}
	for _, upload := range uploads {
		if !upload.CreatedAt.After(c.OpenedAt) {
			detail.UploadedBy = &upload
			break
		}
	}
	return detail, nil
}

type Opening struct {
	BucketID string
	Key      string
	ObjectID string
	Category string
	Source   string
	Finding  *Finding
}

func Open(ctx context.Context, tx pgx.Tx, o Opening) (string, error) {
	findings, reports := []Finding{}, 1
	if o.Finding != nil {
		findings, reports = []Finding{*o.Finding}, 0
	}
	var id string
	var created bool
	err := tx.QueryRow(ctx, `
		INSERT INTO moderation_cases AS c (category, source, bucket_id, object_key, findings, report_count, organization_id, organization_name,
			project_id, bucket_name, object_id, size, content_type, checksum_sha256, checksum_type, storage_key)
		SELECT $1::text, $2::text, $3::uuid, $4::text, $5::jsonb, $6::integer, o.organization_id, org.name,
			b.project_id, b.name, o.id, o.size, o.content_type, o.checksum_sha256, o.checksum_type, o.storage_key
		FROM (SELECT 1) one
		LEFT JOIN objects o ON o.bucket_id = $3::uuid AND o.key = $4::text AND ($9::text = '' OR o.id::text = $9)
		LEFT JOIN buckets b ON b.id = o.bucket_id
		LEFT JOIN organizations org ON org.id = o.organization_id
		ON CONFLICT (bucket_id, object_key, coalesce(storage_key, '')) WHERE status IN ('open', 'quarantined') DO UPDATE SET
			category = CASE WHEN EXCLUDED.category = ANY ($7::text[]) OR (EXCLUDED.category = ANY ($8::text[]) AND NOT c.category = ANY ($7 || $8))
				THEN EXCLUDED.category ELSE c.category END,
			findings = c.findings || EXCLUDED.findings, report_count = c.report_count + EXCLUDED.report_count,
			content_changed = c.content_changed AND EXCLUDED.findings = '[]'
		RETURNING c.id::text, c.xmax = 0`, o.Category, o.Source, o.BucketID, o.Key, findings, reports, critical, high, o.ObjectID).Scan(&id, &created)
	if err != nil {
		return "", fmt.Errorf("open moderation case: %w", err)
	}
	if !created {
		return id, nil
	}
	return id, record(ctx, tx, "moderation.case_open", id, o.Key, map[string]any{"category": o.Category, "source": o.Source, "findings": findings})
}

func Detach(ctx context.Context, tx pgx.Tx, storageKey string) (kept bool, underReview int64, err error) {
	err = tx.QueryRow(ctx, `
		WITH kept AS (
			UPDATE moderation_cases SET detached_at = now(),
				retain_until = now() + CASE WHEN status = 'dismissed' THEN interval '0'
					ELSE make_interval(days => (SELECT retention_days FROM moderation_policy)) END
			WHERE storage_key = $1 AND detached_at IS NULL AND EXISTS (
				SELECT 1 FROM moderation_cases a
				WHERE a.storage_key = $1 AND a.detached_at IS NULL AND (a.status IN ('open', 'quarantined') OR a.legal_hold)
			)
			RETURNING status, size
		)
		SELECT count(*) > 0, coalesce(sum(size) FILTER (WHERE status = 'open'), 0)::bigint FROM kept`, storageKey).Scan(&kept, &underReview)
	if err != nil {
		return false, 0, fmt.Errorf("keep file for moderation: %w", err)
	}
	return kept, underReview, nil
}

func underReview(ctx context.Context, tx pgx.Tx, caseID string) (bytes int64, err error) {
	if err := tx.QueryRow(ctx, `
		SELECT coalesce(sum(size), 0)::bigint FROM moderation_cases
		WHERE id = $1 AND status = 'open' AND detached_at IS NOT NULL AND content_deleted_at IS NULL`, caseID).Scan(&bytes); err != nil {
		return 0, fmt.Errorf("read the size of a kept file: %w", err)
	}
	return bytes, nil
}

func Lose(ctx context.Context, tx pgx.Tx, storageKeys []string) error {
	if len(storageKeys) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `
		UPDATE moderation_cases SET detached_at = now(), content_deleted_at = now() WHERE storage_key = ANY ($1) AND detached_at IS NULL`, storageKeys); err != nil {
		return fmt.Errorf("mark files of cases as gone: %w", err)
	}
	return nil
}

type Replacement struct {
	Before string
	After  string
	Size   int64
}

func Follow(ctx context.Context, tx pgx.Tx, replaced []Replacement) error {
	before, after, sizes := make([]string, len(replaced)), make([]string, len(replaced)), make([]int64, len(replaced))
	for i, r := range replaced {
		before[i], after[i], sizes[i] = r.Before, r.After, r.Size
	}
	rows, err := tx.Query(ctx, `
		UPDATE moderation_cases c SET storage_key = r.after, size = r.size, content_changed = true
		FROM unnest($1::text[], $2::text[], $3::bigint[]) AS r (before, after, size)
		WHERE c.storage_key = r.before AND c.detached_at IS NULL AND c.status IN ('open', 'quarantined')
		RETURNING c.id::text, c.object_key, c.size`, before, after, sizes)
	if err != nil {
		return fmt.Errorf("move cases to the new version: %w", err)
	}
	moved, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct {
		ID, Key string
		Size    int64
	}])
	if err != nil {
		return fmt.Errorf("move cases to the new version: %w", err)
	}
	for _, c := range moved {
		if err := audit.Record(reqctx.With(ctx, reqctx.Info{}), tx, audit.Entry{
			Action: "moderation.file_changed", Actor: &audit.Actor{Type: "system", Name: "Parcel"},
			Resource: audit.Resource{Type: "moderation_case", ID: &c.ID, Name: c.Key}, Metadata: map[string]any{"size": c.Size},
		}); err != nil {
			return err
		}
	}
	return Lose(ctx, tx, before)
}

func ForgetReporters(ctx context.Context, db database.Querier) error {
	if _, err := db.Exec(ctx, `
		UPDATE abuse_reports r SET reporter_name = NULL, reporter_email = NULL, copyright_signature = NULL
		FROM moderation_cases c
		WHERE c.id = r.case_id AND NOT c.legal_hold AND (r.reporter_name IS NOT NULL OR r.reporter_email IS NOT NULL OR r.copyright_signature IS NOT NULL)
			AND c.resolved_at < now() - make_interval(days => (SELECT retention_days FROM moderation_policy))
			AND c.status IN ('dismissed', 'removed')`); err != nil {
		return fmt.Errorf("forget reporters: %w", err)
	}
	return nil
}

const expired = `c.detached_at IS NOT NULL AND c.content_deleted_at IS NULL AND NOT c.legal_hold AND c.retain_until <= now() AND NOT EXISTS (
	SELECT 1 FROM moderation_cases other
	WHERE other.storage_key = c.storage_key AND other.detached_at IS NOT NULL AND other.content_deleted_at IS NULL
		AND (other.legal_hold OR other.retain_until > now()))`

type Holder struct{ OrgID, ProjectID, BucketID string }

func HoldersOfExpired(ctx context.Context, db database.Querier) ([]Holder, error) {
	rows, err := db.Query(ctx, `SELECT DISTINCT c.organization_id::text, c.project_id::text, c.bucket_id::text FROM moderation_cases c WHERE `+expired)
	if err != nil {
		return nil, fmt.Errorf("find expired files: %w", err)
	}
	holders, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Holder])
	if err != nil {
		return nil, fmt.Errorf("find expired files: %w", err)
	}
	return holders, nil
}

type ExpiredFile struct {
	StorageKey  string
	Size        int64
	UnderReview int64
}

func Expire(ctx context.Context, tx pgx.Tx, bucketID string) ([]ExpiredFile, error) {
	rows, err := tx.Query(ctx, `
		WITH expired AS (UPDATE moderation_cases c SET content_deleted_at = now() WHERE c.bucket_id = $1 AND `+expired+` RETURNING c.storage_key, c.size, c.status)
		SELECT storage_key, max(size), coalesce(sum(size) FILTER (WHERE status = 'open'), 0)::bigint FROM expired GROUP BY storage_key`, bucketID)
	if err != nil {
		return nil, fmt.Errorf("expire kept files: %w", err)
	}
	files, err := pgx.CollectRows(rows, pgx.RowToStructByPos[ExpiredFile])
	if err != nil {
		return nil, fmt.Errorf("expire kept files: %w", err)
	}
	return files, nil
}

type Summary struct {
	OpenCases              int64 `json:"open_cases"`
	HeldCases              int64 `json:"held_cases"`
	QuarantinedObjects     int64 `json:"quarantined_objects"`
	WaitingForScan         int64 `json:"waiting_for_scan"`
	FailingScans           int64 `json:"failing_scans"`
	SuspendedOrganizations int64 `json:"suspended_organizations"`
	PublicBuckets          int64 `json:"public_buckets"`
	PublicBucketOwners     int64 `json:"public_bucket_organizations"`
}

func (s *Service) Summary(ctx context.Context) (Summary, error) {
	closed, err := buckets.ClosedAttachments(ctx, s.pool, s.links)
	if err != nil {
		return Summary{}, err
	}
	rows, err := s.pool.Query(ctx, `
		WITH shared AS (`+policy.SharedBuckets+`)
		SELECT (SELECT count(*) FROM moderation_cases WHERE status = 'open'),
			(SELECT count(*) FROM moderation_cases WHERE legal_hold),
			(SELECT count(*) FROM objects WHERE moderation_state = 'quarantined'),
			count(*) FILTER (WHERE moderation_state = 'pending'),
			count(*) FILTER (WHERE moderation_state = 'error'),
			(SELECT count(*) FROM organization_suspensions),
			(SELECT count(*) FROM shared),
			(SELECT count(DISTINCT organization_id) FROM shared)
		FROM objects WHERE moderation_state IN ('pending', 'error')`, closed)
	if err != nil {
		return Summary{}, fmt.Errorf("summarize moderation: %w", err)
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Summary])
}

func record(ctx context.Context, tx pgx.Tx, action, caseID, key string, metadata map[string]any) error {
	return audit.Record(ctx, tx, audit.Entry{
		Action: action, Resource: audit.Resource{Type: "moderation_case", ID: &caseID, Name: key}, Metadata: metadata,
	})
}
