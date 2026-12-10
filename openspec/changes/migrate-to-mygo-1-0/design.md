# Design

## Context

See proposal.md (Why) for the motivation. This section records only the state and constraints that shape the approach.

- **Branch state.** On `pilot/mygo-1.0`, `go.mod` already requires `v1.0.0-beta.8`. `ui/` does not compile. Only `icons/` and `internal/pilot/` build. The pilot (`internal/pilot/nui`, about 900 lines of foundation plus Button, Checkbox, Switch and Modal) passes 15 headless tests, `mygo vet`, lint, the race detector and cross builds, including js/wasm. Its render matches 0.11.1 to 0.009% of pixels.
- **Size.**
  - `ui/`: 60 source files (about 24,000 lines) and 695 test functions (about 29,000 lines).
  - Website: 75 catalog templates, which generate `internal/showcase/preview/generated.go` (3,300 lines), plus about 3,000 standalone snippet variants.
  - Other code: the Gallery (46 tests), the settings and data-browser examples, and five tools in `internal/cmd/` that read the `ui` API by reflection or AST.
  - Docs and skill: 2,400 lines in `docs/`, and the skill references.
- **MyGo 1.0 facts the design depends on** (from its docs and the pilot):
  - **Run-once views.** A view runs once. Reading a signal in a view body is an untracked read, which `mygo vet` and the Tester report.
  - **`BaseStyle` is constant.** It panics on `s.Dynamic`, and a second call replaces the first. A style that follows the theme must go through `.Style`.
  - **State styles beat plain ones.** Interactive state styles merge over the plain style in a fixed order (`FocusWithin`, `Hover`, `Pressed`, `Focused`, `FocusVisible`, `Disabled`, `Checked`, `Invalid`). A plain attribute therefore loses to any state that sets the same property.
  - **Animations take pointers.** `ui.Animate` takes a `*ui.Transition`, so transitions must be cached.
  - **Dialogs return focus.** A dialog returns focus to whatever held it before opening. A dismissal writes `false` to its open signal, and writing `true` back in the same batch refuses it.
  - **Main-thread signals.** Signals belong to the main thread. Goroutines publish through `c.Post` (or `Window.Update`) with a context captured beforehand.
  - **Data-driven collections.** `ui.List`, `ui.Table` and `ui.Tree` take items (a slice, function, signal or memo) and a key function. Selection is a `*ui.Signal[K]` or `*ui.Set[K]`. `NearEnd`, `EndReached`, `RowHeight`, `ScrollTo` and `ScrollToEnd` are methods of the list.
- **Constraints.** These come from AGENTS.md:
  - Build and test with `CGO_ENABLED=0`, and never edit generated files.
  - Every built-in message goes in both locales.
  - The website stays in sync with the library.
  - The MyGo version is named only in `go.mod`, apart from CHANGELOG and history notes.
  - Verification artifacts go under `.work/`.
  - No commit, push or tag without the user's permission.
- **Environment.** This machine has GTK 3 only and no desktop session, so native-window checks cannot run here (MyGo 1.0 on Linux needs GTK 4.14).

## Goals / Non-Goals

**Goals:**

- Migrate every component once, to its final API. No intermediate shims.
- Keep the branch buildable: `go build ./...`, `go test ./...` and `go tool mygo vet .` pass on what is migrated at every step.
- Keep Nuxt UI v4 visual parity, measured against images rendered with 0.11.1.
- In every component test, the Tester reports no untracked reads, no owned writes and no static effects.
- Keep every existing spec scenario covered by a test, under its new wording.

**Non-Goals:**

- A compatibility layer for the 0.x API, or deprecated wrappers. Run-once views cannot emulate `*ui.Context` builds.
- New components, or new options other than those the specs move or retype (`RowHeight`, `NearEnd`, `EndReached`, `ReturnFocus`, `Slots`).
- Replacing nui's drawn looks with MyGo's built-in widget looks. MyGo widgets are used as behavior bases (`ButtonBase`, `DialogBase`, `ListBase`…), styled by nui.
- Following MyGo betas after `v1.0.0-beta.8`. Each later beta is its own change.
- Making native-platform verification a merge gate. It is run where a GTK 4.14 desktop exists and reported as not run otherwise.

## Decisions

### D1. Staged migration inside `ui/` behind a legacy build tag

