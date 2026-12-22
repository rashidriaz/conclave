// Package config loads Conclave's configuration: a YAML file, with each
// field overridable by an environment variable, into typed structs - one
// section per module. No service should look up a raw env var itself; add
// a field (and its env override) here instead.
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds Conclave's whole configuration, one section per module.
type Config struct {
	// Database is Conclave's connection to its required native Postgres
	// (decision 0015).
	Database DatabaseConfig `yaml:"database"`
}

// DatabaseConfig configures Conclave's native Postgres connection.
type DatabaseConfig struct {
	// URL is the connection string, e.g.
	// "postgres://user:pass@localhost:5432/conclave?sslmode=disable".
	// Overridden by CONCLAVE_DATABASE_URL.
	URL string `yaml:"url"`
}

// Load reads path (a YAML file) if it exists, then applies each field's
// environment-variable override on top. A missing path is not an error -
// every field then comes from its env var, or stays the zero value.
//
// ponytail: each override is listed explicitly below rather than driven
// by a reflection+struct-tag scanner. With one config section and one
// field, a generic mechanism is speculative; add one if this list grows
// past a handful of fields.
func Load(path string) (Config, error) {
	var cfg Config

	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("parse config %s: %w", path, err)
		}
	} else if !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}

	if v := os.Getenv("CONCLAVE_DATABASE_URL"); v != "" {
		cfg.Database.URL = v
	}

	return cfg, nil
}
