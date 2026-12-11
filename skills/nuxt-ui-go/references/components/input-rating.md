<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputRating

Select a whole-number rating with star icons.

- Category: Forms and data
- Functions: `InputRating`
- Types: `InputRatingOptions`
- Theme key: `nui.ComponentInputRating` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

InputRating binds an integer signal: zero is unrated and Max defaults to five (1–20). Getter options update the mounted control; application writes never notify.

## Things to know

- Whole-star ratings only. Display is clamped to 0–Max while application values remain untouched; user actions commit in range.
- Horizontal arrows follow RTL; Down increases a vertical rating. Keys stop at the ends. Space selects one or clears when Clearable.
- Read-only preserves focus while blocking edits and previews. Assistive technology sees one slider; local feedback requires no public state container.

## API

```go
// InputRating edits an integer rating. It keeps one native focus stop and uses
// native state styles for hover feedback. Only user edits clamp the model.
func InputRating[P InputRatingProps](t Theme, value *ui.Signal[int], props P) ui.Element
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

### Related types

```go
type InputRatingProps interface {
	InputRatingOptions | func() InputRatingOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › InputRating

`InputRating(theme, value, props)` binds an integer signal. Zero means unrated, Max defaults to five and accepts 1–20. Only whole stars are supported. Display clamps to 0–Max while application values remain untouched and silent; user edits commit a clamped value.

| Action | Behavior |
| --- | --- |
| Left/Right (horizontal) or Up/Down (vertical) | One step, stopping at one and Max; horizontal follows RTL and Down increases vertically |
| Home / PageUp, End / PageDown | One or Max |
| Space | Rates an empty rating one, or clears it when Clearable |

Hoverable defaults off and previews stars without changing the value. Native hover styles scale the hovered star; Reduced/Off displays the target immediately. ReadOnly preserves focus and disables editing and hover previews. Assistive technology sees one slider. Root, Item, Indicator, IconSlot and EmptyIconSlot are styled through Slots.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| InputRating | Root, Item, Indicator, IconSlot, EmptyIconSlot |

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| InputTags / InputRating / Slider | AddOnPaste=false / Hoverable=false / Step=1 |

#### Limitations (excerpt)

Slider and RangeSlider expose their value, range, and step to assistive technology, but do not report a vertical orientation. InputRating uses a single-focus slider role.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| InputTags / InputRating / CheckboxTri | Immutable string-slice / integer / CheckState signals, with native editing or accessibility and Slots |

#### Components › Tags, PIN, rating and mixed checkboxes (excerpt)

InputTags, PinInput, InputRating and CheckboxTri take a theme, value signal and value/getter options, without Context, TagsState or PinState. InputTags uses an immutable string-slice signal; InputRating uses int; CheckboxTri uses CheckState (a native alias). Use Slots instead of UI/Style. App writes and presentation changes are silent. InputTags owns its draft and returns InputTagsElement with a native Input for text operations.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| InputRating | A single-focus slider role instead of the web's radio group |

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
	Value   *ui.Signal[int]
	Changes *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	local := theme.Derive(func(tk nui.Tokens) nui.Tokens { return tk })
	nui.InputRating(local, app.Value, func() nui.InputRatingOptions {
		var parts nui.Slots
		return nui.InputRatingOptions{Label: "Rating", Max: 5, Hoverable: nui.Set(false), Decoration: nui.Decoration{Slots: parts}, OnChange: func(int) { app.Changes.Set(app.Changes.Peek() + 1) }}
	})
	ui.Textf("Rating: %d · Changes: %d", app.Value, app.Changes)
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal(3)
	app.Changes = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputRating · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
