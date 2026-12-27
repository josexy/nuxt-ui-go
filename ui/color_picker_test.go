package nui_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestColorPickerSignalsAndNativeEditing(t *testing.T) {
	value, size := ui.NewSignal(s.Hex("#22c55e")), ui.NewSignal(nui.MD)
	calls := 0
	var root ui.Element
	tt := tester(t, func() {
		root = nui.ColorPicker(nui.App(nui.AppConfig{DisableAnimations: true}), value, func() nui.ColorPickerOptions {
			return nui.ColorPickerOptions{Label: "Color", Size: size.Get(), Throttle: nui.Set(time.Duration(0)), OnChange: func(s.Color) { calls++ }}
		})
	}, 400, 650)
	if calls != 0 {
		t.Fatal("initial color notified")
	}
	click(t, tt, "Hex")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#11223344")
	if value.Peek() != s.Hex("#11223344") || calls != 1 {
		t.Fatal("HEX", value.Peek(), calls)
	}
	click(t, tt, "Color R")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("100")
	if value.Peek() != s.RGBA(100, 34, 51, 68.0/255) || calls != 2 {
		t.Fatal("RGBA", value.Peek(), calls)
	}
	tt.Command("undo")
	if value.Peek() != s.Hex("#11223344") || calls != 3 {
		t.Fatal("channel undo", value.Peek(), calls)
	}
	tt.Command("redo")
	if value.Peek().R != 100 || calls != 4 {
		t.Fatal("channel redo", value.Peek(), calls)
	}
	for i, n := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		size.Set(n)
		tt.Frame()
		if root.Bounds().W != float32(152+8*i) || !tt.Focused("Color R") {
			t.Fatal("size/focus", root.Bounds())
		}
	}
	tt.SetDirection(ui.RightToLeft)
	value.Set(s.RGBA(10, 20, 30, .5))
	tt.Frame()
	if calls != 4 {
		t.Fatal("external assignment notified")
	}
	a, ok := tt.AccessNamed("Opacity")
	if !ok {
		t.Fatal("missing native opacity")
	}
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/4, Y: a.Bounds.Y + a.Bounds.H/2})
	if value.Peek().A >= 100 {
		t.Fatal("RTL color track reversed")
	}
	before := value.Peek()
	count := calls
	tt.Key(0, ui.KeyRight)
	if value.Peek().A <= before.A || calls != count+1 {
		t.Fatal("native opacity key", value.Peek(), calls)
	}
	count = calls
	wide := s.Oklch(.6, .4, 30)
	value.Set(wide)
	tt.Frame()
	if calls != count || value.Peek() != wide {
		t.Fatal("native picker rewrote/notified an application wide color", value.Peek(), calls, count)
	}
	previous := value.Peek()
	click(t, tt, "Color G")
	tt.Key(0, ui.KeyUp)
	want := s.RGBA(previous.R, previous.G+1, previous.B, float32(previous.A)/255)
	if value.Peek() != want {
		t.Fatal("channel edit retained wide color metadata", value.Peek(), want)
	}
	clean(t, tt)
}

func TestColorPickerRegistersOneFormControl(t *testing.T) {
	value, errorText := ui.NewSignal(s.Hex("#112233")), ui.NewSignal("")
	form := nui.NewFormState()
	submits := 0
	tt := tester(t, func() {
		nui.Form(nui.App(nui.AppConfig{}), form, nui.FormOptions{OnSubmit: func(nui.FormValues) { submits++ }}, func(th nui.Theme) {
			nui.FormField(th, func() nui.FormFieldOptions {
				return nui.FormFieldOptions{Name: "color", Label: "Accent", Value: fmt.Sprintf("%02x%02x%02x", value.Get().R, value.Get().G, value.Get().B), Error: errorText.Get()}
			}, func(th nui.Theme) { nui.ColorPicker(th, value, nui.ColorPickerOptions{}) })
		})
	}, 400, 650)
	tt.UseScreenReader()
	tt.Announcements()
	errorText.Set("Use a lighter color")
	tt.Frame()
	if notices := tt.Announcements(); len(notices) != 1 {
		t.Fatalf("color error announced %d times: %v", len(notices), notices)
	}
	found := false
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleGroup && node.Name == "Accent" && node.Value == "#112233FF" && node.Invalid {
			found = true
		}
	}
	if !found {
		t.Fatal("color group has no field error")
	}
	click(t, tt, "Accent")
	if !tt.Focused("Saturation and brightness") {
		t.Error("caption did not focus the native saturation control")
	}
	click(t, tt, "Accent R")
	tt.Key(0, ui.KeyUp)
	if !form.Field("color").Peek().Dirty || ui.Untrack(form.Values)["color"] != "122233" {
		t.Fatal("color form value/draft did not update as one field")
	}
	errorText.Set("")
	value.Set(s.Hex("#112233"))
	form.Reset()
	tt.Frame()
	form.Submit()
	tt.Frame()
	if form.Field("color").Peek().Dirty || submits != 1 {
		t.Fatal("color reset or submission failed")
	}
	clean(t, tt)
}

