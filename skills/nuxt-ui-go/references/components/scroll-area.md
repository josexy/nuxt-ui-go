<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# ScrollArea

Wrap overflowing content in a scrollable viewport with customizable scrollbars.

- Category: Inputs and selection
- Functions: `ScrollArea`
- Types: `ScrollAreaOptions`
- Theme key: `nui.ComponentScrollArea` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Give the returned element a constrained size with `Style(s.Height(...))` or fill/grow attributes to establish the viewport. Use `Direction` for vertical, horizontal, or both-axis scrolling, and pass an independent state made with `ui.NewScrollState()` per instance to read or control scroll offsets.

While waiting for layout or scrolling smoothly, `x, y, pending := app.Scroll.Target()` reports the requested destination. Read `X()` and `Y()` when `pending` is false. Call `area.KeyboardDismiss()` on the returned element to clear focus and hide the software keyboard when a finger begins panning. The default keeps focus.

## Things to know

- `ScrollArea` builds all children without virtualization, edge fades, or infinite loading; use `Listbox` or `Table` for large datasets.
- Scrollbar width `0` uses the default 6 DIP; a transparent scrollbar hides visuals while keeping its drag target.
- The state binding is chosen at mount. Read offsets in bindings and call `ScrollTo` in handlers. Theme and scrollbar edits keep the native position; keyboard navigation reveals the caret.

## API

```go
// ScrollArea sizes a themed wrapper around a native scroll container.
// State can inspect/control scrolling; nil keeps it local to this instance.
func ScrollArea[P ScrollAreaProps](t Theme, props P, content func()) ui.Element
```

### ScrollAreaOptions

```go
type ScrollAreaOptions struct {
	Direction      ScrollDirection
	ScrollbarColor Optional[s.Color]
	ScrollbarWidth Optional[float32]
	// State is an optional native state created with ui.NewScrollState.
	// Its binding is chosen at mount; its values remain reactive.
	State *ui.ScrollState
	Decoration
}
```

### Related types

```go
type ScrollAreaProps interface {
	ScrollAreaOptions | func() ScrollAreaOptions
}
```

```go
type ScrollDirection uint8

const (
	ScrollVertical ScrollDirection = iota
	ScrollHorizontal
	ScrollBoth
)
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### Popover and ScrollArea

##### ScrollArea: give content a scrolling region

ScrollArea scrolls ScrollVertical (default), ScrollHorizontal, or ScrollBoth. Pass a persistent `State: ui.NewScrollState()` to inspect offsets through `X()` and `Y()` in bindings, and call `ScrollTo(x, y)` in handlers; out-of-range values are clamped, and in RTL X is measured from the right.

**Constrain the returned element with `Style(s.Height(...))`, fill or grow attributes** to constrain its size, and put padding and gaps on the Body part. Root's radius clips the content, and Root draws the theme background unless you set a `Root` slot background. ScrollbarColor defaults to BorderAccented and ScrollbarWidth to 6 DIP; a transparent color hides the bar but not its hit area. When an inner area reaches its bound, leftover wheel input scrolls the outer one.

The state binding is chosen at mount. Keyboard navigation reveals the focused caret; theme, palette and scrollbar changes preserve the user's position.

`Target()` reports a requested scroll destination while the view waits for layout or moves toward it. Once the scroll settles or is interrupted, use the actual offsets. For a touch interface, call `KeyboardDismiss()` on the returned area to clear focus and hide the software keyboard when a finger starts panning. The default keeps focus.

```go
scroll := ui.NewScrollState()
nui.ScrollArea(theme, nui.ScrollAreaOptions{State: scroll}, func() {
    for i := range 40 {
        ui.Textf("Message %d", i+1)
    }
}).Style(s.Height(180)).KeyboardDismiss()
nui.Button(theme, "Scroll to top", nui.ButtonOptions{}).OnClick(func() {
    scroll.ScrollTo(0, 0, ui.Smooth)
})
ui.Text(func() string {
    x, y, pending := scroll.Target()
    if !pending {
        x, y = scroll.X(), scroll.Y()
    }
    return fmt.Sprintf("Position (%.0f, %.0f)", x, y)
})
```

ScrollArea builds its content once and has no virtualization, edge shadows, or infinite loading. For long lists, use Listbox or Table.

### Forms, dates, and data components

#### Calendar, InputDate, and InputTime › Calendar and RangeCalendar (excerpt)

Calendar's arrows move the cursor without choosing. Enter, Space or a click chooses the day. PageUp/PageDown moves by month, with Shift by year. Home/End goes to the beginning/end of the month. Native regional formats determine the first weekday and localized day/month names. RangeCalendar shows one to three months through `Months` (zero means one) and pages by that number. Wrap multiple months in a horizontal ScrollArea when the available width is small. The first choice previews a range. The second completes it and calls OnChange once if the range changed.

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
	Scroll *ui.ScrollState
}

func (app *model) view(theme nui.Theme) {
	nui.ScrollArea(theme, func() nui.ScrollAreaOptions {
		radius := float32(0)
		radius = 16
		return nui.ScrollAreaOptions{Direction: nui.ScrollVertical, State: app.Scroll, ScrollbarWidth: nui.Set(float32(6)), Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Radius(radius)}}}
	}, func() {
		for i := range 30 {
			ui.Textf("Activity item %02d — Scrollable content", i+1).Style(s.Padding(0, 12), theme.Style(func(t nui.Tokens) s.Attr { return s.Background(t.Elevated) }), s.Dynamic(func() s.Attr {
				if nui.ScrollVertical == nui.ScrollHorizontal {
					return s.Of(s.Width(180), s.Height(140))
				}
				return s.Of(s.Width(900), s.Height(40))
			}))
		}
	}).Style(s.Height(240), s.Width(s.Fill))
	ui.Text(func() string { return fmt.Sprintf("Scroll position: x=%.0f y=%.0f", app.Scroll.X(), app.Scroll.Y()) })
	nui.Button(theme, "Scroll to end", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Scroll.ScrollTo(ui.Untrack(app.Scroll.MaxX), ui.Untrack(app.Scroll.MaxY)) })
	nui.Button(theme, "Scroll to start", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Scroll.ScrollTo(0, 0) })
}

func main() {
	app := &model{}
	app.Scroll = ui.NewScrollState()
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "ScrollArea · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
