package nui_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestRangeSliderEndpointsAndCallbacks(t *testing.T) {
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	vertical, inverted, disabled, readOnly := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	changes, commits := 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Column().Style(s.Padding(24)).Children(func() {
			nui.RangeSlider(th, low, high, func() nui.RangeSliderOptions {
				o := nui.RangeSliderOptions{Label: "Price", Step: 5, Disabled: disabled.Get(), ReadOnly: readOnly.Get(), Inverted: inverted.Get(), OnChange: func(float64, float64) { changes++ }, OnCommit: func(float64, float64) { commits++ }}
				if vertical.Get() {
					o.Orientation = nui.Vertical
				}
				return o
			}).Style(s.Width(280))
		})
	}, 360, 280)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if low.Peek() != 25 || high.Peek() != 80 || changes != 1 || commits != 1 {
		t.Fatal("lower keyboard edit did not notify once")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if low.Peek() != 25 || high.Peek() != 75 || changes != 2 || commits != 2 {
		t.Fatal("upper keyboard edit did not notify once")
	}
	low.Set(30)
	high.Set(70)
	tt.Frame()
	if changes != 2 {
		t.Fatal("application assignments notified")
	}
	vertical.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if !tt.Focused("Price maximum") {
		t.Fatal("presentation change lost thumb focus")
	}
	tt.Key(0, ui.KeyUp)
	if high.Peek() != 75 {
		t.Fatal("vertical editing failed")
	}
	inverted.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if high.Peek() != 70 {
		t.Fatal("inverted vertical editing failed")
	}
	readOnly.Set(true)
	tt.Frame()
	before := changes
	tt.Key(0, ui.KeyDown)
	a, _ := tt.AccessByRole(ui.RoleSlider, "Price maximum")
	if !a.ReadOnly || !a.Focused || changes != before {
		t.Fatal("read-only thumb lost focus or accepted editing")
	}
	readOnly.Set(false)
	disabled.Set(true)
	high.Set(60)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if high.Peek() != 60 || changes != before {
		t.Fatal("disabled range did not preserve silent application value")
	}
	clean(t, tt)
}

func TestRangeSliderPointerAndCancel(t *testing.T) {
	for _, cancel := range []string{"none", "disabled", "read-only"} {
		t.Run(cancel, func(t *testing.T) {
			low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
			disabled, readOnly := ui.NewSignal(false), ui.NewSignal(false)
			changes, commits := 0, 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{})
				ui.Box().Disabled(disabled).Children(func() {
					nui.RangeSlider(th, low, high, func() nui.RangeSliderOptions {
						return nui.RangeSliderOptions{Label: "Range", ReadOnly: readOnly.Get(), OnChange: func(float64, float64) { changes++ }, OnCommit: func(float64, float64) { commits++ }}
					}).Style(s.Width(300))
				})
			}, 360, 100)
			r := bounds(t, tt, "Range")
			point := func(v float32) ui.Point { return ui.Point{X: r.X + 8 + (r.W-16)*v/100, Y: r.Y + r.H/2} }
			tt.Press(point(20), 0)
			tt.MoveTo(point(30))
			if cancel == "disabled" {
				disabled.Set(true)
			}
			if cancel == "read-only" {
				readOnly.Set(true)
			}
			tt.Frame()
			tt.Release(point(30))
			want := 0
			if cancel == "none" {
				want = 1
			}
			if low.Peek() != 30 || high.Peek() != 80 || changes != 1 || commits != want {
				t.Fatalf("drag result %v/%v changes=%d commits=%d", low.Peek(), high.Peek(), changes, commits)
			}
			disabled.Set(false)
			readOnly.Set(false)
			tt.Frame()
			tt.MoveTo(point(60))
			if low.Peek() != 30 {
				t.Fatal("released drag continued")
			}
			clean(t, tt)
		})
	}
}

func TestRangeSliderOverlappingThumbsSeparateInEitherDirection(t *testing.T) {
	for _, initial := range []float64{0, 50, 100} {
		for _, axis := range []string{"ltr", "rtl", "vertical"} {
			vertical, rtl := axis == "vertical", axis == "rtl"
			for _, inverted := range []bool{false, true} {
				t.Run(fmt.Sprintf("%g/%s/inverted=%v", initial, axis, inverted), func(t *testing.T) {
					low, high := ui.NewSignal(initial), ui.NewSignal(initial)
					commits := 0
					tt := tester(t, func() {
						o := nui.RangeSliderOptions{Label: "Range", Inverted: inverted, OnCommit: func(float64, float64) { commits++ }}
						if vertical {
							o.Orientation = nui.Vertical
						}
						direction := ui.LeftToRight
						if rtl {
							direction = ui.RightToLeft
						}
						ui.Column().Direction(direction).Children(func() {
							nui.RangeSlider(nui.App(nui.AppConfig{}), low, high, o)
						})
					}, 400, 300)
					r := bounds(t, tt, "Range")
					point := func(v float32) ui.Point {
						f := v / 100
						if (vertical || rtl) != inverted {
							f = 1 - f
						}
						if vertical {
							return ui.Point{X: r.X + r.W/2, Y: r.Y + 8 + (r.H-16)*f}
						}
						return ui.Point{X: r.X + 8 + (r.W-16)*f, Y: r.Y + r.H/2}
					}
					for _, target := range []float64{25, 75} {
						low.Set(initial)
						high.Set(initial)
						tt.Frame()
						tt.Press(point(float32(initial)), 0)
						tt.MoveTo(point(float32(target)))
						tt.Release(point(float32(target)))
						if low.Peek() != min(initial, target) || high.Peek() != max(initial, target) {
							t.Fatalf("overlap could not separate towards %g: %g/%g", target, low.Peek(), high.Peek())
						}
					}
					if commits != 2 {
						t.Fatalf("drag commits=%d, want 2", commits)
					}
					low.Set(0)
					high.Set(0)
					tt.Frame()
					tt.ClickAt(point(75))
					if low.Peek() != 0 || high.Peek() != 75 {
						t.Fatal("track click did not select the upper overlapping endpoint")
					}
					clean(t, tt)
				})
			}
		}
	}
}

