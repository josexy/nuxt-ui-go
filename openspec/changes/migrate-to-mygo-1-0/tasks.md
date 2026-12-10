# Tasks

Conventions for every task:
- Run `go` with `CGO_ENABLED=0`, except `-race`, which needs CGO.
- Set `MISE_GO_VERSION=1.27.3` before `task fmt`, `task lint:go` or `task verify`.
- Write logs to `.work/mygo-1.0/logs/<task>.log`.
- **Migrating a file** means four steps:
  - rewrite it for the 1.0 API (design D3 to D11), using `git show main:<path>` as the reference;
  - remove its `//go:build nui_legacy` line;
  - move its tests out of the tagged test files into untagged ones, rewriting them for the 1.0 Tester (D12), with `clean(t, tt)` at the end of each UI test;
  - list any test it drops, with the reason, in `.work/mygo-1.0/progress.md`.
- **Migrating a catalog entry** means four steps:
  - rewrite its template for the 1.0 API (D13);
  - update its bilingual `description`, `guide` and `note`;
  - regenerate with `pnpm --dir website prepare:site`;
  - check the skill reference with `go run ./internal/cmd/genskill -check`.
- **Parity** means `NUI_PARITY_BASELINE=.work/mygo-1.0/golden go test ./internal/showcase/preview -run TestParity` passes for the named examples, or each difference over 0.1% has a reason recorded in `progress.md`.

## 1. Baseline and inventory

- [x] 1.1 Add a git worktree of `main` at `.work/mygo-1.0/baseline`, and write an uncommitted harness there that renders the default configuration of every showcase example with the 0.11.1 Tester, light and dark at scale 2, into `.work/mygo-1.0/golden/`. Verify that 150 PNGs exist and that rendering twice gives identical files.
- [x] 1.2 Write `.work/mygo-1.0/spec-coverage.md`, mapping every scenario in `openspec/specs/**` and in this change's delta specs to the test that covers it today, or to "new". Verify that its row count equals the number of `#### Scenario:` lines in those files.
- [x] 1.3 Write `.work/mygo-1.0/progress.md`, listing every test function of the `ui`, `internal/showcase` and `internal/gallery` tests by file, with columns for migrated, dropped and reason. Verify that the totals are 695, 88 and 46.

## 2. Foundation

- [x] 2.1 Add `//go:build nui_legacy` to every `.go` file in `ui/`, except `palette_gen.go` and `doc.go`. Add it to every package that imports `ui`: `internal/showcase/...`, `internal/gallery`, `internal/settings`, `internal/databrowser`, `examples/*`, and the `internal/cmd` tools that import `ui`. Verify that `go build ./...`, `go vet ./...` and `go tool mygo vet .` pass, and that the tagged-file list is saved in `progress.md`.
- [x] 2.2 Move the pilot's theme into `ui/theme.go`, replacing the old `theme.go` and `scope.go` (D3). This covers `Tokens`, `Theme` with `Get`, `Peek`, `Style` and `WithComponent`, `AppConfig` and `AppConfigValue`, `App`, `Themed`, `Light`, `Dark`, `NewTokens`, `DefaultApp` and `FollowPreferences`, and pushing the native theme. Verify with tests for every app-theme scenario except the one that needs Modal (that one lands in 7.1): static configuration, configuration signal, system switches to dark with zero elements made, forced mode, text scale, a MyGo `ui.Checkbox` in the red palette, a derived theme following the appearance, a muted caption, and a clean component tree.
- [x] 2.3 Move the pilot's style layer into `ui/style.go` (D5). This covers `Optional` and `Set`, the enums, all existing `Slot` constants, `Slots`, `ComponentTheme{Color, Size, Variant, Slots}`, `Decoration{Slots}`, the private `part` recipe type, per-state resolution with diffs, slot overrides repeated in each emitted state layer, and transitions cached per duration and level. Verify with unit tests for state diffing and override layering, and that `PartStyle`, `Styles` and `UI` appear nowhere in the untagged code.
- [x] 2.4 Move the pilot's i18n bindings into `ui/i18n.go` (D10). Keep the embedded catalog, `SupportedLocales` and the app override API. Verify that the existing i18n tests are migrated and pass, that a language switch re-translates a bound message with zero elements made, and that `ui/locales/*.json` are unchanged.
- [x] 2.5 Migrate the shared helpers `line.go` and `live_status.go`. Status regions keep their identity through a stable element instead of a key. Verify with helper tests: a status text changed in place is announced once, and an unchanged one is not announced again.
- [x] 2.6 Change `internal/cmd/genpalettes` to emit `s.Oklch(…)` and regenerate `ui/palette_gen.go` with `go generate ./...`. Verify that running the generator twice produces no diff, and that a test finds every palette shade equal to the pilot's copied values.
- [x] 2.7 Add `ui/helpers_test.go`, with the Tester constructor, `clean(t, tt)` (checking `Untracked`, `OwnedWrites` and `StaticEffects`), and pixel and tolerance helpers. Verify that the foundation tests use it and that `go test ./ui/...` passes.
- [x] 2.8 Migrate `button.go` (Button, Link, Icon) from the pilot, adding what the pilot left out: Avatar, the `Active*` options, and ButtonGroup and FieldGroup inheritance. Verify with the migrated tests plus:
  - every reactive-options scenario except the Modal and Select ones, which land in 7.1 and 6.5;
  - every part-styling scenario, using Button for the Badge, Card and Checkbox cases until 4.x and 6.2 add theirs;
  - the per-component defaults scenarios.
