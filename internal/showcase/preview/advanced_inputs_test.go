package preview

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTagsPreviewRetainsDraftAndCountsBatches(t *testing.T) {
	r := start(t, "input-tags", nil)
	click(t, r.tt, "Tags")
	r.tt.Type("Rust")
	r.value(t, "size", "lg")
	r.value(t, "displayUpper", true)
	r.value(t, "customDelete", true)
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Tags"); a.Value != "Rust" || !a.Focused {
		t.Fatal("tag draft remounted")
	}
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Changes: 1 · Added: 1 · Removed: 0 · Rejected: 0") {
		t.Fatal("tag counters", r.tt.Texts())
	}
	r.value(t, "paste", true)
	r.value(t, "normalize", true)
	r.tt.SetClipboard("go,swift")
	r.tt.Command("paste")
	if !r.tt.HasText("Changes: 2 · Added: 2 · Removed: 0 · Rejected: 1") {
		t.Fatal("batch admission", r.tt.Texts())
	}
	renderChoicePopup(t, r, "tags")
	click(t, r.tt, "Reverse tags")
	click(t, r.tt, "Remove SWIFT")
	if !r.tt.Focused("Tags") || !r.tt.HasText("Changes: 3 · Added: 2 · Removed: 1 · Rejected: 1") {
		t.Fatal("tag reorder/removal")
	}
	r.option(t, "InputTagsOptions", map[string]any{"Invalid": true})
	r.value(t, "readOnly", true)
	renderChoicePopup(t, r, "tags-invalid-readonly")
	clean(t, r.tt)
}

func TestPinPreviewNativePresentationAndSilentWrites(t *testing.T) {
	r := start(t, "pin-input", nil)
	click(t, r.tt, "Verification code")
	r.tt.Type("123")
	r.value(t, "size", "lg")
	r.value(t, "separatorEvery", float64(2))
	r.value(t, "customParts", true)
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Verification code"); a.Value != "123" || !a.Focused {
		t.Fatal("native code identity")
	}
	r.tt.Type("456")
	if !r.tt.HasText("Characters: 6 · Changes: 2 · Complete: 1") {
		t.Fatal("native completion", r.tt.Texts())
	}
	renderChoicePopup(t, r, "pin-grouped")
	r.value(t, "mask", true)
	r.value(t, "disabled", true)
	renderChoicePopup(t, r, "pin-masked-disabled")
	click(t, r.tt, "Set code externally")
	if !r.tt.HasText("Characters: 6 · Changes: 2 · Complete: 1") {
		t.Fatal("app assignment notified")
	}
	clean(t, r.tt)
}

func TestRatingPreviewCustomLayersAndKeys(t *testing.T) {
	r := start(t, "input-rating", nil)
	if err := r.tt.Focus("Rating"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyRight)
	if !r.tt.HasText("Rating: 4 · Changes: 1") {
		t.Fatal("rating step")
	}
	r.value(t, "customIcons", true)
	r.value(t, "customParts", true)
	r.value(t, "size", "xl")
	r.value(t, "hoverable", true)
	if !r.tt.Focused("Rating") {
		t.Fatal("rating presentation lost focus")
	}
	renderChoicePopup(t, r, "rating-custom")
	r.value(t, "orientation", "vertical")
	r.tt.Key(0, ui.KeyDown)
	r.value(t, "clearable", true)
	r.tt.Key(0, ui.KeySpace)
	if !r.tt.HasText("Rating: 0 · Changes: 3") {
		t.Fatal("vertical/clear keys", r.tt.Texts())
	}
	renderChoicePopup(t, r, "rating-vertical-cleared")
	clean(t, r.tt)
}

func TestCheckboxPreviewMixedNativeState(t *testing.T) {
	r := start(t, "checkbox", nil)
	click(t, r.tt, "All items")
	if !r.tt.HasText("Mixed state: 1 · Changes: 1") {
		t.Fatal("mixed click")
	}
	click(t, r.tt, "Set mixed externally")
	if !r.tt.HasText("Mixed state: 2 · Changes: 1") {
		t.Fatal("mixed app write")
	}
	r.value(t, "variant", "card")
	r.value(t, "customIcons", true)
	renderChoicePopup(t, r, "checkbox-mixed-card")
	clean(t, r.tt)
}
