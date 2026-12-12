# Design

## Context

See [proposal.md](proposal.md) for motivation and the approved compatibility policy. This design combines both reviews, accepts only verified source claims, and corrects the misleading benchmark interpretation and unsafe notification/mode-change proposals.

The target is the current repository, not the visualization workspace. The MyGo dependency and toolchain are resolved from [go.mod](../../../go.mod). Implementation must rediscover the module directory with `go mod download -json github.com/egoist/mygo` and use its `Dir`; no personal module-cache path belongs in committed source. No dependency upgrade is part of this change.

### Evidence and source anchors

The reviewed source paths below are relative to either this repository or that resolved MyGo module directory. They are the basis for the choices, not claims that the entire platform has been interactively validated.

| Observation | Source / investigation evidence | Consequence |
| --- | --- | --- |
| Input limits are applied after native editing and can move the caret incorrectly | `ui/input.go`, `ui/text_limit.go`; `.work/performance-review/text.log` | Use native `Element.MaxLength`; test caret and history, not just final string length |
| SelectMultiple rebuilds options and several maps while closed | `ui/select_multiple.go`; `probes.log`: 100k closed, about 36.6 ms and 56.6 MB/op | Highest-priority data-path replacement |
| Query normalization and result copying run over all candidates | `ui/listbox_data.go`; `probes.log`: 100k query change, about 20.9 ms and 32.8 MB/op | Index submitted text and move large searches off the UI path |
| Current popup benchmark is still entering | `ui/data_performance_test.go`; MyGo `ui/headless.go`; `additional.log` | One frozen-clock Frame ran 20 builds; 24/47 ms local raw results and the other report's 44/84 ms cannot represent settled single frames |
| Motion-disabled 100k Select/InputMenu builds are much smaller | `probes.log`: about 1.21/2.36 ms, one build/op | Re-establish baselines; do not promise 170-300x improvements or infer FPS |
| Native Changed also covers cursor movement | MyGo `ui/list.go` lead/changed paths; `proposal.log`: Ctrl+Down, combined change=1, selected-key change=0 | Do not infer selection changes from unchanged columns/sort |
| Narrowing the Tree summary condition alone retains stale state | `ui/tree.go`, `ui/tree_view.go`; `proposal-tree.log` | Clear/invalidate mixed-state caches when leaving linked mode |
| Colors transitions and ordinary entry transitions rebuild | MyGo `ui/input.go`, `ui/transition.go`; `TestColorTransitionCost`, `proposal.log` | Paint-time hover and AnimatePose are distinct from ElementTransition |
| Native pose ticks do not rebuild the view | MyGo `ui/pose.go`; `proposal.log`: entry Transition=10 later builds, AnimatePose=0 | Use poses for supported transform-only effects |
| Tables already virtualize rows, not columns | `ui/data.go`; MyGo `ui/table.go`; `probes.log`: 200 columns built 2,200 cells | Keep native table; expose the limitation and pursue upstream column work separately |
| Native list, outline, grid, and menu capabilities already exist | MyGo `ui/list_builder.go`, `ui/outline.go`, `ui/gridview.go`, `ui/menu.go` | Prefer the existing capability where its interaction contract fits |

All timings above are investigation results from Windows amd64 on the review machine, using CGO_ENABLED=0. They are not acceptance results for future code, portable latency guarantees, or GPU measurements. Logs are ignored local evidence; phase 0 makes the relevant fixtures reproducible in the repository.

### Existing specification constraints

- `choice-control-semantics` remains intact; checkbox/radio native extensions and one-change-per-action behavior are not sacrificed for visual similarity or optimization.
- `component-reference-contracts` already allows declared native differences. A deliberate performance-motivated change is documented as such, not silently described as Nuxt parity.
- The user explicitly authorized necessary API breaks on 2026-11-27. This overrides only the conflicting default compatibility sentence in OpenSpec context.
- The historical browser exemption in the showcase spec is scoped to its old audit through this change's delta. Current component changes require browser and native evidence under AGENTS.md.

## Goals / Non-Goals

**Goals:**

