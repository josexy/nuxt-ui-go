//go:build nui_legacy

package nui_test

import (
	"context"
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestCalendarDirectionAndHiddenRange(t *testing.T) {
	selected := nui.DateSelection{Start: nui.Set(nui.Date{Year: 2026, Month: 11, Day: 15})}
	var state nui.CalendarState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Calendar(c, th, &selected, &state, nui.CalendarOptions{Label: "Dates"})
	}, 400, 400)
	tt.SetDirection(ui.RightToLeft)
	click(t, tt, "Dates 2026-11-15")
	tt.Key(0, ui.KeyRight)
	if state.Active.Day != 14 {
		t.Fatalf("RTL right = %v", state.Active)
	}
	tt.Key(0, ui.KeyLeft)
	if state.Active.Day != 15 {
		t.Fatalf("RTL left = %v", state.Active)
	}
	var rangeState nui.DateRangeInputState
	hidden := false
	tt = ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputDateRange(c, th, &selected, &rangeState, nui.InputDateOptions{Label: "Travel", ShowCalendar: true, HideCalendar: hidden})
	}, 600, 500)
	click(t, tt, "Choose Travel")
	if !rangeState.Open {
		t.Fatal("range calendar did not open")
	}
	hidden = true
	tt.Frame()
	if _, found := tt.Find("Choose Travel"); found || rangeState.Open {
		t.Fatal("HideCalendar retained range trigger/panel")
	}
}

func TestTriCheckboxFormFieldActivation(t *testing.T) {
	value := nui.Indeterminate
	changes := 0
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.FormField(c, th, nui.FormFieldOptions{Label: "Permissions", Disabled: disabled}, func(inner nui.Theme) {
			nui.CheckboxTri(c, inner, &value, nui.CheckboxTriOptions{OnStateChange: func(nui.CheckState) { changes++ }})
		})
	}, 300, 180)
	label := bounds(t, tt, "Permissions")
	activate := func() {
		tt.Press(label.X+5, label.Y+8)
		tt.Release(label.X+5, label.Y+8)
		tt.Frame()
	}
	activate()
	if value != nui.Checked || changes != 1 {
		t.Fatalf("mixed label click: value=%v changes=%d", value, changes)
	}
	activate()
	if value != nui.Unchecked || changes != 2 {
		t.Fatal("label cannot toggle checked state")
	}
	disabled = true
	tt.Frame()
	activate()
	if value != nui.Unchecked || changes != 2 {
		t.Fatal("disabled label changed state")
	}
}

func TestPinInputTextNumericAndReadOnly(t *testing.T) {
	value, completed := "", ""
	var state nui.PinState
	numeric, readonly := false, false
	count := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		count = 0
		nui.PinInput(c, th, &value, &state, nui.PinInputOptions{Label: "Code", Numeric: numeric, ReadOnly: readonly, SeparatorEvery: 2, OnComplete: func(v string) { completed = v }, Style: func(part nui.Slot, e ui.Element) {
			if part == nui.Item {
				count++
				e.Label(fmt.Sprintf("Slot %d", count))
			}
		}})
	}, 400, 100)
	if count != 5 {
		t.Fatalf("default length = %d", count)
	}
	click(t, tt, "Slot 1")
	tt.Type("A中😀bcZ")
	if value != "A中😀bc" || completed != value {
		t.Fatalf("text paste and completion = %q / %q", value, completed)
	}
	click(t, tt, "Slot 3")
	tt.Type("X")
	if value != "A中Xbc" {
		t.Fatalf("Unicode slot replacement = %q", value)
	}
	readonly = true
	tt.Frame()
	click(t, tt, "Slot 2")
	tt.Key(0, ui.KeyBackspace)
	if value != "A中Xbc" {
		t.Fatal("readonly PIN changed")
	}
	readonly, numeric, value, completed = false, true, "", ""
	tt.Frame()
	click(t, tt, "Slot 1")
	tt.Type("A12中34😀56")
	if value != "12345" || completed != value {
		t.Fatalf("numeric filtering = %q / %q", value, completed)
	}
}

func TestDateSegmentsTypingNavigationAndDraft(t *testing.T) {
	var value nui.Optional[nui.Date]
	var state nui.DateInputState
	changes, submits := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputDate(c, th, &value, &state, nui.InputDateOptions{Label: "Date", OnValueChange: func(nui.Optional[nui.Date]) { changes++ }, OnSubmit: func(string) { submits++ }})
	}, 400, 150)
	if _, ok := tt.Find("Choose Date"); ok {
		t.Fatal("default date field includes a calendar")
	}
	click(t, tt, "Date month")
	tt.Type("02")
	if !tt.Focused("Date day") || value.Set {
		t.Fatal("month did not advance or incomplete value committed")
	}
	tt.Type("29")
	if !tt.Focused("Date year") {
		t.Fatal("day did not advance")
	}
	for _, digit := range []string{"2", "0", "2", "4"} {
		tt.Type(digit)
	}
	if value.Value != (nui.Date{Year: 2024, Month: 2, Day: 29}) || state.Error != "" || changes != 1 {
		t.Fatalf("leap date: value=%v error=%q changes=%d", value, state.Error, changes)
	}
	tt.Key(0, ui.KeyUp)
	if value.Value != (nui.Date{Year: 2025, Month: 2, Day: 28}) {
		t.Fatalf("year increment did not clamp leap day: %v", value)
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Date day") {
		t.Fatal("left did not move to day")
	}
	tt.Key(0, ui.KeyDelete)
	tt.Key(0, ui.KeyEnter)
	if state.Error == "" || value.Value.Day != 28 || submits != 0 {
		t.Fatal("incomplete date changed committed value or submitted")
	}
	tt.Type("15")
	tt.Key(0, ui.KeyEnter)
	if value.Value.Day != 15 || submits != 1 {
		t.Fatal("completed date did not submit")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if value.Set || state.Text != "" || state.Error != "" {
		t.Fatal("clear all did not unset the date")
	}
}

func TestDateSegmentsLocaleIdentityAndBounds(t *testing.T) {
	value := nui.Set(nui.Date{Year: 2024, Month: 2, Day: 20})
	var state nui.DateInputState
	shown := true
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		if shown {
			nui.InputDate(c.Key("date"), th, &value, &state, nui.InputDateOptions{Label: "Date", Calendar: nui.CalendarOptions{Min: nui.Set(nui.Date{Year: 2024, Month: 2, Day: 10}), Max: nui.Set(nui.Date{Year: 2024, Month: 3, Day: 10})}, OnValueChange: func(nui.Optional[nui.Date]) { changes++ }})
		}
	}, 450, 150)
	if bounds(t, tt, "Date month").X >= bounds(t, tt, "Date year").X {
		t.Fatal("English date order")
	}
	click(t, tt, "Date day")
	tt.Key(0, ui.KeyDelete)
	draft := state.Text
	tt.SetLocale("zh-Hans")
	if !tt.Focused("Date 日") || bounds(t, tt, "Date 年").X >= bounds(t, tt, "Date 月").X || state.Text != draft || changes != 0 {
		t.Fatal("locale change lost focus, order, draft, or fired callback")
	}
	shown = false
	tt.Frame()
	tt.Frame()
	shown = true
	tt.Frame()
	if state.Text != draft {
		t.Fatal("unmount lost draft")
	}
	click(t, tt, "Date 日")
	tt.SetClipboard("2024-04-01")
	tt.Key(ui.Ctrl, ui.KeyV)
	if value.Value.Month != 2 || state.Error == "" || changes != 0 {
		t.Fatal("out-of-bounds paste committed")
	}
	tt.SetClipboard("2024/3/5")
	tt.Key(ui.Ctrl, ui.KeyV)
	if value.Value.Month != 3 || value.Value.Day != 5 || changes != 1 {
		t.Fatalf("localized paste: %v changes=%d", value, changes)
	}
	value = nui.Set(nui.Date{Year: 2024, Month: 2, Day: 12})
	tt.Frame()
	if state.Text != "2024-02-12" || changes != 1 || !tt.Focused("Date 日") {
		t.Fatal("controlled update lost focus or emitted change")
	}
}

func TestTimeSegmentsHourCycleAndHiddenSeconds(t *testing.T) {
	value := nui.Set(nui.ClockTime{Hour: 23, Minute: 59, Second: 42})
	var state nui.TimeInputState
	twelve, seconds := true, true
	changes := 0
	step := nui.TimeStep{}
	precision := nui.TimeGranularityDefault
	snap := false
	var minimum nui.Optional[nui.ClockTime]
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputTime(c, th, &value, &state, nui.InputTimeOptions{Label: "Time", TwelveHour: nui.Set(twelve), Seconds: seconds, Granularity: precision, Step: step, StepSnapping: snap, Min: minimum, OnValueChange: func(nui.Optional[nui.ClockTime]) { changes++ }})
	}, 450, 150)
	click(t, tt, "Time AM/PM")
	tt.Type("a")
	if value.Value.Hour != 11 || changes != 1 {
		t.Fatal("AM change")
	}
	tt.Key(0, ui.KeyUp)
	if value.Value.Hour != 23 {
		t.Fatal("period increment")
	}
	twelve = false
	tt.Frame()
	if !tt.Focused("Time hour") || value.Value.Hour != 23 || changes != 2 {
		t.Fatal("hidden period lost focus or changed value")
	}
	click(t, tt, "Time second")
	seconds = false
	tt.Frame()
	if !tt.Focused("Time minute") || value.Value.Second != 42 {
		t.Fatal("hidden second lost focus or value")
	}
	tt.Key(0, ui.KeyUp)
	if value.Value.Minute != 0 || value.Value.Second != 42 {
		t.Fatal("minute wrap or hidden seconds")
	}
	tt.SetRegion(i18n.Region{Locale: "en-GB"})
	tt.Frame()
	if state.Text != "23:00" {
		t.Fatalf("24-hour text %q", state.Text)
	}
	tt.SetClipboard("06:45")
	tt.Key(ui.Ctrl, ui.KeyV)
	if value.Value != (nui.ClockTime{Hour: 6, Minute: 45, Second: 42}) {
		t.Fatalf("paste lost hidden seconds: %v", value)
	}
	value = nui.Set(nui.ClockTime{Hour: 11, Minute: 55, Second: 42})
	twelve, snap, step.Minute = true, true, 5
	tt.Frame()
	click(t, tt, "Time hour")
	tt.Key(0, ui.KeyUp)
	if value.Value.Hour != 12 {
		t.Fatal("hour increment did not cross noon")
	}
	click(t, tt, "Time minute")
	tt.Key(0, ui.KeyUp)
	if value.Value.Minute != 0 || value.Value.Hour != 12 {
		t.Fatal("minute step did not wrap without carrying")
	}
	tt.Type("08")
	tt.Frame()
	if value.Value.Minute != 10 || value.Value.Second != 42 {
		t.Fatalf("blur snapping: %v", value)
	}
	click(t, tt, "Time minute")
	before := changes
	precision = nui.TimeHour
	tt.Frame()
	if !tt.Focused("Time hour") || changes != before || value.Value.Minute != 10 {
		t.Fatal("hour precision lost focus or changed hidden minutes")
	}
	tt.SetClipboard("03 PM")
	tt.Key(ui.Ctrl, ui.KeyV)
	if value.Value != (nui.ClockTime{Hour: 15, Minute: 10, Second: 42}) {
		t.Fatalf("hour-only paste: %v", value)
	}
	minimum = nui.Set(nui.ClockTime{Hour: 16})
	tt.Frame()
	if state.Error == "" {
		t.Fatal("new bound did not invalidate existing value")
	}
	before = changes
	tt.SetClipboard("02 PM")
	tt.Key(ui.Ctrl, ui.KeyV)
	if changes != before || value.Value.Hour != 15 || state.Error == "" {
		t.Fatal("out-of-range time committed")
	}
	minimum = nui.Optional[nui.ClockTime]{}
	value = nui.Set(nui.ClockTime{Hour: 17, Minute: 12, Second: 42})
	tt.Frame()
	if state.Error != "" || changes != before {
		t.Fatal("controlled time update notified or retained error")
	}
}

func TestSegmentsReplaceAllAndFormFormatting(t *testing.T) {
	value := nui.Set(nui.ClockTime{Hour: 13, Minute: 30, Second: 42})
	var state nui.TimeInputState
	var form nui.FormState
	twelve, seconds := false, false
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Form(c, th, &form, nui.FormOptions{LoadingAuto: nui.Set(false)}, func(ft nui.Theme) {
			nui.FormField(c, ft, nui.FormFieldOptions{Name: "time", Label: "Time", Value: value.Value.String()}, func(it nui.Theme) {
				nui.InputTime(c, it, &value, &state, nui.InputTimeOptions{Label: "Time", TwelveHour: nui.Set(twelve), Seconds: seconds, OnValueChange: func(nui.Optional[nui.ClockTime]) { changes++ }})
			})
		})
	}, 450, 160)
	form.BeginAsync()
	twelve, seconds = true, true
	tt.Frame()
	if form.Field("time").Dirty || !form.Submitting || changes != 0 {
		t.Fatal("display options acted as an edit")
	}
	twelve, seconds = false, false
	tt.Frame()
	click(t, tt, "Time minute")
	tt.Key(ui.Ctrl, ui.KeyA)
	if !tt.Focused("Time hour") {
		t.Fatal("select all did not return to the first segment")
	}
	for _, digit := range []string{"0", "6", "4", "5"} {
		tt.Type(digit)
	}
	if value.Value != (nui.ClockTime{Hour: 6, Minute: 45, Second: 42}) || state.Error != "" {
		t.Fatalf("replacement %v %q", value, state.Error)
	}
	form.BeginAsync()
	tt.SetLocale("zh-Hans")
	if !form.Submitting {
		t.Fatal("locale canceled form work")
	}
	seconds = true
	tt.Frame()
	if !form.Submitting {
		t.Fatal("revealing retained seconds canceled form work")
	}
}

