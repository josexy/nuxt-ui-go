package nui

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/cases"
)

func listboxSearchData(records ...choiceSearchRecord) *choiceSearchData {
	data := &choiceSearchData{kind: searchListbox, records: records}
	for _, r := range records {
		if !r.structural {
			data.candidates++
		}
	}
	return data
}

// numberedChoices are n choices, "Item 000000" onward, with their number
// as ID.
func numberedChoices(n int) *choiceSearchData {
	data := &choiceSearchData{kind: searchListbox, candidates: n, records: make([]choiceSearchRecord, n)}
	for i := range data.records {
		data.records[i] = choiceSearchRecord{id: strconv.Itoa(i), label: fmt.Sprintf("Item %06d", i)}
	}
	return data
}

func searchOnce(index *choiceSearchIndex, data *choiceSearchData, query string, fields []string) choiceSearchResult {
	job := choiceSearchJob{key: choiceSearchFor(data, query, fields, SearchImmediate), ctx: context.Background()}
	return runChoiceSearch(job, index)
}

func resultIDs(data *choiceSearchData, r *choiceSearchResult) []string {
	ids := []string{}
	for _, i := range r.indices {
		ids = append(ids, data.records[i].id)
	}
	return ids
}

func TestChoiceSearchPreservesMatchingAndGrouping(t *testing.T) {
	src := newListboxSource([]ListboxItem{
		{ID: "heading", Label: "Heading", Group: "one", Kind: ListboxLabel},
		{ID: "contains", Label: "A café", Group: "one"},
		{ID: "prefix", Label: "Cafeteria", Group: "one"},
		{ID: "exact", Label: "CAFÉ", Group: "one", Disabled: true},
		{ID: "separator", Group: "one", Kind: ListboxSeparator},
		{ID: "later", Label: "Cafe", Group: "one"},
		{ID: "other-heading", Label: "Empty group", Group: "two", Kind: ListboxLabel},
		{ID: "other", Label: "Unrelated", Group: "two"},
		{ID: "again", Label: "Cafe", Group: "one"},
	})
	data := src.search
	r := searchOnce(nil, data, "cafe", nil)
	want := []string{"heading", "exact", "prefix", "contains", "separator", "later", "again"}
	if got := resultIDs(data, &r); !slices.Equal(got, want) {
		t.Fatalf("group, rank and structure order = %v, want %v", got, want)
	}
	v := newListboxView(src, choiceSearchState{active: true, result: &r})
	if v.enabledAt("exact") >= 0 || v.enabledAt("heading") >= 0 || v.enabledAt("later") < 0 {
		t.Fatal("the result made disabled or structural rows choosable")
	}
	previous := slices.Clone(r.indices)
	other := searchOnce(r.index, data, "cafeteria", nil)
	if other.index != r.index || !slices.Equal(r.indices, previous) {
		t.Fatal("another query normalized the choices again or rewrote a published result")
	}
	if n := len(searchOnce(r.index, data, "cafe", []string{}).indices); n != 0 {
		t.Fatal("an explicit empty field list used the default label field")
	}
	if n := len(searchOnce(nil, data, "one", []string{"group"}).indices); n != 7 {
		t.Fatalf("the group field matched %d rows, want the 7 of group one", n)
	}
	renamed := listboxSearchData(choiceSearchRecord{id: "exact", label: "Renamed", description: "cafe"})
	r = searchOnce(r.index, renamed, "cafe", nil)
	if len(r.indices) != 0 {
		t.Fatal("new choices under the same ID kept their old text")
	}
	r = searchOnce(r.index, renamed, "cafe", []string{"description"})
	if got := resultIDs(renamed, &r); !slices.Equal(got, []string{"exact"}) {
		t.Fatalf("new fields did not normalize the choices again: %v", got)
	}
}