- Make unchanged choice rendering depend on visible work V, not candidate count N or selected count S.
- Give data, selection, search results, and build-time UI values distinct ownership and invalidation rules.
- Keep native identity, focus, scrolling, text editing, menu behavior, and disabled/accessibility semantics wherever the pinned APIs support them.
- Make every phase compile, synchronize its consumers, and have an independent acceptance gate.

**Non-Goals:**

- There is no universal O(1) promise: copying a submitted dataset, changing S selections, matching N candidates, sorting N rows, and returning S selected values remain data-dependent operations.
- No private-field reflection, unsafe access to a selection stamp, custom imitation of MyGo's sealed Selector interface, or production polling loop is introduced.
- Not every static collection becomes a virtual list. Tags, tabs, accordions, navigation, progress segments, and footer groups retain their layout contracts unless explicitly included below.
- No unrelated Orientation rename, legacy-field purge, breakpoint removal, theme-pointer pooling, or chart-scene buffer pooling is bundled into the critical path.

## Decisions

### 1. Phase order, dependencies, and gates

P0 means an evidence prerequisite; P1 addresses confirmed correctness/interaction hotspots; P2 improves secondary scaling and native integration. These priorities do not imply that missing P2 work can be called complete when applying the entire change.

| Phase | Dependencies | Source scope | Deliverable and acceptance gate |
| --- | --- | --- | --- |
| **0 — Measurement and regression contract (P0)** | None | `ui/data_performance_test.go`, `frame_cost_test.go`, relevant table/input/tree tests; direct Go benchmark command | Separate settled build, motion, submission, search, selection, and scrolling fixtures. Confirm one settled build/op in fixed fixtures; preserve known defect probes as pre-fix evidence without committing a failing default test suite. Record environment, build count, bytes/op, allocs/op, row/cell builds, and query latency. |
| **1 — Native editing and summary correctness (P1)** | 0 | `ui/input.go`, `text_limit.go`, `tree.go`, `tree_view.go`, input/menu/tag consumers | Native MaxLength passes rejected-middle-insert, replacement, UTF-16, paste, undo/redo, composition, read-only/disabled, callback, and remount tests. No-link custom Tree rows perform no descendant summary traversal. Mode switching clears mixed state before Build callbacks. |
| **2 — Explicit data and selection (P1)** | 0; retain phase 1 fixes | `listbox*.go`, `select*.go`, `option_list.go`, `menu*.go`, public state types; CommandPalette adapter | Replace affected signatures and consumers atomically. Setters own/validate data outside builds; selection has a revision. No O(N) or O(S) unchanged-data comparison. SelectMultiple has no string-ID conversion layer. Fixed-viewport 100/10k/100k rows remain bounded. Submission and bulk-selection costs are measured separately. |
| **3 — Search execution (P1)** | 2 | choice search caches, query state, menu filters, lifecycle hooks, preview disposal | Reuse normalized text by data/config revision. Query changes return indices. Auto uses a worker above 2,048 candidates, including first normalization. Rapid queries, same-ID edits, external filtering, stale results, close/unmount/window shutdown, and remount tests pass; one active worker and one latest pending request per instance. |
| **4 — Pure visual feedback (P1)** | 0; integrate after 2-3 for useful end-to-end comparison | `theme.go`, shared visual helpers, buttons/fields/select triggers/tree/calendar/rails/banner/upload visuals, avatar/rating poses | Surface colors retain the original Full/Reduced transitions and immediate Off behavior; running fades may rebuild the view. Zero-build hover is explicitly deferred by the user; semantic hover and Style callbacks remain correct. Borders, grouped radii, text scaling, RTL, focus, custom backgrounds, and Full/Reduced/Off pass visual/native tests. Avatar/rating ticks use AnimatePose. |
| **5 — Native data views (P2)** | 2-4 | `data.go`, `table_parts.go`, `table_borrowed.go` only if required, `menu*.go`, `file_upload.go`; native-menu examples | Retire Table.OnSelectionChange and its selection snapshots; preserve native combined notifications, exact sort/activation, and ListState extensions. Add RowHeader. Rich menus virtualize open levels. File admission is linear and previews are bounded List/GridView viewports. Wide-table cost remains honestly reported. |
| **6 — Remaining bookkeeping and integration (P2)** | 1-5 | `advanced_inputs.go`, `disclosure.go`, `navigation.go`, `controls.go`, `form.go`, `command_parts.go`; affected docs/showcase/generators | Remove nested membership scans and unnecessary form value snapshots; CommandPalette row submission occurs only when results change. Complete all phase consumer migrations, native/browser checks, generated consistency, and final benchmark report. No unchecked required task is hidden as future cleanup. |

