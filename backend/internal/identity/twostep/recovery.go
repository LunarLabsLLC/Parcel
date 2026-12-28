package twostep

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
)

const (
	recoveryCodes     = 10
	recoveryCodeBytes = 10
)

var (
	alphabet = base32.NewEncoding("0123456789abcdefghjkmnpqrstvwxyz").WithPadding(base32.NoPadding)
	typed    = strings.NewReplacer(" ", "", "-", "", "o", "0", "i", "1", "l", "1")
)

func (a Account) newRecoveryCodes(ctx context.Context, tx pgx.Tx) ([]string, error) {
	codes, hashes := make([]string, recoveryCodes), make([][]byte, recoveryCodes)
	for i := range codes {
		raw := make([]byte, recoveryCodeBytes)
		rand.Read(raw)
		code := alphabet.EncodeToString(raw)
		codes[i], hashes[i] = strings.Join([]string{code[:4], code[4:8], code[8:12], code[12:]}, "-"), token.Hash(code)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id = $1`, a.ID); err != nil {
		return nil, fmt.Errorf("replace recovery codes: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO recovery_codes (user_id, code_hash) SELECT $1, unnest($2::bytea[])`, a.ID, hashes); err != nil {
		return nil, fmt.Errorf("save recovery codes: %w", err)
	}
	return codes, nil
}

func (s *Store) ReplaceRecoveryCodes(ctx context.Context, principal authz.Principal) (codes []string, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := LockOwn(ctx, tx, principal)
		if err != nil {
			return err
		}
		if !account.UsesIt {
			return off("Turn on two-step sign-in first.")
		}
		if codes, err = account.newRecoveryCodes(ctx, tx); err != nil {
			return err
		}
		return account.Record(ctx, tx, "account.recovery_codes_create", nil)
	})
	return codes, err
}

func (s *Store) useRecoveryCode(ctx context.Context, userID, code string) error {
	used, err := s.pool.Exec(ctx, `UPDATE recovery_codes SET used_at = now() WHERE user_id = $1 AND code_hash = $2 AND used_at IS NULL`,
		userID, token.Hash(typed.Replace(strings.ToLower(code))))
	if err != nil {
		return fmt.Errorf("use recovery code: %w", err)
	}
	if used.RowsAffected() == 0 {
		return InvalidCode()
	}
	return nil
}
