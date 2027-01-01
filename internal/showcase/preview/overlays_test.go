package preview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func TestModalPreviewKeepsDraftAndDismissalCounts(t *testing.T) {
	r := start(t, "modal", nil)
	closes := r.record(t, "ModalOptions.OnClose")
	prevented := r.record(t, "ModalOptions.OnClosePrevent")
	click(t, r.tt, "Open dialog")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Project name")
	r.tt.Type("Persisted project")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.value(t, "label", "Revised project")
	r.value(t, "longBody", true)
	r.value(t, "fullscreen", true)
	r.value(t, "dismissible", false)
	r.tt.Type("Kept selection")
	r.tt.Key(0, ui.KeyEscape)
	a, _ := r.tt.AccessNamed("Project name")
	if !r.tt.Focused("Project name") || a.Value != "Kept selection" {
		t.Fatalf("preview reconfiguration lost editor focus or selected draft: %+v", a)
	}
	r.value(t, "fullscreen", false)
	r.value(t, "longBody", false)
	renderChoicePopup(t, r, "modal")
	click(t, r.tt, "Close Revised project")
	r.tt.Advance(time.Second)
	if !r.tt.Focused("Open dialog") || closes() != 1 || prevented() != 1 {
		t.Fatalf("dismissal notifications/return focus: %d closes, %d prevented", closes(), prevented())
	}
	click(t, r.tt, "Open dialog")
	r.tt.Advance(time.Second)
	a, _ = r.tt.AccessNamed("Project name")
	if a.Value != "Kept selection" {
		t.Fatal("reopening lost app-owned draft")
	}
	click(t, r.tt, "Save")
	r.tt.Advance(time.Second)
	if closes() != 1 || prevented() != 1 {
		t.Fatal("application close manufactured a notification")
	}
	clean(t, r.tt)
}

func TestSlideoverPreviewKeepsDraftAcrossGeometryChanges(t *testing.T) {
	r := start(t, "slideover", nil)
	closes := r.record(t, "SlideoverOptions.OnClose")
	prevented := r.record(t, "SlideoverOptions.OnClosePrevent")
	click(t, r.tt, "Open panel")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Panel draft")
	r.tt.Type("Sheet draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.value(t, "side", "left")
	r.value(t, "customExtent", true)
	r.value(t, "extent", float64(350))
	r.value(t, "inset", true)
	r.value(t, "customBackdrop", true)
	r.tt.Type("Kept sheet")
	a, _ := r.tt.AccessNamed("Panel draft")
	if !r.tt.Focused("Panel draft") || a.Value != "Kept sheet" {
		t.Fatal("sheet geometry replaced editor")
	}
	renderChoicePopup(t, r, "slideover")
	r.tt.Key(0, ui.KeyEscape)
	r.tt.Advance(time.Second)
	if !r.tt.Focused("Open panel") || closes() != 1 || prevented() != 0 {
		t.Fatal("sheet dismissal/focus restoration failed")
	}
	clean(t, r.tt)
}

func TestTooltipPreviewUsesNativeTimingAndBoundPresentation(t *testing.T) {
	r := start(t, "tooltip", nil)
	a, ok := r.tt.AccessNamed("Hover or focus")
	if !ok {
		t.Fatal("tooltip anchor missing")
	}
	r.tt.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Search this workspace") {
		t.Fatal("native hover did not show help")
	}
	r.value(t, "label", "Updated native help")
	r.value(t, "maxWidth", float64(280))
	r.value(t, "styled", true)
	renderChoicePopup(t, r, "tooltip")
	if !r.tt.HasText("Updated native help") {
		t.Fatal("tooltip presentation did not bind")
	}
	r.value(t, "disabled", true)
	if r.tt.HasText("Updated native help") {
		t.Fatal("disabled tip stayed visible")
	}
	clean(t, r.tt)
}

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

