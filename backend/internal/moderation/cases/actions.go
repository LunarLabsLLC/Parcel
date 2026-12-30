package cases

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const (
	Dismiss      = "dismiss"
	Quarantine   = "quarantine"
	Remove       = "remove"
	SuspendOwner = "suspend_owner"
	PlaceHold    = "place_hold"
	ReleaseHold  = "release_hold"

	maxNote = 2000
)

type Action struct {
	ExpectedUpdatedAt *time.Time
	Kind              string
	Note              string
	OwnerNotice       *string
	DisableAccounts   bool
}

func (a *Action) check() error {
	var fields validate.Fields
	if a.ExpectedUpdatedAt == nil {
		fields.Add("expected_updated_at", "must be the updated_at of the case you decide on")
	}
	if !slices.Contains([]string{Dismiss, Quarantine, Remove, SuspendOwner, PlaceHold, ReleaseHold}, a.Kind) {
		fields.Add("action", "must be dismiss, quarantine, remove, suspend_owner, place_hold or release_hold")
	}
	a.Note = text(&fields, "note", a.Note, 1, maxNote)
	if a.OwnerNotice != nil {
		if a.Kind != Quarantine && a.Kind != Remove && a.Kind != SuspendOwner {
			fields.Add("owner_notice", "only applies to quarantine, remove and suspend_owner")
		}
		*a.OwnerNotice = text(&fields, "owner_notice", *a.OwnerNotice, 1, maxNote)
	}
	if a.DisableAccounts && a.Kind != SuspendOwner {
		fields.Add("disable_accounts", "only applies to suspend_owner")
	}
	return fields.Err()
}

func text(fields *validate.Fields, name, value string, low, high int) string {
	value = strings.TrimSpace(value)
	if n := utf8.RuneCountInString(value); n < low || n > high {
		fields.Add(name, fmt.Sprintf("must have %d to %d characters", low, high))
	}
	return value
}

func (s *Service) Act(ctx context.Context, caseID string, a Action) (Detail, error) {
	if err := a.check(); err != nil {
		return Detail{}, err
	}
	seen, err := find(ctx, s.pool, caseID, "")
	if err != nil {
		return Detail{}, err
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if seen.File == nil {
			if err := buckets.Lock(ctx, tx, seen.BucketID); err != nil && !errors.Is(err, problem.NotFound("bucket")) {
				return err
			}
		} else if err := buckets.LockAlsoDeleted(ctx, tx, seen.Organization.ID, seen.File.ProjectID, seen.BucketID); err != nil {
			return err
		}
		c, err := find(ctx, tx, caseID, "FOR UPDATE OF c")
		if err != nil {
			return err
		}
		if !c.UpdatedAt.Equal(*a.ExpectedUpdatedAt) {
			return caseChanged()
		}
		before, err := underReview(ctx, tx, c.ID)
		if err != nil {
			return err
		}
		if err := map[string]func(context.Context, pgx.Tx, Case, Action) error{
			Dismiss: s.dismiss, Quarantine: quarantine, Remove: remove, SuspendOwner: suspendOwner, PlaceHold: placeHold, ReleaseHold: releaseHold,
		}[a.Kind](ctx, tx, c, a); err != nil {
			return err
		}
		after, err := underReview(ctx, tx, c.ID)
		if err != nil {
			return err
		}
		if err := buckets.RecordUsage(ctx, tx, c.BucketID, buckets.Usage{Deleting: after - before}); err != nil {
			return err
		}
		return record(ctx, tx, "moderation."+a.Kind, c.ID, c.Key,
			map[string]any{"note": a.Note, "owner_notice": a.OwnerNotice, "disable_accounts": a.DisableAccounts, "previous_status": c.Status, "organization": c.Organization.resource()})
	})
	if conflict := caseChanged(); errors.Is(err, conflict) {
		current, err := s.Get(ctx, caseID)
		if err != nil {
			return Detail{}, err
		}
		conflict.Current.Case = current
		return Detail{}, conflict
	}
	if err != nil {
		return Detail{}, err
	}
	return s.Get(ctx, caseID)
}

func settle(ctx context.Context, tx pgx.Tx, c Case, status string) error {
	if _, err := tx.Exec(ctx, `UPDATE moderation_cases SET status = $2, resolved_at = now() WHERE id = $1`, c.ID, status); err != nil {
		return fmt.Errorf("settle moderation case: %w", err)
	}
	return nil
}

func caseChanged() *problem.Error {
	return problem.Conflict("case_changed", "This case changed after you loaded it, so nothing was done. Read it again, then decide.")
}

func alreadySettled() error {
	return problem.Conflict("case_settled", "Another decision already closed this case.")
}

func objectGone() error {
	return problem.Conflict("object_gone", "The file of this case is no longer in the bucket.")
}

