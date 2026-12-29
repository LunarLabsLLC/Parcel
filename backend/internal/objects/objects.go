package objects

import (
	"bufio"
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const (
	checksumFull      = "full"
	checksumComposite = "composite"

	uploadLease  = 24 * time.Hour
	replaceGrace = 5 * time.Minute

	shortestScanWait = 5 * time.Second
	longestScanWait  = 10 * time.Minute

	highestRune = "\U0010FFFF"
)

type Object struct {
	ID             string            `json:"id"`
	Key            string            `json:"key"`
	Size           int64             `json:"size"`
	ContentType    string            `json:"content_type"`
	ETag           string            `json:"etag"`
	ChecksumSHA256 *string           `json:"checksum_sha256"`
	ChecksumType   string            `json:"checksum_type"`
	CacheControl   *string           `json:"cache_control"`
	Metadata       map[string]string `json:"metadata"`
	PublicURL      *string           `json:"public_url"`
	Moderation     policy.State      `json:"moderation_state"`
	Notice         *string           `json:"moderation_notice"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`

	ClientChecksum *ClientChecksum `json:"-"`

	storageKey    string
	hashChecked   bool
	scanDue       time.Time
	completedFrom []byte
	attachment    `json:"-"`
}

type ClientChecksum struct {
	Algorithm string `json:"algorithm"`
	Type      string `json:"type"`
	Value     string `json:"value"`
}

type attachment struct {
	Attached bool
	private  error
}

func (a attachment) CheckShareable() error {
	return a.private
}

func (o Object) ScanWait() time.Duration {
	var wait time.Duration
	switch overdue := time.Since(o.scanDue); o.Moderation {
	case policy.Pending:
		wait = overdue
	case policy.Failed:
		wait = overdue.Abs()
	}
	wait = min(max(wait, shortestScanWait), longestScanWait)
	unit := time.Second
	if wait > time.Minute {
		unit = time.Minute
	}
	return (wait + unit - 1).Truncate(unit)
}

func (o Object) RawChecksum() []byte {
	if o.ChecksumType != checksumFull {
		return nil
	}
	raw, _ := hex.DecodeString(*o.ChecksumSHA256)
	return raw
}

type Location struct {
	OrgID      string
	ProjectID  string
	BucketID   string
	BucketName string
	Public     bool
	Linked     bool
	attachment
}

func (l Location) CheckWritable() error {
	if l.Attached {
		return buckets.ReadOnly()
	}
	return nil
}

type Service struct {
	pool       *pgxpool.Pool
	buckets    *buckets.Service
	policy     *policy.Store
	driver     storage.Driver
	contentURL string
	maxUpload  int64
	log        *slog.Logger

	Pace Pace
}

func New(pool *pgxpool.Pool, bucketService *buckets.Service, policyStore *policy.Store, driver storage.Driver, contentURL string, maxUpload int64, log *slog.Logger) *Service {
	return &Service{pool: pool, buckets: bucketService, policy: policyStore, driver: driver, contentURL: contentURL, maxUpload: maxUpload, log: log,
		Pace: Pace{Report: 5 * time.Second, Renewal: 5 * time.Minute, Lease: uploadLease, Progress: 1 << 20}}
}

const columns = `o.id::text, o.key, o.size, o.content_type, o.etag, encode(o.checksum_sha256, 'hex'), o.checksum_type,
	o.cache_control, o.metadata, o.moderation_state, o.moderation_notice, o.created_at, o.updated_at, o.storage_key, o.hash_checked, o.scan_not_before,
	o.client_checksum, o.completed_from`

func (o *Object) targets() []any {
	return []any{&o.ID, &o.Key, &o.Size, &o.ContentType, &o.ETag, &o.ChecksumSHA256, &o.ChecksumType,
		&o.CacheControl, &o.Metadata, &o.Moderation, &o.Notice, &o.CreatedAt, &o.UpdatedAt, &o.storageKey, &o.hashChecked, &o.scanDue,
		&o.ClientChecksum, &o.completedFrom}
}

func (s *Service) scanner(loc Location) pgx.RowToFunc[Object] {
	return func(row pgx.CollectableRow) (Object, error) {
		o := Object{attachment: loc.attachment}
		err := row.Scan(o.targets()...)
		if loc.Linked && o.Moderation.Linkable() {
			public := buckets.PublicBaseURL(s.contentURL, loc.BucketID) + EscapeKey(o.Key)
			o.PublicURL = &public
		}
		return o, err
	}
}

func (s *Service) one(loc Location, rows pgx.Rows, err error) (Object, error) {
	if err != nil {
		return Object{}, fmt.Errorf("query object: %w", err)
	}
	o, err := pgx.CollectExactlyOneRow(rows, s.scanner(loc))
	if errors.Is(err, pgx.ErrNoRows) {
		return Object{}, problem.NotFound("object")
	}
	return o, err
}

func EscapeKey(key string) string {
	segments := strings.Split(key, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}

func (s *Service) Locate(ctx context.Context, bucketID string) (Location, error) {
	if !validate.UUID(bucketID) {
		return Location{}, problem.NotFound("bucket")
	}
	loc, trusted := Location{BucketID: bucketID}, false
	err := s.pool.QueryRow(ctx, `
		SELECT b.organization_id::text, project_id::text, name, visibility = 'public', a.bucket_id IS NOT NULL, coalesce(a.trusted, false)
		FROM buckets b LEFT JOIN bucket_attachments a ON a.bucket_id = b.id
		WHERE b.id = $1 AND NOT EXISTS (SELECT 1 FROM organization_suspensions s WHERE s.organization_id = b.organization_id)`, bucketID).
		Scan(&loc.OrgID, &loc.ProjectID, &loc.BucketName, &loc.Public, &loc.Attached, &trusted)
	if errors.Is(err, pgx.ErrNoRows) {
		return Location{}, problem.NotFound("bucket")
	}
	if err != nil {
		return Location{}, fmt.Errorf("locate bucket: %w", err)
	}
	p, err := s.policy.Current(ctx)
	if err != nil {
		return Location{}, err
	}
	if loc.Attached {
		rules, err := s.buckets.LinkRules(ctx, loc.OrgID, loc.ProjectID, loc.BucketID)
		if err != nil {
			return Location{}, err
		}
		loc.private = rules.CheckAttached(trusted)
		loc.Public = loc.Public && loc.private == nil
	}
	loc.Linked = loc.Public && p.Exposure.PublicLinks
	return loc, nil
}

func CheckKey(key string) string {
	if reason := CheckStoredKey(key); reason != "" {
		return reason
	}
	if strings.ContainsFunc(key, func(r rune) bool { return unicode.Is(unicode.Cf, r) }) {
		return "must not contain invisible formatting characters"
	}
	return ""
}

func CheckStoredKey(key string) string {
	switch {
	case key == "" || len(key) > 1024:
		return "must have 1 to 1024 bytes"
	case !utf8.ValidString(key):
		return "must be valid UTF-8"
	case strings.HasPrefix(key, "/"):
		return "must not start with a slash"
	case strings.ContainsFunc(key, unicode.IsControl) || strings.Contains(key, highestRune):
		return "must not contain control characters"
	}
	for segment := range strings.SplitSeq(key, "/") {
		if segment == "." || segment == ".." {
			return "must not have . or .. as a path segment"
		}
	}
	return ""
}

func refuseKey(reason string) error {
	if reason != "" {
		return problem.InvalidField("key", reason)
	}
	return nil
}

func (s *Service) Get(ctx context.Context, loc Location, key string) (Object, error) {
	if err := refuseKey(CheckStoredKey(key)); err != nil {
		return Object{}, err
	}
	return s.find(ctx, s.pool, loc, key, "")
}

func (s *Service) ByID(ctx context.Context, loc Location, id string) (Object, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+columns+` FROM objects o WHERE o.organization_id = $1 AND o.bucket_id = $2 AND o.id = $3`,
		loc.OrgID, loc.BucketID, id)
	return s.one(loc, rows, err)
}

func (s *Service) PreviewTypes(ctx context.Context, loc Location, keys []string) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT key, content_type, moderation_state FROM objects
		WHERE organization_id = $1 AND bucket_id = $2 AND key = ANY($3)`, loc.OrgID, loc.BucketID, keys)
	if err != nil {
		return nil, fmt.Errorf("read content types: %w", err)
	}
	types := make(map[string]string, len(keys))
	var key, contentType string
	var state policy.State
	if _, err = pgx.ForEachRow(rows, []any{&key, &contentType, &state}, func() error {
		if state.Linkable() {
			types[key] = contentType
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("read content types: %w", err)
	}
	return types, nil
}

func (s *Service) find(ctx context.Context, db database.Querier, loc Location, key, suffix string) (Object, error) {
	rows, err := db.Query(ctx, `SELECT `+columns+` FROM objects o WHERE o.organization_id = $1 AND o.bucket_id = $2 AND o.key = $3 `+suffix,
		loc.OrgID, loc.BucketID, key)
	return s.one(loc, rows, err)
}

func (s *Service) Content(ctx context.Context, o Object, audience policy.Audience, readEnd int64) (*storage.SeekableObject, error) {
	if err := s.Permit(ctx, o, audience); err != nil {
		return nil, err
	}
	if o.Attached {
		if _, err := s.driver.Size(ctx, o.storageKey); err != nil {
			return nil, err
		}
	}
	return storage.NewSeekableObject(ctx, s.driver, o.storageKey, o.Size, readEnd), nil
}

func (s *Service) Permit(ctx context.Context, o Object, audience policy.Audience) error {
	var p policy.Policy
	if audience == policy.PublicLink || audience == policy.SignedLink {
		if o.private != nil {
			return o.private
		}
		var err error
		if p, err = s.policy.Current(ctx); err != nil {
			return err
		}
		if !p.Exposure.Serves(audience) {
			return policy.ExposureBlocked()
		}
		if err := s.queueScan(ctx, p, o); err != nil {
			return err
		}
	}
	switch p.Access(o.Moderation, o.hashChecked, audience) {
	case policy.AwaitsScan:
		return policy.AwaitingScan()
	case policy.Closed:
		if o.Moderation == policy.Quarantined && (audience == policy.Members || audience == policy.Preview) {
			return policy.Blocked()
		}
		return problem.NotFound("object")
	}
	return nil
}

func (s *Service) queueScan(ctx context.Context, p policy.Policy, o Object) error {
	if !p.NeedsScan(o.Moderation, o.hashChecked) {
		return nil
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE objects SET moderation_state = 'pending', scan_attempts = 0, scan_not_before = now()
		WHERE id = $1 AND storage_key = $2 AND moderation_state = $3 AND hash_checked = $4`,
		o.ID, o.storageKey, string(o.Moderation), o.hashChecked); err != nil {
		return fmt.Errorf("queue scan before sharing: %w", err)
	}
	s.policy.Wake()
	return nil
}

