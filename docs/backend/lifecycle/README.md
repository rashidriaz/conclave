# lifecycle

Project/ticket lifecycle: per-project TTL, archiving bulky file artifacts, lazy restore.

## What it does

- A per-project TTL starting at a run's terminal state; `ArchiveDue` finds live artifacts past
  that TTL and tar/gzip-archives them (atomic via a temp-file-then-rename, zip-slip guarded on
  extraction).
- `RestoreArtifact` decompresses lazily on reopen and restarts that project's TTL clock.
- `RecoverIncomplete` is a crash-recovery sweep that finishes or rolls back an
  archiving/restoring row left mid-operation by a crash.
- Both the archive-claim and restore-claim updates are conditional (`WHERE status = ...`), so two
  overlapping sweeps can't both claim and corrupt the same artifact.

## API

- `CreateArtifact`, `ArchiveDue(ctx, pool) error`, `RestoreArtifact`, `RecoverIncomplete`

## Usage

Not yet wired into a running orchestrator (same Phase 2/3 gap noted across these modules - see
CONTEXT.md "Stack ancestry").
