package nui

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// TreeNode is application data. Publish a fresh hierarchy when children change;
// IDs must be unique across it. Nil Children is a leaf; an empty non-nil slice
// is a branch whose children the application may still be loading.
type TreeNode struct {
	ID, Label                 string
	Icon, TrailingIcon        *ui.SVG
	Children                  []TreeNode
	Disabled, DefaultExpanded bool
	OnSelect, OnToggle        func(*TreeEvent)
	Decoration
}

// TreeEvent describes the node before an action. A node handler overrides the
// matching tree handler. PreventDefault cancels only that action.
type TreeEvent struct {
	ID                 string
	Selected, Expanded bool
	prevented          bool
}

func (e *TreeEvent) PreventDefault() { e.prevented = true }

// TreeItemState describes one row. A custom builder receives a getter for this
// state: read it from property bindings, not once in the builder's body.
type TreeItemState struct {
	ID, Label          string
	Level              int
	Selected, Expanded bool
}

type treeRecord struct {
	node     TreeNode
	children []string
	parent   string
}
type treeData struct {
	roots []string
	nodes map[string]treeRecord
}

func newTreeData(nodes []TreeNode) *treeData {
	d := &treeData{nodes: map[string]treeRecord{}}
	seen := map[string]bool{}
	var add func([]TreeNode, string) []string
	add = func(nodes []TreeNode, parent string) []string {
		if nodes == nil {
			return nil
		}
		keys := make([]string, 0, len(nodes))
		for _, n := range nodes {
			checkID(seen, n.ID, "Tree")
			r := treeRecord{node: n, parent: parent, children: add(n.Children, n.ID)}
			r.node.Children = nil
			d.nodes[n.ID] = r
			keys = append(keys, n.ID)
		}
		return keys
	}
	d.roots = add(nodes, "")
	return d
}

type treeVisible struct {
	ids []string
	at  map[string]int
}

type tree struct {
	direction *ui.Memo[ui.Direction]
	t         Theme
	c         *ui.Context
	opts      func() TreeOptions
	data      *ui.Memo[*treeData]
	view      *ui.Memo[*treeVisible]
	open      *ui.Set[string]
	sel       listboxSelection
	active    *ui.Signal[string]
	lit       *ui.Selector[string]
	holder    ui.Element
	reveal    func(int)
	anchor    string
	prefix    choicePrefix
}

func (tr *tree) enabled(id string) bool {
	r, ok := tr.data.Peek().nodes[id]
	return ok && !r.node.Disabled && !ui.Untrack(tr.opts).Disabled && !ui.Untrack(tr.t.disabledIn)
}
func (tr *tree) event(id string, toggle bool) bool {
	if !tr.enabled(id) {
		return false
	}
	d := tr.data.Peek()
	r := d.nodes[id]
	e := TreeEvent{ID: id, Selected: tr.sel.peekHas(id), Expanded: tr.open.PeekHas(id)}
	o := ui.Untrack(tr.opts)
	fn := r.node.OnSelect
	if fn == nil {
		fn = o.OnSelect
	}
	if toggle {
		fn = r.node.OnToggle
		if fn == nil {
			fn = o.OnToggle
		}
	}
	if fn != nil {
		fn(&e)
	}
	// A handler publishing new data must not act on the replacement node.
	return !e.prevented && tr.data.Peek() == d && tr.enabled(id)
}
func (tr *tree) changed(on bool) {
	if on {
		if fn := ui.Untrack(tr.opts).OnChange; fn != nil {
			fn()
		}
	}
}
func (tr *tree) choose(id string, mods ui.Modifiers) {
	if !tr.event(id, false) {
		return
	}
	o := ui.Untrack(tr.opts)
	v := tr.view.Peek()
	from, anchored := v.at[tr.anchor]
	to, visible := v.at[id]
	if tr.sel.multiple() && mods&ui.Shift != 0 && anchored && visible {
		ids := []string{}
		if o.SelectionBehavior == SelectionToggle {
			ids = tr.sel.set.PeekKeys()
		}
		for i := min(from, to); i <= max(from, to); i++ {
			if tr.enabled(v.ids[i]) && !slices.Contains(ids, v.ids[i]) {
				ids = append(ids, v.ids[i])
			}
		}
		tr.changed(tr.sel.replace(ids))
		return
	}
	tr.anchor = id
	toggle := o.SelectionBehavior == SelectionToggle || mods&(ui.Ctrl|ui.Super) != 0
	on := !toggle || !tr.sel.peekHas(id)
	ids := []string{}
	if tr.sel.multiple() && toggle {
		for _, key := range tr.sel.set.PeekKeys() {
			if key != id {
				ids = append(ids, key)
			}
		}
	}
	if on {
		ids = append(ids, id)
	}
	tr.changed(tr.sel.replace(ids))
}
func (tr *tree) toggle(id string) {
	if tr.data.Peek().nodes[id].children == nil || !tr.event(id, true) {
		return
	}
	tr.open.Toggle(id)
	if fn := ui.Untrack(tr.opts).OnExpandedChange; fn != nil {
		keys := tr.open.PeekKeys()
		slices.Sort(keys)
		fn(keys)
	}
}
func (tr *tree) move(at int) {
	v := tr.view.Peek()
	if at < 0 || at >= len(v.ids) || !tr.enabled(v.ids[at]) {
		return
	}
	tr.active.Set(v.ids[at])
	tr.reveal(at)
}
func (tr *tree) typeahead(text string) {
	prefix := tr.prefix.add(tr.c.Now(), text)
	v := tr.view.Peek()
	at, ok := v.at[tr.active.Peek()]
	if !ok {
		at = -1
	}
	tr.move(typeaheadIndex(prefix, at, len(v.ids), func(i int) (string, bool) {
		return tr.data.Peek().nodes[v.ids[i]].node.Label, tr.enabled(v.ids[i])
	}))
}

