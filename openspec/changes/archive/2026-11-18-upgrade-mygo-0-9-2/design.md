# Design

## Context

`go.mod` pins `github.com/egoist/mygo v0.9.0` for both the runtime and the `tool github.com/egoist/mygo/cmd/mygo` CLI. MyGo publishes no changelog, so the evidence for this design comes from comparing the v0.9.0 and v0.9.2 module directories from `go mod download -json`:

- `apidiff` export data for the packages nui imports: `ui`, `ui/chart`, `mygo`, `i18n` and `plugins/automation`;
- `diff -u` of `docs/ui/*.md`;
- the source diffs of `ui/list.go`, `table.go`, `popovermenu.go`, `combobox.go`, `outline.go`, `headless.go`, `runtime.go`, `element.go`, `ref.go`, `access.go`, `glyphs.go`, `cache.go`, `effect.go` and `dragdrop.go`;
- a trial upgrade through a scratch `-modfile` (results in proposal.md, Why);
- throwaway probes in a scratch module that `replace`s nui with this checkout, for the Table pass-throughs and for composition.

| v0.9.2 change | Where it reaches nui |
| --- | --- |
| `Element.PopoverMenu(build, ...PopoverMenuOptions)` | Nowhere: nui draws its own menus and never calls it |
| `ui.SVG` no longer comparable | Nowhere: options and icons hold `*ui.SVG`; maps such as `map[string]*ui.SVG` compare pointers |
| `Tester` sends keys without Ctrl or Super to the input method while a client composes | Tests that call `Compose` and then `Key`; the `Composing()` guards in `listbox.go:269,887` and `advanced_inputs.go:198,491` are no longer reached from a Tester |
| Each Tester window has its own text system; `RegisterFont` reaches Testers | None needed; Testers may run in parallel |
| `ListState.RowHeight`, `EndReached`, `NearEnd`, `MoveAnimation` | `TableState.List` and `ListboxState.List` are the `ui.ListState` nui hands to `ui.Table` and `ui.List`, so these work without any nui code |
| `OutlineState.Generation` | `TreeState.Outline` holds expansion only; nui flattens rows itself and never calls `ui.Outline`, so it has no effect |
| Text and `Cache()` layers under a scaling transform rasterize at the shown scale (steps of 2^(1/8) while the scale changes) | Popup pop-in and exit `Scale(.95…1)` (`popover.go`), User's avatar `Scale(1.15)` (`display.go`), InputRating's hover `Scale(1.1)` (`advanced_inputs.go`) |
| Content-derived names skip inert copies (exit transitions, leaving Router pages) | Leaving overlay copies (already inert per the unify-component-motion change) |
| A value drag whose source unmounts keeps a ghost; layout keeps measured holds | Any nui drag; every layout. No API change |
| Windows `mygo_nowebview` build tag | nui windows are all `Content:` windows; `GOOS=windows go build -tags mygo_nowebview ./...` passes |

## Goals / Non-Goals

**Goals:**
- Move the pin to v0.9.2 with no source change that only works around the upgrade.
- Make every statement about the pinned MyGo true again, re-verifying each one rather than editing only the number.
- Specify and test the behavior that reaches nui's public API without nui code changing (see `specs/`).

**Non-Goals:**
- Adopting the new MyGo APIs that proposal.md lists under "Not adopted here".
- Changing the public Go API: no new options, fields or exported symbols.
- Pixel-golden tests for the text rasterization change.
- Validating real OS input methods. The compatibility table already lists full system IME workflows as unverified, and this change keeps that wording.

## Decisions

### D1. Upgrade with `go get`; let the tool directive follow
Run `go get github.com/egoist/mygo@v0.9.2`, then `go mod tidy`. Because the `tool` directive resolves through the module requirement, the `mygo` CLI moves with it. Then check that `go.mod` changes only the MyGo line and `go.sum` only MyGo's hashes, and that the `go` directive stays at 1.27.3. MyGo v0.9.2's `go.mod` matches v0.9.0's, so no transitive dependency should move. If one does, stop and review it as a separate dependency change.

*Alternative considered:* editing `go.mod` by hand. Rejected, because `go get` also refreshes `go.sum` and catches any requirement MyGo adds.

### D2. Keep source untouched for the two incompatible API changes
Neither break is reachable from nui, as the table above shows. A guard test for the SVG change, for example one that fails if an `SVG` value lands in an interface that is compared, would only test the Go compiler.

`Element.PopoverMenu` and `SVG` comparability get a single sentence in the CHANGELOG's migration notes, aimed at apps that use MyGo directly next to nui.

### D3. Keep the `Composing()` guards
Under v0.9.2 the guards in `listbox.go` and `advanced_inputs.go` can no longer be reached from a Tester, because the Tester drops those keys first, as real platforms do. They stay:
- they cost one call each;
- they protect against a backend whose filter misses a key;
- removing them would need native verification on four backends, which this change cannot do.

A short comment at each guard will say this, so that nobody reads them as dead code.

*Alternative considered:* removing the guards. Rejected, as above.

