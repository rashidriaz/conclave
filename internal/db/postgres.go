// Package db manages Conclave's embedded Postgres instance and schema
// migrations.
package db

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultPort     = 55432
	defaultUser     = "conclave"
	defaultPassword = "conclave"
	defaultDBName   = "conclave"
)

// postgresVersion is pinned explicitly, rather than left to the embedded
// Postgres library's default, because decision 0011's CI-built pgvector
// extension must be compiled against this exact version/ABI and rebuilt
// whenever it changes.
const postgresVersion = embeddedpostgres.V17

// Instance wraps a running embedded Postgres server.
type Instance struct {
	postgres     *embeddedpostgres.EmbeddedPostgres
	port         uint32
	binariesPath string
}

// Start provisions (on first run) and starts Conclave's own Postgres
// instance under the given data directory, self-contained and never
// sharing state with any system Postgres install.
func Start(dataDir string) (*Instance, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	binariesPath := filepath.Join(dataDir, "binaries")
	cfg := embeddedpostgres.DefaultConfig().
		Version(postgresVersion).
		Username(defaultUser).
		Password(defaultPassword).
		Database(defaultDBName).
		Port(defaultPort).
		DataPath(filepath.Join(dataDir, "pgdata")).
		RuntimePath(filepath.Join(dataDir, "runtime")).
		BinariesPath(binariesPath)

	pg := embeddedpostgres.NewDatabase(cfg)
	if err := pg.Start(); err != nil {
		return nil, fmt.Errorf("start embedded postgres: %w", err)
	}

	return &Instance{postgres: pg, port: defaultPort, binariesPath: binariesPath}, nil
}

// BinariesPath returns the directory this instance extracted its Postgres
// binaries into, for installing matching extension files (e.g. pgvector)
// alongside them.
func (i *Instance) BinariesPath() string {
	return i.binariesPath
}

// Stop shuts down the embedded Postgres instance.
func (i *Instance) Stop() error {
	return i.postgres.Stop()
}

// ConnString returns the connection string for this instance.
func (i *Instance) ConnString() string {
	return fmt.Sprintf("postgres://%s:%s@localhost:%d/%s?sslmode=disable",
		defaultUser, defaultPassword, i.port, defaultDBName)
}

// Pool opens a connection pool to this instance.
func (i *Instance) Pool(ctx context.Context) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, i.ConnString())
	if err != nil {
		return nil, fmt.Errorf("open connection pool: %w", err)
	}
	return pool, nil
}
