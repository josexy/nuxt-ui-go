# Tasks

Save every log, image and screenshot under `.work/mygo-0.10.0/`, which Git ignores. Run Go commands with `CGO_ENABLED=0`.

## 1. Baseline and dependency upgrade

- [x] 1.1 On the unmodified tree (MyGo v0.9.2), run `go test ./... -count=1` and `go vet ./...` and confirm both pass. Save the output to `.work/mygo-0.10.0/baseline.txt`, and record any failure before editing.
- [x] 1.2 Run `go get github.com/egoist/mygo@v0.10.0`, then `go mod tidy` (design D1). Verify:
  - `git diff go.mod` changes only the `github.com/egoist/mygo` line;
  - `git diff go.sum` changes only MyGo's two hashes;
  - the `go` directive is still `1.27.3`;
  - `go tool mygo version` prints `mygo 0.10.0`.

  If any other module moves, stop and report it.
- [x] 1.3 Before any other edit, verify the bare upgrade. Run:
  - `go build ./...`, `go vet ./...`, `go test ./... -count=1` and `go tool mygo vet .`;
  - `go build ./...` with GOOS/GOARCH set to windows/amd64, linux/amd64, darwin/arm64 and js/wasm;
  - `GOOS=windows GOARCH=amd64 go build -tags mygo_nowebview ./...`.

  Each must exit 0. Confirm the IME-cancel probes (`go test ./ui -run 'TestIMECancelOverSelectionProbe|TestUpstreamPinSelectedIMECancellationParity|SelectedIMECancellation' -count=1`) still pass, so the known issue in `docs/compatibility.md` still holds. Save the outputs to `.work/mygo-0.10.0/upgrade.txt`.

## 2. Popup placement (`specs/popup-placement`)

- [x] 2.1 Add `ui/popup_placement_test.go` with `ui.NewTester` tests, `Motion.Reduce = true`, one or more per scenario in the spec (design D4):
  - DropdownMenu of 20 items in a 400×240 window, trigger at top 20: panel inside the window; after scrolling to the end, "Item 19" fully visible.
  - Same, trigger at top 170: panel above the trigger, ending above its top edge, with the first item fully visible.
  - DropdownMenu with `Filter: true`: the filter field and the last item are both visible after scrolling.
  - Select, SelectMenu and InputMenu with 20 options, field at top 90: each panel inside the window, and the last option fully visible after scrolling.
  - ContextMenu of 20 items opened by `RightClickAt(60, 150)`: the last item is fully visible after scrolling.
  - Popover with 12 lines of 24 DIPs, trigger at top 20 and at top 170: the panel inside the window, and at top 170 above the trigger with "Line 0" fully visible.
  - A 3-item DropdownMenu in 500×400 keeps its rows' height plus padding, and a 40-option Select in 500×800 is no taller than its MaxHeight.

  Failure messages name `docs/inputs.md` and `docs/overlays-navigation.md` as the docs to update. Run `go test ./ui -run PopupPlacement -count=1`. Expected: only the InputMenu scenario fails, which shows the defect before 2.2. Record which fail.
- [x] 2.2 In InputMenu's popup in `ui/select.go`, make the `ui.Column` that wraps the option list and the empty message `.Shrink(1).MinHeight(0)` (design D3). If the InputMenu test still fails, use the fallback in D3 and record why. Verify:
  - `go test ./ui -run 'PopupPlacement|InputMenu' -count=1` passes;
  - the existing InputMenu tests (`go test ./ui -run 'InputMenu|SearchSelect' -count=1`) pass with unchanged callback counts;
  - an InputMenu with no matches still shows its empty message at the same place: an existing EmptySlot test or a new assertion in 2.1.
- [x] 2.3 If any DropdownMenu, ContextMenu, Select, SelectMenu or Popover scenario from 2.1 fails on v0.10.0, fix it in the component in the same way (a wrapper that does not shrink) and record it. Otherwise record that no other component needed a change. Verify with `go test ./ui -run PopupPlacement -count=1`.
- [x] 2.4 Update the docs to match the tests:
  - `docs/inputs.md`, Popover table and the paragraph after it: the panel is no taller than the room on the side it opens; content past it is cut off, and MaxHeight adds no scrolling. The Select/InputMenu paragraph: list popups fit the window and scroll, so every entry can be reached.
  - `docs/overlays-navigation.md`, DropdownMenu and ContextMenu section: replace "Sizes are limited to the window" with the room rule; long menus scroll inside the window.
  - The matching English and Chinese descriptions in `internal/showcase/catalog.json`, only where they state popup size.

  Verify that each sentence matches a 2.1 test, and that `go test ./internal/showcase/... -count=1` passes.