func TestChoiceSearchKeepsUnrankedComponentRules(t *testing.T) {
	for _, kind := range []choiceSearchKind{searchOptions, searchMenu} {
		data := &choiceSearchData{kind: kind, records: []choiceSearchRecord{
			{id: "contains", label: "A cafe"}, {id: "accent", label: "Café"}, {id: "exact", label: "CAFE"},
		}}
		if r := searchOnce(nil, data, " CAFE ", nil); !slices.Equal(r.indices, []int{0, 2}) {
			t.Fatalf("kind %d changed accent or source-order semantics: %v", kind, r.indices)
		}
		if r := searchOnce(nil, data, "cafe", []string{}); len(r.indices) != 0 {
			t.Fatal("an explicit empty field list used the label default")
		}
	}
	data := &choiceSearchData{kind: searchMenu, records: []choiceSearchRecord{
		{id: "heading", structural: true}, {id: "a", label: "Alpha"}, {id: "separator", structural: true}, {id: "b", label: "Beta", shortcut: "Ctrl+B"},
	}}
	if r := searchOnce(nil, data, "ctrl+b", []string{"shortcut"}); !slices.Equal(r.indices, []int{0, 2, 3}) {
		t.Fatal("menu shortcut search lost structural rows")
	}
	if r := searchOnce(nil, data, "missing", nil); len(r.indices) != 0 {
		t.Fatal("menu with no matching actions retained structural rows")
	}
}

func TestChoiceSearchASCIIAndCancellation(t *testing.T) {
	// Exhaust the ASCII fast path against Unicode case folding, including
	// punctuation and controls, rather than assuming it only sees letters.
	for ch := range byte(128) {
		text := string([]byte{'A', ch, 'Z'})
		if got, want := foldListboxSearch(text), cases.Fold().String(text); got != want {
			t.Fatalf("fold %q = %q, want %q", text, got, want)
		}
	}
	if foldListboxSearch("Straße CAFÉ Ａ") != "strasse cafe a" {
		t.Fatal("Unicode compatibility/case/accent folding changed")
	}
	data := &choiceSearchData{kind: searchListbox, records: make([]choiceSearchRecord, 10000)}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if normalizeChoices(ctx, data, 1) != nil {
		t.Fatal("normalization ignored cancellation")
	}
	index := normalizeChoices(context.Background(), data, 1)
	if index.indices(ctx, "x") != nil {
		t.Fatal("matching ignored cancellation")
	}
}

func TestChoiceSearchKeyNormalizesAndValidates(t *testing.T) {
	data := numberedChoices(3)
	options := &choiceSearchData{kind: searchOptions, records: data.records}
	if choiceSearchFor(data, "", nil, SearchAuto) != (choiceSearchKey{}) || choiceSearchFor(options, "  ", nil, SearchAuto) != (choiceSearchKey{}) ||
		choiceSearchFor(nil, "Item", nil, SearchAuto) != (choiceSearchKey{}) {
		t.Fatal("an empty query or no choices asked for a search")
	}
	// Listboxes preserve whitespace. Options and menus trim it.
	if choiceSearchFor(data, "  ", nil, SearchAuto) == (choiceSearchKey{}) {
		t.Fatal("a listbox query of spaces asked for no search")
	}
	if choiceSearchFor(data, "ITEM", nil, SearchAuto) != choiceSearchFor(data, "item", nil, SearchAuto) ||
		choiceSearchFor(options, " ITEM ", nil, SearchAuto) != choiceSearchFor(options, "item", nil, SearchAuto) {
		t.Fatal("queries the same once normalized are different searches")
	}
	for name, bad := range map[string]func(){
		"field":  func() { choiceSearchFor(data, "", []string{"shortcut"}, SearchAuto) },
		"policy": func() { choiceSearchFor(data, "", nil, SearchBackground+1) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("an unknown %s was accepted", name)
				}
			}()
			bad()
		}()
	}
}

type heldChoiceSearch struct {
	worker  *choiceSearchWorker
	started chan choiceSearchJob
	calls   atomic.Int32
	release func()
}

// holdFirstChoiceSearch returns a worker whose first search waits for
// release.
func holdFirstChoiceSearch(t *testing.T) *heldChoiceSearch {
	t.Helper()
	h := &heldChoiceSearch{worker: newChoiceSearchWorker(), started: make(chan choiceSearchJob, 200)}
	released := make(chan struct{})
	var once sync.Once
	h.release = func() { once.Do(func() { close(released) }) }
	h.worker.work = func(job choiceSearchJob, index *choiceSearchIndex) choiceSearchResult {
		first := h.calls.Add(1) == 1
		h.started <- job
		if first {
			<-released
		}
		return runChoiceSearch(job, index)
	}
	t.Cleanup(func() { h.worker.cancel(); h.release(); waitChoiceWorker(t, h.worker) })
	return h
}

func (h *heldChoiceSearch) next(t *testing.T) choiceSearchJob {
	t.Helper()
	select {
	case job := <-h.started:
		return job
	case <-time.After(5 * time.Second):
		t.Fatal("search worker did not start")
		return choiceSearchJob{}
	}
}