Documentation, generated outputs, and relevant verification happen inside each phase; phase 6 reconciles them, rather than leaving the repository uncompilable until the end.

### 2. Explicit submission replaces implicit change detection

The public target shape is as follows; these are planned signatures, not code added by this proposal:

```go
Select[T comparable](c *ui.Context, t Theme, value *T, s *SelectState[T], o SelectOptions) ui.Element
SelectMultiple[T comparable](c *ui.Context, t Theme, selected *SelectionState[T], s *SelectState[T], o SelectOptions) ui.Element
Listbox(c *ui.Context, t Theme, selected *SelectionState[string], s *ListboxState, o ListboxOptions) ui.Element
SelectMenu(c *ui.Context, t Theme, selected *SelectionState[string], s *SelectMenuState, o SelectMenuOptions) ui.Element
InputMenu(c *ui.Context, t Theme, s *SearchState, o InputMenuOptions) ui.Element
DropdownMenu(c *ui.Context, t Theme, anchor ui.Element, s *MenuState, o MenuOptions) ui.Element
ContextMenu(c *ui.Context, t Theme, anchor ui.Element, s *MenuState, o MenuOptions) ui.Element
```

- `SelectState[T].SetOptions`, `SearchState.SetOptions`, `ListboxState.SetItems`, `SelectMenuState.SetItems`, and `MenuState.SetItems` become explicit data-change boundaries. State remains per window and component instance; never copy it after mounting.
- Setters copy records and mutable descriptor containers, including nested menu arrays and per-item configuration/style maps. Immutable SVG/image assets and callbacks are referenced, not cloned as UI resources. A callback's ordinary app-owned captured values remain app data; changing the descriptor's callback itself requires resubmission.
- Validate unique/reflexive keys, required nonempty IDs, kinds, and existing nesting limits before committing. A rejected update cannot destroy the previous valid snapshot. Clearing data releases oversized caches and cancels jobs for the old revision.
- Store ID lookup, logical rows, group positions, preboxed keys where useful, and presentation metadata once. Theme-dependent styling is still resolved during each build; do not cache Elements or styled Parts.
- `SelectState[T]` includes persistent opening/focus state. Existing optional controlled Open pointers retain their documented precedence over the state-owned default. InputMenu keeps Query and scalar Selected, and replaces freely mutable SelectedValues with a `SelectionState[string]` member.
- A SelectMenu shares its immutable committed dataset and revision with its embedded list. It does not call a cloning setter inside every view build. CommandPalette submits rows only when its result-row cache changes.
- Rich menus have the same submission rule so closed and open menu preparation can use revisions. Native command menus remain a separate, simpler integration described in decision 7.

**Alternative rejected:** keeping old render-time slices and using pointer/length equality. Callers can edit in place, so it either misses changes or retains O(N) comparison. The approved API break avoids maintaining a permanently slower parallel API.

### 3. Selection is versioned separately from options

Introduce app-owned `SelectionState[K comparable]` with `Set`, `Add`, `Remove`, `Clear`, `Has`, `Len`, `Revision`, and `Values` operations. `Values` returns an owned ordered snapshot; `Set` deduplicates in first-occurrence order and does not advance the revision for an unchanged ordered set. Invalid non-reflexive keys are rejected before commit. Internally, native `ui.Selection[K]` can supply set operations, with a separate ordered representation where the public choice contract needs order.

The mutable native storage is not exposed through a pointer that bypasses revision tracking. The existing thin choice interaction adapter performs updates through these methods, including cancellation and disabled/group rules. Do not bind native writable selection behind the adapter unless every native mutation is reliably observed; the pinned sealed Selector interface is not an extension point for a new wrapper implementation.

