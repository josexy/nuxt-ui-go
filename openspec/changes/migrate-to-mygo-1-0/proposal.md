# Proposal

## Why

MyGo 1.0 (now in beta) replaces the immediate-mode `ui` engine that NuxtUI Go is built on with a retained, signal-based one. Views run once, state lives in signals, and only the properties bound to a changed signal update. A trial build of the library against `v1.0.0-beta.8` fails with about 2,200 compile errors in `ui/` alone. `mygo migrate-ui` would leave about 1,800 TODOs across 126 files. The library's core design (`*ui.Context` everywhere, styles resolved every frame from `Hovered()` and `FocusVisible()`, pointer-bound values, `ui.Local` and `ui.Handle` state) has no direct counterpart in 1.0. Staying on the 0.x engine means the library falls behind MyGo's supported line, its performance gains (idle views do no work) and its GTK 4 and Vulkan Linux backend.

The pilot on branch `pilot/mygo-1.0` (`internal/pilot/`) migrated the theme, the style layer, Button, Checkbox, Switch and Modal. In headless tests, a theme or option change restyled components in place without making new elements, and hover ran no bindings. Rendered output matched the previous version to 0.009% of pixels. The user accepted the pilot's three design decisions and asked to start the full migration now.

## What Changes

- **Dependency.** Move `github.com/egoist/mygo` and the `mygo` tool to `v1.0.0-beta.8`. Later betas are taken by follow-up changes, not tracked silently. The module path stays `github.com/josexy/nuxt-ui-go`; the library is pre-1.0 and releases this as a minor version with breaking changes.
- **BREAKING. Run-once components.** All 75 cataloged components and their helpers drop the `*ui.Context` parameter and `c.Key`. They make retained elements once and follow signals afterwards, so a component's elements, focus, drafts and selection survive any change of theme, options or bound values.
- **BREAKING. Theme and Tokens.** The `Theme` value type is renamed `Tokens`, with unchanged fields. `Theme` becomes a reactive handle that components read in bindings. `nui.App(config)` takes an `AppConfig`, a function returning one, or a signal of one. It follows the system appearance, the configuration and the desktop preferences without remaking anything. `Themed(theme, children)` keeps local themes.
- **BREAKING. Options as values or functions.** Each component takes `props P` with `P` constrained to `XOptions | func() XOptions`. A static literal compiles as before. A function is followed: the component updates in place, and remakes only the parts whose structure changed, such as a leading icon appearing. Labels take `ui.StringValue`.
- **BREAKING. Bound values are signals.** Values the user edits (`*bool`, `*string`, `*float64`, `*[]string`, `*Optional[Date]`, selections, open state) become `*ui.Signal[T]` or `*ui.Set[K]`. `OnChange` and similar callbacks run only for the user's edits, never for the app's writes.
- **BREAKING. Part styling through `Slots` only.** `PartStyle`, `Styles`, the `UI` fields, `Decoration.Style` and every per-component `Style func(…ui.Element)` callback are removed. `Slots map[Slot]s.Attr` replaces them: MyGo style attributes per part, merged over nui's look in every interactive state. Global per-component overrides move from `ComponentTheme.UI` to `ComponentTheme.Slots` on the tokens. `Optional[T]` stays for option fields.
- **BREAKING. State types.** `XState` types no longer hold `ui.Handle`, `ui.ListState`, `ui.Selection`, `ui.OutlineState` or `*ui.ScrollState`. They hold signals and sets, or are removed where 1.0's widgets keep that state themselves. `ReturnFocus *ui.Handle` becomes `ReturnFocus *ui.Element`, which the app fills with `.Ref`. Without it, an overlay returns focus to the element that had it before opening. Table, Tree, Listbox and the other list components take their items as a slice, a function or a signal, plus a key function. This replaces `SetRows` and `SetBorrowedRows`, and their row height, `NearEnd` and `EndReached` settings move onto the component.
- **BREAKING. Callbacks that built content** (`content func(Theme)`, `Header func(*ui.Context, Theme)`, row and item builders) become `func()` or take the item. They run once per mount.
- **BREAKING. Platform.** Through MyGo, Linux needs GTK 4.14 or newer, and WebKitGTK 6.0 for web views. Ubuntu 22.04, which the compatibility page records as verified, is no longer supported.
- **Unchanged look and behavior.** Nuxt UI v4 appearance, the motion levels, accessibility roles and announcements, popup placement, IME handling and i18n keep their current specs. Only wording tied to "builds" and removed APIs changes.
- **Tooling and content.**
  - `genpalettes` emits `style.Color`.
  - The showcase, website and skill generators and the 75 catalog templates move to the run-once model.
  - The Gallery, the examples, `docs/`, `README.md`, the `nuxt-ui-go` skill and `AGENTS.md` are rewritten for the new model.
  - A migration guide for library users and a CHANGELOG entry are added.
  - The pilot directory is removed once its code is in `ui/`.

