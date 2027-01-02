package nui_test

import (
	"bytes"
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// Compare the same selection and value with the pointer away. Only the
// keyboard interaction should add a focus ring.
func TestPointerAndKeyboardFocusRings(t *testing.T) {
	for _, tc := range []struct {
		name, target, focus string
		key                 ui.Key
	}{
		{"tree", "Alpha", "Alpha", ui.KeyHome},
		{"tree multiple", "Alpha", "Alpha", ui.KeyHome},
		{"tree arrow", "Parent", "Parent", ui.KeyHome},
		{"rating", "Rating 1", "Rating", ui.KeyHome},
		{"thumb", "Range minimum", "Range minimum", ui.KeyHome},
		{"track", "Range", "Range minimum", ui.KeyHome},
		{"overlap", "Range", "Range maximum", ui.KeyEnd},
		{"step button", "Increase Amount", "Increase Amount", ui.KeySpace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(1.0)
			low, high := ui.NewSignal(50.0), ui.NewSignal(50.0)
			open := ui.NewSet[string]()
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
					nodes := []nui.TreeNode{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
					switch tc.name {
					case "tree":
						nui.Tree(th, ui.NewSignal(""), open, nodes, nui.TreeOptions{Label: "Files", Height: 120}).Style(s.Width(280))
					case "tree multiple":
						nui.TreeMultiple(th, ui.NewSet[string](), open, nodes, nui.TreeOptions{Label: "Files", Height: 120}).Style(s.Width(280))
					case "tree arrow":
						nui.Tree(th, ui.NewSignal(""), open, []nui.TreeNode{{ID: "p", Label: "Parent", Children: nodes}}, nui.TreeOptions{Label: "Files", Height: 120}).Style(s.Width(280))
					case "rating":
						nui.InputRating(th, ui.NewSignal(0), nui.InputRatingOptions{Label: "Rating"})
					case "thumb", "track":
						nui.RangeSlider(th, ui.NewSignal(0.0), ui.NewSignal(100.0), nui.RangeSliderOptions{Label: "Range"}).Style(s.Width(280))
					case "overlap":
						nui.RangeSlider(th, low, high, nui.RangeSliderOptions{Label: "Range"}).Style(s.Width(280))
					case "step button":
						nui.InputNumber(th, value, nui.InputNumberOptions{Label: "Amount", FocusOnChange: nui.Set(false)}).Style(s.Width(280))
					}
				})
			}, 340, 176)
			away := ui.Point{X: 330, Y: 166}
			render := func() []byte {
				tt.MoveTo(away)
				tt.Advance(250 * time.Millisecond)
				return tt.Image().Pix
			}
			press := func() {
				switch tc.name {
				case "tree arrow":
					r := bounds(t, tt, tc.target)
					tt.ClickAt(ui.Point{X: r.X + r.W - 18, Y: r.Y + r.H/2})
				case "track":
					r := bounds(t, tt, tc.target)
					tt.ClickAt(ui.Point{X: r.X + r.W/4, Y: r.Y + r.H/2})
				case "overlap":
					low.Set(50)
					high.Set(50)
					tt.Frame()
					r := bounds(t, tt, tc.target)
					tt.Press(r.Center(), 0)
					to := ui.Point{X: r.X + 3*r.W/4, Y: r.Y + r.H/2}
					tt.MoveTo(to)
					tt.Release(to)
					if low.Peek() != 50 || high.Peek() <= 50 {
						t.Fatal("overlapping thumbs did not separate")
					}
				default:
					click(t, tt, tc.target)
				}
				if !tt.Focused(tc.focus) && !lit(tt, tc.focus) {
					t.Fatalf("click did not focus %q", tc.focus)
				}
			}
			press()
			if tc.name == "tree arrow" && !open.PeekHas("p") {
				t.Fatal("arrow did not expand the branch")
			}
			mouse := render()
			tt.ClickAt(away)
			if !bytes.Equal(mouse, render()) {
				t.Error("pointer left a focus ring")
			}
			press()
			tt.Key(0, tc.key)
			if tc.name == "step button" && value.Peek() != 4 {
				t.Fatalf("expected two clicks and one keyboard step, got %v", value.Peek())
			}
			keys := render()
			tt.ClickAt(away)
			if bytes.Equal(keys, render()) {
				t.Error("keyboard navigation after a click did not reveal focus")
			}
			mods := ui.Modifiers(0)
			if tc.name == "step button" || tc.name == "overlap" {
				mods = ui.Shift // Enter from the last tab stop.
			}
			tt.Key(mods, ui.KeyTab)
			if !bytes.Equal(keys, render()) {
				t.Error("Tab did not restore the same keyboard indicator")
			}
			clean(t, tt)
		})
	}
}