At the start, every unmigrated `.go` file in `ui/` gets `//go:build nui_legacy`, a tag nothing sets. The same goes for whole packages that depend on unmigrated components: `internal/showcase/...`, `internal/gallery`, `internal/settings`, `internal/databrowser`, `examples/*`, and the `internal/cmd` tools that import `ui`. Migrating a file removes the tag. A test in `ui/` lists the files still tagged, so progress is visible, and the last phase asserts the list is empty. Tagged files are invisible to `go build`, `go vet`, `go generate`, golangci-lint and `mygo vet`. `task verify` therefore keeps working on the migrated subset.

Before each file is migrated, the old version stays available through `git show main:<path>` as the reference. Nothing old is kept beside the new code.

Alternatives:
- **A parallel package (`ui2/`) swapped in at the end.** It doubles import paths in the generators, and the swap becomes one giant diff.
- **Leaving the branch red until done.** `verify` would be unusable for the whole migration.
- **An adapter that emulates `*ui.Context`.** Impossible under run-once semantics.

The `//go:generate` lines in `ui/theme.go` and `internal/showcase/fields.go` move with their files: `theme.go` is migrated in phase 2, so `genpalettes` keeps running.

The showcase and skill generators run as soon as the showcase framework is migrated (phase 3). They skip catalog entries whose symbols are still defined only in tagged files, and print the IDs they skip. Each component's website example, guide and skill reference can then move in the same task as the component, instead of in one late batch. The final phase turns a skipped entry into an error.

Shared helpers move with their first user, or with the foundation when several groups need them. `line.go` and `live_status.go` go with the foundation.

### D2. Foundation taken from the pilot, made public in `ui/`

The pilot's `theme.go`, `style.go`, `i18n.go` and options helpers become the foundation in `ui/`, replacing the old `theme.go`, `style.go`, `scope.go` and `i18n.go`. The palettes are generated instead of copied: `genpalettes` emits `s.Oklch(…)` (`style.Color`) into `ui/palette_gen.go`. `go:embed` of `ui/locales` works again because the code lives next to it.

### D3. `Tokens` snapshot and reactive `Theme` handle

These are the user-approved names.
- **`Tokens`** is the old `Theme` value type, with its fields unchanged. It is plain data: palettes, mode, radius, font, density, text scale, motion, shadows, and per-component defaults.
- **`Theme`** wraps a `func() Tokens`. Components call `Get()` only inside bindings, `s.Dynamic` and memos. `Peek()` is for handlers. `Theme.Style(func(Tokens) s.Attr)` lets apps style their own elements from the tokens. `Theme.WithComponent(component, patch)` returns a derived handle: a memo over the parent, so it follows the parent's changes.
- **`App[V AppConfigValue](config V) Theme`** accepts `AppConfig`, `func() AppConfig` or `*ui.Signal[AppConfig]`.
  - It resolves the light and dark tokens in a memo.
  - It reads whether the system is dark through a `Watch` that writes a signal, never in a memo. A memo is lazy, and could first run while a `Themed` subtree is being made, when `c.Theme()` returns the subtree's theme.
  - It pushes the native `*ui.Theme` with `SetTheme` (forced mode) or `SetThemes(light, dark)` (system mode) from a `Watch`. MyGo widgets and `s.Palette` then match nui, which the app-theme spec requires.
- **`Themed(theme, children)`** sets a native theme with `ui.Themed(func() *ui.Theme)` for the subtree, so overlays opened inside inherit it.
- **`Fixed(tokens)` and `Theme.Derive(fn)`** (amended in phase 2). `Fixed` is a Theme of constant tokens, for tests and previews. `Derive` returns a handle computing its tokens from the parent's, as `WithComponent` does; a `Themed` subtree that is always dark is `Themed(theme.Derive(func(Tokens) Tokens { return Dark() }), …)`.
- **Scope** (amended in phase 2). MyGo has no provide and inject, so what a `FormField`, a `FieldGroup` or a `Form` gives the controls inside it (their size, and in a group their position for its corners) rides in a private part of the `Theme` handle. These components hand their content a derived `Theme` (D8). `Derive` and `WithComponent` keep the scope.

Alternative: carry nui's tokens only through MyGo's `ui.Theme` and `s.Palette`. Rejected: nui needs 11-shade palettes per colour, per-component defaults, density and motion tokens, and these do not fit MyGo's palette.

