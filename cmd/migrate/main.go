// Command migrate applies Conclave's schema migrations against the
// configured native Postgres (decision 0015), without starting the full
// Wails app. Used by `make migrate` and anyone who wants to migrate a
// database ahead of time (e.g. before a server-mode deployment).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"conclave/internal/config"
	"conclave/internal/db"
)

func main() {
	configPath := flag.String("config", "", "path to config.yaml (defaults to the OS user config dir's conclave/config.yaml, same as the desktop app)")
	flag.Parse()

	path := *configPath
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "resolve user config dir: %v\n", err)
			os.Exit(1)
		}
		path = filepath.Join(dir, "conclave", "config.yaml")
	}

	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}
	if cfg.Database.URL == "" {
		fmt.Fprintln(os.Stderr, "database.url not set (set it in the config file or CONCLAVE_DATABASE_URL)")
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.Database.URL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.EnsureVectorExtension(ctx, pool); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("migrations applied")
}
