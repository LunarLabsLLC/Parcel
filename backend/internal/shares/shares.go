package shares

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/password"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares/settings"
	"github.com/LunarLabsLLC/Parcel/backend/internal/signing"
)

const (
	PathPrefix = "/s/"

	minPassword    = 8
	maxTitle       = 200
	maxDescription = 500

	undoTime = 10 * time.Minute
)

type Status string

const (
	Active       Status = "active"
	Expired      Status = "expired"
	LimitReached Status = "limit_reached"
	Revoked      Status = "revoked"
	FileDeleted  Status = "file_deleted"
)

type Share struct {
	ID                string       `json:"id"`
	URL               string       `json:"url"`
	FileURL           string       `json:"file_url"`
	Status            Status       `json:"status"`
	Reach             Reach        `json:"reach"`
	BucketID          string       `json:"bucket_id"`
	BucketName        string       `json:"bucket_name"`
	Key               string       `json:"key"`
	File              *File        `json:"file"`
	PasswordProtected bool         `json:"password_protected"`
	ExpiresAt         *time.Time   `json:"expires_at"`
	MaxDownloads      *int64       `json:"max_downloads"`
	Downloads         int64        `json:"downloads"`
	LastDownloadedAt  *time.Time   `json:"last_downloaded_at"`
	ShowSender        bool         `json:"show_sender"`
	Embed             *Embed       `json:"embed"`
	Owner             *Person      `json:"owner"`
	CreatedBy         *audit.Actor `json:"created_by"`
	CreatedAt         time.Time    `json:"created_at"`
	RevokedAt         *time.Time   `json:"revoked_at"`
	RevokedBy         *Person      `json:"revoked_by"`

	Slug     string `json:"-"`
	ObjectID string `json:"-"`

	orgID        string
	projectID    string
	passwordHash *string
	trusted      *bool
	membersOnly  bool
	unlockKey    string
}

type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (p *Person) is(userID string) bool {
	return p != nil && p.ID == userID
}

func (l Share) Sender() string {
	if l.Owner == nil {
		return ""
	}
	return l.Owner.Name
}

type File struct {
	Size        int64        `json:"size"`
	ContentType string       `json:"content_type"`
	Moderation  policy.State `json:"moderation_state"`

	hashChecked bool
}

type Embed struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Color       *string `json:"color"`
}

type Settings struct {
	Password     *string
	ExpiresAt    *time.Time
	MaxDownloads *int64
	ShowSender   bool
	Embed        *Embed
}

type Change struct {
	SetPassword     bool
	SetExpiry       bool
	SetMaxDownloads bool
	SetEmbed        bool
	ShowSender      *bool
	Settings
}

type Service struct {
	pool          *pgxpool.Pool
	hasher        *password.Hasher
	signer        *signing.Signer
	policy        *policy.Store
	links         buckets.LinkPolicy
	contentURL    string
	secureContent bool
}

func New(pool *pgxpool.Pool, signer *signing.Signer, policyStore *policy.Store, links buckets.LinkPolicy, contentURL string, secureContent bool) *Service {
	return &Service{
		pool: pool, hasher: password.NewHasher(), signer: signer, policy: policyStore, links: links, contentURL: contentURL, secureContent: secureContent,
	}
}

func NeedsHTTPS() *problem.Error {
	return problem.Conflict("share_password_needs_https", "Links with a password need HTTPS on the content address of this server.")
}

var color = regexp.MustCompile(`^#[0-9a-f]{6}$`)

func (s *Service) Check(in *Settings) error {
	if in.Password != nil && !s.secureContent {
		return NeedsHTTPS()
	}
	return in.check()
}

func (s *Settings) check() error {
	var fields validate.Fields
	if s.Password != nil && (utf8.RuneCountInString(*s.Password) < minPassword || len(*s.Password) > password.MaxLength) {
		fields.Add("password", fmt.Sprintf("must have %d to %d characters", minPassword, password.MaxLength))
	}
	if s.ExpiresAt != nil && !s.ExpiresAt.After(time.Now()) {
		fields.Add("expires_at", "must be in the future")
	}
	if s.MaxDownloads != nil && *s.MaxDownloads < 1 {
		fields.Add("max_downloads", "must be at least 1")
	}
	if s.Embed != nil {
		s.Embed.Title = line(&fields, "embed.title", s.Embed.Title, maxTitle)
		s.Embed.Description = line(&fields, "embed.description", s.Embed.Description, maxDescription)
		if s.Embed.Color != nil && !color.MatchString(*s.Embed.Color) {
			fields.Add("embed.color", "must be a color such as #1a2b3c in lowercase")
		}
	}
	return fields.Err()
}

