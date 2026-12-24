# Frontend design (React + Wails)

Whole-system context is in [`docs/architecture.md`](../architecture.md). This
directory is the frontend's own detail, one file per topic:

- [`theme.md`](theme.md) — theme tokens, light/dark/system modes
- [`components.md`](components.md) — component library and Storybook conventions
- [`layout.md`](layout.md) — layout components (`AppShell` and friends)
- [`hooks-and-state.md`](hooks-and-state.md) — business-logic/hooks conventions,
  data vs. presentation separation
- [`folder-structure.md`](folder-structure.md) — the strict folder layout this
  repo follows
- [`pages.md`](pages.md) — pages and sections-within-pages (screens)
- [`wails-integration.md`](wails-integration.md) — how the Wails desktop app is
  built on top of the React app

Keep this bundle consistent with [`docs/backend/`](../backend/) and
[`docs/decisions/`](../decisions/) — a decision that affects the frontend goes
in both places: the reasoning in `docs/decisions/`, the resulting convention
here.