func waitChoiceWorker(t testing.TB, w *choiceSearchWorker) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		w.mu.Lock()
		running := w.running
		w.mu.Unlock()
		if !running {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("search worker did not stop")
}

// searchHarness records published states for scheduling and stale-result checks.
type searchHarness struct {
	tt     *ui.Tester
	data   *ui.Signal[*choiceSearchData]
	query  *ui.Signal[string]
	search *choiceSearch
	log    []choiceSearchState
}

func newSearchHarness(t *testing.T, data *choiceSearchData, execution SearchExecution) *searchHarness {
	h := &searchHarness{data: ui.NewSignal(data), query: ui.NewSignal("")}
	h.tt = tester(t, func() {
		h.search = newChoiceSearch(func() choiceSearchKey {
			return choiceSearchFor(h.data.Get(), h.query.Get(), nil, execution)
		})
		ui.Watch(h.search.state, func(st, _ choiceSearchState) { h.log = append(h.log, st) })
	}, 200, 100)
	return h
}

func (h *searchHarness) set(query string) {
	h.query.Set(query)
	h.tt.Frame()
}

func (h *searchHarness) state() choiceSearchState { return h.search.shown.Peek() }

// await advances the window until the search's result lands.
func (h *searchHarness) await(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		h.tt.Advance(16 * time.Millisecond)
		if !h.state().pending {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("the search result did not reach the window")
}

// results are the results the instances showed, in order.
func (h *searchHarness) results() []*choiceSearchResult {
	var out []*choiceSearchResult
	for _, st := range h.log {
		if st.result != nil {
			out = append(out, st.result)
		}
	}
	return out
}

func TestChoiceSearchExecutionPolicy(t *testing.T) {
	for _, test := range []struct {
		n          int
		mode       SearchExecution
		background bool
	}{
		{2048, SearchAuto, false}, {2049, SearchAuto, true}, {10000, SearchImmediate, false}, {1, SearchBackground, true},
	} {
		t.Run(fmt.Sprintf("%d/%d", test.n, test.mode), func(t *testing.T) {
			h := newSearchHarness(t, numberedChoices(test.n), test.mode)
			held := holdFirstChoiceSearch(t)
			h.search.worker = held.worker
			h.set("Item")
			if test.background {
				held.next(t)
				if !h.state().pending || h.search.index != nil {
					t.Fatal("the first normalization ran on the main thread, or the search reported a result")
				}
				held.release()
				h.await(t)
			} else if held.calls.Load() != 0 {
				t.Fatal("an immediate search started the worker")
			}
			if st := h.state(); st.pending || !st.active || len(st.result.indices) != test.n {
				t.Fatal("the policy lost matching results")
			}
			index, shown := h.search.index, len(h.log)
			h.set("ITEM")
			if h.search.index != index || len(h.log) != shown {
				t.Fatal("the same query, once normalized, searched again")
			}
			clean(t, h.tt)
		})
	}
}

func TestChoiceSearchWorkerKeepsOnlyLatestRequest(t *testing.T) {
	h := newSearchHarness(t, numberedChoices(10000), SearchBackground)
	held := holdFirstChoiceSearch(t)
	h.search.worker = held.worker
	h.set("Item 000001")
	first := held.next(t)
	for i := range 100 {
		h.set(fmt.Sprintf("Item %06d", i))
	}
	if first.ctx.Err() == nil || held.calls.Load() != 1 {
		t.Fatal("superseded work remained live, or requests started parallel searches")
	}
	held.worker.mu.Lock()
	pending := held.worker.pending
	held.worker.mu.Unlock()
	if pending == nil || pending.key.query != "item 000099" {
		t.Fatal("the latest request was not the one waiting")
	}
	held.release()
	h.await(t)
	results := h.results()
	if held.calls.Load() != 2 || len(results) != 1 || !slices.Equal(results[0].indices, []int{99}) {
		t.Fatalf("an intermediate or stale request was shown: %d searches, %d results", held.calls.Load(), len(results))
	}
	index := h.search.index
	h.set("Item 000100")
	h.await(t)
	if h.search.index != index || results[0].indices[0] != 99 || h.state().result.indices[0] != 100 {
		t.Fatal("a new query normalized the choices again or rewrote a published result")
	}
	clean(t, h.tt)
}

// A result of a superseded search is dropped, whether
// the worker finishes it or it lands at the window late.
func TestChoiceSearchDropsStaleResults(t *testing.T) {
	h := newSearchHarness(t, numberedChoices(100), SearchBackground)
	held := holdFirstChoiceSearch(t)
	h.search.worker = held.worker
	h.set("Item")
	old := held.next(t)
	fresh := listboxSearchData(choiceSearchRecord{id: "new", label: "New"})
	h.data.Set(fresh)
	h.set("New")
	if old.ctx.Err() == nil {
		t.Fatal("new choices did not cancel the search in flight")
	}
	// The superseded search's result reaching the window after all: its
	// ticket is no longer the component's.
	old.post(choiceSearchResult{ticket: old.ticket, indices: []int{0}})
	h.tt.Advance(16 * time.Millisecond)
	if !h.state().pending || len(h.results()) != 0 {
		t.Fatal("a superseded result was shown")
	}
	held.release()
	h.await(t)
	results := h.results()
	if len(results) != 1 || !slices.Equal(resultIDs(fresh, results[0]), []string{"new"}) {
		t.Fatalf("shown %d results, want the new choices' alone", len(results))
	}
	clean(t, h.tt)
}

func TestTypeaheadCyclesRepeatedLetters(t *testing.T) {
	labels := []struct {
		text    string
		enabled bool
	}{{"Apple", true}, {"Avocado", true}, {"Banana", true}, {"apricot", false}}
	label := func(i int) (string, bool) { return labels[i].text, labels[i].enabled }
	for _, c := range []struct {
		prefix      string
		current, at int
	}{
		{"a", 0, 1}, {"aa", 1, 0}, {"av", 1, 1}, {"b", -1, 2}, {"apr", 0, -1}, {"", 0, -1},
	} {
		if got := typeaheadIndex(c.prefix, c.current, len(labels), label); got != c.at {
			t.Errorf("%q from %d = %d, want %d", c.prefix, c.current, got, c.at)
		}
	}
}

func TestStepChoiceSkipsDisabledAndWraps(t *testing.T) {
	enabled := []bool{false, true, true, false, true, false}
	on := func(i int) bool { return enabled[i] }
	for _, c := range []struct {
		at   int
		key  ui.Key
		loop bool
		want int
	}{
		{-1, ui.KeyDown, false, 1}, {-1, ui.KeyUp, false, 4}, {2, ui.KeyHome, false, 1}, {1, ui.KeyEnd, false, 4},
		{2, ui.KeyDown, false, 4}, {4, ui.KeyDown, false, 4}, {4, ui.KeyDown, true, 1},
		{1, ui.KeyUp, false, 1}, {1, ui.KeyUp, true, 4}, {2, ui.KeyLeft, true, 2},
	} {
		if got := stepChoice(c.at, len(enabled), on, c.key, c.loop); got != c.want {
			t.Errorf("key %v from %d (loop %v) = %d, want %d", c.key, c.at, c.loop, got, c.want)
		}
	}
	if got := stepChoice(-1, 3, func(int) bool { return false }, ui.KeyDown, true); got != -1 {
		t.Errorf("with nothing enabled, Down highlighted %d", got)
	}
}

func TestOptionMetadataStepsAndRejectsRepeats(t *testing.T) {
	m := newOptionMetadata([]optionIdentity[float64]{
		{value: 0}, {value: 1, disabled: true}, {value: 2},
	})
	if _, ok := m.enabled(1); ok || m.enabledCount != 2 {
		t.Fatal("a disabled option is enabled, or the counts are wrong")
	}
	if v, ok := m.step(Optional[float64]{}, ui.KeyDown, false); !ok || v != 0 {
		t.Fatalf("Down from none highlighted %v, want the typed zero", v)
	}
	if v, _ := m.step(Set(0.0), ui.KeyDown, false); v != 2 {
		t.Fatalf("Down did not skip the disabled option: %v", v)
	}
	if v, _ := m.step(Set(2.0), ui.KeyDown, true); v != 0 {
		t.Fatalf("Down at the end with loop highlighted %v, want 0", v)
	}
	for _, bad := range [][]optionIdentity[float64]{{{value: 1}, {value: 1}}, {{value: 1}, {value: math.NaN()}}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("options %v were accepted", bad)
				}
			}()
			newOptionMetadata(bad)
		}()
	}
}

