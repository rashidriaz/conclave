# CLAUDE.local.md — Conclave coding rulebook

Copied from `test-ops.rashidriaz`'s `CLAUDE.local.md` and extended with
Conclave-specific additions below. Everything under "Conclave-specific
additions" is this project's own layer on top of the base rulebook and
takes precedence where it's stricter or more specific; the rest is the
unmodified base rulebook, applied as follows:

- **Part A** (general practices) and the **Reliability / Performance /
  Logging / Test construction / Feature-driven structure** sections apply
  as-is to the Go backend, the embedded-Postgres/SQL layer, and the
  React+Vite frontend alike.
- **Part B** (TypeScript/JavaScript enforcement) and **Express** apply
  only to the `frontend/` app (React+Vite inside the Wails webview) and
  any Node tooling. They do not apply to Go code — for Go, the equivalent
  of each TS-specific rule is enforced with Go's own idioms (e.g. rule
  B17's exhaustiveness → Go's own exhaustive-switch lint, not
  `Record<EnumType, T>`; rule B24 (`unknown` at a boundary) → Go's own
  `any`/interface{} discipline at a genuine untyped boundary such as a
  `panic` recovery or a third-party JSON payload).
- **Review discipline** applies to every review in this repo regardless
  of language.

---

## Conclave-specific additions (this project's own layer, takes precedence)

1. **Feature-driven structure, strictly, in both the Go backend and the
   React frontend.** One folder per feature/domain capability (e.g.
   `internal/orchestration/`, `internal/tickets/`, `internal/archive/` on
   the Go side; `frontend/src/features/tickets/`,
   `frontend/src/features/roles/` on the React side), each owning its own
   api/service/store/hooks/ui (frontend) or handler/service/repository
   (backend). A feature never reaches into another feature's internals —
   only through its public exports (an `index.ts` barrel on the frontend,
   an exported Go package API on the backend).

2. **Clean-code / single-responsibility, strictly, for every function,
   type, and file.** A function does one thing; a type/struct/class
   models one concept; a file holds one unit of that concept (handler,
   service, repository, component, hook — never several mixed together).
   This is Part A rule 9 and rule 11 applied without exception, not just
   as a style preference.

3. **File size cap: 200–300 lines, strictly.** If a file would cross this
   while being written, split it along a real seam (not an arbitrary
   half) — by sub-responsibility (parsing vs. validation vs. persistence),
   not by mechanically chopping a file in half. A file that must grow past
   this to stay coherent is itself a sign the file is doing more than one
   job — split by responsibility, per rule 2 above.

4. **No inline comments — only doc comments, strictly.** This replaces
   Part A rule 3's "add a comment only where non-obvious" allowance for
   `//`-style inline comments: for Conclave, a trailing or standalone
   inline comment explaining a line is not used at all. Where something
   needs explaining, it goes in the function/type's doc comment (Go doc
   comment above a `func`/`type`; JSDoc/TSDoc above a function/component/
   hook) — never as a comment buried inside the body. If the explanation
   doesn't fit naturally as a doc comment, that's a signal the code itself
   needs a better name or a smaller, named helper instead of a comment.

