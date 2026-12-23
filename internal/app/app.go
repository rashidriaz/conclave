package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"conclave/internal/db"
)

// pgvectorMigration is the migration file that creates the pgvector extension - the one
// migration allowed to be missing its prerequisite (the extension binaries) on a given launch.
const pgvectorMigration = "0002_pgvector.sql"

// App struct
type App struct {
	ctx context.Context

	// mu guards db, pool and shuttingDown. Wails runs OnStartup
	// asynchronously, so Shutdown can run concurrently with, or before,
	// Startup finishes provisioning Postgres; without this lock Shutdown
	// could read db/pool while Startup is still writing them, or Startup
	// could publish a now-orphaned instance after Shutdown already ran.
	mu           sync.Mutex
	db           *db.Instance
	pool         *pgxpool.Pool
	shuttingDown bool
}

// New creates a new App application struct
func New() *App {
	return &App{}
}

// Startup is called when the app starts. The context is saved so we can
// call the runtime methods, and Conclave's own embedded Postgres instance
// is provisioned, has pgvector installed if a CI-built release is present
// alongside the binary, and is migrated.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	dataDir, err := os.UserConfigDir()
	if err != nil {
		log.Printf("startup: resolve user config dir: %v", err)
		return
	}
	dataDir = filepath.Join(dataDir, "conclave")

	instance, err := db.Start(dataDir)
	if err != nil {
		log.Printf("startup: start embedded postgres: %v", err)
		return
	}

	pgvectorAvailable := false
	if execPath, err := os.Executable(); err == nil {
		pgvectorDir := filepath.Join(filepath.Dir(execPath), "resources", "pgvector")
		if _, statErr := os.Stat(pgvectorDir); statErr == nil {
			if err := db.InstallExtension(instance.BinariesPath(), pgvectorDir); err != nil {
				log.Printf("startup: install pgvector extension: %v", err)
			} else {
				pgvectorAvailable = true
			}
		}
	}

	pool, err := instance.Pool(ctx)
	if err != nil {
		log.Printf("startup: open connection pool: %v", err)
		if stopErr := instance.Stop(); stopErr != nil {
			log.Printf("startup: stop embedded postgres after pool failure: %v", stopErr)
		}
		return
	}

	// pgvector not being installed must degrade only embedding/vector-search features, never
	// take down core schema/CRUD - skip just that one migration rather than let CREATE EXTENSION
	// fail and abort the whole migration run (and with it, startup never publishing a.db/a.pool
	// at all). A later launch with pgvector available applies it normally; Migrate never records
	// a skipped migration as applied.
	skip := map[string]bool{}
	if !pgvectorAvailable {
		skip[pgvectorMigration] = true
		log.Printf("startup: pgvector extension not available - skipping %s; embedding/vector-search features stay unavailable until a pgvector-equipped build runs", pgvectorMigration)
	}
	if err := db.Migrate(ctx, pool, skip); err != nil {
		log.Printf("startup: migrate: %v", err)
		pool.Close()
		if stopErr := instance.Stop(); stopErr != nil {
			log.Printf("startup: stop embedded postgres after migration failure: %v", stopErr)
		}
		return
	}

	a.mu.Lock()
	if a.shuttingDown {
		// Shutdown already ran while we were provisioning; don't publish
		// an instance nobody will stop.
		a.mu.Unlock()
		pool.Close()
		if stopErr := instance.Stop(); stopErr != nil {
			log.Printf("startup: stop embedded postgres after late shutdown: %v", stopErr)
		}
		return
	}
	a.db = instance
	a.pool = pool
	a.mu.Unlock()
}

// Shutdown is called when the app is closing. It releases the connection
// pool and stops Conclave's own embedded Postgres instance so a later
// launch can bind the same port again. If Startup is still provisioning,
// Shutdown marks that it ran so Startup stops what it was starting instead
// of publishing a now-orphaned instance.
func (a *App) Shutdown(ctx context.Context) {
	a.mu.Lock()
	a.shuttingDown = true
	pool := a.pool
	instance := a.db
	a.mu.Unlock()

	if pool != nil {
		pool.Close()
	}
	if instance != nil {
		if err := instance.Stop(); err != nil {
			log.Printf("shutdown: stop embedded postgres: %v", err)
		}
	}
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
