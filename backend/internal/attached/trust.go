package attached

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
)

type trust struct {
	Endpoints   []string `json:"endpoints"`
	OnlyTrusted bool     `json:"only_trusted"`
}

func (t trust) revision() (string, error) {
	raw, err := json.Marshal(t)
	if err != nil {
		return "", fmt.Errorf("encode trusted endpoints: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func (s *Service) applyTrust(ctx context.Context) error {
	after := trust{Endpoints: append([]string{}, s.cfg.TrustedEndpoints...), OnlyTrusted: s.cfg.OnlyTrusted}
	slices.Sort(after.Endpoints)
	after.Endpoints = slices.Compact(after.Endpoints)
	revision, err := after.revision()
	if err != nil {
		return err
	}
	var before trust
	changed := false
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT trusted_endpoints, only_trusted FROM attachment_settings FOR UPDATE`).Scan(&before.Endpoints, &before.OnlyTrusted); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE bucket_attachments SET trusted = endpoint = ANY ($1) WHERE trusted <> (endpoint = ANY ($1))`, after.Endpoints); err != nil {
			return err
		}
		if changed = !slices.Equal(before.Endpoints, after.Endpoints) || before.OnlyTrusted != after.OnlyTrusted; !changed {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE attachment_settings SET trusted_endpoints = $1, only_trusted = $2`, after.Endpoints, after.OnlyTrusted); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: "attachments.endpoints_update", Resource: audit.Resource{Type: "server_config", Name: "PARCEL_ATTACH_TRUSTED_ENDPOINTS"},
			Metadata: map[string]any{"revision": revision, "before": before, "after": after},
		})
	})
	if err != nil {
		return fmt.Errorf("apply trusted endpoints: %w", err)
	}
	if changed {
		s.log.InfoContext(ctx, "trusted endpoints changed", "revision", revision, "before", before, "after", after)
	}
	return nil
}
