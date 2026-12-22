# Folder structure

```
frontend/
  src/
    components/<Name>/      - reusable, presentation-only building blocks.
                               Name.tsx, Name.css, Name.test.tsx,
                               Name.stories.tsx (see components.md).
    layout/<Name>/           - structural components (AppShell, ...), same
                               file pattern as components/ (see layout.md).
    screens/<Name>/          - one screen's content (TicketBoard,
                               PlanningScreen, DocumentGraphScreen, ...),
                               same file pattern, composed from
                               components/ + layout/ (see pages.md).
    hooks/use<Thing>.ts      - business logic / Wails data-fetching,
                               created once the first one is needed (see
                               hooks-and-state.md). Not yet present.
    theme/                   - tokens.css + ThemeProvider.tsx (see theme.md).
    test/setup.ts            - Vitest + RTL global setup
                               (@testing-library/jest-dom/vitest import).
    assets/                  - fonts, images (Wails-scaffold in origin).
    App.tsx                  - the single root component: composes
                               layout/ + screens/ into what's currently on
                               screen. No business logic of its own.
    main.tsx                 - Vite/React entry point. Wraps <App/> in
                               <ThemeProvider>, imports tokens.css globally.
  .storybook/                - main.ts + preview.tsx (see components.md,
                               theme.md).
  wailsjs/                   - Wails-generated Go↔JS bindings. Never
                               hand-edited, never linted (excluded in
                               eslint.config.js).
  vite.config.ts, tsconfig*.json, eslint.config.js, package.json
docs/
  frontend/                  - this bundle.
  backend/                   - the Go backend's equivalent.
  decisions/000N-*.md        - shared, versioned decision log (see
                               wails-integration.md for the frontend-facing
                               decisions already in there).
  screenshots/<CV-id-slug>/  - one subfolder per component/screen PR,
                               <name>-light.jpg + <name>-dark.jpg,
                               referenced in that PR's body via a
                               raw.githubusercontent.com URL.
```

## Why this shape

- `components/` vs. `layout/` vs. `screens/` is a strict escalation of
  composition, not a stylistic choice: a `components/` file never imports
  from `layout/` or `screens/`; a `layout/` file may compose
  `components/` but never `screens/`; a `screens/` file may compose
  both. This keeps the dependency graph a DAG pointed one way, so nothing
  in the reusable library ever accidentally depends on one specific
  screen's content.
- Every folder under `components/`/`layout/`/`screens/` is self-contained
  (its own CSS, test, stories) so any one of them can be deleted or moved
  without hunting for scattered related files elsewhere in the tree.
