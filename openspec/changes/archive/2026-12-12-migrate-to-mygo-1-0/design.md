# Design

## Context

The [proposal](proposal.md) defines the supported scope. The [checklist](tasks.md) records progress. For the current API and platform limits, see the [migration guide](../../../../docs/migration.md) and [compatibility notes](../../../../docs/compatibility.md).

All 75 entries remain in the catalog. The original inventory of 695 UI tests, 88 showcase tests and 46 Gallery tests is a baseline for tracking coverage. Test names and file counts may change as scenarios are consolidated.

## Goals / Non-Goals

**Goals:**

- Finish the retained migration of the existing component catalog with Nuxt UI-like appearance and dependable basic interaction.
- Reuse native behavior and the completed reactive foundation; fix library defects within that boundary.
- Keep the migrated subset buildable and its supported-contract tests passing at each phase.
- Keep lifecycle diagnostics clean and asynchronous ownership explicit.
- Make every deliberate removal, native limitation and test disposition reviewable.

**Non-Goals:**

- Compatibility with the old Context, handle, state-container or per-frame API.
- Reimplementing a table, tree selection engine, popup focus engine, drag/snap physics or remote-query scheduler to restore the approved removed features.
- Exact pixel equality with the previous renderer, old animation trajectories/deadlines, or preserving a closed overlay's local state through reopening.
- Adding new components, replacing nui styling with native default looks, or inventing new options beyond the migrated supported contract.
- A dependency fork, personal module replacement or implicit upgrade beyond `go.mod`.

## Decisions

### D1. Migrate in place

The migration used the temporary `nui_legacy` build tag to keep partially migrated packages buildable. The tag is retired. The public package stays in `ui/`, and the previous implementation is available from the merge base in Git.

The generators now require every catalog entry to resolve to public Go declarations. Run `go generate ./...` for the pinned assets and configuration types, then `pnpm --dir website prepare:site` for the compiled examples and website. Run `go run ./internal/cmd/genskill -check` to check the standalone references.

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
| Legacy date/time values and ranges | `*ui.Signal[time.Time]`, `*ui.Signal[ui.DateRange]`; native required single values and optional ranges |
| `ui.Handle`, `ui.Local`, `ui.ListState`, `ui.Selection`, `ui.OutlineState`, `*ui.ScrollState` in `XState` | removed; state kept inside the component, or a signal or set the app passes |
| `ReturnFocus *ui.Handle` | `ReturnFocus *ui.Element`, filled by the app with `.Ref` |

- **Signals are written only from handlers.** nui writes the user's edits to the bound signal from its own handlers and calls `OnChange` there. It never watches the signal to emit callbacks. That is what makes app writes silent (state-binding spec). The approved native text undo/redo exception restores the bound value without OnChange; other effective editing actions still notify once.
- **Native text undo/redo exception (approved 2026-12-10).** Use the official runtime without patches. Guard Input/Textarea value, caret, history and callback silence with a focused limitation test naming compatibility, input, migration and bilingual reference documentation to revisit when upstream changes. Applications needing every value change can observe their signal, including application writes. That observation includes changes outside user editing. Do not implement a private undo stack, key-only workaround or callback-generating signal bridge.
- **Some `XState` types remain.** An `XState` type stays only where it carries app-facing data that is not one value: field errors in `FormState` or application-owned command results. Its fields become signals. Toast queue state stays entirely native. Each component group's task fixes its final state shape.
- **Return focus.** Let native dismissal restore focus. Apply a configured `ReturnFocus` to the still-mounted target after native restoration, preserving the closing action's keyboard or pointer feedback (D16). Discard stale requests on reopen or unmount.

- **FileUpload cancellation (approved 2026-12-11).** FileUpload's approved cancellation boundary uses its own Disabled or the enclosing nui FormField's Disabled. A plain native ancestor's disabled state only blocks input; it does not cancel asynchronous work. Keep the Context in the mounted view, publish inspected metadata with Context.Post, and cancel/reject by context plus generation on replacement, explicit disabling and unmount. Applications share disabling signals where both interaction and work should stop. FileUploadState keeps signals and cancellation data, never a Context or Element. Native status regions follow locale and content without repeated announcements on presentation changes.

