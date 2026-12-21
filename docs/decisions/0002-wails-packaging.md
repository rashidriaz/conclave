# 0002 — Wails packaging, not Electron

## Context

Conclave needs a native desktop window around a React UI, on Windows/macOS/
Linux, backed by a Go process that already owns the HTTP+SSE API and the CLI
subprocess supervisor.

## Hypothesis

Given the backend is Go (see
[0001](0001-go-backend.md)), a Go-native webview wrapper (Wails) avoids
Electron's two separate runtimes (a bundled Chromium + a Node backend) and
its memory/binary-size overhead, with no loss of UI capability since the
UI itself is just React rendered in a webview either way.

## Decision

Wails v2 (Go backend + native OS webview — WebView2 on Windows, WebKit on
macOS/Linux). The `.dc.html` mockup the UI is pixel-matched from is
Artifacts-only tooling and never ships; the real frontend is a standalone
React+Vite app embedded in the Wails webview.

## Alternatives considered

- **Electron**: mature ecosystem, but bundles its own Chromium + Node
  runtime redundant with the Go backend already required — doubles the
  runtime footprint for no capability gain here.
- **Tauri**: Rust-based webview wrapper, ruled out by the same reasoning as
  Rust in [0001](0001-go-backend.md) — no reason to introduce a second
  language for the shell alone.

## Consequences

- Easier: single Go toolchain for backend + window shell; smaller installer
  than Electron (no bundled Chromium).
- Harder: Wails v2's CLI hardcodes the main Go package's location to the
  same directory as `wails.json`, with no override — see
  [0007](0007-wails-root-layout-constraint.md) for the concrete fallout.
- Revisit if: Wails v3 (still in development as of this decision) changes
  the binding-generator constraint in 0007, or a cross-platform webview gap
  (a specific OS/WebView2 version combination) becomes a real blocker.
