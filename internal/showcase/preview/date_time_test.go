package preview

import (
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func TestCalendarPreviewNativeModesAndSilentReset(t *testing.T) {
	r := start(t, "calendar", nil)
	click(t, r.tt, "February 20, 2024")
	r.value(t, "size", "lg")
	r.value(t, "color", "info")
	if !r.tt.HasText("Date: 2024-02-20") || !r.tt.HasText("Changes: 1") {
		t.Fatal(r.tt.Texts())
	}
	renderChoicePopup(t, r, "calendar-single")
	r.value(t, "range", true)
	click(t, r.tt, "February 22, 2024")
	r.value(t, "months", float64(2))
	click(t, r.tt, "February 18, 2024")
	if !r.tt.HasText("Range: 2024-02-18 to 2024-02-22") || !r.tt.HasText("Changes: 2") {
		t.Fatal(r.tt.Texts())
	}
	renderChoicePopup(t, r, "calendar-range")
	click(t, r.tt, "Reset example dates")
	if !r.tt.HasText("Changes: 2") {
		t.Fatal("app reset notified")
	}
	r.value(t, "disabled", true)
	clean(t, r.tt)
}

func TestDatePreviewPopupValidationAndRange(t *testing.T) {
	r := start(t, "input-date", nil)
	click(t, r.tt, "Validate booking")
	if !r.tt.HasText("Choose February 20 or later") || !r.tt.Focused("Date") {
		t.Fatal("form focus", r.tt.Texts())
	}
	r.tt.Key(0, ui.KeyDown)
	r.value(t, "variant", "soft")
	r.value(t, "highlight", true)
	renderChoicePopup(t, r, "date-invalid-popup")
	click(t, r.tt, "February 22, 2024")
	click(t, r.tt, "Validate booking")
	if !r.tt.HasText("Submits: 1 · Errors: 1") || !r.tt.HasText("Date: 2024-02-22 · Changes: 1") {
		t.Fatal(r.tt.Texts())
	}
	click(t, r.tt, "Date range")
	click(t, r.tt, "February 18, 2024")
	renderChoicePopup(t, r, "date-range-preview")
	click(t, r.tt, "February 25, 2024")
	if !r.tt.HasText("Range: 02-18 to 02-25 · Changes: 1") {
		t.Fatal(r.tt.Texts())
	}
	click(t, r.tt, "Date")
	r.value(t, "disabled", true)
	if r.tt.HasText("February 2024") {
		t.Fatal("disabled popup remained")
	}
	click(t, r.tt, "Set dates externally")
	if !r.tt.HasText("Date: 2024-02-22 · Changes: 1") {
		t.Fatal("external date notified")
	}
	clean(t, r.tt)
}

func TestTimePreviewNativeKeysAndPresentation(t *testing.T) {
	r := start(t, "input-time", nil)
	r.tt.SetRegion(i18n.Region{Locale: "en-GB", HourCycle: 24})
	a, ok := r.tt.AccessNamed("Time hours")
	if !ok {
		t.Fatal("no hours", r.tt.AccessAll())
	}
	r.tt.ClickAt(a.Bounds.Center())
	r.tt.Key(0, ui.KeyUp)
	r.value(t, "size", "xl")
	r.value(t, "variant", "subtle")
	r.value(t, "color", "warning")
	r.tt.Key(0, ui.KeyRight)
	r.tt.Key(0, ui.KeyDown)
	if !r.tt.HasText("Time: 12:54:42 · Changes: 2") {
		t.Fatal(r.tt.Texts())
	}
	renderChoicePopup(t, r, "time-focused")
	r.value(t, "disabled", true)
	renderChoicePopup(t, r, "time-disabled")
	r.tt.Key(0, ui.KeyUp)
	click(t, r.tt, "Set time externally")
	if !r.tt.HasText("Time: 18:30:42 · Changes: 2") {
		t.Fatal(r.tt.Texts())
	}
	clean(t, r.tt)
}
