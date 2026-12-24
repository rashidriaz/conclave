# db

Native Postgres connection, schema migrations, pgvector. See [decision 0015](../../decisions/0015-native-postgres-required-dependency.md) for why this isn't embedded Postgres.

## What it does

- Connects to a user/operator-provisioned native Postgres 17+ and verifies the minimum version.
- Ensures the `vector` extension is installed (never builds or bundles it).
- Applies `.sql` migrations under `migrations/` in filename order, tracked in `schema_migrations`.
- `TestPool` gives tests a schema-isolated connection to one shared native Postgres.

## API

- `Connect(ctx, connString) (*pgxpool.Pool, error)`
- `EnsureVectorExtension(ctx, pool) error`
- `Migrate(ctx, pool) error`
- `TestPool(t *testing.T) *pgxpool.Pool` - test-only, skips without `CONCLAVE_TEST_DATABASE_URL`

## Usage

```go
pool, err := db.Connect(ctx, cfg.Database.URL)
if err != nil { ... }
if err := db.EnsureVectorExtension(ctx, pool); err != nil { ... }
if err := db.Migrate(ctx, pool); err != nil { ... }
```

Connection string comes from `internal/config` (`CONCLAVE_DATABASE_URL` or `database.url` in
the YAML config), never read directly from the environment here.