- [x] 2.9 Rewrite the "MyGo lifecycle and interaction" section of `AGENTS.md` (D14). Rewrite `docs/options.md` (the props union, `Optional`, `Slots`), `docs/i18n.md`, `docs/performance.md` (Stats-based costs) and the platform rows of `docs/compatibility.md` (GTK 4.14, WebKitGTK 6.0). Start `docs/migration.md` with its general sections, and add the CHANGELOG Unreleased entry. Verify that every relative link resolves, and that every Go snippet in those files passes `go vet` when copied into `.work/mygo-1.0/doccheck`.
- [x] 2.10 Rewrite `skills/nuxt-ui-go/SKILL.md` and `references/app-patterns.md` for the run-once model. Verify that neither contains a repository path or a removed API (`c.Key`, `*ui.Context`, `ui.Handle`, `PartStyle`).
- [x] 2.11 Run the group checks: `go test ./...`, `go tool mygo vet .`, `task lint:go`, `task verify`, and `go test -race ./ui/...`. Verify that all pass, with logs saved.

## 3. Showcase framework and website generators

- [x] 3.1 Make `genshowcase`, `genwebsite` and `genskill` read the `XOptions` type behind each `Props` union, print type parameters in signatures, and skip catalog entries whose symbols are defined only in tagged files, printing the skipped IDs (D1). Verify on the current tree that only App, Theme, Button, Link and Icon are generated, and that the skipped list names the other 70.
- [x] 3.2 Migrate the showcase runtime. `showcase.Config` holds one signal per key. `Runtime.Begin` takes no Context. The `Example` interface becomes `View(nui.Theme, showcase.Config)`. Data-setup keys drive a `ui.DynamicOn`, and `Dispose` works together with `ui.OnCleanup`. Remove the tag from `internal/showcase` and `internal/cmd/sitepreview`. Verify with preview tests for the playground scenarios "Count survives a colour change" and "Typed text survives a structural change", and that a data-setup change reruns only the setup.
- [x] 3.3 Implement template emission (D13): an Options literal or label containing placeholders becomes a function in the preview and a plain literal in the snippet. Verify with a golden test that the Button snippet is a static `nui.ButtonOptions{…}` literal, and with a preview test that changing the colour parameter restyles the same element.
- [x] 3.4 Add the slot editor, in both the field type and the website frontend. It lists the slots a component has and the style properties from the playground spec, and generates `Slots: nui.Slots{nui.Root: s.Of(…)}`. Verify with `fields_test` and snippet tests for "Set a slot background" and "Clearing the last property", and with `pnpm --dir website check` for the frontend types.
- [x] 3.5 Add the gated parity test `internal/showcase/preview/parity_test.go`, which compares rendered examples with `.work/mygo-1.0/golden`. Verify that it skips without `NUI_PARITY_BASELINE` and gives parity for App, Theme, Button, Link and Icon.
- [x] 3.6 Migrate the App, Theme, Button, Link and Icon catalog entries. Update `website/README.md` for the new template and `Example` rules. Verify that `go test ./internal/showcase/...` and `genskill -check` pass.
- [x] 3.7 Run the WASM smoke test: `pnpm --dir website prepare:site`, then `task website:dev`, and open the Button page in a browser. Verify that the preview renders, follows a colour change and keeps its click count across a palette change. If no browser is available, record the check as not run.