5. **Two-level documentation, kept current as the code changes:**
   - **Root `docs/`** — the project-wide design: overall architecture,
     how the pieces fit together (Go backend ↔ embedded Postgres ↔
     HTTP+SSE API ↔ Wails/React frontend), the phase plan, and anything
     spanning more than one app. Written so a new agent with zero prior
     context can read it and understand the whole system.
   - **Per-app `docs/`** (e.g. `backend/docs/`, `frontend/docs/` — or
     wherever each app's own root is) — that app's own design in full
     detail: its internal structure, its feature boundaries, its own
     conventions beyond this file, anything an agent needs to work in
     that app specifically without having to read the code first.
   - Both levels are updated in the same change that makes them stale —
     a PR that changes the design without updating the doc that describes
     it is incomplete.

6. **Decisions are logged with a hypothesis, in their own sub-folder.**
   `docs/decisions/` (root-level, covering cross-cutting/architectural
   decisions) holds one file per decision, each stating:
   - **Context** — the situation that forced a choice.
   - **Hypothesis** — what we believed would happen / what problem this
     solves, stated as a falsifiable claim, not just an assertion.
   - **Decision** — what was actually chosen.
   - **Alternatives considered** — what else was on the table and why it
     lost.
   - **Consequences** — what this makes easier, what it makes harder,
     and what would make us revisit it.
   A decision that turns out wrong gets a follow-up entry recording what
   happened, not a silent edit to the original.

---

# Base rulebook (from test-ops.rashidriaz, unmodified below this line)

A self-contained coding rulebook — general software engineering,
TypeScript, feature-driven structure, React, Express, reliability,
performance/logging, test construction, and review discipline. Portable:
nothing here depends on another file, another repo, or any particular
machine's tooling. Drop it into any project as its own `CLAUDE.local.md`
(or merge its rules into a team `CLAUDE.md`) and adjust anything repo-
specific it calls out as such.

- **Part A — General practices.** Language-agnostic. Applies to any
  project and any file touched.
- **Reliability / Performance / Logging / Tests / Feature-driven
  structure** (further below). Language-agnostic, leans backend/
  service-shaped — skip what doesn't apply to a pure frontend-only change.
- **Part B — TypeScript/JavaScript enforcement.** Applies to `.ts`/`.tsx`/
  `.js`/`.jsx` files.
- **Express** (after Part B). Any thin HTTP layer in front of a service.
- **Review discipline** (near the end). What to do differently when
  *reviewing* a diff rather than writing one.

Severity tags (`Blocker`/`High`/`Medium`/`Low`) below rule 10 in Part A and
throughout Part B follow the same scheme:

- **Blocker** — don't merge. Causes silent incorrect behavior, or breaks
  compile-time/type safety that would otherwise catch a real class of bug.
- **High** — fix before the file is touched again for anything else. Real
  duplication of logic, or a unit that has stopped doing one job.
- **Medium** — fix opportunistically. Consistency debt that doesn't risk
  correctness but compounds as the codebase grows.
- **Low** — nice to have. Flag it, don't block on it.

---

## Part A — General practices (any language, any project)

1. **Don't inline a repeated shape/union of values.** Before writing an
   ad-hoc combination of types/values inline, ask: do we need this
   distinction at all? Is it a one-off, or will the same combination repeat?
   If it repeats, name it once (a type alias, a small class, a named
   constant) and reuse it instead of re-deriving it at every call site.

2. **Naming (functions, variables, files) — the name must reveal intent.**
   No acronyms. Reading the name alone should tell you what value it holds
   or what the function does.

3. **No doc-comment/comment clutter.** The code should read on its own. Add
   a comment only where a non-obvious decision was made that could otherwise
   confuse a reader — never to restate what the code already says.
   **Conclave override: see addition 4 above — no inline comments at all,
   only doc comments, and only where genuinely needed.**

4. **No unguarded silent-default fallback.** Don't reach for a
   default-and-move-on operator/idiom (`??`, `.get(key, default)`,
   `Optional.orElse`, etc.) as a way to paper over a missing or invalid
   value. Verify the value, add a real check, handle the error case where
   one exists. If the fallback is a genuine business necessity (a real,
   intentional default), wrap it in one named function that owns that
   fallback — not scattered inline at every call site.

5. **No raw literals for a closed set of values.** A fixed set of possible
   values (statuses, modes, kinds) gets a named construct the language
   provides for that purpose (an enum, a sealed/discriminated type, a
   constants class) — not bare string/number literals scattered through the
   code.

6. **No direct comparison against a raw literal.** Compare against the named
   construct from rule 5, not the literal value itself:
   ```
   // Not wanted:
   if (status == "pending") { }

   // Preferred:
   if (status == OrderStatus.Pending) { }
   ```
   A named one-off constant is the fallback only for a genuine single
   occurrence that will never repeat.

7. **Centralize repeated definitions.** Don't scatter the same string/path/
   key/route across multiple call sites. Define it once in a central place
   (a map, a constants object, an enum) and reference it by name everywhere
   it's used — every layer that needs it, not just the first one written.

8. **Scope definitions to where they're actually needed.** A type, constant,
   or helper starts scoped to the narrowest place that uses it (a single
   file, a single component/module). Only elevate it to a wider scope
   (feature, cross-module, cross-application) as the actual usage grows —
   never speculatively.

9. **One file, one kind of content.** A file dedicated to types holds only
   types. A file dedicated to logic holds only functions. A file dedicated
   to presentation holds only presentation/view structure. File contents
   must match what the file's name promises; if something doesn't fit,
   it belongs in its own file.

10. **No long inline conditions.** Name the condition instead of writing a
    multi-clause boolean expression inline:

    ```
    // Not wanted:
    if (user.age > minimumAdulthoodAge && user.gender == Male) { }

    // Preferred:
    isUserAdultMale = user.age > minimumAdulthoodAge && user.gender == Male
    if (isUserAdultMale) { }
    ```

11. **No god functions/modules — High.** A function, class, or module owns
    exactly one concern (data sync, OR derived state, OR local UI state, OR
    navigation — not several). Once a unit spans more than one of those
    categories or exports far more members than it should, split it. A pure
    algorithm buried inside a stateful unit (e.g. collision math inside a
    UI-state hook) is a Medium instance of the same rule — move it to a
    plain, testable function.

12. **Don't hand-roll what an already-used library already does — Blocker
    if it causes a real race/leak, High otherwise.** If a library for
    caching/polling/data-fetching/scheduling is already in use in the same
    file or feature, route new work through it instead of hand-rolled
    timers, manual bookkeeping, or ad-hoc retry loops. Hand-rolled
    replacements typically have no de-duping or cancellation.

13. **Separate data shaping from presentation — High.** Code that dispatches
    on a closed-set type/kind (a switch/match over a variant) may only map
    already-shaped data onto its output. Any reshaping, grouping, or
    transformation belongs in the service/model layer next to the other
    shaping functions for that domain — never inlined in the dispatch, and
    never contradicting a comment in the same file that claims otherwise.

14. **No duplicate business-logic implementations — High.** Before writing
    an algorithm (dedupe-by-rank, tree-nesting from paths, bucketing/
    categorizing by value, symbol↔enum mapping, etc.), search the codebase —
    including sibling modules doing the same domain thing — for an existing
    implementation. Two independent implementations of the same rule are a
    bug waiting for one of them to be fixed without the other.

15. **Near-identical flows share their scaffolding — High.** When N entities
    or pages repeat the same shape (fetch+save+dirty-check+cancel, list+
    count+delete/clone dialogs, etc.), extract the shared scaffold into one
    parametrized unit — not copy-pasted per entity. Adding a 4th entity must
    not mean copying a 4th near-duplicate file.

16. **Reuse a canonical predicate, don't reimplement it — Blocker.** If a
    check already exists as a named function elsewhere (e.g. "is this id
    already saved?"), every call site imports and calls it — never
    re-derives the same-looking condition inline. A reimplementation
    silently drifts from the original the first time either one is edited.

17. **Exhaustive handling of closed sets, no silent default — Blocker.**
    When branching on a type/enum/union that's expected to grow, use
    whatever construct in the language forces exhaustiveness at compile/
    build time (a lookup table indexed by the full enum, a `match` with a
    compiler-checked exhaustiveness guard) — never a chain that silently
    falls through to a plausible-looking default. A missing case must fail
    the build, not fail silently at runtime.

18. **Reserve a multi-branch conditional-render/dispatch helper for 3+
    branches — Medium.** A custom "pick one of several" helper exists for
    genuine multi-branch dispatch. A single boolean condition is a plain
    inline conditional — no import, no extra indirection.

19. **Delete verified-dead code — Medium.** Before flagging something as
    dead, search the whole repo (not just the local module) for callers/
    importers — including dynamic/reflective references (string-based
    route or event registration, config-driven plugin discovery, a public
    package export external consumers might use) that a plain grep for
    the symbol name alone won't catch. Once confirmed zero callers, delete
    the function and every type/mapper/helper that existed solely to
    serve it in the same pass — don't leave support code behind after
    removing its only consumer.

20. **Cross-cutting utilities live in one shared location — Low, escalate
    to Medium at 3+ copies.** If a structural constraint (e.g. a
    no-cross-module-import rule) forces a small utility to be duplicated to
    avoid a forbidden import, that utility belongs in a genuinely shared
    location instead — duplication is a workaround for the wrong
    constraint, not the fix for it.

21. **No drilling a value through an intermediate that doesn't use it —
    strict.** A value is allowed to pass through at most one intermediate on
    its way to where it's actually used. The moment it would cross a second
    hop with the middle layer only forwarding it, stop and reach for
    whatever shared-state mechanism the language/framework offers (a
    context, a singleton accessor, dependency injection) instead. A value
    consumed by the direct recipient it's passed to is fine — this only
    targets pass-through with no local use.

22. **No escape-hatch typing.** Avoid a type that turns off checking (`any`,
    `unknown` used as a dodge, an untyped dict/map standing in for a real
    shape) at a boundary that could be typed narrowly instead (a proper
    error type, a discriminated union, a generic parameter).

23. **Test/spec/story files follow the project's own separation
    convention.** If the project keeps tests/stories alongside source,
    match that. If a project convention (see Part B rule 11 here) puts them
    in a parallel top-level tree mirroring `src/`, follow that instead —
    don't mix conventions within one project.

24. **YAGNI first.** Before writing an abstraction (interface, factory,
    config flag, plugin point), ask whether it solves a problem that exists
    today or one you're guessing will exist. No interface with one
    implementation, no factory for one product, no config for a value that
    never changes. Exception: a single implementation behind an interface
    is fine when it exists to isolate a volatile external dependency (a
    payment gateway, a cloud SDK, a third-party API) at a boundary you
    intend to swap or mock — the violation is a speculative *second*
    implementation nobody asked for, not an intentional seam.

25. **Changed behavior ships with a test that would fail without the
    fix.** A bug fix or new branch of logic is accompanied by a test that
    exercises it — not just the happy path already covered. "If nothing in
    the suite would have caught the bug you just fixed, add the one thing
    that would have." (If your project keeps its own test-quality guide —
    what earns a test its place, how to prove one redundant before deleting
    it — this rule is the "while writing" complement to that; point to it
    here if you have one.)

---

## Reliability — concurrency, restart, and redelivery (any language)

Applies to any service that can run more than one instance, receive the
same message/request twice, or be killed mid-operation. Assume multiple
instances, at-least-once delivery, and a process death between any two
statements.

1. **Idempotency.** The second delivery of the same message/request
   reaches the same final state without double-writing.
2. **Atomicity.** An exception partway through a multi-step write cannot
   leave a half-state that a retry makes worse — either it all commits,
   or the partial state is self-describing enough for a retry/repair path
   to finish it.
3. **TOCTOU.** A check split from the write it gates, across two
   statements, needs an atomic combined operation or a lock spanning both
   — not "check, then separately write" with a gap another instance can
   land in.
4. **Kill between statements.** For any multi-statement write, name the
   persisted intermediate state a crash between statements would leave,
   and what repairs it on restart.
5. **Cold restart.** Persisted state converges to correct behavior
   without relying on anything that only ever lived in memory.
6. **Claims/leases.** Anything that claims ownership of work (a lock row,
   a lease) has an expiry, a fencing token, or a sweeper that reclaims
   abandoned ownership.
7. **Clock source.** A distributed decision (ordering, expiry, dedup
   window) uses one consistent, authoritative clock — not each instance's
   own wall clock.
8. **Thread/instance safety.** Only flag a race after tracing that
   multiple threads/instances can actually reach the shared object — "this
   looks shared" is a guess, not a finding.
9. **Compatibility.** A public interface/schema change is backward
   compatible or explicitly versioned, with existing callers accounted for.
10. **Secrets.** No credentials, connection strings, or sensitive payloads
    in code, config, or log output.

## Performance, memory, and streaming (any language)

Mandatory attention for parsing, format conversion, bulk writes, and any
hot loop.

- **Severity:** unbounded or per-row/per-record work that scales with
  production data volume (I/O, logging, queries, allocations, whole-set
  materialization) is High. An avoidable cost paid once per file/request,
  or meaningful GC/serialization overhead, is Medium. A bounded
  startup/rare-failure-path/test-only cost is Low.
- **Stream, don't materialize.** Don't load a whole file/dataset into
  memory when it can be processed/flushed in bounded batches. For every
  new `List`/array/dictionary/builder/buffer, know its bound, its peak
  live copies, its allocations per item, and whether it could stream
  instead.
- **Watch for:** one write per whole dataset instead of bounded batches;
  reference types on a hot per-row path where a value type would do;
  unmeasured dictionary/hash encoding on high-cardinality data; string
  concatenation in a loop; rereading the same file/resource for multiple
  passes without necessity; `ReadAll*`/`.ToArray()`/`.ToList()` on data
  sized to a whole file/dataset; per-row string parsing/allocation where a
  span/buffer parse would do; boxing, captured lambdas, or closures
  inside hot loops; a retry/backoff inside an item loop whose total delay
  multiplies by item count; a query, insert, file operation, or log call
  inside a per-row loop; regex in a hot path unless pre-compiled/static.
- **Any performance claim needs a before/after measurement**, not just a
  plausible-sounding argument.

## Logging (any language)

- **Error:** human action needed, or work was lost.
- **Warning:** degraded, but self-healing.
- **Information:** a meaningful state transition — generally once per
  unit of work, not per row.
- **Debug:** developer diagnostics.
- Never emit a per-row/per-item firehose log. Don't log an expected
  outcome as an error. Don't both log and rethrow the same exception up
  the stack (log-and-throw duplication — log once, at the level that
  actually handles it). Never swallow an exception silently. Include
  correlation (a request/trace id) on anything spanning more than one log
  line. No credentials or file contents in a log message. Use the
  logging library's structured templates, not string interpolation,
  where the project has one. Watch metric-tag cardinality — an unbounded
  tag value (a user id, a raw string) blows up a metrics backend. Don't
  silently replace operator-visible persisted evidence (a status row, an
  audit record) with "we logged it."

## Test construction quality (any language)

What makes a test worth keeping belongs in its own audit guide if your
project has one; this is what to do while *writing* one:

1. Name it so the behavior is obvious from the name alone
   (`Method_State_Expected` or equivalent).
2. Test the guard/refusal/recovery paths, not only the happy path. For a
   parser, prefer a corpus of representative real-format input over a
   hand-built buffer that only exercises what you already know works.
3. A test must be able to fail when the implementation is wrong. Avoid:
   interaction-only assertions (only checks a mock was called);
   a test that would pass against a no-op; implementation-mirroring
   (re-derives the production logic to compare against itself);
   over-mocking so much that nothing real is exercised; a weak assertion
   where a specific value was knowable; parametrized rows that all hit the
   same branch; an assertion on an error's message string instead of its
   type/code; any dependence on wall-clock time, real delay, randomness,
   or iteration order.
4. Name one plausible bug the new tests would still miss.
5. A fixture a test reads must be tracked in the repo or generated into a
   test temp directory — never a path that only exists on one machine.
6. A fake/in-memory substitute for a real dependency needs its own
   contract test against the real thing's behavior, or it silently drifts
   from what it's supposed to represent.

## Feature-driven structure (any feature-sliced codebase, frontend or backend)

1. One folder per feature, owning its own api/service/store/hooks/ui. A
   feature never reaches into another feature's internals — only through
   its public `index.ts`.
2. Business logic is never coupled into the view. A component that
   renders UI does not also decide readiness, compute a budget, or
   validate a selection inline in its function body — that logic lives in
   a hook/service function the component calls.
3. State and context live at the layer that owns them. A context/store
   defined in a `ui/`/`pages` folder but depended on by a hook in another
   file (or another feature) hasn't found its real home.
4. File/code placement matches the project's own layering guide, if it
   has one. A pure algorithm doesn't live inside a UI-state hook; a
   service-layer concern doesn't live inside a component.
5. God hooks/god components split rendering from data shaping — same as
   Part A rule 11, applied here: a hook crossing roughly 8–10 exported
   members is spanning more than one concern.
6. Near-identical editor/list page trios share scaffolding — same as
   Part A rule 15.
7. Test/story files follow the project's own stated convention
   consistently — same as Part A rule 23.

---

## Part B — TypeScript/JavaScript enforcement

Applies to all TypeScript/JavaScript in the project. These are syntax- and
tool-specific instances of the Part A principles above, plus a few rules
that only make sense in a TS/React codebase.

1. **In-place union types — apply Part A rule 1 via TS syntax.**
   ```ts
   type Nullable<T> = T | null;

   type MyType = {
     field1: number;
     field2?: string;          // optional, not `| undefined`
     field3: Nullable<string>; // repeated null-union, named once
   };
   ```

2. **No unguarded `??` — apply Part A rule 4.** `??` as an inline default is
   the syntax this rule targets in TS; wrap a genuine fallback in one named
   function.

3. **A closed set gets a named construct — apply Part A rules 5–6, strict.**
   ```ts
   // Not wanted:
   if (orderStatus === 'pending') { }

   // Wanted:
   enum OrderStatus { Pending = 'pending', Completed = 'completed' }
   if (orderStatus === OrderStatus.Pending) { }
   ```
   The point is a named, centrally-defined set with no raw literal
   duplicated at call sites — it doesn't have to specifically be an
   `enum`. A named literal union (`type MyType = 'abc' | 'xyz'`) is
   equally acceptable, and is actually preferable when the values are a
   wire/discriminant format a consumer matches directly against an
   external payload; reach for `enum`/`as const` when the values are
   purely internal. What's still not acceptable either way is comparing
   against the raw literal instead of the named type/member.

4. **Imports: a project alias (`@/...`) or same-level `./` only — strict.**
   No absolute paths, no `../`. `./orders` (same directory) is fine.
   Anything in a different directory goes through the alias, however many
   levels up it would otherwise be. Applies to `vi.mock(...)` specifiers
   too — they must match the real import path. Confirm the alias resolves
   everywhere code runs under it (bundler, test runner, lint tooling), not
   just the bundler.

5. **No import cycles; imports grouped** (external → internal alias →
   relative), not interleaved. Enforce with the ecosystem's import-order/
   no-cycle lint rule where available. A large pre-existing codebase can
   roll this out in stages (one feature/package at a time) rather than
   repo-wide on day one — note the staged scope in your own config, don't
   silently widen or narrow it as a side effect of an unrelated change.

6. **REST endpoints — centralized definition — apply Part A rule 7.**
   Define every endpoint once in a central place (a `Map`, a `const`
   object, or an `enum` of route templates) and reference it by name
   everywhere it's registered or called from — a client's API layer
   included. Don't duplicate the same route string/enum on both sides of
   a client/server boundary; share one definition.

7. **Audit framework-weight additions before building them.** Before
   adopting a heavier framework's shape (decorators, a DI container, a
   full MVC layer) on top of a deliberately thin service, write down what
   it actually buys (module/route count that's outgrown ad-hoc wiring,
   genuine duplication it would remove) against its cost (a build-step
   requirement the service doesn't otherwise have, runtime wrapping that
   complicates an existing composition seam). Borrow the one idea that's
   worth it without the framework when the audit says no — e.g. a single
   error-handling middleware in place of repeated `if (err instanceof X)`
   blocks is almost always worth it on its own.

