package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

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
