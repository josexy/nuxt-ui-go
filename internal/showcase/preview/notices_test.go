package preview

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBannerPreviewNativeOptionsAndActions(t *testing.T) {
	r := start(t, "banner", nil)
	click(t, r.tt, "Release notes")
	r.value(t, "color", "info")
	r.value(t, "label", "Release available")
	if !r.tt.Focused("Release notes") {
		t.Fatal("banner options replaced focused action")
	}
	r.value(t, "selectable", true)
	if err := r.tt.Focus("Release available"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyEnter)
	r.value(t, "customClose", true)
	renderChoicePopup(t, r, "banner")
	r.tt.Resize(1200, 340)
	renderChoicePopup(t, r, "banner-wide")
	click(t, r.tt, "Close update")
	if !r.tt.HasText("Selections: 1 · Actions: 1 · Closed: 1") {
		t.Fatal("banner action/close counts")
	}
	click(t, r.tt, "Show banner")
	click(t, r.tt, "Release notes")
	if !r.tt.HasText("Selections: 1 · Actions: 2 · Closed: 1") {
		t.Fatal("reopen or child action notified banner")
	}
	clean(t, r.tt)
}

func TestErrorPreviewNativeRetryAndCustomActions(t *testing.T) {
	r := start(t, "error", nil)
	click(t, r.tt, "Try again")
	r.value(t, "label", "Connection unavailable")
	r.value(t, "customRetry", true)
	if !r.tt.Focused("Try again") {
		t.Fatal("error options replaced retry")
	}
	r.tt.Key(0, ui.KeyEnter)
	renderChoicePopup(t, r, "error")
	r.value(t, "clear", false)
	r.value(t, "customActions", true)
	click(t, r.tt, "Recover locally")
	if !r.tt.HasText("Retry attempts: 2 · Recoveries: 1") {
		t.Fatal("error action counts")
	}
	renderChoicePopup(t, r, "error-actions")
	clean(t, r.tt)
}
