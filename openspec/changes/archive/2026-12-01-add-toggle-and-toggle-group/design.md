# Design

## Context

See `proposal.md` for motivation and scope. NuxtUI Go currently aligns with Nuxt UI v4.12.0 across 73 components on `github.com/egoist/mygo` (pinned in `go.mod`). Two repository constraints shape the design:

1. `ui/controls.go` already exports `type ToggleOptions struct` with aliases `CheckboxOptions = ToggleOptions` and `SwitchOptions = ToggleOptions`. Preserving public API compatibility forbids repurposing `ToggleOptions`.
2. `ui/button.go` already renders Nuxt UI button metrics, variants (`Solid`, `Outline`, `Soft`, `Subtle`, `Ghost`, `LinkVariant`), active color/variant substitution, icons/avatars/loading spinners, `FieldGroup` border/radius joining (`applyGroup`), and motion-level-aware surface color fades (`t.fadeColors`).
3. MyGo provides `ui.ToggleBase(c, &on)` (with `ui.RoleToggleButton`, checked/pressed accessibility state, click + Space activation, and Enter activation when not claimed by a window shortcut) and `Element.FocusGroup(ui.Horizontal | ui.Vertical)` (single Tab stop, arrow/Home/End roving focus, RTL mirroring, and automatic wrap-around).

## Goals / Non-Goals

**Goals:**
- Provide idiomatic Go APIs (`Toggle`, `ToggleGroup[T]`, `ToggleGroupMultiple[T]`) that mirror Nuxt UI v4.13.0/v4.13.1 `Toggle` and `ToggleGroup` visual and interaction semantics while following NuxtUI Go conventions (`Optional[T]`, `SelectionState[T]`, `ComponentTheme`, `Decoration`, `FieldGroup` / `FormField` inheritance).
- Reuse `Button`'s visual recipe and `CheckboxGroup`/`RadioGroup`'s boundary-key navigation pattern so behavior and appearance stay consistent across controls.
- Keep all state app-owned and synchronous with zero retained `ui.Element` or `*ui.Context` values and no background goroutines.

**Non-Goals:**
- Modifying `ToggleOptions`, `Checkbox`, `Switch`, or `Button` public signatures.
- Upgrading `website/package.json`'s `@nuxt/ui` version (`4.12.0`); the website previews compile and execute this repository's Go components via WASM.
- Adding HTML form `name`/`required` serialization attributes that only apply to browser `<form>` submissions; `FormField` integration follows existing NuxtUI Go patterns (`t.field.Size`, `t.field.Disabled`, `bindField`, `fieldActivation`).

## Decisions

### 1. Public API Naming and Signatures

- **Decision:** Keep existing `ToggleOptions` unchanged. Export:
  - `ComponentToggle Component = "toggle"` and `ComponentToggleGroup Component = "toggle-group"` in `ui/style.go`.
  - `Toggle(c *ui.Context, t Theme, value *bool, opts ToggleButtonOptions) ui.Element`
  - `ToggleGroup[T comparable](c *ui.Context, t Theme, value *T, items []ToggleGroupItem[T], opts ToggleGroupOptions) ui.Element`
  - `ToggleGroupMultiple[T comparable](c *ui.Context, t Theme, selected *SelectionState[T], items []ToggleGroupItem[T], opts ToggleGroupOptions) ui.Element`
- **Rationale:** Matches user-confirmed compatibility choice and mirrors `Select[T]` / `SelectMultiple[T]` (`SelectionState[T]`) introduced in v0.2.0.
- **Alternatives considered:**
  - Naming the component `ToggleButton`: rejected because Nuxt UI calls the component `Toggle` and `nui.Toggle` has no function name collision.
  - Renaming legacy `ToggleOptions`: rejected to avoid a breaking change for callers importing `nui.ToggleOptions`.
  - Using `*[]T` for multi-selection (like `CheckboxGroup`): rejected in favor of `*SelectionState[T]`, which is the library's current ordered-set abstraction with `Has`/`Add`/`Remove`/`Values` and avoids slice re-scanning.

### 2. Options Structs and Effective Defaults

- **`ToggleButtonOptions`** (in a new file `ui/toggle.go`):
  - `Label string` supplies visible text while preserving the planned `Toggle(c, t, value, opts)` signature.
  - Visual/content fields mirroring `ButtonOptions`: `Color`, `Variant`, `ActiveColor`, `ActiveVariant`, `Size`, `Neutral`, `Disabled`, `Loading`, `Block`, `Square`, `AccessibleLabel`, `Leading`, `Trailing`, `Avatar`, `LoadingIcon`, `LoadingTrailing`, `Animate Optional[bool]`.
  - Callback & styling: `OnChange func(bool)` and embedded `Decoration` (`UI Styles`, `Style func(Slot, ui.Element)`).
  - Effective defaults via `ComponentToggle`: inactive `Color: Neutral`, `Variant: Ghost`, `Size: MD` (inheriting `t.field.Size` when unset); active `ActiveColor: Primary`, `ActiveVariant: Soft`.
  - Allowed variants: `Solid`, `Outline`, `Soft`, `Subtle`, `Ghost`, `LinkVariant` (rejecting `None` or out-of-range variants with a panic, matching `Button`).