func TestSegmentNavigationDoesNotBlurFormField(t *testing.T) {
	var form nui.FormState
	var state nui.DateInputState
	var value nui.Optional[nui.Date]
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.Form(c, th, &form, nui.FormOptions{}, func(ft nui.Theme) {
				nui.FormField(c, ft, nui.FormFieldOptions{Name: "date", Label: "Date"}, func(it nui.Theme) { nui.InputDate(c, it, &value, &state, nui.InputDateOptions{Label: "Date"}) })
			})
			nui.Button(c, th, "Outside", nui.ButtonOptions{})
		})
	}, 400, 180)
	click(t, tt, "Date month")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Date day") || form.Field("date").Touched {
		t.Fatal("segment navigation marked field touched")
	}
	click(t, tt, "Outside")
	if !form.Field("date").Touched {
		t.Fatal("leaving composite field did not mark it touched")
	}
}

func TestSegmentsScopedRTLNavigation(t *testing.T) {
	var state nui.DateInputState
	value := nui.Set(nui.Date{Year: 2024, Month: 2, Day: 20})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Direction(ui.RightToLeft).Children(func() { nui.InputDate(c, th, &value, &state, nui.InputDateOptions{Label: "Date"}) })
	}, 400, 140)
	if bounds(t, tt, "Date month").X <= bounds(t, tt, "Date day").X {
		t.Fatal("scoped RTL did not reverse layout")
	}
	click(t, tt, "Date month")
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Date day") {
		t.Fatal("left did not follow scoped RTL")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Date month") {
		t.Fatal("right did not follow scoped RTL")
	}
}

func TestSegmentFieldGroupAndErrorFocus(t *testing.T) {
	var form nui.FormState
	var state nui.DateRangeInputState
	var value nui.DateSelection
	var first ui.Handle
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Form(c, th, &form, nui.FormOptions{}, func(ft nui.Theme) {
			nui.FormField(c, ft, nui.FormFieldOptions{Name: "range", Label: "Period"}, func(it nui.Theme) {
				nui.FieldGroup(c, it, nui.FieldGroupOptions{}, []nui.FieldGroupItem{
					{ID: "range", Build: func(c *ui.Context, gt nui.Theme) ui.Element {
						return nui.InputDateRange(c, gt, &value, &state, nui.InputDateOptions{Label: "Period", Style: func(root, editor, leading, trailing ui.Element) { editor.Bind(&first) }})
					}},
					{ID: "next", Build: func(c *ui.Context, gt nui.Theme) ui.Element { return nui.Button(c, gt, "Next", nui.ButtonOptions{}) }},
				})
			})
		})
	}, 600, 160)
	click(t, tt, "Period end day")
	tt.Type("1")
	if form.Validate(nil) {
		t.Fatal("partial range passed validation")
	}
	form.Field("range").Handle.Focus()
	tt.Frame()
	if !tt.Focused("Period start month") {
		t.Fatal("form error did not focus first segment")
	}
	first.Focus()
	tt.Frame()
	if !tt.Focused("Period start month") {
		t.Fatal("Style editor handle is not a segment")
	}
	click(t, tt, "Period end year")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("Tab did not leave the range for its group sibling")
	}
}

func TestSegmentsReadOnlyDisabledAndRangeNavigation(t *testing.T) {
	value := nui.DateSelection{Start: nui.Set(nui.Date{Year: 2024, Month: 2, Day: 10}), End: nui.Set(nui.Date{Year: 2024, Month: 2, Day: 20})}
	var state nui.DateRangeInputState
	readonly, disabled := false, false
	changes := 0
	rangeChanges, clears := 0, 0
	var maximum nui.Optional[nui.Date]
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.FormField(c, th, nui.FormFieldOptions{Label: "Range", Disabled: disabled}, func(ft nui.Theme) {
			nui.InputDateRange(c, ft, &value, &state, nui.InputDateOptions{Label: "Range", ReadOnly: readonly, Clearable: true, OnClear: func() { clears++ }, OnRangeChange: func(nui.DateSelection) { rangeChanges++ }, Calendar: nui.CalendarOptions{Max: maximum, OnChange: func(nui.DateSelection) { changes++ }}})
		})
	}, 500, 180)
	click(t, tt, "Range start year")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Range end month") {
		t.Fatal("range navigation stopped between endpoints")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Range start year") {
		t.Fatal("reverse Tab did not cross endpoints")
	}
	readonly = true
	tt.Frame()
	before := value
	tt.Key(0, ui.KeyUp)
	tt.Type("2025")
	tt.SetClipboard("2024-03-01")
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Key(0, ui.KeyDelete)
	if value != before || changes != 0 {
		t.Fatal("read-only changed value")
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Range start month")
	tt.Type("3")
	if value != before || tt.Focused("Range start month") {
		t.Fatal("inherited disabled allowed input")
	}
	disabled, readonly = false, false
	tt.Frame()
	click(t, tt, "Range start month")
	tt.SetClipboard("2024-03-01")
	tt.Key(ui.Ctrl, ui.KeyV)
	if value.End.Set || changes != 1 {
		t.Fatal("start edit did not invalidate earlier end exactly once")
	}
	click(t, tt, "Range end month")
	tt.SetClipboard("2024-02-15")
	tt.Key(ui.Ctrl, ui.KeyV)
	if value.End.Set || state.End.Error == "" || changes != 1 {
		t.Fatal("reverse range committed")
	}
	value = nui.DateSelection{Start: nui.Set(nui.Date{Year: 2024, Month: 2, Day: 10}), End: nui.Set(nui.Date{Year: 2024, Month: 2, Day: 20})}
	tt.Frame()
	click(t, tt, "Clear Range")
	if value.Start.Set || value.End.Set || changes != 2 || rangeChanges != 2 || clears != 1 {
		t.Fatalf("range clear was not atomic: %v %d %d %d", value, changes, rangeChanges, clears)
	}
	maximum = nui.Set(nui.Date{Year: 2024, Month: 2, Day: 29})
	value = nui.DateSelection{Start: nui.Set(nui.Date{Year: 2025, Month: 1, Day: 1})}
	tt.Frame()
	if state.Start.Error == "" || changes != 2 {
		t.Fatal("external out-of-bounds start was not reported quietly")
	}
}

func TestSegmentVisualArtifacts(t *testing.T) {
	dir := os.Getenv("NUI_ARTIFACTS")
	if dir == "" {
		t.Skip("NUI_ARTIFACTS not set")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		var date nui.DateInputState
		var clock nui.TimeInputState
		var interval nui.DateRangeInputState
		value := nui.Set(nui.Date{Year: 2024, Month: 2, Day: 29})
		tm := nui.Set(nui.ClockTime{Hour: 13, Minute: 5, Second: 42})
		rangeValue := nui.DateSelection{Start: value, End: nui.Set(nui.Date{Year: 2024, Month: 3, Day: 15})}
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.Light()
			if dark {
				th = nui.Dark()
			}
			nui.Window(c, th)
			ui.Column(c).Padding(24).Gap(18).Children(func() {
				nui.InputDate(c, th, &value, &date, nui.InputDateOptions{Label: "Date", ShowCalendar: true})
				nui.InputTime(c, th, &tm, &clock, nui.InputTimeOptions{Label: "Time", Seconds: true, TwelveHour: nui.Set(true)})
				nui.InputDateRange(c, th, &rangeValue, &interval, nui.InputDateOptions{Label: "Range"})
			})
		}, 540, 230)
		click(t, tt, "Date day")
		name := "segments-light.png"
		if dark {
			name = "segments-dark.png"
		}
		file, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			t.Fatal(err, closeErr)
		}
	}
}

func TestNumberIntermediateAndBounds(t *testing.T) {
	var value nui.Optional[float64]
	var s nui.NumberState
	changes := 0
	readOnly := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputNumber(c, th, &value, &s, nui.InputNumberOptions{Label: "Amount", ReadOnly: readOnly, Min: nui.Set(-10.0), Max: nui.Set(10.0), Step: .25, OnValueChange: func(nui.Optional[float64]) { changes++ }}).Width(320)
	}, 400, 180)
	click(t, tt, "Amount")
	tt.Type("-")
	if value.Set || s.Text != "-" {
		t.Fatalf("incomplete edit %v %q", value, s.Text)
	}
	tt.Type("2.5")
	if !value.Set || value.Value != -2.5 {
		t.Fatalf("number %v", value)
	}
	click(t, tt, "Increase Amount")
	if value.Value != -2.25 || !tt.Focused("Amount") {
		t.Fatalf("step %v", value)
	}
	click(t, tt, "Amount")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("99")
	if value.Value != -2.25 || s.Text != "99" {
		t.Fatal("out of range committed")
	}
	tt.Key(0, ui.KeyEnter)
	if s.Text != "-2.25" {
		t.Fatal("commit did not restore")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if value.Set {
		t.Fatal("empty value")
	}
	readOnly = true
	tt.Frame()
	before := changes
	click(t, tt, "Increase Amount")
	tt.Type("4")
	if changes != before || value.Set {
		t.Fatal("read-only changed")
	}
	for _, text := range []string{"NaN", "Inf", "1e999", "11", "0x1p2", "1_000"} {
		if _, ok := nui.ParseNumber(text, nui.InputNumberOptions{Max: nui.Set(10.0)}); ok {
			t.Fatalf("accepted %s", text)
		}
	}
}

func TestTagsPinRatingTriAndRange(t *testing.T) {
	tags := []string{"Go"}
	var ts nui.TagsState
	pin := ""
	var ps nui.PinState
	complete := 0
	rating := 0
	tri := nui.Indeterminate
	lo, hi := 20.0, 70.0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(12).Gap(12).Children(func() {
			nui.InputTags(c, th, &tags, &ts, nui.InputTagsOptions{Label: "Tags", AddOnPaste: nui.Set(true), MaxTags: 4})
			nui.PinInput(c, th, &pin, &ps, nui.PinInputOptions{Numeric: true, Label: "Code", Length: 4, OnComplete: func(string) { complete++ }})
			nui.InputRating(c, th, &rating, nui.InputRatingOptions{Label: "Rating"})
			nui.CheckboxTri(c, th, &tri, nui.CheckboxTriOptions{Label: "All members"})
			nui.RangeSlider(c, th, &lo, &hi, nui.RangeSliderOptions{Label: "Budget", Min: 0, Max: 100, Step: 5})
		})
	}, 500, 600)
	click(t, tt, "Tags")
	tt.SetClipboard("Go, Vue, 原生")
	tt.Command("paste")
	if !slices.Equal(tags, []string{"Go", "Vue", "原生"}) {
		t.Fatalf("tags %v", tags)
	}
	tt.Key(0, ui.KeyBackspace)
	if len(tags) != 3 {
		t.Fatal("first backspace must select the last tag")
	}
	tt.Key(0, ui.KeyBackspace)
	if len(tags) != 2 {
		t.Fatal("empty backspace")
	}
	click(t, tt, "Remove Vue")
	if len(tags) != 1 {
		t.Fatal("remove tag")
	}
	clickOver(t, tt, "Code") // the slots take the press for the named editor
	tt.SetClipboard("12a345")
	tt.Command("paste")
	tt.Frame()
	if pin != "1234" || complete != 1 {
		t.Fatalf("PIN %q complete=%d", pin, complete)
	}
	tt.Key(0, ui.KeyBackspace)
	if pin != "123" {
		t.Fatalf("backspace PIN %q", pin)
	}
	clickOver(t, tt, "Rating") // the star at the group's center takes the press
	tt.Key(0, ui.KeyEnd)
	if rating != 5 {
		t.Fatalf("rating %d", rating)
	}
	tt.Key(0, ui.KeyLeft)
	if rating != 4 {
		t.Fatal("rating keyboard")
	}
	click(t, tt, "All members")
	if tri != nui.Checked {
		t.Fatalf("tri %v", tri)
	}
	tt.Key(0, ui.KeySpace)
	if tri != nui.Unchecked {
		t.Fatal("tri toggle")
	}
	if lo > hi || lo < 0 || hi > 100 {
		t.Fatal("range bounds")
	}
}

