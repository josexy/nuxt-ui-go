package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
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

func TestUploadPreviewAdmissionLayoutsProgressAndLimits(t *testing.T) {
	r := start(t, "file-upload", nil)
	app := r.example.(*file_uploadExample)
	wait := func() {
		t.Helper()
		until := time.Now().Add(3 * time.Second)
		for app.Files.Pending() {
			if time.Now().After(until) {
				t.Fatal("preview chooser did not publish")
			}
			time.Sleep(time.Millisecond)
			r.tt.Frame()
		}
	}
	click(t, r.tt, "Project files")
	wait()
	if len(app.Files.Files.Peek()) != 4 || app.Changes.Peek() != 1 || app.Rejected.Peek() != 1 {
		t.Fatal("sample admission")
	}
	click(t, r.tt, "Project files")
	wait()
	if app.Changes.Peek() != 1 {
		t.Fatal("duplicate callback")
	}
	renderChoicePopup(t, r, "upload-list")
	r.value(t, "custom", true)
	r.value(t, "layout", "grid")
	click(t, r.tt, "Start / finish first")
	if app.Files.Files.Peek()[0].Status != nui.UploadRunning || app.Files.Files.Peek()[0].Progress != .5 {
		t.Fatal("start progress")
	}
	renderChoicePopup(t, r, "upload-grid-progress")
	click(t, r.tt, "Cancel README.md")
	if app.Files.Files.Peek()[0].Status != nui.UploadCanceled || app.Changes.Peek() != 1 {
		t.Fatal("cancel transport")
	}
	r.value(t, "layout", "list")
	r.value(t, "position", "inside")
	renderChoicePopup(t, r, "upload-inside")
	click(t, r.tt, "Remove README.md")
	if app.Changes.Peek() != 2 || !r.tt.Focused("Project files") {
		t.Fatal("inside removal focus")
	}
	r.value(t, "outcome", "error")
	click(t, r.tt, "Project files")
	wait()
	if app.Files.Error.Peek() != "sample selection failed" || app.Changes.Peek() != 2 {
		t.Fatal("error result")
	}
	r.value(t, "outcome", "cancel")
	click(t, r.tt, "Project files")
	wait()
	if app.Files.Error.Peek() != "" || len(app.Files.Files.Peek()) != 3 {
		t.Fatal("cancel result")
	}
	r.value(t, "variant", "button")
	renderChoicePopup(t, r, "upload-button")
	click(t, r.tt, "Load 10,000 previews")
	r.value(t, "layout", "grid")
	click(t, r.tt, "Show long error")
	r.tt.Advance(time.Second)
	renderChoicePopup(t, r, "upload-grid-long-error")
	if len(app.Files.Files.Peek()) != 10000 {
		t.Fatal("large sample")
	}
	r.value(t, "previewHeight", float64(0))
	if _, ok := r.tt.AccessNamed("File previews"); ok {
		t.Fatal("zero viewport")
	}
	r.value(t, "previewHeight", float64(320))
	r.value(t, "disabled", true)
	before := app.Changes.Peek()
	click(t, r.tt, "Remove Sample 00000.txt")
	if app.Changes.Peek() != before {
		t.Fatal("disabled removal")
	}
	r.tt.SetPreferences(ui.Preferences{TextScale: 1.25})
	renderChoicePopup(t, r, "upload-disabled-scaled")
	clean(t, r.tt)
}
