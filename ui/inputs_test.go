//go:build nui_legacy

package nui_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// MaxLength itself is covered by the TestInputLimit* tests.
func TestTextareaUnboundedAndLoadingInputEditable(t *testing.T) {
	text := strings.Repeat("line\n", 11) + "last"
	value, observed := "", ""
	maxRows := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Width(320).Children(func() {
			nui.Textarea(c, th, &text, nui.TextareaOptions{Label: "Text", AutoResize: true, MaxRows: maxRows})
			nui.Input(c, th, &value, nui.InputOptions{Label: "Loading", Loading: true, OnChange: func(v string) { observed = v }})
		})
	}, 400, 600)
	full := bounds(t, tt, "Text").H
	maxRows = 8
	tt.Frame()
	if full <= bounds(t, tt, "Text").H {
		t.Fatal("maxrows=0 still capped at eight lines")
	}
	click(t, tt, "Loading")
	tt.Type("a😀b")
	if value != "a😀b" || observed != value {
		t.Fatalf("a loading input must remain editable: %q / %q", value, observed)
	}
}

func TestInputCompositionClipboardReadOnlyAndNotices(t *testing.T) {
	var value string
	var changes int
	var readOnly bool
	tt := ui.NewTester(func(c *ui.Context) {
		s := nui.Window(c, nui.Light())
		ui.Column(c).Padding(16).Children(func() {
			p := nui.Input(c.Key("name"), s, &value, nui.InputOptions{Label: "Name", ReadOnly: readOnly, Leading: lucide.Search(), Trailing: lucide.Check(), Style: func(root, editor, leading, trailing ui.Element) { editor.OnChange(func() { changes++ }) }})
			p.Width(300)
		})
	}, 400, 150)
	click(t, tt, "Name")
	tt.Compose("ni", 2)
	if value != "" {
		t.Fatalf("composition committed prematurely: %q", value)
	}
	tt.Type("你好")
	if value != "你好" {
		t.Fatalf("composition commit: %q", value)
	}
	before := changes
	tt.Frame()
	tt.Frame()
	if changes != before {
		t.Fatal("OnChange repeated on a rebuild")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetClipboard("复制内容")
	tt.Command("paste")
	if value != "复制内容" {
		t.Fatalf("paste: %q", value)
	}
	tt.Command("undo")
	if value != "你好" {
		t.Fatalf("undo: %q", value)
	}
	readOnly = true
	tt.Frame()
	tt.Type("not allowed")
	tt.SetClipboard("paste")
	tt.Command("paste")
	if value != "你好" {
		t.Fatalf("readonly changed: %q", value)
	}
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("readonly input left the input method active")
	}
}

func TestKeyedEditorsSurviveReorderAndHide(t *testing.T) {
	type row struct{ id, value string }
	rows := []*row{{id: "a", value: "A"}, {id: "b", value: "B"}}
	shown := true
	tt := ui.NewTester(func(c *ui.Context) {
		s := nui.Window(c, nui.Light())
		ui.Column(c).Padding(12).Gap(12).Children(func() {
			if shown {
				for _, r := range rows {
					nui.Input(c.Key(r.id), s, &r.value, nui.InputOptions{Label: r.id}).Width(250)
				}
			}
		})
	}, 400, 260)
	click(t, tt, "b")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Edited")
	rows[0], rows[1] = rows[1], rows[0]
	tt.Frame()
	tt.Type(" again")
	if rows[0].value != "Edited again" || rows[1].value != "A" {
		t.Fatalf("reordered values: %+v %+v", rows[0], rows[1])
	}
	shown = false
	tt.Frame()
	tt.Frame()
	shown = true
	tt.Frame()
	click(t, tt, "a")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Restored")
	if rows[1].value != "Restored" {
		t.Fatal("reappeared field lost its model")
	}
}

func TestSwitchLoadingBlocksControlAndFieldActivation(t *testing.T) {
	on, loading, disabled := false, true, false
	changes, observed := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Disabled(disabled).Children(func() {
			nui.FormField(c, th, nui.FormFieldOptions{Label: "Sync policy"}, func(field nui.Theme) {
				nui.Switch(c.Key("sync"), field, &on, nui.SwitchOptions{Label: "Sync", Loading: loading, OnChange: func(bool) { changes++ }}).OnChange(func() { observed++ })
			})
		})
	}, 320, 140)
	label := func() {
		r := bounds(t, tt, "Sync policy")
		tt.ClickAt(r.X+4, r.Y+8)
		tt.Frame()
	}
	click(t, tt, "Sync")
	tt.Key(0, ui.KeySpace)
	label()
	if on || changes != 0 || observed != 0 {
		t.Fatal("loading Switch accepted pointer, keyboard or field-label activation")
	}
	loading = false
	tt.Frame()
	label()
	if !on || !tt.Focused("Sync") || changes != 1 || observed != 1 {
		t.Fatal("completed loading did not restore field activation exactly once")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	if on || changes != 2 || observed != 2 {
		t.Fatal("Space did not toggle once after loading")
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Sync")
	label()
	tt.Key(0, ui.KeySpace)
	if on || changes != 2 || observed != 2 {
		t.Fatal("Switch escaped ancestor disabled state")
	}
}

func TestSwitchIconsDirectionAndReducedMotion(t *testing.T) {
	on, loading, custom, off := false, false, false, false
	size := nui.MD
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{DisableAnimations: off})
		ui.Column(c).Padding(20).Children(func() {
			o := nui.SwitchOptions{Label: "Sync", Size: size, Loading: loading, OnChange: func(bool) { changes++ }, Style: func(slot nui.Slot, e ui.Element) {
				switch slot {
				case nui.Indicator:
					e.Label("Track")
				case nui.Thumb:
					e.Label("Thumb")
				}
			}}
			if custom {
				o.CheckedIcon, o.UncheckedIcon, o.LoadingIcon = lucide.Check(), lucide.X(), lucide.RefreshCw()
			}
			nui.Switch(c.Key("sync"), th, &on, o)
		})
	}, 300, 100)
	for _, value := range []bool{false, true} {
		on, custom = value, false
		tt.Frame()
		plain := slices.Clone(tt.Image().Pix)
		custom = true
		tt.Frame()
		if bytes.Equal(plain, tt.Image().Pix) {
			t.Fatalf("custom icon is missing when checked=%v", value)
		}
	}
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(direction)
		for i, choiceSize := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
			size = choiceSize
			for _, value := range []bool{false, true} {
				on = value
				tt.Frame()
				tt.Advance(250 * time.Millisecond) // the thumb's slide
				track, thumb := bounds(t, tt, "Track"), bounds(t, tt, "Thumb")
				want := track.X + 2
				if value != (direction == ui.RightToLeft) {
					want = track.X + track.W - thumb.W - 2
				}
				if track.W != float32(28+4*i) || thumb.W != float32(12+2*i) || thumb.X != want || thumb.Y != track.Y+2 {
					t.Fatalf("size=%v direction=%v checked=%v: track=%+v thumb=%+v", size, direction, value, track, thumb)
				}
			}
		}
	}
	parityScreenshot(t, tt, "switch-icons-rtl")
	// The spinner turns under reduced motion and stands still with
	// animations off.
	loading = true
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	before := slices.Clone(tt.Image().Pix)
	tt.Advance(250 * time.Millisecond)
	if !tt.FramePending() || bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("reduced-motion loading stopped the spinner")
	}
	off = true
	tt.Frame()
	before = slices.Clone(tt.Image().Pix)
	tt.Advance(250 * time.Millisecond)
	if tt.FramePending() || !bytes.Equal(before, tt.Image().Pix) || changes != 0 {
		t.Fatal("loading with animations off continued animating or appearance updates emitted changes")
	}
	custom = false
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("LoadingIcon did not differ from the default loader")
	}
}

func TestSliderNeutralUsesInvertedBackground(t *testing.T) {
	for _, rangeMode := range []bool{false, true} {
		t.Run(fmt.Sprint(rangeMode), func(t *testing.T) {
			value, low, high := 50.0, 20.0, 80.0
			accent := ui.RGB(126, 34, 206)
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
				th.InvertedBackground = accent
				if rangeMode {
					nui.RangeSlider(c, th, &low, &high, nui.RangeSliderOptions{Label: "Amount", Color: nui.Neutral}).Width(300)
				} else {
					nui.Slider(c, th, &value, nui.SliderOptions{Label: "Amount", Color: nui.Neutral}).Width(300)
				}
			}, 360, 90)
			r := bounds(t, tt, "Amount")
			if got := tt.Image().RGBAAt(int(r.X+r.W*.3), int(r.Y+r.H/2)); got != rgba(accent) {
				t.Fatalf("neutral slider fill=%v, want %v", got, rgba(accent))
			}
		})
	}
}

func TestRangeSliderUsesIndicatorAndThumbStyles(t *testing.T) {
	low, high := 20.0, 80.0
	fill, thumb := ui.RGB(255, 0, 255), ui.RGB(0, 255, 0)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.RangeSlider(c, th, &low, &high, nui.RangeSliderOptions{Label: "Range", UI: nui.Styles{nui.Indicator: {Background: nui.Set(fill)}, nui.Thumb: {Background: nui.Set(thumb)}}}).Width(300)
	}, 360, 90)
	r := bounds(t, tt, "Range")
	if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)); got != rgba(fill) {
		t.Fatalf("range indicator fill=%v, want %v", got, rgba(fill))
	}
	if got := tt.Image().RGBAAt(int(r.X+8+(r.W-16)*.2), int(r.Y+r.H/2)); got != rgba(thumb) {
		t.Fatalf("range thumb fill=%v, want %v", got, rgba(thumb))
	}
}

func TestSliderDecimalStepValueAndTooltip(t *testing.T) {
	for _, rangeMode := range []bool{false, true} {
		t.Run(fmt.Sprint(rangeMode), func(t *testing.T) {
			value, high, changes, commits := .2, .8, 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				ui.Column(c).Padding(30).Children(func() {
					if rangeMode {
						nui.RangeSlider(c, th, &value, &high, nui.RangeSliderOptions{Label: "Amount", Max: 1, Step: .1, Tooltip: true, OnChange: func(float64, float64) { changes++ }, OnCommit: func(float64, float64) { commits++ }}).Width(300)
					} else {
						nui.Slider(c, th, &value, nui.SliderOptions{Label: "Amount", Max: nui.Set(1.0), Step: .1, Tooltip: true, OnChange: func(float64) { changes++ }, OnCommit: func(float64) { commits++ }}).Width(300)
					}
				})
			}, 400, 120)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyRight)
			if value != .3 || changes != 1 || commits != 1 {
				t.Fatalf("decimal step value=%.17g changes=%d commits=%d", value, changes, commits)
			}
			if _, ok := tt.Find("0.3"); !ok {
				t.Fatalf("decimal tooltip did not show the step value: %v", tt.Texts())
			}
		})
	}
}

func TestSliderInheritsFormFieldErrorColor(t *testing.T) {
	for _, rangeMode := range []bool{false, true} {
		t.Run(fmt.Sprint(rangeMode), func(t *testing.T) {
			value, high := 30.0, 80.0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
				nui.FormField(c, th, nui.FormFieldOptions{Label: "Amount field", Error: "Choose another value"}, func(ft nui.Theme) {
					if rangeMode {
						nui.RangeSlider(c, ft, &value, &high, nui.RangeSliderOptions{Color: nui.Success}).Width(300).Label("Slider track")
					} else {
						nui.Slider(c, ft, &value, nui.SliderOptions{Color: nui.Success}).Width(300).Label("Slider track")
					}
				})
			}, 360, 160)
			r := bounds(t, tt, "Slider track")
			fraction := float32(.15)
			if rangeMode {
				fraction = .5
			}
			if got := tt.Image().RGBAAt(int(r.X+r.W*fraction), int(r.Y+r.H/2)); got != rgba(nui.Light().Error) {
				t.Fatalf("field error fill=%v, want %v", got, rgba(nui.Light().Error))
			}
		})
	}
}

func TestSliderDefaultAndExplicitAccessibleName(t *testing.T) {
	value := 40.0
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Slider(c, nui.App(c, nui.AppConfig{}), &value, nui.SliderOptions{}).Width(240)
	}, 300, 90)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Slider") {
		t.Fatal("unnamed slider has no default accessible name")
	}
	tt.SetLocale("zh-Hans")
	if !tt.Focused("滑块") || value != 40 {
		t.Fatal("translated slider name changed its focus or value")
	}
	ft := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.FormField(c, th, nui.FormFieldOptions{Label: "Field label"}, func(inner nui.Theme) {
			nui.Slider(c, inner, &value, nui.SliderOptions{Label: "Custom amount"}).Width(240)
		})
	}, 300, 120)
	ft.Key(0, ui.KeyTab)
	if !ft.Focused("Custom amount") {
		t.Fatal("field label replaced the explicitly named slider")
	}
}

func TestSliderTooltipFollowsTrackPadding(t *testing.T) {
	value := 0.0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(60).Children(func() {
			nui.Slider(c, th, &value, nui.SliderOptions{Label: "Amount", Tooltip: true, UI: nui.Styles{nui.Root: {PaddingX: nui.Set(float32(64))}}}).Width(300)
		})
	}, 440, 180)
	tt.Key(0, ui.KeyTab)
	root, tip := bounds(t, tt, "Amount"), bounds(t, tt, "0")
	if math.Abs(float64(tip.X+tip.W/2-root.X-64)) > 1 {
		t.Fatalf("tooltip is not over the padded thumb: root=%+v tip=%+v", root, tip)
	}
}

func TestSliderDecimalOffsetsAndSmallSteps(t *testing.T) {
	for _, tc := range []struct{ minimum, value, maximum, step, want float64 }{
		{0, .3, .35, .1, .35}, {.05, .05, 1, .1, .15}, {-.3, -.3, 1, .1, -.2}, {0, 2e-7, 1, 1e-7, 3e-7},
	} {
		for _, rangeMode := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/range=%v", tc, rangeMode), func(t *testing.T) {
				value, high := tc.value, tc.maximum
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					if rangeMode {
						nui.RangeSlider(c, th, &value, &high, nui.RangeSliderOptions{Min: tc.minimum, Max: tc.maximum, Step: tc.step}).Width(240)
					} else {
						nui.Slider(c, th, &value, nui.SliderOptions{Min: nui.Set(tc.minimum), Max: nui.Set(tc.maximum), Step: tc.step}).Width(240)
					}
				}, 300, 100)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyRight)
				if value != tc.want {
					t.Fatalf("step value=%.17g want %.17g", value, tc.want)
				}
			})
		}
	}
}

