# Tasks

Scope revision approved on 2026-12-10: follow the native behavior and feature boundaries in proposal.md and design D7/D9/D11-D13. The 29 checked tasks below are historical records; their old parity/scenario-count wording does not reinstate superseded acceptance requirements. The 43 unchecked tasks keep their IDs and remain unfinished until implementation and verification are complete.

Conventions for every remaining task:
- Use the toolchain selected by `go.mod`; set `MISE_GO_VERSION` accordingly for Taskfile commands. Run Go with `CGO_ENABLED=0`, except supported race checks, which need CGO.
- Save logs, screenshots, scenario/test dispositions and unavailable-check reasons under `.work/mygo-1.0/`.
- Migrating a file means migrating its supported public behavior to the retained API, removing its legacy build tag, moving meaningful tests to the current Tester, and calling `clean(t, tt)` in UI regressions. A feature removal requires caller cleanup and migration guidance, not an ignored option or a skipped failing test. Check references and back up outside the repository before deleting files.
- Migrate each affected catalog entry and its bilingual description/guide/note, examples and supported editor fields alongside code. Keep complete API references distinct from interactive editor coverage. Regenerate with `pnpm --dir website prepare:site`; generate and check component skill references with `go run ./internal/cmd/genskill` and `-check` when their sources change.
- **Visual review** uses D12: Nuxt UI-like styling and readable, unclipped light/dark output. Existing baseline images and comparisons are diagnostic; no old-renderer pixel-percentage gate remains.
- **Effective scenarios** are main specs overlaid by this change. Record historical tests/scenarios as retained, replaced, removed-feature or native-limitation, citing their replacement/removal/limitation and evidence. Unavailable checks are recorded separately from pass/fail.
- **Group checks**: relevant regressions first, then `go test ./...`, `go tool mygo vet .`, `task lint:go`, `task verify`, and supported `go test -race ./ui/...`. For component/website changes also run `task website:check`, `task website:build`, generated-reference checks and affected browser/native interactions per AGENTS.md. Record unavailable environments without claiming a pass.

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
- [x] 5.4 Finish `data.go` and `table_parts.go` against the revised native Table contract: reactive items/typed keys, sort and column-layout signals, manual sorting, native columns/selection, RowHeight, NearEnd, EndReached and element-based scrolling. Preserve existing working behavior. Remove obsolete borrowed-row code only after reference checks and an external backup. Update the Table catalog, bilingual guidance, migration and compatibility notes, and generated references. Replace the obsolete root-owned-popup emphasis assertion with an explicit native-limitation test naming the docs to revisit; verify selected keys, active record, readable text, focus restoration and independent tables. Verify all effective `native-table-integration`, `table-change-reporting`, `table-incremental-loading`, `table-row-height` and collection identity scenarios, without a runtime patch or custom table engine. Adjust the gated visual comparison helper to D12's diagnostic contract, render Table in light/dark, and run relevant tests and generated-reference checks.

- [x] 5.5 Record the collection spike's supported public state shapes and native limitations in design D7 and the progress evidence, consistent with the approved scope. Reconcile the effective spec inventory (main requirements overlaid by this change) and the original test inventory using retained/replaced/removed-feature/native-limitation dispositions. Confirm that tasks 6.5, 8.6 and 9.1 reuse those shapes, that shared local-search workers stay in scope, and that no List-based replacement table or hidden remote/lazy-load scheduler is required. Verify every changed expectation has a current requirement or explicit removal and that `openspec validate migrate-to-mygo-1-0 --strict` passes.

- [x] 5.6 Finish Input, Textarea, Listbox and Table sections in `docs/inputs.md`, `docs/forms-data.md`, migration and compatibility guidance. Check that bilingual previews and copied examples describe the same supported behavior, Table limitation and approved native text undo/redo OnChange omission. Preserve value/caret/history tests, add an explicit limitation regression naming the docs to revisit, and keep the official dependency unchanged. Run the group checks and website/generated-reference checks defined above; verify that supported regressions pass and the coverage/progress records distinguish the limitation from an unresolved defect.

## 6. Inputs

- [x] 6.1 Migrate `fields.go` (FormField, FieldGroup, ScrollArea) using inherited disabled state and native scrolling. Migrate their catalog entries and docs. Verify disabled appearance/semantics, focus reveal, preservation of user scrolling and state across theme changes, clean lifecycle diagnostics and both-theme visual review.