8. **Type-sharing folder structure — apply Part A rule 8 via TS layout.**
   Where a type/enum lives is decided by how widely it's actually shared:
   - **Cross-application** (shared by more than one deployable, e.g. wire
     DTOs both a frontend and backend read): a repo-root `types/` (or
     equivalent shared package), not nested inside either app.
   - **Cross-layer within one app** (used by more than one internal layer,
     but never outside the app): that app's own shared `typings/`.
   - **Cross-feature within one app** (used by more than one feature, but
     not by other apps): a shared folder inside the features tree, not
     duplicated per feature and not promoted further than it needs to be.

9. **Every module/folder needs an `index.ts`/`index.tsx` barrel for its
   public exports — strict.** A folder that other code imports from must
   expose its surface through an `index.ts` (or `index.tsx` for a folder
   whose default export is a component), not by having consumers reach into
   an individual file directly. Watch for a barrel re-introducing an
   import cycle (rule 5) when one file inside the folder imports a
   sibling through the barrel instead of directly — import the sibling
   file directly for that one internal edge, keep the barrel for
   everything external.

10. **Optional field, not `| undefined` — strict, for object/interface
    fields.**
    ```ts
    // Not wanted:
    interface Result { readonly savedSets: React.ReactNode | undefined; }

    // Wanted:
    interface Result { readonly savedSets?: React.ReactNode; }
    ```
    **Does not apply to function parameters** — `param?: T` lets a caller
    omit the argument entirely; `param: T | undefined` forces every
    caller to pass something, even `undefined`. These are genuinely
    different in TS; pick the one the function needs, don't apply the
    field convention by reflex to a parameter list. **Doesn't apply
    either when the key's presence vs. absence is itself meaningful** — a
    PATCH/partial-update payload where "key omitted" (no change) must be
    distinguishable from "key present with value `undefined`" (explicitly
    clear it) needs the explicit `| undefined` form, with
    `exactOptionalPropertyTypes` enforcing the distinction.

