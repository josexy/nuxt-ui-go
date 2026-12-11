<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Chart

Visualize data as line, bar, area, or donut charts.

- Category: Advanced interaction and layout
- Functions: `Chart`, `NewChartState`
- Types: `ChartOptions`, `ChartSelection`, `ChartState`, `ChartSeries`, `ChartSlice`
- Theme key: `nui.ComponentChart` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Create NewChartState() in the application model. SetCategories, SetData, SetTimeData and SetSlices copy and validate input; publish updates on the UI thread. The state keeps Cartesian and radial data independently. Selected is an index signal (-1 means none), and SelectedSlice is an ID signal. Call Chart(theme, state, options) with a value or getter; replace UI/Style with Slots.

#### Drawing and lifetime

The native Plot retains its area and updates axis labels. Data, options, theme and selection subscriptions request Repaint; Draw only reads snapshots and paints. Native painter frame requests support bounded geometry transitions at Full, stop after settlement and do not run bindings every frame. Reduced/Off settle spatial changes immediately. Native tooltips own timing and placement. Each instance owns elements, pointer state and animation; application state contains no Context or Element.

## Things to know

- Numeric X must be finite and strictly increasing; category labels and series/slice IDs must be unique and nonempty. Invalid setters leave existing data unchanged. Nonfinite Y values are gaps.
- Series and slice visibility follows stable IDs across reordering; direct application visibility/selection/data writes do not invoke user callbacks.
- Lines, bars, areas, scatter, pie/donut, time/category axes, stack modes, optional points and explicit colors are retained. Geometry is downsampled to a bounded viewport-dependent workload.
- Center takes func(Theme) and runs once per mounted region. Keep changing text in bindings. Native theme styling is scoped to each chart; the component does not replace the window theme.
- This is a native chart facade rather than the web chart engine; browser fonts/input and OS assistive behavior have separate verification limits.

## API

```go
func Chart[P ChartProps](t Theme, state *ChartState, props P) ui.Element
```

### ChartOptions

```go
type ChartOptions struct {
	Label, Description, EmptyText   string
	XLabel, YLabel                  string
	Kind                            ChartKind
	Curve                           ChartCurve
	Stack                           ChartStackMode
	Height, Width, AspectRatio      float32
	XAxis, YAxis, Tooltip           Optional[bool]
	TooltipOptions                  *TooltipOptions
	Points                          bool
	Colors                          []s.Color
	Thickness                       Optional[float32]
	Legend, InteractiveLegend, Grid Optional[bool]
	FormatX, FormatY                func(float64) string
	FormatTime                      func(time.Time) string
	Animate                         Optional[bool]
	AnimationDuration               time.Duration
	BarPadding                      Optional[float32]
	DonutInnerRadius, SlicePadding  Optional[float64]
	LineWidth, PointSize            Optional[float32]
	OnLegendChange                  func(id string, visible bool)
	OnFocusChange, OnSelect         func(ChartSelection)
	Center                          func(Theme)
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

### ChartState

```go
// ChartState owns copied data, selection signals and visibility by stable ID.
// Initialize it with NewChartState outside the view. Publish setters on the UI
// thread, including worker results via Context.Post or Window.Update.
// Native elements and animation belong to each mounted Chart, never this model.
type ChartState struct {
	Selected      *ui.Signal[int]
	SelectedSlice *ui.Signal[string]
	// contains filtered or unexported fields
}

func NewChartState() *ChartState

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

### ChartSeries

```go
type ChartSeries struct {
	ID, Label string
	Values    []float64
	Color     Color
}
```

### ChartSlice

```go
// ChartSlice is one independently named and colored pie/donut segment.
// Values must be finite and nonnegative. Zero values remain in the legend.
type ChartSlice struct {
	ID, Label string
	Value     float64
	Color     Color
}
```

### Related types