- [x] 6.2 Migrate `controls.go` (Checkbox, Switch, CheckboxGroup, RadioGroup, Slider), retaining supported card/table variants, Highlight, IndicatorHidden, required markers and signal/set bindings. Update catalog entries and docs. Verify basic Full/Reduced/Off Switch behavior and right-to-left layout without legacy timing assertions, group selection and disabling, part overrides, silent application assignments and one effective user notification. Verify two Sliders sharing a signal until InputNumber is available, plus clean lifecycle and both-theme appearance.

- [x] 6.3 Migrate `range_slider.go` (RangeSlider), its catalog entry and docs without adding gesture compatibility beyond its supported native composition. Verify bound endpoints, mouse/keyboard editing, limits, disabled/read-only behavior, effective callback counts, clean lifecycle and both-theme appearance.

- [x] 6.4 Migrate `popover.go` onto the native popup base with nui styling and basic supported transitions. Update its catalog entry, migration and compatibility notes. Verify popup placement/reachable content, valid focus return, inert departing visuals, one interactive instance on reopening, same-anchor movement/resizing and panel sizing while open, explicit shared PopoverOptions.Disabled (including Dismissible false), creation-time anchor/Placement/Offset/MatchAnchor changes through close/reopen or keyed remount, and Reduced/Off behavior under the revised overlay/visual-feedback specs. Retain a native disabled-anchor reproducer and replace the alternate-anchor preview with same-anchor geometry. Do not require an old exit trajectory, exact click-through frame or preservation of local content after close. Check lifecycle and both-theme appearance.

- [x] 6.5 Migrate `select.go`, `select_multiple.go`, `choice_submission.go`, `input_menu_tags.go`, `option_rows.go` and the SelectMenu portion of `listbox.go` using the reactive collections fixed in 5.5. Retain supported typed keys, groups, selection cancellation, controlled opening, virtualized rows/tags and migrated local-search workers. Update catalog entries and docs, removing obsolete submission APIs. Verify silent option/application updates, independent instances, disabled and IME behavior, empty/loading statuses, selected-label retention, stale-result rejection and relevant work bounds, plus lifecycle and both-theme appearance.

- [x] 6.6 Finish input documentation and migration rows, distinguishing supported native behavior from removed APIs. Verify public references and supported editors agree with generated/copyable examples. Run the group checks, website/generated-reference checks and affected interactions; update test/scenario dispositions and record unavailable environments.

## 7. Overlays, menus, notifications and navigation

- [x] 7.1 Migrate `modal.go`: fold ModalWithOptions into Modal, keep element-based ReturnFocus, native dialog composition for Modal/Slideover and the native tooltip base. Apply the approved Tooltip scope: retain Disabled/MaxWidth/Kbds/Slots and reactive text; remove Open/Placement/Offset/DelayDuration from callers, editors and references, documenting native timing/placement and disabled-anchor behavior. Update catalog entries and docs. Verify revised overlay lifetime/input/focus behavior, controlled dismissal, default/configured return targets, mounted content stability while open, subtree themes, Reduced/Off switching and IME Escape handling. Reopening after close may mount fresh content; do not retain an outgoing live subtree to satisfy an old test. Check lifecycle and both-theme appearance.

- [x] 7.2 Migrate `menu.go`, `menu_content.go` and `menu_search.go` (DropdownMenu, ContextMenu), retaining stable IDs, supported submenus/filtering and native command-menu alternatives. Update catalog entries and docs. Verify action callbacks once, native focus restoration, inert/settled parent and submenu exits, Escape, disabled rows, keyboard highlight, filtering status and visible-row work bounds. Replace same-frame/legacy-animation assertions with the revised contract; check lifecycle and both-theme appearance.

- [x] 7.3 Migrate `toast.go` (Toast, CloseToast, ToastViewport) onto ToastViewportBase with the approved pure native scope: retain ID/title/description/color/timeout, one Action/OnAction, OnClose and native close controls; remove Progress/ProgressOptions, Limit, Actions/ToastActionOptions, Avatar/Icon, Orientation, per-toast Close/CloseOptions/CloseIcon and decoration. Move common appearance to ToastViewport. Update callers, catalog, docs and references. Verify native newest-three display, same-ID replacement, expiry and hover/focus pause, callbacks once, cleanup, basic Full entry/exit, Reduced without spatial motion and Off without component animation. Do not recreate metadata, queue or countdown state; check lifecycle and both-theme appearance without old transition deadlines.

