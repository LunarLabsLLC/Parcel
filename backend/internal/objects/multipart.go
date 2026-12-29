package objects

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const (
	MaxParts          = 10_000
	minPartBytes      = 5 << 20
	multipartLifetime = 7 * 24 * time.Hour
	settleTimeout     = 5 * time.Second
)

type MultipartUpload struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	ContentType string    `json:"content_type"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`

	ChecksumAlgorithm string `json:"-"`
	ChecksumType      string `json:"-"`

	cacheControl    *string
	metadata        map[string]string
	storageKey      string
	storageUploadID string
}

type UploadedPart struct {
	Number         int       `json:"number"`
	Size           int64     `json:"size"`
	ChecksumSHA256 string    `json:"checksum_sha256"`
	UploadedAt     time.Time `json:"uploaded_at"`

	MD5            []byte `json:"-"`
	ClientChecksum []byte `json:"-"`

	storageETag string
}

type MultipartDetail struct {
	Upload MultipartUpload `json:"upload"`
	Parts  []UploadedPart  `json:"parts"`
}

type NewMultipart struct {
	Key               string
	ContentType       string
	CacheControl      *string
	Metadata          map[string]string
	ChecksumAlgorithm string
	ChecksumType      string
}

const uploadColumns = `m.id::text, m.key, m.content_type, m.created_at, m.expires_at, m.cache_control, m.metadata, m.storage_key, m.storage_upload_id,
	coalesce(m.checksum_algorithm, ''), coalesce(m.checksum_type, '')`

func scanUpload(row pgx.CollectableRow) (MultipartUpload, error) {
	var m MultipartUpload
	return m, row.Scan(&m.ID, &m.Key, &m.ContentType, &m.CreatedAt, &m.ExpiresAt, &m.cacheControl, &m.metadata, &m.storageKey, &m.storageUploadID,
		&m.ChecksumAlgorithm, &m.ChecksumType)
}

func oneUpload(rows pgx.Rows, err error) (MultipartUpload, error) {
	if err != nil {
		return MultipartUpload{}, fmt.Errorf("query upload: %w", err)
	}
	m, err := pgx.CollectExactlyOneRow(rows, scanUpload)
	if errors.Is(err, pgx.ErrNoRows) {
		return MultipartUpload{}, problem.NotFound("upload")
	}
	return m, err
}

func findUpload(ctx context.Context, db database.Querier, loc Location, uploadID, suffix string) (MultipartUpload, error) {
	if !validate.UUID(uploadID) {
		return MultipartUpload{}, problem.NotFound("upload")
	}
	return oneUpload(db.Query(ctx, `
		SELECT `+uploadColumns+` FROM multipart_uploads m
		WHERE m.organization_id = $1 AND m.bucket_id = $2 AND m.id = $3 AND m.expires_at > now() `+suffix, loc.OrgID, loc.BucketID, uploadID))
}

func (s *Service) CreateMultipart(ctx context.Context, loc Location, in NewMultipart) (MultipartUpload, error) {
	if err := loc.CheckWritable(); err != nil {
		return MultipartUpload{}, err
	}
	if err := refuseKey(CheckKey(in.Key)); err != nil {
		return MultipartUpload{}, err
	}
	contentType, err := resolveContentType(in.ContentType, in.Key)
	if err != nil {
		return MultipartUpload{}, err
	}
	var fields validate.Fields
	checkHeaders(&fields, in.CacheControl, in.Metadata)
	if err := fields.Err(); err != nil {
		return MultipartUpload{}, err
	}
	p, err := s.policy.Current(ctx)
	if err != nil {
		return MultipartUpload{}, err
	}
	if err := p.CheckDeclaredType(contentType); err != nil {
		return MultipartUpload{}, err
	}
	if in.Metadata == nil {
		in.Metadata = map[string]string{}
	}
	storageKey := newStorageKey(loc)
	storageUploadID, err := s.driver.CreateMultipart(ctx, storageKey)
	if err != nil {
		return MultipartUpload{}, uploadFailure(err)
	}
	var upload MultipartUpload
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, loc.BucketID); err != nil {
			return err
		}
		if upload, err = oneUpload(tx.Query(ctx, `
			INSERT INTO multipart_uploads AS m (organization_id, bucket_id, key, content_type, cache_control, metadata, storage_key, storage_upload_id, expires_at, checksum_algorithm, checksum_type)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, nullif($10, ''), nullif($11, '')) RETURNING `+uploadColumns,
			loc.OrgID, loc.BucketID, in.Key, contentType, in.CacheControl, in.Metadata, storageKey, storageUploadID, time.Now().Add(multipartLifetime),
			in.ChecksumAlgorithm, in.ChecksumType)); err != nil {
			return err
		}
		return buckets.AdjustUsage(ctx, tx, loc.BucketID, buckets.Usage{ReservedObjects: 1})
	})
	if err != nil {
		return MultipartUpload{}, errors.Join(err, s.driver.AbortMultipart(context.WithoutCancel(ctx), storageKey, storageUploadID))
	}
	return upload, nil
}

