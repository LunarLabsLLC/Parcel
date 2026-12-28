package passkeys

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/twostep"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const challengeLifetime = 5 * time.Minute

type Passkey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	Usable     bool       `json:"usable"`
	CanRemove  bool       `json:"can_remove"`
}

type Store struct {
	pool  *pgxpool.Pool
	host  string
	party *webauthn.WebAuthn
	log   *slog.Logger
}

func Host(publicURL *url.URL) string {
	host := publicURL.Hostname()
	secure := publicURL.Scheme == "https" || host == "localhost" || strings.HasSuffix(host, ".localhost")
	if !secure || protocol.ValidateRPID(host) != nil {
		return ""
	}
	return host
}

func New(pool *pgxpool.Pool, publicURL *url.URL, log *slog.Logger) (*Store, error) {
	s := &Store{pool: pool, log: log, host: Host(publicURL)}
	if s.host == "" {
		return s, nil
	}
	limit := webauthn.TimeoutConfig{Enforce: true, Timeout: challengeLifetime, TimeoutUVD: challengeLifetime}
	var err error
	s.party, err = webauthn.New(&webauthn.Config{
		RPID: s.host, RPDisplayName: "Parcel", RPOrigins: []string{publicURL.Scheme + "://" + publicURL.Host},
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey: protocol.ResidentKeyRequirementRequired, RequireResidentKey: protocol.ResidentKeyRequired(), UserVerification: protocol.VerificationRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{Login: limit, Registration: limit},
	})
	if err != nil {
		return nil, fmt.Errorf("set up passkeys for %s: %w", s.host, err)
	}
	return s, nil
}

func (s *Store) Available() bool { return s.party != nil }

func (s *Store) Host() string { return s.host }

func (s *Store) mustWork() error {
	if s.Available() {
		return nil
	}
	return problem.Conflict("passkeys_unavailable", "Passkeys need https and a host name in the address of this instance.")
}

type holder struct {
	id          uuid.UUID
	email, name string
	credentials []webauthn.Credential
}

func (h *holder) WebAuthnID() []byte                         { return h.id[:] }
func (h *holder) WebAuthnName() string                       { return h.email }
func (h *holder) WebAuthnDisplayName() string                { return h.name }
func (h *holder) WebAuthnCredentials() []webauthn.Credential { return h.credentials }

func (s *Store) holderOf(ctx context.Context, db database.Querier, userID string) (*holder, error) {
	var h holder
	if err := db.QueryRow(ctx, `SELECT id, email, name FROM users WHERE id = $1`, userID).Scan(&h.id, &h.email, &h.name); err != nil {
		return nil, fmt.Errorf("read the owner of a passkey: %w", err)
	}
	rows, err := db.Query(ctx, `
		SELECT credential_id, public_key, flags, sign_count, transports FROM passkeys WHERE user_id = $1 AND host = $2 ORDER BY created_at, id`, h.id, s.host)
	if err != nil {
		return nil, fmt.Errorf("read passkeys: %w", err)
	}
	h.credentials, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (webauthn.Credential, error) {
		var c webauthn.Credential
		var flags uint8
		err := row.Scan(&c.ID, &c.PublicKey, &flags, &c.Authenticator.SignCount, &c.Transport)
		c.Flags = webauthn.NewCredentialFlags(protocol.AuthenticatorFlags(flags))
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("read passkeys: %w", err)
	}
	return &h, nil
}