// numberedListbox are n options, "Item 000000" onward, with their number
// as ID.
func numberedListbox(n int) []ListboxItem {
	items := make([]ListboxItem, n)
	for i := range items {
		items[i] = ListboxItem{ID: strconv.Itoa(i), Label: fmt.Sprintf("Item %06d", i)}
	}
	return items
}

// Hold the next worker's first search. A remounted component gets a fresh worker.
func useHeldWorker(t *testing.T) *heldChoiceSearch {
	held := holdFirstChoiceSearch(t)
	before := makeChoiceSearchWorker
	makeChoiceSearchWorker = func() *choiceSearchWorker {
		makeChoiceSearchWorker = before
		return held.worker
	}
	t.Cleanup(func() { makeChoiceSearchWorker = before })
	return held
}

// The search field can already show the result's label while the worker runs.
// Wait for a visible row before pressing Enter.
func awaitSearchResult(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Advance(16 * time.Millisecond)
		for _, row := range tt.AccessAll() {
			if (row.Role == ui.RoleListItem || row.Role == ui.RoleMenuItem) && row.Name == label && !row.Offscreen {
				return
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("no visible result for %q: %v", label, tt.Texts())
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
	awaitSearchResult(t, tt, "Item 009999")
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
	awaitSearchResult(t, tt, "Item 000000")
	clean(t, tt)
}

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
	tt.Type("Current")
	// The new search must finish before the old worker returns.
	awaitSearchResult(t, tt, "Current target")
	held.release()
	waitChoiceWorker(t, held.worker)
	tt.Advance(50 * time.Millisecond)
	if held.calls.Load() != 1 || tt.HasText("Item 000000") {
		t.Fatal("the old items' result crossed into the new listbox")
	}
	tt.Key(0, ui.KeyEnter)
	if chosen != "99" {
		t.Fatalf("Enter chose %q, want 99", chosen)
	}
	clean(t, tt)
}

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

}

