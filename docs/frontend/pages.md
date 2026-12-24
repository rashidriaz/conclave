# Pages and sections-within-pages

"Pages" in this repo are called **screens** (`frontend/src/screens/`), to
match the Notion ticket naming ("Screen: Planning", "Screen: Document
Graph", ...) and the design exports they are ported from
(`design/project/*.dc.html`).

## One screen = one ticket = one folder

Each CV-2x "screen-porting" ticket ports exactly one `design/project/X.dc.html`
file into exactly one `screens/<Name>/` folder, following the same
component/CSS/test/stories pattern as `components/` (see
`components.md`, `folder-structure.md`). A screen is exercised in
Storybook exactly like a component — `Screens/<Name>` next to
`Components/<Name>` in the sidebar — with static seed props matching the
design mockup's own placeholder data.

## Sections within a page

A design export with multiple tabs/sections (e.g. `DocGraph.dc.html`'s
Plan/Agents/Chat/Documents/Activity) becomes **one** screen component
whose internal sections are plain render logic inside that one file — not
five separate screen files, and not five separate tickets. The design
mockup's own tab structure is the unit; splitting it up would scatter one
coherent user-facing view across files for no benefit, since the tabs
share state (e.g. `DocumentGraphScreen`'s `tasks` data feeds both the Plan
table and the Agents node list).

A section large enough to be independently reusable (e.g. a chat panel
that two different screens both need) is the signal to extract it into
its own `components/` folder instead — not before that need is real
(YAGNI; see `CLAUDE.md`'s ponytail rule).

## Composing a screen

A screen's own file (`screens/<Name>/<Name>.tsx`) is pure and
prop-driven, same as `hooks-and-state.md` describes. `App.tsx` is the only
place that decides *which* screen is currently rendered: today a small
switch on "active nav item" local state, already choosing between
`TicketBoard`, `PlanningScreen` and `DocumentGraphScreen`, wrapped in
`AppShell` — see `layout.md` for why there's no router yet.
