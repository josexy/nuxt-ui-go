package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCollapsiblePreviewKeptEditorAndDisabledHeading(t *testing.T) {
	r := start(t, "collapsible", nil)
	r.value(t, "keepMounted", true)
	click(t, r.tt, "Disclosure draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.value(t, "label", "More settings")
	r.value(t, "trailingIcon", true)
	if !r.tt.Focused("Disclosure draft") {
		t.Fatal("presentation replaced the editor")
	}
	r.tt.Type("Edited draft")
	click(t, r.tt, "More settings")
	r.tt.Advance(time.Second)
	if _, ok := r.tt.AccessNamed("Disclosure draft"); ok {
		t.Fatal("hidden editor reachable")
	}
	r.tt.Key(0, ui.KeySpace)
	r.tt.Advance(time.Second)
	click(t, r.tt, "Disclosure draft")
	r.tt.Key(ui.Ctrl, ui.KeyZ)
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Disclosure draft"); a.Value != "Retained disclosure draft" {
		t.Fatal("kept draft lost undo history")
	}
	r.value(t, "disabled", true)
	click(t, r.tt, "Body action")
	if !r.tt.HasText("Open: true · Changes: 2 · Actions: 1") {
		t.Fatal("disabled heading disabled body or callback count changed")
	}
	renderChoicePopup(t, r, "collapsible")
	click(t, r.tt, "Toggle open externally")
	if !r.tt.HasText("Open: false · Changes: 2 · Actions: 1") {
		t.Fatal("external close notified")
	}
	clean(t, r.tt)
}

func TestAccordionPreviewStableRowsAndNativeKeys(t *testing.T) {
	r := start(t, "accordion", nil)
	r.value(t, "keepMounted", true)
	click(t, r.tt, "Accordion draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.value(t, "itemUI", true)
	r.value(t, "itemTrailingIcon", true)
	if !r.tt.Focused("Accordion draft") {
		t.Fatal("item presentation replaced content")
	}
	r.tt.Type("Edited accordion")
	click(t, r.tt, "Reverse sections")
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Accordion draft"); a.Value != "Edited accordion" {
		t.Fatal("reorder lost draft")
	}
	renderChoicePopup(t, r, "accordion")
	r.value(t, "disabledUsage", true)
	if err := r.tt.Focus("Installation"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyHome)
	if !r.tt.Focused("Heading without content") {
		t.Fatal("native Home ignored reordered headings")
	}
	r.tt.Key(0, ui.KeyDown)
	if !r.tt.Focused("Installation") {
		t.Fatal("native Down did not skip disabled row")
	}
	r.tt.Key(0, ui.KeySpace)
	r.tt.Advance(time.Second)
	r.tt.Key(0, ui.KeySpace)
	r.tt.Advance(time.Second)
	click(t, r.tt, "Accordion draft")
	r.tt.Key(ui.Ctrl, ui.KeyZ)
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Accordion draft"); a.Value != "Retained accordion draft" {
		t.Fatal("kept body lost history")
	}
	click(t, r.tt, "Body action")
	if !r.tt.HasText("Open IDs: [install] · Changes: 2 · Actions: 1") {
		t.Fatalf("callbacks: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}
