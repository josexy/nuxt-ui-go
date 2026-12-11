package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestChartPreviewSignalsKindsAndPresentation(t *testing.T) {
	r := start(t, "chart", nil)
	app := r.example.(*chartExample)
	click(t, r.tt, "Weekly activity")
	r.tt.Key(0, ui.KeyHome)
	r.tt.Key(0, ui.KeyEnter)
	if app.Chart.Selected.Peek() != 0 || app.Selections.Peek() < 1 {
		t.Fatal("chart selection")
	}
	focuses, selections := app.Focuses.Peek(), app.Selections.Peek()
	r.value(t, "palette", true)
	r.value(t, "points", true)
	if !r.tt.Focused("Weekly activity") || app.Chart.Selected.Peek() != 0 {
		t.Fatal("presentation reset focus/selection")
	}
	click(t, r.tt, "Set final selection")
	if app.Chart.Selected.Peek() != 4 || app.Focuses.Peek() != focuses || app.Selections.Peek() != selections {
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
	if app.Chart.SliceVisible("go") || app.Legends.Peek() != 1 {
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