func TestTabEntryWithSecondItemSelected(t *testing.T) {
	for _, tc := range []struct{ group, firstFocus string }{
		{"ToggleGroup", "Alpha"},
		{"ToggleGroupMultiple", "Alpha"},
		{"CheckboxGroup", "Alpha"},
		{"Stepper", "Alpha"},
		{"RadioGroup", "Beta"},
		{"Tabs", "Beta"},
	} {
		t.Run(tc.group, func(t *testing.T) {
			value := ui.NewSignal("b")
			multiple := ui.NewSignalFunc([]string{"b"}, slices.Equal)
			checked := ui.NewSet("b")
			toggles := []nui.ToggleGroupItem[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}
			choices := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				ui.Column().Style(s.Padding(16), s.Gap(16)).Children(func() {
					switch tc.group {
					case "ToggleGroup":
						nui.ToggleGroup(th, value, toggles, nui.ToggleGroupOptions{})
					case "ToggleGroupMultiple":
						nui.ToggleGroupMultiple(th, multiple, toggles, nui.ToggleGroupOptions{})
					case "CheckboxGroup":
						nui.CheckboxGroup(th, checked, choices, nui.CheckboxGroupOptions{})
					case "Stepper":
						nui.Stepper(th, value, []nui.StepItem{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}, nui.StepperOptions{})
					case "RadioGroup":
						nui.RadioGroup(th, value, choices, nui.RadioGroupOptions{})
					case "Tabs":
						nui.Tabs(th, value, []nui.TabItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, nui.TabsOptions{Content: nui.Set(false)})
					}
					nui.Button(th, "After", nui.ButtonOptions{})
				})
			}, 420, 240)
			// With the selection fixed, only the keyboard ring changes the image.
			idle := tt.Image().Pix
			check := func(want string) {
				t.Helper()
				if !tt.Focused(want) || bytes.Equal(idle, tt.Image().Pix) {
					t.Fatalf("expected visible keyboard focus on %s", want)
				}
				if value.Peek() != "b" || !slices.Equal(multiple.Peek(), []string{"b"}) || !checked.PeekHas("b") || checked.PeekLen() != 1 {
					t.Fatal("moving focus changed the selection")
				}
			}
			tt.Key(0, ui.KeyTab)
			check(tc.firstFocus)
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyTab)
			check("After")
			tt.Key(ui.Shift, ui.KeyTab)
			check("Beta")
			clean(t, tt)
		})
	}
}

func TestUnhandledEscapeKeepsKeyboardFocusAndTabOrder(t *testing.T) {
	var button, field, after ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Children(func() {
			button = nui.Button(th, "Start", nui.ButtonOptions{})
			field = nui.Input(th, ui.NewSignal("Draft"), nui.InputOptions{Label: "Name"}).Element
			after = nui.Button(th, "After", nui.ButtonOptions{})
		})
	}, 320, 180)
	for _, e := range []ui.Element{button, field} {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEscape)
		if !e.Focused() || !e.FocusVisible() {
			t.Fatal("unhandled Escape lost keyboard focus or its ring")
		}
	}
	tt.Key(0, ui.KeyTab)
	if !after.Focused() || !after.FocusVisible() {
		t.Fatal("Tab did not continue from the focused editor")
	}
	clean(t, tt)
}

