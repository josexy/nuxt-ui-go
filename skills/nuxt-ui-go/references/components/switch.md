<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Switch

Toggle a setting on or off with a switch.

- Category: Inputs and selection
- Functions: `Switch`
- Types: `SwitchOptions`
- Theme key: `nui.ComponentSwitch` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Switch` binds a non-nil `*ui.Signal[bool]`, with optional `CheckedIcon` and `UncheckedIcon` for each state. `Loading` displays a spinner and blocks toggling without changing the value when loading finishes.

## Things to know

- Keep switch state outside the view function. `Variant` and `Indicator` are Go-native extensions.
- Under reduced motion the thumb snaps immediately while the loader keeps spinning; turning animations off stops everything.
- `FormField` provides the required marker, while form validators enforce submission rules.
- Bind a `*ui.Signal[bool]`. Appearance changes keep the mounted control.

## API

```go
func Switch[P SwitchProps](t Theme, value *ui.Signal[bool], props P) ui.Element
```

### SwitchOptions

```go
type SwitchOptions = ToggleOptions
```

### Related types

```go
type SwitchProps interface {
	ToggleOptions | func() ToggleOptions
}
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
| Checkbox / Switch | Non-nil `*ui.Signal[bool]` | A single on/off state |
| CheckboxGroup | Non-nil `*ui.Set[T]`, T comparable | Several selectable items; an empty set means none |
| RadioGroup | Non-nil `*ui.Signal[T]` | Mutually exclusive items; for "none", use Optional[T] or an explicit option |

Options are slices, signals or getters of immutable snapshots. Their unique, reflexive Value is the stable row identity, so label, icon and order edits preserve focus. Option values must be unique; labels can repeat. Selected values missing from the options are kept until your app removes them, and RadioGroup never resets a missing value to the first item. For a tri-state checkbox, use [CheckboxTri](checkbox.md).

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

OnChange runs once per effective user toggle; application signal/set assignments and presentation changes remain silent. At Full motion the Switch thumb slides while the track fades using the theme transition; under reduced motion only the track fades. Off settles immediately. Exact legacy timing is not preserved.

| Component | Parts |
| --- | --- |
| Checkbox | Root, Indicator, Leading, Label, Description |
| Switch | Root, Indicator, Thumb, Label, Description |
| CheckboxGroup | Root and Item style the group and rows; other slots style each Checkbox |
| RadioGroup | Root, Item, Indicator, Leading (the icon in hidden mode), Label, Description |

### Migrating to the run-once API

#### Components › Choice controls and sliders (excerpt)

Checkbox and Switch take `*ui.Signal[bool]`; RadioGroup takes `*ui.Signal[T]`; CheckboxGroup takes `*ui.Set[T]`. Pass immutable option slices, signals or getters. The option's Value keeps each mounted row stable. Program assignments never invoke a component callback.

Slider takes `*ui.Signal[float64]`. Presentation changes preserve its focus and current value. It renders an out-of-range assignment at the nearest endpoint without rewriting app state; clamp application values yourself if needed. User edits clamp and snap. The value tooltip follows native placement/timing beside the slider. With Slots, Indicator styles the track and Thumb styles its own fill/border; set both colors explicitly when they should match. Full Switch motion uses the theme transition, Reduced snaps its thumb while fading the track, and Off settles without interpolation.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value   *ui.Signal[bool]
	Changes *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	icon := func(svg *ui.SVG) *ui.SVG {
		return nil
	}
	nui.FormField(theme, nui.FormFieldOptions{Label: "Notification policy", Help: "Applies to this workspace"}, func(inner nui.Theme) {
		nui.Switch(inner, app.Value, nui.SwitchOptions{Label: "Enable notifications", Description: "Updates are saved locally in this example.", CheckedIcon: icon(lucide.Check()), UncheckedIcon: icon(lucide.X()), LoadingIcon: icon(lucide.RefreshCw()), OnChange: func(bool) { app.Changes.Set(app.Changes.Peek() + 1) }})
	})
	ui.Textf("Enabled: %t", app.Value)
	ui.Textf("Changes: %d", app.Changes)
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal(false)
	app.Changes = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Switch · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
