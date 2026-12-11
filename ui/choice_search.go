package nui

import (
	"context"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

type choiceSearchKind uint8

const (
	searchOptions choiceSearchKind = iota
	searchListbox
	searchMenu
	searchCommands
)

// choiceSearchRecord is what a search knows of a choice: immutable
// scalars, never an element, a callback or a style, so that a worker
// goroutine can read it while the window goes on.
type choiceSearchRecord struct {
	id, label, description, group, shortcut string
	suffix, keywords                        string
	structural                              bool
	disabled                                bool
}

// choiceSearchData are a component's choices as a search reads them, made
// anew when they change: a search keys on the pointer. candidates counts
// those a query can match, for SearchAuto.
type choiceSearchData struct {
	candidates int
	kind       choiceSearchKind
	records    []choiceSearchRecord
}

type choiceSearchFields uint8

func choiceFields(kind choiceSearchKind, fields []string) choiceSearchFields {
	if kind == searchCommands && len(fields) == 0 {
		return 15
	}
	if fields == nil {
		return 1
	}
	var mask choiceSearchFields
	for _, field := range fields {
		switch {
		case field == "label":
			mask |= 1
		case field == "description":
			mask |= 2
		case field == "suffix" && kind == searchCommands:
			mask |= 4
		case field == "keywords" && kind == searchCommands:
			mask |= 8
		case field == "value" && kind != searchMenu && kind != searchCommands, field == "id" && kind != searchOptions && kind != searchCommands:
			mask |= 4
		case field == "group" && kind == searchListbox:
			mask |= 8
		case field == "shortcut" && kind == searchMenu:
			mask |= 16
		default:
			// Rich menus historically ignore unknown fields. Other choice
			// controls treat an unknown field as a programming error.
			if kind != searchMenu {
				panic("nui: unknown option filter field")
			}
		}
	}
	return mask
}

func foldListboxSearch(text string) string {
	ascii := true
	for i := range len(text) {
		if text[i] >= utf8.RuneSelf {
			ascii = false
			break
		}
	}
	if ascii {
		return strings.ToLower(text)
	}
	text = norm.NFKD.String(cases.Fold().String(text))
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, text)
}

func choiceQuery(kind choiceSearchKind, query string) string {
	if kind == searchListbox {
		return foldListboxSearch(query)
	}
	return strings.ToLower(strings.TrimSpace(query))
}

type choiceSearchIndex struct {
	commandRunes [][4][]rune
	data         *choiceSearchData
	fields       choiceSearchFields
	text         [][5]string
}

// Go's js/wasm goroutines share the browser event loop. Only background
// jobs carry this context: a search on the main thread must never yield.
// Time-bounded batches let new input and cancellation reach a background
// job.
type choiceWorkerContext struct {
	context.Context
	yielded time.Time
}

func choiceSearchCancelled(ctx context.Context, at int) bool {
	if at%128 != 0 {
		return false
	}
	if ctx.Err() != nil {
		return true
	}
	if runtime.GOOS == "js" {
		if job, ok := ctx.(*choiceWorkerContext); ok && time.Since(job.yielded) >= 2*time.Millisecond {
			time.Sleep(time.Millisecond)
			job.yielded = time.Now()
		}
	}
	return ctx.Err() != nil
}

func normalizeChoices(ctx context.Context, data *choiceSearchData, fields choiceSearchFields) *choiceSearchIndex {
	index := &choiceSearchIndex{data: data, fields: fields, text: make([][5]string, len(data.records))}
	if data.kind == searchCommands {
		index.commandRunes = make([][4][]rune, len(data.records))
	}
	for i, record := range data.records {
		if choiceSearchCancelled(ctx, i) {
			return nil
		}
		values := [5]string{record.label, record.description, record.id, record.group, record.shortcut}
		if data.kind == searchCommands {
			values = [5]string{record.label, record.description, record.suffix, record.keywords}
		}
		for field, value := range values {
			if fields&(1<<field) == 0 {
				continue
			}
			if data.kind == searchListbox {
				value = foldListboxSearch(value)
			} else {
				value = strings.ToLower(value)
			}
			index.text[i][field] = value
			if data.kind == searchCommands && field < 4 {
				index.commandRunes[i][field] = []rune(value)
			}
		}
	}
	return index
}

func (x *choiceSearchIndex) score(at int, query string) int {
	best := 3
	for field, value := range x.text[at] {
		if x.fields&(1<<field) == 0 {
			continue
		}
		switch {
		case value == query:
			best = 0
		case strings.HasPrefix(value, query):
			best = min(best, 1)
		case strings.Contains(value, query):
			best = min(best, 2)
		}
	}
	return best
}

// indices preserves each component's matching contract. Every returned slice
// has its own storage; later requests cannot rewrite a published result.
func (x *choiceSearchIndex) indices(ctx context.Context, query string) []int {
	out := make([]int, 0)
	records := x.data.records
	if x.data.kind != searchListbox {
		matches := 0
		for i, record := range records {
			if choiceSearchCancelled(ctx, i) {
				return nil
			}
			if record.structural {
				out = append(out, i)
			} else if x.score(i, query) < 3 {
				out = append(out, i)
				matches++
			}
		}
		if matches == 0 {
			out = out[:0]
		}
		return out
	}
	// Rank each option run independently. Structural rows stay between runs;
	// an entire consecutive group disappears when no option in it matches.
	for start := 0; start < len(records); {
		end := start + 1
		for end < len(records) && records[end].group == records[start].group {
			if choiceSearchCancelled(ctx, end) {
				return nil
			}
			end++
		}
		groupStart, matches := len(out), 0
		for run := start; run < end; {
			if choiceSearchCancelled(ctx, run) {
				return nil
			}
			if records[run].structural {
				out = append(out, run)
				run++
				continue
			}
			var buckets [3][]int
			for run < end && !records[run].structural {
				if choiceSearchCancelled(ctx, run) {
					return nil
				}
				if score := x.score(run, query); score < 3 {
					buckets[score] = append(buckets[score], run)
					matches++
				}
				run++
			}
			for _, bucket := range buckets {
				out = append(out, bucket...)
			}
		}
		if matches == 0 {
			out = out[:groupStart]
		}
		start = end
	}
	return out
}
