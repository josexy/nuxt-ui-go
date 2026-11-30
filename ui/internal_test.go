package nui

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"math"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	plot "github.com/egoist/mygo/ui/chart"
	"golang.org/x/text/cases"
)

func TestChartAxesAndAtomicUpdates(t *testing.T) {
	var s ChartState
	labels := []string{"First", "Second", "Third"}
	values := []float64{3, 7, math.Inf(1)}
	series := []ChartSeries{{ID: "a", Label: "Alpha", Values: values}}
	if err := s.SetCategories(labels, series); err != nil {
		t.Fatal(err)
	}
	labels[0], values[0] = "mutated", 90
	p := s.prepareChart(chartConfig{width: 600, kind: ChartBar, padding: .25})
	if s.categories[0] != "First" || s.series[0].Values[0] != 3 || !math.IsNaN(s.series[0].Values[2]) {
		t.Fatal("input ownership or gap normalization")
	}
	if !(p.positions[0] > 0 && p.positions[2] < 1 && p.positions[0] < p.positions[1]) {
		t.Fatal("band positions", p.positions)
	}
	if ticks := s.chartTicks(p, ChartOptions{}, 4); len(ticks) != 3 || ticks[1].Label != "Second" {
		t.Fatal(ticks)
	}
	s.SetSeriesVisible("a", false)
	revision := s.revision
	if err := s.SetCategories([]string{"duplicate", "duplicate"}, nil); err == nil {
		t.Fatal("duplicate labels accepted")
	}
	if err := s.SetData([]float64{1, 2}, series); err == nil {
		t.Fatal("unequal series accepted")
	}
	if s.revision != revision || s.SeriesVisible("a") || s.categories[0] != "First" {
		t.Fatal("failed update mutated state")
	}
	zone := time.FixedZone("test +08", 8*60*60)
	times := []time.Time{time.Date(2026, 10, 31, 0, 0, 0, 0, zone), time.Date(2026, 11, 1, 0, 0, 0, 0, zone), time.Date(2026, 11, 3, 0, 0, 0, 0, zone)}
	if err := s.SetTimeData(times, series); err != nil {
		t.Fatal(err)
	}
	s.SetSeriesVisible("a", true)
	p = s.prepareChart(chartConfig{width: 600})
	if math.Abs(float64(p.positions[1])-1.0/3) > 1e-6 {
		t.Fatal("time spacing", p.positions)
	}
	for _, tick := range s.chartTicks(p, ChartOptions{FormatTime: func(tm time.Time) string { return tm.Format("01-02 MST") }}, 4) {
		if !strings.Contains(tick.Label, "test +08") {
			t.Fatal("time zone lost", tick.Label)
		}
	}
	if err := s.SetTimeData([]time.Time{times[1], times[0]}, nil); err == nil {
		t.Fatal("decreasing times accepted")
	}
}

func TestChartStackVisibilityAndDenseGaps(t *testing.T) {
	var s ChartState
	if err := s.SetData([]float64{0, 1, 2}, []ChartSeries{
		{ID: "a", Values: []float64{2, 4, 3}}, {ID: "b", Values: []float64{3, -2, math.NaN()}}, {ID: "c", Values: []float64{1, -1, 2}},
	}); err != nil {
		t.Fatal(err)
	}
	check := func(p *chartPrepared, series, point int, lo, hi float64) {
		t.Helper()
		m := p.scene.marks[series]
		if math.Abs(p.y.Invert(m.low[point])-lo) > 1e-5 || math.Abs(p.y.Invert(m.y[point])-hi) > 1e-5 {
			t.Fatalf("series %d point %d: %g..%g, want %g..%g", series, point, p.y.Invert(m.low[point]), p.y.Invert(m.y[point]), lo, hi)
		}
	}
	config := chartConfig{width: 600, kind: ChartBar, stack: ChartStackStandard}
	p := s.prepareChart(config)
	check(p, 1, 0, 2, 5)
	check(p, 2, 1, -3, -2)
	if !math.IsNaN(float64(p.scene.marks[1].y[2])) {
		t.Fatal("stack bridged gap")
	}
	config.stack = ChartStackNormalized
	p = s.prepareChart(config)
	check(p, 2, 0, 5.0/6, 1)
	check(p, 1, 1, -2.0/7, 0)
	config.stack = ChartStackCenter
	check(s.prepareChart(config), 0, 0, -3, -1)
	config.stack = ChartStackStandard
	s.SetSeriesVisible("a", false)
	p = s.prepareChart(config)
	check(p, 0, 0, 0, 3)
	check(p, 1, 0, 3, 4)
	if p.y.Hi >= 6 {
		t.Fatal("hidden series remained in domain")
	}
	s.SetSeriesVisible("b", false)
	s.SetSeriesVisible("c", false)
	if !s.prepareChart(config).scene.empty {
		t.Fatal("all hidden not empty")
	}
	if !s.SetSeriesVisible("c", true) || s.prepareChart(config).scene.empty {
		t.Fatal("cannot restore hidden series")
	}

	const n, width = 100001, 1000
	xs, a, b := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range xs {
		xs[i], a[i], b[i] = float64(i), 2, 3
	}
	a[54], b[51] = 100, math.NaN()
	if err := s.SetData(xs, []ChartSeries{{ID: "a", Values: a}, {ID: "b", Values: b}}); err != nil {
		t.Fatal(err)
	}
	s.SetSeriesVisible("a", true)
	s.SetSeriesVisible("b", true)
	config.width = width
	p = s.prepareChart(config)
	if s.SampleCount() > 8*width {
		t.Fatal("unbounded stacked samples", s.SampleCount())
	}
	if !slices.Equal(p.scene.marks[0].x, p.scene.marks[1].x) {
		t.Fatal("stack boundaries sampled at different X")
	}
	if !slices.Contains(p.scene.marks[0].x, p.positions[54]) || p.scene.marks[0].x[len(p.scene.marks[0].x)-1] != p.positions[n-1] {
		t.Fatal("lost spike or final point")
	}
	if !math.IsNaN(float64(p.scene.marks[1].y[0])) {
		t.Fatal("dense bucket connected a gap")
	}
}

func TestChartRadialDataAndVisibility(t *testing.T) {
	var s ChartState
	data := []ChartSlice{{ID: "a", Value: 3}, {ID: "b", Value: 1}, {ID: "zero"}}
	if err := s.SetSlices(data); err != nil {
		t.Fatal(err)
	}
	data[0].Value = 99
	config := chartConfig{width: 300, kind: ChartDonut, inner: .6}
	p := s.prepareChart(config)
	if len(p.scene.wedges) != 2 || math.Abs(p.scene.wedges[0].arc.End-1.5*math.Pi) > 1e-6 {
		t.Fatal("radial proportions or copied data")
	}
	s.SetSliceVisible("a", false)
	if err := s.SetSlices([]ChartSlice{{ID: "b", Value: 2}, {ID: "a", Value: 4}}); err != nil {
		t.Fatal(err)
	}
	if s.SliceVisible("a") || len(s.prepareChart(config).scene.wedges) != 1 {
		t.Fatal("visibility did not follow ID")
	}
	revision := s.revision
	for _, value := range []float64{-1, math.NaN(), math.Inf(1)} {
		if err := s.SetSlices([]ChartSlice{{ID: "bad", Value: value}}); err == nil {
			t.Fatal("invalid slice", value)
		}
	}
	if err := s.SetSlices([]ChartSlice{{ID: "duplicate"}, {ID: "duplicate"}}); err == nil {
		t.Fatal("duplicate ID accepted")
	}
	if s.revision != revision {
		t.Fatal("invalid slices mutated state")
	}
}

func TestChartAnimationRetargetAndBoundedLayers(t *testing.T) {
	var s ChartState
	config := chartConfig{width: 600, kind: ChartLine}
	data := func(values []float64) *chartScene {
		t.Helper()
		if err := s.SetData([]float64{0, 1, 2}, []ChartSeries{{ID: "a", Values: values}}); err != nil {
			t.Fatal(err)
		}
		return s.prepareChart(config).scene
	}
	now := time.Unix(0, 0)
	var a chartAnimation
	first := data([]float64{2, 8, 3})
	a.set(first, now, time.Second, true)
	target := data([]float64{8, 2, 3})
	a.set(target, now, time.Second, true)
	mid, active := a.layers(now.Add(300 * time.Millisecond))
	if !active || !a.tween || mid[0].scene.marks[0].y[0] <= first.marks[0].y[0] || mid[0].scene.marks[0].y[0] >= target.marks[0].y[0] {
		t.Fatal("data did not interpolate")
	}
	a.set(data([]float64{4, 8, 2}), now.Add(300*time.Millisecond), time.Second, true)
	retarget, _ := a.layers(now.Add(300 * time.Millisecond))
	if !slices.Equal(retarget[0].scene.marks[0].y, mid[0].scene.marks[0].y) {
		t.Fatal("interrupted data animation jumped")
	}
	for i := range 20 {
		config.kind = []ChartKind{ChartBar, ChartArea, ChartScatter, ChartLine}[i%4]
		at := now.Add(time.Duration(400+i*10) * time.Millisecond)
		a.set(s.prepareChart(config).scene, at, time.Second, true)
		layers, _ := a.layers(at.Add(5 * time.Millisecond))
		if len(layers) > 4 {
			t.Fatal("unbounded outgoing layers", len(layers))
		}
	}
	if layers, active := a.layers(now.Add(3 * time.Second)); active || len(layers) != 1 {
		t.Fatal("transition did not settle")
	}
	a.set(first, now, time.Second, false)
	if layers, active := a.layers(now); active || layers[0].scene != first {
		t.Fatal("disabled animation did not snap")
	}
	if err := s.SetSlices([]ChartSlice{{ID: "a", Value: 3}, {ID: "b", Value: 1}}); err != nil {
		t.Fatal(err)
	}
	pie := s.prepareChart(chartConfig{kind: ChartPie, width: 600}).scene
	a.set(pie, now, time.Second, false)
	if err := s.SetSlices([]ChartSlice{{ID: "a", Value: 1}, {ID: "b", Value: 3}}); err != nil {
		t.Fatal(err)
	}
	donut := s.prepareChart(chartConfig{kind: ChartDonut, width: 600, inner: .6}).scene
	a.set(donut, now, time.Second, true)
	mid, active = a.layers(now.Add(300 * time.Millisecond))
	if !active || !a.tween || mid[0].scene.config.inner <= 0 || mid[0].scene.config.inner >= .6 || mid[0].scene.wedges[0].arc.End >= pie.wedges[0].arc.End || mid[0].scene.wedges[0].arc.End <= donut.wedges[0].arc.End {
		t.Fatal("pie/donut data and radius did not interpolate")
	}
}