func TestColorPickerThrottleCancellationAndRemount(t *testing.T) {
	value := ui.NewSignal(s.RGB(10, 20, 30))
	delay := ui.NewSignal(100 * time.Millisecond)
	shown, disabled := ui.NewSignal(true), ui.NewSignal(false)
	calls := 0
	last := value.Peek()
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Show(shown, func() {
			nui.ColorPicker(th, value, func() nui.ColorPickerOptions {
				return nui.ColorPickerOptions{Label: "Color", Disabled: disabled.Get(), Throttle: nui.Set(delay.Get()), OnChange: func(v s.Color) { calls++; last = v }}
			})
		})
	}, 400, 650)
	click(t, tt, "Color R")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	if value.Peek().R != 12 || calls != 1 {
		t.Fatal("leading throttle", value.Peek(), calls)
	}
	tt.Advance(100 * time.Millisecond)
	if calls != 2 || last.R != 12 {
		t.Fatal("trailing throttle", last, calls)
	}
	tt.Key(0, ui.KeyUp)
	value.Set(s.RGB(50, 20, 30))
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if calls != 2 || value.Peek().R != 50 {
		t.Fatal("external overwrite replayed pending notification")
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	disabled.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if calls != 3 {
		t.Fatal("disabled timer not cancelled", calls)
	}
	click(t, tt, "Color R")
	tt.Key(0, ui.KeyUp)
	if value.Peek().R != 52 {
		t.Fatal("disabled channel changed", value.Peek())
	}
	disabled.Set(false)
	tt.Frame()
	click(t, tt, "Color R")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	shown.Set(false)
	tt.Frame()
	shown.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if calls != 4 || value.Peek().R != 54 {
		t.Fatal("unmount replay", calls, value.Peek())
	}
	delay.Set(0)
	tt.Frame()
	click(t, tt, "Color R")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	if calls != 6 {
		t.Fatal("zero throttle", calls)
	}
	clean(t, tt)
}

func TestColorPickerFormDraftAndThemeIsolation(t *testing.T) {
	value, size := ui.NewSignal(s.Hex("#11223344")), ui.NewSignal(nui.XS)
	disabled := ui.NewSignal(false)
	form := nui.NewFormState()
	calls := 0
	var native *ui.Context
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Children(func() {
			nui.Form(th, form, nui.FormOptions{}, func(th nui.Theme) {
				nui.FormField(th, func() nui.FormFieldOptions {
					return nui.FormFieldOptions{Name: "color", Label: "Stored color", Value: fmt.Sprint(value.Get()), Disabled: disabled.Get()}
				}, func(th nui.Theme) {
					nui.ColorPicker(th, value, func() nui.ColorPickerOptions {
						return nui.ColorPickerOptions{Size: size.Get(), Throttle: nui.Set(time.Duration(0)), OnChange: func(s.Color) { calls++ }}
					})
				})
			})
			native = ui.Current()
			ui.Button("Sibling")
		})
	}, 400, 680)
	if form.Field("color").Peek().Dirty {
		t.Fatal("untouched RGBA field dirty")
	}
	font := ui.Untrack(native.Theme).FontSize
	click(t, tt, "Stored color R")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("-")
	if !form.Field("color").Peek().Dirty || value.Peek() != s.Hex("#11223344") {
		t.Fatal("invalid number draft mutated color or missing dirty")
	}
	form.Submit()
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Stored color R") {
		t.Errorf("invalid draft lost channel focus")
	}
	size.Set(nui.XL)
	tt.SetDark(true)
	tt.Frame()
	if !tt.Focused("Stored color R") || ui.Untrack(native.Theme).FontSize != font {
		t.Fatal("size changed focus/sibling theme")
	}
	tt.Key(0, ui.KeyEnter)
	if numberDraft(tt, "Stored color R") != "17" || calls != 0 {
		t.Fatal("rejected channel draft", calls)
	}
	disabled.Set(true)
	tt.Frame()
	before := value.Peek()
	click(t, tt, "Hex")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#ffffff")
	if value.Peek() != before || calls != 0 {
		t.Fatal("inherited disabled HEX changed")
	}
	clean(t, tt)
}