- [x] 7.4 Migrate `disclosure.go` (Collapsible, Accordion), catalog entries and docs using basic supported native reveal transitions. Verify controlled expansion, keyboard actions, focus return before hiding focused content, inert departing children, correct Full settlement and immediate Reduced/Off changes, plus lifecycle and both-theme appearance.

- [x] 7.5 Migrate `navigation.go` and `navigation_parts.go` (Tabs, Breadcrumb, Pagination, Stepper, Timeline), catalog entries and docs. Verify the revised Tabs targets, instance isolation and Indicator slot styling, tab-panel accessibility, stable keys, keyboard navigation, roving-focus scrolling and effective callback counts. Preserve supported keep-mounted behavior; check lifecycle and both-theme appearance without old indicator trajectories or exact intermediate colors.

- [x] 7.6 Migrate `notices.go` (Banner, ErrorView), catalog entries and docs. Verify supported actions, color feedback, status announcements without duplicates, lifecycle cleanup and both-theme appearance.

- [x] 7.7 Finish `docs/overlays-navigation.md` and migration rows, explicitly describing close/reopen content lifetime and native transition limits. Run group, website and generated-reference checks and affected interactions. Verify supported contracts and record each replaced legacy animation/lifetime assertion in the evidence inventory.

## 8. Forms and data

- [x] 8.1 Migrate `form.go` (Form and reactive FormState), catalog and docs. Keep validation, submission and inherited disabled behavior in scope. Verify visible-field handling, drafts, invalid-field focus, asynchronous validation cancellation/stale results where used, effective callbacks, lifecycle and both-theme appearance.

- [x] 8.2 Migrate `number.go` (InputNumber, ParseNumber), catalog and docs. Verify parsing, limits, drafts, silent application writes, one user callback, draft disposal on unmount and shared binding with Slider. Check keyboard/focus behavior, lifecycle and both-theme appearance.

- [x] 8.3 Migrate `advanced_inputs.go` (InputTags, PinInput, InputRating, CheckboxTri, AddTags), catalog entries and docs. Retain their supported basic editing and selection behavior. Use native OneTimeCodeInput for PinInput; remove Variant, Placeholder, ReadOnly and independent Item/Label/SeparatorSlot styling, retaining Root styling and the approved native code-editing options. Verify stable IDs/focus, limits and disabling, PinInput feedback, tri-state presentation, relevant IME composition/commit cases and callback counts. Check lifecycle and both-theme appearance.

- [x] 8.4 Migrate date/time and calendar files and their catalog/docs to the approved native scope: time.Time/ui.DateRange signals, native single-date/range calendars, popup date selection and hour/minute time editing with regional formats and Root styling. Remove legacy state/optional models, ReadOnly, date segments, custom steps/snapping/seconds, date/time and range restrictions, month/year picker views, custom builders and independent parts. Demonstrate application/Form business validation. Verify values/ranges, native keyboard/focus/input boundaries, Off feedback, disabling, callback counts, lifecycle and both-theme appearance; update removed-feature evidence without changing upstream.

- [x] 8.5 Migrate `color_picker.go`, its catalog entry and docs using supported native behavior with nui styling. Verify controlled values, supported pointer/keyboard changes, disabled state, callback counts, theme isolation, lifecycle and both-theme appearance.

- [x] 8.6 Migrate `tree.go`, `tree_view.go` and `tree_parts.go` onto the native data-driven hierarchy, bound expansion and independent single/multiple selection. Remove PropagateSelect/BubbleSelect, mixed-descendant summaries and component-owned lazy-load tickets/scheduling after checking their callers. Update public docs, migration rows, catalog and Go examples to application-owned child loading. Verify stable keys, expansion, disabled nodes, retained selection cancellation, keyboard navigation, custom rows, independent selection, child publication without reopening a collapsed branch, loading-example cancellation/stale rejection, empty status and visible-row bounds. Check lifecycle and both-theme appearance.

