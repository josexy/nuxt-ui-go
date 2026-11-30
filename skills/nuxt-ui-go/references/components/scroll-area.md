<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# ScrollArea

Wrap overflowing content in a scrollable viewport with customizable scrollbars.

- Category: Inputs and selection
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `ScrollArea`
- Types: `ScrollAreaOptions`
- Theme key: `nui.ComponentScrollArea` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Give the returned element a `Height`, `Fill`, or `Grow` to establish the viewport. Use `Direction` for vertical, horizontal, or both-axis scrolling, and pass an independent `ui.ScrollState` per instance to read or control scroll offsets.

## Things to know

- `ScrollArea` builds all children without virtualization, edge fades, or infinite loading; use `Listbox` or `Table` for large datasets.
- Scrollbar width `0` uses the default 6 DIP; a transparent scrollbar hides visuals while keeping its drag target.

## API

```go
// ScrollArea uses a themed wrapper because MyGo reads scrollbar colors from its theme.
// Size the returned wrapper; it is intentionally not a transparent provider.
func ScrollArea(c *ui.Context, t Theme, opts ScrollAreaOptions, content func()) ui.Element
```

### ScrollAreaOptions

```go
type ScrollAreaOptions struct {
	Direction      ScrollDirection
	ScrollbarColor Optional[ui.Color]
	ScrollbarWidth Optional[float32]
	State          *ui.ScrollState
	Decoration
}
```

### Related types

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

ScrollArea scrolls ScrollVertical (default), ScrollHorizontal, or ScrollBoth. Pass a persistent `*ui.ScrollState` to read or set the offsets X and Y in DIP (or call ScrollTo); out-of-range values are clamped, and in RTL X is measured from the right.

**Set Height, Fill, or Grow on the returned element** to constrain its size, and put padding and gaps on the Body part. Root's radius clips the content, and Root draws the theme background unless you set `Root.Background`. ScrollbarColor defaults to BorderAccented and ScrollbarWidth to 6 DIP; a transparent color hides the bar but not its hit area. When an inner area reaches its bound, leftover wheel input scrolls the outer one.

ScrollArea builds all of its content every time and has no virtualization, edge shadows, or infinite loading. For long lists, use Listbox or Table.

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

type example struct{ Scroll ui.ScrollState }

func (s *example) view(c *ui.Context, t nui.Theme) {
	direction := nui.ScrollVertical
	radius := float32(0)

	radius = 16

	options := nui.ScrollAreaOptions{Direction: direction, State: &s.Scroll, ScrollbarWidth: nui.Set(float32(6)), Decoration: nui.Decoration{UI: nui.Styles{nui.Root: {Radius: nui.Set(radius)}}, Style: func(part nui.Slot, e ui.Element) {
		if part == nui.Body {
			e.Label("Scrollable records")
		}
	}}}
	nui.ScrollArea(c.Key("scroll"), t, options, func() {
		for i := range 30 {
			row := ui.Textf(c.Key(i), "Activity item %02d · Scrollable content", i+1).PaddingX(12).Background(t.Elevated)
			if options.Direction == nui.ScrollHorizontal {
				row.Width(180).Height(140)
			} else {
				row.Width(900).Height(40)
			}
		}
	}).Height(240).FillWidth()
	if position := options.State; position != nil {
		ui.Textf(c, "Scroll position: x=%.0f y=%.0f", position.X, position.Y)
		nui.Button(c.Key("end"), t, "Scroll to end", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { position.X, position.Y = position.MaxX, position.MaxY })
		nui.Button(c.Key("start"), t, "Scroll to start", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { position.X, position.Y = 0, 0 })
	} else {
		ui.Text(c, "Attach State to inspect offsets")
	}
}

func main() {
	s := &example{}

	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "ScrollArea · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
