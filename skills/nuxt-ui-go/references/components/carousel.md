<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Carousel

Page through cards by dragging, buttons, keyboard, or autoplay.

- Category: Advanced interaction and layout
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Carousel`
- Types: `CarouselOptions`, `CarouselItem`, `CarouselState`
- Theme key: `nui.ComponentCarousel` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Keep `CarouselState` persistent and track the active page via `Index`; each item needs a stable `ID` and synchronous `Build` callback. `Arrows` and `Dots` default to `false` (this demo enables dots). `Wrap` loops buttons, keys, and autoplay while drags remain bounded.

## Things to know

- Single-page native carousel without drag-free mode, multi-slide groups, or Embla plugins; transitions snap immediately under reduced motion.
- `Active` gates autoplay only and never disables manual navigation; autoplay pauses automatically when offscreen, under reduced motion, or with animations off.
- `Build` runs for the current slide and its neighbors (non-current slides are inert); trigger side effects from actions only.

## API

```go
func Carousel(c *ui.Context, t Theme, s *CarouselState, items []CarouselItem, o CarouselOptions) ui.Element
```

### CarouselOptions

```go
type CarouselOptions struct {
	Label    string
	Height   float32
	Active   Optional[bool]
	Autoplay time.Duration
	// Wrap wraps explicit/automatic next and previous actions; drag stays bounded.
	Wrap                         bool
	Orientation                  Orientation
	Arrows                       Optional[bool]
	Dots                         bool
	Prev, Next                   *ButtonOptions
	PrevIcon, NextIcon           *ui.SVG
	WatchDrag, StopOnInteraction Optional[bool]
	OnChange                     func(int)
	Decoration
}
```

### CarouselItem

```go
type CarouselItem struct {
	ID, Label string
	Build     func(*ui.Context, Theme)
	Decoration
}
```

### CarouselState

```go
type CarouselState struct {
	Index  int
	Paused bool
	// contains filtered or unexported fields
}
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Carousel and Marquee

##### Carousel: switch content page by page

CarouselItem has a stable ID, a Label, and a Build; your app can control `CarouselState.Index` and `Paused`. The current item and its neighbors are built, so never start business operations in Build.

| Action or option | Behavior |
| --- | --- |
| Dragging | Follows the pointer; moving more than 20% of the viewport, or faster than 600 DIP/s, changes the page |
| Page changes | At Full, slide over 200 ms in the direction of travel; a jump of several pages slides across one page. Otherwise immediate |
| Previous / Next, arrow keys, Home / End | Navigate by page |
| Arrows / Dots | Show the buttons and dot navigation |
| Wrap | Buttons, keys, and autoplay wrap; dragging stops at the ends |
| WatchDrag | Default true; false disables dragging |
| Autoplay / StopOnInteraction | A positive interval enables autoplay. By default, manual navigation pauses it (`Paused = true`) |

Autoplay also stops while hovered or focused, disabled, inactive (`Active: false`), invisible, in an inactive window, under reduced motion, or at Off. The position is exposed to assistive technology as a value such as "Slide 1 of 3", with no visible counter. Index is positional, and removing items clamps it. OnChange fires when the user or autoplay changes the index. The default buttons sit 16 DIP inside the viewport, so leave room for them.

There are no Embla free dragging, slide groups, auto height, or plugins, and dots are not a full ARIA tablist.

##### Stopping animation when hidden

Neither component uses timer goroutines or rebuilds on every frame. Both stop when what they show is scrolled out of view, clipped, or kept mounted in a hidden panel. A window out of sight draws no frames, so they stand still until it shows again. Which windows count as out of sight depends on the platform: a window covered by others on Windows or Linux, or any window under Wayland, keeps drawing. Set `Active: false` for content you hide by other means.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Carousel | CarouselState | Root, Body, Item, Previous, Next, Actions, List, Indicator, Trigger, EmptySlot |

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Carousel / FileUpload | Arrows=false / Layout=UploadGrid; Dropzone, Interactive, FileDelete, and Preview true; PreviewHeight 320 DIP |

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| Carousel / Splitter | Carousel buttons, keys, and autoplay can wrap, but dragging stops at the ends; jumping several pages slides across one page. No Embla plugins or ARIA tablist. Splitter has exactly two panes |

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
	Carousel nui.CarouselState
	Drafts   [3]string
	Hidden   [3]bool
	Changes  int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	ids := []string{"one", "two", "three"}
	titles := []string{"Design", "Build", "Share"}
	descriptions := []string{"Start with a focused idea.", "Compose native Go components.", "Publish your work."}
	items := []nui.CarouselItem{}
	for i, id := range ids {
		if s.Hidden[i] {
			continue
		}
		items = append(items, nui.CarouselItem{ID: id, Label: titles[i], Build: func(c *ui.Context, t nui.Theme) {
			ui.Text(c, titles[i]).FontSize(18)
			ui.Text(c, descriptions[i])
			nui.Input(c.Key("draft"), t, &s.Drafts[i], nui.InputOptions{Label: "Preview " + titles[i] + " draft", Placeholder: "Keep a draft"})
			nui.Button(c.Key("remove"), t, "Remove "+titles[i], nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { s.Hidden[i] = true })
		}})
	}
	o := nui.CarouselOptions{Label: "Slides", Height: 220, Orientation: nui.Horizontal, Dots: true, WatchDrag: nui.Set(true), StopOnInteraction: nui.Set(true), Active: nui.Set(true), OnChange: func(int) { s.Changes++ }}
	o.UI = nui.Styles{}
	if o.Orientation == nui.Vertical {
		o.Height = 280
	}
	if o.Arrows.Set {
		if o.Arrows.Value {
			if o.Orientation == nui.Vertical {
				o.UI[nui.Item] = nui.PartStyle{PaddingY: nui.Set(float32(64))}
			} else {
				o.UI[nui.Item] = nui.PartStyle{PaddingX: nui.Set(float32(64))}
			}
		}
	}

	direction := ui.LeftToRight

	ui.Column(c.Key("direction")).Direction(direction).Disabled(false).Children(func() { nui.Carousel(c.Key("carousel"), t, &s.Carousel, items, o) })
	nui.Button(c.Key("restore"), t, "Restore slides", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Hidden = [3]bool{}; s.Carousel.Index = 0 })
	ui.Textf(c, "Index: %d · Changes: %d · Paused: %t", s.Carousel.Index, s.Changes, s.Carousel.Paused)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Carousel · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