func TestSliderParentDisablingCancelsDrag(t *testing.T) {
	for _, rangeMode := range []bool{false, true} {
		t.Run(fmt.Sprint(rangeMode), func(t *testing.T) {
			value, high, disabled, changes, commits := 20.0, 80.0, false, 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				ui.Box(c).Disabled(disabled).Children(func() {
					if rangeMode {
						nui.RangeSlider(c, th, &value, &high, nui.RangeSliderOptions{Label: "Amount", OnChange: func(float64, float64) { changes++ }, OnCommit: func(float64, float64) { commits++ }}).Width(300)
					} else {
						nui.Slider(c, th, &value, nui.SliderOptions{Label: "Amount", OnChange: func(float64) { changes++ }, OnCommit: func(float64) { commits++ }}).Width(300)
					}
				})
			}, 360, 100)
			r := bounds(t, tt, "Amount")
			x := func(v float32) float32 { return r.X + 8 + (r.W-16)*v/100 }
			y := r.Y + r.H/2
			tt.Press(x(20), y)
			tt.Move(x(30), y)
			disabled = true
			tt.Frame()
			tt.Release(x(30), y)
			disabled = false
			tt.Frame()
			tt.Move(x(60), y)
			if value != 30 || changes != 1 || commits != 0 {
				t.Fatalf("disabled parent left a drag active: value=%g changes=%d commits=%d", value, changes, commits)
			}
		})
	}
}

func TestRangeSliderSmallMinimumGapDoesNotCollapse(t *testing.T) {
	low, high, changes := 0.0, 1e-12, 0
	tt := ui.NewTester(func(c *ui.Context) {
		nui.RangeSlider(c, nui.App(c, nui.AppConfig{}), &low, &high, nui.RangeSliderOptions{Label: "Range", Max: 1e-9, Step: 1e-12, MinStepsBetweenThumbs: 1, OnChange: func(float64, float64) { changes++ }}).Width(300)
	}, 360, 100)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if low != 0 || high != 1e-12 || changes != 0 {
		t.Fatalf("minimum gap collapsed: low=%g high=%g changes=%d", low, high, changes)
	}
}

func TestChoiceGroupItemIconsKeepIdentity(t *testing.T) {
	for _, radio := range []bool{false, true} {
		t.Run(map[bool]string{false: "checkbox", true: "radio"}[radio], func(t *testing.T) {
			items := []nui.Option[string]{{Value: "a", Label: "Alpha", Icon: lucide.Heart()}, {Value: "b", Label: "Beta", Icon: lucide.Bell()}}
			selected, single := []string{"a"}, "a"
			placement, horizontal, changes := nui.IndicatorStart, false, 0
			icons := 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				icons = 0
				ui.Column(c).Padding(20).Children(func() {
					o := nui.ChoiceGroupOptions{Label: "Letters", Variant: nui.ChoiceCard, Indicator: placement, Horizontal: horizontal, OnChange: func() { changes++ }, Style: func(slot nui.Slot, e ui.Element) {
						if slot == nui.Leading {
							icons++
						}
					}}
					if radio {
						nui.RadioGroup(c.Key("group"), th, &single, items, o)
					} else {
						nui.CheckboxGroup(c.Key("group"), th, &selected, items, o)
					}
				})
			}, 420, 260)
			before := slices.Clone(tt.Image().Pix)
			items[0].Icon = lucide.X()
			tt.Frame()
			if radio {
				if icons != 0 || !bytes.Equal(before, tt.Image().Pix) {
					t.Fatal("radio item icon replaced the visible radio dot")
				}
			} else if icons != 1 || bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("checkbox item icon did not replace the checked indicator")
			}
			placement = nui.IndicatorHidden
			tt.Frame()
			if icons != 2 {
				t.Fatalf("hidden indicators rendered %d label icons, want 2", icons)
			}
			click(t, tt, "Beta")
			items[0], items[1] = items[1], items[0]
			items[0].Label = "Beta renamed"
			horizontal = true
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			if !tt.Focused("Beta renamed") || icons != 2 || changes != 1 || single != map[bool]string{true: "b", false: "a"}[radio] {
				t.Fatal("reordering or changing layout lost the item's focus, icon or single value")
			}
			if !radio && !slices.Equal(selected, []string{"a", "b"}) {
				t.Fatal("reordering changed the multi-selection")
			}
			parityScreenshot(t, tt, map[bool]string{false: "checkbox-group-icons-rtl", true: "radio-group-icons-rtl"}[radio])
		})
	}
}

func TestCheckboxGroupArrowNavigationDoesNotSelect(t *testing.T) {
	var selected []string
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.CheckboxGroup(c, th, &selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Blocked", Disabled: true}, {Value: "c", Label: "Charlie"}}, nui.CheckboxGroupOptions{OnChange: func() { changes++ }})
			nui.Button(c, th, "After", nui.ButtonOptions{})
		})
	}, 300, 200)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Charlie") || len(selected) != 0 || changes != 0 {
		t.Fatal("Down did not move focus past the disabled checkbox without selecting")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Charlie") {
		t.Fatal("default CheckboxGroup navigation wrapped at the end")
	}
	tt.Key(0, ui.KeySpace)
	if !slices.Equal(selected, []string{"c"}) || changes != 1 {
		t.Fatal("Space did not select the focused checkbox exactly once")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab did not leave the checkbox group")
	}
}

func TestChoiceGroupLoopOrientationAndDisabledItems(t *testing.T) {
	for _, radio := range []bool{false, true} {
		for _, loop := range []bool{false, true} {
			single, selected, changes := "a", []string{}, 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				items := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Blocked", Disabled: true}, {Value: "c", Label: "Charlie"}}
				o := nui.ChoiceGroupOptions{Horizontal: true, Loop: nui.Set(loop), OnChange: func() { changes++ }}
				if radio {
					nui.RadioGroup(c, th, &single, items, o)
				} else {
					nui.CheckboxGroup(c, th, &selected, items, o)
				}
			}, 320, 120)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Alpha") || changes != 0 {
				t.Fatal("horizontal group responded to the vertical arrow")
			}
			tt.Key(0, ui.KeyRight)
			if !tt.Focused("Charlie") {
				t.Fatal("horizontal arrow did not skip the disabled option")
			}
			tt.Key(0, ui.KeyRight)
			want, count := "Charlie", 1
			if loop {
				want, count = "Alpha", 2
			}
			if !tt.Focused(want) || (radio && changes != count) || (!radio && (changes != 0 || len(selected) != 0)) {
				t.Fatalf("radio=%t loop=%t boundary focus or events: value=%s changes=%d", radio, loop, single, changes)
			}
			tt.SetDirection(ui.RightToLeft)
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyLeft)
			if !tt.Focused("Charlie") {
				t.Fatal("RTL did not reverse horizontal navigation")
			}
		}
	}
}

func TestCheckboxGroupZeroLimitAlsoBlocksFieldLabel(t *testing.T) {
	var selected []string
	limit, changes := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.FormField(c, th, nui.FormFieldOptions{Label: "Features"}, func(field nui.Theme) {
			nui.CheckboxGroup(c, field, &selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, nui.CheckboxGroupOptions{Max: nui.Set(limit), OnChange: func() { changes++ }})
		})
	}, 300, 180)
	r := bounds(t, tt, "Features")
	tt.ClickAt(r.X+3, r.Y+5)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if !tt.Focused("Beta") || len(selected) != 0 || changes != 0 {
		t.Fatal("Max=0 lost focus or accepted field-label / keyboard activation")
	}
	limit = 1
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	click(t, tt, "Alpha")
	if !slices.Equal(selected, []string{"b"}) || changes != 1 {
		t.Fatal("Max=1 did not allow the first selection and refuse the second")
	}
	click(t, tt, "Beta")
	click(t, tt, "Alpha")
	if !slices.Equal(selected, []string{"a"}) || changes != 3 {
		t.Fatal("unchecking at the limit did not restore another selection")
	}
}

func TestCheckboxHiddenIndicatorKeepsExplicitIcon(t *testing.T) {
	checked, changes := false, 0
	icon := lucide.Heart()
	label, description := "Receive updates", "Only for this workspace"
	size := nui.MD
	width := float32(260)
	name := func(slot nui.Slot, e ui.Element) {
		switch slot {
		case nui.Root:
			e.Label("Choice")
		case nui.Leading:
			e.Label("Choice icon")
		case nui.Label:
			e.Label("Choice label")
		case nui.Description:
			e.Label("Choice description")
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.Checkbox(c.Key("choice"), th, &checked, nui.CheckboxOptions{Label: label, Description: description, Variant: nui.ChoiceCard, Indicator: nui.IndicatorHidden, CheckedIcon: icon, Size: size, Style: name, OnChange: func(bool) { changes++ }}).Width(width)
		})
	}, 320, 180)
	glyph := bounds(t, tt, "Choice icon")
	caption := bounds(t, tt, "Choice label")
	detail := bounds(t, tt, "Choice description")
	if glyph.W != 16 || glyph.H != 16 || caption.Y != glyph.Y+glyph.H+4 || detail.Y != caption.Y+caption.H+4 {
		t.Fatalf("hidden indicator layout: icon=%+v label=%+v description=%+v", glyph, caption, detail)
	}
	if glyph.X+glyph.W/2 != caption.X+caption.W/2 {
		t.Fatal("icon and text are not centered together")
	}
	parityScreenshot(t, tt, "checkbox-hidden-label-icon")
	click(t, tt, "Choice")
	if !checked || changes != 1 || !tt.Focused("Choice") {
		t.Fatal("hidden indicator lost its toggle or focus behavior")
	}
	size = nui.XL
	tt.Frame()
	if bounds(t, tt, "Choice icon").W != 20 || changes != 1 || !tt.Focused("Choice") {
		t.Fatal("changing size lost the icon, focus or selection")
	}
	tt.Key(0, ui.KeySpace)
	if checked || changes != 2 {
		t.Fatal("hidden control did not toggle exactly once with Space")
	}
	width, label, description = 140, "接收工作区更新通知", "只应用于当前工作区的更新设置"
	tt.SetSize(320, 320)
	tt.SetDirection(ui.RightToLeft)
	tt.SetDark(true)
	tt.SetZoom(1.25)
	tt.Frame()
	root := bounds(t, tt, "Choice")
	for _, name := range []string{"Choice icon", "Choice label", "Choice description"} {
		r := bounds(t, tt, name)
		if r.X < root.X || r.X+r.W > root.X+root.W || r.Y+r.H > root.Y+root.H {
			t.Fatalf("%s escapes the narrow scaled card: %+v outside %+v", name, r, root)
		}
	}
	if !tt.Focused("Choice") || changes != 2 {
		t.Fatal("direction, theme or text scaling lost focus or changed the value")
	}
	parityScreenshot(t, tt, "checkbox-hidden-narrow-rtl")
	label, description = "", ""
	tt.Frame()
	if _, found := tt.Find("Choice icon"); !found {
		t.Fatal("explicit icon disappeared when text was cleared")
	}
	icon = nil
	tt.Frame()
	if _, found := tt.Find("Choice icon"); found {
		t.Fatal("hidden indicator inserted a fallback icon")
	}
	if changes != 2 {
		t.Fatal("presentation-only changes emitted selection events")
	}
}

func TestCheckboxCardFocusDoesNotOutlineBothCardAndIndicator(t *testing.T) {
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.Checkbox(c, th, &checked, nui.CheckboxOptions{Label: "Focus card", Variant: nui.ChoiceCard, Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Indicator {
					e.Label("Indicator")
				}
			}}).Width(240)
		})
	}, 280, 100)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Focus card") {
		t.Fatal("card did not receive keyboard focus")
	}
	r := bounds(t, tt, "Indicator")
	im := tt.Image()
	x, y := int(r.X+r.W), int(r.Y+r.H/2)
	if im.RGBAAt(x+1, y) != im.RGBAAt(x+5, y) {
		t.Fatal("card focus also draws an outline around its inner indicator")
	}
	parityScreenshot(t, tt, "checkbox-card-focus")
}

func TestCheckboxCardPreservesPartOverrides(t *testing.T) {
	checked := true
	global, instance := ui.RGB(220, 80, 120), ui.RGB(60, 100, 180)
	var explicit nui.Styles
	var color nui.Color
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode}).WithComponent(nui.ComponentCheckbox, nui.ComponentTheme{UI: nui.Styles{nui.Root: {Background: nui.Set(global), PaddingY: nui.Set(float32(22))}}})
		ui.Column(c).Padding(20).Children(func() {
			nui.Checkbox(c, th, &checked, nui.CheckboxOptions{Label: "Styled card", Variant: nui.ChoiceCard, Color: color, UI: explicit}).Width(240)
		})
	}, 280, 120)
	pixel := func() [4]uint32 {
		t.Helper()
		r := bounds(t, tt, "Styled card")
		rr, g, b, a := tt.Image().At(int(r.X+30), int(r.Y+8)).RGBA()
		return [4]uint32{rr, g, b, a}
	}
	rgba32 := func(c ui.Color) [4]uint32 { r, g, b, a := rgba(c).RGBA(); return [4]uint32{r, g, b, a} }
	if pixel() != rgba32(global) || bounds(t, tt, "Styled card").H != 64 {
		t.Fatalf("card state overwrote the component's root background or padding: color=%v want=%v bounds=%+v", pixel(), rgba32(global), bounds(t, tt, "Styled card"))
	}
	color = nui.Error
	tt.Frame()
	tt.Advance(200 * time.Millisecond) // the colour transition
	if pixel() == rgba32(global) {
		t.Fatal("explicit Color did not take precedence over global appearance")
	}
	explicit = nui.Styles{nui.Root: {Background: nui.Set(instance)}}
	tt.Frame()
	tt.Advance(200 * time.Millisecond) // the colour transition
	if pixel() != rgba32(instance) {
		t.Fatal("instance root style did not take precedence over Color")
	}
	checked = false
	tt.Frame()
	tt.Advance(200 * time.Millisecond) // the colour transition
	if pixel() != rgba32(instance) {
		t.Fatal("changing selection discarded the instance root style")
	}
}

func TestCheckboxCardHighlightFollowsIndicatorPlacement(t *testing.T) {
	checked, highlight := false, false
	placement := nui.IndicatorStart
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.Checkbox(c, th, &checked, nui.CheckboxOptions{Label: "Highlighted card", Variant: nui.ChoiceCard, Highlight: highlight, Indicator: placement}).Width(240)
		})
	}, 280, 100)
	border := func() [4]uint32 {
		r := bounds(t, tt, "Highlighted card")
		rr, g, b, a := tt.Image().At(int(r.X+r.W/2), int(r.Y)).RGBA()
		return [4]uint32{rr, g, b, a}
	}
	before := border()
	highlight = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond) // the colour transition
	if border() != before {
		t.Fatal("visible indicator highlight also recolored the card border")
	}
	placement = nui.IndicatorHidden
	tt.Frame()
	tt.Advance(200 * time.Millisecond) // the colour transition
	if border() == before {
		t.Fatal("hidden indicator highlight did not recolor the card border")
	}
}

