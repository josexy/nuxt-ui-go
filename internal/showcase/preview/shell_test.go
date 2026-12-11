package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestShellNavigationPreviewModesAndCancellation(t *testing.T) {
	r := start(t, "navigation-menu", nil)
	app := r.example.(*navigation_menuExample)
	click(t, r.tt, "Settings")
	renderChoicePopup(t, r, "navigation-horizontal")
	click(t, r.tt, "Protected destination")
	if app.Actions.Peek() != 0 || app.Result.Peek() != "Navigation prevented" {
		t.Fatal("prevented menu")
	}
	click(t, r.tt, "Members")
	if app.Active.Peek() != "members" || app.Actions.Peek() != 1 {
		t.Fatal("menu choice")
	}
	r.value(t, "vertical", true)
	click(t, r.tt, "Members")
	r.value(t, "variant", "link")
	r.value(t, "highlight", true)
	if !r.tt.Focused("Members") || app.Actions.Peek() != 2 {
		t.Fatal("presentation changed focus")
	}
	renderChoicePopup(t, r, "navigation-vertical")
	r.value(t, "compact", true)
	if !r.tt.Focused("Settings") || r.tt.HasText("Members") {
		t.Fatal("compact focus")
	}
	r.tt.Key(0, ui.KeyRight)
	renderChoicePopup(t, r, "navigation-compact")
	r.tt.Key(0, ui.KeyEnter)
	if app.Actions.Peek() != 3 || !r.tt.Focused("Settings") {
		t.Fatal("compact action")
	}
	r.value(t, "compact", false)
	click(t, r.tt, "Collapse Settings externally")
	if app.Expanded.PeekHas("settings") || app.Expansions.Peek() != 0 {
		t.Fatal("external collapse notified")
	}
	r.value(t, "rtl", true)
	renderChoicePopup(t, r, "navigation-rtl")
	clean(t, r.tt)
}

func TestShellHeaderPreviewRetainsDraftAndComposesSheet(t *testing.T) {
	r := start(t, "header", nil)
	click(t, r.tt, "Header draft")
	r.tt.Type("Kept draft")
	r.value(t, "leading", true)
	r.value(t, "styled", true)
	r.value(t, "label", "Renamed workspace")
	if !r.tt.Focused("Header draft") || !r.tt.HasText("Header draft: Kept draft") {
		t.Fatal("header draft")
	}
	renderChoicePopup(t, r, "header-styled")
	click(t, r.tt, "Open composed header menu")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Header menu settings")
	if !r.tt.HasText("Header page: settings") || !r.tt.Focused("Open composed header menu") {
		t.Fatal("header navigation focus", r.tt.Texts())
	}
	clean(t, r.tt)
}

func TestShellFooterPreviewsCallbacksAndWrapping(t *testing.T) {
	r := start(t, "footer", nil)
	click(t, r.tt, "Review")
	r.value(t, "styled", true)
	r.value(t, "label", "A longer workspace status with actions")
	if !r.tt.Focused("Review") || !r.tt.HasText("Actions: 1 · Review selected") {
		t.Fatal("footer identity")
	}
	renderChoicePopup(t, r, "footer-styled")
	clean(t, r.tt)
	c := start(t, "footer-columns", nil)
	click(t, c.tt, "Examples")
	c.value(t, "styled", true)
	if !c.tt.Focused("Examples") || !c.tt.HasText("Active: examples · Selects: 1 · Navigations: 1") {
		t.Fatal("column link identity")
	}
	c.value(t, "cancel", true)
	c.tt.Key(0, ui.KeyEnter)
	if !c.tt.HasText("Active: examples · Selects: 2 · Navigations: 1") {
		t.Fatal("column cancellation", c.tt.Texts())
	}
	c.value(t, "width", 260.0)
	renderChoicePopup(t, c, "footer-columns-styled")
	clean(t, c.tt)
}
