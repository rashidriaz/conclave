# Component library and Storybook conventions

## Pattern

Every component lives in its own folder under `frontend/src/components/<Name>/`
with up to four files, all required except the fifth:

```
<Name>.tsx          - the component. forwardRef when it wraps a native form
                       element (Input, Textarea, Select, Checkbox, Radio);
                       a plain function otherwise.
<Name>.css           - reads only var(--...) theme tokens (see theme.md).
<Name>.test.tsx      - Vitest + React Testing Library. Full behavioral
                       coverage, including ARIA attributes and keyboard
                       interaction, not just "renders without crashing".
<Name>.stories.tsx   - `satisfies Meta<typeof Name>`, one story per
                       variant/state. A story that renders without filling
                       every required prop needs a no-op default for the
                       missing one directly on `meta.args` (e.g.
                       `args: { onChange: () => undefined }`).
```

A composite ticket (e.g. CV-25 "Feedback components") still gets one
component per file-set — Checkbox, Textarea, RadioGroup, etc. are separate
components, not one mega-component with a `variant` prop, because they are
different HTML elements with different a11y contracts.

## Accessibility

Every interactive component has the real ARIA role/attributes for its
pattern, not just a visual approximation: `Alert`/`Toast` pick
`role="alert"` vs `role="status"` by severity; `Modal` is a full dialog
(focus trap, `aria-modal`, Escape/backdrop close, focus restored on
close); `Tabs` is the full ARIA tabs pattern (roving `tabIndex`, arrow-key
navigation); `TableRow`/`Card` become `role="button"` only when given an
`onClick`.

## Storybook

`frontend/.storybook/main.ts` + `preview.tsx` configure `@storybook/react-vite`
with only the `a11y` and `docs` addons — the `storybook init` CLI's
`addon-vitest` (Playwright browser-testing) and `@chromatic-com/storybook`
were deliberately not kept; they duplicate Vitest/RTL coverage this repo
already has. Every PR that adds or changes a component includes a
screenshot of its Storybook story in both light and dark, captured by
actually running `npm run storybook` and screenshotting — never a static
mockup.