func TestCheckboxAndSwitchShareSignalsAndNotifyOnce(t *testing.T) {
	for _, kind := range []string{"checkbox", "switch"} {
		t.Run(kind, func(t *testing.T) {
			value, disabled := ui.NewSignal(false), ui.NewSignal(false)
			calls := [2]int{}
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{})
				ui.Column().Style(s.Gap(12)).Children(func() {
					for i := range 2 {
						label, changed := fmt.Sprintf("Choice %d", i), func(bool) { calls[i]++ }
						if kind == "checkbox" {
							nui.Checkbox(th, value, func() nui.CheckboxOptions {
								return nui.CheckboxOptions{Label: label, Disabled: disabled.Get(), OnChange: changed}
							})
						} else {
							nui.Switch(th, value, func() nui.SwitchOptions {
								return nui.SwitchOptions{Label: label, Disabled: disabled.Get(), OnChange: changed}
							})
						}
					}
				})
			}, 320, 180)
			click(t, tt, "Choice 0")
			if !value.Peek() || calls != [2]int{1, 0} {
				t.Fatalf("click %v %v", value.Peek(), calls)
			}
			value.Set(false)
			tt.Frame()
			for i := range 2 {
				a, _ := tt.AccessNamed(fmt.Sprintf("Choice %d", i))
				if a.Checked {
					t.Fatal("application assignment did not update both controls")
				}
			}
			if calls != [2]int{1, 0} {
				t.Fatal("application assignment notified")
			}
			click(t, tt, "Choice 1")
			tt.Key(0, ui.KeySpace)
			if value.Peek() || calls != [2]int{1, 2} {
				t.Fatalf("keyboard %v %v", value.Peek(), calls)
			}
			disabled.Set(true)
			tt.Frame()
			click(t, tt, "Choice 0")
			tt.Key(0, ui.KeySpace)
			if value.Peek() || calls != [2]int{1, 2} {
				t.Fatal("disabled choice changed")
			}
			clean(t, tt)
		})
	}
}

func TestSwitchLoadingBlocksControlAndFieldActivation(t *testing.T) {
	on, loading := ui.NewSignal(false), ui.NewSignal(true)
	calls := 0
	tt := tester(t, func() {
		nui.FormField(nui.App(nui.AppConfig{}), nui.FormFieldOptions{Label: "Field", Required: true}, func(th nui.Theme) {
			nui.Switch(th, on, func() nui.SwitchOptions {
				return nui.SwitchOptions{Label: "Power", Loading: loading.Get(), OnChange: func(bool) { calls++ }}
			})
		})
	}, 320, 150)
	click(t, tt, "Field")
	tt.Key(0, ui.KeySpace)
	if on.Peek() || calls != 0 {
		t.Fatal("loading switch activated through its field")
	}
	a, _ := tt.AccessByRole(ui.RoleSwitch, "Power")
	if !a.Disabled || !a.Busy {
		t.Fatal("loading switch semantics missing")
	}
	loading.Set(false)
	tt.Frame()
	click(t, tt, "Field")
	if !on.Peek() || calls != 1 {
		t.Fatal("field did not toggle enabled switch once")
	}
	clean(t, tt)
}

func TestSwitchSettlesAtEachMotionLevelAndDirection(t *testing.T) {
	for _, level := range motionLevels {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/%v", level, dark), func(t *testing.T) {
				on := ui.NewSignal(false)
				marker := s.RGB(255, 0, 255)
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{}).Derive(func(t nui.Tokens) nui.Tokens {
						t.Motion.Reduce = level.reduce
						t.Motion.Disabled = level.off
						t.Motion.Transition = 400 * time.Millisecond
						return t
					})
					nui.Switch(th, on, nui.SwitchOptions{Label: "Power", CheckedIcon: lucide.Check(), UncheckedIcon: lucide.X(), Slots: nui.Slots{nui.Thumb: s.Background(marker)}})
				}, 300, 100, ui.TesterOptions{Dark: dark, ReduceMotion: level.desktop})
				position := func() int {
					first, _, n := inkSpan(tt.Image(), bounds(t, tt, "Power"), marker, false)
					if n == 0 {
						t.Fatal("thumb slot color is not visible")
					}
					return first
				}
				start := position()
				before := slices.Clone(tt.Image().Pix)
				on.Set(true)
				tt.Frame()
				tt.Advance(100 * time.Millisecond)
				moving := position()
				tt.Advance(time.Second)
				end := position()
				if level == levelFull {
					if moving <= start || moving >= end {
						t.Fatalf("Full did not interpolate the thumb: %d/%d/%d", start, moving, end)
					}
				} else if moving != end {
					t.Fatalf("Reduced/Off moved the thumb over time: %d/%d", moving, end)
				}
				if bytes.Equal(before, tt.Image().Pix) {
					t.Fatal("switch did not show its checked state")
				}
				settled := slices.Clone(tt.Image().Pix)
				tt.Advance(time.Second)
				if !bytes.Equal(settled, tt.Image().Pix) || tt.FrameRequested() {
					t.Fatal("settled switch requested more animation")
				}
				tt.SetDirection(ui.RightToLeft)
				tt.Frame()
				tt.Advance(time.Second)
				if bytes.Equal(settled, tt.Image().Pix) {
					t.Fatal("switch did not mirror its layout")
				}
				clean(t, tt)
			})
		}
	}
}