- [x] 8.7 Finish forms/data docs and migration rows, including the exact Tree feature removals and application alternatives. Verify examples and generated references contain no obsolete Tree scheduling or linked-selection API use. Run group, website and generated-reference checks and affected interactions, and update evidence dispositions.

## 9. Advanced components

- [x] 9.1 Migrate CommandPalette in `command_palette.go`, `command_parts.go` and `command_search.go`, reusing the completed local-search infrastructure for matching/grouping. Keep stable action IDs, keyboard selection, shortcuts, pending/error display and externally supplied results. Remove the separate public CommandIndex/NewCommandIndex and QueryState/query-ticket scheduler APIs and retire obsolete helpers after reference checks and backups. Update catalog, migration docs and a small application-owned remote-search example. Verify local selection once, groups, disabled actions, IME arrow/Enter/shortcut handling, status announcements, obsolete-result activation prevention and example cleanup; run relevant race checks, lifecycle diagnostics and both-theme visual review.

- [x] 9.2 Migrate `shell.go` (NavigationMenu, HeaderLayout, FooterLayout) and `footer_columns.go`, catalog entries and docs. Verify basic native expansion/chevron feedback, valid focus on collapse, landmarks, link variants, disabling, instance isolation, lifecycle and both-theme appearance. Use revised state transitions rather than old timing assertions.

- [x] 9.3 Migrate `motion.go` and `carousel_parts.go` (Drawer, Carousel, Marquee) with the approved scope. Drawer keeps controlled open/close and configured size; remove snap state/options/callbacks and drag-to-resize/dismiss machinery. Carousel keeps page binding, arrows, keys, dots, orientation, writing direction and optional autoplay; remove WatchDrag and release/continuation machinery. Update catalog editors, bilingual docs and copied examples, recording removed test dispositions. Verify one effective navigation callback, silent app assignments, valid focus/dismissal, bounded page construction, Full basic transitions, Reduced/Off behavior, Marquee/idle work and lifecycle, plus both-theme visual review. Apply the approved explicit Disabled/Active activity contract; guard native ancestor-disable independence and show shared application flags in documentation/examples.

- [x] 9.4 Migrate `sidebar.go` and `splitter.go`, catalog entries and docs. Retain supported resize interactions; only Drawer/Carousel gestures were removed. Verify configured collapse widths and settled layout, immediate drag resizing, keyboard/focus behavior, resize feedback, disabling and callbacks, plus lifecycle and both-theme appearance.

- [x] 9.5 Migrate `file_upload.go` and `file_upload_preview.go` (FileUpload, InspectUploadFiles, PickUploadFiles), catalog and docs. Keep library-owned file reading with captured context, UI-thread publication, cancellation and stale-result rejection. Apply the approved explicit FileUpload/FormField Disabled cancellation contract; ordinary ancestor Disabled only blocks interaction, with a shared application signal for coordinated cancellation. Verify stable file identities, bounded preview viewport, admission limits, removal focus, duplicate/status announcements, drop feedback and cleanup; run relevant race checks and both-theme/lifecycle checks. Native file-dialog evidence must come from a native environment.

- [x] 9.6 Migrate Chart's data, drawing and selection files and its catalog/docs. Use retained subscriptions and the supported repaint path without signal writes in bindings/paint. Verify data changes repaint, typed selection and keyboard actions remain correct, a pie selection is announced once, native theme state is isolated and teardown releases work. Check lifecycle and both-theme appearance.

- [x] 9.7 Finish advanced component docs and migration rows, listing removed command scheduler/index and Drawer/Carousel gesture APIs with supported alternatives. Audit quick parameters versus reference-only fields and simplify unsupported editors instead of inventing generic callback/state editors. Run group, website and generated-reference checks and affected interactions, updating every changed test/scenario disposition.

## 10. Gallery, apps and examples

- [x] 10.1 Migrate `internal/gallery` against supported component APIs. Reconcile its original 46-test inventory using D12 dispositions rather than requiring every old assertion unchanged. Verify retained Gallery regressions, current basic interactions and the single-main/banner/content-information landmark scenario. Update Gallery examples for removed Tree, command and motion features.

