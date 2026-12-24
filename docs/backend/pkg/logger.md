# logger (`internal/clog`)

A thin wrapper over `log/slog` that forces JSON output, attaches `service`/`correlation_id`
fields, and enforces this repo's level discipline.

## Level discipline

| Level | Use it for |
|---|---|
| Error | needs human action, or work was lost |
| Warning | degraded but self-healing (a retry succeeded, a fallback fired) |
| Info | a meaningful state transition (a run started, a migration applied) |
| Debug | dev diagnostics, never left on by default in production |

## API

```go
log := clog.New(os.Stderr, "my-service")
log.Info("run started", "run_id", id)
log.Warn("retrying after transient failure", "attempt", 2)
log.Error("migration failed", err, "migration", "0007") // err required; stack captured here
requestLog := log.WithCorrelationID(id)                  // attach to every record it writes
```

`Error` always takes a structured `error` value (never just a formatted string) and captures a
`runtime/debug.Stack()` trace at the call site.

## Who uses it

`internal/app.go`, `internal/middleware` (`Recovery`, `Logging`).
