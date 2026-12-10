# Proposal

## Why

NuxtUI Go pins MyGo v0.9.0, but the latest release is v0.9.2 (after v0.9.1). The upgrade brings faster layout, sharper text under scale transforms, a drag ghost that survives its source unmounting, per-Tester text systems, and Tester input-method modeling. Before moving the pin, we needed to know whether nui's code must change. A trial upgrade, run with a scratch `-modfile` without touching the repository, answers that:

- With nui unchanged, `go build ./...`, `go vet ./...`, `go test ./... -count=1` (the full suite) and `go tool mygo vet .` all pass on v0.9.2. Cross-builds for windows/amd64, linux/amd64, darwin/arm64 and js/wasm pass too.
- `go get github.com/egoist/mygo@v0.9.2` changes only the MyGo line in `go.mod` and its `go.sum` entries. No other dependency moves, and the Go toolchain requirement stays the same.
- `apidiff` over `ui`, `ui/chart`, `mygo`, `i18n` and `plugins/automation` finds two incompatible changes, and nui uses neither: `Element.PopoverMenu` became variadic (nui never calls it), and `ui.SVG` is no longer comparable (nui holds only `*ui.SVG` and never compares SVG values).

No source change is required. Some things still need work: text that names v0.9.0, comments that are now false, and MyGo behavior that reaches nui's public API without any nui code changing. Those need tests and documentation before the next release.

## What Changes

- **Dependency.** Move the MyGo runtime and the `mygo` tool from v0.9.0 to v0.9.2 in `go.mod` and `go.sum`.
- **Version-specific text.** Re-verify, then reword, each statement that names v0.9.0 as current:
  - the pin in `docs/compatibility.md`;
  - the IME known issue, which still reproduces on v0.9.2;
  - `ui.Handle.Focus` still taking no options;
  - the cost of a colour fade, still one build per frame;
  - the MyGo version label in `website/app/layouts/default.vue`;
  - comments in `ui/table_parts.go`, `ui/frame_cost_test.go`, `ui/motion_overlay_test.go` and `ui/input_editing_regression_test.go`;
  - the version line of the generated skill references.

  Historical "since MyGo v0.9.0" statements stay as they are.
- **Input-method composition.** v0.9.2's `ui.Tester` sends keys without Ctrl or Super to the input method while text is composing, as each platform's IME filter does. The comment in `ui/forms_test.go` that says `Tester.Key` bypasses the IME becomes false. New regression tests will check that composing text never submits a field, adds a tag, moves a list highlight or closes an overlay, and that committing still works.
- **Table rows through `TableState.List`.** `TableState.List` is the `ui.ListState` that nui hands to `ui.Table`, so two v0.9.2 fields already work through nui (scratch probe):
  - `RowHeight` sets every body row to that height. The header keeps its height.
  - `EndReached` and `NearEnd` load more rows as the user scrolls near the end. They fire once per approach, never on rebuilds, page appends or app-driven scrolling.

  Both will be specified, tested and documented. `MoveAnimation` also passes through, but nui's motion levels do not govern it, so it will be documented as unsupported for now.
- **Tree.** `TreeState.Outline.Generation` has no effect, because nui flattens its own rows rather than calling `ui.Outline`. This will be documented.
- **Rendering re-checks, no code change.**
  - Text under nui's scale transforms now rasterizes at its shown scale: popup pop-in and exit (0.95), User's highlighted avatar (1.15) and InputRating's hover (1.1).
  - The copy of a leaving overlay is now left out of content-derived accessible names, which strengthens the existing "leaving overlay is inert" rule.
  - Layout caching was rewritten, and the Web backend changed.

  These will be checked in the Gallery and the website previews.
- **Windows build tag.** nui and its examples cross-build with v0.9.2's `mygo_nowebview` tag, which drops WebView2 from native-only Windows apps. Compatibility will document it, saying which parts are verified.
- **Release notes.** Add a CHANGELOG entry under Unreleased, with a migration note: app tests that press keys during `Tester.Compose` now see the IME take them.
- **Not adopted here (follow-ups).**
  - `ui`: `Handle.SelectAll`, `TokenField.Query`, `PopoverMenuOptions`, `ListState.MoveAnimation` under nui motion levels, `OutlineState.Generation` for Tree, `Element.TruncateStart`, `Element.Touches`.
  - SVG: `SVG.WithDark`, `SVG.Unsupported`, SVG text and markers.
  - Other packages: `chart.MinMaxIndex` for Chart, `SpringOptions.Progress` and `SettleTime`, `ui.Recorder`, `Painter.ShaderInstances`, `Context.TextSystem`, and the `mygo` package's menu badges and window corner radius.

## Capabilities

### New Capabilities

- `input-method-composition`: how nui's text-entry components treat keys while an input method composes. Composing never triggers component actions, committing does, and the selected-text cancellation limitation stays tracked.
- `table-row-height`: a fixed body-row height for Table set through `TableState.List.RowHeight`, and how it relates to the header and cell content.
- `table-incremental-loading`: when Table asks the app for more rows through `TableState.List.EndReached` and `NearEnd`, and when it does not.

### Modified Capabilities

None. `openspec/specs/` has no capabilities yet; the two earlier MyGo-related changes are not archived.

## Impact

- **Dependencies:** `go.mod` and `go.sum` only: `github.com/egoist/mygo` v0.9.0 → v0.9.2, which also moves the `tool github.com/egoist/mygo/cmd/mygo` CLI.
- **Library code:** no required changes. Comments change in `ui/table_parts.go`. No public API is added or removed.
- **Tests:** new `ui.NewTester` regression tests for composition and for the `RowHeight` and `EndReached` pass-throughs. Comment updates in `ui/forms_test.go`, `ui/frame_cost_test.go`, `ui/motion_overlay_test.go` and `ui/input_editing_regression_test.go`.
- **Docs and website:**
  - `docs/compatibility.md`, `docs/inputs.md`, `docs/foundations.md`, `docs/forms-data.md` (Table and Tree) and `CHANGELOG.md`;
  - `website/app/layouts/default.vue`;
  - the bilingual Table and Tree descriptions in `internal/showcase/catalog.json`, which the website's component pages are generated from;
  - regenerated `.agents/skills/nuxt-ui-go/references/components/*.md`.
- **Platforms:** rendering and input changes in MyGo's macOS, Windows, Linux and Web backends. These are verified through `task test:native`, `task website:build` and a browser check where an environment allows, and any check that cannot run will be reported.
