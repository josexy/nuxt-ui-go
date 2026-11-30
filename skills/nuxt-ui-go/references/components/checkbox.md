<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Checkbox

Toggle a single option, including an optional indeterminate (tri-state) mode.

- Category: Inputs and selection
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Checkbox`, `CheckboxTri`
- Types: `CheckboxOptions`, `CheckboxTriOptions`
- Theme key: `nui.ComponentCheckbox` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Checkbox` binds a `*bool`; use `CheckboxTri` with `CheckState` for unchecked, checked, and indeterminate states. Customize icons via `CheckedIcon` and `IndeterminateIcon`; when the indicator is hidden, an explicit `CheckedIcon` sits above the label.

## Things to know

- Keep selection state outside the view function; parent-child checkbox sync is handled by your app.
- `Loading` is retained from the options shared with `Switch` and does not apply to `Checkbox`.
- `ChoiceTable` is a Go-native extension; submission validation belongs to `FormState`.

## API

```go
func Checkbox(c *ui.Context, t Theme, value *bool, o CheckboxOptions) ui.Element

func CheckboxTri(c *ui.Context, t Theme, value *CheckState, o CheckboxTriOptions) ui.Element
```

### CheckboxOptions

```go
type CheckboxOptions = ToggleOptions
```

### CheckboxTriOptions

```go
type CheckboxTriOptions struct {
	CheckboxOptions
	// IndeterminateIcon replaces the minus in a visible mixed-state indicator.
	IndeterminateIcon *ui.SVG
	OnStateChange     func(CheckState)
}
```

### Related types

```go
type CheckState uint8

const (
	Unchecked CheckState = iota
	Checked
	Indeterminate
)
```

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

Option values must be unique; labels can repeat. Selected values missing from the options are kept until your app removes them, and RadioGroup never resets a missing value to the first item. For a tri-state checkbox, use CheckboxTri.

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

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › CheckboxTri

CheckboxTri uses a CheckState: Unchecked, Checked, or Indeterminate (reported as Mixed). The first activation goes to Checked, and later ones toggle Checked and Unchecked. `IndeterminateIcon` defaults to a minus sign. `OnChange` reports whether it is checked and `OnStateChange` the full state. Your app computes parent-child relationships.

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
	Value                 bool
	Mixed                 nui.CheckState
	Changes, MixedChanges int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.FormField(c.Key("field"), t, nui.FormFieldOptions{Label: "Notification permission", Help: "Applies to this workspace"}, func(field nui.Theme) {
		nui.Checkbox(c.Key("toggle"), field, &s.Value, nui.CheckboxOptions{Label: "Enable notifications", Description: "Updates are saved locally in this example.", Variant: nui.ChoiceList, Indicator: nui.IndicatorStart, OnChange: func(bool) { s.Changes++ }})
	})
	ui.Textf(c, "Enabled: %t", s.Value)
	nui.CheckboxTri(c.Key("tri"), t, &s.Mixed, nui.CheckboxTriOptions{CheckboxOptions: nui.CheckboxOptions{Label: "Mixed selection", Variant: nui.ChoiceList, Indicator: nui.IndicatorStart}, OnStateChange: func(nui.CheckState) { s.MixedChanges++ }})
	nui.Button(c.Key("reset-mixed"), t, "Reset mixed state", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Mixed = nui.Indeterminate })
	ui.Textf(c, "Changes: %d / %d", s.Changes, s.MixedChanges)
}

func main() {
	s := &example{}

	s.Mixed = nui.Indeterminate
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Checkbox · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
