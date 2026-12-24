package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"conclave/internal/config"
	"conclave/internal/db"
)

// configFileName is where Conclave looks for its YAML config, under the
// OS user config directory (see os.UserConfigDir), e.g.
// ~/.config/conclave/config.yaml on Linux or
// %AppData%\conclave\config.yaml on Windows.
const configFileName = "config.yaml"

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

	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Printf("startup: resolve user config dir: %v", err)
		return
	}
	cfg, err := config.Load(filepath.Join(configDir, "conclave", configFileName))
	if err != nil {
		log.Printf("startup: load config: %v", err)
		return
	}
	if cfg.Database.URL == "" {
		log.Printf("startup: database.url not set (config file or CONCLAVE_DATABASE_URL); see docs/decisions/0015-native-postgres-required-dependency.md")
		return
	}

	pool, err := db.Connect(ctx, cfg.Database.URL)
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
