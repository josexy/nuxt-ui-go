//go:build nui_legacy

package nui

import (
	"strings"
)

// Split from choice_search.go as it moved to MyGo 1.0 (task 5.2): the
// menus' search view, which task 7.2 migrates with menu.go.

var emptyMenuSearch = &choiceSearchData{kind: searchMenu}

type menuView struct {
	items []MenuItem
	order []int
	menuMetadata
}

// The UI and search worker share immutable logical navigation metadata.
type menuMetadata struct {
	index   map[string]int
	enabled []int
}

func (v menuView) enabledAt(id string) int {
	at, ok := v.index[id]
	if !ok || !menuEnabled(v.item(at)) {
		return -1
	}
	return at
}

func (v menuView) count() int {
	if v.order != nil {
		return len(v.order)
	}
	return len(v.items)
}

func (v menuView) item(at int) MenuItem {
	if v.order != nil {
		at = v.order[at]
	}
	return v.items[at]
}

type menuSearchCache struct {
	search choiceSearchCache
}

func (s *menuSearchCache) apply(source submittedMenuLevel, query string, o MenuOptions) menuView {
	if !o.Filter || o.IgnoreFilter || strings.TrimSpace(query) == "" {
		s.search.pause()
		return source.view()
	}
	data := source.search
	if data == nil {
		data = emptyMenuSearch
	}
	s.search.execute(data, query, o.FilterFields, o.SearchExecution)
	if s.search.pending {
		return menuView{}
	}
	return menuView{items: source.items, order: s.search.indices, menuMetadata: s.search.result.menu}
}
