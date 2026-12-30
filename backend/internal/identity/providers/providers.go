package providers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/sealing"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const (
	KindOIDC   = "oidc"
	KindGoogle = "google"

	googleIssuer = "https://accounts.google.com"
)

var SealedSecrets = sealing.Column{Table: "identity_providers", Owner: "id", Sealed: "sealed_client_secret"}

type Provider struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Issuer      string `json:"issuer"`
	ClientID    string `json:"client_id"`
	Enabled     bool   `json:"enabled"`
	RedirectURL string `json:"redirect_url"`

	RequiresAuthTime bool `json:"requires_auth_time"`

	Accounts      int64      `json:"accounts"`
	OnlyWayIn     int64      `json:"accounts_without_another_way"`
	LastSignInAt  *time.Time `json:"last_sign_in_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	sealedSecrets []byte
}

type Button struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Connection struct {
	Kind         string
	Issuer       string
	ClientID     string
	ClientSecret string
}

type NewProvider struct {
	ID   string
	Name string
	Connection
}

type Change struct {
	Name         *string
	ClientID     *string
	ClientSecret *string
	Enabled      *bool
}

type Store struct {
	pool        *pgxpool.Pool
	vault       *sealing.Vault
	client      *openid.Client
	publicURL   string
	passkeyHost string
	log         *slog.Logger
}

func New(pool *pgxpool.Pool, vault *sealing.Vault, client *openid.Client, publicURL, passkeyHost string, log *slog.Logger) *Store {
	return &Store{pool: pool, vault: vault, client: client, publicURL: publicURL, passkeyHost: passkeyHost, log: log}
}

func (s *Store) RedirectURL(id string) string {
	return s.publicURL + "/api/v1/auth/providers/" + id + "/callback"
}

const columns = `p.id::text, p.kind, p.name, p.issuer, p.client_id, p.enabled, p.states_auth_time, p.created_at, p.updated_at, p.sealed_client_secret,
	(SELECT count(*) FROM user_identities i WHERE i.provider_id = p.id),
	(SELECT count(*) FROM user_identities i WHERE i.provider_id = p.id AND NOT can_sign_in_without(i.user_id, p.id, $1)),
	(SELECT max(i.last_used_at) FROM user_identities i WHERE i.provider_id = p.id)`

func (s *Store) read(ctx context.Context, db database.Querier, where string, args ...any) ([]Provider, error) {
	rows, err := db.Query(ctx, `SELECT `+columns+` FROM identity_providers p `+where, append([]any{s.passkeyHost}, args...)...)
	if err != nil {
		return nil, fmt.Errorf("read identity providers: %w", err)
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Provider, error) {
		var p Provider
		err := row.Scan(&p.ID, &p.Kind, &p.Name, &p.Issuer, &p.ClientID, &p.Enabled, &p.RequiresAuthTime, &p.CreatedAt, &p.UpdatedAt, &p.sealedSecrets,
			&p.Accounts, &p.OnlyWayIn, &p.LastSignInAt)
		p.RedirectURL = s.RedirectURL(p.ID)
		return p, err
	})
	if err != nil {
		return nil, fmt.Errorf("read identity providers: %w", err)
	}
	return found, nil
}

func (s *Store) one(ctx context.Context, db database.Querier, where, id string) (Provider, error) {
	if !validate.UUID(id) {
		return Provider{}, NotFound()
	}
	found, err := s.read(ctx, db, where, id)
	if err == nil && len(found) == 0 {
		err = NotFound()
	}
	if err != nil {
		return Provider{}, err
	}
	return found[0], nil
}

func NotFound() error {
	return problem.NotFound("sign-in provider")
}

func (s *Store) List(ctx context.Context) ([]Provider, error) {
	return s.read(ctx, s.pool, `ORDER BY p.created_at, p.id`)
}

func (s *Store) Get(ctx context.Context, id string) (Provider, error) {
	return s.one(ctx, s.pool, `WHERE p.id = $2`, id)
}

func (s *Store) Buttons(ctx context.Context) ([]Button, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text, name FROM identity_providers WHERE enabled ORDER BY created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("list sign-in buttons: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Button])
}

func (s *Store) Open(ctx context.Context, id string) (Provider, openid.Provider, error) {
	p, err := s.one(ctx, s.pool, `WHERE p.id = $2 AND p.enabled`, id)
	if err != nil {
		return p, openid.Provider{}, err
	}
	opened, err := s.open(p)
	return p, opened, err
}

func KeepOpen(ctx context.Context, tx pgx.Tx, id string) error {
	held, err := tx.Exec(ctx, `SELECT 1 FROM identity_providers WHERE id = $1 AND enabled FOR SHARE`, id)
	if err != nil {
		return fmt.Errorf("lock identity provider: %w", err)
	}
	if held.RowsAffected() == 0 {
		return NotFound()
	}
	return nil
}

func (s *Store) CheckedAt(ctx context.Context, id string, stated *time.Time) (*time.Time, error) {
	if stated != nil {
		first, err := s.pool.Exec(ctx, `UPDATE identity_providers SET states_auth_time = true WHERE id = $1 AND NOT states_auth_time`, id)
		if err != nil {
			return nil, fmt.Errorf("remember that the provider states auth_time: %w", err)
		}
		if first.RowsAffected() > 0 {
			s.log.InfoContext(ctx, "a sign-in provider sends auth_time and has to send it from now on", "request_id", reqctx.From(ctx).RequestID, "provider_id", id)
		}
		return stated, nil
	}
	var leftOut bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM identity_providers WHERE id = $1 AND states_auth_time)`, id).Scan(&leftOut)
	if err != nil {
		return nil, fmt.Errorf("check whether the provider states auth_time: %w", err)
	}
	if !leftOut {
		return nil, nil
	}
	longAgo := time.Unix(0, 0)
	return &longAgo, nil
}

