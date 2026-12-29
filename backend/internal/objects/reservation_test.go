package objects

import (
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database/databasetest"
)

func TestAReservationIsRenewedWhileBytesArrive(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	loc := Location{}
	if err := pool.QueryRow(t.Context(), `
		WITH org AS (INSERT INTO organizations (slug, name, kind) VALUES ('acme', 'Acme', 'team') RETURNING id),
			project AS (INSERT INTO projects (organization_id, slug, name) SELECT id, 'app', 'App' FROM org RETURNING id, organization_id)
		INSERT INTO buckets (organization_id, project_id, name, visibility, quota_bytes) SELECT organization_id, id, 'files', 'private', 1000 FROM project
		RETURNING id::text, organization_id::text`).Scan(&loc.BucketID, &loc.OrgID); err != nil {
		t.Fatal(err)
	}
	service := &Service{pool: pool, Pace: Pace{Report: time.Hour, Renewal: 5 * time.Minute, Lease: uploadLease}}
	room := service.reserve(loc, "a", nil, 5000, Sender{})
	holds := func(want int64, ends time.Duration) {
		t.Helper()
		var bytes, reserved int64
		var expires time.Time
		if err := pool.QueryRow(t.Context(), `SELECT r.bytes, b.reserved_bytes, r.expires_at FROM upload_reservations r JOIN buckets b ON b.id = r.bucket_id`).Scan(&bytes, &reserved, &expires); err != nil {
			t.Fatal(err)
		}
		if left := time.Until(expires); bytes != want || reserved != want || left > ends || left < ends-time.Minute {
			t.Errorf("%d bytes held and %d reserved for %s, want %d for %s", bytes, reserved, left, want, ends)
		}
	}
	follow := func(read int64) {
		t.Helper()
		if err := room.follow(t.Context(), read); err != nil {
			t.Fatal(err)
		}
	}
	follow(100)
	holds(200, reservationLease)
	if _, err := pool.Exec(t.Context(), `UPDATE upload_reservations SET expires_at = now() + interval '9 minutes'`); err != nil {
		t.Fatal(err)
	}
	follow(200)
	holds(200, 9*time.Minute)
	room.renewed = time.Now().Add(-service.Pace.Renewal)
	follow(200)
	holds(200, reservationLease)
	follow(700)
	holds(700, reservationLease)
	if err := room.follow(t.Context(), 1001); err == nil {
		t.Error("a stream grew beyond the quota")
	}
	holds(700, reservationLease)
	room.release(t.Context())
	var left int64
	if err := pool.QueryRow(t.Context(), `SELECT reserved_bytes + (SELECT count(*) FROM upload_reservations) FROM buckets`).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d left after the release: %v", left, err)
	}
}
