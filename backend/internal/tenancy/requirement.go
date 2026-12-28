package tenancy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

const membersInReview = 10

type TwoStepRequirement struct {
	Required   bool       `json:"required"`
	Since      *time.Time `json:"since"`
	RequiredBy *Person    `json:"required_by"`

	ProviderSignInCounts bool            `json:"provider_sign_in_counts"`
	Members              *TwoStepMembers `json:"members"`
}

type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TwoStepMembers struct {
	Total      int      `json:"total"`
	Using      int      `json:"using"`
	Without    []Member `json:"without"`
	OwnTwoStep bool     `json:"own_two_step"`
	Review     string   `json:"review"`
}

func (s *Service) TwoStepRequirement(ctx context.Context, grant authz.Grant) (TwoStepRequirement, error) {
	return twoStepRequirement(ctx, s.pool, grant)
}

func twoStepRequirement(ctx context.Context, db database.Querier, grant authz.Grant) (TwoStepRequirement, error) {
	var out TwoStepRequirement
	var by, name *string
	err := db.QueryRow(ctx, `
		SELECT o.two_step_required_at, u.id::text, u.name FROM organizations o LEFT JOIN users u ON u.id = o.two_step_required_by WHERE o.id = $1`,
		grant.OrgID).Scan(&out.Since, &by, &name)
	if err != nil {
		return out, fmt.Errorf("read two-step requirement: %w", err)
	}
	out.Required = out.Since != nil
	if by != nil && name != nil {
		out.RequiredBy = &Person{ID: *by, Name: *name}
	}
	if grant.Require(authz.OrgSecurityManage) == nil {
		out.Members, err = membersUnderReview(ctx, db, grant)
	}
	return out, err
}

func membersUnderReview(ctx context.Context, db database.Querier, grant authz.Grant) (*TwoStepMembers, error) {
	rows, err := db.Query(ctx, `SELECT `+memberColumns+memberSource+`WHERE m.organization_id = $1 ORDER BY u.name, u.id`, grant.OrgID)
	if err != nil {
		return nil, fmt.Errorf("review members: %w", err)
	}
	members, err := pgx.CollectRows(rows, scanMember)
	if err != nil {
		return nil, fmt.Errorf("review members: %w", err)
	}
	out := &TwoStepMembers{Total: len(members)}
	out.Without = slices.DeleteFunc(members, func(m Member) bool {
		uses := *m.TwoStep == twoStepOn
		out.OwnTwoStep = out.OwnTwoStep || uses && m.UserID == grant.UserID
		return uses
	})
	out.Using = out.Total - len(out.Without)
	shutOut := make([]string, len(out.Without))
	for i, m := range out.Without {
		shutOut[i] = m.UserID
	}
	slices.Sort(shutOut)
	sum := sha256.Sum256([]byte(strings.Join(shutOut, " ")))
	out.Review = hex.EncodeToString(sum[:])
	out.Without = out.Without[:min(len(out.Without), membersInReview)]
	return out, nil
}

func (s *Service) RequireTwoStep(ctx context.Context, grant authz.Grant, review string) (TwoStepRequirement, error) {
	return s.changeRequirement(ctx, grant, func(tx pgx.Tx, org Organization) error {
		if org.Kind == KindPersonal {
			return problem.Conflict("personal_workspace", "A personal workspace has one member, who decides about their own sign-in.")
		}
		members, err := membersUnderReview(ctx, tx, grant)
		if err != nil {
			return err
		}
		if !members.OwnTwoStep {
			return problem.Conflict("own_two_step_off", "Set up two-step sign-in for your own account first.")
		}
		if org.RequiresTwoStep {
			return nil
		}
		if review != members.Review {
			return problem.Conflict("members_changed", "Not saved. The members changed after you read them.")
		}
		if _, err := tx.Exec(ctx, `UPDATE organizations SET two_step_required_at = now(), two_step_required_by = $2, updated_at = now() WHERE id = $1`,
			org.ID, grant.UserID); err != nil {
			return fmt.Errorf("require two-step sign-in: %w", err)
		}
		return recordRequirement(ctx, tx, "organization.two_step_require", org, map[string]any{"shut_out": members.Total - members.Using})
	})
}

func (s *Service) StopRequiringTwoStep(ctx context.Context, grant authz.Grant) (TwoStepRequirement, error) {
	return s.changeRequirement(ctx, grant, func(tx pgx.Tx, org Organization) error {
		if !org.RequiresTwoStep {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE organizations SET two_step_required_at = NULL, two_step_required_by = NULL, updated_at = now() WHERE id = $1`, org.ID); err != nil {
			return fmt.Errorf("stop requiring two-step sign-in: %w", err)
		}
		return recordRequirement(ctx, tx, "organization.two_step_stop_requiring", org, nil)
	})
}

func (s *Service) changeRequirement(ctx context.Context, grant authz.Grant, change func(pgx.Tx, Organization) error) (after TwoStepRequirement, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockOrg(ctx, tx, grant.OrgID); err != nil {
			return err
		}
		org, err := getOrg(ctx, tx, grant.OrgID)
		if err != nil {
			return err
		}
		if err := change(tx, org); err != nil {
			return err
		}
		after, err = twoStepRequirement(ctx, tx, grant)
		return err
	})
	return after, err
}

func recordRequirement(ctx context.Context, tx pgx.Tx, action string, org Organization, metadata map[string]any) error {
	return audit.Record(ctx, tx, audit.Entry{
		Action: action, OrgID: org.ID, Resource: audit.Resource{Type: "organization", ID: &org.ID, Name: org.Name}, Metadata: metadata,
	})
}
