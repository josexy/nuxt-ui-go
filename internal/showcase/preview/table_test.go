package preview

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func TestTablePreviewPreservesSelectionAndReportsUserChanges(t *testing.T) {
	r := start(t, "table", nil)
	click(t, r.tt, "Documentation")
	if !r.tt.HasText("Sort changes: 0 · Table changes: 1 · Activated: None") {
		t.Fatalf("selection callbacks: %v", r.tt.Texts())
	}
	for _, a := range r.tt.AccessAll() {
		if a.Role == ui.RoleColumnHeader && strings.HasPrefix(a.Name, "Project") {
			r.tt.ClickAt(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + a.Bounds.H/2})
			break
		}
	}
	click(t, r.tt, "Documentation")
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Sort changes: 1 · Table changes: 2 · Activated: Documentation") {
		t.Fatalf("sort and activation: %v", r.tt.Texts())
	}
	before := r.tt.Stats().Made
	r.set(t, func(s *showcase.Settings) { s.Mode, s.Primary, s.Locale = "dark", "red", "zh-Hans" })
	r.value(t, "rowHeight", float64(24))
	if r.tt.Stats().Made != before {
		t.Fatal("appearance or row height remade the preview")
	}
	selected, ok := r.tt.AccessByRole(ui.RoleRow, "Documentation")
	if !ok || !selected.Selected {
		t.Fatal("parameter changes discarded the selection")
	}
	click(t, r.tt, "Add a project")
	if !r.tt.HasText("Project 4") || !r.tt.HasText("Sort changes: 1 · Table changes: 2 · Activated: Documentation") {
		t.Fatalf("appending changed callbacks or lost the row: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}

func TestTablePreviewAppSortIsSilent(t *testing.T) {
	r := start(t, "table", nil)
	click(t, r.tt, "Sort Project descending")
	if !r.tt.HasText("Sort: name descending · Selected: 0") || !r.tt.HasText("Sort changes: 0 · Table changes: 0 · Activated: None") {
		t.Fatalf("app sort: %v", r.tt.Texts())
	}
	click(t, r.tt, "Restore input order")
	if !r.tt.HasText("Sort: none · Selected: 0") || !r.tt.HasText("Sort changes: 0 · Table changes: 0 · Activated: None") {
		t.Fatalf("restoring input order: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}

func TestTablePreviewPopupPreservesSelectionAndReturnsFocus(t *testing.T) {
	for _, mode := range []string{"light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			r := start(t, "table", nil)
			r.set(t, func(s *showcase.Settings) { s.Mode = mode })
			click(t, r.tt, "Documentation")
			for _, closeWithEscape := range []bool{true, false} {
				click(t, r.tt, "Open table popup")
				if !r.tt.Focused("Close table popup") {
					t.Fatal("the popup did not receive focus")
				}
				selected, ok := r.tt.AccessByRole(ui.RoleRow, "Documentation")
				if !ok || !selected.Selected {
					t.Fatal("opening the popup lost the selected project")
				}
				if closeWithEscape {
					r.tt.Key(0, ui.KeyEscape)
				} else {
					click(t, r.tt, "Close table popup")
				}
				if r.tt.HasText("Close table popup") {
					t.Fatal("the closed popup still shows")
				}
				r.tt.Key(0, ui.KeyEnter)
				if !r.tt.HasText("Sort changes: 0 · Table changes: 1 · Activated: Documentation") {
					t.Fatalf("focus or callbacks after popup close: %v", r.tt.Texts())
				}
			}
			clean(t, r.tt)
		})
	}
}

func TestTablePreviewSeparatorSlot(t *testing.T) {
	if !slices.Contains(showcase.SlotsOf("TableOptions"), "separator") {
		t.Fatal("the slot editor omits the header divider")
	}
	for _, background := range []string{"#ff00ff", "Info"} {
		t.Run(background, func(t *testing.T) {
			r := start(t, "table", nil)
			before := slices.Clone(r.tt.Image().Pix)
			r.option(t, "TableOptions", map[string]any{"Slots": map[string]any{"separator": map[string]any{"Background": background}}})
			if slices.Equal(before, r.tt.Image().Pix) {
				t.Fatal("the separator slot changed no pixels")
			}
			_, full, err := r.demo.Source(r.cfg.Settings())
			if err != nil || !strings.Contains(full, "nui.SeparatorSlot") || !strings.Contains(full, "s.Background") {
				t.Fatalf("separator source: %v\n%s", err, full)
			}
			clean(t, r.tt)
		})
	}
}
