package nui

import "fmt"

// listboxSource are a Listbox's items, checked, with their search records.
type listboxSource struct {
	items  []ListboxItem
	index  map[string]int
	search *choiceSearchData
}

// newListboxSource checks items: each kind known, each ID unique and not
// empty, which panics naming the ID.
func newListboxSource(items []ListboxItem) *listboxSource {
	src := &listboxSource{items: items, search: &choiceSearchData{kind: searchListbox, records: make([]choiceSearchRecord, len(items))}}
	src.index = make(map[string]int, len(items))
	for i, item := range items {
		if item.Kind > ListboxSeparator {
			panic("nui: invalid listbox item kind")
		}
		if _, seen := src.index[item.ID]; item.ID == "" || seen {
			panic(fmt.Sprintf("nui: Listbox requires unique non-empty IDs: %q", item.ID))
		}
		src.index[item.ID] = i
		if item.Kind == ListboxOption {
			src.search.candidates++
		}
		src.search.records[i] = choiceSearchRecord{id: item.ID, label: item.Label, description: item.Description, group: item.Group, structural: item.Kind != ListboxOption}
	}
	return src
}

// listboxKey keys a Listbox row: an item by its ID, or the heading of the
// n-th run of a group.
type listboxKey struct {
	id, group string
	n         int
}

// listboxRow is a row of a Listbox: an item, or a group's heading.
type listboxRow struct {
	key     listboxKey
	item    ListboxItem
	heading string
	action  bool
}

func (r listboxRow) id() listboxKey { return r.key }

// listboxView are the items a Listbox shows, those the query matches, in
// rows with a heading where each run of a group starts.
type listboxView struct {
	items []ListboxItem
	rows  []listboxRow
	// at is each item's position by ID, and row the row showing each.
	at  map[string]int
	row []int
	// enabled are the positions of the options the user can choose.
	enabled []int
	// pending says a search is on its way: no item shows.
	pending bool
	// action is an auxiliary creation row, navigable but never a business value.
	action string
}

// enabledAt returns the position of the item id when it shows and the
// user can choose it, or -1.
func (v *listboxView) enabledAt(id string) int {
	if at, ok := v.at[id]; ok && v.items[at].Kind == ListboxOption && !v.items[at].Disabled {
		return at
	}
	return -1
}

func newListboxView(src *listboxSource, st choiceSearchState) *listboxView {
	items := src.items
	switch {
	case st.pending:
		return &listboxView{pending: true}
	case st.active:
		if st.result.index == nil || st.result.index.data != src.search {
			// A result for items the search has not seen yet: the search
			// follows them in this same update.
			return &listboxView{pending: true}
		}
		items = make([]ListboxItem, len(st.result.indices))
		for i, at := range st.result.indices {
			items[i] = src.items[at]
		}
	}
	v := &listboxView{items: items, at: src.index, row: make([]int, len(items)), rows: make([]listboxRow, 0, len(items))}
	reindex := st.active || src.index == nil
	if reindex {
		v.at = make(map[string]int, len(items))
	}
	group, runs := "", 0
	for i, item := range items {
		if reindex {
			v.at[item.ID] = i
		}
		if item.Group != "" && item.Group != group {
			runs++
			v.rows = append(v.rows, listboxRow{key: listboxKey{group: item.Group, n: runs}, heading: item.Group})
		}
		v.row[i] = len(v.rows)
		v.rows = append(v.rows, listboxRow{key: listboxKey{id: item.ID}, item: item})
		if item.Kind == ListboxOption && !item.Disabled {
			v.enabled = append(v.enabled, i)
		}
		group = item.Group
	}
	return v
}
