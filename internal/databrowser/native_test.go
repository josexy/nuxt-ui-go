package databrowser

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDataBrowserActivatesCursorWithoutChangingSelection(t *testing.T) {
	a := New(100)
	tt := ui.NewTester(a.View, 1100, 800)
	t.Cleanup(tt.Close)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := tt.Click("Task 00001"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !a.Editing.Peek() || a.EditID != "task-1" || a.EditName.Peek() != "Task 00002" {
		t.Fatal("activation edited the selected row instead of the cursor", a.EditID, a.EditName.Peek())
	}
	if a.Selected.PeekLen() != 1 || !a.Selected.PeekHas("task-0") {
		t.Fatal("activation changed selection", a.SelectedIDs())
	}
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("Edit task"); err != nil {
		t.Fatal(err)
	}
	if a.EditID != "task-0" {
		t.Fatal("toolbar did not edit the selected record", a.EditID)
	}
	a.Deactivate()
	tt.Frame()
	if a.Editing.Peek() || a.Filters.Peek() {
		t.Fatal("deactivation retained a transient overlay")
	}
	if len(tt.Untracked()) != 0 || len(tt.OwnedWrites()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatal("lifecycle", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestDataBrowserNativeFilterPageEditIdentity(t *testing.T) {
	a := New(1000)
	tt := ui.NewTester(a.View, 1100, 800)
	t.Cleanup(tt.Close)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	click := func(name string) {
		t.Helper()
		v, ok := tt.AccessNamed(name)
		if !ok {
			r, found := tt.Find(name)
			if !found {
				t.Fatalf("missing %s: %q", name, tt.Texts())
			}
			v.Bounds = r
		}
		tt.ClickAt(ui.Point{X: v.Bounds.X + min(float32(4), v.Bounds.W/2), Y: v.Bounds.Y + v.Bounds.H/2})
	}
	click("Task 00001")
	click("Task")
	click("Task")
	click("Edit task")
	click("Task name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Renamed original")
	click("Save task")
	if a.All.Peek()[0].Name != "Renamed original" || a.All.Peek()[99].Name == "Renamed original" {
		t.Fatal("edit used display index")
	}
	tt.Advance(6 * time.Second)
	click("Next page")
	if a.Page.Peek() != 2 || a.Total.Peek() != 1000 {
		t.Fatal("pagination")
	}
	click("Search tasks")
	tt.Type("00001")
	if a.Total.Peek() != 0 || a.Page.Peek() != 1 {
		t.Fatal("search did not reset page")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	click("Filters")
	click("Active tasks only")
	click("Apply filters")
	tt.Advance(time.Second)
	if a.Total.Peek() != 666 {
		t.Fatal("active filter", a.Total.Peek())
	}
	click("Engineering")
	if a.Total.Peek() != 333 {
		t.Fatal("team filter", a.Total.Peek())
	}
	a.Deactivate()
	tt.Frame()
	if v := tt.Untracked(); len(v) > 0 {
		t.Fatal(v)
	}
	if v := tt.OwnedWrites(); len(v) > 0 {
		t.Fatal(v)
	}
	if v := tt.StaticEffects(); len(v) > 0 {
		t.Fatal(v)
	}
}
