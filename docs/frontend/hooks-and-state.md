# Business logic, hooks, and data/presentation separation

No custom hook exists in this codebase yet — every screen so far
(`TicketBoard`, `PlanningScreen`, `DocumentGraphScreen`) owns its own
`useState` directly, because their state is self-contained UI state (which
tab is active, which row is checked, a scripted demo conversation), not
business logic. This file sets the convention for when that stops being
true — the first screen wired to real Wails-bound backend data.

## The rule

A component (in `components/`, `layout/`, or `screens/`) only ever
receives data and callbacks as props, and only ever holds *presentation*
state locally (open/closed, which tab, hover, focus, a scripted demo's
step). It never:
- calls a Wails-bound Go method directly
- knows about loading/error states for a network-ish call
- owns data that another screen also needs

That belongs in a hook.

## Where hooks go

`frontend/src/hooks/<useThing>.ts` (created once the first one is
needed), one hook per file, named `use<Noun>` per React convention. A hook
owns: calling into `wailsjs/go/...` bindings, loading/error/data state for
that call, and any derived/computed values from that data. It returns a
plain object (`{ tickets, loading, error, refetch }`), never JSX.

A screen then looks like:

```tsx
function TicketBoardContainer() {
  const { columns, openCount, inReviewCount } = useTickets();
  return <TicketBoard columns={columns} openCount={openCount} inReviewCount={inReviewCount} />;
}
```

`TicketBoard` itself stays exactly as it is today (a pure, fully
prop-driven, fully Storybook-able presentation component) — the container
component (`TicketBoardContainer`) is the only thing that changes when
real data wiring lands, and it is the only thing that is *not*
Storybook-friendly (it needs a live Wails runtime), so it stays as thin as
possible: no logic beyond "call the hook, pass its result down".

## Why this split

Every component built so far (CV-22 through CV-29) is fully exercised in
Storybook with static props and zero backend dependency. That property is
worth protecting: it is what makes "screenshot every story in light/dark"
and "full RTL test coverage with no mocking" both cheap. A hook is the
seam where that stops being true, kept as narrow and late as possible.
