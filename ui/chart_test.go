package nui_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func chartData(t testing.TB) *nui.ChartState {
	t.Helper()
	state := nui.NewChartState()
	if err := state.SetCategories([]string{"Jan", "Feb", "Mar"}, []nui.ChartSeries{{ID: "sales", Label: "Sales", Values: []float64{12, 25, 18}}, {ID: "cost", Label: "Costs", Values: []float64{7, 11, 9}}}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetSlices([]nui.ChartSlice{{ID: "north", Label: "North", Value: 30}, {ID: "south", Label: "South", Value: 70}, {ID: "zero", Label: "Zero"}}); err != nil {
		t.Fatal(err)
	}
	return state
}
func TestChartNativeSignalsPaintAndBuilderIdentity(t *testing.T) {
	state := chartData(t)
	kind, styled := ui.NewSignal(nui.ChartLine), ui.NewSignal(false)
	centerBuilds, changes, selects := 0, 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Chart(th, state, func() nui.ChartOptions {
			var slots nui.Slots
			if styled.Get() {
				slots = nui.Slots{nui.Label: s.FontSize(15), nui.Body: s.Background(s.RGB(240, 248, 255))}
			}
			return nui.ChartOptions{Label: "Revenue", Kind: kind.Get(), Points: true, Center: func(nui.Theme) { centerBuilds++; ui.Text("Centre") }, OnFocusChange: func(nui.ChartSelection) { changes++ }, OnSelect: func(nui.ChartSelection) { selects++ }, Slots: slots}
		}).Style(s.Width(600))
	}, 700, 480)
	t.Cleanup(func() { clean(t, tt) })
	tt.Advance(time.Second)
	before := slices.Clone(tt.Image().Pix)
	if err := state.SetCategories([]string{"Jan", "Feb", "Mar"}, []nui.ChartSeries{{ID: "sales", Label: "Sales", Values: []float64{40, 7, 30}}, {ID: "cost", Label: "Costs", Values: []float64{5, 20, 9}}}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("data did not repaint")
	}
	click(t, tt, "Revenue")
	tt.Key(0, ui.KeyHome)
	changes = 0
	selects = 0
	state.Selected.Set(2)
	tt.Frame()
	if changes != 0 || selects != 0 || !tt.HasText("Mar · Sales: 30 · Costs: 9") {
		t.Fatal("app selection did not bind silently", tt.Texts())
	}
	styled.Set(true)
	kind.Set(nui.ChartDonut)
	tt.SetDark(true)
	tt.Frame()
	if centerBuilds != 1 || !tt.Focused("Revenue") {
		t.Fatal("presentation rebuilt chart or center", centerBuilds)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if state.SelectedSlice.Peek() != "north" || changes != 1 || selects != 1 {
		t.Fatal("typed radial selection")
	}
}

