//go:build nui_legacy

package preview

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestAlertPreviewActionsCloseAndLayout(t *testing.T) {
	tester, cfg := exampleTester(t, "alert")
	clickExample(t, tester, "Review changes")
	if !tester.HasText("Reviewed 1 times; closed 0 times") {
		t.Fatal("action count did not update")
	}
	cfg.Values["avatar"], cfg.Values["orientation"] = true, "horizontal"
	tester.Frame()
	if !tester.HasText("Ada Lovelace") || !tester.Focused("Review changes") {
		t.Fatal("avatar/direction change did not preserve action focus")
	}
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Reviewed 2 times; closed 0 times") {
		t.Fatal("retained action focus did not activate once")
	}
	label := "Dismiss " + cfg.String("label")
	cfg.Values["closeDisabled"] = true
	tester.Frame()
	clickExample(t, tester, label)
	if !tester.HasText("Review changes") {
		t.Fatal("disabled close hid notice")
	}
	cfg.Values["closeDisabled"], cfg.Values["customCloseIcon"] = false, true
	tester.Frame()
	clickExample(t, tester, label)
	if tester.HasText("Review changes") || !tester.HasText("Reviewed 2 times; closed 1 times") {
		t.Fatal("close did not hide notice and notify once")
	}
	clickExample(t, tester, "Reopen notice")
	if !tester.HasText("Review changes") || !tester.HasText("Reviewed 2 times; closed 1 times") {
		t.Fatal("reopen discarded action state")
	}
	cfg.Values["closable"] = false
	tester.Frame()
	if tester.HasText(label) {
		t.Fatal("disabling close did not remove close button")
	}
}

