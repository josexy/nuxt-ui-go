<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputNumber

Type a number or step it with increment/decrement buttons and keys.

- Category: Forms and data
- Functions: `InputNumber`, `ParseNumber`
- Types: `InputNumberOptions`
- Theme key: `nui.ComponentInputNumber` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind `InputNumber` to `*ui.Signal[nui.Optional[float64]]` to distinguish empty from zero, or to `*ui.Signal[float64]` to share a value directly with Slider. Each instance owns its draft; NumberState is removed. Valid text updates the model immediately. Enter snaps to the step or restores the last valid value. This example uses bounds 0–100.

## Things to know

- StepSnapping, FocusOnChange and wheel stepping default on. Holding a button repeats; disabling, hiding, losing focus or unmounting stops the timer.
- AllowInvalid bypasses numeric bounds only. ASCII decimal/scientific notation is accepted; NaN, Inf, locale separators and currency formats are not. Native composition is supported; only committed valid numbers update the model.
- Empty optional drafts clear the model. An empty float64 draft is incomplete and keeps the previous value. Blur retains drafts; unmount drops them. A different application value silently replaces the draft.
- Native undo/redo restores drafts and valid numeric values without OnChange or OnValueChange. Other effective user changes notify once.

## API

```go
// InputNumber edits a number through a native text editor. Its draft and repeat
// timer belong to this mounted instance; application writes replace the draft
// silently. The returned editor provides focus, selection and text operations.
func InputNumber[V NumberValue, P InputNumberProps](t Theme, value *ui.Signal[V], props P) *ui.TextInputElement
```

### InputNumberOptions

```go
type InputNumberOptions struct {
	InputOptions
	// Horizontal (the default) places minus/plus around centered text.
	// Vertical stacks up/down chevrons at the trailing edge.
	Orientation Orientation
	Min, Max    Optional[float64]
	Step        float64
	// StepSnapping and FocusOnChange default to true.
	StepSnapping, FocusOnChange           Optional[bool]
	StartingValue                         Optional[float64]
	AllowInvalid                          bool
	DisableWheelChange, InvertWheelChange bool
	Increment, Decrement                  Optional[bool]
	IncrementOptions, DecrementOptions    *ButtonOptions
	IncrementIcon, DecrementIcon          *ui.SVG
	IncrementDisabled, DecrementDisabled  bool
	OnValueChange                         func(Optional[float64])
}
```

### Related types

```go
// NumberValue permits a required number shared with Slider, or an optional one
// whose empty draft clears its value.
type NumberValue interface {
	float64 | Optional[float64]
}
```