func TestChartNativeKeyboardPointerCallbacksAndAnnouncements(t *testing.T) {
	for _, radial := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprint(radial, rtl), func(t *testing.T) {
				state := chartData(t)
				calls := []nui.ChartSelection{}
				activations := []nui.ChartSelection{}
				kind := nui.ChartLine
				if radial {
					kind = nui.ChartPie
				}
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{DisableAnimations: true})
					dir := ui.LeftToRight
					if rtl {
						dir = ui.RightToLeft
					}
					ui.Column().Direction(dir).Children(func() {
						nui.Chart(th, state, nui.ChartOptions{Label: "Plot", Kind: kind, OnFocusChange: func(v nui.ChartSelection) { calls = append(calls, v) }, OnSelect: func(v nui.ChartSelection) { activations = append(activations, v) }}).Style(s.Width(560))
					})
				}, 650, 450)
				t.Cleanup(func() { clean(t, tt) })
				tt.UseScreenReader()
				tt.Advance(time.Second)
				click(t, tt, "Plot")
				tt.Key(0, ui.KeyEscape)
				tt.Announcements()
				calls = nil
				tt.Key(0, ui.KeyHome)
				if len(calls) != 1 || calls[0].Index != 0 {
					t.Fatal("Home callback", calls)
				}
				if got := tt.Announcements(); len(got) != 1 {
					t.Fatal("one keyboard announcement", got)
				}
				tt.Key(0, ui.KeyHome)
				if got := tt.Announcements(); len(got) != 0 || len(calls) != 1 {
					t.Fatal("unchanged selection notified", got, calls)
				}
				next := ui.KeyRight
				if rtl && !radial {
					next = ui.KeyLeft
				}
				tt.Key(0, next)
				tt.Key(0, ui.KeyEnter)
				if len(calls) != 2 || calls[1].Index != 1 || len(activations) == 0 || activations[len(activations)-1].Index != 1 {
					t.Fatal("next/activation", calls, activations)
				}
				if radial && calls[1].SliceID != "south" {
					t.Fatal("slice ID", calls[1])
				}
				tt.Announcements()
				box := bounds(t, tt, "Plot")
				tt.MoveTo(ui.Point{X: box.X + box.W*.2, Y: box.Y + box.H*.6})
				tt.Frame()
				if got := tt.Announcements(); len(got) != 0 {
					t.Fatal("pointer announcement", got)
				}
			})
		}
	}
}

func TestChartHoverAfterTranslation(t *testing.T) {
	state := chartData(t)
	shift := ui.NewSignal(float32(0))
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Box().Style(s.X(shift), s.Width(400)).Children(func() {
			nui.Chart(th, state, nui.ChartOptions{Label: "Translated", Kind: nui.ChartLine}).Style(s.Width(400))
		})
	}, 740, 440)
	plot := bounds(t, tt, "Translated")
	shift.Set(200)
	tt.Frame()
	for i, f := range []float32{.1, .5, .9} {
		tt.MoveTo(ui.Point{X: plot.X + shift.Peek() + f*plot.W, Y: plot.Center().Y})
		if got := state.Selected.Peek(); got != i {
			t.Fatalf("hover at %v selected %d, want %d", f, got, i)
		}
	}
	clean(t, tt)
}

func TestChartNativeLegendDataValidationAndSelection(t *testing.T) {
	state := chartData(t)
	kind := ui.NewSignal(nui.ChartLine)
	legend := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Chart(th, state, func() nui.ChartOptions {
			return nui.ChartOptions{Label: "Plot", Kind: kind.Get(), OnLegendChange: func(string, bool) { legend++ }}
		}).Style(s.Width(600))
	}, 700, 480)
	t.Cleanup(func() { clean(t, tt) })
	click(t, tt, "Sales")
	if state.SeriesVisible("sales") || legend != 1 {
		t.Fatal("legend toggle")
	}
	state.SetSeriesVisible("sales", true)
	tt.Frame()
	if legend != 1 {
		t.Fatal("external visibility callback")
	}
	state.Selected.Set(1)
	tt.Frame()
	if err := state.SetData([]float64{1, 1}, []nui.ChartSeries{{ID: "bad", Values: []float64{1, 2}}}); err == nil {
		t.Fatal("duplicate X accepted")
	}
	tt.Frame()
	if !state.SeriesVisible("sales") || state.Selected.Peek() != 1 {
		t.Fatal("invalid update changed data")
	}
	kind.Set(nui.ChartDonut)
	state.SelectedSlice.Set("zero")
	tt.Frame()
	if state.SelectedSlice.Peek() != "" {
		t.Fatal("zero slice selected")
	}
	state.SelectedSlice.Set("north")
	tt.Frame()
	click(t, tt, "North")
	if state.SelectedSlice.Peek() != "" || state.SliceVisible("north") || legend != 2 {
		t.Fatal("hidden selected slice")
	}
	if err := state.SetSlices([]nui.ChartSlice{{ID: "south", Value: 40}, {ID: "north", Value: 60}}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.SliceVisible("north") {
		t.Fatal("visibility lost stable ID")
	}
	state.SelectedSlice.Set("missing")
	tt.Frame()
	if state.SelectedSlice.Peek() != "" {
		t.Fatal("invalid slice not reconciled")
	}
	kind.Set(nui.ChartLine)
	state.Selected.Set(99)
	tt.Frame()
	if state.Selected.Peek() != -1 {
		t.Fatal("invalid index not reconciled")
	}
}

