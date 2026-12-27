package database

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var embedded embed.FS

const migrationLock = 7230418851

func Migrate(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	migrations, err := fs.Sub(embedded, "migrations")
	if err != nil {
		return nil, err
	}
	return migrate(ctx, pool, migrations)
}

func migrate(ctx context.Context, pool *pgxpool.Pool, migrations fs.FS) ([]string, error) {
	names, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		return nil, err
	}
	var applied []string
	err = InTx(ctx, pool, func(tx pgx.Tx) error {
		applied = nil
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, migrationLock); err != nil {
			return fmt.Errorf("lock migrations: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			CREATE TABLE IF NOT EXISTS schema_migrations (
				name text PRIMARY KEY,
				checksum bytea NOT NULL,
				applied_at timestamptz NOT NULL DEFAULT now()
			)`); err != nil {
			return fmt.Errorf("create migration table: %w", err)
		}
		done, err := appliedMigrations(ctx, tx)
		if err != nil {
			return err
		}
		for _, name := range names {
			body, err := fs.ReadFile(migrations, name)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(body)
			if recorded, ok := done[name]; ok {
				if !bytes.Equal(recorded, sum[:]) {
					return fmt.Errorf("migration %s was changed after it was applied", name)
				}
				delete(done, name)
				continue
			}
			if _, err := tx.Exec(ctx, string(body)); err != nil {
				return fmt.Errorf("apply migration %s: %w", name, err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name, checksum) VALUES ($1, $2)`, name, sum[:]); err != nil {
				return fmt.Errorf("record migration %s: %w", name, err)
			}
			applied = append(applied, name)
		}
		for name := range done {
			return fmt.Errorf("database has migration %s, which this version of Parcel does not know; upgrade Parcel instead of downgrading", name)
		}
		return nil
	})
	return applied, err
}

func appliedMigrations(ctx context.Context, tx pgx.Tx) (map[string][]byte, error) {
	rows, err := tx.Query(ctx, `SELECT name, checksum FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("read applied migrations: %w", err)
	}
	done := map[string][]byte{}
	var name string
	var checksum []byte
	_, err = pgx.ForEachRow(rows, []any{&name, &checksum}, func() error {
		done[name] = bytes.Clone(checksum)
		return nil
	})
	return done, err
}