func (s *Service) PrepareLink(ctx context.Context, loc Location, key string) error {
	p, err := s.policy.Current(ctx)
	if err != nil {
		return err
	}
	if !p.Exposure.Serves(policy.SignedLink) {
		return policy.ExposureBlocked()
	}
	if loc.private != nil {
		return loc.private
	}
	object, err := s.Get(ctx, loc, key)
	switch {
	case errors.Is(err, problem.NotFound("object")):
		return nil
	case err != nil:
		return err
	case object.Moderation == policy.Quarantined:
		return policy.Blocked()
	case object.Moderation == policy.Flagged:
		return policy.UnderReview()
	}
	return s.queueScan(ctx, p, object)
}

type Condition struct {
	CreateOnly bool
	Match      string
}

func (c Condition) check(current Object, exists bool) error {
	switch {
	case c.CreateOnly && exists:
		return problem.New(http.StatusPreconditionFailed, "object_exists", "An object with this key already exists.")
	case c.Match != "" && !exists:
		return problem.NotFound("object")
	case c.Match != "" && c.Match != current.ETag:
		return problem.New(http.StatusPreconditionFailed, "etag_mismatch", "The object changed; its ETag is not the one you sent.")
	}
	return nil
}

type Upload struct {
	Key          string
	Body         io.Reader
	Length       int64
	ContentType  string
	CacheControl *string
	Metadata     map[string]string
	SHA256       []byte
	MaxSize      int64
	Condition
	Sender
	ClientChecksum func() *ClientChecksum
}

