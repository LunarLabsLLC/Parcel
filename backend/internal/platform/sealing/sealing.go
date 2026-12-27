package sealing

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/signing"
)

var ErrUnreadable = errors.New("sealed with a PARCEL_SECRET_KEY this server does not have")

type Vault struct {
	keys []cipher.AEAD
}

func New(secret, previous string) (*Vault, error) {
	derived, err := signing.DeriveKeys("parcel/sealed-credentials/v1", secret, previous)
	if err != nil {
		return nil, err
	}
	v := &Vault{}
	for _, key := range derived {
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		aead, err := cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			return nil, err
		}
		v.keys = append(v.keys, aead)
	}
	return v, nil
}

func (v *Vault) Seal(owner, secret string) []byte {
	return v.keys[0].Seal(nil, nil, []byte(secret), []byte(owner))
}

func (v *Vault) Open(owner string, sealed []byte) (string, error) {
	secret, _, err := v.open(owner, sealed)
	return secret, err
}

func (v *Vault) open(owner string, sealed []byte) (secret string, current bool, err error) {
	for i, key := range v.keys {
		if plain, err := key.Open(nil, nil, sealed, []byte(owner)); err == nil {
			return string(plain), i == 0, nil
		}
	}
	return "", false, ErrUnreadable
}

type Column struct {
	Table  string
	Owner  string
	Sealed string
}

func (v *Vault) Reseal(ctx context.Context, db database.Querier, c Column) (int, error) {
	if len(v.keys) == 1 {
		return 0, nil
	}
	rows, err := db.Query(ctx, fmt.Sprintf(`SELECT %[2]s::text, %[3]s FROM %[1]s WHERE %[3]s IS NOT NULL`, c.Table, c.Owner, c.Sealed))
	if err != nil {
		return 0, fmt.Errorf("read sealed credentials: %w", err)
	}
	type record struct {
		Owner  string
		Sealed []byte
	}
	records, err := pgx.CollectRows(rows, pgx.RowToStructByPos[record])
	if err != nil {
		return 0, fmt.Errorf("read sealed credentials: %w", err)
	}
	changed := 0
	for _, r := range records {
		secret, current, err := v.open(r.Owner, r.Sealed)
		if err != nil || current {
			continue
		}
		if _, err := db.Exec(ctx, fmt.Sprintf(`UPDATE %[1]s SET %[3]s = $2 WHERE %[2]s = $1 AND %[3]s = $3`, c.Table, c.Owner, c.Sealed),
			r.Owner, v.Seal(r.Owner, secret), r.Sealed); err != nil {
			return changed, fmt.Errorf("reseal credentials: %w", err)
		}
		changed++
	}
	return changed, nil
}