### D7. Collections over MyGo's data-driven lists, de-risked first

- **Reactive items and stable keys.** Collection components take items as a slice or tracked value and use unique business identities. Application publication replaces legacy submission containers; callers publish immutable snapshots instead of mutating slices behind the binding. Preserve matching rows and state. Validate only when data changes, not on unrelated updates.
- **Table.** Use the native table and its supported column and selection capabilities. Keep the migrated sort signal, manual sorting, column-layout signal, row height, loading callbacks and element-based scrolling. `SetRows`, `SetBorrowedRows` and `KeyedTableState` are replaced by item bindings. Retain the effective-change callback rules already implemented; the focus limitation is not a reason to weaken them.
- **Table focus limitation.** With default selection presentation, a popup anchored to the table root can make rows use inactive colors even while the popup is logically associated with the table. Record that behavior in compatibility/migration docs and a focused limitation test naming the docs to revisit. Verify selected keys, active record, text contrast, restoration after close and other table instances. Do not force a keep-accent option globally, patch the runtime, or replace Table with List plus a custom header to hide the difference. Explicit caller selection styling remains authoritative.
- **Tree.** Use the native data-driven hierarchy, selection and expansion sets. Remove propagation/bubbling and their mixed-descendant caches. Children are application data; the application loads them and publishes a new snapshot. No component-owned lazy-load tickets, retry scheduling or hidden request lifecycle remains. Native virtualization and stable identities stay required.
- **Search.** Keep the migrated choice-search workers and cancellation logic. CommandPalette reuses this infrastructure for local search and grouping. Remote results, pending state and errors are application-owned reactive inputs; remove the separate public `CommandIndex`, `NewCommandIndex`, `QueryState` and query-ticket orchestration APIs. Preserve safe IME handling, action identity and shortcuts.
- **Background work still owned by the library.** Shared local search and file reading capture the mounting context, publish through `c.Post`, cancel on cleanup and reject obsolete results. Moving remote I/O to applications does not waive these obligations for retained workers or copied asynchronous examples.
- **Spike closure.** Task 5.5 records the supported native shapes and known limits, with no automatic custom-widget fallback. A newly discovered unsupported feature is documented and reconciled against this scope; an implementer must not silently remove another core behavior.

The collection spike fixes the following state ownership for the remaining tasks. A `ui.ListValue[T]` input means a slice or tracked function/signal/memo returning a slice. Signals holding slices publish immutable snapshots, with an explicit equality function where needed; the component never relies on a hidden submission revision.

| Component / task | Data and identity | Application state | Instance state / native foundation |
| --- | --- | --- | --- |
| Table (5.4) | `ui.ListValue[T]`, `key func(T) K`, `[]TableColumn[T]`; K is a string or integer including named types | `Selected *ui.Set[K]`, `Active *ui.Signal[K]`, `Sort *ui.Signal[ui.SortOrder]`, `SortBy *ui.Signal[[]ui.SortOrder]`, `Columns *ui.Signal[ui.TableLayout]`, `Cells *ui.Signal[ui.ColumnRange]` | Native Table; nil bindings create instance state; `.Table.Rows` supplies scrolling and focus |
| Listbox / SelectMenu (5.3 / 6.5) | `ui.ListValue[ListboxItem]`, stable non-empty `ID` | Single `*ui.Signal[string]` or multiple `*ui.Set[string]`; optional search/open signals | Native List plus the shared local-search worker; SelectMenu composes the same list inside Popover |
| Select / InputMenu (6.5) | Reactive `[]Option[T]` or rich menu items; unique reflexive typed values or stable IDs | Single value signal; ordered multiple values use `*ui.Signal[[]T]`; query and optional open state are signals | Trigger/editor, highlight, popup scroll and query cache belong to the mounted instance; no SelectState/SelectionState submission container |
| Tree (8.6) | Reactive roots and immutable child snapshots, stable non-empty node IDs | Single selection signal or multiple-selection set; expanded IDs in `*ui.Set[string]` | Native Tree/TreeBase data-driven hierarchy; each selection is independent of descendants |
| CommandPalette (9.1) | Reactive actions with stable IDs; grouping and matching use the shared choice-search worker | Opening/query signals; optional `Results *ui.Signal[CommandResults]` publishes Query/Parent/Items/Pending/Error; OnParentChange exposes nested navigation | Highlight and navigation belong to the instance; no public index or remote scheduler. Applications cancel and check request generations, including repeated identical queries; native undo/redo silently updates the query signal |
| NavigationMenu (9.2) | Immutable NavigationItem snapshots with unique IDs across the tree | Active-ID signal and expanded-ID set; nil expansion is instance-local; replaces NavigationState | Native focus group, keyed buttons and private popup signals stay with the instance; DropdownMenu/Popover/Tooltip and native collapse/chevron feedback are reused. Header/Footer builders take `func(Theme)` and retain their mounted regions |

