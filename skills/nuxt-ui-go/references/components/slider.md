<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Slider

Drag a slider to pick a single value or a numeric range.

- Category: Inputs and selection
- Functions: `Slider`, `RangeSlider`
- Types: `SliderOptions`, `RangeSliderOptions`
- Theme key: `nui.ComponentSlider` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind `Slider` to a `*ui.Signal[float64]`. The second slider in this example shares the signal: both display the current value, while only the control the user edits reports a change. Options can be bound without rebuilding the slider.

## Things to know

- Application assignments are silent and remain app-owned. An out-of-range value is drawn at the nearest end; user edits clamp and snap to the step.
- The native tooltip shows the value beside the slider when hovered or keyboard-focused. It follows native timing and placement.
- Use `Slots[Indicator]` for the filled track and `Slots[Thumb]` for the thumb. Set Thumb.BorderColor explicitly to match a custom indicator color. Root padding defines the active track area.
- Range endpoints stop instead of swapping when they meet. Application writes are silent; keep the application’s low/high values ordered and within its desired gap.

## API

```go
// Slider's signal is app-owned. Rendering clamps the position, while only
// user edits snap and write a value; application writes never notify.
func Slider[P SliderProps](t Theme, value *ui.Signal[float64], props P) ui.Element

// RangeSlider composes two native focus and pointer targets on a shared rail.
// Each endpoint stops at the other endpoint and the configured minimum gap.
// App assignments remain app-owned; only effective user edits write/notify.
func RangeSlider[P RangeSliderProps](t Theme, low, high *ui.Signal[float64], props P) ui.Element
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
	OnCommit           func(float64)
	Decoration
}
```

### RangeSliderOptions