func TestChartInteractionAndAnimationLifecycle(t *testing.T) {
	var s ChartState
	setData := func(a, b float64) {
		t.Helper()
		if err := s.SetCategories([]string{"Jan", "Feb", "Mar"}, []ChartSeries{{ID: "a", Label: "Alpha", Values: []float64{a, b, 4}}, {ID: "b", Label: "Beta", Values: []float64{3, 6, 2}}}); err != nil {
			t.Fatal(err)
		}
	}
	setData(2, 8)
	if err := s.SetSlices([]ChartSlice{{ID: "one", Label: "One", Value: 3}, {ID: "two", Label: "Two", Value: 1}}); err != nil {
		t.Fatal(err)
	}
	shown, offscreen, enabled, interactive := true, false, true, true
	rtl := false
	kind := ChartLine
	legendCalls := 0
	focusCalls, selectCalls := 0, 0
	var activated ChartSelection
	var plotBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		theme := App(c, AppConfig{})
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Scroll(c).Fill().Direction(direction).Children(func() {
			if offscreen {
				ui.Box(c).Height(700)
			}
			if !shown {
				return
			}
			Chart(c, theme, &s, ChartOptions{Label: "Metrics", Kind: kind, Height: 220, Animate: Set(enabled), InteractiveLegend: Set(interactive), OnLegendChange: func(string, bool) { legendCalls++ }, OnFocusChange: func(ChartSelection) { focusCalls++ }, OnSelect: func(point ChartSelection) { selectCalls++; activated = point }})
			plotBounds = s.handle.Bounds(c)
		})
	}, 640, 400)
	before := sha256.Sum256(tt.Image().Pix)
	setData(8, 2)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	mid := sha256.Sum256(tt.Image().Pix)
	if !tt.FramePending() || mid == before {
		t.Fatal("no visible data animation")
	}
	tt.Advance(400 * time.Millisecond)
	if after := sha256.Sum256(tt.Image().Pix); mid == after || tt.FramePending() {
		t.Fatal("data animation not settled or unchanged")
	}
	kind = ChartBar
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	mid = sha256.Sum256(tt.Image().Pix)
	if !tt.FramePending() {
		t.Fatal("no type transition")
	}
	tt.Advance(400 * time.Millisecond)
	if after := sha256.Sum256(tt.Image().Pix); mid == after || tt.FramePending() {
		t.Fatal("type transition did not finish")
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Alpha")
	if s.SeriesVisible("a") || legendCalls != 1 {
		t.Fatal("legend click")
	}
	tt.Key(0, ui.KeySpace)
	if !s.SeriesVisible("a") || legendCalls != 2 {
		t.Fatal("keyboard legend")
	}
	click("Alpha")
	click("Beta")
	if _, ok := tt.Find("No chart data"); !ok {
		t.Fatal("all hidden empty state")
	}
	click("Alpha")
	if !s.SeriesVisible("a") {
		t.Fatal("all hidden legend could not restore")
	}
	interactive = false
	tt.Frame()
	click("Alpha")
	if !s.SeriesVisible("a") {
		t.Fatal("noninteractive legend toggled")
	}
	interactive = true
	kind = ChartDonut
	tt.Frame()
	tt.Advance(time.Second)
	click("Metrics")
	focusCalls, selectCalls = 0, 0
	tt.Key(0, ui.KeyHome)
	if s.SelectedSlice != "one" {
		t.Fatal("radial Home", s.SelectedSlice)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if focusCalls != 1 || selectCalls != 2 || activated.SliceID != "one" {
		t.Fatalf("chart notifications: focus=%d select=%d point=%+v", focusCalls, selectCalls, activated)
	}
	tt.Key(0, ui.KeyRight)
	if s.SelectedSlice != "two" {
		t.Fatal("radial Right", s.SelectedSlice)
	}
	// Pointer hit testing uses the ring, excluding the hole.
	arc := s.prepared.scene.wedges[0].arc
	x, y := plot.Polar(plotBounds.X+plotBounds.W/2, plotBounds.Y+plotBounds.H/2, chartRadius(plotBounds)*.8, arc.Mid())
	tt.Move(x, y)
	if s.SelectedSlice != "one" {
		t.Fatal("radial pointer", s.SelectedSlice)
	}
	tt.Move(plotBounds.X+plotBounds.W/2, plotBounds.Y+plotBounds.H/2)
	if s.SelectedSlice != "" {
		t.Fatal("donut hole selected a slice")
	}
	click("One")
	if s.SliceVisible("one") {
		t.Fatal("radial legend")
	}
	tt.Move(0, 0)

	kind = ChartLine
	tt.Frame()
	tt.Advance(time.Second)
	enabled = false
	setData(2, 8)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Animate=false ignored")
	}
	enabled = true
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	setData(8, 2)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("reduced motion ignored")
	}
	tt.SetPreferences(ui.Preferences{})
	setData(2, 8)
	tt.Frame()
	offscreen = true
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("offscreen chart keeps scheduling")
	}
	offscreen = false
	tt.Frame()
	shown = false
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("unmounted chart keeps scheduling")
	}
	shown = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("returning chart did not settle")
	}
	rtl, enabled = true, false
	tt.Frame()
	click("Metrics")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyLeft)
	if s.Selected != 1 {
		t.Fatalf("RTL left selected %d", s.Selected)
	}
	tt.Key(0, ui.KeyRight)
	if s.Selected != 0 {
		t.Fatal("RTL right did not return to first X value")
	}
	tt.Move(plotBounds.X+plotBounds.W*(1-s.prepared.positions[2]), plotBounds.Y+plotBounds.H/2)
	if s.Selected != 2 {
		t.Fatalf("RTL pointer selected %d", s.Selected)
	}
	jan, _ := tt.Find("Jan")
	mar, _ := tt.Find("Mar")
	if jan.X <= mar.X {
		t.Fatalf("RTL axis labels do not follow reversed data: Jan=%+v Mar=%+v", jan, mar)
	}
	ytick, ok := tt.Find("8")
	if !ok || ytick.X < plotBounds.X+plotBounds.W-1 {
		t.Fatalf("RTL Y labels are not on the right: tick=%+v plot=%+v", ytick, plotBounds)
	}
}

func TestChartDefaultSeriesColorsAreDistinct(t *testing.T) {
	for _, th := range []Theme{Light(), Dark()} {
		shade := 500
		if th.Dark {
			shade = 400
		}
		want := []ui.Color{th.Primary, BluePalette().Shade(shade), VioletPalette().Shade(shade), AmberPalette().Shade(shade), RosePalette().Shade(shade), CyanPalette().Shade(shade)}
		seen := map[ui.Color]bool{}
		for i, color := range want {
			got := chartColor(th, ColorDefault, i)
			if got != color || seen[got] {
				t.Fatalf("dark=%v series %d color %v, want distinct %v", th.Dark, i, got, color)
			}
			seen[got] = true
		}
		if chartColor(th, ColorDefault, 6) == th.Primary || chartColor(th, Error, 3) != th.Error || chartColor(th, Neutral, 0) != th.InvertedBackground {
			t.Fatal("later series must use lighter colors while explicit colors and neutral remain distinct")
		}
	}
}

func TestChoiceSearchPreservesMatchingAndGrouping(t *testing.T) {
	var state ListboxState
	state.SetItems([]ListboxItem{
		{ID: "heading", Label: "Heading", Group: "one", Kind: ListboxLabel},
		{ID: "contains", Label: "A café", Group: "one"},
		{ID: "prefix", Label: "Cafeteria", Group: "one"},
		{ID: "exact", Label: "CAFÉ", Group: "one", Disabled: true},
		{ID: "separator", Kind: ListboxSeparator, Group: "one"},
		{ID: "later", Label: "Cafe", Group: "one"},
		{ID: "other-heading", Label: "Empty group", Group: "two", Kind: ListboxLabel},
		{ID: "other", Label: "Unrelated", Group: "two"},
		{ID: "again", Label: "Cafe", Group: "one"},
	})
	var filter listboxFilter
	filter.apply(&state.source, "cafe", nil)
	ids := func() []string {
		out := []string{}
		for i := range filter.result.count() {
			out = append(out, filter.result.item(i).ID)
		}
		return out
	}
	want := []string{"heading", "exact", "prefix", "contains", "separator", "later", "again"}
	if !slices.Equal(ids(), want) {
		t.Fatalf("group/rank/structure order = %v, want %v", ids(), want)
	}
	if filter.result.enabledIndex("exact") >= 0 || filter.result.enabledIndex("heading") >= 0 || filter.result.enabledIndex("later") < 0 {
		t.Fatal("filtered metadata made disabled or structural rows selectable")
	}
	index, revision, previous := filter.search.index, filter.result.revision, filter.search.indices
	filter.apply(&state.source, "cafe", nil)
	if filter.result.revision != revision || filter.search.index != index {
		t.Fatal("identical query rebuilt its index or result metadata")
	}
	filter.apply(&state.source, "cafeteria", nil)
	if filter.search.index != index || !slices.Equal(previous, []int{0, 3, 2, 1, 4, 5, 8}) {
		t.Fatal("another query renormalized the source or rewrote published indices")
	}
	filter.apply(&state.source, "cafe", []string{})
	if filter.result.count() != 0 {
		t.Fatal("an explicit empty field list used the default label field")
	}
	filter.apply(&state.source, "one", []string{"group"})
	if filter.result.count() != 7 {
		t.Fatal("group field did not include its matching structural runs")
	}
	state.SetItems([]ListboxItem{{ID: "exact", Label: "Renamed", Description: "cafe"}})
	filter.apply(&state.source, "cafe", nil)
	if filter.result.count() != 0 {
		t.Fatal("same-ID label submission retained stale search text")
	}
	filter.apply(&state.source, "cafe", []string{"description"})
	if !slices.Equal(ids(), []string{"exact"}) {
		t.Fatal("field configuration did not invalidate the index")
	}
}

func TestChoiceSearchKeepsUnrankedComponentRules(t *testing.T) {
	for _, kind := range []choiceSearchKind{searchOptions, searchMenu} {
		data := &choiceSearchData{kind: kind, records: []choiceSearchRecord{
			{id: "contains", label: "A cafe"}, {id: "accent", label: "Café"}, {id: "exact", label: "CAFE"},
		}}
		var cache choiceSearchCache
		cache.apply(data, " CAFE ", nil)
		if !slices.Equal(cache.indices, []int{0, 2}) {
			t.Fatalf("kind %d changed accent or source-order semantics: %v", kind, cache.indices)
		}
		cache.apply(data, "cafe", []string{})
		if len(cache.indices) != 0 {
			t.Fatal("an explicit empty field list used the label default")
		}
	}
	data := &choiceSearchData{kind: searchMenu, records: []choiceSearchRecord{
		{id: "heading", structural: true}, {id: "a", label: "Alpha"}, {id: "separator", structural: true}, {id: "b", label: "Beta", shortcut: "Ctrl+B"},
	}}
	var cache choiceSearchCache
	cache.apply(data, "ctrl+b", []string{"shortcut"})
	if !slices.Equal(cache.indices, []int{0, 2, 3}) {
		t.Fatal("menu shortcut search lost structural rows")
	}
	cache.apply(data, "missing", nil)
	if len(cache.indices) != 0 {
		t.Fatal("menu with no matching actions retained structural rows")
	}
}