11. **Storybook and test files live in a separate top-level folder, not
    beside the source file — if that's the project's chosen convention.**
    Alongside `src/`, keep a `storybook/` folder and a `tests/` folder,
    each mirroring `src/`'s own directory hierarchy, so a component's
    story and test live at the matching path one level up. (If the
    project instead colocates tests/stories beside source, follow that
    instead — Part A rule 23 either way: don't mix both within one
    project.)

12. **No prop drilling past one level — apply Part A rule 21 via React,
    strict.** The shared mechanism is whatever your project's context/DI
    convention is — a wrapped `[Provider, useHook]` pair that reads shared
    state directly, in place of `React.createContext`/`useContext` used
    ad hoc at every level:
    ```tsx
    // Not wanted — filters has nothing to do with Toolbar, it's just forwarding:
    <Toolbar filters={filters} onFiltersChange={setFilters} />
    function Toolbar({ filters, onFiltersChange }) {
      return <FilterPanel filters={filters} onFiltersChange={onFiltersChange} />;
    }

    // Wanted — FilterPanel reads the shared hook directly:
    const [FiltersProvider, useFilters] = createSharedState(() => useFilterState());
    <Toolbar />
    function Toolbar() { return <FilterPanel />; }
    function FilterPanel() {
      const { filters, setFilters } = useFilters();
    }
    ```

