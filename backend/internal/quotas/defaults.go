package quotas

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
)

type Defaults struct {
	Organization Limits `json:"organization"`
	Personal     Limits `json:"personal"`
}

func FromConfig(q config.Quota) (l Limits) {
	if q.Bytes > 0 {
		l.Bytes = &q.Bytes
	}
	if q.Objects > 0 {
		l.Objects = &q.Objects
	}
	return l
}

func (s *Service) Start(ctx context.Context) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var before Defaults
		if err := tx.QueryRow(ctx, `SELECT team_bytes, team_objects, personal_bytes, personal_objects FROM quota_settings FOR UPDATE`).
			Scan(&before.Organization.Bytes, &before.Organization.Objects, &before.Personal.Bytes, &before.Personal.Objects); err != nil {
			return fmt.Errorf("read default quotas: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE quota_settings SET team_bytes = $1, team_objects = $2, personal_bytes = $3, personal_objects = $4`,
			s.defaults.Organization.Bytes, s.defaults.Organization.Objects, s.defaults.Personal.Bytes, s.defaults.Personal.Objects); err != nil {
			return fmt.Errorf("save default quotas: %w", err)
		}
		for _, of := range []struct {
			kind     string
			from, to Limits
		}{{"team", before.Organization, s.defaults.Organization}, {"personal", before.Personal, s.defaults.Personal}} {
			if of.from.Equal(of.to) {
				continue
			}
			if err := audit.Record(ctx, tx, audit.Entry{
				Action: "instance.quota_update", Resource: audit.Resource{Type: "instance", Name: "Default quotas"},
				Metadata: map[string]any{"kind": of.kind, "from": of.from, "to": of.to},
			}); err != nil {
				return err
			}
		}
		return nil
	})
}
