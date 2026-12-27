package idempotency

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

const (
	maxWait      = 5 * time.Second
	pollInterval = 50 * time.Millisecond
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

type Response struct {
	Status int
	Body   []byte
}

type Claim struct {
	store       *Store
	principalID string
	key         string
}

var keyPattern = regexp.MustCompile(`^[A-Za-z0-9_.:-]{8,128}$`)

func inProgress() error {
	return problem.Conflict("idempotency_in_progress", "The first request with this key is still running.")
}

func (s *Store) Begin(ctx context.Context, principalID, key, method, target string, body []byte) (*Claim, *Response, error) {
	if !keyPattern.MatchString(key) {
		return nil, nil, problem.InvalidField("Idempotency-Key", "must have 8 to 128 characters of A-Z, a-z, 0-9, _ . : -")
	}
	hash := sha256.Sum256(fmt.Appendf(nil, "%s\n%s\n%s", method, target, body))
	for deadline := time.Now().Add(maxWait); ; {
		claim, response, err := s.claim(ctx, principalID, key, hash[:])
		if !errors.Is(err, inProgress()) || time.Now().After(deadline) {
			return claim, response, err
		}
		select {
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}

func (s *Store) claim(ctx context.Context, principalID, key string, hash []byte) (*Claim, *Response, error) {
	claimed, err := s.pool.Exec(ctx, `
		INSERT INTO idempotency_keys (principal_id, key, request_hash) VALUES ($1, $2, $3)
		ON CONFLICT (principal_id, key) DO UPDATE SET
			request_hash = EXCLUDED.request_hash, response_status = NULL, response_body = NULL, secret_withheld = false, created_at = now()
		WHERE idempotency_keys.created_at < now() - interval '24 hours'
			OR (idempotency_keys.response_status IS NULL AND idempotency_keys.created_at < now() - interval '2 minutes')`,
		principalID, key, hash)
	if err != nil {
		return nil, nil, fmt.Errorf("claim idempotency key: %w", err)
	}
	if claimed.RowsAffected() == 1 {
		return &Claim{store: s, principalID: principalID, key: key}, nil, nil
	}
	response, err := s.replay(ctx, principalID, key, hash)
	return nil, response, err
}

func (s *Store) replay(ctx context.Context, principalID, key string, hash []byte) (*Response, error) {
	var storedHash, body []byte
	var status *int
	var withheld bool
	err := s.pool.QueryRow(ctx, `
		SELECT request_hash, response_status, response_body, secret_withheld FROM idempotency_keys WHERE principal_id = $1 AND key = $2`,
		principalID, key).Scan(&storedHash, &status, &body, &withheld)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil, inProgress()
	case err != nil:
		return nil, fmt.Errorf("read idempotency key: %w", err)
	case subtle.ConstantTimeCompare(storedHash, hash) != 1:
		return nil, problem.New(http.StatusUnprocessableEntity, "idempotency_key_reused", "This key was already used for a different request.")
	case status == nil:
		return nil, inProgress()
	case withheld:
		return nil, problem.Conflict("idempotency_secret_not_replayable", "The first request succeeded. Its secret was shown once and is not stored.")
	default:
		return &Response{Status: *status, Body: body}, nil
	}
}

func (c *Claim) Finish(ctx context.Context, r Response, withhold bool) error {
	if withhold {
		r.Body = nil
	}
	_, err := c.store.pool.Exec(ctx, `
		UPDATE idempotency_keys SET response_status = $3, response_body = $4, secret_withheld = $5 WHERE principal_id = $1 AND key = $2`,
		c.principalID, c.key, r.Status, r.Body, withhold)
	if err != nil {
		return fmt.Errorf("store idempotent response: %w", err)
	}
	return nil
}

func (c *Claim) Release(ctx context.Context) error {
	_, err := c.store.pool.Exec(ctx, `DELETE FROM idempotency_keys WHERE principal_id = $1 AND key = $2 AND response_status IS NULL`, c.principalID, c.key)
	if err != nil {
		return fmt.Errorf("release idempotency key: %w", err)
	}
	return nil
}

func (s *Store) DeleteExpired(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM idempotency_keys WHERE created_at < now() - interval '24 hours'`); err != nil {
		return fmt.Errorf("delete expired idempotency keys: %w", err)
	}
	return nil
}
