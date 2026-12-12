# Tasks

## 1. Motion levels and the global switch (`specs/motion/animation-control`)

- [x] 1.1 Record a baseline. Run `CGO_ENABLED=0 go test ./...` on the unmodified tree and save the output under `.work/motion-baseline.txt`. Measure whether one `ElementTransition{Colors: true}` hover fade rebuilds the view or only paints: build a test-only probe with `buildsDuring` in `frame_cost_test.go`, and write the result into design.md's corresponding Risk line. Verify that the baseline file exists and that the Risk line states the measured behavior.
- [x] 1.2 In `theme.go`, per design D1:
  - add `MotionTokens.Disabled` and `AppConfig.DisableAnimations` (ORed into both themes in `Resolve`);
  - add the unexported `motionLevel`, `moves`, `fades`, `colorTransition` and `overlayTransition` helpers.

  Do not remove `t.motion(c)` yet. Verify with table tests for each helper, covering the default, the theme's Reduce, the desktop's `ReduceMotion`, Disabled with and without Reduce, and `Motion.Transition <= 0`.
- [x] 1.3 Add `ui.NewTester` helpers in a new `motion_levels_test.go`. They run a view at Full, at Reduced through the desktop (`TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}`), at Reduced through the theme, and at Off. They also count builds and paints over a clock span. Verify with a smoke test: a Button hover at Off paints its hover colour in the next frame, and nothing is built after that.
- [x] 1.4 Replace every `t.motion(c)` and inline `Motion.Reduce`/`ReduceMotion` check with `moves` or `fades`, following design.md's inventory table: `button.go`, `controls.go`, `input.go`, `select.go`, `listbox_parts.go`, `menu_content.go`, `command_parts.go`, `date_segments.go`, `feedback.go`, `display.go`, `advanced_inputs.go`, `disclosure.go`, `popover.go`, `modal.go`, `toast.go`, `chart.go`, `table_parts.go` and `motion.go`.
  - Change `ModalOptions.Transition=false` (`modal.go:58`) and the desktop Sidebar overlay (`sidebar.go:396`) to force Off on their local theme instead of Reduce.
  - Delete `t.motion`.

  Verify that `CGO_ENABLED=0 go test ./ui/...` passes. Fix only tests that asserted the old "Reduced means everything off" behavior, and list each one with its reason in `.work/motion-test-changes.txt`.
- [x] 1.5 Add the Off scenarios from `specs/motion/animation-control` as tests: the idle window, state changes showing at once, turning off mid-entrance, turning back on, the `Themed` subtree opting out, and `Animate`/`Transition` precedence at each level. Verify that they pass at the end of this group. Then re-run them after groups 4–7, which add the animations they constrain.
- [x] 1.6 Expose the switch:
  - `internal/settings/settings.go`: add an "Animations" Switch bound to `a.Config.DisableAnimations`, inverted.
  - `internal/showcase/catalog.json`: add a `disableAnimations` control to the `app` demo.
  - `api-notes.json` (bilingual): add the `Motion` and `DisableAnimations` notes.

  Verify with a `settings_test.go` case that flips the switch and sees a Collapsible open in one frame, and with `pnpm --dir website prepare:site` regenerating cleanly.
- [x] 1.7 Update `docs/foundations.md`:
  - the Motion row and the reduced-motion paragraph, explaining Full, Reduced and Off, the app-wide switch, precedence over component options, and `c.DisableAnimations()` for app-owned MyGo motion;
  - "When animations stop".

  Update the "Accessibility and motion" section of `docs/compatibility.md`. Start `## Unreleased` in `CHANGELOG.md`, with a **BREAKING (behavioral)** migration note on Reduce versus Disabled. Verify that each statement matches a test from 1.2–1.5.

## 2. Activity indicators (`specs/motion/activity-indicators`)

