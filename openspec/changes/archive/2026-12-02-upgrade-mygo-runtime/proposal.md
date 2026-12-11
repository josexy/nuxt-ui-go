# Proposal

## Why

Upgrade the runtime and bundled Go tool to the user-requested MyGo v0.11.1 release while preserving NuxtUI Go's existing component contracts. The dependency-only audit compiles but fails six top-level regressions: popup reanchoring and exit cancellation need compatibility fixes, while focus-ring scrolling and clipped accessibility bounds need corrected test expectations.

## What Changes

- Update the MyGo requirement and module checksums, retaining the current Go requirement and unrelated dependency versions unless module resolution demonstrates a necessary change.
- Preserve component-owned popup identity across anchor changes, layout changes, nested menus, exit cancellation, and reopening; retain native dismissal and focus behavior.
- Update Tabs focus-reveal tests to include the native focus ring and Table row-height tests to distinguish complete layout geometry from clipped accessibility bounds.
- Verify and document inherited behavior changes: inactive native Table selection styling and Space activation on release for native button controls. Preserve custom decorations, selection state, and callback counts.
- Replace the obsolete Handle focus signature guard with behavioral coverage of `FocusWith` and `PreventScroll`; preserve existing component `ReturnFocus` defaults and the still-reproduced IME cancellation limitation.
- Synchronize affected documentation, bilingual showcase guidance, API notes, live previews, copyable examples, and generated component skill references through their authoritative sources. Omit per-component version records from the skill so version-only upgrades do not rewrite unrelated references.
- Run focused regressions, Go lint and verification, website checks and build, and affected browser and native interactions before treating implementation as complete.
- Scope exclusions: no frozen-column API, column-virtualization rollout, Form landmark adoption, command palette replacement, new editor/Flyout features, unrelated refactoring, or publishing. Existing native state pass-through remains available; new runtime features are not enabled by default or added to option editors.

Compatibility: no nui public API removals or new public options are planned. The inherited Table selection appearance, button activation timing, and focus-reveal margin are observable behavior changes and must be explained in the changelog and relevant references.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `native-visual-feedback`: preserve popup presence and identity across runtime upgrades, include focus-ring visibility in focus reveal, and specify native button press/release feedback.
- `native-table-integration`: describe focus-dependent native selection presentation and qualify wide-table cost by the actual default configuration rather than an obsolete upstream limitation.
- `component-reference-contracts`: distinguish newly available native focus APIs from unchanged nui defaults and keep dependency behavior, limitations, and generated references synchronized.

The existing `showcase-configuration-contracts` requirements continue to govern bilingual parity, preview/copyable-code equivalence, and browser/native acceptance; this change does not alter those requirements.

## Impact

- Dependency files: `go.mod` and `go.sum`; the existing `tool` declaration continues to select the same pinned MyGo module.
- Runtime adapters: `ui/popover.go`, `ui/menu.go`, and their Select/SelectMenu/InputMenu call paths; no persistent Elements or Contexts may be introduced.
- Regression coverage: `ui/overlays_test.go`, `ui/motion_test.go`, `ui/accessibility_test.go`, `ui/table_tree_test.go`, relevant button/choice tests, and `internal/showcase/preview/components_test.go`.
- References and examples: `docs/inputs.md`, `docs/compatibility.md`, `docs/forms-data.md`, applicable performance notes, `CHANGELOG.md`, `internal/showcase/catalog.json`, `internal/showcase/api-notes.json`, and affected Gallery/native examples. Website and skill outputs must be regenerated, not edited by hand.
- Existing specifications: the wide-table scenario currently describes lack of native column virtualization as a runtime limitation. The updated runtime has an opt-in facility, so that statement must become a claim about the unchanged default configuration without introducing the deferred feature.
- Audit evidence is already recorded under `.work/mygo-v0111-audit/`: six failures with the dependency alone, three popup regressions passing under an experimental source overlay, and passing lifecycle vet and macOS cross-build. These are investigation results, not acceptance of the final implementation.