func TestFormRegistrationHiddenFieldsAndStaleValidation(t *testing.T) {
	var state nui.FormState
	name, email := "", ""
	hide := false
	submitted := 0
	disabled, async, globalError := false, false, false
	errorEvents := 0
	var pending nui.FormTicket
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Form(c, th, &state, nui.FormOptions{Disabled: disabled, Validate: func(v nui.FormValues) nui.FormErrors {
			e := nui.FormErrors{}
			if globalError {
				e[""] = "Workspace is unavailable"
			}
			if v["name"] == "" {
				e["name"] = "Required"
			}
			if email, ok := v["email"]; ok && email == v["name"] {
				e["email"] = "Must differ"
			}
			return e
		}, OnError: func(nui.FormErrors) { errorEvents++ }, OnSubmit: func(nui.FormValues) {
			submitted++
			state.Submit() // A callback cannot recursively queue another submit.
			if async {
				pending = state.BeginAsync()
			}
		}}, func(inner nui.Theme) {
			nui.FormField(c.Key("name"), inner, nui.FormFieldOptions{Name: "name", Value: name, Label: "Name"}, func(ft nui.Theme) { nui.Input(c, ft, &name, nui.InputOptions{Label: "Name input"}) })
			if !hide {
				nui.FormField(c.Key("email"), inner, nui.FormFieldOptions{Name: "email", Value: email, Label: "Email"}, func(ft nui.Theme) { nui.Input(c, ft, &email, nui.InputOptions{}) })
			}
			nui.Button(c, inner, "Submit", nui.ButtonOptions{}).OnClick(state.Submit)
		})
	}, 500, 400)
	click(t, tt, "Submit")
	if submitted != 0 || !tt.Focused("Name input") {
		t.Fatal("first invalid focus")
	}
	tt.Type("Alice")
	tt.Frame()
	if !state.Field("name").Dirty {
		t.Fatal("dirty")
	}
	click(t, tt, "Submit")
	if submitted != 1 {
		t.Fatal("valid submit")
	}
	old := state.BeginAsync()
	name = "Bob"
	tt.Frame()
	if state.CompleteAsync(old, nui.FormErrors{"name": "Old result"}) {
		t.Fatal("stale validation accepted")
	}
	current := state.BeginAsync()
	state.Cancel()
	if state.CompleteAsync(current, nil) {
		t.Fatal("cancelled submit accepted")
	}
	hide = true
	tt.Frame()
	if _, ok := state.Values()["email"]; ok {
		t.Fatal("hidden value submitted")
	}
	hide = false
	tt.Frame()
	if !state.Field("email").Visible {
		t.Fatal("reappearing field")
	}
	async = true
	state.Submit()
	tt.Frame()
	state.Submit()
	tt.Frame()
	if submitted != 2 || !state.Submitting || state.Values()["name"] != "Bob" {
		t.Fatal("pending submission repeated or loading removed its values")
	}
	click(t, tt, "Name input")
	tt.Type("blocked")
	if name != "Bob" || !state.CompleteAsync(pending, nil) {
		t.Fatal("loading allowed editing or invalidated its own ticket")
	}
	tt.Frame()
	if state.Field("name").Dirty {
		t.Fatal("successful async submit did not clear dirty state")
	}
	disabled = true
	state.Submit()
	tt.Frame()
	disabled = false
	tt.Frame()
	if submitted != 2 {
		t.Fatal("disabled submit was replayed after enabling")
	}
	globalError = true
	state.Submit()
	tt.Frame()
	if submitted != 2 || errorEvents != 2 || state.Errors()[""] != "Workspace is unavailable" {
		t.Fatal("form-wide validation error did not block submit and report once")
	}
	errors := state.Errors()
	errors[""] = "modified copy"
	if state.Errors()[""] != "Workspace is unavailable" {
		t.Fatal("error snapshot changed the form")
	}
	state.SetErrors(nui.FormErrors{"name": "Server error", "": "Form error"})
	state.ClearErrors("name")
	if state.Errors()["name"] != "" || state.Errors()[""] != "Form error" {
		t.Fatal("clearing one field changed unrelated errors")
	}
	name = "Restored"
	state.Reset()
	tt.Frame()
	if state.Field("name").Dirty || len(state.Errors()) != 0 {
		t.Fatal("reset used the previous build's value as its baseline")
	}
}

func TestCalendarCivilBoundariesAndTime(t *testing.T) {
	d := nui.Date{Year: 2024, Month: time.January, Day: 31}
	if got := d.AddMonths(1); got.Day != 29 || got.Month != time.February {
		t.Fatal(got)
	}
	if (nui.Date{Year: 2023, Month: time.February, Day: 29}).Valid() {
		t.Fatal("non leap date")
	}
	if got := d.AddMonths(12); got.Year != 2025 || got.Day != 31 {
		t.Fatal(got)
	}
	o := nui.CalendarOptions{Range: true}
	first, _ := nui.SelectDate(nui.DateSelection{}, nui.Date{Year: 2024, Month: 2, Day: 29}, o)
	if first.End.Set {
		t.Fatal("unfinished range")
	}
	v, ok := nui.SelectDate(first, nui.Date{Year: 2024, Month: 2, Day: 20}, o)
	if !ok || v.Start.Value.Day != 20 || v.End.Value.Day != 29 {
		t.Fatal(v)
	}
	o.IsDateDisabled = func(d nui.Date) bool { return d.Day == 25 }
	if _, ok := nui.SelectDate(first, nui.Date{Year: 2024, Month: 2, Day: 20}, o); ok {
		t.Fatal("disabled interior")
	}
	o.IsDateUnavailable, o.IsDateDisabled = o.IsDateDisabled, nil
	if _, ok := nui.SelectDate(first, nui.Date{Year: 2024, Month: 2, Day: 20}, o); ok {
		t.Fatal("unavailable interior accepted without opt-in")
	}
	o.AllowNonContiguousRanges = true
	if _, ok := nui.SelectDate(first, nui.Date{Year: 2024, Month: 2, Day: 20}, o); !ok {
		t.Fatal("noncontiguous range rejected")
	}
	o.ReadOnly = true
	if _, ok := nui.SelectDate(first, nui.Date{Year: 2024, Month: 2, Day: 20}, o); ok {
		t.Fatal("read-only selection accepted")
	}
	for _, text := range []string{"12:00 AM", "12:00 PM", "01:15 PM"} {
		v, ok := nui.ParseClockTime(text, true, false)
		if !ok || !v.Value.Valid() {
			t.Fatal(text)
		}
	}
	var value nui.DateSelection
	var state nui.CalendarState
	state.Month = nui.Date{Year: 2024, Month: 2, Day: 1}
	state.Active = state.Month
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Calendar(c, th, &value, &state, nui.CalendarOptions{Label: "Calendar", Range: true, Today: nui.Set(state.Month)})
	}, 400, 420)
	click(t, tt, "Calendar 2024-02-29")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if value.End.Value != (nui.Date{Year: 2024, Month: 3, Day: 1}) {
		t.Fatalf("month boundary %v", value)
	}
}

func TestDateTimeEditorsPreserveValues(t *testing.T) {
	date := nui.Set(nui.Date{Year: 2024, Month: 2, Day: 29})
	var ds nui.DateInputState
	tm := nui.Set(nui.ClockTime{Hour: 13, Minute: 15, Second: 30})
	var ts nui.TimeInputState
	twelve := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Gap(12).Children(func() {
			nui.InputDate(c, th, &date, &ds, nui.InputDateOptions{Label: "Date"})
			nui.InputTime(c, th, &tm, &ts, nui.InputTimeOptions{Label: "Time", TwelveHour: nui.Set(twelve)})
		})
	}, 420, 300)
	click(t, tt, "Date")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("2023-02-29")
	if date.Value.Year != 2024 || ds.Error == "" {
		t.Fatal("invalid date accepted")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("2024-03-01")
	if date.Value.Day != 1 || ds.Error != "" {
		t.Fatal("valid date rejected")
	}
	twelve = true
	tt.Frame()
	if ts.Text != "01:15 PM" || tm.Value.Second != 30 {
		t.Fatalf("time format %s %v", ts.Text, tm)
	}
	click(t, tt, "Time")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("12:00 AM")
	if tm.Value.Hour != 0 || tm.Value.Second != 30 {
		t.Fatal("12-hour conversion")
	}
}

func TestInvalidEditorBlocksFormAndCancelsTicket(t *testing.T) {
	value := nui.Set(2.0)
	var ns nui.NumberState
	var form nui.FormState
	submitted := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Form(c, th, &form, nui.FormOptions{LoadingAuto: nui.Set(false), OnSubmit: func(nui.FormValues) { submitted++ }}, func(ft nui.Theme) {
			nui.FormField(c, ft, nui.FormFieldOptions{Name: "amount", Value: fmt.Sprint(value), Label: "Amount"}, func(it nui.Theme) {
				nui.InputNumber(c, it, &value, &ns, nui.InputNumberOptions{Label: "Budget input", Min: nui.Set(0.0), Max: nui.Set(10.0)})
			})
			nui.Button(c, ft, "Submit amount", nui.ButtonOptions{}).OnClick(form.Submit)
		})
	}, 420, 220)
	ticket := form.BeginAsync()
	click(t, tt, "Budget input")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("-")
	tt.Frame()
	if form.CompleteAsync(ticket, nil) {
		t.Fatal("invalid edit did not cancel result")
	}
	click(t, tt, "Submit amount")
	if submitted != 0 || !tt.Focused("Budget input") {
		t.Fatal("invalid text submitted or lost first-error focus")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("3")
	tt.Key(0, ui.KeyUp)
	if value.Value != 4 {
		t.Fatalf("keyboard number step: %v", value)
	}
	click(t, tt, "Submit amount")
	if submitted != 1 {
		t.Fatal("valid number not submitted")
	}
}

func TestRangeKeyboardEndpoints(t *testing.T) {
	low, high := 20.0, 70.0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.RangeSlider(c, th, &low, &high, nui.RangeSliderOptions{Label: "Range", Max: 100, Step: 5}).Width(240)
	}, 320, 120)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if low != 25 {
		t.Fatalf("minimum %g", low)
	}
	tt.Key(0, ui.KeyEnd)
	if low != 25 || high != 100 || !tt.Focused("Range maximum") {
		t.Fatal("End must move the last thumb to maximum")
	}
	tt.Key(0, ui.KeyHome)
	if low != 0 || high != 100 || !tt.Focused("Range minimum") {
		t.Fatal("Home must move the first thumb to minimum")
	}
}

func TestTicketsBelongToTheirState(t *testing.T) {
	var a, b nui.FormState
	ta := a.BeginAsync()
	b.BeginAsync()
	if b.CompleteAsync(ta, nil) {
		t.Fatal("foreign form ticket")
	}
	var x, y nui.QueryState[int]
	_, tx := x.Start(context.Background(), "a")
	y.Start(context.Background(), "a")
	defer x.Cancel()
	defer y.Cancel()
	if y.Complete(tx, []int{1}, nil) {
		t.Fatal("foreign search ticket")
	}
}

func TestColorRepresentationsPreserveOtherChannels(t *testing.T) {
	value := ui.Hex("#22c55e")
	var state nui.ColorPickerState
	var form nui.FormState
	shown, disabled := true, false
	direction := ui.LeftToRight
	changes := 0
	last := value
	size := nui.MD
	throttle := nui.Set(time.Duration(0))
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		if shown {
			ui.Column(c).Direction(direction).Children(func() {
				nui.Form(c, th, &form, nui.FormOptions{LoadingAuto: nui.Set(false)}, func(ft nui.Theme) {
					nui.FormField(c, ft, nui.FormFieldOptions{Name: "color", Label: "Stored color", Value: fmt.Sprint(value), Disabled: disabled}, func(it nui.Theme) {
						nui.ColorPicker(c, it, &value, &state, nui.ColorPickerOptions{Label: "Color", Size: size, Throttle: throttle, OnChange: func(v ui.Color) { changes++; last = v }})
					})
				})
			})
		}
	}, 400, 650)
	tt.Frame()
	if form.Field("color").Dirty {
		t.Fatal("RGBA editors made the untouched color field dirty")
	}
	click(t, tt, "Hex")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#11223344")
	tt.Frame()
	if value != (ui.Color{R: 17, G: 34, B: 51, A: 68}) {
		t.Fatalf("HEX %v", value)
	}
	click(t, tt, "Color R")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("100")
	if value != (ui.Color{R: 100, G: 34, B: 51, A: 68}) {
		t.Fatalf("RGB %v", value)
	}
	click(t, tt, "Opacity")
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if value != (ui.Color{R: 100, G: 34, B: 51, A: 255}) {
		t.Fatalf("alpha %v", value)
	}
	before := changes
	click(t, tt, "Color R")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Type("100")
	if changes != before {
		t.Fatal("restoring the same channel emitted a color change")
	}
	for i, current := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		size = current
		tt.Frame()
		if got := bounds(t, tt, "Color").W; got != float32(152+i*8) {
			t.Fatalf("picker size %v: %v", size, got)
		}
	}
	if !tt.Focused("Color R") || changes != before {
		t.Fatal("resizing changed focus or notified")
	}
	throttle = nui.Set(100 * time.Millisecond)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	if value.R != 102 || changes != before+1 {
		t.Fatalf("immediate model / throttled notification: %v %d", value, changes-before)
	}
	tt.Advance(100 * time.Millisecond)
	if changes != before+2 || last.R != 102 {
		t.Fatal("throttle lost its trailing value")
	}
	tt.Key(0, ui.KeyUp)
	value = ui.RGB(10, 20, 30)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if changes != before+2 || value != ui.RGB(10, 20, 30) {
		t.Fatal("external update replayed pending user value")
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	disabled = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if changes != before+3 || value.R != 12 {
		t.Fatalf("disabled picker: changes=%d want=%d color=%v", changes, before+3, value)
	}
	disabled = false
	tt.Frame()
	click(t, tt, "Color R")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	shown = false
	tt.Frame()
	shown = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if changes != before+4 || value.R != 14 {
		t.Fatal("remount replayed a stale notification")
	}
	original := ui.Oklch(.6, .4, 30)
	value = original
	tt.Frame()
	click(t, tt, "Color G")
	tt.Key(0, ui.KeyUp)
	if value != (ui.Color{R: original.R, G: original.G + 1, B: original.B, A: original.A}) {
		t.Fatal("channel edit retained stale wide-gamut data")
	}
	direction = ui.RightToLeft
	value = ui.RGBA(10, 20, 30, .5)
	tt.Frame()
	r := bounds(t, tt, "Opacity")
	tt.ClickAt(r.X+r.W*.25, r.Y+r.H/2)
	if value.A >= 100 {
		t.Fatalf("RTL opacity input disagrees with its painted track: %d", value.A)
	}
	alpha := value.A
	tt.Key(0, ui.KeyRight)
	if value.A <= alpha || bounds(t, tt, "R").X <= bounds(t, tt, "Color R").X {
		t.Fatal("color axis or RTL form direction is incorrect")
	}
}

