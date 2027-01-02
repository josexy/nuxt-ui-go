package nui_test

import (
	"fmt"
	"math"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestParseNumberFiniteAndOptional(t *testing.T) {
	for _, text := range []string{"-", ".", "1e", "NaN", "Inf", "1e309", "1_000", "0x10", "1,000", "１２", "11"} {
		if _, ok := nui.ParseNumber(text, nui.InputNumberOptions{Max: nui.Set(10.0)}); ok {
			t.Errorf("accepted %q", text)
		}
	}
	for text, want := range map[string]nui.Optional[float64]{"": {}, "  ": {}, "-.5": nui.Set(-.5), "1e1": nui.Set(10.0), "+1.25": nui.Set(1.25)} {
		if got, ok := nui.ParseNumber(text, nui.InputNumberOptions{}); !ok || got != want {
			t.Errorf("%q = %v, %v", text, got, ok)
		}
	}
	if got, ok := nui.ParseNumber("11", nui.InputNumberOptions{Max: nui.Set(10.0), AllowInvalid: true}); !ok || got != nui.Set(11.0) {
		t.Fatal("AllowInvalid should admit finite out-of-range values")
	}
	for _, o := range []nui.InputNumberOptions{{Step: -1}, {Step: math.Inf(1)}, {Min: nui.Set(2.0), Max: nui.Set(1.0)}, {Min: nui.Set(math.NaN())}, {StartingValue: nui.Set(math.Inf(1))}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("invalid numeric configuration accepted")
				}
			}()
			nui.ParseNumber("1", o)
		}()
	}
}

func TestInputNumberDraftSignalsAndSharedSlider(t *testing.T) {
	value, mounted := ui.NewSignal(20.0), ui.NewSignal(true)
	vertical, large := ui.NewSignal(false), ui.NewSignal(false)
	numbers, sliders, texts := 0, 0, 0
	var input *ui.TextInputElement
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Style(s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				input = nui.InputNumber(th, value, func() nui.InputNumberOptions {
					size, orientation := nui.MD, nui.Horizontal
					if large.Get() {
						size = nui.LG
					}
					if vertical.Get() {
						orientation = nui.Vertical
					}
					return nui.InputNumberOptions{Label: "Amount", Size: size, OnChange: func(string) { texts++ }, Min: nui.Set(0.0), Max: nui.Set(100.0), Orientation: orientation, OnValueChange: func(nui.Optional[float64]) { numbers++ }}
				})
				input.Style(s.Width(320))
			})
			nui.Slider(th, value, nui.SliderOptions{Label: "Volume", Max: nui.Set(100.0), OnChange: func(float64) { sliders++ }}).Style(s.Width(320))
		})
	}, 380, 180)
	value.Set(60)
	tt.Frame()
	if got := numberDraft(tt, "Amount"); got != "60" || numbers != 0 || texts != 0 {
		t.Fatalf("app write %q callbacks %d/%d", got, numbers, texts)
	}
	click(t, tt, "Amount")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("42")
	if value.Peek() != 42 || numbers != 1 || texts != 1 || sliders != 0 {
		t.Fatalf("typed: %v callbacks %d/%d/%d", value.Peek(), numbers, texts, sliders)
	}
	before := input
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("-")
	vertical.Set(true)
	large.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if input != before || !input.Focused() || value.Peek() != 42 || numberDraft(tt, "Amount") != "-" {
		t.Fatal("presentation edit replaced draft/focus/element")
	}
	tt.Key(0, ui.KeyEnter)
	if numberDraft(tt, "Amount") != "42" || numbers != 1 {
		t.Fatal("invalid submit should restore quietly")
	}
	click(t, tt, "Volume")
	tt.Key(0, ui.KeyEnd)
	if value.Peek() != 100 || numberDraft(tt, "Amount") != "100" || numbers != 1 || sliders == 0 {
		t.Fatal("shared Slider did not publish silently to number")
	}
	click(t, tt, "Amount")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("1e")
	mounted.Set(false)
	tt.Frame()
	mounted.Set(true)
	tt.Frame()
	if input == before || numberDraft(tt, "Amount") != "100" {
		t.Fatal("unmount retained local draft")
	}
	clean(t, tt)
}