func (s *Service) Put(ctx context.Context, loc Location, u Upload) (object Object, created bool, err error) {
	if err := loc.CheckWritable(); err != nil {
		return Object{}, false, err
	}
	if err := refuseKey(CheckKey(u.Key)); err != nil {
		return Object{}, false, err
	}
	contentType, err := resolveContentType(u.ContentType, u.Key)
	if err != nil {
		return Object{}, false, err
	}
	var fields validate.Fields
	checkHeaders(&fields, u.CacheControl, u.Metadata)
	if err := fields.Err(); err != nil {
		return Object{}, false, err
	}
	existing, err := s.find(ctx, s.pool, loc, u.Key, "")
	exists := err == nil
	if err != nil && !errors.Is(err, problem.NotFound("object")) {
		return Object{}, false, err
	}
	if err := u.check(existing, exists); err != nil {
		return Object{}, false, err
	}
	if existing.Moderation == policy.Quarantined {
		return Object{}, false, policy.Blocked()
	}
	p, err := s.policy.Current(ctx)
	if err != nil {
		return Object{}, false, err
	}
	if err := p.CheckDeclaredType(contentType); err != nil {
		return Object{}, false, err
	}
	limit, err := s.limitFor(ctx, loc, p, u.MaxSize)
	if err != nil {
		return Object{}, false, err
	}
	if u.Length > limit.bytes {
		return Object{}, false, limit.exceeded
	}
	limited := &limitedReader{source: u.Body, limit: limit}
	source := bufio.NewReaderSize(limited, 32<<10)
	head, err := source.Peek(policy.SniffBytes)
	if errors.Is(err, io.EOF) {
		u.Length = limited.read
	} else if err != nil {
		return Object{}, false, uploadFailure(err)
	}
	if err := p.CheckContent(head); err != nil {
		return Object{}, false, err
	}
	most := limit.bytes
	if u.Length >= 0 {
		most = u.Length
	}
	room := s.reserve(loc, u.Key, nil, most, u.Sender)
	if limit.reserved {
		if u.Length >= 0 {
			err = room.cover(ctx, u.Length)
		} else {
			err = room.follow(ctx, limited.read)
		}
		if err != nil {
			return Object{}, false, err
		}
		limited.follow = func(read int64) error { return room.follow(ctx, read) }
	}
	storageKey := newStorageKey(loc)
	var written storage.Written
	defer func() {
		if err != nil {
			room.release(ctx, leftover{storageKey: storageKey, bytes: written.Size, notBefore: time.Now()})
		}
	}()
	if err := enqueueCleanup(ctx, s.pool, loc, leftover{storageKey: storageKey, reservation: room.id, notBefore: time.Now().Add(uploadLease)}); err != nil {
		return Object{}, false, err
	}
	digest := md5.New()
	defer room.keep(ctx)()
	written, err = s.driver.Put(ctx, storageKey, storage.VerifySHA256(io.TeeReader(source, digest), u.SHA256))
	if err != nil {
		written = storage.Written{}
		return Object{}, false, uploadFailure(err)
	}
	if err := s.countUnpublished(ctx, storageKey, written.Size); err != nil {
		return Object{}, false, err
	}
	var clientChecksum *ClientChecksum
	if u.ClientChecksum != nil {
		clientChecksum = u.ClientChecksum()
	}
	return s.commit(ctx, loc, commit{
		key: u.Key, contentType: contentType, cacheControl: u.CacheControl, metadata: u.Metadata, condition: u.Condition, storageKey: storageKey,
		size: written.Size, checksum: written.SHA256[:], checksumType: checksumFull, etag: `"` + hex.EncodeToString(digest.Sum(nil)) + `"`,
		clientChecksum: clientChecksum,
		settle: func(ctx context.Context, tx pgx.Tx) (buckets.Usage, error) {
			if err := releaseLease(ctx, tx, storageKey); err != nil {
				return buckets.Usage{}, err
			}
			return room.take(ctx, tx)
		},
	})
}