13. **Don't hand-roll data-fetching — apply Part A rule 12 via
    `@tanstack/react-query` (or the project's own fetching library),
    Blocker if it causes a real race/leak, High otherwise.** Route
    polling, caching, and per-item loading state through the library's
    own primitives (`useQueries`/`refetchInterval`) instead of manual
    `setInterval`/refs/`Set<string>` bookkeeping.

14. **God hooks — apply Part A rule 11, High.** A hook exports members
    spanning more than one concern (server sync, derived business state,
    local UI state, navigation) once it crosses ~8-10 exported members —
    split it. A pure algorithm inside a hook file is a Medium instance —
    move it to a plain util.

15. **God components split rendering from data shaping — apply Part A rule
    13, High.**

16. **Editor/list page trios share their scaffolding — apply Part A rule
    15, High.**

17. **Reuse a canonical predicate — apply Part A rule 16, Blocker.**

18. **Exhaustive `Record<EnumType, T>` or guarded `switch`, no silent
    default — apply Part A rule 17, Blocker.** Use a `Record<EnumType, T>`
    (compiler-enforced exhaustive) or a `switch` with a
    `default: { const _exhaustive: never = value; }` guard — never a
    fall-through default.

19. **Reserve a multi-branch conditional-render helper for 3+ branches —
    apply Part A rule 18, Medium.** A single boolean condition is a plain
    `{cond && <X/>}`/ternary — no import, no extra indirection.

20. **Barrels stay single-domain — Medium.** An `index.ts` barrel groups one
    subdomain's exports (e.g. "filters", "widgets", "reports" — not all
    flattened into one). Never re-export a third-party/library symbol
    through a feature's own barrel just because it's used nearby — import
    the library directly at the call site.