func (s *Service) ListMultipart(ctx context.Context, loc Location, page paging.Page) (paging.List[MultipartUpload], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[MultipartUpload]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+uploadColumns+` FROM multipart_uploads m
		WHERE m.organization_id = $1 AND m.bucket_id = $2 AND m.expires_at > now()
			AND ($3::timestamptz IS NULL OR (m.created_at, m.id) < ($3, $4::uuid))
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT $5`, loc.OrgID, loc.BucketID, at, id, page.Limit+1)
	if err != nil {
		return paging.List[MultipartUpload]{}, fmt.Errorf("list uploads: %w", err)
	}
	uploads, err := pgx.CollectRows(rows, scanUpload)
	if err != nil {
		return paging.List[MultipartUpload]{}, fmt.Errorf("read uploads: %w", err)
	}
	return paging.Cut(uploads, page.Limit, func(m MultipartUpload) paging.TimeCursor {
		return paging.TimeCursor{At: m.CreatedAt, ID: m.ID}
	}), nil
}

func (s *Service) ListMultipartByKey(ctx context.Context, loc Location, prefix, afterKey, afterID string, limit int) ([]MultipartUpload, error) {
	if afterID != "" && !validate.UUID(afterID) {
		return nil, problem.InvalidField("upload-id-marker", "must be an upload ID")
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+uploadColumns+` FROM multipart_uploads m
		WHERE m.organization_id = $1 AND m.bucket_id = $2 AND m.expires_at > now() AND m.key >= $3 AND m.key < $4
			AND ($5 = '' OR m.key > $5 OR (m.key = $5 AND m.id > nullif($6, '')::uuid))
		ORDER BY m.key, m.id
		LIMIT $7`, loc.OrgID, loc.BucketID, prefix, prefix+highestRune, afterKey, afterID, limit)
	if err != nil {
		return nil, fmt.Errorf("list uploads by key: %w", err)
	}
	uploads, err := pgx.CollectRows(rows, scanUpload)
	if err != nil {
		return nil, fmt.Errorf("read uploads by key: %w", err)
	}
	return uploads, nil
}

func (s *Service) GetMultipart(ctx context.Context, loc Location, uploadID string) (MultipartDetail, error) {
	var detail MultipartDetail
	snapshot := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, s.pool, snapshot, func(tx pgx.Tx) error {
		upload, err := findUpload(ctx, tx, loc, uploadID, "")
		if err != nil {
			return err
		}
		parts, err := partsOf(ctx, tx, uploadID)
		detail = MultipartDetail{Upload: upload, Parts: parts}
		return err
	})
	return detail, err
}

func partsOf(ctx context.Context, db database.Querier, uploadID string) ([]UploadedPart, error) {
	rows, err := db.Query(ctx, `
		SELECT number, size, encode(checksum_sha256, 'hex'), uploaded_at, storage_etag, checksum_md5, client_checksum
		FROM multipart_parts WHERE upload_id = $1 ORDER BY number`, uploadID)
	if err != nil {
		return nil, fmt.Errorf("list parts: %w", err)
	}
	parts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (UploadedPart, error) {
		var p UploadedPart
		return p, row.Scan(&p.Number, &p.Size, &p.ChecksumSHA256, &p.UploadedAt, &p.storageETag, &p.MD5, &p.ClientChecksum)
	})
	if err != nil {
		return nil, fmt.Errorf("read parts: %w", err)
	}
	if parts == nil {
		parts = []UploadedPart{}
	}
	return parts, nil
}

type Part struct {
	Number   int
	Body     io.Reader
	Length   int64
	SHA256   []byte
	Checksum hash.Hash
	Sender
}