Listbox/SelectMenu OnChange and InputMenu OnValuesChange become parameterless change notifications. Select.OnChange is already parameterless. OnSelect and OnHighlight remain distinct activation/highlight events. External selection methods never call these UI callbacks. Requesting a snapshot inside an application callback is explicit O(S) work; no callback payload forces it on every user action.

Cache selected labels by both data and selection revisions. Constructing or changing a large selected-label string can still take O(S) work; that belongs in the selection/data-change measurements, not in repeated closed-trigger builds. Missing async options retain last-known labels under the existing contract. Filtered/offscreen IDs are not discarded automatically.

**Approved selected-tag layout refinement (2026-11-27):** InputMenu's previous wrapping chip collection creates one widget per selected value, even outside the window. The user chose a bounded, scrollable selected-tag viewport rather than exempting this control from the S=0/1/N gate. Use persistent native List state and measured rows keyed by selected business identity; construct only visible tags plus native overscan. Cap the default selected-tag region at 96 text-scaled DIP, shrink it to its content for small selections, and keep the draft editor outside its scrolling content. Selected-label data and ordered IDs remain revisioned; no `Values()` snapshot or selected-ID traversal occurs during unchanged builds. Preserve complete label access, query focus, clear/backspace semantics, read-only/disabled state, and logical keyboard access to offscreen removal actions with scroll-before-focus. Removing a focused tag reconciles to a surviving tag or the editor. This deliberately replaces unlimited wrapping; document the layout and keyboard migration in both languages and show it in preview/copyable programs. Include multi-select InputMenu's S=0/1/N viewport in the group 3 acceptance fixtures.

**Alternative rejected:** only adding SetItems while leaving a mutable selected slice. It removes O(N) source scans but leaves the same O(S) detection problem and contradicts the all-selected closed-popup target.

### 4. Search uses immutable indices and explicit execution policy

- Add `SearchExecution` with `SearchAuto` as zero/default, `SearchImmediate`, and `SearchBackground` to the relevant local-filter options. Auto uses background execution when the submitted candidate count exceeds 2,048. This is a deterministic proposed policy, not a threshold inferred from the old benchmark. Empty-query passthrough and explicit ExternalFilter/IgnoreFilter need no local search job.
- Preserve each control's current matching contract. Listbox/SelectMenu retain case/accent folding and exact/prefix/substring grouping. InputMenu and rich-menu matching must not silently adopt a different ranking or accent rule merely because an index is shared.
- Build normalized text once per data/search-field revision. An ASCII fast path must be semantically identical to folding for ASCII; non-ASCII uses the existing normalization. For background mode, first-time normalization also happens in the worker. Only immutable searchable scalar data is read there, not UI builders, predicates with UI ownership, or selection callbacks.
- Return logical source indices and structural-row metadata. Reuse private scratch buffers but never mutate a result slice or normalized index after publication while a view still references it. Keep current results and worker scratch ownership distinct.
- Use one cancellable worker per mounted instance and a latest-request slot. Rapid typing replaces pending work instead of creating an unbounded goroutine queue. Each request carries data revision, query/configuration generation, and mount epoch. Check cancellation during normalization and scanning.
- Follow the existing CommandPalette result-mailbox pattern: capture window services, send immutable results, request a UI update, and publish only on the UI thread after validating the ticket. Do not retain Context or Element in jobs. A stable host's OnUnmount cancels only its own mount epoch; owner disposal/window closure also cancels. Explicit Close remains available to owning examples and previews.
- Pending results cannot be activated. Show the existing loading/status mechanism while preserving the editable query. Closing clears pending activation and focus requests; remounting starts a current query without accepting old messages. No polling animation is introduced.
- Cache rich-menu filters with the same data/config revision, not query alone. A create action remains separate from business result indices. `listboxContentHeight` is capped at the available popup height, returning once enough rows fill it; it is a SelectMenu sizing cost, not a standalone Listbox cost.

**Alternative rejected:** applying CommandPalette's fixed result limit to every list. Choice controls still need their complete documented result set and bulk-selection behavior. Search CPU remains O(N), but it is cancellable and off the UI path for large datasets.

