package database_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"golang.org/x/sync/errgroup"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database/databasetest"
)

func TestMigrateAppliesOnceUnderConcurrency(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	runs := make([][]string, 4)
	var group errgroup.Group
	for i := range runs {
		group.Go(func() (err error) {
			runs[i], err = database.Migrate(t.Context(), pool)
			return err
		})
	}
	if err := group.Wait(); err != nil {
		t.Fatal(err)
	}
	applied := 0
	for _, names := range runs {
		if len(names) > 0 {
			applied++
		}
	}
	if applied != 1 {
		t.Errorf("%d of %d concurrent starts applied migrations, want 1", applied, len(runs))
	}
}

func TestMigrateRefusesUnsafeHistory(t *testing.T) {
	t.Parallel()
	first := fstest.MapFS{"0001_a.sql": {Data: []byte("CREATE TABLE a (id int)")}}
	for name, tc := range map[string]struct {
		next fstest.MapFS
		want string
	}{
		"edited migration":  {fstest.MapFS{"0001_a.sql": {Data: []byte("CREATE TABLE a (id bigint)")}}, "was changed after it was applied"},
		"newer database":    {fstest.MapFS{}, "does not know"},
		"broken migration":  {fstest.MapFS{"0001_a.sql": first["0001_a.sql"], "0002_b.sql": {Data: []byte("CREATE TABLE b (id int); SELECT nope")}}, "apply migration 0002_b.sql"},
		"unchanged history": {first, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := databasetest.New(t)
			if _, err := database.MigrateFrom(t.Context(), pool, first); err != nil {
				t.Fatal(err)
			}
			_, err := database.MigrateFrom(t.Context(), pool, tc.next)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Errorf("error = %v, want %q", err, tc.want)
			}
			var leftover bool
			if err := pool.QueryRow(t.Context(), `SELECT to_regclass('b') IS NOT NULL`).Scan(&leftover); err != nil || leftover {
				t.Errorf("failed migration left table b behind: %v %v", leftover, err)
			}
		})
	}
}
