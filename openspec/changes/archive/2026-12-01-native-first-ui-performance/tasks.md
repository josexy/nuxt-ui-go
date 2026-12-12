# Tasks

All tasks below are implementation work and remain unchecked in this planning change. Follow the phase dependencies and acceptance matrix in [design.md](design.md). Necessary API changes are authorized; implementation and publishing are not part of this proposal.

Use CGO_ENABLED=0 for normal Go commands. Each component group finishes with its own affected consumer migration, bilingual documentation, generated references, Go checks, website checks, and observed interactions. The final group checks integration only. Record an unavailable check and its reason instead of treating it as passed.

## 1. Phase 0 — Establish trustworthy evidence (P0)

- [x] 1.1 Replace unsettled performance fixtures with explicit fixed-clock/motion settings and separate animation fixtures in the existing performance tests; verify settled cases perform exactly one build per operation and animation cases report their build count.
- [x] 1.2 Add separate datasets and benchmark cases for 100/10k/100k choices, S=0/1/N selections, first submission, repeated query, bulk selection, open branches, menu levels, and 5/50/200 table columns; verify output distinguishes setup cost, steady builds, row/cell counts, bytes/op, and allocs/op.
- [x] 1.3 Preserve the caret, Tree mode-exit, cursor-only Table change, and transition-versus-pose investigation as reproducible focused fixtures; verify expected current behavior without landing known-failing normative tests in the default suite, and name the fixing group for each defect.
- [x] 1.4 Document the direct Go benchmark command and a reproducible evidence protocol; verify the documented command runs, five same-environment samples are retained under .work/, and reported numbers do not claim GPU FPS or unmeasured speedups. The user requested removing the Python wrappers and their Taskfile entries; existing measurements remain in their source archives.
- [x] 1.5 Document the native host-event instrumentation needed to prove zero-build hover separately from Tester.Move and idle ticks; verify a native control fixture distinguishes the initial input build from subsequent animation builds, or record the exact platform/tool limitation.
- [x] 1.6 Run the phase's targeted tests, task lint:go, and task verify; verify fixture and protocol changes preserve the default test suite, and check any changed Python script with the required grammar/help checks.

## 2. Phase 1 — Native editing and safe Tree summaries (P1)

- [x] 2.1 Pass MaxLength to the native editor and remove post-edit truncation from inputShell; verify middle insertion at ab|cd with limit 4 is rejected and the following Backspace produces acd, with selected replacement and callback counts covered by UI tests.
- [x] 2.2 Cover UTF-16 limits, paste, undo/redo, IME, external over-limit assignments, clear, read-only/disabled state, and rebuild/remount focus; verify native history/caret semantics and preserve the documented unrelated composition-cancellation limitation.
- [x] 2.3 Remove only text-limit helpers made unused by native editing; verify all references first, back up any file to be deleted outside the repository, and compile every input-shell consumer including tags and menus.
- [x] 2.4 Make unlinked Tree custom rows skip descendant selection-summary traversal and clear/invalidate derived maps on mode exit; verify linked-to-unlinked-to-linked transitions, external selection edits, disabled descendants, lazy jobs, cancellation, and callback counts with focused tests.
- [x] 2.5 Migrate affected examples and bilingual input/Tree references, showcase descriptions, and generated skill references; verify copied programs reproduce native limit behavior and mode changes, and report folded-descendant performance separately from open-branch/linked-selection work.
- [x] 2.6 Run targeted regressions, task lint:go, task verify, task website:check, task website:build, and the generated-reference check; verify affected native editing/Tree interactions and browser demos, recording platform-limited IME checks accurately.

## 3. Phase 2 — Explicit choice data and selection (P1)