func TestChoiceSearchASCIIAndCancellation(t *testing.T) {
	// Exhaust the ASCII fast path against Unicode case folding, including
	// punctuation and controls, rather than assuming it only sees letters.
	for ch := byte(0); ch < 128; ch++ {
		text := string([]byte{'A', ch, 'Z'})
		if got, want := foldListboxSearch(text), cases.Fold().String(text); got != want {
			t.Fatalf("fold %q = %q, want %q", text, got, want)
		}
	}
	if foldListboxSearch("Straße CAFÉ Ａ") != "strasse cafe a" {
		t.Fatal("Unicode compatibility/case/accent folding changed")
	}
	data := &choiceSearchData{kind: searchListbox, records: make([]choiceSearchRecord, 10000)}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if normalizeChoices(ctx, data, 1) != nil {
		t.Fatal("normalization ignored cancellation")
	}
	index := normalizeChoices(context.Background(), data, 1)
	if index.indices(ctx, "x") != nil {
		t.Fatal("matching ignored cancellation")
	}
}

type heldChoiceSearch struct {
	worker  *choiceSearchWorker
	started chan choiceSearchJob
	calls   atomic.Int32
	release func()
}

func holdFirstChoiceSearch(t *testing.T) *heldChoiceSearch {
	t.Helper()
	h := &heldChoiceSearch{worker: newChoiceSearchWorker(), started: make(chan choiceSearchJob, 100)}
	released := make(chan struct{})
	var once sync.Once
	h.release = func() { once.Do(func() { close(released) }) }
	h.worker.work = func(job choiceSearchJob, index *choiceSearchIndex) choiceSearchResult {
		first := h.calls.Add(1) == 1
		h.started <- job
		if first {
			<-released
		}
		return runChoiceSearch(job, index)
	}
	t.Cleanup(func() { h.worker.cancel(); h.release(); waitChoiceWorker(t, h.worker) })
	return h
}

func (h *heldChoiceSearch) next(t *testing.T) choiceSearchJob {
	t.Helper()
	select {
	case job := <-h.started:
		return job
	case <-time.After(5 * time.Second):
		t.Fatal("search worker did not start")
		return choiceSearchJob{}
	}
}

func waitChoiceWorker(t testing.TB, w *choiceSearchWorker) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		w.mu.Lock()
		running := w.running
		w.mu.Unlock()
		if !running {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("search worker did not stop")
}

func awaitChoiceView(t *testing.T, tt *ui.Tester, pending func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Advance(16 * time.Millisecond)
		if !pending() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("search result did not reach the UI")
}

func TestChoiceSearchExecutionPolicy(t *testing.T) {
	for _, test := range []struct {
		n          int
		mode       SearchExecution
		background bool
	}{
		{2048, SearchAuto, false}, {2049, SearchAuto, true}, {10000, SearchImmediate, false}, {1, SearchBackground, true},
	} {
		t.Run(fmt.Sprintf("%d/%d", test.n, test.mode), func(t *testing.T) {
			var state ListboxState
			state.SetItems(performanceItems(test.n))
			held := holdFirstChoiceSearch(t)
			cache := choiceSearchCache{worker: held.worker}
			cache.execute(state.source.search, "Item", nil, test.mode)
			if test.background {
				held.next(t)
				if !cache.pending || cache.index != nil || cache.known {
					t.Fatal("first normalization ran on the caller or reported ready")
				}
				held.release()
				waitChoiceWorker(t, held.worker)
				cache.execute(state.source.search, "Item", nil, test.mode)
			} else if held.calls.Load() != 0 {
				t.Fatal("Immediate/small Auto started a worker")
			}
			if cache.pending || len(cache.indices) != test.n {
				t.Fatal("policy lost matching results")
			}
			index, revision := cache.index, cache.revision
			cache.execute(state.source.search, "Item", nil, test.mode)
			if cache.index != index || cache.revision != revision {
				t.Fatal("unchanged request repeated search")
			}
			cache.reset()
		})
	}
}

func TestChoiceSearchWorkerKeepsOnlyLatestRequest(t *testing.T) {
	var state ListboxState
	state.SetItems(performanceItems(10000))
	held := holdFirstChoiceSearch(t)
	cache := choiceSearchCache{worker: held.worker}
	cache.execute(state.source.search, "Item 000001", nil, SearchBackground)
	first := held.next(t)
	for i := range 100 {
		cache.execute(state.source.search, fmt.Sprintf("Item %06d", i), nil, SearchBackground)
	}
	if first.ctx.Err() == nil || held.calls.Load() != 1 {
		t.Fatal("superseded work remained live or requests launched parallel workers")
	}
	held.worker.mu.Lock()
	pending := held.worker.pending
	held.worker.mu.Unlock()
	if pending == nil || pending.key.query != "Item 000099" {
		t.Fatal("latest pending request was not retained")
	}
	held.release()
	waitChoiceWorker(t, held.worker)
	cache.execute(state.source.search, "Item 000099", nil, SearchBackground)
	if held.calls.Load() != 2 || cache.pending || len(cache.indices) != 1 || cache.indices[0] != 99 {
		t.Fatal("intermediate or stale request was published")
	}
	previous := cache.indices
	index := cache.index
	cache.execute(state.source.search, "Item 000100", nil, SearchBackground)
	waitChoiceWorker(t, held.worker)
	cache.execute(state.source.search, "Item 000100", nil, SearchBackground)
	if cache.index != index || previous[0] != 99 || cache.indices[0] != 100 {
		t.Fatal("query changed normalized data or rewrote a published result")
	}
	cache.reset()
}

func TestChoiceSearchTypingStaysAvailableWhileWorkerHeld(t *testing.T) {
	var state ListboxState
	var selected SelectionState[string]
	state.SetItems(performanceItems(10000))
	held := holdFirstChoiceSearch(t)
	state.filter.search.worker = held.worker
	changes, activations := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		Listbox(c.Key("choices"), App(c, AppConfig{DisableAnimations: true}), &selected, &state, ListboxOptions{Filter: true, FilterInput: &InputOptions{Label: "Search"}, Height: 300, OnChange: func() { changes++ }, OnSelect: func(string) { activations++ }}).Width(400)
	}, 440, 360)
	defer state.Close()
	if held.calls.Load() != 0 {
		t.Fatal("empty query started local search")
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("Item")
	held.next(t)
	if !state.Searching() || state.filter.search.index != nil || !tt.Focused("Search") || tt.HasText("Item 000000") {
		t.Fatal("first large search blocked editing or exposed stale results")
	}

	tt.Type(" 009999")
	tt.Key(0, ui.KeyEnter)
	if state.Query != "Item 009999" || selected.Len() != 0 || changes != 0 || activations != 0 {
		t.Fatal("pending Enter activated an old item or lost typing")
	}
	held.release()
	awaitChoiceView(t, tt, state.Searching)
	if !tt.HasText("Item 009999") || tt.HasText("Item 000000") {
		t.Fatal("latest query did not replace results")
	}
	tt.Key(0, ui.KeyEnter)
	if !selected.Has("9999") || changes != 1 || activations != 1 {
		t.Fatal("completed result did not activate once")
	}
}

func TestChoiceSearchCancellationRejectsQueuedPublication(t *testing.T) {
	var state ListboxState
	state.SetItems(performanceItems(100))
	held := holdFirstChoiceSearch(t)
	cache := choiceSearchCache{worker: held.worker}
	cache.execute(state.source.search, "Item", nil, SearchBackground)
	old := held.next(t)
	cache.reset()
	if cache.pending || old.ctx.Err() == nil {
		t.Fatal("reset did not cancel the active request")
	}
	state.SetItems([]ListboxItem{{ID: "new", Label: "New"}})
	cache.execute(state.source.search, "New", nil, SearchBackground)
	// Even a completion delivered after cancellation must fail the UI ticket.
	held.worker.mailbox <- choiceSearchResult{ticket: old.ticket, index: &choiceSearchIndex{data: old.key.data}, indices: []int{0}}
	cache.execute(state.source.search, "New", nil, SearchBackground)
	if !cache.pending || cache.known {
		t.Fatal("old result crossed a reset/data generation")
	}
	held.release()
	waitChoiceWorker(t, held.worker)
	cache.execute(state.source.search, "New", nil, SearchBackground)
	if cache.pending || cache.index.data != state.source.search || len(cache.indices) != 1 {
		t.Fatal("replacement data did not publish")
	}
	cache.reset()
}

func TestChoiceSearchWaitingDoesNotPollViews(t *testing.T) {
	var state ListboxState
	var selection SelectionState[string]
	state.SetItems(performanceItems(10000))
	state.Query = "Item"
	held := holdFirstChoiceSearch(t)
	state.filter.search.worker = held.worker
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		// No focused editor: its native caret blink legitimately schedules builds.
		Listbox(c.Key("choices"), App(c, AppConfig{DisableAnimations: true}), &selection, &state, ListboxOptions{Height: 300}).Width(400)
	}, 440, 360)
	defer state.Close()
	held.next(t)
	tt.Frame()
	before := builds
	tt.Advance(time.Second)
	if builds != before {
		t.Fatal("pending search introduced a polling build loop")
	}
	held.release()
	awaitChoiceView(t, tt, state.Searching)
	if builds <= before || !tt.HasText("Item 000000") {
		t.Fatal("worker did not invalidate for publication")
	}
}

type searchControlFixture struct {
	build                            func(*ui.Context)
	cache                            func() *choiceSearchCache
	close, open, clearDraft, replace func()
	bypass                           bool
	activations                      int
	chosen                           string
}

