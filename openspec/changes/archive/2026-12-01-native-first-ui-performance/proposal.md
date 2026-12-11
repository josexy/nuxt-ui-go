# Proposal

## Why

NuxtUI Go already virtualizes its principal data views, but repeated snapshot comparisons, the SelectMultiple conversion layer, synchronous filtering, and build-driven visual effects can still make large native windows expensive to update. The current MyGo APIs also make some compatibility code unnecessary: the wrapper's post-edit MaxLength enforcement moves the caret incorrectly, while native editing preserves it.

## What Changes

- Establish reproducible, separate measurements for settled builds, interaction latency, animation, data submission, filtering, and allocation. Correct the frozen Tester clock that makes one benchmark operation run twenty unsettled builds; do not convert these measurements into GPU FPS or promise unmeasured speedup factors.
- Use native MaxLength and preserve text, caret, selection, undo, IME, and callback semantics. Fix Tree's unnecessary selection-summary traversal without retaining stale mixed state after a mode change.
- **BREAKING:** move Select, SelectMultiple, Listbox, SelectMenu, InputMenu, and rich menus to explicit, persistent data submission. Add revisioned multi-selection state so eliminating option scans does not leave an undocumented O(selected-count) scan. Replace the affected old signatures instead of maintaining two implementations.
- Keep native virtual List-based rendering and typed identities. Remove SelectMultiple's per-build conversion to string-keyed Listbox data. Retain only the selection adapters needed for disabled items, cancellation, grouping, and established keyboard behavior.
- **BEHAVIOR CHANGE:** multi-select InputMenu uses a bounded, scrollable selected-tag viewport instead of constructing an unbounded wrapping chip collection. The user selected this layout during implementation on 2026-11-27 so the large-selection acceptance gate includes selected-tag rendering. Keep the draft editor visible and preserve keyboard access, removal focus, selected identities, and complete labels.
- Precompute search representations per submitted data revision; keep result indices rather than full item copies. Run large local searches through cancellable work, reject stale results, and keep source publication and callbacks on the UI thread.
- Preserve the original surface color transitions while retaining safe build-time hover until the native toolkit supports lifetime-safe paint-state access, and use AnimatePose for supported transform-only effects. Preserve explicit styles, visible focus, disabled/read-only states, and Full/Reduced/Off motion semantics. After the exiting-overlay material reproduced an expired-Element failure, the user deferred zero-build hover and subsequently requested restoring all removed color transitions on 2026-11-27. This supersedes the intermediate immediate-color choice; running fades may rebuild the view, while all other performance improvements remain. No zero-build hover claim is part of this change.
- **BREAKING:** retire Table's dedicated OnSelectionChange callback in favor of its existing native combined OnChange. Callers read selection only when needed. A cursor move is a native table change, not proof that the chosen-key set changed. Retain exact OnSortChange and OnActivate behavior, borrowed rows, typed keys, and useful ListState extensions.
- Add the missing native Table RowHeader mapping; optimize plain value cells only when decoration precedence remains equivalent. Keep RowHeight and other already available settings in ListState rather than introducing competing configuration sources. Treat horizontal column virtualization as an upstream limitation, not a wrapper optimization claim.
- Prefer MyGo Menu/ContextMenu directly for ordinary command menus. Keep rich/searchable menus as a separate, virtualized native List-based path with committed data. Make file previews bounded using native List/GridView and make batch file additions linear.
- Remove demonstrated quadratic bookkeeping in InputTags, Accordion, Tabs, and CheckboxGroup; avoid unnecessary Form snapshots. Keep small, purpose-specific components small instead of promising unlimited virtualization for every control.
- Synchronize affected examples, Gallery, bilingual showcase, documentation, copyable programs, and generated references within each implementation phase. Complete full integration verification at the end.

The implementation is divided into independently reviewable phases in design.md and tasks.md:

