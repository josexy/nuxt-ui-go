package nui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TreeOptions styles the native hierarchy. Loading and linked-selection policy
// belong to the application. Builders run once per mounted content region.
type TreeOptions struct {
	Label, EmptyText                          string
	Height                                    float32
	Color                                     Color
	Size                                      Size
	Disabled, Loop                            bool
	SelectionBehavior                         SelectionBehavior
	Nested, ExpandOnClick                     Optional[bool]
	ExpandedIcon, CollapsedIcon, TrailingIcon *ui.SVG
	Build, BuildLeading, BuildTrailing        func(Theme, func() TreeItemState)
	OnSelect, OnToggle                        func(*TreeEvent)
	OnChange                                  func()
	OnExpandedChange                          func([]string)
	Decoration
}
type TreeProps interface {
	TreeOptions | func() TreeOptions
}

// Tree binds one selected ID and expanded IDs to an immutable hierarchy.
func Tree[I ui.ListValue[TreeNode], P TreeProps](t Theme, value *ui.Signal[string], expanded *ui.Set[string], items I, props P) ui.Element {
	if value == nil {
		panic("nui: Tree requires a selected ID signal")
	}
	return makeTree(t, listboxSelection{value: value, is: ui.NewSelector(value)}, expanded, items, options[TreeOptions](props))
}

// TreeMultiple binds independently chosen keys. Choosing a parent never chooses
// descendants; children published later start unselected.
func TreeMultiple[I ui.ListValue[TreeNode], P TreeProps](t Theme, selected, expanded *ui.Set[string], items I, props P) ui.Element {
	if selected == nil {
		panic("nui: TreeMultiple requires a selection set")
	}
	return makeTree(t, listboxSelection{set: selected}, expanded, items, options[TreeOptions](props))
}
func makeTree(t Theme, sel listboxSelection, open *ui.Set[string], items any, opts func() TreeOptions) ui.Element {
	if open == nil {
		panic("nui: Tree requires expanded keys")
	}
	source := listOf[TreeNode](items)
	tr := &tree{t: t, c: ui.Current(), sel: sel, open: open, opts: opts, active: ui.NewSignal("")}
	tr.lit = ui.NewSelector(tr.active)
	// Current's parent changes as Children returns. Keep the mounting scope
	// for direction reads, so a window-locale change cannot erase an explicit
	// ancestor Direction. This copy only reads direction and lives with the tree.
	directionContext := *tr.c
	tr.direction = ui.NewMemo(directionContext.Direction)
	tr.data = ui.NewMemo(func() *treeData { return newTreeData(source()) })
	tr.view = ui.NewMemo(func() *treeVisible {
		d := tr.data.Get()
		v := &treeVisible{at: map[string]int{}}
		var walk func([]string)
		walk = func(ids []string) {
			for _, id := range ids {
				v.at[id] = len(v.ids)
				v.ids = append(v.ids, id)
				if open.Has(id) {
					walk(d.nodes[id].children)
				}
			}
		}
		walk(d.roots)
		return v
	})
	slots := func() Slots { return opts().Slots }
	size := func() Size {
		return configure(t.Get(), ComponentTree, ComponentTheme{Size: MD}, ComponentTheme{Size: t.sizeIn(opts().Size), Color: opts().Color}).Size
	}
	root := ui.Column().Disabled(func() bool { return opts().Disabled }).Style(partStyle(t, ComponentTree, Root, slots, func() (look, s.Attr) {
		return look{}, s.Of(s.MinWidth(0), s.MinHeight(0), s.Height(treeHeight(opts().Height)), s.Overflow(s.Clip))
	}))
	root.Children(func() {
		empty := emptyMessage("noData", "noItems")
		ui.Show(func() bool { return len(tr.data.Get().roots) == 0 }, func() {
			statusText(func() string {
				if text := opts().EmptyText; text != "" {
					return text
				}
				return empty()
			}).Style(partStyle(t, ComponentTree, EmptySlot, slots, func() (look, s.Attr) {
				return look{base: part{Foreground: Set(t.Get().Muted), PaddingX: Set(float32(12)), PaddingY: Set(float32(12))}}, s.Attr{}
			}))
		})
		native := ui.TreeBase(func() []string { return tr.data.Get().roots }, func(id string) string { return id }, func(id string) []string { return tr.data.Get().nodes[id].children }, func(id string, r ui.TreeRow) { tr.row(id, r, size, slots) }).Expanded(open)
		tr.holder = native.Element
		tr.reveal = func(at int) { native.ScrollTo(at, 0) }
		native.Label(func() string {
			if label := opts().Label; label != "" {
				return label
			}
			if f := t.inScope().field; f != nil {
				return f.opts().Label
			}
			return ""
		})
		native.Style(partStyle(t, ComponentTree, List, slots, func() (look, s.Attr) { return look{}, s.Of(s.Grow(1), s.MinHeight(0), s.MinWidth(0)) }))
		tr.holder.Focusable().FocusRing(false).Multiselectable(sel.multiple()).OnKey(func(k ui.KeyEvent) bool {
			handled := tr.key(k)
			if handled {
				showKeyboardFocus(tr.holder)
			}
			return handled
		})
		observeChoiceText(tr.holder, func(text string) {
			showKeyboardFocus(tr.holder)
			tr.typeahead(text)
		})
		bindField(t, tr.holder, func() string { return opts().Label })
	})
	// Defaults apply only as a new ID enters this instance. A later child
	// publication never reapplies an existing branch's default expansion.
	ui.Watch(tr.data.Get, func(d, old *treeData) {
		for _, key := range open.PeekKeys() {
			if r, ok := d.nodes[key]; !ok || r.children == nil {
				open.Delete(key)
			}
		}
		for id, r := range d.nodes {
			if r.node.DefaultExpanded && r.children != nil {
				if old == nil {
					open.Add(id)
				} else if _, exists := old.nodes[id]; !exists {
					open.Add(id)
				}
			}
		}
		if sel.set != nil {
			for _, id := range sel.set.PeekKeys() {
				if _, ok := d.nodes[id]; !ok {
					sel.set.Delete(id)
				}
			}
		} else if id := sel.value.Peek(); id != "" {
			if _, ok := d.nodes[id]; !ok {
				sel.value.Set("")
			}
		}
	})
	ui.Watch(tr.view.Get, func(v, _ *treeVisible) {
		id := tr.active.Peek()
		d := tr.data.Peek()
		for id != "" {
			if _, ok := v.at[id]; ok && !d.nodes[id].node.Disabled {
				tr.active.Set(id)
				return
			}
			id = d.nodes[id].parent
		}
		for _, key := range v.ids {
			if !d.nodes[key].node.Disabled && sel.peekHas(key) {
				tr.active.Set(key)
				return
			}
		}
		for _, key := range v.ids {
			if !d.nodes[key].node.Disabled {
				tr.active.Set(key)
				return
			}
		}
		tr.active.Set("")
		tr.holder.ActiveDescendant(ui.Element{})
	})
	// Validate option changes in a tracked property, keeping the row elements.
	root.Description(func() string {
		if opts().SelectionBehavior > SelectionReplace {
			panic("nui: invalid selection behavior")
		}
		return ""
	})
	return root
}