func TestAvatarPreviewFallbacksAndImageResize(t *testing.T) {
	tester, cfg := exampleTester(t, "avatar")
	if !tester.HasText("AL") {
		t.Fatal("initials missing")
	}
	cfg.Values["text"] = "+12"
	tester.Frame()
	if !tester.HasText("+12") || tester.HasText("AL") {
		t.Fatal("literal fallback did not replace initials")
	}
	cfg.Values["icon"] = "user"
	tester.Frame()
	if tester.HasText("+12") {
		t.Fatal("icon did not replace fallback text")
	}
	cfg.Values["chip"], cfg.Values["enlarge"] = true, true
	cfg.Options = map[string]any{"AvatarOptions": map[string]any{"Image": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGP4z8DwHwAFAAH/iZk9HQAAAABJRU5ErkJggg=="}}
	tester.Frame()
	r, ok := tester.Find(cfg.String("label"))
	if !ok || r.W != 64 || r.H != 64 {
		t.Fatalf("custom root dimensions=%+v", r)
	}
	// The sample is opaque red. It must reach beyond the old fixed 32 DIP image.
	for _, offset := range []int{8, 56} {
		pixel := tester.Image().RGBAAt(int(r.X)+offset, int(r.Y)+32)
		if pixel.R != 255 || pixel.G != 0 || pixel.B != 0 {
			t.Fatalf("image does not fill resized root at %d: %v", offset, pixel)
		}
	}
	cfg.Values["enlarge"], cfg.Values["chip"] = false, false
	tester.Frame()
	if r, _ := tester.Find(cfg.String("label")); r.W != 32 || r.H != 32 {
		t.Fatalf("reset did not restore MD size: %+v", r)
	}
}

func TestAvatarGroupPreviewReorderAndZeroLimit(t *testing.T) {
	tester, cfg := exampleTester(t, "avatar-group")
	if !tester.HasText("1 more person") || tester.HasText("Lin Chen") {
		t.Fatal("default maximum did not show two avatars and overflow")
	}
	clickExample(t, tester, "Reverse avatars")
	if !tester.HasText("Lin Chen") || tester.HasText("Ada Lovelace") {
		t.Fatal("reorder did not change visible members")
	}
	cfg.Values["maximum"], cfg.Values["memberStyle"] = float64(0), true
	tester.Frame()
	if !tester.HasText("Ada Lovelace") || tester.HasText("1 more person") {
		t.Fatal("maximum zero did not restore all members")
	}
	a, _ := tester.Find("Ada Lovelace")
	l, _ := tester.Find("Lin Chen")
	if l.X >= a.X {
		t.Fatal("live option changes discarded reversed order")
	}
}

func TestBadgePreviewAvatarAndAutomaticSquare(t *testing.T) {
	tester, cfg := exampleTester(t, "badge")
	cfg.Values["avatar"] = true
	tester.Frame()
	if !tester.HasText("Ada Lovelace") {
		t.Fatal("avatar control did not display badge avatar")
	}
	cfg.Values["icon"] = "check"
	tester.Frame()
	if tester.HasText("Ada Lovelace") {
		t.Fatal("leading icon did not replace avatar")
	}
	cfg.Values["label"] = ""
	tester.Frame()
	r, ok := tester.Find("Badge preview")
	if !ok || r.W != 24 || r.H != 24 {
		t.Fatalf("empty MD badge is not square: %+v", r)
	}
}

func TestButtonPreviewAvatarAndLoaderPriority(t *testing.T) {
	tester, cfg := exampleTester(t, "button")
	cfg.Values["avatar"] = true
	tester.Frame()
	if !tester.HasText("Ada Lovelace") {
		t.Fatal("avatar control did not display an avatar")
	}
	clickExample(t, tester, cfg.String("label"))
	if !tester.HasText("Clicked 1 times") {
		t.Fatal("avatar action was not reported")
	}
	cfg.Values["icon"] = "check"
	tester.Frame()
	if tester.HasText("Ada Lovelace") {
		t.Fatal("leading icon did not replace avatar")
	}
	cfg.Values["icon"], cfg.Values["loading"] = "none", true
	tester.Frame()
	if tester.HasText("Ada Lovelace") {
		t.Fatal("leading loader did not replace avatar")
	}
	cfg.Values["loadingTrailing"] = true
	tester.Frame()
	if !tester.HasText("Ada Lovelace") {
		t.Fatal("trailing loader removed avatar")
	}
	clickExample(t, tester, cfg.String("label"))
	if !tester.HasText("Clicked 1 times") {
		t.Fatal("loading action changed click count")
	}
	cfg.Values["loading"] = false
	tester.Frame()
	clickExample(t, tester, cfg.String("label"))
	if !tester.HasText("Clicked 2 times") {
		t.Fatal("completed loading did not restore action")
	}
}

func TestChipPreviewHostVisibilityAndStandalone(t *testing.T) {
	tester, cfg := exampleTester(t, "chip")
	host := "Notifications " + cfg.String("label")
	clickExample(t, tester, host)
	cfg.Values["hidden"] = true
	tester.Frame()
	if !tester.Focused(host) {
		t.Fatal("hiding the chip discarded host focus")
	}
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Host actions: 2") {
		t.Fatal("host action did not remain active")
	}
	cfg.Values["hidden"], cfg.Values["standalone"], cfg.Values["styledText"] = false, true, true
	cfg.Values["label"] = "999+"
	tester.Frame()
	if tester.HasText(host) || !tester.HasText("999+") || !tester.HasText("Host actions: 2") {
		t.Fatal("standalone chip did not replace host or preserve action count")
	}
	cfg.Values["hidden"] = true
	tester.Frame()
	if tester.HasText("999+") {
		t.Fatal("hidden standalone chip is still visible")
	}
}

func TestCheckboxIconControlsPreserveSelectionAndCallbackCounts(t *testing.T) {
	tester, cfg := exampleTester(t, "checkbox")
	before := slices.Clone(tester.Image().Pix)
	cfg.Values["customIcons"] = true
	tester.Frame()
	if bytes.Equal(before, tester.Image().Pix) || !tester.HasText("Changes: 0 / 0") {
		t.Fatal("custom mixed icon did not change the preview independently of selection")
	}
	cfg.Values["variant"], cfg.Values["indicator"] = "card", "hidden"
	tester.Frame()
	clickExample(t, tester, cfg.String("label"))
	clickExample(t, tester, "Mixed selection")
	if !tester.HasText("Enabled: true") || !tester.HasText("Changes: 1 / 1") {
		t.Fatal("hidden indicator selection was not reported exactly once")
	}
	cfg.Values["customIcons"] = false
	tester.Frame()
	if !tester.Focused("Mixed selection") || !tester.HasText("Changes: 1 / 1") {
		t.Fatal("icon update reset focus or emitted selection callbacks")
	}
	tester.Key(0, ui.KeySpace)
	if !tester.HasText("Changes: 1 / 2") {
		t.Fatal("Space did not change the mixed control once")
	}
	clickExample(t, tester, "Reset mixed state")
	if !tester.HasText("Changes: 1 / 2") {
		t.Fatal("external state reset emitted a user callback")
	}
	demo, _ := showcase.Find("checkbox")
	if _, _, err := demo.Source(*cfg); err != nil {
		t.Fatalf("configured preview cannot produce its standalone source: %v", err)
	}
}

func TestSharedChoiceFieldsMatchTheirDocumentedEffects(t *testing.T) {
	for _, id := range []string{"checkbox", "switch"} {
		t.Run(id+"/Loading", func(t *testing.T) {
			tester, cfg := exampleTester(t, id)
			cfg.Options = map[string]any{"ToggleOptions": map[string]any{"Loading": true}}
			tester.Frame()
			clickExample(t, tester, cfg.String("label"))
			want := "Enabled: true"
			if id == "switch" {
				want = "Enabled: false"
			}
			if !tester.HasText(want) {
				t.Fatalf("Loading does not match its component description: %v", tester.Texts())
			}
			if id == "switch" {
				cfg.Options["ToggleOptions"] = map[string]any{"Loading": false}
				tester.Frame()
				clickExample(t, tester, cfg.String("label"))
				if !tester.HasText("Enabled: true") {
					t.Fatal("explicit false did not restore switching")
				}
			}
		})
	}
	for _, id := range []string{"checkbox-group", "radio-group"} {
		t.Run(id+"/Max", func(t *testing.T) {
			tester, cfg := exampleTester(t, id)
			cfg.Options = map[string]any{"ChoiceGroupOptions": map[string]any{"Max": float64(0)}}
			tester.Frame()
			clickExample(t, tester, "Go")
			want := "Selected: []"
			if id == "radio-group" {
				want = "Selected: go"
			}
			if !tester.HasText(want) {
				t.Fatalf("Max does not match its component description: %v", tester.Texts())
			}
		})
	}
}

func TestSwitchPreviewLoadingAndIconsKeepValueAndEvents(t *testing.T) {
	tester, cfg := exampleTester(t, "switch")
	before := slices.Clone(tester.Image().Pix)
	cfg.Values["customIcons"] = true
	tester.Frame()
	if bytes.Equal(before, tester.Image().Pix) || !tester.HasText("Changes: 0") {
		t.Fatal("unchecked icon did not update independently of the value")
	}
	clickExample(t, tester, cfg.String("label"))
	if !tester.HasText("Enabled: true") || !tester.HasText("Changes: 1") {
		t.Fatal("Switch did not report the selection once")
	}
	cfg.Values["loading"] = true
	tester.Frame()
	clickExample(t, tester, cfg.String("label"))
	r, ok := tester.Find("Sync policy")
	if !ok {
		t.Fatal("missing field label")
	}
	tester.ClickAt(r.X+3, r.Y+5)
	tester.Key(0, ui.KeySpace)
	if !tester.HasText("Enabled: true") || !tester.HasText("Changes: 1") {
		t.Fatal("loading accepted a switch or label activation")
	}
	cfg.Values["loading"], cfg.Values["highlight"] = false, true
	tester.Frame()
	clickExample(t, tester, cfg.String("label"))
	if !tester.HasText("Enabled: false") || !tester.HasText("Changes: 2") {
		t.Fatal("completed loading did not restore switching exactly once")
	}
}

func TestChoiceGroupPreviewAllowsConfiguredCollections(t *testing.T) {
	for _, id := range []string{"checkbox-group", "radio-group"} {
		t.Run(id, func(t *testing.T) {
			tester, cfg := exampleTester(t, id)
			binding := "CheckboxGroupItems"
			if id == "radio-group" {
				binding = "RadioGroupItems"
			}
			cfg.Options = map[string]any{binding: []any{}}
			tester.Frame()
			clickExample(t, tester, "Reverse choices")
			cfg.Options[binding] = []any{map[string]any{"Value": "one", "Label": "One", "Icon": "heart"}}
			cfg.Values["variant"], cfg.Values["indicator"] = "card", "hidden"
			tester.Frame()
			withPreset := slices.Clone(tester.Image().Pix)
			cfg.Values["customIcons"] = false
			tester.Frame()
			if !bytes.Equal(withPreset, tester.Image().Pix) {
				t.Fatal("preset icon switch replaced the explicitly configured item icon")
			}
			clickExample(t, tester, "One")
			if !tester.HasText("Changes: 1") {
				t.Fatal("configured item did not update selection exactly once")
			}
			clickExample(t, tester, "Reverse choices")
			if !tester.HasText("Changes: 1") {
				t.Fatal("reordering emitted a selection change")
			}
		})
	}
}

func TestChoiceGroupVerticalCardsKeepActionsAndResultVisible(t *testing.T) {
	for _, id := range []string{"checkbox-group", "radio-group"} {
		t.Run(id, func(t *testing.T) {
			tester, cfg := exampleTester(t, id)
			demo, _ := showcase.Find(id)
			cfg.Values["variant"], cfg.Values["indicator"], cfg.Values["horizontal"] = "card", "hidden", false
			for _, size := range []string{"xs", "sm", "md", "lg", "xl"} {
				cfg.Values["size"] = size
				tester.Frame()
				for _, label := range []string{"Reverse choices", "Changes: 0"} {
					r, found := tester.Find(label)
					if !found || r.H < 16 || r.Y+r.H > float32(demo.Height)-24 {
						t.Fatalf("%s %s is clipped in %d-DIP preview: %+v", size, label, demo.Height, r)
					}
				}
			}
		})
	}
}

func TestContextMenuPreviewPointerStateAndDisabledTarget(t *testing.T) {
	tester, cfg := exampleTester(t, "context-menu")
	target, _ := tester.Find("Right click here")
	tester.RightClickAt(target.X+target.W-4, target.Y+4)
	first, ok := tester.Find("Project actions")
	if !ok {
		t.Fatal("pointer menu did not open")
	}
	tester.RightClickAt(target.X+4, target.Y+target.H-4)
	second, ok := tester.Find("Project actions")
	if !ok || first == second {
		t.Fatal("second right click did not reposition menu")
	}
	clickExample(t, tester, "Move target")
	after, _ := tester.Find("Project actions")
	if after != second || !tester.HasText("Target clicks: 0 · Moved: true") {
		t.Fatal("moving the target moved the pointer popup")
	}
	tester.Key(0, ui.KeyEscape)
	clickExample(t, tester, "Open at target")
	target, _ = tester.Find("Right click here")
	opened, _ := tester.Find("Project actions")
	if opened.X != target.X+target.W+2 || opened.Y != target.Y {
		t.Fatalf("controlled anchor: target=%v panel=%v", target, opened)
	}
	cfg.Values["disabledMenu"] = true
	tester.Frame()
	clickExample(t, tester, "Right click here")
	if tester.HasText("Project actions") || !tester.HasText("Target clicks: 1 · Moved: true") {
		t.Fatal("disabled menu blocked the target action")
	}
}

func TestContextMenuPreviewSizeAndFilterExtension(t *testing.T) {
	tester, cfg := exampleTester(t, "context-menu")
	cfg.Values["size"] = "xs"
	cfg.Values["avatar"] = true
	cfg.Values["filter"] = true
	tester.Frame()
	if err := tester.RightClick("Right click here"); err != nil {
		t.Fatal(err)
	}
	avatar, ok := tester.Find("Editor avatar")
	if !ok || avatar.W != 16 || !tester.Focused("Action search") {
		t.Fatal("context size/avatar/filter did not apply")
	}
	tester.Type("copy")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Duplicate") || !tester.Focused("Right click here") {
		t.Fatal("filtered context action did not select and restore focus")
	}
}

