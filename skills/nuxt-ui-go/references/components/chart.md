<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Chart

Visualize data as line, bar, area, or donut charts.

- Category: Advanced interaction and layout
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Chart`
- Types: `ChartOptions`, `ChartSelection`
- Theme key: `nui.ComponentChart` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Keep `ChartState` persistent and populate it with `SetCategories`, `SetData`, `SetTimeData`, or `SetSlices`. Interactive legends appear automatically when there are multiple series or slices. `Height` defaults to 300 DIP (or use `AspectRatio` when height is unset).

## Things to know

- Drawn natively with MyGo; also supports scatter, pie, and numeric/time axes.
- `Height` covers the plot and axes only, with legends, titles, and the summary line taking extra space. Explicit `DonutInnerRadius` overrides `Thickness`.
- `ChartSelection` identifies an X column or slice; `YLabel` renders horizontally above the plot.

## API

```go
func Chart(c *ui.Context, t Theme, s *ChartState, o ChartOptions) ui.Element
```

### ChartOptions

```go
type ChartOptions struct {
	Label, Description, EmptyText string
	XLabel, YLabel                string
	Kind                          ChartKind
	Curve                         ChartCurve
	// Stack applies to bars and areas; other types ignore it.
	Stack                           ChartStackMode
	Height, Width, AspectRatio      float32
	XAxis, YAxis, Tooltip           Optional[bool]
	TooltipOptions                  *TooltipOptions
	Points                          bool
	Colors                          []ui.Color
	Thickness                       Optional[float32]
	Legend, InteractiveLegend, Grid Optional[bool]
	FormatX, FormatY                func(float64) string
	FormatTime                      func(time.Time) string
	// Animate defaults to true and respects theme/system reduced motion.
	Animate                 Optional[bool]
	AnimationDuration       time.Duration     // default 350ms
	BarPadding              Optional[float32] // category band inner padding, default .25
	DonutInnerRadius        Optional[float64] // Explicit fraction overrides Thickness.
	SlicePadding            Optional[float64] // angle in radians, default .02
	LineWidth, PointSize    Optional[float32]
	OnLegendChange          func(id string, visible bool)
	OnFocusChange, OnSelect func(ChartSelection)
	Center                  func(*ui.Context, Theme)
	Decoration
}
```

### ChartSelection

```go
// ChartSelection identifies the focused X row or radial slice. Index is -1 when
// nothing is focused; SliceID is empty for Cartesian charts.
type ChartSelection struct {
	Index   int
	SliceID string
}
```

### Related types

```go
// ChartState owns copied data and per-window selection, visibility and animation.
// SetData, SetCategories and SetTimeData replace Cartesian data; SetSlices replaces
// radial data independently. Publish worker-prepared state through Window.Update;
// never mutate a state while a view is using it, or copy an already rendered state.
type ChartState struct {
	Selected      int
	SelectedSlice string
	// contains filtered or unexported fields
}

// Prepare prewarms the default line chart cache. Other options are prepared by Chart.
func (s *ChartState) Prepare(width int)

func (s *ChartState) SampleCount() int

func (s *ChartState) SeriesVisible(id string) bool

// SetCategories sets a band axis with unique, nonempty category labels.
func (s *ChartState) SetCategories(labels []string, series []ChartSeries) error

// SetData sets a shared numeric X axis. NaN/Inf Y values are gaps, not zeros.
// An error leaves the previous data and visibility unchanged.
func (s *ChartState) SetData(xs []float64, series []ChartSeries) error

// SetSeriesVisible returns whether a known series changed visibility.
// Visibility follows the ID across data updates and reordering.
func (s *ChartState) SetSeriesVisible(id string, visible bool) bool

func (s *ChartState) SetSliceVisible(id string, visible bool) bool

func (s *ChartState) SetSlices(values []ChartSlice) error

// SetTimeData sets a strictly increasing time axis; ticks use the first time's location.
func (s *ChartState) SetTimeData(times []time.Time, series []ChartSeries) error

func (s *ChartState) SliceVisible(id string) bool
```

```go
type ChartKind uint8

const (
	ChartLine ChartKind = iota
	ChartBar
	ChartArea
	ChartScatter
	ChartPie
	ChartDonut
)
```

```go
type ChartCurve uint8

const (
	ChartCurveLinear ChartCurve = iota
	ChartCurveMonotone
	ChartCurveStepAfter
	ChartCurveStepBefore
	ChartCurveStep
)
```

```go
type ChartStackMode uint8