Table's state bindings and positional value/selection bindings are borrowed when an instance mounts; their values continue to update. Replacing those binding objects or changing a structural mode uses a narrowly keyed `DynamicOn`, while theme, height, loading and ordinary presentation options stay bound in place. Options such as Listbox.SearchTerm can explicitly support lending a different signal, as documented by their component. Row builders receive their item and run once per mount. `PreventDefault` continues to cancel supported selection actions before callbacks. Local-search workers and application-owned remote/child-loading examples must cancel on cleanup and reject stale results.

Verified Table limits and evidence: root-anchored popup selection may become inactive; explicit `KeepAccent` remains caller-owned; a separator is one DIP using native style bindings. Default row virtualization still constructs all columns of visible rows (the 640-DIP, 100,000-row fixture mounted 55/550/2,200 custom cells for 5/50/200 columns). The manual-sort example publishes through captured `Context.Post`, cancels its worker on unmount and rejects obsolete generations. Tests, visual review, browser results and the unverified final native separator check are recorded in `.work/mygo-1.0/5.4-verification.md`. Effective scenario and historical test dispositions are maintained separately from verification status in `.work/mygo-1.0/spec-coverage.md` and `progress.md`.

### D8. Content callbacks run once per mount

`content func(Theme)`, `Header func(*ui.Context, Theme)` and similar become `func()`, and item and row builders take the item. They run inside the component's scope when the content mounts, so `ui.OnCleanup` in them works. The app's `Theme` reaches them by closure. `Themed` subtrees still apply because the native theme is inherited.

Amended in phase 2: the content of `FormField` and `Form`, and the items of a `FieldGroup`, take a `Theme` argument instead. It is the app's theme derived with the scope those components give (D3): the size and the group position. Built with the closed-over theme, a control would miss them.

### D9. Overlays built on MyGo bases, animated with Enter and Exit

