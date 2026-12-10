# Proposal

## Why

nui's motion is inconsistent. Some components animate like Nuxt UI v4, for example Accordion, Slideover, Toast, Button's colour fade and Progress. Many others change state instantly where Nuxt UI animates:
- Switch, Tabs, chevrons, Sidebar and Carousel jump to their new state.
- Popover, Tooltip, menus, Select popups and Modal open with an entrance but disappear at once on close.
- Only Button fades its hover and focus colours.

At the same time, nui has no explicit way to turn animation off for performance. `Theme.Motion.Reduce` is the only switch. It mixes the accessibility preference with "turn everything off", so it is stricter than both Nuxt UI v4 and MyGo. Under reduced motion they keep fades, colour transitions and spinners and remove only movement.

MyGo v0.9.0, which nui already pins, provides what the missing animations need:
- `ElementTransition` for colours, shadows, `Width` and `Height`, with `Enter` and `Exit`. Exit copies also work for elements built at the top of the overlay layer.
- `Match` for shared elements.
- `AnimatePose`, which moves an element in frames that only paint.
- `c.Instant()`.

## What Changes

- **Global animation switch.** Add an explicit off switch for nui's own animation: `Theme.Motion.Disabled`, set for both themes by `AppConfig.DisableAnimations`.
  - When it is on, no nui component animates, transitions, pulses or spins.
  - No nui component schedules frames for motion.
  - It overrides per-component `Animate` and `Transition` options.
  - It can be flipped while the app runs, and works per subtree through `Themed`.
- **Three motion levels.** Define three levels and route every animated component through one helper, replacing the scattered `t.motion(c)` and `!t.Motion.Reduce && !c.Preferences().ReduceMotion` checks:
  - **Full**: the default.
  - **Reduced**: from `Theme.Motion.Reduce` or the system preference.
  - **Off**: from `Theme.Motion.Disabled`.
- **Reduced motion realigned with Nuxt UI v4 and MyGo.** **BREAKING (behavioral).** Under reduced motion:
  - movement stops, so scale, slide, rotation, sliding indicators, height reveals, width changes and carousel or marquee travel are instant;
  - opacity fades, colour transitions, loading spinners and the Skeleton pulse continue;
  - the indeterminate Progress and the Table loading bar pulse in place instead of standing still.

  Apps that relied on `Reduce` meaning "everything off" move to `Disabled`.
- **Colour transitions on interactive surfaces.** These surfaces fade their background, border and shadow colours over `Theme.Motion.Transition` (150 ms), matching Nuxt UI's `transition-colors`:
  - inputs: Input, Textarea, InputNumber, InputTags, Select, SelectMenu, InputMenu and PinInput;
  - items: menu, listbox and CommandPalette items, NavigationMenu pill links and Tree items;
  - Calendar cells, card-variant Checkbox and Radio items, Banner, FileUpload and Carousel dots;
  - the Sidebar rail and the Switch track.

  Hover changes that affect only text colour stay instant (see design D3).
- **State motion.** These state changes animate, and are instant under reduced motion:
  - the Switch thumb slides;
  - the Tabs indicator slides between triggers, as a shared element;
  - Tree and NavigationMenu chevrons rotate;
  - vertical NavigationMenu children expand and collapse like Collapsible;
  - Sidebar collapse animates its width;
  - Carousel slides between pages and settles after a drag;
  - Drawer animates to a new snap point.
- **Overlay exits.** Modal, Popover, Tooltip, DropdownMenu, ContextMenu and the Select, SelectMenu and InputMenu popups play an exit. Popups scale out and fade over 100 ms, as Nuxt. Modal fades out over 200 ms; it does not scale, see design D6.
  - Under reduced motion the exit is a fade.
  - The leaving copy takes no input or focus, and focus returns at once.
  - **BREAKING (behavioral):** a closed overlay can stay visible for up to 200 ms.
- **Progress animation presets.** Progress gains `Animation` with Nuxt's four indeterminate presets: Carousel, CarouselInverse, Swing and Elastic. Table already draws them.
- **Sidebar `Transition` option**, as Nuxt's Sidebar `transition` prop.
- **Out of scope, recorded as limitations:**
  - NavigationMenu's shared viewport resize and directional content slide (nui opens a popup per item);
  - Toaster stacking, expand-on-hover, pulse and swipe;
  - Accordion and Collapsible height reveal under reduced motion (Nuxt keeps it; MyGo and OS guidance make it instant);
  - text-colour-only transitions;
  - MyGo's own scroll glide and caret blink, which follow the system preference only.

## Capabilities

### New Capabilities

- `motion/animation-control`: the Full, Reduced and Off levels, where they come from, how they take precedence over component options, switching at run time, and frame cost when animation is off or settled.
- `motion/color-transitions`: which interactive surfaces fade their background, border and shadow colours, for how long, and when they do not.
- `motion/state-transitions`: animated state changes for Switch, Tabs, chevrons, vertical NavigationMenu, Sidebar, Carousel and Drawer, and how each behaves when reduced or off.
- `motion/overlay-transitions`: enter and exit animations of dialogs, sheets, popups and toasts, and input, focus and callbacks while an overlay leaves.
- `motion/activity-indicators`: spinners, Skeleton, Progress (with its presets), the Table loading bar, Marquee, Carousel autoplay and the Toast countdown at each motion level.

### Modified Capabilities

None. `openspec/specs/` has no capabilities yet.

## Impact

- **Public API (additive):**
  - `MotionTokens.Disabled`;
  - `AppConfig.DisableAnimations`;
  - `ProgressOptions.Animation` of a new shared `LoadingAnimation` type (`LoadingCarousel`, `LoadingCarouselInverse`, `LoadingSwing`, `LoadingElastic`). `TableLoadingAnimation` and its `TableLoading*` constants become aliases of it, so existing code still compiles;
  - `SidebarOptions.Transition`.

  The precedence notes for `ButtonOptions.Animate`, `SkeletonOptions.Animate`, `ProgressOptions.Animate`, `ChartOptions.Animate` and `ModalOptions.Transition` change in their docs.
- **Code (`ui/`):**
  - `theme.go` (levels and helper);
  - `button.go`, `controls.go`, `input.go`, `advanced_inputs.go`, `number.go`, `select.go`, `listbox.go`, `option_list.go`, `menu.go`, `menu_content.go` and `command_parts.go`;
  - `navigation.go`, `navigation_parts.go`, `shell.go`, `tree_view.go` and `date_time.go`/`calendar_views.go`;
  - `notices.go`, `file_upload.go`, `sidebar.go`, `motion.go` (Carousel, Drawer, Marquee), `popover.go`, `modal.go`, `toast.go`, `feedback.go`, `table_parts.go`, `display.go`, `disclosure.go` and `chart.go`.
- **Tests:**
  - `ui.NewTester` tests at each level, using `TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}`;
  - frame-count tests that extend `frame_cost_test.go`;
  - pixel checks for exit copies.
- **Docs and website:**
  - `docs/foundations.md` (Motion), `docs/compatibility.md` ("Accessibility and motion", "Overlays");
  - `docs/inputs.md`, `docs/overlays-navigation.md`, `docs/advanced.md` and `docs/forms-data.md`;
  - `CHANGELOG.md`, with migration notes;
  - the bilingual `internal/showcase/catalog.json` and `api-notes.json`, with an App/Theme demo control for the switch and the new Progress and Sidebar options;
  - regenerated `.agents/skills/nuxt-ui-go/references/components/*.md`.
- **Examples:** an "Animations" switch in `examples/settings`.
- **Dependencies:** none. MyGo stays at v0.9.0.