## 4. Foundations components

- [x] 4.1 Migrate `display.go` (Badge, Initials, Avatar, AvatarGroup, Chip, FormatKey, Kbd, User) and its catalog entries. Rewrite their sections of `docs/foundations.md` and add their rows to `docs/migration.md`. Verify with the tests (including the Badge "Unknown slot" scenario), `genskill -check` and parity for these examples.
- [x] 4.2 Migrate `layout.go` (Container, Main, Card, Separator) and its catalog entries and docs. Verify with the tests, including the structural-roles scenario "Preview inside an app shell" (the role is replaced on the element when it is made) and the Card "Token-based override in dark mode", plus parity.
- [x] 4.3 Migrate `feedback.go` (Alert, Empty, Skeleton, Progress, ProgressGroup) and its catalog entries and docs. Verify with the tests for the activity-indicator scenarios (Skeleton at Reduced, presets, value change at Reduced, Progress at Off with no frames) and the Alert announcements, plus parity.
- [x] 4.4 Migrate `toggle.go` and `selection.go` (Toggle, ToggleGroup, ToggleGroupMultiple; `SelectionState` becomes an ordered signal) and their catalog entries and docs. Verify with the tests that user toggles call `OnChange` once and app writes call nothing, plus parity.
- [x] 4.5 Run the group checks (2.11) and update `spec-coverage.md` and `progress.md`. Verify that all pass and that no covered scenario is left without a test.

## 5. Collections spike

- [x] 5.1 Migrate `input.go` (Input, Textarea) with signal-bound text, and its catalog entries and docs. Verify with the tests:
  - the input-method-composition scenarios for Input: "Enter while composing in Input", "Commit, then Enter", "Cancel a composition over a selection" and "MyGo fixes the limitation" (the Modal, InputTags and CommandPalette ones land in 7.1, 8.3 and 9.1);
  - the focus-scrolling scenario "User scrolls away from a focused input";
  - the reactive-options scenario "Invalid flag on a focused field";
  - the state-binding "User edits a bound value";

  plus parity.
- [x] 5.2 Migrate `option_list.go`, `choice_search.go` and `choice_search_worker.go`. Workers capture `ui.Current()`, publish with `c.Post` and cancel with `ui.OnCleanup` and tickets. Verify with a test that stale results from a superseded query are dropped, and that `go test -race` passes.
- [x] 5.3 Migrate `listbox_data.go`, `listbox_parts.go` and the Listbox half of `listbox.go`: items with a key function, selection as `*ui.Signal[K]` or `*ui.Set[K]`, and search state kept inside the instance. Migrate its catalog entry. SelectMenu, which wraps this Listbox in Popover's popup under Select's trigger, moves to 6.5. Verify with the tests:
  - the live-status scenario "Rebuilding an empty list is silent" (unrelated changes are silent);
  - "Rows appended" for a Listbox;
  - colour transitions on highlight;

  plus parity.
- [ ] 5.4 Migrate `data.go` and `table_parts.go` to the new Table: items with a key, a sort signal, manual sorting, a column-layout signal, the `RowHeight`, `NearEnd` and `EndReached` options, and scrolling through the returned element. Delete `table_borrowed.go` with its references, and migrate the Table catalog entry. Verify with the tests:
  - every scenario of `table-change-reporting`, `table-incremental-loading` and `table-row-height` (including the new "App writes are silent" and "Density changed while running");
  - the state-binding scenarios "Rows appended" and "Duplicate keys";
  - the existing Table tests for gestures, native selection and the active record;

  plus parity.
- [ ] 5.5 Record the spike's outcome: the final state shapes for the collection components, and any feature built on `ui.List` instead of `ui.Table`. Write it into design.md D7, and into tasks 6.5, 8.6 and 9.1 if they change. Verify that `openspec validate migrate-to-mygo-1-0 --strict` passes.
- [ ] 5.6 Rewrite the sections for Input, Textarea, Listbox and Table in `docs/inputs.md` and `docs/forms-data.md`, and add their migration rows. Run the group checks (2.11). Verify that all pass and that `spec-coverage.md` is updated.

