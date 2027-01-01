package preview

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

// The Input preview keeps its focus as its avatar and loading icon change,
// connects its callbacks, and moves the loading icon to the start in the
// avatar's place.
func TestInputPreviewAccessoriesAndCallbacks(t *testing.T) {
	r := start(t, "input", nil)
	changes := r.record(t, "InputOptions.OnChange")
	submits := r.record(t, "InputOptions.OnSubmit")
	clears := r.record(t, "InputOptions.OnClear")
	click(t, r.tt, "Project name")
	r.tt.Type("Original")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.set(t, func(st *showcase.Settings) {
		st.Values["avatar"], st.Values["loading"], st.Values["loadingTrailing"] = true, true, true
	})
	if !r.tt.HasText("Input preview avatar") || !r.tt.Focused("Project name") {
		t.Fatal("the avatar did not show, or the focus was lost")
	}
	r.tt.Type("Updated")
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Value: Updated") || changes() != 2 || submits() != 1 || clears() != 0 {
		t.Fatalf("the value or the callbacks are not connected: %v", r.tt.Texts())
	}
	click(t, r.tt, "Clear Project name")
	if changes() != 3 || submits() != 1 || clears() != 1 || !r.tt.Focused("Project name") {
		t.Fatal("the clear button is not connected")
	}
	r.value(t, "loadingTrailing", false)
	if r.tt.HasText("Input preview avatar") {
		t.Fatal("the leading loading icon did not take the avatar's place")
	}
	clean(t, r.tt)
}

// MaxLength from All fields rejects what does not fit without moving the
// caret, as the guide's steps show, and the copied code sets it.
func TestInputPreviewNativeLengthCaret(t *testing.T) {
	for _, id := range []string{"input", "textarea"} {
		t.Run(id, func(t *testing.T) {
			r := start(t, id, nil)
			binding := "InputOptions"
			if id == "textarea" {
				binding = "TextareaOptions"
			}
			changes, clears := r.record(t, binding+".OnChange"), r.record(t, binding+".OnClear")
			r.option(t, binding, map[string]any{"MaxLength": float64(4)})
			click(t, r.tt, "Project name")
			r.tt.Type("abcd")
			r.tt.Key(0, ui.KeyHome)
			r.tt.Key(0, ui.KeyRight)
			r.tt.Key(0, ui.KeyRight)
			r.tt.Type("X")
			r.tt.Key(0, ui.KeyBackspace)
			if changes() != 2 || clears() != 0 || !r.tt.Focused("Project name") {
				t.Fatalf("the limit: %d changes, %d clears", changes(), clears())
			}
			r.tt.Key(ui.Ctrl, ui.KeyA)
			r.tt.Command("copy")
			if r.tt.Clipboard() != "acd" {
				t.Fatalf("the edit gave %q, want acd", r.tt.Clipboard())
			}
			click(t, r.tt, "Clear Project name")
			r.tt.Command("undo")
			if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Project name"); !a.Focused || a.Value != "acd" {
				t.Fatal("undo failed to restore the focused draft", a)
			}
			r.tt.Command("redo")
			if changes() != 5 || clears() != 1 {
				t.Fatalf("clear history: %d changes, %d clears", changes(), clears())
			}
			_, source, err := r.demo.Source(r.cfg.Settings())
			if err != nil || !strings.Contains(source, "MaxLength: 4") {
				t.Fatalf("the copied program lost the limit: %v\n%s", err, source)
			}
			clean(t, r.tt)
		})
	}
}