### 5. Prefer native text input and safe Tree derived state

Set `Element.MaxLength` on the real native editor and remove the post-edit limitTextEdit rewrite from inputShell. The native editor owns insertion capacity, caret, selected-range replacement, history, and composition. Keep application OnChange/OnSubmit/OnClear behavior and the known unrelated selected-composition cancellation limitation. Before deleting an unused file, check all references and back it up outside the repository.

For Tree, keep the current virtual List architecture. A mode with no propagation/bubbling returns Indeterminate=false without descending into nodes. On leaving linked mode, discard derived partial/selected summary caches or invalidate them explicitly; on re-entry, recompute using current data and selection. Do not merely skip the old function and leave its map intact. Keep cancellation, lazy-ticket, disabled-subtree, selected-ID, and expansion behavior unchanged.

Native Outline's Generation and Prefix are a promising later architecture, but adopting its default keyboard/selection/accessibility semantics is a separate migration. Current open-ID and linked-selection reconciliation costs remain documented; the one-open-parent benchmark is not used to promise constant cost for thousands of open branches.

### 6. Color transitions and paint-only poses have distinct contracts

Restore the removed background, border, shadow, row and Sidebar rail color transitions under Full and Reduced motion. Off or nonpositive Motion.Transition remains immediate. Preserve build-time hover state reads and avoid reading Hovered when a recipe does not use hover. Preserve theme/component/instance/item overrides, explicit transparent backgrounds, and final borders/radii through the existing build-time styling path. Text colors, semantic highlight, date-range previews, tooltips and ancestor hover dependencies remain build-time behavior.

**Approved lifetime refinement (2026-11-27):** a native exit transition copies materials from the previous build. A material capturing an Element therefore escapes its build and panics when an exiting Sidebar/overlay paints. The user initially chose immediate build-time hover, then explicitly requested restoring the removed color transitions on 2026-11-27. Preserve the original animation appearance and accept its current build cost; zero-build hover remains deferred until MyGo provides safe paint-state access. Do not hide this with Valid checks, recovery, cached Context, private fields, or a dependency upgrade. No zero-build hover implementation or acceptance claim is required by this amended change.

Focus remains explicit and visible. Restore the transparent unfocused-ring scaffold where the original color transition needs a stable shadow list; focused rings, errors, high-contrast colors, fractional-DIP borders, and FieldGroup corners still pass visual checks.

Convert User avatar and InputRating scale feedback to AnimatePose. Keep MotionTokens.Transition with its current default for those scale effects; nonpositive values are immediate. Preserve Switch's existing click-driven track transition and switch duration, with no invisible unfocused shadow. A click-driven transition is not rebranded as paint-only. Keep spinner, skeleton, toast countdown, and marquee paint scheduling that is already efficient.

Initial scope includes Button, relevant Input/Select/SelectMenu trigger recipes, Tree pure row hover, eligible Calendar/PinInput cells, ChoiceCard, Sidebar/Splitter rails, clickable Banner, and FileUpload surface feedback. Restore option/list/menu/navigation row fading without suppressing real active-item changes. Splitter's previously immediate rail is unchanged; no new effect is introduced.

`popIn`, Slideover, and Drawer are not automatically rewritten in this phase. Source and probes show that ordinary ElementTransition can still rebuild; using it is not a shortcut to paint-only entry. A future popup-pose change needs explicit presence/focus/exit-reversal tests. Preserving live sheet state while closing remains mandatory.

### 7. Keep the native table, make notifications and extensions explicit

Retire OnSelectionChange rather than renaming a combined change into a false selection-only event. Remove its per-build selected-key comparison/snapshot and its automatic sorted payload. Preserve OnChange, OnSortChange, and OnActivate. Callers requiring a selected-key list can use `slices.Sorted(state.Selection.All())` at the action that needs it; callers requiring a strict selection-only subscription must manage that explicit cost or await a supported upstream revision/event API. Do not use private selection stamps.

