package nui_test

import (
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

// If native undo starts reporting text changes, update docs/compatibility.md,
// docs/forms-data.md, docs/migration.md and the bilingual InputNumber reference.
func TestInputNumberNativeUndoRestoresModelWithoutCallbacks(t *testing.T) {
	value := ui.NewSignal(nui.Set(2.0))
	changes, texts, clears := 0, 0, 0
	tt := tester(t, func() {
		nui.InputNumber(nui.Fixed(nui.Light()), value, nui.InputNumberOptions{Label: "Count", Clearable: true, OnChange: func(string) { texts++ }, OnClear: func() { clears++ }, OnValueChange: func(nui.Optional[float64]) { changes++ }}).Style(s.Width(300))
	}, 360, 100)
	click(t, tt, "Count")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("7")
	if value.Peek() != nui.Set(7.0) || changes != 1 || texts != 1 {
		t.Fatal("typed change count")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value.Peek() != nui.Set(2.0) || numberDraft(tt, "Count") != "2" || changes != 1 || texts != 1 {
		t.Fatal("native undo behavior changed; revisit the named docs")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if value.Peek() != nui.Set(7.0) || changes != 1 || texts != 1 {
		t.Fatal("native redo behavior changed; revisit the named docs")
	}
	click(t, tt, "Clear Count")
	if value.Peek().Set || changes != 2 || texts != 2 || clears != 1 {
		t.Fatalf("clear %v changes%d texts%d clears%d", value.Peek(), changes, texts, clears)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value.Peek() != nui.Set(7.0) || changes != 2 || texts != 2 {
		t.Fatal("undo clear should restore silently")
	}
	value.Set(nui.Set(9.0))
	tt.Frame()
	if numberDraft(tt, "Count") != "9" || changes != 2 || texts != 2 {
		t.Fatal("application write notified")
	}
	clean(t, tt)
}
