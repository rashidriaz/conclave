package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testDatabaseURLEnvVar names the native Postgres connection string
// DB-backed tests connect to (decision 0015: native Postgres is a required
// but externally-provisioned dependency, so tests can no longer start their
// own embedded instance).
const testDatabaseURLEnvVar = "CONCLAVE_TEST_DATABASE_URL"

// TestPool connects to the native Postgres named by
// CONCLAVE_TEST_DATABASE_URL, ensures pgvector is available, creates a
// fresh schema for this test, applies every migration into it, and returns
// a pool scoped to that schema so parallel tests never collide. Skips (not
// fails) without CONCLAVE_TEST_DATABASE_URL, same as every DB-backed test
// before this change skipped without CONCLAVE_PGVECTOR_DIR.
func TestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	connString := os.Getenv(testDatabaseURLEnvVar)
	if connString == "" {
		t.Skipf("%s not set; point it at a native Postgres (with pgvector available) to run this test", testDatabaseURLEnvVar)
	}

	ctx := context.Background()
	admin, err := pgxpool.New(ctx, connString)
	if err != nil {
		t.Fatalf("connect to %s: %v", testDatabaseURLEnvVar, err)
	}
	defer admin.Close()

	if err := EnsureVectorExtension(ctx, admin); err != nil {
		t.Fatalf("ensure vector extension: %v", err)
	}

	schema := "test_" + randomHex(8)
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatalf("create schema %s: %v", schema, err)
	}
	t.Cleanup(func() {
		cleanup, err := pgxpool.New(context.Background(), connString)
		if err != nil {
			t.Logf("drop schema %s: connect: %v", schema, err)
			return
		}
		defer cleanup.Close()
		if _, err := cleanup.Exec(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE"); err != nil {
			t.Logf("drop schema %s: %v", schema, err)
		}
	})

	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		t.Fatalf("parse %s: %v", testDatabaseURLEnvVar, err)
	}
	// search_path puts the test's own schema first (so Migrate's tables land
	// there, isolated per test) and public second (so the vector extension's
	// type, installed into public above, stays visible).
	searchPath := fmt.Sprintf("%s, public", pgx.Identifier{schema}.Sanitize())
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET search_path TO "+searchPath)
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("open scoped pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	return pool
}

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		panic(fmt.Sprintf("crypto/rand: %v", err))
	}
	return hex.EncodeToString(buf)
}