```go
type InputNumberProps interface {
	InputNumberOptions | func() InputNumberOptions
}
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `InputOptions` → [input.md](input.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Lifecycle and themes (excerpt)

InputNumber shares Input's editing options. InputDate and InputTime retain field sizes, variants, colors, disabled state and errors, with native date/time interaction. Styles are listed in the style part index.

#### Numbers, tags, PINs, and ratings › InputNumber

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

Value or getter options follow changes in place, preserving draft, caret and focus across theme, size and orientation edits. Different application values silently replace the draft; the same value is not a reset operation. Blur retains drafts and unmount drops them. Empty optional drafts clear the value; an empty float64 draft is incomplete and keeps the previous number.

Step defaults to 1 and must be finite and positive. StepSnapping defaults to true: the grid starts at Min or zero, so stepping up from 18.98 with step 1 gives 19. A first step from an empty draft uses StartingValue, or Min/zero. Up/Down step once, PageUp/PageDown ten times, and Home/End use a configured bound. Holding a button repeats after 400 ms; hiding, disabling, losing focus or unmounting stops its timer. Focused wheel scrolling steps the value unless DisableWheelChange is set; InvertWheelChange reverses it.

Valid typing updates the model. Enter snaps valid text or restores an invalid draft. AllowInvalid permits finite out-of-range numbers but does not accept malformed text, NaN or infinity. ParseNumber accepts empty input and ASCII decimal/scientific notation, without locale or currency formatting. The native text editor handles composition normally; composing keys do not step or submit. float64 is not an exact currency type.

OnValueChange reports each effective user numeric change once. OnChange reports native text edits, including invalid drafts; stepping does not report a text edit. Application assignments are silent. Native undo/redo restores the draft and any valid numeric value without either callback.

Horizontal orientation places minus/plus on logical start/end; Vertical stacks them at logical end. Increment/Decrement control visibility; hiding them keeps the editor text centered. Their Options, Icon and Disabled fields customize the buttons. FocusOnChange defaults to returning focus to the editor. Use Slots for Root, Editor, Leading, Trailing, IncrementSlot and DecrementSlot; button-local Slots apply after the component's step-button slots. Accessories and the clear button reserve their own space beside the step buttons.

#### ColorPicker (excerpt)

HEX accepts 3, 4, 6 or 8 digits; invalid text retains the last valid color and normalizes on blur. Native HEX undo/redo can notify through the picker's own change path. RGBA number undo/redo keeps the color synchronized without notifications, following InputNumber's native-history boundary. A channel edit produces sRGB and discards stale wide-gamut metadata.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| InputNumber | Root, Editor, Leading, Trailing, IncrementSlot, DecrementSlot |

InputNumber uses `Slots` for every listed part. Columns can override Item and Label, after the table-level overrides. Parts that are not listed cannot be styled.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| InputNumber | Step=1; StepSnapping, FocusOnChange, Increment, Decrement, and wheel changes on |

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| InputNumber | Optional or required float64 signal, per-instance native draft; remove NumberState. Native undo/redo restores valid values silently |

#### Components › Numeric input (excerpt)

Replace `InputNumber(c, theme, &value, &numberState, options)` with `InputNumber(theme, valueSignal, props)`. NumberState and its handles are removed. Use a signal of Optional[float64] for empty values, or float64 to share the same signal directly with Slider. Options accept a value or getter and styling uses Slots. The returned native editor provides Focus and text selection. Its draft lasts only while mounted; app writes stay silent. Native undo/redo updates valid values without OnChange/OnValueChange, as documented in the native text limitation.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

InputNumber and PinInput retain native text composition. InputDate/InputDateRange select from a calendar and have no text editor. InputTime uses native numeric keys/touch input and ignores text composition.

#### Undo and redo notifications (excerpt)

Native text undo and redo restore Input/Textarea values, caret and history, but currently **do not call OnChange**. This also applies when undoing a clear. Typing, accepted paste, cutting and clearing still report their effective edits, and application assignments remain silent. Controls using the same native text change path inherit this limitation. ColorPicker RGBA channels synchronize quietly; its native HEX field observes its draft separately, so HEX history can emit the picker’s color-change notification. InputNumber restores its draft and valid numeric value without OnChange or OnValueChange; selection/submission callbacks of other controls have their own contracts.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value                                 *ui.Signal[nui.Optional[float64]]
	Shared                                *ui.Signal[float64]
	Changes, SharedChanges, SliderChanges *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.InputNumber(theme, app.Value, func() nui.InputNumberOptions {
		return nui.InputNumberOptions{InputOptions: nui.InputOptions{Label: "Quantity", Placeholder: "Enter a number"}, Min: nui.Set(0.0), Max: nui.Set(100.0), Step: 1, StepSnapping: nui.Set(true), StartingValue: nui.Set(float64(0)), FocusOnChange: nui.Set(true), Increment: nui.Set(true), Decrement: nui.Set(true), OnValueChange: func(nui.Optional[float64]) { app.Changes.Set(app.Changes.Peek() + 1) }}
	})
	ui.Text(func() string {
		v := app.Value.Get()
		if !v.Set {
			return fmt.Sprintf("Value: empty · Changes: %d", app.Changes.Get())
		}
		return fmt.Sprintf("Value: %g · Changes: %d", v.Value, app.Changes.Get())
	})
	nui.Button(theme, "Set quantity to 50", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Value.Set(nui.Set(50.0)) })
	ui.Text("Shared numeric signal")
	nui.InputNumber(theme, app.Shared, nui.InputNumberOptions{InputOptions: nui.InputOptions{Label: "Shared amount"}, Min: nui.Set(0.0), Max: nui.Set(100.0), OnValueChange: func(nui.Optional[float64]) { app.SharedChanges.Set(app.SharedChanges.Peek() + 1) }})
	nui.Slider(theme, app.Shared, nui.SliderOptions{Label: "Shared slider", Max: nui.Set(100.0), OnChange: func(float64) { app.SliderChanges.Set(app.SliderChanges.Peek() + 1) }})
	ui.Textf("Shared: %g · Number: %d · Slider: %d", app.Shared, app.SharedChanges, app.SliderChanges)
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal(nui.Set(3.0))
	app.Shared = ui.NewSignal(20.0)
	app.Changes, app.SharedChanges, app.SliderChanges = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputNumber · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