func TestDateRangeInputSynchronizesEndpoints(t *testing.T) {
	value := nui.DateSelection{Start: nui.Set(nui.Date{Year: 2024, Month: 2, Day: 20}), End: nui.Set(nui.Date{Year: 2024, Month: 2, Day: 29})}
	var state nui.DateRangeInputState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputDateRange(c, th, &value, &state, nui.InputDateOptions{Label: "Period", ShowCalendar: true})
	}, 600, 500)
	// "Period start" names the group of segments; a press reaches one of them.
	click(t, tt, "Period start day")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("2024-03-01")
	if value.End.Set {
		t.Fatal("end before new start survived")
	}
	click(t, tt, "Choose Period")
	click(t, tt, "Period calendar 2024-03-10")
	if value.End.Value.Day != 10 || state.Open {
		t.Fatal("range popup did not complete")
	}
	if state.End.Text != "2024-03-10" {
		t.Fatalf("end text %q", state.End.Text)
	}
}

func TestFormVisibilityMembershipRejectsBalancedChanges(t *testing.T) {
	var form nui.FormState
	first, second := "same", "same"
	name, disabled := "one", false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{DisableAnimations: true})
		nui.Form(c.Key("form"), th, &form, nui.FormOptions{LoadingAuto: nui.Set(false)}, func(inner nui.Theme) {
			nui.FormField(c.Key("fixed"), inner, nui.FormFieldOptions{Name: "fixed", Value: first}, func(t nui.Theme) { nui.Input(c, t, &first, nui.InputOptions{}) })
			nui.FormField(c.Key(name), inner, nui.FormFieldOptions{Name: name, Value: second, Disabled: disabled}, func(t nui.Theme) { nui.Input(c, t, &second, nui.InputOptions{}) })
		})
	}, 400, 260)
	ticket := form.BeginAsync()
	tt.Frame()
	if !form.CompleteAsync(ticket, nil) {
		t.Fatal("unchanged visibility invalidated a ticket")
	}
	ticket = form.BeginAsync()
	name = "two"
	tt.Frame()
	if form.CompleteAsync(ticket, nil) || form.Field("one").Visible || !form.Field("two").Visible || form.Field("one").Value != second {
		t.Fatal("equal-count visibility replacement accepted a stale ticket or lost the retained value")
	}
	ticket = form.BeginAsync()
	disabled = true
	tt.Frame()
	if form.CompleteAsync(ticket, nil) || len(form.Values()) != 1 {
		t.Fatal("disabled membership accepted a stale ticket")
	}
	disabled, name = false, "one"
	tt.Frame()
	if !form.Field("one").Visible || form.Field("one").Value != second {
		t.Fatal("reappearing field lost retained state")
	}
}

func TestInputTagsReadOnlyDraft(t *testing.T) {
	tags := []string{"Go"}
	s := nui.TagsState{Query: "draft"}
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputTags(c, th, &tags, &s, nui.InputTagsOptions{
			Label: "Tags", ReadOnly: true,
			OnTagsChange: func([]string) { changes++ },
		})
	}, 400, 160)
	click(t, tt, "Tags")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !slices.Equal(tags, []string{"Go"}) || s.Query != "draft" || changes != 0 {
		t.Fatalf("read-only Enter changed tags or draft: tags=%v query=%q changes=%d", tags, s.Query, changes)
	}
}

func TestInputTagsErrorUsesOuterBorder(t *testing.T) {
	tags := []string{"Go"}
	state := nui.TagsState{Query: "Draft"}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(24).Children(func() {
			nui.InputTags(c, th, &tags, &state, nui.InputTagsOptions{
				Label: "Editor", ErrorMessage: "Check tags", Style: func(root, editor, leading, trailing ui.Element) {
					root.Label("Field")
				}})
		})
	}, 420, 200)
	click(t, tt, "Editor")
	if p := fieldPixels(t, tt, "Editor")[0]; int(p.R) > 2*int(p.G) && int(p.R) > 2*int(p.B) {
		t.Fatal("tag editor drew a second error border")
	}
	if fieldPixels(t, tt, "Field")[0] == tt.Image().RGBAAt(0, 0) {
		t.Fatal("outer error border missing")
	}
}

func TestAddTagsLargeBatchPreservesOrderAndExistingDuplicates(t *testing.T) {
	previous := []string{"existing", "existing"}
	var batch strings.Builder
	want := slices.Clone(previous)
	for i := range 10000 {
		value := fmt.Sprintf("tag-%d", i)
		batch.WriteString(" " + value + "," + value + ", existing,")
		want = append(want, value)
	}
	if got := nui.AddTags(previous, batch.String(), ",", 0); !slices.Equal(got, want) {
		t.Fatal("batch deduplication changed order or existing duplicate occurrences")
	}
	if got := nui.AddTags(previous, batch.String(), ",", 7); !slices.Equal(got, want[:7]) {
		t.Fatal("batch limit changed accepted order")
	}
	if !slices.Equal(previous, []string{"existing", "existing"}) {
		t.Fatal("batch addition mutated the caller's slice")
	}
}

func TestPinInputClickSelectsVisibleDigit(t *testing.T) {
	for _, mask := range []bool{false, true} {
		for slot := range 6 {
			t.Run(fmt.Sprintf("mask=%v/slot=%d", mask, slot+1), func(t *testing.T) {
				value := "123456"
				var state nui.PinState
				changes := 0
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					// Non-default spacing and font size must not affect hit mapping.
					th.TextScale, th.Density = 1.5, 1.25
					ui.Column(c).Children(func() {
						index := 0
						nui.PinInput(c, th, &value, &state, nui.PinInputOptions{Numeric: true, Length: 6,
							Label: "Code", Mask: mask, OnChange: func(string) { changes++ },
							Style: func(part nui.Slot, e ui.Element) {
								if part == nui.Item {
									index++
									e.Label(fmt.Sprintf("Digit %d", index))
								}
							},
						})
						nui.Button(c, th, "Next", nui.ButtonOptions{})
					})
				}, 500, 160)
				click(t, tt, fmt.Sprintf("Digit %d", slot+1))
				if !tt.Focused("Code") || changes != 0 {
					t.Fatal("click should focus the editor without changing its value")
				}
				tt.Frame()
				tt.Key(0, ui.KeyBackspace)
				if want := "123456"[:slot] + "123456"[slot+1:]; value != want {
					t.Fatalf("Backspace = %q, want %q", value, want)
				}
				tt.Command("undo")
				if value != "123456" {
					t.Fatalf("undo = %q", value)
				}
				click(t, tt, fmt.Sprintf("Digit %d", slot+1))
				tt.Type("9")
				if want := "123456"[:slot] + "9" + "123456"[slot+1:]; value != want {
					t.Fatalf("replacement = %q, want %q", value, want)
				}
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Next") {
					t.Fatal("PIN slots must not add tab stops")
				}
			})
		}
	}
}

func TestPinInputEmptySlotsDisabledAndRemount(t *testing.T) {
	value := "12"
	var state nui.PinState
	disabled, shown := false, true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Disabled(disabled).Children(func() {
			if shown {
				index := 0
				nui.PinInput(c.Key("pin"), th, &value, &state, nui.PinInputOptions{Numeric: true, Length: 6,
					Label: "Code", Style: func(part nui.Slot, e ui.Element) {
						if part == nui.Item {
							index++
							e.Label(fmt.Sprintf("Digit %d", index))
						}
					},
				})
			}
		})
	}, 400, 120)
	click(t, tt, "Digit 6")
	tt.SetClipboard("3456")
	tt.Command("paste")
	if value != "123456" {
		t.Fatalf("empty slot paste = %q", value)
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Digit 2")
	tt.Key(0, ui.KeyBackspace)
	if value != "123456" {
		t.Fatal("inherited disabled state allowed editing")
	}
	shown = false
	tt.Frame()
	tt.Frame()
	shown, disabled = true, false
	tt.Frame()
	click(t, tt, "Digit 2")
	tt.Type("9")
	if value != "193456" {
		t.Fatalf("remounted replacement = %q", value)
	}
}

func TestCalendarExternalSelectionAndBrowsing(t *testing.T) {
	date := func(y int, m time.Month, d int) nui.Date { return nui.Date{Year: y, Month: m, Day: d} }
	value := nui.DateSelection{Start: nui.Set(date(2026, 11, 15))}
	var state nui.CalendarState
	changes := 0
	monthChanges := 0
	options := nui.CalendarOptions{Label: "Date", Range: true, OnChange: func(nui.DateSelection) { changes++ }, OnMonthChange: func(nui.Date) { monthChanges++ }}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Calendar(c, th, &value, &state, options)
	}, 400, 400)
	value.Start = nui.Set(date(2027, 2, 10))
	tt.Frame()
	if !tt.HasText("February 2027") || state.Active != value.Start.Value || changes != 0 {
		t.Fatalf("external date did not synchronize silently: %+v, changes=%d", state, changes)
	}
	click(t, tt, "Next month")
	tt.Frame()
	if !tt.HasText("March 2027") || value.Start.Value != date(2027, 2, 10) || changes != 0 {
		t.Fatal("browsing should persist without changing the selected date")
	}
	value.End = nui.Set(date(2027, 4, 20))
	tt.Frame()
	if !tt.HasText("April 2027") || state.Active != value.End.Value || changes != 0 {
		t.Fatal("external range endpoint did not synchronize silently")
	}
	value = nui.DateSelection{}
	tt.Frame()
	if !tt.HasText("April 2027") {
		t.Fatal("clearing the selection should preserve the browsed month")
	}
	value.Start = nui.Set(date(2027, 2, 10))
	tt.Frame()
	click(t, tt, "Next month")
	click(t, tt, "Date 2027-03-15")
	tt.Frame()
	if !tt.HasText("March 2027") || state.Active != date(2027, 3, 15) || value.End.Value != state.Active || changes != 1 {
		t.Fatal("completing a range jumped back to its start")
	}
	// Start another range, then complete it in reverse chronological order.
	click(t, tt, "Date 2027-03-20")
	click(t, tt, "Previous month")
	click(t, tt, "Date 2027-02-12")
	tt.Frame()
	if !tt.HasText("February 2027") || state.Active != date(2027, 2, 12) || value.Start.Value != state.Active {
		t.Fatal("reverse range selection moved the cursor away from the clicked date")
	}
	options.Range, options.WeekStart = false, time.Monday
	options.Min, options.Max = nui.Set(date(2027, 2, 10)), nui.Set(date(2027, 2, 28))
	options.IsDateDisabled = func(d nui.Date) bool { return d.Day == 22 }
	value = nui.DateSelection{Start: nui.Set(date(2027, 2, 15))}
	tt.Frame()
	before := changes
	click(t, tt, "Date 2027-02-15")
	if value.Start.Set || changes != before+1 {
		t.Fatal("same date did not deselect once")
	}
	click(t, tt, "Date 2027-02-15")
	options.PreventDeselect = true
	tt.Frame()
	click(t, tt, "Date 2027-02-15")
	if !value.Start.Set || changes != before+2 {
		t.Fatal("prevented deselection notified a model change")
	}
	tt.Key(0, ui.KeyEnd)
	if state.Active != date(2027, 2, 21) {
		t.Fatalf("End did not reach the end of the week: %v", state.Active)
	}
	tt.Key(0, ui.KeyRight)
	if state.Active != date(2027, 2, 23) {
		t.Fatalf("arrow did not skip disabled date: %v", state.Active)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	if state.Active != date(2027, 2, 28) {
		t.Fatal("arrow crossed maximum date")
	}
	options.Min, options.Max = nui.Set(date(2026, 1, 1)), nui.Set(date(2028, 12, 31))
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyPageUp)
	if state.Active != date(2026, 2, 28) {
		t.Fatalf("Shift+PageUp did not page by year: %v", state.Active)
	}
	beforeMonths := monthChanges
	state.Month = date(2028, 6, 15)
	options.ReadOnly = true
	tt.Frame()
	if state.Month != date(2028, 6, 1) || state.Active != state.Month || monthChanges != beforeMonths {
		t.Fatal("controlled month was not normalized silently")
	}
	before = changes
	click(t, tt, "Date 2028-06-15")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyRight)
	if changes != before || state.Active != date(2028, 6, 16) {
		t.Fatal("read-only must navigate without selecting")
	}
	click(t, tt, "Next month")
	if state.Month != date(2028, 7, 1) || monthChanges != beforeMonths+1 {
		t.Fatal("read-only month navigation failed")
	}
	options.NumberOfMonths, options.PagedNavigation = 2, true
	tt.Frame()
	if !tt.HasText("Date 2028-08-15") {
		t.Fatal("second calendar month is missing")
	}
	click(t, tt, "Next month")
	if state.Month != date(2028, 9, 1) {
		t.Fatalf("paged month navigation: %v", state.Month)
	}
	options.NumberOfMonths, options.ReadOnly = 1, false
	options.Min = nui.Set(date(2023, 1, 1))
	state.Month = date(2024, 2, 1)
	tt.Frame()
	before = changes
	previousValue := value
	click(t, tt, "February 2024")
	if state.View != nui.CalendarMonthView {
		t.Fatal("heading did not open month view")
	}
	click(t, tt, "Date Mar 2024")
	if state.View != nui.CalendarDayView || state.Month != date(2024, 3, 1) {
		t.Fatal("month view did not navigate back to days")
	}
	click(t, tt, "March 2024")
	click(t, tt, "2024")
	if state.View != nui.CalendarYearView {
		t.Fatal("heading did not open year view")
	}
	click(t, tt, "Date 2025")
	click(t, tt, "Date Feb 2025")
	if state.View != nui.CalendarDayView || state.Month != date(2025, 2, 1) || value != previousValue || changes != before {
		t.Fatal("view navigation committed a date")
	}
}