func (s *Store) open(p Provider) (openid.Provider, error) {
	secret, err := s.vault.Open(p.ID, p.sealedSecrets)
	if err != nil {
		return openid.Provider{}, fmt.Errorf("open the client secret of identity provider %s: %w", p.ID, err)
	}
	return openid.Provider{Issuer: p.Issuer, ClientID: p.ClientID, ClientSecret: secret, RedirectURL: p.RedirectURL}, nil
}

const (
	maxClientID     = 255
	maxClientSecret = 1024
)

var printable = regexp.MustCompile(`^[\x21-\x7e]+$`)

func checkPrintable(fields *validate.Fields, name, value string, longest int) {
	if len(value) > longest || !printable.MatchString(value) {
		fields.Add(name, fmt.Sprintf("must have 1 to %d printable characters without spaces", longest))
	}
}

func (s *Store) checkConnection(fields *validate.Fields, in *Connection) {
	switch in.Kind {
	case KindOIDC:
		if !s.client.ValidIssuer(in.Issuer) {
			fields.Add("issuer", "must be the https address of the provider, without a query")
		}
	case KindGoogle:
		if in.Issuer != "" && in.Issuer != googleIssuer {
			fields.Add("issuer", "is fixed for Google")
		}
		in.Issuer = googleIssuer
	default:
		fields.Add("kind", "must be oidc or google")
	}
	checkPrintable(fields, "client_id", in.ClientID, maxClientID)
	checkPrintable(fields, "client_secret", in.ClientSecret, maxClientSecret)
}

func (s *Store) Create(ctx context.Context, in NewProvider) (Provider, error) {
	var fields validate.Fields
	in.Name = fields.Name("name", in.Name)
	if in.ID = strings.ToLower(in.ID); !validate.UUID(in.ID) {
		fields.Add("id", "must be the ID of new_provider")
	}
	s.checkConnection(&fields, &in.Connection)
	if err := fields.Err(); err != nil {
		return Provider{}, err
	}
	var created Provider
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO identity_providers (id, kind, name, issuer, client_id, sealed_client_secret) VALUES ($1, $2, $3, $4, $5, $6)`,
			in.ID, in.Kind, in.Name, in.Issuer, in.ClientID, s.vault.Seal(in.ID, in.ClientSecret))
		if err != nil {
			return fmt.Errorf("add identity provider: %w", err)
		}
		if created, err = s.one(ctx, tx, `WHERE p.id = $2`, in.ID); err != nil {
			return err
		}
		return record(ctx, tx, "identity_provider.create", created, map[string]any{"kind": in.Kind, "issuer": in.Issuer, "client_id": in.ClientID})
	})
	if constraint, taken := database.UniqueViolation(err); taken {
		if constraint == "identity_providers_issuer_key" {
			return Provider{}, problem.Conflict("provider_exists", "A sign-in provider with this issuer already exists.")
		}
		return Provider{}, problem.Conflict("provider_id_used", "This ID was already used. Read the authentication settings again for a new one.")
	}
	return created, err
}

func (s *Store) Update(ctx context.Context, id string, change Change) (Provider, error) {
	var fields validate.Fields
	if change.Name != nil {
		*change.Name = fields.Name("name", *change.Name)
	}
	if change.ClientID != nil {
		checkPrintable(&fields, "client_id", *change.ClientID, maxClientID)
	}
	if change.ClientSecret != nil {
		checkPrintable(&fields, "client_secret", *change.ClientSecret, maxClientSecret)
	}
	if err := fields.Err(); err != nil {
		return Provider{}, err
	}
	var after Provider
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		before, err := s.one(ctx, tx, `WHERE p.id = $2 FOR UPDATE`, id)
		if err != nil {
			return err
		}
		if before.Enabled && change.Enabled != nil && !*change.Enabled {
			if err := s.closeProvider(ctx, tx, id); err != nil {
				return err
			}
		}
		var sealed []byte
		if change.ClientSecret != nil {
			sealed = s.vault.Seal(before.ID, *change.ClientSecret)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE identity_providers SET name = coalesce($2, name), client_id = coalesce($3, client_id),
				sealed_client_secret = coalesce($4, sealed_client_secret), enabled = coalesce($5, enabled), updated_at = now()
			WHERE id = $1`, id, change.Name, change.ClientID, sealed, change.Enabled); err != nil {
			return fmt.Errorf("change identity provider: %w", err)
		}
		if after, err = s.one(ctx, tx, `WHERE p.id = $2`, id); err != nil {
			return err
		}
		return record(ctx, tx, "identity_provider.update", after, map[string]any{
			"before": described(before), "after": described(after), "client_secret_changed": sealed != nil,
		})
	})
	return after, err
}

