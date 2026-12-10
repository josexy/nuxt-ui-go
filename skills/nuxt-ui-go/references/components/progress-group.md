<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# ProgressGroup

Show multiple progress segments together on one track.

- Category: Themes and basic components
- Functions: `ProgressGroup`
- Types: `ProgressGroupOptions`
- Theme key: `nui.ComponentProgressGroup` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Give each `ProgressSegment` a unique ID, `Value`, and legend `Label` (optional `Icon`, otherwise a colored dot). Use `Build`, which runs once as its row is made, for custom legend rows, and `Slots` on the group or individual segments for colors. Segments are kept by ID, so `Build` content keeps its focus as values change and segments move.

## Things to know

- Each segment clamps to `0–Max`; when the sum exceeds `Max`, segments scale proportionally while legend percentages stay relative to `Max`.
- `Max` defaults to `100` (explicit values must be finite and positive); vertical tracks default to 160 DIP when `Height <= 0`.
- Hiding the legend unmounts custom `Build` controls.

## API

```go
// ProgressGroup shows segments, stacked on one track, and a legend of
// them. Each segment is clamped to 0–Max, and all are shortened in
// proportion when they add up to more. Rows are kept by ID, so a segment's
// Build keeps its focus as values change and segments move.
func ProgressGroup[S ui.ListValue[ProgressSegment], P ProgressGroupProps](t Theme, segments S, props P) ui.Element
```

### ProgressGroupOptions

```go
type ProgressGroupOptions struct {
	Label       string
	Max         Optional[float64]
	Color       Color
	Size        Size
	HideLegend  bool
	Orientation Orientation
	Height      float32 // A vertical track's height: 160 DIP when 0.
	Decoration
}
```

### Related types

```go
type ProgressSegment struct {
	ID, Label string
	Value     float64
	Color     Color
	Icon      *ui.SVG
	// Slots style this segment's parts, over the group's.
	Slots Slots
	// Build replaces the segment's legend row. It runs once, each time
	// the row is made: as the segment's ID appears.
	Build func()
}
```

```go
// ProgressGroupProps is what ProgressGroup takes for its options: options
// set once, or a function giving them.
type ProgressGroupProps interface {
	ProgressGroupOptions | func() ProgressGroupOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Slots` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Indicators, separators, and loading (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Progress / ProgressGroup | Single or segmented progress with sizes, colors, and orientation | Progress: Root, Indicator. ProgressGroup also has Segment, List, Item, Leading, Label, Trailing |

#### Components and parts › Images, avatars, and icons (excerpt)

Every AvatarGroup and ProgressGroup item needs a unique, non-empty ID. `nui.AvatarGroup(theme, items, props)` takes the items as a slice, or a function, signal or memo giving one, and keeps each avatar by its ID as they change or reorder. Its positive `Max` limits the visible avatars and adds a `+n` avatar for the rest. `Overlap: nui.Set(0)` turns the overlap off. The separating ring is an outer shadow in the background color: the `Item` slot changes it with `s.Shadow`, and `s.Shadow(s.BoxShadow{})` removes it.

#### Components and parts › Progress and animation (excerpt)

**ProgressGroup** shows several segments on one track. `nui.ProgressGroup(theme, segments, props)` takes the segments as a slice, or a function, signal or memo giving one, and keeps each segment and its legend row by its ID as values change and segments move. Each value is clamped to 0–Max, and segments are shortened proportionally if their total exceeds Max. A legend appears once any item has a Label, Icon, or Build; Build replaces that item's whole legend row and runs once each time the row is made, and HideLegend removes the legend. Each item's Slots style its Segment, Item, Leading, Label and Trailing over the group's. There is no per-segment role or click event.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| ProgressGroup | `ProgressGroup(theme, segments, props)`: `segments` a `[]ProgressSegment` or a function, signal or memo giving one. A segment's `UI` gives way to `Slots`, and `Build` is a `func()` run once each time its legend row is made |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
}

func (app *model) view(theme nui.Theme) {
	nui.ProgressGroup(theme, []nui.ProgressSegment{{ID: "code", Label: "Code", Value: 45, Icon: lucide.Settings()}, {ID: "tests", Label: "Tests", Value: 30, Color: nui.Info, Icon: lucide.Check()}, {ID: "docs", Label: "Docs", Value: 15, Color: nui.Warning}}, nui.ProgressGroupOptions{Label: "Project progress", Max: nui.Set(float64(100)), Height: 160})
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
		mygo.NewWindow(mygo.WindowOptions{Title: "ProgressGroup · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
