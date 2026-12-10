package preview

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

// The Input preview keeps its focus as its avatar and loading icon change,
// connects its callbacks, and moves the loading icon to the start in the
// avatar's place.
func TestInputPreviewAccessoriesAndCallbacks(t *testing.T) {
	r := start(t, "input", nil)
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
	if !r.tt.HasText("Value: Updated") || !r.tt.HasText("Changes: 2 · Submits: 1 · Clears: 0") {
		t.Fatalf("the value or the callbacks are not connected: %v", r.tt.Texts())
	}
	click(t, r.tt, "Clear Project name")
	if !r.tt.HasText("Changes: 3 · Submits: 1 · Clears: 1") || !r.tt.Focused("Project name") {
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
			r.option(t, binding, map[string]any{"MaxLength": float64(4)})
			click(t, r.tt, "Project name")
			r.tt.Type("abcd")
			r.tt.Key(0, ui.KeyHome)
			r.tt.Key(0, ui.KeyRight)
			r.tt.Key(0, ui.KeyRight)
			r.tt.Type("X")
			r.tt.Key(0, ui.KeyBackspace)
			want := "Changes: 2 · Clears: 0"
			if id == "input" {
				want = "Changes: 2 · Submits: 0 · Clears: 0"
			}
			if !r.tt.HasText(want) || !r.tt.Focused("Project name") {
				t.Fatalf("the limit: %v", r.tt.Texts())
			}
			r.tt.Key(ui.Ctrl, ui.KeyA)
			r.tt.Command("copy")
			if r.tt.Clipboard() != "acd" {
				t.Fatalf("the edit gave %q, want acd", r.tt.Clipboard())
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
	if !r.tt.HasText("Changes: 2 · Clears: 1") || !r.tt.Focused("Project name") {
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
