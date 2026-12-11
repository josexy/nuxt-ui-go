package nui

import (
	"context"
	"runtime"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

// SearchExecution controls where local choice filtering runs. Empty queries
// and application-filtered data bypass local search under every policy.
type SearchExecution uint8

const (
	// SearchAuto runs normalization and matching in the background above
	// 2,048 submitted candidates, and immediately for smaller datasets.
	SearchAuto SearchExecution = iota
	// SearchImmediate matches on the main thread as the query changes,
	// whatever the number of candidates.
	SearchImmediate
	// SearchBackground always matches on a goroutine: the choices show
	// once its result lands, and until then none can be chosen.
	SearchBackground
)

func (execution SearchExecution) background(candidates int) bool {
	if execution > SearchBackground {
		panic("nui: invalid search execution policy")
	}
	return execution == SearchBackground || execution == SearchAuto && candidates > 2048
}

// choiceSearchKey is what one search answers: data matched for query in
// fields. The zero key asks for no search, and all the choices show.
type choiceSearchKey struct {
	limit     int
	delay     time.Duration
	data      *choiceSearchData
	fields    choiceSearchFields
	query     string
	execution SearchExecution
}

// choiceSearchFor is the key of a search of data for query in fields: the
// zero key without data, or for a query that is empty once normalized
// (choiceQuery: a listbox's keeps its spaces, as in 0.x, and options and
// menus trim theirs). An unknown field or policy panics, whatever the
// query.
func choiceSearchFor(data *choiceSearchData, query string, fields []string, execution SearchExecution) choiceSearchKey {
	if execution > SearchBackground {
		panic("nui: invalid search execution policy")
	}
	if data == nil {
		return choiceSearchKey{}
	}
	mask := choiceFields(data.kind, fields)
	query = choiceQuery(data.kind, query)
	if query == "" {
		return choiceSearchKey{}
	}
	return choiceSearchKey{data: data, fields: mask, query: query, execution: execution}
}

type choiceSearchJob struct {
	key    choiceSearchKey
	ticket uint64
	ctx    context.Context
	cancel context.CancelFunc
	// post hands a finished result to the window of the component that
	// asked (Context.Post), whose main thread drops it unless ticket is
	// still the component's.
	post func(choiceSearchResult)
}

// choiceSearchResult are the choices matching a query: indices into the
// records, structural rows kept where the component's rules keep them,
// and, prepared alongside the matching so the main thread does not walk
// a large result again, each result's position by ID (at), the positions
// that can be chosen (neither structural nor disabled), and how many have
// a description.
type choiceSearchResult struct {
	key          choiceSearchKey
	commandMarks map[int]commandMarks
	ticket       uint64
	index        *choiceSearchIndex
	indices      []int
	at           map[string]int
	enabled      []int
	descriptions int
}

func runChoiceSearch(job choiceSearchJob, index *choiceSearchIndex) choiceSearchResult {
	key := job.key
	if index == nil || index.data != key.data || index.fields != key.fields {
		index = normalizeChoices(job.ctx, key.data, key.fields)
	}
	out := choiceSearchResult{key: key, ticket: job.ticket, index: index}
	if index == nil || job.ctx.Err() != nil {
		return out
	}
	if key.data.kind == searchCommands {
		out.indices, out.commandMarks = index.commandMatches(job.ctx, key.query, key.limit)
	} else {
		out.indices = index.indices(job.ctx, key.query)
	}
	if job.ctx.Err() != nil {
		return out
	}
	out.at = make(map[string]int, len(out.indices))
	for i, source := range out.indices {
		if choiceSearchCancelled(job.ctx, i) {
			return choiceSearchResult{ticket: job.ticket, index: index}
		}
		record := key.data.records[source]
		out.at[record.id] = i
		if !record.structural && !record.disabled {
			out.enabled = append(out.enabled, i)
		}
		if record.description != "" {
			out.descriptions++
		}
	}
	return out
}

// choiceSearchWorker is a component's search goroutine. The mutex guards
// scheduling only: there is at most one search running and one waiting to
// replace it, so typing into a large list never piles up work. A result
// leaves through its job's post, unless the job was canceled first.
type choiceSearchWorker struct {
	mu      sync.Mutex
	running bool
	active  context.CancelFunc
	pending *choiceSearchJob
	index   *choiceSearchIndex
	work    func(choiceSearchJob, *choiceSearchIndex) choiceSearchResult
}

func newChoiceSearchWorker() *choiceSearchWorker {
	return &choiceSearchWorker{work: runChoiceSearch}
}

// makeChoiceSearchWorker makes a component's worker as its first
// background search starts: tests hold its searches.
var makeChoiceSearchWorker = newChoiceSearchWorker

// submit cancels the search running and the one waiting, and has job
// replace them.
func (w *choiceSearchWorker) submit(job choiceSearchJob) {
	w.mu.Lock()
	if w.active != nil {
		w.active()
	}
	if w.pending != nil {
		w.pending.cancel()
	}
	w.pending = &job
	start := !w.running
	w.running = true
	w.mu.Unlock()
	if start {
		go w.run()
	}
}

// cancel cancels the search running and the one waiting, and forgets the
// normalized choices, as the data may change before the next.
func (w *choiceSearchWorker) cancel() { w.cancelWork(true) }

// cancelWork optionally retains the last normalized snapshot during a debounce.
func (w *choiceSearchWorker) cancelWork(forget bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.active != nil {
		w.active()
	}
	if w.pending != nil {
		w.pending.cancel()
	}
	w.pending = nil
	if forget {
		w.index = nil
	}
}

func (w *choiceSearchWorker) run() {
	for {
		w.mu.Lock()
		if w.pending == nil {
			w.running, w.active = false, nil
			w.mu.Unlock()
			return
		}
		job, index := *w.pending, w.index
		w.pending, w.active = nil, job.cancel
		w.mu.Unlock()

		if runtime.GOOS == "js" {
			job.ctx = &choiceWorkerContext{Context: job.ctx}
		}
		result := w.work(job, index)

		w.mu.Lock()
		valid := job.ctx.Err() == nil
		// Keep the normalized choices when only the query was superseded.
		if result.index != nil && (valid || w.pending != nil && w.pending.key.data == job.key.data && w.pending.key.fields == job.key.fields) {
			w.index = result.index
		}
		job.cancel()
		w.active = nil
		w.mu.Unlock()
		if valid {
			job.post(result)
		}
	}
}

// choiceSearch matches a component's choices against its query as either
// changes (design D7): at once on the main thread, or on the instance's
// worker goroutine, whose result the window's main thread takes through
// Context.Post. A ticket per search drops a result that a newer search, or
// the component going (OnCleanup), superseded.
type choiceSearch struct {
	c       *ui.Context
	delayed func()
	shown   *ui.Signal[choiceSearchState]
	ticket  uint64
	index   *choiceSearchIndex
	worker  *choiceSearchWorker
	post    func(choiceSearchResult)
}

// choiceSearchState is what a component shows of its search: without
// active, no query filters, and every choice shows; while pending, a
// background search runs, and none can be chosen until its result lands.
type choiceSearchState struct {
	active, pending bool
	result          *choiceSearchResult
}

// newChoiceSearch makes the search of the component being made, which
// follows key: a binding's function, reading the choices, the query and
// the options (choiceSearchFor).
func newChoiceSearch(key func() choiceSearchKey) *choiceSearch {
	c := ui.Current()
	s := &choiceSearch{c: c, shown: ui.NewSignal(choiceSearchState{})}
	s.post = func(r choiceSearchResult) {
		c.Post(func() {
			if r.ticket == s.ticket {
				s.publish(r)
			}
		})
	}
	ui.OnCleanup(s.stop)
	first := true
	ui.Watch(key, func(k, old choiceSearchKey) {
		if first || old.data != nil && (old.data != k.data || old.fields != k.fields || old.limit != k.limit) {
			k.delay = 0
		}
		first = false
		s.search(k)
	})
	return s
}

// state returns what the search shows, tracked.
func (s *choiceSearch) state() choiceSearchState { return s.shown.Get() }

func (s *choiceSearch) search(key choiceSearchKey) {
	s.ticket++
	if s.delayed != nil {
		s.delayed()
		s.delayed = nil
	}
	if key.data != nil && key.delay > 0 {
		if s.worker != nil {
			s.worker.cancelWork(false)
		}
		s.shown.Set(choiceSearchState{active: true, pending: true})
		ticket := s.ticket
		s.delayed = s.c.After(key.delay, func() {
			s.delayed = nil
			if ticket == s.ticket {
				s.run(key)
			}
		})
		return
	}
	s.run(key)
}
func (s *choiceSearch) run(key choiceSearchKey) {
	if key.data == nil {
		s.stop()
		s.shown.Set(choiceSearchState{})
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := choiceSearchJob{key: key, ticket: s.ticket, ctx: ctx, cancel: cancel, post: s.post}
	if key.execution.background(key.data.candidates) {
		if s.worker == nil {
			s.worker = makeChoiceSearchWorker()
		}
		s.worker.submit(job)
		s.shown.Set(choiceSearchState{active: true, pending: true})
		return
	}
	if s.worker != nil {
		s.worker.cancel()
	}
	s.publish(runChoiceSearch(job, s.index))
	cancel()
}

func (s *choiceSearch) publish(r choiceSearchResult) {
	s.index = r.index
	s.shown.Set(choiceSearchState{active: true, result: &r})
}

// stop drops the search in flight: its result, should it land, no longer
// matches the ticket.
func (s *choiceSearch) stop() {
	s.ticket++
	if s.delayed != nil {
		s.delayed()
		s.delayed = nil
	}
	if s.worker != nil {
		s.worker.cancel()
	}
}