func TestCheckboxCardHoverAndFocusBorder(t *testing.T) {
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.Checkbox(c, th, &checked, nui.CheckboxOptions{Label: "Card", Variant: nui.ChoiceCard}).Width(240)
		})
	}, 280, 100)
	r := bounds(t, tt, "Card")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(200 * time.Millisecond) // the colour transition
	th := nui.Light()
	if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)); got != rgba(th.BorderAccented) {
		t.Fatalf("hovered card border = %v, want %v", got, rgba(th.BorderAccented))
	}
	tt.Key(0, ui.KeyTab)
	tt.Advance(200 * time.Millisecond) // the colour transition
	if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)); got != rgba(th.Primary) {
		t.Fatalf("focused card border = %v, want %v", got, rgba(th.Primary))
	}
}

func TestCheckboxTriCardMixedKeepsUnselectedCardBackground(t *testing.T) {
	value := nui.Unchecked
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.CheckboxTri(c, th, &value, nui.CheckboxTriOptions{Label: "All", Variant: nui.ChoiceCard}).Width(240)
		})
	}, 280, 100)
	r := bounds(t, tt, "All")
	x, y := int(r.X+r.W/2), int(r.Y+8)
	unchecked := tt.Image().RGBAAt(x, y)
	value = nui.Indeterminate
	tt.Frame()
	tt.Advance(200 * time.Millisecond) // the colour transition
	if tt.Image().RGBAAt(x, y) != unchecked {
		t.Fatal("mixed indicator incorrectly applies the checked card background")
	}
	value = nui.Checked
	tt.Frame()
	tt.Advance(200 * time.Millisecond) // the colour transition
	if tt.Image().RGBAAt(x, y) == unchecked {
		t.Fatal("checked card did not receive its selected background")
	}
}

func TestChoiceDescriptionFollowsLabelLine(t *testing.T) {
	for _, kind := range []string{"checkbox", "switch", "radio"} {
		t.Run(kind, func(t *testing.T) {
			on, selected := false, "a"
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				name := func(slot nui.Slot, e ui.Element) {
					if slot == nui.Label {
						e.Label("Caption line")
					}
					if slot == nui.Description {
						e.Label("Description line")
					}
				}
				o := nui.ToggleOptions{Label: "Caption", Description: "Description", Style: name}
				switch kind {
				case "checkbox":
					nui.Checkbox(c, th, &on, o)
				case "switch":
					nui.Switch(c, th, &on, o)
				default:
					nui.RadioGroup(c, th, &selected, []nui.Option[string]{{Value: "a", Label: "Caption", Description: "Description"}}, nui.RadioGroupOptions{Style: name})
				}
			}, 300, 100)
			label, description := bounds(t, tt, "Caption line"), bounds(t, tt, "Description line")
			if description.Y != label.Y+label.H {
				t.Fatalf("unexpected gap between normal label and description: label=%+v description=%+v", label, description)
			}
		})
	}
}

func TestChoiceIndicatorPartRadiusOverride(t *testing.T) {
	for _, kind := range []string{"radio", "switch"} {
		t.Run(kind, func(t *testing.T) {
			on, selected := true, "a"
			marker := ui.RGB(255, 0, 255)
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				style := nui.Decoration{UI: nui.Styles{nui.Indicator: {Radius: nui.Set(float32(0)), BorderWidth: nui.Set(float32(0)), Background: nui.Set(marker)}}, Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Indicator {
						e.Label("Shape")
					}
				}}
				ui.Column(c).Padding(20).Children(func() {
					if kind == "radio" {
						nui.RadioGroup(c, th, &selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}}, nui.RadioGroupOptions{Decoration: style})
					} else {
						nui.Switch(c, th, &on, nui.SwitchOptions{Label: "Sync", Decoration: style})
					}
				})
			}, 300, 100)
			r := bounds(t, tt, "Shape")
			if tt.Image().RGBAAt(int(r.X+1), int(r.Y+1)) != rgba(marker) {
				t.Fatal("default rounding overwrote explicit indicator part styling")
			}
		})
	}
}

func TestCheckboxTriCustomIconsKeepStateAndEvents(t *testing.T) {
	value := nui.Indeterminate
	var custom *ui.SVG
	placement := nui.IndicatorStart
	disabled := false
	changes, states := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.CheckboxTri(c.Key("tri"), th, &value, nui.CheckboxTriOptions{
				Label: "Select all", CheckedIcon: lucide.Heart(), Indicator: placement, Disabled: disabled, OnChange: func(bool) { changes++ },
				IndeterminateIcon: custom,
				OnStateChange:     func(nui.CheckState) { states++ },
			}).Width(220)
		})
	}, 280, 150)
	minus := slices.Clone(tt.Image().Pix)
	custom = lucide.X()
	tt.Frame()
	if bytes.Equal(minus, tt.Image().Pix) {
		t.Fatal("custom indeterminate icon did not replace the default minus")
	}
	parityScreenshot(t, tt, "checkbox-custom-indeterminate")
	value = nui.Checked
	tt.Frame()
	checked := slices.Clone(tt.Image().Pix)
	custom = nil
	tt.Frame()
	if !bytes.Equal(checked, tt.Image().Pix) {
		t.Fatal("indeterminate icon affected the checked state")
	}
	value = nui.Indeterminate
	placement = nui.IndicatorHidden
	tt.Frame()
	hidden := slices.Clone(tt.Image().Pix)
	custom = lucide.X()
	tt.Frame()
	if !bytes.Equal(hidden, tt.Image().Pix) || changes != 0 || states != 0 {
		t.Fatal("mixed icon replaced the hidden label icon or emitted an event")
	}
	click(t, tt, "Select all")
	tt.Frame()
	tt.Frame()
	if value != nui.Checked || changes != 1 || states != 1 {
		t.Fatalf("mixed activation: state=%v changes=%d states=%d", value, changes, states)
	}
	tt.Key(0, ui.KeySpace)
	if value != nui.Unchecked || changes != 2 || states != 2 {
		t.Fatal("Space did not change the checked state exactly once")
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Select all")
	tt.Key(0, ui.KeySpace)
	if value != nui.Unchecked || changes != 2 || states != 2 {
		t.Fatal("disabled custom-icon checkbox changed state")
	}
}

func TestFormFieldWithoutHeadingHasNoGap(t *testing.T) {
	for _, required := range []bool{false, true} {
		value := "Value"
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			nui.FormField(c, th, nui.FormFieldOptions{Required: required}, func(ft nui.Theme) {
				nui.Input(c, ft, &value, nui.InputOptions{Label: "Editor"}).Width(200).Label("Editor shell")
			}).Label("Field root")
		}, 300, 100)
		root, input := bounds(t, tt, "Field root"), bounds(t, tt, "Editor shell")
		if root.Y != input.Y || root.H != input.H || tt.HasText("*") {
			t.Fatalf("required=%v empty heading left visible content or a gap: field=%+v input=%+v", required, root, input)
		}
	}
}

func TestFormFieldHorizontalBaseline(t *testing.T) {
	value := "Same baseline"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.FormField(c, th, nui.FormFieldOptions{Label: "Name", Orientation: nui.Set(nui.Horizontal)}, func(ft nui.Theme) {
			nui.Input(c, ft, &value, nui.InputOptions{Label: "Editor"}).Width(200)
		}).Width(340).Label("Field root")
	}, 400, 100)
	label, editor := bounds(t, tt, "Name"), bounds(t, tt, "Editor")
	if math.Abs(float64(label.Y-editor.Y)) > 1 {
		t.Fatalf("horizontal text does not align: label=%+v editor=%+v", label, editor)
	}
}

func TestFormFieldHeaderAndBodyStyles(t *testing.T) {
	value := "Value"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.FormField(c, th, nui.FormFieldOptions{Label: "Name", UI: nui.Styles{nui.Header: {PaddingX: nui.Set(float32(12))}, nui.Body: {PaddingX: nui.Set(float32(16))}}}, func(ft nui.Theme) {
			nui.Input(c, ft, &value, nui.InputOptions{Label: "Editor"}).Width(200).Label("Editor shell")
		}).Width(300).Label("Field root")
	}, 360, 120)
	root, label, shell := bounds(t, tt, "Field root"), bounds(t, tt, "Name"), bounds(t, tt, "Editor shell")
	if label.X-root.X != 12 || shell.X-root.X != 16 {
		t.Fatalf("header/body styles ignored: field=%+v label=%+v editor=%+v", root, label, shell)
	}
}

func TestFormFieldChangesPreserveEditingAndFirstControl(t *testing.T) {
	first, second := "Original first", "Original second"
	showLabel, horizontal, hideFirst, disabled := false, false, false, false
	errorText := ""
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		opts := nui.FormFieldOptions{Help: "Supporting help", Error: errorText, Disabled: disabled}
		if showLabel {
			opts.Label, opts.Description, opts.Required = "Field name", "Field description", true
		}
		if horizontal {
			opts.Orientation = nui.Set(nui.Horizontal)
		}
		nui.FormField(c, th, opts, func(ft nui.Theme) {
			if !hideFirst {
				nui.Input(c.Key("first"), ft, &first, nui.InputOptions{Label: "First editor"}).Width(180)
			}
			nui.Input(c.Key("second"), ft, &second, nui.InputOptions{Label: "Second editor"}).Width(180)
		}).Width(380).Label("Field root")
	}, 420, 240)
	click(t, tt, "First editor")
	tt.Key(ui.Ctrl, ui.KeyA)
	showLabel, horizontal, errorText = true, true, "Field error"
	tt.Frame()
	if !tt.Focused("First editor") || tt.HasText("Supporting help") || !tt.HasText("Field error") {
		t.Fatal("field changes lost focus or failed error precedence")
	}
	tt.Type("Replacement")
	if first != "Replacement" {
		t.Fatal("field changes discarded the selection")
	}
	click(t, tt, "Second editor")
	click(t, tt, "Field name")
	if !tt.Focused("First editor") {
		t.Fatal("field label did not focus the first control")
	}
	hideFirst, errorText = true, ""
	tt.Frame()
	click(t, tt, "Field name")
	if !tt.Focused("Second editor") || !tt.HasText("Supporting help") || tt.HasText("Field error") {
		t.Fatal("label target or help was not restored when the first editor disappeared")
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Field name")
	tt.Type("Blocked")
	if second != "Original second" {
		t.Fatal("disabled field allowed label activation or editing")
	}
}

func TestFormFieldRequiredDoesNotAddValidation(t *testing.T) {
	state := nui.FormState{}
	value, submits := "", 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Form(c, th, &state, nui.FormOptions{OnSubmit: func(nui.FormValues) { submits++ }}, func(ft nui.Theme) {
			nui.FormField(c.Key("field"), ft, nui.FormFieldOptions{Name: "name", Value: value, Label: "Name", Required: true}, func(field nui.Theme) {
				nui.Input(c, field, &value, nui.InputOptions{})
			})
			nui.Button(c, ft, "Submit", nui.ButtonOptions{}).OnClick(state.Submit)
		})
	}, 320, 200)
	click(t, tt, "Submit")
	if submits != 1 || state.Field("name").Error != "" {
		t.Fatal("required display added an implicit validator")
	}
}

func TestFieldGroupReorderOrientationAndDisabledPreserveDraft(t *testing.T) {
	value, reversed, vertical, disabled := "Original", false, false, false
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		items := []nui.FieldGroupItem{{ID: "draft", Build: func(c *ui.Context, t nui.Theme) ui.Element {
			return nui.Input(c, t, &value, nui.InputOptions{Label: "Group draft"}).Width(160)
		}}, {ID: "action", Build: func(c *ui.Context, t nui.Theme) ui.Element {
			return nui.Button(c, t, "Apply", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { calls++ })
		}}}
		if reversed {
			items[0], items[1] = items[1], items[0]
		}
		nui.FieldGroup(c.Key("group"), th, nui.FieldGroupOptions{Vertical: vertical, Disabled: disabled}, items).Width(240)
	}, 300, 160)
	click(t, tt, "Group draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	reversed, vertical = true, true
	tt.Frame()
	if !tt.Focused("Group draft") || bounds(t, tt, "Apply").Y >= bounds(t, tt, "Group draft").Y {
		t.Fatal("reorder or orientation did not preserve focus and item order")
	}
	tt.Type("Replacement")
	if value != "Replacement" {
		t.Fatal("group layout changes discarded the selection")
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Apply")
	click(t, tt, "Group draft")
	tt.Type("Blocked")
	if calls != 0 || value != "Replacement" {
		t.Fatal("group disabled state did not reach its children")
	}
	disabled = false
	tt.Frame()
	click(t, tt, "Apply")
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatal("group action did not resume after enabling")
	}
}

func TestScrollAreaRoundedRootClipsContent(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(16).Children(func() {
			nui.ScrollArea(c, th, nui.ScrollAreaOptions{UI: nui.Styles{nui.Root: {Radius: nui.Set(float32(16))}}}, func() { ui.Box(c).Width(200).Height(400).Background(ui.RGB(255, 0, 0)) }).Width(200).Height(120).Label("Rounded scroll")
		})
	}, 260, 170)
	r := bounds(t, tt, "Rounded scroll")
	if tt.Image().RGBAAt(int(r.X+1), int(r.Y+1)) == rgba(ui.RGB(255, 0, 0)) {
		t.Fatal("scroll content escaped Root radius")
	}
	if tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+6)) != rgba(ui.RGB(255, 0, 0)) {
		t.Fatal("rounded clipping removed visible content")
	}
}

func TestScrollAreaAxesAndStableState(t *testing.T) {
	state := ui.ScrollState{}
	direction := nui.ScrollBoth
	width := float32(6)
	tt := ui.NewTester(func(c *ui.Context) {
		nui.ScrollArea(c.Key("area"), nui.App(c, nui.AppConfig{}), nui.ScrollAreaOptions{Direction: direction, State: &state, ScrollbarWidth: nui.Set(width)}, func() { ui.Box(c.Key("canvas")).Width(800).Height(800) }).Width(240).Height(160).Label("Area")
	}, 320, 240)
	r := bounds(t, tt, "Area")
	tt.Scroll(r.X+80, r.Y+80, 100, 120)
	tt.Advance(time.Second)
	if state.X <= 0 || state.Y <= 0 || state.MaxX <= 0 || state.MaxY <= 0 {
		t.Fatalf("both axes not scrollable: %+v", state)
	}
	x, y := state.X, state.Y
	width = 14
	tt.Frame()
	if state.X != x || state.Y != y {
		t.Fatal("scrollbar styling reset offsets")
	}
	direction = nui.ScrollHorizontal
	tt.Frame()
	if state.X != x || state.Y != 0 {
		t.Fatalf("horizontal switch=%+v", state)
	}
	direction = nui.ScrollBoth
	state.X = 9000
	state.Y = 9000
	tt.Frame()
	if state.X != state.MaxX || state.Y != state.MaxY {
		t.Fatal("programmatic end was not clamped")
	}
	state.X, state.Y = 0, 0
	tt.Frame()
	if state.X != 0 || state.Y != 0 {
		t.Fatal("programmatic start failed")
	}
}

