package shares

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
)

const (
	unlockTime = time.Hour
	noBucket   = "00000000-0000-0000-0000-000000000000"
)

var slugPattern = regexp.MustCompile(`^[a-z2-7]{16}$`)

func (s *Service) Find(ctx context.Context, slug string) (Share, error) {
	if !slugPattern.MatchString(slug) {
		return Share{}, problem.NotFound("share link")
	}
	return s.one(ctx, s.pool, `WHERE l.slug = $1`, slug)
}

func (s *Service) Reported(ctx context.Context, slug string) (bucketID, key, objectID string, err error) {
	if !slugPattern.MatchString(slug) {
		return "", "", "", nil
	}
	share, err := s.Find(ctx, slug)
	if errors.Is(err, problem.NotFound("share link")) || err == nil && share.ObjectID == "" {
		return noBucket, strings.TrimPrefix(PathPrefix, "/") + slug, "", nil
	}
	return share.BucketID, share.Key, share.ObjectID, err
}

func (s *Service) Claim(ctx context.Context, share Share) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE share_links SET downloads = downloads + 1, last_downloaded_at = now()
			WHERE id = $1 AND revoked_at IS NULL AND object_id IS NOT NULL AND (expires_at IS NULL OR expires_at > now())
				AND (max_downloads IS NULL OR downloads < max_downloads) AND unlock_key = $2
			RETURNING downloads, max_downloads`, share.ID, share.unlockKey).Scan(&share.Downloads, &share.MaxDownloads)
		if err != nil {
			return err
		}
		if share.MaxDownloads == nil || share.Downloads < *share.MaxDownloads {
			return nil
		}
		return recordVisit(ctx, tx, "share.limit_reached", share)
	})
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	current, err := s.Find(ctx, share.Slug)
	if err != nil {
		return err
	}
	if err := current.Closed(); err != nil {
		return err
	}
	return problem.NotFound("object")
}

func (s *Service) Verify(ctx context.Context, share Share, password string) (bool, error) {
	return s.hasher.Verify(ctx, share.passwordHash, password)
}

func (s *Service) Unlock(share Share) (token string, expiresAt time.Time) {
	expiresAt = time.Now().Add(unlockTime)
	return s.signer.UnlockToken(share.ID, share.unlockKey, expiresAt), expiresAt
}

func (s *Service) Unlocked(share Share, token string) bool {
	return s.signer.Unlocks(token, share.ID, share.unlockKey, time.Now())
}

func (s *Service) RecordGuessing(ctx context.Context, share Share) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		return recordVisit(ctx, tx, "share.password_limit_reached", share)
	})
}

func recordVisit(ctx context.Context, tx pgx.Tx, action string, share Share) error {
	anonymous := reqctx.With(ctx, reqctx.Info{RequestID: reqctx.From(ctx).RequestID})
	if err := record(anonymous, tx, action, share, &audit.Actor{Type: "system", Name: "Share link"}, map[string]any{"downloads": share.Downloads}); err != nil {
		return fmt.Errorf("record visit: %w", err)
	}
	return nil
}
