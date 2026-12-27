package shares

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

type Reach string

const (
	Open          Reach = "open"
	AwaitingScan  Reach = "awaiting_scan"
	ScanDelayed   Reach = "scan_delayed"
	UnderReview   Reach = "under_review"
	Quarantined   Reach = "quarantined"
	SharingClosed Reach = "sharing_closed"
	Ended         Reach = "ended"
)

const longestSearch = 1024

var (
	statuses      = []Status{Active, Expired, LimitReached, Revoked, FileDeleted}
	reaches       = []Reach{Open, AwaitingScan, ScanDelayed, UnderReview, Quarantined, SharingClosed, Ended}
	slugInAddress = regexp.MustCompile(`(?:^|/s/)([a-z2-7]{16})(?:$|[/?#])`)
)

type Filter struct {
	Search            string
	Status            Status
	Reaches           []Reach
	PasswordProtected *bool
	CreatedBy         string
	BucketID          string
	Key               string
}

func (l Share) reach(p policy.Policy) Reach {
	if l.Status != Active {
		return Ended
	}
	switch p.Access(l.File.Moderation, l.File.hashChecked, policy.SignedLink) {
	case policy.Open, policy.Unchecked:
		return Open
	case policy.AwaitsScan:
		if l.File.Moderation == policy.Failed {
			return ScanDelayed
		}
		return AwaitingScan
	}
	switch l.File.Moderation {
	case policy.Quarantined:
		return Quarantined
	case policy.Flagged:
		return UnderReview
	}
	return SharingClosed
}

func (f Filter) files(p policy.Policy) (states []policy.State, hashChecked []bool) {
	for _, state := range policy.States {
		for _, checked := range []bool{false, true} {
			l := Share{Status: Active, File: &File{Moderation: state, hashChecked: checked}}
			if slices.Contains(f.Reaches, l.reach(p)) {
				states, hashChecked = append(states, state), append(hashChecked, checked)
			}
		}
	}
	return states, hashChecked
}

func (s *Service) Get(ctx context.Context, grant authz.Grant, id string) (Share, error) {
	current, err := s.policy.Current(ctx)
	if err != nil {
		return Share{}, err
	}
	share, err := s.find(ctx, s.pool, grant, id, []right{reading}, "")
	if err != nil {
		return Share{}, err
	}
	share.Reach = share.reach(current)
	return share, nil
}

func (f Filter) check() error {
	var fields validate.Fields
	if f.Status != "" && !slices.Contains(statuses, f.Status) {
		fields.Add("status", "must be active, expired, limit_reached, revoked or file_deleted")
	}
	if slices.ContainsFunc(f.Reaches, func(r Reach) bool { return !slices.Contains(reaches, r) }) {
		fields.Add("reach", "must be open, awaiting_scan, scan_delayed, under_review, quarantined, sharing_closed or ended")
	}
	for name, id := range map[string]string{"created_by": f.CreatedBy, "bucket_id": f.BucketID} {
		if id != "" && !validate.UUID(id) {
			fields.Add(name, "must be a UUID")
		}
	}
	for name, value := range map[string]string{"search": f.Search, "key": f.Key} {
		if len(value) > longestSearch || strings.Contains(value, "\x00") {
			fields.Add(name, "is too long or has characters that no key has")
		}
	}
	return fields.Err()
}

func (s *Service) List(ctx context.Context, grant authz.Grant, f Filter, page paging.Page) (paging.List[Share], error) {
	if err := f.check(); err != nil {
		return paging.List[Share]{}, err
	}
	at, id, err := page.After()
	if err != nil {
		return paging.List[Share]{}, err
	}
	current, err := s.policy.Current(ctx)
	if err != nil {
		return paging.List[Share]{}, err
	}
	var slug string
	if found := slugInAddress.FindStringSubmatch(f.Search); found != nil {
		slug = found[1]
	}
	states, hashChecked := f.files(current)
	rows, err := s.pool.Query(ctx, selectShares+`
		WHERE l.organization_id = $1 AND l.project_id = $2 AND ($3::timestamptz IS NULL OR (l.created_at, l.id) < ($3, $4::uuid))
			AND ($6 = '' OR l.slug = $7 OR strpos(lower(l.object_key COLLATE "default"), lower($6)) > 0)
			AND ($8 = '' OR `+currentStatus+` = $8)
			AND ($9::boolean IS NULL OR (l.password_hash IS NOT NULL) = $9)
			AND ($10 = '' OR coalesce(l.created_with, l.created_by) = nullif($10, '')::uuid)
			AND ($11 = '' OR l.bucket_id = nullif($11, '')::uuid)
			AND ($12 = '' OR l.object_key = $12)
			AND ($13 OR l.created_by = $14)
			AND ($15 OR CASE WHEN `+currentStatus+` <> 'active' THEN $16
				ELSE (o.moderation_state, o.hash_checked) IN (SELECT * FROM unnest($17::text[], $18::boolean[])) END)
		ORDER BY l.created_at DESC, l.id DESC LIMIT $5`, grant.OrgID, grant.ProjectID, at, id, page.Limit+1,
		f.Search, slug, string(f.Status), f.PasswordProtected, f.CreatedBy, f.BucketID, f.Key,
		grant.Permissions.Has(reading.all), grant.UserID, len(f.Reaches) == 0, slices.Contains(f.Reaches, Ended), states, hashChecked)
	if err != nil {
		return paging.List[Share]{}, fmt.Errorf("list share links: %w", err)
	}
	found, err := pgx.CollectRows(rows, s.scan)
	if err != nil {
		return paging.List[Share]{}, fmt.Errorf("read share links: %w", err)
	}
	for i := range found {
		found[i].Reach = found[i].reach(current)
	}
	return paging.Cut(found, page.Limit, func(l Share) paging.TimeCursor {
		return paging.TimeCursor{At: l.CreatedAt, ID: l.ID}
	}), nil
}
