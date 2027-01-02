package nui_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func civil(day int) time.Time { return time.Date(2024, time.February, day, 11, 55, 42, 123, time.UTC) }

func TestCalendarNativeSelectionAndPresentation(t *testing.T) {
	value, disabled, size := ui.NewSignal(civil(15)), ui.NewSignal(false), ui.NewSignal(nui.MD)
	calls := 0
	var cal *ui.CalendarElement
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		cal = nui.Calendar(th, value, func() nui.CalendarOptions {
			return nui.CalendarOptions{Label: "Booking", Disabled: disabled.Get(), Size: size.Get(), OnChange: func(time.Time) { calls++ }}
		})
	}, 400, 330)
	click(t, tt, "February 20, 2024")
	if value.Peek() != civil(20) || calls != 1 {
		t.Fatal("date choice", value.Peek(), calls)
	}
	tt.Key(0, ui.KeyRight)
	if value.Peek() != civil(20) || calls != 1 {
		t.Fatal("browsing changed value")
	}
	size.Set(nui.LG)
	tt.SetDark(true)
	tt.Frame()
	if !cal.Focused() {
		t.Fatal("appearance lost focus")
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != civil(21) || calls != 2 {
		t.Fatal("keyboard choose", value.Peek(), calls)
	}
	value.Set(civil(2))
	tt.Frame()
	if calls != 2 {
		t.Fatal("app assignment notified")
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "February 22, 2024")
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != civil(2) || calls != 2 {
		t.Fatal("disabled calendar changed")
	}
	clean(t, tt)
}

func TestRangeCalendarNativeCommitCancelAndMonths(t *testing.T) {
	initial := ui.DateRange{Start: civil(10), End: civil(12)}
	value, months := ui.NewSignal(initial), ui.NewSignal(1)
	calls := 0
	var cal *ui.RangeCalendarElement
	tt := tester(t, func() {
		cal = nui.RangeCalendar(nui.App(nui.AppConfig{}), value, func() nui.RangeCalendarOptions {
			return nui.RangeCalendarOptions{Months: months.Get(), OnChange: func(ui.DateRange) { calls++ }}
		})
	}, 800, 330)
	click(t, tt, "February 20, 2024")
	if value.Peek() != initial || calls != 0 {
		t.Fatal("unfinished range published")
	}
	months.Set(2)
	tt.Frame()
	if !cal.Focused() {
		t.Fatal("month count replaced focus")
	}
	tt.Key(0, ui.KeyEscape)
	if value.Peek() != initial || calls != 0 {
		t.Fatal("cancel changed range")
	}
	click(t, tt, "February 20, 2024")
	click(t, tt, "February 16, 2024")
	if value.Peek().Start != civil(16) || value.Peek().End != civil(20) || calls != 1 {
		t.Fatal("reverse range", value.Peek(), calls)
	}
	value.Set(ui.DateRange{})
	tt.Frame()
	if calls != 1 {
		t.Fatal("empty assignment notified")
	}
	clean(t, tt)
}

func TestDatePopupPointerThenKeyboardFocus(t *testing.T) {
	for _, pair := range []bool{false, true} {
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{DisableAnimations: true})
			if pair {
				nui.InputDateRange(th, ui.NewSignal(ui.DateRange{Start: civil(10), End: civil(12)}), nui.InputDateRangeOptions{Label: "When"})
			} else {
				nui.InputDate(th, ui.NewSignal(civil(15)), nui.InputDateOptions{Label: "When"})
			}
		}, 500, 420)
		click(t, tt, "When")
		tt.MoveTo(ui.Point{X: 470, Y: 390})
		pointer := tt.Image()
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyLeft)
		keyboard := tt.Image()
		if bytes.Equal(pointer.Pix, keyboard.Pix) {
			t.Error("date popup did not distinguish pointer and keyboard focus")
		}
		tt.Key(0, ui.KeyEscape)
		if !tt.Focused("When") {
			t.Fatal("calendar did not restore trigger")
		}
		tt.Key(0, ui.KeyDown)
		if !bytes.Equal(keyboard.Pix, tt.Image().Pix) {
			t.Error("keyboard opening lost the calendar outline")
		}
		clean(t, tt)
	}
}

