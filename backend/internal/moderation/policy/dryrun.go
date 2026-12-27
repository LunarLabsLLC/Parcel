package policy

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
)

const SharedBuckets = `
	SELECT b.id, b.organization_id FROM buckets b WHERE b.visibility = 'public' AND b.id <> ALL (coalesce($1::text[], '{}')::uuid[])
		AND NOT EXISTS (SELECT 1 FROM organization_suspensions s WHERE s.organization_id = b.organization_id)
		AND NOT EXISTS (SELECT 1 FROM bucket_attachments a WHERE a.bucket_id = b.id AND NOT a.trusted)`

type Effect struct {
	Before string `json:"before"`
	After  string `json:"after"`
}

type BucketsEffect struct {
	Effect
	Buckets       int64 `json:"buckets"`
	Organizations int64 `json:"organizations"`
	FilesOpening  int64 `json:"files_opening"`
	FilesClosing  int64 `json:"files_closing"`
}

type DryRun struct {
	Policy        Policy        `json:"policy"`
	PublicBuckets BucketsEffect `json:"public_buckets"`
	SignedLinks   Effect        `json:"signed_links"`
	Previews      Effect        `json:"previews"`
	Attestation   Effect        `json:"attestation"`
}

func (s *Store) DryRun(ctx context.Context, c Change, closedBuckets []string) (DryRun, error) {
	before, after, err := s.rehearse(ctx, c)
	if err != nil {
		return DryRun{}, err
	}
	after.UpdatedAt = before.UpdatedAt
	compare := func(audience Audience) Effect {
		return Effect{Before: before.sharing(audience), After: after.sharing(audience)}
	}
	buckets, err := s.countShared(ctx, before, after, closedBuckets)
	if err != nil {
		return DryRun{}, err
	}
	buckets.Effect = compare(PublicLink)
	return DryRun{
		Policy: after, PublicBuckets: buckets, SignedLinks: compare(SignedLink), Previews: compare(Preview),
		Attestation: Effect{Before: before.attestationEffect(), After: after.attestationEffect()},
	}, nil
}

func (s *Store) rehearse(ctx context.Context, c Change) (before, after Policy, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Policy{}, Policy{}, fmt.Errorf("begin dry run: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if before, after, err = s.apply(ctx, tx, c); err != nil {
		return Policy{}, Policy{}, err
	}
	if err := tx.Rollback(ctx); err != nil {
		return Policy{}, Policy{}, fmt.Errorf("roll back dry run: %w", err)
	}
	return before, after, nil
}

func (s *Store) countShared(ctx context.Context, before, after Policy, closedBuckets []string) (BucketsEffect, error) {
	var total BucketsEffect
	rows, err := s.pool.Query(ctx, `
		WITH shared AS (`+SharedBuckets+`)
		SELECT (SELECT count(*) FROM shared), (SELECT count(DISTINCT organization_id) FROM shared),
			coalesce(o.moderation_state, 'unscanned'), coalesce(o.hash_checked, false), count(o.id)
		FROM shared LEFT JOIN objects o ON o.bucket_id = shared.id
		GROUP BY o.moderation_state, o.hash_checked`, closedBuckets)
	if err != nil {
		return total, fmt.Errorf("count shared files: %w", err)
	}
	var state State
	var hashChecked bool
	var files int64
	if _, err = pgx.ForEachRow(rows, []any{&total.Buckets, &total.Organizations, &state, &hashChecked, &files}, func() error {
		served, willBe := before.Access(state, hashChecked, PublicLink).served(), after.Access(state, hashChecked, PublicLink).served()
		switch {
		case served && !willBe:
			total.FilesClosing += files
		case !served && willBe:
			total.FilesOpening += files
		}
		return nil
	}); err != nil {
		return total, fmt.Errorf("count shared files: %w", err)
	}
	return total, nil
}

func (a Access) served() bool {
	return a == Open || a == Unchecked
}

func (p Policy) sharing(audience Audience) string {
	switch access := p.Access(Unscanned, false, audience); {
	case access.served():
		return "open"
	case access == AwaitsScan:
		return "after_check"
	}
	return "closed"
}

func (p Policy) attestationEffect() string {
	switch {
	case p.Attestation == nil:
		return "none"
	case slices.ContainsFunc(p.Exposure.Reasons, func(r Reason) bool { return r.Code == attested }):
		return "in_effect"
	}
	return "no_effect"
}