- **Bases and appearance.** Use DialogBase for Modal, Slideover and Drawer, the native popup/menu/tooltip bases where applicable, and ToastViewportBase. Style them with nui parts and use supported native enter/exit transitions.
- **Lifetime.** Keep state while an overlay remains open across theme, option and geometry updates. After an actual close, the next opening may create fresh content, even during the outgoing visual transition. Do not keep a hidden live subtree or reproduce an interrupted animation just to preserve the previous opening's scroll/draft state. Application-owned signals survive normally.
- **Input and focus.** Leaving visuals accept no input or accessibility focus. A new opening has at most one interactive panel. Closing restores a valid trigger or explicit return target through native behavior; core input/focus failures remain defects. Motion or an absent return target must not focus an expired element.
- **Timing.** Do not require old millisecond deadlines, frozen exit geometry, click-through in the same host event, or continuation from the exact interrupted pose. Verify dismissal, the eventual settled state, and focus restoration at native lifecycle boundaries. At Off, omit motion; Reduced omits spatial movement.
- **Controlled dismissal.** Keep dismissibility and its prevent-close behavior with a small open-signal adapter when required. Ordinary close/open and Escape outside IME composition remain supported. For Popover, bind `PopoverOptions.Disabled` to the same application-owned disabled/loading flag as the anchor: true closes and blocks opening even if Dismissible is false. Native anchor disabling alone is not a popup-close signal; do not inspect private native state or maintain a global element-state registry.
- **Popover creation-time configuration (approved 2026-12-10).** The mounted anchor is fixed. Native `Placement`, `Offset` and `MatchAnchor` are read for each opening; changing them takes effect on the next opening or an explicit keyed remount. Replacing the anchor likewise closes/remounts the popup. Same-anchor movement/resizing and bound Width, MaxHeight, label, theme, disabled state, dismissibility and styling keep the active content mounted. Update the showcase to demonstrate same-anchor geometry instead of promising in-place anchor replacement. Local focus, selection and scroll are not preserved across this explicit lifetime boundary; application-owned signals are.
- **Native Tooltip (approved 2026-12-10).** Use TooltipBase for native hover/keyboard opening, suppression, timing and placement. Retain only Disabled, MaxWidth, Kbds and Decoration in TooltipOptions; text stays reactive. Remove Open, Placement, Offset and DelayDuration with callers, editors and migration guidance. A disabled anchor may still show a native explanation; explicitly set TooltipOptions.Disabled to suppress it. Verify native hover/focus/Escape behavior, inert content, motion preferences and cleanup without legacy timing or forced-opening tests.
- **Native Toast (approved 2026-12-11).** Use ToastViewportBase and the window's native notification queue. ToastOptions retains ID, Title, Description, Color, Timeout, Action, OnAction and OnClose. ToastViewport controls Position, Width and common Slots, including its native close button. Remove Progress/ProgressOptions, Limit, Actions/ToastActionOptions, Avatar/Icon, Orientation, per-toast Close/CloseOptions/CloseIcon and per-toast styles. The native API no longer exposes an extension payload or remaining time; do not replace them with a registry or duplicated queue/timer. Keep native newest-three display, same-ID replacement, expiry, hover/focus pause, native action/close callback counts and Full/Reduced/Off entry/exit. Replacing a toast can mount fresh content. Toast and CloseToast remain action/service calls on the captured window Context; ToastViewport is a run-once component.
- **Public API.** Fold ModalWithOptions into Modal and keep optional element-based ReturnFocus. Drawer is a bottom sheet with controlled open state; remove SnapPoints, OnSnap, drag thresholds and drag-to-dismiss/resize behavior. Slideover and Drawer may share thin dialog composition.

- **Native date/time inputs and calendars (approved 2026-12-11).** Calendar uses native single-date/range selection; InputDate and InputDateRange use popup calendar selection instead of date segments; InputTime edits native hours/minutes and the regional AM/PM period. Bind time.Time and ui.DateRange signals directly. Remove optional single-date/time values, ReadOnly, date-segment typing/paste, custom steps/snapping, seconds editing, per-day/time predicates and range limits, month/year picker views and custom cell/segment builders/styles. Keep native theme, disabled state, focus/keyboard operation, effective callbacks and Root styling; regional formats own week starts and hour cycle. Application/Form validation owns business limits; keep upstream unchanged.
- **ColorPicker native change paths.** Retain the native color panel, nui RGBA number fields and local notification throttling. Native HEX history can invoke the native color callback; RGBA number history follows the silent numeric undo/redo path while synchronizing the color. Application overwrites win over queued channel updates and cancel stale notifications. Keep native SV geometry and scoped themes; no upstream changes.
- **Native PinInput (approved 2026-12-11).** Compose the native OneTimeCodeInput with an isolated nui theme. Keep Length, Numeric, Mask, Disabled, Color, Size, Highlight, grouping and effective user callbacks; native editing owns cell selection, composition, paste, masking and caret feedback. Remove Variant, Placeholder and ReadOnly, with Root as the sole supported style slot. Native grouping uses dashes and native cell geometry; the removed Item/Label/SeparatorSlot custom renderer is not reimplemented. Ordinary supported presentation changes retain the mounted native editor; app assignments remain silent.

### D10. i18n lookups in bindings