func TestPopoverPreviewOutsidePress(t *testing.T) {
	r := start(t, "popover", nil)
	defer clean(t, r.tt)
	const outside = "Disable popup motion"
	open := func() {
		t.Helper()
		click(t, r.tt, "Open details")
		r.tt.Advance(time.Second)
		if !r.tt.HasText("Additional information") {
			t.Fatal("popover did not open")
		}
	}
	open()
	r.value(t, "swallowOutside", true)
	click(t, r.tt, outside)
	if !r.tt.Checked(outside) || r.tt.HasText("Additional information") {
		t.Fatal("the current panel should still pass the click to the switch")
	}
	open()
	click(t, r.tt, outside)
	if !r.tt.Checked(outside) || r.tt.HasText("Additional information") {
		t.Fatal("the next panel should close without toggling the switch")
	}
	fragment, program, err := r.demo.Source(r.cfg.Settings())
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{fragment, program} {
		if !strings.Contains(src, "SwallowOutside: true") {
			t.Fatalf("missing click setting in copied example:\n%s", src)
		}
	}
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

func TestDropdownMenuPreviewSearchChecksAndSubmenu(t *testing.T) {
	r := start(t, "dropdown-menu", nil)
	opens := r.record(t, "MenuOptions.OnOpenChange")
	app := r.example.(*dropdown_menuExample)
	r.value(t, "filter", true)
	click(t, r.tt, "Actions")
	r.tt.Advance(time.Second)
	r.tt.Type("copy")
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Duplicate") || opens() != 2 {
		t.Fatalf("filter action: %v", r.tt.Texts())
	}
	r.value(t, "filter", false)
	r.value(t, "subFilter", true)
	click(t, r.tt, "Actions")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Pinned")
	r.value(t, "customIcons", true)
	renderChoicePopup(t, r, "dropdown-menu")
	if !app.Pinned.Peek() || app.Action.Peek() != "Pinned" || opens() != 3 {
		t.Fatalf("checked action: %v", r.tt.Texts())
	}
	click(t, r.tt, "Export")
	r.tt.Advance(time.Second)
	if !r.tt.Focused("Export search") {
		t.Fatal("submenu filter not focused")
	}
	r.tt.Type("json")
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.Focused("Actions") || !r.tt.HasText("JSON") || opens() != 4 {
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
	opens := r.record(t, "MenuOptions.OnOpenChange")
	a, _ := r.tt.AccessNamed("Right click here")
	r.tt.RightClickAt(a.Bounds.Center())
	r.tt.Advance(time.Second)
	renderChoicePopup(t, r, "context-menu")
	click(t, r.tt, "Duplicate")
	r.value(t, "disabledMenu", true)
	click(t, r.tt, "Right click here")
	r.tt.RightClickAt(a.Bounds.Center())
	if !r.tt.HasText("Target clicked") || opens() != 2 {
		t.Fatal("disabled context target lost its click handler")
	}
	r.value(t, "disabledMenu", false)
	if err := r.tt.Focus("Plain commands"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(ui.Shift, ui.KeyF10)
	r.tt.Advance(time.Second)
	click(t, r.tt, "Duplicate command")
	if !r.tt.HasText("Duplicated") {
		t.Fatal("native command callback did not run")
	}
	clean(t, r.tt)
}

func TestMotionDrawerPreviewResizeAndDraft(t *testing.T) {
	r := start(t, "drawer", nil)
	closes := r.record(t, "DrawerOptions.OnClose")
	prevented := r.record(t, "DrawerOptions.OnClosePrevent")
	app := r.example.(*drawerExample)
	click(t, r.tt, "Open drawer")
	click(t, r.tt, "Drawer draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("Saved drawer draft")
	r.option(t, "DrawerOptions", map[string]any{"MinExtent": 200, "MaxExtent": 360})
	a, ok := r.tt.AccessNamed("Resize Quick actions")
	if !ok || a.Min != 200 || a.Max != 360 || a.Now != 320 {
		t.Fatalf("preview range %+v", a)
	}
	p := a.Bounds.Center()
	r.tt.Drag(p, ui.Point{X: p.X, Y: p.Y - 80})
	if a, _ := r.tt.AccessNamed("Resize Quick actions"); a.Now != 360 {
		t.Fatalf("handle did not resize up to the configured limit %+v", a)
	}
	r.option(t, "DrawerOptions", nil)
	r.value(t, "extent", float64(420))
	r.value(t, "custom", true)
	r.value(t, "inset", true)
	r.value(t, "label", "Updated actions")
	if a, _ := r.tt.AccessNamed("Resize Updated actions"); a.Now != 420 {
		t.Fatalf("live extent did not replace the gesture %+v", a)
	}
	if !r.tt.Focused("Drawer draft") || app.Draft.Peek() != "Saved drawer draft" {
		t.Fatal("live sheet options lost draft")
	}
	renderChoicePopup(t, r, "drawer-inset")
	r.value(t, "dismissible", false)
	r.tt.Key(0, ui.KeyEscape)
	if !app.Open.Peek() || prevented() != 1 {
		t.Fatal("close prevention")
	}
	click(t, r.tt, "Done")
	r.tt.Advance(time.Second)
	if app.Open.Peek() || closes() != 0 || !r.tt.Focused("Open drawer") {
		t.Fatal("silent program close/focus")
	}
	click(t, r.tt, "Open drawer")
	if app.Draft.Peek() != "Saved drawer draft" {
		t.Fatal("durable draft")
	}
	r.value(t, "handle", false)
	r.value(t, "close", true)
	renderChoicePopup(t, r, "drawer-close-button")
	click(t, r.tt, "Close Updated actions")
	if app.Open.Peek() || closes() != 1 {
		t.Fatal("explicit close")
	}
	clean(t, r.tt)
}
