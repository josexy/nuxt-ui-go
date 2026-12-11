package preview

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInputNumberPreviewDraftAndSharedSignal(t *testing.T) {
	r := start(t, "input-number", nil)
	click(t, r.tt, "Quantity")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("-")
	r.value(t, "orientation", "vertical")
	r.value(t, "size", "lg")
	r.value(t, "customIcons", true)
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Quantity"); a.Value != "-" || !a.Focused {
		t.Fatal("presentation edits replaced draft")
	}
	renderChoicePopup(t, r, "number-vertical-invalid")
	r.tt.Key(0, ui.KeyEnter)
	click(t, r.tt, "Increase Quantity")
	if !r.tt.HasText("Value: 4 · Changes: 1") {
		t.Fatal("step count", r.tt.Texts())
	}
	click(t, r.tt, "Set quantity to 50")
	if !r.tt.HasText("Value: 50 · Changes: 1") {
		t.Fatal("app assignment was not silent")
	}
	click(t, r.tt, "Shared amount")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("60")
	if !r.tt.HasText("Shared: 60 · Number: 1 · Slider: 0") {
		t.Fatal("number changed both counts")
	}
	if err := r.tt.Focus("Shared slider"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyEnd)
	if !r.tt.HasText("Shared: 100 · Number: 1 · Slider: 1") {
		t.Fatal("Slider did not share its signal", r.tt.Texts())
	}
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Shared amount"); a.Value != "100" {
		t.Fatal("number did not follow Slider")
	}
	r.value(t, "orientation", "horizontal")
	r.value(t, "disabled", true)
	renderChoicePopup(t, r, "number-horizontal-disabled")
	click(t, r.tt, "Increase Quantity")
	if !r.tt.HasText("Value: 50 · Changes: 1") {
		t.Fatal("disabled number changed")
	}
	clean(t, r.tt)
}
