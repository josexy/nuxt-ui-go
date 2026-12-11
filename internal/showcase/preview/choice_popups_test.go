package preview

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func renderChoicePopup(t *testing.T, r *running, id string) {
	t.Helper()
	if out := os.Getenv("NUI_PARITY_OUT"); out != "" {
		for _, mode := range []string{"light", "dark"} {
			r.set(t, func(s *showcase.Settings) { s.Mode = mode })
			r.tt.SetScale(2)
			r.tt.Advance(time.Second)
			writePNG(t, filepath.Join(out, id+"-open-"+mode+".png"), r.tt.Image())
		}
	}
}

func TestSelectPreviewBindsSharedGetterOptions(t *testing.T) {
	r := start(t, "select", nil)
	click(t, r.tt, "Language")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Rust")
	r.value(t, "customIcons", true)
	r.value(t, "color", "warning")
	r.option(t, "SelectOptions", map[string]any{"Invalid": true})
	a, _ := r.tt.AccessByRole(ui.RolePopUpButton, "Language")
	if a.Value != "Rust" || !a.Invalid || !r.tt.HasText("Selected: rust · Changes: 1 · Open: false") {
		t.Fatalf("getter overrides/selection: %+v", a)
	}
	click(t, r.tt, "Language")
	renderChoicePopup(t, r, "select")
	clean(t, r.tt)
}

func TestInputMenuPreviewKeepsQueryAndTagEdits(t *testing.T) {
	r := start(t, "input-menu", nil)
	click(t, r.tt, "Project name")
	r.tt.Type("ru")
	r.option(t, "InputMenuOptions", map[string]any{"Invalid": true})
	r.value(t, "customIcons", false)
	r.value(t, "size", "lg")
	if !r.tt.Focused("Project name") {
		t.Fatal("presentation update lost query editor")
	}
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Query: Rust · Selected: rust · IDs: []") {
		t.Fatalf("selection lost: %v", r.tt.Texts())
	}
	r.value(t, "multiple", true)
	click(t, r.tt, "Project name")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("go")
	r.tt.Key(0, ui.KeyEnter)
	if _, ok := r.tt.AccessNamed("Remove Go"); !ok {
		t.Fatal("multiple preview did not create a tag")
	}
	r.tt.Key(0, ui.KeyDown)
	renderChoicePopup(t, r, "input-menu")
	clean(t, r.tt)
}

func TestSelectMenuPreviewCancellationAndRemotePublication(t *testing.T) {
	r := start(t, "select-menu", nil)
	click(t, r.tt, "Languages")
	r.tt.Type("cafe")
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Selected: [] · Changes: 0 · Activations: 0") {
		t.Fatal("protected selection changed")
	}
	r.value(t, "protect", false)
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Selected: [exact] · Changes: 1 · Activations: 1") {
		t.Fatal("unprotected selection failed")
	}
	r.value(t, "color", "warning")
	click(t, r.tt, "Reorder options")
	if !r.tt.HasText("Selected: [exact] · Changes: 1 · Activations: 1") {
		t.Fatal("reorder notified")
	}
	click(t, r.tt, "Languages")
	renderChoicePopup(t, r, "select-menu")
	r.tt.Key(0, ui.KeyEscape)
	r.value(t, "remote", true)
	click(t, r.tt, "Remote options")
	r.tt.Type("first")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("new")
	r.tt.Key(0, ui.KeyEscape)
	click(t, r.tt, "Complete stale request")
	if !r.tt.HasText("Stale result rejected") {
		t.Fatalf("remote simulation accepted stale request: %v", r.tt.Texts())
	}
	click(t, r.tt, "Complete current request")
	click(t, r.tt, "Remote options")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Result: new") {
		t.Fatal("remote publication missing")
	}
	clean(t, r.tt)
}
