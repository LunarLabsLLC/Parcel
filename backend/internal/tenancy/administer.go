package tenancy

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
)

func Administer(ctx context.Context, pool *pgxpool.Pool, grant authz.Grant, needs authz.Permission, change func(pgx.Tx, authz.Grant) error) error {
	return database.InTx(ctx, pool, func(tx pgx.Tx) error {
		if err := lockOrg(ctx, tx, grant.OrgID); err != nil {
			return err
		}
		principal, _ := authz.PrincipalFrom(ctx)
		current, err := authz.New(tx).Authorize(ctx, principal, authz.Target{Org: grant.OrgID, Project: grant.ProjectID, TeamID: grant.TeamID, AsLead: grant.AsLead}, needs)
		if err != nil {
			return err
		}
		return change(tx, current)
	})
}
