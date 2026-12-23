# Layout

`frontend/src/layout/` holds structural components that arrange *other*
components/screens on the page — as opposed to `components/`, which are
the building blocks themselves, and `screens/`, which are a specific
page's content.

## `AppShell`

The only layout component so far. A thin sidebar + content-area shell:

```tsx
<AppShell brand={<>Conclave</>} nav={<SidebarNav>...</SidebarNav>}>
  <TicketBoard ... />
</AppShell>
```

`AppShell` itself renders no navigation logic — it takes `brand` and `nav`
as slots (the caller composes `SidebarNav`/`SidebarNavItem` into `nav`) and
`children` as the content slot. It does not know which screen is active;
`App.tsx` owns that.

## No router (yet)

There is deliberately no React Router (or similar) dependency. The app has
a single always-visible sidebar and, so far, three ported screens —
`TicketBoard`, `PlanningScreen` and `DocumentGraphScreen` (see `pages.md`) —
switched between by a
local "which nav item is active" state in `App.tsx`, which covers navigation
without adding a dependency (see
[`docs/decisions/`](../decisions/) for when this gets revisited — likely
once enough screens exist that `App.tsx`'s own switch becomes unwieldy,
which a router would also need to solve, not avoid).

## Where a new layout component goes

If a second structural pattern emerges (e.g. a modal-hosting layout, a
split-pane layout), it gets its own folder under `layout/`, following the
same file pattern as `components/` (component + CSS + test + stories) —
layouts are exercised in Storybook like anything else.