func (s *Service) PutPart(ctx context.Context, loc Location, uploadID string, in Part) (part UploadedPart, err error) {
	number := in.Number
	if number < 1 || number > MaxParts {
		return UploadedPart{}, problem.InvalidField("part_number", "must be from 1 to 10000")
	}
	if in.Length < 0 {
		return UploadedPart{}, problem.New(http.StatusLengthRequired, "length_required", "Parts need a Content-Length header.")
	}
	p, err := s.policy.Current(ctx)
	if err != nil {
		return UploadedPart{}, err
	}
	limit, err := s.limitFor(ctx, loc, p, 0)
	if err != nil {
		return UploadedPart{}, err
	}
	if in.Length > limit.bytes {
		return UploadedPart{}, limit.exceeded
	}
	limit.bytes = in.Length
	upload, err := findUpload(ctx, s.pool, loc, uploadID, "")
	if err != nil {
		return UploadedPart{}, err
	}
	if in.Length == 0 && number > 1 {
		return UploadedPart{}, emptyPartNotAlone()
	}
	room := s.reserve(loc, upload.Key, &number, in.Length, in.Sender)
	if err := room.cover(ctx, in.Length); err != nil {
		return UploadedPart{}, err
	}
	var stored storage.Part
	defer func() {
		if err != nil {
			s.dropPart(ctx, loc, upload, stored)
			room.release(ctx)
		}
	}()
	digest := md5.New()
	sums := io.Writer(digest)
	if in.Checksum != nil {
		sums = io.MultiWriter(digest, in.Checksum)
	}
	limited := &limitedReader{source: in.Body, limit: limit, follow: func(read int64) error { return room.follow(ctx, read) }}
	stored, written, err := s.driver.PutPart(ctx, upload.storageKey, upload.storageUploadID, number, storage.VerifySHA256(io.TeeReader(limited, sums), in.SHA256))
	if errors.Is(err, storage.ErrInvalidUpload) {
		return UploadedPart{}, problem.NotFound("upload")
	}
	if err != nil {
		return UploadedPart{}, uploadFailure(err)
	}
	part = UploadedPart{Number: number, Size: written.Size, ChecksumSHA256: hex.EncodeToString(written.SHA256[:]), MD5: digest.Sum(nil)}
	if in.Checksum != nil {
		part.ClientChecksum = in.Checksum.Sum(nil)
	}
	previous := storage.Part{Number: number}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := lockUpload(ctx, tx, loc, uploadID); err != nil {
			return err
		}
		var previousSize int64
		err := tx.QueryRow(ctx, `SELECT size, storage_etag FROM multipart_parts WHERE upload_id = $1 AND number = $2`, uploadID, number).Scan(&previousSize, &previous.ETag)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read part: %w", err)
		}
		var emptyAmongOthers bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM multipart_parts WHERE upload_id = $1 AND number <> $2 AND (size = 0 OR $3 = 0))`,
			uploadID, number, part.Size).Scan(&emptyAmongOthers); err != nil {
			return fmt.Errorf("find empty parts: %w", err)
		}
		if emptyAmongOthers {
			return emptyPartNotAlone()
		}
		usage, err := room.take(ctx, tx)
		if err != nil {
			return err
		}
		usage.Reserved += part.Size - previousSize
		if err := buckets.AdjustUsage(ctx, tx, loc.BucketID, usage); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			INSERT INTO multipart_parts (upload_id, number, size, checksum_sha256, storage_etag, checksum_md5, client_checksum)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (upload_id, number) DO UPDATE SET
				size = EXCLUDED.size, checksum_sha256 = EXCLUDED.checksum_sha256, storage_etag = EXCLUDED.storage_etag,
				checksum_md5 = EXCLUDED.checksum_md5, client_checksum = EXCLUDED.client_checksum, uploaded_at = now()
			RETURNING uploaded_at`, uploadID, number, part.Size, written.SHA256[:], stored.ETag, part.MD5, part.ClientChecksum).Scan(&part.UploadedAt)
	})
	if err == nil && previous.ETag != "" && previous.ETag != stored.ETag {
		s.deletePart(ctx, upload, previous)
	}
	return part, err
}

func emptyPartNotAlone() error {
	return problem.InvalidField("part_number", "must be 1 for an empty part, and an upload with an empty part has no other part")
}

func lockUpload(ctx context.Context, tx pgx.Tx, loc Location, uploadID string) (MultipartUpload, error) {
	if err := buckets.Lock(ctx, tx, loc.BucketID); err != nil {
		return MultipartUpload{}, err
	}
	return findUpload(ctx, tx, loc, uploadID, "FOR UPDATE")
}

