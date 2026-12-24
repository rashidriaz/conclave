// Package db manages Conclave's embedded Postgres instance and schema
// migrations.
package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultUser   = "conclave"
	defaultDBName = "conclave"
)

// freePort asks the OS for an unused TCP port on localhost. Each Instance
// gets its own port rather than a fixed one, so two instances (e.g. two
// packages' tests started in parallel processes) never race to bind the
// same port.
func freePort() (uint32, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("find free port: %w", err)
	}
	defer l.Close()
	return uint32(l.Addr().(*net.TCPAddr).Port), nil
}

// passwordFile holds this installation's generated Postgres password, so
// other local users can't connect using a password shared across every
// Conclave install.
const passwordFile = "postgres.password"

// loadOrCreatePassword returns dataDir's persisted password, generating and
// saving a new random one on first run. It claims creation with O_EXCL so
// two processes racing to provision the same dataDir can't each write a
// different password and one silently lose; the loser's generated password
// is discarded and it reads the winner's file instead. A stale empty file
// left by a previous interrupted write is rejected rather than accepted as
// a valid (and useless) password.
func loadOrCreatePassword(dataDir string) (string, error) {
	path := filepath.Join(dataDir, passwordFile)

	if existing, err := os.ReadFile(path); err == nil {
		if len(existing) == 0 {
			return "", fmt.Errorf("password file %s is empty (previous write may have been interrupted); remove it to regenerate", path)
		}
		return string(existing), nil
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("read password file: %w", err)
	}

	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate password: %w", err)
	}
	password := hex.EncodeToString(buf)

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			// Another process won the race and created it first; use theirs.
			existing, readErr := os.ReadFile(path)
			if readErr != nil {
				return "", fmt.Errorf("read password file written by concurrent process: %w", readErr)
			}
			return string(existing), nil
		}
		return "", fmt.Errorf("create password file: %w", err)
	}
	defer f.Close()

	if _, err := f.WriteString(password); err != nil {
		return "", fmt.Errorf("write password file: %w", err)
	}
	return password, nil
}

// postgresVersion is pinned explicitly, rather than left to the embedded
// Postgres library's default, because decision 0011's CI-built pgvector
// extension must be compiled against this exact version/ABI and rebuilt
// whenever it changes.
const postgresVersion = embeddedpostgres.V17

// Instance wraps a running embedded Postgres server.
type Instance struct {
	postgres     *embeddedpostgres.EmbeddedPostgres
	port         uint32
	password     string
	binariesPath string
}

// Start provisions (on first run) and starts Conclave's own Postgres
// instance under the given data directory, self-contained and never
// sharing state with any system Postgres install.
func Start(dataDir string) (*Instance, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	password, err := loadOrCreatePassword(dataDir)
	if err != nil {
		return nil, fmt.Errorf("load postgres password: %w", err)
	}

	port, err := freePort()
	if err != nil {
		return nil, err
	}

	binariesPath := filepath.Join(dataDir, "binaries")
	cfg := embeddedpostgres.DefaultConfig().
		Version(postgresVersion).
		Username(defaultUser).
		Password(password).
		Database(defaultDBName).
		Port(port).
		DataPath(filepath.Join(dataDir, "pgdata")).
		RuntimePath(filepath.Join(dataDir, "runtime")).
		BinariesPath(binariesPath)

	pg := embeddedpostgres.NewDatabase(cfg)
	if err := pg.Start(); err != nil {
		return nil, fmt.Errorf("start embedded postgres: %w", err)
	}

	return &Instance{postgres: pg, port: port, password: password, binariesPath: binariesPath}, nil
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
		defaultUser, i.password, i.port, defaultDBName)
}

// Pool opens a connection pool to this instance.
func (i *Instance) Pool(ctx context.Context) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, i.ConnString())
	if err != nil {
		return nil, fmt.Errorf("open connection pool: %w", err)
	}
	return pool, nil
}