func TestChartNativeMotionHiddenAndCleanup(t *testing.T) {
	for _, level := range []string{"full", "reduced", "off"} {
		t.Run(level, func(t *testing.T) {
			state := chartData(t)
			show, hidden, off := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(level == "off")
			tt := tester(t, func() {
				th := nui.App(func() nui.AppConfig { return nui.AppConfig{DisableAnimations: off.Get()} })
				ui.Show(show.Get, func() {
					ui.Column().Hidden(hidden).Children(func() { nui.Chart(th, state, nui.ChartOptions{Label: "Plot", Height: 200}).Style(s.Width(500)) })
				})
			}, 600, 350)
			t.Cleanup(func() { clean(t, tt) })
			if level == "reduced" {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			}
			tt.Advance(time.Second)
			if err := state.SetData([]float64{0, 1, 2}, []nui.ChartSeries{{ID: "sales", Label: "Sales", Values: []float64{40, 2, 30}}}); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			first := slices.Clone(tt.Image().Pix)
			stats := tt.Stats()
			tt.Advance(70 * time.Millisecond)
			if level == "full" && bytes.Equal(first, tt.Image().Pix) {
				t.Fatal("Full did not animate")
			}
			if level != "full" && !bytes.Equal(first, tt.Image().Pix) {
				t.Fatal("reduced/off spatial motion")
			}
			if tt.Stats().Bindings != stats.Bindings {
				t.Fatal("paint-only animation ran bindings")
			}
			off.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			settled := tt.Stats()
			tt.Advance(time.Second)
			if tt.Stats() != settled {
				t.Fatal("settled chart kept work", tt.Stats(), settled)
			}
			hidden.Set(true)
			tt.Frame()
			off.Set(false)
			tt.Frame()
			if err := state.SetData([]float64{0, 1}, []nui.ChartSeries{{ID: "sales", Values: []float64{1, 3}}}); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			settled = tt.Stats()
			tt.Advance(time.Second)
			if tt.Stats() != settled {
				t.Fatal("hidden chart kept work")
			}
			hidden.Set(false)
			tt.Advance(time.Second)
			if _, ok := tt.AccessNamed("Plot"); !ok {
				t.Fatal("chart did not return")
			}
			show.Set(false)
			tt.Frame()
			settled = tt.Stats()
			if err := state.SetSlices([]nui.ChartSlice{{ID: "a", Value: 2}}); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if tt.Stats().Bindings != settled.Bindings {
				t.Fatal("unmounted chart subscription")
			}
		})
	}
}