Add `TableColumn.RowHeader` and pass it to the native column. Row headers cannot become ordinary sortable columns. Preserve all documented ListState settings already passed through, including RowHeight, CellSelect/Cells, HeaderMenu/CellMenu, HeaderCell, EndReached/NearEnd, FollowEnd, and native drag settings where applicable. Retain documented unsupported combinations and the MoveAnimation/motion-level limitation; do not claim that every raw ListState field is newly guaranteed.

Use a direct text-cell fast path only for Value-only columns with no relevant custom decoration, Style callback, or custom builder. Keep the decorated path otherwise. Retain Cell/BuildCell and the header divider unless a later measured change justifies their removal. The divider is a fractional-scale visual correction, not an established data-scaling hotspot.

An O(1) same-index check in restoreActiveRow is useful when a cursor is actually bound, but it does not explain the existing SetRows benchmark, which has none. Reflection is already short-circuited for nonzero IDs. Only implement these micro-optimizations with the appropriate bound-cursor fixture and evidence. SetBorrowedRows, input-order preservation, stable sort semantics, and owned/borrowed shrink behavior remain intact.

Do not implement wrapper-only column virtualization that would bypass native sizing, resize/reorder, header/cell menus, or cell selection. Include 5/50/200-column benchmarks and document ManualSorting with a cancellable application-owned background example. Upstream horizontal windowing remains a separately scoped follow-up.

### 8. Menus and file previews use the right native container

For plain commands, prefer existing anchor.Menu/ContextMenu or the corresponding native menu-button APIs directly in examples and guidance. Do not invent an automatic backend selector that silently drops controlled opening, filtering, custom content, or styles. The rich nui menu path keeps those features and gains committed MenuState data plus a virtual ui.List per open level.

Rich-menu keyboard navigation operates on logical enabled items, independently of the built rows. Moving to an offscreen target scrolls it into view before fulfilling its handle focus request. Removed submenu anchors and pending focus targets are reconciled at SetItems, preserving close/reopen and disabled behavior. Static metadata is cached once per revision. Closing an unchanged menu does not enumerate its whole tree.

FileUpload adds `PreviewHeight Optional[float32]`: unset is 320 DIP, zero builds no preview viewport, and negative/nonfinite values are invalid. Preview=false still suppresses it. List mode uses measured ui.List rows; grid mode uses ui.GridView with a deterministic theme/text-scale-dependent card height. Grid titles/status/error excerpts have bounded lines, with full error text available through accessible description and a tooltip/details presentation. Do not use clipping as an excuse to lose error information. Relevant custom sizing must either fit the declared cell contract or use the measured list layout.

Keep ui.ListState/ui.GridState and action Handles per instance. Native virtual builders access current files by stable ID/index without building offscreen previews. Report/current-job handling and focus after removal remain unchanged. Public Files mutation is not quietly assumed to be revisioned: batch Add constructs temporary path/ID sets and accepted count once from the current collection, then processes incoming files linearly. Do not add a stale permanent membership cache behind a freely mutable Files field. O(N) job lookup is not falsely advertised as constant-time; coalesced progress and a private-file-model migration remain later profiling candidates.

### 9. Secondary work stays focused

- InputTags: build a membership set for remover reconciliation; use a set during batch deduplication. Keep tag order, duplicate occurrence identity, keyboard behavior, and custom display values.
- Accordion/Tabs: build ID-to-position/enabled sets once per pass or data revision instead of Contains/Index inside each item loop. Keep current mounting policy and focus restoration. KeepMounted still executes hidden child builds and is documented accordingly.
- CheckboxGroup: use one chosen-value membership set for the build and keep it synchronized with accepted interactions. Preserve Max, disabled, indicator, and callback semantics.
- Form: track visibility membership/generation directly, retaining O(field-count) traversal where necessary without two full value-map copies merely to detect visibility changes. Async validation invalidation remains observable.
- CommandPalette: retain its background search/top-k behavior and cache; submit Listbox data only when rows change. A no-highlight text path and ordered highlight traversal are allowed with rendered-text equivalence tests.
- Retain Chart's prepared data, downsampling, and immutable outgoing scenes. Caching radial arcs is a low-risk follow-up if profiled; do not pool mutable interpolation buffers into scenes retained by paint closures or interrupted animations.
- Do not treat constant-size layout branches or compatibility aliases as measured bottlenecks. Orientation cleanup, fixed padding, unrelated old fields, and Theme.Native shared-pointer caching remain outside this implementation.

