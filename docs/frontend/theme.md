# Theme

`frontend/src/theme/tokens.css` defines every color, spacing, radius, and
font token as a CSS custom property. Every component's CSS reads these
tokens only — never a hardcoded color or spacing value (enforced by
convention and code review, not tooling).

```css
:root { --color-bg: #ffffff; --space-4: 16px; ... }         /* light (default) */
:root[data-theme="dark"] { --color-bg: #0f1115; ... }        /* explicit dark */
@media (prefers-color-scheme: dark) {
  :root:not([data-theme="light"]):not([data-theme="dark"]) { ... }  /* system mode */
}
```

Token families: `--color-*` (bg, surface, border, text, text-muted, primary
+ primary-contrast, danger + danger-contrast, success + success-contrast,
focus-ring), `--space-1` through `--space-8`, `--radius-sm/md/lg`,
`--font-sans`, `--font-mono`, `--font-size-sm/md/lg`. Add a token here
rather than hardcode a one-off value — a single addition is cheaper than a
component inventing its own color.

## `ThemeProvider` / `useTheme()`

`frontend/src/theme/ThemeProvider.tsx` is a React context that:
- holds `mode: "light" | "dark" | "system"`, persisted to `localStorage`
- sets/removes the `data-theme` attribute on `document.documentElement`
  (`"light"`/`"dark"` explicit, removed entirely for `"system"`, letting the
  `@media` block above take over)

`main.tsx` wraps the whole app in `<ThemeProvider>` and imports
`tokens.css` globally — no component imports it itself.

## Storybook

`.storybook/preview.tsx` has its own `withTheme` decorator (sets
`data-theme` directly from a toolbar control) so every story can be
reviewed in Light/Dark/System without going through `ThemeProvider` —
this is what every component screenshot in a PR toggles between.