```go
type RangeSliderOptions struct {
	Label                 string
	Min, Max, Step        float64
	Disabled, ReadOnly    bool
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

### Related types

```go
type SliderProps interface {
	SliderOptions | func() SliderOptions
}
```

```go
type RangeSliderProps interface {
	RangeSliderOptions | func() RangeSliderOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### Slider

Slider binds a non-nil `*ui.Signal[float64]`. The range defaults to 0–100 with Step 1 (Step 0 means 1). Min and Max are `Optional[float64]` and must be finite with Max > Min. Application values remain unchanged and cause no callback. The displayed position is clamped to the range (non-finite values display as 0); only user editing clamps and snaps the signal. Keep application assignments within the desired range when the model itself must always be valid.

The accessible name is Label, then the FormField label, then a localized "Slider". The label is not drawn. User actions snap to multiples of Step from Min without floating-point noise, so 0.2 + 0.1 shows 0.3.

| Action | Behavior |
| --- | --- |
| Arrow keys | One Step, following the orientation, Inverted, and RTL |
| PageUp/PageDown, Shift+arrow | 10 Steps |
| Home/End | The bounds |
| OnChange / OnCommit | Live changes / the end of a key press or drag that changed the value |

Disabling the slider or a parent cancels a drag without OnCommit. With `Tooltip: true`, the native tooltip shows the value beside the slider on hover or keyboard focus, using native placement and timing. `Slots[Indicator]` styles the filled track and `Slots[Thumb]` styles the thumb. Set the thumb border explicitly to match a custom track color. `Slots[Root]` padding also adjusts the pointer track area. The same signal can drive several sliders; only the one edited notifies its callbacks. For vertical sliders and their accessibility limits, see Sliders, tabs, and accordions.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| InputTags / InputRating / Slider | AddOnPaste=false / Hoverable=false / Step=1 |

#### Orientation (excerpt)

For example, `Orientation: nui.Set(nui.Horizontal)` on a FormField puts its label beside the input, and `Orientation: nui.Vertical` on a RangeSlider makes it a column with the up and down arrows.

#### Common options by component › Sliders, tabs, and accordions

| Component | Common options and behavior |
| --- | --- |
| Slider / RangeSlider | PageUp/PageDown and Shift+arrows move 10 steps. OnChange reports live changes; OnCommit the end of a changing key press or drag |
| RangeSlider | Thumb identities stay fixed and stop at the configured gap. The tooltip shows each value |
| Tabs | ActivationMode defaults to ActivationAutomatic; with ActivationManual, arrows only move focus and Enter or Space activates |
| Accordion | Collapsible defaults to true; false in single mode stops the open item from closing on a second click. Multiple ignores it |
| Collapsible / Accordion | Disabled affects only headers. KeepMounted (false) keeps hidden content mounted |

#### Limitations (excerpt)

Slider and RangeSlider expose their value, range, and step to assistive technology, but do not report a vertical orientation. InputRating uses a single-focus slider role.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › InputNumber (excerpt)

InputNumber takes a `*ui.Signal[nui.Optional[float64]]` for an optional number, or a `*ui.Signal[float64]` that can also bind to Slider. Each mounted instance owns its unfinished draft; there is no NumberState. It returns the native `*ui.TextInputElement` for focus and selection.

```go
// Keep quantity in the app model; make controls inside the view.
quantity := ui.NewSignal(20.0)
nui.InputNumber(theme, quantity, nui.InputNumberOptions{
    InputOptions: nui.InputOptions{Label: "Quantity"},
    Orientation: nui.Vertical,
    Min: nui.Set(0.0), Max: nui.Set(100.0), Step: 1,
})
nui.Slider(theme, quantity, nui.SliderOptions{Label: "Quantity slider", Max: nui.Set(100.0)})
```

#### Numbers, tags, PINs, and ratings › RangeSlider

`RangeSlider(theme, low, high, props)` binds two `*ui.Signal[float64]` values, 0–100 with Step 1 by default. Each endpoint has its own focus and localized accessible name. Inside a FormField, the label focuses the first thumb. It shares Slider's keys and styles; `Orientation` selects the axis and `Inverted` reverses it.

User edits snap to the step and stop at the other endpoint, leaving `Step × MinStepsBetweenThumbs` between them. Thumbs keep their identities when they meet. Application assignments remain silent and are not normalized; keep low ≤ high and the desired minimum gap in your model. Rendering clamps positions to the displayed range.

`ReadOnly` retains focus and blocks editing; `Disabled` also removes the endpoints from keyboard navigation. `OnChange(low, high)` runs once per effective user edit; `OnCommit(low, high)` runs after an effective key action or completed drag. Disabling the control or parent, enabling read-only, or moving focus outside the control cancels an active drag without committing. Options and theme changes update the mounted endpoints in place. `Tooltip` uses native timing and placement beside each thumb.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| RangeSlider | Root; Indicator.Background and Thumb.Background |

### Migrating to the run-once API

#### Components › Choice controls and sliders (excerpt)

Slider takes `*ui.Signal[float64]`. Presentation changes preserve its focus and current value. It renders an out-of-range assignment at the nearest endpoint without rewriting app state; clamp application values yourself if needed. User edits clamp and snap. The value tooltip follows native placement/timing beside the slider. With Slots, Indicator styles the track and Thumb styles its own fill/border; set both colors explicitly when they should match. Full Switch motion uses the theme transition, Reduced snaps its thumb while fading the track, and Off settles without interpolation.

RangeSlider now takes two `*ui.Signal[float64]` values and bound `RangeSliderOptions`. It keeps each endpoint’s identity and stops at the configured gap instead of swapping thumbs. App writes are silent and stay app-owned. `ReadOnly` keeps both thumbs focusable while blocking edits. Indicator and Thumb are native styled elements; customize them with `Slots`, and use the returned element for root styles.

#### Components › Numeric input (excerpt)

Replace `InputNumber(c, theme, &value, &numberState, options)` with `InputNumber(theme, valueSignal, props)`. NumberState and its handles are removed. Use a signal of Optional[float64] for empty values, or float64 to share the same signal directly with Slider. Options accept a value or getter and styling uses Slots. The returned native editor provides Focus and text selection. Its draft lasts only while mounted; app writes stay silent. Native undo/redo updates valid values without OnChange/OnValueChange, as documented in the native text limitation.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| Vertical Slider / RangeSlider | Native slider orientation metadata is set; assistive technology behavior still needs platform verification |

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
	Value                           *ui.Signal[float64]
	Changes, Commits, SharedChanges *ui.Signal[int]
	Low, High                       *ui.Signal[float64]
	RangeChanges, RangeCommits      *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	parts := func() nui.Slots {
		parts := nui.Slots{}
		return parts
	}
	ui.Column().Disabled(false).Style(s.Gap(16)).Children(func() {
		nui.FormField(theme, func() nui.FormFieldOptions {
			return nui.FormFieldOptions{}
		}, func(inner nui.Theme) {
			nui.Slider(inner, app.Value, func() nui.SliderOptions {
				return nui.SliderOptions{Label: "Volume", Min: nui.Set(0.0), Max: nui.Set(100.0), Step: 5, Tooltip: true, Decoration: nui.Decoration{Slots: parts()}, OnChange: func(float64) { app.Changes.Set(app.Changes.Peek() + 1) }, OnCommit: func(float64) { app.Commits.Set(app.Commits.Peek() + 1) }}
			})
		})
		ui.Textf("Value: %g · Changes: %d · Commits: %d", app.Value, app.Changes, app.Commits)
		nui.Slider(theme, app.Value, nui.SliderOptions{Label: "Shared volume", Step: 5, OnChange: func(float64) { app.SharedChanges.Set(app.SharedChanges.Peek() + 1) }})
		ui.Textf("Shared control changes: %d", app.SharedChanges)
		nui.RangeSlider(theme, app.Low, app.High, func() nui.RangeSliderOptions {
			return nui.RangeSliderOptions{Label: "Price range", Step: 5, MinStepsBetweenThumbs: 1, Tooltip: true, Decoration: nui.Decoration{Slots: parts()}, OnChange: func(float64, float64) { app.RangeChanges.Set(app.RangeChanges.Peek() + 1) }, OnCommit: func(float64, float64) { app.RangeCommits.Set(app.RangeCommits.Peek() + 1) }}
		})
		ui.Textf("Range: %g–%g · Changes: %d · Commits: %d", app.Low, app.High, app.RangeChanges, app.RangeCommits)
	})
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal(40.0)
	app.Changes = ui.NewSignal(0)
	app.Commits = ui.NewSignal(0)
	app.SharedChanges = ui.NewSignal(0)
	app.Low = ui.NewSignal(20.0)
	app.High = ui.NewSignal(80.0)
	app.RangeChanges = ui.NewSignal(0)
	app.RangeCommits = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Slider · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
