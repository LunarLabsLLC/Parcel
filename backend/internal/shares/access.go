package shares

import (
	"context"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
)

type right struct{ own, all authz.Permission }

var (
	reading  = right{authz.SharesReadOwn, authz.SharesReadAll}
	updating = right{authz.SharesUpdateOwn, authz.SharesUpdateAll}
	revoking = right{authz.SharesRevokeOwn, authz.SharesRevokeAll}
)

func (r right) require(grant authz.Grant, link Share) error {
	if link.Owner.is(grant.ActorID()) {
		return grant.Require(r.own, r.all)
	}
	return grant.Require(r.all)
}

func (s *Service) find(ctx context.Context, db database.Querier, grant authz.Grant, id string, needs []right, suffix string) (Share, error) {
	everyone := grant.Permissions.Has(reading.all) || grant.Permissions.Has(needs[0].all)
	share, err := s.one(ctx, db, `WHERE l.organization_id = $1 AND l.project_id = $2 AND l.id = $3 AND ($4 OR coalesce(l.created_by, l.service_account_id) = $5)`+suffix,
		grant.OrgID, grant.ProjectID, id, everyone, grant.ActorID())
	for _, need := range needs {
		if err != nil {
			return Share{}, err
		}
		err = need.require(grant, share)
	}
	return share, err
}