func TestScrollAreaNestedBoundaryPassesWheel(t *testing.T) {
	var outer, inner ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.ScrollArea(c, th, nui.ScrollAreaOptions{State: &outer}, func() {
			nui.ScrollArea(c, th, nui.ScrollAreaOptions{State: &inner}, func() { ui.Box(c).Height(500) }).Height(100).Label("Inner")
			ui.Box(c).Height(800)
		}).Width(240).Height(220)
	}, 300, 280)
	r := bounds(t, tt, "Inner")
	tt.Scroll(r.X+70, r.Y+50, 0, 60)
	tt.Advance(time.Second)
	if inner.Y <= 0 || outer.Y != 0 {
		t.Fatal("inner wheel leaked to outer before its boundary")
	}
	inner.Y = inner.MaxY
	tt.Frame()
	tt.Scroll(r.X+70, r.Y+50, 0, 60)
	tt.Advance(time.Second)
	if outer.Y <= 0 {
		t.Fatal("inner boundary swallowed wheel instead of reaching outer")
	}
}

func TestScrollAreaThumbColorWidthAndZeroFallback(t *testing.T) {
	width := float32(14)
	state := ui.ScrollState{}
	marker := ui.RGB(255, 0, 255)
	tt := ui.NewTester(func(c *ui.Context) {
		nui.ScrollArea(c, nui.App(c, nui.AppConfig{Mode: nui.LightMode}), nui.ScrollAreaOptions{State: &state, ScrollbarColor: nui.Set(marker), ScrollbarWidth: nui.Set(width)}, func() { ui.Box(c).Height(600) }).Width(240).Height(160).Label("Area")
	}, 300, 220)
	tt.Move(220, 20)
	strip := ui.Rect{X: 210, Y: 20, W: 30, H: 1}
	if got := countColor(tt.Image(), strip, rgba(marker)); got != 14 {
		t.Fatalf("custom thumb width/color=%d", got)
	}
	width = 0
	tt.Frame()
	if got := countColor(tt.Image(), strip, rgba(marker)); got != 6 {
		t.Fatalf("zero thumb width=%d, want native 6", got)
	}
	tt.Press(234, 20)
	tt.Move(234, 120)
	tt.Release(234, 120)
	if state.Y <= 0 {
		t.Fatal("dragging zero-fallback thumb did not scroll")
	}
}

func TestScrollAreaDirectionKeepsEditorIdentity(t *testing.T) {
	draft, direction := "Original", nui.ScrollBoth
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.ScrollArea(c.Key("area"), th, nui.ScrollAreaOptions{Direction: direction}, func() {
			nui.Input(c.Key("draft"), th, &draft, nui.InputOptions{Label: "Draft"}).Width(200)
			ui.Box(c.Key("canvas")).Width(800).Height(600)
		}).Width(260).Height(180)
	}, 340, 240)
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	direction = nui.ScrollHorizontal
	tt.Frame()
	tt.SetDirection(ui.RightToLeft)
	if !tt.Focused("Draft") {
		t.Fatal("direction change lost the editor")
	}
	tt.Type("Replaced")
	if draft != "Replaced" {
		t.Fatal("direction change lost the selected text")
	}
}

func TestInputClearFieldAndEditing(t *testing.T) {
	value := "Draft"
	changes, clears := 0, 0
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Fill().Padding(16).Children(func() {
			nui.FormField(c, theme, nui.FormFieldOptions{Label: "Display name", Required: true, Disabled: disabled, Error: "A name is required."}, func(inner nui.Theme) {
				nui.Input(c, inner, &value, nui.InputOptions{Clearable: true, ClearLabel: "Clear name", OnChange: func(string) { changes++ }, OnClear: func() { clears++ }}).Width(300)
			})
		})
	}, 400, 240)
	click(t, tt, "Display name *")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("")
	tt.Compose("lin", 3)
	if value != "" {
		t.Fatal("composition committed early")
	}
	tt.Type("林晓")
	if value != "林晓" {
		t.Fatalf("label focus or composition: %q", value)
	}
	before := changes
	click(t, tt, "Clear name")
	tt.Frame()
	tt.Frame()
	if value != "" || clears != 1 || changes != before+1 {
		t.Fatalf("clear state=%q callbacks=%d/%d", value, clears, changes-before)
	}
	tt.Type("new")
	if value != "new" {
		t.Fatal("clear lost editor focus")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetClipboard("粘贴文字")
	tt.Command("paste")
	tt.Command("undo")
	if value != "new" {
		t.Fatalf("undo: %q", value)
	}
	tt.Command("redo")
	if value != "粘贴文字" {
		t.Fatalf("redo: %q", value)
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Display name *")
	tt.Type("blocked")
	if value != "粘贴文字" {
		t.Fatal("field disabled ignored")
	}
}

func TestTextareaWrapGrowthAndBounds(t *testing.T) {
	value := "Short"
	readonly := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(12).Children(func() {
			nui.Textarea(c, theme, &value, nui.TextareaOptions{Label: "Notes", ReadOnly: readonly, Rows: 2, MaxRows: 4, AutoResize: true}).Width(240).Label("Notes root")
		})
	}, 320, 220)
	short := bounds(t, tt, "Notes root")
	click(t, tt, "Notes")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type(strings.Repeat("很长的中文说明与 English content。", 25))
	tall := bounds(t, tt, "Notes root")
	if tall.H <= short.H || tall.H > 94 {
		t.Fatalf("autoresize bounds short=%v tall=%v", short, tall)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("末尾")
	if !strings.HasSuffix(value, "末尾") {
		t.Fatal("capped editor lost input")
	}
	readonly = true
	tt.Frame()
	tt.Type("blocked")
	if strings.HasSuffix(value, "blocked") {
		t.Fatal("readonly textarea mutated")
	}
}

func TestFieldSizesAndGroup(t *testing.T) {
	for i, height := range []float32{24, 28, 32, 36, 40} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			value := "A"
			tt := ui.NewTester(func(c *ui.Context) {
				theme := nui.App(c, nui.AppConfig{})
				nui.FormField(c, theme, nui.FormFieldOptions{Label: "Field", Size: nui.Size(i + 1)}, func(inner nui.Theme) { nui.Input(c, inner, &value, nui.InputOptions{}).Label("Root") })
			}, 240, 180)
			if got := bounds(t, tt, "Root").H; got != height {
				t.Fatalf("height %g want %g", got, height)
			}
		})
	}
	value := "team"
	calls := 0
	disabled, vertical := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		nui.FieldGroup(c, theme, nui.FieldGroupOptions{Size: nui.LG, Disabled: disabled, Vertical: vertical}, []nui.FieldGroupItem{
			{ID: "name", Build: func(c *ui.Context, t nui.Theme) ui.Element {
				return nui.Input(c, t, &value, nui.InputOptions{Label: "Name"}).Width(200).Label("Input root")
			}},
			{ID: "check", Build: func(c *ui.Context, t nui.Theme) ui.Element {
				return nui.Button(c, t, "Check", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { calls++ })
			}},
		})
	}, 400, 200)
	a, b := bounds(t, tt, "Input root"), bounds(t, tt, "Check")
	if a.H != 36 || b.H != 36 || b.X != a.X+a.W-1 {
		t.Fatalf("joined geometry: %v %v", a, b)
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("!")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if value != "!" {
		t.Fatalf("input tab focus %q", value)
	}
	if calls != 1 {
		t.Fatal("group keyboard action")
	}
	disabled = true
	vertical = true
	tt.Frame()
	click(t, tt, "Check")
	if calls != 1 {
		t.Fatal("disabled group activated")
	}
	a, b = bounds(t, tt, "Input root"), bounds(t, tt, "Check")
	if b.Y != a.Y+a.H-1 {
		t.Fatal("vertical joining")
	}
}

func TestChoiceGroupsAndSwitch(t *testing.T) {
	selected := []string{"a"}
	radio := "a"
	on := false
	changes := 0
	groupDisabled := false
	options := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Blocked", Disabled: true}, {Value: "c", Label: "Charlie"}}
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(12).Gap(16).Children(func() {
			nui.CheckboxGroup(c, theme, &selected, options, nui.CheckboxGroupOptions{Label: "Channels", Disabled: groupDisabled, OnChange: func() { changes++ }})
			nui.RadioGroup(c, theme, &radio, []nui.Option[string]{{Value: "a", Label: "Radio A"}, {Value: "b", Label: "Radio blocked", Disabled: true}, {Value: "c", Label: "Radio C"}}, nui.RadioGroupOptions{Label: "Plan", Disabled: groupDisabled})
			nui.FormField(c, theme, nui.FormFieldOptions{Label: "Sync policy"}, func(inner nui.Theme) { nui.Switch(c, inner, &on, nui.SwitchOptions{Label: "Sync enabled"}) })
		})
	}, 420, 400)
	click(t, tt, "Charlie")
	tt.Frame()
	tt.Frame()
	if len(selected) != 2 || changes != 1 {
		t.Fatalf("checkbox group %v changes=%d", selected, changes)
	}
	click(t, tt, "Blocked")
	if len(selected) != 2 {
		t.Fatal("disabled choice selected")
	}
	options[0], options[2] = options[2], options[0]
	tt.Frame()
	click(t, tt, "Alpha")
	if len(selected) != 1 || selected[0] != "c" {
		t.Fatalf("reordered selection %v", selected)
	}
	click(t, tt, "Radio A")
	tt.Key(0, ui.KeyDown)
	if radio != "c" || !tt.Focused("Radio C") {
		t.Fatalf("radio skip/focus %s", radio)
	}
	tt.Key(0, ui.KeyHome)
	if radio != "a" {
		t.Fatal("radio Home")
	}
	label := bounds(t, tt, "Sync policy")
	tt.ClickAt(label.X+8, label.Y+6)
	tt.Frame()
	if !on {
		t.Fatal("field label did not toggle switch")
	}
	groupDisabled = true
	tt.Frame()
	click(t, tt, "Charlie")
	click(t, tt, "Radio C")
	if len(selected) != 1 || radio != "a" {
		t.Fatal("group disabled ignored")
	}
}

func TestSliderStepOrientationAndDisabled(t *testing.T) {
	value := float64(10)
	disabled, vertical := false, false
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.Slider(c, theme, &value, nui.SliderOptions{Label: "Volume", Min: nui.Set(float64(10)), Max: nui.Set(float64(90)), Step: 5, Disabled: disabled, Vertical: vertical, OnChange: func(float64) { changes++ }}).Width(240)
		})
	}, 300, 240)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if value != 15 || changes != 1 {
		t.Fatalf("step %g changes=%d", value, changes)
	}
	tt.Key(0, ui.KeyEnd)
	if value != 90 {
		t.Fatal("End")
	}
	tt.Key(0, ui.KeyHome)
	if value != 10 {
		t.Fatal("Home")
	}
	vertical = true
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if value != 15 {
		t.Fatal("vertical arrow")
	}
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if value != 15 {
		t.Fatal("disabled slider")
	}
}

func TestTextFieldPointerAndKeyboardFocus(t *testing.T) {
	for _, kind := range []string{"input", "textarea", "number", "date", "time", "menu", "tags"} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dark=%v", kind, dark), func(t *testing.T) {
				text := ""
				var number nui.Optional[float64]
				var numberState nui.NumberState
				var date nui.Optional[nui.Date]
				var dateState nui.DateInputState
				var clock nui.Optional[nui.ClockTime]
				var timeState nui.TimeInputState
				var menu nui.SearchState
				var tags []string
				var tagsState nui.TagsState
				shown, disabled := true, false
				menu.SetOptions([]nui.Option[string]{{Value: "go", Label: "Go"}})
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.Light()
					if dark {
						th = nui.Dark()
					}
					nui.Window(c, th)
					ui.Column(c).Padding(24).Gap(16).Children(func() {
						nui.Button(c.Key("before"), th, "Before", nui.ButtonOptions{})
						if shown {
							o := nui.InputOptions{Label: "Editor", Disabled: disabled, Style: func(root, editor, leading, trailing ui.Element) {
								if kind != "tags" {
									root.Label("Field")
								}
							}}
							c.Key("field")
							switch kind {
							case "input":
								nui.Input(c, th, &text, o)
							case "textarea":
								nui.Textarea(c, th, &text, nui.TextareaOptions{InputOptions: o})
							case "number":
								nui.InputNumber(c, th, &number, &numberState, nui.InputNumberOptions{InputOptions: o})
							case "date":
								nui.InputDate(c, th, &date, &dateState, nui.InputDateOptions{InputOptions: o})
							case "time":
								nui.InputTime(c, th, &clock, &timeState, nui.InputTimeOptions{InputOptions: o})
							case "menu":
								nui.InputMenu(c, th, &menu, nui.InputMenuOptions{InputOptions: o})
							case "tags":
								nui.InputTags(c, th, &tags, &tagsState, nui.InputTagsOptions{InputOptions: o}).Label("Field")
							}
						}
						nui.Button(c.Key("after"), th, "After", nui.ButtonOptions{})
					})
				}, 420, 360)
				editorLabel := "Editor"
				if kind == "date" {
					editorLabel += " month"
				}
				if kind == "time" {
					editorLabel += " hour"
				}
				// Fields fade their colours over Motion.Transition: read them
				// once the fade has arrived.
				settle := func() { tt.Advance(200 * time.Millisecond) }
				idle := fieldPixels(t, tt, "Field")
				click(t, tt, "Before")
				tt.Key(0, ui.KeyTab)
				if !tt.Focused(editorLabel) {
					t.Fatal("Tab did not focus the text editor")
				}
				settle()
				keyboard := fieldPixels(t, tt, "Field")
				if keyboard[0] == idle[0] || keyboard[1] == idle[1] {
					t.Fatalf("keyboard focus did not highlight border and ring: idle=%v focused=%v", idle, keyboard)
				}
				tt.Key(0, ui.KeyEscape)
				click(t, tt, "After")
				click(t, tt, editorLabel)
				tt.Frame()
				settle()
				if !tt.Focused(editorLabel) || fieldPixels(t, tt, "Field") != keyboard {
					t.Fatalf("pointer focus should match keyboard focus: pointer=%v keyboard=%v", fieldPixels(t, tt, "Field"), keyboard)
				}
				if dir := os.Getenv("NUI_ARTIFACTS"); dir != "" && (kind == "input" || kind == "tags") {
					if err := os.MkdirAll(dir, 0755); err != nil {
						t.Fatal(err)
					}
					f, err := os.Create(filepath.Join(dir, fmt.Sprintf("pointer-focus-%s-dark-%v.png", kind, dark)))
					if err != nil {
						t.Fatal(err)
					}
					encodeErr := png.Encode(f, tt.Image())
					closeErr := f.Close()
					if encodeErr != nil || closeErr != nil {
						t.Fatalf("save focus image: encode=%v close=%v", encodeErr, closeErr)
					}
				}
				disabled = true
				tt.Frame()
				click(t, tt, editorLabel)
				if tt.Focused(editorLabel) {
					t.Fatal("disabled editor retained focus")
				}
				shown = false
				tt.Frame()
				tt.Frame()
				shown, disabled = true, false
				tt.Frame()
				click(t, tt, editorLabel)
				settle()
				if !tt.Focused(editorLabel) || fieldPixels(t, tt, "Field") != keyboard {
					t.Fatal("remounted editor lost pointer focus styling")
				}
			})
		}
	}
}

