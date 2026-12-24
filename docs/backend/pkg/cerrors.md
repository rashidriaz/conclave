# cerrors (`internal/cerrors`)

Named business error types with codes, and the single layer mapping them to HTTP responses.
A known business condition never surfaces as a generic 500.

## API

```go
cerrors.NotFound("ticket not found")
cerrors.InvalidInput("bad title")
cerrors.Conflict("ticket already closed")
cerrors.Unauthorized("no session")
cerrors.Forbidden("not your ticket")
cerrors.Wrap(cerrors.CodeConflict, "ticket id already exists", lowerLayerErr) // attach a code to an existing error

cerrors.WriteHTTP(w, err) // maps err to status + {"code": "...", "message": "..."}
```

Codes: `not_found` (404), `invalid_input` (400), `conflict` (409), `unauthorized` (401),
`forbidden` (403). Anything that isn't a `*BusinessError` (an unexpected internal failure, not a
known condition) becomes a generic 500 with `code: "internal"` and no detail leaked.

## When to use `Wrap` vs a constructor

A new business condition at this layer: use a constructor (`NotFound`, etc.). A lower-layer
error (e.g. a DB constraint violation) that this layer knows how to translate into a business
condition: `Wrap` it, so `errors.Is`/`errors.As` still see the original cause.

## Who uses it

`internal/middleware.Recovery` (panic -> generic 500 via `WriteHTTP`); any future HTTP handler.
