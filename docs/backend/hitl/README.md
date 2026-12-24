# hitl

Human-in-the-loop approval gate between agent turns.

## What it does

- `Gate.RequestApproval` is the single entry point: with HITL on, every request is pending and
  blocking; with HITL off, a judgment-level decision is still logged (non-blocking), and a
  non-judgment decision is skipped entirely (no row at all).
- `Gate.Decide` records approve/reject via a conditional `UPDATE ... WHERE status='pending'`,
  erroring if nothing matched - a double-decide or a stale request can't silently succeed twice.

## API

- `NewGate(pool, hitlOn bool, isJudgment func(string) bool) *Gate`
- `(*Gate).RequestApproval(ctx, runID, summary string) (id string, blocking bool, err error)`
- `(*Gate).Decide(ctx, requestID, decidedBy string, approved bool) error`

## Usage

Not yet wired into a running orchestrator (same Phase 2/3 gap noted across these modules - see
CONTEXT.md "Stack ancestry").