func TestFieldFocusVariantsAndReadOnly(t *testing.T) {
	for _, tagsField := range []bool{false, true} {
		for _, variant := range []nui.Variant{nui.Outline, nui.Subtle, nui.Soft, nui.Ghost, nui.None} {
			for _, invalid := range []bool{false, true} {
				t.Run(fmt.Sprintf("tags=%v/variant=%d/invalid=%v", tagsField, variant, invalid), func(t *testing.T) {
					value := "Draft"
					tags := []string{"Go"}
					state := nui.TagsState{Query: "Draft"}
					tt := ui.NewTester(func(c *ui.Context) {
						th := nui.App(c, nui.AppConfig{})
						ui.Column(c).Padding(24).Gap(16).Children(func() {
							o := nui.InputOptions{Label: "Editor", ReadOnly: true, Invalid: invalid, Variant: variant}
							if tagsField {
								nui.InputTags(c, th, &tags, &state, nui.InputTagsOptions{InputOptions: o}).Label("Field")
							} else {
								nui.Input(c, th, &value, o).Label("Field")
							}
							nui.Button(c, th, "After", nui.ButtonOptions{})
						})
					}, 420, 240)
					idle := fieldPixels(t, tt, "Field")
					click(t, tt, "Editor")
					tt.Move(410, 230) // Focus must persist without hover.
					if !tt.Focused("Editor") {
						t.Fatal("read-only editor must remain focusable")
					}
					tt.Advance(200 * time.Millisecond) // the colour transition
					focused := fieldPixels(t, tt, "Field")
					if invalid && focused[0] != idle[0] {
						t.Fatal("focus replaced the error border")
					}
					if (focused[1] == idle[1]) != (variant == nui.None) {
						t.Fatalf("unexpected focus ring for variant %d: idle=%v focused=%v", variant, idle, focused)
					}
					tt.Key(ui.Ctrl, ui.KeyA)
					tt.Command("copy")
					if tt.Clipboard() != "Draft" {
						t.Fatal("read-only field lost selection or copy support")
					}
					tt.Type("blocked")
					tt.Key(0, ui.KeyBackspace)
					if value != "Draft" || state.Query != "Draft" || !slices.Equal(tags, []string{"Go"}) {
						t.Fatal("read-only editing changed the value")
					}
					click(t, tt, "After")
					tt.Advance(200 * time.Millisecond)
					if fieldPixels(t, tt, "Field") != idle {
						t.Fatal("blur did not restore the idle border and ring")
					}
				})
			}
		}
	}
}

func TestToggleErrorFocusIndication(t *testing.T) {
	for _, kind := range []string{"checkbox", "switch"} {
		t.Run(kind, func(t *testing.T) {
			value, messageOnly := false, false
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				ui.Column(c).Padding(24).Gap(16).Children(func() {
					nui.Button(c, th, "Before", nui.ButtonOptions{})
					o := nui.ToggleOptions{Label: "Toggle", Invalid: !messageOnly, Style: func(slot nui.Slot, e ui.Element) {
						if slot == nui.Indicator {
							e.Label("Indicator")
						}
					}}
					if messageOnly {
						o.ErrorMessage = "Required"
					}
					if kind == "checkbox" {
						nui.Checkbox(c, th, &value, o)
					} else {
						nui.Switch(c, th, &value, o)
					}
				})
			}, 400, 180)
			idle := fieldPixels(t, tt, "Indicator")
			click(t, tt, "Before")
			tt.Key(0, ui.KeyTab)
			tt.Advance(250 * time.Millisecond) // a Switch track's ring fades in
			explicitError := fieldPixels(t, tt, "Indicator")
			if explicitError[1] == idle[1] {
				t.Fatal("keyboard focus ring missing")
			}
			messageOnly = true
			tt.Frame()
			if fieldPixels(t, tt, "Indicator") != explicitError {
				t.Fatal("ErrorMessage must use the same error focus ring as Invalid")
			}
			click(t, tt, "Before")
			click(t, tt, "Toggle")
			tt.Advance(250 * time.Millisecond) // the keyboard ring fading out
			if fieldPixels(t, tt, "Indicator")[1] != idle[1] {
				t.Fatal("pointer activation should not add a keyboard ring to a toggle")
			}
		})
	}
}

func limitedEditor(c *ui.Context, th nui.Theme, value *string, o nui.InputOptions, multiline bool) {
	if multiline {
		nui.Textarea(c.Key("limited"), th, value, nui.TextareaOptions{InputOptions: o, Rows: 2}).Width(300)
	} else {
		nui.Input(c.Key("limited"), th, value, o).Width(300)
	}
}

func TestInputLimitCaretAndSelectedReplacement(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		for _, replace := range []bool{false, true} {
			t.Run(fmt.Sprintf("Multiline=%v/Replace=%v", multiline, replace), func(t *testing.T) {
				value, changes := "abcd", 0
				tt := ui.NewTester(func(c *ui.Context) {
					limitedEditor(c, nui.App(c, nui.AppConfig{DisableAnimations: true}), &value,
						nui.InputOptions{Label: "Limited", MaxLength: 4, OnChange: func(string) { changes++ }}, multiline)
				}, 400, 180)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyRight)
				if replace {
					tt.Key(ui.Shift, ui.KeyRight)
					tt.Key(ui.Shift, ui.KeyRight)
					tt.Type("XYZ")
					if value != "aXYd" || changes != 1 {
						t.Fatalf("selected replacement: %q, changes=%d", value, changes)
					}
					tt.Key(0, ui.KeyBackspace)
					if value != "aXd" || changes != 2 {
						t.Fatalf("replacement caret: %q, changes=%d", value, changes)
					}
				} else {
					tt.Key(0, ui.KeyRight)
					tt.Type("X")
					if value != "abcd" || changes != 0 {
						t.Fatalf("rejected insertion: %q, changes=%d", value, changes)
					}
					tt.Key(0, ui.KeyBackspace)
					if value != "acd" || changes != 1 {
						t.Fatalf("rejected insertion caret: %q, changes=%d", value, changes)
					}
				}
				before := changes
				tt.Frame()
				tt.Frame()
				if changes != before || !tt.Focused("Limited") {
					t.Fatal("rebuilding changed focus or emitted another edit")
				}
			})
		}
	}
}

func TestInputLimitPasteHistoryAndComposition(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		for _, scenario := range []string{"paste", "rejected-history", "composition", "surrogate"} {
			t.Run(fmt.Sprintf("Multiline=%v/%s", multiline, scenario), func(t *testing.T) {
				value, changes := "", 0
				switch scenario {
				case "paste":
					value = "abcd"
				case "composition":
					value = "a"
				case "surrogate":
					value = "abc"
				}
				tt := ui.NewTester(func(c *ui.Context) {
					limitedEditor(c, nui.App(c, nui.AppConfig{DisableAnimations: true}), &value,
						nui.InputOptions{Label: "Limited", MaxLength: 4, OnChange: func(got string) {
							changes++
							if got != value {
								t.Errorf("callback %q differs from accepted value %q", got, value)
							}
						}}, multiline)
				}, 400, 180)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnd)
				switch scenario {
				case "paste":
					tt.Key(0, ui.KeyHome)
					tt.Key(0, ui.KeyRight)
					tt.Key(ui.Shift, ui.KeyRight)
					tt.Key(ui.Shift, ui.KeyRight)
					tt.SetClipboard("😀X")
					tt.Command("paste")
					if value != "a😀d" || changes != 1 {
						t.Fatalf("UTF-16 partial paste: %q, changes=%d", value, changes)
					}
					tt.Command("undo")
					if value != "abcd" || changes != 2 {
						t.Fatalf("paste undo: %q, changes=%d", value, changes)
					}
					tt.Command("redo")
					if value != "a😀d" || changes != 3 {
						t.Fatalf("paste redo: %q, changes=%d", value, changes)
					}
					tt.Key(0, ui.KeyBackspace)
					if value != "ad" || changes != 4 {
						t.Fatalf("redo caret: %q, changes=%d", value, changes)
					}
				case "rejected-history":
					tt.Type("abcd")
					tt.Type("X")
					tt.Command("undo")
					if value != "" || changes != 2 {
						t.Fatalf("rejection added an undo entry: %q, changes=%d", value, changes)
					}
					tt.Command("redo")
					if value != "abcd" || changes != 3 {
						t.Fatalf("accepted insertion redo: %q, changes=%d", value, changes)
					}
				case "composition":
					tt.Compose("😀XY", 4)
					if value != "a" || changes != 0 {
						t.Fatal("composition committed prematurely")
					}
					tt.Type("😀XY")
					if value != "a😀X" || changes != 1 {
						t.Fatalf("native composition limit: %q, changes=%d", value, changes)
					}
				case "surrogate":
					tt.Type("😀")
					if value != "abc" || changes != 0 {
						t.Fatalf("surrogate rejection: %q, changes=%d", value, changes)
					}
					tt.Type("中")
					if value != "abc中" || changes != 1 {
						t.Fatalf("one-unit insertion: %q, changes=%d", value, changes)
					}
				}
			})
		}
	}
}

func TestInputLimitExternalValuesAndConfiguration(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		t.Run(fmt.Sprintf("Multiline=%v", multiline), func(t *testing.T) {
			value, limit, changes := "abcd", 4, 0
			tt := ui.NewTester(func(c *ui.Context) {
				limitedEditor(c, nui.App(c, nui.AppConfig{DisableAnimations: true}), &value,
					nui.InputOptions{Label: "Limited", MaxLength: limit, OnChange: func(string) { changes++ }}, multiline)
			}, 400, 180)
			tt.Key(0, ui.KeyTab)
			value = "abcdef"
			tt.Frame()
			if value != "abcdef" || changes != 0 {
				t.Fatal("external oversized assignment was truncated or notified")
			}
			tt.Key(0, ui.KeyEnd)
			tt.Type("X")
			tt.Key(0, ui.KeyBackspace)
			if value != "abcde" || changes != 1 {
				t.Fatalf("editing an oversized value: %q, changes=%d", value, changes)
			}
			limit = 2
			tt.SetDark(true)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			if value != "abcde" || changes != 1 || !tt.Focused("Limited") {
				t.Fatal("appearance or limit change reset the editor")
			}
			tt.Key(0, ui.KeyBackspace)
			if value != "abcd" || changes != 2 {
				t.Fatal("limit update lost the caret")
			}
			for _, unlimited := range []int{0, -1} {
				limit = unlimited
				tt.Frame()
				before := value
				tt.Type("😀")
				if value != before+"😀" {
					t.Fatalf("limit %d was not unlimited: %q", limit, value)
				}
			}
		})
	}
}

func TestInputLimitDisabledClearAndRemount(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		for _, mode := range []string{"read-only", "disabled", "inherited-disabled"} {
			t.Run(fmt.Sprintf("Multiline=%v/%s", multiline, mode), func(t *testing.T) {
				value, shown, locked := "a", true, false
				changes, clears := 0, 0
				var editor ui.Handle
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{DisableAnimations: true})
					ui.Column(c.Key("parent")).Disabled(locked && mode == "inherited-disabled").Children(func() {
						if shown {
							limitedEditor(c, th, &value, nui.InputOptions{
								Label: "Limited", MaxLength: 2, Clearable: true, ClearLabel: "Clear limited",
								ReadOnly: locked && mode == "read-only", Disabled: locked && mode == "disabled",
								OnChange: func(string) { changes++ }, OnClear: func() { clears++ },
								Style: func(_, input, _, _ ui.Element) { input.Bind(&editor) },
							}, multiline)
						}
					})
				}, 400, 180)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnd)
				locked = true
				tt.Frame()
				tt.Type("b")
				tt.SetClipboard("c")
				tt.Command("paste")
				tt.Key(0, ui.KeyBackspace)
				if value != "a" || changes != 0 || clears != 0 {
					t.Fatal("locked editor accepted an edit")
				}
				shown = false
				tt.Frame()
				tt.Frame()
				shown, locked = true, false
				editor.Focus()
				tt.Frame()
				if value != "a" || !tt.Focused("Limited") || changes != 0 {
					t.Fatal("remount lost the draft or pending focus")
				}
				click(t, tt, "Clear limited")
				if value != "" || changes != 1 || clears != 1 || !tt.Focused("Limited") {
					t.Fatalf("clear: value=%q changes=%d clears=%d", value, changes, clears)
				}
				tt.Type("😀")
				tt.Type("x")
				if value != "😀" || changes != 2 || clears != 1 {
					t.Fatal("remounted native limit or callbacks changed")
				}
			})
		}
	}
}

func TestInputLoadingUsesPartForeground(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Reduce = true
		nui.Input(c, th, &value, nui.InputOptions{Label: "Loading field", Loading: true, UI: nui.Styles{nui.Leading: {Foreground: nui.Set(ui.RGB(255, 0, 255))}}, Style: func(root, editor, leading, trailing ui.Element) {
			leading.Label("Input loader")
		}}).Width(240)
	}, 300, 80)
	r := bounds(t, tt, "Input loader")
	if countWhere(tt.Image(), r, func(c color.RGBA) bool { return int(c.R) > int(c.G)+20 && int(c.B) > int(c.G)+20 }) == 0 {
		t.Fatal("loading input ignored Leading.Foreground")
	}
}

func TestInputNeutralRingAndNoneHighlight(t *testing.T) {
	for _, variant := range []nui.Variant{nui.Outline, nui.None} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			value := "Text"
			accent := ui.RGB(126, 34, 206)
			highlight := variant == nui.None
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
				th.InvertedBackground = accent
				ui.Column(c).Padding(16).Children(func() {
					nui.Input(c, th, &value, nui.InputOptions{Label: "Field", Color: nui.Neutral, Variant: variant, Highlight: highlight}).Width(240).Label("Input root")
				})
			}, 300, 90)
			if !highlight {
				click(t, tt, "Field")
				tt.Advance(200 * time.Millisecond) // the colour transition
			}
			r := bounds(t, tt, "Input root")
			if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)); got != rgba(accent) {
				t.Fatalf("variant=%v highlight=%v border=%v, want %v", variant, highlight, got, rgba(accent))
			}
		})
	}
}

