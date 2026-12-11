# toggle-controls Specification

## Purpose

Define the observable behavior, effective defaults, selection models, keyboard navigation, accessibility semantics, and styling contracts for the standalone `Toggle` button and grouped `ToggleGroup` / `ToggleGroupMultiple` controls.

## ADDED Requirements

### Requirement: Standalone Toggle manages a two-state pressable button

`Toggle` SHALL bind a persistent `*bool` value that flips on click, Space, or Enter while focused and exposes a toggle-button accessibility role and pressed state. Passing a nil `*bool` or an empty label without `AccessibleLabel` SHALL panic.

#### Scenario: Clicking or activating Toggle flips the bound value once

- **WHEN** an enabled, non-loading `Toggle` bound to `false` is clicked or activated with Space or Enter
- **THEN** the bound `*bool` becomes `true`, the returned element reports a change, and `OnChange` (if set) runs once with `true`
- **AND** activating it again flips the bound `*bool` back to `false` and invokes `OnChange` once with `false`
- **AND** subsequent rebuilds without user input do not invoke `OnChange`

#### Scenario: Programmatic updates do not trigger OnChange

- **WHEN** application code changes the bound `*bool` before a build
- **THEN** `Toggle` renders the updated pressed state and accessibility state
- **AND** `OnChange` is not invoked

#### Scenario: Disabled or loading Toggle blocks interaction

- **WHEN** `Toggle` is disabled directly, inherits disabled state from an enclosing `FormField` or `FieldGroup` or disabled parent, or has `Loading: true`
- **THEN** mouse clicks and keyboard activation do not change the bound `*bool` and do not invoke `OnChange`
- **AND** when `Loading: true`, a loading indicator is shown (with spin motion obeying the active motion level)

#### Scenario: Missing required inputs panic

- **WHEN** `Toggle` is called with a nil `*bool` pointer, or with an empty label and empty `AccessibleLabel`
- **THEN** `Toggle` panics with a descriptive `nui:` error message

### Requirement: Toggle distinguishes inactive and active appearance with theme precedence

`Toggle` SHALL resolve unpressed appearance from `ComponentToggle` defaults (`Neutral`, `Ghost`, `MD`) overridden by `ToggleButtonOptions` and parent field size, and pressed appearance from `ActiveColor` (default `Primary`) and `ActiveVariant` (default `Soft`). `Toggle` SHALL accept the same variants as `Button` and preserve existing `ToggleOptions` compatibility.

#### Scenario: Unset options use Nuxt UI Toggle defaults

- **WHEN** `Toggle` is built with zero `ToggleButtonOptions`
- **THEN** its unpressed state uses `Neutral` / `Ghost` at `MD` size
- **AND** its pressed state uses `Primary` / `Soft` at `MD` size

#### Scenario: Explicit active color, variant, accessories, and FieldGroup joining apply

- **WHEN** `Toggle` sets `Color`, `Variant`, `ActiveColor`, `ActiveVariant`, icons/avatar, `Square`, `Block`, `UI`, or `Style`, or is placed in a `FieldGroup`
- **THEN** unpressed and pressed surfaces use their respective resolved colors and variants with motion-level-aware color transitions (unless `Animate: Set(false)`)
- **AND** invalid variants such as `None` panic, while `FieldGroup` joins adjacent corners and borders

#### Scenario: Existing ToggleOptions compatibility is preserved

- **WHEN** existing code uses `Checkbox`, `Switch`, `CheckboxOptions`, `SwitchOptions`, or `ToggleOptions`
- **THEN** those types and behaviors remain unchanged and unaffected by `Toggle` and `ToggleButtonOptions`

### Requirement: ToggleGroup provides single-selection toggle groups

`ToggleGroup[T comparable]` SHALL bind a persistent `*T` value and a slice of `ToggleGroupItem[T]` keyed by unique, reflexive `Value`s. Activating the selected item SHALL clear `*value` to the zero value of `T` unless `PreventDeselect` is true. Invalid state pointers, duplicate or NaN values, or icon-only items without `AccessibleLabel` SHALL panic.

#### Scenario: Single selection switches and deselects by default

- **WHEN** `ToggleGroup` is bound to `"left"` and the user activates item `"center"`
- **THEN** `*value` becomes `"center"`, only `"center"` is pressed, and `OnChange` runs once
- **WHEN** the user activates `"center"` again while `PreventDeselect` is false
- **THEN** `*value` becomes `""` (the zero value of `T`), no item is pressed, and `OnChange` runs once

