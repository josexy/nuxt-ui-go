<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Progress

Show task completion progress or ongoing activity.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Progress`
- Types: `ProgressOptions`
- Theme key: `nui.ComponentProgress` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pass the completed amount (`Max` defaults to `100`; values are clamped to `0–Max`). Enable `Indeterminate` when progress is unknown. Compose a separate `Text` widget if you want an on-screen percentage.

## Things to know

- An explicit `Max` must be finite and positive (otherwise it panics); non-finite values clamp to `0`.
- Indeterminate mode supports 4 presets (`Animation`, shared with `Table`); reduced motion pulses the full track, and animations off stays centered.
- Set `UI[Indicator].Background` for custom fill colors. Step arrays from Nuxt UI are not supported.

## API

```go
func Progress(c *ui.Context, t Theme, value float64, opts ProgressOptions) ui.Element
```

### ProgressOptions

```go
type ProgressOptions struct {
	Label                   string
	Color                   Color
	Size                    Size
	Max                     Optional[float64]
	Indeterminate, Vertical bool
	Orientation             Orientation
	Inverted                bool
	Animate                 Optional[bool]
	// Animation is how an indeterminate indicator moves: LoadingCarousel by
	// default, LoadingCarouselInverse, LoadingSwing or LoadingElastic.
	Animation LoadingAnimation
	Decoration
}
```

### Related types

```go
// LoadingAnimation is how an indeterminate bar moves, as Nuxt UI's Progress
// animation presets: Progress's indicator and Table's loading bar.
type LoadingAnimation uint8

const (
	// LoadingCarousel slides a half-length indicator from the start to the end.
	LoadingCarousel LoadingAnimation = iota
	// LoadingCarouselInverse slides it from the end to the start.
	LoadingCarouselInverse
	// LoadingSwing swings it to the end and back.
	LoadingSwing
	// LoadingElastic grows it from the middle to the whole track and back.
	LoadingElastic
)
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Indicators, separators, and loading (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Progress / ProgressGroup | Single or segmented progress with sizes, colors, and orientation | Progress: Root, Indicator. ProgressGroup also has Segment, List, Item, Leading, Label, Trailing |

#### Components and parts › Progress and animation

**Skeleton**'s default height follows the text scale; explicit sizes do not. Call FillWidth on the returned element to fill the parent. The pulse fades its background once per `Motion.Pulse`, continues under reduced motion, and stops with `Animate: nui.Set(false)` or at Off. Set its color with `UI[Root].Background`. Your app decides when to show and hide placeholders.

**Progress**'s Max defaults to 100; a non-positive or non-finite Max panics, and a non-finite value counts as 0. Label is the accessible name; compose visible percentage text yourself. Progress only displays the value you pass and has no change callback.

| Option | Behavior |
| --- | --- |
| `Indeterminate` / `Animation` | A two-second cycle along one of Nuxt UI's presets: `LoadingCarousel` (default), `LoadingCarouselInverse`, `LoadingSwing`, or `LoadingElastic`. An out-of-range value panics. Under reduced motion the bar spans the track and pulses; at Off it stays still at half length |
| Determinate value | Moves to the new amount over 200 ms at Full; otherwise changes at once |
| `Orientation` / `Inverted` | Horizontal progress fills from the start of the text direction; vertical is 160 DIP tall and fills from the top. Inverted reverses it |
| `UI[Indicator].Background` | The fill color; other Indicator fields have no effect |

**ProgressGroup** shows several segments on one track. Each value is clamped to 0–Max, and segments are shortened proportionally if their total exceeds Max. A legend appears once any item has a Label, Icon, or Build; Build replaces that item's whole legend row, and HideLegend removes the legend. Each item's UI overrides the group's parts of the same name. There is no per-segment role or click event.

**When animations stop:** a continuous animation requests frames only while it is visible. It stops when it scrolls out of view, unmounts, has Animate turned off, or the level is Off. A color transition rebuilds the view on each frame it runs (about ten builds over 150 ms), so an app with an expensive view can set `Motion.Transition` to 0. No component uses timer goroutines.

### Advanced interaction, charts, and layout

#### FileUpload and resource ownership › The component handles selection and state; your app handles transfer (excerpt)

`FileUploadState.Files` holds metadata, not open files: Path, Name, MIME, Size, status, Progress (0–1), Error, and an optional Avatar. Add assigns stable IDs and ignores duplicate paths; if you assign Files directly, provide unique IDs yourself. The component does not load preview images.

### Forms, dates, and data components

#### Table › Filtering and scope (excerpt)

EmptyText and BuildEmpty set the empty content. Loading shows a loading bar over the existing data (LoadingColor, and LoadingAnimation with Progress's presets); with no data, BuildLoading replaces the empty content. Caption describes the table to assistive technology, and BuildCaption shows a visible title. Height defaults to 320 DIP; the header stays fixed while the body scrolls.

### Overlays, menus, and navigation

#### Toast › IDs, duration, and actions (excerpt)

| Option | Behavior |
| --- | --- |
| Progress / ProgressOptions | The countdown bar; `Progress: nui.Set(false)` hides it |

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

type example struct{}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Progress(c.Key("progress"), t, 60, nui.ProgressOptions{Label: "Progress", Max: nui.Set(float64(100)), Orientation: nui.Horizontal, Animation: nui.LoadingCarousel})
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Progress · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