func TestChoicePopupsRejectObsoleteSearchAndCancelOnClose(t *testing.T) {
	for _, kind := range []string{"InputMenu", "SelectMenu", "DropdownMenu", "ContextMenu"} {
		for _, finish := range []string{"replace", "external", "close"} {
			t.Run(kind+"/"+finish, func(t *testing.T) {
				held := useHeldWorker(t)
				selected, query, open := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false)
				external := ui.NewSignal(false)
				items := ui.NewSignalFunc([]Option[string]{{Value: "old", Label: "Old"}}, nil)
				listItems := ui.NewSignalFunc([]ListboxItem{{ID: "old", Label: "Old"}}, nil)
				changes, creates := 0, 0
				menuItems := ui.NewSignalFunc([]MenuItem{{ID: "old", Label: "Old", OnSelect: func() { selected.Set("old"); changes++ }}}, nil)
				tt := tester(t, func() {
					th := App(AppConfig{DisableAnimations: true})
					switch kind {
					case "InputMenu":
						InputMenu(th, selected, items, func() InputMenuOptions {
							return InputMenuOptions{Label: "Choice", SearchTerm: query, Open: open, ExternalFilter: external.Get(), SearchExecution: SearchBackground, OnSelect: func(string) { changes++ }, OnCreate: func(string) { creates++ }}
						}).Style(s.Width(300))
					case "SelectMenu":
						SelectMenu(th, selected, listItems, func() SelectMenuOptions {
							return SelectMenuOptions{Label: "Choice", SearchTerm: query, SearchExecution: SearchBackground, OnSelect: func(string) { changes++ }, Open: open, IgnoreFilter: external.Get(), OnCreate: func(string) { creates++ }}
						}).Style(s.Width(300))
					default:
						anchor := Button(th, "Choice", ButtonOptions{})
						opts := func() MenuOptions {
							return MenuOptions{Label: "Menu choices", Filter: true, SearchTerm: query, SearchExecution: SearchBackground, IgnoreFilter: external.Get()}
						}
						if kind == "DropdownMenu" {
							DropdownMenu(th, anchor, open, menuItems, opts)
						} else {
							ContextMenu(th, anchor, open, menuItems, opts)
						}
					}
				}, 440, 400)
				if err := tt.Click("Choice"); err != nil {
					t.Fatal(err)
				}
				if kind == "ContextMenu" {
					tt.Key(ui.Shift, ui.KeyF10)
				}
				tt.Type("Old")
				old := held.next(t)
				tt.Key(0, ui.KeyEnter)
				if changes != 0 || creates != 0 || selected.Peek() != "" {
					t.Fatal("pending search activated a row")
				}
				items.Set([]Option[string]{{Value: "new", Label: "New"}})
				listItems.Set([]ListboxItem{{ID: "new", Label: "New"}})
				menuItems.Set([]MenuItem{{ID: "new", Label: "New", OnSelect: func() { selected.Set("new"); changes++ }}})
				query.Set("New")
				switch finish {
				case "external":
					external.Set(true)
				case "close":
					open.Set(false)
				}
				tt.Frame()
				if old.ctx.Err() == nil {
					t.Fatal("superseded search was not cancelled")
				}
				old.post(choiceSearchResult{ticket: old.ticket, indices: []int{0}})
				tt.Advance(20 * time.Millisecond)
				if finish == "replace" {
					tt.Key(0, ui.KeyEnter)
					if changes != 0 || creates != 0 {
						t.Fatal("stale result activated")
					}
				}
				held.release()
				waitChoiceWorker(t, held.worker)
				if finish == "close" {
					if open.Peek() || tt.HasText("Old") {
						t.Fatal("closed search reopened")
					}
				} else {
					awaitSearchResult(t, tt, "New")
					tt.Key(0, ui.KeyEnter)
					if selected.Peek() != "new" || changes != 1 || creates != 0 {
						t.Fatalf("fresh selection: %q, notifications %d creation %d", selected.Peek(), changes, creates)
					}
				}
				clean(t, tt)
			})
		}
	}
}