func TestDatePopupNativeLifetimeDisabledAndCallbacks(t *testing.T) {
	value, disabled, variant := ui.NewSignal(civil(15)), ui.NewSignal(false), ui.NewSignal(nui.Outline)
	calls := 0
	var field ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		field = nui.InputDate(th, value, func() nui.InputDateOptions {
			return nui.InputDateOptions{Label: "Due", Disabled: disabled.Get(), Variant: variant.Get(), OnValueChange: func(time.Time) { calls++ }}
		})
	}, 440, 400)
	click(t, tt, "Due")
	if !tt.HasText("February 2024") {
		t.Fatal("popup missing", tt.Texts())
	}
	variant.Set(nui.Soft)
	tt.SetDark(true)
	tt.Frame()
	click(t, tt, "February 20, 2024")
	if value.Peek() != civil(20) || calls != 1 || !field.Focused() || tt.HasText("February 2024") {
		t.Fatal("choice close/focus", value.Peek(), calls, tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	if !tt.HasText("February 2024") {
		t.Fatal("Down did not open")
	}
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("February 2024") {
		t.Fatal("disabled popup still open")
	}
	value.Set(civil(2))
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if calls != 1 || tt.HasText("February 2024") {
		t.Fatal("disabled/app assignment")
	}
	disabled.Set(false)
	tt.Frame()
	click(t, tt, "Due")
	tt.Key(0, ui.KeyEscape)
	if !field.Focused() {
		t.Fatal("escape focus")
	}
	clean(t, tt)
}

func TestDateRangePopupNativeValueAndEmpty(t *testing.T) {
	value, disabled := ui.NewSignal(ui.DateRange{Start: civil(10), End: civil(12)}), ui.NewSignal(false)
	calls := 0
	var reported ui.DateRange
	tt := tester(t, func() {
		nui.InputDateRange(nui.App(nui.AppConfig{DisableAnimations: true}), value, func() nui.InputDateRangeOptions {
			return nui.InputDateRangeOptions{Label: "Stay", Disabled: disabled.Get(), OnValueChange: func(v ui.DateRange) { calls++; reported = v }}
		})
	}, 440, 400)
	click(t, tt, "Stay")
	click(t, tt, "February 18, 2024")
	if calls != 0 {
		t.Fatal("first choice notified")
	}
	click(t, tt, "February 22, 2024")
	if value.Peek().Start != civil(18) || value.Peek().End != civil(22) || calls != 1 || reported != value.Peek() || tt.HasText("February 2024") {
		t.Fatal("range completion", value.Peek(), reported, calls)
	}
	// Repeating the same endpoints still closes the popup and returns focus.
	click(t, tt, "Stay")
	click(t, tt, "February 18, 2024")
	click(t, tt, "February 22, 2024")
	if calls != 1 || value.Peek() != reported || tt.HasText("February 2024") || !tt.Focused("Stay") {
		t.Fatal("choosing the same range", value.Peek(), calls)
	}
	tt.Key(0, ui.KeyDown)
	if !tt.HasText("February 2024") {
		t.Fatal("Down did not open the range")
	}
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("February 2024") {
		t.Fatal("disabled range popup still open")
	}
	disabled.Set(false)
	value.Set(ui.DateRange{})
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RolePopUpButton, "Stay"); !ok || a.Value != "" {
		t.Fatalf("empty prompt exposed as selected dates: %+v", a)
	}
	if !tt.HasText("Choose dates") || calls != 1 {
		t.Fatal("empty range prompt", tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("选择日期") {
		t.Fatal("empty prompt locale", tt.Texts())
	}
	clean(t, tt)
}

func TestTimeNativeEditingSharedValueAndDisabling(t *testing.T) {
	value, disabled, size := ui.NewSignal(civil(15)), ui.NewSignal(false), ui.NewSignal(nui.MD)
	calls := [2]int{}
	var first ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Style(s.Gap(16)).Children(func() {
			first = nui.InputTime(th, value, func() nui.InputTimeOptions {
				return nui.InputTimeOptions{Label: "Alarm", Size: size.Get(), Disabled: disabled.Get(), OnValueChange: func(time.Time) { calls[0]++ }}
			})
			nui.InputTime(th, value, nui.InputTimeOptions{Label: "Other", OnValueChange: func(time.Time) { calls[1]++ }})
		})
	}, 400, 180)
	tt.SetRegion(i18n.Region{Locale: "en-GB", HourCycle: 24})
	if a, ok := tt.AccessNamed("Alarm hours"); ok {
		tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	} else {
		t.Fatal("missing native hour stepper", tt.AccessAll())
	}
	tt.Key(0, ui.KeyUp)
	want := civil(15).Add(time.Hour)
	if value.Peek() != want || calls != [2]int{1, 0} {
		t.Fatal("native time", value.Peek(), calls)
	}
	size.Set(nui.LG)
	tt.SetDark(true)
	tt.Frame()
	if !first.FocusWithin() {
		t.Fatal("time presentation lost focus")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	want = want.Add(-time.Minute)
	if value.Peek() != want || calls != [2]int{2, 0} {
		t.Fatal("time keyboard", value.Peek(), calls)
	}
	value.Set(civil(3))
	tt.Frame()
	if calls != [2]int{2, 0} {
		t.Fatal("external time notified")
	}
	disabled.Set(true)
	tt.Frame()
	if a, ok := tt.AccessNamed("Alarm hours"); !ok || !a.Disabled || a.ReadOnly {
		t.Fatal("native time disabled state", a)
	}
	tt.Key(0, ui.KeyUp)
	if value.Peek() != civil(3) || calls != [2]int{2, 0} {
		t.Fatal("disabled time changed")
	}
	clean(t, tt)
}

// Update docs/compatibility.md, docs/forms-data.md, docs/migration.md and the
// bilingual catalog if native read-only or composition behavior changes.
func TestNativeDateTimeReadOnlyMetadataBoundary(t *testing.T) {
	t.Run("time", func(t *testing.T) {
		value := ui.NewSignal(civil(15))
		calls := 0
		tt := tester(t, func() { ui.TimeInput(value).Label("Time").ReadOnly(true).OnChange(func() { calls++ }) }, 350, 100)
		tt.SetRegion(i18n.Region{Locale: "en-GB", HourCycle: 24})
		click(t, tt, "11")
		tt.Key(0, ui.KeyUp)
		if value.Peek().Hour() != 12 || calls != 1 {
			t.Fatal("native read-only changed; revisit the named docs")
		}
		tt.Compose("九", 1)
		tt.Key(0, ui.KeyEscape)
		if value.Peek().Hour() != 12 || calls != 1 {
			t.Fatal("native composition boundary changed; revisit the named docs")
		}
		clean(t, tt)
	})
	t.Run("calendar", func(t *testing.T) {
		value := ui.NewSignal(civil(15))
		tt := tester(t, func() { ui.Calendar(value).ReadOnly(true) }, 400, 330)
		click(t, tt, "February 20, 2024")
		if value.Peek() != civil(20) {
			t.Fatal("native read-only changed; revisit the named docs")
		}
		clean(t, tt)
	})
}

func TestDateFormBusinessValidationAndDisabledScope(t *testing.T) {
	form := nui.NewFormState()
	value, disabled := ui.NewSignal(civil(15)), ui.NewSignal(false)
	submits := 0
	var field ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Form(th, form, func() nui.FormOptions {
			return nui.FormOptions{Disabled: disabled.Get(), Validate: func(v nui.FormValues) nui.FormErrors {
				if v["date"] < "2024-02-20" {
					return nui.FormErrors{"date": "Choose February 20 or later"}
				}
				return nil
			}, OnSubmit: func(nui.FormValues) { submits++ }}
		}, func(inner nui.Theme) {
			nui.FormField(inner, func() nui.FormFieldOptions {
				return nui.FormFieldOptions{Name: "date", Label: "Booking date", Value: value.Get().Format("2006-01-02")}
			}, func(inner nui.Theme) { field = nui.InputDate(inner, value, nui.InputDateOptions{}) })
			nui.Button(inner, "Submit", nui.ButtonOptions{}).OnClick(form.Submit)
		})
	}, 440, 460)
	click(t, tt, "Submit")
	tt.Frame()
	if submits != 0 || !field.Focused() || !tt.HasText("Choose February 20 or later") {
		t.Fatal("form validation/focus", tt.Texts())
	}
	field.Focus()
	tt.Key(0, ui.KeyDown)
	click(t, tt, "February 22, 2024")
	click(t, tt, "Submit")
	if submits != 1 {
		t.Fatal("valid submit", tt.Texts())
	}
	field.Focus()
	tt.Key(0, ui.KeyDown)
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("February 2024") {
		t.Fatal("form disable did not close calendar")
	}
	clean(t, tt)
}