21. **Delete verified-dead exports — apply Part A rule 19, Medium.**

22. **Cross-cutting TS utilities go in a shared location — apply Part A
    rule 20, Low, escalate to Medium at 3+ copies.** If a no-cross-feature-
    import rule forces a small utility (an error unwrapper, a formatter) to
    be duplicated per feature, it belongs in a genuinely shared location
    instead.

23. **`const` by default; `var` banned outright; `let` only when no
    trivial `const`/`reduce` rewrite exists — Blocker, strict.** Applies
    going forward to any file actually written or edited — not a mandate
    to rewrite every pre-existing occurrence on sight.
    - **No `let`/`var` by default.** Every binding is `const`. A "did
      anything change" flag inside a `.map()` is almost always derivable
      after the fact (`next.some((x, i) => x !== original[i])`); a small
      fixed-iteration accumulator is a `reduce`. If, after trying, a
      mutable binding is genuinely the clearest way to write it (a true
      early-exit search loop with complex state), say so and keep it — a
      rule-citation finding the author can trivially rebut with "how else
      would you write this?" wastes the thread.
    - **Prefer a `Record<EnumType, T>` lookup over a `const x: never =
      value` exhaustiveness guard** in a `switch`'s `default` — indexing
      is exhaustive by construction (rule 18). A `switch` with a
      compiler-checked `never` guard is an acceptable fallback when each
      case does meaningfully different control flow, not just return a
      different value.
    - **`unknown` is required, not banned, at a genuine untyped
      boundary** — a `catch` variable, the result of `JSON.parse`, an
      unvalidated third-party payload. Type it `unknown` there and narrow
      it (a type guard, a schema parse) before use. What's actually
      banned is `unknown`/`any` as a *dodge* instead of doing that
      validation — the test is whether it gets narrowed before its value
      is used anywhere; if not, it's escape-hatch typing (Part A rule 22),
      not a boundary type.

24. **Hook/component-local types live in a `types/` folder, one file per
    type — Blocker, strict.** A hook or component's exported `interface`/
    `type` never lives inline in the `.ts`/`.tsx` file that defines the
    hook/component — it goes in a sibling `types/` folder, one
    `<name>.types.ts` file per type (`use-filter-editor-params.types.ts`,
    `use-filter-editor-result.types.ts` — not one shared file holding both).
    The hook/component file imports the type and may re-export it for its
    own callers' convenience. Pre-existing inline-interface hooks are not
    retrofitted by this rule alone, but any of those files touched for
    unrelated work should have its inline interface split out as part of
    that touch.

25. **Compiler strictness is the floor, not a target.** `strict: true`
    (plus `noUncheckedIndexedAccess` where the codebase can take it) from
    day one; CI type-checks the whole project; a merge doesn't happen on
    red `tsc`.