func TestInputRatingKeyboardDirection(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			value := 3
			readOnly, disabled := false, false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				nui.InputRating(c, th, &value, nui.InputRatingOptions{Label: "Rating", ReadOnly: readOnly, Disabled: disabled, OnChange: func(int) { changes++ }})
			}, 400, 100)
			tt.SetDirection(direction)
			tt.Key(0, ui.KeyTab)
			increase, decrease := ui.KeyRight, ui.KeyLeft
			if direction == ui.RightToLeft {
				increase, decrease = decrease, increase
			}
			for _, step := range []struct {
				key  ui.Key
				want int
			}{{increase, 4}, {decrease, 3}, {ui.KeyUp, 3}, {ui.KeyDown, 3}, {ui.KeyHome, 1}, {decrease, 1}, {ui.KeyEnd, 5}, {increase, 5}} {
				tt.Key(0, step.key)
				if value != step.want {
					t.Fatalf("key %v: value=%d, want=%d", step.key, value, step.want)
				}
			}
			// The arrows stop at the first and last star without wrapping, as Nuxt's.
			if changes != 4 {
				t.Fatalf("change callbacks=%d, want 4", changes)
			}
			readOnly = true
			tt.Frame()
			tt.Key(0, decrease)
			readOnly, disabled = false, true
			tt.Frame()
			tt.Key(0, decrease)
			if value != 5 || changes != 4 {
				t.Fatal("read-only or disabled rating changed")
			}
		})
	}
}

func TestInputNumberOrientationGeometry(t *testing.T) {
	for _, orientation := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
		for _, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
			for _, rtl := range []bool{false, true} {
				t.Run(fmt.Sprintf("orientation=%d/size=%d/rtl=%v", orientation, size, rtl), func(t *testing.T) {
					value := nui.Set(125.0)
					var state nui.NumberState
					text := "125"
					tt := ui.NewTester(func(c *ui.Context) {
						th := nui.App(c, nui.AppConfig{})
						ui.Column(c).Padding(20).Gap(20).Children(func() {
							nui.InputNumber(c.Key("number"), th, &value, &state, nui.InputNumberOptions{Label: "Amount", Size: size, Orientation: orientation}).Width(320).Label("Number shell")
							nui.Input(c.Key("reference"), th, &text, nui.InputOptions{Label: "Reference", Size: size}).Width(320).Label("Reference shell")
						})
					}, 420, 260)
					if rtl {
						tt.SetDirection(ui.RightToLeft)
					}
					for _, textScale := range []float32{1, 1.5} {
						tt.SetPreferences(ui.Preferences{TextScale: textScale})
						r, editor := bounds(t, tt, "Number shell"), bounds(t, tt, "Amount")
						minus, plus := bounds(t, tt, "Decrease Amount"), bounds(t, tt, "Increase Amount")
						if r.H != bounds(t, tt, "Reference shell").H {
							t.Fatalf("step controls inflated input height: %v", r)
						}
						for _, button := range []ui.Rect{minus, plus} {
							if button.X < r.X || button.X+button.W > r.X+r.W || button.Y < r.Y || button.Y+button.H > r.Y+r.H || button.W <= 0 || button.H <= 0 {
								t.Fatalf("button outside shell: button=%v shell=%v", button, r)
							}
						}
						if orientation == nui.Horizontal {
							left, right := minus, plus
							if rtl {
								left, right = plus, minus
							}
							if left.X+left.W > editor.X+.1 || right.X < editor.X+editor.W-.1 || minus.Y != plus.Y || minus.H != plus.H {
								t.Fatalf("horizontal buttons must flank editor: %v %v %v", left, editor, right)
							}
							if math.Abs(float64(editor.X+editor.W/2-r.X-r.W/2)) > 1 {
								t.Fatal("horizontal editor is not centered")
							}
						} else {
							if plus.X != minus.X || plus.W != minus.W || plus.Y+plus.H > minus.Y+.1 || math.Abs(float64(minus.Y-plus.Y-plus.H)) > 1 {
								t.Fatalf("vertical controls must be stacked without overlap: up=%v down=%v", plus, minus)
							}
							if (!rtl && plus.X < editor.X+editor.W-.1) || (rtl && plus.X+plus.W > editor.X+.1) {
								t.Fatal("vertical controls overlap the editor")
							}
						}
					}
				})
			}
		}
	}
}

func TestInputNumberOrientationKeepsEditorAndButtons(t *testing.T) {
	orientation := nui.Horizontal
	value := nui.Set(12.5)
	var state nui.NumberState
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(24).Children(func() {
			nui.InputNumber(c, th, &value, &state, nui.InputNumberOptions{Label: "Amount", Orientation: orientation, Step: .5, FocusOnChange: nui.Set(false), OnValueChange: func(nui.Optional[float64]) { changes++ }}).Width(320)
		})
	}, 400, 160)
	click(t, tt, "Amount")
	tt.Key(ui.Ctrl, ui.KeyA)
	for _, direction := range []nui.Orientation{nui.Vertical, nui.Horizontal, nui.Vertical} {
		orientation = direction
		tt.Frame()
		tt.Command("copy")
		if !tt.Focused("Amount") || tt.Clipboard() != "12.5" || state.Text != "12.5" || changes != 0 {
			t.Fatal("switching orientation changed focus, selection, draft or value")
		}
	}
	tt.Type("-")
	orientation = nui.Horizontal
	tt.Frame()
	if !tt.Focused("Amount") || state.Text != "-" || value.Value != 12.5 || changes != 0 || state.Error == "" {
		t.Fatal("switching orientation discarded an invalid draft")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if state.Text != "12.5" {
		t.Fatal("orientation change reset the editor's undo history")
	}
	click(t, tt, "Increase Amount")
	if !tt.Focused("Increase Amount") || value.Value != 13 || changes != 1 {
		t.Fatal("horizontal increase button did not activate once")
	}
	orientation = nui.Vertical
	tt.Frame()
	if !tt.Focused("Increase Amount") {
		t.Fatal("orientation change replaced the focused button")
	}
	tt.Key(0, ui.KeySpace)
	if value.Value != 13.5 || changes != 2 {
		t.Fatal("focused button lost keyboard activation")
	}
	tt.SetLocale("zh-Hans")
	click(t, tt, "减少Amount")
	if value.Value != 13 || changes != 3 {
		t.Fatal("vertical decrease button did not activate once after locale switch")
	}
}

func TestInputNumberOrientationDisabledBoundsAndKeyboard(t *testing.T) {
	for _, orientation := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
		t.Run(fmt.Sprint(orientation), func(t *testing.T) {
			var value nui.Optional[float64]
			var state nui.NumberState
			readOnly, disabled, ancestorDisabled := false, false, false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				ui.Column(c).Padding(20).Disabled(ancestorDisabled).Children(func() {
					nui.InputNumber(c, th, &value, &state, nui.InputNumberOptions{Label: "Amount", ReadOnly: readOnly, Disabled: disabled, Orientation: orientation, Min: nui.Set(0.0), Max: nui.Set(1.0), Step: .5, OnValueChange: func(nui.Optional[float64]) { changes++ }}).Width(320)
				})
			}, 400, 180)
			click(t, tt, "Increase Amount")
			click(t, tt, "Increase Amount")
			click(t, tt, "Increase Amount")
			click(t, tt, "Increase Amount")
			if value.Value != 1 || changes != 3 {
				t.Fatal("upper-bound button changed value or emitted a duplicate callback")
			}
			click(t, tt, "Decrease Amount")
			click(t, tt, "Decrease Amount")
			click(t, tt, "Decrease Amount")
			if value.Value != 0 || changes != 5 {
				t.Fatal("lower-bound button changed value or emitted a duplicate callback")
			}
			click(t, tt, "Amount")
			tt.Key(0, ui.KeyUp)
			tt.Key(0, ui.KeyDown)
			if value.Value != 0 || changes != 7 {
				t.Fatal("editor's arrow keys changed with orientation")
			}
			for mode := range 3 {
				readOnly, disabled, ancestorDisabled = mode == 0, mode == 1, mode == 2
				tt.Frame()
				click(t, tt, "Increase Amount")
				click(t, tt, "Amount")
				tt.Key(0, ui.KeyUp)
				tt.Type("9")
				if value.Value != 0 || state.Text != "0" || changes != 7 {
					t.Fatalf("mode %d allowed editing", mode)
				}
			}
		})
	}
}

func TestInputNumberStepPrecisionAndPendingPress(t *testing.T) {
	for _, sample := range []struct {
		name    string
		value   nui.Optional[float64]
		options nui.InputNumberOptions
		key     ui.Key
		want    float64
	}{
		{"empty", nui.Optional[float64]{}, nui.InputNumberOptions{Min: nui.Set(5.0), Step: 2}, ui.KeyUp, 5},
		{"starting", nui.Optional[float64]{}, nui.InputNumberOptions{StartingValue: nui.Set(40.0), Step: 3}, ui.KeyDown, 40},
		{"off-grid up", nui.Set(18.98), nui.InputNumberOptions{}, ui.KeyUp, 19},
		{"off-grid down", nui.Set(18.98), nui.InputNumberOptions{}, ui.KeyDown, 18},
		{"page", nui.Set(18.98), nui.InputNumberOptions{}, ui.KeyPageUp, 28},
		{"tiny step", nui.Set(1e-13), nui.InputNumberOptions{Step: 1e-13}, ui.KeyUp, 2e-13},
		{"large decimal", nui.Set(9000.1), nui.InputNumberOptions{Step: .1}, ui.KeyUp, 9000.2},
		{"decimal maximum", nui.Set(.2), nui.InputNumberOptions{Min: nui.Set(.1), Max: nui.Set(.3), Step: .1}, ui.KeyUp, .3},
		{"off-grid maximum", nui.Set(9.0), nui.InputNumberOptions{Max: nui.Set(9.5)}, ui.KeyUp, 9},
		{"free step", nui.Set(1.4), nui.InputNumberOptions{StepSnapping: nui.Set(false)}, ui.KeyUp, 2.4},
		{"out-of-range direction", nui.Set(20.0), nui.InputNumberOptions{Max: nui.Set(10.0), AllowInvalid: true}, ui.KeyUp, 20},
	} {
		t.Run(sample.name, func(t *testing.T) {
			value, state := sample.value, &nui.NumberState{}
			calls := 0
			sample.options.Label = "Precision"
			sample.options.OnValueChange = func(nui.Optional[float64]) { calls++ }
			tt := ui.NewTester(func(c *ui.Context) { nui.InputNumber(c, nui.App(c, nui.AppConfig{}), &value, state, sample.options) }, 360, 100)
			click(t, tt, "Precision")
			tt.Key(0, sample.key)
			wantCalls := 1
			if sample.value == nui.Set(sample.want) {
				wantCalls = 0
			}
			if value != nui.Set(sample.want) || state.Text != strconv.FormatFloat(sample.want, 'f', -1, 64) || calls != wantCalls {
				t.Fatalf("value=%v text=%q calls=%d", value, state.Text, calls)
			}
		})
	}
	value, state := nui.Set(5.0), &nui.NumberState{}
	disabled, shown, mounted := false, true, true
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			nui.InputNumber(c, nui.App(c, nui.AppConfig{}), &value, state, nui.InputNumberOptions{Label: "Repeat", Increment: nui.Set(shown), IncrementDisabled: disabled, OnValueChange: func(nui.Optional[float64]) { calls++ }}).Width(300)
		}
	}, 360, 100)
	r := bounds(t, tt, "Increase Repeat")
	tt.Press(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(400 * time.Millisecond)
	tt.Advance(60 * time.Millisecond)
	tt.Release(r.X+r.W/2, r.Y+r.H/2)
	if value.Value != 8 || calls != 3 || !tt.Focused("Repeat") {
		t.Fatal("press repeat, release count or editor focus")
	}
	tt.Press(r.X+r.W/2, r.Y+r.H/2)
	disabled = true
	tt.Frame()
	tt.Advance(time.Second)
	tt.Release(r.X+r.W/2, r.Y+r.H/2)
	if value.Value != 9 || calls != 4 {
		t.Fatal("disabled hold kept repeating")
	}
	shown = false
	tt.Frame()
	if _, ok := tt.Find("Increase Repeat"); ok {
		t.Fatal("hidden increment still present")
	}
	editor := bounds(t, tt, "Repeat")
	tt.Scroll(editor.X+5, editor.Y+5, 0, 20)
	if value.Value != 10 || calls != 5 {
		t.Fatal("focused wheel did not step once")
	}
	mounted = false
	tt.Frame()
	tt.Advance(time.Second)
	if calls != 5 {
		t.Fatal("unmounted number continued its work")
	}
}