func (s *Store) List(ctx context.Context, userID string) ([]Passkey, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text, name, created_at, last_used_at, host = $2, false FROM passkeys WHERE user_id = $1 ORDER BY created_at, id`, userID, s.host)
	if err != nil {
		return nil, fmt.Errorf("list passkeys: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Passkey])
}

type Usage struct {
	Available    bool       `json:"available"`
	Accounts     int64      `json:"accounts"`
	LastSignInAt *time.Time `json:"last_sign_in_at"`
}

func (s *Store) Usage(ctx context.Context) (Usage, error) {
	usage := Usage{Available: s.Available()}
	err := s.pool.QueryRow(ctx, `SELECT count(DISTINCT user_id), max(last_used_at) FROM passkeys`).Scan(&usage.Accounts, &usage.LastSignInAt)
	if err != nil {
		return usage, fmt.Errorf("count passkeys: %w", err)
	}
	return usage, nil
}

func (s *Store) StartAdding(ctx context.Context, principal authz.Principal) (any, error) {
	if err := s.mustWork(); err != nil {
		return nil, err
	}
	owner, err := s.holderOf(ctx, s.pool, principal.UserID)
	if err != nil {
		return nil, err
	}
	held := make([]protocol.CredentialDescriptor, len(owner.credentials))
	for i := range owner.credentials {
		held[i] = owner.credentials[i].Descriptor()
	}
	creation, ceremony, err := s.party.BeginRegistration(owner, webauthn.WithExclusions(held))
	if err != nil {
		return nil, fmt.Errorf("begin to add a passkey: %w", err)
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO sign_in_method_setups (session_id, method, ceremony, expires_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (session_id, method) DO UPDATE SET ceremony = EXCLUDED.ceremony, expires_at = EXCLUDED.expires_at`,
		principal.SessionID, twostep.Passkey, ceremony, ceremony.Expires)
	if _, ended := database.ForeignKeyViolation(err); ended {
		return nil, authz.Unauthenticated()
	}
	if err != nil {
		return nil, fmt.Errorf("keep passkey challenge: %w", err)
	}
	return creation.Response, nil
}

type Added struct {
	ID string
	twostep.Added
}