func TestDropdownMenuPreviewFilterAndCheckedActions(t *testing.T) {
	tester, cfg := exampleTester(t, "dropdown-menu")
	cfg.Values["filter"] = true
	cfg.Values["subFilter"] = true
	cfg.Values["avatar"] = true
	cfg.Values["customIcons"] = true
	tester.Frame()
	clickExample(t, tester, "Actions")
	if !tester.Focused("Action search") || !tester.HasText("Editor avatar") {
		t.Fatal("filter or avatar control did not apply")
	}
	tester.Type("copy")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Duplicate") || tester.HasText("Project actions") {
		t.Fatal("filter Enter did not select the matching action")
	}
	clickExample(t, tester, "Actions")
	tester.Key(0, ui.KeyEscape)
	clickExample(t, tester, "Pinned")
	if !tester.HasText("Actions: 2 · Checked changes: 1 · Open changes: 3") || !tester.HasText("Project actions") {
		t.Fatal("checked keep-open action did not update counts")
	}
	clickExample(t, tester, "Reverse actions")
	tester.Key(0, ui.KeyEnter)
	if !tester.Focused("Reverse actions") {
		t.Fatal("reordered action lost focus")
	}
	clickExample(t, tester, "Export")
	if !tester.Focused("Export search") {
		t.Fatal("nested filter did not open")
	}
	tester.Type("json")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("JSON") || !tester.Focused("Actions") {
		t.Fatal("submenu selection did not return to trigger")
	}
}

func TestDropdownMenuPreviewOptionsBoundsAndSize(t *testing.T) {
	tester, cfg := exampleTester(t, "dropdown-menu")
	cfg.Options = map[string]any{"MenuOptions": map[string]any{"Size": "nui.XS", "Width": float64(210), "Offset": float64(0), "Filter": true, "FilterInput": map[string]any{"Label": "Configured search"}}}
	tester.Frame()
	clickExample(t, tester, "Actions")
	panel, _ := tester.Find("Project actions")
	anchor, _ := tester.Find("Actions")
	row, _ := tester.Find("Edit")
	if panel.W != 210 || panel.Y != anchor.Y+anchor.H || row.H != 40 || !tester.Focused("Configured search") {
		t.Fatalf("options not reflected: panel=%v row=%v anchor=%v", panel, row, anchor)
	}
	cfg.Options["MenuOptions"].(map[string]any)["Disabled"] = true
	tester.Frame()
	if tester.HasText("Project actions") {
		t.Fatal("configured disabled state left the menu open")
	}
}

func TestEmptyPreviewBuildersAvatarAndActions(t *testing.T) {
	tester, cfg := exampleTester(t, "empty")
	clickExample(t, tester, "Create project")
	if !tester.HasText("Created: 1") {
		t.Fatal("default action did not update the footer")
	}
	cfg.Values["customHeader"], cfg.Values["customBody"] = true, true
	tester.Frame()
	if !tester.HasText("Custom header content") || tester.HasText("No projects yet") || tester.HasText("Create project") {
		t.Fatal("custom header/body controls did not replace default content")
	}
	clickExample(t, tester, "Complete custom body")
	if !tester.HasText("Created: 2") {
		t.Fatal("custom body action lost shared state")
	}
	cfg.Values["customHeader"], cfg.Values["customBody"] = false, false
	cfg.Values["avatar"], cfg.Values["size"] = true, "xl"
	tester.Frame()
	if r, ok := tester.Find("Empty preview avatar"); !ok || r.W != 48 || r.H != 48 || !tester.HasText("NU") {
		t.Fatalf("avatar control or size ignored: %+v", r)
	}
	cfg.Values["loading"], cfg.Values["loadingColor"] = true, true
	tester.Frame()
	if tester.HasText("NU") || !tester.HasText("Created: 2") {
		t.Fatal("loading priority or preserved footer state")
	}
	want := nui.Light().Error
	pixels, count := tester.Image().Pix, 0
	for i := 0; i < len(pixels); i += 4 {
		if pixels[i] == want.R && pixels[i+1] == want.G && pixels[i+2] == want.B && pixels[i+3] == 255 {
			count++
		}
	}
	if count == 0 {
		t.Fatal("loading color control did not change the glyph")
	}
}

func TestFormFieldPreviewLayoutAndErrorsPreserveEditing(t *testing.T) {
	tester, cfg := exampleTester(t, "form-field")
	tester.Key(0, ui.KeyTab)
	if !tester.Focused("Project") {
		t.Fatal("preview input was not reachable by Tab")
	}
	tester.Type("Original")
	tester.Key(ui.Ctrl, ui.KeyA)
	cfg.Values["label"], cfg.Values["horizontal"], cfg.Values["regionStyles"] = "", true, true
	tester.Frame()
	if !tester.Focused("Project input") {
		t.Fatal("removing the preview label or changing regions lost focus")
	}
	tester.Type("Updated")
	if !tester.HasText("Value: Updated") {
		t.Fatal("field preview discarded its selection")
	}
	cfg.Values["error"] = "Preview error"
	tester.Frame()
	if !tester.HasText("Preview error") || tester.HasText("Use a name your team will recognize.") {
		t.Fatal("field preview did not replace help with the error")
	}
}

func TestFieldGroupPreviewReorderAndAction(t *testing.T) {
	tester, cfg := exampleTester(t, "field-group")
	clickExample(t, tester, "Search text")
	tester.Type("Original")
	tester.Key(ui.Ctrl, ui.KeyA)
	cfg.Values["vertical"], cfg.Values["reversed"] = true, true
	tester.Frame()
	if !tester.Focused("Search text") {
		t.Fatal("group controls discarded editor focus")
	}
	tester.Type("Updated")
	clickExample(t, tester, "Search")
	if !tester.HasText("Submitted: Updated") {
		t.Fatal("group preview did not submit the selected replacement")
	}
}

func TestInputPreviewAccessoriesAndCallbacks(t *testing.T) {
	tester, cfg := exampleTester(t, "input")
	clickExample(t, tester, "Project name")
	tester.Type("Original")
	tester.Key(ui.Ctrl, ui.KeyA)
	cfg.Values["avatar"], cfg.Values["loading"], cfg.Values["loadingTrailing"] = true, true, true
	tester.Frame()
	if !tester.HasText("Input preview avatar") || !tester.Focused("Project name") {
		t.Fatal("input preview failed to preserve its avatar or focus")
	}
	tester.Type("Updated")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Value: Updated") || !tester.HasText("Changes: 2 · Submits: 1 · Clears: 0") {
		t.Fatal("input preview values or callbacks are not connected")
	}
	clickExample(t, tester, "Clear Project name")
	if !tester.HasText("Changes: 3 · Submits: 1 · Clears: 1") || !tester.Focused("Project name") {
		t.Fatal("input preview clear failed")
	}
	cfg.Values["loadingTrailing"] = false
	tester.Frame()
	if tester.HasText("Input preview avatar") {
		t.Fatal("leading loader did not replace the preview avatar")
	}
}

func TestInputPreviewNativeLengthCaret(t *testing.T) {
	for _, id := range []string{"input", "textarea"} {
		t.Run(id, func(t *testing.T) {
			tester, cfg := exampleTester(t, id)
			binding := "InputOptions"
			if id == "textarea" {
				binding = "TextareaOptions"
			}
			cfg.Options = map[string]any{binding: map[string]any{"MaxLength": float64(4)}}
			tester.Frame()
			clickExample(t, tester, "Project name")
			tester.Type("abcd")
			tester.Key(0, ui.KeyHome)
			tester.Key(0, ui.KeyRight)
			tester.Key(0, ui.KeyRight)
			tester.Type("X")
			tester.Key(0, ui.KeyBackspace)
			want := "Changes: 2 · Clears: 0"
			if id == "input" {
				want = "Changes: 2 · Submits: 0 · Clears: 0"
			}
			if !tester.HasText(want) || !tester.Focused("Project name") {
				t.Fatalf("native limit preview: %v", tester.Texts())
			}
			tester.Key(ui.Ctrl, ui.KeyA)
			tester.Command("copy")
			if tester.Clipboard() != "acd" {
				t.Fatalf("preview caret edit produced %q, want acd", tester.Clipboard())
			}
			demo, _ := showcase.Find(id)
			_, source, err := demo.Source(*cfg)
			if err != nil || !strings.Contains(strings.Join(strings.Fields(source), " "), "o.MaxLength = 4") {
				t.Fatalf("copied program lost the explicit native limit: %v\n%s", err, source)
			}
		})
	}
}