## 3. Platform, dev-restart and version statements

- [x] 3.1 In `docs/compatibility.md` (design D6):
  - add a "Phones (iOS, Android)" row to the platform table with no verification records;
  - add one sentence under Requirements and platforms: nui is built and verified with `CGO_ENABLED=0` for desktop and the browser, and MyGo's phone targets need cgo with Xcode or the Android NDK, so nui does not support them yet;
  - add "touchscreen scrolling and pinching" to the Windows row's "Not yet verified" column.

  Verify that the statements match the D6 evidence: rerun `CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build ./ui` and confirm it fails in cgo-only code. Save the output to `.work/mygo-0.10.0/phones.txt`.
- [x] 3.2 `mygo dev` state restore (design D7):
  - Write the static audit of nui's `ui.Local` types to `.work/mygo-0.10.0/devstate.md`: which hold transient fields, and what restoring each could show.
  - Where a desktop session is available, run `MYGO_DEV=1 go run ./examples/gallery` twice, with Modal, Slideover, Popover, InputNumber hold, Slider drag and Marquee exercised before the first run quits, and record what the second run shows.
  - If the session is unavailable, record that and why.

  List any defect in the implementation summary as a proposed follow-up. Do not patch it in this change.
- [x] 3.3 Run `grep -rnE 'v?0\.9\.2' docs README.md ui internal website/app .agents/skills`. Confirm the only matches are skill reference version lines, which 5.1 regenerates, and historical statements. Leave CHANGELOG history as it is (design D8). List the matches in the implementation summary.
- [x] 3.4 Add to `CHANGELOG.md` under Unreleased:
  - the upgrade to MyGo v0.10.0, with no other dependency moving;
  - anchored popups now fit the window on the side they open, and the last entries of long DropdownMenu, Select and SelectMenu lists can be reached in short windows;
  - the InputMenu fix;
  - the phone and Windows touch notes.

  Under migration notes, add that `mygo.Version` changed value, for apps that compare it. Verify that each entry corresponds to a check in groups 1–3.

## 4. Rendering and platform verification

- [x] 4.1 Where a desktop session is available, run `task test:native:smoke` and `task test:native`. In the Gallery, with the window resized short (about 300 DIPs), check:
  - DropdownMenu, Select, SelectMenu, InputMenu and Popover open inside the window and their lists scroll to the end;
  - a Table resize and reorder, Input typing (including a triple click in a Textarea) and Modal open and close all work.

  Save screenshots, or record that the checks could not run and why.
- [x] 4.2 Run `task website:check` and `task website:build` and confirm both exit 0. Then open the built site in a browser and check:
  - the footer reads MyGo 0.10.0;
  - the DropdownMenu, Select, SelectMenu, InputMenu, Popover, Modal, Table and Input previews work, with popups in a short preview frame staying inside it.

  Save screenshots, or record that the browser check could not run and why.

## 5. Generated files and full checks

- [x] 5.1 Run `go run ./internal/cmd/genskill`, then `go run ./internal/cmd/genskill -check`. Verify that every regenerated reference's version line reads `(MyGo v0.10.0)`, and that the only other changes come from the docs edited in groups 2–3.
- [x] 5.2 Run `task fmt`, `task lint:go`, `task modernize` and `task verify`, which includes `go generate ./...` drift, `go tool mygo vet .` and the cross builds. Confirm each exits 0, and keep only formatter changes that belong to this change.
- [x] 5.3 Review `git diff --stat` and confirm that only the files named in proposal.md (Impact) and the regenerated skill references changed, with no `replace` directive and no `go.work`. Report every check from groups 1–5 that could not run, and why.

## Workflow follow-up

- Commits, pushes and a PR require the user's explicit permission.
- After review, archive this change with `/opsx:archive`. The earlier `adapt-components-to-mygo-0-9-0`, `unify-component-motion` and `upgrade-mygo-0-9-2` changes are also still unarchived.