- [x] 10.2 Migrate `internal/settings`, `internal/databrowser` and `examples/*`, including the manual-sort example. Remove retired API use and make remote search/child loading application-owned where demonstrated. Verify builds, relevant tests, cleanup of asynchronous examples and the cross-target builds used by `task verify`; record platform-only checks separately.

- [x] 10.3 Update README examples to the current minimal app and finish `docs/migration.md` and `docs/README.md`. Verify supported API, removals and native limitations agree with bilingual catalog references and generated skill content. Check examples and links; keep runtime version metadata sourced from `go.mod`.

- [x] 10.4 Update `scripts/test-native.py` only as required by migrated Gallery automation. Keep standard-library Python compatible with Python 3.9, LF endings and platform-safe paths/process handling. Verify `python3 scripts/test-native.py --help` (or the documented available Python equivalent) and parsing under `task verify`; review that automation no longer expects removed gestures.

## 11. Integration and cleanup

- [x] 11.1 Confirm no Go file retains `nui_legacy`, and make generators fail on skipped catalog entries. Verify with `rg` over Go files, generator checks and a catalog count that all 75 entries generate; planning text describing historical tags is not executable legacy code.

- [x] 11.2 Back up `internal/pilot/` outside the repository, check references in source/scripts/docs, and remove it. Verify the resolved target before deletion, that no live references remain and that `go build ./...` passes.

- [x] 11.3 Run `task fmt`, `task fmt:website`, `task lint:go`, `task modernize`, `task verify`, `go tool mygo vet .` and supported `go test -race ./...`. Use the toolchain from `go.mod`, review formatter diffs for unrelated changes and save logs. Verify applicable checks pass; record unavailable race/platform prerequisites with their affected claims.

- [x] 11.4 Run `pnpm --dir website prepare:site`, `task website:check`, `task website:build` and generated-reference checks. In a browser exercise Button, Input, Modal, Table and Switch plus affected Tree/CommandPalette/Drawer/Carousel controls: persistent state across presentation edits, supported slot edits, removed options absent, reference-only fields labeled, invalid/unsupported config rejected and copied code matching confirmed preview. Verify outcomes or record each unavailable interaction check and why.

- [x] 11.5 Render all 75 showcase defaults in light and dark and review relevant interactive states using D12's visual criteria. Keep baseline comparisons diagnostic; remove the old 0.1% acceptance gate rather than adding arbitrary exceptions. Verify no unintended clipping, overlap or unreadable states, with intentional/native differences recorded. Run `go run ./internal/cmd/genskill -check` and check skill self-containment.

- [x] 11.6 Audit source, examples, docs, README, skill guidance and catalog entries for retired Context/handle/style/submission APIs, ModalWithOptions, command index/query-ticket APIs, Tree linking/lazy scheduling and Drawer/Carousel drag/snap options. Verify no executable use or unsupported capability claim remains; deliberate before/after migration examples are labeled. Check runtime version references against repository rules and `go.mod`, excluding identifiers/paths and explicit historical records.

- [x] 11.7 Review CI workflows against the current module toolchain and platform dependencies. Verify retained headless tests have their required fonts/Pango packages, any Linux native job has the runtime's required GTK packages, and website/generation checks remain included. Record changed workflows and concrete reasons for unchanged ones.

- [ ] 11.8 Audit `spec-coverage.md` and `progress.md` against the effective final spec and source. Verify every current supported scenario has passing evidence or an explicitly unavailable platform check, and every historical test/scenario has a retained/replaced/removed-feature/native-limitation disposition with a reference. Confirm the Table and text undo/redo limitations have reproducers and docs, no unexplained failure is hidden, all 43 revised tasks have actual completion evidence, and `openspec validate migrate-to-mygo-1-0 --strict` passes.

- [ ] 11.9 Run `task test:native` and `task test:native:smoke` on the available Windows desktop and on Linux/macOS environments when available. Exercise affected interaction paths rather than relying on first-frame checks. Verify each runnable check passes; list unavailable desktops, automation or platform dependencies and their unverified claims explicitly in the final evidence.

## Workflow follow-up

- Commit, push, open a pull request or tag a release only with explicit user permission.
- After implementation review, sync the approved delta specs into main specs and reconcile their introductory purposes where they still describe removed behavior, then archive through the appropriate workflow.
