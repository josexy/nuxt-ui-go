package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestFieldExamplesKeepDraftAcrossPresentationEdits(t *testing.T) {
	for _, id := range []string{"form-field", "field-group"} {
		t.Run(id, func(t *testing.T) {
			r := start(t, id, nil)
			name := "Project input"
			if id == "field-group" {
				name = "Search text"
			}
			click(t, r.tt, name)
			r.tt.Type("Original")
			r.tt.Key(ui.Ctrl, ui.KeyA)
			if id == "form-field" {
				r.value(t, "label", "Updated field")
				r.value(t, "horizontal", true)
				r.value(t, "regionStyles", true)
				r.value(t, "error", "Check this value")
			} else {
				r.value(t, "vertical", true)
				r.value(t, "reversed", true)
			}
			r.value(t, "size", "lg")
			if a, ok := r.tt.AccessByRole(ui.RoleTextField, name); !ok || !a.Focused {
				t.Fatal("presentation edit lost the editor focus")
			}
			r.tt.Type("Replacement")
			a, ok := r.tt.AccessByRole(ui.RoleTextField, name)
			if !ok || a.Value != "Replacement" {
				t.Fatalf("draft/selection was reset: %+v", a)
			}
			if id == "form-field" {
				r.option(t, "FormFieldOptions", map[string]any{"Help": "Edited help", "Error": ""})
				if !r.tt.HasText("Edited help") || r.tt.HasText("Check this value") {
					t.Fatal("computed Options getter ignored All fields")
				}
			}
			r.value(t, "disabled", true)
			r.tt.Type("blocked")
			a, _ = r.tt.AccessByRole(ui.RoleTextField, name)
			if !a.Disabled || a.Value != "Replacement" {
				t.Fatal("disabled field accepted edits")
			}
			clean(t, r.tt)
		})
	}
}

func TestScrollAreaExampleKeepsOffsets(t *testing.T) {
	r := start(t, "scroll-area", nil)
	click(t, r.tt, "Scroll to end")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Scroll position: x=0 y=960") {
		t.Fatalf("did not scroll to the end: %v", r.tt.Texts())
	}
	r.value(t, "width", float64(14))
	r.value(t, "customColor", true)
	r.value(t, "rounded", false)
	if !r.tt.HasText("Scroll position: x=0 y=960") {
		t.Fatal("styling reset the scroll state")
	}
	click(t, r.tt, "Scroll to start")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Scroll position: x=0 y=0") {
		t.Fatal("did not scroll to the start")
	}
	clean(t, r.tt)
}