- [x] 3.1 Introduce revisioned SelectionState with Set/Add/Remove/Clear/Has/Len/Revision/Values and no writable alias to its backing set; verify ordered uniqueness, no-op revisions, typed zero values, snapshot isolation, external-update silence, and accepted-user-action notification counts.
- [x] 3.2 Add owned SetOptions/SetItems submission to the choice and rich-menu states, including nested descriptors and mutable option maps; verify atomic validation, duplicate/nonreflexive/empty key handling, same-ID label or callback replacement, empty-data release, and isolation from later source mutations.
- [x] 3.3 Replace Select and SelectMultiple signatures and implement their typed native List path; verify stable identity, opening/focus, disabled/cancellable actions, controlled Open precedence, and removal of the string-keyed SelectMultiple conversion layer with all affected callers migrated in the same task.
- [x] 3.4 Replace Listbox and SelectMenu data/selection parameters and selection callback payloads with persistent state and parameterless change notifications; verify group navigation, Max, cancellation, zero/empty selection, rebuild focus, and every migrated caller's equivalent interaction.
- [x] 3.5 Migrate InputMenu/SearchState to explicit options and revisioned multi-selection with the approved bounded selected-tag viewport (96 text-scaled DIP maximum, native virtual rows, persistent stable-ID state, and a separately visible draft editor); verify S=0/1/N open/closed construction bounds, offscreen keyboard/removal focus, full labels, draft retention, clear/backspace/create actions, disabled/read-only behavior, missing async labels, query/activation callback separation, migrated consumers, and bilingual layout/keyboard documentation.
- [x] 3.6 Replace DropdownMenu/ContextMenu per-build items with MenuState.SetItems and cache unchanged metadata; verify closed builds do not traverse all items, submenu/open-state reconciliation remains correct, and all public callers compile with persistent state.
- [x] 3.7 Adapt CommandPalette and showcase/example setup to submit only when results, source data, or configuration change; verify settled rebuilds never resubmit and preview reset/disposal does not share component state between instances or windows.
- [x] 3.8 Publish bilingual before/after migration examples, exact setter/selection/callback contracts, and regenerated API/skill references; verify examples cover empty updates and explicit snapshots without constructing data models inside views.
- [x] 3.9 Run focused regressions, task lint:go, task verify, task website:check, task website:build, generated-reference checks, and affected browser/native interactions; verify the fixed-viewport N/S scaling budgets in design.md and report submission/bulk-selection cost separately.

## 4. Phase 3 — Indexed and cancellable search (P1)

- [x] 4.1 Cache normalized search representations by submitted-data and filter-configuration revisions and return result indices; verify case/accent ranking, fields=nil versus fields=[], grouping/order, same-ID edits, create rows, and each component's existing matching semantics.
- [x] 4.2 Implement SearchExecution Auto/Immediate/Background with Auto using background work above 2,048 candidates; verify both first normalization and subsequent scans avoid UI callbacks in background mode, while ExternalFilter/IgnoreFilter bypass local search without duplicating work.
- [x] 4.3 Bound scheduling to one active worker and one latest pending request with cancellation during normalization and matching; verify a held worker does not block query input and rapid changes cannot create an unbounded queue or publish intermediate stale results.
- [x] 4.4 Publish immutable results using long-lived services and UI-thread validation of data/query/configuration/mount tickets; verify close, unmount, explicit Close, window shutdown, remount, and delayed completion, with no captured build Context/Element and no writable result-buffer reuse.
- [x] 4.5 Integrate pending-result activation rules, loading/status presentation, focus requests, and capped popup content-height calculation; verify no stale item can activate and no full sizing walk occurs after the viewport is filled.
- [x] 4.6 Migrate search demos and preview cleanup, document policy overrides and complexity in both languages, and add any new messages to both locale catalogs; verify ICU parity, copied-program behavior, and documentation of one-time submission versus per-query costs.
- [x] 4.7 Run targeted lifecycle/search tests, task lint:go, task verify, task website:check, task website:build, generated-reference checks, and affected native/browser typing and close interactions; verify scaling/latency reports and run race checks in a supported configuration or record why unavailable.

## 5. Phase 4 — Native visual feedback and poses (P1)