func TestCommandBackgroundRejectsStaleAndCancels(t *testing.T) {
	for _, finish := range []string{"replace", "external", "close", "unmount"} {
		t.Run(finish, func(t *testing.T) {
			held := useHeldWorker(t)
			shown, open, query, external := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal("Old"), ui.NewSignal(false)
			actions := ui.NewSignalFunc([]CommandAction{{ID: "old", Label: "Old"}}, nil)
			results := ui.NewSignalFunc(CommandResults{Query: "New", Items: []CommandAction{{ID: "new", Label: "New"}}}, nil)
			calls, selected := 0, ""
			tt := tester(t, func() {
				th := App(AppConfig{DisableAnimations: true})
				ui.Show(shown.Get, func() {
					CommandPalette(th, open, query, actions, func() CommandPaletteOptions {
						o := CommandPaletteOptions{Title: "Commands", SearchExecution: SearchBackground, OnSelect: func(id string) { selected = id; calls++ }}
						if external.Get() {
							o.Results = results
						}
						return o
					})
				})
			}, 800, 700)
			old := held.next(t)
			tt.Key(0, ui.KeyEnter)
			if calls != 0 {
				t.Fatal("pending action executed")
			}
			actions.Set([]CommandAction{{ID: "new", Label: "New"}})
			query.Set("New")
			switch finish {
			case "external":
				external.Set(true)
			case "close":
				open.Set(false)
			case "unmount":
				shown.Set(false)
			}
			tt.Frame()
			if old.ctx.Err() == nil {
				t.Fatal("obsolete search was not cancelled")
			}
			old.post(choiceSearchResult{ticket: old.ticket, key: old.key, indices: []int{0}})
			tt.Advance(20 * time.Millisecond)
			if finish == "replace" {
				tt.Key(0, ui.KeyEnter)
				if calls != 0 {
					t.Fatal("stale publication activated")
				}
			}
			held.release()
			waitChoiceWorker(t, held.worker)
			if finish == "replace" || finish == "external" {
				awaitSearchResult(t, tt, "New")
				tt.Key(0, ui.KeyEnter)
				if calls != 1 || selected != "new" {
					t.Fatal("fresh action", calls, selected, tt.Texts())
				}
			} else if tt.HasText("Old") || tt.HasText("New") || calls != 0 {
				t.Fatal("finished search restored removed content")
			}
			clean(t, tt)
		})
	}
}

// These are synchronous worker-kernel timings, not UI dispatch latency or
// background completion latency. First includes normalization; cached reuses it.
func BenchmarkChoiceSearchOperations(b *testing.B) {
	for _, n := range []int{100, 100000} {
		for _, operation := range []string{"first", "cached-changed"} {
			b.Run(fmt.Sprintf("N=%d/%s", n, operation), func(b *testing.B) {
				data := numberedChoices(n)
				var index *choiceSearchIndex
				if operation == "cached-changed" {
					index = searchOnce(nil, data, "item", nil).index
				}
				var result choiceSearchResult
				turn := false
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					query := "000"
					turn = !turn
					if turn {
						query = "001"
					}
					result = searchOnce(index, data, query, nil)
				}
				b.StopTimer()
				runtime.KeepAlive(result)
			})
		}
	}
}

