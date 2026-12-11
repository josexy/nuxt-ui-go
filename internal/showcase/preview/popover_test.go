package preview

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func TestPopoverPreviewPreservesDraftAcrossGeometry(t *testing.T) {
	r := start(t, "popover", nil)
	click(t, r.tt, "Open details")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Popover draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.value(t, "shifted", true)
	r.value(t, "width", 300.0)
	r.value(t, "styled", true)
	r.value(t, "reduced", true)
	if !r.tt.Focused("Popover draft") {
		t.Fatal("live presentation lost editor focus")
	}
	r.tt.Type("Saved through movement")
	if !r.tt.HasText("Saved draft: Saved through movement") {
		t.Fatal("geometry change lost editor selection")
	}
	r.option(t, "PopoverOptions", map[string]any{"Dismissible": false})
	r.tt.Key(0, ui.KeyEscape)
	if !r.tt.HasText("Additional information") || !r.tt.Focused("Popover draft") {
		t.Fatal("refused close lost mounted content")
	}
	if out := os.Getenv("NUI_PARITY_OUT"); out != "" {
		for _, mode := range []string{"light", "dark"} {
			r.set(t, func(s *showcase.Settings) { s.Mode = mode })
			r.tt.SetScale(2)
			r.tt.Advance(time.Second)
			writePNG(t, filepath.Join(out, "popover-open-"+mode+".png"), r.tt.Image())
		}
	}
	r.value(t, "disabled", true)
	if r.tt.HasText("Additional information") {
		t.Fatal("shared disabled flag did not close preview")
	}
	click(t, r.tt, "Open details")
	if r.tt.HasText("Additional information") {
		t.Fatal("disabled preview reopened")
	}
	r.value(t, "disabled", false)
	click(t, r.tt, "Open details")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Popover draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Command("copy")
	if r.tt.Clipboard() != "Saved through movement" {
		t.Fatal("app-owned draft did not survive reopening")
	}
	click(t, r.tt, "Close")
	if !r.tt.Focused("Open details") {
		t.Fatal("closing did not return to the mounted anchor")
	}
	clean(t, r.tt)
}

func TestPopoverPreviewPositionOverridesWaitForNextOpening(t *testing.T) {
	r := start(t, "popover", nil)
	r.option(t, "PopoverOptions", map[string]any{"Placement": "nui.RightStart", "Offset": 18.0, "Width": 180.0})
	click(t, r.tt, "Open details")
	r.tt.Advance(time.Second)
	first, ok := r.tt.AccessNamed("Details panel")
	if !ok {
		t.Fatal("missing popup")
	}
	r.option(t, "PopoverOptions", map[string]any{"Placement": "nui.BottomStart", "Offset": 12.0, "Width": 180.0})
	unchanged, _ := r.tt.AccessNamed("Details panel")
	if first.Bounds != unchanged.Bounds {
		t.Fatal("placement edit replaced the live layer")
	}
	click(t, r.tt, "Close")
	click(t, r.tt, "Open details")
	r.tt.Advance(time.Second)
	second, _ := r.tt.AccessNamed("Details panel")
	anchor, _ := r.tt.AccessByRole(ui.RoleButton, "Open details")
	if second.Bounds.W != 180 || second.Bounds.Y < anchor.Bounds.Y+anchor.Bounds.H+11 || second.Bounds == first.Bounds {
		t.Fatal("next opening did not use configured placement")
	}
	clean(t, r.tt)
}