func (s *Service) dropPart(ctx context.Context, loc Location, upload MultipartUpload, stored storage.Part) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	_, err := findUpload(ctx, s.pool, loc, upload.ID, "")
	switch {
	case errors.Is(err, problem.NotFound("upload")):
		err = s.driver.AbortMultipart(ctx, upload.storageKey, upload.storageUploadID)
	case stored.ETag != "":
		s.deletePart(ctx, upload, stored)
	}
	if err != nil {
		s.log.WarnContext(ctx, "a part of an ended upload could not be deleted", "upload_id", upload.ID, "error", err)
	}
}

func (s *Service) deletePart(ctx context.Context, upload MultipartUpload, part storage.Part) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	if err := s.driver.DeletePart(ctx, upload.storageKey, upload.storageUploadID, part); err != nil {
		s.log.WarnContext(ctx, "a replaced part stays stored until its upload ends", "upload_id", upload.ID, "error", err)
	}
}

type PartRef struct {
	Number         int    `json:"number"`
	ChecksumSHA256 string `json:"checksum_sha256"`
}

func (p UploadedPart) ETag() string {
	return `"` + hex.EncodeToString(p.MD5) + `"`
}

type PartETag struct {
	Number int
	ETag   string
}

func receipt(uploadID string, parts []PartETag) []byte {
	h := sha256.New()
	fmt.Fprintf(h, "%q", uploadID)
	for _, part := range parts {
		fmt.Fprintf(h, " %d %q", part.Number, part.ETag)
	}
	return h.Sum(nil)
}

func (s *Service) Completed(ctx context.Context, loc Location, key, uploadID string, parts []PartETag) (Object, error) {
	object, err := s.Get(ctx, loc, key)
	if errors.Is(err, problem.NotFound("object")) || err == nil && !bytes.Equal(object.completedFrom, receipt(uploadID, parts)) {
		return Object{}, problem.NotFound("upload")
	}
	return object, err
}

func (s *Service) CompleteMultipart(ctx context.Context, loc Location, uploadID string, refs []PartRef, condition Condition, clientChecksum *ClientChecksum) (Object, error) {
	detail, err := s.GetMultipart(ctx, loc, uploadID)
	if err != nil {
		return Object{}, err
	}
	parts, err := selectParts(detail.Parts, refs)
	if err != nil {
		return Object{}, err
	}
	upload := detail.Upload
	composite, etag := sha256.New(), md5.New()
	stored, listed := make([]storage.Part, len(parts)), make([]PartETag, len(parts))
	var size int64
	for i, part := range parts {
		digest, err := hex.DecodeString(part.ChecksumSHA256)
		if err != nil {
			return Object{}, fmt.Errorf("decode part checksum: %w", err)
		}
		composite.Write(digest)
		etag.Write(part.MD5)
		stored[i] = storage.Part{Number: part.Number, ETag: part.storageETag}
		listed[i] = PartETag{Number: part.Number, ETag: part.ETag()}
		size += part.Size
	}
	p, err := s.policy.Current(ctx)
	if err != nil {
		return Object{}, err
	}
	if err := p.CheckSize(size); err != nil {
		return Object{}, err
	}
	current, err := s.find(ctx, s.pool, loc, upload.Key, "")
	if err != nil && !errors.Is(err, problem.NotFound("object")) {
		return Object{}, err
	}
	if err := condition.check(current, err == nil); err != nil {
		return Object{}, err
	}
	if current.Moderation == policy.Quarantined {
		return Object{}, policy.Blocked()
	}
	err = s.driver.CompleteMultipart(ctx, upload.storageKey, upload.storageUploadID, stored)
	if errors.Is(err, storage.ErrInvalidUpload) {
		err = s.checkAssembled(ctx, upload.storageKey, parts, size)
	}
	if err != nil {
		return Object{}, uploadFailure(err)
	}
	if err := s.checkStoredHead(ctx, p, upload.storageKey, size); err != nil {
		return Object{}, err
	}
	object, _, err := s.commit(ctx, loc, commit{
		key: upload.Key, contentType: upload.ContentType, cacheControl: upload.cacheControl, metadata: upload.metadata,
		condition: condition, storageKey: upload.storageKey, size: size, checksum: composite.Sum(nil), checksumType: checksumComposite,
		etag: fmt.Sprintf(`"%x-%d"`, etag.Sum(nil), len(parts)), clientChecksum: clientChecksum, completedFrom: receipt(upload.ID, listed),
		settle: func(ctx context.Context, tx pgx.Tx) (buckets.Usage, error) {
			if upload, err = findUpload(ctx, tx, loc, uploadID, "FOR UPDATE"); err != nil {
				return buckets.Usage{}, err
			}
			if err := enqueueCleanup(ctx, tx, loc, leftover{storageKey: upload.storageKey, uploadID: &upload.storageUploadID, notBefore: time.Now()}); err != nil {
				return buckets.Usage{}, err
			}
			return dropUpload(ctx, tx, upload)
		},
	})
	return object, err
}