The catalog, the app override API and the ICU formatting are unchanged, and no message keys change. Lookups move into bindings (`message(key) func() string`, `namedMessage(key, name)`), so a language change re-translates in place. A message composed in a view body would be computed once and never update, which is why lookups must stay in bindings.

### D11. Motion

- **Levels and styles.** Follow Full, Reduced and Off through the theme and the window's effective motion preference (D16). Reuse cached native transitions, poses and activity loops where they directly express a component's look. Already migrated color and activity effects remain.
- **Basic state transitions.** Switch, Tabs, disclosure, Sidebar and chevrons can use native transitions toward their final state. Require correct targets, visible focus and settlement, not old paths, exact intermediate pixels or fixed completion timestamps.
- **Carousel.** Keep page binding, arrows, keys, dots, orientation, writing direction and optional autoplay. Remove WatchDrag and the drag/release machinery. Use a basic page transition at Full; Reduced/Off can change pages immediately. Do not require a particular pair or number of mounted pages; avoid eagerly constructing an unbounded collection.
- **Drawer.** Opening and closing use its dialog transition. There is no snap-point state or gesture physics to migrate.
- **Reduced and Off.** Reduced suppresses spatial motion; optional fading uses native support. Off schedules no component animation or autoplay. Turning Off during an existing transition settles it through supported native cancellation/completion, without restarting motion or discarding an editor's state merely for the preference change.
- **Activity ownership (approved 2026-12-11).** Carousel and Marquee use explicit Disabled or Active inputs to stop automatic activity; native ancestor Disabled suppresses input but is not a timer/animation subscription. Share the application flag when these behaviors must agree. nui form-scope disabling can be observed directly. Native animation/timer behavior is guarded by a limitation test. Carousel accepts an index signal with optional Paused signal and immutable keyed items; Marquee accepts a phase signal with optional Paused signal. Marquee phase assignments are normalized, while the signal receives snapshots on pause or configuration changes; native paint-time values carry travel between those snapshots. ContentKey remounts presentation copies and resets phase.
- **Idle.** Settled effects stop requesting frames. Native behavior and measured work take precedence over claims based on the old renderer's build counters.

### D12. Tests and visual parity

- **Tests move with components.** Keep observable tests for the revised contract; use the retained Tester and `clean(t, tt)` to check Untracked, OwnedWrites and StaticEffects. Application writes stay silent and effective user actions notify once except the approved native text undo/redo OnChange limitation. Use Stats to measure the work the retained engine actually performs.
- **Disposition audit.** Treat the effective spec as main requirements overlaid by this change's ADDED/MODIFIED/REMOVED operations, not as the union of old and new scenarios. For every historical test/scenario record one disposition: retained with a passing test; replaced with a named current scenario/test; removed with an exact approved feature removal and migration note; or native limitation with a reproducer, documentation and verification status. A failure without one of those resolutions stays open.
- **Visual acceptance.** Render all 75 showcase defaults in light and dark. Check Nuxt UI-like palette, typography, spacing, radii, sizes, variants and important states, and reject clipping, overlap or unreadable labels. Use the existing golden images and comparison helper as diagnostic evidence. Remove the old 0.1% gate; do not manufacture equality by hiding pixels or adding arbitrary per-image exceptions. Record intentional/native visual differences with their reason.
- **Performance.** Retain meaningful identity, visible-row work and idle-work regressions. Representative large fixtures validate the supported collection paths. Measure large-data timing matrices when making those performance claims; do not recreate removed modes for a legacy benchmark. Separate changed-data/search work from steady bindings and paint work.
- **Checks.** Follow current repository Go, generator, website, browser and native requirements. Race checks apply to retained workers where supported. Each unavailable platform/interaction check records its environment and the claim left unverified. Headless rendering is not evidence of native interaction.
- **Progress.** Keep `.work/mygo-1.0/spec-coverage.md` and `progress.md` as the evidence inventory. Counts may change; completeness means every relevant row has an honest disposition, not that every old test exists unchanged or that every historical requirement passes.

### D13. Generators, showcase and website

