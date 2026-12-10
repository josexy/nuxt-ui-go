# Tasks

## 1. Baseline and test helpers

- [x] 1.1 Run `CGO_ENABLED=0 go test ./...` on the unmodified tree and confirm the v0.9.0 baseline is green. Record any failures before editing; verify by keeping the command output in `.work/`.
- [x] 1.2 In a new `_test.go` file, add helpers that start a `ui.NewTester` with `UseScreenReader()`, drain `Announcements()` and `Alerts()` after each step, and find elements by role and name in `AccessAll()`. Verify with a smoke test: a keyed `ui.RoleStatus` text that changes once yields exactly one announcement, and a rebuild with no change yields none.

## 2. Live status announcements (`specs/accessibility/live-status-announcements`)

- [x] 2.1 Chart: remove `Role(ui.RoleStatus)` from the description line in `chart.go` and keep its `MinHeight` (design D2). Verify with new tests:
  - a Right-arrow press on a focused line chart is announced exactly once;
  - pointer moves across several points are not announced, while the description text still follows the pointer;
  - a keyboard move on a pie chart announces label, value and percentage exactly once.
- [x] 2.2 Add the shared keyed-status helper and the per-message "was shown" memory (design D1). Apply them to CommandPalette's searching and error messages (`command_palette.go`) and FileUpload's reading and error messages (`file_upload.go`). Verify with tests:
  - a newly appearing error is read exactly once;
  - unchanged rebuilds read nothing;
  - clearing a message reads nothing;
  - inserting a sibling before the message reads nothing.
  Also run the existing `TestLocaleSwitchCommandPalettePendingSearch` and `TestLocaleSwitchUploadErrorsAndActiveJob`.
- [x] 2.3 Give stable keys to the empty and loading statuses: `listbox.go` (empty state and the `status` rows), `listbox_parts.go` (loading), `select.go` (Select and InputMenu empty), `menu.go` (filter empty), `tree_view.go` (empty and lazy loading), `data.go` (Table empty), `chart.go` (empty) and `command_parts.go` (empty). Verify with tests:
  - a SelectMenu whose message changes from "no data" to "no match" while shown reads it exactly once;
  - an unchanged Listbox rebuild is silent;
  - a Tree that is empty on first render reads nothing, yet appears in `AccessAll()` as a status.
- [x] 2.4 Add tests showing that changing an Alert's or Banner's description reads its text once, and that showing one for the first time reads nothing through the status. Change `feedback.go` or `notices.go` only if a test fails.
- [x] 2.5 Update the docs:
  - Chart, CommandPalette and FileUpload accessibility notes in `docs/advanced.md`;
  - Listbox, Select and Tree empty-state notes in `docs/forms-data.md`;
  - the accessibility paragraph of `docs/compatibility.md`;
  - the matching bilingual entries in `internal/showcase/catalog.json` and `api-notes.json`.
  Verify that every statement about what is read out matches a test from 2.1–2.4.

## 3. Structural roles (`specs/accessibility/structural-roles`)

- [x] 3.1 Set `ui.RoleMain` on `Main` (`layout.go`), `ui.RoleBanner` on `HeaderLayout` and `ui.RoleContentInfo` on `FooterLayout` (`shell.go`), as in design D3. Verify with tests:
  - `Access` reports each role;
  - Header's title stays a level-1 heading inside the banner;
  - calling `.Role(ui.RoleGroup)` on the returned element replaces the landmark, and `Bounds` match the default instance.
- [x] 3.2 Opt the nested Gallery instances out with `.Role(ui.RoleGroup)` in `internal/gallery/pages_foundations.go`, `pages_advanced.go` and `layout_examples.go`, keeping the `Main` in `foundations.go`. Verify with a test that builds those Gallery pages and counts at most one main, one banner and one content-information landmark in `AccessAll()`.
- [x] 3.3 Tabs (`navigation.go`), per design D4:
  - make each built panel `ui.RoleTabPanel`, named by its tab label;
  - honor an app override of the legacy `contentNamed` message, as `emptyMessage` does;
  - call `trigger.Controls(panel)` using a map of trigger elements that is local to the build.
  Verify with tests:
  - the active panel is named "Account" and its tab controls it;
  - a hidden `KeepMounted` panel is absent from `AccessAll()`;
  - tabs without content expose no panel and no controls relation;
  - an overridden `contentNamed` keeps the app's text.
- [x] 3.4 Update tests that address panels by the old name ("First content" in `tabs_contract_test.go`, plus any Gallery native-test steps found with `grep -rn "content\"" internal scripts`). Verify `CGO_ENABLED=0 go test ./...` passes and `python3 scripts/test-native.py --help` runs.
- [x] 3.5 Update the docs:
  - Main in `docs/foundations.md`, HeaderLayout and FooterLayout in `docs/advanced.md`, Tabs in `docs/overlays-navigation.md`, and "Layout and navigation" in `docs/compatibility.md`, including the `.Role(...)` opt-out and the panel naming;
  - the bilingual Main, Header, Footer and Tabs entries in `internal/showcase/catalog.json` and `api-notes.json`.
  Verify that `pnpm --dir website prepare:site` regenerates cleanly.

## 4. Read-only reporting (`specs/accessibility/read-only-reporting`)

- [x] 4.1 Change the Calendar grids from `ui.RoleTable` to `ui.RoleGrid` in `date_time.go` (day grid) and `calendar_views.go` (month and year grids), as in design D5. Verify with tests:
  - the grid is named by the Calendar label, its cells are named by date, and weekday column headers are present;
  - the 2026-11-13 cell reports selected;
  - with ReadOnly, the grid and a cell report read-only, and arrow keys move the focused date without changing the value;
  - without ReadOnly, the grid is not reported as read-only.
  Also run the existing `TestLocaleSwitchCalendarAndPagination`.
