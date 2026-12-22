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

	if execPath, err := os.Executable(); err == nil {
		pgvectorDir := filepath.Join(filepath.Dir(execPath), "resources", "pgvector")
		if _, statErr := os.Stat(pgvectorDir); statErr == nil {
			if err := db.InstallExtension(instance.BinariesPath(), pgvectorDir); err != nil {
				log.Printf("startup: install pgvector extension: %v", err)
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

	if err := db.Migrate(ctx, pool); err != nil {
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
