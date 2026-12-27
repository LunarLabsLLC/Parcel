package buckets

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type LinkRules struct {
	AttachedFiles bool
	Longest       time.Duration
	RevocableOnly bool
}

type LinkPolicy interface {
	LinkRules(ctx context.Context, orgID, projectID string) (LinkRules, error)
}

type StandardLinks struct{}

func (StandardLinks) LinkRules(context.Context, string, string) (LinkRules, error) {
	return LinkRules{}, nil
}

func (r LinkRules) CheckAttached(trusted bool) error {
	switch {
	case !trusted:
		return problem.Forbidden("attachment_not_trusted", "Files of this attached bucket can only be read by members, because the operator of this instance has not listed its endpoint as trusted.")
	case !r.AttachedFiles:
		return problem.Forbidden("attachment_sharing_off", "Files of this attached bucket can only be read by members, because the sharing policy does not allow sharing files of attached storage.")
	}
	return nil
}

func (r LinkRules) CheckPresigned(lifetime time.Duration) error {
	switch {
	case r.RevocableOnly:
		return problem.Forbidden("presigned_links_off", "The sharing policy allows only links that can be revoked one by one. A presigned URL cannot. Create a share link instead.")
	case r.Longest > 0 && lifetime > r.Longest:
		most := int64(r.Longest / time.Second)
		refusal := problem.New(http.StatusUnprocessableEntity, "share_policy_violation", fmt.Sprintf("The sharing policy lets links live for at most %d seconds.", most))
		refusal.Fields = []problem.Field{{Field: "expires_in_seconds", Detail: fmt.Sprintf("must be at most %d", most)}}
		return refusal
	}
	return nil
}