type commit struct {
	key, contentType, storageKey, checksumType, etag string
	cacheControl                                     *string
	metadata                                         map[string]string
	size                                             int64
	checksum, completedFrom                          []byte
	clientChecksum                                   *ClientChecksum
	condition                                        Condition
	settle                                           func(context.Context, pgx.Tx) (freed buckets.Usage, err error)
}

func (s *Service) commit(ctx context.Context, loc Location, c commit) (object Object, created bool, err error) {
	if c.metadata == nil {
		c.metadata = map[string]string{}
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, loc.BucketID); err != nil {
			return err
		}
		p, err := s.policy.Lock(ctx, tx)
		if err != nil {
			return err
		}
		if err := errors.Join(p.CheckDeclaredType(c.contentType), p.CheckSize(c.size)); err != nil {
			return err
		}
		usage, err := c.settle(ctx, tx)
		if err != nil {
			return err
		}
		previous, err := s.find(ctx, tx, loc, c.key, "FOR UPDATE")
		created = errors.Is(err, problem.NotFound("object"))
		if err != nil && !created {
			return err
		}
		if err := c.condition.check(previous, !created); err != nil {
			return err
		}
		usage.Used, usage.Deleting = c.size-previous.Size, previous.Size
		if created {
			usage.Objects = 1
		} else {
			if previous.Moderation == policy.Quarantined {
				return policy.Blocked()
			}
			if err := retire(ctx, tx, loc, previous); err != nil {
				return err
			}
		}
		if err := buckets.AdjustUsage(ctx, tx, loc.BucketID, usage); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			INSERT INTO objects AS o (organization_id, bucket_id, key, size, content_type, checksum_sha256, checksum_type, etag, cache_control, metadata, storage_key,
				client_checksum, completed_from, moderation_state)
			SELECT $1, id, $3, $4, $5, $6, $7, $8, $9, $10, $11, $14, $15, CASE WHEN $12 OR ($13 AND visibility = 'public') THEN 'pending' ELSE 'unscanned' END
			FROM buckets WHERE id = $2
			ON CONFLICT (bucket_id, key) DO UPDATE SET
				size = EXCLUDED.size, content_type = EXCLUDED.content_type, checksum_sha256 = EXCLUDED.checksum_sha256,
				checksum_type = EXCLUDED.checksum_type, etag = EXCLUDED.etag, cache_control = EXCLUDED.cache_control,
				metadata = EXCLUDED.metadata, storage_key = EXCLUDED.storage_key, updated_at = now(),
				client_checksum = EXCLUDED.client_checksum, completed_from = EXCLUDED.completed_from,
				moderation_state = EXCLUDED.moderation_state, hash_checked = false, moderation_notice = NULL, scan_attempts = 0, scan_not_before = now()
			RETURNING `+columns,
			loc.OrgID, loc.BucketID, c.key, c.size, c.contentType, c.checksum, c.checksumType, c.etag, c.cacheControl, c.metadata, c.storageKey,
			p.ScanPrivate, p.ScanPublic, c.clientChecksum, c.completedFrom)
		if object, err = s.one(loc, rows, err); err != nil {
			return err
		}
		return record(ctx, tx, "object.upload", loc, object, map[string]any{"size": object.Size, "replaced": !created})
	})
	if err == nil && object.Moderation == policy.Pending {
		s.policy.Wake()
	}
	return object, created, err
}

type Change struct {
	ContentType     *string
	SetCacheControl bool
	CacheControl    *string
	Metadata        map[string]string
}

func (s *Service) Update(ctx context.Context, loc Location, key string, c Change) (Object, error) {
	if err := loc.CheckWritable(); err != nil {
		return Object{}, err
	}
	if err := refuseKey(CheckStoredKey(key)); err != nil {
		return Object{}, err
	}
	var fields validate.Fields
	if c.ContentType == nil && !c.SetCacheControl && c.Metadata == nil {
		fields.Add("body", "must change at least one field")
	}
	if c.ContentType != nil && !validContentType(*c.ContentType) {
		fields.Add("content_type", "must be a media type such as image/png")
	}
	checkHeaders(&fields, c.CacheControl, c.Metadata)
	if err := fields.Err(); err != nil {
		return Object{}, err
	}
	if c.ContentType != nil {
		p, err := s.policy.Current(ctx)
		if err != nil {
			return Object{}, err
		}
		if err := p.CheckDeclaredType(*c.ContentType); err != nil {
			return Object{}, err
		}
	}
	var object Object
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			UPDATE objects o SET content_type = coalesce($4, content_type),
				cache_control = CASE WHEN $5 THEN $6 ELSE cache_control END,
				metadata = coalesce($7, metadata), updated_at = now()
			WHERE organization_id = $1 AND bucket_id = $2 AND key = $3 RETURNING `+columns,
			loc.OrgID, loc.BucketID, key, c.ContentType, c.SetCacheControl, c.CacheControl, c.Metadata)
		if object, err = s.one(loc, rows, err); err != nil {
			return err
		}
		if object.Moderation == policy.Quarantined {
			return policy.Blocked()
		}
		return record(ctx, tx, "object.update", loc, object, nil)
	})
	return object, err
}

