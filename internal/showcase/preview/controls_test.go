package preview

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

func TestChoicePreviewsKeepSelectionAndCounts(t *testing.T) {
	for _, id := range []string{"checkbox", "switch", "checkbox-group", "radio-group"} {
		t.Run(id, func(t *testing.T) {
			r := start(t, id, nil)
			name, callback, state := "Enable notifications", "CheckboxOptions.OnChange", "Enabled: true"
			if id == "switch" {
				callback = "SwitchOptions.OnChange"
			}
			if id == "checkbox-group" || id == "radio-group" {
				name, callback = "Go", "RadioGroupOptions.OnChange"
				state = "Selected: go"
				if id == "checkbox-group" {
					callback, state = "CheckboxGroupOptions.OnChange", "Selected: [go]"
				}
			}
			changes := r.record(t, callback)
			click(t, r.tt, name)
			if changes() != 1 || !r.tt.HasText(state) {
				t.Fatal("choice did not notify once")
			}
			r.value(t, "customIcons", true)
			r.value(t, "color", "warning")
			r.value(t, "size", "lg")
			if id == "checkbox-group" || id == "radio-group" {
				click(t, r.tt, "Reverse choices")
				r.value(t, "horizontal", true)
			}
			if changes() != 1 || !r.tt.HasText(state) {
				t.Fatal("presentation/reorder emitted a change")
			}
			r.value(t, "disabled", true)
			click(t, r.tt, name)
			if changes() != 1 || !r.tt.HasText(state) {
				t.Fatal("disabled preview accepted a change")
			}
			clean(t, r.tt)
		})
	}
}

func TestSliderPreviewSharedValueAndFieldError(t *testing.T) {
	r := start(t, "slider", nil)
	changes := r.record(t, "SliderOptions.OnChange")
	commits := r.record(t, "SliderOptions.OnCommit")
	shared := r.record(t, "SliderOptions2.OnChange")
	if err := r.tt.Focus("Volume"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyRight)
	if !r.tt.HasText("Value: 45") || changes() != 1 || commits() != 1 || shared() != 0 {
		t.Fatal("shared slider callbacks do not describe the edited instance")
	}
	r.value(t, "fieldError", true)
	r.value(t, "vertical", true)
	r.value(t, "customParts", true)
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Choose another value") || !r.tt.Focused("Volume") {
		t.Fatal("field options did not update in place")
	}
	if a, _ := r.tt.AccessByRole(ui.RoleSlider, "Shared volume"); a.Now != 45 {
		t.Fatal("second slider lost its shared value")
	}
	clean(t, r.tt)
}

func TestRangeSliderPreviewKeepsEndpointsAcrossOptions(t *testing.T) {
	r := start(t, "slider", nil)
	changes := r.record(t, "RangeSliderOptions.OnChange")
	commits := r.record(t, "RangeSliderOptions.OnCommit")
	if err := r.tt.Focus("Price range minimum"); err != nil {
		t.Fatal(err)
	}
	r.tt.Key(0, ui.KeyRight)
	if !r.tt.HasText("Range: 25–80") || changes() != 1 || commits() != 1 {
		t.Fatal("range edit did not update its counters")
	}
	r.value(t, "minimumGap", 4.0)
	r.value(t, "vertical", true)
	r.value(t, "customParts", true)
	r.value(t, "rangeReadOnly", true)
	r.tt.Key(0, ui.KeyUp)
	if !r.tt.Focused("Price range minimum") || !r.tt.HasText("Range: 25–80") || changes() != 1 || commits() != 1 {
		t.Fatal("read-only/presentation changed the range or its focus")
	}
	r.value(t, "rangeReadOnly", false)
	r.tt.Key(0, ui.KeyEnd)
	if !r.tt.HasText("Range: 60–80") || changes() != 2 || commits() != 2 {
		t.Fatal("minimum gap did not update")
	}
	clean(t, r.tt)
}