func TestRangeSliderMinimumGapAndNativeStops(t *testing.T) {
	for _, tc := range []struct{ lo, hi, step, gap, want float64 }{{20, 40, 5, 1, 35}, {0, 1e-12, 1e-12, 1, 0}, {.1, .3, .1, 1, .2}, {20, 40, 5, 0, 40}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			low, high := ui.NewSignal(tc.lo), ui.NewSignal(tc.hi)
			changes := 0
			tt := tester(t, func() {
				nui.RangeSlider(nui.App(nui.AppConfig{}), low, high, nui.RangeSliderOptions{Label: "Range", Max: 100, Step: tc.step, MinStepsBetweenThumbs: int(tc.gap), OnChange: func(float64, float64) { changes++ }}).Style(s.Width(300))
			}, 360, 100)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnd)
			if low.Peek() != tc.want || high.Peek() != tc.hi {
				t.Fatalf("thumb crossed its bound/gap: %.17g/%.17g want %.17g", low.Peek(), high.Peek(), tc.want)
			}
			before := changes
			tt.Key(0, ui.KeyEnd)
			if changes != before {
				t.Fatal("no-op boundary notified")
			}
			clean(t, tt)
		})
	}
}

func TestRangeSliderFieldAndTooltip(t *testing.T) {
	low, high := ui.NewSignal(.2), ui.NewSignal(.8)
	tt := tester(t, func() {
		nui.FormField(nui.App(nui.AppConfig{}), nui.FormFieldOptions{Label: "Price", Error: "Choose another range", Required: true}, func(th nui.Theme) {
			nui.RangeSlider(th, low, high, nui.RangeSliderOptions{Max: 1, Step: .1, Tooltip: true}).Style(s.Width(300))
		})
	}, 360, 180)
	click(t, tt, "Price")
	tt.Key(0, ui.KeyRight)
	if low.Peek() != .3 {
		t.Fatal("field label did not focus the lower thumb")
	}
	a, ok := tt.AccessByRole(ui.RoleSlider, "Price minimum")
	if !ok || !a.Invalid || a.Max != .8 {
		t.Fatalf("field semantics/bounds: %+v", a)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Advance(time.Second)
	if high.Peek() != .7 || !tt.HasText("0.7") {
		t.Fatal("upper thumb or native tooltip failed")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	a, ok = tt.AccessByRole(ui.RoleSlider, "Price最大值")
	if !ok || !a.Focused {
		t.Fatal("locale change remounted the thumb")
	}
	clean(t, tt)
}

func TestRangeSliderDirectionAndPartStyles(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
			tt := tester(t, func() {
				nui.RangeSlider(nui.App(nui.AppConfig{}), low, high, nui.RangeSliderOptions{Label: "Range", Step: 5, Slots: nui.Slots{nui.Indicator: s.Background(s.Hex("#ff00ff")), nui.Thumb: s.Background(s.Hex("#00ff00"))}}).Style(s.Width(300))
			}, 360, 100)
			tt.SetDark(dark)
			tt.Frame()
			r := bounds(t, tt, "Range")
			if pixel(tt, ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}) != rgba(s.Hex("#ff00ff")) {
				t.Fatal("indicator slot did not style the rail")
			}
			a := bounds(t, tt, "Range minimum")
			if pixel(tt, ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2}) != rgba(s.Hex("#00ff00")) {
				t.Fatal("thumb slot did not style the endpoint")
			}
			tt.Key(0, ui.KeyTab)
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			tt.Key(0, ui.KeyRight)
			if low.Peek() != 15 {
				t.Fatal("RTL keyboard direction did not reverse")
			}
			low.Set(-10)
			high.Set(120)
			tt.Frame()
			if low.Peek() != -10 || high.Peek() != 120 {
				t.Fatal("rendering rewrote application values")
			}
			clean(t, tt)
		})
	}
}
