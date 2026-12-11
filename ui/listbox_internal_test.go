package nui

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// numberedListbox are n options, "Item 000000" onward, with their number
// as ID.
func numberedListbox(n int) []ListboxItem {
	items := make([]ListboxItem, n)
	for i := range items {
		items[i] = ListboxItem{ID: strconv.Itoa(i), Label: fmt.Sprintf("Item %06d", i)}
	}
	return items
}

// useHeldWorker has the components made from now on search on a worker
// whose first search waits for release.
func useHeldWorker(t *testing.T) *heldChoiceSearch {
	held := holdFirstChoiceSearch(t)
	before := makeChoiceSearchWorker
	makeChoiceSearchWorker = func() *choiceSearchWorker { return held.worker }
	t.Cleanup(func() { makeChoiceSearchWorker = before })
	return held
}

// awaitText advances tt until it shows text.
func awaitText(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Advance(16 * time.Millisecond)
		if tt.HasText(text) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("%q did not show: %v", text, tt.Texts())
}

// While a background search runs, the query stays editable, and Enter
// chooses nothing until the latest query's result shows.
func TestListboxTypingStaysAvailableWhileSearching(t *testing.T) {
	held := useHeldWorker(t)
	value, query := ui.NewSignal(""), ui.NewSignal("")
	changes, activations := 0, 0
	tt := tester(t, func() {
		Listbox(App(AppConfig{DisableAnimations: true}), value, numberedListbox(10000), ListboxOptions{
			Label: "Choices", Filter: true, FilterInput: &InputOptions{Label: "Search"}, SearchTerm: query, Height: 300,
			OnChange: func() { changes++ }, OnSelect: func(string) { activations++ },
		}).Style(s.Width(400))
	}, 440, 360)
	if held.calls.Load() != 0 {
		t.Fatal("an empty query searched")
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("Item")
	held.next(t)
	if !tt.Focused("Search") || tt.HasText("Item 000000") {
		t.Fatal("a large search blocked typing or showed rows before its result")
	}
	tt.Type(" 009999")
	tt.Key(0, ui.KeyEnter)
	if query.Peek() != "Item 009999" || value.Peek() != "" || changes != 0 || activations != 0 {
		t.Fatal("Enter while searching chose an old row, or the typing was lost")
	}
	held.release()
	awaitText(t, tt, "Item 009999")
	if tt.HasText("Item 000000") {
		t.Fatal("the superseded query's result showed")
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "9999" || changes != 1 || activations != 1 {
		t.Fatalf("the result chose %q (%d changes, %d activations)", value.Peek(), changes, activations)
	}
	clean(t, tt)
}

// A search waiting on its worker asks for no frames; its result lands by
// itself.
func TestListboxWaitingSearchDoesNotPoll(t *testing.T) {
	held := useHeldWorker(t)
	tt := tester(t, func() {
		Listbox(App(AppConfig{DisableAnimations: true}), ui.NewSignal(""), numberedListbox(10000), ListboxOptions{Label: "Choices", SearchTerm: ui.NewSignal("Item"), Height: 300}).Style(s.Width(400))
	}, 440, 360)
	held.next(t)
	tt.Frame()
	frames, made := tt.Stats().Frames, tt.Stats().Made
	tt.Advance(time.Second)
	if tt.Stats().Frames != frames || tt.Stats().Made != made {
		t.Fatal("a waiting search painted or made something")
	}
	held.release()
	awaitText(t, tt, "Item 000000")
	clean(t, tt)
}

// The Listbox halves of TestChoiceComponentsUnmountCloseAndRemount: a
// Listbox going cancels its search, and made again with new items it
// searches them alone.
func TestListboxSearchStopsWithItsComponent(t *testing.T) {
	held := useHeldWorker(t)
	shown := ui.NewSignal(true)
	items := ui.NewSignalFunc(numberedListbox(100), nil)
	value, chosen := ui.NewSignal(""), ""
	tt := tester(t, func() {
		ui.Show(shown.Get, func() {
			Listbox(App(AppConfig{DisableAnimations: true}), value, items, ListboxOptions{Label: "Choices", Filter: true, FilterInput: &InputOptions{Label: "Search"},
				SearchExecution: SearchBackground, OnSelect: func(id string) { chosen = id }}).Style(s.Width(400))
		})
	}, 600, 500)
	click(t, tt, "Search")
	tt.Type("Item")
	old := held.next(t)
	tt.Key(0, ui.KeyEnter)
	if chosen != "" {
		t.Fatal("Enter while searching chose a row")
	}
	shown.Set(false)
	tt.Frame()
	if old.ctx.Err() == nil {
		t.Fatal("unmounting left the search running")
	}
	next := numberedListbox(100)
	next[99].Label = "Current target"
	items.Set(next)
	shown.Set(true)
	tt.Frame()
	click(t, tt, "Search")
	tt.Type("Current target")
	held.release()
	awaitText(t, tt, "Current target")
	if tt.HasText("Item 000000") {
		t.Fatal("the old items' result crossed into the new listbox")
	}
	tt.Key(0, ui.KeyEnter)
	if chosen != "99" {
		t.Fatalf("Enter chose %q, want 99", chosen)
	}
	clean(t, tt)
}

// The Listbox half of TestChoiceComponentsExternalBypassCancelsLocalWork:
// IgnoreFilter cancels the search in flight and shows the app's items.
func TestListboxIgnoreFilterCancelsTheSearch(t *testing.T) {
	held := useHeldWorker(t)
	ignore := ui.NewSignal(false)
	tt := tester(t, func() {
		Listbox(App(AppConfig{DisableAnimations: true}), ui.NewSignal(""), numberedListbox(100), func() ListboxOptions {
			return ListboxOptions{Label: "Choices", Filter: true, FilterInput: &InputOptions{Label: "Search"}, SearchExecution: SearchBackground, IgnoreFilter: ignore.Get()}
		}).Style(s.Width(400))
	}, 600, 500)
	click(t, tt, "Search")
	tt.Type("Item")
	old := held.next(t)
	ignore.Set(true)
	tt.Frame()
	if old.ctx.Err() == nil || !tt.HasText("Item 000000") {
		t.Fatal("IgnoreFilter did not cancel the search or show the app's items")
	}
	tt.Type("never matches")
	held.release()
	waitChoiceWorker(t, held.worker)
	tt.Advance(50 * time.Millisecond)
	if held.calls.Load() != 1 || !tt.HasText("Item 000000") {
		t.Fatal("the app's query searched, or a canceled result replaced the app's items")
	}
	clean(t, tt)
}

// The half of TestListboxSubmissionOwnsNestedDescriptors that still
// applies: items without a unique ID, or of no known kind, are refused.
// The app's slice is the listbox's to read, not to copy, so the
// ownership half has no counterpart in the current API.
func TestListboxRejectsInvalidItems(t *testing.T) {
	for _, invalid := range [][]ListboxItem{{{ID: ""}}, {{ID: "a"}, {ID: "a"}}, {{ID: "a", Kind: 255}}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("%v was accepted", invalid)
				}
			}()
			newListboxSource(invalid)
		}()
	}
	if src := newListboxSource(nil); len(src.items) != 0 {
		t.Fatal("no items made rows")
	}
}