## Capabilities

### New Capabilities

- `theming/app-theme`: how a window's theme is configured and followed. Covers `App` with a value, function or signal; the system appearance, the mode and the desktop preferences; local `Themed` subtrees; per-component defaults; and the guarantee that theme changes restyle components in place.
- `components/reactive-options`: how components take their options and labels, as values set once or functions followed, and what a change does: updating in place, remaking only parts whose structure changed, and never re-running callbacks.
- `components/state-binding`: how components read and write app state. Covers signals and sets for edited values and open state, callbacks for user edits only, and state that lives with the component instead of in handles.
- `components/part-styling`: how apps restyle a component's parts with `Slots`, at the instance and as theme-wide defaults, and how overrides combine with nui's interactive looks.

### Modified Capabilities

- `motion/animation-control`: motion levels are resolved from the followed theme rather than per build, and "no rebuilds or frames at rest" is stated as no bindings run and no frames painted. Scenarios use the new `App` signature.
- `motion/color-transitions`: Off and text-only colour changes are stated without view builds.
- `motion/activity-indicators`: the idle Marquee scenario is stated without view builds.
- `motion/state-transitions`: Tabs indicator overrides use `Slots` instead of `UI[Indicator]`. The Carousel scenario counts pages made, not built.
- `focus-scrolling`: "focus kept across rebuilds" becomes focus kept while options or bound values change.
- `table-incremental-loading`: `EndReached`, `NearEnd` and app-driven scrolling are on the Table rather than `TableState.List`, and rows change through the Table's items instead of `SetRows`.
- `table-row-height`: row height is a Table setting rather than `TableState.List.RowHeight`.
- `table-change-reporting`: app writes to rows, selection, sort and layout, not view rebuilds, call no callbacks.
- `accessibility/live-status-announcements`: messages are not repeated when unrelated state changes, instead of when the view rebuilds.
- `accessibility/structural-roles`: the landmark role is replaced on the returned element when it is made, not "in the same build".
- `website/component-playground`: the All fields editor edits `Slots` as per-part style attributes. Changing a parameter keeps the example's state.

## Impact

- **Code:** all of `ui/` (about 24,000 lines of source and 29,000 lines of tests, 695 test functions), `ui/locales` (unchanged keys), `icons/lucide` (generated code unchanged), `internal/cmd/{genpalettes,genshowcase,genwebsite,genskill,sitepreview}`, `internal/showcase` including `catalog.json` and `preview/`, `internal/gallery`, `internal/settings`, `internal/databrowser`, `examples/*`, and `internal/pilot` (removed).
- **Public API:** every exported component function, Options type, state type and the theme types change, as listed above. Apps migrate by following the new migration guide. `go.mod` gains no new direct dependencies.
- **Docs and website:** `docs/*.md`, `README.md`, `CHANGELOG.md`, `AGENTS.md`, `docs/compatibility.md` (platform table and verification records), the bilingual guides in `catalog.json`, the generated website pages and WASM previews, and the `skills/nuxt-ui-go` references.
- **Verification:** `task verify`, `task lint:go`, `task website:check` and `task website:build` go green again only at the end of the migration. While it runs, unmigrated files are excluded by a build tag, so `go build ./...` and `go test ./...` keep passing (see design). Native checks need a desktop with GTK 4.14 or newer; checks that cannot run are reported.
- **CI:** the Linux job keeps its Pango and font packages for headless tests. Native jobs, where they exist, need GTK 4 packages.
