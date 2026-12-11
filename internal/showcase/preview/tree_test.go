package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTreePreviewIndependentSelectionAndPresentation(t *testing.T) {
	r := start(t, "tree", nil)
	r.value(t, "multiple", true)
	r.value(t, "expandClick", false)
	click(t, r.tt, "src")
	click(t, r.tt, "main.go")
	app := r.example.(*treeExample)
	if !app.Selected.PeekHas("src") || !app.Selected.PeekHas("main") || app.Selected.PeekLen() != 2 || app.Changes.Peek() != 2 {
		t.Fatal("linked selection")
	}
	r.value(t, "size", "lg")
	r.value(t, "color", "secondary")
	if !r.tt.Focused("Project files") || app.Changes.Peek() != 2 {
		t.Fatal("presentation lost focus or notified")
	}
	renderChoicePopup(t, r, "tree-nested")
	r.value(t, "custom", true)
	r.value(t, "nested", false)
	if !r.tt.HasText("Chosen") {
		t.Fatal("custom state getter did not follow")
	}
	renderChoicePopup(t, r, "tree-custom-flat")
	r.value(t, "rtl", true)
	r.value(t, "protect", true)
	click(t, r.tt, "src")
	r.tt.Key(0, ui.KeyRight)
	if !app.Expanded.PeekHas("src") || app.Changes.Peek() != 2 {
		t.Fatal("protected node changed")
	}
	renderChoicePopup(t, r, "tree-rtl")
	r.value(t, "disabled", true)
	click(t, r.tt, "theme.go")
	if app.Selected.PeekHas("theme") {
		t.Fatal("disabled selected")
	}
	renderChoicePopup(t, r, "tree-disabled")
	clean(t, r.tt)
}
func TestTreePreviewApplicationLoadingCancellationAndDisposal(t *testing.T) {
	r := start(t, "tree", nil)
	app := r.example.(*treeExample)
	click(t, r.tt, "Remote files")
	if !app.Pending.Peek() || app.Loads.Peek() != 1 {
		t.Fatal("app did not start request")
	}
	click(t, r.tt, "Collapse remote")
	r.tt.Advance(3 * time.Second)
	if app.Pending.Peek() || len(app.Nodes.Peek()[2].Children) != 0 || app.Cancellations.Peek() != 1 {
		t.Fatal("collapsed request published")
	}
	click(t, r.tt, "Publish cached child")
	if app.Expanded.PeekHas("remote") || len(app.Nodes.Peek()[2].Children) != 1 || r.tt.HasText("downloaded.go") {
		t.Fatal("cached publication reopened branch")
	}
	click(t, r.tt, "Reset remote")
	click(t, r.tt, "Remote files")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Reset remote")
	click(t, r.tt, "Remote files")
	r.tt.Advance(1100 * time.Millisecond)
	if len(app.Nodes.Peek()[2].Children) != 0 {
		t.Fatal("old generation published into replacement")
	}
	r.tt.Advance(time.Second)
	if !r.tt.HasText("downloaded.go") || app.Pending.Peek() {
		t.Fatal("current request missing")
	}
	click(t, r.tt, "downloaded.go")
	click(t, r.tt, "Reset remote")
	if app.Value.Peek() != "" {
		t.Fatal("removed child selection restored")
	}
	click(t, r.tt, "Remote files")
	r.example.Dispose()
	r.tt.Advance(3 * time.Second)
	if app.Pending.Peek() || len(app.Nodes.Peek()[2].Children) != 0 {
		t.Fatal("disposed request published")
	}
	clean(t, r.tt)
}
