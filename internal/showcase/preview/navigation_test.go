package preview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTabsPreviewNativeIdentityAndIndicator(t *testing.T) {
	r := start(t, "tabs", nil)
	r.value(t, "keepMounted", true)
	click(t, r.tt, "Tab draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	for _, key := range []string{"customIndicator", "customItem", "avatar", "icon", "showBadge", "customBadge"} {
		r.value(t, key, true)
	}
	if !r.tt.Focused("Tab draft") {
		t.Fatal("tab metadata edits replaced the panel")
	}
	r.tt.Type("Kept draft")
	click(t, r.tt, "Settings")
	click(t, r.tt, "Overview")
	click(t, r.tt, "Tab draft")
	r.tt.Key(ui.Ctrl, ui.KeyZ)
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Tab draft"); a.Value != "Retained tab draft" {
		t.Fatal("kept preview panel lost undo")
	}
	click(t, r.tt, "Reverse tabs")
	r.value(t, "manual", true)
	if err := r.tt.Focus("Overview"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyHome)
	if !r.tt.Focused("Settings") || !r.tt.HasText("Selected: overview · Changes: 2") {
		t.Fatal("manual native focus changed selection")
	}
	r.tt.Key(0, ui.KeyEnter)
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Selected: settings · Changes: 3") {
		t.Fatal("manual activation count")
	}
	renderChoicePopup(t, r, "tabs")
	r.value(t, "underline", true)
	r.value(t, "vertical", true)
	r.tt.Advance(time.Second)
	renderChoicePopup(t, r, "tabs-underline-vertical")
	clean(t, r.tt)
}

func TestBreadcrumbPreviewNativeLinks(t *testing.T) {
	r := start(t, "breadcrumb", nil)
	r.value(t, "maximum", float64(2))
	r.value(t, "itemUI", true)
	r.value(t, "customSeparator", true)
	click(t, r.tt, "NuxtUI Go")
	r.tt.Key(0, ui.KeySpace)
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Selected: NuxtUI Go · Clicks: 2") {
		t.Fatal("breadcrumb link callback count")
	}
	renderChoicePopup(t, r, "breadcrumb")
	clean(t, r.tt)
}

func TestPaginationPreviewBoundsAndCallbacks(t *testing.T) {
	r := start(t, "pagination", nil)
	click(t, r.tt, "Next page")
	if !r.tt.HasText("Page 6") || !r.tt.HasText("Changes: 1") {
		t.Fatal("pagination action")
	}
	r.value(t, "total", float64(20))
	r.value(t, "customIcons", true)
	r.value(t, "activeColor", "info")
	if !r.tt.HasText("Page 2") || !r.tt.HasText("Changes: 1") {
		t.Fatal("total change did not clamp quietly")
	}
	renderChoicePopup(t, r, "pagination")
	clean(t, r.tt)
}

func TestStepperPreviewContentAndGuards(t *testing.T) {
	r := start(t, "stepper", nil)
	click(t, r.tt, "Step draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.value(t, "vertical", true)
	r.value(t, "itemUI", true)
	if !r.tt.Focused("Step draft") {
		t.Fatal("step presentation replaced content")
	}
	r.tt.Type("Edited step")
	renderChoicePopup(t, r, "stepper")
	click(t, r.tt, "Team")
	r.value(t, "blockReview", true)
	click(t, r.tt, "Review")
	if !r.tt.HasText("Step: team · Changes: 1") {
		t.Fatal("guard failed")
	}
	r.value(t, "blockReview", false)
	click(t, r.tt, "Review")
	if !r.tt.HasText("Step: review · Changes: 2") {
		t.Fatal("accepted step callback count")
	}
	click(t, r.tt, "Reverse steps")
	if !r.tt.HasText("Step: review · Changes: 2") {
		t.Fatal("reorder notified")
	}
	clean(t, r.tt)
}

func TestTimelinePreviewSelectionAndPresentation(t *testing.T) {
	r := start(t, "timeline", nil)
	r.value(t, "followSelection", true)
	r.value(t, "dateStyle", true)
	r.value(t, "avatar", true)
	if err := r.tt.Focus("Built"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Selected: build · Selections: 1") {
		t.Fatal("timeline keyboard callback count")
	}
	renderChoicePopup(t, r, "timeline")
	r.value(t, "horizontal", true)
	r.value(t, "reverse", true)
	if !r.tt.HasText("Selected: build · Selections: 1") {
		t.Fatal("presentation notified")
	}
	renderChoicePopup(t, r, "timeline-horizontal")
	clean(t, r.tt)
}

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
