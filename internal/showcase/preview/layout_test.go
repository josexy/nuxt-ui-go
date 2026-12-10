package preview

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

// draftOf is the text of the input assistive technology knows as name.
func draftOf(t *testing.T, tt *ui.Tester, name string) string {
	t.Helper()
	a, ok := tt.AccessNamed(name)
	if !ok {
		t.Fatalf("nothing is named %q: %v", name, tt.Texts())
	}
	return a.Value
}

// The Container preview's padding follows the window, or a fixed value,
// and keeps the draft and its focus as it changes.
func TestContainerPreviewDefaultAndExplicitPadding(t *testing.T) {
	r := start(t, "container", nil)
	check := func(want float32) {
		t.Helper()
		outer, inner := named(t, r.tt, "Container preview"), named(t, r.tt, "Content boundary")
		if got := inner.X - outer.X; got != want {
			t.Fatalf("padding %g, want %g", got, want)
		}
	}
	check(24)
	click(t, r.tt, "Container draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.tt.Type("Edited draft")
	r.value(t, "padding", "0")
	check(0)
	r.value(t, "padding", "default")
	r.tt.Resize(500, 360)
	check(16)
	if !r.tt.Focused("Container draft") || draftOf(t, r.tt, "Container draft") != "Edited draft" {
		t.Fatalf("the padding changes lost the draft or its focus: %q", draftOf(t, r.tt, "Container draft"))
	}
	clean(t, r.tt)
}

// The Card preview's header collapses when it is empty, and its padding
// follows the window.
func TestCardPreviewResponsiveHeaderAndBody(t *testing.T) {
	r := start(t, "card", nil)
	r.tt.Resize(500, 360)
	r.value(t, "label", "")
	if d := named(t, r.tt, "A native Go component"); d.X != 40 || d.Y != 44 {
		t.Fatalf("a description alone is at %+v, want 24 + 16, 24 + 16 + 4", d)
	}
	r.value(t, "description", "")
	if b := named(t, r.tt, "A focused space for related content."); b.X != 40 || b.Y != 40 {
		t.Fatalf("an empty header kept its space: %+v", b)
	}
	r.tt.Resize(760, 360)
	if b := named(t, r.tt, "A focused space for related content."); b.X != 48 || b.Y != 48 {
		t.Fatalf("the wide body's padding: %+v", b)
	}
	clean(t, r.tt)
}

func TestCardPreviewEditingSurvivesHeaderRemoval(t *testing.T) {
	r := start(t, "card", nil)
	click(t, r.tt, "Card draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	r.set(t, func(st *showcase.Settings) { st.Values["label"], st.Values["description"] = "", "" })
	if !r.tt.Focused("Card draft") {
		t.Fatal("clearing the header lost the editor's focus")
	}
	r.tt.Type("Replaced draft")
	if !r.tt.HasExactText("Draft: Replaced draft") {
		t.Fatalf("clearing the header lost the selection: %v", r.tt.Texts())
	}
	r.value(t, "label", "Restored header")
	if !r.tt.Focused("Card draft") || !r.tt.HasExactText("Restored header") {
		t.Fatal("restoring the header lost the editor's focus")
	}
	clean(t, r.tt)
}

// The Separator preview's content follows its priority, and an editor in
// it keeps its focus and selection as the layout changes.
func TestSeparatorPreviewContentAndState(t *testing.T) {
	r := start(t, "separator", nil)
	r.value(t, "avatar", true)
	if _, ok := r.tt.AccessNamed("Separator member"); ok {
		t.Fatal("the avatar replaced the label")
	}
	r.value(t, "label", "")
	if a := named(t, r.tt, "Separator member"); a.W != 20 || a.H != 20 {
		t.Fatalf("the default avatar is %+v", a)
	}
	r.value(t, "editor", true)
	if _, ok := r.tt.AccessNamed("Separator member"); ok {
		t.Fatal("the avatar replaced the content")
	}
	click(t, r.tt, "Separator draft")
	r.tt.Key(ui.Ctrl, ui.KeyA)
	n := made(r.tt, func() { r.value(t, "position", "start") })
	if !r.tt.Focused("Separator draft") {
		t.Fatal("the position change lost the editor's focus")
	}
	if n > 4 {
		t.Errorf("the position change made %d nodes, more than its lines", n)
	}
	r.tt.Type("Replaced draft")
	if !r.tt.HasExactText("Draft: Replaced draft") {
		t.Fatalf("the position change lost the selection: %v", r.tt.Texts())
	}
	r.set(t, func(st *showcase.Settings) { st.Values["orientation"], st.Values["position"] = "vertical", "end" })
	if !r.tt.Focused("Separator draft") || !r.tt.HasExactText("Draft: Replaced draft") {
		t.Fatal("the vertical layout lost the draft or its focus")
	}
	clean(t, r.tt)
}

// The Main preview's card follows its title.
func TestMainPreviewTitle(t *testing.T) {
	r := start(t, "main", nil)
	r.value(t, "label", "Inbox")
	if !r.tt.HasExactText("Inbox") || !r.tt.HasExactText("Main application content") {
		t.Fatalf("the card did not follow its title: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}
