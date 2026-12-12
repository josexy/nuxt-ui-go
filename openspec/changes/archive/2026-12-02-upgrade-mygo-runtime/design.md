# Design

## Context

See `proposal.md` for motivation and scope. The repository already uses build-scoped Elements, persistent Handles and widget state, and keys assigned before state reads. The upgrade does not require another wholesale lifecycle migration.

The dependency-only audit used a temporary modfile and left tracked sources unchanged. Its six top-level failures are:

| Failure | Interpretation |
| --- | --- |
| `TestPopoverReanchorAndSizingPreserveEditor` | Native panel identity now follows the anchor, so changing anchors remounts the editor. |
| `TestPopoverPreviewReanchorPreservesDraft` | The same defect is observable through the website example configuration. |
| `TestOffCancelsPopupExits` | The hidden cancellation surface uses the nui key while the native panel has replaced it with an anchor-derived key. |
| `TestTabsArrowKeysRevealTheNextTriggerMinimally` | The new native focus reveal includes the ring; the old assertion is short by 3 DIP with the tested theme. |
| `TestTableRowHeightSizesBodyRows` | Accessibility bounds now describe the clipped visible area, not the complete body-row height. |
| `TestTableRowHeightSortKeepsRowsAndCallbacks` | The same measurement assumption fails for offscreen rows after sorting. |

An experimental Go overlay reassigning popup keys before state reads made all three popup-related top-level tests pass. It did not establish full-suite, browser, or native acceptance. Evidence is under `.work/mygo-v0111-audit/` and the prototype source overlay is under `.work/mygo-v011-audit/`; implementation must verify the final repository sources without either override.

Additional source inspection found a selected-cell contrast issue in `internal/gallery/gallery.go`: its status cell uses `t.Inverted` whenever `chosen` is true. This must follow whether the native table actually emphasizes selection after focus moves elsewhere. The public Table cell callbacks must continue receiving actual selection, not a substituted emphasis flag.

Upstream evidence:

