<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# ColorPicker

Pick a color using a spectrum panel, sliders, swatches, or RGBA inputs.

- Category: Forms and data
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `ColorPicker`
- Types: `ColorPickerOptions`
- Theme key: `nui.ComponentColorPicker` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind `*ui.Color` and a persistent `ColorPickerState`. The spectrum area, hue/opacity sliders, HEX/HEXA input, swatches, and RGBA fields stay in sync. All five `Size` options scale the picker and inputs (`MD` defaults to 168 DIP).

## Things to know

- `Throttle` coalesces `OnChange` callbacks only—the bound `ui.Color` updates immediately, and external assignments are silent.
- `UI` exposes `Root`, `Panel`, `Body`, `Item`, and `Label`; internal spectrum, slider, and HEX parts are not individually styled.
- Uses sRGB `ui.Color` without wide-gamut, HSL/CMYK/Lab text input, or eyedropper. In RTL, the color panel stays LTR so pointer positions match gradients.

## API

```go
// ColorPicker reuses the native SV square, hue/alpha sliders and HEX editor.
// RGBA fields are library inputs. Internal SV, track and HEX parts use the
// scoped native theme; the panel and RGBA containers accept slot overrides.
func ColorPicker(c *ui.Context, t Theme, value *ui.Color, s *ColorPickerState, o ColorPickerOptions) ui.Element
```

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Label    string
	Disabled bool
	Size     Size
	// Throttle limits OnChange notifications, not the bound color's immediate
	// updates. Unset uses 50 ms; an explicit zero reports every actual change.
	Throttle Optional[time.Duration]
	OnChange func(ui.Color)
	Decoration
}
```

### Related types

```go
type ColorPickerState struct {
	// contains filtered or unexported fields
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### ColorPicker

ColorPicker binds a `*ui.Color` with a ColorPickerState. The saturation/value area, hue and alpha sliders, HEX field, swatches, and R/G/B/A inputs (0–255) all edit it. Your app initializes the color; the zero value is not replaced with white.

Size (MD by default) sets the selection area from 152 to 184 DIP. The bound color updates immediately, while OnChange is throttled to every 50 ms; `Throttle: nui.Set(time.Duration(0))` disables throttling. App assignments are silent.

HEX accepts 3, 4, 6, or 8 digits; an invalid value keeps the last valid color. A form tracks the picker as one field, and its label focuses the first channel input. In RTL the color panel stays LTR so pointer and keys agree.

The parts are Root, Panel, Body (the RGBA inputs), Item (a channel row), and Label; the internal area, tracks, HEX field, and swatches are not styleable. There is no HSL/CMYK/Lab editing, wide-gamut editing, or screen color picking. Serializing the color is up to your app.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| ColorPicker | Root, Panel, Body, Item, Label |

#### Examples (excerpt)

InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| ColorPicker | MD; Throttle 50 ms when unset, while the bound color updates immediately |

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Affected: Input, Textarea, InputMenu, InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

#### Feature scope › Appearance, input, and overlays (excerpt)

| Area | Supported | Notes |
| --- | --- | --- |
| ColorPicker | sRGB channels, HEX/HEXA, alpha, swatches, sizes, change throttling | Horizontal tracks; internal parts are not styleable. No HSL/CMYK/Lab or wide-gamut editing |

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Value, Last ui.Color
	Picker      nui.ColorPickerState
	Changes     int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	direction := ui.LeftToRight

	var styles nui.Styles

	ui.Column(c.Key("direction")).Direction(direction).Children(func() {
		nui.ColorPicker(c.Key("color"), t, &s.Value, &s.Picker, nui.ColorPickerOptions{Label: "Accent color", Size: nui.MD, Throttle: nui.Set(50 * time.Millisecond), Decoration: nui.Decoration{UI: styles}, OnChange: func(v ui.Color) { s.Last = v; s.Changes++ }})
	})
	nui.Button(c.Key("external"), t, "Set translucent blue", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Value = ui.Hex("#11223344") })
	ui.Textf(c, "Color: #%02X%02X%02X%02X", s.Value.R, s.Value.G, s.Value.B, s.Value.A)
	ui.Textf(c, "Last notification: #%02X%02X%02X%02X · Changes: %d", s.Last.R, s.Last.G, s.Last.B, s.Last.A, s.Changes)
}

func main() {
	s := &example{}

	s.Value = ui.Hex("#11223344")
	s.Last = s.Value
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "ColorPicker · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