### D4. Options as a generic union, followed through one memo

```go
type ButtonProps interface{ ButtonOptions | func() ButtonOptions }
func Button[L ui.StringValue, P ButtonProps](t Theme, label L, props P) ui.Element
```

This is the user-approved shape.
- **One helper turns props into a function.** `options[O](props any) func() O` returns a constant function for a value. For a function, it returns a `NewMemoFunc` with no equality, since Options hold funcs and maps and are not comparable.
- **Bindings read narrow projections.** To keep a re-evaluated options function from re-running every binding, each component derives memos of comparable projections and reads those: for example a `lookKey{variant, color, size, disabled}`, or the icon pointer. The bindings themselves read only the projections they need.
- **Structural parts use `ui.DynamicOn`.** Parts that appear, disappear or change kind (icons, a spinner, a header, a footer) are keyed by a comparable projection. Only those parts are remade, which the reactive-options spec requires.
- **Callbacks are read at call time.** Handlers call callbacks through `ui.Untrack(opts)`, so a handler always calls the latest callback without tracking it. Options changes never call callbacks.
- **Labels take `ui.StringValue`.** A plain string keeps MyGo's automatic re-translation.

Alternatives (all from the pilot):
- **A reactive type per field.** Verbose for static use.
- **A `Bind func(*Options)` field.** It splits one component's configuration in two.
- **Making callers wrap components in `ui.Dynamic`.** It remakes subtrees and loses focus and drafts.

### D5. Styling pipeline: per-state recipes and slot overrides