func newSearchControlFixture(kind string) *searchControlFixture {
	f := &searchControlFixture{}
	var list ListboxState
	var menu SelectMenuState
	var input SearchState
	var actions MenuState
	var selected SelectionState[string]
	input.Open, menu.Open, actions.Open = true, true, true
	setData := func(replacement bool) {
		items := performanceItems(100)
		if replacement {
			items[99].Label = "Current target"
		}
		switch kind {
		case "Listbox":
			list.SetItems(items)
		case "SelectMenu":
			menu.SetItems(items)
		case "InputMenu":
			options := make([]Option[string], len(items))
			for i, item := range items {
				options[i] = Option[string]{Value: item.ID, Label: item.Label}
			}
			input.SetOptions(options)
		case "Menu":
			commands := make([]MenuItem, len(items))
			for i, item := range items {
				commands[i] = MenuItem{ID: item.ID, Label: item.Label, OnSelect: func() { f.activations++; f.chosen = item.ID }}
			}
			actions.SetItems(commands)
		}
	}
	setData(false)
	f.replace = func() { setData(true) }
	f.clearDraft = func() { list.Query, menu.Query, input.Query, actions.Query = "", "", "", "" }
	f.open = func() { input.Open, menu.Open, actions.Open = true, true, true }
	f.cache = func() *choiceSearchCache {
		switch kind {
		case "Listbox":
			return &list.filter.search
		case "SelectMenu":
			return &menu.filterCache.search
		case "InputMenu":
			return &input.memory.search
		default:
			return &actions.levels[""].search.search
		}
	}
	f.close = func() {
		switch kind {
		case "Listbox":
			list.Close()
		case "SelectMenu":
			menu.Close()
		case "InputMenu":
			input.Close()
		case "Menu":
			actions.Close()
		}
	}
	f.build = func(c *ui.Context) {
		t := App(c, AppConfig{DisableAnimations: true})
		onSelect := func(id string) { f.activations++; f.chosen = id }
		switch kind {
		case "Listbox":
			Listbox(c.Key("control"), t, &selected, &list, ListboxOptions{Label: "Choices", Filter: true, FilterInput: &InputOptions{Label: "Search"}, SearchExecution: SearchBackground, IgnoreFilter: f.bypass, OnSelect: onSelect}).Width(400)
		case "SelectMenu":
			SelectMenu(c.Key("control"), t, &selected, &menu, SelectMenuOptions{Label: "Choices", FilterInput: &InputOptions{Label: "Search"}, SearchExecution: SearchBackground, ExternalFilter: f.bypass, OnSelect: onSelect}).Width(400)
		case "InputMenu":
			InputMenu(c.Key("control"), t, &input, InputMenuOptions{Label: "Search", SearchExecution: SearchBackground, ExternalFilter: f.bypass, OnSelect: onSelect}).Width(400)
		case "Menu":
			anchor := ui.Button(c.Key("trigger"), "Actions")
			DropdownMenu(c.Key("control"), t, anchor, &actions, MenuOptions{Filter: true, FilterInput: &InputOptions{Label: "Search"}, SearchExecution: SearchBackground, IgnoreFilter: f.bypass})
		}
	}
	return f
}

func TestChoiceSearchUnmountCloseAndRemount(t *testing.T) {
	for _, kind := range []string{"Listbox", "SelectMenu", "InputMenu", "Menu"} {
		for _, explicitClose := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/Close=%v", kind, explicitClose), func(t *testing.T) {
				f := newSearchControlFixture(kind)
				shown := true
				tt := ui.NewTester(func(c *ui.Context) {
					if shown {
						f.build(c)
					}
				}, 600, 500)
				defer f.close()
				held := holdFirstChoiceSearch(t)
				cache := f.cache()
				cache.worker = held.worker
				if err := tt.Click("Search"); err != nil {
					t.Fatal(err)
				}
				tt.Type("Item")
				old := held.next(t)
				tt.Key(0, ui.KeyEnter)
				if !cache.pending || f.activations != 0 {
					t.Fatal("pending search activated an old choice")
				}
				if explicitClose {
					f.close()
				}
				shown = false
				tt.Frame()
				if old.ctx.Err() == nil || cache.pending || cache.mount != nil {
					t.Fatal("unmount/Close left work or the old mount live")
				}
				f.clearDraft()
				f.replace()
				shown = true
				tt.Frame()
				f.open()
				tt.Frame()
				if err := tt.Click("Search"); err != nil {
					t.Fatal(err)
				}
				tt.Type("Current target")
				if f.cache().worker != held.worker || held.calls.Load() != 1 {
					t.Fatal("remount started a parallel worker while cancellation was still finishing")
				}
				held.release()
				awaitChoiceView(t, tt, func() bool { return f.cache().pending })
				if !tt.HasText("Current target") || tt.HasText("Item 000000") || f.activations != 0 {
					t.Fatal("old data/results crossed the mount generation")
				}
				tt.Key(0, ui.KeyEnter)
				if f.activations != 1 || f.chosen != "99" {
					t.Fatalf("current result activation = %q/%d", f.chosen, f.activations)
				}
			})
		}
	}
}

func TestChoiceSearchExternalBypassCancelsLocalWork(t *testing.T) {
	for _, kind := range []string{"Listbox", "SelectMenu", "InputMenu", "Menu"} {
		t.Run(kind, func(t *testing.T) {
			f := newSearchControlFixture(kind)
			tt := ui.NewTester(f.build, 600, 500)
			defer f.close()
			held := holdFirstChoiceSearch(t)
			cache := f.cache()
			cache.worker = held.worker
			if err := tt.Click("Search"); err != nil {
				t.Fatal(err)
			}
			tt.Type("Item")
			old := held.next(t)
			f.bypass = true
			tt.Frame()
			if cache.pending || old.ctx.Err() == nil || !tt.HasText("Item 000000") {
				t.Fatal("application filtering did not bypass/cancel local search")
			}
			tt.Type("never matches")
			if held.calls.Load() != 1 || cache.pending || !tt.HasText("Item 000000") {
				t.Fatal("external query duplicated local matching")
			}
			held.release()
			waitChoiceWorker(t, held.worker)
			tt.Frame()
			if !tt.HasText("Item 000000") || f.activations != 0 {
				t.Fatal("cancelled local result replaced application-owned choices")
			}
		})
	}
}

func TestChoiceSearchPendingDoesNotCreateValues(t *testing.T) {
	for _, kind := range []string{"InputMenu", "SelectMenu"} {
		t.Run(kind, func(t *testing.T) {
			var input SearchState
			var menu SelectMenuState
			var selected SelectionState[string]
			input.SetOptions([]Option[string]{{Value: "alpha", Label: "Alpha"}})
			menu.SetItems([]ListboxItem{{ID: "alpha", Label: "Alpha"}})
			input.Open, menu.Open = true, true
			defer input.Close()
			defer menu.Close()
			created, changes := "", 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := App(c, AppConfig{DisableAnimations: true})
				onCreate := func(query string) { created = query }
				if kind == "InputMenu" {
					InputMenu(c.Key("choices"), th, &input, InputMenuOptions{Label: "Search", Multiple: true, SearchExecution: SearchBackground, OnCreate: onCreate, OnValuesChange: func() { changes++ }}).Width(400)
				} else {
					SelectMenu(c.Key("choices"), th, &selected, &menu, SelectMenuOptions{Label: "Choices", Multiple: true, FilterInput: &InputOptions{Label: "Search"}, SearchExecution: SearchBackground, OnCreate: onCreate, OnChange: func() { changes++ }}).Width(400)
				}
			}, 480, 400)
			cache := &input.memory.search
			if kind == "SelectMenu" {
				cache = &menu.filterCache.search
			}
			held := holdFirstChoiceSearch(t)
			cache.worker = held.worker
			if err := tt.Click("Search"); err != nil {
				t.Fatal(err)
			}
			tt.Type("missing")
			held.next(t)
			tt.Key(0, ui.KeyEnter)
			if !tt.HasText("Loading") || created != "" || changes != 0 || selected.Len() != 0 || input.SelectedValues.Len() != 0 {
				t.Fatal("pending search exposed an empty/create action or changed selection")
			}
			held.release()
			awaitChoiceView(t, tt, func() bool { return cache.pending })
			if !tt.HasText("Create") {
				t.Fatal("completed empty result did not expose creation")
			}
			tt.Key(0, ui.KeyEnter)
			if created != "missing" || changes != 0 || selected.Len() != 0 || input.SelectedValues.Len() != 0 {
				t.Fatal("creation inserted a business value or emitted a selection change")
			}
		})
	}
}

func TestChoiceSearchPublishesIntoFocusedList(t *testing.T) {
	var state SelectMenuState
	var selected SelectionState[string]
	state.SetItems([]ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}})
	state.Open, state.Query = true, "Beta"
	held := holdFirstChoiceSearch(t)
	state.filterCache.search.worker = held.worker
	defer state.Close()
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		SelectMenu(c.Key("choices"), App(c, AppConfig{DisableAnimations: true}), &selected, &state, SelectMenuOptions{
			Label: "Choices", FocusSearch: Set(false), SearchExecution: SearchBackground, OnChange: func() { changes++ },
		}).Width(400)
	}, 480, 400)
	held.next(t)
	tt.Key(0, ui.KeyEnter)
	if selected.Len() != 0 || changes != 0 {
		t.Fatal("focused pending list activated an old row")
	}
	held.release()
	awaitChoiceView(t, tt, state.Searching)
	tt.Key(0, ui.KeyEnter)
	if !selected.Has("b") || changes != 1 || state.Open || !tt.Focused("Choices") {
		t.Fatal("result publication lost list focus, activation or return focus")
	}
}

func expectSubmissionPanic(t *testing.T, submit func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("invalid submission was accepted")
		}
	}()
	submit()
}

func TestSelectSubmissionOwnsDataAndValidatesBeforeCommit(t *testing.T) {
	var s SelectState[float64]
	called := ""
	options := []Option[float64]{{Value: 0, Label: "Zero", Build: func(*ui.Context, Theme) { called = "original" }}}
	s.SetOptions(options)
	options[0].Label = "Changed"
	options[0].Build = func(*ui.Context, Theme) { called = "replacement" }
	s.source.items[0].Build(nil, Theme{})
	if s.source.items[0].Label != "Zero" || called != "original" || s.source.metadata.index[0] != 0 {
		t.Fatal("submission aliased descriptors or lost a typed zero")
	}
	for _, invalid := range [][]Option[float64]{
		{{Value: 1}, {Value: 1}}, {{Value: 1}, {Value: math.NaN()}},
	} {
		expectSubmissionPanic(t, func() { s.SetOptions(invalid) })
		if s.source.revision != 1 || len(s.source.items) != 1 || s.source.items[0].Label != "Zero" {
			t.Fatal("invalid update replaced the usable option model")
		}
	}
	s.SetOptions(options)
	s.source.items[0].Build(nil, Theme{})
	if s.source.items[0].Label != "Changed" || called != "replacement" || s.source.revision != 2 {
		t.Fatal("same-ID descriptor replacement was ignored")
	}
	s.SetOptions(options[:0])
	if s.source.items != nil || s.source.metadata.index != nil || s.source.metadata.keys != nil {
		t.Fatal("empty submission retained option storage")
	}
}

func TestInputMenuSubmissionKeepsDraftAndRejectsEmptyIDs(t *testing.T) {
	s := SearchState{Query: "draft", Selected: "a", Open: true}
	s.SetOptions([]Option[string]{{Value: "a", Label: "Alpha"}})
	expectSubmissionPanic(t, func() { s.SetOptions([]Option[string]{{Value: "", Label: "Invalid"}}) })
	if s.source.items[0].Label != "Alpha" || s.source.revision != 1 {
		t.Fatal("invalid input-menu data was committed")
	}
	s.SetOptions(nil)
	if s.Query != "draft" || s.Selected != "a" || !s.Open || s.source.items != nil || s.source.metadata.index != nil {
		t.Fatal("empty options reset independent input state or retained data")
	}
}