func TestCheckboxGroupKeysLimitsAndImmutableOptions(t *testing.T) {
	selected := ui.NewSet[string]()
	limit := ui.NewSignal(1)
	disabled, horizontal := ui.NewSignal(false), ui.NewSignal(false)
	items := ui.NewSignalFunc([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Disabled", Disabled: true}}, nil)
	calls := 0
	tt := tester(t, func() {
		nui.CheckboxGroup(nui.App(nui.AppConfig{}), selected, items, func() nui.CheckboxGroupOptions {
			return nui.CheckboxGroupOptions{Label: "Features", Max: nui.Set(limit.Get()), Disabled: disabled.Get(), Horizontal: horizontal.Get(), OnChange: func() { calls++ }}
		})
	}, 400, 180)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Beta") || selected.PeekLen() != 0 {
		t.Fatal("checkbox arrows selected an item")
	}
	tt.Key(0, ui.KeySpace)
	click(t, tt, "Alpha")
	if !selected.PeekHas("b") || selected.PeekLen() != 1 || calls != 1 {
		t.Fatal("selection limit was not enforced")
	}
	a, _ := tt.AccessByRole(ui.RoleCheckBox, "Alpha")
	if !a.ReadOnly || !a.Focusable {
		t.Fatal("a limited checkbox should remain focusable and read-only")
	}
	next := slices.Clone(items.Peek())
	next[0].Label = "Renamed"
	slices.Reverse(next)
	items.Set(next)
	tt.Frame()
	if !tt.Focused("Renamed") || calls != 1 {
		t.Fatal("option publication lost focus or notified")
	}
	selected.Replace("a")
	tt.Frame()
	if calls != 1 {
		t.Fatal("application set replacement notified")
	}
	horizontal.Set(true)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Beta") || !selected.PeekHas("a") {
		t.Fatal("RTL roving focus changed the checkbox selection")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if calls != 1 {
		t.Fatal("disabled group accepted input")
	}
	clean(t, tt)
}

func TestCheckboxGroupZeroLimitAlsoBlocksFieldLabel(t *testing.T) {
	selected := ui.NewSet[string]()
	limit := ui.NewSignal(0)
	calls := 0
	tt := tester(t, func() {
		nui.FormField(nui.App(nui.AppConfig{}), nui.FormFieldOptions{Label: "Features"}, func(th nui.Theme) {
			nui.CheckboxGroup(th, selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, func() nui.CheckboxGroupOptions {
				return nui.CheckboxGroupOptions{Max: nui.Set(limit.Get()), OnChange: func() { calls++ }}
			})
		})
	}, 300, 180)
	click(t, tt, "Features")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if !tt.Focused("Beta") || selected.PeekLen() != 0 || calls != 0 {
		t.Fatal("zero limit changed state or blocked navigation")
	}
	limit.Set(1)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if !selected.PeekHas("b") || calls != 1 {
		t.Fatal("updated limit did not enable selection")
	}
	clean(t, tt)
}

func TestRadioGroupDynamicItemsAndSharedSignal(t *testing.T) {
	value := ui.NewSignal("b")
	calls := [2]int{}
	items := ui.NewSignalFunc([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Blocked", Disabled: true}}, nil)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Column().Style(s.Gap(16)).Children(func() {
			for i := range 2 {
				nui.RadioGroup(th, value, items, nui.RadioGroupOptions{Label: fmt.Sprintf("Group %d", i), Loop: nui.Set(false), OnChange: func() { calls[i]++ }})
			}
		})
	}, 400, 280)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Beta") {
		t.Fatal("Tab did not enter the selected radio")
	}
	tt.Key(0, ui.KeyDown)
	if value.Peek() != "b" || calls != [2]int{} {
		t.Fatal("non-looping group moved past its boundary")
	}
	tt.Key(0, ui.KeyUp)
	if value.Peek() != "a" || calls != [2]int{1, 0} {
		t.Fatalf("arrow change: %v %v", value.Peek(), calls)
	}
	next := []nui.Option[string]{{Value: "b", Label: "Updated Beta"}, {Value: "a", Label: "Updated Alpha"}, {Value: "d", Label: "Delta"}}
	items.Set(next)
	tt.Frame()
	if !tt.Focused("Updated Alpha") {
		t.Fatal("radio publication reset the focused item")
	}
	tt.Key(0, ui.KeyDown)
	if value.Peek() != "d" || calls != [2]int{2, 0} {
		t.Fatal("new radio was not keyboard-selectable")
	}
	value.Set("b")
	tt.Frame()
	if calls != [2]int{2, 0} {
		t.Fatal("shared app write notified")
	}
	items.Set(nil)
	tt.Frame()
	items.Set(next)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	clean(t, tt)
}

