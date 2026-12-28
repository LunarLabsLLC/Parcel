package shares

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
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
	MembersOnly   Reach = "members_only"
	SharingClosed Reach = "sharing_closed"
	Ended         Reach = "ended"
)

const longestSearch = 1024

var (
	statuses      = []Status{Active, Expired, LimitReached, Revoked, FileDeleted}
	reaches       = []Reach{Open, AwaitingScan, ScanDelayed, UnderReview, Quarantined, MembersOnly, SharingClosed, Ended}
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

type bucketRules map[string]buckets.LinkRules

func (s *Service) isMembersOnly(ctx context.Context, known bucketRules, orgID, projectID, bucketID string, trusted bool) (bool, error) {
	rules, found := known[bucketID]
	if !found {
		var err error
		if rules, err = s.links.LinkRules(ctx, orgID, projectID, bucketID); err != nil {
			return false, err
		}
		known[bucketID] = rules
	}
	return rules.CheckAttached(trusted) != nil, nil
}

func (s *Service) membersOnly(ctx context.Context, known bucketRules, grant authz.Grant) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT b.id::text AS id, a.trusted FROM buckets b JOIN bucket_attachments a ON a.bucket_id = b.id
		WHERE b.organization_id = $1 AND b.project_id = $2`, grant.OrgID, grant.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("query attached buckets: %w", err)
	}
	attached, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct {
		ID      string
		Trusted bool
	}])
	if err != nil {
		return nil, fmt.Errorf("read attached buckets: %w", err)
	}
	var closed []string
	for _, bucket := range attached {
		only, err := s.isMembersOnly(ctx, known, grant.OrgID, grant.ProjectID, bucket.ID, bucket.Trusted)
		if err != nil {
			return nil, err
		}
		if only {
			closed = append(closed, bucket.ID)
		}
	}
	return closed, nil
}

func (s *Service) addReach(ctx context.Context, p policy.Policy, known bucketRules, found []Share) error {
	for i := range found {
		l := &found[i]
		if l.trusted != nil {
			var err error
			if l.membersOnly, err = s.isMembersOnly(ctx, known, l.orgID, l.projectID, l.BucketID, *l.trusted); err != nil {
				return err
			}
		}
		l.Reach = l.reach(p)
	}
	return nil
}

func (s *Service) reached(ctx context.Context, p policy.Policy, l Share) (Share, error) {
	found := []Share{l}
	err := s.addReach(ctx, p, bucketRules{}, found)
	return found[0], err
}

func (l Share) reach(p policy.Policy) Reach {
	if l.Status != Active {
		return Ended
	}
	if l.membersOnly {
		return MembersOnly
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
	return s.reached(ctx, current, share)
}

func (f Filter) check() error {
	var fields validate.Fields
	if f.Status != "" && !slices.Contains(statuses, f.Status) {
		fields.Add("status", "must be active, expired, limit_reached, revoked or file_deleted")
	}
	if slices.ContainsFunc(f.Reaches, func(r Reach) bool { return !slices.Contains(reaches, r) }) {
		fields.Add("reach", "must be open, awaiting_scan, scan_delayed, under_review, quarantined, members_only, sharing_closed or ended")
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
	known, closed := bucketRules{}, []string(nil)
	if len(f.Reaches) > 0 {
		if closed, err = s.membersOnly(ctx, known, grant); err != nil {
			return paging.List[Share]{}, err
		}
	}
	rows, err := s.pool.Query(ctx, selectShares+`
		WHERE l.organization_id = $1 AND l.project_id = $2 AND ($3::timestamptz IS NULL OR (l.created_at, l.id) < ($3, $4::uuid))
			AND ($6 = '' OR l.slug = $7 OR strpos(lower(l.object_key COLLATE "default"), lower($6)) > 0)
			AND ($8 = '' OR `+currentStatus+` = $8)
			AND ($9::boolean IS NULL OR (l.password_hash IS NOT NULL) = $9)
			AND ($10 = '' OR coalesce(l.created_with, l.created_by, l.service_account_id) = nullif($10, '')::uuid)
			AND ($11 = '' OR l.bucket_id = nullif($11, '')::uuid)
			AND ($12 = '' OR l.object_key = $12)
			AND ($13 OR coalesce(l.created_by, l.service_account_id) = $14)
			AND ($15 OR CASE WHEN `+currentStatus+` <> 'active' THEN $16 WHEN l.bucket_id = ANY($17::uuid[]) THEN $18
				ELSE (o.moderation_state, o.hash_checked) IN (SELECT * FROM unnest($19::text[], $20::boolean[])) END)
		ORDER BY l.created_at DESC, l.id DESC LIMIT $5`, grant.OrgID, grant.ProjectID, at, id, page.Limit+1,
		f.Search, slug, string(f.Status), f.PasswordProtected, f.CreatedBy, f.BucketID, f.Key,
		grant.Permissions.Has(reading.all), grant.ActorID(), len(f.Reaches) == 0, slices.Contains(f.Reaches, Ended),
		closed, slices.Contains(f.Reaches, MembersOnly), states, hashChecked)
	if err != nil {
		return paging.List[Share]{}, fmt.Errorf("list share links: %w", err)
	}
	found, err := pgx.CollectRows(rows, s.scan)
	if err != nil {
		return paging.List[Share]{}, fmt.Errorf("read share links: %w", err)
	}
	if err := s.addReach(ctx, current, known, found); err != nil {
		return paging.List[Share]{}, err
	}
	return paging.Cut(found, page.Limit, func(l Share) paging.TimeCursor {
		return paging.TimeCursor{At: l.CreatedAt, ID: l.ID}
	}), nil
}
