# Design

## Context

See proposal.md for the motivation and specs/motion/* for the required behavior. This section records the current state of each component, Nuxt UI v4's behavior, and the MyGo v0.9.0 facts the approach relies on.

**Motion gating today.** `Theme.motion(c)` (`theme.go:127`) is `!t.Motion.Reduce && !c.Preferences().ReduceMotion`. About 25 call sites use it, or repeat it inline in `motion.go:290` and `:663`. It turns off everything alike: spinners, Skeleton, Button's colour fade, popup entrances, disclosure height, Marquee and Carousel autoplay. `FollowPreferences` folds the desktop preference into `Motion.Reduce`. `ModalOptions.Transition=false` and the desktop Sidebar overlay work by forcing `Motion.Reduce` on a local copy (`modal.go:58`, `sidebar.go:396`).

**Inventory against Nuxt UI v4.** Upstream behavior comes from the `v4` branch, `src/theme/*.ts` and `src/runtime/keyframes.css`.

| Component | nui today | Nuxt UI v4 | Plan |
| --- | --- | --- | --- |
| Accordion, Collapsible | height and chevron, 200 ms | same; height kept under reduced motion | keep; height stays instant at Reduced (D9) |
| Button | colour transition, spinner | `transition-colors`, `animate-spin` | keep; colours and spinner run at Reduced |
| Inputs (Input, Textarea, InputNumber, InputTags, PinInput), Select, SelectMenu and InputMenu triggers | none | `transition-colors` | add colour transitions (D3) |
| Menu, listbox and CommandPalette items, Tree items, NavigationMenu pill links, Calendar cells, card Checkbox and Radio items, Banner, FileUpload, Carousel dots, Sidebar rail | none | `transition-colors` / `transition` | add colour transitions (D3) |
| Link, Breadcrumb, Tabs hover label, User text | none | `transition-colors` (text colour) | stay instant (D3) |
| Switch | instant | thumb translate and track background, 200 ms | add (D4) |
| Tabs | indicator jumps | indicator `transition-[translate,width]` 200 ms | add shared-element slide (D5) |
| Tree, NavigationMenu chevrons | static `Rotate(180)`; NavigationMenu swaps icons | `rotate-180` 200 ms | add rotation pose (D4) |
| NavigationMenu vertical children | instant | `collapsible-down/up` 200 ms | add disclosure clip (D4) |
| NavigationMenu horizontal viewport, indicator, directional content | per-item popup menus | shared viewport with resize and slide | not feasible without restructuring; record as a limitation |
| Sidebar | width jumps | `transition-[width]` 200 ms, `transition` prop | add (D4), plus `SidebarOptions.Transition` |
| Carousel | page jumps; drag snaps back | Embla scroll animation | add page slide (D7) |
| Drawer | snap height jumps | Vaul snap animation | add (D4) |
| Modal | entrance only | `scale-in`/`scale-out` and fade, 200 ms | add fade exit (D6) |
| Popover, Tooltip, DropdownMenu, ContextMenu, Select/SelectMenu/InputMenu popups | entrance only (`popIn`) | `scale-in`/`scale-out` 100 ms | add exit (D6) |
| Slideover | enter and exit | same | keep; Reduced becomes a fade |
| Toast | 150 ms, 8 DIP enter and exit | 200 ms slide and fade; stacking, pulse and swipe | align to 200 ms; stacking, pulse and swipe out of scope |
| Progress | determinate 200 ms; indeterminate Carousel only | four presets; `motion-reduce:animate-pulse` | add presets and Reduced pulse (D8) |
| Table loading bar | four presets; static when reduced | same presets; `motion-reduce:animate-pulse` | Reduced pulse (D8) |
| Skeleton | pulse | `animate-pulse`, not gated | pulse at Reduced (D2) |
| Marquee | travels | `motion-safe:` only | unchanged (Full only) |
| User avatar, InputRating, Chart | scale or interpolate | User `motion-reduce:transition-none` | unchanged (Full only) |
| Checkbox, Radio, Slider, Stepper, Pagination, Timeline, Avatar, Badge, Chip, Kbd, Card, Alert, Separator, ColorPicker, ScrollArea, Splitter, layout | none | none | nothing to add |

**MyGo v0.9.0 facts used.**
- `ElementTransition` animates position, size (`Width`, `Height` alone), background and border colours, and shadows, but not text colour. It also has `Enter` and `Exit` motions with `ExitDuration` and `ExitEase`. A negative `Duration` makes changes instant and leaves no exit copy.
- An element that stops being built leaves an exit copy when its parent is still built. The copy ignores input, focus and assistive technology. This includes elements built directly in the overlay layer: `transition.go:656` keeps the layer alive (`overlayExits`, `runtime.go:769`).
- `PopoverBase` builds its panel directly in the layer (`base.go:673`). nui's custom Tooltip builds its tip there too (`modal.go:549`). `DialogBase` builds its backdrop there and nests the panel inside it (`base.go:698`).
- `Match` moves an element from where its match was in the frame before, even from another parent. Shared elements do not fly under the desktop's reduced motion.
- `AnimatePose` moves elements in frames that only paint. Values from `AnimateTo` and `AnimateColor` rebuild the view while they move.
- Under the desktop preference, MyGo itself turns poses, values, positions and collapses instant, and keeps fades, colours and `Loop`. It knows nothing about `Theme.Motion.Reduce`.
- `ZIndex(-1)` paints an element under its siblings but above its parent's background.
- An element's `Enter` plays only if its parent existed in the previous frame. That is why `popIn` animates entrances with `AnimateWith` rather than with `Enter`.

## Goals / Non-Goals

**Goals:**
- Route every animation decision through one resolved motion level, so new components cannot drift again.
- Prefer paint-only motion (transitions, poses, exit copies, `Draw` loops) over values that rebuild the view. Use rebuilding values only where layout must follow, such as Sidebar width or Drawer height, or where text colour must change in step, as for Tabs labels.
- Keep identity, focus, drafts, selection and callback counts unchanged at every level. Prove it with `ui.NewTester` tests at Full, Reduced (both the desktop preference and the theme) and Off.

**Non-Goals:**
- Calling `c.DisableAnimations()` from nui. It is window-wide and frame-scoped, and it would also stop the app's own animations. Apps that want MyGo's own motion off as well can call it themselves; the docs will say so.
- Animating text colour on hover.
- NavigationMenu's shared viewport; Toast stacking, expand, pulse and swipe; Embla's scroll-through for multi-page jumps.
- Changing MyGo-owned motion: scroll glide, caret blink and `CollapsibleBase` internals beyond what `disclosureProgress` already controls.
- A site-wide animations switch in the website's preview toolbar. The website exposes the switch through the App demo's control and the per-demo options.

## Decisions

### D1. One resolved level and a few helpers in `theme.go`
Add `MotionTokens.Disabled bool` and `AppConfig.DisableAnimations bool`. `Resolve` ORs the latter into both themes before choosing one. Add unexported helpers:

- `t.motionLevel(c) motionLevel` returns:
  - `motionOff` if `t.Motion.Disabled`;
  - else `motionReduced` if `t.Motion.Reduce || c.Preferences().ReduceMotion`;
  - else `motionFull`.
- `t.moves(c) bool`: Full only. Used for scale, slide, rotation, height, width, travel and autoplay.
- `t.fades(c) bool`: Full or Reduced. Used for opacity, colour transitions, spinners and pulses.
- `t.colorTransition(c) (ui.ElementTransition, bool)` returns `{Colors: true, Shadows: true, Duration: t.Motion.Transition}`. It returns false at Off or when `Transition <= 0`.
- `t.overlayTransition(c, enter, exit ui.Motion, d, exitD time.Duration) ui.ElementTransition`:
  - at Reduced, it strips `X`, `Y`, `XPercent`, `YPercent`, `Scale`, `Rotate` and `Collapse` from both motions, because MyGo does not see `Theme.Motion.Reduce`;
  - at Off, it returns `Duration: -1, ExitDuration: -1`.

`t.motion(c)` is deleted. Each call site picks `moves` or `fades` according to the inventory table. Per-component `Animate` and `Transition` options are ANDed with the helper, so they can only turn motion down. `ModalOptions.Transition=false` and the desktop Sidebar overlay force `motionOff` on a local copy instead of `Reduce`, because a Reduced fade would contradict `Transition=false`.

*Alternatives considered:*
- A boolean `Animations Optional[bool]` on `Theme`. Its unset-means-on default needs `Optional` plumbing everywhere, and the `Resolve` OR is simpler with a plain bool, whose zero value keeps today's default.
- Calling `c.DisableAnimations()` every frame from `App`. Rejected (see Non-Goals).

### D2. Reduced realigned with Nuxt UI v4 and MyGo
`fades` is true at Reduced, so these continue under reduced motion:
- spinners (`drawLoadingSVG`'s `animated`);
- Skeleton's pulse;
- Button's and the new colour transitions;
- overlay fades.

Movement stays off. This matches Nuxt's `keyframes.css` reduced-motion block, which reduces `scale-*` and `slide-*` to opacity, and its unconditional `animate-spin` and `animate-pulse`. It also matches MyGo's `Loop` and colour behavior. The CHANGELOG marks this **BREAKING (behavioral)**: apps that want everything off move from `Motion.Reduce` to `Motion.Disabled` or `AppConfig.DisableAnimations`.

### D3. Colour transitions on the surface element only
Each listed component applies `t.colorTransition(c)` to the element whose background, border or shadow changes:
- `controlStyle` and `inputRecipe` sites, the PinInput cell, menu rows (`menu_content.go`), `option_list.go` rows, CommandPalette rows, Tree rows, NavigationMenu pill links, Calendar day, month and year cells;
- `togglePresentation`'s card root, Banner's root, FileUpload's drop area, Carousel dots and the Sidebar rail.

Inside virtual lists the transition goes on the row's content element, never on the row, because MyGo places rows itself. Text colour is not animated, because `ElementTransition.Colors` does not cover it. `AnimateColor` would rebuild the whole view on every hover, which contradicts the performance goal.

*Alternative considered:* `AnimateColor` for text everywhere. Rejected for cost. It is used only for Tabs labels (D5), where a visible mismatch would otherwise appear.

### D4. State motion: poses for transforms, values only where layout follows
- **Switch thumb.** `AnimatePose{X}` relative to the unchecked offset, over 200 ms `EaseOut`, mirrored in right-to-left layouts. The track uses `ElementTransition{Colors, Duration: 200ms}` at Full and Reduced. At Reduced and Off the thumb gets its final offset through `Left` directly, with no pose.
- **Chevrons.** Tree rows (`tree_view.go`) and NavigationMenu items (`navigation_parts.go`) use `AnimatePose{Rotate: 180}` at Full and a plain `Rotate` otherwise. NavigationMenu stops swapping `ChevronDown` for `ChevronUp` and rotates one icon, as Nuxt does. A row that first appears already expanded is posed at once, because MyGo shows a first pose without motion.
- **Vertical NavigationMenu children.** Reuse `disclosureBody`'s clip, driven by `AnimateWith(…, 200ms)` progress at Full and by `Jump` otherwise. Collapsing children are `Disabled`, as Collapsible's are.
- **Sidebar width.** `root.Width(root.AnimateWith("nui-sidebar-width", w, 200ms, EaseOut))` at Full. Use `Jump` while the resize handle is dragged, when the breakpoint switches mode, at Reduced and Off, and with `Transition=false`. This is a layout value, so content beside the Sidebar reflows each frame, as with Nuxt's CSS width transition; a paint-only transform cannot do that.
- **Drawer snap.** The same pattern on `s.height`: `Jump` while dragging, `AnimateWith` from the released height after `DragEnded` or a key or state snap.

### D5. Tabs indicator as a shared element
- **Underline variant:** keep the absolute indicator `Box`, keyed per trigger.
- **Pill variant:** the active surface moves off the trigger's own style onto a new absolute `Box` with `ZIndex(-1)` that fills the trigger. It paints under the label and above the trigger background, and gets the radius and shadow the trigger used to get.

Both carry `ElementTransition{Match: tabsIndicatorMatch{memory}, Position: true, Size: true, Duration: 200ms}` at Full only:
- `memory` is the instance's existing `ui.Local` pointer, so two Tabs instances never share an identity;
- at Reduced, MyGo already refuses to fly; at the theme's Reduce and at Off, nui omits the `Match`.

The active and previous labels take `TextColor(label.AnimateColor("fg", fg, 200ms))` at Full, so the inverted label never shows outside the pill. This costs view builds only for the 200 ms after a selection change.

The Indicator part, theme and instance styles now style the new pill box, and a Trigger background override still suppresses the default surface. **Risk:** an app `Style(Indicator, e)` callback that set trigger-level properties in pill mode now affects the box. The CHANGELOG calls this out.

*Alternative considered:* animating `Left` and `Width` of an absolute indicator in the trigger list. That needs measured trigger bounds from the frame before, so the first slide would be wrong and resizes would lag. `Match` reads the bounds itself.

### D6. Overlay exits: exit copies, keeping `popIn` for entrances
- **Spike result (task 6.1).** Confirmed in `TestPopoverBaseExitCopySpike` (`ui/motion_overlay_test.go`): a `PopoverBase` panel with `Transition{Exit: &ui.Motion{Scale: .95}, ExitDuration: 100ms}` leaves a copy that is still painted (fading) 50 ms after the panel closes and is gone by 100 ms, and a click 30 ms into the exit reaches the button under the panel. The approach below stands.
- **Popups.** `stylePanel` and the menu panel (`menu.go:404`) add `Transition(t.overlayTransition(c, none, ui.Motion{Scale: .95}, 0, popupMotion))` on the `PopoverBase` panel, with `TransformOrigin` set where `popIn` already sets it. The custom Tooltip tip does the same. The copy is in the overlay layer, so MyGo keeps the layer alive for it. Submenu panels, which are also direct layer children, exit with their parent.
- **Modal.** The backdrop gets `Exit: &ui.Motion{}`, a fade of 200 ms. `DialogBase` nests the panel inside the backdrop, so the copy holds both and a panel-only scale-out cannot be expressed. Modal therefore exits with a fade only, a documented deviation. Rebuilding Modal on `ui.Overlay` the way Slideover does would allow the scale, but nui would then reimplement `DialogBase`'s dismissal and focus handling for 5% of scale over 200 ms.
- **Slideover and Drawer.** Keep their presence animation. At Reduced, the slide offset is 0 and `presence.value` drives the panel opacity as well as the backdrop.
- **Toast.** Use `t.overlayTransition` with `Y: ±8` over 200 ms.
- **Reopen during an exit.** MyGo brings an element built again before its exit ends back from where its copy was. `popIn`'s `started` flag lives in `ui.Local` on the new panel, so it would restart from 0.95 scale and 0 opacity and stack on the returning copy. `popIn` therefore checks `panel.Transitioning()` in the first frame and, if the copy is returning, jumps its value to 1. A test pins exactly one painted panel (spec scenario).
- **Focus and callbacks.** Unchanged: MyGo returns focus when the overlay element goes, in the same frame, and nui's callbacks already run at state change.

*Alternative considered:* a presence pattern for every popup, keeping it built while it fades, as Slideover does. Rejected: it keeps `PopoverBase` open, and with it the outside-press handling and focus semantics, for 100 ms, and `SelectBase`/`PopoverBase` decide on their own when to build.

### D7. Carousel: a posed strip
The panes for `Index-1…Index+1` move into one strip element. A page change sets the strip's target pose to `-Index × width` along the axis, mirrored in right-to-left layouts, through `AnimatePose` over 200 ms. A jump of more than one page first poses the strip one page from its target in the direction of travel, using the two-build "pose there, `c.Invalidate()`, then pose at target" pattern from MyGo's motion guide. Then it animates.

While dragging, the strip is translated by `s.offset` with no pose animation. On release, the offset becomes the pose's starting point, so the content continues from where it was released. At Reduced and Off the strip is placed at its target with no pose. Autoplay keeps its current gating and uses `moves`.

### D8. Shared indeterminate presets
- **Type.** Add an exported `LoadingAnimation` with `LoadingCarousel`, `LoadingCarouselInverse`, `LoadingSwing` and `LoadingElastic`. `TableLoadingAnimation` becomes an alias, and each `TableLoading*` constant equals its `Loading*` counterpart, so existing code and switch statements keep compiling.
- **Drawing.** Move the bar geometry from `table_parts.go` into one function used by Table's loading bar and Progress (`feedback.go`).
- **`ProgressOptions.Animation`.** Validates like `TableOptions.LoadingAnimation`.
- **Reduced.** Both draw a full-length bar whose opacity follows `Motion.Pulse`'s curve. This is Nuxt's `motion-reduce:animate-pulse`.
- **Off.** Today's still bars.

### D9. Accordion and Collapsible height stay instant at Reduced
Nuxt keeps the height reveal under reduced motion. MyGo makes collapsing motion instant under the desktop preference, because it moves siblings, as Apple's guidelines advise. Following Nuxt would need nui's own height interpolation that bypasses MyGo's reduced-motion handling. That conflicts with the platform, so the current behavior stays and the deviation is documented.

### D10. Frames and tests
- **Off.** Every new animation path is skipped entirely: no `AnimatePose`, no `Transition` with a positive `Duration`, no `AnimationFrame`, no `After`. Tests extend `frame_cost_test.go`'s `buildsDuring` and count painted frames with `Tester` paints.
- **Levels.** Each component test runs a table over Full, Reduced through the desktop (`TesterOptions{Preferences: {ReduceMotion: true}}`), Reduced through the theme, and Off.
- **Pixel probes.** Exit copies and intermediate frames use `tt.Image()` probes at fixed `tt.Advance` steps, as the existing Marquee test does.

## Risks / Trade-offs

- **[Risk]** Existing tests and native Gallery steps assume overlays vanish at once, or read pixels right after a close. → Mitigation: run the full suite after D6. Advance the Tester by the exit duration where a test checks pixels, never where it checks focus or accessibility, so the immediate semantics stay pinned. Run `task test:native` if a desktop session is available, and report it if not.
- **[Risk]** Colour transitions on list rows could add frames during fast keyboard navigation. → Mitigation: the spec scenario with 500 items and 30 repeats compares behavior with Off, and a frame-count assertion bounds the builds.
- **[Risk]** `ElementTransition` colour frames rebuild the view. Measured in task 1.1 (`TestColorTransitionCost` in `frame_cost_test.go`): one 150 ms `Colors` hover fade built the view 10 times, once per 60 Hz frame while the colour moved, and not at all once it arrived; an `AnimatePose` of the same length built it 0 times. → Mitigation: the spec still holds, because settled components request nothing. The cost is recorded in `docs/foundations.md`, and apps with expensive views can turn colour fades off with `Motion.Transition = 0` or the app-wide switch.
- **[Risk]** Tabs pill restyling (D5) changes what `Style(Indicator, e)` receives. → Mitigation: a CHANGELOG migration note, and a test showing the theme and instance Indicator styles still win.
- **[Trade-off]** Reduced now spins spinners and pulses Skeleton. Users with vestibular sensitivity may still want those off. → Mitigation: `DisableAnimations` and the per-component `Animate: nui.Set(false)` stay available, and the docs explain the difference between Reduced and Off.
- **[Trade-off]** Modal's exit is a fade, not a scale-out (D6), and NavigationMenu's viewport is not animated. → Mitigation: both are documented in `docs/compatibility.md` as native limits.

## Migration Plan

1. Land phase by phase, following tasks.md. Each phase leaves `task verify` green and the CHANGELOG "Unreleased" section current.
2. The "Migration notes" in the CHANGELOG cover:
   - `Motion.Reduce` versus `Motion.Disabled`/`DisableAnimations`;
   - overlays staying visible up to 200 ms after close;
   - Toast timing of 200 ms;
   - Tabs pill Indicator now styling a separate surface;
   - `TableLoadingAnimation` now aliasing `LoadingAnimation`.
3. Rollback means reverting the change. No data or format migration is involved.
