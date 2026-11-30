<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputRating

Select a whole-number rating with star icons.

- Category: Forms and data
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `InputRating`
- Types: `InputRatingOptions`
- Theme key: `nui.ComponentInputRating` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`InputRating` binds an `*int` (`0` means unrated) with `Max` defaulting to 5 (supports 1–20). Supports arrow keys, `Home`/`End`, and `Space` to select or clear. `Clearable` and `Hoverable` default to `false`.

#### Scale feedback

Enable interaction (User) or hover a star (InputRating). Scale feedback uses native AnimatePose: the target change can build once, while later animation ticks only paint. Motion.Transition controls duration; zero/negative duration, Reduced and Off show the final scale immediately. Disabling motion during a pose stops its remaining ticks without losing focus or activation.

## Things to know

- Supports whole-number ratings only (no half-star steps or custom item builders).
- Uses a single focusable slider role natively (unlike web radio groups); validation and persistence belong to your app.

## API

```go
func InputRating(c *ui.Context, t Theme, value *int, o InputRatingOptions) ui.Element
```

### InputRatingOptions

```go
type InputRatingOptions struct {
	Label              string
	Max                int
	Disabled, ReadOnly bool
	Color              Color
	Size               Size
	Orientation        Orientation
	Clearable          bool
	Hoverable          Optional[bool]
	Icon, EmptyIcon    *ui.SVG
	OnChange           func(int)
	Decoration
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › InputRating

InputRating binds an `*int`: 0 means not rated, and Max (1–20) defaults to 5. Only whole stars are supported.

| Action | Behavior |
| --- | --- |
| ←→ (horizontal) / ↑↓ (vertical) | One step, stopping at 1 and Max. Horizontal follows RTL |
| Home / PageUp, End / PageDown | 1, or Max |
| Space | Rates an empty rating 1; with Clearable, resets to 0 |

Hoverable previews the rating under the pointer, and the hovered star scales up when interactive. A read-only rating stays focusable and reports read-only. Assistive technology sees a slider, unlike the web's radio group.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| InputRating | Root, Item, Indicator, IconSlot, EmptyIconSlot |

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| InputTags / InputRating / Slider | AddOnPaste=false / Hoverable=false / Step=1 |

#### Limitations (excerpt)

Slider and RangeSlider expose their value, range, and step to assistive technology, but MyGo has no orientation metadata, so vertical sliders are not reported as vertical. InputRating uses a single-focus slider role.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| InputRating | A single-focus slider role instead of the web's radio group |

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
	Value   int
	Changes int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var parts nui.Styles

	nui.InputRating(c.Key("rating"), t, &s.Value, nui.InputRatingOptions{Label: "Rating", Max: 5, Orientation: nui.Horizontal, Hoverable: nui.Set(false), UI: parts, OnChange: func(int) { s.Changes++ }})
	ui.Textf(c, "Rating: %d · Changes: %d", s.Value, s.Changes)
}

func main() {
	s := &example{}

	s.Value = 3
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputRating · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
