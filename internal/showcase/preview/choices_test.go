package preview

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

// The Listbox preview connects its callbacks, keeps the selection by ID
// as the items reorder and the look changes, follows the switch that
// cancels Café, and chooses several with Multiple; another preview keeps
// its own data.
func TestListboxPreviewChoosesFiltersAndReorders(t *testing.T) {
	r := start(t, "listbox", nil)
	click(t, r.tt, "Go")
	if !r.tt.HasText("Selected: [go] · Changes: 1 · Activations: 1") {
		t.Fatalf("clicking Go: %v", r.tt.Texts())
	}
	before := named(t, r.tt, "Go")
	click(t, r.tt, "Reorder options")
	if named(t, r.tt, "Go") == before || !r.tt.HasText("Selected: [go] · Changes: 1 · Activations: 1") {
		t.Fatal("reordering did not move Go, or lost its selection")
	}
	if n := made(r.tt, func() {
		r.set(t, func(st *showcase.Settings) { st.Values["size"], st.Values["color"], st.Mode = "lg", "error", "dark" })
	}); n != 0 {
		t.Errorf("a new look made %d nodes", n)
	}
	if named(t, r.tt, "TypeScript").Y >= named(t, r.tt, "Go").Y {
		t.Fatal("a new look put the app's items back in their first order")
	}
	click(t, r.tt, "Filter languages")
	r.tt.Type("cafe")
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Queries: 1 · Highlights: 1 · Attempts: 1") || !r.tt.HasText("Selected: [go] · Changes: 1 · Activations: 1") {
		t.Fatalf("Enter on the protected Café: %v", r.tt.Texts())
	}
	r.value(t, "protect", false)
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Selected: [exact] · Changes: 2 · Activations: 2") {
		t.Fatalf("Enter on Café unprotected: %v", r.tt.Texts())
	}
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Key(0, ui.KeyBackspace)
	r.value(t, "multiple", true)
	click(t, r.tt, "Rust")
	click(t, r.tt, "TypeScript")
	if !r.tt.HasText("Selected: [rust typescript] · Changes: 4 · Activations: 4") {
		t.Fatalf("Multiple: %v", r.tt.Texts())
	}
	other := start(t, "listbox", nil)
	if !other.tt.HasText("Selected: [] · Changes: 0 · Activations: 0") {
		t.Fatalf("another preview shared the first one's data: %v", other.tt.Texts())
	}
	clean(t, r.tt)
}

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

func TestCommandPreviewLocalAndExternalResults(t *testing.T) {
	r := start(t, "command-palette", nil)
	app := r.example.(*command_paletteExample)
	click(t, r.tt, "Open commands")
	renderChoicePopup(t, r, "command-local")
	r.tt.Type("invoice")
	if !r.tt.HasText("Create document") || r.tt.HasText("Service status") {
		t.Fatal(r.tt.Texts())
	}
	r.value(t, "size", "lg")
	if !r.tt.Focused("Search Command palette") || app.Query.Peek() != "invoice" {
		t.Fatal("presentation lost editor")
	}
	renderChoicePopup(t, r, "command-match")
	r.tt.Key(0, ui.KeyEnter)
	if app.Calls.Peek() != 1 || app.Open.Peek() {
		t.Fatal("activation")
	}
	app.Query.Set("")
	click(t, r.tt, "Open commands")
	click(t, r.tt, "Appearance options")
	if app.Parent.Peek() != "appearance" || !r.tt.HasText("Dark workspace") {
		t.Fatal("nested level")
	}
	renderChoicePopup(t, r, "command-nested")
	r.tt.Key(0, ui.KeyBackspace)
	r.tt.Key(0, ui.KeyEnd)
	r.tt.Key(0, ui.KeyEnter)
	if app.Calls.Peek() != 1 || !app.Open.Peek() || app.Status.Peek() != "Activation prevented" {
		t.Fatal("cancelled action")
	}
	r.value(t, "manual", true)
	click(t, r.tt, "Complete search")
	click(t, r.tt, "Search Command palette")
	r.tt.Type("invoice")
	r.tt.Type("x")
	click(t, r.tt, "Try stale result")
	if app.Status.Peek() != "Stale result rejected" || !app.Results.Peek().Pending {
		t.Fatal("obsolete publication accepted")
	}
	click(t, r.tt, "File Create document Local")
	if app.Calls.Peek() != 1 {
		t.Fatal("pending result activated")
	}
	click(t, r.tt, "Fail search")
	if !r.tt.HasText("Search unavailable") {
		t.Fatal("error missing")
	}
	renderChoicePopup(t, r, "command-error")
	app.Query.Set("Local")
	r.tt.Frame()
	click(t, r.tt, "Complete search")
	click(t, r.tt, "File Create document Local")
	if app.Calls.Peek() != 2 || app.Open.Peek() {
		t.Fatal("current publication")
	}
	app.Query.Set("")
	click(t, r.tt, "Open commands")
	before := app.Results.Peek()
	r.example.Dispose()
	click(t, r.tt, "Complete search")
	if got := app.Results.Peek(); !got.Pending || got.Query != before.Query || len(got.Items) != 0 {
		t.Fatal("disposed example published")
	}
	clean(t, r.tt)
}
