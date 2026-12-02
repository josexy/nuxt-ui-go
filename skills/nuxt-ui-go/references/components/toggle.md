<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Toggle

A pressable button that toggles a boolean value.

- Category: Themes and basic components
- Functions: `Toggle`
- Types: `ToggleButtonOptions`
- Theme key: `nui.ComponentToggle` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Inactive toggles default to Neutral/Ghost and pressed toggles use Primary/Soft.

## Things to know

- `ToggleButtonOptions` is separate from `ToggleOptions` (used by Checkbox and Switch).
- Empty `Label` requires `AccessibleLabel`. Programmatic updates do not call `OnChange`.
- No read-only mode; use `Disabled`. Enter activates unless claimed by a window or form shortcut.

## API

```go
// Toggle binds a persistent bool to a button with pressed accessibility state.
// Defaults are Neutral/Ghost when off and Primary/Soft when on, at MD size.
// Click, Space and unclaimed Enter toggle it; programmatic edits do not call
// OnChange. Icon-only toggles require AccessibleLabel.
func Toggle(c *ui.Context, t Theme, value *bool, opts ToggleButtonOptions) ui.Element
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
	OnChange                                  func(bool)
	Decoration
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Toggle and ToggleGroup

`Toggle` binds a `*bool` using `ToggleButtonOptions` (separate from the legacy `ToggleOptions` alias behind `CheckboxOptions` and `SwitchOptions`). `ToggleGroup` binds a single `*T` and `ToggleGroupMultiple` binds `*SelectionState[T]`. Keep the bound state in your app model; icon-only toggles require `AccessibleLabel`.

```go
nui.Toggle(c.Key("favorite"), theme, &app.Favorite, nui.ToggleButtonOptions{
    Label: "Favorite", Leading: lucide.Heart(),
})

items := []nui.ToggleGroupItem[string]{
    {Value: "left", Label: "Left"},
    {Value: "center", Label: "Center"},
    {Value: "right", Label: "Right"},
}
nui.ToggleGroup(c.Key("alignment"), theme, &app.Alignment, items, nui.ToggleGroupOptions{})
nui.ToggleGroupMultiple(c.Key("filters"), theme, &app.Filters, items, nui.ToggleGroupOptions{})
```

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

In `ToggleGroup`, activating the active item clears `*value` to the zero value of `T` (**use nonzero keys** when empty is a distinct state). `PreventDeselect: true` keeps it selected and is ignored by `ToggleGroupMultiple`. Every item needs a unique, reflexive `Value` so selection and focus survive reordering.

Groups default to `Horizontal` with a 4 DIP gap (`Orientation: nui.Vertical` stacks them) and act as one Tab stop (`RovingFocus` and `Loop` default to `true`). Arrows and Home/End move focus without selecting, skipping disabled and loading items; horizontal arrows mirror in RTL. Click, Space release, or unclaimed Enter key down activates a toggle and runs `OnChange` once per user change (never for programmatic edits). Holding Space shows pressed feedback without repeated activation; disabling or loading during the hold cancels it. There is no read-only mode; use `Disabled`.

In groups, `Root` styles the container, `Item` styles each button, and `Label`, `Leading`, and `Trailing` style its parts. Per-item visual options and `Decoration` override group settings; item `Square` inherits unless set.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Pressed bool
	Changes int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Toggle(c.Key("toggle"), t, &s.Pressed, nui.ToggleButtonOptions{Label: "Favorite", AccessibleLabel: "Favorite", OnChange: func(bool) { s.Changes++ }})
	ui.Textf(c, "Pressed: %t · Changes: %d", s.Pressed, s.Changes)
}

func main() {
	s := &example{}

	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Toggle · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
