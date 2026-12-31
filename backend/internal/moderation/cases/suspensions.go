package cases

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

type Suspension struct {
	OrganizationID   string    `json:"organization_id"`
	OrganizationName string    `json:"organization_name"`
	OrganizationSlug string    `json:"organization_slug"`
	CaseID           string    `json:"case_id"`
	Reason           string    `json:"reason"`
	Notice           *string   `json:"notice"`
	DisabledAccounts []string  `json:"disabled_accounts"`
	CreatedAt        time.Time `json:"created_at"`
}

func suspendOwner(ctx context.Context, tx pgx.Tx, c Case, a Action) error {
	if c.Organization == nil || c.Organization.Slug == nil {
		return problem.Conflict("no_owner", "The organization of this case does not exist or is not known.")
	}
	if c.Organization.Suspended {
		return problem.Conflict("already_suspended", "This organization is already suspended.")
	}
	if a.DisableAccounts {
		if _, err := tx.Exec(ctx, `
			SELECT 1 FROM users WHERE id IN (
				SELECT m.user_id FROM memberships m JOIN roles r ON r.id = m.role_id
				WHERE m.organization_id = $1 AND r.organization_id IS NULL AND r.key = $2)
			ORDER BY id FOR NO KEY UPDATE`, c.Organization.ID, authz.RoleOwner); err != nil {
			return fmt.Errorf("lock accounts: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `
		WITH disabled AS (
			UPDATE users u SET disabled_at = coalesce(u.disabled_at, now()) FROM memberships m JOIN roles r ON r.id = m.role_id
			WHERE $4 AND m.organization_id = $1 AND m.user_id = u.id AND r.organization_id IS NULL AND r.key = $5 AND NOT u.instance_admin
				AND (u.disabled_at IS NULL OR EXISTS (SELECT 1 FROM organization_suspensions s WHERE u.id = ANY (s.disabled_accounts)))
			RETURNING u.id
		)
		INSERT INTO organization_suspensions (organization_id, case_id, reason, notice, disabled_accounts)
		SELECT $1, $2, $3, $6, coalesce((SELECT array_agg(id) FROM disabled), '{}')`,
		c.Organization.ID, c.ID, a.Note, a.DisableAccounts, authz.RoleOwner, a.OwnerNotice); err != nil {
		return fmt.Errorf("suspend organization: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE moderation_cases SET updated_at = now() WHERE id = $1`, c.ID); err != nil {
		return fmt.Errorf("mark case as changed: %w", err)
	}
	disabled, err := tx.Query(ctx, `
		SELECT u.id::text, u.email FROM organization_suspensions s JOIN users u ON u.id = ANY (s.disabled_accounts)
		WHERE s.organization_id = $1 AND u.disabled_at = now() ORDER BY u.id`, c.Organization.ID)
	if err != nil {
		return fmt.Errorf("read disabled accounts: %w", err)
	}
	if _, err := recordAccounts(ctx, tx, "account.disable", disabled, c.ID, c.Organization); err != nil {
		return err
	}
	return audit.TellOwner(ctx, tx, "organization.suspend", c.Organization.ID, "",
		audit.Resource{Type: "organization", ID: &c.Organization.ID, Name: c.Organization.Name}, map[string]any{"notice": a.OwnerNotice})
}

func recordAccounts(ctx context.Context, tx pgx.Tx, action string, changed pgx.Rows, caseID string, owned *Owner) ([]string, error) {
	accounts, err := pgx.CollectRows(changed, pgx.RowToStructByPos[struct{ ID, Email string }])
	if err != nil {
		return nil, fmt.Errorf("read changed accounts: %w", err)
	}
	ids := make([]string, len(accounts))
	for i, account := range accounts {
		ids[i] = account.ID
		if err := audit.Record(ctx, tx, audit.Entry{
			Action: action, Resource: audit.Resource{Type: "account", ID: &account.ID, Name: account.Email},
			Metadata: map[string]any{"case_id": caseID, "organization": owned.resource()},
		}); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

const selectSuspensions = `
	SELECT s.organization_id::text, o.name, o.slug, s.case_id::text, s.reason, s.notice, s.disabled_accounts::text[], s.created_at
	FROM organization_suspensions s JOIN organizations o ON o.id = s.organization_id `

func (s *Service) Suspensions(ctx context.Context, page paging.Page) (paging.List[Suspension], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[Suspension]{}, err
	}
	rows, err := s.pool.Query(ctx, selectSuspensions+`
		WHERE $1::timestamptz IS NULL OR (s.created_at, s.organization_id) < ($1, $2::uuid)
		ORDER BY s.created_at DESC, s.organization_id DESC LIMIT $3`, at, id, page.Limit+1)
	if err != nil {
		return paging.List[Suspension]{}, fmt.Errorf("list suspensions: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Suspension])
	if err != nil {
		return paging.List[Suspension]{}, fmt.Errorf("read suspensions: %w", err)
	}
	return paging.Cut(found, page.Limit, func(x Suspension) paging.TimeCursor {
		return paging.TimeCursor{At: x.CreatedAt, ID: x.OrganizationID}
	}), nil
}

func (s *Service) LiftSuspension(ctx context.Context, orgID string, expectedCreatedAt time.Time) error {
	if !validate.UUID(orgID) {
		return problem.NotFound("suspension")
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, selectSuspensions+`WHERE s.organization_id = $1 FOR UPDATE OF s`, orgID)
		if err != nil {
			return fmt.Errorf("query suspension: %w", err)
		}
		lifted, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Suspension])
		if errors.Is(err, pgx.ErrNoRows) {
			return problem.NotFound("suspension")
		}
		if err != nil {
			return fmt.Errorf("query suspension: %w", err)
		}
		if !lifted.CreatedAt.Equal(expectedCreatedAt) {
			conflict := problem.Conflict("suspension_changed", "This organization was suspended again after you loaded the list, so nothing was done. Read the new suspension, then decide.")
			conflict.Current.Suspension = lifted
			return conflict
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = ANY($1::text[]::uuid[]) ORDER BY id FOR UPDATE`, lifted.DisabledAccounts); err != nil {
			return fmt.Errorf("lock accounts: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM organization_suspensions WHERE organization_id = $1`, orgID); err != nil {
			return fmt.Errorf("lift suspension: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE moderation_cases SET updated_at = now()
			WHERE id = $2 OR (organization_id = $1 AND status IN ('open', 'quarantined') AND detached_at IS NULL)`, orgID, lifted.CaseID); err != nil {
			return fmt.Errorf("mark cases as changed: %w", err)
		}
		rows, err = tx.Query(ctx, `
			UPDATE users u SET disabled_at = NULL WHERE id = ANY($1::text[]::uuid[])
				AND NOT EXISTS (SELECT 1 FROM organization_suspensions s WHERE u.id = ANY (s.disabled_accounts))
			RETURNING id::text, email`, lifted.DisabledAccounts)
		if err != nil {
			return fmt.Errorf("enable accounts: %w", err)
		}
		organization := &Owner{ID: orgID, Name: lifted.OrganizationName}
		enabled, err := recordAccounts(ctx, tx, "account.enable", rows, lifted.CaseID, organization)
		if err != nil {
			return err
		}
		if err := record(ctx, tx, "moderation.lift_suspension", lifted.CaseID, lifted.OrganizationName,
			map[string]any{"organization_id": orgID, "organization": organization.resource(), "enabled_accounts": enabled}); err != nil {
			return err
		}
		return audit.TellOwner(ctx, tx, "organization.unsuspend", orgID, "",
			audit.Resource{Type: "organization", ID: &orgID, Name: lifted.OrganizationName}, nil)
	})
}
