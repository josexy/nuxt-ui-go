# Design

## Context

`go.mod` pins `github.com/egoist/mygo v0.9.2` for both the runtime and the `tool github.com/egoist/mygo/cmd/mygo` CLI. MyGo publishes no changelog. The evidence for this design comes from comparing the v0.9.2 and v0.10.0 module directories that `go mod download -json` reports:

- `apidiff` export data for every MyGo package nui imports: `mygo`, `ui`, `ui/chart`, `i18n`, `plugins/automation` and `locales/zh-Hans`;
- `diff -u` of `docs/ui/*.md`, `docs/cli.md` and `docs/mobile/`;
- the source diffs of `ui/layout.go`, `input.go`, `headless.go`, `textinput.go`, `text_input_client.go`, `editor*.go`, `textselection.go`, `popovermenu.go`, `runtime.go`, `window.go` and `devstate.go`, and of `internal/keepstate`;
- a trial upgrade through a scratch `-modfile` (results in proposal.md, Why). It also tried `GOOS=android` and `GOOS=ios` builds of `./ui` with `CGO_ENABLED=0`. Both fail inside MyGo's `internal/mobile` and in purego, which needs cgo on those targets;
- throwaway probes in a scratch module that `replace`s nui with this checkout, built once against each MyGo version.

