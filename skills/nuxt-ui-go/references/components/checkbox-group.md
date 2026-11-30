<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# CheckboxGroup

Select multiple items from a visible group of options.

- Category: Inputs and selection
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `CheckboxGroup`
- Types: `CheckboxGroupOptions`
- Theme key: `nui.ComponentCheckboxGroup` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`CheckboxGroup` binds a `*[]T`, appending checked values and removing unchecked ones. `Option.Value` must be unique (labels may repeat); use `FormField.Label` for a group heading.

## Things to know

- Unset `Max` allows unlimited selections; `nui.Set(0)` blocks new ones. Items stay focusable at the limit and selected items can still be unchecked.
- `Loop` is an `Optional[bool]` defaulting to `false`. `Option.Build` is not used by choice groups.

## API

```go
func CheckboxGroup[T comparable](c *ui.Context, t Theme, selected *[]T, options []Option[T], o CheckboxGroupOptions) ui.Element
```

### CheckboxGroupOptions

```go
type CheckboxGroupOptions = ChoiceGroupOptions
```

### Related types

```go
// Option identity is independent of its label. Build is an optional synchronous content builder.
type Option[T comparable] struct {
	Value              T
	Label, Description string
	Disabled           bool
	Icon               *ui.SVG
	Build              func(*ui.Context, Theme)
}
```

```go
type ChoiceGroupOptions struct {
	Label, Description, ErrorMessage string
	Disabled, Invalid, Horizontal    bool
	Color                            Color
	Size                             Size
	Max                              Optional[int]
	// Loop controls arrow-key wrapping; defaults to false for CheckboxGroup and true for RadioGroup.
	Loop      Optional[bool]
	Variant   ChoiceVariant
	Indicator IndicatorPlacement
	Highlight bool
	OnChange  func()
	Decoration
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

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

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

### Options and defaults

#### Selection and pagination › Single selection, multiple selection, and reselecting (excerpt)

| Component or option | Behavior |
| --- | --- |
| `CheckboxGroup.Max` | At the limit, unchecked items stay focusable but cannot be checked, and report read-only |

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Values  []string
	Reverse bool
	Changes int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	items := []nui.Option[string]{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}, {Value: "typescript", Label: "TypeScript"}}

	for i := range items {
		if items[i].Icon == nil {
			switch items[i].Value {
			case "go":
				items[i].Icon = lucide.Code()
			case "rust":
				items[i].Icon = lucide.Flame()
			default:
				items[i].Icon = lucide.FileCode()
			}
		}
	}

	if s.Reverse {
		for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
			items[i], items[j] = items[j], items[i]
		}
	}
	nui.FormField(c.Key("field"), t, nui.FormFieldOptions{Label: "Language preferences"}, func(field nui.Theme) {
		nui.CheckboxGroup(c.Key("choices"), field, &s.Values, items, nui.CheckboxGroupOptions{Label: "Languages", Variant: nui.ChoiceList, Indicator: nui.IndicatorStart, Loop: nui.Set(false), OnChange: func() { s.Changes++ }})
	})
	ui.Textf(c, "Selected: %v", s.Values)
	nui.Button(c.Key("reverse"), t, "Reverse choices", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Reverse = !s.Reverse })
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
		mygo.NewWindow(mygo.WindowOptions{Title: "CheckboxGroup · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
