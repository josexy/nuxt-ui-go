# Tasks

Save every log, image and screenshot under `.work/mygo-0.9.2/`, which Git ignores. Run Go commands with `CGO_ENABLED=0`.

## 1. Baseline and dependency upgrade

- [x] 1.1 On the unmodified tree (MyGo v0.9.0), run `go test ./... -count=1` and `go vet ./...`, and confirm both pass. Save the output to `.work/mygo-0.9.2/baseline.txt`, and record any failure before editing.
- [x] 1.2 Run `go get github.com/egoist/mygo@v0.9.2`, then `go mod tidy` (design D1). Verify:
  - `git diff go.mod` changes only the `github.com/egoist/mygo` line;
  - `git diff go.sum` changes only MyGo's hashes;
  - the `go` directive is still `1.27.3`;
  - `go tool mygo version` prints `mygo 0.9.2`.

  If any other module moves, stop and report it.
- [x] 1.3 Before any other edit, verify the bare upgrade. Run:
  - `go build ./...`, `go vet ./...`, `go test ./... -count=1` and `go tool mygo vet .`;
  - `go build ./...` with GOOS/GOARCH set to windows/amd64, linux/amd64, darwin/arm64 and js/wasm;
  - `GOOS=windows GOARCH=amd64 go build -tags mygo_nowebview ./...`.

  Each must exit 0. Save the outputs to `.work/mygo-0.9.2/upgrade.txt`.

## 2. Input-method composition (`specs/input-method-composition`)

- [x] 2.1 Add `ui/composition_test.go` with `ui.NewTester` tests, one or more per scenario in the spec (design D4):
  - Input: Enter and Escape while composing do not submit; commit "林" then Enter submits exactly once.
  - InputTags with AddOnTab: Enter, Tab and Backspace while composing change no tags, query or focus; commit "阿" then Enter adds exactly one tag.
  - CommandPalette: Down and Enter while composing neither move nor select, and the palette stays open.
  - Modal holding an Input: Escape while composing keeps it open; Escape after canceling closes it.
  - A CommandPalette action bound to Ctrl+J runs exactly once while an Input composes, and the Input's value is unchanged.

  Verify with `go test ./ui -run Composition -count=1`.
- [x] 2.2 Reword the comment in `ui/forms_test.go` (`TestInputReadonlyAndCompositionSubmission`) that says `Tester.Key` bypasses the IME, so that it describes v0.9.2. Add a one-line comment at each `Composing()` guard in `ui/listbox.go` and `ui/advanced_inputs.go` saying why it stays (design D3). Verify that `go test ./ui -run 'Composition|TestInputReadonlyAndCompositionSubmission|TestParityTagsLengthCompositionAndSelection' -count=1` passes and that `task fmt` leaves no diff in these files.
- [x] 2.3 Re-verify the selected-text cancellation limitation on v0.9.2. Run `go test ./ui -run 'TestIMECancelOverSelectionProbe|TestUpstreamPinSelectedIMECancellationParity|SelectedIMECancellation' -count=1` and confirm each still sees the text lost and restored by undo. Then update:
  - the version named in `ui/input_editing_regression_test.go` (comment at `TestIMECancelOverSelectionProbe`);
  - the "Canceling IME composition" section of `docs/compatibility.md`. Name v0.9.2, and add one sentence saying that keys without Ctrl or Command pressed while composing go to the input method, while chords still reach shortcuts.

  Verify that every sentence matches a test from 2.1 or this task.

## 3. Table and Tree state pass-throughs (`specs/table-row-height`, `specs/table-incremental-loading`)

- [x] 3.1 Add RowHeight tests to a new `ui/table_rows_test.go`, through `nui.Table` (design D5):
  - row bounds and the visible row count for RowHeight 0, 24 and 48 on a 50-row, 300-DIP Table;
  - the header's bounds and the first row's top unchanged across those values;
  - a sortable-header click with RowHeight 24, which keeps rows 24 DIPs high and calls OnChange exactly once.

  Verify with `go test ./ui -run TableRowHeight -count=1`.
- [x] 3.2 In the same file, add EndReached and NearEnd tests for every scenario in `specs/table-incremental-loading`:
  - a user scroll to the end with NearEnd 5 calls it once, with the last visible index;
  - rebuilds call nothing more;
  - SetRows appending 20 rows calls nothing;
  - `TableState.List.ScrollToEnd` calls nothing;
  - a short first page calls nothing;
  - a user scroll to the new end calls it exactly once more;
  - OnChange and OnSelectionChange are not called.

  Use `Tester.Scroll` with a positive dy. Verify with `go test ./ui -run TableEndReached -count=1`.
- [x] 3.3 In `docs/forms-data.md`'s Table section:
  - add `state.List.RowHeight` and `state.List.EndReached` / `NearEnd` rows to the state table;
  - name RowHeight, EndReached and NearEnd in the "follow MyGo's rules" paragraph;
  - add a sentence there that `MoveAnimation` is not supported through Table yet, because nui's motion levels do not govern it;
  - in the Filtering and scope paragraph, point to EndReached for loading more.

  Add the matching sentence to the English and Chinese Table descriptions in `internal/showcase/catalog.json`. Verify that each statement matches a 3.1 or 3.2 test, and that `go test ./internal/showcase/... -count=1` passes.
