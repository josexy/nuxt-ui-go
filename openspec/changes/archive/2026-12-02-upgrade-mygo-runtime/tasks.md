# Tasks

All implementation and acceptance checks use the real repository module files with `CGO_ENABLED=0`. Clear only task-specific experimental modfile/overlay overrides; preserve unrelated user configuration and changes. Keep logs, screenshots, and verification notes in `.work/`.

## 1. Dependency baseline

- [x] 1.1 Pin `github.com/egoist/mygo` to the target release in `proposal.md`, refresh module checksums, and verify with `go mod download -json github.com/egoist/mygo` that the runtime and existing Go tool declaration resolve to that release. Review the module diff to retain the current Go directive, unrelated dependencies, and absence of local replace/workspace files.
- [x] 1.2 Reproduce the six named audit failures against the real module configuration before applying compatibility edits, saving the command and output under `.work/`; confirm that compilation succeeds and any unexpected additional failure is investigated rather than hidden.
- [x] 1.3 Add an unreleased changelog entry covering the dependency update and the scoped compatibility changes; verify that ordinary documentation does not gain independently maintained runtime version strings and no release/tag/publication action is performed.

## 2. Popup identity and presence

- [x] 2.1 Adapt `ui/popover.go` so the native panel receives its persistent nui key before state reads or content building, retaining the closed-state early return. Verify `TestPopoverReanchorAndSizingPreserveEditor`, `TestPopoverPreviewReanchorPreservesDraft`, and closed-popup/sibling editor identity behavior against the real sources.
- [x] 2.2 Apply the same early-key guarantee to the root menu, nested menu, Select, SelectMenu, and InputMenu paths, before any Bind or local-state access. Run focused menu/choice regressions for stable IDs, reordering, Escape/outside dismissal, disabled/read-only controls, focus return, and callback counts; add missing observable coverage for independent instances and window bindings.
- [x] 2.3 Keep live and cancellation surfaces on the same owner/generation and retain fresh generations after cancelled exits. Verify all `TestOffCancelsPopupExits` cases plus reopen, hidden accessibility content, absence of duplicate input targets, and isolation from unrelated animations; retain existing close/unmount async-search cancellation tests.
- [x] 2.4 Synchronize popup instructions in the English and Chinese showcase sources and applicable repository docs. Reuse the existing alternate-anchor/draft website example and controlled Gallery popup; ensure its guidance describes retained draft/selection, current-anchor focus return, and motion cancellation without adding public options. Verify the preview regression and source examples express the same behavior.

## 3. Focus, keyboard behavior, and compatibility guidance

- [x] 3.1 Update `TestTabsArrowKeysRevealTheNextTriggerMinimally` to derive the reveal margin from the effective focus ring, with coverage for fully visible targets and insufficient viewport room. Retain precise scrolling assertions, pointer-focus behavior, and user scrolling across rebuilds; synchronize applicable Tabs/focus guidance and verify those focused tests pass.
- [x] 3.2 Replace the obsolete Handle.Focus signature guard with behavioral tests for persistent Handle.FocusWith using `PreventScroll: true` and ordinary focus reveal. Update `docs/inputs.md`, `docs/compatibility.md`, and relevant bilingual ReturnFocus API notes; verify component ReturnFocus defaults are unchanged and the documented example works.
- [x] 3.3 Add or extend native Button/Toggle tests for Space down, repeat, release, disabling/loading during the hold, unclaimed Enter, and callback counts. Update relevant button documentation and bilingual preview instructions to match the observed activation timing; verify list-selection shortcuts and disabled-anchor Tooltip policy retain their existing behavior.
- [x] 3.4 Run `TestUpstreamSelectedIMECancellationParity` and the affected composition regressions. Retain the known limitation and documentation-naming guard while it remains reproducible; verify no upgrade note claims that IME cancellation or untested system IME workflows are fixed.

## 4. Table geometry, selection appearance, and examples

- [x] 4.1 Update the `pageTable` geometry helpers and both failing row-height tests to separate complete interior-row layout from clipped edge/offscreen accessibility bounds. Verify automatic and fixed heights, non-vacuous interior-row coverage, spacing, text centering, header position, sorted order, callbacks, and paging; preserve documented RowHeight defaults.
- [x] 4.2 Fix the Gallery status cell in `internal/gallery/gallery.go` to use inverted foreground only when a selected row is natively emphasized. Add regression coverage for light/dark focus loss and regain, default and custom cells, table-owned overlays, disabled state, retained selection, and notification counts; verify public cell callbacks still receive actual selection state.
- [x] 4.3 Update Table repository guidance and both languages in the showcase catalog/API notes to describe inactive selection presentation and the unchanged default column-building cost. Verify that Gallery and website instructions make focus changes observable and that no Frozen field, column-virtualization default, new feature editor, or deferred-feature example is introduced.

## 5. Generated sources and formatting

- [x] 5.1 Run applicable Go and website format tasks after editing authoritative sources, then review the diff and preserve only changes required for this upgrade; verify unrelated files and existing user changes are untouched.
- [x] 5.2 Regenerate the showcase and website through `pnpm --dir website prepare:site` as documented in `website/README.md`. Verify that generated Go files match the catalog, copyable programs retain persistent state and callback behavior, and ignored pages/indexes/WASM/build output are not included as source changes.
- [x] 5.3 Remove library/runtime Version records and their metadata-loading path from the component skill generator, update compatibility guidance, regenerate `skills/nuxt-ui-go/references/components/*.md` with `go run ./internal/cmd/genskill`, and verify `go run ./internal/cmd/genskill -check` succeeds. Review propagated focus/selection guidance and confirm the distributed skill remains self-contained without per-component version metadata.

## 6. Integration acceptance

- [x] 6.1 Run the focused integration suite across `./ui`, `./internal/gallery`, and `./internal/showcase/...` without an experimental modfile or source overlay. Verify the six original failures and the added compatibility regressions all pass; record the exact command and outcome.
- [x] 6.2 Run `task lint:go` and verify its configuration and package lint both succeed.
- [x] 6.3 Run `task verify` to completion and verify formatting, tests, Go vet, MyGo lifecycle vet, generated source consistency, and the Windows amd64/Linux amd64/macOS arm64 builds all pass.
- [x] 6.4 Build `./...` for Windows amd64 with `-tags mygo_nowebview` and `CGO_ENABLED=0`; record success separately from actual desktop interaction.
- [x] 6.5 Run `task website:check` and verify formatting, types, preview generation, default standalone examples, and configured snippet checks succeed.
- [x] 6.6 Run `task website:build` and verify the static site and WASM previews build successfully with the target module version.
- [x] 6.7 Exercise the built website in a browser in English and Simplified Chinese: popup reanchoring/draft retention, motion-off close/reopen, nested menus, keyboard activation, tab reveal, and Table focus-dependent selection. Verify representative light/dark and disabled states and copied configurations; save observable steps, results, and screenshots under `.work/`.
- [x] 6.8 Run `task test:native` in the available Windows desktop session and explicitly exercise the controlled Gallery Popover, popup cancellation/reopen, keyboard press/release, and Table status-cell contrast while focus changes. Save rendering and interaction evidence; a hidden first frame alone does not satisfy this task.
- [x] 6.9 Review the final diff and verification record: confirm no experimental overrides, deferred feature rollout, unrelated formatting, or hand-edited generated files remain. Report each check's actual result, separate headless/browser/native/cross-build evidence, and leave unavailable checks unverified with their reasons rather than marking them passed.