func (tr *tree) key(k ui.KeyEvent) bool {
	if ui.Untrack(tr.opts).Disabled || ui.Untrack(tr.t.disabledIn) {
		return false
	}
	o, v := ui.Untrack(tr.opts), tr.view.Peek()
	id := tr.active.Peek()
	at, ok := v.at[id]
	if !ok {
		at = -1
	}
	enabled := func(i int) bool { return tr.enabled(v.ids[i]) }
	if tr.sel.multiple() && k.Key == ui.KeyA && (k.Mods == ui.Ctrl || k.Mods == ui.Super) {
		ids := []string{}
		for _, key := range v.ids {
			if tr.enabled(key) {
				ids = append(ids, key)
			}
		}
		tr.changed(tr.sel.replace(ids))
		return true
	}
	if k.Mods & ^ui.Shift != 0 {
		return false
	}
	if r := keyRune(k.Key); r != 0 && k.Mods == 0 {
		tr.typeahead(string(r))
		return true
	}
	back, forth := ui.KeyLeft, ui.KeyRight
	if tr.direction.Peek() == ui.RightToLeft {
		back, forth = forth, back
	}
	switch k.Key {
	case ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd:
		if k.Mods == ui.Shift && tr.anchor == "" {
			tr.anchor = id
		}
		tr.move(stepChoice(at, len(v.ids), enabled, k.Key, o.Loop))
		if k.Mods == ui.Shift && tr.sel.multiple() {
			tr.choose(tr.active.Peek(), ui.Shift)
		}
	case ui.KeyPageDown, ui.KeyPageUp:
		count := max(1, int(treeHeight(o.Height)/32)-1)
		if k.Key == ui.KeyPageUp {
			count = -count
		}
		target := max(0, min(len(v.ids)-1, at+count))
		step := 1
		if count < 0 {
			step = -1
		}
		// Prefer the page direction on a tie, without moving backwards at an edge.
		for distance := 0; distance < len(v.ids); distance++ {
			for _, i := range []int{target + distance*step, target - distance*step} {
				if i >= 0 && i < len(v.ids) && (i-at)*step > 0 && enabled(i) {
					tr.move(i)
					return true
				}
			}
		}
	case ui.KeyEnter, ui.KeySpace:
		tr.choose(id, k.Mods)
	case forth:
		r := tr.data.Peek().nodes[id]
		if r.children != nil && !tr.open.PeekHas(id) {
			tr.toggle(id)
		} else {
			for _, child := range r.children {
				if pos, ok := v.at[child]; ok && tr.enabled(child) {
					tr.move(pos)
					break
				}
			}
		}
	case back:
		r := tr.data.Peek().nodes[id]
		if r.children != nil && tr.open.PeekHas(id) {
			tr.toggle(id)
		} else {
			for parent := r.parent; parent != ""; parent = tr.data.Peek().nodes[parent].parent {
				if pos, ok := v.at[parent]; ok && enabled(pos) {
					tr.move(pos)
					break
				}
			}
		}
	default:
		return false
	}
	return true
}
func treeHeight(h float32) float32 {
	if h <= 0 {
		return 320
	}
	return h
}
