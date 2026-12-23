# 0003 — A real loopback HTTP+SSE server, not Wails' own asset handler

## Context

The frontend needs live-streaming run output (agent turns, token/cost
events) in addition to ordinary CRUD. Wails ships its own asset-serving
route for the embedded frontend.

## Hypothesis

Wails' built-in asset handler buffers responses on Windows and cannot serve
a genuine live SSE stream through that route. If the internal API instead
runs as its own standalone loopback HTTP server, the exact same server
binary becomes the server-hosted version of Conclave later by binding
`0.0.0.0` instead of `localhost` and skipping the window launch — with zero
API-layer rewrite.

## Decision

A real HTTP+SSE API, its own loopback HTTP server from day one (Phase 3).
The Wails webview is just a client pointed at `http://127.0.0.1:<port>`,
the same way a browser would be in the server-hosted deployment.

## Alternatives considered

- **Wails' native Go↔JS binding** (`Bind`, as the Phase 0 scaffold's
  `Greet` demo uses) for all backend calls: works for simple request/
  response, but has no standard story for a live SSE-shaped stream, and
  ties the backend's API shape to Wails specifically — blocking the
  later server-hosted reuse that's the whole point of this decision.

## Consequences

- Easier: the identical binary serves both the desktop app and a future
  server deployment; SSE "just works" because it's a normal HTTP server,
  not routed through Wails' asset layer.
- Harder: the frontend talks to the backend over `fetch`/`EventSource`
  against a local URL instead of calling bound Go functions directly —
  slightly more plumbing than Wails' `Bind` for simple calls.
- Revisit if: Wails' asset handler gains genuine SSE support on all
  platforms in a later version - unlikely to matter once the API is
  already loopback-HTTP-shaped, since that shape is what enables the
  server-hosted reuse regardless.
- **No auth yet, and that's a one-way decision this doc should say out
  loud:** nothing in `internal/api` checks who's calling - acceptable only
  because `New` binds `127.0.0.1` exclusively, so every caller is already a
  process on the same machine. The moment this binds `0.0.0.0` for the
  server-hosted deployment this decision anticipates, that stops being
  true and auth becomes mandatory, not optional - flagging here so it
  isn't rediscovered as a surprise at that point.