### D4. Composition tests go through nui components, not raw MyGo
The new tests in `ui/composition_test.go` build real nui components:
- `Input`, with OnSubmit;
- `InputTags`, with AddOnTab;
- `CommandPalette`, for search, highlight and an action shortcut;
- `Modal` holding an `Input`.

They follow `specs/input-method-composition` scenario by scenario, as the scratch probes did. Each test also asserts the committed path, so it would catch a MyGo change that dropped keys after a commit too.

The existing comment in `ui/forms_test.go` ("Tester.Key injects an ordinary unconsumed application key, bypassing the operating system IME") is reworded to say what v0.9.2 does. The IME-cancel probes in `ui/input_editing_regression_test.go`, `ui/component_contract_test.go` and `ui/upstream_behavior_test.go` stay as they are. They already fail when MyGo fixes the limitation, and only their v0.9.0 wording changes.

### D5. Support `RowHeight` and `EndReached`/`NearEnd` through `TableState.List`, with no new options
`docs/forms-data.md` already says that List fields other than Key, Selection, Sort and Label "follow MyGo's rules". The new fields are named in that list and covered by tests through `nui.Table` (`ui/table_rows_test.go`):
- **RowHeight:** row geometry for 0, 24 and 48, header position and divider, and sorting with an OnChange count.
- **EndReached:** the once-per-approach rule; no call on rebuilds, appends, `ScrollToEnd` or a short first page; and the callback counts from `specs/table-incremental-loading`.

Header height does not depend on RowHeight: MyGo keeps the header's padding, and `tableHeaderDivider` already uses `theme.Space(8)` for it.

`MoveAnimation` is documented as not supported through nui yet. MyGo turns it off only under the desktop's reduced-motion setting; nui's Off level and `AppConfig.DisableAnimations` do not reach it, which would break the motion-level contract of the unify-component-motion change.

*Alternative considered:* new `TableOptions.RowHeight` and `OnEndReached` wrappers. Rejected for this change: they duplicate state that already exists, and they add public API to an upgrade. They can be added later without breaking these specs.

### D6. Version text: give the number where it is a fact; keep "since" history
- `docs/compatibility.md` names the pin: v0.9.2.
- A statement about current behavior that names v0.9.0 is re-verified on v0.9.2 and then reworded:
  - IME cancellation;
  - `Handle.Focus` takes no options (still true; v0.9.2 adds `Handle.SelectAll`, which also takes none);
  - colour-fade build cost: `TestColorTransitionCost` still passes;
  - the exit copy of `PopoverBase`;
  - the header divider not being a part.
- "Since MyGo v0.9.0 …" statements stay, because they are history.
- The skill references take their version line from `go.mod` through `go run ./internal/cmd/genskill`.
- The website label in `website/app/layouts/default.vue` is a literal and is edited by hand. Generating it is a possible follow-up, not part of this change.

### D7. Verify rendering by looking, not by golden images
- **Text under scale:** render the affected states (popup at the start of pop-in and at rest; User avatar highlighted; InputRating hovered) with `Tester.Image()` under both versions through scratch modfiles, at scale 1 and 1.5. Compare the images by eye in `.work/mygo-0.9.2/`.
- **Native:** `task test:native` and `task test:native:smoke` cover the Gallery where a desktop session exists.
- **Website:** `task website:build` and a browser pass over the Table, Tree, Input, InputTags, CommandPalette, Modal, Popover, DropdownMenu, User and InputRating previews cover the Web backend changes.

No pixel assertions are committed: glyph rasterization differs between text stacks, and the change is expected to look sharper, not identical.

## Risks / Trade-offs

- [The rewritten layout cache (measured holds, the `special` flag) could change a layout that the test suite does not measure] → The full suite passes. The Gallery, website and native checks in D7 cover broad layouts, and any drift is reported with screenshots rather than worked around.
- [Scaled text rasterizes at extra sizes during animations, which uses glyph-atlas room and CPU] → The steps are 2^(1/8) apart and nui's scales stay within 0.95–1.15, so at most two extra sizes per animation. The frame-cost tests (`ui/frame_cost_test.go`, `ui/motion_progress_test.go`) still pass; watch the native Gallery for stutter.
- [The Tester now hides keys during composition that real IMEs might deliver on some backend] → D3 keeps the guards, and the compatibility table keeps listing system IME workflows as unverified.
- [Apps that use `TableState.List.MoveAnimation` get animation that ignores nui's Off level] → D5 documents it as unsupported; adoption is a follow-up.
- [Native and browser checks may be unavailable in the implementing environment] → Report each skipped check and its reason, as AGENTS.md requires; never report it as passing.

## Migration Plan

1. Upgrade (D1), then run the whole verification set on the bare upgrade before editing anything else, so that later failures can be attributed.
2. Add the tests (D4, D5), then the comments and docs (D3, D6), and regenerate the skill references.
3. Run the checks in tasks.md.

Rollback is `git revert` of the change. No data, state or public API migrates. Apps pinning nui get v0.9.2 through minimal version selection only when they upgrade nui, or MyGo themselves.
