package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestModalPreviewKeepsDraftAndDismissalCounts(t *testing.T) {
	r := start(t, "modal", nil)
	click(t, r.tt, "Open dialog")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Project name")
	r.tt.Type("Persisted project")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.value(t, "label", "Revised project")
	r.value(t, "longBody", true)
	r.value(t, "fullscreen", true)
	r.value(t, "dismissible", false)
	r.tt.Type("Kept selection")
	r.tt.Key(0, ui.KeyEscape)
	a, _ := r.tt.AccessNamed("Project name")
	if !r.tt.Focused("Project name") || a.Value != "Kept selection" {
		t.Fatalf("preview reconfiguration lost editor focus or selected draft: %+v", a)
	}
	r.value(t, "fullscreen", false)
	r.value(t, "longBody", false)
	renderChoicePopup(t, r, "modal")
	click(t, r.tt, "Close Revised project")
	r.tt.Advance(time.Second)
	if !r.tt.Focused("Open dialog") || !r.tt.HasText("Close notifications: 1 · Prevented: 1") {
		t.Fatalf("dismissal notifications/return focus: %v", r.tt.Texts())
	}
	click(t, r.tt, "Open dialog")
	r.tt.Advance(time.Second)
	a, _ = r.tt.AccessNamed("Project name")
	if a.Value != "Kept selection" {
		t.Fatal("reopening lost app-owned draft")
	}
	click(t, r.tt, "Save")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Close notifications: 1 · Prevented: 1") {
		t.Fatal("application close manufactured a notification")
	}
	clean(t, r.tt)
}

func TestSlideoverPreviewKeepsDraftAcrossGeometryChanges(t *testing.T) {
	r := start(t, "slideover", nil)
	click(t, r.tt, "Open panel")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Panel draft")
	r.tt.Type("Sheet draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.value(t, "side", "left")
	r.value(t, "customExtent", true)
	r.value(t, "extent", float64(350))
	r.value(t, "inset", true)
	r.value(t, "customBackdrop", true)
	r.tt.Type("Kept sheet")
	a, _ := r.tt.AccessNamed("Panel draft")
	if !r.tt.Focused("Panel draft") || a.Value != "Kept sheet" {
		t.Fatal("sheet geometry replaced editor")
	}
	renderChoicePopup(t, r, "slideover")
	r.tt.Key(0, ui.KeyEscape)
	r.tt.Advance(time.Second)
	if !r.tt.Focused("Open panel") || !r.tt.HasText("Panel notifications: closed=1 prevented=0") {
		t.Fatal("sheet dismissal/focus restoration failed")
	}
	clean(t, r.tt)
}

func TestTooltipPreviewUsesNativeTimingAndBoundPresentation(t *testing.T) {
	r := start(t, "tooltip", nil)
	a, ok := r.tt.AccessNamed("Hover or focus")
	if !ok {
		t.Fatal("tooltip anchor missing")
	}
	r.tt.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Search this workspace") {
		t.Fatal("native hover did not show help")
	}
	r.value(t, "label", "Updated native help")
	r.value(t, "maxWidth", float64(280))
	r.value(t, "styled", true)
	renderChoicePopup(t, r, "tooltip")
	if !r.tt.HasText("Updated native help") {
		t.Fatal("tooltip presentation did not bind")
	}
	r.value(t, "disabled", true)
	if r.tt.HasText("Updated native help") {
		t.Fatal("disabled tip stayed visible")
	}
	clean(t, r.tt)
}