- **Recipes per state.** nui's look for each part is computed by its recipe as an internal, unexported `part` value: colours, radius, padding, font and shadows. The old `PartStyle` fields stay as private data, because diffs between states need values that can be inspected. The recipe runs once per state: rest, hover (reused for pressed) and focus-visible. The hover and focus layers emit only their difference from rest, so the two combine correctly.
- **Disabled and invalid looks are state layers.** They go in `s.Disabled` and `s.Invalid` layers instead of reading options, so disabled state inherited from `FieldGroup` or `Form` styles correctly for free.
- **Output.** The whole look is set once with `.Style(s.Dynamic(func() s.Attr {…}))` on the part's element, never with `BaseStyle`. The dynamic function reads `t.Get()` and the look projection.
- **Slot overrides.** For each part, the attribute is `s.Of(nuiLook, themeSlot, instanceSlot)`. A constant override is also repeated inside every state layer that nui emits for that part. Because state layers beat plain attributes (see Context), this is what makes it hold in every state, as the part-styling spec requires. A slot's own state layers come last and win in their state.
- **Changing slot overrides follow MyGo** (amended in phase 2; the user's decision of 2026-12-08). MyGo accepts only constants inside a state, so a slot holding a function, signal, memo, `s.When` or `s.Dynamic` (including `Theme.Style`), or states of its own, cannot be repeated in nui's state layers. It applies at rest and in the states it sets itself; in nui's states, nui's look shows for the properties those states change. The 0.x behaviour, where any override won in every state, is replaced rather than emulated. `constant(x)` tells the two kinds apart by `s.Resolve` and `s.Hover`, which panic on what changes. A test pins the behaviour, so a MyGo that accepts changing values in states shows up, and the docs and migration guide change with it.
- **Precedence.** The theme's slots for a component, then the instance's, both apply over nui's whole look, including the colours an instance's `Color` option gives. In 0.x an instance `Color` restyled under a theme-wide `UI` override the same way, but now a slot style can set any property, so the migration guide says so explicitly.
- **Borders and focus.** Borders stay inset shadows, as before, matching Nuxt's `ring-inset` with no layout shift. The focus ring is an outer shadow in the same list.
- **Colour transitions.** They use `s.Transition` with `*ui.Transition` values cached per duration and motion level. At Off, no transition attribute is emitted, so no frames are requested.

Alternatives:
- **Computing each state's style in Go from `OnHover` signals.** Rejected: it runs a binding per state change, whereas the pilot measured zero bindings on hover.
- **Keeping `PartStyle` public beside `Slots`.** Rejected by the user. `Slots` is strictly more capable, since it covers states, transitions and bindings.

### D6. App state through signals and sets

| 0.x | 1.0 |
| --- | --- |
| `*bool`, `*string`, `*float64`, `*int` | `*ui.Signal[T]` |
| `*[]string` where order matters (InputTags, multiple Select order) | `*ui.Signal[[]T]` |
| unordered key sets (CheckboxGroup, Listbox and Table multi-select, Tree expansion) | `*ui.Set[K]` |
| `*Optional[Date]`, `*Optional[ClockTime]`, ranges | `*ui.Signal[Optional[…]]`, `*ui.Signal[DateRange]` |
| `ui.Handle`, `ui.Local`, `ui.ListState`, `ui.Selection`, `ui.OutlineState`, `*ui.ScrollState` in `XState` | removed; state kept inside the component, or a signal or set the app passes |
| `ReturnFocus *ui.Handle` | `ReturnFocus *ui.Element`, filled by the app with `.Ref` |

- **Signals are written only from handlers.** nui writes the user's edits to the bound signal from its own handlers and calls `OnChange` there. It never watches the signal to emit callbacks. That is what makes app writes silent (state-binding spec).
- **Some `XState` types remain.** An `XState` type stays only where it carries app-facing data that is not one value: field errors in `FormState`, toasts, a `CommandPalette` result source. Its fields become signals. Each component group's task fixes its final state shape.
- **Custom return targets are focused from the close handler.** `ReturnFocus` is applied by calling `el.Focus()` from the handler that closes the overlay. Without it, MyGo's own focus restoration applies.

### D7. Collections over MyGo's data-driven lists, de-risked first

- **Items and a key function.** Listbox, Select, SelectMenu, InputMenu, DropdownMenu and ContextMenu, CommandPalette, Tree, Table and FileUpload take items (a slice, function, signal or memo) and a key function. Item types already have IDs.
- **What replaces Table's row API.** `SetRows`, `SetBorrowedRows` and `KeyedTableState` go away. Sorting is a memo over the items and a sort signal. Manual sorting (`OnSortChange` only) is kept. `RowHeight`, `NearEnd` and `EndReached` become Table options. Scrolling is available through the returned element.
- **Key validation stays.** nui keeps its own panics for duplicate and empty keys, which it checks in the items memo.
- **Background work.** Choice-search workers and file reading capture `ui.Current()` before starting goroutines and publish with `c.Post`. They cancel through `ui.OnCleanup` and per-request tickets, which reject stale results.
- **Spike first.** Listbox, SelectMenu and Table are migrated right after the simple display components (phase 5), before any other collection, because the pilot did not touch collections. Amended in phase 5: SelectMenu moved to task 6.5, with Select and after Popover, because its popup and trigger are theirs; Listbox, which it wraps unchanged, fixes the shape. Their outcome fixes the state shape for the other collection components. If MyGo's `ui.Table` cannot express a nui Table feature (column reorder and resize, fixed columns, row headers, native cell selection, keeping the active record), that feature is built on `ui.List` with nui's own header instead.

### D8. Content callbacks run once per mount

`content func(Theme)`, `Header func(*ui.Context, Theme)` and similar become `func()`, and item and row builders take the item. They run inside the component's scope when the content mounts, so `ui.OnCleanup` in them works. The app's `Theme` reaches them by closure. `Themed` subtrees still apply because the native theme is inherited.

Amended in phase 2: the content of `FormField` and `Form`, and the items of a `FieldGroup`, take a `Theme` argument instead. It is the app's theme derived with the scope those components give (D3): the size and the group position. Built with the closed-over theme, a control would miss them.

### D9. Overlays built on MyGo bases, animated with Enter and Exit

- **Bases.** Modal, Slideover and Drawer use `ui.DialogBase`. Popover, Tooltip and the menus use MyGo's popover, tooltip and menu bases. Toast uses `ToastViewportBase`; MyGo 1.0 removed `ToastBase`.
- **Animation.** The hand-written per-frame animations (`popIn` with `ui.Local`) are replaced by `s.Enter` and `s.Exit` with `ui.Animate`, chosen per motion level. MyGo keeps leaving overlays inert and the open element unique, which the overlay-transitions spec requires.
- **One Modal function.** `ModalWithOptions` folds into `Modal(theme, open, props, content)`. Its only reason to exist was a short signature for the common case, and the props union now covers both.
- **Refusing a dismissal.** Modal keeps an internal `shown` signal between the app's `open` signal and `DialogBase`. This tells the app's own close apart from a user dismissal, so `Dismissible: false` and `OnClosePrevent` can refuse the latter while keeping the content and drafts.

### D10. i18n lookups in bindings

The catalog, the app override API and the ICU formatting are unchanged, and no message keys change. Lookups move into bindings (`message(key) func() string`, `namedMessage(key, name)`), so a language change re-translates in place. A message composed in a view body would be computed once and never update, which is why lookups must stay in bindings.

### D11. Motion

- **Levels.** The motion level is a memo of the tokens and `Preferences().ReduceMotion`.
- **Activity indicators.** Spinners, Skeleton pulses and indeterminate progress presets are `ui.Keyframes` with `RepeatForever`, played through `ui.LivePose`, and marked non-motion where the activity-indicators spec keeps them at Reduced.
- **State transitions.** Carousel, Marquee, Sidebar width, Drawer snap points and the Tabs indicator use poses or timelines driven from handlers.
- **Off.** At Off, components emit no animation attributes at all, which is how "no frames at rest" is met.

### D12. Tests and visual parity

- **Migration with the component.** Each component's tests are migrated in the same task as the component. A shared helper creates the Tester, and `clean(t, tt)` asserts that `Untracked()`, `OwnedWrites()` and `StaticEffects()` are empty.
- **Counting work.** Assertions on build counts become assertions on `Stats().Made` and `Bindings`.
- **Reading pixels and values.** Pixel reads follow `tt.Advance` past transitions. Input values are read with `AccessNamed(…).Value`, since `HasText` excludes them.
- **Dropped tests.** Tests that only asserted 0.x internals (handles, per-frame rebuild counts) are dropped, and each drop is listed in the task's notes.
- **Visual parity.**
  - **Baseline.** Before any code moves (phase 1), a git worktree of `main` at `.work/mygo-1.0/baseline/` renders the default configuration of each of the 75 showcase examples, light and dark at scale 2, into `.work/mygo-1.0/golden/`. The harness lives in the worktree and is not committed.
  - **Comparison.** On the branch, a test gated by an environment variable (as `TestRender` was in the pilot) renders the same examples and compares them with the baseline.
  - **Threshold.** Each image may have at most 0.1% of its pixels differing, or the difference has a reason recorded in the task's notes, such as anti-aliasing or a deliberate fix.
- **Spec coverage.** A table in `.work/mygo-1.0/spec-coverage.md` maps every scenario in `openspec/specs/` and in this change to the test that covers it. It is checked in the final phase.

### D13. Generators, showcase and website

- **Reading the new API.** `genshowcase`, `genwebsite` and `genskill` read the `XOptions` type behind a `Props` union for field tables and editors. They print type parameters in signatures, and treat a `Slots` field as a slot editor offering the style properties the playground spec lists.
- **Catalog templates.** All 75 are rewritten for the 1.0 API. In a template, a `nui.*Options` composite literal, or a label, that contains `{{param}}` placeholders is emitted differently for each output:
  - in the preview, as `func() nui.XOptions { return … }` reading a reactive `showcase.Config` (one signal per key);
  - in the copyable code, as the plain literal with validated Go values.

  The preview then follows parameter changes in place, and copied code stays idiomatic static code.
- **Data setup.** Parameters used by an example's data setup key a `ui.DynamicOn` around that setup. Only their change reruns it.
- **Example interface.** It becomes `View(nui.Theme, showcase.Config)`, with no Context. Background jobs are cancelled in `Dispose` and through `ui.OnCleanup`.
- **WASM smoke test.** The js/wasm preview path gets an early smoke test with the showcase framework (phase 3): one example is compiled and loaded in the browser preview. Only cross-compiling has been proven so far.

### D14. Documentation and agent guidance

- **Rewrites, with the components they describe.** `docs/` pages map to the catalog categories (`foundations.md`, `inputs.md`, `overlays-navigation.md`, `forms-data.md`, `advanced.md`). Each component group rewrites the sections, catalog guides and generated skill references for its own components. Cross-cutting pages (`options.md`, `i18n.md`, `performance.md`, the skill's `SKILL.md` and `app-patterns.md`) are rewritten with the foundation. `README.md` is rewritten with the examples.
- **AGENTS.md first.** Its section "MyGo lifecycle and interaction" is rewritten in the foundation phase, so the agents doing later phases follow the new rules. The rules about `ui.Handle`, `c.Key` and `*ui.Context` give way to rules about signals, bindings, the `BaseStyle` constraint, state-layer precedence, `c.Post` and `OnCleanup`.
- **Migration guide.** A new `docs/migration.md` maps every 0.x pattern to 1.0, following D3 to D9. The foundation phase writes its general sections, and each component group adds its components' before and after rows.
- **Compatibility page.** `docs/compatibility.md` records GTK 4.14 or newer, WebKitGTK 6.0 and the verified platforms.
- **CHANGELOG.** An Unreleased entry names the MyGo version (allowed there) and lists the breaking changes.

### D15. Pinning and retiring the pilot

- **Pinning.** The dependency stays exactly `v1.0.0-beta.8` for this change.
- **Retiring the pilot.** `internal/pilot/` is not imported by anything. Its code moves into `ui/` in phase 2. The directory is backed up outside the repository and deleted in the final phase, once nothing references it.

## Risks / Trade-offs

- **[MyGo beta churn breaks the foundation mid-migration]** → Pin `beta.8`, keep MyGo-specific code in the foundation helpers, and record every MyGo behavior the code depends on as a test that names the doc to update.
- **[Collections do not map onto MyGo's lists]** → Phase 5 spike on Listbox, SelectMenu and Table before any other collection. Fall back to `ui.List` with nui headers (D7). Re-plan the later phases if the state shape changes.
- **[Re-evaluated options re-run too much]** → Narrow projection memos (D4). Performance tests assert `Stats()` bounds for option changes, theme changes and hover.
- **[Override repetition across state layers grows styles]** → Styles are interned per window. Measure in the performance tests, and emit only the layers nui actually uses for a part.
- **[Generic signatures confuse callers]** (for example, passing `nil` options fails to infer) → The docs and migration guide show the value and function forms. A zero `XOptions{}` is the "no options" form.
- **[Test coverage silently shrinks across 695 tests]** → Spec-coverage table (D12). Every dropped test is listed with its reason. A per-phase count of tests migrated, added and dropped is kept in `.work/mygo-1.0/progress.md`.
- **[Long-lived branch drifts from main]** → Keep main free of feature work during the migration, or port fixes per phase. Either way needs the user's call on commits and merges, which this plan does not make on its own.
- **[Native behavior unverified locally]** (GTK 3 only, no desktop) → Rely on headless Tester and image parity here. Run `task test:native` and the smoke test on a GTK 4.14 desktop, and report them as not run until then.
- **[WASM previews fail at run time under 1.0]** → Smoke test with the showcase framework (D13), before the other 70 templates are rewritten.
- **[Users face a large breaking change]** → Migration guide, CHANGELOG, and before and after examples on the website. The release version is chosen at release time, with the user.

## Migration Plan

1. **Baseline.** Render the 0.11.1 golden images, and map the existing tests to spec scenarios.
2. **Foundation.** Apply the legacy tags, move the foundation in with Button, Link and Icon, and switch `genpalettes`. Add the test helpers, and rewrite AGENTS.md and the cross-cutting docs. Verify on the migrated subset.
3. **Showcase framework.** Migrate the generators with skipping, the reactive preview config, template emission, the slot editor, the parity test and the WASM smoke test. Migrate the App, Theme, Button, Link and Icon examples.
4. **Foundations components.**
5. **Collections spike.** Migrate Input, Listbox, SelectMenu and Table, and fix the state shapes.
6. **Remaining component groups**, in dependency order: inputs (with the popover base); overlays, menus and navigation; forms and data; advanced. Each group lands its tests, website examples, docs sections, skill references and parity images.
7. **Gallery, settings, data browser, examples and README.**
8. **Integration.** Confirm no file is still tagged and nothing is skipped, remove the pilot, and run the full checks, the website build, browser checks and native checks on every reachable platform.

**Rollback.** All work stays on the branch, and `main` keeps 0.11.1 until the user decides to merge. Nothing is merged partially, because the API break is all-or-nothing. If MyGo 1.0 turns out to be unworkable, the branch is abandoned with no effect on users.

## Open Questions

- The release version number, and whether to tag a pre-release while MyGo is still in beta. This is decided at release time with the user, and changes no specs or tasks.
- Which machine or CI job provides the GTK 4.14 desktop for native checks. This affects only where the verification is recorded.