func line(fields *validate.Fields, field string, value *string, most int) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	if utf8.RuneCountInString(trimmed) > most || strings.ContainsFunc(trimmed, unicode.IsControl) {
		fields.Add(field, fmt.Sprintf("must have at most %d characters and no line breaks", most))
	}
	return &trimmed
}

const currentStatus = `CASE WHEN l.revoked_at IS NOT NULL THEN 'revoked' WHEN l.object_id IS NULL THEN 'file_deleted'
	WHEN l.expires_at <= now() THEN 'expired' WHEN l.downloads >= l.max_downloads THEN 'limit_reached' ELSE 'active' END`

const selectShares = `
	SELECT l.id::text, l.slug, l.organization_id::text, l.project_id::text, l.bucket_id::text, b.name, coalesce(l.object_id::text, ''), l.object_key,
		` + currentStatus + `, l.password_hash, l.expires_at, l.max_downloads, l.downloads, l.last_downloaded_at, l.show_sender, l.embed,
		l.created_at, l.revoked_at, l.unlock_key::text, coalesce(u.id, su.id)::text, coalesce(u.name, su.name), coalesce(r.id, sr.id)::text, coalesce(r.name, sr.name), CASE WHEN k.id IS NOT NULL THEN 'api_key' ELSE 'user' END,
		coalesce(k.id, u.id)::text, coalesce(k.name, u.name), o.size, o.content_type, o.moderation_state, coalesce(o.hash_checked, false),
		(SELECT a.trusted FROM bucket_attachments a WHERE a.bucket_id = l.bucket_id)
	FROM share_links l
	JOIN buckets b ON b.id = l.bucket_id
	LEFT JOIN objects o ON o.id = l.object_id
	LEFT JOIN users u ON u.id = l.created_by
	LEFT JOIN users r ON r.id = l.revoked_by
	LEFT JOIN service_accounts su ON su.id = l.service_account_id
	LEFT JOIN service_accounts sr ON sr.id = l.revoked_by_service_account_id
	LEFT JOIN api_keys k ON k.id = l.created_with `

func (s *Service) scan(row pgx.CollectableRow) (Share, error) {
	var l Share
	var creator audit.Actor
	var creatorName, contentType, ownerID, ownerName, revokerID, revokerName *string
	var size *int64
	var state *policy.State
	var hashChecked bool
	err := row.Scan(&l.ID, &l.Slug, &l.orgID, &l.projectID, &l.BucketID, &l.BucketName, &l.ObjectID, &l.Key, &l.Status,
		&l.passwordHash, &l.ExpiresAt, &l.MaxDownloads, &l.Downloads, &l.LastDownloadedAt, &l.ShowSender, &l.Embed,
		&l.CreatedAt, &l.RevokedAt, &l.unlockKey, &ownerID, &ownerName, &revokerID, &revokerName, &creator.Type, &creator.ID, &creatorName, &size, &contentType, &state, &hashChecked, &l.trusted)
	if err != nil {
		return Share{}, err
	}
	l.URL = s.contentURL + PathPrefix + l.Slug
	l.FileURL = l.URL + "/raw"
	l.PasswordProtected = l.passwordHash != nil
	if ownerID != nil {
		l.Owner = &Person{ID: *ownerID, Name: *ownerName}
	}
	if revokerID != nil {
		l.RevokedBy = &Person{ID: *revokerID, Name: *revokerName}
	}
	if creatorName != nil {
		creator.Name = *creatorName
		l.CreatedBy = &creator
	}
	if size != nil {
		l.File = &File{Size: *size, ContentType: *contentType, Moderation: *state, hashChecked: hashChecked}
	}
	return l, nil
}

func (s *Service) one(ctx context.Context, db database.Querier, where string, args ...any) (Share, error) {
	rows, err := db.Query(ctx, selectShares+where, args...)
	if err != nil {
		return Share{}, fmt.Errorf("query share link: %w", err)
	}
	share, err := pgx.CollectExactlyOneRow(rows, s.scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return Share{}, problem.NotFound("share link")
	}
	return share, err
}

