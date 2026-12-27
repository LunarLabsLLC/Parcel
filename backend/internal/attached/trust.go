package attached

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
)

const (
	trustLock       = 7230418854
	endpointsUpdate = "attachments.endpoints_update"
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
	before := trust{Endpoints: []string{}, OnlyTrusted: true}
	changed := false
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, trustLock); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE bucket_attachments SET trusted = endpoint = ANY ($1) WHERE trusted <> (endpoint = ANY ($1))`, after.Endpoints); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
			SELECT metadata->'after' FROM audit_events WHERE organization_id IS NULL AND action = $1
			ORDER BY created_at DESC, id DESC LIMIT 1`, endpointsUpdate).Scan(&before)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if changed = !slices.Equal(before.Endpoints, after.Endpoints) || before.OnlyTrusted != after.OnlyTrusted; !changed {
			return nil
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: endpointsUpdate, Resource: audit.Resource{Type: "server_config", Name: "PARCEL_ATTACH_TRUSTED_ENDPOINTS"},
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