func (s *Service) checkAssembled(ctx context.Context, storageKey string, parts []UploadedPart, size int64) error {
	different := problem.Conflict("parts_changed", "This upload is completing with another list of parts, or a part changed. Read the parts again and retry.")
	assembled, err := s.driver.Size(ctx, storageKey)
	if errors.Is(err, storage.ErrNotFound) || err == nil && assembled != size {
		return different
	}
	if err != nil {
		return fmt.Errorf("find assembled upload: %w", err)
	}
	body, err := s.driver.Open(ctx, storageKey, 0, storage.ToEnd)
	if err != nil {
		return fmt.Errorf("open assembled upload: %w", err)
	}
	defer body.Close()
	for _, part := range parts {
		digest := sha256.New()
		if _, err := io.CopyN(digest, body, part.Size); err != nil {
			return fmt.Errorf("read assembled upload: %w", err)
		}
		if hex.EncodeToString(digest.Sum(nil)) != part.ChecksumSHA256 {
			return different
		}
	}
	return nil
}

func (s *Service) checkStoredHead(ctx context.Context, p policy.Policy, storageKey string, size int64) error {
	body, err := s.driver.Open(ctx, storageKey, 0, min(size, policy.SniffBytes))
	if err != nil {
		return fmt.Errorf("open assembled upload: %w", err)
	}
	defer body.Close()
	head, err := io.ReadAll(body)
	if err != nil {
		return fmt.Errorf("read assembled upload: %w", err)
	}
	return p.CheckContent(head)
}

func selectParts(available []UploadedPart, refs []PartRef) ([]UploadedPart, error) {
	if len(refs) == 0 || len(refs) > MaxParts {
		return nil, problem.InvalidField("parts", "must list 1 to 10000 parts")
	}
	byNumber := make(map[int]UploadedPart, len(available))
	for _, part := range available {
		byNumber[part.Number] = part
	}
	selected := make([]UploadedPart, 0, len(refs))
	for i, ref := range refs {
		field := fmt.Sprintf("parts[%d]", i)
		part, ok := byNumber[ref.Number]
		switch {
		case i > 0 && ref.Number <= refs[i-1].Number:
			return nil, problem.InvalidField(field, "must have a higher number than the part before it")
		case !ok:
			return nil, problem.InvalidField(field, fmt.Sprintf("part %d was never uploaded", ref.Number))
		case part.ChecksumSHA256 != ref.ChecksumSHA256:
			return nil, problem.InvalidField(field, fmt.Sprintf("part %d has a different checksum", ref.Number))
		case i < len(refs)-1 && part.Size < minPartBytes:
			return nil, problem.InvalidField(field, fmt.Sprintf("part %d is smaller than 5 MiB and is not the last part", ref.Number))
		}
		selected = append(selected, part)
	}
	return selected, nil
}

func dropUpload(ctx context.Context, tx pgx.Tx, upload MultipartUpload) (buckets.Usage, error) {
	freed := buckets.Usage{ReservedObjects: -1}
	if err := tx.QueryRow(ctx, `SELECT -coalesce(sum(size), 0)::bigint FROM multipart_parts WHERE upload_id = $1`, upload.ID).Scan(&freed.Reserved); err != nil {
		return freed, fmt.Errorf("sum parts: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM multipart_uploads WHERE id = $1`, upload.ID); err != nil {
		return freed, fmt.Errorf("delete upload: %w", err)
	}
	return freed, nil
}

func abandon(ctx context.Context, tx pgx.Tx, loc Location, upload MultipartUpload) error {
	usage, err := dropUpload(ctx, tx, upload)
	if err != nil {
		return err
	}
	usage.Deleting = -usage.Reserved
	if err := enqueueCleanup(ctx, tx, loc, leftover{storageKey: upload.storageKey, uploadID: &upload.storageUploadID, bytes: usage.Deleting, notBefore: time.Now()}); err != nil {
		return err
	}
	return buckets.AdjustUsage(ctx, tx, loc.BucketID, usage)
}

func (s *Service) AbortMultipart(ctx context.Context, loc Location, uploadID string) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		upload, err := lockUpload(ctx, tx, loc, uploadID)
		if err != nil {
			return err
		}
		return abandon(ctx, tx, loc, upload)
	})
}
