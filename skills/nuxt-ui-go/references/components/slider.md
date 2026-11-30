<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Slider

Drag a slider to pick a single value or a numeric range.

- Category: Inputs and selection
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Slider`, `RangeSlider`
- Types: `SliderOptions`, `RangeSliderOptions`
- Theme key: `nui.ComponentSlider` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Slider` binds a single `*float64`; `RangeSlider` binds two pointers for the lower and upper bounds. Configure limits and increments with `Min`, `Max`, and `Step`, keeping values outside the view function.

## Things to know

- `OnChange` fires continuously while dragging; use `OnCommit` for the final settled value.
- Sliders with three or more interactive thumbs are not supported.
- Disabling a parent cancels active drags; `UI[Root].PaddingX/Y` adjusts only the single slider's active track area.

## API

```go
func Slider(c *ui.Context, t Theme, value *float64, o SliderOptions) ui.Element

// RangeSlider shares a pointer track and keeps two independent keyboard and
// accessibility targets. Public Range/Step semantics expose actual model values.
func RangeSlider(c *ui.Context, t Theme, low, high *float64, o RangeSliderOptions) ui.Element
```

### SliderOptions

```go
type SliderOptions struct {
	Label, Description string
	Min, Max           Optional[float64]
	Step               float64
	Color              Color
	Size               Size
	Disabled, Vertical bool
	Inverted, Tooltip  bool
	OnChange           func(float64)
	OnCommit           func(float64) // Release or a keyboard step; OnChange continues to report live changes.
	Decoration
}
```

### RangeSliderOptions

```go
type RangeSliderOptions struct {
	Label                 string
	Min, Max, Step        float64
	Disabled              bool
	Orientation           Orientation
	Inverted, Tooltip     bool
	MinStepsBetweenThumbs int
	Color                 Color
	Size                  Size
	OnChange              func(float64, float64)
	OnCommit              func(float64, float64)
	Decoration
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### Slider

Slider binds a non-nil `*float64`. The range defaults to 0–100 with Step 1 (Step 0 means 1). Min and Max are `Optional[float64]` and must be finite with Max > Min. Values set from outside are clamped, and non-finite values count as 0.

The accessible name is Label, then the FormField label, then a localized "Slider". The label is not drawn. User actions snap to multiples of Step from Min without floating-point noise, so 0.2 + 0.1 shows 0.3.

| Action | Behavior |
| --- | --- |
| Arrow keys | One Step, following the orientation, Inverted, and RTL |
| PageUp/PageDown, Shift+arrow | 10 Steps |
| Home/End | The bounds |
| OnChange / OnCommit | Live changes / the end of a key press or drag that changed the value |

Disabling the slider or a parent cancels a drag without OnCommit. With `Tooltip: true`, hovering or focusing the thumb shows the value. `UI[Indicator].Background` sets the filled track and thumb border and `UI[Thumb].Background` the thumb fill; other Indicator and Thumb fields have no effect, and Style receives only Root. For vertical sliders and their accessibility limits, see Sliders, tabs, and accordions.

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| InputTags / InputRating / Slider | AddOnPaste=false / Hoverable=false / Step=1 |

#### Common options by component › Sliders, tabs, and accordions

| Component | Common options and behavior |
| --- | --- |
| Slider / RangeSlider | PageUp/PageDown and Shift+arrows move 10 steps. OnChange reports live changes; OnCommit the end of a changing key press or drag |
| RangeSlider | Thumbs can cross and swap. Moves closer than `Step × MinStepsBetweenThumbs` are rejected. The tooltip shows each value |
| Tabs | ActivationMode defaults to ActivationAutomatic; with ActivationManual, arrows only move focus and Enter or Space activates |
| Accordion | Collapsible defaults to true; false in single mode stops the open item from closing on a second click. Multiple ignores it |
| Collapsible / Accordion | Disabled affects only headers. KeepMounted (false) keeps hidden content mounted |

#### Limitations (excerpt)

Slider and RangeSlider expose their value, range, and step to assistive technology, but MyGo has no orientation metadata, so vertical sliders are not reported as vertical. InputRating uses a single-focus slider role.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › RangeSlider

RangeSlider binds two `*float64` values, 0–100 with Step 1 by default. If the thumbs cross, they swap and focus moves with them, so low ≤ high always holds. Moves closer than `Step × MinStepsBetweenThumbs` are rejected. Each thumb has its own focus and accessible name. Inside a FormField, the label focuses the first thumb. It shares Slider's keys and styles, and its vertical accessibility limits.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| RangeSlider | Root; Indicator.Background and Thumb.Background |

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| Vertical Slider / RangeSlider | No orientation metadata |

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
	Value, Low, High                             float64
	Changes, Commits, RangeChanges, RangeCommits int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	parts, singleParts := nui.Styles{}, nui.Styles{}

	orientation := nui.Horizontal

	ui.Column(c.Key("controls")).Disabled(false).Gap(16).Children(func() {
		nui.FormField(c.Key("single-field"), t, nui.FormFieldOptions{}, func(ft nui.Theme) {
			nui.Slider(c.Key("slider"), ft, &s.Value, nui.SliderOptions{Label: "Volume", Min: nui.Set(0.0), Max: nui.Set(100.0), Step: 5, Tooltip: true, OnChange: func(float64) { s.Changes++ }, OnCommit: func(float64) { s.Commits++ }, Decoration: nui.Decoration{UI: singleParts}})
		})
		ui.Textf(c, "Value: %g · Changes: %d · Commits: %d", s.Value, s.Changes, s.Commits)
		nui.FormField(c.Key("range-field"), t, nui.FormFieldOptions{}, func(ft nui.Theme) {
			nui.RangeSlider(c.Key("range"), ft, &s.Low, &s.High, nui.RangeSliderOptions{Label: "Range", Max: 100, Step: 5, Orientation: orientation, Tooltip: true, OnChange: func(float64, float64) { s.RangeChanges++ }, OnCommit: func(float64, float64) { s.RangeCommits++ }, Decoration: nui.Decoration{UI: parts}})
		})
		ui.Textf(c, "Range: %g – %g · Changes: %d · Commits: %d", s.Low, s.High, s.RangeChanges, s.RangeCommits)
	})
}

func main() {
	s := &example{}

	s.Value = 40
	s.Low = 20
	s.High = 75
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Slider · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