- **Current API.** Generators read the Options type behind each Props union, generic signatures and documented part slots. All 75 catalog entries must generate by the end; keep source-generated outputs and standalone skill references synchronized.
- **Editor boundary.** Keep working quick parameters and slot property editors. Maintain complete API references, but only supported scalar, enum, simple data and style fields require interactive controls. Callbacks, signals, native objects and unsupported nested structures may be reference/example-only with a localized explanation. Do not expose a control that silently ignores its value or advertise removed fields.
- **Template emission.** A parameterized Options literal or label becomes a tracked function in the preview and a validated static value in copied code. Explicit false, zero, unset and cleared values keep their meaning for editable fields. Preview and copy code use the same confirmed effective configuration; unsupported overrides fail clearly.
- **State.** Theme, palette, language and supported presentation edits update a running preview in place. Data-setup parameters may replace their keyed collection setup while keeping unrelated state. Reset intentionally starts a fresh example. Closing and reopening an overlay follows D9, including within a preview.
- **Examples.** Keep View(theme, config), cleanup on disposal/unmount and the migrated runtime. Examples of remote search or Tree loading put request ownership in application code with cancellation and stale-result rejection. Keep common examples small; use focused Go examples for advanced composition instead of a universal callback editor.
- **Verification.** Check supported editor configurations, bilingual limitations, standalone snippet compilation and the affected browser interactions. Full API reference coverage and interactive editor coverage are distinct inventories.

### D14. Documentation and agent guidance