## 6. Inputs

- [ ] 6.1 Migrate `fields.go` (FormField, FieldGroup, ScrollArea). The disabled look comes through `s.Disabled`, so it is inherited, and ScrollArea uses `ui.NewScrollState`. Migrate the catalog entries and docs. Verify with tests that a control inside a disabled FieldGroup looks and reports disabled, plus parity.
- [ ] 6.2 Migrate `controls.go` (Checkbox, Switch, CheckboxGroup, RadioGroup, Slider), extending the pilot's Checkbox and Switch with the card and table variants, `Highlight`, `IndicatorHidden`, groups bound to a `*ui.Set`, and the required marker. Migrate the catalog entries and docs. Verify with the tests:
  - the Switch state-transition scenarios (Full, right-to-left, Reduced);
  - the card checkbox colour transition;
  - the part-styling scenario "Hidden-looking control stays operable";
  - the state-binding scenarios "App write is silent", "User toggle reports once" and "Slider and number input" (which needs 8.2; until then, two Sliders on one signal);

  plus parity.
- [ ] 6.3 Migrate `range_slider.go` (RangeSlider) and its catalog entries and docs. Verify with the tests and parity.
- [ ] 6.4 Migrate `popover.go` (Popover) onto MyGo's popover base, with `s.Enter` and `s.Exit` per motion level, and its catalog entry and docs. Verify with the tests:
  - the overlay-transitions scenarios for Popover (exit, click-through, reopening during the exit);
  - every `popup-placement` scenario;
  - the animation-control scenario "System preference selects Reduced";

  plus parity.
- [ ] 6.5 Migrate `select.go`, `select_multiple.go`, `choice_submission.go`, `input_menu_tags.go`, `option_rows.go` (the option rows, split from `option_list.go` in 5.2) and the SelectMenu half of `listbox.go` (moved from 5.3: Listbox in Popover's popup under Select's trigger) (Select, InputMenu, SearchSelect, SelectMultiple, SelectMenu) on the collection shape fixed in 5.5, and their catalog entries and docs. Verify with the tests, including the reactive-options "Re-evaluated options" scenario (no `OnChange` after ten option changes), the state-binding "Two instances", the live-status "Empty message text changes while shown" and the colour transition of the trigger, plus parity.
- [ ] 6.6 Rewrite the remaining sections of `docs/inputs.md` and the migration rows. Run the group checks (2.11). Verify that all pass and that `spec-coverage.md` is updated.

## 7. Overlays, menus, notifications and navigation

- [ ] 7.1 Migrate `modal.go`. Modal comes from the pilot, with `ModalWithOptions` folded into `Modal`, `ReturnFocus *ui.Element`, and the private options Drawer and Sidebar reuse. Slideover gets slide transitions, and Tooltip moves onto MyGo's tooltip base. Migrate the catalog entries and docs. Verify with the tests:
  - every overlay-transitions scenario for Modal, Slideover and Tooltip;
  - the state-binding "Default return" and "Configured return target";
  - the reactive-options "Modal content made once per opening";
  - the app-theme "Light and dark previews side by side";
  - the animation-control "Turning animations off mid-transition" and "Explicit true at Reduced";
  - the input-method-composition "Escape while composing inside a Modal" and "Escape after canceling a composition";

  plus parity.
