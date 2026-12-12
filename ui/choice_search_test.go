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

// searchHarness shows a component with a choice search over data for
// query, while shown; a nil data stands for the app filtering itself.
type searchHarness struct {
	tt        *ui.Tester
	data      *ui.Signal[*choiceSearchData]
	query     *ui.Signal[string]
	execution *ui.Signal[SearchExecution]
	shown     *ui.Signal[bool]
	// worker, when set, is given to the next instance made.
	worker *choiceSearchWorker
	search *choiceSearch
	// log is what the instances showed, in order.
	log []choiceSearchState
}

func newSearchHarness(t *testing.T, data *choiceSearchData, execution SearchExecution) *searchHarness {
	h := &searchHarness{data: ui.NewSignal(data), query: ui.NewSignal(""), execution: ui.NewSignal(execution), shown: ui.NewSignal(true)}
	h.tt = tester(t, func() {
		ui.Show(h.shown.Get, func() {
			s := newChoiceSearch(func() choiceSearchKey {
				return choiceSearchFor(h.data.Get(), h.query.Get(), nil, h.execution.Get())
			})
			if h.worker != nil && s.worker == nil {
				s.worker = h.worker
			}
			h.search = s
			ui.Watch(s.state, func(st, _ choiceSearchState) { h.log = append(h.log, st) })
		})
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

// The app filtering the choices itself (no data to search) cancels the
// search in flight, and its result never replaces the app's choices.
func TestChoiceSearchExternalBypassCancelsLocalWork(t *testing.T) {
	h := newSearchHarness(t, numberedChoices(100), SearchBackground)
	held := holdFirstChoiceSearch(t)
	h.search.worker = held.worker
	h.set("Item")
	old := held.next(t)
	h.data.Set(nil)
	h.tt.Frame()
	if old.ctx.Err() == nil || h.state().active {
		t.Fatal("the app's filtering did not cancel the local search")
	}
	h.set("never matches")
	held.release()
	waitChoiceWorker(t, held.worker)
	h.tt.Advance(50 * time.Millisecond)
	if held.calls.Load() != 1 || h.state().active || len(h.results()) != 0 {
		t.Fatal("a canceled local result replaced the app's choices")
	}
	clean(t, h.tt)
}

// The component going cancels its search, whose result never lands; made
// again, it searches anew.
func TestChoiceSearchStopsWithItsComponent(t *testing.T) {
	h := newSearchHarness(t, numberedChoices(100), SearchBackground)
	held := holdFirstChoiceSearch(t)
	h.search.worker = held.worker
	h.set("Item")
	old := held.next(t)
	h.shown.Set(false)
	h.tt.Frame()
	if old.ctx.Err() == nil {
		t.Fatal("unmounting left the search running")
	}
	held.release()
	waitChoiceWorker(t, held.worker)
	h.tt.Advance(50 * time.Millisecond)
	if len(h.results()) != 0 {
		t.Fatal("a search finished after its component went was shown")
	}
	h.query.Set("Item 000042")
	h.shown.Set(true)
	h.tt.Frame()
	h.await(t)
	if h.search.worker == held.worker || !slices.Equal(resultIDs(h.data.Peek(), h.state().result), []string{"42"}) {
		t.Fatal("the component made again did not search with a worker of its own")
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