### 10. Performance and acceptance matrix

Phase 0 adds a Taskfile entry for focused benchmarks and stores raw reports under `.work/`. Use at least five samples with the same machine/toolchain/motion settings; compare medians and inspect dispersion. The new exact dataset/motion fixtures are the comparison baseline, not the old unsettled numbers.

| Workload | Structural gate | Comparative engineering gate |
| --- | --- | --- |
| Settled choice controls, N=100/10k/100k, fixed viewport, S=0/1/N | No full source or selection scan; no map/snapshot construction by N or S; visible row builds bounded | For the same default fixture, 100k median build time no more than 2x the 100-item median; allocation growth no more than 16 KiB/op and 32 allocs/op. Repeated unexplained violations fail the phase; these are local acceptance budgets, not published hardware promises. |
| Data submission, first search, repeated search, all-selection | Costs visible separately; published slices remain owned; repeated queries do not normalize every source field again | Record ms, bytes, allocs, and retained-memory growth/shrink. No arbitrary constant-time or speedup target is attached to inherently linear operations. |
| Background query input path | No normalization or full scan in UI build/input callbacks; one worker plus latest pending job | Typing/close/cancel tests remain responsive while a deliberately slow worker is held; collect input-to-present and query-to-result timing separately. |
| Color feedback / avatar or rating pose | Full/Reduced retain color fades, Off/nonpositive duration is immediate; no per-tick builds for pose | Public Tester checks intermediate and final colors, cancellation and eventual idle. Color fades may rebuild while running; native input/tick counts are separate. Zero-build hover is deferred. |
| Tree custom content, no linking, 100k folded descendants | No descendant summary visit; stale partial state absent on mode switches | Compare against default-row control; separately measure many open branches and large linked selections without promising O(1). |
| Table, N=100k, S=0/N, 5 columns | No wrapper selection scan or sorted event payload | Selected/unselected settled time should remain within the same 2x local budget, apart from constant visible-cell styling. Measure 50/200 columns separately and retain the native limit. |
| Rich menu open/closed | Closed: no tree walk. Open: row builds bounded by viewport/overscan | Compare 100/10k/100k committed data without an O(N) closed preparation curve. |
| File admission and previews | Admission: one existing-data pass plus incoming-data pass. Preview: bounded rows/cells | Demonstrate the removal of quadratic growth; report N and 2N admission ratios and memory without using tight timing assertions in unit tests. |
| Other collection bookkeeping | No nested full membership scan in the identified loops | Record 100/1k/10k curves where the component layout supports the fixture; do not call all nonvirtual controls scalable to arbitrary N. |

Every implementation phase uses CGO_ENABLED=0, targeted observable regressions first, then `task lint:go` and `task verify` as required. Component/website changes also run `task website:check` and `task website:build`, followed by affected browser interactions and native checks. Format relevant source changes via Taskfile, review formatter diff, and keep unrelated changes out. Run `go run ./internal/cmd/genskill -check` after regenerating changed API/docs/catalog references. If scripts change, keep Python 3.9 grammar/LF and run the native script's help command.

Shared-state tests need a supported race environment. Because the normal project build requires CGO_ENABLED=0 and Go's race runtime has additional platform/toolchain constraints, do not silently change that build policy or claim a skipped race run passed; record a supported separate race configuration or the remaining limitation.

## Risks / Trade-offs

