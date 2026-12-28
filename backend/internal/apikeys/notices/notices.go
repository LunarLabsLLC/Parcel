package notices

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/access"
	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
)

const batch = 100

const next = `CASE
	WHEN k.expires_at - interval '14 days' > now() THEN k.expires_at - interval '14 days'
	WHEN k.expires_at - interval '3 days' > now() THEN k.expires_at - interval '3 days' END`

const working = `k.revoked_at IS NULL AND k.expires_at > now() AND sa.disabled_at IS NULL`

const columns = `id, name, organization_id, service_account_id, expires_at, revoked_at, noticed_at`

const noticed = `FROM (SELECT 'api_key' AS kind, ` + columns + ` FROM api_keys UNION ALL SELECT 's3_key', ` + columns + ` FROM s3_access_keys) k
	JOIN service_accounts sa ON sa.id = k.service_account_id
	JOIN memberships m ON m.organization_id = k.organization_id AND m.user_id = $2
	WHERE k.organization_id = $1 AND k.noticed_at IS NOT NULL AND ` + working

const seen = `coalesce(k.noticed_at <= m.key_notices_seen_at, false)`

type Ref struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Notice struct {
	Kind           string    `json:"kind"`
	Key            Ref       `json:"key"`
	ServiceAccount Ref       `json:"service_account"`
	ExpiresAt      time.Time `json:"expires_at"`
	NoticedAt      time.Time `json:"noticed_at"`
	Seen           bool      `json:"seen"`
}

type List struct {
	paging.List[Notice]
	Unseen int `json:"unseen"`
}

type Service struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func Plan(ctx context.Context, tx pgx.Tx, kind access.KeyKind, keyID string) error {
	if _, err := tx.Exec(ctx, `UPDATE `+string(kind)+` k SET noticed_at = NULL, next_notice_at = `+next+` WHERE k.id = $1`, keyID); err != nil {
		return fmt.Errorf("plan notices of key: %w", err)
	}
	return nil
}

func (s *Service) Give(ctx context.Context) error {
	for kind, name := range map[access.KeyKind]string{access.APIKeys: "api_key", access.S3Keys: "s3_key"} {
		for given := batch; given == batch; {
			err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
				var err error
				given, err = give(ctx, tx, string(kind), name)
				return err
			})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func give(ctx context.Context, tx pgx.Tx, table, kind string) (int, error) {
	rows, err := tx.Query(ctx, `
		WITH due AS (
			SELECT k.id, sa.name AS account FROM `+table+` k JOIN service_accounts sa ON sa.id = k.service_account_id
			WHERE k.next_notice_at <= now() AND `+working+`
			ORDER BY k.next_notice_at LIMIT $1 FOR UPDATE OF k SKIP LOCKED
		)
		UPDATE `+table+` k SET noticed_at = now(), next_notice_at = `+next+` FROM due WHERE k.id = due.id
		RETURNING k.organization_id::text, coalesce(k.project_id::text, ''), k.id::text, k.name, k.service_account_id::text, due.account, k.expires_at,
			CASE WHEN k.next_notice_at IS NULL THEN 3 ELSE 14 END`, batch)
	if err != nil {
		return 0, fmt.Errorf("find keys that end soon: %w", err)
	}
	entries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (audit.Entry, error) {
		e := audit.Entry{Action: kind + ".expires_soon", Resource: audit.Resource{Type: kind, ID: new(string)}}
		var account Ref
		var ends time.Time
		var days int
		err := row.Scan(&e.OrgID, &e.ProjectID, e.Resource.ID, &e.Resource.Name, &account.ID, &account.Name, &ends, &days)
		e.Metadata = map[string]any{"service_account": account, "expires_at": ends, "notice_days": days}
		return e, err
	})
	if err != nil {
		return 0, fmt.Errorf("note keys that end soon: %w", err)
	}
	for _, e := range entries {
		if err := audit.Record(ctx, tx, e); err != nil {
			return 0, err
		}
	}
	return len(entries), nil
}

func (s *Service) List(ctx context.Context, orgID, userID string, page paging.Page) (List, error) {
	at, id, err := page.After()
	if err != nil {
		return List{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT k.kind, k.id::text, k.name, sa.id::text, sa.name, k.expires_at, k.noticed_at, `+seen+` `+noticed+`
			AND ($3::timestamptz IS NULL OR (k.noticed_at, k.id) < ($3, $4::uuid))
		ORDER BY k.noticed_at DESC, k.id DESC LIMIT $5`, orgID, userID, at, id, page.Limit+1)
	if err != nil {
		return List{}, fmt.Errorf("list key notices: %w", err)
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Notice, error) {
		var n Notice
		return n, row.Scan(&n.Kind, &n.Key.ID, &n.Key.Name, &n.ServiceAccount.ID, &n.ServiceAccount.Name, &n.ExpiresAt, &n.NoticedAt, &n.Seen)
	})
	if err != nil {
		return List{}, fmt.Errorf("read key notices: %w", err)
	}
	out := List{List: paging.Cut(list, page.Limit, func(n Notice) paging.TimeCursor {
		return paging.TimeCursor{At: n.NoticedAt, ID: n.Key.ID}
	})}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) `+noticed+` AND NOT `+seen, orgID, userID).Scan(&out.Unseen); err != nil {
		return List{}, fmt.Errorf("count unseen key notices: %w", err)
	}
	return out, nil
}

func (s *Service) See(ctx context.Context, orgID, userID string, through time.Time) error {
	if _, err := s.pool.Exec(ctx, `
		UPDATE memberships SET key_notices_seen_at = greatest(key_notices_seen_at, least($3, now()))
		WHERE organization_id = $1 AND user_id = $2`, orgID, userID, through); err != nil {
		return fmt.Errorf("mark key notices as seen: %w", err)
	}
	return nil
}
