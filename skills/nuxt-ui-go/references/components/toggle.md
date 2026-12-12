<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Toggle

A pressable button that toggles a boolean value.

- Category: Themes and basic components
- Functions: `Toggle`
- Types: `ToggleButtonOptions`
- Theme key: `nui.ComponentToggle` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind a `*ui.Signal[bool]` from the app model with `nui.Toggle`, and give it `ToggleButtonOptions` or a function returning them, which the toggle follows. Inactive toggles default to Neutral/Ghost and pressed toggles use Primary/Soft.

## Things to know

- `ToggleButtonOptions` is separate from `ToggleOptions` (used by Checkbox and Switch).
- Empty `Label` requires `AccessibleLabel`. The app's writes to the signal do not call `OnChange`.
- No read-only mode; use `Disabled`. Enter activates unless claimed by a window or form shortcut.
- Clicking the associated `FormField` label switches an enabled Toggle.

## API

```go
// Toggle binds value to a button that stays pressed while value holds true,
// and that assistive technology knows as a toggle button. A click, Space or
// Enter turns it over; OnChange hears those, not the app's writes. It is
// Neutral and Ghost while off and Primary and Soft while on, at MD size; an
// icon-only toggle needs AccessibleLabel. props are ToggleButtonOptions or
// a function giving them, which the toggle follows.
func Toggle[P ToggleProps](t Theme, value *ui.Signal[bool], props P) ui.Element
```

### ToggleButtonOptions

```go
// ToggleButtonOptions configures a pressable two-state button. ToggleOptions
// remains the existing options type for Checkbox and Switch.
type ToggleButtonOptions struct {
	Label, AccessibleLabel string
	Color                  Color
	Variant                Variant
	ActiveColor            Color
	ActiveVariant          Variant
	Size                   Size
	// Neutral selects the inactive neutral palette; Color: Neutral is preferred.
	Neutral, Disabled, Loading, Block, Square bool
	Leading, Trailing                         *ui.SVG
	Avatar                                    *AvatarOptions
	LoadingIcon                               *ui.SVG
	LoadingTrailing                           bool
	Animate                                   Optional[bool]
	// OnChange runs once for each press of the user's, with the new value.
	// The app's writes to the value run nothing.
	OnChange func(bool)
	Decoration
}
```

### Related types

```go
// ToggleProps is what Toggle takes for its options: options set once, or a
// function giving them.
type ToggleProps interface {
	ToggleButtonOptions | func() ToggleButtonOptions
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Toggle and ToggleGroup

`Toggle` binds a `*ui.Signal[bool]` and takes `ToggleButtonOptions` (separate from the legacy `ToggleOptions` alias behind `CheckboxOptions` and `SwitchOptions`), or a function returning them, which it follows in place. `ToggleGroup` binds a `*ui.Signal[T]` and `ToggleGroupMultiple` a `*SelectionState[T]`, an ordered selection (see [reactive items and selection](select.md)). Keep the bound state in your app model; icon-only toggles require `AccessibleLabel`.

```go
// The app model holds Favorite *ui.Signal[bool], Alignment *ui.Signal[string]
// and Filters *nui.SelectionState[string], made with ui.NewSignal and
// nui.NewSelection.
nui.Toggle(theme, app.Favorite, nui.ToggleButtonOptions{
    Label: "Favorite", Leading: lucide.Heart(),
})

items := []nui.ToggleGroupItem[string]{
    {Value: "left", Label: "Left"},
    {Value: "center", Label: "Center"},
    {Value: "right", Label: "Right"},
}
nui.ToggleGroup(theme, app.Alignment, items, nui.ToggleGroupOptions{})
nui.ToggleGroupMultiple(theme, app.Filters, items, nui.ToggleGroupOptions{})
```

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

In `ToggleGroup`, activating the active item sets the value to the zero value of `T` (**use nonzero keys** when empty is a distinct state). `PreventDeselect: true` keeps it selected and is ignored by `ToggleGroupMultiple`, which adds keys in the order the user presses them. The items are a slice, or a function, signal or memo giving one. Each `Value` must be unique and satisfy `v == v`. This excludes NaN even inside a struct or array. Stable keys preserve focus and pressed state when items move or change labels.

Groups default to `Horizontal` with a 4 DIP gap (`Orientation: nui.Vertical` stacks them). With `RovingFocus` enabled (the default), each group is one Tab stop. Tab first focuses the first available toggle, even when another is selected. Returning to the group restores the last focused toggle if still available. Arrows and Home/End move focus without selecting, skipping disabled and loading items. Horizontal arrows mirror in RTL. `Loop` defaults to `true`.

Click, Space release, or unclaimed Enter key down activates a toggle and runs `OnChange`, and any `.OnChange` on the returned element, once per user change (never for the app's writes to the signal or the selection). Holding Space shows pressed feedback without repeated activation. Disabling or loading during the hold cancels activation. There is no read-only mode. Use `Disabled`.

In groups, `Root` styles the container, `Item` styles each button, and `Label`, `Leading`, and `Trailing` style its parts. Per-item visual options override group settings, and an item's `Slots` (`Root`, `Label`, `Leading`, `Trailing`) go over the group's; item `Square` inherits unless set.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Pressed *ui.Signal[bool]
	Changes *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Toggle(theme, app.Pressed, nui.ToggleButtonOptions{Label: "Favorite", AccessibleLabel: "Favorite", OnChange: func(bool) { app.Changes.Set(app.Changes.Peek() + 1) }})
	ui.Textf("Pressed: %t · Changes: %d", app.Pressed, app.Changes)
}

func main() {
	app := &model{}
	app.Pressed = ui.NewSignal(false)
	app.Changes = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Toggle · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