func TestTextareaPreviewRowsAccessoriesAndClear(t *testing.T) {
	tester, cfg := exampleTester(t, "textarea")
	clickExample(t, tester, "Project name")
	tester.Type("First\nSecond\nThird\nFourth\nFifth")
	cfg.Values["rows"], cfg.Values["maxRows"] = float64(2), float64(4)
	cfg.Values["autoResize"], cfg.Values["avatar"], cfg.Values["loading"], cfg.Values["loadingTrailing"] = true, true, true, true
	tester.Frame()
	if !tester.HasText("Textarea preview avatar") || !tester.Focused("Project name") {
		t.Fatal("textarea controls lost the avatar or editor focus")
	}
	before, ok := tester.Find("Project name")
	if !ok {
		t.Fatal("missing textarea editor")
	}
	cfg.Values["maxRows"] = float64(2)
	tester.Frame()
	after, _ := tester.Find("Project name")
	if after.H >= before.H {
		t.Fatal("maximum row control did not constrain the editor")
	}
	clickExample(t, tester, "Clear Project name")
	if !tester.HasText("Changes: 2 · Clears: 1") || !tester.Focused("Project name") {
		t.Fatal("textarea clear control is not connected")
	}
}

func TestInputMenuPreviewClearAndAutocomplete(t *testing.T) {
	tester, cfg := exampleTester(t, "input-menu")
	cfg.Values["label"] = "Language search"
	cfg.Values["multiple"], cfg.Values["loading"] = true, true
	tester.Frame()
	clickExample(t, tester, "Language search")
	if tester.HasText("Backend services") {
		t.Fatal("default click opened the preview")
	}
	tester.Type("Go")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Query:  · Selected: go · IDs: [go]") || !tester.HasText("Events: query 1 · select 1 · values 1 · clear 0 · submit 0") {
		t.Fatalf("multiple preview selection: %v", tester.Texts())
	}
	clickExample(t, tester, "Clear Language search")
	if !tester.HasText("Query:  · Selected:  · IDs: []") || !tester.HasText("Events: query 1 · select 1 · values 2 · clear 1 · submit 0") {
		t.Fatal("empty-draft clear failed or reported input edit")
	}
	cfg.Values["mode"] = "autocomplete"
	cfg.Values["resetOnSelect"] = false
	tester.Frame()
	tester.Type("Ru")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Query: Rust · Selected: rust · IDs: []") {
		t.Fatal("autocomplete did not fill the selected suggestion")
	}
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Type("Custom text")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Events: query 3 · select 2 · values 2 · clear 1 · submit 1") {
		t.Fatal("free-text submit events failed")
	}
	cfg.Values["readOnly"] = true
	tester.Frame()
	clickExample(t, tester, "Toggle search list")
	if !tester.HasText("Open: false · Create request: ") {
		t.Fatal("read-only input accepted external opening")
	}
}

func TestInputMenuPreviewCreateRetainsDraft(t *testing.T) {
	tester, cfg := exampleTester(t, "input-menu")
	cfg.Values["label"] = "Language search"
	cfg.Values["create"] = true
	cfg.Values["createAtTop"] = true
	tester.Frame()
	clickExample(t, tester, "Language search")
	tester.Type("New language")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Open: true · Create request: New language") || !tester.HasText("Query: New language · Selected:  · IDs: []") {
		t.Fatal("create did not retain draft and selection")
	}
}

