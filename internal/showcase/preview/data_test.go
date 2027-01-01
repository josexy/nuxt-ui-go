package preview

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestTablePreviewPreservesSelectionAndReportsUserChanges(t *testing.T) {
	r := start(t, "table", nil)
	sorts := r.record(t, "TableOptions.OnSortChange")
	changes := r.record(t, "TableOptions.OnChange")
	click(t, r.tt, "Documentation")
	if !r.tt.HasText("Activated: None") || sorts() != 0 || changes() != 1 {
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
	if !r.tt.HasText("Activated: Documentation") || sorts() != 1 || changes() != 2 {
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
	if !r.tt.HasText("Project 4") || !r.tt.HasText("Activated: Documentation") || sorts() != 1 || changes() != 2 {
		t.Fatalf("appending changed callbacks or lost the row: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}

func TestTablePreviewAppSortIsSilent(t *testing.T) {
	r := start(t, "table", nil)
	sorts := r.record(t, "TableOptions.OnSortChange")
	changes := r.record(t, "TableOptions.OnChange")
	click(t, r.tt, "Sort Project descending")
	if !r.tt.HasText("Sort: name descending · Selected: 0") || sorts() != 0 || changes() != 0 {
		t.Fatalf("app sort: %v", r.tt.Texts())
	}
	click(t, r.tt, "Restore input order")
	if !r.tt.HasText("Sort: none · Selected: 0") || sorts() != 0 || changes() != 0 {
		t.Fatalf("restoring input order: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}

func TestTablePreviewPopupPreservesSelectionAndReturnsFocus(t *testing.T) {
	for _, mode := range []string{"light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			r := start(t, "table", nil)
			sorts := r.record(t, "TableOptions.OnSortChange")
			changes := r.record(t, "TableOptions.OnChange")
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
				if !r.tt.HasText("Activated: Documentation") || sorts() != 0 || changes() != 1 {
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

func TestTreePreviewIndependentSelectionAndPresentation(t *testing.T) {
	r := start(t, "tree", nil)
	changes := r.record(t, "TreeOptions.OnChange")
	r.value(t, "multiple", true)
	r.value(t, "expandClick", false)
	click(t, r.tt, "src")
	click(t, r.tt, "main.go")
	app := r.example.(*treeExample)
	if !app.Selected.PeekHas("src") || !app.Selected.PeekHas("main") || app.Selected.PeekLen() != 2 || changes() != 2 {
		t.Fatal("linked selection")
	}
	r.value(t, "size", "lg")
	r.value(t, "color", "secondary")
	if !r.tt.Focused("Project files") || changes() != 2 {
		t.Fatal("presentation lost focus or notified")
	}
	renderChoicePopup(t, r, "tree-nested")
	r.value(t, "custom", true)
	r.value(t, "nested", false)
	if !r.tt.HasText("Chosen") {
		t.Fatal("custom state getter did not follow")
	}
	renderChoicePopup(t, r, "tree-custom-flat")
	r.value(t, "rtl", true)
	r.value(t, "protect", true)
	click(t, r.tt, "src")
	r.tt.Key(0, ui.KeyRight)
	if !app.Expanded.PeekHas("src") || changes() != 2 {
		t.Fatal("protected node changed")
	}
	renderChoicePopup(t, r, "tree-rtl")
	r.value(t, "disabled", true)
	click(t, r.tt, "theme.go")
	if app.Selected.PeekHas("theme") {
		t.Fatal("disabled selected")
	}
	renderChoicePopup(t, r, "tree-disabled")
	clean(t, r.tt)
}
func TestTreePreviewApplicationLoadingCancellationAndDisposal(t *testing.T) {
	r := start(t, "tree", nil)
	app := r.example.(*treeExample)
	click(t, r.tt, "Remote files")
	if !app.Pending.Peek() {
		t.Fatal("app did not start request")
	}
	click(t, r.tt, "Collapse remote")
	r.tt.Advance(3 * time.Second)
	if app.Pending.Peek() || len(app.Nodes.Peek()[2].Children) != 0 {
		t.Fatal("collapsed request published")
	}
	click(t, r.tt, "Publish cached child")
	if app.Expanded.PeekHas("remote") || len(app.Nodes.Peek()[2].Children) != 1 || r.tt.HasText("downloaded.go") {
		t.Fatal("cached publication reopened branch")
	}
	click(t, r.tt, "Reset remote")
	click(t, r.tt, "Remote files")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Reset remote")
	click(t, r.tt, "Remote files")
	r.tt.Advance(1100 * time.Millisecond)
	if len(app.Nodes.Peek()[2].Children) != 0 {
		t.Fatal("old generation published into replacement")
	}
	r.tt.Advance(time.Second)
	if !r.tt.HasText("downloaded.go") || app.Pending.Peek() {
		t.Fatal("current request missing")
	}
	click(t, r.tt, "downloaded.go")
	click(t, r.tt, "Reset remote")
	if app.Value.Peek() != "" {
		t.Fatal("removed child selection restored")
	}
	click(t, r.tt, "Remote files")
	r.example.Dispose()
	r.example.Dispose()
	r.tt.Advance(3 * time.Second)
	if app.Pending.Peek() || len(app.Nodes.Peek()[2].Children) != 0 {
		t.Fatal("disposed request published")
	}
	clean(t, r.tt)
}

func TestChartPreviewSignalsKindsAndPresentation(t *testing.T) {
	r := start(t, "chart", nil)
	selects := r.record(t, "ChartOptions.OnSelect")
	focuses := r.record(t, "ChartOptions.OnFocusChange")
	legends := r.record(t, "ChartOptions.OnLegendChange")
	app := r.example.(*chartExample)
	click(t, r.tt, "Weekly activity")
	r.tt.Key(0, ui.KeyHome)
	r.tt.Key(0, ui.KeyEnter)
	if app.Chart.Selected.Peek() != 0 || selects() < 1 {
		t.Fatal("chart selection")
	}
	focused, selected := focuses(), selects()
	r.value(t, "palette", true)
	r.value(t, "points", true)
	if !r.tt.Focused("Weekly activity") || app.Chart.Selected.Peek() != 0 {
		t.Fatal("presentation reset focus/selection")
	}
	click(t, r.tt, "Set final selection")
	if app.Chart.Selected.Peek() != 4 || focuses() != focused || selects() != selected {
		t.Fatal("app selection called back")
	}
	renderChoicePopup(t, r, "chart-line")
	for _, kind := range []string{"bar", "area", "scatter", "pie", "donut"} {
		r.value(t, "kind", kind)
		if kind == "bar" || kind == "area" {
			r.option(t, "ChartOptions", map[string]any{"Stack": "nui.ChartStackStandard"})
		}
		if kind == "donut" {
			r.value(t, "center", true)
		}
		click(t, r.tt, "Weekly activity")
		r.tt.Key(0, ui.KeyHome)
		r.tt.Key(0, ui.KeyEnter)
		if kind == "pie" || kind == "donut" {
			if app.Chart.SelectedSlice.Peek() != "go" {
				t.Fatal("typed slice selection")
			}
		}
		renderChoicePopup(t, r, "chart-"+kind)
	}
	click(t, r.tt, "Go")
	if app.Chart.SliceVisible("go") || legends() != 1 {
		t.Fatal("legend")
	}
	click(t, r.tt, "Update data")
	if app.Chart.SliceVisible("go") {
		t.Fatal("data lost visibility")
	}
	r.value(t, "kind", "bar")
	r.value(t, "rtl", true)
	r.tt.Resize(400, 650)
	r.tt.Frame()
	r.tt.Frame()
	click(t, r.tt, "Weekly activity")
	r.tt.Key(0, ui.KeyHome)
	r.tt.Key(0, ui.KeyLeft)
	if app.Chart.Selected.Peek() != 1 {
		t.Fatal("RTL selection")
	}
	renderChoicePopup(t, r, "chart-narrow-rtl")
	click(t, r.tt, "Clear data")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("No chart data") || app.Chart.Selected.Peek() != -1 {
		t.Fatal("empty state")
	}
	renderChoicePopup(t, r, "chart-empty")
	clean(t, r.tt)
}

func TestUploadPreviewAdmissionLayoutsProgressAndLimits(t *testing.T) {
	r := start(t, "file-upload", nil)
	changes := r.record(t, "FileUploadOptions.OnChange")
	rejections := r.record(t, "FileUploadOptions.OnReject")
	app := r.example.(*file_uploadExample)
	wait := func() {
		t.Helper()
		until := time.Now().Add(3 * time.Second)
		for app.Files.Pending() {
			if time.Now().After(until) {
				t.Fatal("preview chooser did not publish")
			}
			time.Sleep(time.Millisecond)
			r.tt.Frame()
		}
	}
	click(t, r.tt, "Project files")
	wait()
	if len(app.Files.Files.Peek()) != 4 || changes() != 1 || rejections() != 1 || app.Rejected.Peek() != "Rejected: application.exe" {
		t.Fatal("sample admission")
	}
	click(t, r.tt, "Project files")
	wait()
	if changes() != 1 {
		t.Fatal("duplicate callback")
	}
	renderChoicePopup(t, r, "upload-list")
	r.value(t, "custom", true)
	r.value(t, "layout", "grid")
	click(t, r.tt, "Start / finish first")
	if app.Files.Files.Peek()[0].Status != nui.UploadRunning || app.Files.Files.Peek()[0].Progress != .5 {
		t.Fatal("start progress")
	}
	renderChoicePopup(t, r, "upload-grid-progress")
	click(t, r.tt, "Cancel README.md")
	if app.Files.Files.Peek()[0].Status != nui.UploadCanceled || changes() != 1 {
		t.Fatal("cancel transport")
	}
	r.value(t, "layout", "list")
	r.value(t, "position", "inside")
	renderChoicePopup(t, r, "upload-inside")
	click(t, r.tt, "Remove README.md")
	if changes() != 2 || !r.tt.Focused("Project files") {
		t.Fatal("inside removal focus")
	}
	r.value(t, "outcome", "error")
	click(t, r.tt, "Project files")
	wait()
	if app.Files.Error.Peek() != "sample selection failed" || changes() != 2 {
		t.Fatal("error result")
	}
	r.value(t, "outcome", "cancel")
	click(t, r.tt, "Project files")
	wait()
	if app.Files.Error.Peek() != "" || len(app.Files.Files.Peek()) != 3 {
		t.Fatal("cancel result")
	}
	r.value(t, "variant", "button")
	renderChoicePopup(t, r, "upload-button")
	click(t, r.tt, "Load 10,000 previews")
	r.value(t, "layout", "grid")
	click(t, r.tt, "Show long error")
	r.tt.Advance(time.Second)
	renderChoicePopup(t, r, "upload-grid-long-error")
	if len(app.Files.Files.Peek()) != 10000 {
		t.Fatal("large sample")
	}
	r.value(t, "previewHeight", float64(0))
	if _, ok := r.tt.AccessNamed("File previews"); ok {
		t.Fatal("zero viewport")
	}
	r.value(t, "previewHeight", float64(320))
	r.value(t, "disabled", true)
	before := changes()
	click(t, r.tt, "Remove Sample 00000.txt")
	if changes() != before {
		t.Fatal("disabled removal")
	}
	r.tt.SetPreferences(ui.Preferences{TextScale: 1.25})
	renderChoicePopup(t, r, "upload-disabled-scaled")
	clean(t, r.tt)
}
