package quotas

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

func Decide(ctx context.Context, db database.Querier, grant authz.Grant, before, after Limits) error {
	if after.Equal(before) {
		return nil
	}
	if err := grant.Require(authz.QuotaManage); err != nil {
		return err
	}
	var allowed Limits
	if err := db.QueryRow(ctx, `SELECT instance_bytes, instance_objects FROM organization_limits WHERE organization_id = $1`, grant.OrgID).Scan(&allowed.Bytes, &allowed.Objects); err != nil {
		return fmt.Errorf("read what the instance allows: %w", err)
	}
	refusal := problem.New(http.StatusUnprocessableEntity, "quota_above_instance_limit", "A quota cannot be larger than what the operator of this instance allows this organization.")
	for _, quota := range []struct {
		name               string
		before, after, top *int64
	}{{"quota_bytes", before.Bytes, after.Bytes, allowed.Bytes}, {"quota_objects", before.Objects, after.Objects, allowed.Objects}} {
		if quota.after != nil && quota.top != nil && *quota.after > *quota.top && !same(quota.before, quota.after) {
			refusal.Fields = append(refusal.Fields, problem.Field{Field: quota.name, Detail: fmt.Sprintf("must be at most %d", *quota.top)})
		}
	}
	if len(refusal.Fields) > 0 {
		return refusal
	}
	return nil
}

func (s *Service) SetOwn(ctx context.Context, grant authz.Grant, change Change) (after Total, err error) {
	err = s.decide(ctx, grant, change, audit.Entry{Action: "organization.own_quota_update", Resource: audit.Resource{Type: "organization", ID: &grant.OrgID}}, []any{grant.OrgID},
		`SELECT o.name, q.own_quota_bytes, q.own_quota_objects FROM organization_quotas q JOIN organizations o ON o.id = q.organization_id WHERE o.id = $1 FOR UPDATE OF q`,
		`UPDATE organization_quotas SET own_quota_bytes = $2, own_quota_objects = $3 WHERE organization_id = $1`,
		func(tx pgx.Tx) (current problem.Current, err error) {
			after, err = total(ctx, tx, grant.OrgID)
			return problem.Current{Usage: after}, err
		})
	return after, err
}

func (s *Service) SetProject(ctx context.Context, grant authz.Grant, change Change) (after Project, err error) {
	err = s.decide(ctx, grant, change, audit.Entry{Action: "project.quota_update", ProjectID: grant.ProjectID, Resource: audit.Resource{Type: "project", ID: &grant.ProjectID}}, []any{grant.OrgID, grant.ProjectID},
		`SELECT name, quota_bytes, quota_objects FROM projects WHERE organization_id = $1 AND id = $2 FOR NO KEY UPDATE`,
		`UPDATE projects SET quota_bytes = $3, quota_objects = $4 WHERE organization_id = $1 AND id = $2`,
		func(tx pgx.Tx) (current problem.Current, err error) {
			after, err = project(ctx, tx, grant)
			return problem.Current{Project: after}, err
		})
	return after, err
}

func (s *Service) decide(ctx context.Context, grant authz.Grant, change Change, event audit.Entry, place []any, lock, save string, read func(pgx.Tx) (problem.Current, error)) error {
	var fields validate.Fields
	if change.Empty() {
		fields.Add("body", "must change at least one field")
	}
	change.Validate(&fields)
	if err := fields.Err(); err != nil {
		return err
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var before Limits
		err := tx.QueryRow(ctx, lock, place...).Scan(&event.Resource.Name, &before.Bytes, &before.Objects)
		if errors.Is(err, pgx.ErrNoRows) {
			return problem.NotFound(event.Resource.Type)
		}
		if err != nil {
			return fmt.Errorf("lock quota: %w", err)
		}
		if change.Outdated(before) {
			conflict := Changed()
			if conflict.Current, err = read(tx); err != nil {
				return err
			}
			return conflict
		}
		after := change.Apply(before)
		if err := Decide(ctx, tx, grant, before, after); err != nil {
			return err
		}
		if !after.Equal(before) {
			if _, err := tx.Exec(ctx, save, append(place, after.Bytes, after.Objects)...); err != nil {
				return fmt.Errorf("set quota: %w", err)
			}
			if err := Record(ctx, tx, grant, event, before, after); err != nil {
				return err
			}
		}
		_, err = read(tx)
		return err
	})
}

func Record(ctx context.Context, tx pgx.Tx, grant authz.Grant, event audit.Entry, before, after Limits) error {
	event.OrgID, event.Metadata = grant.OrgID, map[string]any{"from": before, "to": after}
	return audit.Record(ctx, tx, event)
}