func (s *Service) Delete(ctx context.Context, loc Location, key string) error {
	if err := loc.CheckWritable(); err != nil {
		return err
	}
	if err := refuseKey(CheckStoredKey(key)); err != nil {
		return err
	}
	return s.remove(ctx, loc, key, nil)
}

func (s *Service) Withdraw(ctx context.Context, loc Location, o Object) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	if err := s.remove(ctx, loc, o.Key, &o.storageKey); err != nil {
		s.log.WarnContext(ctx, "upload stays stored without its link", "object_id", o.ID, "error", err)
	}
}

func (s *Service) remove(ctx context.Context, loc Location, key string, storageKey *string) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, loc.BucketID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			DELETE FROM objects o
			WHERE organization_id = $1 AND bucket_id = $2 AND key = $3 AND ($4::text IS NULL OR storage_key = $4) RETURNING `+columns,
			loc.OrgID, loc.BucketID, key, storageKey)
		object, err := s.one(loc, rows, err)
		if err != nil {
			return err
		}
		if object.Moderation == policy.Quarantined {
			return policy.Blocked()
		}
		if err := buckets.RemoveFile(ctx, tx, loc.BucketID, object.ID, object.Size); err != nil {
			return err
		}
		if err := retire(ctx, tx, loc, object); err != nil {
			return err
		}
		return record(ctx, tx, "object.delete", loc, object, map[string]any{"size": object.Size})
	})
}

func (s *Service) RecordPresign(ctx context.Context, loc Location, method, key string, expires time.Time) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		return record(ctx, tx, "object.presign", loc, Object{Key: key}, map[string]any{"method": method, "expires_at": expires})
	})
}

func record(ctx context.Context, tx pgx.Tx, action string, loc Location, o Object, metadata map[string]any) error {
	if metadata == nil {
		metadata = map[string]any{}
	}
	metadata["bucket"] = loc.BucketName
	metadata["bucket_id"] = loc.BucketID
	resource := audit.Resource{Type: "object", Name: o.Key}
	if o.ID != "" {
		resource.ID = &o.ID
	}
	return audit.Record(ctx, tx, audit.Entry{Action: action, OrgID: loc.OrgID, ProjectID: loc.ProjectID, Resource: resource, Metadata: metadata})
}

func newStorageKey(loc Location) string {
	id := strings.ToLower(rand.Text())
	return path.Join("v1", loc.OrgID, loc.BucketID, id[:2], id)
}

type byteLimit struct {
	bytes    int64
	exceeded error
	reserved bool
}

func (s *Service) limitFor(ctx context.Context, loc Location, p policy.Policy, requested int64) (byteLimit, error) {
	limit := byteLimit{bytes: s.maxUpload, exceeded: problem.New(http.StatusRequestEntityTooLarge, "upload_too_large",
		fmt.Sprintf("One request can carry at most %d bytes. Use a multipart upload for larger files.", s.maxUpload))}
	if requested > 0 && requested < limit.bytes {
		limit = byteLimit{bytes: requested, exceeded: problem.New(http.StatusRequestEntityTooLarge, "upload_too_large",
			fmt.Sprintf("This URL accepts at most %d bytes.", requested))}
	}
	if p.MaxObjectBytes != nil && *p.MaxObjectBytes < limit.bytes {
		limit = byteLimit{bytes: *p.MaxObjectBytes, exceeded: p.CheckSize(*p.MaxObjectBytes + 1)}
	}
	room, limited, err := quotas.Storage(ctx, s.pool, loc.BucketID)
	if err != nil {
		return byteLimit{}, err
	}
	if room != nil && max(0, room.Left) < limit.bytes {
		limit = byteLimit{bytes: max(0, room.Left), exceeded: room.Exceeded}
	}
	limit.reserved = limited
	return limit, nil
}

type limitedReader struct {
	source io.Reader
	limit  byteLimit
	read   int64
	follow func(read int64) error
}

func (l *limitedReader) Read(p []byte) (int, error) {
	n, err := l.source.Read(p)
	l.read += int64(n)
	if l.read > l.limit.bytes {
		return 0, l.limit.exceeded
	}
	if l.follow != nil && (err == nil || errors.Is(err, io.EOF)) {
		if err := l.follow(l.read); err != nil {
			return 0, err
		}
	}
	return n, err
}

func uploadFailure(err error) error {
	switch {
	case errors.Is(err, storage.ErrChecksumMismatch):
		return problem.New(http.StatusUnprocessableEntity, "checksum_mismatch", "The uploaded bytes do not match X-Checksum-Sha256.")
	case errors.Is(err, storage.ErrNoSpace):
		return problem.New(http.StatusInsufficientStorage, "storage_full", "The storage backend is full.")
	case errors.Is(err, io.ErrUnexpectedEOF):
		return problem.New(http.StatusBadRequest, "upload_interrupted", "The upload ended before all bytes arrived.")
	default:
		return err
	}
}

func ContentTypeOf(key string) string {
	if guessed := mime.TypeByExtension(strings.ToLower(path.Ext(key))); guessed != "" {
		return guessed
	}
	return "application/octet-stream"
}

func resolveContentType(given, key string) (string, error) {
	base, _, _ := strings.Cut(given, ";")
	switch strings.ToLower(strings.TrimSpace(base)) {
	case "", "application/octet-stream", "application/x-www-form-urlencoded":
		return ContentTypeOf(key), nil
	}
	if !validContentType(given) {
		return "", problem.InvalidField("content_type", "must be a media type such as image/png")
	}
	return given, nil
}

func validContentType(value string) bool {
	mediaType, _, err := mime.ParseMediaType(value)
	return err == nil && len(value) <= 255 && strings.Contains(mediaType, "/") && printable(value)
}

func printable(value string) bool {
	return !strings.ContainsFunc(value, func(r rune) bool { return r < 0x20 || r > 0x7e })
}

var metadataKeyPattern = regexp.MustCompile(`^[a-z0-9_-]{1,64}$`)

func checkHeaders(fields *validate.Fields, cacheControl *string, metadata map[string]string) {
	if cacheControl != nil && (len(*cacheControl) > 255 || !printable(*cacheControl)) {
		fields.Add("cache_control", "must be a Cache-Control header value of at most 255 characters")
	}
	if len(metadata) > 32 {
		fields.Add("metadata", "must have at most 32 entries")
	}
	for name, value := range metadata {
		if !metadataKeyPattern.MatchString(name) {
			fields.Add("metadata", fmt.Sprintf("has key %q; keys use 1 to 64 characters of a-z, 0-9, - and _", name))
		}
		if len(value) > 1024 || strings.ContainsFunc(value, unicode.IsControl) {
			fields.Add("metadata", fmt.Sprintf("has a value for %q that is too long or contains control characters", name))
		}
	}
}