// The Toggle preview keeps its pressed state and focus as its look and the
// appearance change, restyling in place, and a loading toggle takes no
// press.
func TestTogglePreviewPreservesState(t *testing.T) {
	r := start(t, "toggle", nil)
	changes := r.record(t, "ToggleButtonOptions.OnChange")
	click(t, r.tt, "Favorite")
	if !r.tt.HasText("Pressed: true") || changes() != 1 {
		t.Fatalf("the toggle did not turn on: %v", r.tt.Texts())
	}
	if n := made(r.tt, func() {
		r.set(t, func(st *showcase.Settings) { st.Values["activeVariant"], st.Mode = "outline", "dark" })
	}); n != 0 {
		t.Fatalf("a new look made %d nodes", n)
	}
	if !r.tt.HasText("Pressed: true") || changes() != 1 || !r.tt.Focused("Favorite") {
		t.Fatal("a new look lost the pressed state or the focus")
	}
	r.tt.Key(0, ui.KeySpace)
	if !r.tt.HasText("Pressed: false") || changes() != 2 {
		t.Fatal("Space did not turn the toggle off")
	}
	r.value(t, "loading", true)
	click(t, r.tt, "Favorite")
	if !r.tt.HasText("Pressed: false") || changes() != 2 {
		t.Fatal("a loading toggle took a press")
	}
	clean(t, r.tt)
}

// The ToggleGroup preview clears and keeps its single selection as
// PreventDeselect says, adds to and takes from its multiple one, keeps both
// as the items reverse, and fits a narrow window vertically.
func TestToggleGroupPreviewSelectionAndLayout(t *testing.T) {
	r := start(t, "toggle-group", nil)
	single := r.record(t, "ToggleGroupOptions.OnChange")
	multiple := r.record(t, "ToggleGroupOptions2.OnChange")
	click(t, r.tt, "Center")
	click(t, r.tt, "Center")
	if !r.tt.HasExactText("Single: ") || single() != 2 {
		t.Fatalf("the single selection did not clear: %v", r.tt.Texts())
	}
	r.value(t, "preventDeselect", true)
	click(t, r.tt, "Right")
	click(t, r.tt, "Right")
	if !r.tt.HasText("Single: right") || single() != 3 {
		t.Fatal("PreventDeselect did not keep the selection")
	}
	click(t, r.tt, "Underline")
	if !r.tt.HasText("Multiple: [italic underline]") || multiple() != 1 {
		t.Fatal("the multiple selection did not add")
	}
	click(t, r.tt, "Italic")
	before := named(t, r.tt, "Left")
	if n := made(r.tt, func() { click(t, r.tt, "Reverse items") }); n != 0 {
		t.Fatalf("reversing the items made %d nodes", n)
	}
	if named(t, r.tt, "Left").X <= before.X {
		t.Fatal("the items did not reverse")
	}
	if !r.tt.HasText("Multiple: [underline]") || multiple() != 2 || !r.tt.HasText("Single: right") || single() != 3 {
		t.Fatal("reversing the items lost the selections")
	}
	r.value(t, "orientation", "vertical")
	r.tt.Resize(380, 600)
	for _, label := range []string{"Left", "Center", "Right", "Italic", "Underline"} {
		b := named(t, r.tt, label)
		if b.X < 0 || b.X+b.W > 380 || b.Y+b.H > 600 {
			t.Fatalf("%s does not fit the narrow vertical layout: %+v", label, b)
		}
	}
	clean(t, r.tt)
}

