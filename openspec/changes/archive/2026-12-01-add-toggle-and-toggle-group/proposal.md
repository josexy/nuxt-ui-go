# Proposal

## Why

Nuxt UI v4.13.0 introduced `Toggle` and `ToggleGroup` for two-state pressable buttons and single/multiple toggle button groups, whereas NuxtUI Go currently stops at v4.12.0 (73 components) and lacks dedicated toggle-button primitives. Adding `Toggle` and `ToggleGroup` closes this gap natively on MyGo (`ui.ToggleBase` and `FocusGroup`) so applications can build formatting toolbars, view switches, and filter bars with Nuxt UI styling, keyboard navigation, and accessibility semantics without hand-wiring pressed states on `Button`.

## What Changes

- Add the standalone `Toggle` component (`nui.Toggle`) with `ToggleButtonOptions` and `ComponentToggle`, preserving the existing public `ToggleOptions` type (`CheckboxOptions` / `SwitchOptions` alias in `ui/controls.go`) with **no breaking changes**.
- Add grouped toggle controls split into `nui.ToggleGroup[T comparable]` (single selection bound to `*T`, deselectable to zero value by default with optional `PreventDeselect`) and `nui.ToggleGroupMultiple[T comparable]` (multiple selection bound to `*SelectionState[T]`), sharing `ToggleGroupItem[T comparable]`, `ToggleGroupOptions`, and `ComponentToggleGroup`.
- Support Nuxt UI v4.13.x `Toggle` / `ToggleGroup` appearance and interaction semantics: inactive (`Color` / `Variant`, defaulting to `Neutral` / `Ghost`) and active (`ActiveColor` / `ActiveVariant`, defaulting to `Primary` / `Soft`) states, sizes (`XS`–`XL`), icons/avatars/loading/square/block options, `Orientation` (`Horizontal` / `Vertical`), `RovingFocus` and `Loop` keyboard navigation, `FieldGroup` corner/border integration, theme defaults, part styling, and motion-level-aware color transitions.
- Add headless `ui.NewTester` regression tests covering toggle state changes, single/multiple selection, deselection rules, roving focus and loop bounds, disabled/loading guards, RTL navigation, dynamic item reordering, and rebuild stability.
- Synchronize Gallery scenes, `internal/showcase` catalog/API notes/generated files, website demos/checks/build, documentation (`docs/`, `README.md`, `website/README.md`), and the standalone `skills/nuxt-ui-go` component references (`genskill`).
- **Non-goals**: Do not rename or alter existing `ToggleOptions`, `Checkbox`, or `Switch` APIs; do not add `ChatAttachment`, `ToastPromise`, or other v4.13+ components outside `Toggle` and `ToggleGroup`; do not upgrade `website/package.json`'s `@nuxt/ui` dependency unless required.

## Capabilities

### New Capabilities

- `toggle-controls`: Observable behavior, defaults, selection models, keyboard navigation, accessibility semantics, and styling contracts for `Toggle`, `ToggleGroup`, and `ToggleGroupMultiple`.

### Modified Capabilities

<!-- No existing main spec requirements are changing. Existing ToggleOptions (Checkbox/Switch) remains unchanged. -->

## Impact

- **Public Go API (`ui/`)**: New exported functions `Toggle`, `ToggleGroup`, `ToggleGroupMultiple`; new types `ToggleButtonOptions`, `ToggleGroupOptions`, `ToggleGroupItem[T comparable]`; new component theme constants `ComponentToggle` and `ComponentToggleGroup`. No breaking changes to existing symbols.
- **Tests (`ui/`, `internal/gallery/`, `internal/showcase/`)**: New regression tests and updated component count assertions (73 → 75).
- **Showcase, Website & Gallery**: New `toggle` and `toggle-group` entries in `internal/showcase/catalog.json`, field descriptions in `internal/showcase/api-notes.json`, showcase option validation/enum rules, regenerated `internal/showcase/field_types_gen.go` and `internal/showcase/preview/generated.go`, and Gallery scenes.
- **Documentation & Skill**: Updates to `docs/README.md`, `docs/foundations.md`, `docs/options.md`, `README.md`, `website/README.md`, `website/scripts/check-snippets.mjs`, `skills/nuxt-ui-go/SKILL.md`, and regenerated `skills/nuxt-ui-go/references/components/*.md`.
- **Dependencies**: None; builds on the existing pinned `github.com/egoist/mygo` version in `go.mod`.
