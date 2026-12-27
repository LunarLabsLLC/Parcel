package buckets

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
)

func ClosedAttachments(ctx context.Context, db database.Querier, links LinkPolicy) ([]string, error) {
	rows, err := db.Query(ctx, `
		SELECT b.organization_id::text, b.project_id::text, b.id::text
		FROM buckets b JOIN bucket_attachments a ON a.bucket_id = b.id
		WHERE b.visibility = 'public' AND a.trusted`)
	if err != nil {
		return nil, fmt.Errorf("list public attached buckets: %w", err)
	}
	public, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct{ OrgID, ProjectID, ID string }])
	if err != nil {
		return nil, fmt.Errorf("list public attached buckets: %w", err)
	}
	var closed []string
	for _, b := range public {
		rules, err := links.LinkRules(ctx, b.OrgID, b.ProjectID, b.ID)
		if err != nil {
			return nil, err
		}
		if rules.CheckAttached(true) != nil {
			closed = append(closed, b.ID)
		}
	}
	return closed, nil
}
