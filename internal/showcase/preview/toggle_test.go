//go:build nui_legacy

package preview

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTogglePreviewPreservesState(t *testing.T) {
	tt, cfg := exampleTester(t, "toggle")
	clickExample(t, tt, "Favorite")
	if !tt.HasText("Pressed: true · Changes: 1") {
		t.Fatal("toggle did not activate")
	}
	cfg.Values["activeVariant"] = "outline"
	cfg.Mode = "dark"
	tt.Frame()
	if !tt.HasText("Pressed: true · Changes: 1") || !tt.Focused("Favorite") {
		t.Fatal("configuration lost pressed state or focus")
	}
	tt.Key(0, ui.KeySpace)
	if !tt.HasText("Pressed: false · Changes: 2") {
		t.Fatal("keyboard did not toggle")
	}
	cfg.Values["loading"] = true
	tt.Frame()
	clickExample(t, tt, "Favorite")
	if !tt.HasText("Pressed: false · Changes: 2") {
		t.Fatal("loading toggle activated")
	}
}

func TestToggleGroupPreviewSelectionAndLayout(t *testing.T) {
	tt, cfg := exampleTester(t, "toggle-group")
	clickExample(t, tt, "Center")
	clickExample(t, tt, "Center")
	if !tt.HasText("Single:  · Changes: 2") {
		t.Fatal("single selection did not clear")
	}
	cfg.Values["preventDeselect"] = true
	tt.Frame()
	clickExample(t, tt, "Right")
	clickExample(t, tt, "Right")
	if !tt.HasText("Single: right · Changes: 3") {
		t.Fatal("PreventDeselect did not preserve selection")
	}
	clickExample(t, tt, "Underline")
	if !tt.HasText("Multiple: [italic underline] · Changes: 1") {
		t.Fatal("multiple selection did not add")
	}
	clickExample(t, tt, "Italic")
	clickExample(t, tt, "Reverse items")
	if !tt.HasText("Multiple: [underline] · Changes: 2") || !tt.HasText("Single: right · Changes: 3") {
		t.Fatal("reordering lost selection")
	}
	cfg.Values["orientation"] = "vertical"
	tt.SetSize(380, 600)
	tt.Frame()
	for _, label := range []string{"Left", "Center", "Right", "Italic", "Underline"} {
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.X+r.W > 380 || r.Y+r.H > 600 {
			t.Fatalf("narrow vertical layout: %s %+v", label, r)
		}
	}
}