// Renaming the pressed item through All fields relabels its toggle in place:
// the group keys its items by Value, so the toggle keeps the focus and the
// selection.
func TestToggleGroupPreviewItemsEditInPlace(t *testing.T) {
	r := start(t, "toggle-group", nil)
	changes := r.record(t, "ToggleGroupOptions.OnChange")
	click(t, r.tt, "Center")
	r.option(t, "ToggleGroupItems", []any{
		map[string]any{"Value": "left", "Label": "Left", "AccessibleLabel": "Left"},
		map[string]any{"Value": "center", "Label": "Middle", "AccessibleLabel": "Middle"},
		map[string]any{"Value": "right", "Label": "Right", "AccessibleLabel": "Right"},
	})
	if !r.tt.Focused("Middle") || !r.tt.HasText("Single: center") || changes() != 1 {
		t.Fatalf("renaming the item lost its focus or the selection: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}

// The Listbox preview connects its callbacks, keeps the selection by ID
// as the items reorder and the look changes, follows the switch that
// cancels Café, and chooses several with Multiple; another preview keeps
// its own data.
func TestListboxPreviewChoosesFiltersAndReorders(t *testing.T) {
	r := start(t, "listbox", nil)
	changes := r.record(t, "ListboxOptions.OnChange")
	queries := r.record(t, "ListboxOptions.OnSearchTermChange")
	highlights := r.record(t, "ListboxOptions.OnHighlight")
	attempts := r.record(t, "ListboxOptions.OnSelect")
	click(t, r.tt, "Go")
	if !r.tt.HasText("Selected: go") || changes() != 1 {
		t.Fatalf("clicking Go: %v", r.tt.Texts())
	}
	before := named(t, r.tt, "Go")
	click(t, r.tt, "Reorder options")
	if named(t, r.tt, "Go") == before || !r.tt.HasText("Selected: go") || changes() != 1 {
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
	if queries() != 1 || highlights() != 1 || attempts() != 1 || !r.tt.HasText("Selected: go") || changes() != 1 {
		t.Fatalf("Enter on the protected Café: %v", r.tt.Texts())
	}
	r.value(t, "protect", false)
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Selected: exact") || changes() != 2 {
		t.Fatalf("Enter on Café unprotected: %v", r.tt.Texts())
	}
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Key(0, ui.KeyBackspace)
	r.value(t, "multiple", true)
	click(t, r.tt, "Rust")
	click(t, r.tt, "TypeScript")
	if !r.tt.HasText("Selected: rust, typescript") || changes() != 4 {
		t.Fatalf("Multiple: %v", r.tt.Texts())
	}
	other := start(t, "listbox", nil)
	if other.tt.HasText("Selected: rust") {
		t.Fatalf("another preview shared the first one's data: %v", other.tt.Texts())
	}
	clean(t, r.tt)
}

func renderChoicePopup(t *testing.T, r *running, id string) {
	t.Helper()
	if out := os.Getenv("NUI_PARITY_OUT"); out != "" {
		for _, mode := range []string{"light", "dark"} {
			r.set(t, func(s *showcase.Settings) { s.Mode = mode })
			r.tt.SetScale(2)
			r.tt.Advance(time.Second)
			writePNG(t, filepath.Join(out, id+"-open-"+mode+".png"), r.tt.Image())
		}
	}
}

func TestSelectPreviewBindsSharedGetterOptions(t *testing.T) {
	r := start(t, "select", nil)
	changes := r.record(t, "SelectOptions.OnChange")
	click(t, r.tt, "Language")
	r.tt.Advance(time.Second)
	click(t, r.tt, "Rust")
	r.value(t, "customIcons", true)
	r.value(t, "color", "warning")
	r.option(t, "SelectOptions", map[string]any{"Invalid": true})
	a, _ := r.tt.AccessByRole(ui.RolePopUpButton, "Language")
	if a.Value != "Rust" || !a.Invalid || !r.tt.HasText("Selected: rust") || changes() != 1 {
		t.Fatalf("getter overrides/selection: %+v", a)
	}
	click(t, r.tt, "Language")
	renderChoicePopup(t, r, "select")
	clean(t, r.tt)
}

func TestInputMenuPreviewKeepsQueryAndTagEdits(t *testing.T) {
	r := start(t, "input-menu", nil)
	click(t, r.tt, "Project name")
	r.tt.Type("ru")
	r.option(t, "InputMenuOptions", map[string]any{"Invalid": true})
	r.value(t, "customIcons", false)
	r.value(t, "size", "lg")
	if !r.tt.Focused("Project name") {
		t.Fatal("presentation update lost query editor")
	}
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Selected: rust") {
		t.Fatalf("selection lost: %v", r.tt.Texts())
	}
	r.value(t, "multiple", true)
	click(t, r.tt, "Project name")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("go")
	r.tt.Key(0, ui.KeyEnter)
	if _, ok := r.tt.AccessNamed("Remove Go"); !ok {
		t.Fatal("multiple preview did not create a tag")
	}
	r.tt.Key(0, ui.KeyDown)
	renderChoicePopup(t, r, "input-menu")
	clean(t, r.tt)
}

func TestSelectMenuPreviewCancellationAndRemotePublication(t *testing.T) {
	r := start(t, "select-menu", nil)
	changes := r.record(t, "SelectMenuOptions.OnChange")
	click(t, r.tt, "Languages")
	r.tt.Type("cafe")
	r.tt.Key(0, ui.KeyEnter)
	if r.tt.HasText("Selected: exact") || changes() != 0 {
		t.Fatal("protected selection changed")
	}
	r.value(t, "protect", false)
	r.tt.Key(0, ui.KeyEnter)
	if !r.tt.HasText("Selected: exact") || changes() != 1 {
		t.Fatal("unprotected selection failed")
	}
	r.value(t, "color", "warning")
	click(t, r.tt, "Reorder options")
	if !r.tt.HasText("Selected: exact") || changes() != 1 {
		t.Fatal("reorder notified")
	}
	click(t, r.tt, "Languages")
	renderChoicePopup(t, r, "select-menu")
	r.tt.Key(0, ui.KeyEscape)
	r.value(t, "remote", true)
	click(t, r.tt, "Remote options")
	r.tt.Type("first")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("new")
	r.tt.Key(0, ui.KeyEscape)
	click(t, r.tt, "Complete stale request")
	if !r.tt.HasText("Stale result rejected") {
		t.Fatalf("remote simulation accepted stale request: %v", r.tt.Texts())
	}
	click(t, r.tt, "Complete current request")
	click(t, r.tt, "Remote options")
	r.tt.Advance(time.Second)
	if !r.tt.HasText("Result: new") {
		t.Fatal("remote publication missing")
	}
	clean(t, r.tt)
}

func TestCommandPreviewLocalAndExternalResults(t *testing.T) {
	r := start(t, "command-palette", nil)
	runs := r.record(t, "CommandPaletteOptions.OnSelect")
	app := r.example.(*command_paletteExample)
	click(t, r.tt, "Open commands")
	renderChoicePopup(t, r, "command-local")
	r.tt.Type("invoice")
	if !r.tt.HasText("Create document") || r.tt.HasText("Service status") {
		t.Fatal(r.tt.Texts())
	}
	r.value(t, "size", "lg")
	if !r.tt.Focused("Search Command palette") || app.Query.Peek() != "invoice" {
		t.Fatal("presentation lost editor")
	}
	renderChoicePopup(t, r, "command-match")
	r.tt.Key(0, ui.KeyEnter)
	if runs() != 1 || app.Open.Peek() {
		t.Fatal("activation")
	}
	app.Query.Set("")
	click(t, r.tt, "Open commands")
	click(t, r.tt, "Appearance options")
	if app.Parent.Peek() != "appearance" || !r.tt.HasText("Dark workspace") {
		t.Fatal("nested level")
	}
	renderChoicePopup(t, r, "command-nested")
	r.tt.Key(0, ui.KeyBackspace)
	r.tt.Key(0, ui.KeyEnd)
	r.tt.Key(0, ui.KeyEnter)
	if runs() != 1 || !app.Open.Peek() || app.Status.Peek() != "Activation prevented" {
		t.Fatal("cancelled action")
	}
	r.value(t, "manual", true)
	click(t, r.tt, "Complete search")
	click(t, r.tt, "Search Command palette")
	// End scrolled to the protected command. Reveal the first row before
	// testing that it stays inert while the next search is pending.
	r.tt.Key(0, ui.KeyHome)
	r.tt.Type("invoice")
	r.tt.Type("x")
	click(t, r.tt, "Try stale result")
	if app.Status.Peek() != "Stale result rejected" || !app.Results.Peek().Pending {
		t.Fatal("obsolete publication accepted")
	}
	click(t, r.tt, "File Create document Local")
	if runs() != 1 || !app.Open.Peek() {
		t.Fatal("pending result activated")
	}
	click(t, r.tt, "Fail search")
	if !r.tt.HasText("Search unavailable") {
		t.Fatal("error missing")
	}
	renderChoicePopup(t, r, "command-error")
	app.Query.Set("Local")
	r.tt.Frame()
	click(t, r.tt, "Complete search")
	click(t, r.tt, "File Create document Local")
	if runs() != 2 || app.Open.Peek() {
		t.Fatal("current publication")
	}
	app.Query.Set("")
	click(t, r.tt, "Open commands")
	before := app.Results.Peek()
	r.example.Dispose()
	click(t, r.tt, "Complete search")
	if got := app.Results.Peek(); !got.Pending || got.Query != before.Query || len(got.Items) != 0 {
		t.Fatal("disposed example published")
	}
	clean(t, r.tt)
}
