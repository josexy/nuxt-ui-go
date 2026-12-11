package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func TestDropdownMenuPreviewSearchChecksAndSubmenu(t *testing.T) {
	r := start(t, "dropdown-menu", nil)
	r.value(t, "filter", true)
	click(t, r.tt, "Actions")
	r.tt.Advance(time.Second)
	r.tt.Type("copy")
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Duplicate") || !r.tt.HasText("Actions: 1 · Checked changes: 0 · Open changes: 2") {
		t.Fatalf("filter action: %v", r.tt.Texts())
	}
	r.value(t, "filter", false)
	r.value(t, "subFilter", true)
	click(t, r.tt, "Actions")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Pinned")
	r.value(t, "customIcons", true)
	renderChoicePopup(t, r, "dropdown-menu")
	if !r.tt.HasText("Actions: 2 · Checked changes: 1 · Open changes: 3") {
		t.Fatalf("checked action: %v", r.tt.Texts())
	}
	click(t, r.tt, "Export")
	r.tt.Advance(time.Second)
	if !r.tt.Focused("Export search") {
		t.Fatal("submenu filter not focused")
	}
	r.tt.Type("json")
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.Focused("Actions") || !r.tt.HasText("Actions: 3 · Checked changes: 1 · Open changes: 4") {
		t.Fatal("submenu action/focus")
	}
	clean(t, r.tt)
}

func TestMenuDescriptorEditorReachesMemoAndSubmenu(t *testing.T) {
	r := start(t, "dropdown-menu", nil)
	r.set(t, func(s *showcase.Settings) {
		s.Options["DropdownMenuItems"] = []any{map[string]any{
			"ID": "custom", "Label": "Custom parent",
			"Children": []any{map[string]any{"ID": "leaf", "Label": "Leaf command"}},
			"Content":  map[string]any{"Filter": true, "Width": float64(240), "FilterInput": map[string]any{"Label": "Configured search"}},
		}}
	})
	click(t, r.tt, "Actions")
	r.tt.Advance(time.Second)
	if r.tt.HasText("Edit") {
		t.Fatal("memo descriptor override did not reach the menu")
	}
	click(t, r.tt, "Custom parent")
	r.tt.Advance(time.Second)
	if !r.tt.Focused("Configured search") || !r.tt.HasText("Leaf command") {
		t.Fatal("nested descriptor fields did not reach submenu")
	}
	clean(t, r.tt)
}

func TestContextMenuPreviewKeepsTargetClicksAndNativeCommands(t *testing.T) {
	r := start(t, "context-menu", func() { ui.Current().SetMenuPresentation(ui.PopoverMenus) })
	a, _ := r.tt.AccessNamed("Right click here")
	r.tt.RightClickAt(a.Bounds.Center())
	r.tt.Advance(time.Second)
	renderChoicePopup(t, r, "context-menu")
	click(t, r.tt, "Duplicate")
	r.value(t, "disabledMenu", true)
	click(t, r.tt, "Right click here")
	r.tt.RightClickAt(a.Bounds.Center())
	if !r.tt.HasText("Target clicks: 1") || !r.tt.HasText("Actions: 1 · Checked changes: 0 · Open changes: 2") {
		t.Fatal("disabled context target lost its click handler")
	}
	r.value(t, "disabledMenu", false)
	if err := r.tt.Focus("Plain commands"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(ui.Shift, ui.KeyF10)
	r.tt.Advance(time.Second)
	click(t, r.tt, "Duplicate command")
	if !r.tt.HasText("Plain actions: 1 · Result: Duplicated · Pinned: false") {
		t.Fatal("native command callback did not run once")
	}
	clean(t, r.tt)
}
