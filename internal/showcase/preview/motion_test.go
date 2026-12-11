package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMotionDrawerPreviewFixedSizeAndDraft(t *testing.T) {
	r := start(t, "drawer", nil)
	app := r.example.(*drawerExample)
	click(t, r.tt, "Open drawer")
	click(t, r.tt, "Drawer draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("Saved drawer draft")
	r.value(t, "extent", float64(420))
	r.value(t, "custom", true)
	r.value(t, "inset", true)
	r.value(t, "label", "Updated actions")
	if !r.tt.Focused("Drawer draft") || app.Draft.Peek() != "Saved drawer draft" {
		t.Fatal("live sheet options lost draft")
	}
	renderChoicePopup(t, r, "drawer-inset")
	r.value(t, "dismissible", false)
	r.tt.Key(0, ui.KeyEscape)
	if !app.Open.Peek() || app.Prevented.Peek() != 1 {
		t.Fatal("close prevention")
	}
	click(t, r.tt, "Done")
	r.tt.Advance(time.Second)
	if app.Open.Peek() || app.Closed.Peek() != 0 || !r.tt.Focused("Open drawer") {
		t.Fatal("silent program close/focus")
	}
	click(t, r.tt, "Open drawer")
	if app.Draft.Peek() != "Saved drawer draft" {
		t.Fatal("durable draft")
	}
	r.value(t, "handle", false)
	r.value(t, "close", true)
	renderChoicePopup(t, r, "drawer-close-button")
	click(t, r.tt, "Close Updated actions")
	if app.Open.Peek() || app.Closed.Peek() != 1 {
		t.Fatal("explicit close")
	}
	clean(t, r.tt)
}

func TestMotionCarouselPreviewNavigationRemovalAndOptions(t *testing.T) {
	r := start(t, "carousel", nil)
	app := r.example.(*carouselExample)
	click(t, r.tt, "Preview Design draft")
	r.tt.Type("Keep me")
	r.value(t, "arrows", true)
	r.value(t, "custom", true)
	r.value(t, "avatar", true)
	if !r.tt.Focused("Preview Design draft") || app.Drafts[0].Peek() != "Keep me" {
		t.Fatal("presentation lost editor")
	}
	renderChoicePopup(t, r, "carousel-custom")
	click(t, r.tt, "Next Slides")
	if app.Index.Peek() != 1 || app.Changes.Peek() != 1 {
		t.Fatal("arrow")
	}
	r.value(t, "orientation", "vertical")
	renderChoicePopup(t, r, "carousel-vertical")
	click(t, r.tt, "Remove Build")
	if app.Index.Peek() != 1 || app.Changes.Peek() != 1 || !r.tt.Focused("Slides slides") {
		t.Fatal("removal focus or callback", r.tt.Texts())
	}
	click(t, r.tt, "Restore slides")
	click(t, r.tt, "Preview Design draft")
	if app.Drafts[0].Peek() != "Keep me" {
		t.Fatal("durable page draft")
	}
	r.value(t, "rtl", true)
	r.value(t, "orientation", "horizontal")
	r.value(t, "custom", false)
	r.value(t, "avatar", false)
	renderChoicePopup(t, r, "carousel-rtl")
	click(t, r.tt, "Slides slides")
	r.tt.Key(0, ui.KeyLeft)
	if app.Index.Peek() != 1 || app.Changes.Peek() != 2 {
		t.Fatal("RTL navigation")
	}
	r.option(t, "CarouselOptions", map[string]any{"Height": float64(300)})
	if r, ok := r.tt.Find("Slides slides"); !ok || r.H != 300 {
		t.Fatal("All fields getter did not bind height", r)
	}
	r.value(t, "disabled", true)
	r.tt.Key(0, ui.KeyLeft)
	if app.Changes.Peek() != 2 {
		t.Fatal("disabled navigation")
	}
	clean(t, r.tt)
}

func TestMotionMarqueePreviewCopiesAndActivity(t *testing.T) {
	r := start(t, "marquee", nil)
	app := r.example.(*marqueeExample)
	click(t, r.tt, "Pause / resume")
	if !app.Paused.Peek() {
		t.Fatal("pause signal")
	}
	r.value(t, "styled", true)
	r.value(t, "repeat", float64(6))
	renderChoicePopup(t, r, "marquee-styled")
	r.value(t, "orientation", "vertical")
	r.value(t, "reverse", true)
	renderChoicePopup(t, r, "marquee-vertical")
	click(t, r.tt, "Replace content")
	if app.Generation.Peek() != 1 || app.Offset.Peek() != 0 {
		t.Fatal("content reset")
	}
	r.value(t, "rtl", true)
	r.value(t, "orientation", "horizontal")
	r.value(t, "overlay", false)
	renderChoicePopup(t, r, "marquee-rtl")
	r.value(t, "repeat", float64(0))
	if r.tt.HasText("Release 1") {
		t.Fatal("zero copies")
	}
	r.value(t, "repeat", float64(4))
	r.value(t, "disabled", true)
	r.tt.Advance(time.Second)
	clean(t, r.tt)
}