func TestChartNativeLargeDataAndEmptyStatus(t *testing.T) {
	state := nui.NewChartState()
	xs, ys := make([]float64, 100000), make([]float64, 100000)
	for i := range xs {
		xs[i] = float64(i)
		ys[i] = math.Sin(float64(i) / 100)
	}
	ys[50000] = math.NaN()
	if err := state.SetData(xs, []nui.ChartSeries{{ID: "samples", Values: ys}}); err != nil {
		t.Fatal(err)
	}
	state.Prepare(300)
	if n := state.SampleCount(); n <= 0 || n > 1204 {
		t.Fatal("unbounded samples", n)
	}
	empty := ui.NewSignal("No values")
	tt := tester(t, func() {
		state.Prepare(300)
		nui.Chart(nui.App(nui.AppConfig{DisableAnimations: true}), state, func() nui.ChartOptions {
			return nui.ChartOptions{Label: "Samples", EmptyText: empty.Get(), Height: 220}
		}).Style(s.Width(500))
	}, 600, 350)
	t.Cleanup(func() { clean(t, tt) })
	tt.UseScreenReader()
	tt.Advance(time.Second)
	tt.Announcements()
	if err := state.SetData(nil, nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatal("empty mount read", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "No values"); !ok {
		t.Fatal("missing empty status")
	}
	empty.Set("Nothing yet")
	tt.Frame()
	if got := tt.Announcements(); len(got) != 1 || !strings.Contains(got[0], "Nothing yet") {
		t.Fatal("empty message change", got)
	}
}

func TestChartNativeThemeAndInstanceIsolation(t *testing.T) {
	left, right := chartData(t), chartData(t)
	large := ui.NewSignal(false)
	var native *ui.Context
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		local := th.Derive(func(v nui.Tokens) nui.Tokens {
			if large.Get() {
				v.FontSize = 22
				v.Primary = s.RGB(200, 20, 120)
			}
			return v
		})
		ui.Column().Children(func() {
			nui.Chart(local, left, nui.ChartOptions{Label: "Left plot", Height: 160}).Style(s.Width(500))
			nui.Chart(th, right, nui.ChartOptions{Label: "Right plot", Height: 160}).Style(s.Width(500))
			native = ui.Current()
			ui.Button("Native sibling")
		})
	}, 600, 650)
	t.Cleanup(func() { clean(t, tt) })
	font := ui.Untrack(native.Theme).FontSize
	click(t, tt, "Left plot")
	tt.Key(0, ui.KeyHome)
	large.Set(true)
	tt.Frame()
	if left.Selected.Peek() != 0 || right.Selected.Peek() != -1 || !tt.Focused("Left plot") || ui.Untrack(native.Theme).FontSize != font {
		t.Fatal("chart theme, focus or selection leaked between instances")
	}
	left.SetSeriesVisible("sales", false)
	tt.Frame()
	if !right.SeriesVisible("sales") {
		t.Fatal("visibility leaked between instances")
	}
}

func TestChartNativeGridHairlines(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			state := chartData(t)
			ink := s.RGB(255, 0, 255)
			tt := tester(t, func() {
				tk := nui.Light()
				if dark {
					tk = nui.Dark()
				}
				tk.Motion.Disabled = true
				tk.BorderMuted = ink
				nui.Chart(nui.Fixed(tk), state, nui.ChartOptions{Label: "Grid", Height: 217.3, Legend: nui.Set(false)}).Style(s.Position(s.Absolute), s.Top(10.3), s.Left(10.3), s.Width(300))
			}, 340, 310)
			t.Cleanup(func() { clean(t, tt) })
			dipScales(t, tt, func(t *testing.T, scale, zoom float32) {
				r := bounds(t, tt, "Grid")
				r.X += r.W * .9
				r.W = 1
				runs := dipRuns(tt.Image(), r, scale, true, func(c color.RGBA) bool { return c == rgba(ink) })
				if len(runs) < 2 {
					t.Fatal("grid missing", runs)
				}
				for _, n := range runs {
					if n != 1 {
						t.Fatalf("scale=%g zoom=%g: grid hairlines=%v", scale, zoom, runs)
					}
				}
			})
		})
	}
}

func TestChartNativeDenseAndSparseWorkloads(t *testing.T) {
	for _, count := range []int{100, 10000, 100000} {
		state := nui.NewChartState()
		x, y := make([]float64, count), make([]float64, count)
		for i := range x {
			x[i], y[i] = float64(i), math.Sin(float64(i)/25)
		}
		for _, sparse := range []bool{false, true} {
			if sparse {
				for i := range y {
					if i%2 == 0 {
						y[i] = math.NaN()
					}
				}
			}
			if err := state.SetData(x, []nui.ChartSeries{{ID: "values", Values: y}}); err != nil {
				t.Fatal(err)
			}
			state.Prepare(640)
			if state.SampleCount() > 2564 {
				t.Fatal("unbounded samples", count, sparse, state.SampleCount())
			}
		}
	}
}