func TestListboxSubmissionOwnsNestedDescriptors(t *testing.T) {
	color := ui.RGB(10, 20, 30)
	styles := Styles{Item: {Background: Set(color)}}
	called := ""
	items := []ListboxItem{{ID: "a", Label: "Alpha",
		Avatar:  &AvatarOptions{Text: "A", Decoration: Decoration{UI: styles}},
		Chip:    &ChipOptions{Text: "Chip", Decoration: Decoration{UI: styles}},
		Options: &ListboxItemOptions{Decoration: Decoration{UI: styles}, OnSelect: func(*ListboxEvent) { called = "original" }},
	}}
	var s ListboxState
	s.SetItems(items)
	styles[Item] = PartStyle{Background: Set(ui.Transparent)}
	items[0].Label, items[0].Avatar.Text, items[0].Chip.Text = "Changed", "B", "Other"
	items[0].Options.OnSelect = func(*ListboxEvent) { called = "replacement" }
	owned := s.source.items[0]
	owned.Options.OnSelect(&ListboxEvent{})
	if owned.Label != "Alpha" || owned.Avatar.Text != "A" || owned.Chip.Text != "Chip" || called != "original" {
		t.Fatal("listbox submission aliased a nested descriptor")
	}
	for _, style := range []Styles{owned.Options.UI, owned.Avatar.UI, owned.Chip.UI} {
		if style[Item].Background.Value != color {
			t.Fatal("listbox submission aliased a style map")
		}
	}
	s.SetItems(items)
	s.source.items[0].Options.OnSelect(&ListboxEvent{})
	if called != "replacement" || s.source.items[0].Label != "Changed" {
		t.Fatal("listbox same-ID replacement was ignored")
	}
	for _, invalid := range [][]ListboxItem{{{ID: ""}}, {{ID: "a"}, {ID: "a"}}, {{ID: "a", Kind: 255}}} {
		expectSubmissionPanic(t, func() { s.SetItems(invalid) })
		if s.source.revision != 2 || s.source.items[0].Label != "Changed" {
			t.Fatal("invalid listbox update damaged the previous data")
		}
	}
	s.Query = "retained query"
	s.SetItems(items[:0])
	if s.source.items != nil || s.source.index != nil || s.Query != "retained query" {
		t.Fatal("empty listbox submission retained data or reset the query")
	}
}

func TestSelectMenuSubmissionUpdatesBothModels(t *testing.T) {
	s := SelectMenuState{Query: "draft", Open: true}
	items := []ListboxItem{{ID: "a", Label: "Alpha"}}
	s.SetItems(items)
	items[0].Label = "Replacement"
	if s.data.items[0].Label != "Alpha" || s.Listbox.source.items[0].Label != "Alpha" {
		t.Fatal("trigger or list aliased the caller's data")
	}
	s.SetItems(items)
	if s.data.items[0].Label != "Replacement" || s.Listbox.source.items[0].Label != "Replacement" {
		t.Fatal("trigger and list did not receive the same revision")
	}
	s.SetItems(nil)
	if s.data.items != nil || s.Listbox.source.items != nil || s.Query != "draft" || !s.Open {
		t.Fatal("empty submission retained data or reset independent popup state")
	}
}

func TestMenuSubmissionOwnsTreeAndBindings(t *testing.T) {
	query, called := "draft", ""
	styles := Styles{Item: {Radius: Set(float32(9))}}
	fields := []string{"label"}
	items := []MenuItem{{ID: "parent", Label: "Parent", UI: styles, Avatar: &AvatarOptions{Text: "P", Decoration: Decoration{UI: styles}},
		Content:  &MenuContentOptions{SearchTerm: &query, FilterFields: fields, Decoration: Decoration{UI: styles}, FilterInput: &InputOptions{Label: "Search", UI: styles, Avatar: &AvatarOptions{Text: "Q", Decoration: Decoration{UI: styles}}}},
		Children: []MenuItem{{ID: "child", Label: "Child", OnSelect: func() { called = "original" }}},
	}}
	var s MenuState
	s.SetItems(items)
	items[0].Children[0].Label = "Changed"
	items[0].Children[0].OnSelect = func() { called = "replacement" }
	items[0].Avatar.Text, items[0].Content.FilterInput.Label = "Other", "Other search"
	fields[0] = "description"
	styles[Item] = PartStyle{Radius: Set(float32(42))}
	owned := s.source.items[0]
	owned.Children[0].OnSelect()
	if owned.Children[0].Label != "Child" || called != "original" || owned.Avatar.Text != "P" || owned.Content.FilterInput.Label != "Search" || owned.Content.FilterFields[0] != "label" {
		t.Fatal("menu submission aliased nested data")
	}
	for _, style := range []Styles{owned.UI, owned.Avatar.UI, owned.Content.UI, owned.Content.FilterInput.UI, owned.Content.FilterInput.Avatar.UI} {
		if style[Item].Radius.Value != 9 {
			t.Fatal("menu submission aliased a style map")
		}
	}
	query = "live binding"
	if *owned.Content.SearchTerm != query {
		t.Fatal("submission detached an intentional app-owned query binding")
	}
	s.SetItems(items)
	s.source.byID["child"].item.OnSelect()
	if called != "replacement" || s.source.byID["child"].item.Label != "Changed" {
		t.Fatal("same-ID menu callback/label replacement was ignored")
	}
	for _, invalid := range [][]MenuItem{
		{{ID: ""}}, {{ID: "x", Children: []MenuItem{{ID: "x"}}}}, {{ID: "bad", Kind: 255}},
	} {
		expectSubmissionPanic(t, func() { s.SetItems(invalid) })
		if s.source.revision != 2 || s.source.byID["child"].item.Label != "Changed" {
			t.Fatal("invalid menu update damaged the previous tree")
		}
	}
	deep := []MenuItem{{ID: "leaf"}}
	for i := range 33 {
		deep = []MenuItem{{ID: strconv.Itoa(i), Children: deep}}
	}
	expectSubmissionPanic(t, func() { s.SetItems(deep) })
	s.SetItems(nil)
	if s.source.items != nil || s.source.byID != nil || s.source.levels != nil {
		t.Fatal("empty menu submission retained data")
	}
}

// Test-only conveniences that run local search synchronously.
func (s *choiceSearchCache) apply(data *choiceSearchData, query string, fields []string) bool {
	return s.execute(data, query, fields, SearchImmediate)
}

func (s *listboxFilter) apply(data *listboxItems, query string, fields []string) {
	s.visible(data, query, fields, SearchImmediate)
}

func (s *listboxItems) update(items []ListboxItem) bool {
	if slices.Equal(s.items, items) {
		return false
	}
	s.items, s.index = slices.Clone(items), indexListboxItems(items)
	s.revision++
	s.prepareRows()
	s.prepareSearch()
	return true
}

func TestCommandTextMatchesRichTextRendering(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, scale := range []float32{1, 1.5} {
			for _, text := range []string{"", "Plain command", "打开 café e\u0301 🧭 command"} {
				for _, marks := range [][]int{nil, {0, 1, 2, 8}, {8, 1, 1, 0, -1, 200}} {
					t.Run(fmt.Sprintf("%v/%g/%q/%v", dark, scale, text, marks), func(t *testing.T) {
						original := slices.Clone(marks)
						legacy := false
						tt := ui.NewTester(func(c *ui.Context) {
							mode := LightMode
							if dark {
								mode = DarkMode
							}
							th := App(c, AppConfig{Mode: mode, DisableAnimations: true})
							th.TextScale = scale
							base := PartStyle{Font: Set(th.Font), FontSize: Set(th.text(14)), LineHeight: Set(float32(1.5)), Foreground: Set(th.Text), PaddingX: Set(float32(3))}
							if !legacy {
								commandText(c.Key("text"), th, text, marks, ItemLabelSlot, base, CommandPaletteOptions{}, CommandAction{}).Label("Caption")
								return
							}
							runes := []rune(text)
							var spans []ui.Span
							for start := 0; start < len(runes); {
								on, end := slices.Contains(marks, start), start+1
								for end < len(runes) && slices.Contains(marks, end) == on {
									end++
								}
								span := ui.Span{Text: string(runes[start:end])}
								if on {
									span.Color, span.Background, span.Radius = th.Primary, th.Primary.Alpha(.15), 2
								}
								spans = append(spans, span)
								start = end
							}
							e := ui.RichText(c.Key("text"), spans...).MinWidth(0).SingleLine().Label("Caption")
							finishCommandPart(th, ItemLabelSlot, e, base, Decoration{}, Decoration{})
						}, 380, 70)
						pixels := slices.Clone(tt.Image().Pix)
						before, _ := tt.Find("Caption")
						legacy = true
						tt.Frame()
						after, _ := tt.Find("Caption")
						if !bytes.Equal(pixels, tt.Image().Pix) || before != after {
							t.Fatalf("plain/ordered highlight rendering differs: %v / %v", before, after)
						}
						if !slices.Equal(marks, original) {
							t.Fatal("rendering mutated immutable result marks")
						}
					})
				}
			}
		}
	}
}

func TestCommandPaletteSubmitsOnlyChangedResultRows(t *testing.T) {
	index := NewCommandIndex([]CommandAction{{ID: "first", Label: "First command"}, {ID: "second", Label: "Second command"}})
	var state CommandPaletteState
	state.SetIndex(index)
	state.Open = true
	defer state.Close()
	options := CommandPaletteOptions{SearchInput: Set(false), Search: func(ctx context.Context, ticket QueryTicket, query, parent string) {
		state.Results.Complete(ticket, index.Search(ctx, query, parent, 100), nil)
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		CommandPalette(c.Key("commands"), App(c, AppConfig{DisableAnimations: true}), &state, options)
	}, 800, 600)
	tt.Frame()
	if !tt.HasText("First command") || state.list.source.revision == 0 {
		t.Fatal("results were not submitted to the visible list")
	}
	// The submission revision measures actual publications, including setters
	// that might submit equal data again; it is not a data-equality assertion.
	revision := state.list.source.revision
	for range 4 {
		tt.Frame()
	}
	state.selected.Set([]string{"second"})
	tt.Frame()
	if state.list.source.revision != revision {
		t.Fatal("unchanged frames or selection resubmitted result rows")
	}
	options.UI = Styles{ItemLabelSlot: {Weight: Set(600)}}
	tt.Frame()
	if state.list.source.revision <= revision {
		t.Fatal("changed row configuration did not publish its descriptors")
	}
	revision = state.list.source.revision
	tt.Frame()
	if state.list.source.revision != revision {
		t.Fatal("changed configuration continued resubmitting after settling")
	}
	index = NewCommandIndex([]CommandAction{{ID: "first", Label: "Renamed command"}})
	state.SetIndex(index)
	tt.Frame()
	if !tt.HasText("Renamed command") || tt.HasText("First command") || state.list.source.revision <= revision {
		t.Fatal("replacement index did not update submitted rows")
	}
}

func TestFormatFileSize(t *testing.T) {
	for bytes, want := range map[int64]string{0: "0B", 512: "512B", 1023: "1023B", 1024: "1KB", 1536: "2KB", 12 * 1024: "12KB", 3 << 20: "3MB", 5 << 40: "5TB", 5 << 50: "5120TB"} {
		if got := formatFileSize(bytes); got != want {
			t.Errorf("formatFileSize(%d) = %q, want %q", bytes, got, want)
		}
	}
}

