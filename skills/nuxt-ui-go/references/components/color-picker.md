<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# ColorPicker

Choose a color with a native panel, HEX text, swatches and RGBA fields.

- Category: Forms and data
- Functions: `ColorPicker`
- Types: `ColorPickerOptions`
- Theme key: `nui.ComponentColorPicker` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

ColorPicker binds a concrete s.Color signal. The native panel provides saturation/brightness, hue, opacity, HEX and swatches; nui adds R/G/B/A number fields. The value changes immediately, with OnChange throttled to 50 ms by default. An explicit zero interval reports every effective edit.

## Things to know

- ColorPickerState is removed. Use ui.NewSignal(s.Color); colors should be concrete sRGB values, not palette tokens. An unset zero color is shown as transparent without changing the model. Wide-gamut application values remain unchanged and silent; the panel displays their sRGB representation, and user edits produce sRGB.
- Size changes the width from 152–184 DIP and text size; the native saturation area retains its 160-DIP height. Root, Panel, Body, Item and Label are supported; native inner cells/tracks/HEX/swatches have no independent styling API.
- Pending notifications are cancelled on app overwrite, explicit/nui-scope disabling or unmount. Channel undo/redo restores the color silently; native HEX history follows the picker’s own change notifications and may notify. Invalid HEX keeps the last valid color and normalizes on blur.
- Native saturation/HEX/swatches and nui numeric controls follow locale. Native Hue and Opacity labels currently remain English. The native text composition-cancel limitation also affects HEX.

## API

```go
// ColorPicker combines the native SV, hue/opacity, HEX and swatch controls
// with RGBA number fields. Values are concrete colors, not palette tokens.
// Native internal geometry remains native; Size adjusts width and text.
func ColorPicker[P ColorPickerProps](t Theme, value *ui.Signal[s.Color], props P) ui.Element
```

### ColorPickerOptions

```go
// ColorPickerOptions configure the native color panel and nui RGBA fields.
type ColorPickerOptions struct {
	Label    string
	Disabled bool
	Size     Size
	// Throttle limits notifications, not value updates. Unset uses 50ms;
	// explicit zero reports every effective change. Unmount drops pending work.
	Throttle Optional[time.Duration]
	OnChange func(s.Color)
	Decoration
}
```

### Related types

```go
type ColorPickerProps interface {
	ColorPickerOptions | func() ColorPickerOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### ColorPicker

ColorPicker binds a `*ui.Signal[s.Color]`; local channel drafts and notification timers belong to each mounted instance. The native saturation/value area, hue/opacity sliders, HEX field and swatches share the value with nui's R/G/B/A number fields (0–255). Use concrete colors such as `s.Hex("#22c55e")`, not palette tokens. An unset zero color is displayed as transparent without changing the model. Native controls use a separate sRGB display signal so application assignments, including wide-gamut colors, keep their exact value and remain silent.

Size defaults to MD. XS–XL widths are 152, 160, 168, 176 and 184 DIP, and text follows the field size. The native saturation area keeps a 160-DIP height. Theme, size and supported part changes retain editing state and do not change sibling native themes.

The value updates immediately. OnChange defaults to a 50 ms leading/trailing throttle; `Throttle: nui.Set(time.Duration(0))` reports every effective change. Application writes are silent and cancel a pending notification. Explicit/nui-scope disabling and unmount also cancel it. A callback may rewrite the color; its new value takes precedence over queued channel changes.

HEX accepts 3, 4, 6 or 8 digits; invalid text retains the last valid color and normalizes on blur. Native HEX undo/redo can notify through the picker's own change path. RGBA number undo/redo keeps the color synchronized without notifications, following InputNumber's native-history boundary. A channel edit produces sRGB and discards stale wide-gamut metadata.

A FormField tracks the channel drafts as one field and focuses the first channel input for validation. The native panel stays LTR inside an RTL form so its pointer, keys, gradients and thumbs agree. Saturation/brightness, HEX, swatches and nui numeric controls follow locale; native Hue and Opacity labels currently remain English.

Styles are Root, Panel, Body (RGBA fields), Item (channel row) and Label. Native internal axes, tracks, HEX and swatches are not independently styleable. There is no HSL/CMYK/Lab, wide-gamut editing or screen color picking. The app owns color serialization.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| ColorPicker | Root, Panel, Body, Item, Label |

#### Examples (excerpt)

InputTags, PinInput, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| ColorPicker | MD; Throttle 50 ms when unset, while the bound color updates immediately |

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| ColorPicker | Concrete color signal, native panel plus RGBA fields, retained throttle/parts; remove ColorPickerState |

#### ColorPicker signals

Replace ColorPickerState and `*ui.Color` with `*ui.Signal[s.Color]`; call `nui.ColorPicker(theme, color, options)`. Options may be a getter. Size, Throttle, callbacks and Root/Panel/Body/Item/Label styles remain. The native SV area now keeps its own fixed height while Size controls width/text. Use Slots instead of UI/Style.

The native panel and nui RGBA inputs share the signal. App assignments stay silent, and stale trailing notifications are cancelled on overwrite, disabling or unmount. RGBA undo/redo synchronizes silently; HEX history follows native ColorPicker notifications. See ColorPicker guidance for native formatting, locale and color-space boundaries.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Affected: Input, Textarea, InputMenu, InputTags, PinInput, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

#### Undo and redo notifications (excerpt)

Native text undo and redo restore Input/Textarea values, caret and history, but currently **do not call OnChange**. This also applies when undoing a clear. Typing, accepted paste, cutting and clearing still report their effective edits, and application assignments remain silent. Controls using the same native text change path inherit this limitation. ColorPicker RGBA channels synchronize quietly; its native HEX field observes its draft separately, so HEX history can emit the picker’s color-change notification. InputNumber restores its draft and valid numeric value without OnChange or OnValueChange; selection/submission callbacks of other controls have their own contracts.

#### Feature scope › Appearance, input, and overlays (excerpt)

| Area | Supported | Notes |
| --- | --- | --- |
| ColorPicker | sRGB channels, HEX/HEXA, alpha, swatches, sizes, change throttling | Horizontal tracks; internal parts are not styleable. No HSL/CMYK/Lab or wide-gamut editing |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value, Last *ui.Signal[s.Color]
	Changes     *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Children(func() {
			nui.ColorPicker(theme, app.Value, func() nui.ColorPickerOptions {
				var parts nui.Slots
				return nui.ColorPickerOptions{Label: "Accent color", Size: nui.MD, Throttle: nui.Set(50 * time.Millisecond), Decoration: nui.Decoration{Slots: parts}, OnChange: func(v s.Color) { app.Last.Set(v); app.Changes.Set(app.Changes.Peek() + 1) }}
			})
		})
	})
	nui.Button(theme, "Set translucent blue", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Value.Set(s.Hex("#11223344")) })
	ui.Text(func() string {
		v := app.Value.Get()
		return fmt.Sprintf("Color: #%02X%02X%02X%02X", v.R, v.G, v.B, v.A)
	})
	ui.Text(func() string {
		v := app.Last.Get()
		return fmt.Sprintf("Last: #%02X%02X%02X%02X · Changes: %d", v.R, v.G, v.B, v.A, app.Changes.Get())
	})
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal(s.Hex("#11223344"))
	app.Last = ui.NewSignal(app.Value.Peek())
	app.Changes = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "ColorPicker · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