func TestInputNumberOptionalStepsAndPrecision(t *testing.T) {
	for _, sample := range []struct {
		name  string
		value nui.Optional[float64]
		opts  nui.InputNumberOptions
		key   ui.Key
		want  float64
	}{
		{"empty", nui.Optional[float64]{}, nui.InputNumberOptions{Min: nui.Set(5.0), Step: 2}, ui.KeyUp, 5},
		{"starting", nui.Optional[float64]{}, nui.InputNumberOptions{StartingValue: nui.Set(40.0), Step: 3}, ui.KeyDown, 40},
		{"off grid", nui.Set(18.98), nui.InputNumberOptions{}, ui.KeyUp, 19},
		{"page", nui.Set(18.98), nui.InputNumberOptions{}, ui.KeyPageDown, 9},
		{"tiny", nui.Set(1e-13), nui.InputNumberOptions{Step: 1e-13}, ui.KeyUp, 2e-13},
		{"large decimal", nui.Set(9000.1), nui.InputNumberOptions{Step: .1}, ui.KeyUp, 9000.2},
		{"decimal max", nui.Set(.2), nui.InputNumberOptions{Min: nui.Set(.1), Max: nui.Set(.3), Step: .1}, ui.KeyUp, .3},
		{"off grid max", nui.Set(9.0), nui.InputNumberOptions{Max: nui.Set(9.5)}, ui.KeyUp, 9},
		{"free", nui.Set(1.4), nui.InputNumberOptions{StepSnapping: nui.Set(false)}, ui.KeyUp, 2.4},
		{"direction", nui.Set(20.0), nui.InputNumberOptions{Max: nui.Set(10.0), AllowInvalid: true}, ui.KeyUp, 20},
	} {
		t.Run(sample.name, func(t *testing.T) {
			value := ui.NewSignal(sample.value)
			calls := 0
			sample.opts.Label = "Number"
			sample.opts.OnValueChange = func(nui.Optional[float64]) { calls++ }
			tt := tester(t, func() { nui.InputNumber(nui.Fixed(nui.Light()), value, sample.opts).Style(s.Width(300)) }, 360, 100)
			click(t, tt, "Number")
			tt.Key(0, sample.key)
			wantCalls := 1
			if sample.value == nui.Set(sample.want) {
				wantCalls = 0
			}
			if value.Peek() != nui.Set(sample.want) || calls != wantCalls {
				t.Fatalf("value %v calls %d", value.Peek(), calls)
			}
			clean(t, tt)
		})
	}
}

func TestInputNumberRepeatBoundsDisabledAndUnmount(t *testing.T) {
	value := ui.NewSignal(nui.Set(5.0))
	disabled, ancestor, readOnly, shown, mounted := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(true)
	changes := 0
	tt := tester(t, func() {
		ui.Column().Disabled(ancestor).Children(func() {
			ui.Show(mounted, func() {
				nui.InputNumber(nui.Fixed(nui.Light()), value, func() nui.InputNumberOptions {
					return nui.InputNumberOptions{Label: "Repeat", Disabled: disabled.Get(), ReadOnly: readOnly.Get(), Increment: nui.Set(shown.Get()), Min: nui.Set(0.0), Max: nui.Set(20.0), OnValueChange: func(nui.Optional[float64]) { changes++ }}
				}).Style(s.Width(300))
			})
		})
	}, 360, 100)
	r := bounds(t, tt, "Increase Repeat")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.Advance(400 * time.Millisecond)
	tt.Advance(60 * time.Millisecond)
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if value.Peek().Value != 8 || changes != 3 || !tt.Focused("Repeat") {
		t.Fatalf("hold %v calls%d focus%v", value.Peek(), changes, tt.Focused("Repeat"))
	}
	for i, flag := range []*ui.Signal[bool]{disabled, ancestor, readOnly} {
		r = bounds(t, tt, "Increase Repeat")
		tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
		before := changes
		flag.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if changes != before {
			t.Fatalf("disabled hold mode%d kept repeating %d to %d, focus%v", i, before, changes, tt.Focused("Repeat"))
		}
		click(t, tt, "Increase Repeat")
		click(t, tt, "Repeat")
		tt.Key(0, ui.KeyUp)
		tt.Type("9")
		if changes != before {
			t.Fatal("disabled/read-only input accepted an edit")
		}
		flag.Set(false)
		tt.Frame()
	}
	r = bounds(t, tt, "Increase Repeat")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	before := changes
	shown.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if changes != before {
		t.Fatal("hidden hold kept repeating")
	}
	click(t, tt, "Repeat")
	r = bounds(t, tt, "Repeat")
	tt.Scroll(ui.Point{X: r.X + 5, Y: r.Y + 5}, 0, 20)
	if changes != before+1 {
		t.Fatal("focused wheel did not step once")
	}
	mounted.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if changes != before+1 {
		t.Fatal("unmounted timer survived")
	}
	clean(t, tt)
}

