package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/passkeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/twostep"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
)

type SecondStep struct {
	Methods []string `json:"methods"`
}

type TwoStepSignIn struct {
	On bool `json:"on"`
	twostep.Status
	Passkeys []passkeys.Passkey `json:"passkeys"`
}

func (s *Service) TwoStepSignIn(ctx context.Context, principal authz.Principal) (TwoStepSignIn, error) {
	status, err := s.twoStep.Status(ctx, principal)
	if err != nil {
		return TwoStepSignIn{}, err
	}
	held, err := s.passkeys.List(ctx, principal.UserID)
	if err != nil {
		return TwoStepSignIn{}, err
	}
	mayTurnOff, several, usable := len(status.RequiredBy) == 0, len(held) > 1, 0
	for _, p := range held {
		if p.Usable {
			usable++
		}
	}
	if status.App != nil {
		status.App.CanRemove = mayTurnOff || len(held) > 0
	}
	for i, p := range held {
		another := usable > 1 || usable == 1 && !p.Usable
		held[i].CanRemove = (another || status.OtherWayIn) && (several || status.App != nil || mayTurnOff)
	}
	return TwoStepSignIn{On: status.App != nil || len(held) > 0, Status: status, Passkeys: held}, nil
}

func (s *Service) Passkey(ctx context.Context, principal authz.Principal, passkeyID string) (passkeys.Passkey, error) {
	all, err := s.TwoStepSignIn(ctx, principal)
	if err != nil {
		return passkeys.Passkey{}, err
	}
	for _, p := range all.Passkeys {
		if p.ID == passkeyID {
			return p, nil
		}
	}
	return passkeys.Passkey{}, problem.NotFound("passkey")
}

func awaitSecondStep(ctx context.Context, tx pgx.Tx, userID string, by arrival) (NewAttempt, error) {
	next, providerID := newAttempt(), by.providerID
	var subject, email *string
	if by.connects != nil {
		providerID, subject, email = &by.connects.providerID, &by.connects.subject, &by.connects.email
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO sign_in_attempts (token_hash, stage, method, user_id, provider_id, subject, email, invitation_hash, ends_other_sessions, expires_at, authenticated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		token.Hash(next.Token), stepSecondStep, by.method, userID, providerID, subject, email, by.invitation, by.endsOthers, next.ExpiresAt, by.authenticatedAt)
	if err != nil {
		return NewAttempt{}, fmt.Errorf("wait for the second step: %w", err)
	}
	return next, nil
}

func (s *Service) FinishWithCode(ctx context.Context, attemptSecret, method, code, replacedSession string) (SignIn, error) {
	a, err := readAttempt(ctx, s.pool, attemptSecret, "", stepSecondStep)
	if err != nil {
		return SignIn{}, err
	}
	methodID, err := s.twoStep.Check(ctx, *a.userID, method, code)
	if err != nil {
		return SignIn{}, err
	}
	return s.finish(ctx, attemptSecret, *a.userID, arrival{secondStep: &method, methodID: methodID, replaces: replacedSession})
}

func (s *Service) finish(ctx context.Context, attemptSecret, userID string, proved arrival) (in SignIn, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		a, by, err := s.useAttempt(ctx, tx, attemptSecret, &userID, proved.endsOthers, stepSecondStep, stagePasskey)
		if err != nil {
			return err
		}
		by.method, by.secondStep, by.methodID, by.replaces = methodPasskey, proved.secondStep, proved.methodID, proved.replaces
		if a.method != nil {
			by.method = *a.method
		}
		if by.method == methodProvider {
			by.providerID, by.providerName = a.providerID, *a.providerName
		}
		in, err = s.signIn(ctx, tx, userID, by)
		return err
	})
	return in, err
}

func (s *Service) StartPasskeySignIn(ctx context.Context) (options any, started NewAttempt, err error) {
	options, ceremony, err := s.passkeys.Challenge(ctx, nil)
	if err != nil {
		return nil, NewAttempt{}, err
	}
	started = newAttempt()
	_, err = s.pool.Exec(ctx, `INSERT INTO sign_in_attempts (token_hash, stage, ceremony, expires_at) VALUES ($1, $2, $3, $4)`,
		token.Hash(started.Token), stagePasskey, ceremony, started.ExpiresAt)
	if err != nil {
		return nil, NewAttempt{}, fmt.Errorf("start passkey sign-in: %w", err)
	}
	return options, started, nil
}

func (s *Service) StartSecondStepWithPasskey(ctx context.Context, attemptSecret string) (options any, err error) {
	a, err := readAttempt(ctx, s.pool, attemptSecret, "", stepSecondStep)
	if err != nil {
		return nil, err
	}
	options, ceremony, err := s.passkeys.Challenge(ctx, a.userID)
	if err != nil {
		return nil, err
	}
	if _, err := s.pool.Exec(ctx, `UPDATE sign_in_attempts SET ceremony = $2 WHERE token_hash = $1`, token.Hash(attemptSecret), ceremony); err != nil {
		return nil, fmt.Errorf("keep passkey challenge: %w", err)
	}
	return options, nil
}

func (s *Service) FinishWithPasskey(ctx context.Context, attemptSecret string, credential json.RawMessage, endsOthers bool, replacedSession string) (SignIn, error) {
	answer, err := passkeys.Read(credential)
	if err != nil {
		return SignIn{}, err
	}
	var ceremony webauthn.SessionData
	err = s.pool.QueryRow(ctx, `
		WITH open AS (
			SELECT token_hash, ceremony FROM sign_in_attempts
			WHERE token_hash = $1 AND stage IN ('second_step', 'passkey') AND expires_at > now() AND ceremony IS NOT NULL FOR UPDATE
		)
		UPDATE sign_in_attempts a SET ceremony = NULL FROM open WHERE a.token_hash = open.token_hash RETURNING open.ceremony`,
		token.Hash(attemptSecret)).Scan(&ceremony)
	if errors.Is(err, pgx.ErrNoRows) {
		return SignIn{}, signInStopped()
	}
	if err != nil {
		return SignIn{}, fmt.Errorf("use passkey challenge: %w", err)
	}
	userID, passkeyID, err := s.passkeys.Verify(ctx, ceremony, answer)
	if err != nil {
		return SignIn{}, err
	}
	secondStep := twostep.Passkey
	return s.finish(ctx, attemptSecret, userID, arrival{secondStep: &secondStep, methodID: &passkeyID, endsOthers: endsOthers, replaces: replacedSession})
}