func TestTimeNativeTouchRegionAndFormFocus(t *testing.T) {
	value := ui.NewSignal(civil(15))
	form := nui.NewFormState()
	calls := 0
	var field ui.Element
	tt := tester(t, func() {
		nui.Form(nui.App(nui.AppConfig{DisableAnimations: true}), form, nui.FormOptions{Validate: func(nui.FormValues) nui.FormErrors { return nui.FormErrors{"time": "Check time"} }}, func(th nui.Theme) {
			nui.FormField(th, func() nui.FormFieldOptions {
				return nui.FormFieldOptions{Name: "time", Label: "Alarm", Value: value.Get().Format("15:04")}
			}, func(th nui.Theme) {
				field = nui.InputTime(th, value, nui.InputTimeOptions{OnValueChange: func(time.Time) { calls++ }})
			})
			nui.Button(th, "Validate", nui.ButtonOptions{}).OnClick(form.Submit)
		})
	}, 420, 220)
	tt.SetRegion(i18n.Region{Locale: "en-GB", HourCycle: 24})
	click(t, tt, "Validate")
	if !field.FocusWithin() {
		t.Fatal("form did not focus native time container")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	if value.Peek().Hour() != 12 || calls != 1 {
		t.Fatal("Tab did not enter native time segment", value.Peek(), calls, tt.AccessAll())
	}
	tt.SetRegion(i18n.Region{Locale: "en-US", HourCycle: 12})
	if !tt.HasText("PM") {
		t.Fatal("hour-cycle change did not show period")
	}
	a, ok := tt.AccessNamed("Alarm hours")
	if !ok {
		t.Fatal("missing hours")
	}
	tt.FingerDown(a.Bounds.Center())
	tt.FingerUp(a.Bounds.Center())
	if active, noIME := tt.TextInputActive(); !active || !noIME {
		t.Fatal("native numeric touch keyboard", active, noIME)
	}
	tt.Type("1045")
	if value.Peek().Hour() != 22 || value.Peek().Minute() != 45 || value.Peek().Second() != 42 {
		t.Fatal("native touch edit", value.Peek())
	}
	before := calls
	value.Set(civil(15))
	tt.Frame()
	tt.SetLocale("zh-Hans")
	if calls != before {
		t.Fatal("app/locale notified")
	}
	clean(t, tt)
}

func TestCalendarNativeAccessAndLocale(t *testing.T) {
	value := ui.NewSignal(civil(15))
	tt := tester(t, func() { nui.Calendar(nui.App(nui.AppConfig{}), value, nui.CalendarOptions{Label: "Booking"}) }, 400, 330)
	click(t, tt, "February 20, 2024")
	a, ok := tt.AccessNamed("February 20, 2024")
	if !ok || !a.Checked || !a.Focused {
		t.Fatal("native chosen date/name/focus", a)
	}
	tt.SetLocale("zh-Hans")
	found := false
	for _, a := range tt.AccessAll() {
		if a.Checked && a.Focused && a.Name != "February 20, 2024" && a.Name != "" {
			found = true
		}
	}
	if !found || value.Peek() != civil(20) {
		t.Fatal("localized native calendar lost state", tt.AccessAll())
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != civil(19) {
		t.Fatal("native RTL date navigation", value.Peek())
	}
	clean(t, tt)
}
