# 0001 — Go for the backend, not Rust

## Context

Conclave's backend orchestrates `claude`/`codex exec` CLI subprocesses,
serves an HTTP+SSE API, and manages an embedded Postgres instance. It needs
to cross-compile to Windows, macOS and Linux from one toolchain and ship as
a single binary alongside a Wails frontend.

## Hypothesis

The system's actual latency bottleneck is CLI subprocess round-trips
(seconds per agent turn), not CPU-bound orchestration work. If that holds,
a GC'd, less CPU-optimal language costs nothing observable end-to-end, so
the language choice should be decided on ecosystem fit (cross-compilation,
Wails integration, subprocess/HTTP stdlib maturity) rather than raw
performance.

## Decision

Go. Wails itself is a Go+webview framework, so a Go backend avoids an
FFI/IPC boundary between the orchestration logic and the window shell. Go's
stdlib `net/http`, `os/exec`, and single-command cross-compilation
(`GOOS`/`GOARCH`) cover the three concrete infra needs directly.

## Alternatives considered

- **Rust**: better raw performance and memory safety guarantees, but no
  first-party Wails binding (Wails is Go-native), and the performance
  ceiling is irrelevant given the hypothesis above — the bottleneck is
  subprocess I/O latency, not computation.

## Consequences

- Easier: one toolchain for backend + Wails binding + cross-compilation;
  no FFI boundary between orchestration and the window shell.
- Harder: Go's weaker type system (vs. Rust) means more discipline needed
  at domain boundaries — addressed via the shared CLAUDE.local.md rules
  (exhaustive switches, no escape-hatch `any`/`interface{}`).
- Revisit if: a concrete CPU-bound hot path actually profiles as the
  bottleneck (not just subprocess wait time) — not expected given the
  workload shape, but not ruled out.