func uploadFixtureFiles(n int) []UploadFile {
	files := make([]UploadFile, n)
	for i := range files {
		files[i] = UploadFile{ID: fmt.Sprint(i), Name: fmt.Sprintf("File %06d", i), Path: fmt.Sprintf("/files/%d", i), Size: 1024}
	}
	return files
}

func TestFileUploadBatchRespectsCurrentCollection(t *testing.T) {
	s := FileUploadState{Files: []UploadFile{{ID: "file-1", Path: "old", Status: UploadFailed}, {ID: "file-3", Path: "rejected", Status: UploadRejected}}}
	rules := UploadRules{Accept: []string{".txt"}, MaxFiles: 2}
	s.Add([]UploadFile{{Path: "old", Name: "ignored.txt"}, {Path: "bad", Name: "bad.png"}, {Path: "bad", Name: "duplicate.txt"}, {Path: "good", Name: "good.txt"}, {Path: "extra", Name: "extra.txt"}, {Name: "pathless.txt"}}, rules)
	if len(s.Files) != 6 || s.Files[2].ID != "file-2" || s.Files[3].ID != "file-4" || s.Files[3].Status != UploadReady || s.Files[4].Status != UploadRejected || s.Files[5].Status != UploadRejected {
		t.Fatalf("batch admission: %+v", s.Files)
	}
	s.Files = []UploadFile{{ID: "file-9", Path: "replacement", Status: UploadRejected}}
	s.Add([]UploadFile{{Path: "good", Name: "good.txt"}, {Path: "replacement", Name: "ignored.txt"}, {Name: "one.txt"}, {Name: "two.txt"}}, rules)
	if len(s.Files) != 4 || s.Files[1].Status != UploadReady || s.Files[2].Status != UploadReady || s.Files[3].Status != UploadRejected {
		t.Fatalf("external mutation or pathless admission: %+v", s.Files)
	}
	ctx, ticket := s.Begin(s.Files[1].ID)
	s.Add([]UploadFile{{Name: "later.txt"}}, rules)
	if !s.Report(ticket, .4, false, nil) || ctx.Err() != nil {
		t.Fatal("batch admission changed an existing job identity")
	}
	s.Remove(s.Files[1].ID)
	if ctx.Err() == nil || s.Report(ticket, 1, true, nil) {
		t.Fatal("removed job accepted completion")
	}
}

func TestFileUploadEmptyBatchKeepsCancellationCheap(t *testing.T) {
	s := FileUploadState{Files: uploadFixtureFiles(10000)}
	if allocs := testing.AllocsPerRun(10, func() { s.Add(nil, UploadRules{}) }); allocs != 0 {
		t.Fatalf("empty picker result allocated %g times", allocs)
	}
	if len(s.Files) != 10000 {
		t.Fatal("empty picker result changed the queue")
	}
}

func TestFileUploadVirtualViewports(t *testing.T) {
	const n = 10000
	for _, layout := range []UploadLayout{UploadList, UploadGrid} {
		t.Run(fmt.Sprintf("Layout=%d/N=%d", layout, n), func(t *testing.T) {
			s := FileUploadState{Files: uploadFixtureFiles(n)}
			height, preview := Optional[float32]{}, true
			changes, removed := 0, ""
			tt := ui.NewTester(func(c *ui.Context) {
				FileUpload(c.Key("files"), App(c, AppConfig{DisableAnimations: true}), &s, FileUploadOptions{Label: "Files", Variant: UploadButton, Layout: layout, PreviewHeight: height, Preview: Set(preview), OnChange: func([]UploadFile) { changes++ }, OnRemove: func(id string) { removed = id }}).Width(500)
			}, 550, 500)
			tt.Frame()
			bounded := func() {
				t.Helper()
				count := 0
				for _, label := range tt.Texts() {
					if strings.HasPrefix(label, "Remove File ") {
						count++
					}
				}
				if count < 1 || count > 24 {
					t.Fatalf("constructed %d removal controls for %d files", count, n)
				}
				box, ok := tt.Find("File previews")
				if !ok || box.H != valueOr(height, 320) {
					t.Fatalf("viewport=%v present=%v", box, ok)
				}
			}
			bounded()
			if layout == UploadGrid {
				s.previews.grid.ScrollTo(n-1, ui.End)
			} else {
				s.previews.list.ScrollTo(n-1, ui.End)
			}
			tt.Frame()
			bounded()
			ctx, ticket := s.Begin(s.Files[n-1].ID)
			if !s.Report(ticket, .5, false, errors.New("full failure detail")) || ctx.Err() == nil {
				t.Fatal("upload failure was not published")
			}
			tt.Frame()
			if !tt.HasText("full failure detail") {
				t.Fatal("scrolled file lost its current error")
			}
			label := "Remove " + s.Files[n-1].Name
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			if removed != fmt.Sprint(n-1) || len(s.Files) != n-1 || changes != 1 || !tt.Focused("Choose files") {
				t.Fatal("visible removal lost stable identity, callback count, or picker focus")
			}
			height = Set(float32(160))
			tt.Frame()
			bounded()
			height = Set(float32(0))
			tt.Frame()
			if tt.HasText("File previews") || tt.HasText("Remove File 000000") {
				t.Fatal("zero height built previews")
			}
			height, preview = Set(float32(250)), false
			tt.Frame()
			if tt.HasText("File previews") || len(s.Files) != n-1 {
				t.Fatal("Preview=false changed data or built a viewport")
			}
		})
	}
}

func TestFileUploadPreviewHeightRejectsInvalidValues(t *testing.T) {
	for _, height := range []float32{-1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid preview height accepted")
				}
			}()
			var state FileUploadState
			ui.NewTester(func(c *ui.Context) {
				FileUpload(c, App(c, AppConfig{}), &state, FileUploadOptions{PreviewHeight: Set(height), Preview: Set(false)})
			}, 400, 400)
		})
	}
}

func TestFileUploadLayoutSwitchKeepsActionFocus(t *testing.T) {
	s := FileUploadState{Files: uploadFixtureFiles(1000)}
	layout, custom := UploadList, false
	tt := ui.NewTester(func(c *ui.Context) {
		o := FileUploadOptions{Variant: UploadButton, Layout: layout}
		if custom {
			o.UI = Styles{Item: {PaddingY: Set(float32(30))}}
		}
		FileUpload(c.Key("files"), App(c, AppConfig{DisableAnimations: true}), &s, o).Width(500)
	}, 550, 500)
	s.previews.list.ScrollTo(500, ui.Start)
	tt.Frame()
	for range 24 {
		if tt.Focused("Remove File 000500") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Remove File 000500") {
		t.Fatal("scrolled file action was not reachable by Tab")
	}
	layout = UploadGrid
	tt.Frame()
	// GridView commits its initial column measurement and late-built handles
	// on the following frame, as when a native window resizes the grid.
	tt.Frame()
	if !tt.Focused("Remove File 000500") || !s.previews.gridMode {
		t.Fatalf("list to grid lost focused file action: pending=%q index=%d active=%+v texts=%v", s.previews.pending, s.previews.index, s.previews.active, tt.Texts())
	}
	custom = true
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Remove File 000500") || s.previews.gridMode {
		t.Fatal("custom grid sizing did not use measured rows or lost focus")
	}
}

func TestFileUploadGridPreservesFullErrorAndTextScaling(t *testing.T) {
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			full := strings.Repeat("A complete error with more detail. ", 20)
			s := FileUploadState{Files: []UploadFile{{ID: "one", Name: strings.Repeat("Long filename ", 8), Error: full, Status: UploadFailed}}}
			tt := ui.NewTester(func(c *ui.Context) {
				th := App(c, AppConfig{DisableAnimations: true})
				th.TextScale = scale
				FileUpload(c, th, &s, FileUploadOptions{Variant: UploadButton, Layout: UploadGrid, PreviewHeight: Set(float32(600))}).Width(500)
			}, 550, 800)
			tt.Frame()
			info, ok := tt.AccessByRole(ui.RoleGroup, s.Files[0].Name)
			if !ok || info.Description != full {
				t.Fatal("grid lost the full accessible error or filename")
			}
			errorInfo, ok := tt.AccessByRole(ui.RoleText, full)
			if !ok || errorInfo.Description != full {
				t.Fatal("bounded error text lost the complete description")
			}
			if box, ok := tt.Find(full); !ok || box.H > 40*scale+.01 {
				t.Fatalf("error excerpt is not bounded to two lines: %v", box)
			}
			if !s.previews.gridMode {
				t.Fatal("default grid unexpectedly used the list fallback")
			}
		})
	}
}

func TestComponentCatalogs(t *testing.T) {
	languages := SupportedLocales()
	if !slices.Equal(languages, []string{"en", "zh-Hans"}) {
		t.Fatalf("languages: %v", languages)
	}
	languages[0] = "changed"
	if SupportedLocales()[0] != "en" {
		t.Fatal("caller changed the catalog's languages")
	}
	catalogs := map[string]map[string]string{}
	for _, locale := range SupportedLocales() {
		data, err := localeFiles.ReadFile("locales/" + locale + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var entries map[string]string
		if err := json.Unmarshal(data, &entries); err != nil {
			t.Fatal(err)
		}
		if entries["@@locale"] != locale {
			t.Fatalf("wrong locale metadata in %s", locale)
		}
		delete(entries, "@@locale")
		catalogs[locale] = entries
	}
	for locale, entries := range catalogs {
		if len(entries) != len(catalogs["en"]) {
			t.Fatalf("%s has missing or extra keys", locale)
		}
		for key, source := range catalogs["en"] {
			translated, ok := entries[key]
			if !ok || strings.TrimSpace(translated) == "" {
				t.Fatalf("%s: missing translation for %s", locale, key)
			}
			original, err := i18n.ParseMessage(source)
			if err != nil {
				t.Fatalf("en.%s: %v", key, err)
			}
			m, err := i18n.ParseMessage(translated)
			if err != nil {
				t.Fatalf("%s.%s: %v", locale, key, err)
			}
			args, sourceArgs := m.Args(), original.Args()
			less := func(a, b i18n.Arg) int { return strings.Compare(a.Name, b.Name) }
			slices.SortFunc(args, less)
			slices.SortFunc(sourceArgs, less)
			if !slices.Equal(args, sourceArgs) {
				t.Fatalf("%s.%s changed message arguments: %v != %v", locale, key, args, sourceArgs)
			}
		}
	}
	for _, tc := range []struct {
		locale, key string
		args        map[string]any
		want        string
	}{
		{"en-US", "clear", nil, "Clear"},
		{"zh-CN", "clear", nil, "清空"},
		{"fr", "clear", nil, "Clear"},
		{"en", "tooManyFiles", map[string]any{"count": 1}, "Choose at most 1 file"},
		{"en", "tooManyFiles", map[string]any{"count": 2}, "Choose at most 2 files"},
		{"zh-Hans", "tooManyFiles", map[string]any{"count": 2}, "最多选择 2 个文件"},
		{"zh-Hans", "createItem", map[string]any{"name": "{draft}"}, "创建“{draft}”"},
		{"en", "pinCharacters", map[string]any{"count": 1}, "1 character"},
		{"en", "pinCharacters", map[string]any{"count": 5}, "5 characters"},
		{"zh-Hans", "pinCharacters", map[string]any{"count": 5}, "5 个字符"},
		{"en", "pinDigits", map[string]any{"count": 1}, "1 digit"},
		{"en", "pinDigits", map[string]any{"count": 6}, "6 digits"},
		{"zh-Hans", "pinDigits", map[string]any{"count": 6}, "6 位数字"},
	} {
		if got := componentMessages().Format(tc.locale, tc.key, tc.args); got != tc.want {
			t.Errorf("%s.%s = %q, want %q", tc.locale, tc.key, got, tc.want)
		}
	}
}

// The app-oriented MyGo catalog checker does not inspect our library wrappers.
// Check their literal keys as well as the bilingual catalog's internal parity.
func TestComponentMessageReferencesExist(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	positions := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(positions, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) < 2 {
				return true
			}
			fn, ok := call.Fun.(*ast.Ident)
			if !ok || (fn.Name != "message" && fn.Name != "namedMessage" && fn.Name != "formatMessage") {
				return true
			}
			literal, ok := call.Args[1].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true // Dynamic keys are covered by their component regressions.
			}
			key, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, found := componentMessages().Message("en", key); !found {
				t.Errorf("%s: missing component message %q", positions.Position(literal.Pos()), key)
			}
			return true
		})
	}
}