- [x] 2.1 Spinners and Skeleton use `fades`, so they keep running at Reduced and stop at Off and with `Animate: nui.Set(false)` (design D2). Verify with tests: a loading Button at Reduced has turned a quarter in 250 ms; a loading Input at Off draws the same angle and requests no frames over 2 s; a Skeleton at Reduced changes opacity over 1 s.
- [x] 2.2 Add `LoadingAnimation` with its `Loading*` constants, and make `TableLoadingAnimation` and the `TableLoading*` constants aliases (design D8). Move the bar geometry from `table_parts.go` into one shared function. Verify that existing Table tests pass unchanged, and that a test draws Table and Progress with the same preset at the same clock time with equal covered fractions.
- [x] 2.3 Add `ProgressOptions.Animation`, validated as Table's is, with right-to-left and vertical handling. Verify with tests: the Swing preset over one 2 s cycle; Elastic's vertical motion; an out-of-range preset rejected with the Table panic message.
- [x] 2.4 At Reduced, indeterminate Progress and Table's loading bar draw full length and pulse with `Motion.Pulse`. At Off, they keep today's still bars. A determinate Progress moves to its value only at Full. Verify with the scenarios: Table loading at Reduced, Progress at Off, and a value change at Reduced.
- [x] 2.5 Marquee and Carousel autoplay use `moves`. The Toast countdown keeps its stepped updates at Reduced and Off. Verify with tests:
  - a Marquee at Off stays at offset 0 with at most 2 builds in 2 s;
  - a Carousel at Reduced does not autoplay but its arrows still work;
  - a 1 s toast at Off paints its bar at no more than 5 lengths and closes.
- [x] 2.6 Update the docs:
  - `docs/foundations.md` (Skeleton, Progress, presets);
  - `docs/forms-data.md` (Table loading at Reduced; SelectMenu, Listbox and PinInput spinner and caret notes);
  - `docs/options.md` (Switch spinner);
  - `docs/advanced.md` (Marquee, Carousel autoplay, Chart at Reduced);
  - `docs/overlays-navigation.md` (Toast countdown).

  Also update the bilingual entries in `internal/showcase/catalog.json` and `api-notes.json`, add a Progress `animation` control, update the Button `Animate` note, and add CHANGELOG lines. Verify that `pnpm --dir website prepare:site` regenerates `field_types_gen.go` and `preview/generated.go` cleanly, and that `go run ./internal/cmd/genskill -check` reports only the expected Progress, Table, Skeleton and Button reference changes. Then regenerate them.

## 3. Colour transitions (`specs/motion/color-transitions`)

- [x] 3.1 Apply `colorTransition` to the field and trigger surfaces (design D3): `inputRecipe` in `input.go`, InputNumber (`number.go`), InputTags, the Select, SelectMenu and InputMenu triggers (`select.go`, `listbox.go`) and PinInput cells (`advanced_inputs.go`). Keep Button on the helper. Verify with tests:
  - an Input's border is between its two colours at 75 ms and at the focused colour by 150 ms;
  - at Reduced the fade still runs;
  - with `Motion.Transition = 0` it shows at once while a Popover still scales in;
  - at Off it shows in the next frame.
- [x] 3.2 Apply it to the item surfaces: menu rows (`menu_content.go`), `option_list.go` and Listbox rows, CommandPalette rows, Tree rows, NavigationMenu pill links, Calendar day, month and year cells, and card-variant items in `togglePresentation`. In virtual lists, put it on the row content, never on the row. Verify with tests:
  - the DropdownMenu keyboard highlight cross-fades;
  - a card Checkbox reaches its checked colours over the duration;
  - holding Down 30 times in a 500-item SelectMenu matches Off in highlight, scroll offset and `OnHighlight` count, and stays within a fixed build budget.
- [x] 3.3 Apply it to Banner (clickable), FileUpload's drop area, Carousel dots and the Sidebar rail. Verify with the Carousel-dot scenario and with a FileUpload drag-over test.
- [x] 3.4 Confirm that text-only hover changes stay immediate: Link, Breadcrumb, a hovered Tabs label, NavigationMenu link-variant labels and User text. Verify with a Link test that sees the colour change in the next frame and no further builds.
- [x] 3.5 Document the colour-transition list and the text-colour deviation in `docs/compatibility.md` ("Theme and sizing") and in the relevant component sections of `docs/inputs.md` and `docs/forms-data.md`. Add a CHANGELOG line. Verify that every listed component has a test from 3.1–3.3.

## 4. State motion: Switch, chevrons, NavigationMenu, Sidebar, Drawer (`specs/motion/state-transitions`)

