package attached

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/cases"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/egress"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/sealing"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const (
	probeTimeout   = 20 * time.Second
	parallelProbes = 4
	maxEndpointLen = 300
)

var SealedCredentials = sealing.Column{Table: "bucket_attachments", Owner: "bucket_id", Sealed: "sealed_credentials"}

type Source struct {
	Endpoint  string
	Region    string
	Bucket    string
	Prefix    string
	PathStyle bool
}

type Credentials struct {
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
}

type Service struct {
	pool    *pgxpool.Pool
	buckets *buckets.Service
	policy  *policy.Store
	vault   *sealing.Vault
	cfg     config.Attachments
	log     *slog.Logger
	due     chan struct{}
	probes  chan struct{}
	slice   time.Duration

	publicOnly, anyAddress *http.Client
}

func New(ctx context.Context, pool *pgxpool.Pool, bucketService *buckets.Service, policyStore *policy.Store, vault *sealing.Vault, cfg config.Attachments, log *slog.Logger) (*Service, error) {
	if _, err := pool.Exec(ctx, `UPDATE bucket_attachments SET trusted = endpoint = ANY ($1) WHERE trusted <> (endpoint = ANY ($1))`, trustedOrNone(cfg)); err != nil {
		return nil, fmt.Errorf("apply trusted endpoints: %w", err)
	}
	return &Service{
		pool: pool, buckets: bucketService, policy: policyStore, vault: vault, cfg: cfg, log: log, due: make(chan struct{}, 1), probes: make(chan struct{}, parallelProbes), slice: sliceTime,
		publicOnly: egress.NewClient(false), anyAddress: egress.NewClient(true),
	}, nil
}

func trustedOrNone(cfg config.Attachments) []string {
	return append([]string{}, cfg.TrustedEndpoints...)
}

func (s *Service) trusts(endpoint string) bool {
	return slices.Contains(s.cfg.TrustedEndpoints, endpoint)
}

