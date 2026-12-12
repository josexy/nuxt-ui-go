package nui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavigationItem is immutable application data. IDs are unique across the tree.
type NavigationItem struct {
	ID, Label, Description, Group  string
	Icon                           *ui.SVG
	Avatar                         *AvatarOptions
	Badge                          string
	BadgeOptions                   *BadgeOptions
	Chip                           *ChipOptions
	TrailingIcon                   *ui.SVG
	Active, DefaultOpen, LabelOnly bool
	Tooltip, Popover               Optional[bool]
	TooltipOptions                 *TooltipOptions
	PopoverOptions                 *PopoverOptions
	Disabled                       bool
	Children                       []NavigationItem
	OnSelect                       func(*NavigationEvent)
	Decoration
}
type NavigationEvent struct {
	ID        string
	prevented bool
}

func (e *NavigationEvent) PreventDefault() { e.prevented = true }

type NavigationOptions struct {
	Label                       string
	Vertical, Compact           bool
	Color, HighlightColor       Color
	Variant                     Variant
	Highlight, Disabled, Single bool
	Collapsible                 Optional[bool]
	TrailingIcon                *ui.SVG
	Tooltip, Popover            Optional[bool]
	TooltipOptions              *TooltipOptions
	// PopoverOptions replaces the compact menu defaults, including zero fields.
	PopoverOptions   *PopoverOptions
	PopupPlacement   Optional[Placement]
	OnNavigate       func(string)
	OnSelect         func(*NavigationEvent)
	OnExpandedChange func([]string)
	Decoration
}
type NavigationProps interface {
	NavigationOptions | func() NavigationOptions
}
type navigationRecord struct {
	item          NavigationItem
	parent, group string
	children      []string
	depth         int
}
type navigationSource struct {
	roots, order []string
	byID         map[string]navigationRecord
}

func newNavigationSource(items []NavigationItem) *navigationSource {
	d := &navigationSource{byID: map[string]navigationRecord{}}
	seen := map[string]bool{}
	var add func([]NavigationItem, string, int, bool) []string
	add = func(items []NavigationItem, parent string, depth int, disabled bool) []string {
		if depth > 32 {
			panic("nui: NavigationMenu nesting exceeds 32")
		}
		ids := make([]string, len(items))
		group := ""
		for i, it := range items {
			checkID(seen, it.ID, "NavigationMenu")
			if it.Label == "" {
				panic("nui: NavigationMenu items require labels")
			}
			it.Disabled = it.Disabled || disabled
			r := navigationRecord{item: it, parent: parent, depth: depth}
			if it.Group != "" && it.Group != group {
				r.group = it.Group
			}
			group = it.Group
			ids[i] = it.ID
			d.order = append(d.order, it.ID)
			r.children = add(it.Children, it.ID, depth+1, it.Disabled)
			d.byID[it.ID] = r
		}
		return ids
	}
	d.roots = add(items, "", 0, false)
	return d
}

type navigationMode struct{ vertical, compact bool }
type navigationActive struct{ ids map[string]bool }
type navigationRow struct {
	element ui.Element
	popup   *ui.Signal[bool]
}
type navigation struct {
	t         Theme
	c         *ui.Context
	opts      func() NavigationOptions
	source    *ui.Memo[*navigationSource]
	active    *ui.Signal[string]
	expanded  *ui.Set[string]
	mode      *ui.Memo[navigationMode]
	config    *ui.Memo[ComponentTheme]
	marked    *ui.Memo[*navigationActive]
	direction *ui.Memo[ui.Direction]
	root      ui.Element
	rows      map[string]*navigationRow
	closed    bool
}

