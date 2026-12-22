# middleware (`internal/middleware`)

The standard HTTP middleware stack, applied in a fixed order.

## Order (outermost first)

1. **Recovery** - catches a panic anywhere inside (including this list's own steps below it),
   logs it at Error via `clog`, writes a generic 500 via `cerrors.WriteHTTP`. Must be outermost.
2. **CorrelationID** - reuses an incoming `X-Correlation-ID` header or generates one; attaches it
   to the request context and response header.
3. **Logging** - logs method/path/status/duration at Info once the request completes, tagged
   with the correlation ID. Must run after CorrelationID so that ID is available.

`Metrics` (request count/duration into an `internal/observability.Registry`) is optional and can
go alongside Logging in any service that wants it - order between the two doesn't matter, since
each only reads what the handler already wrote.

## API

```go
handler := middleware.Chain(log, myHandler) // Recovery -> CorrelationID -> Logging
// optionally, add metrics:
handler = middleware.Metrics(reg, handler)
```

## Who uses it

Not yet wired into a running HTTP server (Phase 2/3's `internal/api` doesn't exist on this
branch - see CONTEXT.md "Stack ancestry"). Built and tested standalone.