- [ ] 7.2 Migrate `menu.go`, `menu_content.go` and `menu_search.go` (the menus' search view, split from `choice_search.go` in 5.2) (DropdownMenu, ContextMenu), with items keyed by ID and submenus, and their catalog entries and docs. Verify with the tests for "Submenu exit with its parent", "Menu choice" (focus and `OnSelect` in the same frame), "Menu highlight follows the keyboard", "Closing a DropdownMenu with Escape" and the filtering status, plus parity.
- [ ] 7.3 Migrate `toast.go` (Toast, CloseToast, ToastViewport) onto `ToastViewportBase`, and its catalog entries and docs. Verify with the tests for "Toast at Reduced", "Countdown at Off" and the toast entry and exit at Full, plus parity.
- [ ] 7.4 Migrate `disclosure.go` (Collapsible, Accordion) and its catalog entries and docs. Verify with the tests for height animation at Full and instant changes at Off ("State changes show at once"), plus parity.
- [ ] 7.5 Migrate `navigation.go` and `navigation_parts.go` (Tabs, Breadcrumb, Pagination, Stepper, Timeline) and their catalog entries and docs. Verify with the tests for every Tabs scenario in motion/state-transitions (including "Instance Indicator background" through `Slots`), the tab-panel structural-roles scenarios and the roving-focus scrolling, plus parity.
- [ ] 7.6 Migrate `notices.go` (Banner, ErrorView) and its catalog entries and docs. Verify with the tests for the Banner colour transition and its status announcements, plus parity.
- [ ] 7.7 Rewrite `docs/overlays-navigation.md` and the migration rows. Run the group checks (2.11). Verify that all pass and that `spec-coverage.md` is updated.

## 8. Forms and data

- [ ] 8.1 Migrate `form.go` (Form, `FormState` with signal fields) and its catalog entry and docs. Verify with tests for validation, submission and disabled inheritance, plus parity.
- [ ] 8.2 Migrate `number.go` (InputNumber, ParseNumber) and its catalog entry and docs. Verify with the tests, the state-binding "Unmount drops the draft" and "Slider and number input", and parity.
- [ ] 8.3 Migrate `advanced_inputs.go` (InputTags, PinInput, InputRating, CheckboxTri, AddTags) and their catalog entries and docs. Verify with the tests (including PinInput cell colour transitions and roving focus, and the input-method-composition "Enter, Tab and Backspace while composing in InputTags" and "Commit, then Enter in InputTags") and parity.
- [ ] 8.4 Migrate `date_time.go`, `date_input.go`, `date_segments.go`, `calendar_parts.go` and `calendar_views.go` (Calendar, InputDate, InputTime, InputDateRange) and their catalog entries and docs. Verify with the tests for "Hover at Off" on a Calendar cell, date segment focus scrolling and IME in segments, plus parity.
- [ ] 8.5 Migrate `color_picker.go` (ColorPicker) and its catalog entry and docs. Verify with the tests and parity.
- [ ] 8.6 Migrate `tree.go`, `tree_view.go` and `tree_parts.go` (Tree) onto MyGo's data-driven tree, with a `*ui.Set` for expansion and lazy children, and its catalog entry and docs. Verify with the tests for "Tree chevron", "Empty state shown on first render", lazy completion after collapse and the visible-row work bound, plus parity.
- [ ] 8.7 Rewrite the remaining sections of `docs/forms-data.md` and the migration rows. Run the group checks (2.11). Verify that all pass and that `spec-coverage.md` is updated.

## 9. Advanced components

- [ ] 9.1 Migrate `command_palette.go`, `command_parts.go`, `command_search.go` and `query_state.go` (`QueryState`, split from `listbox.go` in 5.3) (CommandPalette, NewCommandIndex): background search through `c.Post` with cancellation, and its catalog entry and docs. Verify with the tests for "An error appears while the component is open", "Clearing a message is silent", the input-method-composition "Arrow keys and Enter while composing in a search field" and "Action shortcut while composing", and stale-result rejection, plus `-race` and parity.
- [ ] 9.2 Migrate `shell.go` (NavigationMenu, HeaderLayout, FooterLayout) and `footer_columns.go` (FooterColumns) and their catalog entries and docs. Verify with the tests for "NavigationMenu keeps one icon", "Collapse with focus inside", the Header, Main and Footer landmarks and the link-variant label colour, plus parity.
- [ ] 9.3 Migrate `motion.go` and `carousel_parts.go` (Drawer, Carousel, Marquee) and their catalog entries and docs. Verify with the tests for "Keyboard snap", every Carousel scenario (including "Jump by dots", where only pages 4 and 5 are mounted), "Marquee at Off" and "Idle window at Off stays idle", plus parity.
- [ ] 9.4 Migrate `sidebar.go` and `splitter.go` (Sidebar, Splitter) and their catalog entries and docs. Verify with the tests for "Collapse at Full", "Drag resize is immediate", the resize-rail colour transition and handle focus scrolling, plus parity.
- [ ] 9.5 Migrate `file_upload.go` and `file_upload_preview.go` (FileUpload, InspectUploadFiles, PickUploadFiles): reading through `c.Post` with cancellation on unmount, and its catalog entry and docs. Verify with the tests for "Rebuilding does not repeat a message", "Siblings before a status do not change its identity" and the drop-area colour transition, plus `-race` and parity.
- [ ] 9.6 Migrate `chart.go`, `chart_data.go`, `chart_draw.go` and `chart_selection.go` (Chart). Draw callbacks read with `Peek`, and an `Effect` calls `Repaint`. Migrate its catalog entry and docs. Verify with the tests for "Pie slice keyboard selection is announced once" and a repaint after a data change, plus parity.
- [ ] 9.7 Rewrite `docs/advanced.md` and the migration rows. Run the group checks (2.11). Verify that all pass and that `spec-coverage.md` is updated.

## 10. Gallery, apps and examples

- [ ] 10.1 Migrate `internal/gallery` and its 46 tests. Verify that `go test ./internal/gallery` passes and that the structural-roles scenario "Gallery layout pages" (at most one main, banner and content-information landmark) is tested.
- [ ] 10.2 Migrate `internal/settings`, `internal/databrowser` and `examples/*` (minimal, gallery, settings, data-browser, table-manual-sorting). Verify that each builds and passes its tests, and that `go run ./examples/minimal` compiles for every cross target in `scripts/verify.py`.
- [ ] 10.3 Rewrite `README.md` for the 1.0 API, with its examples matching `examples/minimal`, and finish `docs/migration.md` and `docs/README.md`. Verify that the README's snippet matches the example file and that every link resolves.
- [ ] 10.4 Update `scripts/test-native.py` if the Gallery's automation changed, keeping it standard-library and Python 3.9 compatible. Verify that `python3 scripts/test-native.py --help` works and that `task verify` parses it.

## 11. Integration and cleanup

- [ ] 11.1 Confirm that no file carries `nui_legacy`, and make the generators fail on any skipped catalog entry. Verify that `grep -rl 'nui_legacy' --include=*.go .` prints nothing and that all 75 entries generate.
- [ ] 11.2 Back up `internal/pilot/` outside the repository, check for references in code, scripts and docs, and delete it. Verify that no reference remains and that `go build ./...` passes.
- [ ] 11.3 Run `task fmt`, `task fmt:website`, `task lint:go`, `task modernize`, `task verify`, `go tool mygo vet .` and `go test -race ./...`. Review the formatter diffs for unrelated changes. Verify that all pass, with logs saved.
- [ ] 11.4 Run `pnpm --dir website prepare:site`, `task website:check` and `task website:build`. Then check in a browser, on the Button, Input, Modal, Table and Switch pages: the playground keeps state across palette, appearance, language and parameter changes; the slot editor works; and the code panel copies the confirmed code. Verify that all pass, recording any browser check not run.
- [ ] 11.5 Run parity over all 150 golden images, run `go run ./internal/cmd/genskill -check`, and check that the skill is self-contained. Verify that every difference over 0.1% has a recorded reason and that the skill has no repository paths.
- [ ] 11.6 Search `docs/`, `README.md`, `skills/`, `AGENTS.md` and the catalog guides for removed APIs (`c.Key`, `*ui.Context`, `ui.Handle`, `PartStyle`, `UI:`, `SetRows`, `ModalWithOptions`, `nui.App(c`). Also search for MyGo version strings outside `go.mod` and `CHANGELOG.md`. Verify that both searches find nothing except deliberate history in `CHANGELOG.md` and `docs/migration.md`.
- [ ] 11.7 Review `.github/workflows/*.yml` for the 1.0 toolchain: Go version, Pango and font packages for headless tests, and GTK 4 packages if a native job exists. Verify by recording which workflows changed and why the others need no change.
- [ ] 11.8 Check `spec-coverage.md` and `progress.md` against the final tree. Verify that every scenario row names a passing test and that every dropped test has a reason.
- [ ] 11.9 Run `task test:native` and `task test:native:smoke` on a Linux desktop with GTK 4.14, and on macOS or Windows if available. Verify that they pass, or list each platform as not run in the summary.

## Workflow follow-up

- Commit, push, open a pull request or tag a release only with the user's explicit permission.
- After review, sync the delta specs into `openspec/specs/` and archive the change.
