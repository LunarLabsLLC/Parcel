package audit

import (
	"context"
	"fmt"
	"maps"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
)

type Actor struct {
	Type string  `json:"type"`
	ID   *string `json:"id"`
	Name string  `json:"name"`
}

type Resource struct {
	Type string  `json:"type"`
	ID   *string `json:"id"`
	Name string  `json:"name"`
}

type Entry struct {
	Action    string
	OrgID     string
	ProjectID string
	Actor     *Actor
	Resource  Resource
	Metadata  map[string]any
}

type Event struct {
	ID        string         `json:"id"`
	Action    string         `json:"action"`
	Actor     Actor          `json:"actor"`
	Resource  Resource       `json:"resource"`
	ProjectID *string        `json:"project_id"`
	Metadata  map[string]any `json:"metadata"`
	IP        *string        `json:"ip"`
	UserAgent string         `json:"user_agent"`
	RequestID string         `json:"request_id"`
	CreatedAt time.Time      `json:"created_at"`
}

type signedURLKey struct{}

func WithSignedURL(ctx context.Context, signer *authz.APIKeyPrincipal) context.Context {
	return context.WithValue(ctx, signedURLKey{}, signer)
}

func ActorFrom(ctx context.Context) Actor {
	if _, signed := ctx.Value(signedURLKey{}).(*authz.APIKeyPrincipal); signed {
		return Actor{Type: "signed_url", Name: "Signed URL"}
	}
	p, ok := authz.PrincipalFrom(ctx)
	switch {
	case !ok:
		return Actor{Type: "system", Name: "Parcel"}
	case p.ServiceAccountID != "":
		return Actor{Type: "service_account", ID: &p.ServiceAccountID, Name: p.ServiceAccountName}
	case p.APIKey != nil && p.APIKey.S3:
		return Actor{Type: "s3_key", ID: &p.APIKey.ID, Name: p.APIKey.Name}
	case p.APIKey != nil:
		return Actor{Type: "api_key", ID: &p.APIKey.ID, Name: p.APIKey.Name}
	default:
		return Actor{Type: "user", ID: &p.UserID, Name: p.UserName}
	}
}

type UsedKey struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Prefix *string `json:"prefix"`
	Owner  *string `json:"owner"`
}

func KeyFrom(ctx context.Context) *UsedKey {
	p, _ := authz.PrincipalFrom(ctx)
	key, signed := ctx.Value(signedURLKey{}).(*authz.APIKeyPrincipal)
	if !signed {
		key = p.APIKey
	}
	if key == nil {
		return nil
	}
	used := &UsedKey{ID: key.ID, Name: key.Name, Prefix: &key.PublicID}
	if owner := p.UserName + p.ServiceAccountName; owner != "" {
		used.Owner = &owner
	}
	return used
}

