package quotas

import (
	"context"
	"fmt"
	"slices"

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
		var notices []int32
		if err := tx.QueryRow(ctx, `SELECT team_bytes, team_objects, personal_bytes, personal_objects, notice_percents FROM quota_settings FOR UPDATE`).
			Scan(&before.Organization.Bytes, &before.Organization.Objects, &before.Personal.Bytes, &before.Personal.Objects, &notices); err != nil {
			return fmt.Errorf("read default quotas: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE quota_settings SET team_bytes = $1, team_objects = $2, personal_bytes = $3, personal_objects = $4, notice_percents = $5`,
			s.defaults.Organization.Bytes, s.defaults.Organization.Objects, s.defaults.Personal.Bytes, s.defaults.Personal.Objects, s.notices); err != nil {
			return fmt.Errorf("save default quotas: %w", err)
		}
		for _, setting := range []struct {
			kind     string
			changed  bool
			from, to any
		}{
			{"team", !before.Organization.Equal(s.defaults.Organization), before.Organization, s.defaults.Organization},
			{"personal", !before.Personal.Equal(s.defaults.Personal), before.Personal, s.defaults.Personal},
			{"notices", !slices.Equal(notices, s.notices), notices, s.notices},
		} {
			if !setting.changed {
				continue
			}
			if err := audit.Record(ctx, tx, audit.Entry{
				Action: "instance.quota_update", Resource: audit.Resource{Type: "instance", Name: "Default quotas"},
				Metadata: map[string]any{"kind": setting.kind, "from": setting.from, "to": setting.to},
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func MissingForOpenRegistration(ctx context.Context, db database.Querier) (missing []string, err error) {
	if err := db.QueryRow(ctx, `
		SELECT ARRAY(SELECT v.name FROM (VALUES ('PARCEL_ORGANIZATION_QUOTA_BYTES', team_bytes), ('PARCEL_ORGANIZATION_QUOTA_OBJECTS', team_objects)) v (name, quota)
			WHERE v.quota IS NULL ORDER BY v.name)
		FROM quota_settings`).Scan(&missing); err != nil {
		return nil, fmt.Errorf("read default quotas: %w", err)
	}
	return missing, nil
}