func (s *Store) Add(ctx context.Context, principal authz.Principal, name string, answer json.RawMessage) (Added, error) {
	var fields validate.Fields
	name = fields.Name("name", name)
	if err := fields.Err(); err != nil {
		return Added{}, err
	}
	if err := s.mustWork(); err != nil {
		return Added{}, err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(answer)
	if err != nil {
		return Added{}, unreadable()
	}
	var ceremony webauthn.SessionData
	err = s.pool.QueryRow(ctx, `DELETE FROM sign_in_method_setups WHERE session_id = $1 AND method = $2 AND expires_at > now() RETURNING ceremony`,
		principal.SessionID, twostep.Passkey).Scan(&ceremony)
	if errors.Is(err, pgx.ErrNoRows) {
		return Added{}, twostep.SetupStopped()
	}
	if err != nil {
		return Added{}, fmt.Errorf("read passkey challenge: %w", err)
	}
	owner, err := s.holderOf(ctx, s.pool, principal.UserID)
	if err != nil {
		return Added{}, err
	}
	created, err := s.party.CreateCredential(owner, ceremony, parsed)
	if err != nil {
		s.log.WarnContext(ctx, "a new passkey was refused", "request_id", reqctx.From(ctx).RequestID, "user_id", principal.UserID, "error", err)
		return Added{}, problem.InvalidField("credential", "did not prove itself")
	}
	var added Added
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := twostep.LockOwn(ctx, tx, principal)
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO passkeys (user_id, host, credential_id, public_key, flags, sign_count, transports, name) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id::text`, account.ID, s.host, created.ID, created.PublicKey, uint8(created.Flags.ProtocolValue()), created.Authenticator.SignCount,
			append([]protocol.AuthenticatorTransport{}, created.Transport...), name).Scan(&added.ID)
		if err != nil {
			return fmt.Errorf("save passkey: %w", err)
		}
		if added.Added, err = account.MethodAdded(ctx, tx, principal, twostep.Passkey, added.ID); err != nil {
			return err
		}
		return account.Record(ctx, tx, "account.passkey_add", map[string]any{"name": name})
	})
	if _, taken := database.UniqueViolation(err); taken {
		return Added{}, problem.Conflict("passkey_exists", "This passkey is already on an account.")
	}
	return added, err
}

func (s *Store) Rename(ctx context.Context, userID, passkeyID, name string) error {
	var fields validate.Fields
	name = fields.Name("name", name)
	if err := fields.Err(); err != nil {
		return err
	}
	if !validate.UUID(passkeyID) {
		return problem.NotFound("passkey")
	}
	renamed, err := s.pool.Exec(ctx, `UPDATE passkeys SET name = $3 WHERE user_id = $1 AND id = $2`, userID, passkeyID, name)
	if err != nil {
		return fmt.Errorf("rename passkey: %w", err)
	}
	if renamed.RowsAffected() == 0 {
		return problem.NotFound("passkey")
	}
	return nil
}

func (s *Store) Remove(ctx context.Context, principal authz.Principal, passkeyID string) (removed twostep.Removed, err error) {
	if !validate.UUID(passkeyID) {
		return removed, problem.NotFound("passkey")
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := twostep.LockOwn(ctx, tx, principal)
		if err != nil {
			return err
		}
		var name string
		err = tx.QueryRow(ctx, `DELETE FROM passkeys WHERE user_id = $1 AND id = $2 RETURNING name`, account.ID, passkeyID).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return problem.NotFound("passkey")
		}
		if err != nil {
			return fmt.Errorf("remove passkey: %w", err)
		}
		if err := account.KeepsAWayIn(ctx, tx, s.host, "This is your only way to sign in. Add a password or another passkey first."); err != nil {
			return err
		}
		if removed, err = account.MethodRemoved(ctx, tx, principal, passkeyID); err != nil {
			return err
		}
		return account.Record(ctx, tx, "account.passkey_remove", map[string]any{"name": name})
	})
	return removed, err
}

func (s *Store) Challenge(ctx context.Context, userID *string) (options any, ceremony *webauthn.SessionData, err error) {
	if err := s.mustWork(); err != nil {
		return nil, nil, err
	}
	var assertion *protocol.CredentialAssertion
	if userID == nil {
		assertion, ceremony, err = s.party.BeginDiscoverableLogin()
	} else {
		owner, readErr := s.holderOf(ctx, s.pool, *userID)
		if readErr != nil {
			return nil, nil, readErr
		}
		if len(owner.credentials) == 0 {
			return nil, nil, problem.Conflict("passkeys_unavailable", "This account has no passkey.")
		}
		assertion, ceremony, err = s.party.BeginLogin(owner)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("begin a passkey sign-in: %w", err)
	}
	return assertion.Response, ceremony, nil
}

func Read(answer json.RawMessage) (*protocol.ParsedCredentialAssertionData, error) {
	parsed, err := protocol.ParseCredentialRequestResponseBytes(answer)
	if err != nil {
		return nil, unreadable()
	}
	return parsed, nil
}

func unreadable() error {
	return problem.InvalidField("credential", "is not the answer of a passkey")
}

func Refused() error {
	return problem.New(http.StatusUnauthorized, "passkey_refused", "That passkey did not work. Try again, or sign in another way.")
}

func (s *Store) Verify(ctx context.Context, ceremony webauthn.SessionData, answer *protocol.ParsedCredentialAssertionData) (userID, passkeyID string, err error) {
	if err := s.mustWork(); err != nil {
		return "", "", err
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT id::text, user_id::text FROM passkeys WHERE credential_id = $1 FOR UPDATE`, answer.RawID).Scan(&passkeyID, &userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return Refused()
		}
		if err != nil {
			return fmt.Errorf("find passkey: %w", err)
		}
		owner, err := s.holderOf(ctx, tx, userID)
		if err != nil {
			return err
		}
		var proved *webauthn.Credential
		if len(ceremony.UserID) == 0 {
			_, proved, err = s.party.ValidatePasskeyLogin(func(_, _ []byte) (webauthn.User, error) { return owner, nil }, ceremony, answer)
		} else {
			proved, err = s.party.ValidateLogin(owner, ceremony, answer)
		}
		if err == nil && proved.Authenticator.CloneWarning {
			err = errors.New("its counter did not advance, so it may have been copied")
		}
		if err != nil {
			s.log.WarnContext(ctx, "a passkey was refused", "request_id", reqctx.From(ctx).RequestID, "passkey_id", passkeyID, "error", err)
			return Refused()
		}
		_, err = tx.Exec(ctx, `UPDATE passkeys SET sign_count = $2, flags = $3, last_used_at = now() WHERE id = $1`,
			passkeyID, proved.Authenticator.SignCount, uint8(proved.Flags.ProtocolValue()))
		if err != nil {
			return fmt.Errorf("record the use of a passkey: %w", err)
		}
		return nil
	})
	return userID, passkeyID, err
}
