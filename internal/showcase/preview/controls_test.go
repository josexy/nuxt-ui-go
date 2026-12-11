package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestChoicePreviewsKeepSelectionAndCounts(t *testing.T) {
	for _, id := range []string{"checkbox", "switch", "checkbox-group", "radio-group"} {
		t.Run(id, func(t *testing.T) {
			r := start(t, id, nil)
			name := "Enable notifications"
			if id == "checkbox-group" || id == "radio-group" {
				name = "Go"
			}
			click(t, r.tt, name)
			if !r.tt.HasText("Changes: 1") {
				t.Fatal("choice did not notify once")
			}
			r.value(t, "customIcons", true)
			r.value(t, "color", "warning")
			r.value(t, "size", "lg")
			if id == "checkbox-group" || id == "radio-group" {
				click(t, r.tt, "Reverse choices")
				r.value(t, "horizontal", true)
			}
			if !r.tt.HasText("Changes: 1") {
				t.Fatal("presentation/reorder emitted a change")
			}
			r.value(t, "disabled", true)
			click(t, r.tt, name)
			if !r.tt.HasText("Changes: 1") {
				t.Fatal("disabled preview accepted a change")
			}
			clean(t, r.tt)
		})
	}
}

func TestSliderPreviewSharedValueAndFieldError(t *testing.T) {
	r := start(t, "slider", nil)
	if err := r.tt.Focus("Volume"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyRight)
	if !r.tt.HasText("Value: 45 · Changes: 1 · Commits: 1") || !r.tt.HasText("Shared control changes: 0") {
		t.Fatal("shared slider callbacks do not describe the edited instance")
	}
	r.value(t, "fieldError", true)
	r.value(t, "vertical", true)
	r.value(t, "customParts", true)
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Choose another value") || !r.tt.Focused("Volume") {
		t.Fatal("field options did not update in place")
	}
	if a, _ := r.tt.AccessByRole(ui.RoleSlider, "Shared volume"); a.Now != 45 {
		t.Fatal("second slider lost its shared value")
	}
	clean(t, r.tt)
}

func TestRangeSliderPreviewKeepsEndpointsAcrossOptions(t *testing.T) {
	r := start(t, "slider", nil)
	if err := r.tt.Focus("Price range minimum"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyRight)
	if !r.tt.HasText("Range: 25–80 · Changes: 1 · Commits: 1") {
		t.Fatal("range edit did not update its counters")
	}
	r.value(t, "minimumGap", 4.0)
	r.value(t, "vertical", true)
	r.value(t, "customParts", true)
	r.value(t, "rangeReadOnly", true)
	r.tt.Key(0, ui.KeyUp)
	if !r.tt.Focused("Price range minimum") || !r.tt.HasText("Range: 25–80 · Changes: 1 · Commits: 1") {
		t.Fatal("read-only/presentation changed the range or its focus")
	}
	r.value(t, "rangeReadOnly", false)
	r.tt.Key(0, ui.KeyEnd)
	if !r.tt.HasText("Range: 60–80 · Changes: 2 · Commits: 2") {
		t.Fatal("minimum gap did not update")
	}
	clean(t, r.tt)
}