- [x] 4.1 Switch (design D4): the thumb uses `AnimatePose{X}` at Full and is placed directly otherwise, mirrored in right-to-left layouts. The track uses a 200 ms colour transition at Full and Reduced. Verify with the scenarios for Full, right-to-left and Reduced, a callback-count check on toggling, and a Loading Switch that still blocks toggling.
- [x] 4.2 Chevrons: in `tree_view.go`, Tree rows use `AnimatePose{Rotate}` at Full and a plain `Rotate` otherwise. In `navigation_parts.go`, NavigationMenu rotates one `ChevronDown` (or the custom icon) instead of swapping icons. Verify with tests:
  - a Tree chevron is mid-rotation partway through and at 180 degrees at 200 ms;
  - a row scrolled into view already expanded shows 180 degrees with no animation;
  - NavigationMenu draws the same icon, rotated.
- [x] 4.3 Vertical NavigationMenu children (`shell.go`): reuse `disclosureBody`'s clip with `AnimateWith` progress at Full and `Jump` otherwise. Collapsing children are Disabled. Verify with tests: focus moves to the parent at once on collapse; children take no clicks while closing; at Off they open in one frame.
- [x] 4.4 Sidebar (`sidebar.go`):
  - add `SidebarOptions.Transition Optional[bool]`;
  - animate the width with `AnimateWith` at Full;
  - use `Jump` while dragging, on a breakpoint mode switch, at Reduced and Off, and with `Transition=false`.

  Verify with tests: at 100 ms the width is between 64 and 256 and Main's start edge matches it; a drag resize follows the pointer in the same frame; crossing the breakpoint keeps focus and the app model.
- [x] 4.5 Drawer (`motion.go`): animate the snap height with `AnimateWith` from the released height after `DragEnded`, a key, or a `DrawerState.Snap` change, and use `Jump` while dragging. Verify with tests: keyboard Up is mid-way partway through and arrives at 200 ms with `OnSnap(1)` called once; a drag follows the pointer.
- [x] 4.6 Update the docs:
  - `docs/inputs.md`: remove "there is currently no toggle animation";
  - `docs/forms-data.md`: Tree chevron;
  - `docs/overlays-navigation.md`: NavigationMenu, and record that the horizontal viewport, indicator and directional content are not animated;
  - `docs/advanced.md`: Sidebar `Transition`; Drawer snap animation and its Reduced behavior.

  Also update `docs/compatibility.md` (NavigationMenu and Sidebar, Drawer rows), the bilingual catalog and API notes, and add a Sidebar `transition` control and CHANGELOG lines. Verify that `pnpm --dir website prepare:site` and `go run ./internal/cmd/genskill -check` succeed after regeneration.

## 5. Tabs indicator (`specs/motion/state-transitions`)

- [x] 5.1 In `navigation.go` (design D5):
  - move the pill surface off the trigger onto an absolute `ZIndex(-1)` Box that fills it;
  - keep the underline Box;
  - give both a `Match` keyed by the instance's `ui.Local` memory at Full only;
  - animate the active and previous label colours with `AnimateColor` over 200 ms at Full.

  Verify with tests:
  - the pill's bounds are between the first and third triggers at 100 ms and it is drawn under the labels, checked by a pixel probe of the label;
  - the third label's colour is mid-way;
  - a vertical underline indicator travels;
  - two Tabs instances do not exchange indicators;
  - at Reduced and Off the indicator is at its target in the next frame.
- [x] 5.2 Keep styling precedence. Verify with tests: the theme's and the instance's `UI[Indicator].Background` colour the moving and resting pill; a Trigger background override still suppresses the default surface; `Style(Indicator, …)` receives the pill box. Update `tabs_contract_test.go` expectations only where they assert that the pill is the trigger itself.
- [x] 5.3 Update the Tabs section of `docs/overlays-navigation.md` and the catalog and API notes. Add a CHANGELOG migration note on what `Style(Indicator, e)` now receives in pill mode. Verify that `go run ./internal/cmd/genskill -check` is clean after regeneration.

## 6. Overlay transitions (`specs/motion/overlay-transitions`)

- [x] 6.1 Spike, test-only: give a `PopoverBase` panel `Transition{Exit: &ui.Motion{Scale: .95}, ExitDuration: 100ms}`, close it, and use `tt.Image()` to confirm the copy is painted at 50 ms and gone at 100 ms. Confirm that a click 30 ms after closing reaches the button behind. Record the result in design D6. If the copy does not paint, stop and update design D6 and this group before continuing.
- [x] 6.2 Popups: add the exit through `overlayTransition` in `stylePanel` (`popover.go`), which covers Popover and the Select, SelectMenu and InputMenu popups. Also add it to the menu panel and submenus (`menu.go`) and to the custom Tooltip tip (`modal.go:549`). `popIn` fades at Reduced (opacity without scale) and jumps to 1 when the panel is returning from an exit copy. Verify with tests:
  - the Popover exit scenario;
  - the submenu exit with its parent;
  - click-through during an exit;
  - a menu `OnSelect` runs once with focus returned in the same frame;
  - a reopen 40 ms after closing paints one panel;
  - the Reduced fade without scale, through both the desktop and the theme;
  - Tooltip at Off.