func TestColorPickerInstancesAndCallbackRewrite(t *testing.T) {
	value := ui.NewSignal(s.Hex("#112233"))
	calls := [2]int{}
	rewrite := false
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Row().Style(s.Gap(30)).Children(func() {
			for i := range 2 {
				nui.ColorPicker(th, value, nui.ColorPickerOptions{Label: fmt.Sprintf("Color%d", i), Throttle: nui.Set(time.Duration(0)), OnChange: func(s.Color) {
					calls[i]++
					if rewrite {
						value.Set(s.RGB(7, 8, 9))
					}
				}})
			}
		})
	}, 600, 650)
	click(t, tt, "Color0 R")
	tt.Key(0, ui.KeyUp)
	if calls != [2]int{1, 0} || numberDraft(tt, "Color1 R") != "18" {
		t.Fatal("shared value callback", calls)
	}
	rewrite = true
	click(t, tt, "Color1 G")
	tt.Key(0, ui.KeyUp)
	tt.Advance(time.Second)
	if calls != [2]int{1, 1} || value.Peek() != s.RGB(7, 8, 9) {
		t.Fatal("callback rewrite replayed", calls, value.Peek())
	}
	clean(t, tt)
}

func TestColorPickerCallbackCanRejectUndo(t *testing.T) {
	for _, tc := range []struct{ field, text string }{{"Brand R", "68"}, {"Hex", "#442233"}} {
		t.Run(tc.field, func(t *testing.T) {
			initial, accepted := s.Hex("#112233"), s.Hex("#442233")
			value := ui.NewSignal(initial)
			var edits []s.Color
			tt := tester(t, func() {
				nui.ColorPicker(nui.App(nui.AppConfig{}), value, nui.ColorPickerOptions{
					Label: "Brand", Throttle: nui.Set(time.Duration(0)), OnChange: func(v s.Color) {
						edits = append(edits, v)
						value.Set(accepted)
					},
				})
			}, 400, 650)
			click(t, tt, tc.field)
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type(tc.text)
			tt.Command("undo")
			tt.Advance(time.Second)
			if !slices.Equal(edits, []s.Color{accepted, initial}) || value.Peek() != accepted || !tt.Focused(tc.field) {
				t.Fatalf("rejected undo: edits=%v value=%v focused=%t", edits, value.Peek(), tt.Focused(tc.field))
			}
			if r, hex := numberDraft(tt, "Brand R"), numberDraft(tt, "Hex"); r != "68" || hex != "#442233" {
				t.Fatalf("editors after rejected undo: R=%q Hex=%q", r, hex)
			}
			clean(t, tt)
		})
	}
}

func TestColorPickerNativeHistoryLocaleAndZero(t *testing.T) {
	value := ui.NewSignal(s.Hex("#336699"))
	calls := 0
	tt := tester(t, func() {
		nui.ColorPicker(nui.App(nui.AppConfig{}), value, nui.ColorPickerOptions{Label: "Brand", Throttle: nui.Set(time.Duration(0)), OnChange: func(s.Color) { calls++ }})
	}, 400, 650)
	click(t, tt, "Hex")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#11223344")
	if calls != 1 || value.Peek() != s.Hex("#11223344") {
		t.Fatal("HEX edit")
	}
	tt.Command("undo")
	if calls != 2 || value.Peek() != s.Hex("#336699") {
		t.Fatal("HEX undo", calls, value.Peek())
	}
	tt.Command("redo")
	if calls != 3 || value.Peek() != s.Hex("#11223344") {
		t.Fatal("native HEX redo", calls, value.Peek())
	}
	tt.SetLocale("zh-Hans")
	for _, name := range []string{"色相", "不透明度"} {
		if _, ok := tt.AccessByRole(ui.RoleSlider, name); !ok {
			t.Fatal("missing localized color slider", name)
		}
	}
	if a, ok := tt.AccessByRole(ui.RoleTextField, "十六进制"); !ok || !a.Focused {
		t.Fatal("native HEX locale/focus", tt.AccessAll())
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("invalid")
	if calls != 3 || value.Peek() != s.Hex("#11223344") {
		t.Fatal("invalid HEX changed color")
	}
	click(t, tt, "Brand R")
	if a, _ := tt.AccessByRole(ui.RoleTextField, "十六进制"); a.Value != "#11223344" {
		t.Fatal("HEX blur normalization", a.Value)
	}
	clean(t, tt)
	tt.Close()
	value = ui.NewSignal(s.Color{})
	calls = 0
	zero := tester(t, func() {
		nui.ColorPicker(nui.App(nui.AppConfig{}), value, nui.ColorPickerOptions{OnChange: func(s.Color) { calls++ }})
	}, 400, 650)
	if value.Peek() != (s.Color{}) || calls != 0 {
		t.Fatal("native display canonicalization leaked into application model", value.Peek(), calls)
	}
	clean(t, zero)
}
