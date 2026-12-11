package preview

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFormPreviewValidationAsyncAndReset(t *testing.T) {
	r := start(t, "form", nil)
	click(t, r.tt, "Save project")
	r.tt.Frame()
	field, ok := r.tt.AccessByRole(ui.RoleTextField, "Project name *")
	if !ok || !field.Focused || !r.tt.HasText("Enter a project name") {
		t.Fatal("invalid form did not show error and focus")
	}
	renderChoicePopup(t, r, "form-invalid")
	r.tt.Type("Website draft")
	click(t, r.tt, "Save project")
	if !r.tt.HasText("Saved: Website draft") || !r.tt.HasText("Requests: 1 · Errors: 1 · Dirty: false") {
		t.Fatal("synchronous form submit")
	}
	r.value(t, "async", true)
	click(t, r.tt, "Save project")
	r.value(t, "async", false)
	click(t, r.tt, "Repeat submit")
	if !r.tt.HasText("Requests: 2 · Errors: 1 · Dirty: false") {
		t.Fatal("pending request was repeated")
	}
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Project name *"); !a.Disabled {
		t.Fatal("pending form did not disable native editor")
	}
	renderChoicePopup(t, r, "form-pending")
	click(t, r.tt, "Complete request")
	if !r.tt.HasText("Saved: Website draft") {
		t.Fatal("loading invalidated its own ticket")
	}
	r.value(t, "async", true)
	r.value(t, "loadingAuto", false)
	click(t, r.tt, "Save project")
	click(t, r.tt, "Project name")
	r.tt.Type(" changed")
	click(t, r.tt, "Complete request")
	if !r.tt.HasText("Stale result rejected") {
		t.Fatal("changed draft accepted obsolete result")
	}
	click(t, r.tt, "Restore project name")
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Project name *"); a.Value != "Restored project" {
		t.Fatal("reset did not restore application value")
	}
	if !r.tt.HasText("Requests: 3 · Errors: 1 · Dirty: false") {
		t.Fatal("reset baseline or counters")
	}
	clean(t, r.tt)
}