func notKeptHere() error {
	return problem.Conflict("file_not_stored_here", "This file is in storage that the owner attached. Parcel can quarantine it, but cannot delete or preserve it.")
}

func tellAboutFile(ctx context.Context, tx pgx.Tx, action string, c Case, notice *string) error {
	return audit.TellOwner(ctx, tx, action, c.Organization.ID, c.File.ProjectID, audit.Resource{Type: "object", ID: &c.File.ID, Name: c.Key},
		map[string]any{"bucket": c.File.BucketName, "bucket_id": c.BucketID, "notice": notice})
}

func (s *Service) dismiss(ctx context.Context, tx pgx.Tx, c Case, _ Action) error {
	if !c.active() {
		return alreadySettled()
	}
	if c.LegalHold {
		return problem.Conflict("case_on_hold", "Release the legal hold before you dismiss this case.")
	}
	if err := settle(ctx, tx, c, StatusDismissed); err != nil {
		return err
	}
	if c.File == nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE moderation_cases SET retain_until = now() WHERE id = $1 AND detached_at IS NOT NULL`, c.ID); err != nil {
		return fmt.Errorf("end retention: %w", err)
	}
	p, err := s.policy.Lock(ctx, tx)
	if err != nil {
		return err
	}
	released, err := tx.Exec(ctx, `
		UPDATE objects o SET moderation_notice = NULL,
			moderation_state = CASE WHEN NOT c.content_changed THEN 'clean'
				WHEN $3 OR ($4 AND b.visibility = 'public') THEN 'pending' ELSE 'unscanned' END
		FROM moderation_cases c, buckets b
		WHERE o.storage_key = $1 AND c.id = $2 AND b.id = o.bucket_id AND o.moderation_state IN ('flagged', 'quarantined')`,
		c.File.storageKey, c.ID, p.ScanPrivate, p.ScanPublic)
	if err != nil {
		return fmt.Errorf("release object: %w", err)
	}
	if released.RowsAffected() == 0 {
		return nil
	}
	return tellAboutFile(ctx, tx, "object.release", c, nil)
}

func quarantine(ctx context.Context, tx pgx.Tx, c Case, a Action) error {
	if c.Status != StatusOpen {
		return alreadySettled()
	}
	if c.Content != contentInBucket {
		return objectGone()
	}
	if _, err := tx.Exec(ctx, `UPDATE objects SET moderation_state = 'quarantined', moderation_notice = $2 WHERE storage_key = $1`,
		c.File.storageKey, a.OwnerNotice); err != nil {
		return fmt.Errorf("quarantine object: %w", err)
	}
	if err := settle(ctx, tx, c, StatusQuarantined); err != nil {
		return err
	}
	if *c.File.State == policy.Quarantined && a.OwnerNotice == nil {
		return nil
	}
	return tellAboutFile(ctx, tx, "object.quarantine", c, a.OwnerNotice)
}

func remove(ctx context.Context, tx pgx.Tx, c Case, a Action) error {
	if !c.active() {
		return alreadySettled()
	}
	if c.Content != contentInBucket && c.Content != contentRetained {
		return objectGone()
	}
	if c.File.Attached {
		return notKeptHere()
	}
	if c.Content == contentInBucket {
		if _, err := tx.Exec(ctx, `DELETE FROM objects WHERE storage_key = $1`, c.File.storageKey); err != nil {
			return fmt.Errorf("remove object: %w", err)
		}
		if err := buckets.RemoveFile(ctx, tx, c.BucketID, c.File.ID, c.File.Size, 0); err != nil {
			return err
		}
		if _, _, err := Detach(ctx, tx, c.File.storageKey); err != nil {
			return err
		}
	}
	if err := settle(ctx, tx, c, StatusRemoved); err != nil {
		return err
	}
	return tellAboutFile(ctx, tx, "object.remove", c, a.OwnerNotice)
}

func placeHold(ctx context.Context, tx pgx.Tx, c Case, _ Action) error {
	switch {
	case c.LegalHold:
		return problem.Conflict("case_on_hold", "This case already has a legal hold.")
	case c.Content != contentInBucket && c.Content != contentRetained:
		return objectGone()
	case c.File.Attached:
		return notKeptHere()
	}
	return setHold(ctx, tx, c.ID, true)
}

func releaseHold(ctx context.Context, tx pgx.Tx, c Case, _ Action) error {
	if !c.LegalHold {
		return problem.Conflict("case_not_on_hold", "This case has no legal hold.")
	}
	return setHold(ctx, tx, c.ID, false)
}

func setHold(ctx context.Context, tx pgx.Tx, caseID string, hold bool) error {
	if _, err := tx.Exec(ctx, `UPDATE moderation_cases SET legal_hold = $2 WHERE id = $1`, caseID, hold); err != nil {
		return fmt.Errorf("change legal hold: %w", err)
	}
	return nil
}