func TestShortcutKeys(t *testing.T) {
	for in, want := range map[string][]string{
		"Ctrl+O":       {"Ctrl", "O"},
		"Ctrl+Shift+P": {"Ctrl", "Shift", "P"},
		"Ctrl + O":     {"Ctrl", "O"},
		"Ctrl++":       {"Ctrl", "+"},
		"+":            {"+"},
		"⌘K":           {"⌘K"},
		"Ctrl S":       {"Ctrl S"},
	} {
		if got := shortcutKeys(in); !slices.Equal(got, want) {
			t.Errorf("shortcutKeys(%q) = %q, want %q", in, got, want)
		}
	}
}

// marqueeEdges returns where red content starts along the middle of r.
func marqueeEdges(im *image.RGBA, r ui.Rect) []int {
	var at []int
	inside := false
	for x := int(r.X); x < int(r.X+r.W); x++ {
		p := im.RGBAAt(x, int(r.Y+r.H/2))
		red := p.R > 150 && p.G < 120
		if red && !inside {
			at = append(at, x)
		}
		inside = red
	}
	return at
}

// Every build re-expresses the motion of a Marquee: it wraps the strip back
// within its copies, starts a new run of its pose, or a strip of a new
// generation. None of them may move what shows from one frame to the next by
// more than the speed does.
func TestMarqueeMotionIsContinuousAcrossBuilds(t *testing.T) {
	travel, renew := marqueeTravel, marqueeRenew
	defer func() { marqueeTravel, marqueeRenew = travel, renew }()
	marqueeTravel, marqueeRenew = 120, 300 // a run every 3.75s, a new strip every ~9.4s
	for _, reverse := range []bool{false, true} {
		t.Run(fmt.Sprint("reverse=", reverse), func(t *testing.T) {
			var state MarqueeState
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				th := App(c, AppConfig{Mode: LightMode})
				Marquee(c, th, &state, MarqueeOptions{Label: "Logos", Overlay: Set(false), Reverse: reverse}, func() {
					for i := range 3 {
						ui.Box(c.Key(i)).Size(40, 24).Background(ui.RGB(200, 30, 30))
					}
				}).Width(300)
			}, 400, 300)
			tt.Advance(100 * time.Millisecond)
			r, _ := tt.Find("Logos")
			previous := marqueeEdges(tt.Image(), r)
			b0, moved := builds, 0
			// 4ms steps see each 60 Hz frame; at 32 DIP/s a frame moves the
			// content half a DIP.
			for range 12 * 250 { // 12s: three runs and a new strip
				tt.Advance(4 * time.Millisecond)
				edges := marqueeEdges(tt.Image(), r)
				if fmt.Sprint(edges) != fmt.Sprint(previous) {
					moved++
				}
				for _, e := range edges {
					if e < int(r.X)+4 || e > int(r.X+r.W)-4 {
						continue // entering or leaving the marquee
					}
					near := false
					for _, p := range previous {
						near = near || e-p >= -2 && e-p <= 2
					}
					if !near {
						t.Fatalf("at %v the content jumped: %v -> %v", tt.Now(), previous, edges)
					}
				}
				previous = edges
			}
			if moved < 12*16 {
				t.Fatalf("the content moved in only %d of 12s of frames", moved)
			}
			if n := builds - b0; n > 12*3 {
				t.Fatalf("12s of motion built the view %d times", n)
			}
		})
	}
}

func TestNativeTransitionVsPoseScheduling(t *testing.T) {
	for _, pose := range []bool{false, true} {
		t.Run(fmt.Sprintf("Pose=%v", pose), func(t *testing.T) {
			show, started, builds := false, false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Column(c.Key("root")).Fill().Children(func() {
					if !show {
						return
					}
					e := ui.Box(c.Key("panel")).Size(100, 60).Background(ui.RGB(200, 0, 0))
					if !pose {
						e.Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Enter: &ui.Motion{Scale: .95}})
						return
					}
					p := ui.Pose{}
					if !started {
						started = true
						p = ui.Pose{Fade: 1, Scale: .95}
						c.Invalidate()
					}
					e.AnimatePose(p, ui.Animation{Duration: 150 * time.Millisecond})
				})
			}, 500, 400)
			before := builds
			show = true
			tt.Frame()
			inputBuilds := builds - before
			before = builds
			tt.Advance(300 * time.Millisecond)
			ticks := builds - before
			t.Logf("group 5.4: input builds=%d, subsequent builds=%d, simulated duration=300ms; paint count unavailable", inputBuilds, ticks)
			if pose && ticks != 0 || !pose && ticks == 0 {
				t.Fatalf("unexpected animation scheduling: pose=%v tick builds=%d; update docs/performance.md", pose, ticks)
			}
			if tt.FramePending() {
				t.Fatal("animation did not settle")
			}
		})
	}
}

// motionCase is a theme on a desktop, and what each helper resolves for it.
type motionCase struct {
	name    string
	theme   func(Theme) Theme
	desktop bool // the desktop asks for reduced motion
	level   motionLevel
}

func motionCases() []motionCase {
	return []motionCase{
		{name: "default", theme: func(t Theme) Theme { return t }, level: motionFull},
		{name: "theme reduce", theme: func(t Theme) Theme { t.Motion.Reduce = true; return t }, level: motionReduced},
		{name: "desktop reduce", theme: func(t Theme) Theme { return t }, desktop: true, level: motionReduced},
		{name: "disabled", theme: func(t Theme) Theme { t.Motion.Disabled = true; return t }, level: motionOff},
		{name: "disabled and reduce", theme: func(t Theme) Theme { t.Motion.Disabled, t.Motion.Reduce = true, true; return t }, desktop: true, level: motionOff},
	}
}

// withMotion runs fn in a build of a Tester whose desktop asks for reduced
// motion when desktop is set.
func withMotion(t *testing.T, desktop bool, fn func(c *ui.Context)) {
	t.Helper()
	ran := false
	ui.NewTesterWith(func(c *ui.Context) {
		if !ran {
			ran = true
			fn(c)
		}
	}, 100, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: desktop}})
	if !ran {
		t.Fatal("the view did not build")
	}
}

func TestMotionLevelHelpers(t *testing.T) {
	for _, tc := range motionCases() {
		t.Run(tc.name, func(t *testing.T) {
			withMotion(t, tc.desktop, func(c *ui.Context) {
				th := tc.theme(Light())
				if got := th.motionLevel(c); got != tc.level {
					t.Fatalf("motionLevel = %d, want %d", got, tc.level)
				}
				if got, want := th.moves(c), tc.level == motionFull; got != want {
					t.Fatalf("moves = %v, want %v", got, want)
				}
				if got, want := th.fades(c), tc.level != motionOff; got != want {
					t.Fatalf("fades = %v, want %v", got, want)
				}
			})
		})
	}
}

func TestColorTransitionHelper(t *testing.T) {
	for _, tc := range motionCases() {
		for _, d := range []time.Duration{150 * time.Millisecond, 0, -time.Millisecond} {
			t.Run(tc.name+"/"+d.String(), func(t *testing.T) {
				withMotion(t, tc.desktop, func(c *ui.Context) {
					th := tc.theme(Light())
					th.Motion.Transition = d
					tr, ok := th.colorTransition(c)
					if want := d > 0 && tc.level != motionOff; ok != want {
						t.Fatalf("colorTransition ok = %v, want %v", ok, want)
					}
					if !ok {
						return
					}
					if !tr.Colors || !tr.Shadows || tr.Duration != d || tr.Position || tr.Size || tr.Width || tr.Height || tr.Enter != nil || tr.Exit != nil {
						t.Fatalf("colorTransition = %+v, want colours and shadows over %v", tr, d)
					}
				})
			})
		}
	}
}

func TestOverlayTransitionHelper(t *testing.T) {
	enter := &ui.Motion{Y: -8, X: 4, XPercent: 10, YPercent: 20, Scale: .95, Rotate: 3, Collapse: true, Blur: 2}
	exit := &ui.Motion{Y: 8, Scale: .95, Opacity: .5}
	for _, tc := range motionCases() {
		t.Run(tc.name, func(t *testing.T) {
			withMotion(t, tc.desktop, func(c *ui.Context) {
				th := tc.theme(Light())
				tr := th.overlayTransition(c, enter, exit, 200*time.Millisecond, 100*time.Millisecond)
				switch tc.level {
				case motionOff:
					if tr.Duration >= 0 || tr.ExitDuration >= 0 {
						t.Fatalf("at Off the transition takes time: %+v", tr)
					}
				case motionReduced:
					if tr.Duration != 200*time.Millisecond || tr.ExitDuration != 100*time.Millisecond {
						t.Fatalf("at Reduced the durations changed: %+v", tr)
					}
					if *tr.Enter != (ui.Motion{Blur: 2}) || *tr.Exit != (ui.Motion{Opacity: .5}) {
						t.Fatalf("at Reduced the motions still move: enter %+v exit %+v", *tr.Enter, *tr.Exit)
					}
				default:
					if tr.Enter != enter || tr.Exit != exit || tr.Duration != 200*time.Millisecond || tr.ExitDuration != 100*time.Millisecond {
						t.Fatalf("at Full the transition changed: %+v", tr)
					}
				}
				if none := th.overlayTransition(c, nil, exit, 0, 100*time.Millisecond); none.Enter != nil {
					t.Fatalf("a nil enter became %+v", *none.Enter)
				}
			})
		})
	}
}

