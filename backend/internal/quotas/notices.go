package quotas

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
)

func (l level) overruled(levels Levels) bool {
	return slices.ContainsFunc(levels, func(o level) bool {
		return o.SubjectID == l.SubjectID && o.Kind == l.Kind && (o.Quota < l.Quota || o.Quota == l.Quota && o.Name < l.Name)
	})
}

func (levels Levels) Notice(ctx context.Context, tx pgx.Tx, bucketID string) error {
	for _, l := range levels {
		if err := l.notice(ctx, tx, bucketID, levels); err != nil {
			return err
		}
	}
	return nil
}

func (l level) notice(ctx context.Context, tx pgx.Tx, bucketID string, levels Levels) error {
	if l.Reached == l.Noticed || l.Reached == 0 && l.Noticed < 0 || l.overruled(levels) {
		return nil
	}
	if l.Reached == 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM quota_notices WHERE subject_id = $1 AND kind = $2`, l.SubjectID, l.Kind); err != nil {
			return fmt.Errorf("forget quota notice: %w", err)
		}
		return nil
	}
	event := audit.Entry{
		Action: l.place() + ".quota_notice", Actor: &audit.Actor{Type: "system", Name: "Parcel"}, Resource: audit.Resource{Type: l.place(), ID: &l.SubjectID},
		Metadata: map[string]any{"kind": l.Kind, "percent": l.Reached, "quota": l.Quota, "counted": l.Stored},
	}
	if err := tx.QueryRow(ctx, `
		WITH about AS (
			SELECT b.organization_id, CASE $6 WHEN 'organization' THEN '' ELSE b.project_id::text END AS project, CASE $6 WHEN 'bucket' THEN b.name WHEN 'project' THEN p.name ELSE o.name END AS name
			FROM buckets b JOIN projects p ON p.id = b.project_id JOIN organizations o ON o.id = b.organization_id WHERE b.id = $1
		), saved AS (
			INSERT INTO quota_notices (organization_id, subject_id, kind, quota, percent) SELECT organization_id, $2, $3, $4, $5 FROM about
			ON CONFLICT (subject_id, kind) DO UPDATE SET quota = EXCLUDED.quota, percent = EXCLUDED.percent
		) SELECT organization_id::text, project, name FROM about`,
		bucketID, l.SubjectID, l.Kind, l.Quota, l.Reached, l.place()).Scan(&event.OrgID, &event.ProjectID, &event.Resource.Name); err != nil {
		return fmt.Errorf("save quota notice: %w", err)
	}
	if l.Reached < l.Noticed {
		return nil
	}
	return audit.Record(reqctx.With(ctx, reqctx.Info{}), tx, event)
}