func TestInputAvatarAndLoadingPriority(t *testing.T) {
	for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		value := "Draft"
		av := nui.AvatarOptions{Alt: "Input avatar", Text: "AL"}
		opts := nui.InputOptions{Label: "Account", Size: size, Avatar: &av, Clearable: true, Trailing: lucide.Check(), Style: func(root, editor, leading, trailing ui.Element) { trailing.Label("Trailing part") }}
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			th.Motion.Reduce = true
			nui.Input(c.Key("account"), th, &value, opts).Width(260)
		}, 320, 90)
		want := []float32{16, 16, 20, 20, 24}[i]
		if r := bounds(t, tt, "Input avatar"); r.W != want || r.H != want {
			t.Fatalf("size %d: avatar=%+v, want %g", size, r, want)
		}
		click(t, tt, "Account")
		tt.Key(ui.Ctrl, ui.KeyA)
		opts.Loading, opts.LoadingTrailing = true, true
		tt.Frame()
		if !tt.HasText("Input avatar") || !tt.Focused("Account") {
			t.Fatal("trailing loading removed the avatar or editor focus")
		}
		opts.Leading = lucide.Search()
		tt.Frame()
		if tt.HasText("Input avatar") {
			t.Fatal("explicit leading icon did not move the loader before the input")
		}
		tt.Type("Edited while loading")
		if value != "Edited while loading" {
			t.Fatal("loading changed editing or selection")
		}
		opts.Loading, opts.Leading = false, nil
		av.Size = nui.XS
		tt.Frame()
		if r := bounds(t, tt, "Input avatar"); r.W != 24 || r.H != 24 {
			t.Fatalf("explicit avatar size was overridden: %+v", r)
		}
	}
}

func TestInputTrailingLoaderColorAndRTL(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		value := "Draft"
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
			th.Motion.Reduce = true
			nui.Input(c, th, &value, nui.InputOptions{Label: "Account", Avatar: &nui.AvatarOptions{Text: "AL", Alt: "Input avatar"}, Loading: true, LoadingTrailing: true, UI: nui.Styles{nui.Trailing: {Foreground: nui.Set(ui.RGB(255, 0, 255))}}, Style: func(root, editor, leading, trailing ui.Element) { trailing.Label("Trailing loader") }}).Width(260)
		}, 320, 90)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		av, edit, load := bounds(t, tt, "Input avatar"), bounds(t, tt, "Account"), bounds(t, tt, "Trailing loader")
		if !rtl && !(av.X < edit.X && edit.X < load.X) || rtl && !(av.X > edit.X && edit.X > load.X) {
			t.Fatalf("RTL=%v layout: avatar=%+v editor=%+v loader=%+v", rtl, av, edit, load)
		}
		if countWhere(tt.Image(), load, func(c color.RGBA) bool { return int(c.R) > int(c.G)+20 && int(c.B) > int(c.G)+20 }) == 0 {
			t.Fatal("trailing loader ignored part color")
		}
	}
}

func TestInputControlledUpdatesAndDisabledClear(t *testing.T) {
	value, changes, submits, clears := "Original", 0, 0, 0
	disabled, readonly := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Box(c).Disabled(disabled).Children(func() {
			nui.Input(c, th, &value, nui.InputOptions{Label: "Account", ReadOnly: readonly, Clearable: true, ClearLabel: "Clear account", OnChange: func(string) { changes++ }, OnSubmit: func(string) { submits++ }, OnClear: func() { clears++ }}).Width(260)
		})
	}, 320, 90)
	click(t, tt, "Account")
	value = "External"
	tt.Frame()
	tt.Frame()
	if changes != 0 || submits != 0 || clears != 0 || !tt.Focused("Account") {
		t.Fatal("controlled update notified or lost focus")
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Clear account")
	if value != "External" || changes != 0 || clears != 0 {
		t.Fatal("disabled clear changed the value")
	}
	disabled, readonly = false, true
	tt.Frame()
	if _, ok := tt.Find("Clear account"); ok {
		t.Fatal("read-only input displayed a clear action")
	}
	readonly = false
	tt.Frame()
	click(t, tt, "Clear account")
	tt.Frame()
	if value != "" || changes != 1 || clears != 1 || !tt.Focused("Account") {
		t.Fatalf("clear value=%q callbacks=%d/%d", value, changes, clears)
	}
	tt.Type("Updated")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value != "Updated" || changes != 2 || submits != 1 {
		t.Fatalf("input or submit value=%q callbacks=%d/%d", value, changes, submits)
	}
}

func TestTextareaRowsAndControlledGrowth(t *testing.T) {
	for _, tc := range []struct {
		rows, maxRows int
		auto          bool
		want          float32
	}{{0, 0, false, 72}, {2, 8, false, 52}, {3, 1, true, 72}, {2, 4, true, 92}, {2, 0, true, 212}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			value := strings.Repeat("Line\n", 9) + "Last"
			tt := ui.NewTester(func(c *ui.Context) {
				nui.Textarea(c, nui.App(c, nui.AppConfig{}), &value, nui.TextareaOptions{Label: "Notes", Rows: tc.rows, MaxRows: tc.maxRows, AutoResize: tc.auto}).Width(240).Label("Textarea root")
			}, 300, 320)
			if r := bounds(t, tt, "Textarea root"); r.H != tc.want {
				t.Fatalf("rows=%d max=%d auto=%v height=%g, want %g", tc.rows, tc.maxRows, tc.auto, r.H, tc.want)
			}
			value = "Short"
			tt.Frame()
			want := float32(max(tc.rows, 1)*20 + 12)
			if tc.rows <= 0 {
				want = 72
			}
			if r := bounds(t, tt, "Textarea root"); r.H != want {
				t.Fatalf("controlled shrinking height=%g, want %g", r.H, want)
			}
		})
	}
}

func TestTextareaSharedAccessoriesAndEditing(t *testing.T) {
	value, changes, submits, clears := "Original\nNotes", 0, 0, 0
	avatar, auto, password := false, false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Reduce = true
		var av *nui.AvatarOptions
		if avatar {
			av = &nui.AvatarOptions{Alt: "Notes avatar", Text: "AL"}
		}
		nui.Textarea(c, th, &value, nui.TextareaOptions{Label: "Notes", Password: password, Avatar: av, Loading: true, LoadingTrailing: true, Clearable: true, ClearLabel: "Clear notes", MaxLength: 20, UI: nui.Styles{nui.Trailing: {Foreground: nui.Set(ui.RGB(255, 0, 255))}}, OnChange: func(string) { changes++ }, OnSubmit: func(string) { submits++ }, OnClear: func() { clears++ }, Style: func(root, editor, leading, trailing ui.Element) { trailing.Label("Notes loader") }, Rows: 2, AutoResize: auto, MaxRows: 4}).Width(260)
	}, 320, 180)
	click(t, tt, "Notes")
	tt.Key(ui.Ctrl, ui.KeyA)
	avatar, auto = true, true
	tt.Frame()
	if !tt.Focused("Notes") || !tt.HasText("Notes avatar") {
		t.Fatal("textarea accessory or row changes lost focus")
	}
	av, edit, load := bounds(t, tt, "Notes avatar"), bounds(t, tt, "Notes"), bounds(t, tt, "Notes loader")
	if av.Y != edit.Y || load.Y != edit.Y || av.W != 20 {
		t.Fatalf("textarea accessories not aligned at the first row: %+v %+v %+v", av, edit, load)
	}
	if countWhere(tt.Image(), load, func(c color.RGBA) bool { return int(c.R) > int(c.G)+20 && int(c.B) > int(c.G)+20 }) == 0 {
		t.Fatal("textarea loader ignored its part color")
	}
	tt.Type("Replacement")
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	if value != "Replacement\n\n" || changes != 3 || submits != 0 {
		t.Fatalf("textarea editing value=%q changes=%d submits=%d", value, changes, submits)
	}
	before := slices.Clone(tt.Image().Pix)
	password = true
	tt.Frame()
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("shared Password setting unexpectedly changed the multiline display")
	}
	click(t, tt, "Clear notes")
	if value != "" || changes != 4 || clears != 1 || !tt.Focused("Notes") {
		t.Fatal("textarea clear did not notify once and restore focus")
	}
	tt.Type(strings.Repeat("界", 30))
	tt.Type("拒绝")
	if value != strings.Repeat("界", 20) || changes != 5 {
		t.Fatal("textarea length limit notified a fully rejected edit")
	}
}

func TestCheckboxGroupMaxKeepsItemsFocusable(t *testing.T) {
	selected := []string{"a"}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.CheckboxGroup(c, th, &selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, nui.CheckboxGroupOptions{Label: "Letters", Max: nui.Set(1)})
	}, 300, 200)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Beta") {
		t.Fatal("the item beyond Max is not focusable")
	}
	tt.Key(0, ui.KeySpace)
	click(t, tt, "Beta")
	if !slices.Equal(selected, []string{"a"}) {
		t.Fatalf("the item beyond Max was checked: %v", selected)
	}
	click(t, tt, "Alpha")
	click(t, tt, "Beta")
	if !slices.Equal(selected, []string{"b"}) {
		t.Fatalf("after unchecking, Beta could not be checked: %v", selected)
	}
}

// topCorners samples the top row one pixel inside each side: a rounded corner
// shows the background there, while FieldGroup's 1 DIP overlap stays outside.
func topCorners(im *image.RGBA, r ui.Rect) (left, right color.RGBA) {
	y := int(r.Y)
	return im.RGBAAt(int(r.X)+1, y), im.RGBAAt(int(r.X+r.W)-2, y)
}

func TestCheckboxGroupForwardsItemPartStyles(t *testing.T) {
	marker := ui.RGB(255, 0, 255)
	var selected []string
	calls := map[nui.Slot]int{}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		clear(calls)
		ui.Column(c).Padding(16).Children(func() {
			nui.CheckboxGroup(c, th, &selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, nui.CheckboxGroupOptions{Label: "Letters",
				UI:    nui.Styles{nui.Label: {Foreground: nui.Set(marker)}},
				Style: func(slot nui.Slot, e ui.Element) { calls[slot]++ }})
		})
	}, 300, 160)
	if calls[nui.Root] != 1 || calls[nui.Item] != 2 || calls[nui.Label] != 2 || calls[nui.Indicator] != 2 {
		t.Fatalf("group Style calls = %v; want one Root and per-item Item, Label and Indicator", calls)
	}
	if countColor(tt.Image(), bounds(t, tt, "Letters"), rgba(marker)) == 0 {
		t.Fatal("group UI[Label] did not color the item labels")
	}
	click(t, tt, "Beta")
	if len(selected) != 1 || selected[0] != "b" {
		t.Fatalf("selection after styling = %v", selected)
	}
}

func TestCheckboxUsesCheckedIcon(t *testing.T) {
	render := func(icon *ui.SVG) *image.RGBA {
		on := true
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
			ui.Column(c).Padding(16).Children(func() { nui.Checkbox(c, th, &on, nui.CheckboxOptions{Label: "Agree", CheckedIcon: icon}) })
		}, 160, 60)
		return tt.Image()
	}
	plain, custom := render(nil), render(lucide.X())
	differs := false
	for y := 16; y < 36 && !differs; y++ {
		for x := 16; x < 36; x++ {
			if plain.RGBAAt(x, y) != custom.RGBAAt(x, y) {
				differs = true
				break
			}
		}
	}
	if !differs {
		t.Fatal("CheckedIcon did not replace the default check mark")
	}
}

func TestSwitchTrackRingOnlyForHighlightOrError(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Gap(20).Children(func() {
			nui.Switch(c, th, &on, nui.SwitchOptions{Label: "Plain"})
			nui.Switch(c, th, &on, nui.SwitchOptions{Label: "Lit", Highlight: true})
			nui.Switch(c, th, &on, nui.SwitchOptions{Label: "Broken", Invalid: true})
		})
	}, 300, 200)
	th := nui.Light()
	for label, want := range map[string]ui.Color{"Plain": th.Accented, "Lit": th.Primary, "Broken": th.Error} {
		// The middle of the track's top edge, away from its rounded ends and the thumb.
		r := bounds(t, tt, label)
		if got := tt.Image().RGBAAt(int(r.X)+18, int(r.Y)); got != rgba(want) {
			t.Errorf("%s switch track edge = %v, want %v", label, got, rgba(want))
		}
	}
}

func TestFieldGroupKeepsFormFieldSize(t *testing.T) {
	var a, b string
	var groupSize nui.Size
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(16).Children(func() {
			nui.FormField(c, th, nui.FormFieldOptions{Label: "Range", Size: nui.LG}, func(th nui.Theme) {
				nui.FieldGroup(c, th, nui.FieldGroupOptions{Size: groupSize}, []nui.FieldGroupItem{
					{ID: "a", Build: func(c *ui.Context, th nui.Theme) ui.Element {
						return nui.Input(c, th, &a, nui.InputOptions{Label: "From"})
					}},
					{ID: "b", Build: func(c *ui.Context, th nui.Theme) ui.Element {
						return nui.Input(c, th, &b, nui.InputOptions{Label: "To"})
					}},
				})
			})
		})
	}, 400, 200)
	// The labeled editor sits below its root's vertical padding: 8 for LG, 6 for SM and MD.
	editorY := func() float32 { return bounds(t, tt, "From").Y }
	lg := editorY()
	groupSize = nui.SM
	tt.Frame()
	if sm := editorY(); sm != lg-2 {
		t.Fatalf("explicit group size: SM editor at %v, LG at %v", sm, lg)
	}
	groupSize = nui.SizeDefault
	tt.Frame()
	if got := editorY(); got != lg {
		t.Fatalf("unsized FieldGroup replaced FormField LG: editor at %v, want %v", got, lg)
	}
}

func TestFieldGroupCornersFollowDirection(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.FieldGroup(c, th, nui.FieldGroupOptions{}, []nui.FieldGroupItem{
				{ID: "a", Build: func(c *ui.Context, th nui.Theme) ui.Element {
					return nui.Button(c, th, "First", nui.ButtonOptions{}).Width(80)
				}},
				{ID: "b", Build: func(c *ui.Context, th nui.Theme) ui.Element {
					return nui.Button(c, th, "Second", nui.ButtonOptions{}).Width(80)
				}},
			})
		})
	}, 400, 100)
	green := rgba(nui.Light().Primary)
	rounded := func(label string) (left, right bool) {
		l, r := topCorners(tt.Image(), bounds(t, tt, label))
		return l != green, r != green
	}
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(dir)
		tt.Frame()
		firstLeft, firstRight := rounded("First")
		lastLeft, lastRight := rounded("Second")
		// Left to right, the first item is leftmost; right to left, rightmost.
		ltr := dir == ui.LeftToRight
		if firstLeft != ltr || firstRight == ltr || lastLeft == ltr || lastRight != ltr {
			t.Fatalf("%v: rounded corners first=(%v,%v) last=(%v,%v); only the group's outer corners should be rounded", dir, firstLeft, firstRight, lastLeft, lastRight)
		}
	}
}