- **`ToggleGroupItem[T comparable]`**:
  - `Value T`, `Label string`, `AccessibleLabel string`, `Leading *ui.SVG`, `Trailing *ui.SVG`, `Avatar *AvatarOptions`, `Disabled bool`, `Loading bool`, `LoadingIcon *ui.SVG`, `LoadingTrailing bool`, `Square Optional[bool]`, `Color Color`, `Variant Variant`, `ActiveColor Color`, `ActiveVariant Variant`, `Decoration`.
- **`ToggleGroupOptions`**:
  - `Color`, `Variant`, `ActiveColor`, `ActiveVariant`, `Size`, `Orientation Orientation` (defaults to `Horizontal`), `RovingFocus Optional[bool]` (defaults to `true`), `Loop Optional[bool]` (defaults to `true`), `PreventDeselect bool` (single-select only; ignored by `ToggleGroupMultiple` and documented as single-select only in showcase/API notes), `Disabled`, `Block`, `Square`, `Animate Optional[bool]`, `Label`, `Description`, `OnChange func()`, embedded `Decoration`.
  - Effective defaults via `ComponentToggleGroup`: `Color: Neutral`, `Variant: Ghost`, `Size: MD`, `ActiveColor: Primary`, `ActiveVariant: Soft`, gap `4` DIP (scaled by `t.spacing(4)`), single-axis `Row` (horizontal) or `Column` (vertical) layout matching Nuxt UI `inline-flex` / `flex-col` with `AlignItems(ui.Stretch)` when `Block` or vertical.
- **Rationale:** Aligns directly with Nuxt UI v4.13.0 `Toggle` (`color: 'neutral'`, `variant: 'ghost'`, `activeColor: 'primary'`, `activeVariant: 'soft'`) and `ToggleGroup` (`orientation: 'horizontal'`, `rovingFocus: true`, `loop: true`), while using `Optional[bool]` wherever the default is `true` or tri-state inheritance is needed.

### 3. Shared Button Presentation on `ui.ToggleBase`