| v0.10.0 change | Where it reaches nui |
| --- | --- |
| `mygo.Version` value | Nowhere: nui does not read it |
| Every `AttachTo` element is no taller than the window's room on the side it opens. v0.9.2 limited only elements that scroll themselves | nui panels attach with `AttachTo` (`popover.go` `positionPanel`) and are columns, not scroll containers, so on v0.9.2 they ran past the window. On v0.10.0, DropdownMenu (with and without filter), Select, SelectMenu and Popover fit. InputMenu does not, because its list sits in a wrapping `ui.Column` (`select.go`, InputMenu popup) that does not shrink |
| Triple click selects a paragraph, not a visual line; a pasted lone `\r` becomes a line break | No observable change through nui: a scratch probe gives the same Textarea triple-click selection (`"Xsecond"`) and paste results (`"a b"` in Input, `"a\nb"` in Textarea) on both versions |
| Touch on Windows; `DragWindow` under a finger moves the window | No nui component uses `DragWindow`. Scrolling comes from MyGo |
| Phone backends, `SafeArea`, keyboard traits, `PullToRefresh`, `LongPressed`, `Router.SystemStack`, `netimage` | None: nui uses none of them, and phone builds need cgo |
| `mygo dev` writes scroll offsets and `ui.Local` values (`internal/keepstate`, including unexported fields and `time.Time`) and restores them once after a restart | nui's 40 `ui.Local` sites. Restoring is skipped for `ui.Handle` and other MyGo-owned types, functions, channels and interfaces |
| Submenu aim in `PopoverMenu`, `ContextMenu` and `MenuButton` | None: nui draws its own menus |
| Escape and Back taken by a shortcut are reported to the system as handled | nui closes overlays with `OverlayShortcut`, which this check skips. No observable change in Tester |
| Glyph atlases repaint windows that share them (#1920); layout and element field reordering | All windows and layouts. No API change |

## Goals / Non-Goals

**Goals:**
- Move the pin to v0.10.0 with no source change that only works around the upgrade.
- Turn the popup behaviour v0.10.0 brings into a tested contract (`specs/popup-placement`), and close the InputMenu gap so all list popups meet it.
- Keep every statement about MyGo in the docs true, and add the platform statements phones and Windows touch now need.

**Non-Goals:**
- Adopting the APIs proposal.md lists under "Not adopted here".
- Supporting or verifying iOS and Android, or relaxing the `CGO_ENABLED=0` rule.
- Making long Popover content scroll by itself. Popover content that does not fit is cut off at the panel's edge, as on v0.9.2.
- Changing default MaxHeights, placements or offsets, or the public Go API.

## Decisions

### D1. Upgrade with `go get`; let the tool directive follow
Run `go get github.com/egoist/mygo@v0.10.0`, then `go mod tidy`. Then check:
- `go.mod` changes only the MyGo line, and `go.sum` only MyGo's two hashes;
- the `go` directive stays 1.27.3;
- `go tool mygo version` prints `mygo 0.10.0`.

MyGo's `go.mod` is the same in both versions, so if any other module moves, stop and review it as a separate change.

*Alternative considered:* editing `go.mod` by hand. Rejected, because `go get` also refreshes `go.sum`.

### D2. Let MyGo limit popup height; do not compute the room in nui
v0.10.0's `AttachTo` measures the room after the anchor is laid out, in the same frame. A nui-side limit would have to read `anchor.Bounds()` and the window size from the previous frame, so it would lag by one frame on resize and on scroll. It would also duplicate MyGo's flip rules. nui therefore keeps its MaxHeight defaults as an upper bound and leaves the room to MyGo. The specs pin the result, so a later MyGo change that breaks it fails the tests.

*Alternative considered:* a nui limit as well, as a safety net. Rejected, because the two limits could disagree for a frame and make the panel jump.

### D3. Fix InputMenu by letting its list wrapper shrink
In the InputMenu popup, the `ui.Column` that holds the option list and the empty message becomes `.Shrink(1).MinHeight(0)`. The list then gets the room MyGo leaves, as it already does in Select, where the list is a direct child of the panel. The wrapper stays, so element identity, the `options` key, and the empty slot's place and parts do not change.

*Alternative considered:* removing the wrapper so the list sits in the panel as in Select. It works too, but moves the empty message, which has a public `EmptySlot` part, to another parent. It is kept as the fallback if D3's test still fails.

DropdownMenu with a filter field already fits under v0.10.0 (scratch probe), so `menu.go` and `menu_content.go` change only if the tests in D4 show otherwise.

### D4. Popup placement tests go through nui components
A new `ui/popup_placement_test.go` uses `ui.NewTester` with `Motion.Reduce = true`, so pop-in scaling does not affect bounds, and follows `specs/popup-placement` scenario by scenario:
- **Panel bounds:** read through `Tester.Find` on a label given through `PopoverOptions.Label`, `MenuOptions.Label`, or the Panel part's style hook.
- **"Fully visible":** `Find` returns the clipped box, so an entry is fully visible when its box has its full row height and lies inside both the panel and the window.
- **Scrolling:** repeated `Tester.Scroll` over the list, then `Frame`.

Each test that depends on MyGo's room rule names the docs to update in its failure message: `docs/inputs.md` (Popover) and `docs/overlays-navigation.md` (menus), as AGENTS.md requires for docs that state MyGo behavior.

### D5. Text-editing changes: nothing to ship
Triple-click and lone `\r` behaviour belong to MyGo's editor. nui neither implements nor documents them. A scratch probe through nui's Textarea and Input shows identical results on both versions, so there is no user-visible change to test or to note in the CHANGELOG. nui's InputTags `AddOnPaste` receives the clipboard text before MyGo normalizes it, and splits on its own separators, so it is unchanged. The existing paste tests confirm this.

### D6. Platform statements in `docs/compatibility.md`
- **Phones.** One sentence under Requirements and platforms: nui is built and verified with `CGO_ENABLED=0` for desktop and the browser. MyGo's iOS and Android targets need cgo with Xcode or the Android NDK, so nui does not support them yet. A "Phones (iOS, Android)" row in the platform table: no verification records.
- **Windows touch.** In the Windows row's "Not yet verified" column: touchscreen scrolling and pinching.

Both are project facts, not claims about MyGo behaviour that nui tests could check, so they need no test.

### D7. Check `mygo dev` state restore by hand, and fix nothing blind
nui's examples have no `mygo dev` project configuration. Setting `MYGO_DEV=1`, as `mygo dev` does, turns the restore on for a plain `go run`, and two runs of the same binary name share the saved state.

**Static audit.** Which nui `ui.Local` types hold transient fields that would be restored:
- `popState`, `slidePresence`, Modal's `modal-presence` flag;
- `numberPress`, `sliderInputMemory`, `rangeSliderMemory`;
- `marqueeRun`, `splitterLocal`.

**Manual check**, where a desktop session exists. Run `MYGO_DEV=1 go run ./examples/gallery` twice, opening and closing these between runs: a Modal, a Slideover, a Popover, an InputNumber held down, a Slider drag, a Marquee. Look for a stray exit animation, focus moving to a closed overlay's trigger, a stuck drag or repeat, and a Marquee jump.

Any defect is recorded in the implementation summary and proposed as a follow-up. It is not patched here, because the fix, for example keeping transient state outside `ui.Local`, is a design question of its own.

### D8. Version text
The footer (`website/app/layouts/default.vue`) and the skill references read `go.mod`. Run `go run ./internal/cmd/genskill`, and the website build picks up the new version. "Since MyGo v0.9.0" sentences stay, because they are history. The v0.9.2 entries shipped in the v0.1.1 section and stay there; this change opens a new Unreleased section above it.

## Risks / Trade-offs

- [MyGo's layout changes (element field order, auto-margin caching, `hidden`) could shift a layout the suite does not measure] → The full suite passes on the trial. D4's tests and the Gallery and website checks in tasks.md cover popups and broad layouts, and any drift is reported with screenshots rather than worked around.
- [`Tester.FingerDown` and `SetInsets` switch on MyGo's touch pipeline for the whole test binary] → No nui test uses them in this change. Any future touch test should run in its own package or process.
- [The D3 shrink could let the list collapse to 0 when the room is tiny] → MyGo's room already floors at 0, and the spec only asks for reachability. A popup with no room at all shows nothing, as MyGo's own `ui.Select` does.
- [`mygo dev` restore may surface stale nui state] → D7 audits and reports it. It cannot affect release builds, because MyGo compiles no restore into them.
- [Native and browser checks may be unavailable in the implementing environment] → Report each skipped check and its reason, as AGENTS.md requires; never report it as passing.

## Migration Plan

1. Upgrade (D1), then run the whole verification set on the bare upgrade before editing anything else, so later failures can be attributed.
2. Add the popup tests (D4). Confirm that only InputMenu's fail, then apply D3.
3. Update docs and CHANGELOG (D5, D6, D8), and regenerate the skill references.
4. Do the D7 check and the platform checks in tasks.md.

Rollback is `git revert` of the change. No data, state or public API migrates. Apps get v0.10.0 through minimal version selection only when they upgrade nui or MyGo themselves.