- **API migration cost** -> Replace each signature together with all tests/examples/showcase/docs and a before/after migration example in the same phase; do not retain an implicit-scan compatibility layer.
- **More explicit selection ownership** -> Provide clear mutation/snapshot methods, preserve scalar and typed zero-value behavior, and prevent writable aliases that bypass revisions.
- **First submission or bulk action can still be expensive** -> Report those costs independently, keep search initialization off-thread for large data, and avoid promising O(1) bulk operations.
- **New worker lifetime and result-buffer hazards** -> Immutable request/results, request and mount tickets, bounded workers, OnUnmount/Close cancellation, and delayed-result tests.
- **Native exit copies retain materials** -> Use build-time hover targets with the restored native color transitions; defer zero-build hover until a safe native API exists. Preserve caller styling and avoid lifetime shortcuts through closures.
- **Table combined events are broader than the removed callback** -> A migration section and the Ctrl+Down regression make the change explicit. Strict selection-only observation is not faked.
- **Grid viewport changes layout** -> Document the new 320-DIP default and zero/disabled behavior; verify scaled text, full error access, file-action focus, and list/grid switching.
- **Native upstream limits remain** -> Keep wide-table, raw ListState, IME, and platform accessibility limits visible. Do not make broad accessibility claims from headless checks.
- **Large refactor drift** -> Phase gates, evidence links, explicit non-goals, no unrelated alias/breakpoint cleanup, and no automatic dependency upgrade.

## Migration Plan

1. Land the phase 0 fixtures and protocol before interpreting improvements. A correctness fix and its normative regression land together; pre-fix probes remain evidence rather than permanently red tests.
2. Complete phases in the dependency order above. Maintain one persistent state per instance/window. Initialize data in app setup and update it only from actions/jobs/config changes; move examples away from constructing snapshots inside view functions.
3. During phase 2, replace incoming option parameters with state setters, migrate multi-selection slices to SelectionState, and change only selection callback payloads that forced snapshots. Keep draft-query callbacks and activation/highlight callbacks distinct.
4. During phase 5, remove Table.OnSelectionChange, migrate usages to combined OnChange with explicit reads, and document that consumers requiring precise selected-set differences must compute them at their chosen boundaries. Keep TableColumn.Cell and already usable ListState extensions.
5. In each phase edit authoritative `internal/showcase/` and `website/` sources, regenerate using `go generate ./...`, website `prepare:site`, and `internal/cmd/genskill` as applicable, then follow website/README.md for which generated files belong in Git. Never edit generated output by hand.
6. Validate English and Simplified Chinese guides, option help, callback descriptions, pending/error states, and copyable examples. Any new built-in message is added to both locale catalogs with identical ICU parameters.
7. Final acceptance records exact commands, environment, results, unavailable checks, and before/after evidence. No commit, push, release, or dependency publication is included in planning or implied by local verification.

Rollback is by reverting a whole independently reviewable implementation phase together with its callers, generated outputs, and documentation, after preserving user work. Do not revert only an API implementation while leaving migrated consumers or undo public state changes by resetting the workspace.

### Deferred follow-ups and entry criteria

| Follow-up | Why deferred | Entry / acceptance criterion |
| --- | --- | --- |
| Zero-build hover | Native retained exit copies can retain an expired Element inside a material | A supported paint-state API with exit, unmount, remount and host-event regressions; no captured build values or validity-guard workaround |
| Tree -> Outline with Generation/Prefix and OutlineTable | Current disabled/cancellation/linking contract needs an explicit native interaction migration | Separate proposal with keyboard, accessible expansion, lazy-load, and selection compatibility evidence |
| Native Table column virtualization | Wrapper cannot safely replace native sizing/headers/cell-selection behavior | Upstream capability or supported extension verified against the pinned source; 200-column viewport cell counts become bounded without interaction regressions |
| Complete Slider/RangeSlider/Splitter/Date/TokenField replacement | Native feature overlap alone is not evidence of equivalent options or performance | Per-control behavior matrix and measured benefit before deleting current adapters |
| Popup/sheet pose-based presence | Exit reversal, live local state, geometry, and focus restoration are coupled | Dedicated presence design; interrupted and completed exits pass existing regressions while showing fewer builds |
| Global Orientation/alias/breakpoint cleanup | API and visual changes with no demonstrated primary performance benefit | Independent cleanup proposal and migration/visual acceptance, not counted toward this change's speedup |
| Chart interpolation buffers, theme caches, upload ID model | Aliasing/scoped mutation and public mutation rules need a separate ownership design | Profiles justify the change; scene and theme isolation or explicit file-data mutation contracts are proven |

No unresolved architecture or compatibility choice blocks implementation of the required phases. Future work above is explicitly outside the completion criteria for this change.
