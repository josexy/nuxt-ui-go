package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestResizeSplitterPreviewKeepsEditorsAndCallbacks(t *testing.T) {
	r := start(t, "splitter", nil)
	app := r.example.(*splitterExample)
	// The nested percentage panes bind the committed native layout size.
	r.tt.Frame()
	r.tt.Frame()
	renderChoicePopup(t, r, "splitter-initial")
	click(t, r.tt, "Pane draft")
	if !r.tt.Focused("Pane draft") {
		a, _ := r.tt.AccessNamed("Pane draft")
		t.Fatal("initial editor focus", a)
	}
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("Retained pane")
	r.value(t, "orientation", "vertical")
	r.value(t, "styled", true)
	if !r.tt.Focused("Pane draft") || app.Draft.Peek() != "Retained pane" {
		t.Fatal("orientation lost draft", r.tt.Focused("Pane draft"), app.Draft.Peek(), r.tt.Texts())
	}
	renderChoicePopup(t, r, "splitter-vertical-nested")
	click(t, r.tt, "Panel divider")
	r.tt.Key(0, ui.KeyDown)
	if app.Ratio.Peek() != 45 || app.Changes.Peek() != 1 {
		t.Fatal("percentage key", app.Ratio.Peek(), app.Changes.Peek())
	}
	click(t, r.tt, "External maximum")
	if app.Ratio.Peek() != 70 || app.Changes.Peek() != 1 {
		t.Fatal("app write callback")
	}
	r.value(t, "disabled", true)
	click(t, r.tt, "Pane draft")
	r.tt.Type(" editable")
	if app.Draft.Peek() != "Retained pane editable" {
		t.Fatal("locked divider disabled pane")
	}
	r.value(t, "disabled", false)
	r.value(t, "orientation", "horizontal")
	r.value(t, "rtl", true)
	renderChoicePopup(t, r, "splitter-rtl-nested")
	click(t, r.tt, "Panel divider")
	r.tt.Key(0, ui.KeyRight)
	if app.Ratio.Peek() != 65 || app.Changes.Peek() != 2 {
		t.Fatal("RTL key")
	}
	r.value(t, "nested", false)
	renderChoicePopup(t, r, "splitter-basic")
	clean(t, r.tt)
}

func TestResizeSidebarPreviewDesktopAndNativeModes(t *testing.T) {
	r := start(t, "sidebar", nil)
	app := r.example.(*sidebarExample)
	click(t, r.tt, "Sidebar draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("Kept sidebar")
	r.value(t, "side", "right")
	r.value(t, "styled", true)
	r.value(t, "label", "Files")
	if !r.tt.Focused("Sidebar draft") || app.Draft.Peek() != "Kept sidebar" {
		t.Fatal("side/style replaced editor")
	}
	renderChoicePopup(t, r, "sidebar-right")
	click(t, r.tt, "Resize sidebar")
	r.tt.Key(0, ui.KeyLeft)
	if app.Sidebar.Width.Peek().Value != 266 || app.Resizes.Peek() != 1 {
		t.Fatal("trailing resize", app.Sidebar.Width.Peek())
	}
	click(t, r.tt, "Toggle sidebar")
	r.tt.Advance(time.Second)
	if !app.Collapsed.Peek() {
		t.Fatal("collapse")
	}
	renderChoicePopup(t, r, "sidebar-compact")
	click(t, r.tt, "Toggle sidebar")
	r.tt.Advance(time.Second)
	if app.Draft.Peek() != "Kept sidebar" || app.Collapses.Peek() != 2 {
		t.Fatal("durable draft or collapse count")
	}
	click(t, r.tt, "Reset width")
	if app.Sidebar.Width.Peek().Set || app.Resizes.Peek() != 1 {
		t.Fatal("silent width reset")
	}
	r.value(t, "breakpoint", float64(1200))
	r.value(t, "side", "left")
	for _, mode := range []string{"slideover", "modal", "drawer"} {
		r.value(t, "mode", mode)
		click(t, r.tt, "Toggle sidebar")
		r.tt.Advance(time.Second)
		renderChoicePopup(t, r, "sidebar-"+mode)
		click(t, r.tt, "Sidebar draft")
		if app.Draft.Peek() != "Kept sidebar" {
			t.Fatal("mobile draft")
		}
		r.tt.Key(0, ui.KeyEscape)
		r.tt.Advance(time.Second)
		if app.Sidebar.Open.Peek() || !r.tt.Focused("Toggle sidebar") {
			t.Fatal("native close", mode)
		}
	}
	click(t, r.tt, "Toggle sidebar")
	click(t, r.tt, "Projects")
	if app.Sidebar.Open.Peek() || app.Active.Peek() != "projects" {
		t.Fatal("navigation close")
	}
	clean(t, r.tt)
}

func TestResizeSidebarPreviewNarrowWorkspace(t *testing.T) {
	r := start(t, "sidebar", nil)
	r.tt.Resize(380, 520)
	r.tt.Frame()
	r.tt.Frame()
	if _, ok := r.tt.AccessNamed("Sidebar draft"); ok {
		t.Fatal("narrow default did not use the overlay")
	}
	click(t, r.tt, "Toggle sidebar")
	if _, ok := r.tt.AccessNamed("Sidebar draft"); !ok {
		t.Fatal("narrow overlay did not open")
	}
	r.tt.Key(0, ui.KeyEscape)
	r.value(t, "breakpoint", float64(0))
	r.tt.Frame()
	if r.tt.HasText("Workspace overview") {
		t.Fatal("auxiliary summary squeezed beside expanded sidebar")
	}
	click(t, r.tt, "Toggle sidebar")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Workspace overview") {
		t.Fatal("summary did not return when space was available")
	}
	clean(t, r.tt)
}