- [x] 6.3 Modal (`modal.go`): the backdrop gets a 200 ms fade exit. `Transition=false` and Off leave no copy. Verify with tests: the Modal exit scenario; `AccessAll()` contains no dialog during the exit; the window behind takes a click in the first exit frame; `OnClose` runs once at close.
- [x] 6.4 At Reduced, Slideover and Drawer fade without sliding: the offset is 0 and `presence.value` drives the panel opacity. Toast uses `overlayTransition` with `Y: ±8` over 200 ms. Verify with tests: a Slideover at the theme's Reduce keeps its final position while its opacity rises; a Toast at Reduced fades in place; Toast exits take 200 ms at Full.
- [x] 6.5 Run `CGO_ENABLED=0 go test ./...` and fix tests that read pixels immediately after a close by advancing the exit duration. Do not relax focus or accessibility assertions. Run `python3 scripts/test-native.py --help`. Run `task test:native` if a desktop session is available, and otherwise record that it was not run. Verify that the whole suite is green.
- [x] 6.6 Update the docs:
  - `docs/compatibility.md` "Overlays": remove "disappear immediately on close", and document the fade-only Modal exit;
  - `docs/inputs.md` (Popover and selection popups);
  - `docs/overlays-navigation.md` (Modal, Slideover at Reduced, Tooltip, Toast timing).

  Also update the catalog and API notes, and add a CHANGELOG migration note that closed overlays stay visible for up to 200 ms. Verify that every statement matches a test from 6.2–6.4.
- [x] 6.7 Leaving Slideover and Drawer (`modal.go`), per `specs/motion/overlay-transitions` "A leaving overlay is inert" and "Focus and callbacks do not wait for the exit": while they leave, build their visuals without the modal scope, ignoring input and hidden from assistive technology, so that the window behind takes input from the first exit frame and focus returns at once (to `ReturnFocus` or, through MyGo, to the element focused before they opened). Keep the slide or fade from where the panel was, and a vertical panel's measured height. Verify with tests at Full for Slideover and Drawer: `AccessAll()` has no dialog during the exit; a click behind lands in the first exit frame; focus returns in the closing frame with and without `ReturnFocus`; `OnClose` runs once. Update `docs/overlays-navigation.md`, `docs/compatibility.md`, the catalog note and the CHANGELOG.

## 7. Carousel slide (`specs/motion/state-transitions`)

- [x] 7.1 In `motion.go` (design D7), move the panes into a strip posed with `AnimatePose` to `-Index × width` at Full. Jumps of more than one page start one page from the target. A drag translates the strip, and a release continues from the released offset. At Reduced and Off the strip is placed directly. Verify with tests:
  - Next is mid-way at 100 ms with `OnChange(1)` called once;
  - a 30% drag release continues forward without jumping back;
  - a dot jump from 1 to 5 slides in one page and then builds only pages 4 and 5;
  - right-to-left and vertical directions;
  - at Off, at most 2 builds in 2 s after a page change.
- [x] 7.2 Update `docs/advanced.md` (Carousel: page switching animates, and Embla scroll-through is not provided) and the `docs/compatibility.md` Carousel row, along with the catalog and API notes and the CHANGELOG. Verify that `go run ./internal/cmd/genskill -check` is clean after regeneration.

## 8. Integration checks

- [x] 8.1 Run `task fmt`, `task lint:go`, `task modernize` and `task verify`, and review the formatter diff for unrelated changes. Verify that all of them exit zero.
- [ ] 8.2 Run `task website:check` and `task website:build`. In a browser, check the App demo's animations control and the Switch, Tabs, Tree, NavigationMenu, Sidebar, Carousel, Drawer, Modal, Popover, Tooltip, DropdownMenu, Select, Progress and Toast previews at Full and with the switch off. Verify that both tasks exit zero, and save screenshots under `.work/motion/`.
- [x] 8.3 Re-run the group 1 Off scenarios and the frame-budget tests together under `go test -race ./ui/...` where the environment supports it. Verify that they are green, or record why race checks could not run.
