# review

Cross-agent review council: every run's reviewer is a structural pairing (the opposite CLI
provider from its author), not a configurable policy.

## What it does

- `AssignReviewProvider(authorProvider) (string, error)` is a pure function pairing
  `claude`<->`codex` - no config to drift from this rule.
- `RecordAssignment`/`RecordVerdict` persist the author/reviewer roles and the review's
  approve/changes-requested outcome.

## API

- `ProviderClaude`, `ProviderCodex` constants
- `AssignReviewProvider(authorProvider string) (string, error)`
- `RecordAssignment(...)`, `RecordVerdict(...)`

## Usage

Not yet wired into a running orchestrator (same Phase 2/3 gap noted across these modules - see
CONTEXT.md "Stack ancestry").