| Phase | Priority | Outcome |
| --- | --- | --- |
| 0 | P0 prerequisite | Correct benchmark protocol and executable correctness probes |
| 1 | P1 | Native editing and safe Tree summary-mode transitions |
| 2 | P1 | Explicit option/item and multi-selection models; typed SelectMultiple |
| 3 | P1 | Indexed, cancellable search with bounded UI work |
| 4 | P1 | Preserved color transitions and native pose-based visual effects |
| 5 | P2 | Native Table contracts, virtual rich menus, bounded file previews |
| 6 | P2 | Remaining collection bookkeeping and final integration evidence |

## Capabilities

### New Capabilities

- `submitted-choice-models`: owned, versioned option/item and selection data; virtualized rendering and cancellable search across choice controls.
- `native-text-editing`: native length limits and editing/notification invariants across input-shell users.
- `native-visual-feedback`: build-time color transitions, safe retained-overlay visuals, pose animation, style precedence, and honest scheduling guarantees.
- `native-table-integration`: native combined table notifications, typed row bindings, row-header support, and explicit large-table limits.
- `tree-selection-summaries`: demand-driven mixed-state summaries with correct mode transitions and preserved tree interaction/lazy-load behavior.
- `bounded-collection-views`: native versus rich menu routing, virtual file/menu viewports, and linear collection bookkeeping.
- `performance-verification`: repeatable performance evidence, scaling gates, and separate headless/native/browser validation claims.

### Modified Capabilities

- `showcase-configuration-contracts`: make explicit data setup and selection updates reproducible in previews and copied programs; scope historical browser exemptions to their original audit and require current per-change verification.

Existing `choice-control-semantics` remains applicable: no checkbox/radio value, icon, disabled, or callback behavior is removed merely because Nuxt lacks an equivalent. Existing `component-reference-contracts` continues to require accurate native differences and evidence attribution; its dated audit exception does not exempt this change from browser verification.

## Impact

- **Authorization:** on 2026-11-27 the user selected necessary API changes for performance/native adaptation, with examples and documentation migrated together. This narrowly supersedes the configured default of public API compatibility; it does not authorize implementation in this planning turn, publishing, or unrelated API deletion.
- Primary source areas: `ui/input.go`, `text_limit.go`, `listbox*.go`, `select*.go`, `option_list.go`, `tree*.go`, `data.go`, `table_parts.go`, `menu*.go`, `file_upload.go`, `theme.go`, `popover.go`, and the controls using shared visual helpers. Phase 6 covers identified bookkeeping in `advanced_inputs.go`, `disclosure.go`, `navigation.go`, `controls.go`, and `form.go`.
- Consumers: `examples/`, `internal/gallery/`, `internal/settings/`, `internal/databrowser/`, `internal/showcase/`, `docs/`, `website/`, and generated skill references. Old data signatures and Table.OnSelectionChange require a migration guide; no slow legacy adapter is retained for the replaced choice APIs.
- Evidence already available: `.work/performance-review/` contains the two reviews' local benchmarks and focused probes, including the rejected-insert caret mismatch, cursor-only Table change, stale Tree mode simulation, and transition-versus-pose build counts. These are investigation evidence, not completed implementation acceptance.
- Dependencies: use the MyGo source pinned by go.mod. No dependency upgrade, local replace directive, or access to unexported selection stamps is required by this plan.
- **Non-goals:** wholesale Tree-to-Outline migration, OutlineTable, emulated horizontal column virtualization, immediate replacement of every slider/date/splitter control, global Orientation renaming, unrelated legacy-field removal, or fixed-padding replacements for responsive layouts. Do not remove TableColumn.Cell or the header divider merely to claim a performance win. Slideover/Drawer interruption semantics remain unchanged; popup pose conversion is limited by explicit regression gates.
- Planning artifacts only are created now. All implementation tasks remain unchecked; each phase carries its own synchronization and acceptance gate.
