// Package db manages Conclave's connection to a native Postgres install and
// its schema migrations. Decision 0015 replaced the embedded-Postgres
// approach of decisions 0004/0008-0011: Conclave no longer provisions,
// starts, or stops its own Postgres process.
package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// minServerVersionNum pins the minimum native Postgres server version
// Conclave requires (decision 0015), so an old server fails fast with a
// clear message instead of a confusing error partway through migrations.
// 170000 = Postgres 17.0.
const minServerVersionNum = 170000

// Connect opens a connection pool to the native Postgres named by
// connString and verifies it meets Conclave's pinned minimum version.
// connString identifies a Postgres the user or operator has already
// installed and started; Conclave neither manages nor owns it.
func Connect(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("open connection pool: %w", err)
	}

	if err := checkVersion(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func checkVersion(ctx context.Context, pool *pgxpool.Pool) error {
	var versionNum int
	if err := pool.QueryRow(ctx, `SELECT current_setting('server_version_num')::int`).Scan(&versionNum); err != nil {
		return fmt.Errorf("check server_version_num: %w", err)
	}
	if versionNum < minServerVersionNum {
		return fmt.Errorf("Postgres server version %d is older than the required minimum %d (Postgres 17); see docs/decisions/0015-native-postgres-required-dependency.md", versionNum, minServerVersionNum)
	}
	return nil
}

// EnsureVectorExtension creates the pgvector extension if it isn't already
// installed in the connected database. Conclave no longer bundles or builds
// pgvector itself (decision 0015) - it must already be available to the
// native Postgres install (e.g. apt's postgresql-*-pgvector, Homebrew's
// pgvector, PGXN, or StackBuilder on Windows).
func EnsureVectorExtension(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS vector`); err != nil {
		return fmt.Errorf("create extension vector (install pgvector for your native Postgres first - see docs/decisions/0015-native-postgres-required-dependency.md): %w", err)
	}
	return nil
}