func TestDisableAnimationsCoversBothModes(t *testing.T) {
	for _, mode := range []Mode{SystemMode, LightMode, DarkMode} {
		for _, systemDark := range []bool{false, true} {
			a := AppConfig{Mode: mode, DisableAnimations: true}
			if th := a.Resolve(systemDark, ui.Preferences{}); !th.Motion.Disabled {
				t.Fatalf("mode %d systemDark=%v: resolved theme animates", mode, systemDark)
			}
		}
	}
	if th := (AppConfig{}).Resolve(false, ui.Preferences{}); th.Motion.Disabled || th.Motion.Reduce {
		t.Fatalf("a zero AppConfig does not animate fully: %+v", th.Motion)
	}
	// A theme's own Disabled stays without the app-wide switch.
	dark := Dark()
	dark.Motion.Disabled = true
	if th := (AppConfig{Mode: DarkMode, Light: Light(), Dark: dark}).Resolve(true, ui.Preferences{}); !th.Motion.Disabled {
		t.Fatal("the dark theme's Disabled was dropped")
	}
}

func TestThemeOverridesAreIsolatedAndPreserveZero(t *testing.T) {
	patch := Styles{Root: {PaddingX: Set(float32(30)), Radius: Set(float32(20)), Background: Set(ui.Hex("#ff0000")), BorderWidth: Set(float32(2))}}
	base := Light()
	local := base.WithComponent(ComponentButton, ComponentTheme{Color: Secondary, Size: LG, Variant: Outline, UI: patch})
	patch[Root] = PartStyle{Radius: Set(float32(500))}
	exported := local.Component(ComponentButton)
	exported.UI[Root] = PartStyle{}
	if base.Component(ComponentButton).Color != ColorDefault || local.Component(ComponentButton).UI[Root].Radius.Value != 20 {
		t.Fatal("theme maps aliased")
	}
	recipe := func(v ComponentTheme) Styles {
		return Styles{Root: mergeStyle(controlStyle(local, buttonMetrics(local, v.Size)), appearance(local, v.Color, v.Variant, false, false))}
	}
	config, s := resolve(local, ComponentButton, ComponentTheme{Color: Primary, Size: MD, Variant: Solid}, ComponentTheme{Color: Success, Size: XS, Variant: Soft, UI: Styles{Root: {Radius: Set(float32(0)), PaddingX: Set(float32(0)), Background: Set(ui.Transparent)}}}, recipe)
	if config.Color != Success || config.Size != XS || config.Variant != Soft {
		t.Fatal("instance semantics ignored")
	}
	got := s[Root]
	if got.Radius.Value != 0 || got.PaddingX.Value != 0 || got.Background.Value != ui.Transparent || got.BorderWidth.Value != 0 || got.FontSize.Value != 12 {
		t.Fatalf("zero/semantic priority: %+v", got)
	}
	_, s = resolve(local, ComponentButton, ComponentTheme{Color: Primary, Size: MD, Variant: Solid}, ComponentTheme{}, recipe)
	if s[Root].PaddingX.Value != 30 || s[Root].Background.Value != ui.Hex("#ff0000") {
		t.Fatal("global parts ignored")
	}
}

type borrowedRow struct {
	id    uint64
	value int
}

func borrowedKey(row borrowedRow) uint64 { return row.id }

func TestBorrowedTableOwnsOnlyIdentitiesAndSortOrder(t *testing.T) {
	rows := []borrowedRow{{0, 3}, {1 << 63, 1}, {^uint64(0), 2}}
	original := slices.Clone(rows)
	var state KeyedTableState[borrowedRow, uint64]
	if !state.SetBorrowedRows(rows, borrowedKey) {
		t.Fatal("first publication did not report new identities")
	}
	if &state.borrowed[0] != &rows[0] || state.rows != nil || state.ids != nil || state.pendingIDs != nil {
		t.Fatal("borrowed binding copied rows or retained validation storage")
	}
	columns := []TableColumn[borrowedRow]{{ID: "value", Compare: func(a, b borrowedRow) int { return cmp.Compare(a.value, b.value) }}}
	state.Sort = ui.SortOrder{Column: "value"}
	state.sort(columns, false)
	if state.RowID(0) != 1<<63 || state.RowID(2) != 0 || !slices.Equal(rows, original) {
		t.Fatal("local sorting changed input or numeric identities")
	}
	rows[0].value = 0
	if state.SetBorrowedRows(rows, borrowedKey) {
		t.Fatal("same-ID payload update changed input identities")
	}
	if state.Row(0).value != 0 || state.RowID(0) != 0 {
		t.Fatal("publication did not immediately expose updated input order")
	}
	state.sort(columns, false)
	if state.RowID(0) != 0 {
		t.Fatal("same-ID update did not invalidate local sorting")
	}
	state.Sort.Descending = true
	state.sort(columns, false)
	if state.RowID(0) != ^uint64(0) {
		t.Fatal("descending numeric sort lost a high identity")
	}
	state.sort(columns, true)
	if state.RowID(0) != 0 || state.borrowedOrder != nil {
		t.Fatal("manual sorting retained a permutation or changed input order")
	}
	state.sort(columns, false)
	state.Sort = ui.SortOrder{}
	state.sort(columns, false)
	if state.RowID(0) != 0 || state.borrowedOrder != nil {
		t.Fatal("clearing sort did not restore input order and release permutation")
	}
	state.SetRows(rows, borrowedKey)
	rows[0].value = 99
	if state.Row(0).value == 99 || state.borrowed != nil || state.borrowedIDs != nil {
		t.Fatal("copy mode retained the borrowed source")
	}
	state.SetBorrowedRows(rows, borrowedKey)
	state.SetBorrowedRows(nil, borrowedKey)
	if state.Len() != 0 || state.borrowed != nil || state.borrowedIDs != nil || rows[0].value != 99 {
		t.Fatal("release retained borrowed storage or cleared caller data")
	}
}

func TestBorrowedTableReusedArrayReconcilesSelectionAndShrinks(t *testing.T) {
	rows := make([]borrowedRow, 100000)
	for i := range rows {
		rows[i].id = uint64(i)
	}
	var state KeyedTableState[borrowedRow, uint64]
	state.SetBorrowedRows(rows, borrowedKey)
	for _, row := range rows {
		state.Selection.Add(row.id)
	}
	state.List.Selection = &state.Selection
	bound := state.List.Selection
	rows[0].id = ^uint64(0)
	if !state.SetBorrowedRows(rows[:2], borrowedKey) {
		t.Fatal("in-place ID replacement went unnoticed")
	}
	if state.Selection.Len() != 1 || !state.Selection.Has(1) || state.selectionPeak != 1 || cap(state.borrowedIDs) > 64 {
		t.Fatal("shrink retained removed choices or oversized identity storage")
	}
	state.Selection.Add(1234)
	state.SetBorrowedRows(rows[:2], borrowedKey)
	if state.Selection.Has(1234) {
		t.Fatal("unchanged IDs did not prune an outside selection edit")
	}
	state.SetBorrowedRows(nil, borrowedKey)
	if state.Selection.Len() != 0 || state.selectionPeak != 0 || bound != state.List.Selection {
		t.Fatal("release changed native binding or retained selection")
	}
}

func TestBorrowedTableStableUpdatesAllocateNoRowStorage(t *testing.T) {
	rows := make([]borrowedRow, 100000)
	for i := range rows {
		rows[i].id = uint64(i)
	}
	var state KeyedTableState[borrowedRow, uint64]
	state.SetBorrowedRows(rows, borrowedKey)
	if got := testing.AllocsPerRun(20, func() {
		rows[0].value++
		state.SetBorrowedRows(rows, borrowedKey)
	}); got != 0 {
		t.Fatalf("stable borrowed update allocated %g times", got)
	}
	// Reconciling a selection whose IDs are all still bound needs no scratch set.
	for _, row := range rows {
		state.Selection.Add(row.id)
	}
	if got := testing.AllocsPerRun(5, func() {
		rows[0].value++
		state.SetBorrowedRows(rows, borrowedKey)
	}); got != 0 {
		t.Fatalf("stable borrowed update with every row chosen allocated %g times", got)
	}
	if state.Selection.Len() != len(rows) {
		t.Fatalf("stable borrowed update changed the selection to %d rows", state.Selection.Len())
	}
}

func TestBorrowedTableRetainedStorageExcludesCallerRows(t *testing.T) {
	rows := make([]borrowedRow, 100000)
	for i := range rows {
		rows[i].id = uint64(i)
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&before)
	var state KeyedTableState[borrowedRow, uint64]
	state.SetBorrowedRows(rows, borrowedKey)
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&after)
	if retained := int64(after.HeapAlloc) - int64(before.HeapAlloc); retained > 2<<20 {
		t.Fatalf("100k borrowed IDs retained %d B beyond source rows", retained)
	}
	runtime.KeepAlive(rows)
	runtime.KeepAlive(&state)
}

func TestKeyedCopyValidationPreservesPriorBorrowedData(t *testing.T) {
	rows := []borrowedRow{{0, 1}, {^uint64(0), 2}}
	var state KeyedTableState[borrowedRow, uint64]
	state.SetBorrowedRows(rows, borrowedKey)
	state.Selection.Add(0)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("copy mode accepted duplicate numeric IDs")
			}
		}()
		state.SetRows([]borrowedRow{{8, 3}, {8, 4}}, borrowedKey)
	}()
	if state.RowID(0) != 0 || state.RowID(1) != ^uint64(0) || !state.Selection.Has(0) {
		t.Fatal("failed copying publication changed the previous borrowed state")
	}
}

func TestTableShrinkingReleasesRemovedValues(t *testing.T) {
	values := make([]*string, 5000)
	for i := range values {
		value := strconv.Itoa(i)
		values[i] = &value
	}
	key := func(value *string) string { return *value }
	var state TableState[*string]
	state.SetRows(values, key)
	state.SetRows(values[:4000], key)
	for _, record := range state.rows[:cap(state.rows)][len(state.rows):] {
		if record.id != "" || record.value != nil {
			t.Fatal("truncated capacity retains removed row data")
		}
	}
	for _, id := range state.pendingIDs[:cap(state.pendingIDs)] {
		if id != "" {
			t.Fatal("ID scratch storage retains row identities")
		}
	}
	state.SetRows(values[:2], key)
	if cap(state.rows) > 64 || cap(state.pendingIDs) > 64 || state.idsCapacity > 64 {
		t.Fatal("a small table retained storage for the large snapshot")
	}
	if len(state.ids) != 2 {
		t.Fatal("membership cache retained removed IDs")
	}
	state.SetRows(nil, key)
	if state.rows != nil || state.pendingIDs != nil || state.ids != nil {
		t.Fatal("empty table retained row storage")
	}
}
