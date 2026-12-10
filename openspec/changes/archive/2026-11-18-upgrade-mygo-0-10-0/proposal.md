# Proposal

## Why

NuxtUI Go pins MyGo v0.9.2, but upstream tagged v0.10.0 on 2026-11-17. The release adds iOS and Android backends, touch input (now also on Windows), a system navigation stack, on-screen keyboard traits, `ui/netimage`, restoring state across `mygo dev` restarts, and submenu "aim" for MyGo's own menus. It also changes how popups attached with `AttachTo` are sized. A trial upgrade through a scratch `-modfile`, which left the repository untouched, shows what this means for nui:

- With nui unchanged, `go build ./...`, `go vet ./...`, `go test ./... -count=1` (the full suite, including the IME-cancel probes) and `go tool mygo vet .` all pass on v0.10.0. Cross-builds for windows/amd64, linux/amd64, darwin/arm64, js/wasm, and windows with `mygo_nowebview` pass too.
- `go get github.com/egoist/mygo@v0.10.0` changes only the MyGo line in `go.mod` and its two `go.sum` hashes. MyGo's own `go.mod` is the same as v0.9.2's, so no other dependency moves and the Go toolchain stays at 1.27.3.
- `apidiff` over `mygo`, `ui`, `ui/chart`, `i18n`, `plugins/automation` and `locales/zh-Hans` finds one incompatible change: the `mygo.Version` constant's value. nui does not read it. Everything else is additions.

One change reaches nui's users without any nui code changing. Every `AttachTo` popup is now no taller than the room the window has on the side it opens; on v0.9.2 only popups that scrolled were limited. Scratch probes in a 400×240-DIP window with 20 entries show:

- on v0.9.2 the last entry of DropdownMenu, Select and SelectMenu cannot be reached even when scrolled to the end, because the panel runs past the window edge;
- on v0.10.0 those panels fit and the last entry scrolls into full view;
- InputMenu's last entry is unreachable on both versions, because InputMenu wraps its list in a column that does not shrink (`ui/select.go`).

So the upgrade fixes a real defect in three components and exposes the same defect in a fourth, which needs a small nui fix.

## What Changes

- **Dependency.** Move the MyGo runtime and the `mygo` tool from v0.9.2 to v0.10.0 in `go.mod` and `go.sum`.
- **Popups fit the window.** Specify and test that DropdownMenu, ContextMenu, Select, SelectMenu, InputMenu and Popover panels stay inside the window, and that every entry of a list popup can be scrolled into view. Fix InputMenu so that its option list shrinks with the panel, and check that DropdownMenu's filter variant does too.
- **Text editing from MyGo, no nui change.** MyGo's source changes triple-click selection to whole paragraphs and turns a pasted lone `\r` into a line break. A scratch probe through nui's Textarea and Input shows the same results on v0.9.2 and v0.10.0, so neither is a user-visible change for nui and neither goes into the CHANGELOG.
- **Platforms.** `docs/compatibility.md` will say:
  - MyGo's iOS and Android targets need cgo with Xcode or the Android NDK, which nui's `CGO_ENABLED=0` rule excludes, so phones are neither supported nor verified;
  - touchscreen scrolling and pinching on Windows come from MyGo and have not been verified with nui.
- **`mygo dev` restarts.** MyGo now writes `ui.Local` values to disk under `mygo dev` and restores them after a code change restarts the app. nui keeps 40 `ui.Local` values, some of them transient (overlay presence, drags, press-and-hold). These will be checked by hand and the result documented. Any inconsistency found is reported as a follow-up, not worked around.
- **Version text.** The skill references are regenerated for their version line. The website footer reads `go.mod` and needs no edit. Historical "since MyGo v0.9.0" statements stay as they are.
- **Release notes.** A CHANGELOG entry under Unreleased.
- **Not adopted here (follow-ups).**
  - phone support: `Context.SafeArea`, `Tester.SetInsets`, `Router.SystemStack`;
  - on-screen keyboard traits on nui's Input: `Keyboard`, `ReturnKey`, `Autofill`, `Capitalize`, `Autocorrect`;
  - touch gestures: `Element.PullToRefresh`, `Element.LongPressed`, `InputEvent.Rotation`;
  - `ui/netimage` for Avatar;
  - submenu aim for nui's own DropdownMenu and ContextMenu submenus. MyGo's applies only to `PopoverMenu`, `ContextMenu` and `MenuButton`, which nui does not use;
  - the `mygo` package's `Tabs`, `SystemBars`, `Haptics`, `Share` and `KeepState`.

## Capabilities

### New Capabilities

- `popup-placement`: where nui's anchored popups appear and how big they are relative to the window. Covers DropdownMenu, ContextMenu, Select, SelectMenu, InputMenu and Popover panels; their limit to the room on the side they open; and every list entry being reachable by scrolling.

### Modified Capabilities

None. `openspec/specs/` has no capabilities yet; the earlier MyGo-related changes are not archived.

## Impact

- **Dependencies:** `go.mod` and `go.sum` only: `github.com/egoist/mygo` v0.9.2 → v0.10.0, which also moves the `tool github.com/egoist/mygo/cmd/mygo` CLI.
- **Library code:** `ui/select.go` (InputMenu's list wrapper), and `ui/menu.go` or `ui/menu_content.go` only if DropdownMenu's filter variant shows the same defect. No public API is added or removed.
- **Tests:** a new `ui/popup_placement_test.go` with `ui.NewTester` regression tests for each component in `specs/popup-placement`.
- **Docs and website:** `docs/compatibility.md`, the Overlays and inputs sections where they describe popup size, and `CHANGELOG.md`; regenerated `.agents/skills/nuxt-ui-go/references/components/*.md`. No website demo or option editor changes, because no option or default changes. The footer label follows `go.mod` when `task website:build` runs.
- **Platforms:** MyGo's desktop and Web backends changed: touch on Windows, glyph-atlas repaint across windows, layout cache. These are verified through `task test:native`, `task website:build` and a browser check where the environment allows. Any check that cannot run will be reported.
