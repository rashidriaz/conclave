package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"conclave/internal/db"
)

// databaseURLEnvVar names the native Postgres connection string Conclave
// connects to (decision 0015: native Postgres is a required but
// externally-provisioned dependency, no longer managed by Conclave itself).
// CV-38 (typed configuration) will move this into a proper config file;
// this env var is the interim wiring.
const databaseURLEnvVar = "CONCLAVE_DATABASE_URL"

// App struct
type App struct {
	ctx context.Context

	// mu guards pool and shuttingDown. Wails runs OnStartup asynchronously,
	// so Shutdown can run concurrently with, or before, Startup finishes
	// connecting; without this lock Shutdown could read pool while Startup
	// is still writing it, or Startup could publish a pool nobody closes
	// after Shutdown already ran.
	mu           sync.Mutex
	pool         *pgxpool.Pool
	shuttingDown bool
}

// New creates a new App application struct
func New() *App {
	return &App{}
}

// Startup is called when the app starts. The context is saved so we can
// call the runtime methods, and Conclave connects to the native Postgres
// named by CONCLAVE_DATABASE_URL, ensures pgvector is available, and
// applies migrations.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	connString := os.Getenv(databaseURLEnvVar)
	if connString == "" {
		log.Printf("startup: %s not set; see docs/decisions/0015-native-postgres-required-dependency.md", databaseURLEnvVar)
		return
	}

	pool, err := db.Connect(ctx, connString)
	if err != nil {
		log.Printf("startup: connect to postgres: %v", err)
		return
	}

	if err := db.EnsureVectorExtension(ctx, pool); err != nil {
		log.Printf("startup: %v", err)
		pool.Close()
		return
	}

	if err := db.Migrate(ctx, pool); err != nil {
		log.Printf("startup: migrate: %v", err)
		pool.Close()
		return
	}

	a.mu.Lock()
	if a.shuttingDown {
		// Shutdown already ran while we were connecting; don't publish a
		// pool nobody will close.
		a.mu.Unlock()
		pool.Close()
		return
	}
	a.pool = pool
	a.mu.Unlock()
}

// Shutdown is called when the app is closing. It releases the connection
// pool; Conclave no longer owns a Postgres process to stop (decision 0015).
// If Startup is still connecting, Shutdown marks that it ran so Startup
// closes the pool it was about to publish instead of leaking it.
func (a *App) Shutdown(ctx context.Context) {
	a.mu.Lock()
	a.shuttingDown = true
	pool := a.pool
	a.mu.Unlock()

	if pool != nil {
		pool.Close()
	}
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
