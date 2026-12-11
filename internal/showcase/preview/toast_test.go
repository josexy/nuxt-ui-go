package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func TestToastPreviewNativeOptionsAndViewport(t *testing.T) {
	r := start(t, "toast", nil)
	r.value(t, "persistent", true)
	click(t, r.tt, "Show notification")
	r.tt.Advance(time.Second)
	if err := r.tt.Focus("Undo"); err != nil {
		t.Fatal(err)
	}
	r.value(t, "width", float64(320))
	r.value(t, "position", "top-left")
	if !r.tt.Focused("Undo") {
		t.Fatal("viewport edit replaced the action")
	}
	renderChoicePopup(t, r, "toast")
	r.value(t, "label", "Replacement")
	click(t, r.tt, "Show notification")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Replacement") || !r.tt.HasText("Published: 2 · Actions: 0 · Closed: 0") {
		t.Fatal("same ID did not replace silently")
	}
	click(t, r.tt, "Undo")
	if !r.tt.HasText("Published: 2 · Actions: 1 · Closed: 1") {
		t.Fatal("action or close callback count")
	}
	r.set(t, func(s *showcase.Settings) {
		s.Options["ToastOptions"] = map[string]any{"Title": "Edited title", "Action": "Apply"}
	})
	click(t, r.tt, "Show notification")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Edited title") || !r.tt.HasText("Apply") {
		t.Fatal("Toast value service ignored All fields edits")
	}
	click(t, r.tt, "Apply")
	r.value(t, "sameID", false)
	for range 4 {
		click(t, r.tt, "Show notification")
	}
	r.tt.Advance(time.Second)
	statuses := 0
	for _, n := range r.tt.AccessAll() {
		if n.Role == ui.RoleStatus && n.Name == "Edited title" {
			statuses++
		}
	}
	if statuses != 3 {
		t.Fatalf("native queue: %d statuses", statuses)
	}
	click(t, r.tt, "Clear notifications")
	if !r.tt.HasText("Published: 7 · Actions: 2 · Closed: 6") {
		t.Fatalf("clear-all callbacks: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}
