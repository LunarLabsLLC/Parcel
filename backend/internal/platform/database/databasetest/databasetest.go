package databasetest

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
)

func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	server := os.Getenv("PARCEL_TEST_DATABASE_URL")
	if server == "" {
		if testing.Short() {
			t.Skip("integration test")
		}
		t.Fatal("PARCEL_TEST_DATABASE_URL is not set; run with -short to skip integration tests")
	}
	name := "parcel_test_" + strings.ToLower(rand.Text())
	administer(t, server, "CREATE DATABASE "+name)
	t.Cleanup(func() { administer(t, server, "DROP DATABASE "+name+" WITH (FORCE)") })
	own, err := url.Parse(server)
	if err != nil {
		t.Fatal(err)
	}
	own.Path = "/" + name
	pool, err := database.Connect(t.Context(), own.String(), 8)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func administer(t testing.TB, server, statement string) {
	t.Helper()
	ctx := context.WithoutCancel(t.Context())
	conn, err := pgx.Connect(ctx, server)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, statement); err != nil {
		t.Fatal(err)
	}
}