- [x] 5.1 Preserve build-time hover targets and restore the original Full/Reduced color transitions for surfaces and Sidebar rails, with immediate Off/nonpositive-duration behavior; defer zero-build hover until native paint-state access is safe through retained exit copies, and verify explicit transparent backgrounds, theme/component/item/instance overrides, Style callbacks, borders, inset shadows, and final radii retain precedence.
- [x] 5.2 Restore Button and input/select color transitions and the focus-ring scaffold required for continuous shadow interpolation; verify focus/error visibility, FieldGroup corners, disabled/read-only states, fractional scaling, intermediate colors, and eventual settling.
- [x] 5.3 Restore removed Tree, Calendar, PinInput, ChoiceCard, Sidebar, Banner, FileUpload, and list/menu/navigation color transitions while leaving Splitter's original immediate rail unchanged; verify semantic highlight, date-range preview, tooltips, keyboard focus, and ancestor hover dependencies still update correctly and are reported as build-time behavior without zero-build claims.
- [x] 5.4 Convert User avatar and InputRating scale feedback to AnimatePose while preserving MotionTokens.Transition duration and Full/Reduced/Off behavior; verify zero per-tick view builds, immediate nonpositive duration, interaction continuity, and unchanged Switch/spinner/skeleton/toast/marquee behavior.
- [x] 5.5 Add lifecycle and rendered-style regressions for restored color transitions and pose helpers; verify no material closure retaining an Element escapes the build and no shared mutable native theme leaks style between component instances.
- [x] 5.6 Update bilingual motion/style documentation and affected showcase examples; verify restored Full/Reduced color fades and their accepted build cost are documented, popIn/Slideover/Drawer presence remains unchanged, and the approved zero-build-hover deferral and native input-build/tick measurements are documented.
- [ ] 5.7 Run targeted tests, task lint:go, task verify, task website:check, task website:build, and reference checks; verify native input-build versus later-tick counts and rendered light/dark, text-scale, RTL, reduced-motion, and browser interactions without substituting headless idle counts for host-event evidence.

## 6. Phase 5 — Native Table contracts (P2)

- [x] 6.1 Remove Table.OnSelectionChange and wrapper selected-key snapshots, migrate callers to combined OnChange with explicit selection reads, and document strict selection-only observation costs; verify Ctrl+Down changes the cursor without falsely claiming a selected-set change, and preserve external-update silence and exact sort/activation callbacks.
- [x] 6.2 Add TableColumn.RowHeader and preserve supported native ListState configuration; verify row headers are not ordinary sortable columns, RowHeight has one source, and cell selection, menus, header customization, follow/end behavior, drag settings, and documented limitations remain accurate.
- [x] 6.3 Add the plain Value-cell fast path only when decorations/custom builders do not apply; verify rendered equivalence across themes, scaling, overrides, Cell/BuildCell, and the retained header divider, using cell-build/allocation evidence rather than deleting features speculatively.
- [x] 6.4 Check restoreActiveRow with an actually bound cursor fixture and implement only a demonstrated same-index shortcut; verify stable sorting, typed IDs, borrowed/owned shrink behavior, input-order preservation, and unchanged selection/cursor semantics, recording no change if the measured gate is not met.
- [x] 6.5 Update bilingual Table migration/native-extension documentation, showcase configuration, and a cancellable application-owned ManualSorting example; verify copied code, stale-job rejection, and explicit 5/50/200-column cost/limitation reporting.
- [x] 6.6 Run focused table tests, task lint:go, task verify, task website:check, task website:build, reference checks, and native/browser table interactions; verify fixed-column S=0/N builds meet the design budget and do not automatically enumerate/sort selections.

## 7. Phase 5 — Native command menus and virtual rich menus (P2)

- [x] 7.1 Use existing MyGo Menu/ContextMenu APIs for suitable plain-command examples and document the native/rich choice; verify keyboard, disabled actions, dismissal, and context anchoring without introducing an automatic backend that drops rich options.
- [x] 7.2 Render each open rich-menu level with a bounded native List using committed metadata; verify open row builds follow viewport/overscan and unchanged closed menus do no tree walk at 100/10k/100k items.
- [x] 7.3 Implement logical enabled-item navigation, scroll-before-focus, and changed/removed submenu-anchor reconciliation; verify offscreen keyboard navigation, nested close/reopen, cancellation, filtering, and independent instance/window state.
- [x] 7.4 Update bilingual menu guides, rich/native showcase examples, copyable programs, and generated references; verify documented feature differences and SetItems-driven setup are reproduced in both preview and copied apps.
- [ ] 7.5 Run focused menu regressions, task lint:go, task verify, task website:check, task website:build, reference checks, and affected native/browser menu interactions; verify bounded open/closed benchmarks and native focus restoration.

## 8. Phase 5 — Linear file admission and bounded previews (P2)