func described(p Provider) map[string]any {
	return map[string]any{"name": p.Name, "client_id": p.ClientID, "enabled": p.Enabled}
}

func (s *Store) Delete(ctx context.Context, id string) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		p, err := s.one(ctx, tx, `WHERE p.id = $2 FOR UPDATE`, id)
		if err != nil {
			return err
		}
		if err := s.closeProvider(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM identity_providers WHERE id = $1`, id); err != nil {
			return fmt.Errorf("remove identity provider: %w", err)
		}
		return record(ctx, tx, "identity_provider.delete", p, map[string]any{"issuer": p.Issuer, "accounts": p.Accounts})
	})
}

func (s *Store) closeProvider(ctx context.Context, tx pgx.Tx, id string) error {
	principal, ok := authz.PrincipalFrom(ctx)
	if !ok {
		return errors.New("nobody is signed in")
	}
	if _, err := tx.Exec(ctx, `
		SELECT 1 FROM users WHERE id = $1 OR id IN (SELECT user_id FROM sessions WHERE provider_id = $2)
		ORDER BY id FOR NO KEY UPDATE`, principal.UserID, id); err != nil {
		return fmt.Errorf("lock accounts: %w", err)
	}
	var alternative bool
	if err := tx.QueryRow(ctx, `SELECT can_sign_in_without($1, $2, $3)`, principal.UserID, id, s.passkeyHost).Scan(&alternative); err != nil {
		return fmt.Errorf("check for another way to sign in: %w", err)
	}
	if !alternative {
		return OnlyWayIn()
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE provider_id = $1 AND id <> $2`, id, principal.SessionID); err != nil {
		return fmt.Errorf("end sessions of the provider: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sign_in_attempts WHERE provider_id = $1`, id); err != nil {
		return fmt.Errorf("end sign-in attempts at the provider: %w", err)
	}
	return nil
}

func OnlyWayIn() error {
	return problem.Conflict("last_sign_in_method", "This is your only way to sign in. Add another one first.")
}

func (s *Store) Test(ctx context.Context, in Connection) ([]openid.Check, error) {
	var fields validate.Fields
	s.checkConnection(&fields, &in)
	if err := fields.Err(); err != nil {
		return nil, err
	}
	return s.test(ctx, Provider{Name: in.Issuer}, openid.Provider{Issuer: in.Issuer, ClientID: in.ClientID, ClientSecret: in.ClientSecret, RedirectURL: s.publicURL})
}

func (s *Store) TestSaved(ctx context.Context, id string) ([]openid.Check, error) {
	p, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	opened, err := s.open(p)
	if err != nil {
		return nil, err
	}
	return s.test(ctx, p, opened)
}

func (s *Store) test(ctx context.Context, p Provider, opened openid.Provider) ([]openid.Check, error) {
	checks, result := s.client.Test(ctx, opened), "passed"
	for _, check := range checks {
		if check.Reason != nil {
			result = *check.Reason
		}
	}
	ctx = context.WithoutCancel(ctx)
	return checks, database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		return record(ctx, tx, "identity_provider.test", p, map[string]any{"issuer": opened.Issuer, "client_id": opened.ClientID, "result": result})
	})
}

func record(ctx context.Context, tx pgx.Tx, action string, p Provider, metadata map[string]any) error {
	resource := audit.Resource{Type: "identity_provider", Name: p.Name}
	if p.ID != "" {
		resource.ID = &p.ID
	}
	return audit.Record(ctx, tx, audit.Entry{Action: action, Resource: resource, Metadata: metadata})
}