func TestBadgeAndSelectMenuJoinFieldGroup(t *testing.T) {
	var value []string
	var s nui.SelectMenuState
	var text string
	listSelection := chosenSelection(value)
	s.SetItems([]nui.ListboxItem{{ID: "x", Label: "Xray"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Gap(20).Children(func() {
			nui.FieldGroup(c, th, nui.FieldGroupOptions{Size: nui.LG}, []nui.FieldGroupItem{
				{ID: "badge", Build: func(c *ui.Context, th nui.Theme) ui.Element { return nui.Badge(c, th, "https://", nui.BadgeOptions{}) }},
				{ID: "text", Build: func(c *ui.Context, th nui.Theme) ui.Element {
					return nui.Input(c, th, &text, nui.InputOptions{Label: "Host"}).Width(120)
				}},
			})
			nui.FieldGroup(c, th, nui.FieldGroupOptions{}, []nui.FieldGroupItem{
				{ID: "text", Build: func(c *ui.Context, th nui.Theme) ui.Element {
					return nui.Input(c, th, &text, nui.InputOptions{Label: "Name"}).Width(120)
				}},
				{ID: "menu", Build: func(c *ui.Context, th nui.Theme) ui.Element {
					return nui.SelectMenu(c, th, listSelection, &s, nui.SelectMenuOptions{Label: "Domain"}).Width(160)
				}},
			})
		})
	}, 400, 200)
	// Badge has no accessible label; Find returns its text, one LG line tall.
	label := bounds(t, tt, "https://")
	if label.H != 20 {
		t.Fatalf("badge in an LG group has a %v DIP label line, want LG's 20", label.H)
	}
	green := rgba(nui.Light().Primary)
	im := tt.Image()
	// Group items stretch: the badge's label line is centered in the 36 DIP input height.
	host := bounds(t, tt, "Host")
	badge := ui.Rect{X: label.X - 8, Y: host.Y - 8, W: label.W + 16, H: 36}
	if label.Y != host.Y {
		t.Fatalf("badge label at %v is not aligned with its neighbor's text at %v", label.Y, host.Y)
	}
	if l, r := topCorners(im, badge); l == green || r != green {
		t.Fatalf("first badge corners: start %v end %v; want only the start rounded", l, r)
	}
	if l, r := topCorners(im, bounds(t, tt, "Domain")); l == white || r != white {
		t.Fatalf("last SelectMenu trigger corners: start %v end %v; want only the end rounded", l, r)
	}
}

func TestPopoverContentLeavesFieldGroup(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.FieldGroup(c, th, nui.FieldGroupOptions{}, []nui.FieldGroupItem{
				{ID: "a", Build: func(c *ui.Context, th nui.Theme) ui.Element {
					anchor := nui.Button(c, th, "Open", nui.ButtonOptions{})
					nui.Popover(c, th, anchor, &open, nui.PopoverOptions{}, func(inner nui.Theme) { nui.Button(c, inner, "Inside", nui.ButtonOptions{}).Width(80) })
					return anchor
				}},
				{ID: "b", Build: func(c *ui.Context, th nui.Theme) ui.Element { return nui.Button(c, th, "Next", nui.ButtonOptions{}) }},
			})
		})
	}, 400, 200)
	green := rgba(nui.Light().Primary)
	if l, r := topCorners(tt.Image(), bounds(t, tt, "Inside")); l == green || r == green {
		t.Fatal("a control in a group item's popover was given group corners")
	}
}

func TestTextInputPlaceholdersUseDimmed(t *testing.T) {
	for _, dark := range []bool{false, true} {
		text := ""
		var number nui.Optional[float64]
		var numberState nui.NumberState
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{Mode: map[bool]nui.Mode{false: nui.LightMode, true: nui.DarkMode}[dark]})
			ui.Column(c).Padding(16).Gap(16).Children(func() {
				nui.Input(c, th, &text, nui.InputOptions{Label: "Plain", Placeholder: "Search everything"}).Width(260)
				nui.InputNumber(c, th, &number, &numberState, nui.InputNumberOptions{Label: "Count", Placeholder: "Enter a number"}).Width(260)
			})
		}, 320, 160)
		th := nui.Light()
		if dark {
			th = nui.Dark()
		}
		for _, label := range []string{"Plain", "Count"} {
			r := bounds(t, tt, label)
			if countColor(tt.Image(), r, rgba(th.Dimmed)) == 0 || countColor(tt.Image(), r, rgba(th.Muted)) != 0 {
				t.Errorf("dark=%v %s placeholder is not drawn in Dimmed", dark, label)
			}
		}
	}
}

// whiteRun counts the nearly white pixels of row y between x0 and x1.
func whiteRun(im *image.RGBA, y, x0, x1 int) int {
	n := 0
	for x := x0; x < x1; x++ {
		if near(im.RGBAAt(x, y), white, 24) {
			n++
		}
	}
	return n
}

func TestSliderTrackThumbAndFocusRecipe(t *testing.T) {
	value, low, high := 50.0, 20.0, 80.0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.Button(c, th, "Before", nui.ButtonOptions{})
			nui.Slider(c, th, &value, nui.SliderOptions{Label: "Volume"}).Width(300)
			nui.RangeSlider(c, th, &low, &high, nui.RangeSliderOptions{Label: "Price"}).Width(300)
		})
	}, 400, 200)
	th := nui.Light()
	track := func(r ui.Rect) int {
		im, x, n := tt.Image(), int(r.X+r.W*.9), 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			if im.RGBAAt(x, y) == rgba(th.Accented) {
				n++
			}
		}
		return n
	}
	slider, price := bounds(t, tt, "Volume"), bounds(t, tt, "Price")
	if track(slider) != 8 || track(price) != 8 {
		t.Fatalf("MD tracks are %d and %d DIPs thick, want Nuxt's 8", track(slider), track(price))
	}
	// At 50% the thumb is centered: a 16 DIP white disc inside a 2 DIP primary ring.
	cx, cy := int(slider.X+slider.W/2), int(slider.Y+slider.H/2)
	im := tt.Image()
	if !near(im.RGBAAt(cx+7, cy), white, 8) || !near(im.RGBAAt(cx+9, cy), rgba(th.Primary), 8) || im.RGBAAt(cx+12, cy) != rgba(th.Accented) {
		t.Fatalf("thumb edge pixels %v %v %v; want white disc, outer ring, then track", im.RGBAAt(cx+7, cy), im.RGBAAt(cx+9, cy), im.RGBAAt(cx+12, cy))
	}
	click(t, tt, "Before")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	// The 3 DIP outline starts 2 DIPs out, where the ring is, and reaches 5 DIPs out.
	if im := tt.Image(); !near(im.RGBAAt(cx+9, cy), rgba(th.Primary), 8) || im.RGBAAt(cx+12, cy) == rgba(th.Accented) {
		t.Fatalf("focused thumb pixels %v %v; want the ring, then the outline over the track", im.RGBAAt(cx+9, cy), im.RGBAAt(cx+12, cy))
	}
}

func TestToggleLinesMatchIndicatorContainer(t *testing.T) {
	for size, want := range map[nui.Size]float32{nui.XS: 16, nui.SM: 16, nui.MD: 20, nui.LG: 20, nui.XL: 24} {
		on := false
		name := func(slot nui.Slot, e ui.Element) {
			if slot == nui.Root {
				e.Label("Box")
			}
		}
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			ui.Column(c).Padding(10).AlignItems(ui.Start).Children(func() {
				nui.Checkbox(c, th, &on, nui.CheckboxOptions{Size: size, Style: name})
				nui.Checkbox(c, th, &on, nui.CheckboxOptions{Size: size, Label: "Labeled"})
			})
		}, 200, 120)
		if h := bounds(t, tt, "Box").H; h != want {
			t.Errorf("size %v: indicator container is %v DIPs, want %v", size, h, want)
		}
		if h := bounds(t, tt, "Labeled").H; h != want {
			t.Errorf("size %v: labeled checkbox is %v DIPs, want one %v DIP line", size, h, want)
		}
	}
}

func TestRadioDotUsesFixedSize(t *testing.T) {
	for size, want := range map[nui.Size]int{nui.SM: 4, nui.LG: 6} {
		value := "a"
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
			ui.Column(c).Padding(10).Children(func() {
				nui.RadioGroup(c, th, &value, []nui.Option[string]{{Value: "a", Label: "Alpha"}}, nui.RadioGroupOptions{Size: size})
			})
		}, 200, 80)
		r := bounds(t, tt, "Alpha")
		box := [5]float32{12, 14, 16, 18, 20}[size-nui.XS]
		line := [5]float32{16, 16, 20, 20, 24}[size-nui.XS]
		y := int(r.Y + line/2)
		if got := whiteRun(tt.Image(), y, int(r.X), int(r.X+box)); got < want-1 || got > want {
			t.Errorf("size %v: radio dot is about %d DIPs wide, want %d", size, got, want)
		}
	}
}

func TestChoiceGroupGaps(t *testing.T) {
	for _, tc := range []struct {
		size       nui.Size
		horizontal bool
		want       float32
	}{{nui.SM, false, 2}, {nui.MD, false, 4}, {nui.XL, false, 6}, {nui.MD, true, 8}} {
		var picked []string
		radio := "a"
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			ui.Column(c).Padding(10).Gap(40).AlignItems(ui.Start).Children(func() {
				nui.CheckboxGroup(c, th, &picked, []nui.Option[string]{{Value: "a", Label: "One"}, {Value: "b", Label: "Two"}}, nui.CheckboxGroupOptions{Size: tc.size, Horizontal: tc.horizontal})
				nui.RadioGroup(c, th, &radio, []nui.Option[string]{{Value: "a", Label: "Three"}, {Value: "b", Label: "Four"}}, nui.RadioGroupOptions{Size: tc.size, Horizontal: tc.horizontal})
			})
		}, 400, 300)
		for _, pair := range [][2]string{{"One", "Two"}, {"Three", "Four"}} {
			a, b := bounds(t, tt, pair[0]), bounds(t, tt, pair[1])
			gap := b.Y - (a.Y + a.H)
			if tc.horizontal {
				gap = b.X - (a.X + a.W)
			}
			if gap != tc.want {
				t.Errorf("size %v horizontal=%v: %s to %s gap %v, want %v", tc.size, tc.horizontal, pair[0], pair[1], gap, tc.want)
			}
		}
	}
}

func TestChoiceTableJoinsItems(t *testing.T) {
	value := "two"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.RadioGroup(c, th, &value, []nui.Option[string]{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}, {Value: "three", Label: "Three"}}, nui.RadioGroupOptions{Variant: nui.ChoiceTable}).Width(240)
		})
	}, 300, 300)
	th := nui.Light()
	one, two, three := bounds(t, tt, "One"), bounds(t, tt, "Two"), bounds(t, tt, "Three")
	if two.Y != one.Y+one.H-1 {
		t.Fatalf("unchecked neighbors do not share a border: %v then %v", one, two)
	}
	// The item after the checked one leaves its border out, keeping the checked edge.
	if three.Y != two.Y+two.H {
		t.Fatalf("item after the checked one: %v then %v", two, three)
	}
	im := tt.Image()
	if line := im.RGBAAt(int(two.X+two.W/2), int(two.Y+two.H)-1); line == rgba(th.Border) {
		t.Fatalf("the checked item's bottom edge is covered by the next item's border (%v)", line)
	}
	// Only the group's outer corners are rounded.
	if im.RGBAAt(int(one.X), int(one.Y)) != white || im.RGBAAt(int(two.X), int(two.Y)) == white || im.RGBAAt(int(three.X), int(three.Y+three.H)-1) != white {
		t.Fatal("table corners: want rounded outer corners and square inner ones")
	}
}

func TestFormFieldRequiredMarkAndSpacing(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.FormField(c, th, nui.FormFieldOptions{Label: "Name", Required: true, Description: "Shown to others", Error: "Too short"}, func(th nui.Theme) {
				nui.Input(c, th, &value, nui.InputOptions{Style: func(root, editor, leading, trailing ui.Element) { root.Label("Field shell") }}).Width(240)
			})
		})
	}, 400, 300)
	label, star := bounds(t, tt, "Name"), bounds(t, tt, "*")
	if gap := star.X - (label.X + label.W); gap != 2 {
		t.Fatalf("asterisk is %v DIPs after the label, want 2", gap)
	}
	red := func(c color.RGBA) bool { return int(c.R) > int(c.G)+60 && int(c.R) > int(c.B)+60 }
	if countWhere(tt.Image(), star, red) == 0 {
		t.Fatal("the required asterisk is not drawn in the error color")
	}
	if _, found := tt.Find("Name *"); !found {
		t.Fatal("the accessible name lost its required marker")
	}
	description, shell, errText := bounds(t, tt, "Shown to others"), bounds(t, tt, "Field shell"), bounds(t, tt, "Too short")
	if description.Y != label.Y+label.H || shell.Y-(description.Y+description.H) != 4 || errText.Y-(shell.Y+shell.H) != 8 {
		t.Fatalf("label %v, description %v, field %v, error %v; want gaps 0, 4 and 8", label, description, shell, errText)
	}
}

func TestHorizontalChoiceTableFollowsDirection(t *testing.T) {
	value := "a"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).AlignItems(ui.Start).Children(func() {
			nui.RadioGroup(c, th, &value, []nui.Option[string]{{Value: "a", Label: "Left"}, {Value: "b", Label: "Middle"}, {Value: "c", Label: "Right"}}, nui.RadioGroupOptions{Variant: nui.ChoiceTable, Horizontal: true})
		})
	}, 500, 200)
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(dir)
		tt.Frame()
		first, second := bounds(t, tt, "Left"), bounds(t, tt, "Middle")
		ltr := dir == ui.LeftToRight
		// After the checked first item, the second leaves its start border out.
		if ltr && second.X != first.X+first.W || !ltr && second.X+second.W != first.X {
			t.Fatalf("%v: checked %v then %v; want the next item to keep the checked edge", dir, first, second)
		}
		im := tt.Image()
		outer, inner := int(first.X), int(first.X+first.W)-1
		if !ltr {
			outer, inner = inner, outer
		}
		y := int(first.Y)
		if im.RGBAAt(outer, y) != white || im.RGBAAt(inner, y) == white {
			t.Fatalf("%v: the first item should round only its outer corner", dir)
		}
	}
}