- **Rewrites, with the components they describe.** `docs/` pages map to the catalog categories (`foundations.md`, `inputs.md`, `overlays-navigation.md`, `forms-data.md`, `advanced.md`). Each component group rewrites the sections, catalog guides and generated skill references for its own components. Cross-cutting pages (`options.md`, `i18n.md`, `performance.md`, the skill's `SKILL.md` and `app-patterns.md`) are rewritten with the foundation. `README.md` is rewritten with the examples.
- **AGENTS.md first.** Its section "MyGo lifecycle and interaction" is rewritten in the foundation phase, so the agents doing later phases follow the new rules. The rules about `ui.Handle`, `c.Key` and `*ui.Context` give way to rules about signals, bindings, the `BaseStyle` constraint, state-layer precedence, `c.Post` and `OnCleanup`.
- **Migration guide.** A new `docs/migration.md` maps every 0.x pattern to 1.0, following D3 to D9. The foundation phase writes its general sections, and each component group adds its components' before and after rows.
- **Compatibility page.** `docs/compatibility.md` records GTK 4.14 or newer, WebKitGTK 6.0 and the verified platforms.
- **CHANGELOG.** An Unreleased entry names the MyGo version (allowed there) and lists the breaking changes.

### D15. Keep the dependency reproducible

Use the official dependency pinned in `go.mod` for the library, examples, generators and `go tool mygo`. The pilot has been retired and all callers use `ui/`.

### D16. Upgrade the official runtime and tool

The module and CLI move together from `c4f77ec` to the [December 11 release](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.11) at `3913640`. The Go 1.27.3 minimum, tool directive and other dependency versions stay unchanged.

#### Release history since MyGo v1.0.0-beta.8

| Upstream release | Changes relevant to nui |
| --- | --- |
| [December 9, a2ee244](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.9) | Fast wheel scrolling, reduced-motion repainting, disabled choice group indexing and Tester isolation improved. Native mobile sheets remain outside the desktop scope. |
| [December 9, b2e5bae](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.10) | Built-in controls follow scoped radii. Textarea scrollbars handle drags, pointer coordinates account for transforms and native choices filter less often. Windows gains precision touchpad scrolling and a startup flash fix. Linux preserves input order after paste. |
| [December 11, 3913640](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.11) | Focus visibility, shortcuts, table layout and desktop input modes changed. Size and scroll updates share a batch. Inert overlays yield keys and closing a window releases its timers, frame loops and scroll bindings. The desktop build tag for excluding web views now covers Linux and macOS too. |

InputNumber already sets `KeyboardDecimal`. Windows and macOS initially select alphanumeric mode for that hint and restore the previous mode on blur. Windows also suppresses IME composition in secure fields. See [platform coverage](../../../../docs/compatibility.md#requirements-and-platforms) for the limits of desktop verification.

#### Trial and outcome

The trial at `f3c8ce6` isolated the dependency change with a temporary module file on Windows amd64. The following eight tests passed on the original pin and failed with the new runtime. All eight now pass. The migration tool proposed the same edits under both pins, so the fixes were limited to the affected interaction paths.

| Regression | Tests |
| --- | --- |
| Keyboard focus after a click | `TestPointerAndKeyboardFocusRings`, `TestKeyboardAfterPointer` |
| Keyboard focus on overlay return | `TestDatePopupPointerThenKeyboardFocus`, `TestSubmenuActivationReturnsFocus`, `TestPopupTriggerFocusAfterSelection`, `TestShellCompactPopupPointerAndKeyboardRings`, `TestOverlayDismissalRestoresKeyboardIndicator` |
| An editor consumed a letter previously expected to trigger a window shortcut | `TestMenuFilterLeavesCharacterKeysToEditor` |

#### Interaction decisions

- [Focus](https://github.com/egoist/mygo/pull/3369) preserves the current ring state. Handled keyboard actions request `FocusVisible` on the focused control. Pointer actions leave it unset. `PreventScroll` works independently. Capture the actual rendering before using `Tester.Focus` as a keyboard reference.
- Overlay return follows the dismissal method. Only an accepted keyboard dismissal promotes the ring. Preserve nested editor focus during composition or refused dismissal. Discard pending requests on reopening or unmount.
- [Editable filters](https://github.com/egoist/mygo/pull/3263) receive typing keys first. Verify text, focus and callback counts. Single-letter shortcuts remain available outside the editor, and unclaimed Ctrl or Command combinations work while editing.
- [Native Table](https://github.com/egoist/mygo/pull/3305) handles scrollbar space and row focus on right-click. Native widgets follow scoped radii unless explicitly styled. Disabled opacity defaults to 50%. `App` follows the [window’s motion preference](https://github.com/egoist/mygo/pull/3295) subject to theme reduction and Off.
- Keep optional editing, tab dragging and closing, scroll following, nearest-container scrolling, suggestions and extra theme controls outside the nui API. Preserve row typeahead, custom toast content and cleanup on window close.

The [documented limitations](../../../../docs/compatibility.md) still apply to native undo and redo, IME cancellation, Table popup selection and disabling a Popover anchor.

## Risks / Trade-offs

- **[Applications depend on removed features]** → Document each removal and its replacement in the component task, bilingual examples and migration guide. Keep unsupported options out of the public API instead of accepting them silently.
- **[Native behavior differs]** → Preserve Nuxt-like styling and test basic interaction. Table popup emphasis, text undo/redo OnChange omission, and Popover explicit disabling/creation-time anchor and placement are the explicitly approved native boundaries. Other core input or lifecycle defects remain blockers.
- **[Tests are dropped without a replacement contract]** → D12 requires an exact disposition tied to the approved scope; unexplained failures remain unfinished.
- **[Native transition behavior differs across platforms]** → Test settled states and safe input/focus, report platform evidence, and avoid promises of identical intermediate frames.
- **[Reactive option or style changes rebuild too much]** → Keep the completed narrow bindings and part layering. Check stable identity and lifecycle diagnostics in meaningful component regressions.
- **[Remote I/O moves into examples]** → Show a small application-owned request pattern with cancellation and stale-result rejection; keep shared local-search workers maintained.
- **[Branch or upstream changes during migration]** → Limit the upgrade to D16. If verification blocks adoption, keep the prior module files and their matching focus behavior together until the regression is resolved. Preserve unrelated work and the failing evidence.
- **[Unavailable desktop or browser checks]** → Record each unverified check and its environment. Do not replace interaction evidence with first-frame or compilation claims.

## Verification

Use the [repository checks](../../../../AGENTS.md#formatting-and-verification) and record platform limitations alongside the results.

## Open Questions

- The library release number and whether to publish a prerelease are release-time decisions; they do not change this implementation scope.
- Which additional Linux/macOS desktop environment provides native evidence is a verification logistics decision. Record unavailable platforms until that evidence exists.