- [x] 8.1 Build temporary path/ID membership and accepted counts once per FileUpload.Add batch from the current Files collection; verify linear existing-plus-incoming work, duplicate/rejection order, limits, externally mutated Files, callback counts, and job identity.
- [x] 8.2 Add PreviewHeight with unset=320 DIP, zero=no preview viewport, and invalid negative/nonfinite input handling; verify explicit Optional values, Preview=false, resizing, and documented layout changes.
- [x] 8.3 Use persistent native List/GridView state and stable file IDs for visible previews; verify bounded row/cell builds, removal/focus behavior, list/grid switching, progress/job state, and no creation of offscreen preview widgets.
- [x] 8.4 Define grid height from theme/text scale and bound card text while preserving full error access; verify long filenames/errors, accessibility descriptions and tooltip/details presentation, custom-size limits, and measured list fallback behavior.
- [x] 8.5 Update bilingual upload docs, option editors, native/browser examples, generated references, and any new locale messages; verify copied-program defaults and full error access, with no unsupported O(1) claim for Report/job lookup.
- [ ] 8.6 Run focused upload regressions, task lint:go, task verify, task website:check, task website:build, reference checks, and native/browser upload interactions; verify N/2N batch scaling and bounded previews without tight timing assertions in unit tests.

## 9. Phase 6 — Remove remaining repeated bookkeeping (P2)

- [x] 9.1 Replace InputTags nested membership/deduplication scans with per-pass sets; verify order, duplicate occurrence identity, custom values, keyboard removal, cancellation, and batch growth benchmarks, with affected usage guidance updated.
- [x] 9.2 Reconcile Accordion/Tabs IDs and enabled positions with one-pass maps/sets; verify focus restoration, mount policy, dynamic removal/reordering, and callback counts, and document that KeepMounted still executes hidden content builds.
- [x] 9.3 Build CheckboxGroup selected membership once per pass and update it only for accepted actions; verify Max, disabled state, custom indicators, external updates, one-callback behavior, and existing choice-control semantics, with affected documentation synchronized.
- [x] 9.4 Track Form visibility membership/generation without two full value snapshots; verify field appearance/removal, retained values, async validation invalidation, submissions, and error visibility, updating lifecycle guidance where behavior is newly clarified.
- [x] 9.5 Add CommandPalette's plain-text/no-highlight path or ordered highlight traversal only with equivalent output; verify query ranking, Unicode highlight boundaries, immutable results, and revision-only row submission, updating relevant examples if the public usage changes.
- [ ] 9.6 Run each component's focused regressions and collection curves, task lint:go, task verify, task website:check, task website:build, reference checks, and affected native/browser interactions; verify bilingual showcase and generated output consistency without describing nonvirtual layouts as unlimited-data controls.

## 10. Final integration acceptance (P2)

- [x] 10.1 Reconcile the final public API and migration guide against every phase and specification; verify repository searches find no obsolete internal callers or copied signatures and that old aliases unrelated to this change remain outside scope.
- [x] 10.2 Repeat the phase 0 protocol on the final implementation and publish an evidence report with five-sample medians, dispersion, build counts, allocation/retention, search latency, and large-selection/column cases; verify every structural and comparative gate in design.md or resolve the regression before completion.
- [x] 10.3 Run final task lint:go, task verify, task website:check, task website:build, and generated-reference consistency checks; verify formatting/regeneration leaves only intended changes and record exact command/environment results and unavailable checks.
- [ ] 10.4 Verify representative mixed-component native and browser flows covering focus, popup close/unmount, language/theme/text-scale changes, disabled/read-only behavior, worker shutdown, and multiple instances/windows; confirm phase-specific evidence remains valid in the integrated application and document any supported-race/platform limitations.
- [ ] 10.5 Validate the completed change with openspec validate native-first-ui-performance --strict --no-interactive and reconcile all tracked task statuses with actual evidence; verify deferred architecture work is explicitly outside acceptance and no required implementation or verification is silently deferred.

## Execution order note — 2026-11-27

The user requested completing code first and temporarily deferring Computer Use verification. The remaining native/browser interaction gates stay unchecked; this changes execution order, not the required behavior. Remaining implementation and command-line checks proceed without Computer Use.

## Color-transition restoration — 2026-11-27

The user requested restoring every removed color transition while keeping the other performance improvements and deferring zero-build hover. Full/Reduced retain the original appearance and current animation build cost; Off and nonpositive durations remain immediate. Relevant phase 4 implementation and verification tasks are reopened. The final benchmark source changed, so the earlier final report is historical evidence until refreshed. Computer Use verification remains deferred by the user; native/browser gates remain unchecked.

Restoration implementation and command-line verification are complete. The refreshed five-sample, 216-case benchmark and current source digest are recorded in `.work/restore-colors-evidence.md` and `.work/restore-colors-acceptance.json`; all comparative gates pass. Task 5.7 remains reopened for native/browser animation observation, alongside the other outstanding interaction and final acceptance gates. Current progress is 57/63.