func TestInputNumberFormDraftErrorsAndLocale(t *testing.T) {
	value := ui.NewSignal(nui.Set(2.0))
	form := nui.NewFormState()
	submits := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.Form(th, form, nui.FormOptions{OnSubmit: func(nui.FormValues) { submits++ }}, func(th nui.Theme) {
			nui.FormField(th, func() nui.FormFieldOptions {
				return nui.FormFieldOptions{Name: "quantity", Label: "Quantity", Value: fmtNumber(value.Get())}
			}, func(th nui.Theme) {
				nui.InputNumber(th, value, nui.InputNumberOptions{Label: "Amount", Max: nui.Set(10.0)})
			})
		})
	}, 360, 160)
	click(t, tt, "Amount")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("11")
	form.Submit()
	tt.Frame()
	if submits != 0 || value.Peek() != nui.Set(2.0) || form.Field("quantity").Peek().Error == "" || !tt.Focused("Amount") {
		t.Fatal("invalid draft escaped validation")
	}
	ticket := form.BeginAsync()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	form.CompleteAsync(ticket, nui.FormErrors{"": "Server"})
	if ui.Untrack(form.Errors)[""] != "Server" {
		t.Fatal("translation alone invalidated ticket")
	}
	tt.Frame()
	click(t, tt, "Amount")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if value.Peek().Set {
		t.Fatal("optional empty draft did not clear value")
	}
	form.ClearErrors()
	form.Submit()
	tt.Frame()
	if submits != 1 {
		t.Fatal("valid empty optional could not submit")
	}
	clean(t, tt)
}

func fmtNumber(v nui.Optional[float64]) string {
	if !v.Set {
		return ""
	}
	return strconv.FormatFloat(v.Value, 'f', -1, 64)
}

func TestInputNumberOrientationAccessoriesAndFocus(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		value := ui.NewSignal(nui.Set(5.0))
		vertical := ui.NewSignal(false)
		focused := ui.NewSignal(false)
		shown := ui.NewSignal(true)
		var input *ui.TextInputElement
		tt := tester(t, func() {
			input = nui.InputNumber(nui.Fixed(nui.Light()), value, func() nui.InputNumberOptions {
				o := nui.InputNumberOptions{Label: "Amount", Leading: lucide.Search(), Trailing: lucide.Check(), Clearable: true, FocusOnChange: nui.Set(focused.Get()), Increment: nui.Set(shown.Get())}
				if vertical.Get() {
					o.Orientation = nui.Vertical
				}
				return o
			})
			input.Style(s.Width(320))
		}, 380, 100)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
		}
		before := input
		click(t, tt, "Increase Amount")
		if !tt.Focused("Increase Amount") {
			t.Fatal("FocusOnChange false lost button focus")
		}
		vertical.Set(true)
		tt.Frame()
		if input != before || !tt.Focused("Increase Amount") {
			t.Fatal("orientation remounted focused controls")
		}
		up, down := bounds(t, tt, "Increase Amount"), bounds(t, tt, "Decrease Amount")
		if up.X != down.X || up.Y >= down.Y {
			t.Fatal("vertical buttons not stacked")
		}
		shown.Set(false)
		tt.Frame()
		if !input.Focused() {
			t.Fatal("hiding the focused step button did not restore editor focus")
		}
		focused.Set(true)
		tt.Frame()
		click(t, tt, "Decrease Amount")
		if !input.Focused() {
			t.Fatal("FocusOnChange true did not restore editor")
		}
		click(t, tt, "Clear Amount")
		if value.Peek().Set || !input.Focused() {
			t.Fatal("clear action did not clear model/focus editor")
		}
		clean(t, tt)
	}
}

