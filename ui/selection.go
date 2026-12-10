package nui

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// SelectionState is an ordered selection of unique keys, held in a signal:
// Values, Has and Len read it and follow it, as a signal's Get does, and
// their Peek forms read it in a handler. Set, Add, Remove and Clear change
// it from a handler or a Watch's apply, and wake what follows it only when
// the ordered selection changes. Its zero value is empty and ready to use;
// keep it in the app model, and do not copy it once used. Its methods never
// run a component's change callbacks: those report the user's edits.
type SelectionState[K comparable] struct {
	sig *ui.Signal[selection[K]]
}

// selection is a snapshot of a SelectionState: never changed once made.
type selection[K comparable] struct {
	values    []K
	positions map[K]int
}

// NewSelection returns a selection holding values, deduplicated in the order
// they first appear.
func NewSelection[K comparable](values ...K) *SelectionState[K] {
	s := &SelectionState[K]{}
	s.Set(values)
	return s
}

// signal returns the selection's signal, made as it is first used.
func (s *SelectionState[K]) signal() *ui.Signal[selection[K]] {
	if s.sig == nil {
		s.sig = ui.NewSignalFunc(selection[K]{}, func(a, b selection[K]) bool { return slices.Equal(a.values, b.values) })
	}
	return s.sig
}

func checkSelectionKey[K comparable](key K) {
	if key != key {
		panic("nui: selection values must be reflexive")
	}
}

// Set makes values the selection, deduplicated in the order they first
// appear, and reports whether that changed it. An invalid key panics before
// anything changes. Nil and empty both clear it.
func (s *SelectionState[K]) Set(values []K) bool {
	positions := make(map[K]int, len(values))
	next := make([]K, 0, len(values))
	for _, key := range values {
		checkSelectionKey(key)
		if _, exists := positions[key]; !exists {
			positions[key] = len(next)
			next = append(next, key)
		}
	}
	if len(next) == 0 {
		return s.Clear()
	}
	return s.replace(selection[K]{next, positions})
}

// Add puts key at the end of the selection unless it is in it, and reports
// whether that changed it.
func (s *SelectionState[K]) Add(key K) bool {
	checkSelectionKey(key)
	cur := s.signal().Peek()
	if _, exists := cur.positions[key]; exists {
		return false
	}
	positions := make(map[K]int, len(cur.values)+1)
	for k, at := range cur.positions {
		positions[k] = at
	}
	positions[key] = len(cur.values)
	return s.replace(selection[K]{append(slices.Clip(cur.values), key), positions})
}

// Remove takes key out of the selection, keeping the order of the others,
// and reports whether that changed it.
func (s *SelectionState[K]) Remove(key K) bool {
	checkSelectionKey(key)
	cur := s.signal().Peek()
	at, exists := cur.positions[key]
	if !exists {
		return false
	}
	if len(cur.values) == 1 {
		return s.Clear()
	}
	values := slices.Delete(slices.Clone(cur.values), at, at+1)
	positions := make(map[K]int, len(values))
	for i, k := range values {
		positions[k] = i
	}
	return s.replace(selection[K]{values, positions})
}

// Toggle adds key when it is out of the selection and removes it when it is
// in, reporting whether it is in now.
func (s *SelectionState[K]) Toggle(key K) bool {
	if s.PeekHas(key) {
		s.Remove(key)
		return false
	}
	s.Add(key)
	return true
}

// Clear empties the selection, and reports whether it held any key.
func (s *SelectionState[K]) Clear() bool {
	return s.replace(selection[K]{})
}

func (s *SelectionState[K]) replace(next selection[K]) bool {
	sig := s.signal()
	if slices.Equal(sig.Peek().values, next.values) {
		return false
	}
	sig.Set(next)
	return true
}

// Has reports whether key is in the selection, and follows the selection.
func (s *SelectionState[K]) Has(key K) bool {
	checkSelectionKey(key)
	_, exists := s.signal().Get().positions[key]
	return exists
}

// PeekHas is Has, following nothing.
func (s *SelectionState[K]) PeekHas(key K) bool {
	checkSelectionKey(key)
	_, exists := s.signal().Peek().positions[key]
	return exists
}

// Len returns how many keys the selection holds, and follows it.
func (s *SelectionState[K]) Len() int { return len(s.signal().Get().values) }

// PeekLen is Len, following nothing.
func (s *SelectionState[K]) PeekLen() int { return len(s.signal().Peek().values) }

// Values returns the selected keys in order, and follows the selection. The
// slice is the caller's: changing it does not change the selection.
func (s *SelectionState[K]) Values() []K { return slices.Clone(s.signal().Get().values) }

// PeekValues is Values, following nothing.
func (s *SelectionState[K]) PeekValues() []K { return slices.Clone(s.signal().Peek().values) }