func exampleTester(t *testing.T, id string) (*ui.Tester, *showcase.Config) {
	t.Helper()
	demo, _ := showcase.Find(id)
	cfg, err := demo.Normalize(showcase.Config{Locale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	example, err := New(id)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(example.Dispose)
	tester := ui.NewTester(func(c *ui.Context) {
		app := cfg.Theme()
		app.Light.Motion.Disabled, app.Dark.Motion.Disabled = true, true
		theme := nui.App(c, app)
		ui.Column(c.Key("preview")).Fill().Padding(24).Gap(16).Children(func() { example.View(c, theme, cfg) })
	}, 760, demo.Height)
	return tester, &cfg
}

func clickExample(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	if err := tester.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestKbdPreviewPlatformAndExplicitSymbols(t *testing.T) {
	tester, cfg := exampleTester(t, "kbd")
	cfg.Values["platform"] = "macos"
	tester.Frame()
	if !tester.HasText("⌘") || tester.HasText("CTRL") {
		t.Fatal("Platform control did not change the primary modifier")
	}
	cfg.Options = map[string]any{"KbdItems": []any{"command", "win", "f12"}}
	tester.Frame()
	for _, text := range []string{"⌘", "⊞", "F12"} {
		if !tester.HasText(text) {
			t.Fatalf("configured key %q missing", text)
		}
	}
	cfg.Values["platform"] = "windows"
	tester.Frame()
	if !tester.HasText("⌘") || !tester.HasText("⊞") {
		t.Fatal("explicit symbols changed with Platform")
	}
}

func TestNeutralSolidPreviewThemeControl(t *testing.T) {
	for _, id := range []string{"button", "badge", "alert", "kbd"} {
		t.Run(id, func(t *testing.T) {
			tester, cfg := exampleTester(t, id)
			cfg.Values["color"], cfg.Values["variant"], cfg.Values["customNeutral"] = "neutral", "solid", true
			for _, mode := range []string{"light", "dark"} {
				cfg.Mode = mode
				tester.Frame()
				pixels := tester.Image().Pix
				r, g, b := byte(126), byte(34), byte(206)
				if mode == "dark" {
					r, g, b = 192, 132, 252
				}
				count := 0
				for i := 0; i < len(pixels); i += 4 {
					if pixels[i] == r && pixels[i+1] == g && pixels[i+2] == b && pixels[i+3] == 255 {
						count++
					}
				}
				if count == 0 {
					t.Fatalf("%s preview ignored its custom inverted background", mode)
				}
			}
		})
	}
}

func TestContainerPreviewDefaultAndExplicitPadding(t *testing.T) {
	tester, cfg := exampleTester(t, "container")
	check := func(want float32) {
		t.Helper()
		tester.Frame()
		outer, outerOK := tester.Find("Container preview")
		inner, innerOK := tester.Find("Content boundary")
		if !outerOK || !innerOK || inner.X-outer.X != want {
			t.Fatalf("padding=%g, want %g", inner.X-outer.X, want)
		}
	}
	check(24)
	clickExample(t, tester, "Container draft")
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Type("Edited draft")
	cfg.Values["defaultPadding"], cfg.Values["padding"] = false, float64(0)
	check(0)
	cfg.Values["defaultPadding"] = true
	tester.SetSize(500, 360)
	check(16)
	if !tester.Focused("Container draft") {
		t.Fatal("padding update discarded input focus")
	}
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Command("copy")
	if tester.Clipboard() != "Edited draft" {
		t.Fatalf("padding update discarded the draft: %q", tester.Clipboard())
	}
}

func TestCardPreviewResponsiveHeaderAndBody(t *testing.T) {
	tester, cfg := exampleTester(t, "card")
	cfg.Values["label"] = ""
	tester.SetSize(500, 360)
	tester.Frame()
	desc, ok := tester.Find(cfg.String("description"))
	if !ok || desc.X != 40 || desc.Y != 44 {
		t.Fatalf("description-only narrow layout=%+v", desc)
	}
	cfg.Values["description"] = ""
	tester.Frame()
	body, ok := tester.Find("A focused space for related content.")
	if !ok || body.X != 40 || body.Y != 40 {
		t.Fatalf("empty header retained spacing: %+v", body)
	}
	tester.SetSize(760, 360)
	body, _ = tester.Find("A focused space for related content.")
	if body.X != 48 || body.Y != 48 {
		t.Fatalf("wide body padding=%+v", body)
	}
}

func TestCardPreviewEditingSurvivesHeaderRemoval(t *testing.T) {
	tester, cfg := exampleTester(t, "card")
	clickExample(t, tester, "Card draft")
	tester.Key(ui.Ctrl, ui.KeyA)
	cfg.Values["label"], cfg.Values["description"] = "", ""
	tester.Frame()
	if !tester.Focused("Card draft") {
		t.Fatal("clearing the header reset editor focus")
	}
	tester.Type("Replaced draft")
	if !tester.HasText("Draft: Replaced draft") {
		t.Fatal("clearing the header reset the selection")
	}
	cfg.Values["label"] = "Restored header"
	tester.Frame()
	if !tester.Focused("Card draft") {
		t.Fatal("restoring the header reset focus")
	}
}

func TestModalPreviewPoliciesAndHeaderChanges(t *testing.T) {
	tester, cfg := exampleTester(t, "modal")
	cfg.Values["transition"], cfg.Values["overlay"], cfg.Values["dismissible"], cfg.Values["customClose"] = false, false, false, true
	tester.Frame()
	clickExample(t, tester, "Open dialog")
	if !tester.HasText("Configured dialog close") {
		t.Fatal("custom close was not applied")
	}
	tester.Key(0, ui.KeyEscape)
	if !tester.HasText("Project name") {
		t.Fatal("non-dismissible dialog closed")
	}
	clickExample(t, tester, "Project name")
	tester.Type("Retained draft")
	tester.Key(ui.Ctrl, ui.KeyA)
	cfg.Values["headerless"], cfg.Values["fullscreen"], cfg.Values["longBody"] = true, true, true
	tester.Frame()
	if !tester.Focused("Project name") || tester.HasText("Configured dialog close") {
		t.Fatal("header removal lost focus or kept the close button")
	}
	tester.Type("Selected replacement")
	clickExample(t, tester, "Save")
	if !tester.HasText("Close notifications: 0 · Prevented: 1") {
		t.Fatal("prevented/application-close counts are incorrect")
	}
	cfg.Values["headerless"], cfg.Values["dismissible"], cfg.Values["fullscreen"] = false, true, false
	tester.Frame()
	clickExample(t, tester, "Open dialog")
	clickExample(t, tester, "Project name")
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Key(ui.Ctrl, ui.KeyC)
	if tester.Clipboard() != "Selected replacement" {
		t.Fatalf("persistent draft or selection was lost: %q", tester.Clipboard())
	}
	clickExample(t, tester, "Configured dialog close")
	if !tester.Focused("Open dialog") || !tester.HasText("Close notifications: 1 · Prevented: 1") {
		t.Fatal("custom close did not restore focus/count once")
	}
}

func configuredPopover(t *testing.T, fields map[string]any) (*ui.Tester, *showcase.Config) {
	t.Helper()
	fields["Label"] = "Configured popup"
	demo, _ := showcase.Find("popover")
	cfg, err := demo.Normalize(showcase.Config{Options: map[string]any{"PopoverOptions": fields}})
	if err != nil {
		t.Fatal(err)
	}
	example, _ := New("popover")
	t.Cleanup(example.Dispose)
	tester := ui.NewTester(func(c *ui.Context) {
		app := cfg.Theme()
		app.Light.Motion.Reduce = true
		app.Dark.Motion.Reduce = true
		theme := nui.App(c, app)
		ui.Column(c.Key("preview")).Fill().Padding(24).Gap(16).Children(func() { example.View(c, theme, cfg) })
	}, 760, demo.Height)
	return tester, &cfg
}

func popupBounds(t *testing.T, tester *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tester.Find(label)
	if !ok {
		t.Fatalf("missing %s", label)
	}
	return r
}

func TestPopoverConfiguredPlacementAndSizing(t *testing.T) {
	fields := map[string]any{"Width": float64(180), "Offset": float64(18)}
	tester, cfg := configuredPopover(t, fields)
	if err := tester.Click("Open details"); err != nil {
		t.Fatal(err)
	}
	fields = cfg.Options["PopoverOptions"].(map[string]any)
	for _, placement := range []struct {
		name                   string
		ax, ay, px, py, dx, dy float32
	}{
		{"BottomStart", 0, 1, 0, 0, 0, 18}, {"BottomCenter", .5, 1, .5, 0, 0, 18}, {"BottomEnd", 1, 1, 1, 0, 0, 18},
		{"TopStart", 0, 0, 0, 1, 0, -18}, {"TopCenter", .5, 0, .5, 1, 0, -18}, {"TopEnd", 1, 0, 1, 1, 0, -18},
		{"LeftStart", 0, 0, 1, 0, -18, 0}, {"LeftCenter", 0, .5, 1, .5, -18, 0}, {"LeftEnd", 0, 1, 1, 1, -18, 0},
		{"RightStart", 1, 0, 0, 0, 18, 0}, {"RightCenter", 1, .5, 0, .5, 18, 0}, {"RightEnd", 1, 1, 0, 1, 18, 0},
	} {
		t.Run(placement.name, func(t *testing.T) {
			fields["Placement"] = "nui." + placement.name
			tester.Frame()
			a := popupBounds(t, tester, "Open details")
			p := popupBounds(t, tester, "Configured popup")
			x := a.X + placement.ax*a.W - placement.px*p.W + placement.dx
			y := a.Y + placement.ay*a.H - placement.py*p.H + placement.dy
			if math.Abs(float64(p.X-x)) > 1 || math.Abs(float64(p.Y-y)) > 1 || p.W != 180 {
				t.Fatalf("placement did not take effect: anchor=%v panel=%v want=(%v,%v)", a, p, x, y)
			}
		})
	}
	fields["Placement"] = "nui.BottomStart"
	fields["Width"] = float64(260)
	fields["MaxHeight"] = float64(60)
	tester.Frame()
	p := popupBounds(t, tester, "Configured popup")
	if p.W != 260 || p.H > 60 {
		t.Fatalf("width/maximum height did not take effect: %v", p)
	}
	fields["Width"] = nil // Clear the demo's explicit width to test content sizing.
	delete(fields, "MaxHeight")
	cfg.Values["label"] = "Open additional workspace configuration details"
	tester.Frame()
	fields["MatchAnchor"] = true
	tester.Frame()
	a := popupBounds(t, tester, cfg.Values["label"].(string))
	p = popupBounds(t, tester, "Configured popup")
	if p.W < a.W {
		t.Fatalf("MatchAnchor did not set minimum width: anchor=%v panel=%v", a, p)
	}
	fields["MatchAnchor"] = false
	tester.Frame()
	width := popupBounds(t, tester, "Configured popup").W
	fields["UI"] = map[string]any{"panel": map[string]any{"PaddingX": float64(24)}}
	tester.Frame()
	if popupBounds(t, tester, "Configured popup").W != width+16 {
		t.Fatal("panel UI did not apply")
	}
	fields["Style"] = map[string]any{"mode": "style", "parts": map[string]any{"panel": map[string]any{"PaddingX": float64(32)}}}
	tester.Frame()
	if popupBounds(t, tester, "Configured popup").W != width+32 {
		t.Fatal("final panel Style did not override UI")
	}
}

func TestPopoverConfiguredHoverDelays(t *testing.T) {
	tester, _ := configuredPopover(t, map[string]any{"Mode": "nui.PopoverHover", "OpenDelay": float64(2000), "CloseDelay": float64(500)})
	a := popupBounds(t, tester, "Open details")
	tester.Move(a.X+a.W/2, a.Y+a.H/2)
	if err := tester.Click("Open details"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(1999 * time.Millisecond)
	if tester.HasText("Additional information") {
		t.Fatal("opened before configured 2000 ms")
	}
	tester.Advance(2 * time.Millisecond)
	if !tester.HasText("Additional information") {
		t.Fatal("did not open after configured delay")
	}
	p := popupBounds(t, tester, "Configured popup")
	tester.Move(p.X+8, p.Y+8)
	tester.Advance(time.Second)
	if !tester.HasText("Additional information") {
		t.Fatal("closed while hovering the panel")
	}
	tester.Move(740, 400)
	tester.Advance(499 * time.Millisecond)
	if !tester.HasText("Additional information") {
		t.Fatal("closed before configured 500 ms")
	}
	tester.Advance(2 * time.Millisecond)
	if tester.HasText("Additional information") {
		t.Fatal("did not close after configured delay")
	}
}

func TestPopoverPreviewReanchorPreservesDraft(t *testing.T) {
	tester, cfg := exampleTester(t, "popover")
	clickExample(t, tester, "Open details")
	clickExample(t, tester, "Popover draft")
	tester.Key(ui.Ctrl, ui.KeyA)
	cfg.Values["alternate"], cfg.Values["styled"], cfg.Values["reduced"] = true, true, true
	tester.Frame()
	if !tester.Focused("Popover draft") {
		t.Fatal("panel controls discarded editor focus")
	}
	tester.Type("Reanchored draft")
	clickExample(t, tester, "Close")
	if !tester.Focused("Alternate anchor") {
		t.Fatal("closing did not focus the configured anchor")
	}
	clickExample(t, tester, "Alternate anchor")
	clickExample(t, tester, "Popover draft")
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Command("copy")
	if tester.Clipboard() != "Reanchored draft" {
		t.Fatal("closing lost the persistent draft")
	}
	clickExample(t, tester, "Close without motion")
	if tester.HasText("Additional information") || !tester.Focused("Alternate anchor") {
		t.Fatal("motion-off close kept popup content or lost the current opener")
	}
	clickExample(t, tester, "Disable popup motion")
	clickExample(t, tester, "Alternate anchor")
	editors := 0
	for _, info := range tester.AccessAll() {
		if info.Role == ui.RoleTextField && info.Name == "Popover draft" {
			editors++
			if info.Value != "Reanchored draft" {
				t.Fatalf("reopen after cancellation lost draft: %q", info.Value)
			}
		}
	}
	if editors != 1 {
		t.Fatalf("reopened preview has %d editors", editors)
	}
}

func TestProgressPreviewMaximumDirectionAndNeutral(t *testing.T) {
	tester, cfg := exampleTester(t, "progress")
	cfg.Values["max"], cfg.Values["value"] = float64(200), float64(50)
	cfg.Values["color"], cfg.Values["customNeutral"] = "neutral", true
	for _, mode := range []string{"light", "dark"} {
		cfg.Mode = mode
		cfg.Values["inverted"] = false
		tester.Frame()
		r, ok := tester.Find("Progress")
		if !ok {
			t.Fatal("missing progress")
		}
		x1, x2, y := int(r.X+r.W*.1), int(r.X+r.W*.5), int(r.Y+r.H/2)
		fill, empty := tester.Image().RGBAAt(x1, y), tester.Image().RGBAAt(x2, y)
		want := ui.Hex("#7e22ce")
		if mode == "dark" {
			want = ui.Hex("#c084fc")
		}
		if fill.R != want.R || fill.G != want.G || fill.B != want.B || fill == empty {
			t.Fatalf("maximum or neutral color control ignored: %v / %v", fill, empty)
		}
		cfg.Values["inverted"] = true
		tester.Frame()
		if tester.Image().RGBAAt(x1, y) != empty || tester.Image().RGBAAt(int(r.X+r.W*.9), y) != fill {
			t.Fatal("inverted control did not reverse progress")
		}
	}
}

func TestProgressGroupPreviewColorsMaximumAndEmptyItems(t *testing.T) {
	tester, cfg := exampleTester(t, "progress-group")
	cfg.Values["color"], cfg.Values["customNeutral"] = "neutral", true
	cfg.Values["customSegment"] = true
	cfg.Values["max"] = float64(200)
	tester.Frame()
	if !tester.HasText("23%") || !tester.HasText("15%") || !tester.HasText("8%") {
		t.Fatal("Max control did not update legend percentages")
	}
	r, ok := tester.Find("Project progress")
	if !ok {
		t.Fatal("missing group track")
	}
	for _, sample := range []struct {
		at    float32
		color ui.Color
	}{{.1, ui.Hex("#7e22ce")}, {.3, ui.Hex("#f97316")}} {
		p := tester.Image().RGBAAt(int(r.X+r.W*sample.at), int(r.Y+r.H/2))
		if p.R != sample.color.R || p.G != sample.color.G || p.B != sample.color.B {
			t.Fatalf("fill at %g ignored its configuration: %v", sample.at, p)
		}
	}
	cfg.Values["hideLegend"] = true
	tester.Frame()
	if tester.HasText("Code") || tester.HasText("23%") {
		t.Fatal("HideLegend control left legend content")
	}
	cfg.Options = map[string]any{"ProgressGroupItems": []any{}}
	tester.Frame()
	if _, ok := tester.Find("Project progress"); !ok {
		t.Fatal("empty items removed the unused track")
	}
}

func scrollOffsets(t *testing.T, tester *ui.Tester) (float64, float64) {
	t.Helper()
	for _, text := range tester.Texts() {
		if strings.HasPrefix(text, "Scroll position:") {
			var x, y float64
			if _, err := fmt.Sscanf(text, "Scroll position: x=%f y=%f", &x, &y); err != nil {
				t.Fatal(err)
			}
			return x, y
		}
	}
	t.Fatal("missing scroll offsets")
	return 0, 0
}

func TestScrollAreaPreviewAxesAndPositionControls(t *testing.T) {
	tester, cfg := exampleTester(t, "scroll-area")
	cfg.Values["direction"] = "both"
	tester.Frame()
	clickExample(t, tester, "Scroll to end")
	x, y := scrollOffsets(t, tester)
	if x <= 0 || y <= 0 {
		t.Fatalf("both-axis end=(%v,%v)", x, y)
	}
	cfg.Values["width"], cfg.Values["customColor"], cfg.Values["rounded"] = float64(14), true, false
	tester.Frame()
	if a, b := scrollOffsets(t, tester); a != x || b != y {
		t.Fatal("thumb styling reset scroll state")
	}
	cfg.Values["direction"] = "horizontal"
	tester.Frame()
	if a, b := scrollOffsets(t, tester); a != x || b != 0 {
		t.Fatalf("horizontal offsets=(%v,%v)", a, b)
	}
	clickExample(t, tester, "Scroll to start")
	if a, b := scrollOffsets(t, tester); a != 0 || b != 0 {
		t.Fatal("start action did not reset scroll state")
	}
}

func TestScrollAreaPreviewUsesOverriddenStateAndDirection(t *testing.T) {
	tester, cfg := exampleTester(t, "scroll-area")
	cfg.Options = map[string]any{"ScrollAreaOptions": map[string]any{"State": nil}}
	tester.Frame()
	if !tester.HasText("Attach State to inspect offsets") || tester.HasText("Scroll to end") {
		t.Fatal("nil State left misleading position controls")
	}
	cfg.Options["ScrollAreaOptions"] = map[string]any{"Direction": "nui.ScrollBoth", "State": map[string]any{"X": float64(60), "Y": float64(80)}}
	tester.Frame()
	if x, y := scrollOffsets(t, tester); x != 60 || y != 80 {
		t.Fatalf("overridden state display=(%v,%v)", x, y)
	}
	clickExample(t, tester, "Scroll to start")
	if x, y := scrollOffsets(t, tester); x != 0 || y != 0 {
		t.Fatal("position buttons edited the unused default state")
	}
}

func TestSelectPreviewAccessoriesOpenAndCounts(t *testing.T) {
	tester, cfg := exampleTester(t, "select")
	tester.Key(0, ui.KeyTab)
	tester.Type("r")
	if !tester.HasText("Selected: rust · Changes: 1 · Open: false") {
		t.Fatal("closed prefix did not change the preview value once")
	}
	cfg.Values["loading"], cfg.Values["loadingTrailing"] = true, true
	cfg.Values["highlight"], cfg.Values["customNeutral"] = true, true
	tester.Frame()
	if !tester.Focused("Language") || !tester.HasText("Language avatar") {
		t.Fatal("changing accessories lost focus or avatar")
	}
	tester.Key(0, ui.KeySpace)
	tester.Type("t")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Selected: typescript · Changes: 2 · Open: false") {
		t.Fatal("loading selection or controlled closing failed")
	}
	clickExample(t, tester, "Toggle multiple select")
	tester.Type("g")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Selected IDs: [go] · Changes: 1 · Open: true") {
		t.Fatalf("multiple preview selection failed: %v", tester.Texts())
	}
	cfg.Values["customIcons"] = true
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	if !tester.Focused("Multiple languages") || !tester.HasText("Selected IDs: [go] · Changes: 1 · Open: false") {
		t.Fatalf("custom icons changed selection or closed focus: focused=%v texts=%v", tester.Focused("Multiple languages"), tester.Texts())
	}
	if tester.HasText("Language avatar") {
		t.Fatal("leading icon did not replace both avatars")
	}
	clickExample(t, tester, "Toggle single select")
	tester.Key(0, ui.KeyEscape)
	if !tester.Focused("Language") {
		t.Fatal("controlled single open did not return focus to trigger")
	}
	cfg.Values["disabled"] = true
	tester.Frame()
	clickExample(t, tester, "Toggle single select")
	if !tester.HasText("Selected: typescript · Changes: 2 · Open: false") {
		t.Fatal("disabled external open button remained active")
	}
}

func TestSeparatorPreviewContentAndState(t *testing.T) {
	tester, cfg := exampleTester(t, "separator")
	cfg.Values["avatar"] = true
	tester.Frame()
	if tester.HasText("Separator member") {
		t.Fatal("avatar replaced higher-priority label")
	}
	cfg.Values["label"] = ""
	tester.Frame()
	if r, ok := tester.Find("Separator member"); !ok || r.W != 20 || r.H != 20 {
		t.Fatalf("default separator avatar=%+v", r)
	}
	cfg.Values["editor"] = true
	tester.Frame()
	if tester.HasText("Separator member") {
		t.Fatal("avatar replaced higher-priority content")
	}
	clickExample(t, tester, "Separator draft")
	tester.Key(ui.Ctrl, ui.KeyA)
	cfg.Values["position"] = "start"
	tester.Frame()
	if !tester.Focused("Separator draft") {
		t.Fatal("position update discarded editor focus")
	}
	tester.Type("Replaced draft")
	if !tester.HasText("Draft: Replaced draft") {
		t.Fatal("position update discarded editor selection")
	}
	cfg.Values["orientation"], cfg.Values["position"] = "vertical", "end"
	tester.Frame()
	if !tester.Focused("Separator draft") || !tester.HasText("Draft: Replaced draft") {
		t.Fatal("vertical layout discarded the draft or focus")
	}
}

func TestSidebarExampleNavigationResizeAndFooter(t *testing.T) {
	tt, cfg := exampleTester(t, "sidebar")
	if !tt.HasText("Current page: overview") {
		t.Fatal("initial workspace not shown")
	}
	clickExample(t, tt, "Resize sidebar")
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Resized to 266 DIP") {
		t.Fatal("resize feedback missing")
	}
	clickExample(t, tt, "Toggle sidebar")
	if !tt.HasText("Collapsed: true") {
		t.Fatal("collapse feedback missing")
	}
	clickExample(t, tt, "Settings")
	clickExample(t, tt, "Members")
	if !tt.HasText("Current page: members") {
		t.Fatal("compact submenu did not navigate")
	}
	clickExample(t, tt, "Account")
	if !tt.HasText("Current page: account") {
		t.Fatal("compact footer did not work")
	}
	clickExample(t, tt, "Toggle sidebar")
	if r, ok := tt.Find("Workspace"); !ok || r.W != 266 {
		t.Fatalf("remembered width lost: %v", r)
	}
	cfg.Values["width"] = float64(300)
	tt.Frame()
	clickExample(t, tt, "Reset width")
	if r, ok := tt.Find("Workspace"); !ok || r.W != 300 {
		t.Fatalf("reset did not use configured width: %v", r)
	}
	cfg.Values["resizable"] = false
	tt.Frame()
	if _, ok := tt.Find("Resize sidebar"); ok {
		t.Fatal("resize switch left the handle enabled")
	}
	cfg.Values["collapsible"] = false
	tt.Frame()
	if _, ok := tt.Find("Toggle sidebar"); ok {
		t.Fatal("collapse switch left the toggle enabled")
	}
	cfg.Values["side"] = "right"
	tt.Frame()
	sidebar, ok := tt.Find("Workspace")
	workspace, found := tt.Find("Workspace overview")
	if !ok || !found || sidebar.X <= workspace.X {
		t.Fatal("right-side quick control did not move the sidebar")
	}
	cfg.Mode = "dark"
	tt.Frame()
	if !tt.HasText("Current page: account") {
		t.Fatal("configuration changes lost navigation state")
	}
}

func TestSidebarExampleResponsiveModes(t *testing.T) {
	for _, mode := range []string{"slideover", "modal", "drawer"} {
		t.Run(mode, func(t *testing.T) {
			tt, cfg := exampleTester(t, "sidebar")
			clickExample(t, tt, "Toggle sidebar")
			cfg.Values["mode"] = mode
			cfg.Values["breakpoint"] = float64(1000)
			tt.SetSize(600, 440)
			clickExample(t, tt, "Toggle sidebar")
			if _, ok := tt.Find("Close sidebar"); !ok {
				t.Fatal("narrow preview did not open")
			}
			clickExample(t, tt, "Projects")
			tt.Advance(300 * time.Millisecond)
			if _, ok := tt.Find("Close sidebar"); ok {
				t.Fatal("navigation did not close the overlay")
			}
			if !tt.HasText("Current page: projects") || !tt.HasText("Collapsed: true") {
				t.Fatal("overlay lost selected page or desktop collapse")
			}
			cfg.Values["breakpoint"] = float64(0)
			tt.Frame()
			if r, ok := tt.Find("Workspace"); !ok || r.W != 64 {
				t.Fatalf("desktop collapse not restored: %v", r)
			}
		})
	}
}

func TestSkeletonPreviewRadiusOverride(t *testing.T) {
	tester, cfg := exampleTester(t, "skeleton")
	cfg.Values["radius"] = float64(30)
	tester.Frame()
	r, ok := tester.Find("Loading…")
	if !ok {
		t.Fatal("missing skeleton")
	}
	x, y := int(r.X)+3, int(r.Y)+3
	before := tester.Image().RGBAAt(x, y)
	center := tester.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
	if before == center {
		t.Fatal("radius control did not round the placeholder")
	}
	cfg.Values["square"] = true
	tester.Frame()
	if got := tester.Image().RGBAAt(x, y); got != center {
		t.Fatalf("Style radius did not override the UI radius: %v != %v", got, center)
	}
}

func TestSlideoverPreviewPlacementPolicyAndEmptyBody(t *testing.T) {
	tester, cfg := exampleTester(t, "slideover")
	cfg.Values["transition"] = false
	tester.Frame()
	clickExample(t, tester, "Open panel")
	clickExample(t, tester, "Panel draft")
	tester.Type("Selected panel draft")
	tester.Key(ui.Ctrl, ui.KeyA)
	cfg.Values["side"], cfg.Values["inset"], cfg.Values["dismissible"] = "left", true, false
	tester.Frame()
	if !tester.Focused("Panel draft") {
		t.Fatal("side/inset change lost focus")
	}
	tester.Type("Panel replacement")
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Key(ui.Ctrl, ui.KeyC)
	if tester.Clipboard() != "Panel replacement" {
		t.Fatal("placement change lost selection")
	}
	tester.Key(0, ui.KeyEscape)
	if !tester.HasText("Panel draft") {
		t.Fatal("blocked Escape closed the panel")
	}
	clickExample(t, tester, "Done")
	if !tester.Focused("Open panel") || !tester.HasText("Panel notifications: closed=0 prevented=1") {
		t.Fatal("Done count or focus is incorrect")
	}
	cfg.Values["side"], cfg.Values["emptyBody"] = "top", true
	tester.Frame()
	clickExample(t, tester, "Open panel")
	r, ok := tester.Find("Project details")
	if !ok || r.H != 178 || r.Y != 16 || tester.HasText("Panel draft") {
		t.Fatalf("empty inset top panel=%v", r)
	}
	cfg.Options = map[string]any{"SlideoverOptions": map[string]any{"Width": float64(10), "MaxHeight": float64(20), "Fullscreen": true}}
	tester.Frame()
	if after, _ := tester.Find("Project details"); after != r {
		t.Fatal("unused inherited Modal fields changed preview layout")
	}
}

func TestSliderPreviewDecimalCommitAndDirection(t *testing.T) {
	tester, cfg := exampleTester(t, "slider")
	cfg.Values["step"] = .1
	tester.Frame()
	tester.Key(0, ui.KeyTab)
	tester.Key(0, ui.KeyRight)
	if !tester.HasText("Value: 40.1 · Changes: 1 · Commits: 1") {
		t.Fatalf("single slider controls or callbacks were not applied: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyTab)
	tester.Key(0, ui.KeyRight)
	if !tester.HasText("Range: 20.1 – 75 · Changes: 1 · Commits: 1") {
		t.Fatal("range callbacks were not applied")
	}
	cfg.Values["vertical"] = true
	tester.Frame()
	if !tester.Focused("Range minimum") {
		t.Fatal("changing orientation lost range focus")
	}
	tester.Key(0, ui.KeyUp)
	if !tester.HasText("Range: 20.2 – 75 · Changes: 2 · Commits: 2") {
		t.Fatal("vertical range was not connected")
	}
	cfg.Values["parentDisabled"] = true
	tester.Frame()
	tester.Key(0, ui.KeyUp)
	if !tester.HasText("Range: 20.2 – 75 · Changes: 2 · Commits: 2") {
		t.Fatal("disabled preview parent did not block range editing")
	}
}

func TestTabsPreviewManualAccessoriesAndContent(t *testing.T) {
	tester, cfg := exampleTester(t, "tabs")
	cfg.Values["manual"] = true
	cfg.Values["avatar"] = true
	cfg.Values["showBadge"] = true
	cfg.Values["keepMounted"] = true
	tester.Frame()
	if !tester.HasText("Account avatar") || !tester.HasText("0") {
		t.Fatal("tab accessories did not render")
	}
	clickExample(t, tester, "Overview")
	tester.Key(0, ui.KeyDown)
	if !tester.HasText("Selected: overview · Changes: 0") {
		t.Fatal("wrong arrow axis changed selection")
	}
	tester.Key(0, ui.KeyRight)
	if !tester.Focused("Settings") || !tester.HasText("Selected: overview · Changes: 0") {
		t.Fatal("manual focus navigation changed content")
	}
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Project settings") || !tester.HasText("Selected: settings · Changes: 1") {
		t.Fatal("manual Enter did not activate")
	}
	clickExample(t, tester, "Overview")
	clickExample(t, tester, "Tab draft")
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Type("Edited preview")
	clickExample(t, tester, "Reverse tabs")
	if !tester.Focused("Tab draft") {
		t.Fatal("preview reorder did not keep editor focus")
	}
	cfg.Values["content"] = false
	tester.Frame()
	if tester.HasText("Tab draft") || !tester.Focused("Overview") {
		t.Fatal("content=false left panels mounted or focus hidden")
	}
	cfg.Values["content"] = true
	tester.Frame()
	clickExample(t, tester, "Tab draft")
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Key(ui.Ctrl, ui.KeyC)
	if tester.Clipboard() != "Edited preview" {
		t.Fatal("preview content toggle lost application data")
	}
}

func TestTabsPreviewOptionsAndItemDataBindings(t *testing.T) {
	tester, cfg := exampleTester(t, "tabs")
	cfg.Options = map[string]any{"TabsOptions": map[string]any{"Content": false, "UI": map[string]any{"indicator": map[string]any{"Background": "#ff00ff"}}}}
	tester.Frame()
	if tester.HasText("Project overview") {
		t.Fatal("configured Content override did not apply")
	}
	r, _ := tester.Find("Overview")
	if p := tester.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H-4)); p.R != 255 || p.G != 0 || p.B != 255 {
		t.Fatalf("configured indicator color=%v", p)
	}
}