// The Textarea preview keeps its focus as rows and parts change, MaxRows
// bounds its height, and its clear button is connected.
func TestTextareaPreviewRowsAccessoriesAndClear(t *testing.T) {
	r := start(t, "textarea", nil)
	changes := r.record(t, "TextareaOptions.OnChange")
	clears := r.record(t, "TextareaOptions.OnClear")
	click(t, r.tt, "Project name")
	r.tt.Type("First\nSecond\nThird\nFourth\nFifth")
	r.set(t, func(st *showcase.Settings) {
		st.Values["rows"], st.Values["maxRows"] = float64(2), float64(4)
		st.Values["autoResize"], st.Values["avatar"], st.Values["loading"], st.Values["loadingTrailing"] = true, true, true, true
	})
	if !r.tt.HasText("Textarea preview avatar") || !r.tt.Focused("Project name") {
		t.Fatal("the avatar did not show, or the focus was lost")
	}
	before := named(t, r.tt, "Project name")
	if n := made(r.tt, func() { r.value(t, "maxRows", float64(2)) }); n != 0 {
		t.Fatalf("a new MaxRows made %d nodes", n)
	}
	if after := named(t, r.tt, "Project name"); after.H >= before.H {
		t.Fatal("MaxRows did not bound the height")
	}
	click(t, r.tt, "Clear Project name")
	if changes() != 2 || clears() != 1 || !r.tt.Focused("Project name") {
		t.Fatalf("the clear button is not connected: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}

// Scenario "Typed text survives a structural change" on the Input page: a
// leading icon set through All fields shows, and the field keeps its draft
// and focus. A new size, variant, palette and mode restyle it in place.
func TestParameterUpdatesPreserveInputAndActions(t *testing.T) {
	r := start(t, "input", nil)
	click(t, r.tt, "Project name")
	r.tt.Type("Draft stays")
	if n := made(r.tt, func() { r.option(t, "InputOptions", map[string]any{"Leading": "check"}) }); n == 0 || n > 3 {
		t.Errorf("adding the leading icon made %d nodes, want only the icon", n)
	}
	if n := made(r.tt, func() {
		r.set(t, func(st *showcase.Settings) {
			st.Values["size"], st.Values["variant"], st.Primary, st.Mode = "lg", "soft", "black", "dark"
		})
	}); n != 0 {
		t.Errorf("a new look made %d nodes", n)
	}
	r.tt.Type("!")
	if !r.tt.HasText("Value: Draft stays!") || !r.tt.Focused("Project name") {
		t.Fatalf("the draft or the focus was lost: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}

// Scenario "Typed text survives a language switch": the clear button says
// the new language's name, and the field keeps its text and focus.
func TestTypedTextSurvivesALanguageSwitch(t *testing.T) {
	r := start(t, "input", nil)
	click(t, r.tt, "Project name")
	r.tt.Type("Draft")
	r.tt.SetLocale("zh-Hans")
	if _, ok := r.tt.AccessNamed("清空Project name"); !ok || !r.tt.HasText("Value: Draft") || !r.tt.Focused("Project name") {
		t.Fatalf("after the switch: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}

func TestInputNumberPreviewDraftAndSharedSignal(t *testing.T) {
	r := start(t, "input-number", nil)
	changes := r.record(t, "InputNumberOptions.OnValueChange")
	numbers := r.record(t, "InputNumberOptions2.OnValueChange")
	click(t, r.tt, "Quantity")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("-")
	r.value(t, "orientation", "vertical")
	r.value(t, "size", "lg")
	r.value(t, "customIcons", true)
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Quantity"); a.Value != "-" || !a.Focused {
		t.Fatal("presentation edits replaced draft")
	}
	renderChoicePopup(t, r, "number-vertical-invalid")
	r.tt.Key(0, ui.KeyEnter)
	click(t, r.tt, "Increase Quantity")
	if !r.tt.HasText("Value: 4") || changes() != 1 {
		t.Fatal("step count", r.tt.Texts())
	}
	click(t, r.tt, "Set quantity to 50")
	if !r.tt.HasText("Value: 50") || changes() != 1 {
		t.Fatal("app assignment was not silent")
	}
	click(t, r.tt, "Shared amount")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("60")
	if !r.tt.HasText("Shared: 60") || numbers() != 1 {
		t.Fatal("number did not change the shared value once")
	}
	if err := r.tt.Focus("Shared slider"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyEnd)
	if !r.tt.HasText("Shared: 100") || numbers() != 1 {
		t.Fatal("Slider did not share its signal", r.tt.Texts())
	}
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Shared amount"); a.Value != "100" {
		t.Fatal("number did not follow Slider")
	}
	r.value(t, "orientation", "horizontal")
	r.value(t, "disabled", true)
	renderChoicePopup(t, r, "number-horizontal-disabled")
	click(t, r.tt, "Increase Quantity")
	if !r.tt.HasText("Value: 50") || changes() != 1 {
		t.Fatal("disabled number changed")
	}
	clean(t, r.tt)
}

func TestTagsPreviewSeparatesHistoryFromTagChanges(t *testing.T) {
	r := start(t, "input-tags", nil)
	edits := r.record(t, "InputTagsOptions.OnChange")
	changes := r.record(t, "InputTagsOptions.OnTagsChange")
	added := r.record(t, "InputTagsOptions.OnAddTag")
	removed := r.record(t, "InputTagsOptions.OnRemoveTag")
	rejected := r.record(t, "InputTagsOptions.OnInvalid")
	click(t, r.tt, "Tags")
	r.tt.SetClipboard("rust,zig")
	r.tt.Command("paste")
	r.tt.Command("undo")
	r.tt.Command("redo")
	if edits() != 3 || changes() != 0 || added() != 0 || removed() != 0 || rejected() != 0 {
		t.Fatal("restoring the draft changed tags", r.tt.Texts())
	}
	r.tt.Type(",")
	if edits() != 4 || changes() != 1 || added() != 2 || removed() != 0 || rejected() != 0 {
		t.Fatal("typed separator did not add the restored tags", r.tt.Texts())
	}
	clean(t, r.tt)
}

func TestTagsPreviewRetainsDraftAndCountsBatches(t *testing.T) {
	r := start(t, "input-tags", nil)
	changes := r.record(t, "InputTagsOptions.OnTagsChange")
	added := r.record(t, "InputTagsOptions.OnAddTag")
	removed := r.record(t, "InputTagsOptions.OnRemoveTag")
	rejected := r.record(t, "InputTagsOptions.OnInvalid")
	click(t, r.tt, "Tags")
	r.tt.Type("Rust")
	r.value(t, "size", "lg")
	r.value(t, "displayUpper", true)
	r.value(t, "customDelete", true)
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Tags"); a.Value != "Rust" || !a.Focused {
		t.Fatal("tag draft remounted")
	}
	r.tt.Key(0, ui.KeyEnter)
	if changes() != 1 || added() != 1 || removed() != 0 || rejected() != 0 {
		t.Fatal("tag counters", r.tt.Texts())
	}
	r.value(t, "paste", true)
	r.value(t, "normalize", true)
	r.tt.SetClipboard("go,swift")
	r.tt.Command("paste")
	if changes() != 2 || added() != 2 || removed() != 0 || rejected() != 1 {
		t.Fatal("batch admission", r.tt.Texts())
	}
	renderChoicePopup(t, r, "tags")
	click(t, r.tt, "Reverse tags")
	click(t, r.tt, "Remove SWIFT")
	if !r.tt.Focused("Tags") || changes() != 3 || added() != 2 || removed() != 1 || rejected() != 1 {
		t.Fatal("tag reorder/removal")
	}
	r.option(t, "InputTagsOptions", map[string]any{"Invalid": true})
	r.value(t, "readOnly", true)
	renderChoicePopup(t, r, "tags-invalid-readonly")
	clean(t, r.tt)
}

func TestPinPreviewNativePresentationAndSilentWrites(t *testing.T) {
	r := start(t, "pin-input", nil)
	changes := r.record(t, "PinInputOptions.OnChange")
	completions := r.record(t, "PinInputOptions.OnComplete")
	click(t, r.tt, "Verification code")
	r.tt.Type("123")
	r.value(t, "size", "lg")
	r.value(t, "separatorEvery", float64(2))
	r.value(t, "customParts", true)
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Verification code"); a.Value != "123" || !a.Focused {
		t.Fatal("native code identity")
	}
	r.tt.Type("456")
	if !r.tt.HasText("Code complete") || changes() != 2 || completions() != 1 {
		t.Fatal("native completion", r.tt.Texts())
	}
	renderChoicePopup(t, r, "pin-grouped")
	r.value(t, "mask", true)
	r.value(t, "disabled", true)
	renderChoicePopup(t, r, "pin-masked-disabled")
	click(t, r.tt, "Set code externally")
	if changes() != 2 || completions() != 1 {
		t.Fatal("app assignment notified")
	}
	clean(t, r.tt)
}

func TestRatingPreviewCustomLayersAndKeys(t *testing.T) {
	r := start(t, "input-rating", nil)
	changes := r.record(t, "InputRatingOptions.OnChange")
	if err := r.tt.Focus("Rating"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyRight)
	if !r.tt.HasText("Rating: 4") || changes() != 1 {
		t.Fatal("rating step")
	}
	r.value(t, "customIcons", true)
	r.value(t, "customParts", true)
	r.value(t, "size", "xl")
	r.value(t, "hoverable", true)
	if !r.tt.Focused("Rating") {
		t.Fatal("rating presentation lost focus")
	}
	renderChoicePopup(t, r, "rating-custom")
	r.value(t, "orientation", "vertical")
	r.tt.Key(0, ui.KeyDown)
	r.value(t, "clearable", true)
	r.tt.Key(0, ui.KeySpace)
	if !r.tt.HasText("Rating: 0") || changes() != 3 {
		t.Fatal("vertical/clear keys", r.tt.Texts())
	}
	renderChoicePopup(t, r, "rating-vertical-cleared")
	clean(t, r.tt)
}

func TestCheckboxPreviewMixedNativeState(t *testing.T) {
	r := start(t, "checkbox", nil)
	changes := r.record(t, "CheckboxTriOptions.OnStateChange")
	click(t, r.tt, "All items")
	if a, _ := r.tt.AccessByRole(ui.RoleCheckBox, "All items"); a.Mixed || !a.Checked || changes() != 1 {
		t.Fatalf("mixed click: %+v", a)
	}
	click(t, r.tt, "Set mixed externally")
	if a, _ := r.tt.AccessByRole(ui.RoleCheckBox, "All items"); !a.Mixed || changes() != 1 {
		t.Fatalf("mixed app write: %+v", a)
	}
	r.value(t, "variant", "card")
	r.value(t, "customIcons", true)
	renderChoicePopup(t, r, "checkbox-mixed-card")
	clean(t, r.tt)
}

func TestCalendarPreviewNativeModesAndSilentReset(t *testing.T) {
	r := start(t, "calendar", nil)
	dates := r.record(t, "CalendarOptions.OnChange")
	ranges := r.record(t, "RangeCalendarOptions.OnChange")
	click(t, r.tt, "February 20, 2024")
	r.value(t, "size", "lg")
	r.value(t, "color", "info")
	if !r.tt.HasText("Date: 2024-02-20") || dates() != 1 {
		t.Fatal(r.tt.Texts())
	}
	renderChoicePopup(t, r, "calendar-single")
	r.value(t, "range", true)
	click(t, r.tt, "February 22, 2024")
	r.value(t, "months", float64(2))
	click(t, r.tt, "February 18, 2024")
	if !r.tt.HasText("Range: 2024-02-18 to 2024-02-22") || ranges() != 1 {
		t.Fatal(r.tt.Texts())
	}
	renderChoicePopup(t, r, "calendar-range")
	click(t, r.tt, "Reset example dates")
	if dates() != 1 || ranges() != 1 {
		t.Fatal("app reset notified")
	}
	r.value(t, "disabled", true)
	clean(t, r.tt)
}

func TestDatePreviewPopupValidationAndRange(t *testing.T) {
	r := start(t, "input-date", nil)
	dates := r.record(t, "InputDateOptions.OnValueChange")
	ranges := r.record(t, "InputDateOptions2.OnRangeChange")
	click(t, r.tt, "Validate booking")
	if !r.tt.HasText("Choose February 20 or later") || !r.tt.Focused("Date") {
		t.Fatal("form focus", r.tt.Texts())
	}
	r.tt.Key(0, ui.KeyDown)
	r.value(t, "variant", "soft")
	r.value(t, "highlight", true)
	renderChoicePopup(t, r, "date-invalid-popup")
	click(t, r.tt, "February 22, 2024")
	click(t, r.tt, "Validate booking")
	if !r.tt.HasText("Booking accepted") || !r.tt.HasText("Date: 2024-02-22") || dates() != 1 {
		t.Fatal(r.tt.Texts())
	}
	click(t, r.tt, "Date range")
	click(t, r.tt, "February 18, 2024")
	renderChoicePopup(t, r, "date-range-preview")
	click(t, r.tt, "February 25, 2024")
	if !r.tt.HasText("Range: 02-18 to 02-25") || ranges() != 1 {
		t.Fatal(r.tt.Texts())
	}
	click(t, r.tt, "Date")
	r.value(t, "disabled", true)
	if r.tt.HasText("February 2024") {
		t.Fatal("disabled popup remained")
	}
	click(t, r.tt, "Set dates externally")
	if dates() != 1 || ranges() != 1 {
		t.Fatal("external date notified")
	}
	clean(t, r.tt)
}

func TestTimePreviewNativeKeysAndPresentation(t *testing.T) {
	r := start(t, "input-time", nil)
	changes := r.record(t, "InputTimeOptions.OnValueChange")
	r.tt.SetRegion(i18n.Region{Locale: "en-GB", HourCycle: 24})
	a, ok := r.tt.AccessNamed("Time hours")
	if !ok {
		t.Fatal("no hours", r.tt.AccessAll())
	}
	r.tt.ClickAt(a.Bounds.Center())
	r.tt.Key(0, ui.KeyUp)
	r.value(t, "size", "xl")
	r.value(t, "variant", "subtle")
	r.value(t, "color", "warning")
	r.tt.Key(0, ui.KeyRight)
	r.tt.Key(0, ui.KeyDown)
	if !r.tt.HasText("Time: 12:54:42") || changes() != 2 {
		t.Fatal(r.tt.Texts())
	}
	renderChoicePopup(t, r, "time-focused")
	r.value(t, "disabled", true)
	renderChoicePopup(t, r, "time-disabled")
	r.tt.Key(0, ui.KeyUp)
	click(t, r.tt, "Set time externally")
	if !r.tt.HasText("Time: 18:30:42") || changes() != 2 {
		t.Fatal(r.tt.Texts())
	}
	clean(t, r.tt)
}

func TestColorPickerPreviewNativeAndChannels(t *testing.T) {
	r := start(t, "color-picker", nil)
	changes := r.record(t, "ColorPickerOptions.OnChange")
	r.value(t, "throttle", "0")
	click(t, r.tt, "Hex")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("#FF000080")
	click(t, r.tt, "Accent color R")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("128")
	if !r.tt.HasText("Color: #80000080") || !r.tt.HasText("Last reported: #80000080") || changes() != 2 {
		t.Fatal(r.tt.Texts())
	}
	r.value(t, "styled", true)
	r.value(t, "size", "lg")
	if !r.tt.Focused("Accent color R") {
		t.Fatal("appearance reset channel focus")
	}
	renderChoicePopup(t, r, "color-channels")
	r.value(t, "rtl", true)
	if !r.tt.HasText("Color: #80000080") || !r.tt.HasText("Last reported: #80000080") || changes() != 2 {
		t.Fatal("layout setup lost app signals")
	}
	renderChoicePopup(t, r, "color-rtl")
	click(t, r.tt, "Set translucent blue")
	if !r.tt.HasText("Color: #11223344") || !r.tt.HasText("Last reported: #80000080") || changes() != 2 {
		t.Fatal("app assignment notified")
	}
	r.value(t, "disabled", true)
	renderChoicePopup(t, r, "color-disabled")
	click(t, r.tt, "Accent color R")
	r.tt.Key(0, ui.KeyUp)
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Color: #11223344") {
		t.Fatal("disabled color changed")
	}
	clean(t, r.tt)
}

func TestFieldExamplesKeepDraftAcrossPresentationEdits(t *testing.T) {
	for _, id := range []string{"form-field", "field-group"} {
		t.Run(id, func(t *testing.T) {
			r := start(t, id, nil)
			name := "Project input"
			if id == "field-group" {
				name = "Search text"
			}
			click(t, r.tt, name)
			r.tt.Type("Original")
			r.tt.Key(ui.Ctrl, ui.KeyA)
			if id == "form-field" {
				r.value(t, "label", "Updated field")
				r.value(t, "horizontal", true)
				r.value(t, "regionStyles", true)
				r.value(t, "error", "Check this value")
			} else {
				r.value(t, "vertical", true)
				r.value(t, "reversed", true)
			}
			r.value(t, "size", "lg")
			if a, ok := r.tt.AccessByRole(ui.RoleTextField, name); !ok || !a.Focused {
				t.Fatal("presentation edit lost the editor focus")
			}
			r.tt.Type("Replacement")
			a, ok := r.tt.AccessByRole(ui.RoleTextField, name)
			if !ok || a.Value != "Replacement" {
				t.Fatalf("draft/selection was reset: %+v", a)
			}
			if id == "form-field" {
				r.option(t, "FormFieldOptions", map[string]any{"Help": "Edited help", "Error": ""})
				if !r.tt.HasText("Edited help") || r.tt.HasText("Check this value") {
					t.Fatal("computed Options getter ignored All fields")
				}
			}
			r.value(t, "disabled", true)
			r.tt.Type("blocked")
			a, _ = r.tt.AccessByRole(ui.RoleTextField, name)
			if !a.Disabled || a.Value != "Replacement" {
				t.Fatal("disabled field accepted edits")
			}
			clean(t, r.tt)
		})
	}
}

func TestFormPreviewValidationAsyncAndReset(t *testing.T) {
	r := start(t, "form", nil)
	submits := r.record(t, "FormOptions.OnSubmit")
	errs := r.record(t, "FormOptions.OnError")
	click(t, r.tt, "Save project")
	r.tt.Frame()
	field, ok := r.tt.AccessByRole(ui.RoleTextField, "Project name *")
	if !ok || !field.Focused || !r.tt.HasText("Enter a project name") {
		t.Fatal("invalid form did not show error and focus")
	}
	renderChoicePopup(t, r, "form-invalid")
	r.tt.Type("Website draft")
	click(t, r.tt, "Save project")
	if !r.tt.HasText("Saved: Website draft") || submits() != 1 || errs() != 1 || r.tt.HasText("Unsaved changes") {
		t.Fatal("synchronous form submit")
	}
	r.value(t, "async", true)
	click(t, r.tt, "Save project")
	r.value(t, "async", false)
	click(t, r.tt, "Repeat submit")
	if submits() != 2 || errs() != 1 {
		t.Fatal("pending request was repeated")
	}
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Project name *"); !a.Disabled {
		t.Fatal("pending form did not disable native editor")
	}
	renderChoicePopup(t, r, "form-pending")
	click(t, r.tt, "Complete request")
	if !r.tt.HasText("Saved: Website draft") {
		t.Fatal("loading invalidated its own ticket")
	}
	r.value(t, "async", true)
	r.value(t, "loadingAuto", false)
	click(t, r.tt, "Save project")
	click(t, r.tt, "Project name")
	r.tt.Type(" changed")
	if !r.tt.HasText("Unsaved changes") {
		t.Fatal("edited form is not marked as changed")
	}
	click(t, r.tt, "Complete request")
	if !r.tt.HasText("Stale result rejected") {
		t.Fatal("changed draft accepted obsolete result")
	}
	click(t, r.tt, "Restore project name")
	if a, _ := r.tt.AccessByRole(ui.RoleTextField, "Project name *"); a.Value != "Restored project" {
		t.Fatal("reset did not restore application value")
	}
	if submits() != 3 || errs() != 1 || r.tt.HasText("Unsaved changes") {
		t.Fatal("reset baseline or callbacks")
	}
	clean(t, r.tt)
}
