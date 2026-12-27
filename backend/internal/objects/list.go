package objects

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type Listing struct {
	Data       []Object `json:"data"`
	Prefixes   []string `json:"prefixes"`
	NextCursor *string  `json:"next_cursor"`
}

type ListOptions struct {
	Prefix    string
	Delimiter string
	After     string
	paging.Page
}

func (o ListOptions) start() (string, error) {
	position := keyCursor{After: o.After}
	if err := paging.Decode(o.Cursor, &position); err != nil {
		return "", err
	}
	if strings.HasPrefix(position.After, o.Prefix) {
		if folder, ok := commonPrefix(position.After, o.Prefix, o.Delimiter); ok && folder == position.After {
			return folder + highestRune, nil
		}
	}
	return position.After, nil
}

type Restricted struct {
	BucketID   string `json:"bucket_id"`
	BucketName string `json:"bucket_name"`
	Object     Object `json:"object"`
}

func (s *Service) Restricted(ctx context.Context, orgID, projectID string, page paging.Page) (paging.List[Restricted], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[Restricted]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+columns+`, b.id::text, b.name FROM objects o JOIN buckets b ON b.id = o.bucket_id
		WHERE o.organization_id = $1 AND b.project_id = $2 AND o.moderation_state IN ('flagged', 'quarantined')
			AND ($3::timestamptz IS NULL OR (o.updated_at, o.id) < ($3, $4::uuid))
		ORDER BY o.updated_at DESC, o.id DESC LIMIT $5`, orgID, projectID, at, id, page.Limit+1)
	if err != nil {
		return paging.List[Restricted]{}, fmt.Errorf("list restricted objects: %w", err)
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Restricted, error) {
		var r Restricted
		err := row.Scan(append(r.Object.targets(), &r.BucketID, &r.BucketName)...)
		return r, err
	})
	if err != nil {
		return paging.List[Restricted]{}, fmt.Errorf("read restricted objects: %w", err)
	}
	return paging.Cut(found, page.Limit, func(r Restricted) paging.TimeCursor {
		return paging.TimeCursor{At: r.Object.UpdatedAt, ID: r.Object.ID}
	}), nil
}

type keyCursor struct {
	After string `json:"a"`
}

const folderProbe = 8

func (s *Service) List(ctx context.Context, loc Location, opts ListOptions) (Listing, error) {
	listing := Listing{Data: []Object{}, Prefixes: []string{}}
	after, err := opts.start()
	if err != nil {
		return listing, err
	}
	if len(opts.Prefix) > 1024 || len(opts.Delimiter) > 16 {
		return listing, problem.InvalidField("prefix", "or delimiter is too long")
	}
	batch := folderProbe * 4
	for {
		remaining := opts.Limit - len(listing.Data) - len(listing.Prefixes)
		if opts.Delimiter == "" || batch > remaining+1 {
			batch = remaining + 1
		}
		rows, err := s.keysAfter(ctx, loc, opts.Prefix, after, batch)
		if err != nil {
			return listing, err
		}
		insideFolder := false
		for _, object := range rows {
			if insideFolder = object.Key <= after; insideFolder {
				continue
			}
			if len(listing.Data)+len(listing.Prefixes) == opts.Limit {
				listing.NextCursor = paging.Encode(keyCursor{After: after})
				return listing, nil
			}
			if folder, ok := commonPrefix(object.Key, opts.Prefix, opts.Delimiter); ok {
				listing.Prefixes = append(listing.Prefixes, folder)
				after = folder + highestRune
				insideFolder = true
				continue
			}
			listing.Data = append(listing.Data, object)
			after = object.Key
		}
		if len(rows) < batch {
			return listing, nil
		}
		if insideFolder {
			batch = folderProbe
		} else {
			batch *= 4
		}
	}
}

func commonPrefix(key, prefix, delimiter string) (string, bool) {
	if delimiter == "" {
		return "", false
	}
	before, _, found := strings.Cut(key[len(prefix):], delimiter)
	return prefix + before + delimiter, found
}

func (s *Service) keysAfter(ctx context.Context, loc Location, prefix, after string, limit int) ([]Object, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+columns+` FROM objects o
		WHERE o.organization_id = $1 AND o.bucket_id = $2 AND o.key > $3 AND o.key >= $4 AND o.key < $5
		ORDER BY o.key LIMIT $6`, loc.OrgID, loc.BucketID, after, prefix, prefix+highestRune, limit)
	if err != nil {
		return nil, fmt.Errorf("list objects: %w", err)
	}
	objects, err := pgx.CollectRows(rows, s.scanner(loc))
	if err != nil {
		return nil, fmt.Errorf("read objects: %w", err)
	}
	return objects, nil
}