func TestInputNumberOrientationAccessories(t *testing.T) {
	value := nui.Set(5.0)
	var state nui.NumberState
	orientation := nui.Horizontal
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.InputNumber(c, th, &value, &state, nui.InputNumberOptions{Label: "Amount", Leading: lucide.Search(), Trailing: lucide.Check(), Clearable: true, Style: func(root, editor, leading, trailing ui.Element) {
				leading.Label("Leading icon")
				trailing.Label("Trailing icon")
			}, Orientation: orientation}).Width(340)
		})
	}, 400, 160)
	for _, direction := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
		orientation = direction
		tt.Frame()
		for _, part := range []string{"Amount", "Leading icon", "Trailing icon", "Clear Amount"} {
			r := bounds(t, tt, part)
			for _, action := range []string{"Decrease Amount", "Increase Amount"} {
				b := bounds(t, tt, action)
				if r.X < b.X+b.W && b.X < r.X+r.W && r.Y < b.Y+b.H && b.Y < r.Y+r.H {
					t.Fatalf("%s overlaps %s in orientation %d", part, action, orientation)
				}
			}
		}
	}
	click(t, tt, "Clear Amount")
	if value.Set || state.Text != "" || !tt.Focused("Amount") {
		t.Fatal("clear accessory lost its behavior")
	}
}

func TestInputNumberOrientationVisuals(t *testing.T) {
	dir := os.Getenv("NUI_ARTIFACTS")
	if dir == "" {
		t.Skip("NUI_ARTIFACTS not set")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		values := [5][2]nui.Optional[float64]{}
		states := [5][2]nui.NumberState{}
		for i := range values {
			values[i] = [2]nui.Optional[float64]{nui.Set(5.0), nui.Set(5.0)}
		}
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.Light()
			if dark {
				th = nui.Dark()
			}
			nui.Window(c, th)
			ui.Column(c).Padding(24).Gap(16).Children(func() {
				ui.Text(c, "InputNumber · horizontal / vertical").FontSize(20)
				for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
					ui.Row(c.Key(i)).Gap(20).AlignItems(ui.Center).Children(func() {
						ui.Text(c, []string{"XS", "SM", "MD", "LG", "XL"}[i]).Width(24)
						for j, orientation := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
							nui.InputNumber(c.Key(j), th, &values[i][j], &states[i][j], nui.InputNumberOptions{Label: fmt.Sprintf("Number %d %d", i, j), Size: size, Orientation: orientation}).Width(280)
						}
					})
				}
			})
		}, 720, 380)
		f, err := os.Create(filepath.Join(dir, fmt.Sprintf("input-number-orientation-dark-%v.png", dark)))
		if err != nil {
			t.Fatal(err)
		}
		encodeErr := png.Encode(f, tt.Image())
		closeErr := f.Close()
		if encodeErr != nil || closeErr != nil {
			t.Fatalf("save orientation image: encode=%v close=%v", encodeErr, closeErr)
		}
	}
}

func TestInputTimeFollowsLocaleHourCycle(t *testing.T) {
	clock := nui.Set(nui.ClockTime{Hour: 13, Minute: 5})
	var s nui.TimeInputState
	var twelve nui.Optional[bool]
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputTime(c, th, &clock, &s, nui.InputTimeOptions{Label: "Time", TwelveHour: twelve})
	}, 400, 120)
	tt.SetLocale("en")
	if s.Text != "01:05 PM" {
		t.Fatalf("en: %q, want 12-hour", s.Text)
	}
	tt.SetLocale("zh-Hans")
	if s.Text != "13:05" {
		t.Fatalf("zh-Hans: %q, want 24-hour", s.Text)
	}
	// The user's regional formats win over the language's default.
	tt.SetRegion(i18n.Region{Locale: "en-US", HourCycle: 12})
	tt.Frame()
	if s.Text != "01:05 PM" {
		t.Fatalf("zh-Hans with 12-hour regional formats: %q", s.Text)
	}
	twelve = nui.Set(false)
	tt.Frame()
	if s.Text != "13:05" {
		t.Fatalf("explicit 24-hour: %q", s.Text)
	}
}

func TestInputTagsSplitOnCommasOnly(t *testing.T) {
	var tags []string
	var s nui.TagsState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputTags(c, th, &tags, &s, nui.InputTagsOptions{Label: "Tags"})
	}, 400, 200)
	click(t, tt, "Tags")
	tt.Type("a;b,")
	if !slices.Equal(tags, []string{"a;b"}) {
		t.Fatalf("tags %q; want a comma to end the tag, keeping the semicolon", tags)
	}
}

func TestRangeSliderBindsFormField(t *testing.T) {
	low, high := 20.0, 80.0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(16).Gap(12).Children(func() {
			nui.Button(c, th, "Before", nui.ButtonOptions{})
			nui.FormField(c, th, nui.FormFieldOptions{Label: "Price", Error: "Too wide"}, func(th nui.Theme) {
				nui.RangeSlider(c, th, &low, &high, nui.RangeSliderOptions{}).Width(240)
			})
		})
	}, 400, 200)
	click(t, tt, "Before")
	label := bounds(t, tt, "Price")
	tt.ClickAt(label.X+8, label.Y+6)
	if !tt.Focused("minimum") {
		t.Fatalf("FormField label did not focus the first thumb; texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	if low != 21 || high != 80 {
		t.Fatalf("keyboard after label focus moved the range to %v-%v", low, high)
	}
}

func TestPinInputShowsFormFieldError(t *testing.T) {
	pin := ""
	var s nui.PinState
	blue := ui.RGB(0, 0, 255)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(16).Children(func() {
			// Recolor the error text so that only error-colored slots can match.
			nui.FormField(c, th, nui.FormFieldOptions{Label: "Code", Error: "Wrong code", UI: nui.Styles{nui.ErrorSlot: {Foreground: nui.Set(blue)}}}, func(th nui.Theme) {
				nui.PinInput(c, th, &pin, &s, nui.PinInputOptions{Length: 4})
			})
		})
	}, 300, 160)
	if countColor(tt.Image(), ui.Rect{W: 300, H: 160}, rgba(nui.Light().Error)) == 0 {
		t.Fatal("PIN slots in an invalid FormField kept their normal border")
	}
}

// InputRating behavior aligned with Nuxt UI v4.12 (Reka UI 2.11 Rating).

// labelStars names each star "Star i" for lookups; the counter restarts every build.
func labelStars() func(nui.Slot, ui.Element) {
	star := 0
	return func(slot nui.Slot, e ui.Element) {
		switch slot {
		case nui.Root:
			star = 0
		case nui.Item:
			star++
			e.Label(fmt.Sprintf("Star %d", star))
		}
	}
}

func TestInputRatingRestoringMotionKeepsCurrentScale(t *testing.T) {
	value, reduce := 0, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = reduce
		ui.Column(c).Padding(20).Children(func() {
			nui.InputRating(c, th, &value, nui.InputRatingOptions{Label: "Stars", Style: labelStars()})
		})
	}, 300, 100)
	star := bounds(t, tt, "Star 1")
	reduce = true
	tt.Frame()
	tt.Move(star.X+star.W/2, star.Y+star.H/2)
	before := bounds(t, tt, "Star 1")
	if before.W <= star.W {
		t.Fatal("reduced motion lost the hover scale")
	}
	reduce = false
	tt.Frame()
	if after := bounds(t, tt, "Star 1"); after.W != before.W {
		t.Fatalf("restoring motion reverted the hovered star: %+v -> %+v", before, after)
	}
}

func TestInputRatingKeyboardMatchesNuxt(t *testing.T) {
	for _, tc := range []struct {
		name                string
		start               int
		clearable, readOnly bool
		keys                []ui.Key
		want, changes       int
	}{
		{"right from empty rates one", 0, false, false, []ui.Key{ui.KeyRight}, 1, 1},
		{"left from empty stays empty", 0, false, false, []ui.Key{ui.KeyLeft}, 0, 0},
		{"left at one stops", 1, false, false, []ui.Key{ui.KeyLeft}, 1, 0},
		{"right at max stops", 5, false, false, []ui.Key{ui.KeyRight}, 5, 0},
		{"space rates an empty rating one", 0, false, false, []ui.Key{ui.KeySpace}, 1, 1},
		{"space keeps the rating without clearable", 3, false, false, []ui.Key{ui.KeySpace}, 3, 0},
		{"space clears the current star", 3, true, false, []ui.Key{ui.KeySpace}, 0, 1},
		// Nuxt's focus stays on the cleared star; Go's current star of an
		// empty rating is the first, so Space then rates it 1.
		{"space after clearing rates one", 3, true, false, []ui.Key{ui.KeySpace, ui.KeySpace}, 1, 2},
		{"enter does nothing", 3, true, false, []ui.Key{ui.KeyEnter}, 3, 0},
		{"read-only ignores space", 3, true, true, []ui.Key{ui.KeySpace}, 3, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, changes := tc.start, 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				ui.Column(c).Padding(10).Children(func() {
					nui.Button(c, th, "Before", nui.ButtonOptions{})
					nui.InputRating(c, th, &value, nui.InputRatingOptions{Label: "Stars", Clearable: tc.clearable, ReadOnly: tc.readOnly, OnChange: func(int) { changes++ }})
				})
			}, 300, 120)
			click(t, tt, "Before")
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Stars") {
				t.Fatal("the rating did not take focus")
			}
			for _, k := range tc.keys {
				tt.Key(0, k)
			}
			if value != tc.want || changes != tc.changes {
				t.Fatalf("value=%d changes=%d, want %d and %d", value, changes, tc.want, tc.changes)
			}
		})
	}
}

func TestInputRatingRingsCurrentStarAndHugsStars(t *testing.T) {
	value := 3
	var orientation nui.Orientation
	var tone nui.Color
	var parts nui.Styles
	highContrast := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.HighContrast = highContrast
		ui.Column(c).Padding(20).Gap(10).Children(func() {
			nui.Button(c, th, "Before", nui.ButtonOptions{})
			nui.InputRating(c, th, &value, nui.InputRatingOptions{Label: "Stars", Orientation: orientation, Color: tone, UI: parts, Style: labelStars()})
		})
	}, 300, 260)
	// Five 20 DIP stars 2 apart, instead of the column's 260 DIP width.
	if r := bounds(t, tt, "Stars"); r.W != 108 || r.H != 20 {
		t.Fatalf("horizontal rating %v, want 108x20", r)
	}
	click(t, tt, "Before")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	ring := func(label string) bool {
		r := bounds(t, tt, label)
		c := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)-2)
		return c != white
	}
	if !ring("Star 3") || ring("Star 1") || ring("Star 5") {
		t.Fatal("the focus ring is not on the current star alone")
	}
	root := bounds(t, tt, "Stars")
	if c := tt.Image().RGBAAt(int(root.X+root.W)+3, int(root.Y+root.H/2)); c != white {
		t.Fatalf("a ring is still drawn around the whole rating: %v", c)
	}
	value = 0
	tt.Frame()
	if !ring("Star 1") || ring("Star 3") {
		t.Fatal("an empty rating should ring its first star")
	}
	orientation = nui.Vertical
	tt.Frame()
	if r := bounds(t, tt, "Stars"); r.W != 20 || r.H != 108 {
		t.Fatalf("vertical rating %v, want 20x108", r)
	}
	orientation, tone, highContrast, value = nui.Horizontal, nui.Neutral, true, 3
	tt.Frame()
	star := bounds(t, tt, "Star 3")
	if got := tt.Image().RGBAAt(int(star.X+star.W/2), int(star.Y)-2); got != rgba(nui.Light().InvertedBackground) {
		t.Fatalf("neutral focus ring = %v, want inverted background", got)
	}
	red, blue := ui.RGB(255, 0, 0), ui.RGB(0, 0, 255)
	parts = nui.Styles{nui.Indicator: {Foreground: nui.Set(red)}, nui.EmptyIconSlot: {Foreground: nui.Set(blue)}}
	tt.Frame()
	if countColor(tt.Image(), bounds(t, tt, "Star 3"), rgba(red)) == 0 || countColor(tt.Image(), bounds(t, tt, "Star 5"), rgba(blue)) == 0 {
		t.Fatal("rating layers ignored their foreground styles")
	}
	parts[nui.IconSlot] = nui.PartStyle{Foreground: nui.Set(blue)}
	tt.Frame()
	if countColor(tt.Image(), bounds(t, tt, "Star 3"), rgba(red)) != 0 {
		t.Fatal("icon foreground did not override the filled layer")
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Key(0, ui.KeyLeft)
	if value != 4 {
		t.Fatal("RTL left arrow did not increase the rating")
	}
	tt.Key(0, ui.KeyRight)
	if value != 3 {
		t.Fatal("RTL right arrow did not decrease the rating")
	}
}