func TestInputNumberStepButtonOptions(t *testing.T) {
	// MyGo tints both icons with the button color. Give each a distinct
	// silhouette so substituting or swapping the icons also fails the test.
	left := ui.MustParseSVG([]byte(`<svg viewBox="0 0 10 10"><rect width="4" height="10"/></svg>`))
	right := ui.MustParseSVG([]byte(`<svg viewBox="0 0 10 10"><rect x="6" width="4" height="10"/></svg>`))
	for _, orientation := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
		t.Run(fmt.Sprint(orientation), func(t *testing.T) {
			value := ui.NewSignal(nui.Set(5.0))
			iconUp, iconDown := ui.NewSignal[*ui.SVG](nil), ui.NewSignal[*ui.SVG](nil)
			blockUp, blockDown := ui.NewSignal(false), ui.NewSignal(false)
			tt := tester(t, func() {
				nui.InputNumber(nui.Fixed(nui.Light()), value, func() nui.InputNumberOptions {
					up := nui.ButtonOptions{Disabled: blockUp.Get(), Leading: iconUp.Get()}
					down := nui.ButtonOptions{Disabled: blockDown.Get(), Leading: iconDown.Get()}
					return nui.InputNumberOptions{Label: "Seats", Orientation: orientation, Max: nui.Set(6.0), IncrementOptions: &up, DecrementOptions: &down}
				}).Style(s.Width(300))
			}, 360, 100)
			iconUp.Set(left)
			iconDown.Set(right)
			tt.Frame()
			for label, offset := range map[string]float32{"Increase Seats": -5, "Decrease Seats": 5} {
				center := bounds(t, tt, label).Center()
				ink := pixel(tt, ui.Point{X: center.X + offset, Y: center.Y})
				gap := pixel(tt, ui.Point{X: center.X - offset, Y: center.Y})
				if !shows(ink, nui.Light().Primary) || shows(gap, nui.Light().Primary) {
					t.Errorf("%s Leading ink = %v, gap = %v", label, ink, gap)
				}
			}
			state := func(up, down bool) {
				t.Helper()
				tt.Frame()
				for label, want := range map[string]bool{"Increase Seats": up, "Decrease Seats": down} {
					if a := accessByRole(t, tt, ui.RoleButton, label); a.Disabled == want {
						t.Fatalf("%q disabled = %v, want %v", label, a.Disabled, !want)
					}
				}
			}
			state(true, true)
			blockUp.Set(true)
			state(false, true)
			click(t, tt, "Increase Seats")
			click(t, tt, "Decrease Seats")
			if value.Peek().Value != 4 {
				t.Fatal("disabled increment changed the value", value.Peek())
			}
			blockUp.Set(false)
			blockDown.Set(true)
			state(true, false)
			blockDown.Set(false)
			value.Set(nui.Set(6.0))
			// An enabled button option does not override the field's own limit.
			state(false, true)
			clean(t, tt)
		})
	}
}

func TestInputNumberGeometryAcrossSizesAndDirections(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, orientation := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
			for _, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
				tt := tester(t, func() {
					nui.InputNumber(nui.Fixed(nui.Light()), ui.NewSignal(nui.Set(2.0)), nui.InputNumberOptions{Label: "Size", Size: size, Orientation: orientation}).Style(s.Width(300))
				}, 360, 100)
				tt.SetDirection(direction)
				tt.Frame()
				root, up, down := bounds(t, tt, "Size"), bounds(t, tt, "Increase Size"), bounds(t, tt, "Decrease Size")
				for _, b := range []ui.Rect{up, down} {
					if b.W <= 0 || b.H <= 0 || b.X < root.X || b.Y < root.Y || b.X+b.W > root.X+root.W+1 || b.Y+b.H > root.Y+root.H+1 {
						t.Fatalf("button outside field size%d orientation%d direction%d: %v %v", size, orientation, direction, root, b)
					}
				}
				if orientation == nui.Vertical {
					if up.Y+up.H > down.Y+1 {
						t.Fatal("vertical buttons overlap")
					}
				} else if (down.X < up.X) != (direction == ui.LeftToRight) {
					t.Fatal("horizontal controls lost logical direction")
				}
				clean(t, tt)
			}
		}
	}
}

func numberDraft(tt *ui.Tester, label string) string {
	a, _ := tt.AccessByRole(ui.RoleTextField, label)
	return a.Value
}