func (s *Service) CheckUnprotected(ctx context.Context, bucketID, key string) error {
	var protected bool
	if err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM objects o JOIN share_links l ON l.object_id = o.id
			WHERE o.bucket_id = $1 AND o.key = $2 AND l.password_hash IS NOT NULL AND `+currentStatus+` = 'active')`,
		bucketID, key).Scan(&protected); err != nil {
		return fmt.Errorf("look for a protected share link: %w", err)
	}
	if protected {
		return problem.Forbidden("object_password_protected", "This file has a share link with a password. A signed URL would open the file without it. Use the share link instead.")
	}
	return nil
}

func (s *Service) hash(ctx context.Context, value *string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	encoded, err := s.hasher.Hash(ctx, *value)
	return &encoded, err
}

func (s *Service) Create(ctx context.Context, object objects.Object, loc objects.Location, grant authz.Grant, in Settings) (Share, error) {
	if err := s.Check(&in); err != nil {
		return Share{}, err
	}
	hash, err := s.hash(ctx, in.Password)
	if err != nil {
		return Share{}, err
	}
	current, err := s.policy.Current(ctx)
	if err != nil {
		return Share{}, err
	}
	var keyID *string
	if p, _ := authz.PrincipalFrom(ctx); p.APIKey != nil {
		keyID = &p.APIKey.ID
	}
	var share Share
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := grant.KeepServiceAccount(ctx, tx); err != nil {
			return err
		}
		if err := buckets.Lock(ctx, tx, loc.BucketID); err != nil {
			return err
		}
		rules, err := settings.For(ctx, tx, loc.OrgID, loc.ProjectID)
		if err != nil {
			return err
		}
		if err := rules.CheckNew(settings.Link{CreatedAt: time.Now(), ExpiresAt: in.ExpiresAt, Protected: hash != nil}); err != nil {
			return err
		}
		var id string
		err = tx.QueryRow(ctx, `
			INSERT INTO share_links (slug, organization_id, project_id, bucket_id, object_id, object_key, password_hash, expires_at, max_downloads, show_sender, embed, created_by, service_account_id, created_with)
			SELECT $1, b.organization_id, b.project_id, b.id, o.id, o.key, $2, $3, $4, $5, $6, nullif($7, '')::uuid, nullif($12, '')::uuid, $11
			FROM objects o JOIN buckets b ON b.id = o.bucket_id
			WHERE o.id = $8 AND o.organization_id = $9 AND o.bucket_id = $10
			FOR KEY SHARE OF o
			RETURNING id::text`,
			strings.ToLower(rand.Text()[:16]), hash, in.ExpiresAt, in.MaxDownloads, in.ShowSender, in.Embed, grant.UserID,
			object.ID, loc.OrgID, loc.BucketID, keyID, grant.ServiceAccountID).Scan(&id)
		if _, gone := database.ForeignKeyViolation(err); gone || errors.Is(err, pgx.ErrNoRows) {
			return problem.NotFound("object")
		}
		if err != nil {
			return fmt.Errorf("create share link: %w", err)
		}
		if share, err = s.one(ctx, tx, `WHERE l.id = $1`, id); err != nil {
			return err
		}
		return record(ctx, tx, "share.create", share, nil, map[string]any{"after": share.terms()})
	})
	if err != nil {
		return share, err
	}
	return s.reached(ctx, current, share)
}

func revoked() error {
	return problem.Conflict("share_revoked", "This link was revoked. Create a new one.")
}

func (s *Service) Update(ctx context.Context, grant authz.Grant, id string, c Change) (Share, error) {
	if !c.SetPassword && !c.SetExpiry && !c.SetMaxDownloads && !c.SetEmbed && c.ShowSender == nil {
		return Share{}, problem.InvalidField("body", "must change at least one field")
	}
	if err := s.Check(&c.Settings); err != nil {
		return Share{}, err
	}
	hash, err := s.hash(ctx, c.Password)
	if err != nil {
		return Share{}, err
	}
	return s.change(ctx, grant, id, "share.update", []right{reading, updating}, func(l *Share, rules settings.Effective) (bool, error) {
		if l.RevokedAt != nil {
			return false, revoked()
		}
		before := l.bounds()
		if c.SetPassword {
			l.passwordHash = hash
		}
		if c.SetExpiry {
			l.ExpiresAt = c.ExpiresAt
		}
		if c.SetMaxDownloads {
			l.MaxDownloads = c.MaxDownloads
		}
		if c.ShowSender != nil {
			l.ShowSender = *c.ShowSender
		}
		if c.SetEmbed {
			l.Embed = c.Embed
		}
		return c.SetPassword, rules.CheckChange(before, l.bounds())
	})
}

func (l Share) bounds() settings.Link {
	return settings.Link{CreatedAt: l.CreatedAt, ExpiresAt: l.ExpiresAt, Protected: l.passwordHash != nil}
}

var errUnchanged = errors.New("share link stays as it is")

func (s *Service) Revoke(ctx context.Context, grant authz.Grant, id string) error {
	_, err := s.change(ctx, grant, id, "share.revoke", []right{revoking}, func(l *Share, _ settings.Effective) (bool, error) {
		if l.RevokedAt != nil {
			return false, errUnchanged
		}
		now := time.Now()
		l.RevokedAt, l.RevokedBy = &now, &Person{ID: grant.ActorID()}
		return true, nil
	})
	return err
}

func (s *Service) Restore(ctx context.Context, grant authz.Grant, id string) (Share, error) {
	return s.change(ctx, grant, id, "share.restore", []right{reading, updating}, func(l *Share, _ settings.Effective) (bool, error) {
		if l.RevokedAt == nil {
			return false, errUnchanged
		}
		if !l.RevokedBy.is(grant.ActorID()) {
			if err := grant.Require(authz.SharesUpdateAll); err != nil {
				return false, err
			}
		}
		if time.Since(*l.RevokedAt) > undoTime {
			return false, revoked()
		}
		l.RevokedAt, l.RevokedBy = nil, nil
		return false, nil
	})
}

func (s *Service) change(ctx context.Context, grant authz.Grant, id, action string, needs []right, apply func(*Share, settings.Effective) (relock bool, err error)) (Share, error) {
	current, err := s.policy.Current(ctx)
	if err != nil {
		return Share{}, err
	}
	var share Share
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := grant.KeepServiceAccount(ctx, tx); err != nil {
			return err
		}
		var err error
		if share, err = s.find(ctx, tx, grant, id, needs, " FOR UPDATE OF l"); err != nil {
			return err
		}
		rules, err := settings.For(ctx, tx, grant.OrgID, grant.ProjectID)
		if err != nil {
			return err
		}
		before := share
		relock, err := apply(&share, rules)
		if err != nil {
			return err
		}
		var revokedBy *string
		if share.RevokedBy != nil {
			revokedBy = &share.RevokedBy.ID
		}
		if _, err := tx.Exec(ctx, `
			UPDATE share_links SET password_hash = $2, expires_at = $3, max_downloads = $4, show_sender = $5, embed = $6, revoked_at = $7,
				revoked_by = (SELECT id FROM users WHERE id = $8), revoked_by_service_account_id = (SELECT id FROM service_accounts WHERE id = $8),
				unlock_key = CASE WHEN $9 THEN gen_random_uuid() ELSE unlock_key END
			WHERE id = $1`,
			share.ID, share.passwordHash, share.ExpiresAt, share.MaxDownloads, share.ShowSender, share.Embed, share.RevokedAt, revokedBy, relock); err != nil {
			return fmt.Errorf("change share link: %w", err)
		}
		if share, err = s.one(ctx, tx, `WHERE l.id = $1`, share.ID); err != nil {
			return err
		}
		return record(ctx, tx, action, share, nil, map[string]any{
			"before": before.terms(), "after": share.terms(), "administrative": !share.Owner.is(grant.ActorID()),
			"password_changed": action == "share.update" && relock,
		})
	})
	if errors.Is(err, errUnchanged) {
		err = nil
	}
	if err != nil {
		return share, err
	}
	return s.reached(ctx, current, share)
}

func (l Share) terms() map[string]any {
	return map[string]any{
		"status": l.Status, "password_protected": l.PasswordProtected, "expires_at": l.ExpiresAt, "max_downloads": l.MaxDownloads,
		"show_sender": l.ShowSender, "embed": l.Embed,
	}
}

func record(ctx context.Context, tx pgx.Tx, action string, l Share, actor *audit.Actor, details map[string]any) error {
	metadata := map[string]any{"bucket": l.BucketName, "bucket_id": l.BucketID, "owner": l.Owner}
	maps.Copy(metadata, details)
	return audit.Record(ctx, tx, audit.Entry{
		Action: action, OrgID: l.orgID, ProjectID: l.projectID, Actor: actor,
		Resource: audit.Resource{Type: "share", ID: &l.ID, Name: l.Key}, Metadata: metadata,
	})
}

func (l Share) Closed() error {
	switch l.Status {
	case Active:
		return nil
	case Expired:
		return problem.New(http.StatusGone, "share_expired", "Ask whoever sent it for a new one.")
	case LimitReached:
		return problem.New(http.StatusGone, "share_limit_reached", "Every download it allowed was used. Ask whoever sent it for a new one.")
	case Revoked:
		return problem.New(http.StatusGone, "share_revoked", "Whoever shared this file turned the link off.")
	default:
		return problem.NotFound("object")
	}
}