func TestToastPreviewUsesLibraryViewport(t *testing.T) {
	tester, _ := exampleTester(t, "toast")
	clickExample(t, tester, "Show notification")
	if !tester.HasText("Dismiss Saved successfully") {
		t.Fatal("toast preview did not build the NuxtUI Go close action")
	}
}

func TestToastPreviewNestedOptionsLiveViewportAndStableActions(t *testing.T) {
	tester, cfg := exampleTester(t, "toast")
	cfg.Options = map[string]any{"ToastOptions": map[string]any{"Avatar": map[string]any{"Alt": "Preview avatar", "Text": "PA"}, "CloseOptions": map[string]any{"AccessibleLabel": "Close configured toast", "Size": "nui.XL"}, "ProgressOptions": map[string]any{"UI": map[string]any{"indicator": map[string]any{"Background": "#ff00ff"}}}}}
	tester.Frame()
	clickExample(t, tester, "Show notification")
	if !tester.HasText("PA") || !tester.HasText("Close configured toast") {
		t.Fatal("nested toast options did not render")
	}
	panel, _ := tester.Find("Saved successfully")
	if pixel := tester.Image().RGBAAt(int(panel.X+panel.W/2), int(panel.Y+panel.H-2)); pixel.R != 255 || pixel.B != 255 || pixel.G != 0 {
		t.Fatalf("nested progress styling did not apply: %v", pixel)
	}
	clickExample(t, tester, "Keep notification")
	clickExample(t, tester, "Update focused notification")
	if !tester.Focused("Keep notification") {
		t.Fatal("preview update lost the focused action")
	}
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("Published: 2 · Actions: 2 · Closed: 0") {
		t.Fatal("updated focused action executed the wrong callback")
	}
	cfg.Options["ToastViewportOptions"] = map[string]any{"Position": "nui.ToastTopLeft", "Width": float64(240), "Limit": float64(1)}
	tester.Frame()
	panel, _ = tester.Find("Saved successfully")
	if panel.X != 16 || panel.Y != 16 || panel.W != 240 {
		t.Fatalf("live viewport override did not apply: %v", panel)
	}
	clickExample(t, tester, "Close configured toast")
	if !tester.HasText("Published: 2 · Actions: 2 · Closed: 1") {
		t.Fatal("configured close callback count is incorrect")
	}
}