func TestInputNumberHistoryNotifiesDraftAndValidValue(t *testing.T) {
	value := ui.NewSignal(nui.Set(2.0))
	changes, texts, clears := 0, 0, 0
	tt := tester(t, func() {
		nui.InputNumber(nui.Fixed(nui.Light()), value, nui.InputNumberOptions{Label: "Count", Clearable: true, OnChange: func(string) { texts++ }, OnClear: func() { clears++ }, OnValueChange: func(nui.Optional[float64]) { changes++ }}).Style(s.Width(300))
	}, 360, 100)
	check := func(draft string, want nui.Optional[float64], edits, commits int) {
		t.Helper()
		if got := numberDraft(tt, "Count"); got != draft || value.Peek() != want || changes != commits || texts != edits {
			t.Fatalf("draft=%q value=%v OnChange=%d OnValueChange=%d, want %q %v %d %d", got, value.Peek(), texts, changes, draft, want, edits, commits)
		}
	}
	click(t, tt, "Count")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("7")
	check("7", nui.Set(7.0), 1, 1)
	tt.Key(ui.Ctrl, ui.KeyZ)
	check("2", nui.Set(2.0), 2, 2)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	check("7", nui.Set(7.0), 3, 3)
	click(t, tt, "Clear Count")
	check("", nui.Optional[float64]{}, 4, 4)
	tt.Key(ui.Ctrl, ui.KeyZ)
	check("7", nui.Set(7.0), 5, 5)
	if clears != 1 {
		t.Fatalf("OnClear fired %d times", clears)
	}
	value.Set(nui.Set(9.0))
	tt.Frame()
	check("9", nui.Set(9.0), 5, 5)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("-")
	check("-", nui.Set(9.0), 6, 5)
	tt.Command("undo")
	check("9", nui.Set(9.0), 7, 5)
	tt.Command("redo")
	check("-", nui.Set(9.0), 8, 5)
	clean(t, tt)
}

func TestSlidersShareSignalAndKeepFocusAcrossOptions(t *testing.T) {
	value := ui.NewSignal(.2)
	vertical, disabled := ui.NewSignal(false), ui.NewSignal(false)
	calls, commits := [2]int{}, [2]int{}
	var first ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Column().Style(s.Padding(24), s.Gap(20)).Children(func() {
			for i := range 2 {
				e := nui.Slider(th, value, func() nui.SliderOptions {
					return nui.SliderOptions{Label: fmt.Sprintf("Amount %d", i), Max: nui.Set(1.0), Step: .1, Vertical: vertical.Get(), Disabled: disabled.Get(), OnChange: func(float64) { calls[i]++ }, OnCommit: func(float64) { commits[i]++ }}
				})
				if i == 0 {
					first = e
				}
			}
		})
	}, 400, 480)
	first.Focus()
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if value.Peek() != .3 || calls != [2]int{1, 0} || commits != [2]int{1, 0} {
		t.Fatalf("effective edit %v %v %v", value.Peek(), calls, commits)
	}
	a, _ := tt.AccessNamed("Amount 1")
	if a.Now != .3 {
		t.Fatal("second slider did not follow shared value")
	}
	value.Set(.6)
	tt.Frame()
	if calls != [2]int{1, 0} {
		t.Fatal("app assignment notified")
	}
	vertical.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if !first.Focused() {
		t.Fatal("presentation change lost focus")
	}
	tt.Key(0, ui.KeyUp)
	if value.Peek() != .7 || calls != [2]int{2, 0} {
		t.Fatal("vertical keyboard step failed")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if value.Peek() != .7 {
		t.Fatal("disabled slider changed")
	}
	clean(t, tt)
}

func TestSliderDecimalOffsetsAndSmallSteps(t *testing.T) {
	for _, tc := range []struct{ lo, value, hi, step, want float64 }{{0, .3, .35, .1, .35}, {.05, .05, 1, .1, .15}, {-.3, -.3, 1, .1, -.2}, {0, 2e-7, 1, 1e-7, 3e-7}} {
		v := ui.NewSignal(tc.value)
		calls := 0
		tt := tester(t, func() {
			nui.Slider(nui.App(nui.AppConfig{}), v, nui.SliderOptions{Label: "Amount", Min: nui.Set(tc.lo), Max: nui.Set(tc.hi), Step: tc.step, OnChange: func(float64) { calls++ }})
		}, 300, 80)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		if v.Peek() != tc.want || calls != 1 {
			t.Fatalf("%v: %.17g, calls=%d", tc, v.Peek(), calls)
		}
		clean(t, tt)
	}
}

