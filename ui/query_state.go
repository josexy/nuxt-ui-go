//go:build nui_legacy

package nui

import (
	"context"
	"slices"
)

// Split from listbox.go as Listbox moved to MyGo 1.0 (task 5.3):
// CommandPalette's result source, which task 9.1 migrates.

// QueryState is UI-thread-owned. Start cancels obsolete work; Complete rejects stale tickets.
// Workers must publish with Window.Update, never mutate this state directly.
type QueryTicket struct {
	owner   *byte
	version uint64
	Query   string
}
type QueryState[T any] struct {
	identity *byte
	Items    []T
	Loading  bool
	Error    string
	version  uint64
	cancel   context.CancelFunc
}

func (s *QueryState[T]) Start(parent context.Context, query string) (context.Context, QueryTicket) {
	s.Cancel()
	s.Loading = true
	s.Error = ""
	ctx, cancel := context.WithCancel(parent)
	s.cancel = cancel
	if s.identity == nil {
		s.identity = new(byte)
	}
	return ctx, QueryTicket{s.identity, s.version, query}
}
func (s *QueryState[T]) Cancel() {
	s.version++
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.Loading = false
}
func (s *QueryState[T]) Complete(ticket QueryTicket, items []T, err error) bool {
	if !s.Loading || ticket.owner != s.identity || ticket.version != s.version {
		return false
	}
	s.Loading = false
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.Items = slices.Clone(items)
	s.Error = ""
	if err != nil {
		s.Error = err.Error()
	}
	return true
}