func Record(ctx context.Context, tx pgx.Tx, e Entry) error {
	actor := ActorFrom(ctx)
	if e.Actor != nil {
		actor = *e.Actor
	}
	metadata := map[string]any{}
	maps.Copy(metadata, e.Metadata)
	if p, _ := authz.PrincipalFrom(ctx); actor.Type == "service_account" && p.APIKey != nil {
		metadata["used_key"] = map[string]any{"id": p.APIKey.ID, "name": p.APIKey.Name}
	}
	if signer, _ := ctx.Value(signedURLKey{}).(*authz.APIKeyPrincipal); actor.Type == "signed_url" && signer != nil {
		metadata["used_key"] = map[string]any{"id": signer.ID, "name": signer.Name, "prefix": signer.PublicID}
	}
	info := reqctx.From(ctx)
	_, err := tx.Exec(ctx, `
		INSERT INTO audit_events (
			organization_id, project_id, action, actor_type, actor_id, actor_name,
			resource_type, resource_id, resource_name, metadata, ip, user_agent, request_id
		) VALUES (nullif($1, '')::uuid, nullif($2, '')::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		e.OrgID, e.ProjectID, e.Action, actor.Type, actor.ID, actor.Name,
		e.Resource.Type, e.Resource.ID, e.Resource.Name, metadata, info.IP(), info.UserAgent, info.RequestID)
	if err != nil {
		return fmt.Errorf("record audit event %s: %w", e.Action, err)
	}
	return nil
}

func TellOwner(ctx context.Context, tx pgx.Tx, action string, orgID, projectID string, resource Resource, metadata map[string]any) error {
	return Record(reqctx.With(ctx, reqctx.Info{}), tx, Entry{
		Action: action, OrgID: orgID, ProjectID: projectID, Resource: resource, Metadata: metadata,
		Actor: &Actor{Type: "system", Name: "Instance operator"},
	})
}

type Filter struct {
	Action       string     `json:"action,omitempty"`
	ActionPrefix string     `json:"action_prefix,omitempty"`
	ActorID      string     `json:"actor_id,omitempty"`
	ProjectID    string     `json:"project_id,omitempty"`
	ResourceType string     `json:"resource_type,omitempty"`
	ResourceID   string     `json:"resource_id,omitempty"`
	Since        *time.Time `json:"since,omitempty"`
	Until        *time.Time `json:"until,omitempty"`
}

const columns = `id::text, action, actor_type, actor_id::text, actor_name, resource_type, resource_id::text, resource_name,
	project_id::text, metadata, ip, user_agent, request_id, created_at`

func scanEvent(row pgx.CollectableRow) (Event, error) {
	var e Event
	var ip *netip.Addr
	err := row.Scan(&e.ID, &e.Action, &e.Actor.Type, &e.Actor.ID, &e.Actor.Name, &e.Resource.Type, &e.Resource.ID,
		&e.Resource.Name, &e.ProjectID, &e.Metadata, &ip, &e.UserAgent, &e.RequestID, &e.CreatedAt)
	if ip != nil {
		text := ip.String()
		e.IP = &text
	}
	return e, err
}

func About(ctx context.Context, db database.Querier, resourceType, resourceID string, limit int, actions ...string) ([]Event, error) {
	rows, err := db.Query(ctx, `
		SELECT `+columns+` FROM audit_events
		WHERE resource_id = $1 AND resource_type = $2 AND ($3::text[] IS NULL OR action = ANY ($3))
		ORDER BY created_at DESC, id DESC LIMIT $4`, resourceID, resourceType, actions, limit)
	if err != nil {
		return nil, fmt.Errorf("list audit events about %s: %w", resourceType, err)
	}
	events, err := pgx.CollectRows(rows, scanEvent)
	if err != nil {
		return nil, fmt.Errorf("read audit events about %s: %w", resourceType, err)
	}
	return events, nil
}

const matching = `
		AND ($2 = '' OR action = $2)
		AND ($3 = '' OR actor_id = nullif($3, '')::uuid)
		AND ($4 = '' OR resource_type = $4)
		AND ($5::timestamptz IS NULL OR created_at >= $5)
		AND ($6::timestamptz IS NULL OR created_at < $6)
		AND ($7::timestamptz IS NULL OR (created_at, id) < ($7, $8::uuid))
		AND ($9 = '' OR project_id = nullif($9, '')::uuid)
		AND ($10 = '' OR resource_id = nullif($10, '')::uuid)
		AND starts_with(action, $11)
	ORDER BY organization_id, created_at DESC, id DESC LIMIT $1`

func List(ctx context.Context, db database.Querier, orgID string, f Filter, page paging.Page) (paging.List[Event], error) {
	const own = `WHERE organization_id = $12` + matching
	return search(ctx, db, `WHERE id IN (
			(SELECT id FROM audit_events `+own+`) UNION ALL (SELECT id FROM default_quota_events `+own+`)
		) ORDER BY created_at DESC, id DESC LIMIT $1`, f, page, orgID)
}

type InstanceEvents struct {
	paging.List[Event]
	Settings
}

var instanceLog = Resource{Type: "audit_log", Name: "Audit log of the instance"}

func ReadInstance(ctx context.Context, pool *pgxpool.Pool, f Filter, page paging.Page) (found InstanceEvents, err error) {
	err = database.InTx(ctx, pool, func(tx pgx.Tx) error {
		if found.List, err = search(ctx, tx, `WHERE organization_id IS NULL`+matching, f, page); err != nil {
			return err
		}
		if found.Settings, err = CurrentSettings(ctx, tx); err != nil {
			return err
		}
		read := map[string]any{"filters": f}
		if at, _, err := page.After(); err == nil && at.Valid {
			read["older_than"] = at.Time
		}
		return Record(ctx, tx, Entry{Action: "audit.read", Resource: instanceLog, Metadata: read})
	})
	return found, err
}

func search(ctx context.Context, db database.Querier, events string, f Filter, page paging.Page, scope ...any) (paging.List[Event], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[Event]{}, err
	}
	args := []any{page.Limit + 1, f.Action, f.ActorID, f.ResourceType, f.Since, f.Until, at, id, f.ProjectID, f.ResourceID, f.ActionPrefix}
	rows, err := db.Query(ctx, `SELECT `+columns+` FROM audit_events `+events, append(args, scope...)...)
	if err != nil {
		return paging.List[Event]{}, fmt.Errorf("list audit events: %w", err)
	}
	found, err := pgx.CollectRows(rows, scanEvent)
	if err != nil {
		return paging.List[Event]{}, fmt.Errorf("read audit events: %w", err)
	}
	return paging.Cut(found, page.Limit, func(e Event) paging.TimeCursor {
		return paging.TimeCursor{At: e.CreatedAt, ID: e.ID}
	}), nil
}