func TestTooltipPreviewTimingStateAndEffectiveOptions(t *testing.T) {
	tester, cfg := exampleTester(t, "tooltip")
	cfg.Values["customDelay"], cfg.Values["delay"] = true, float64(1000)
	tester.Frame()
	r, _ := tester.Find("Hover or focus")
	tester.Move(r.X+4, r.Y+4)
	tester.Advance(500 * time.Millisecond)
	if !tester.HasText("Tooltip open: false") {
		t.Fatal("custom delay opened too early")
	}
	tester.Advance(510 * time.Millisecond)
	if !tester.HasText("Tooltip open: true") || !tester.HasText("Search this workspace") {
		t.Fatal("custom delay did not open preview")
	}
	tester.Key(0, ui.KeyEscape)
	if !tester.HasText("Tooltip open: false") {
		t.Fatal("Escape did not publish closed state")
	}
	tester.Move(740, 340)
	clickExample(t, tester, "Toggle tooltip")
	if !tester.HasText("Tooltip open: true") {
		t.Fatal("toggle did not control tooltip")
	}
	cfg.Values["label"], cfg.Values["maxWidth"], cfg.Values["styled"] = "", float64(160), true
	tester.Frame()
	if !tester.HasText("K") || tester.HasText("·") {
		t.Fatal("keys-only content is incorrect")
	}
	cfg.Values["disabled"] = true
	tester.Frame()
	if !tester.HasText("Tooltip open: false") || tester.HasText("K") {
		t.Fatal("disabled tooltip stayed visible")
	}
	cfg.Values["disabled"] = false
	cfg.Options = map[string]any{"TooltipOptions": map[string]any{"Open": nil, "DelayDuration": float64(0)}}
	tester.Frame()
	if !tester.HasText("Uncontrolled tooltip") {
		t.Fatal("cleared Open still displayed the unused default pointer")
	}
	r, _ = tester.Find("Hover or focus")
	tester.Move(r.X+4, r.Y+4)
	if !tester.HasText("K") {
		t.Fatal("explicit zero-delay override did not apply")
	}
}

func TestUserPreviewActivationChipAndContent(t *testing.T) {
	tester, cfg := exampleTester(t, "user")
	cfg.Values["interactive"], cfg.Values["chip"] = true, true
	tester.Frame()
	if !tester.HasText("3") {
		t.Fatal("chip control did not create a marker")
	}
	clickExample(t, tester, "Ada Lovelace")
	if !tester.HasText("Activated: 1") {
		t.Fatal("activation control did not enable the callback")
	}
	cfg.Values["disabled"] = true
	tester.Frame()
	clickExample(t, tester, "Ada Lovelace")
	tester.Key(0, ui.KeySpace)
	if !tester.HasText("Activated: 1") {
		t.Fatal("disabled preview activated")
	}
	cfg.Values["avatar"], cfg.Values["customBody"] = false, true
	tester.Frame()
	if tester.HasText("3") || tester.HasText("Maintainer") || !tester.HasText("Custom user content") {
		t.Fatal("avatar condition or body override ignored")
	}
}