func TestParitySliderKeyboardDirections(t *testing.T) {
	// Independent expected directions from Reka's horizontal/vertical BACK_KEYS.
	cases := []struct {
		vertical, inverted, rtl bool
		deltas                  [4]float64 // Left, Right, Up, Down
	}{
		{false, false, false, [4]float64{-1, 1, 1, -1}},
		{false, true, false, [4]float64{1, -1, 1, -1}},
		{false, false, true, [4]float64{1, -1, 1, -1}},
		{false, true, true, [4]float64{-1, 1, 1, -1}},
		{true, false, false, [4]float64{-1, 1, 1, -1}},
		{true, true, false, [4]float64{-1, 1, -1, 1}},
		{true, false, true, [4]float64{-1, 1, 1, -1}},
		{true, true, true, [4]float64{-1, 1, -1, 1}},
	}
	for _, tc := range cases {
		for _, multiple := range []bool{false, true} {
			t.Run(fmt.Sprintf("vertical=%v/inverted=%v/rtl=%v/range=%v", tc.vertical, tc.inverted, tc.rtl, multiple), func(t *testing.T) {
				value, high := 40.0, 90.0
				changes, commits := 0, 0
				observers := 0
				disabled := false
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					if multiple {
						axis := nui.Horizontal
						if tc.vertical {
							axis = nui.Vertical
						}
						nui.RangeSlider(c, th, &value, &high, nui.RangeSliderOptions{Label: "Range", Step: 2, Orientation: axis, Inverted: tc.inverted, Disabled: disabled, OnChange: func(float64, float64) { changes++ }, OnCommit: func(float64, float64) { commits++ }}).OnChange(func() { observers++ })
					} else {
						nui.Slider(c, th, &value, nui.SliderOptions{Label: "Amount", Step: 2, Vertical: tc.vertical, Inverted: tc.inverted, Disabled: disabled, OnChange: func(float64) { changes++ }, OnCommit: func(float64) { commits++ }}).OnChange(func() { observers++ })
					}
				}, 500, 300)
				if tc.rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				tt.Key(0, ui.KeyTab)
				keys := []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown}
				for i, key := range keys {
					for _, mods := range []ui.Modifiers{0, ui.Shift} {
						value = 40
						tt.Frame()
						changes, commits = 0, 0
						observers = 0
						tt.Key(mods, key)
						step := 2.0
						if mods == ui.Shift {
							step = 20
						}
						want := 40 + tc.deltas[i]*step
						if value != want || high != 90 || changes != 1 || commits != 1 {
							t.Fatalf("key=%v mods=%v value=%v want=%v high=%v changes=%d commits=%d", key, mods, value, want, high, changes, commits)
						}
						if observers != 1 {
							t.Fatalf("element OnChange observers=%d", observers)
						}
					}
				}
				disabled = true
				tt.Frame()
				before := value
				tt.Key(0, ui.KeyUp)
				tt.Key(ui.Shift, ui.KeyRight)
				tt.Frame()
				if value != before || changes != 1 || commits != 1 {
					t.Fatal("disabled slider changed or repeated callback")
				}
			})
		}
	}
}

func TestParityFormFieldLabelActivation(t *testing.T) {
	for _, toggle := range []bool{false, true} {
		t.Run(fmt.Sprint(toggle), func(t *testing.T) {
			checked, disabled := false, false
			optionCalls, observerCalls := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				nui.FormField(c, th, nui.FormFieldOptions{Label: "Field label", Disabled: disabled, Orientation: nui.Set(nui.Horizontal)}, func(th nui.Theme) {
					o := nui.CheckboxOptions{Label: "Control", OnChange: func(bool) { optionCalls++ }}
					if toggle {
						nui.Switch(c, th, &checked, o).OnChange(func() { observerCalls++ })
					} else {
						nui.Checkbox(c, th, &checked, o).OnChange(func() { observerCalls++ })
					}
				})
			}, 500, 300)
			// The group and visible label share a name; click the label's left edge.
			r := bounds(t, tt, "Field label")
			tt.Press(r.X+5, r.Y+8)
			tt.Release(r.X+5, r.Y+8)
			tt.Frame()
			if !checked || optionCalls != 1 || observerCalls != 1 {
				t.Fatalf("checked=%v callbacks=%d/%d", checked, optionCalls, observerCalls)
			}
			disabled = true
			tt.Frame()
			tt.Press(r.X+5, r.Y+8)
			tt.Release(r.X+5, r.Y+8)
			if !checked || optionCalls != 1 || observerCalls != 1 {
				t.Fatal("disabled label activated control")
			}
		})
	}
}

func TestParityFormFieldCheckboxGroupLabel(t *testing.T) {
	var selected []string
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.FormField(c, th, nui.FormFieldOptions{Label: "Features"}, func(th nui.Theme) {
			nui.CheckboxGroup(c, th, &selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, nui.CheckboxGroupOptions{OnChange: func() { changes++ }})
		})
	}, 500, 300)
	tt.Press(5, 8)
	tt.Release(5, 8)
	tt.Frame()
	if !slices.Equal(selected, []string{"a"}) || changes != 1 {
		t.Fatalf("label selected=%v changes=%d", selected, changes)
	}
}

func TestParitySliderLargeKeyboardSteps(t *testing.T) {
	for _, inverted := range []bool{false, true} {
		for _, key := range []ui.Key{ui.KeyPageUp, ui.KeyRight} {
			t.Run(fmt.Sprintf("inverted=%v/key=%v", inverted, key), func(t *testing.T) {
				value := float64(40)
				var h ui.Handle
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					nui.Slider(c, th, &value, nui.SliderOptions{Label: "Amount", Min: nui.Set(float64(0)), Max: nui.Set(float64(100)), Step: 2, Inverted: inverted}).Bind(&h)
					h.Focus(c)
				}, 500, 300)
				mods := ui.Modifiers(0)
				want := float64(60)
				if key == ui.KeyRight {
					mods = ui.Shift
					if inverted {
						want = 20
					}
				}
				tt.Key(mods, key)
				if value != want {
					t.Fatalf("value=%v want=%v", value, want)
				}
			})
		}
	}
}

func TestParityChoiceHiddenCardHasSelectedAppearance(t *testing.T) {
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Checkbox(c, th, &checked, nui.CheckboxOptions{Label: "Option", Variant: nui.ChoiceCard, Indicator: nui.IndicatorHidden}).Width(250)
	}, 500, 300)
	before := slices.Clone(tt.Image().Pix)
	checked = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond) // the colour transition
	parityScreenshot(t, tt, "checkbox-hidden-selected")
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("card with hidden indicator has identical unchecked and checked render")
	}
}

func TestParityChoiceHighlightUnchecked(t *testing.T) {
	checked, highlight := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Checkbox(c, th, &checked, nui.CheckboxOptions{Label: "Option", Highlight: highlight}).Width(250)
	}, 500, 300)
	before := slices.Clone(tt.Image().Pix)
	highlight = true
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("highlight=true does not change unchecked indicator")
	}
}

func TestParityFormFieldHorizontalCopyPlacement(t *testing.T) {
	value := "abc"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.FormField(c, th, nui.FormFieldOptions{Label: "Workspace", Description: "Description", Help: "Help", Hint: "Hint", Orientation: nui.Set(nui.Horizontal)}, func(th nui.Theme) { nui.Input(c, th, &value, nui.InputOptions{Label: "Editor"}).Width(250) }).Width(450)
	}, 600, 300)
	parityScreenshot(t, tt, "formfield-horizontal")
	a, b := bounds(t, tt, "Description"), bounds(t, tt, "Editor")
	t.Logf("description+help=%+v editor=%+v texts=%v", a, b, tt.Texts())
	if a.X >= b.X || bounds(t, tt, "Help").Y <= b.Y {
		t.Fatal("description belongs below the label; it is merged with help below the editor")
	}
}

func TestParityInvertedSliderOtherAxis(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprint(vertical), func(t *testing.T) {
			value := float64(40)
			var h ui.Handle
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				nui.Slider(c, th, &value, nui.SliderOptions{Label: "Amount", Step: 2, Inverted: true, Vertical: vertical}).Bind(&h)
				h.Focus(c)
			}, 500, 300)
			key := ui.KeyUp
			if vertical {
				key = ui.KeyRight
			}
			tt.Key(0, key)
			if value != 42 {
				t.Fatalf("inverted=%v vertical=%v key=%v gives %v; expected 42", true, vertical, key, value)
			}
		})
	}
}

func TestPropsLoadingAndSelectionLimit(t *testing.T) {
	loading, checked := true, false
	selected := []string{"a"}
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Gap(12).Children(func() {
			nui.Switch(c, th, &checked, nui.SwitchOptions{Label: "Sync", Loading: loading, OnChange: func(bool) { changes++ }})
			nui.CheckboxGroup(c, th, &selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, nui.CheckboxGroupOptions{Max: nui.Set(1), Variant: nui.ChoiceCard, Indicator: nui.IndicatorEnd, Highlight: true})
		})
	}, 400, 300)
	click(t, tt, "Sync")
	if checked || changes != 0 {
		t.Fatal("loading switch activated")
	}
	click(t, tt, "Beta")
	if !slices.Equal(selected, []string{"a"}) {
		t.Fatal("selection cap ignored")
	}
	click(t, tt, "Alpha")
	click(t, tt, "Beta")
	if !slices.Equal(selected, []string{"b"}) {
		t.Fatal("selected choice could not be removed at cap")
	}
	loading = false
	tt.Frame()
	click(t, tt, "Sync")
	if !checked || changes != 1 {
		t.Fatal("loaded switch did not activate once")
	}
}

func TestPropsSliderOrientationPointerAndGap(t *testing.T) {
	for _, orientation := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
		for _, inverted := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%v", orientation, inverted), func(t *testing.T) {
				lo, hi, single := 20.0, 80.0, 50.0
				changes := 0
				singleChanges := 0
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					ui.Row(c).Padding(20).Gap(30).Children(func() {
						r := nui.RangeSlider(c, th, &lo, &hi, nui.RangeSliderOptions{Label: "Range", Min: 0, Max: 100, Step: 5, MinStepsBetweenThumbs: 2, Orientation: orientation, Inverted: inverted, OnChange: func(float64, float64) { changes++ }})
						if orientation == nui.Horizontal {
							r.Width(240)
						}
						s := nui.Slider(c, th, &single, nui.SliderOptions{Label: "Single", Inverted: inverted, Vertical: orientation == nui.Vertical, Step: 5, OnChange: func(float64) { singleChanges++ }})
						if orientation == nui.Horizontal {
							s.Width(240)
						}
					})
				}, 650, 300)
				r := bounds(t, tt, "Range")
				x, y := r.X+8+(r.W-16)*.3, r.Y+r.H/2
				if orientation == nui.Vertical {
					x, y = r.X+r.W/2, r.Y+8+(r.H-16)*.3
				}
				tt.Press(x, y)
				tt.Release(x, y)
				wantLow := (orientation == nui.Horizontal) != inverted
				if (wantLow && lo != 30) || (!wantLow && hi != 70) || changes != 1 {
					t.Fatalf("pointer range %g %g changes=%d", lo, hi, changes)
				}
				active := &hi
				if wantLow {
					active = &lo
				}
				wantArrow := *active + 5
				if inverted && orientation == nui.Vertical {
					wantArrow = *active - 5
				}
				tt.Key(0, ui.KeyUp)
				if *active != wantArrow || changes != 2 {
					t.Fatalf("range arrow %g want %g calls=%d", *active, wantArrow, changes)
				}
				tt.Key(0, ui.KeyEnd)
				if hi-lo < 10 {
					t.Fatal("thumb gap lost")
				}
				s := bounds(t, tt, "Single")
				x, y = s.X+8+(s.W-16)*.3, s.Y+s.H/2
				if orientation == nui.Vertical {
					x, y = s.X+s.W/2, s.Y+8+(s.H-16)*.3
				}
				tt.Press(x, y)
				tt.Release(x, y)
				want := 70.0
				if wantLow {
					want = 30
				}
				if single != want || singleChanges != 1 {
					t.Fatalf("single pointer %g want %g changes=%d", single, want, singleChanges)
				}
				tt.Key(0, ui.KeyUp)
				if inverted && orientation == nui.Vertical {
					want -= 5
				} else {
					want += 5
				}
				if single != want || singleChanges != 2 {
					t.Fatalf("single arrow value=%g changes=%d", single, singleChanges)
				}
				tt.Key(0, ui.KeyHome)
				if single != 0 {
					t.Fatal("Home must reach actual minimum")
				}
				if inverted {
					before := singleChanges
					back, forward := ui.KeyUp, ui.KeyDown
					if orientation == nui.Horizontal {
						back, forward = ui.KeyRight, ui.KeyLeft
					}
					tt.Key(0, back)
					if single != 0 || singleChanges != before {
						t.Fatal("inverted minimum boundary")
					}
					tt.Key(0, forward)
					if single != 5 || singleChanges != before+1 {
						t.Fatal("inverted step away from minimum")
					}
				}
			})
		}
	}
}

func TestPropsOrientationPreservesFieldAndCarousel(t *testing.T) {
	direction := nui.Vertical
	text := "original"
	var carousel nui.CarouselState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Gap(20).Children(func() {
			nui.FormField(c, th, nui.FormFieldOptions{Label: "Name", Orientation: nui.Set(direction)}, func(th nui.Theme) { nui.Input(c, th, &text, nui.InputOptions{Label: "Editor"}) })
			nui.Carousel(c, th, &carousel, []nui.CarouselItem{{ID: "a", Label: "Slide A"}, {ID: "b", Label: "Slide B"}, {ID: "c", Label: "Slide C"}}, nui.CarouselOptions{Label: "Guide", Orientation: direction, Arrows: nui.Set(false), Dots: true}).Width(400)
		})
	}, 600, 500)
	click(t, tt, "Name")
	if !tt.Focused("Editor") {
		t.Fatal("field label association")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	direction = nui.Horizontal
	tt.Frame()
	tt.Type("edited")
	if text != "edited" || !tt.Focused("Editor") {
		t.Fatal("orientation change lost editor identity/selection")
	}
	direction = nui.Vertical
	tt.Frame()
	if tt.HasText("Next Guide") {
		t.Fatal("arrows=false")
	}
	click(t, tt, "Guide slides")
	tt.Key(0, ui.KeyDown)
	if carousel.Index != 1 {
		t.Fatal("vertical carousel keyboard")
	}
	click(t, tt, "Go to slide 3")
	if carousel.Index != 2 {
		t.Fatal("dots navigation")
	}
	click(t, tt, "Guide slides")
	tt.Key(0, ui.KeyHome)
	r := bounds(t, tt, "Guide slides")
	tt.Press(r.X+40, r.Y+140)
	tt.Move(r.X+40, r.Y+20)
	tt.Advance(time.Second)
	tt.Release(r.X+40, r.Y+20)
	if carousel.Index != 1 {
		t.Fatalf("vertical drag %d", carousel.Index)
	}
}

func TestNestedScrollAreasAndHorizontalScroll(t *testing.T) {
	var outer, inner, horizontal ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		nui.ScrollArea(c, theme, nui.ScrollAreaOptions{State: &outer}, func() {
			nui.ScrollArea(c, theme, nui.ScrollAreaOptions{State: &inner}, func() {
				for i := range 30 {
					ui.Textf(c, "Inner row %d", i)
				}
			}).Height(120).Label("Inner scroller")
			nui.ScrollArea(c, theme, nui.ScrollAreaOptions{Direction: nui.ScrollHorizontal, State: &horizontal}, func() { ui.Text(c, "Wide content").Width(1200) }).Height(50).Label("Horizontal scroller")
			ui.Box(c).Height(1200)
		}).Fill()
	}, 400, 350)
	r := bounds(t, tt, "Inner scroller")
	tt.Scroll(r.X+100, r.Y+60, 0, 80)
	if inner.Y <= 0 || outer.Y != 0 {
		t.Fatalf("nested offsets inner=%g outer=%g", inner.Y, outer.Y)
	}
	r = bounds(t, tt, "Horizontal scroller")
	tt.Scroll(r.X+100, r.Y+20, 100, 0)
	if horizontal.X <= 0 {
		t.Fatal("horizontal scroll did not move")
	}
	tt.Scroll(350, 300, 0, 100)
	if outer.Y <= 0 {
		t.Fatal("outer scroll did not move")
	}
}