var (
	regionPattern     = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)
	bucketPattern     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{1,253}[A-Za-z0-9]$`)
	credentialPattern = regexp.MustCompile(`^[\x21-\x7e]{1,256}$`)
)

func (s *Service) checkInput(source *Source, credentials Credentials) error {
	var fields validate.Fields
	s.checkSource(&fields, source)
	checkCredentials(&fields, credentials)
	return fields.Err()
}

func (s *Service) checkSource(fields *validate.Fields, in *Source) {
	if in.Region == "" {
		in.Region = "us-east-1"
	}
	endpoint, valid := config.ParseOrigin(in.Endpoint)
	switch {
	case !valid || len(in.Endpoint) > maxEndpointLen:
		fields.Add("endpoint", "must be an origin such as https://s3.example.com, without a path")
	default:
		in.Endpoint = endpoint.String()
		if s.trusts(in.Endpoint) {
			break
		}
		if s.cfg.OnlyTrusted {
			fields.Add("endpoint", "is not one of the endpoints that the operator of this instance allows")
		} else if endpoint.Scheme != "https" {
			fields.Add("endpoint", "must use https")
		}
	}
	if !regionPattern.MatchString(in.Region) {
		fields.Add("region", "must be a region name such as eu-central-1")
	}
	if !bucketPattern.MatchString(in.Bucket) || strings.Contains(in.Bucket, "..") {
		fields.Add("bucket", "must be the name of the bucket at the endpoint")
	}
	if in.Prefix != "" {
		if reason := objects.CheckKey(in.Prefix); reason != "" {
			fields.Add("prefix", reason)
		}
	}
}

func checkCredentials(fields *validate.Fields, in Credentials) {
	if !credentialPattern.MatchString(in.AccessKeyID) {
		fields.Add("access_key_id", "must have 1 to 256 printable characters without spaces")
	}
	if !credentialPattern.MatchString(in.SecretAccessKey) {
		fields.Add("secret_access_key", "must have 1 to 256 printable characters without spaces")
	}
}

func hint(accessKeyID string) string {
	return accessKeyID[max(len(accessKeyID)/2, len(accessKeyID)-4):]
}

func (s *Service) seal(bucketID string, c Credentials) ([]byte, error) {
	raw, err := json.Marshal(c)
	if err != nil {
		return nil, fmt.Errorf("encode credentials: %w", err)
	}
	return s.vault.Seal(bucketID, string(raw)), nil
}

func (s *Service) Attach(ctx context.Context, grant authz.Grant, userID, name string, source Source, credentials Credentials) (buckets.Bucket, error) {
	if err := s.checkInput(&source, credentials); err != nil {
		return buckets.Bucket{}, err
	}
	if err := s.probe(ctx, source, credentials); err != nil {
		return buckets.Bucket{}, err
	}
	bucket, err := s.buckets.CreateAttached(ctx, grant, userID, name, func(ctx context.Context, tx pgx.Tx, bucketID string) error {
		sealed, err := s.seal(bucketID, credentials)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO bucket_attachments (bucket_id, organization_id, endpoint, region, remote_bucket, prefix, path_style, sealed_credentials, access_key_hint, trusted)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			bucketID, grant.OrgID, source.Endpoint, source.Region, source.Bucket, source.Prefix, source.PathStyle, sealed,
			hint(credentials.AccessKeyID), s.trusts(source.Endpoint)); err != nil {
			return fmt.Errorf("store attachment: %w", err)
		}
		return nil
	})
	if err == nil {
		s.wake()
	}
	return bucket, err
}

func (s *Service) probe(ctx context.Context, source Source, credentials Credentials) error {
	_, refusal, err := s.try(ctx, source, credentials)
	if err != nil || refusal == "" {
		return err
	}
	answer := problem.New(http.StatusUnprocessableEntity, "attachment_refused", explanations[refusal])
	answer.Fields = []problem.Field{{Field: fieldOf[refusal], Detail: string(refusal)}}
	return answer
}

func (s *Service) source(ctx context.Context, grant authz.Grant) (Source, error) {
	var out Source
	err := s.pool.QueryRow(ctx, `
		SELECT endpoint, region, remote_bucket, prefix, path_style FROM bucket_attachments WHERE organization_id = $1 AND bucket_id = $2`,
		grant.OrgID, grant.BucketID).Scan(&out.Endpoint, &out.Region, &out.Bucket, &out.Prefix, &out.PathStyle)
	if errors.Is(err, pgx.ErrNoRows) {
		return Source{}, notAttached()
	}
	if err != nil {
		return Source{}, fmt.Errorf("read attachment: %w", err)
	}
	return out, nil
}

func notAttached() error {
	return problem.Conflict("bucket_not_attached", "Parcel stores the files of this bucket itself; there is no attached storage.")
}

func (s *Service) SetCredentials(ctx context.Context, grant authz.Grant, credentials Credentials) (buckets.Bucket, error) {
	var fields validate.Fields
	checkCredentials(&fields, credentials)
	if err := fields.Err(); err != nil {
		return buckets.Bucket{}, err
	}
	source, err := s.source(ctx, grant)
	if err != nil {
		return buckets.Bucket{}, err
	}
	if err := s.probe(ctx, source, credentials); err != nil {
		return buckets.Bucket{}, err
	}
	sealed, err := s.seal(grant.BucketID, credentials)
	if err != nil {
		return buckets.Bucket{}, err
	}
	err = s.change(ctx, grant, "bucket.reconnect", `
		UPDATE bucket_attachments SET sealed_credentials = $3, access_key_hint = $4, sync_state = 'pending', sync_run = NULL, last_error = NULL, sync_not_before = now()
		WHERE organization_id = $1 AND bucket_id = $2`, sealed, hint(credentials.AccessKeyID))
	if err != nil {
		return buckets.Bucket{}, err
	}
	return s.buckets.Get(ctx, grant)
}

func (s *Service) RequestSync(ctx context.Context, grant authz.Grant) (buckets.Bucket, error) {
	if _, err := s.source(ctx, grant); err != nil {
		return buckets.Bucket{}, err
	}
	err := s.change(ctx, grant, "bucket.sync", `
		UPDATE bucket_attachments SET sync_state = 'pending', last_error = NULL, sync_not_before = now()
		WHERE organization_id = $1 AND bucket_id = $2 AND sync_state IN ('ready', 'failed')`)
	if err != nil {
		return buckets.Bucket{}, err
	}
	return s.buckets.Get(ctx, grant)
}

func (s *Service) change(ctx context.Context, grant authz.Grant, action, statement string, values ...any) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		changed, err := tx.Exec(ctx, statement, append([]any{grant.OrgID, grant.BucketID}, values...)...)
		if err != nil {
			return fmt.Errorf("change attachment: %w", err)
		}
		if changed.RowsAffected() == 0 {
			return nil
		}
		var name string
		if err := tx.QueryRow(ctx, `SELECT name FROM buckets WHERE id = $1`, grant.BucketID).Scan(&name); err != nil {
			return fmt.Errorf("read bucket name: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: action, OrgID: grant.OrgID, ProjectID: grant.ProjectID, Resource: audit.Resource{Type: "bucket", ID: &grant.BucketID, Name: name},
		})
	})
	if err == nil {
		s.wake()
	}
	return err
}

func Clear(ctx context.Context, tx pgx.Tx, bucketID string) error {
	rows, err := tx.Query(ctx, `
		SELECT DISTINCT o.storage_key FROM objects o JOIN moderation_cases c ON c.storage_key = o.storage_key WHERE o.bucket_id = $1`, bucketID)
	if err != nil {
		return fmt.Errorf("find cases of attached files: %w", err)
	}
	reported, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("find cases of attached files: %w", err)
	}
	if err := cases.Lose(ctx, tx, reported); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM objects WHERE bucket_id = $1`, bucketID); err != nil {
		return fmt.Errorf("forget attached files: %w", err)
	}
	return nil
}