26. **Inline arrow functions/object/array literals in props are the
    default — memoize only where it actually matters** (the child is
    `memo`-wrapped and this prop is what's defeating it; the callback is
    recreated per item in a large list and profiling shows real
    re-renders; a consumer relies on referential identity, e.g. a
    `useEffect` dep). Wrapping everything in `useCallback` reflexively is
    its own anti-pattern. **Naming a handler and stabilizing its
    reference are two separate decisions — don't conflate them.** A named
    `const handleSave = () => {...}` declared in the component body is
    just as new a reference every render as an inline arrow; naming it
    changes nothing about identity, only readability. Name a handler (as
    a plain `const`, not `useCallback`) when its body is more than a
    trivial one-liner, when it's reused in more than one place in the
    same component, or so it reads legibly in a stack trace/the profiler
    — not as a substitute for memoizing. `useCallback` is the only thing
    that actually stabilizes a reference across renders, worth reaching
    for only under the conditions above — not by default, and not just
    because a handler got a name.

27. **Stale-closure / check-then-act races in state updates.** A hook that
    validates a candidate change against a render-scoped variable, then
    commits it via `setState(current => ...)` which reads a *different*
    snapshot, is a TOCTOU bug if two state-changing calls can land before
    a re-render. Re-run the validation inside a pure updater (recompute
    from `current`, bail out unchanged if invalid) and put whatever the
    caller needs to know into the state shape itself, rather than a side
    effect of the updater. A ref written inside the updater and read
    right after the setter call is a narrower, more fragile escape hatch
    (the updater is no longer pure, StrictMode/concurrent re-invocation
    can run it more than once) — only when the project already uses this
    exact pattern elsewhere and a pure-state redesign isn't a small
    change.

28. **Cache-key completeness for `useQuery`/memoized fetches.** List
    every value the query function actually reads when building the
    request or shaping the response, and check each one is in the key —
    a common miss is a value that depends on *other* records
    (siblings/peers), not just the record being fetched.

29. **Memoize per-render, per-item O(n²)+ lookups.** A derived-state
    helper that rebuilds a `Map`/scans the whole collection *inside its
    own body*, called once per item from a `.map()` over the same
    collection, is O(n²) and recomputed every render — build the lookup
    structure once per render/dependency change, not once per item. The
    strongest tell this isn't a deliberate tradeoff: a sibling render
    loop in the same PR already got the `useMemo` and this one didn't.

30. **Ordinary hooks are called unconditionally, every render** (Rules of
    Hooks — doesn't apply to React's `use()`). Prefer the data-fetching
    library's own "not ready yet" affordance (TanStack Query's `enabled`)
    over threading a nullable id through a hook's internal state. Where
    that's not available, gate the *mount point* — a parent only mounts
    the hook-using component once the value is known — unless the
    component holds local state that would be lost by remounting, in
    which case keep it mounted and handle "not yet known" explicitly.

31. **Don't cache in state what you can read for free, when the read
    doesn't need to be reactive.** If a field only exists so another
    field can be compared against it (a "last saved" copy for a
    dirty-check), and the source of truth is a cheap synchronous read
    (storage, a prop) at the specific moment you need it, read it there
    instead of duplicating it in state. Doesn't apply when the value
    must drive a re-render on its own when it changes externally (then it
    needs `useSyncExternalStore` or an actual state update). Two fields in
    one `useState` is not automatically "two states" — check whether each
    field is actually independent before concluding one is redundant.

---

## Express (or any thin HTTP layer in front of a service)

1. **Routes are thin.** A handler validates the request (reject
   untrusted input early with a typed error), checks the caller is
   authorized for the *specific resource* (not just authenticated), calls
   into a service/use-case, and shapes the response — no business logic,
   SQL, or multi-step orchestration inline. A caught error maps to a
   stable, generic response body; the real error/stack goes to the
   server log only.
2. **One error-handling path** (see Part B rule 7 — framework-weight
   audit — for when to build it). A single error-handling middleware maps
   known error classes to HTTP status codes; handlers throw/reject typed
   errors and let it map them. Check the Express major version before
   relying on automatic promise-rejection forwarding: Express 5 forwards
   a rejected async handler's promise to the error middleware
   automatically; Express 4 does not — wrap `async` handlers
   (`express-async-errors` or your own wrapper) or the error is silently
   swallowed.
3. **Centralize route path definitions** — Part B rule 6.
4. **No framework weight for its own sake** — Part A rule 24 (YAGNI) and
   Part B rule 7. Don't add a heavier framework's shape (decorators, DI
   containers, a full MVC layer) on top of a deliberately thin service
   unless the module/route count has actually grown enough to justify it.
5. **A dirty-read hint on a hot table is a deliberate, narrow exception,
   not a default.** `WITH (NOLOCK)` (SQL Server) or an equivalent
   read-uncommitted hint trades correctness for not blocking on another
   session's write — acceptable only for read-only, low-stakes metadata a
   user arranges by hand, never for anything feeding a financial/ledger/
   inventory calculation or a write path's own correctness check, where a
   dirty, missing, or duplicate row is a real bug. If read contention on a
   correctness-sensitive table is the actual problem, reach for proper
   row-versioned (snapshot) isolation instead. State explicitly, next to
   the hint, which category the table falls into and why.
