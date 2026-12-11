package nui

import "fmt"

type menuSource struct{ levels map[string]*menuLevelSource }
type menuLevelSource struct {
	items    []MenuItem
	search   *choiceSearchData
	children map[string]*menuLevelSource
	optionMetadata[string]
}

func menuEnabled(it MenuItem) bool { return it.Kind == MenuAction && !it.Disabled }
func newMenuSource(items []MenuItem) *menuSource {
	src := &menuSource{levels: map[string]*menuLevelSource{}}
	seen := map[string]bool{}
	var add func([]MenuItem, string, int)
	add = func(items []MenuItem, parent string, depth int) {
		if depth > 32 {
			panic("nui: menu nesting exceeds 32 levels")
		}
		records := make([]choiceSearchRecord, len(items))
		ids := make([]optionIdentity[string], len(items))
		count := 0
		children := map[string]*menuLevelSource{}
		for i, it := range items {
			if it.ID == "" || seen[it.ID] {
				panic(fmt.Sprintf("nui: Menu requires unique non-empty IDs: %q", it.ID))
			}
			if it.Kind > MenuSeparator {
				panic("nui: invalid menu item kind")
			}
			seen[it.ID] = true
			ids[i] = optionIdentity[string]{it.ID, it.Label, it.Description, !menuEnabled(it)}
			records[i] = choiceSearchRecord{id: it.ID, label: it.Label, description: it.Description, shortcut: it.Shortcut, structural: it.Kind != MenuAction, disabled: it.Disabled}
			if it.Kind == MenuAction {
				count++
			}
			if len(it.Children) > 0 {
				add(it.Children, it.ID, depth+1)
				children[it.ID] = src.levels[it.ID]
			}
		}
		src.levels[parent] = &menuLevelSource{items, &choiceSearchData{kind: searchMenu, candidates: count, records: records}, children, newOptionMetadata(ids)}
	}
	add(items, "", 0)
	return src
}

type menuView struct {
	items   []MenuItem
	pending bool
	optionMetadata[string]
}

func newMenuView(src *menuLevelSource, st choiceSearchState) *menuView {
	if st.pending {
		return &menuView{pending: true}
	}
	if !st.active {
		return &menuView{items: src.items, optionMetadata: src.optionMetadata}
	}
	if st.result.index == nil || st.result.index.data != src.search {
		return &menuView{pending: true}
	}
	items := make([]MenuItem, len(st.result.indices))
	ids := make([]optionIdentity[string], len(items))
	for i, at := range st.result.indices {
		it := src.items[at]
		items[i] = it
		ids[i] = optionIdentity[string]{it.ID, it.Label, it.Description, !menuEnabled(it)}
	}
	return &menuView{items: items, optionMetadata: newOptionMetadata(ids)}
}