func TestInputRatingHoverPreview(t *testing.T) {
	value := 3
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			// A 10 DIP gap leaves room between the stars for the pointer.
			nui.InputRating(c, th, &value, nui.InputRatingOptions{Label: "Stars", Clearable: true, Hoverable: nui.Set(true), Style: labelStars(), UI: nui.Styles{nui.Root: {Gap: nui.Set(float32(10))}}})
		})
	}, 300, 120)
	// A filled star is green (primary), an empty one slate (muted). Judge by
	// hue: the hovered star is scaled, so its edges blend with the background.
	green := func(c color.RGBA) bool { return int(c.G) > int(c.R)+40 && int(c.G) > int(c.B)+20 }
	filled := func(i int) bool {
		return countWhere(tt.Image(), bounds(t, tt, fmt.Sprintf("Star %d", i)), green) > 10
	}
	moveTo := func(x, y float32) {
		tt.Move(x, y)
		tt.Advance(time.Second)
	}
	center := func(label string) (float32, float32) {
		r := bounds(t, tt, label)
		return r.X + r.W/2, r.Y + r.H/2
	}
	moveTo(center("Star 4"))
	if !filled(4) || filled(5) {
		t.Fatal("hovering star 4 does not preview four stars")
	}
	// Between stars 4 and 5 the preview stays, without falling back to the value.
	four := bounds(t, tt, "Star 4")
	moveTo(four.X+four.W+5, four.Y+four.H/2)
	if !filled(4) {
		t.Fatal("the preview flickered back while crossing the gap")
	}
	moveTo(150, 100)
	if filled(4) || !filled(3) {
		t.Fatal("leaving the rating did not restore the value")
	}
	// Clearing the current star shows an empty rating while the pointer stays.
	x, y := center("Star 3")
	moveTo(x, y)
	tt.ClickAt(x, y)
	tt.Advance(time.Second)
	if value != 0 || filled(1) || filled(3) {
		t.Fatalf("after clearing: value %d, star 1 filled %v, star 3 filled %v", value, filled(1), filled(3))
	}
	moveTo(center("Star 2"))
	if !filled(2) || filled(3) {
		t.Fatal("entering another star after clearing does not preview it")
	}
}

func TestInputRatingStarsGrowOnHover(t *testing.T) {
	value := 0
	readOnly := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.InputRating(c, th, &value, nui.InputRatingOptions{Label: "Stars", ReadOnly: readOnly, Style: labelStars(), UI: nui.Styles{nui.Root: {Gap: nui.Set(float32(10))}}})
		})
	}, 300, 120)
	// extent is the width of the star's drawing, inked pixels included.
	extent := func() int {
		r := bounds(t, tt, "Star 2")
		lo, hi := 1<<30, -1
		for y := int(r.Y) - 3; y < int(r.Y+r.H)+3; y++ {
			for x := int(r.X) - 3; x < int(r.X+r.W)+3; x++ {
				if tt.Image().RGBAAt(x, y) != white {
					lo, hi = min(lo, x), max(hi, x)
				}
			}
		}
		return hi - lo
	}
	rest := extent()
	r := bounds(t, tt, "Star 2")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	if grown := extent(); grown <= rest {
		t.Fatalf("hovered star spans %d DIPs, unhovered %d; want it scaled up", grown, rest)
	}
	readOnly = true
	tt.Frame()
	tt.Advance(time.Second)
	if got := extent(); got != rest {
		t.Fatalf("a read-only star grows on hover: %d, want %d", got, rest)
	}
	if got := tt.Cursor(); got != ui.CursorDefault {
		t.Fatalf("read-only rating cursor = %v, want default", got)
	}
}

func TestInputRatingFieldErrorColor(t *testing.T) {
	value := 3
	blue := ui.RGB(0, 0, 255)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			// Recolor the error text so that only the stars can use the error color.
			nui.FormField(c, th, nui.FormFieldOptions{Label: "Score", Error: "Too low", UI: nui.Styles{nui.ErrorSlot: {Foreground: nui.Set(blue)}}}, func(th nui.Theme) {
				nui.InputRating(c, th, &value, nui.InputRatingOptions{})
			})
		})
	}, 300, 200)
	th := nui.Light()
	all := ui.Rect{W: 300, H: 200}
	if countColor(tt.Image(), all, rgba(th.Error)) == 0 || countColor(tt.Image(), all, rgba(th.Primary)) != 0 {
		t.Fatal("the rated stars of an invalid field are not drawn in the error color")
	}
}

func TestInputTagsChipsFollowSize(t *testing.T) {
	// Nuxt's 10/12/14 chip text on 12/16/20 lines. The native font cannot draw
	// 10 DIP text on a line shorter than its own metrics, so SM only grows.
	previous := float32(0)
	for _, size := range []nui.Size{nui.SM, nui.MD, nui.XL} {
		tags := []string{"go"}
		var s nui.TagsState
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			nui.InputTags(c, th, &tags, &s, nui.InputTagsOptions{Label: "Tags", Size: size})
		}, 400, 200)
		h := bounds(t, tt, "go").H
		if want := map[nui.Size]float32{nui.MD: 16, nui.XL: 20}[size]; want != 0 && h != want || h <= previous {
			t.Errorf("size %v: chip line %v after %v", size, h, previous)
		}
		previous = h
		click(t, tt, "Remove go")
		if len(tags) != 0 {
			t.Errorf("size %v: the x did not remove the tag", size)
		}
	}
}

func TestPinInputSequentialReplacement(t *testing.T) {
	for _, mask := range []bool{false, true} {
		t.Run(fmt.Sprintf("mask=%v", mask), func(t *testing.T) {
			value := "123456"
			var state nui.PinState
			changes, completes := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				index := 0
				nui.PinInput(c, th, &value, &state, nui.PinInputOptions{Label: "Code", Length: 6, Numeric: true, Mask: mask, SeparatorEvery: 2,
					OnChange: func(string) { changes++ }, OnComplete: func(string) { completes++ },
					Style: func(part nui.Slot, e ui.Element) {
						if part == nui.Item {
							index++
							e.Label(fmt.Sprintf("Digit %d", index))
						}
					},
				})
			}, 360, 100)
			click(t, tt, "Digit 2")
			tt.Type("8")
			tt.Type("9")
			if value != "189456" || changes != 2 || completes != 2 {
				t.Fatalf("sequential replacement shifted later slots: %q, changes=%d completes=%d", value, changes, completes)
			}
			tt.Command("undo")
			if value != "183456" {
				t.Fatalf("undo replacement = %q", value)
			}
			tt.Command("redo")
			if value != "189456" {
				t.Fatalf("redo replacement = %q", value)
			}
			click(t, tt, "Digit 3")
			tt.SetClipboard("72")
			tt.Command("paste")
			if value != "187256" {
				t.Fatalf("pasting over slots shifted the suffix: %q", value)
			}
			tt.Command("undo")
			if value != "189456" {
				t.Fatalf("undo paste = %q", value)
			}
			click(t, tt, "Digit 6")
			tt.Type("7")
			tt.Type("8")
			if value != "189458" {
				t.Fatalf("typing at the final slot = %q", value)
			}
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyLeft)
			tt.Type("6")
			if value != "689458" {
				t.Fatalf("arrow navigation did not replace the first slot: %q", value)
			}
			click(t, tt, "Digit 3")
			tt.Type("72")
			if value != "687258" {
				t.Fatalf("multi-character input shifted the suffix: %q", value)
			}
			click(t, tt, "Digit 3")
			tt.Type("7") // The value stays the same, but focus must advance.
			tt.Type("3")
			if value != "687358" {
				t.Fatalf("unchanged digit failed to advance: %q", value)
			}
			click(t, tt, "Digit 3")
			tt.Type("x")
			tt.Type("4")
			if value != "684358" {
				t.Fatalf("invalid input changed a slot or advanced: %q", value)
			}
		})
	}
}

func TestPinInputVisibleCaret(t *testing.T) {
	value := ""
	var state nui.PinState
	readOnly, disabled, shown, reduceMotion, off := false, false, true, false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode, DisableAnimations: off})
		th.Motion.Reduce = reduceMotion
		ui.Column(c).Padding(24).Gap(16).Children(func() {
			if shown {
				index := 0
				nui.PinInput(c.Key("pin"), th, &value, &state, nui.PinInputOptions{Label: "Code", Length: 4, Placeholder: "○", ReadOnly: readOnly, Disabled: disabled,
					Style: func(part nui.Slot, e ui.Element) {
						if part == nui.Item {
							index++
							e.Label(fmt.Sprintf("Digit %d", index))
						}
					},
				})
			}
			nui.Button(c, th, "After", nui.ButtonOptions{})
		})
	}, 280, 150)
	caretPixels := func(slot int) int {
		r := bounds(t, tt, fmt.Sprintf("Digit %d", slot))
		r = ui.Rect{X: r.X + r.W/2 - 1, Y: r.Y + 6, W: 3, H: r.H - 12}
		return countColor(tt.Image(), r, rgba(nui.Light().Highlighted))
	}
	placeholderPixels := caretPixels(2)
	click(t, tt, "Digit 1")
	parityScreenshot(t, tt, "pin-visible-caret")
	if caretPixels(1) < 10 || caretPixels(2) != placeholderPixels {
		t.Fatalf("focused empty slot needs a visible caret: %d, inactive: %d", caretPixels(1), caretPixels(2))
	}
	tt.Advance(600 * time.Millisecond)
	if caretPixels(1) != 0 {
		t.Fatal("caret did not blink off")
	}
	tt.Type("1")
	if caretPixels(2) < 10 {
		t.Fatal("typing did not advance and reset the visible caret")
	}
	readOnly = true
	tt.Frame()
	if caretPixels(2) != 0 {
		t.Fatal("read-only PIN shows an editing caret")
	}
	readOnly, disabled = false, true
	tt.Frame()
	if caretPixels(2) >= 10 {
		t.Fatal("disabled PIN shows a caret")
	}
	shown = false
	tt.Frame()
	tt.Advance(time.Second)
	shown, disabled = true, false
	tt.Frame()
	click(t, tt, "Digit 2")
	if caretPixels(2) < 10 {
		t.Fatal("remounted PIN did not restore its caret")
	}
	// The caret blinks under reduced motion, as MyGo's own caret and a
	// browser's do, and stays solid with animations off.
	reduceMotion = true
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	if caretPixels(2) != 0 {
		t.Fatal("reduced-motion caret should still blink")
	}
	off = true
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	if caretPixels(2) < 10 || tt.FramePending() {
		t.Fatal("caret with animations off should stay visible without frames")
	}
	click(t, tt, "After")
	if caretPixels(2) >= 10 {
		t.Fatal("blurred PIN shows a caret")
	}
}

func TestPinInputUnicodeReplacement(t *testing.T) {
	value := "A中😀bc"
	var state nui.PinState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		index := 0
		nui.PinInput(c, th, &value, &state, nui.PinInputOptions{Label: "Code", Style: func(part nui.Slot, e ui.Element) {
			if part == nui.Item {
				index++
				e.Label(fmt.Sprintf("Digit %d", index))
			}
		}})
	}, 300, 100)
	click(t, tt, "Digit 2")
	tt.Type("文🎉")
	if value != "A文🎉bc" {
		t.Fatalf("Unicode replacement shifted the suffix: %q", value)
	}
	tt.Type("x")
	if value != "A文🎉xc" {
		t.Fatalf("Unicode replacement advanced by bytes instead of runes: %q", value)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("中")
	if value != "中" {
		t.Fatalf("select-all replacement retained old slots: %q", value)
	}
}

func TestPinInputSeparatorLayout(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, scale := range []float32{1, 1.5} {
			for _, size := range []nui.Size{nui.XS, nui.MD, nui.XL} {
				t.Run(fmt.Sprintf("rtl=%v/scale=%v/size=%v", rtl, scale, size), func(t *testing.T) {
					value := "223233"
					var state nui.PinState
					grouped := true
					tt := ui.NewTester(func(c *ui.Context) {
						th := nui.App(c, nui.AppConfig{})
						th.TextScale, th.Density = scale, scale
						column := ui.Column(c).Padding(24)
						if rtl {
							column.Direction(ui.RightToLeft)
						}
						column.Children(func() {
							index := 0
							o := nui.PinInputOptions{Label: "Code", Length: 6, Size: size, Style: func(part nui.Slot, e ui.Element) {
								switch part {
								case nui.Item:
									index++
									e.Label(fmt.Sprintf("Digit %d", index))
								case nui.Root:
									e.Label("PIN layout")
								}
							}}
							if grouped {
								o.SeparatorEvery = 2
								// Duplicates and invalid positions must not add gaps.
								o.Separator = []int{0, 2, 2, 6, 8}
							}
							nui.PinInput(c.Key("pin"), th, &value, &state, o)
						})
					}, 600, 180)
					if !tt.HasText("•") || tt.HasText("−") {
						t.Fatal("group separators should be bullets")
					}
					bullet := bounds(t, tt, "•")
					first := bounds(t, tt, "Digit 1")
					if math.Abs(float64(bullet.Y+bullet.H/2-first.Y-first.H/2)) > 1 {
						t.Fatalf("separator is not vertically centered: bullet=%+v slot=%+v", bullet, first)
					}
					for i := 1; i < 6; i++ {
						a, b := bounds(t, tt, fmt.Sprintf("Digit %d", i)), bounds(t, tt, fmt.Sprintf("Digit %d", i+1))
						gap := b.X - a.X - a.W
						if rtl {
							gap = a.X - b.X - b.W
						}
						want := 6 * scale
						if i%2 == 0 {
							want = 12*scale + bullet.W
						}
						if math.Abs(float64(gap-want)) > 1 {
							t.Fatalf("gap after slot %d = %v, want %v", i, gap, want)
						}
					}
					last, root := bounds(t, tt, "Digit 6"), bounds(t, tt, "PIN layout")
					if want := max(first.X+first.W, last.X+last.W) - min(first.X, last.X); math.Abs(float64(root.W-want)) > 1 {
						t.Fatalf("root width %v does not fit slots %v", root.W, want)
					}
					parityScreenshot(t, tt, fmt.Sprintf("pin-separator-rtl-%v-scale-%v-size-%v", rtl, scale, size))
					click(t, tt, "Digit 3")
					grouped = false
					tt.Frame()
					tt.Type("9")
					if value != "229233" || !tt.Focused("Code") {
						t.Fatal("changing grouping lost the editor's focus or selection")
					}
				})
			}
		}
	}
}