func TestChoiceSearchReleasesIdleIndex(t *testing.T) {
	for _, mode := range []SearchExecution{SearchImmediate, SearchBackground} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			h := newSearchHarness(t, numberedChoices(4096), mode)
			h.set("Item")
			h.await(t)
			if h.search.index == nil {
				t.Fatal("no search index built")
			}
			h.set("")
			h.data.Set(listboxSearchData())
			h.tt.Frame()
			if h.search.index != nil || h.state().result != nil {
				t.Fatal("empty list retained the previous search")
			}
			clean(t, h.tt)
		})
	}
}

func TestListboxTypedQueryHighlightsFirstResult(t *testing.T) {
	for _, popup := range []bool{false, true} {
		for _, mode := range []SearchExecution{SearchAuto, SearchImmediate, SearchBackground} {
			t.Run(fmt.Sprintf("popup=%t/mode=%d", popup, mode), func(t *testing.T) {
				items := []ListboxItem{{ID: "old", Label: "An apple"}, {ID: "exact", Label: "Apple"}}
				if mode == SearchAuto {
					items = append(items, numberedListbox(2047)...)
				}
				var held *heldChoiceSearch
				if mode != SearchImmediate {
					held = useHeldWorker(t)
				}
				value := ui.NewSignal("old")
				var highlights []string
				tt := tester(t, func() {
					th := App(AppConfig{DisableAnimations: true})
					highlight := func(id string) { highlights = append(highlights, id) }
					if popup {
						SelectMenu(th, value, items, SelectMenuOptions{Label: "Fruits", SearchExecution: mode, OnHighlight: highlight}).Style(s.Width(320))
					} else {
						Listbox(th, value, items, ListboxOptions{Label: "Fruits", Filter: true, SearchExecution: mode, OnHighlight: highlight}).Style(s.Width(320))
					}
				}, 480, 420)
				if popup {
					click(t, tt, "Fruits")
				} else {
					click(t, tt, "Search Fruits")
				}
				tt.Type("apple")
				if held != nil {
					held.next(t)
					tt.Key(0, ui.KeyEnter)
					if value.Peek() != "old" || len(highlights) > 0 {
						t.Fatal("pending search acted on an old row or announced empty highlight")
					}
					held.release()
				}
				awaitSearchResult(t, tt, "Apple")
				tt.Key(0, ui.KeyEnter)
				if value.Peek() != "exact" || !slices.Equal(highlights, []string{"exact"}) {
					t.Fatalf("selected=%q highlights=%q", value.Peek(), highlights)
				}
				clean(t, tt)
			})
		}
	}
}

func TestChoiceTypeaheadCommittedText(t *testing.T) {
	for _, kind := range []string{"Select", "Listbox", "Tree", "DropdownMenu"} {
		t.Run(kind, func(t *testing.T) {
			v := ui.NewSignal("a")
			tt := tester(t, func() {
				th := App(AppConfig{DisableAnimations: true})
				switch kind {
				case "Select":
					Select(th, v, []Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "北京"}}, SelectOptions{Label: "Cities"})
				case "Listbox":
					Listbox(th, v, []ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "北京"}}, ListboxOptions{Label: "Cities", SelectionBehavior: SelectionReplace})
				case "Tree":
					Tree(th, v, ui.NewSet[string](), []TreeNode{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "北京"}}, TreeOptions{Label: "Cities", SelectionBehavior: SelectionReplace})
				case "DropdownMenu":
					btn := Button(th, "Cities", ButtonOptions{})
					DropdownMenu(th, btn, ui.NewSignal(false), []MenuItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "北京", OnSelect: func() { v.Set("b") }}}, MenuOptions{Label: "Actions"})
				}
			}, 520, 340)
			tt.Key(0, ui.KeyTab)
			if kind == "DropdownMenu" {
				tt.Key(0, ui.KeyDown)
			}
			tt.Type("北")
			if kind != "Select" {
				tt.Key(0, ui.KeyEnter)
			}
			if v.Peek() != "b" {
				t.Fatalf("committed prefix left %q selected", v.Peek())
			}
			clean(t, tt)
		})
	}
}
