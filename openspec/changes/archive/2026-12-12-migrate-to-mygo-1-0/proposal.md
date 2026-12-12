# Proposal

## Why

MyGo’s retained UI replaces per-frame construction with mounted elements and signal bindings. The December 11 release improves scrolling, layout and window cleanup. It also changes how keyboard focus and shortcuts behave after a click or during text entry.

## What Changes

- Upgrade the official MyGo module and CLI together as described in [D16](design.md#d16-upgrade-the-official-runtime-and-tool). Keep the Go minimum, module path and migrated public API.
- Show keyboard focus after pointer interaction and on keyboard dismissal. Give editors priority over typing shortcuts while preserving IME handling and command combinations.
- Verify native Table alignment and right-click focus, scoped corner radii and window motion preferences. Optional editing, tab management and scroll following remain native opt-ins.

- **BREAKING. Retained components.** Keep all 75 catalog entries. Components drop the Context parameter and keys used for per-frame construction. Preserve the completed Theme/Tokens, signal and set bindings, value-or-function options, and per-part `Slots` architecture. Content builders run once per mount. User edits notify once, except the documented native text undo/redo OnChange limitation; application assignments stay silent.
- **Appearance and core interaction.** Keep Nuxt UI-like palettes, typography, spacing, radii, sizes, variants, light/dark themes and recognizable states. Keep ordinary keyboard interaction, disabled/read-only behavior, controlled values, focus restoration, basic accessibility, IME handling, i18n and safe asynchronous cleanup. Old-engine pixel equality is not an acceptance condition.
- **Native undo and redo (approved 2026-12-10).** Input and Textarea restore text and history without `OnChange`. Keep this exception documented and tested. Never synthesize callbacks from signal changes.
- **Native Table.** Keep selection, typed row identity, cursor reconciliation, sorting, column capabilities already supported by the native table, virtualization, row height and incremental loading. A popup anchored to the table root can make selection look inactive; document and test that limitation without losing keys, the active row, readable text or focus restoration. Do not replace the table with a custom list/header engine to reproduce unsupported behavior.
- **BREAKING. Tree scope.** Keep hierarchy, expansion, single or unlinked multiple selection, row customization and native keyboard navigation. Remove propagation/bubbling selection and library-owned lazy-load tickets/scheduling. Applications provide child data and own asynchronous loading.
- **BREAKING. Drawer and Carousel scope.** Keep Drawer open/close and basic presentation; remove snap points and drag-to-resize/dismiss. Keep Carousel buttons, keys, dots, page binding and optional autoplay; remove dragging and drag-release continuation. Keep basic native transitions and motion preferences without recreating old trajectories or exact timings.
- **Native activity disabling (approved 2026-12-11).** Carousel autoplay and Marquee travel use explicit Disabled or Active inputs. Native ancestor disabling still blocks interaction but does not stop independent timers or animation values. Applications share the disabling signal with the activity input when both should stop; no upstream change or inherited-state compatibility layer is required.
- **File inspection cancellation (approved 2026-12-11).** FileUpload.Disabled or its FormField's Disabled cancels pending file inspection/selection and rejects late results. Ordinary ancestor Disabled blocks interaction without canceling independent work. Share the same application signal when both should stop; unmount still cancels inspection and upload contexts. Do not patch upstream or inspect private disabled state.
- **BREAKING. CommandPalette scope.** Keep local search, grouping, shortcuts and action selection, reusing the migrated search infrastructure. Remove the separate public command-index and query-ticket scheduling APIs. Applications own remote requests and publish results, loading and errors through reactive values.
- **Overlay lifecycle.** Use native mounting, dismissal and transition behavior. Retain safe focus and input handling, a single active instance, and Reduced/Off behavior. Closing is a lifetime boundary: reopening during an exit need not preserve the previous content's local draft, scroll offset or animation position. Ordinary option/theme changes while open still preserve mounted state.
- **Popover native boundaries (approved 2026-12-10).** Bind `PopoverOptions.Disabled` explicitly to the anchor's application-owned disabled/loading flag; disabling the anchor alone does not implicitly close the native popup. Disabled closes and blocks opening even when dismissal is prevented. Keep the same mounted anchor and native placement configuration for an opening: anchor geometry, panel width/max-height, theme and ordinary styles update in place, while another anchor or native placement configuration uses close/reopen or a narrowly keyed remount. Preserve app-owned signals across that boundary; do not promise preserved local focus, selection or scroll after remounting. Keep upstream unchanged.
- **BREAKING. Native Tooltip scope (approved 2026-12-10).** Keep Tooltip appearance, Disabled, MaxWidth and shortcut text on TooltipBase. Remove Open, Placement, Offset and DelayDuration; timing, placement, suppression and disabled-anchor behavior follow MyGo. Do not rebuild a tooltip controller or patch upstream to retain those controls.
- **BREAKING. Native Toast scope (approved 2026-12-11).** Keep ID, title/description, semantic color, timeout, one native Action/OnAction and OnClose, with CloseToast and ToastViewportBase. Remove countdown Progress/ProgressOptions, custom Limit, multiple Actions/ToastActionOptions, Avatar/custom Icon, Orientation, per-toast Close/CloseOptions/CloseIcon and per-toast decoration. Configure common appearance and placement at ToastViewport; use the native newest-three policy and native timers/pause behavior. Do not add a metadata registry, replacement queue or mirrored countdown timer.
- **BREAKING. Native date/time scope (approved 2026-12-11).** Calendar uses native single-date/range selection; InputDate and InputDateRange use popup calendar selection instead of date segments; InputTime edits native hours/minutes and the regional AM/PM period. Bind time.Time and ui.DateRange signals directly. Remove optional single-date/time values, ReadOnly, date-segment typing/paste, custom steps/snapping, seconds editing, per-day/time predicates and range limits, month/year picker views and custom cell/segment builders/styles. Keep native theme, disabled state, focus/keyboard operation, effective callbacks and Root styling; regional formats own week starts and hour cycle. Application/Form validation owns business limits; keep upstream unchanged.
- **BREAKING. Native PinInput scope (approved 2026-12-11).** Use native OneTimeCodeInput for editing, composition, cell selection and caret feedback. Retain length, numeric/text acceptance, mask, disabled state, semantic color, size, highlight, grouping and callbacks. Remove Variant, Placeholder, ReadOnly and independent Item/Label/SeparatorSlot styling; Root is the supported style part. Do not maintain a second cell renderer.
- **Website and migration content.** Keep all component pages, common parameter and slot editors, bilingual references and accurate copyable Go programs. Complex callbacks, signals and native state objects need references and examples, not universal interactive editors. Remove unsupported fields instead of accepting them as no-ops.
- **Verification.** Test the revised supported contract. Classify every old scenario/test as retained, replaced, removed with its feature, or a documented native limitation. Keep Go, website, generated-source and available interaction checks; scope reduction alone never marks a task complete.

## Capabilities

### New Capabilities

- `theming/app-theme` covers reactive window and subtree themes, including native corner radii.
- `components/reactive-options`: retained options, labels and content lifetime.
- `components/state-binding` covers signals, sets, user notifications, instance state and focus return after dismissal.
- `components/part-styling`: named part overrides and native state-style precedence.
- `components/native-scope` covers native interaction, typed characters in search fields, visual acceptance and explicit feature boundaries.

### Modified Capabilities

- `native-text-editing`: explicit undo/redo OnChange limitation, with correct bound values/history and unchanged other edit notifications.

- `component-reference-contracts` distinguishes native features, wrapper defaults and verified platform support.
- `motion/animation-control` resolves reactive motion levels from the theme and effective window preference and defines transition settlement.
- `motion/color-transitions`: retained property updates and immediate text-only changes.
- `motion/activity-indicators`: idle behavior in the retained engine.
- `motion/state-transitions`: native/basic transitions, Carousel navigation without drag, and removal of Drawer snaps.
- `motion/overlay-transitions`: native transition timing and fresh content lifetimes after close.
- `native-visual-feedback` distinguishes keyboard indicators from pointer focus and defines overlay lifetime boundaries.
- `focus-scrolling`: preserve focus and scrolling across reactive updates.
- `native-table-integration` covers signal-based rows, scrollbar clearance, secondary-click focus and the popup selection limitation.
- `table-incremental-loading`: component-level loading options and element-based scrolling.
- `table-row-height`: reactive component-level row height.
- `table-change-reporting`: silent application assignments and layout-signal reporting.
- `tree-selection-summaries`: independent selection and application-owned child loading; remove linked-selection summaries.
- `submitted-choice-models`: reactive collection publication in place of legacy submission containers; retain identity and safe search.
- `accessibility/live-status-announcements`: stable announcements across reactive updates.
- `accessibility/read-only-reporting`: native calendar/time semantics and removal of legacy date/time read-only and segment requirements.
- `accessibility/structural-roles`: retained element roles.
- `website/component-playground`: supported editors and correct references for fields edited only in Go.
- `showcase-configuration-contracts`: declared editor coverage, supported examples and accurate capability limits.
- `performance-verification`: evidence for supported retained behavior, representative workloads and explicit legacy-test dispositions.

## Impact

- The library, Gallery, examples and website use the same public API. See the [migration guide](../../../../docs/migration.md) for removed features and their replacements.
- [Tasks](tasks.md) cover regression tests, bilingual examples, generated references and platform checks.

- See [compatibility](../../../../docs/compatibility.md) for desktop requirements, `mygo_nowebview` and the platforms verified with the selected dependency.