func TestChoiceTableSelectionKeepsAdjacentGeometry(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		values := ui.NewSet[string]()
		tt := tester(t, func() {
			nui.CheckboxGroup(nui.App(nui.AppConfig{DisableAnimations: true}), values, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Gamma"}}, nui.CheckboxGroupOptions{Variant: nui.ChoiceTable, Horizontal: horizontal})
		}, 480, 230)
		b, c := bounds(t, tt, "Beta"), bounds(t, tt, "Gamma")
		values.Add("a")
		tt.Frame()
		if after := bounds(t, tt, "Beta"); after != b || bounds(t, tt, "Gamma") != c {
			t.Errorf("horizontal=%v: adjacent selection shifted %v to %v", horizontal, b, after)
		}
		clean(t, tt)
	}
}

func TestChoiceVariantsAndPartOverrides(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, variant := range []nui.ChoiceVariant{nui.ChoiceList, nui.ChoiceCard, nui.ChoiceTable} {
			t.Run(fmt.Sprintf("%v/%v", dark, variant), func(t *testing.T) {
				value := ui.NewSignal(false)
				placement := ui.NewSignal(nui.IndicatorStart)
				marker := s.RGB(255, 0, 255)
				tt := tester(t, func() {
					nui.Checkbox(nui.App(nui.AppConfig{DisableAnimations: true}), value, func() nui.CheckboxOptions {
						return nui.CheckboxOptions{Label: "Choice", Description: "Description", Variant: variant, Indicator: placement.Get(), Highlight: true, CheckedIcon: lucide.Star(), Slots: nui.Slots{nui.Label: s.TextColor(marker)}}
					}).Style(s.Width(220))
				}, 280, 120, ui.TesterOptions{Dark: dark})
				for _, p := range []nui.IndicatorPlacement{nui.IndicatorStart, nui.IndicatorEnd, nui.IndicatorHidden} {
					placement.Set(p)
					tt.Frame()
					click(t, tt, "Choice")
					tt.Key(0, ui.KeyTab)
					if countWhere(tt.Image(), ui.Rect{W: 240, H: 120}, func(c color.RGBA) bool { return c.R > 180 && c.B > 180 && c.G < 80 }) == 0 {
						t.Fatal("Label override disappeared in a state")
					}
				}
				clean(t, tt)
			})
		}
	}
}

func TestChoiceGroupErrorAnnouncesOnceAndDescribesItems(t *testing.T) {
	for _, radio := range []bool{false, true} {
		t.Run(fmt.Sprint(radio), func(t *testing.T) {
			err := ui.NewSignal("")
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{})
				items := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}
				if radio {
					nui.RadioGroup(th, ui.NewSignal("a"), items, func() nui.RadioGroupOptions {
						return nui.RadioGroupOptions{Label: "Choices", ErrorMessage: err.Get()}
					})
				} else {
					nui.CheckboxGroup(th, ui.NewSet[string](), items, func() nui.CheckboxGroupOptions {
						return nui.CheckboxGroupOptions{Label: "Choices", ErrorMessage: err.Get()}
					})
				}
			}, 350, 220)
			tt.UseScreenReader()
			tt.Announcements()
			err.Set("Choose another value")
			tt.Frame()
			if notices := tt.Announcements(); len(notices) != 1 {
				t.Fatalf("group error announced %d times: %v", len(notices), notices)
			}
			for _, label := range []string{"Alpha", "Beta"} {
				a, ok := tt.AccessNamed(label)
				if !ok || !a.Invalid || !strings.Contains(a.Description, "Choose another value") {
					t.Fatalf("item lost error semantics: %+v", a)
				}
			}
			err.Set("")
			tt.Frame()
			a, _ := tt.AccessNamed("Alpha")
			if a.Invalid || strings.Contains(a.Description, "Choose another value") {
				t.Fatal("item retained a cleared error")
			}
			clean(t, tt)
		})
	}
}