- [x] 4.2 Add tests showing that read-only InputRating reports a read-only slider with its value, that a read-only InputDate segment reports read-only, and that an editable InputTime segment does not. Change `advanced_inputs.go` or `date_segments.go` only if a test fails.
- [x] 4.3 Update the Calendar, InputRating, InputDate and InputTime accessibility notes in `docs/forms-data.md` and the bilingual `ReadOnly` descriptions in `api-notes.json`. Verify they state that real screen-reader behavior of the grid is unverified.

## 5. Focus scrolling (`specs/focus-scrolling`)

- [x] 5.1 Add `ui.NewTester` tests that read `ui.ScrollState` offsets:
  - in a narrow horizontal ScrollArea, Right arrow on Tabs reveals the next trigger by the minimum amount;
  - when every trigger is visible, arrow keys leave the offset unchanged;
  - submitting a Form whose invalid field is below the fold focuses that field and scrolls it into view;
  - closing a Modal with Escape focuses the visible return button and keeps the offset at 200;
  - closing a DropdownMenu with Escape does not scroll;
  - a focused Input keeps the user's scroll position across rebuilds;
  - a pointer press on a partially visible control does not scroll.
- [x] 5.2 For each 5.1 test that fails, apply design D6: `Focus(ui.FocusOptions{PreventScroll: true})` at sites that hold an Element, and `c.Resolve(h)` when the bound element is already built in this pass at sites that hold a Handle. Verify that the 5.1 tests and the existing focus tests in `overlays_navigation_test.go`, `forms_test.go` and `tabs_contract_test.go` pass.
- [x] 5.3 Document in `docs/foundations.md` (or the existing focus section) that programmatic focus now scrolls as little as needed to show the target, with `FocusOptions{PreventScroll: true}` as the app-side escape hatch. Note in `docs/compatibility.md` that MyGo v0.9.0's `Handle.Focus` takes no options. Verify the documented calls compile in a test or example.

## 6. Table change reporting (`specs/table-change-reporting`)

- [x] 6.1 Add Table tests that drive headers and column edges with `Tester.Press`, `Move` and `Release`, plus double-clicks:
  - a resize calls OnChange once after release and leaves the new width in `TableState.List.Columns`;
  - a reorder calls OnChange once and leaves the new order;
  - a header released in place does not call OnChange, and still sorts on click;
  - fitting a column with a double-click calls OnChange once;
  - a Fixed column is unaffected;
  - a header sort calls OnSortChange and OnChange once each, and rebuilding calls neither;
  - after sorting, the chosen record is still active and Enter calls `OnActivate("b")` once;
  - a removed record is no longer active and Enter calls nothing;
  - a double-click activates once.
- [x] 6.2 Change `data.go` only for a test from 6.1 that fails (design D7 expects none). Verify that all of `go test -run Table ./...` passes.
- [x] 6.3 In `docs/forms-data.md`, document that `OnChange` fires once per finished column move, resize or fit, with an example that saves `TableState.List.Columns`, and that the active row follows its record. Update the bilingual `TableOptions.OnChange` and `OnActivate` entries in `api-notes.json`. Verify the example compiles as a test.

## 7. Compatibility notes and changelog

- [x] 7.1 Add the IME probe test from design D8 (select text, `Compose("x", 1)`, `Compose("", 0)`, compare). Update "Canceling IME composition" in `docs/compatibility.md` to match the result, keeping the advice to test native IMEs. Verify the probe passes and asserts the documented behavior.
- [x] 7.2 Review the hidden-window statements in `docs/advanced.md` (Carousel and Marquee visibility), `docs/overlays-navigation.md` (toast queue timer) and the Toast `Timeout` note in `api-notes.json`. Since MyGo v0.9.0, windows minimized on Windows or X11 draw no frames until shown; correct any statement this makes inaccurate in both languages. Verify by rereading them against MyGo's `docs/ui/motion.md` "Out of sight".
- [x] 7.3 Add CHANGELOG "Unreleased" entries for groups 2–6, with a "Migration notes" subsection covering:
  - landmark roles and the `.Role(...)` opt-out;
  - tab panel naming;
  - Table `OnChange` firing on column gestures;
  - programmatic focus scrolling, marked **BREAKING (behavioral)**.
  Verify every entry matches the implemented behavior and tests.

## 8. Integration verification

- [x] 8.1 Run `task fmt` and `task lint:go` (expect 0 issues) and `task modernize`. Review the diff and keep only changes relevant to this change.
- [x] 8.2 Run `task verify`: tests, vet, lifecycle checks, generated-source consistency, cross-platform builds.
- [x] 8.3 Run `go run ./internal/cmd/genskill`, then `go run ./internal/cmd/genskill -check`. Review the regenerated references for main, header, footer, tabs, table, calendar, chart, command-palette and file-upload, and check they stay self-contained.
- [ ] 8.4 Run `task website:check` and `task website:build`. In a browser, check the Tabs (panel switching, KeepMounted), Table (sort, column resize and reorder), Calendar (keyboard, read-only), Chart (keyboard and pointer selection) and Main, Header and Footer previews.
- [x] 8.5 Run `task test:native` and `task test:native:smoke` in a desktop session for the Gallery, covering Tabs, Table and overlay focus return. If no desktop session is available, record that they were not run.
- [x] 8.6 Write the final summary. List every check that could not be run and why. State that real screen-reader output (VoiceOver, NVDA/Narrator, Orca) was not verified unless it was.
