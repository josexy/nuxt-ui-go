package preview

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
)

// The Toggle preview keeps its pressed state and focus as its look and the
// appearance change, restyling in place, and a loading toggle takes no
// press.
func TestTogglePreviewPreservesState(t *testing.T) {
	r := start(t, "toggle", nil)
	click(t, r.tt, "Favorite")
	if !r.tt.HasText("Pressed: true · Changes: 1") {
		t.Fatalf("the toggle did not turn on: %v", r.tt.Texts())
	}
	if n := made(r.tt, func() {
		r.set(t, func(st *showcase.Settings) { st.Values["activeVariant"], st.Mode = "outline", "dark" })
	}); n != 0 {
		t.Fatalf("a new look made %d nodes", n)
	}
	if !r.tt.HasText("Pressed: true · Changes: 1") || !r.tt.Focused("Favorite") {
		t.Fatal("a new look lost the pressed state or the focus")
	}
	r.tt.Key(0, ui.KeySpace)
	if !r.tt.HasText("Pressed: false · Changes: 2") {
		t.Fatal("Space did not turn the toggle off")
	}
	r.value(t, "loading", true)
	click(t, r.tt, "Favorite")
	if !r.tt.HasText("Pressed: false · Changes: 2") {
		t.Fatal("a loading toggle took a press")
	}
	clean(t, r.tt)
}

// The ToggleGroup preview clears and keeps its single selection as
// PreventDeselect says, adds to and takes from its multiple one, keeps both
// as the items reverse, and fits a narrow window vertically.
func TestToggleGroupPreviewSelectionAndLayout(t *testing.T) {
	r := start(t, "toggle-group", nil)
	click(t, r.tt, "Center")
	click(t, r.tt, "Center")
	if !r.tt.HasText("Single:  · Changes: 2") {
		t.Fatalf("the single selection did not clear: %v", r.tt.Texts())
	}
	r.value(t, "preventDeselect", true)
	click(t, r.tt, "Right")
	click(t, r.tt, "Right")
	if !r.tt.HasText("Single: right · Changes: 3") {
		t.Fatal("PreventDeselect did not keep the selection")
	}
	click(t, r.tt, "Underline")
	if !r.tt.HasText("Multiple: [italic underline] · Changes: 1") {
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
	if !r.tt.HasText("Multiple: [underline] · Changes: 2") || !r.tt.HasText("Single: right · Changes: 3") {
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
	click(t, r.tt, "Center")
	r.option(t, "ToggleGroupItems", []any{
		map[string]any{"Value": "left", "Label": "Left", "AccessibleLabel": "Left"},
		map[string]any{"Value": "center", "Label": "Middle", "AccessibleLabel": "Middle"},
		map[string]any{"Value": "right", "Label": "Right", "AccessibleLabel": "Right"},
	})
	if !r.tt.Focused("Middle") || !r.tt.HasText("Single: center · Changes: 1") {
		t.Fatalf("renaming the item lost its focus or the selection: %v", r.tt.Texts())
	}
	clean(t, r.tt)
}
