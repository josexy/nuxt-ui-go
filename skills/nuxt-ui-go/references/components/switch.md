<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Switch

Toggle a setting on or off with a switch.

- Category: Inputs and selection
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Switch`
- Types: `SwitchOptions`
- Theme key: `nui.ComponentSwitch` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Switch` binds a non-nil `*bool`, with optional `CheckedIcon` and `UncheckedIcon` for each state. `Loading` displays a spinner and blocks toggling without changing the value when loading finishes.

## Things to know

- Keep switch state outside the view function. `Variant` and `Indicator` are Go-native extensions.
- Under reduced motion the thumb snaps immediately while the loader keeps spinning; turning animations off stops everything.
- `FormField` provides the required marker, while form validators enforce submission rules.

## API

```go
func Switch(c *ui.Context, t Theme, value *bool, o SwitchOptions) ui.Element
```

### SwitchOptions

```go
type SwitchOptions = ToggleOptions
```

### Related types

```go
type ToggleOptions struct {
	Label, Description, ErrorMessage        string
	Disabled, Invalid                       bool
	Color                                   Color
	Size                                    Size
	Loading                                 bool
	LoadingIcon, CheckedIcon, UncheckedIcon *ui.SVG
	Variant                                 ChoiceVariant
	Indicator                               IndicatorPlacement
	Highlight                               bool
	OnChange                                func(bool)
	Decoration
	// contains filtered or unexported fields
}
```

```go
type ChoiceVariant uint8

const (
	ChoiceList ChoiceVariant = iota
	ChoiceCard
	ChoiceTable
)
```

```go
type IndicatorPlacement uint8

const (
	IndicatorStart IndicatorPlacement = iota
	IndicatorEnd
	IndicatorHidden
)
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### Checkbox, CheckboxGroup, RadioGroup, and Switch

##### Choose a binding type

| Component | Bound value | Use for |
| --- | --- | --- |
| Checkbox / Switch | Non-nil `*bool` | A single on/off state |
| CheckboxGroup | Non-nil `*[]T`, T comparable | Several selectable items; nil means none |
| RadioGroup | Non-nil `*T` | Mutually exclusive items; for "none", use Optional[T] or an explicit option |

Option values must be unique; labels can repeat. Selected values missing from the options are kept until your app removes them, and RadioGroup never resets a missing value to the first item. For a tri-state checkbox, use [CheckboxTri](checkbox.md).

##### Options and keyboard

Checkbox and Switch share ToggleOptions (CheckboxOptions and SwitchOptions are aliases): Label, Description, ErrorMessage, Disabled, Invalid, Color, Size, OnChange, and Decoration. Loading, LoadingIcon, and UncheckedIcon apply only to Switch; a loading Switch cannot be toggled. The groups use ChoiceGroupOptions, which adds Horizontal, Loop, Max (CheckboxGroup only), and a parameterless OnChange.

| Option | Values |
| --- | --- |
| Variant | ChoiceList, ChoiceCard, or ChoiceTable. A selected card is tinted, so it stays visible with the indicator hidden |
| Indicator | IndicatorStart, IndicatorEnd, or IndicatorHidden |
| Highlight | Emphasizes the border or indicator, even when unchecked |
| CheckedIcon / Option.Icon | Replaces the check mark; with the indicator hidden, an explicit icon shows above the label |

ChoiceTable on a single Checkbox and Variant/Indicator on Switch are native extensions; on the groups they match Nuxt UI.

Checkbox and Switch toggle on click or Space. Each group is one Tab stop: Left/Right (horizontal) or Up/Down (vertical) move between items, Home and End go to the ends, and disabled items are skipped. In CheckboxGroup the arrows only move focus and Space toggles; in RadioGroup moving also selects. Loop defaults to false for checkbox groups and true for radio groups. At CheckboxGroup's Max, unchecked items stay focusable but refuse to be checked.

OnChange runs once per toggle. At Full motion the Switch thumb slides over 200 ms while the track fades; under reduced motion only the track fades.

| Component | Parts |
| --- | --- |
| Checkbox | Root, Indicator, Leading, Label, Description |
| Switch | Root, Indicator, Thumb, Label, Description |
| CheckboxGroup | Root and Item style the group and rows; other parts and Style pass to each Checkbox |
| RadioGroup | Root, Item, Indicator, Leading (the icon in hidden mode), Label, Description |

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
	Value   bool
	Changes int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.FormField(c.Key("field"), t, nui.FormFieldOptions{Label: "Sync policy", Help: "Applies to this workspace"}, func(field nui.Theme) {
		nui.Switch(c.Key("toggle"), field, &s.Value, nui.SwitchOptions{Label: "Enable notifications", Description: "Updates are saved locally in this example.", OnChange: func(bool) { s.Changes++ }})
	})
	ui.Textf(c, "Enabled: %t", s.Value)
	ui.Textf(c, "Changes: %d", s.Changes)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Switch · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