func TestSliderParentDisablingCancelsDrag(t *testing.T) {
	v, disabled := ui.NewSignal(20.0), ui.NewSignal(false)
	changes, commits := 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Box().Disabled(disabled).Children(func() {
			nui.Slider(th, v, nui.SliderOptions{Label: "Amount", OnChange: func(float64) { changes++ }, OnCommit: func(float64) { commits++ }}).Style(s.Width(300))
		})
	}, 360, 100)
	r := bounds(t, tt, "Amount")
	point := func(v float32) ui.Point { return ui.Point{X: r.X + 8 + (r.W-16)*v/100, Y: r.Y + r.H/2} }
	tt.Press(point(20), 0)
	tt.MoveTo(point(30))
	disabled.Set(true)
	tt.Frame()
	tt.Release(point(30))
	disabled.Set(false)
	tt.Frame()
	tt.MoveTo(point(60))
	if v.Peek() != 30 || changes != 1 || commits != 0 {
		t.Fatalf("cancelled drag: %v changes=%d commits=%d", v.Peek(), changes, commits)
	}
	clean(t, tt)
}

func TestSliderApplicationValuesRemainOwnedAndNativeTooltip(t *testing.T) {
	v := ui.NewSignal(130.0)
	changes := 0
	tt := tester(t, func() {
		nui.Slider(nui.App(nui.AppConfig{}), v, nui.SliderOptions{Label: "Amount", Tooltip: true, OnChange: func(float64) { changes++ }}).Style(s.Width(280))
	}, 320, 140)
	if v.Peek() != 130 || changes != 0 {
		t.Fatal("construction rewrote app-owned state")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Advance(time.Second)
	if v.Peek() != 100 || changes != 1 {
		t.Fatal("user editing did not clamp the value")
	}
	if !tt.HasText("100") {
		t.Fatal("keyboard focus did not show the native value tooltip")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if tt.HasText("100") {
		t.Fatal("Escape did not dismiss the native tooltip")
	}
	v.Set(-10)
	tt.Frame()
	if v.Peek() != -10 || changes != 1 {
		t.Fatal("app assignment was normalized or notified")
	}
	clean(t, tt)
}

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
	click(t, tt, "Price minimum")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Price minimum") || low.Peek() != 25 || high.Peek() != 80 || changes != 1 || commits != 1 {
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

func TestInputNumberControlledRollback(t *testing.T) {
	for _, optional := range []bool{false, true} {
		t.Run(fmt.Sprint(optional), func(t *testing.T) {
			n, opt := ui.NewSignal(1.0), ui.NewSignal(nui.Set(1.0))
			calls := 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				opts := nui.InputNumberOptions{Label: "Amount", OnValueChange: func(nui.Optional[float64]) {
					calls++
					n.Set(1)
					opt.Set(nui.Set(1.0))
				}}
				if optional {
					nui.InputNumber(th, opt, opts)
				} else {
					nui.InputNumber(th, n, opts)
				}
			}, 450, 220)
			click(t, tt, "Amount")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("5")
			if numberDraft(tt, "Amount") != "1" || n.Peek() != 1 || opt.Peek() != nui.Set(1.0) || calls != 1 || !tt.Focused("Amount") {
				t.Fatal("rejected edit survived or notified twice")
			}
			clean(t, tt)
		})
	}
}

func TestInputNumberRevalidatesDraftBeforeFormSubmission(t *testing.T) {
	form, value, limit := nui.NewFormState(), ui.NewSignal(1.0), ui.NewSignal(10.0)
	var sent nui.FormValues
	calls := 0
	tt := tester(t, func() {
		nui.Form(nui.Fixed(nui.Light()), form, nui.FormOptions{OnSubmit: func(v nui.FormValues) { sent = v }}, func(th nui.Theme) {
			nui.FormField(th, func() nui.FormFieldOptions { return nui.FormFieldOptions{Name: "num", Value: fmt.Sprint(value.Get())} }, func(th nui.Theme) {
				nui.InputNumber(th, value, func() nui.InputNumberOptions {
					return nui.InputNumberOptions{Label: "Amount", Max: nui.Set(limit.Get()), OnValueChange: func(nui.Optional[float64]) { calls++ }}
				})
			})
			nui.Button(th, "Save", nui.ButtonOptions{}).OnClick(form.Submit)
		})
	}, 480, 300)
	click(t, tt, "Amount")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("20")
	if value.Peek() != 1 || form.Field("num").Peek().Error == "" {
		t.Fatal("out-of-range draft became valid")
	}
	limit.Set(30)
	tt.Frame()
	click(t, tt, "Save")
	if sent["num"] != "20" || numberDraft(tt, "Amount") != "20" || value.Peek() != 20 || calls != 0 {
		t.Fatalf("value=%v sent=%v calls=%d", value.Peek(), sent, calls)
	}
	clean(t, tt)
}