- **Decision:** Extract a shared internal button-rendering helper from `ui/button.go` (or parameterize the base element factory) so `Button` builds on `ui.ButtonBase(c)` and `Toggle` builds on `ui.ToggleBase(c, value)` while sharing metrics, variant/color resolution, focus ring, color transitions, icon/avatar/loading content, and `applyGroup` corner joining.
- **Details:**
  - `Toggle` passes `ComponentToggle` to `resolve(...)` so `Theme.WithComponent(ComponentToggle, ...)` works independently of `ComponentButton`.
  - When `*value` is `true`, resolve active color/variant (`opts.ActiveColor` else `Primary`, `opts.ActiveVariant` else `Soft`) over the inactive defaults so explicit `ActiveColor`/`ActiveVariant` always win.
  - Because `ui.ToggleBase` manages the `RoleToggleButton` and `checked` state natively, do **not** call `e.Selected(...)` on `Toggle` (MyGo's `Selected` paints accent colors that conflict with Nuxt UI variants).
  - Attach `bindField` / `fieldActivation` on standalone `Toggle` (when not inside a `ToggleGroup`) so clicking an enclosing `FormField` label focuses and toggles it consistently with `Checkbox` and `Switch`.
  - `Toggle` fires `opts.OnChange(*value)` via `e.OnChange(...)` only when MyGo reports a user-driven value change.

### 4. ToggleGroup Selection, Identity, and Keyboard Navigation

- **Decision:** Implement `ToggleGroup` and `ToggleGroupMultiple` over a shared internal `toggleGroup` helper:
  - Validate non-nil state pointer (`*T` or `*SelectionState[T]`), reflexive and unique `item.Value` keys (panicking with `nui:` message on violation), and valid `Orientation` via `vertical(opts.Orientation)`.
  - Key each child with `c.Key(toggleGroupKey[T]{item.Value})` so focus and animations survive slice reordering or label edits.
  - Render each item using the internal toggle builder with a local `pressed := isSelected(item.Value)` bool bound to `ui.ToggleBase`:
    - In single-select mode: if `item.Changed()` fires, when `pressed` is true set `*value = item.Value`; when `pressed` is false and `!opts.PreventDeselect`, set `*value = zero`; when `pressed` is false and `opts.PreventDeselect` is true, leave `*value` unchanged and suppress `e.SetChanged()`.
    - In multi-select mode: if `item.Changed()` fires, call `selected.Add(item.Value)` when `pressed` is true or `selected.Remove(item.Value)` when `pressed` is false, and call `e.SetChanged()` only when the selection actually changed.
  - Apply `e.Role(ui.RoleGroup)` on the root container.
  - When `valueOr(opts.RovingFocus, true)` is true, attach `e.FocusGroup(choiceOrientation(opts.Orientation == Horizontal))` and reuse `choiceBoundaryKeys` (from `ui/controls.go`) with `valueOr(opts.Loop, true)` to clamp boundary arrows when `Loop: Set(false)`. When `RovingFocus: Set(false)`, omit `FocusGroup` so items remain normal Tab stops.
  - Propagate group `Decoration` to items with `Root` scoped to the group container, `Item` applied to each toggle button root, and `Label`/`Leading`/`Trailing` forwarded to each toggle button's parts (with per-item `item.Decoration` overriding group `Decoration`), matching `CheckboxGroup`'s established slot precedence.

### 5. Upstream Parity vs. Native Extensions and Limits

- **Upstream reference:** Nuxt UI `v4.13.0` / `v4.13.1` (`Toggle`, `ToggleGroup`, built on Reka UI `Toggle` / `ToggleGroup`).
- **Native Go adaptations:**
  - `Toggle` uses `ToggleButtonOptions` instead of `ToggleOptions` (preserving legacy `Checkbox`/`Switch` compatibility).
  - `ToggleGroup` is split into typed generic `ToggleGroup[T]` and `ToggleGroupMultiple[T]` rather than a runtime `type: "single" | "multiple"` string prop.
  - `PreventDeselect` on `ToggleGroupOptions` is a native extension matching `CalendarOptions.PreventDeselect`.
  - On MyGo, `ToggleBase` uses `flagToggle`, so Space always activates the focused toggle and Enter activates it unless claimed by an enclosing window/form Enter shortcut.
  - Screen reader announcements for `RoleToggleButton` and `RoleGroup` are verified headlessly via `ui.NewTester`; physical screen reader output (NVDA/Narrator/VoiceOver/Orca) remains unverified, consistent with `docs/compatibility.md`.

### 6. Showcase, Website, Gallery, and Skill Integration

- Add `ToggleButtonOptions`, `ToggleGroupOptions`, and `ToggleGroupItem` support in `internal/showcase/fields.go` (`enumNames` allowing `Button` variants for `Variant` / `ActiveVariant`; component-scoped hint marking `PreventDeselect` as single-select only when relevant), and icon-only `AccessibleLabel` validation in `internal/showcase/configuration.go` (matching `Button`).
- Add `toggle` and `toggle-group` entries under `"foundations"` in `internal/showcase/catalog.json` and bilingual field notes in `internal/showcase/api-notes.json`.
- Add Gallery pages for `toggle` and `toggle-group` in `internal/gallery/pages_foundations.go`.
- Regenerate `internal/showcase/field_types_gen.go`, `internal/showcase/preview/generated.go`, website artifacts (`pnpm --dir website prepare:site`), and `skills/nuxt-ui-go/references/components/*.md` (`go run ./internal/cmd/genskill`).

## Risks / Trade-offs

- **[Button helper refactor could subtly affect `Button` focus/hover/slot callbacks]** → Keep `Button`'s exact `Style func(root, label, leading, trailing ui.Element)` signature and run all existing `Button` and `foundations_test.go` / `rendering_test.go` / `motion_test.go` regressions untouched.
- **[Single-select `ToggleGroup` zero-value deselection when `T` has a legitimate zero value such as `int(0)`]** → Document clearly in Go doc comments, `docs/foundations.md`, and `docs/options.md` that deselection writes the zero value of `T` (so apps with a meaningful zero item should use non-zero keys such as 1-based enums/strings or enable `PreventDeselect: true`).
- **[`PreventDeselect: true` with `ui.ToggleBase` flipping a local bool before handler runs]** → Because `ToggleGroup` binds a per-item local bool computed from `*value == item.Value` on each build, ignoring the false transition when `PreventDeselect` is true keeps `*value` intact and renders the item pressed again on the immediate rebuild without firing `OnChange`. Verify this exact frame sequence with `ui.NewTester`.
- **[Hardcoded component count `73` in tests and docs]** → Update every count reference (`73` → `75`) in `internal/showcase/catalog_test.go`, `website/scripts/check-snippets.mjs`, `docs/README.md`, `README.md`, `website/README.md`, and `skills/nuxt-ui-go/SKILL.md`.
