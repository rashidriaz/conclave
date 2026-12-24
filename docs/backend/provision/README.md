# provision

Installer checks: the `claude`/`codex` CLIs, the pinned Windows WSL distro, and a native
Postgres install (decision 0015).

## What it does

- `DetectCLI`/`InstallCLI`: checks a CLI is on PATH and runnable; installs via its pinned npm
  package (decision 0014) if missing.
- `CheckWSLDistro`: Windows-only check for the pinned WSL distro Codex needs - never installs it
  (that needs the Windows optional-feature flow, possibly a reboot).
- `DetectPostgres`: a best-effort `psql --version` heads-up check at install time - never
  installs Postgres itself, for the same "don't assume install privileges" reasoning as the WSL
  check. `db.Connect`'s version check is the authoritative gate, not this.
- `Provision(ctx, Selection)`: runs all of the above and returns a `Report`.

## API

See `detect.go`/`install.go`/`wsl.go` - `Provision(ctx, sel Selection) Report` is the main entry
point.

## Usage

Not yet wired into a real installer flow (same Phase 2/3 gap noted across these modules - see
CONTEXT.md "Stack ancestry").