#### Scenario: PreventDeselect keeps the active item selected

- **WHEN** `ToggleGroup` has `PreventDeselect: true`, `*value` is `"left"`, and the user activates `"left"`
- **THEN** `*value` remains `"left"` and `OnChange` is not invoked

#### Scenario: Reordering items preserves selection and focus identity

- **WHEN** the item slice is reordered between builds while an item is focused and selected
- **THEN** the same business `Value` remains selected and focused without triggering `OnChange`

### Requirement: ToggleGroupMultiple provides multi-selection toggle groups

`ToggleGroupMultiple[T comparable]` SHALL bind a persistent `*SelectionState[T]` and toggle each enabled item's membership independently on user activation. Programmatic mutations to `SelectionState[T]` SHALL NOT invoke `OnChange`, and invalid state pointers or item definitions SHALL panic.

#### Scenario: Multiple items toggle independently

- **WHEN** `ToggleGroupMultiple` starts with `{"bold"}` and the user activates `"italic"`
- **THEN** `SelectionState` contains `"bold"` and `"italic"`, both buttons are pressed, and `OnChange` runs once
- **WHEN** the user activates `"bold"`
- **THEN** `"bold"` is removed, `"italic"` remains pressed, and `OnChange` runs once

#### Scenario: Programmatic SelectionState changes do not fire OnChange

- **WHEN** application code calls `Add`, `Remove`, `Set`, or `Clear` on `SelectionState[T]` before a build
- **THEN** pressed button states update to match the selection without invoking `OnChange`

### Requirement: ToggleGroup supports orientation, keyboard navigation, disabled state, and styling

`ToggleGroup` and `ToggleGroupMultiple` SHALL support `Orientation` (default `Horizontal`), `RovingFocus` (`Optional[bool]`, default `true`), `Loop` (`Optional[bool]`, default `true`), group and item `Disabled` states, and `ComponentToggleGroup` theme/part styling with per-item overrides taking precedence over group options.

#### Scenario: Roving focus and loop navigation follow orientation and writing direction

- **WHEN** `RovingFocus` is unset or `Set(true)` and `Loop` is unset or `Set(true)` on a horizontal group
- **THEN** the group is a single Tab stop, Left/Right arrows move focus between enabled items (mirrored in RTL), Home/End jump to the first/last enabled item, and moving past either end wraps around
- **AND** arrow navigation moves focus without automatically toggling item selection

#### Scenario: Explicit Loop false stops arrow navigation at boundaries

- **WHEN** `Loop` is `Set(false)` and focus is on the first or last enabled item
- **THEN** pressing the backward arrow on the first item or forward arrow on the last item keeps focus on that boundary item

#### Scenario: Explicit RovingFocus false restores normal Tab order

- **WHEN** `RovingFocus` is `Set(false)`
- **THEN** each enabled toggle item participates in sequential Tab navigation rather than collapsing to a single roving focus group

#### Scenario: Vertical orientation uses Up and Down arrows

- **WHEN** `Orientation` is `Vertical`
- **THEN** items lay out vertically and Up/Down arrows navigate between enabled items when roving focus is enabled

#### Scenario: Group-level and item-level disabled states are respected

- **WHEN** a single item has `Disabled: true`
- **THEN** that item ignores activation and is skipped during keyboard navigation while sibling enabled items continue working
- **WHEN** the group has `Disabled: true` or inherits disabled state from a parent container
- **THEN** all items are disabled and no selection change or `OnChange` callback occurs

#### Scenario: Part styling follows theme, group, and item precedence

- **WHEN** `ComponentToggleGroup` defaults, `ToggleGroupOptions.Decoration` (`Root`, `Item`, `Label`, `Leading`, `Trailing`), and per-item `Decoration` or visual options are set
- **THEN** `Root` styles the group container, `Item` styles each toggle root, part styles forward to item slots, and per-item overrides win over group options

### Requirement: Documentation, showcase, Gallery, and skill references stay synchronized

Adding `Toggle` and `ToggleGroup` SHALL include synchronized bilingual English and Simplified Chinese descriptions, option notes, live website demos with valid copyable Go examples, Gallery scenes, documentation updates, and regenerated `skills/nuxt-ui-go` component references.

#### Scenario: Showcase configuration covers all Toggle and ToggleGroup options

- **WHEN** showcase regression tests and website checks run
- **THEN** `toggle` and `toggle-group` entries validate all enum and optional values, reject icon-only previews missing `AccessibleLabel` during normalization, generate compiling Go examples, and render without panics or layout overflow