- [Target release](https://github.com/egoist/mygo/releases/tag/v0.11.1): editor/Markdown/Flyout fixes; no fix for the popup compatibility failures above.
- [Native UI migration guide](https://github.com/egoist/mygo/blob/v0.11.1/docs/ui/migration.md#v011): selection emphasis, early keys, focus options, and Space release behavior.
- [Popup implementation](https://github.com/egoist/mygo/blob/v0.11.1/ui/base.go): `PopoverBase` assigns an anchor-derived panel key before calling its builder.
- [Tester accessibility bounds](https://github.com/egoist/mygo/blob/v0.11.1/ui/tester_access.go): visible bounds are clipped by surrounding scroll containers.
- [Focus reveal change](https://github.com/egoist/mygo/pull/2492) and [Handle implementation](https://github.com/egoist/mygo/blob/v0.11.1/ui/ref.go): ring-aware reveal and explicit prevent-scroll focus.

## Goals / Non-Goals

**Goals:**

- Adapt at the existing native boundary so the library retains native input, focus, accessibility, and disabled-state handling.
- Keep the same public Options and state models, including ordinary `ReturnFocus` scrolling and caller-owned native Table state.
- Make each changed assertion measure its documented behavior, with useful failure messages and no weaker blanket tolerances.
- Produce matching repository docs, bilingual website content, generated examples, and standalone skill references.

**Non-Goals:**

- No replacement overlay framework, new persistent UI object model, fork of MyGo, or global animation suppression.
- No opt-in feature rollout or new public controls for frozen columns, column virtualization, Form landmarks, native command palettes, rich text, or Flyouts.
- No broad benchmark campaign or new performance claims; existing regression checks and representative rendering verify this upgrade.

## Decisions

### 1. Pin runtime and tool through the existing module requirement

Update `go.mod` to the release requested in the proposal and refresh `go.sum` with normal module tooling under `CGO_ENABLED=0`. The existing `tool github.com/egoist/mygo/cmd/mygo` uses that same module requirement. Retain the current Go directive and unrelated dependency versions: the evaluated target has the same Go requirement and no necessary additional requirement changes in this project.

Use the real module configuration for final checks. Temporary modfiles and overlays are investigation aids only; no `replace`, `go.work`, personal directory, or separately installed latest CLI becomes part of the change. Updating unrelated dependencies together was considered but would broaden the compatibility surface without helping the observed failures.

### 2. Restore component-owned panel keys at the native builder boundary

Keep `ui.PopoverBase` for native dismissal and input behavior. Extend the existing `popupBase` adapter so its callback assigns `panel.Key(key)` before invoking any caller builder. Route the direct Popover, root menu, and submenu construction paths through the same ordering guarantee, or use an equivalently small shared adapter if needed.

The key is the existing persistent owner/generation identity for top-level popups and the existing stable menu-item Handle identity for submenus. It must not derive from the current anchor, a label, filtered position, or a new allocation on each build. In `menu.go`, key assignment must precede `Bind(&s.panel)` as well as styling, local state, focus queries, and children.

Retain the closed-state early return before assigning a pending Context key: a closed native popup builds no element, so a pending key must not leak to a sibling. `popState.update`, `overlayFocus`, and `cancelOverlayExit` must use the exact same owner/generation as the live panel. Preserve the current generation increment when reopening after cancellation, rather than generating a fresh panel on every frame.

Elements are used only in the synchronous native builder. Keep long-lived state in existing models/locals and Handles; never retain a panel or Context in a callback that survives its build. Existing async search cancellation and stale-result rejection stay in their current owners and must still run on close/unmount. This change introduces no worker or shared mutable background state.

Alternatives considered: accepting remounts would break the existing editor-selection contract; disabling all animations would affect unrelated controls and scrolling; reproducing all native popup behavior in a new overlay would enlarge the implementation and accessibility risk. The targeted key adapter already has focused prototype evidence.

### 3. Accept native focus and button semantics while preserving nui defaults

Update the Tabs test's expected reveal distance using the effective native theme's ring extent, including the available-space limit. Do not hardcode the observed 3 DIP or loosen the tolerance enough to hide excess scrolling. Preserve tests for already-visible targets, pointer clicks on partially visible inputs, and user scroll positions across unchanged rebuilds.

Replace `TestUpstreamHandleFocusTakesNoOptions` with behavioral coverage showing that a persistent Handle can focus with `PreventScroll: true`, while ordinary focus still reveals the target. The old signature assertion passes even when a separate option-capable method exists. Keep component `ReturnFocus` implementations on their existing path and explain the distinction in docs and applicable API notes; no new option is introduced.

Exercise Space down, repeat, release, and disable/loading during the hold for controls built on the native button contract. Retain unclaimed Enter and callback-count checks. Existing list-selection shortcuts are separate contracts and are not rewritten to behave like buttons. Preserve the current suppression of nui Tooltip on disabled anchors.

### 4. Test full row layout separately from visible accessibility bounds

Adapt the `pageTable` helpers and the two failing tests to the new visible-bounds contract. Check body-row height and spacing on interior rows selected independently of their measured height, with an explicit assertion that enough complete rows were examined. Separately verify partially clipped edge rows, zero-area offscreen rows, and the visible-row count. If a fixture needs complete committed geometry, obtain it through a supported persistent Handle rather than treating accessibility bounds as unbounded layout geometry.

Retain the fixed-height cases, automatic height, header position, text centering, sorting order, stable IDs, callback counts, and paging checks. Filtering out every failing row without non-vacuous layout assertions would discard useful coverage and is not an acceptable adaptation. Product row-height or scrolling code is changed only if the corrected measurements expose a real defect.

### 5. Follow native Table emphasis and fix the existing Gallery cell

Accept the native focus-dependent default rather than setting `KeepAccent` globally. Preserve caller-assigned native presentation state and existing decoration precedence. In the Gallery status cell, combine actual selection with `a.TableState.List.Emphasized(c)` before choosing inverted foreground; keep its normal semantic foreground while the selection is inactive. Add a regression that moves focus between the table and another control in light and dark themes and checks the chosen foreground, retained selection, and callback counts.

Check default cells, decorated cells, and table-owned overlays. `TableCell.Selected` and the `Cell` callback's boolean retain their selection meaning. Do not apply the native selected-row recipe to Listbox and Tree, which own their highlight presentation.

The existing `native-table-integration` wide-table scenario incorrectly treats lack of column virtualization as an upstream limitation after this upgrade. Revise it and the corresponding prose to describe the default configuration. Preserve the current all-columns-per-visible-row workload and do not enable the optional feature, add a `Frozen` field, or add its website editors or examples.

### 6. Synchronize authoritative references and demonstrations

Update `docs/inputs.md`, `docs/compatibility.md`, relevant button and Table guidance, and the changelog. Keep the selected-text IME cancellation warning: its existing behavioral test still reproduces the issue. Version declarations in ordinary product docs remain sourced from `go.mod`; only the permitted changelog/history and generated metadata carry explicit runtime versions.

Edit both languages in `internal/showcase/catalog.json` and `internal/showcase/api-notes.json` where focus, Table appearance, button timing, or popup behavior is described. Retain the existing Popover alternate-anchor and draft preview, and strengthen its regression instead of replacing it. The Gallery already has a controlled Popover example with a draft and a KeepFocus move-anchor action in `internal/gallery/pages_inputs.go`; use it for the native reanchor check. Update its guidance or add a narrowly scoped motion control only if needed to expose the exit-cancellation acceptance case. The existing Table scene needs the status-cell adjustment above and a clear focus-change demonstration.

Regenerate showcase code and website output using `website/README.md`. Regenerate component references with `go run ./internal/cmd/genskill`, then run it with `-check`. Component references omit library and runtime version records, and the generator does not read release metadata to render them. The standalone skill directs consumers to their application's module selection and `go doc` for API compatibility. Version-only upgrades therefore do not rewrite unrelated references. Commit-eligible generated Go/skill sources and ignored website output must remain separated according to the repository policy. No generator output is edited manually.

## Risks / Trade-offs

- **Early key ordering** -> The native runtime rejects keys applied after a state read. Centralize ordering before Bind/local state/children and test direct, nested, repeated, and closed construction paths.
- **Identity collisions or stale exit state** -> Reuse persistent per-instance owners, stable submenu IDs, and the existing cancellation generation; cover multiple instances, windows, close/reopen, reorder, and unmount.
- **False-positive geometry fixes** -> Keep exact layout and callback assertions for complete rows and separately test clipping; derive focus margins from the active theme.
- **Custom-cell contrast** -> Cover the known Gallery inverted-text path and preserve app overrides instead of forcing a new global selected-text color.
- **Documentation broadens the feature promise** -> Distinguish upstream capability, unchanged wrapper defaults, deferred features, and verified behavior in both languages.
- **Platform coverage is incomplete** -> Browser Canvas, headless tests, and cross-compilation cannot substitute for desktop focus, clipboard, IME, or screen-reader testing. Record the actual environments and leave unavailable claims unverified with a reason.

## Migration Plan

1. Update the dependency through the real module files and reproduce the six recorded failures without any Go source overlay.
2. Apply the popup adapter, Gallery contrast fix, and focused regression updates. Ensure existing disabled/read-only, callback, rebuild, and async cancellation coverage remains green.
3. Synchronize documentation and examples, regenerate outputs, and run all checks listed in `tasks.md` using the final module configuration.
4. Exercise the affected website previews and Windows native Gallery interactions, recording steps and outcomes under `.work/`. Cross-build the other documented targets without implying their desktops were tested.
5. Review the final diff for unrelated formatting, temporary configuration, and deferred features. Deliver local changes and validation results; commits, publishing, and releases remain separate user-authorized actions.

No persisted application data or schema changes are introduced. If the upgraded runtime exposes an unresolved regression, keep the dependency and its compatibility edits together; a rollback restores their recorded pre-change contents as a unit while preserving unrelated user changes. Do not leave test expectations or generated references describing a different runtime from `go.mod`.