- [x] 3.4 Document in `docs/forms-data.md`'s Tree section, and in the English and Chinese Tree descriptions in `internal/showcase/catalog.json`, that `TreeState.Outline.Generation` has no effect: Tree flattens its own visible rows on each build, and `Outline.Open` and `Outline.List` are the parts it uses. Verify the claim against `ui/tree.go` and `ui/tree_view.go`: no `ui.Outline` call, and no read of `Generation`.

## 4. Version-specific statements and release notes

- [x] 4.1 Re-verify the statements that name v0.9.0 as current, then reword them for v0.9.2 (design D6):
  - `docs/compatibility.md`: the pin line names v0.9.2.
  - `ui.Handle.Focus` still takes no options; check `Handle.Focus` in v0.9.2's `ui/ref.go`. Update `docs/inputs.md` (Focus section) and `docs/compatibility.md` (Accessibility and motion).
  - A colour fade still builds each frame: run `go test ./ui -run TestColorTransitionCost -v -count=1`. Update `docs/compatibility.md` (Theme and sizing row), `docs/foundations.md` ("When animations stop") and the comment above the test in `ui/frame_cost_test.go`.
  - The PopoverBase exit copy: run `go test ./ui -run TestPopoverBaseExitCopySpike -count=1`, then update the comment in `ui/motion_overlay_test.go`.
  - The header divider is still not a part: grep v0.9.2's `ui/table.go`, then update the comment in `ui/table_parts.go`.
  - Leave the historical "since MyGo v0.9.0" sentences as they are.
- [x] 4.2 Change the label in `website/app/layouts/default.vue` from `MyGo 0.9.0` to `MyGo 0.9.2`. Verify that `grep -rn '0\.9\.0' website/app` finds nothing, and that `task fmt:website` leaves the file unchanged.
- [x] 4.3 Add a short note on the `mygo_nowebview` build tag to the Requirements and platforms section of `docs/compatibility.md`: nui's windows are all native-content windows, so a Windows build can drop WebView2. Say that this was verified by cross-build only, and that it has not been run on Windows unless 5.3 runs there. Verify that the documented command runs as written.
- [x] 4.4 Add to `CHANGELOG.md` under Unreleased:
  - the upgrade to MyGo v0.9.2;
  - the Table RowHeight and EndReached/NearEnd pass-throughs, and the MoveAnimation caveat;
  - the Tree `Generation` note;
  - the `mygo_nowebview` note.

  Under migration notes, add that app tests pressing keys during `Tester.Compose` now see the input method take them, and that `Element.PopoverMenu` is variadic and `ui.SVG` is no longer comparable for apps using MyGo directly. Verify that each entry corresponds to a check in groups 1–4.
- [x] 4.5 Run `grep -rnE 'v?0\.9\.0' docs README.md ui internal website/app CHANGELOG.md`. Confirm the only matches left are historical "since" statements and the v0.1.0 changelog section, and list them in the implementation summary.

## 5. Rendering and platform verification

- [x] 5.1 Compare rendering under scale (design D7). With scratch `-modfile`s pinning v0.9.0 and v0.9.2, render `Tester.Image()` at device scales 1 and 1.5 for:
  - a DropdownMenu panel at the start of its pop-in and at rest;
  - a User with its avatar highlighted;
  - an InputRating star hovered.

  Save the pairs to `.work/mygo-0.9.2/scale/`, check that text and icons are as sharp or sharper and placed the same, and record the result. Report any regression instead of working around it.
- [x] 5.2 Run `go test ./ui -run 'Leaving|Exit|Inert' -count=1`. Confirm that leaving overlay copies are still absent from `AccessAll()`, and that the "leaving overlay is inert" behavior of the unify-component-motion change still holds on v0.9.2.
- [x] 5.3 Where a desktop session is available, run `task test:native:smoke` and `task test:native`. In the Gallery, check a Table with column resize and reorder, InputTags and Input typing, DropdownMenu and Modal open and close, and a drag. Save screenshots, or record that the checks could not run and why.
- [x] 5.4 Run `task website:check` and `task website:build`, and confirm both exit 0. Then open the built site in a browser and check:
  - the footer label reads MyGo 0.9.2;
  - the Table (sort, resize, scroll), Tree, Input, InputTags, CommandPalette, Modal, Popover, DropdownMenu, User and InputRating previews work.

  Save screenshots, or record that the browser check could not run and why.

## 6. Generated files and full checks

- [x] 6.1 Run `go run ./internal/cmd/genskill`, then `go run ./internal/cmd/genskill -check`. Verify that every regenerated reference's version line reads `(MyGo v0.9.2)`, and that the only other changes come from the docs edited in groups 2–4.
- [x] 6.2 Run `task fmt`, `task lint:go`, `task modernize` and `task verify`, which includes `go generate ./...` drift, `go tool mygo vet .` and the cross builds. Confirm each exits 0, and keep only formatter changes that belong to this change.
- [x] 6.3 Review `git diff --stat` and confirm that only the files named in proposal.md (Impact) and the regenerated skill references changed, with no `replace` directive and no `go.work`. Report every check from groups 1–6 that could not run, and why.

## Workflow follow-up

- Commits, pushes and a PR require the user's explicit permission.
- After review, archive this change with `/opsx:archive`. The earlier `adapt-components-to-mygo-0-9-0` and `unify-component-motion` changes are also still unarchived, and each has one browser check left.
