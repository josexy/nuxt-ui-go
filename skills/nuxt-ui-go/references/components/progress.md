<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Progress

Show task completion progress or ongoing activity.

- Category: Themes and basic components
- Functions: `Progress`
- Types: `ProgressOptions`
- Theme key: `nui.ComponentProgress` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pass the completed amount: a constant, or a `*ui.Signal[float64]`, `*ui.Memo[float64]` or function the bar follows (`Max` defaults to `100`; values are clamped to `0–Max`). Enable `Indeterminate` when progress is unknown. Compose a separate `Text` widget if you want an on-screen percentage.

## Things to know

- An explicit `Max` must be finite and positive (otherwise it panics); non-finite values clamp to `0`.
- Indeterminate mode supports 4 presets (`Animation`, shared with `Table`); reduced motion pulses the full track, and animations off stays centered.
- Set a constant `s.Background` in the `Indicator` slot for a custom fill color: the fill is painted, so give the options as a function to follow the theme. Step arrays from Nuxt UI are not supported.

## API

```go
// Progress shows value, from 0 to Max, as a bar. A new value slides there
// over 200 ms at Full, and shows at once otherwise. Indeterminate, it plays
// Animation at Full, pulses across the track at Reduced, and shows a
// still, centred half at Off. The indicator is painted: its frames run no
// binding.
func Progress[V ui.FloatValue, P ProgressProps](t Theme, value V, props P) ui.Element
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
// ProgressProps is what Progress takes for its options: options set once,
// or a function giving them.
type ProgressProps interface {
	ProgressOptions | func() ProgressOptions
}
```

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

**Skeleton**'s default height follows the text scale; explicit sizes do not. Add `.Style(s.Width(s.Fill))` to the returned element to fill the parent. The pulse fades the whole placeholder once per `Motion.Pulse`, at paint, running no binding; it continues under reduced motion, and stops with `Animate: nui.Set(false)` or at Off. Set its color with `s.Background` in the `Root` slot, or on the returned element. Your app decides when to show and hide placeholders.

`nui.Progress(theme, value, props)` takes the value as a number, or a function, signal or memo giving one, and `ProgressOptions` or a function returning them. **Progress**'s Max defaults to 100; a non-positive or non-finite Max panics, and a non-finite value counts as 0. Label is the accessible name; compose visible percentage text yourself. Progress only displays the value you pass and has no change callback. Its indicator is painted: a new value, a preset's frames and the pulse run no binding and make nothing.

| Option | Behavior |
| --- | --- |
| `Indeterminate` / `Animation` | A two-second cycle along one of Nuxt UI's presets: `LoadingCarousel` (default), `LoadingCarouselInverse`, `LoadingSwing`, or `LoadingElastic`. An out-of-range value panics. Under reduced motion the bar spans the track and pulses; at Off it stays still at half length |
| Determinate value | Moves to the new amount over 200 ms at Full; otherwise changes at once |
| `Orientation` / `Inverted` | Horizontal progress fills from the start of the text direction; vertical is 160 DIP tall and fills from the top. Inverted reverses it |
| `s.Background` in the `Indicator` slot | The fill color; other Indicator attributes have no effect. The fill is painted, so it takes only a constant background, not `theme.Style`: give the options as a function to follow the theme |

**ProgressGroup** shows several segments on one track. `nui.ProgressGroup(theme, segments, props)` takes the segments as a slice, or a function, signal or memo giving one, and keeps each segment and its legend row by its ID as values change and segments move. Each value is clamped to 0–Max, and segments are shortened proportionally if their total exceeds Max. A legend appears once any item has a Label, Icon, or Build; Build replaces that item's whole legend row and runs once each time the row is made, and HideLegend removes the legend. Each item's Slots style its Segment, Item, Leading, Label and Trailing over the group's. There is no per-segment role or click event.

**When animations stop:** color transitions, spinners, the Skeleton pulse and Progress's indicator run at paint and run no binding. Progress's indeterminate indicator is painted, so it asks for no frames while it is out of view, unless it sits in a `ui.Show`, `ui.For` or `ui.DynamicOn`: MyGo paints what those hold out of view too. Spinners and the Skeleton pulse are MyGo animated values: they ask for frames while they play, in view or not, until they unmount, their Loading or Animate is turned off, or the level is Off. No component uses timer goroutines.

### Advanced interaction, charts, and layout

#### FileUpload and resource ownership › The component handles selection and state; your app handles transfer (excerpt)

`FileUpload(theme, state, options)` takes a state created outside the view by `NewFileUploadState()` and Options as a value or getter. `FileUploadState.Files` is a `*ui.Signal[[]UploadFile]`, and Error is a string signal. Files holds metadata, not open files: Path, Name, MIME, Size, status, Progress (0–1), Error, and an optional Avatar. Add assigns stable IDs and ignores duplicate paths; when publishing an immutable snapshot with Files.Set, provide unique, non-empty IDs yourself. Keep one State per mounted instance/window; it contains no Context or Element. The component does not load preview images.

### Forms, dates, and data components

#### Table › Filtering and scope (excerpt)

EmptyText and BuildEmpty set the empty content. Loading shows a loading bar over existing data; LoadingColor and LoadingAnimation configure it using Progress's presets. With no data, BuildLoading replaces the empty content. Caption supplies an accessible description and BuildCaption makes a visible title. Content callbacks run once per mount. Height defaults to 320 DIP; the header stays above the scrolling body and is unaffected by RowHeight changes.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Progress | `Progress(theme, value, props)`: `value` a number or a function, signal or memo giving one. The fill color is a constant `s.Background` in the `Indicator` slot, in place of `UI[Indicator].Background` |

#### Components › Toast (excerpt)

Removed: Progress/ProgressOptions and ToastProgressOptions, Limit, Actions/ToastActionOptions, Avatar/Icon, Orientation, Close/CloseOptions/CloseIcon and per-toast UI/Style/Decoration. Put common Slots on ToastViewport. Native queuing, newest-three display, pause, expiry and callbacks are used directly; there is no countdown or replacement queue. Put richer interactive content in application UI.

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
}

func (app *model) view(theme nui.Theme) {
	nui.Progress(theme, 60, nui.ProgressOptions{Label: "Progress", Max: nui.Set(float64(100)), Animation: nui.LoadingCarousel})
}

func main() {
	app := &model{}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Progress · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
