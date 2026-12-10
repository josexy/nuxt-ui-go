package preview

import (
	"testing"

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