const (
	ChartStackNone ChartStackMode = iota
	ChartStackStandard
	ChartStackNormalized
	ChartStackCenter
)
```

```go
type ChartSeries struct {
	ID, Label string
	Values    []float64
	Color     Color
}
```

```go
// ChartSlice is one independently named and colored pie/donut segment.
// Values must be finite and nonnegative. Zero values remain in the legend.
type ChartSlice struct {
	ID, Label string
	Value     float64
	Color     Color
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `TooltipOptions` → [tooltip.md](tooltip.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Chart

##### Prepare the data, then draw the chart

Chart draws with MyGo's `ui/chart` and adds theming, interactive legends, and animation. Give each chart its own ChartState, and do not share it with background code. Call the setters when data is initialized or changes, and check the error:

```go
err := state.Activity.SetCategories([]string{"Jan", "Feb", "Mar"}, []nui.ChartSeries{
    {ID: "build", Label: "Builds", Values: []float64{30, 45, 38}},
    {ID: "review", Label: "Reviews", Values: []float64{12, 19, 16}},
})
if err != nil {
    return err
}
```

Then create the chart in the view:

```go
nui.Chart(c, theme, &state.Activity, nui.ChartOptions{
    Label: "Activity",
    Kind: nui.ChartArea,
    Curve: nui.ChartCurveMonotone,
    Stack: nui.ChartStackStandard,
    Height: 240,
    AnimationDuration: 400 * time.Millisecond,
})
```

##### Chart types and data APIs

| Need | API |
| --- | --- |
| Chart kinds | ChartLine, ChartBar, ChartArea, ChartScatter, ChartPie, ChartDonut |
| Numeric / category / time X axis | `SetData(xs, series)`: finite, strictly increasing X. `SetCategories(labels, series)`: unique labels. `SetTimeData(times, series)`: increasing times |
| Pie and donut data | `SetSlices([]ChartSlice)`: finite, non-negative values |
| Curves | ChartCurveLinear, ChartCurveMonotone, ChartCurveStepAfter, ChartCurveStepBefore, ChartCurveStep |
| Stacking (bar and area) | ChartStackNone, ChartStackStandard, ChartStackNormalized, ChartStackCenter |

Each setter validates before copying, so an error keeps the old data. Series and slice IDs must be unique and non-empty, and each series must match the X length; a NaN or Inf Y value marks a gap. One state can hold both kinds of data, and Kind picks which to draw.

##### Axes, colors, and stacking

The Y axis always includes 0. Default series colors cycle through Primary, blue, violet, amber, rose, and cyan, fading toward the background on later rounds; set Colors or a series' Color to override. Numbers are formatted with Go (FormatX, FormatY, FormatTime), not browser Intl. XAxis, YAxis, and Grid toggle the axes and grid lines, and XLabel and YLabel add titles. In RTL, the X axis runs right to left.

The plot area is Height tall (300 DIP by default); with Height unset, a positive AspectRatio derives it from the width. The legend and titles add to it. Width follows the parent unless set. `Points: true` shows data points on line charts. A donut's Thickness defaults to 24 DIP, and Center builds content in its middle.

##### Legends and data selection

When Legend is unset, a legend appears only with more than one series or slice. Clicking or pressing Space or Enter on an entry toggles it; OnLegendChange reports user toggles, and SeriesVisible/SetSeriesVisible and SliceVisible/SetSliceVisible query and change visibility. Hiding a series recomputes the axes and stacking. `InteractiveLegend: false` makes the legend display-only.

Cartesian charts select the nearest X row by pointer or with Left, Right, Home, End, and Escape; pie and donut charts select slices. The tooltip (TopCenter, no delay) and the description line show raw values. OnFocusChange reports changes of the selected row or slice, and OnSelect a click or Enter/Space. `ChartSelection.Index` is the row or slice index, -1 for none. A keyboard selection is announced once; pointer selection is not.

##### Animation

Animate is on by default (350 ms), only at the Full level; the first display does not animate. Matching data is interpolated, and structural changes cross-fade. An update mid-animation continues from the current frame. `Animate: nui.Set(false)` shows changes at once.

##### Large data and limits

The sampling width is capped at 2,048 and recomputed only when the data, visibility, size, or geometry changes. Dense series use min-max sampling, so detail within one pixel can be dropped; aggregate business data yourself if you need sums or averages.

Chart is modeled on Nuxt UI's TanStack Charts but uses MyGo's `ui/chart`. There are no dual or logarithmic axes, brush zoom, or touch gestures; compose `ui/chart` directly for custom marks.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Chart | ChartState | Root, Body, Item (legend), Label, Description, EmptySlot, List, Indicator, XAxisSlot, YAxisSlot, CenterSlot |

### Compatibility and known limitations

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Chart | Six chart types; category, value, and time axes; stacking; interactive legends; RTL; selection | No arbitrary TanStack definitions, dual or logarithmic axes, or brush zoom |

#### Accessibility and motion (excerpt)

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Chart                        nui.ChartState
	Slices                       nui.ChartState
	Focuses, Selections, Legends int
	Last                         string
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	kind := nui.ChartLine
	chart := &s.Chart
	if kind == nui.ChartPie || kind == nui.ChartDonut {
		chart = &s.Slices
	}
	o := nui.ChartOptions{Label: "Weekly activity", Description: "Daily views and visits", Kind: kind, XAxis: nui.Set(true), YAxis: nui.Set(true), XLabel: "Weekday", YLabel: "Events", Tooltip: nui.Set(true), Thickness: nui.Set(float32(24)), OnFocusChange: func(nui.ChartSelection) { s.Focuses++ }, OnSelect: func(point nui.ChartSelection) {
		s.Selections++
		s.Last = fmt.Sprintf("Activated index %d / slice %s", point.Index, point.SliceID)
	}, OnLegendChange: func(string, bool) { s.Legends++ }}

	direction := ui.LeftToRight

	ui.Column(c.Key("direction")).Direction(direction).Children(func() { nui.Chart(c.Key("chart"), t, chart, o) })
	ui.Textf(c, "Focus changes: %d · Selections: %d · Legend changes: %d", s.Focuses, s.Selections, s.Legends)
	ui.Text(c, s.Last)
}

func main() {
	s := &example{}

	if err := s.Chart.SetCategories([]string{"Mon", "Tue", "Wed", "Thu", "Fri"}, []nui.ChartSeries{{ID: "views", Label: "Views", Values: []float64{25, 42, 35, 65, 80}}, {ID: "visits", Label: "Visits", Values: []float64{15, 24, 20, 45, 55}}}); err != nil {
		panic(err)
	}
	if err := s.Slices.SetSlices([]nui.ChartSlice{{ID: "go", Label: "Go", Value: 55}, {ID: "web", Label: "Web", Value: 30}, {ID: "docs", Label: "Docs", Value: 15}}); err != nil {
		panic(err)
	}
	s.Last = "No activation"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Chart · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