func TestPinInputFocusAppearance(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, variant := range []nui.Variant{nui.Outline, nui.Subtle, nui.Soft, nui.Ghost, nui.None} {
			t.Run(fmt.Sprintf("dark=%v/variant=%v", dark, variant), func(t *testing.T) {
				value := "123456"
				var state nui.PinState
				invalid, disabled := false, false
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.Light()
					if dark {
						th = nui.Dark()
					}
					nui.Window(c, th)
					ui.Column(c).Padding(24).Gap(16).Children(func() {
						nui.Button(c, th, "Before", nui.ButtonOptions{})
						errorText := ""
						if invalid {
							errorText = "Wrong code"
						}
						nui.FormField(c, th, nui.FormFieldOptions{Error: errorText}, func(th nui.Theme) {
							index := 0
							ui.Column(c).Disabled(disabled).Children(func() {
								nui.PinInput(c, th, &value, &state, nui.PinInputOptions{Label: "Code", Length: 6, SeparatorEvery: 2, Variant: variant, Style: func(part nui.Slot, e ui.Element) {
									if part == nui.Item {
										index++
										e.Label(fmt.Sprintf("Digit %d", index))
									}
								}})
							})
						})
						nui.Button(c, th, "After", nui.ButtonOptions{})
					})
				}, 380, 240)
				// The slots fade their colours over Motion.Transition: read
				// them once the fade has arrived.
				settle := func() { tt.Advance(200 * time.Millisecond) }
				idle := fieldPixels(t, tt, "Digit 3")
				before := bounds(t, tt, "Digit 3")
				click(t, tt, "Digit 3")
				settle()
				focused := fieldPixels(t, tt, "Digit 3")
				if (focused[1] != idle[1]) != (variant != nui.None) {
					t.Fatalf("pointer focus outline: idle=%v focused=%v", idle, focused)
				}
				if fieldPixels(t, tt, "Digit 2")[1] != idle[1] || bounds(t, tt, "Digit 3") != before {
					t.Fatal("focus changed another slot's outline or shifted the layout")
				}
				parityScreenshot(t, tt, fmt.Sprintf("pin-focus-dark-%v-variant-%v", dark, variant))
				tt.Key(0, ui.KeyTab)
				tt.Move(370, 230)
				settle()
				if !tt.Focused("After") || fieldPixels(t, tt, "Digit 3") != idle {
					t.Fatal("Tab must leave the PIN and clear its focus appearance")
				}
				tt.Key(ui.Shift, ui.KeyTab)
				tt.Key(0, ui.KeyHome)
				settle()
				if fieldPixels(t, tt, "Digit 1") != focused {
					t.Fatal("keyboard focus must use the same appearance as pointer focus")
				}
				invalid = true
				tt.Frame()
				settle()
				if variant != nui.None && fieldPixels(t, tt, "Digit 1")[1] == focused[1] {
					t.Fatal("invalid PIN must use the error focus outline")
				}
				disabled = true
				tt.Frame()
				settle()
				if fieldPixels(t, tt, "Digit 1")[1] != idle[1] {
					t.Fatal("disabled PIN retained its focus outline")
				}
			})
		}
	}
}

func TestParityRangeGapCommitAndThumbTooltip(t *testing.T) {
	low, high := 20.0, 40.0
	changes, commits := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(40).Children(func() {
			nui.RangeSlider(c, th, &low, &high, nui.RangeSliderOptions{Label: "Range", Step: 5, MinStepsBetweenThumbs: 2, Tooltip: true, OnChange: func(float64, float64) { changes++ }, OnCommit: func(float64, float64) { commits++ }}).Width(400)
		})
	}, 500, 300)
	r := bounds(t, tt, "Range")
	x := func(v float32) float32 { return r.X + 8 + (r.W-16)*v/100 }
	y := r.Y + r.H/2
	tt.Move(x(90), y)
	tt.Advance(time.Second)
	if tt.HasText("20") || tt.HasText("40") {
		t.Fatal("track hover opened thumb tooltip")
	}
	tt.Move(x(20), y)
	tt.Advance(time.Second)
	if !tt.HasText("20") || tt.HasText("40") {
		t.Fatal("hover should show only the addressed thumb value")
	}
	tt.Press(x(20), y)
	tt.Move(x(35), y)
	if low != 20 || high != 40 || changes != 0 {
		t.Fatal("minimum gap violation should reject the move")
	}
	tt.Move(x(60), y)
	if low != 40 || high != 60 || changes != 1 || commits != 0 {
		t.Fatalf("crossing [%v,%v], changes=%d commits=%d", low, high, changes, commits)
	}
	tt.Release(x(60), y)
	if commits != 1 {
		t.Fatalf("release commits=%d", commits)
	}
	tt.Move(490, 290)
	tt.Key(0, ui.KeyRight)
	if low != 40 || high != 65 || commits != 2 {
		t.Fatal("focus did not follow crossing thumb")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("65") {
		t.Fatal("Escape should dismiss thumb tooltip")
	}
}

func TestParityTagsLengthCompositionAndSelection(t *testing.T) {
	var state nui.TagsState
	var tags []string
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.InputTags(c, th, &tags, &state, nui.InputTagsOptions{Label: "Tags", MaxLength: 4, AddOnTab: true})
			nui.Button(c, th, "Next", nui.ButtonOptions{})
		})
	}, 500, 300)
	click(t, tt, "Tags")
	tt.Type("😀a")
	tt.Key(0, ui.KeyHome)
	tt.Type("中文")
	if state.Query != "中😀a" {
		t.Fatalf("UTF16 insertion should keep suffix: %q", state.Query)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Compose("nihao", 5)
	tt.Type("你好世界啊")
	if state.Query != "你好世界" {
		t.Fatalf("composition commit limit: %q", state.Query)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !slices.Equal(tags, []string{"你好世界"}) || !tt.Focused("Tags") {
		t.Fatalf("Shift+Tab tags=%v focused=%v", tags, tt.Focused("Tags"))
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("empty draft Tab should leave")
	}
}

func TestParityTagsTabRetainsFocus(t *testing.T) {
	var s nui.TagsState
	var tags []string
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.InputTags(c, th, &tags, &s, nui.InputTagsOptions{Label: "Tags", AddOnTab: true})
			nui.Button(c, th, "Next", nui.ButtonOptions{})
		})
	}, 500, 300)
	click(t, tt, "Tags")
	tt.Type("alpha")
	tt.Key(0, ui.KeyTab)
	if !slices.Equal(tags, []string{"alpha"}) || !tt.Focused("Tags") {
		t.Fatalf("tags=%v inputFocused=%v nextFocused=%v", tags, tt.Focused("Tags"), tt.Focused("Next"))
	}
}

func TestParityTagsMaxLengthCapsDraft(t *testing.T) {
	var s nui.TagsState
	var tags []string
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputTags(c, th, &tags, &s, nui.InputTagsOptions{Label: "Tags", MaxLength: 3})
	}, 500, 300)
	click(t, tt, "Tags")
	tt.Type("abcd")
	if s.Query != "abc" {
		t.Fatalf("maxlength=3 draft=%q; expected abc", s.Query)
	}
}

func TestParityTagsRejectedPasteDoesNotInsertDraft(t *testing.T) {
	var s nui.TagsState
	tags := []string{"alpha"}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputTags(c, th, &tags, &s, nui.InputTagsOptions{Label: "Tags", AddOnPaste: nui.Set(true)})
	}, 500, 300)
	click(t, tt, "Tags")
	tt.SetClipboard("alpha")
	tt.Command("paste")
	if s.Query != "" {
		t.Fatalf("duplicate rejected but pasted into draft: %q", s.Query)
	}
}

func TestParityRangeCanCrossThumbs(t *testing.T) {
	low, high := float64(20), float64(40)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.RangeSlider(c, th, &low, &high, nui.RangeSliderOptions{Label: "Budget", Min: 0, Max: 100, Step: 1}).Width(400)
	}, 500, 300)
	r := bounds(t, tt, "Budget")
	x := func(v float32) float32 { return r.X + 8 + (r.W-16)*v/100 }
	y := r.Y + r.H/2
	tt.Press(x(20), y)
	tt.Move(x(60), y)
	tt.Release(x(60), y)
	if low != 40 || high != 60 {
		t.Fatalf("drag 20 past 40 to 60 produced [%v,%v]; upstream sorts to [40,60]", low, high)
	}
}

func TestParityRatingVerticalDown(t *testing.T) {
	value := 2
	var h ui.Handle
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputRating(c, th, &value, nui.InputRatingOptions{Label: "Rating", Orientation: nui.Vertical}).Bind(&h)
		h.Focus(c)
	}, 500, 300)
	tt.Key(0, ui.KeyDown)
	if value != 3 {
		t.Fatalf("vertical ArrowDown gives %v; expected next rating 3", value)
	}
}

func TestPropsTagsCommitPolicies(t *testing.T) {
	var tags []string
	var state nui.TagsState
	readOnly, onPaste := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.InputTags(c, th, &tags, &state, nui.InputTagsOptions{Label: "Tags", ReadOnly: readOnly, AddOnTab: true, AddOnBlur: true, AddOnPaste: nui.Set(onPaste), Duplicate: true, MaxLength: 3})
			nui.Button(c, th, "Next", nui.ButtonOptions{})
		})
	}, 500, 250)
	click(t, tt, "Tags")
	tt.Type("中文")
	tt.Key(0, ui.KeyTab)
	if !slices.Equal(tags, []string{"中文"}) || !tt.Focused("Tags") {
		t.Fatal("Tab must commit and retain input focus")
	}
	click(t, tt, "Tags")
	tt.Type("中文")
	click(t, tt, "Next")
	if len(tags) != 2 {
		t.Fatal("blur/duplicate policy")
	}
	click(t, tt, "Tags")
	tt.Type("long")
	tt.Key(0, ui.KeyEnter)
	if len(tags) != 3 || tags[2] != "lon" || state.Query != "" {
		t.Fatal("maxLength must cap draft before commit")
	}
	tt.SetClipboard("a,b")
	tt.Command("paste")
	if len(tags) != 3 || state.Query != "a,b" {
		t.Fatalf("paste=false committed: %v %q", tags, state.Query)
	}
	tt.Type("c")
	if len(tags) != 3 || state.Query != "a,b" {
		t.Fatal("typing after plain paste unexpectedly committed")
	}
	tt.Key(0, ui.KeyEnter)
	if len(tags) != 5 {
		t.Fatal("explicit commit after plain paste")
	}
	onPaste = true
	tt.Frame()
	tt.SetClipboard("one")
	tt.Command("paste")
	if len(tags) != 6 || tags[5] != "one" {
		t.Fatal("addOnPaste=true must also accept a single tag")
	}
	readOnly = true
	state.Query = "x"
	tt.Frame()
	click(t, tt, "Next")
	if len(tags) != 6 || state.Query != "x" {
		t.Fatal("readonly blur committed")
	}
}

func TestPropsRatingClearableAndPinSeparator(t *testing.T) {
	rating, pin := 3, "123456"
	var state nui.PinState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Row(c).Gap(24).Children(func() {
			star := 0
			nui.InputRating(c, th, &rating, nui.InputRatingOptions{Label: "Stars", Orientation: nui.Vertical, Size: nui.LG, Clearable: true, Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Item {
					star++
					e.Label(fmt.Sprintf("Star %d", star))
				}
			}})
			i := 0
			nui.PinInput(c, th, &pin, &state, nui.PinInputOptions{Numeric: true, Length: 6, Label: "PIN", Size: nui.LG, Separator: []int{3}, Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Item {
					i++
					e.Label(fmt.Sprintf("Slot %d", i))
				}
			}})
		})
	}, 600, 350)
	r := bounds(t, tt, "Stars")
	tt.Move(r.X+r.W/2, r.Y+3)
	if rating != 3 {
		t.Fatal("hover changed value")
	}
	click(t, tt, "Star 3")
	if rating != 0 {
		t.Fatalf("clearable rating %d", rating)
	}
	click(t, tt, "Slot 4")
	tt.Type("9")
	if pin != "123956" {
		t.Fatalf("separator hit mapping %s", pin)
	}
}
