<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Checkbox

Toggle a single option, including an optional indeterminate (tri-state) mode.

- Category: Inputs and selection
- Functions: `Checkbox`, `CheckboxTri`
- Types: `CheckboxOptions`, `CheckboxTriOptions`
- Theme key: `nui.ComponentCheckbox` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Keep a bool signal in the app model and pass it to Checkbox. Build it inside FormField with the supplied theme to inherit label activation, size, errors and disabled state.

## Things to know

- Keep selection state outside the view function; parent-child checkbox sync is handled by your app.
- `Loading` is retained from the options shared with `Switch` and does not apply to `Checkbox`.
- `ChoiceTable` is a Go-native extension; submission validation belongs to `FormState`.
- Bind a `*ui.Signal[bool]`. Appearance changes keep the mounted control.
- CheckboxTri binds a CheckState signal (Unchecked, Checked, Indeterminate). Application state assignments are silent; parent-child relationships are application-owned.

## API

```go
func Checkbox[P CheckboxProps](t Theme, value *ui.Signal[bool], props P) ui.Element

// CheckboxTri binds a native three-state checkbox; activating mixed selects it.
// Parent/child relationships belong to the application.
func CheckboxTri[P CheckboxTriProps](t Theme, value *ui.Signal[CheckState], props P) ui.Element
```

### CheckboxOptions

```go
type CheckboxOptions = ToggleOptions
```

### CheckboxTriOptions

```go
type CheckboxTriOptions struct {
	CheckboxOptions
	IndeterminateIcon *ui.SVG
	OnStateChange     func(CheckState)
}
```

### Related types

```go
type CheckboxProps interface {
	ToggleOptions | func() ToggleOptions
}
```

```go
type CheckboxTriProps interface {
	CheckboxTriOptions | func() CheckboxTriOptions
}
```

```go
type CheckState = ui.CheckState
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

Options are slices, signals or getters of immutable snapshots. Their unique, reflexive Value is the stable row identity, so label, icon and order edits preserve focus. Option values must be unique; labels can repeat. Selected values missing from the options are kept until your app removes them, and RadioGroup never resets a missing value to the first item. For a tri-state checkbox, use CheckboxTri.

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

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › CheckboxTri

`CheckboxTri(theme, state, props)` binds a `*ui.Signal[nui.CheckState]`. CheckState aliases the native type: Unchecked, Checked and Indeterminate. Native activation sets a mixed state to Checked, then toggles Checked/Unchecked. IndeterminateIcon defaults to a minus sign. OnChange reports the checked bool and OnStateChange the complete state once per user activation; app writes are silent. Options and parts follow Checkbox, including card/table appearance. Applications compute parent-child relationships.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| InputTags / InputRating / CheckboxTri | Immutable string-slice / integer / CheckState signals, with native editing or accessibility and Slots |

#### Components › Choice controls and sliders (excerpt)

Checkbox and Switch take `*ui.Signal[bool]`; RadioGroup takes `*ui.Signal[T]`; CheckboxGroup takes `*ui.Set[T]`. Pass immutable option slices, signals or getters. The option's Value keeps each mounted row stable. Program assignments never invoke a component callback.

#### Components › Tags, PIN, rating and mixed checkboxes (excerpt)

InputTags, PinInput, InputRating and CheckboxTri take a theme, value signal and value/getter options, without Context, TagsState or PinState. InputTags uses an immutable string-slice signal; InputRating uses int; CheckboxTri uses CheckState (a native alias). Use Slots instead of UI/Style. App writes and presentation changes are silent. InputTags owns its draft and returns InputTagsElement with a native Input for text operations.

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
	Value      *ui.Signal[bool]
	Changes    *ui.Signal[int]
	Tri        *ui.Signal[nui.CheckState]
	TriChanges *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	icon := func(svg *ui.SVG) *ui.SVG {
		return nil
	}
	nui.FormField(theme, nui.FormFieldOptions{Label: "Notification policy", Help: "Applies to this workspace"}, func(inner nui.Theme) {
		nui.Checkbox(inner, app.Value, nui.CheckboxOptions{Label: "Enable notifications", Description: "Updates are saved locally in this example.", CheckedIcon: icon(lucide.Heart()), Variant: nui.ChoiceList, Indicator: nui.IndicatorStart, OnChange: func(bool) { app.Changes.Set(app.Changes.Peek() + 1) }})
	})
	ui.Textf("Enabled: %t", app.Value)
	ui.Textf("Changes: %d", app.Changes)
	nui.CheckboxTri(theme, app.Tri, nui.CheckboxTriOptions{CheckboxOptions: nui.CheckboxOptions{Label: "All items", Variant: nui.ChoiceList}, OnStateChange: func(nui.CheckState) { app.TriChanges.Set(app.TriChanges.Peek() + 1) }})
	nui.Button(theme, "Set mixed externally", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Tri.Set(nui.Indeterminate) })
	ui.Textf("Mixed state: %d · Changes: %d", app.Tri, app.TriChanges)
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal(false)
	app.Changes = ui.NewSignal(0)
	app.Tri = ui.NewSignal(nui.Indeterminate)
	app.TriChanges = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Checkbox · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
