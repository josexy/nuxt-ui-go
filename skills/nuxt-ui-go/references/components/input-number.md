<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputNumber

Type a number or step it with increment/decrement buttons and keys.

- Category: Forms and data
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `InputNumber`, `ParseNumber`
- Types: `InputNumberOptions`
- Theme key: `nui.ComponentInputNumber` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Use `Optional[float64]` to distinguish empty from `0`, and `NumberState` to hold unfinished text. Valid edits update the model immediately; `Enter` snaps to `Step` or restores the last valid value (no default bounds; this demo uses 0–100).

## Things to know

- `StepSnapping`, `FocusOnChange`, and mouse wheel stepping are on by default; hold step buttons to repeat.
- `AllowInvalid` permits finite out-of-range numbers while still rejecting invalid text, `NaN`, and `Inf`.
- Parses ASCII decimal and scientific notation only (no currency or locale formatting); blur retains drafts.

## API

```go
func InputNumber(c *ui.Context, t Theme, value *Optional[float64], s *NumberState, o InputNumberOptions) ui.Element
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
// NumberState keeps incomplete text independent of the optional numeric value.
type NumberState struct {
	Text, Error string

	Handle ui.Handle
	// contains filtered or unexported fields
}
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `InputOptions` → [input.md](input.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Lifecycle and themes (excerpt)

InputNumber, InputDate, and InputTime share Input's sizes, variants, colors, read-only and disabled states, icons, and error settings. Styles are listed in the style part index.

#### Numbers, tags, PINs, and ratings › InputNumber

InputNumber binds an `*Optional[float64]` and keeps its draft in a separate NumberState, so it can tell an empty value from an incomplete one (such as a lone minus sign).

```go
// value nui.Optional[float64] and numberState nui.NumberState are stored per window.
nui.InputNumber(c, theme, &value, &numberState, nui.InputNumberOptions{
    InputOptions: nui.InputOptions{Label: "Quantity"},
    Orientation: nui.Vertical,
    Min: nui.Set(0.0),
    Max: nui.Set(100.0),
    Step: 1,
})
```

Step defaults to 1 and must be finite and positive. `StepSnapping` (default true) snaps to the grid that starts at Min: with Step 1, stepping up from 18.98 gives 19. The first step from an empty draft gives StartingValue (Min or 0 by default).

Up/Down change one step, PageUp/PageDown ten, and Home/End go to a set bound. Holding a button repeats after 400 ms. When focused, the mouse wheel steps the value; DisableWheelChange turns this off and InvertWheelChange reverses it.

Valid edits update the model as you type; Enter snaps a valid value or restores an invalid draft. AllowInvalid accepts finite values outside the bounds. Input is ASCII decimal or scientific notation, IME is off, and there is no locale or currency formatting. float64 is not an exact currency type.

Orientation Horizontal (default) places minus and plus on either side; Vertical stacks the buttons on the right. The buttons follow RTL and can be turned off with Increment and Decrement, configured with IncrementOptions and DecrementOptions, or restyled through `UI[IncrementSlot]` and `UI[DecrementSlot]`. `FocusOnChange` (default true) returns focus to the input after a button press.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| InputNumber | Root, Editor, Leading, Trailing, IncrementSlot, DecrementSlot |

InputNumber's and InputTags' `UI` support every part listed, but their embedded `InputOptions.Style` receives only Root, Editor, Leading, and Trailing. Columns can override Item and Label, after the table-level overrides. Parts that are not listed cannot be styled.

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| InputNumber | Step=1; StepSnapping, FocusOnChange, Increment, Decrement, and wheel changes on |

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Numeric PinInput, InputNumber, InputDate, and InputTime do not enable IME.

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
	Value   nui.Optional[float64]
	Number  nui.NumberState
	Changes int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.InputNumber(c.Key("number"), t, &s.Value, &s.Number, nui.InputNumberOptions{InputOptions: nui.InputOptions{Label: "Project name", Placeholder: "Type something…"}, Orientation: nui.Horizontal, Min: nui.Set(0.0), Max: nui.Set(100.0), Step: 1, StepSnapping: nui.Set(true), StartingValue: nui.Set(float64(0)), FocusOnChange: nui.Set(true), Increment: nui.Set(true), Decrement: nui.Set(true), OnValueChange: func(nui.Optional[float64]) { s.Changes++ }})
	ui.Textf(c, "Value: %v · Changes: %d", s.Value, s.Changes)
}

func main() {
	s := &example{}

	s.Value = nui.Set(3.0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputNumber · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
