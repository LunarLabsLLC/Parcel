package identity

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/twostep"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
)

const sessionsEnded = "account.sessions_end"

type Session struct {
	ID         string    `json:"id"`
	Current    bool      `json:"current"`
	IP         *string   `json:"ip"`
	UserAgent  string    `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type NewSession struct {
	Token     string
	ID        string
	ExpiresAt time.Time
}

var ErrNoSession = errors.New("session is missing or expired")

func (s *Service) startSession(ctx context.Context, tx pgx.Tx, userID string, by arrival) (NewSession, error) {
	if by.endsOthers {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM sessions WHERE user_id = $1 OR token_hash = $2 ORDER BY id FOR UPDATE`, userID, token.Hash(by.replaces)); err != nil {
			return NewSession{}, fmt.Errorf("lock sessions: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, token.Hash(by.replaces)); err != nil {
		return NewSession{}, fmt.Errorf("end replaced session: %w", err)
	}
	info := reqctx.From(ctx)
	created := NewSession{Token: token.New(), ExpiresAt: time.Now().Add(s.sessionTTL)}
	err := tx.QueryRow(ctx, `
		INSERT INTO sessions (token_hash, user_id, ip, user_agent, expires_at, provider_id, authenticated_at, second_step, second_step_method_ids)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, array_remove(ARRAY[$9::uuid], NULL)) RETURNING id::text`,
		token.Hash(created.Token), userID, info.IP(), info.UserAgent, created.ExpiresAt, by.providerID, by.authenticatedAt, by.secondStep, by.methodID).Scan(&created.ID)
	if err != nil {
		return NewSession{}, fmt.Errorf("start session: %w", err)
	}
	return created, nil
}

func (s *Service) liveSession(ctx context.Context, condition string, value any) (p authz.Principal, lastSeen time.Time, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT s.id::text, coalesce(s.authenticated_at, s.created_at), u.id::text, u.name, u.instance_admin, s.last_seen_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.expires_at > now() AND s.last_seen_at > $2 AND u.disabled_at IS NULL AND `+condition,
		value, time.Now().Add(-authz.IdleTimeout)).Scan(&p.SessionID, &p.SignedInAt, &p.UserID, &p.UserName, &p.InstanceAdmin, &lastSeen)
	if errors.Is(err, pgx.ErrNoRows) {
		return authz.Principal{}, time.Time{}, ErrNoSession
	}
	if err != nil {
		return authz.Principal{}, time.Time{}, fmt.Errorf("read session: %w", err)
	}
	return p, lastSeen, nil
}

func (s *Service) SessionPrincipal(ctx context.Context, sessionID string) (authz.Principal, error) {
	p, _, err := s.liveSession(ctx, "s.id = $1", sessionID)
	return p, err
}

func (s *Service) Authenticate(ctx context.Context, sessionToken string) (authz.Principal, error) {
	p, lastSeen, err := s.liveSession(ctx, "s.token_hash = $1", token.Hash(sessionToken))
	if err != nil {
		return authz.Principal{}, err
	}
	if time.Since(lastSeen) > time.Minute {
		if _, err := s.pool.Exec(ctx, `UPDATE sessions SET last_seen_at = now() WHERE id = $1`, p.SessionID); err != nil {
			return authz.Principal{}, fmt.Errorf("touch session: %w", err)
		}
	}
	return p, nil
}

func (s *Service) Sessions(ctx context.Context, userID, currentID string) (paging.List[Session], error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, id = $2, ip, user_agent, created_at, last_seen_at, expires_at
		FROM sessions WHERE user_id = $1 AND expires_at > now() AND last_seen_at > $3
		ORDER BY created_at DESC, id DESC`, userID, currentID, time.Now().Add(-authz.IdleTimeout))
	if err != nil {
		return paging.List[Session]{}, fmt.Errorf("list sessions: %w", err)
	}
	sessions, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Session, error) {
		var session Session
		var ip *netip.Addr
		err := row.Scan(&session.ID, &session.Current, &ip, &session.UserAgent, &session.CreatedAt, &session.LastSeenAt, &session.ExpiresAt)
		if ip != nil {
			text := ip.String()
			session.IP = &text
		}
		return session, err
	})
	return paging.Whole(sessions), err
}

func (s *Service) EndSession(ctx context.Context, userID, sessionID string) error {
	ended, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND id = $2`, userID, sessionID)
	if err != nil {
		return fmt.Errorf("end session: %w", err)
	}
	if ended.RowsAffected() == 0 {
		return problem.NotFound("session")
	}
	return nil
}

func (s *Service) EndOtherSessions(ctx context.Context, principal authz.Principal) (ended int64, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := twostep.LockOwn(ctx, tx, principal)
		if err != nil {
			return err
		}
		if ended, err = account.EndSessions(ctx, tx, principal.SessionID, nil); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sign_in_attempts WHERE user_id = $1 AND NOT ends_other_sessions`, account.ID); err != nil {
			return fmt.Errorf("end sign-in attempts: %w", err)
		}
		return account.Record(ctx, tx, sessionsEnded, map[string]any{"ended_sessions": ended})
	})
	return ended, err
}

func (s *Service) EndAccountSessions(ctx context.Context, accountID string) (ended int64, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := twostep.Lock(ctx, tx, accountID)
		if err != nil {
			return err
		}
		if ended, err = account.EndSessions(ctx, tx, "", nil); err != nil {
			return err
		}
		if err := account.EndSignIns(ctx, tx); err != nil {
			return err
		}
		return account.Record(ctx, tx, twostep.SessionsRevoked, map[string]any{"ended_sessions": ended})
	})
	return ended, err
}

func endOthersAtSignIn(ctx context.Context, tx pgx.Tx, user User, session NewSession) error {
	account := twostep.Account{ID: user.ID}
	ended, err := account.EndSessions(ctx, tx, session.ID, nil)
	if err != nil {
		return err
	}
	if err := account.EndSignIns(ctx, tx); err != nil {
		return err
	}
	return recordAccount(ctx, tx, sessionsEnded, user, map[string]any{"ended_sessions": ended, "at_sign_in": true})
}

func (s *Service) DeleteExpired(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		DELETE FROM sessions WHERE id IN (SELECT id FROM sessions WHERE expires_at < now() OR last_seen_at < $1 FOR UPDATE SKIP LOCKED)`,
		time.Now().Add(-authz.IdleTimeout))
	if err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM sign_in_attempts WHERE expires_at < now()`); err != nil {
		return fmt.Errorf("delete expired sign-in attempts: %w", err)
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM sign_in_method_setups WHERE expires_at < now()`); err != nil {
		return fmt.Errorf("delete expired set-ups: %w", err)
	}
	if err := s.organizations.DeleteExpiredInstanceInvitations(ctx); err != nil {
		return err
	}
	return s.expireRecoveryLinks(ctx)
}