```go
type ChartProps interface {
	ChartOptions | func() ChartOptions
}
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

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `TooltipOptions` → [tooltip.md](tooltip.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Chart

##### Prepare the data, then draw the chart

Chart draws with MyGo's `ui/chart` and adds theming, interactive legends, and animation. Create each chart's own state with `NewChartState()` outside the view. Selected and SelectedSlice are signals; the model stores copied data and visibility by ID, while the mounted component owns elements, pointer state and animation. Do not share mutable state with background code. Call the setters when data is initialized or changes, and check the error:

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
nui.Chart(theme, state.Activity, nui.ChartOptions{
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

The plot area is Height tall (300 DIP by default); with Height unset, a positive AspectRatio derives it from the width. The legend and titles add to it. Width follows the parent unless set. `Points: true` shows data points on line charts. A donut's Thickness defaults to 24 DIP, and Center takes `func(Theme)` to build content in its middle once while mounted. Use bindings inside it for changing text.

##### Legends and data selection

When Legend is unset, a legend appears only with more than one series or slice. Clicking or pressing Space or Enter on an entry toggles it; OnLegendChange reports user toggles, and SeriesVisible/SetSeriesVisible and SliceVisible/SetSliceVisible query and change visibility. Hiding a series recomputes the axes and stacking. `InteractiveLegend: false` makes the legend display-only.

Cartesian charts select the nearest X row by pointer or with Left, Right, Home, End, and Escape; pie and donut charts select slices. The native tooltip and reserved description line show raw values. TooltipOptions retains its native text styling, Disabled, MaxWidth and shortcut text; native timing and placement apply. OnFocusChange reports effective pointer/key changes of the selected row or slice, and OnSelect reports a click or Enter/Space. Direct assignments to Selected/SelectedSlice, setter updates, and selection normalization are silent. Invalid/out-of-range choices clear without a user callback. `ChartSelection.Index` is the row or slice index, -1 for none. A keyboard selection is announced once; pointer selection is not.

##### Animation

Animate is on by default (350 ms), only at the Full level; the first display does not animate. Matching data is interpolated, and structural changes cross-fade. An update mid-animation continues from the current frame. `Animate: nui.Set(false)` shows changes at once. Subscriptions request native Repaint when inputs change; Draw reads snapshots and uses native painter frame requests while a transition runs. Settled, hidden and unmounted charts schedule no ongoing drawing. Reduced/Off, including an Off change mid-animation, settle the target immediately.

##### Large data and limits

The sampling width is capped at 2,048 and recomputed only when the data, visibility, size, or geometry changes. Dense series use min-max sampling, so detail within one pixel can be dropped; aggregate business data yourself if you need sums or averages.

Chart is modeled on Nuxt UI's TanStack Charts but uses MyGo's `ui/chart`. There are no dual or logarithmic axes, brush zoom, or touch gestures; compose `ui/chart` directly for custom marks.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Chart | NewChartState(), selection signals and copied data | Root, Body, Item (legend), Label, Description, EmptySlot, List, Indicator, XAxisSlot, YAxisSlot, CenterSlot |

#### Website controls (excerpt)

Quick parameters select supported combinations authored in each example. All fields keeps the complete API reference, but opening/state bindings and Theme-taking content builders are configured in Go. For example, Chart.Center and Sidebar.HeaderContent retain their Go builders; their preview toggles choose predefined content. Arbitrary callback code and remote schedulers are not online editors. Unsupported payloads are rejected before preview or copied code changes.

### Migrating to the run-once API

#### Drawer, Carousel and Marquee › Chart

Create `state := nui.NewChartState()` in the model and pass it to `Chart(theme, state, options)`. Options accept a value or getter. SetData/SetCategories/SetTimeData/SetSlices retain copied, validated input; setter failures leave prior data unchanged. Replace direct Selected/SelectedSlice assignments with signal Set calls, and read them with Get in bindings or Peek in handlers. State contains no Context, Element or animation; keep one state per chart/window.

Use Slots in place of UI/Style callbacks, `[]s.Color` for Colors, and `func(Theme)` for Center. Center runs once per mounted region and reads changing data through bindings. Native Plot retains the area and updates axis labels. Input subscriptions request Repaint; Draw reads snapshots and uses the native painter's animation frame API, with no signal writes or per-frame rebuilding. The native tooltip owns timing/placement under the previously approved Tooltip scope.

Keyboard changes announce a point or slice once; pointer changes stay silent. OnFocusChange/OnSelect use ChartSelection, and direct application assignments and normalization remain silent. Graph types, axes, stack modes, gaps, stable visibility IDs, downsampling and basic bounded transitions remain supported. Reduced/Off settle spatial motion, and unmount releases subscriptions and drawing work.

### Compatibility and known limitations

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Chart | Six chart types; category, value, and time axes; stacking; interactive legends; RTL; selection | No arbitrary TanStack definitions, dual or logarithmic axes, or brush zoom |

#### Accessibility and motion (excerpt)

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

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
	Chart                                    *nui.ChartState
	Focuses, Selections, Legends, Generation *ui.Signal[int]
	Last                                     *ui.Signal[string]
	Empty                                    *ui.Signal[bool]
}

func (app *model) view(theme nui.Theme) {
	ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
		nui.Button(theme, "Update data", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			app.Generation.Set(app.Generation.Peek() + 1)
			n := float64(app.Generation.Peek() % 4)
			app.Empty.Set(false)
			if err := app.Chart.SetCategories([]string{"Mon", "Tue", "Wed", "Thu", "Fri"}, []nui.ChartSeries{{ID: "views", Label: "Views", Values: []float64{25 + n*5, 42 - n*4, 35 + n*8, 65 - n*5, 80 + n*2}}, {ID: "visits", Label: "Visits", Values: []float64{15, 24, 20, 45, 55}}}); err != nil {
				panic(err)
			}
			if err := app.Chart.SetSlices([]nui.ChartSlice{{ID: "go", Label: "Go", Value: 55 + n*5}, {ID: "web", Label: "Web", Value: 30}, {ID: "docs", Label: "Docs", Value: 15}}); err != nil {
				panic(err)
			}
		})
		nui.Button(theme, "Set final selection", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Chart.Selected.Set(4); app.Chart.SelectedSlice.Set("docs") })
		nui.Button(theme, "Clear data", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Chart.SetData(nil, nil); app.Chart.SetSlices(nil); app.Empty.Set(true) })
	})
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Children(func() {
			nui.Chart(theme, app.Chart, func() nui.ChartOptions {
				ratio := float32(0)
				var slots nui.Slots
				return nui.ChartOptions{Label: "Weekly activity", Description: "Daily views and visits", Kind: nui.ChartLine, XAxis: nui.Set(true), YAxis: nui.Set(true), XLabel: "Weekday", YLabel: "Events", Tooltip: nui.Set(true), Thickness: nui.Set(float32(24)), AspectRatio: ratio, Decoration: nui.Decoration{Slots: slots}, OnFocusChange: func(nui.ChartSelection) { app.Focuses.Set(app.Focuses.Peek() + 1) }, OnSelect: func(point nui.ChartSelection) {
					app.Selections.Set(app.Selections.Peek() + 1)
					app.Last.Set(fmt.Sprintf("Activated index %d / slice %s", point.Index, point.SliceID))
				}, OnLegendChange: func(string, bool) { app.Legends.Set(app.Legends.Peek() + 1) }}
			})
		})
	})
	ui.Textf("Focus changes: %d · Selections: %d · Legend changes: %d", app.Focuses, app.Selections, app.Legends)
	ui.Text(app.Last)
}

func main() {
	app := &model{}
	app.Chart = nui.NewChartState()
	app.Focuses = ui.NewSignal(0)
	app.Selections = ui.NewSignal(0)
	app.Legends = ui.NewSignal(0)
	app.Generation = ui.NewSignal(0)
	app.Empty = ui.NewSignal(false)
	app.Last = ui.NewSignal("No activation")
	if err := app.Chart.SetCategories([]string{"Mon", "Tue", "Wed", "Thu", "Fri"}, []nui.ChartSeries{{ID: "views", Label: "Views", Values: []float64{25, 42, 35, 65, 80}}, {ID: "visits", Label: "Visits", Values: []float64{15, 24, 20, 45, 55}}}); err != nil {
		panic(err)
	}
	if err := app.Chart.SetSlices([]nui.ChartSlice{{ID: "go", Label: "Go", Value: 55}, {ID: "web", Label: "Web", Value: 30}, {ID: "docs", Label: "Docs", Value: 15}}); err != nil {
		panic(err)
	}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Chart · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
