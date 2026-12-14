<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# CheckboxGroup

Select multiple items from a visible group of options.

- Category: Inputs and selection
- Functions: `CheckboxGroup`
- Types: `CheckboxGroupOptions`, `Option`
- Theme key: `nui.ComponentCheckboxGroup` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`CheckboxGroup` binds a `*ui.Set[T]`, adding checked values and removing unchecked ones. `Option.Value` must be unique (labels may repeat); use `FormField.Label` for a group heading.

## Things to know

- Unset `Max` allows unlimited selections; `nui.Set(0)` blocks new ones. Items stay focusable at the limit and selected items can still be unchecked.
- `Loop` is an `Optional[bool]` defaulting to `false`. `Option.Build` is not used by choice groups.
- Publish an immutable option slice, signal or getter. The stable `Value` preserves rows across label, order and icon changes; application selection changes never emit `OnChange`.
- The API reference includes Option; its Build function is not an interactive editor.
- `Tab` initially focuses the first enabled checkbox without changing the selection. On return, it restores the last focused checkbox if still available.

## API

```go
func CheckboxGroup[T comparable, I ui.ListValue[Option[T]], P ChoiceGroupProps](t Theme, selected *ui.Set[T], items I, props P) ui.Element
```

### CheckboxGroupOptions

```go
type CheckboxGroupOptions = ChoiceGroupOptions
```

### Option

```go
// Option uses its unique, reflexive Value as identity, independently of its
// editable Label. Build optionally supplies content for choice menus, once
// per mounted row: the row stays while Value, Label, Description, Icon and
// Disabled stay the same, whichever Build function is published.
type Option[T comparable] struct {
	Value              T
	Label, Description string
	Disabled           bool
	Icon               *ui.SVG
	Build              func(Theme)
}
```

### Related types

```go
type ChoiceGroupProps interface {
	ChoiceGroupOptions | func() ChoiceGroupOptions
}
```

```go
type ChoiceGroupOptions struct {
	Label, Description, ErrorMessage string
	Disabled, Invalid, Horizontal    bool
	Color                            Color
	Size                             Size
	Max                              Optional[int]
	// Loop defaults to false for CheckboxGroup and true for RadioGroup.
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

Checkbox and Switch toggle on click or Space. Each group is one Tab stop. Tab enters CheckboxGroup at the first enabled item on the first visit and returns to the last focused item if still available. RadioGroup gives priority to the selected radio.

Left/Right (horizontal) or Up/Down (vertical) move between items, Home and End go to the ends, and disabled items are skipped. In CheckboxGroup the arrows only move focus and Space toggles. In RadioGroup moving also selects. Loop defaults to false for checkbox groups and true for radio groups. At CheckboxGroup's Max, unchecked items stay focusable but refuse to be checked.

OnChange runs once per effective user toggle; application signal/set assignments and presentation changes remain silent. At Full motion the Switch thumb slides while the track fades using the theme transition; under reduced motion only the track fades. Off settles immediately.

| Component | Parts |
| --- | --- |
| Checkbox | Root, Indicator, Leading, Label, Description |
| Switch | Root, Indicator, Thumb, Leading, Label, Description |
| CheckboxGroup | Root and Item style the group and rows; other slots style each Checkbox |
| RadioGroup | Root, Item, Indicator, Leading (the icon in hidden mode), Label, Description |

### Options and defaults

#### Selection and pagination › Single selection, multiple selection, and reselecting (excerpt)

| Component or option | Behavior |
| --- | --- |
| `CheckboxGroup.Max` | At the limit, unchecked items stay focusable but cannot be checked, and report read-only |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Values  *ui.Set[string]
	Reverse *ui.Signal[bool]
	Changes *ui.Signal[int]
	Items   *ui.Signal[[]nui.Option[string]]
}

func (app *model) view(theme nui.Theme) {
	nui.FormField(theme, nui.FormFieldOptions{Label: "Language preferences"}, func(inner nui.Theme) {
		nui.CheckboxGroup(inner, app.Values, func() []nui.Option[string] {
			next := slices.Clone(app.Items.Get())
			for i := range next {
				if next[i].Icon == nil {
					switch next[i].Value {
					case "go":
						next[i].Icon = lucide.Code()
					case "rust":
						next[i].Icon = lucide.Flame()
					default:
						next[i].Icon = lucide.FileCode()
					}
				}
			}
			if app.Reverse.Get() {
				slices.Reverse(next)
			}
			return next
		}, nui.CheckboxGroupOptions{Label: "Languages", Variant: nui.ChoiceList, Indicator: nui.IndicatorStart, Loop: nui.Set(false), OnChange: func() { app.Changes.Set(app.Changes.Peek() + 1) }})
	})
	ui.Text(func() string {
		values := app.Values.Keys()
		slices.Sort(values)
		return fmt.Sprintf("Selected: %v", values)
	})
	nui.Button(theme, "Reverse choices", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Reverse.Set(!app.Reverse.Peek()) })
	ui.Textf("Changes: %d", app.Changes)
}

func main() {
	app := &model{}
	app.Values = ui.NewSet[string]()
	app.Reverse = ui.NewSignal(false)
	app.Changes = ui.NewSignal(0)
	app.Items = ui.NewSignalFunc([]nui.Option[string]{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}, {Value: "typescript", Label: "TypeScript"}}, nil)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "CheckboxGroup · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
