package preview

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCommandPreviewLocalAndExternalResults(t *testing.T) {
	r := start(t, "command-palette", nil)
	app := r.example.(*command_paletteExample)
	click(t, r.tt, "Open commands")
	renderChoicePopup(t, r, "command-local")
	r.tt.Type("invoice")
	if !r.tt.HasText("Create document") || r.tt.HasText("Service status") {
		t.Fatal(r.tt.Texts())
	}
	r.value(t, "size", "lg")
	if !r.tt.Focused("Search Command palette") || app.Query.Peek() != "invoice" {
		t.Fatal("presentation lost editor")
	}
	renderChoicePopup(t, r, "command-match")
	r.tt.Key(0, ui.KeyEnter)
	if app.Calls.Peek() != 1 || app.Open.Peek() {
		t.Fatal("activation")
	}
	app.Query.Set("")
	click(t, r.tt, "Open commands")
	click(t, r.tt, "Appearance options")
	if app.Parent.Peek() != "appearance" || !r.tt.HasText("Dark workspace") {
		t.Fatal("nested level")
	}
	renderChoicePopup(t, r, "command-nested")
	r.tt.Key(0, ui.KeyBackspace)
	r.tt.Key(0, ui.KeyEnd)
	r.tt.Key(0, ui.KeyEnter)
	if app.Calls.Peek() != 1 || !app.Open.Peek() || app.Status.Peek() != "Activation prevented" {
		t.Fatal("cancelled action")
	}
	r.value(t, "manual", true)
	click(t, r.tt, "Complete search")
	click(t, r.tt, "Search Command palette")
	r.tt.Type("invoice")
	r.tt.Type("x")
	click(t, r.tt, "Try stale result")
	if app.Status.Peek() != "Stale result rejected" || !app.Results.Peek().Pending {
		t.Fatal("obsolete publication accepted")
	}
	click(t, r.tt, "File Create document Local")
	if app.Calls.Peek() != 1 {
		t.Fatal("pending result activated")
	}
	click(t, r.tt, "Fail search")
	if !r.tt.HasText("Search unavailable") {
		t.Fatal("error missing")
	}
	renderChoicePopup(t, r, "command-error")
	app.Query.Set("Local")
	r.tt.Frame()
	click(t, r.tt, "Complete search")
	click(t, r.tt, "File Create document Local")
	if app.Calls.Peek() != 2 || app.Open.Peek() {
		t.Fatal("current publication")
	}
	app.Query.Set("")
	click(t, r.tt, "Open commands")
	before := app.Results.Peek()
	r.example.Dispose()
	click(t, r.tt, "Complete search")
	if got := app.Results.Peek(); !got.Pending || got.Query != before.Query || len(got.Items) != 0 {
		t.Fatal("disposed example published")
	}
	clean(t, r.tt)
}