// NavigationMenu leaves routing to the application. active is the current ID;
// expanded holds vertical branches (nil gives the instance its own set).
// Popups and focus live only as long as their mounted instance.
func NavigationMenu[I ui.ListValue[NavigationItem], P NavigationProps](t Theme, active *ui.Signal[string], expanded *ui.Set[string], items I, props P) ui.Element {
	if active == nil {
		panic("nui: NavigationMenu requires an active signal")
	}
	if expanded == nil {
		expanded = ui.NewSet[string]()
	}
	opts := options[NavigationOptions](props)
	n := &navigation{t: t, c: ui.Current(), opts: opts, active: active, expanded: expanded, rows: map[string]*navigationRow{}}
	get := listOf[NavigationItem](items)
	n.source = ui.NewMemo(func() *navigationSource { return newNavigationSource(get()) })
	n.mode = ui.NewMemo(func() navigationMode { o := opts(); return navigationMode{o.Vertical, o.Vertical && o.Compact} })
	n.config = ui.NewMemoFunc(func() ComponentTheme {
		o := opts()
		v := configure(t.Get(), ComponentNavigationMenu, ComponentTheme{Color: Primary, Variant: Soft}, ComponentTheme{Color: o.Color, Variant: o.Variant})
		if v.Variant != Soft && v.Variant != LinkVariant {
			panic("nui: NavigationMenu supports Soft and LinkVariant")
		}
		return v
	}, nil)
	direction := *ui.Current()
	n.direction = ui.NewMemo(direction.Direction)
	n.marked = ui.NewMemo(func() *navigationActive {
		d := n.source.Get()
		active := n.active.Get()
		out := &navigationActive{ids: map[string]bool{}}
		for _, id := range d.order {
			if d.byID[id].item.Active || id == active {
				for p := id; p != "" && !out.ids[p]; p = d.byID[p].parent {
					out.ids[p] = true
				}
			}
		}
		return out
	})
	ui.OnCleanup(func() { n.closed = true })
	slots := func() Slots { return opts().Slots }
	n.root = ui.Row().Role(ui.RoleNavigation).Label(func() string { return opts().Label }).Disabled(func() bool { return opts().Disabled || t.disabledIn() }).Style(partStyle(t, ComponentNavigationMenu, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		n.config.Get()
		m := n.mode.Get()
		axis := s.Horizontal
		if m.vertical {
			axis = s.Vertical
		}
		attrs := s.Of(s.Direction(axis), s.Wrap(!m.vertical), s.MinWidth(0), s.Align(s.Center))
		if m.vertical {
			attrs = s.Of(attrs, s.Width(s.Fill), s.Align(s.Stretch))
		}
		return look{base: part{Gap: Set(tk.spacing(6)), Font: Set(tk.Font), FontSize: Set(tk.text(14)), Foreground: Set(tk.Text)}}, attrs
	}))
	navigationGroupDirection(n.root, func() bool { return n.mode.Get().vertical })
	// Reconcile while the old rows still exist, so data removal can restore focus.
	ui.Watch(n.source.Get, func(d, old *navigationSource) {
		if old == nil {
			return
		}
		for id, row := range n.rows {
			r, exists := d.byID[id]
			menuFocus := !n.mode.Peek().vertical && row.popup.Peek()
			removedBranch := menuFocus && len(r.children) == 0
			if (!row.element.Focused() && !menuFocus) || exists && !r.item.Disabled && !r.item.LabelOnly && !removedBranch {
				continue
			}
			target := old.byID[id].parent
			if removedBranch && exists && !r.item.Disabled && !r.item.LabelOnly {
				target = id
			}
			for target != "" {
				r, ok := d.byID[target]
				if ok && !r.item.Disabled && !r.item.LabelOnly {
					break
				}
				target = old.byID[target].parent
			}
			if target == "" {
				for _, key := range d.roots {
					it := d.byID[key].item
					if !it.Disabled && !it.LabelOnly {
						target = key
						break
					}
				}
			}
			if target != "" {
				restore := func() {
					if !n.closed {
						if live := n.rows[target]; live != nil {
							live.element.Focus()
						}
					}
				}
				if menuFocus || n.rows[target] == nil {
					n.c.Post(restore)
				} else {
					restore()
				}
			}
		}
	})
	type expansion struct {
		data   *navigationSource
		keys   []string
		single bool
	}
	ui.WatchFunc(func() *expansion { return &expansion{n.source.Get(), expanded.Keys(), opts().Single} }, func(v, old *expansion) {
		d := v.data
		chosen := map[string]bool{}
		for _, id := range v.keys {
			if r, ok := d.byID[id]; ok && len(r.children) > 0 && !r.item.LabelOnly {
				chosen[id] = true
			}
		}
		for _, id := range d.order {
			r := d.byID[id]
			fresh := old == nil
			if old != nil {
				_, exists := old.data.byID[id]
				fresh = !exists
			}
			if fresh && r.item.DefaultOpen && !r.item.LabelOnly && len(r.children) > 0 {
				chosen[id] = true
			}
		}
		parents := map[string]bool{}
		keys := []string{}
		for _, id := range d.order {
			r := d.byID[id]
			if !chosen[id] || v.single && parents[r.parent] {
				continue
			}
			keys = append(keys, id)
			parents[r.parent] = true
		}
		expanded.Replace(keys...)
	}, func(a, b *expansion) bool {
		return a != nil && b != nil && a.data == b.data && a.single == b.single && slices.Equal(a.keys, b.keys)
	})
	n.root.Children(func() { n.render(func() []string { return n.source.Get().roots }, n.mode.Get, "", nil) })
	return n.root
}
func (n *navigation) enabled(id string) bool {
	r, ok := n.source.Peek().byID[id]
	return !n.closed && ok && !r.item.Disabled && !r.item.LabelOnly && !ui.Untrack(n.opts).Disabled && !ui.Untrack(n.t.disabledIn)
}
func (n *navigation) choose(id string) bool {
	if !n.enabled(id) {
		return false
	}
	d, before := n.source.Peek(), n.active.Peek()
	it := d.byID[id].item
	o := ui.Untrack(n.opts)
	event := NavigationEvent{ID: id}
	fn := it.OnSelect
	if fn == nil {
		fn = o.OnSelect
	}
	if fn != nil {
		fn(&event)
	}
	if event.prevented || !n.enabled(id) || n.source.Peek() != d || n.active.Peek() != before {
		return false
	}
	n.active.Set(id)
	if o.OnNavigate != nil {
		o.OnNavigate(id)
	}
	return true
}
func (n *navigation) toggle(id string) {
	if !n.enabled(id) {
		return
	}
	o := ui.Untrack(n.opts)
	open := n.expanded.PeekHas(id)
	if o.Single && open && !valueOr(o.Collapsible, true) {
		return
	}
	if !open && o.Single {
		d := n.source.Peek()
		parent := d.byID[id].parent
		for _, key := range n.expanded.PeekKeys() {
			if d.byID[key].parent == parent {
				n.expanded.Delete(key)
			}
		}
	}
	n.expanded.Toggle(id)
	if o.OnExpandedChange != nil {
		keys := n.expanded.PeekKeys()
		slices.Sort(keys)
		o.OnExpandedChange(keys)
	}
}

// Native FocusGroup owns vertical movement. Horizontal navigation clamps at
// its ends, preserving the component's existing toolbar behavior.
func (n *navigation) horizontalKey(id string, k ui.KeyEvent) bool {
	if k.Mods != 0 || !n.enabled(id) {
		return false
	}
	back, forward := ui.KeyLeft, ui.KeyRight
	if n.direction.Peek() == ui.RightToLeft {
		back, forward = forward, back
	}
	if k.Key != back && k.Key != forward && k.Key != ui.KeyHome && k.Key != ui.KeyEnd {
		return false
	}
	ids := []string{}
	for _, key := range n.source.Peek().roots {
		if n.enabled(key) {
			ids = append(ids, key)
		}
	}
	at := slices.Index(ids, id)
	if at < 0 {
		return false
	}
	switch k.Key {
	case back:
		at = max(0, at-1)
	case forward:
		at = min(len(ids)-1, at+1)
	case ui.KeyHome:
		at = 0
	case ui.KeyEnd:
		at = len(ids) - 1
	}
	if row := n.rows[ids[at]]; row != nil {
		row.element.Focus(ui.FocusOptions{FocusVisible: true})
	}
	return true
}