6. **Migrations are idempotent and guarded only as a deliberate
   substitute for a migration-history table** — for a database shared
   across independently-deployed services where a single version table
   would itself drift. Where a real migration tool with tracked history
   exists, use it instead. Within the idempotent pattern: a guarded
   `INSERT` is a no-op on a database that already has the row — a later
   change that must reach already-seeded databases needs its own guarded
   `UPDATE`, not a rewrite of the `INSERT` alone. A `DOWN` script dropping
   a parent table already drops that table's indexes. An existence guard
   proves the object exists, not that its shape matches — test the
   down-then-up cycle from a fresh database, not just an already-migrated
   one.

7. **Branch names, commits and PR titles follow
   `docs/branch-and-commit-conventions.md`** (adapted from
   `test-ops.rashidriaz`'s own husky/commitlint rules, Issue #20):
   `<type>/<issue>-<slug>` for branches,
   `<type>(<scope>)[!]: #<issue> <subject>` for commits and PR titles.
   Enforced locally by `.githooks/` (run `./scripts/setup-hooks.sh` once
   per clone) — never bypass a real failure with `--no-verify`; fix it or
   fix the hook. `main` and `develop` never take a direct push, enforced
   by `.githooks/pre-push` as well as by convention — always a PR.

---

## Review discipline — reviewing a diff, not writing one

Everything above is the standard to write to and to check a diff
against (a violation of any rule above is a finding, at that rule's
severity). This section is additional: what changes about *how* you
review, separate from *what* you check for.

1. **Scope discipline.** Review only what the diff introduces, exposes,
   or materially worsens. You may read callers/schema/docs/surrounding
   code to prove a finding — that's investigation, not scope creep —
   but posting the finding on a file the investigation touched and the
   diff didn't is scope creep unless the finding is genuinely required by
   what the diff does.
2. **Read before judging design.** Before flagging an architecture/design
   issue: read the nearest project instructions/placement guide, the
   PR's own description (a filled-out "risky parts" section is a
   disclosed tradeoff, not a thing to rediscover), and the ticket's
   decision history. A known, disclosed, deliberate limitation restated
   as a new finding is noise. If code is right and docs are stale, flag a
   doc update, not a code rollback.
3. **Seams before lines.** For each significant change ask: what
   invariant must hold; who owns each write; can every state
   progress/retry/expire/terminate; did it create a one-way persisted/
   wire/schema decision; can config/API accept a value nothing executes;
   who repairs partial failure; what bounds new buffers/peak copies; which
   existing callers inherit the new behavior. A seam finding outranks a
   cosmetic line finding — lead with it.
4. **Specialist delegation.** Delegate only when justified, at most
   three specialists per review (SQL/locking, auth/security, design/ADR,
   performance). Give each a specific question and file list. Never claim
   a specialist ran when it didn't — review that dimension inline instead.
5. **Verify the finding before you write it up.** A finding is only as
   good as the evidence behind it — trace a claim to its actual source,
   don't stop at a plausible-sounding hypothesis:
   - *"Two code paths might diverge"* — grep every place the value is
     *constructed*, not just read, before claiming the two can disagree.
   - *"X is missing a behavior"* — open X and read its own doc
     comment/render output before asserting it's missing something.
   - *"This migration/DB step is missing or redundant"* — read the paired
     Up/Down or Insert/Update script and its guard conditions first.
   - *"This is duplicate state"* — check whether each field is genuinely
     independent, or derivable from a cheap synchronous read, before
     concluding one is redundant.
   - *"This parameter shouldn't be nullable"* — check *why* it's typed
     that way (often a framework constraint) before asserting the type is
     the bug — the fix is often "move the gate," not "change the type."
   - *A corrective code snippet you're about to post* — open the
     referenced component's actual signature first; don't write it from
     memory of a similar-looking API.
   - *A scoped coding-rule citation* (e.g. a feature-scoped project rule
     file) — check the rule's own stated scope before applying it to a
     file outside that scope.
   - *"No findings" for a whole checklist category* is a signal to
     re-check, not a conclusion to trust on a first pass — re-grep the
     category's concrete anti-pattern across the whole diff before
     reporting "none found." Concluding a category is clean from folder
     structure or import direction alone, without reading file content
     line by line, is the single most common way a real Blocker gets
     missed.
   - Before flagging anything as new on a PR with a filled-out
     description: read its disclosed limitations and the ticket's
     decision history in full first (see point 2).
6. **Output.** List findings most severe first:
   ```text
   [HIGH] path/File.ts:142
          Concrete failure scenario and why it matters.
          -> specific suggested fix
          Missing test/design reference if applicable.
   ```
   Include **Design conformance**, **Tests**, **Performance**,
   **Memory/streaming** (required), **Logging** (required), **Delegated**
   — say "nothing new is held"/"no logging change" where genuinely true
   rather than omitting the section. End with exactly:
   `VERDICT: block | warn | pass`. Write like a colleague: short
   sentences, concrete sequences, specific fixes, no scolding.
7. **Posting gate.** A review request alone does not authorize posting
   comments to a PR. If explicitly asked: re-sync to the PR's current
   revision and existing threads first, one inline thread per finding,
   don't change vote/title/description unless asked, read every posted
   thread back to verify it landed as intended.
