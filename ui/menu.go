package nui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type MenuItemKind uint8

const (
	MenuAction MenuItemKind = iota
	MenuLabel
	MenuSeparator
)

// MenuItem is an immutable menu descriptor. IDs are unique across the tree.
// Publish a new slice when descriptors change. Build creates passive content
// once per row mount. Bind changing values inside it or change the ID to replace it.
type MenuItem struct {
	ID, Label, Description, Shortcut string
	Kind                             MenuItemKind
	Icon                             *ui.SVG
	Avatar                           *AvatarOptions
	Color                            Color
	Disabled, Radio, Loading         bool
	Checked, Close                   Optional[bool]
	Children                         []MenuItem
	OnSelect                         func()
	OnCheckedChange                  func(bool)
	Content                          *MenuContentOptions
	Build                            func(Theme)
	Decoration
}

type MenuOptions struct {
	Label                    string
	Size                     Size
	Disabled, Loop           bool
	CheckedIcon, LoadingIcon *ui.SVG
	Width, MaxHeight         Optional[float32]
	Placement                Optional[Placement]
	Offset                   Optional[float32]
	Filter                   bool
	FilterFields             []string
	SearchExecution          SearchExecution
	IgnoreFilter             bool
	// SearchTerm lends the filter's value; changing the signal updates the editor.
	SearchTerm         *ui.Signal[string]
	FilterInput        *InputOptions
	OnSearchTermChange func(string)
	// OnOpenChange reports user changes, never application writes.
	OnOpenChange func(bool)
	Decoration
}
type MenuProps interface {
	MenuOptions | func() MenuOptions
}

type MenuContentOptions struct {
	Label                    string
	Width, MaxHeight, Offset Optional[float32]
	Placement                Optional[Placement]
	Loop                     Optional[bool]
	Filter                   bool
	FilterFields             []string
	SearchExecution          Optional[SearchExecution]
	IgnoreFilter             Optional[bool]
	SearchTerm               *ui.Signal[string]
	FilterInput              *InputOptions
	OnSearchTermChange       func(string)
	Decoration
}

// DropdownMenu adds a rich action popup to anchor. It owns the anchor's click
// handler; do not toggle open there as well. A nil open signal is instance-local.
func DropdownMenu[I ui.ListValue[MenuItem], P MenuProps](t Theme, anchor ui.Element, open *ui.Signal[bool], items I, props P) {
	opts := options[MenuOptions](props)
	trigger := menu(t, anchor, open, items, opts, false)
	anchor.Role(ui.RoleMenuButton).Expanded(trigger.open).OnClick(trigger.click)
	// OnKey chains live as long as the anchor. The menu can be mounted
	// independently, so scope the arrow shortcuts to this focused trigger.
	ui.Show(func() bool { return anchor.Focused() && !trigger.open.Get() && !opts().Disabled && !t.popupDisabled() }, func() {
		for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp} {
			ui.Shortcut(0, key, func() { trigger.key(ui.KeyEvent{Key: key}) })
		}
	})
}

// ContextMenu adds a native secondary-click/keyboard trigger with virtualized
// rich content. Disabling the menu leaves the target's ordinary input intact.
func ContextMenu[I ui.ListValue[MenuItem], P MenuProps](t Theme, anchor ui.Element, open *ui.Signal[bool], items I, props P) {
	menu(t, anchor, open, items, options[MenuOptions](props), true)
}

func shortcutKeys(text string) []string {
	var keys []string
	for text != "" {
		i := strings.Index(text[1:], "+")
		if i < 0 || i == len(text)-2 {
			keys = append(keys, strings.TrimSpace(text))
			break
		}
		keys = append(keys, strings.TrimSpace(text[:i+1]))
		text = text[i+2:]
	}
	return keys
}

type menuTrigger struct {
	open    *ui.Signal[bool]
	onClick func()
	root    *menuLevel
	onKey   func(ui.KeyEvent) bool
}

func (m *menuTrigger) click() {
	if m.onClick != nil {
		m.onClick()
	}
}

// NavigationMenu can cancel a choice. Once it accepts the choice, close
// through the active level just like a regular menu command.
func (m *menuTrigger) dismiss() {
	if level := m.root; level != nil {
		for level.submenu != nil {
			level = level.submenu
		}
		level.closeAll()
	}
}

func (m *menuTrigger) key(k ui.KeyEvent) bool { return m.onKey != nil && m.onKey(k) }

func menu(t Theme, anchor ui.Element, open *ui.Signal[bool], items any, read func() MenuOptions, contextMenu bool) *menuTrigger {
	if open == nil {
		open = ui.NewSignal(false)
	}
	disabled := t.popupDisabled
	opts := func() MenuOptions {
		o := read()
		o.Disabled = o.Disabled || disabled()
		return o
	}
	t.scope = nil
	data := listOf[MenuItem](items)
	source := ui.NewMemo(func() *menuSource { return newMenuSource(data()) })
	native := ui.NewSignal(false)
	trigger := &menuTrigger{open: native}
	ui.OnCleanup(func() { trigger.onClick, trigger.onKey = nil, nil })
	ownedFocus := false
	// Native sibling popup layers do not form a menu-base parent chain.
	// Remember ownership before teardown clears focus, and return only a
	// focused menu being unmounted, without stealing an outside focus.
	ui.OnCleanup(func() {
		if native.Peek() && ownedFocus {
			anchor.Focus()
		}
	})
	prepareClose := func() {
		if root := trigger.root; root != nil && !root.panel.FocusWithin() && ui.Untrack(root.ownsFocus) {
			root.panel.Focus()
		}
	}
	// A context press can re-enable the target and request opening in the
	// same batch. While closed, let the trigger check Disabled so this watch
	// cannot overwrite the pending native request with the old closed state.
	type menuState struct{ on, disabled bool }
	ui.Watch(func() menuState {
		on := open.Get()
		return menuState{on: on, disabled: on && opts().Disabled}
	}, func(v, _ menuState) {
		if v.disabled {
			open.Set(false)
		}
		if native.Peek() && (!v.on || v.disabled) {
			prepareClose()
		}
		native.Set(v.on && !v.disabled)
	})
	ui.Watch(native.Get, func(on, _ bool) {
		if ui.Untrack(opts).Disabled {
			native.Set(false)
			return
		}
		if on != open.Peek() {
			open.Set(on)
			if fn := ui.Untrack(opts).OnOpenChange; fn != nil {
				fn(on)
			}
		}
	})
	last := false
	id := ComponentDropdownMenu
	if contextMenu {
		id = ComponentContextMenu
	} else {
		trigger.onClick = func() {
			if !ui.Untrack(opts).Disabled {
				last = false
				native.Set(!native.Peek())
			}
		}
		trigger.onKey = func(k ui.KeyEvent) bool {
			if k.Mods != 0 || ui.Untrack(opts).Disabled {
				return false
			}
			if k.Key != ui.KeyUp && k.Key != ui.KeyDown {
				return false
			}
			last = k.Key == ui.KeyUp
			showKeyboardFocus(anchor)
			native.Set(true)
			return true
		}
	}
	ui.Themed(func() *ui.Theme { return t.Get().Native() }).IgnoreInput(true).Style(s.Position(s.Absolute), s.Width(0), s.Height(0), s.Background(s.Transparent)).Children(func() {
		build := func(panel ui.Element) {
			closeAll := func() { prepareClose(); native.Set(false) }
			l := newMenuLevel(t, id, panel, func() *menuLevelSource { return source.Get().levels[""] }, opts, closeAll, closeAll)
			trigger.root = l
			ui.OnCleanup(func() {
				if trigger.root == l {
					trigger.root = nil
				}
			})
			l.make(last)
			ui.Watch(l.ownsFocus, func(on, _ bool) { ownedFocus = on })
		}
		if contextMenu {
			// ContextMenuBase remembers the native pointer/keyboard request. An
			// application-only opening instead uses the mounted target as its anchor.
			requested := ui.NewSignal(false)
			m := ui.ContextMenuBase(anchor, requested)
			ui.Watch(requested.Get, func(on, was bool) {
				if on && ui.Untrack(opts).Disabled {
					requested.Set(false)
					return
				}
				if on || was {
					native.Set(on)
				}
			})
			ui.Watch(native.Get, func(on, _ bool) {
				if !on {
					requested.Set(false)
				}
			})
			ui.Show(requested, func() {
				o := ui.Untrack(opts)
				if !o.Offset.Set {
					o.Offset = Set(float32(2))
				}
				// The native menu owns the request point and its lifetime. Keep
				// editable content in a native sibling popup: otherwise the
				// menu base's typeahead consumes keys left by its text editor.
				m.Popup(func(point ui.Element) {
					point.Role(ui.RoleNone).IgnoreInput(true).Style(s.Width(0), s.Height(0))
					ui.PopoverBase(point, requested, build, menuPlacement(t.Peek(), o, false))
				})
			})
			ui.Show(func() bool { return native.Get() && !requested.Get() }, func() { ui.PopoverBase(anchor, native, build, menuPlacement(t.Peek(), ui.Untrack(opts), false)) })
		} else {
			ui.Show(native, func() { ui.PopoverBase(anchor, native, build, menuPlacement(t.Peek(), ui.Untrack(opts), false)) })
		}
	})
	return trigger
}

func menuPlacement(t Tokens, o MenuOptions, child bool) ui.Placement {
	p := PopoverOptions{Placement: BottomStart, Offset: Set(float32(8))}
	if child {
		p.Placement = RightStart
		p.Offset = Set(float32(3))
	}
	if o.Placement.Set {
		p.Placement = o.Placement.Value
	}
	p.Offset = mergeValue(p.Offset, o.Offset)
	return nativePlacement(t, p)
}

// menuLevel keeps navigation and search in its mounted popup. Native layers
// own dismissal, exit snapshots and focus restoration; no outgoing live tree.
type menuLevel struct {
	t                    Theme
	id                   Component
	panel, field         ui.Element
	opts                 func() MenuOptions
	view                 *ui.Memo[*menuView]
	source               func() *menuLevelSource
	query, active, child *ui.Signal[string]
	lit                  *ui.Selector[string]
	reveal               func(int)
	close, closeAll      func()
	c                    *ui.Context
	prefix               choicePrefix
	submenu              *menuLevel
	parent               *menuLevel
	direction            func() ui.Direction
	childFocus           bool
}

func (l *menuLevel) ownsFocus() bool {
	return l.panel.FocusWithin() || l.submenu != nil && l.submenu.ownsFocus()
}

func newMenuLevel(t Theme, id Component, panel ui.Element, source func() *menuLevelSource, opts func() MenuOptions, close, closeAll func()) *menuLevel {
	query := ui.NewSignal("")
	ui.Watch(func() lentQuery {
		if term := opts().SearchTerm; term != nil {
			return lentQuery{term, term.Get()}
		}
		return lentQuery{value: query.Get()}
	}, func(next, _ lentQuery) {
		if next.term != nil {
			query.Set(next.value)
		}
	})
	// Mirror the native value independently of edit notifications, including
	// native undo/redo, which currently does not report OnChange.
	ui.Watch(query.Get, func(value, _ string) {
		if term := ui.Untrack(opts).SearchTerm; term != nil {
			term.Set(value)
		}
	})
	direction := *ui.Current()
	l := &menuLevel{t: t, id: id, panel: panel, source: source, opts: opts, query: query, active: ui.NewSignal(""), child: ui.NewSignal(""), close: close, closeAll: closeAll, c: ui.Current(), direction: direction.Direction}
	l.lit = ui.NewSelector(l.active)
	search := newChoiceSearch(func() choiceSearchKey {
		text := query.Get()
		o := opts()
		if !o.Filter || o.IgnoreFilter {
			return choiceSearchKey{}
		}
		return choiceSearchFor(source().search, text, o.FilterFields, o.SearchExecution)
	})
	l.view = ui.NewMemo(func() *menuView { return newMenuView(source(), search.state()) })
	return l
}

func (l *menuLevel) highlight(id string) {
	if _, ok := l.view.Peek().enabled(id); !ok {
		return
	}
	l.active.Set(id)
	if l.reveal != nil {
		l.reveal(l.view.Peek().index[id])
	}
}
func (l *menuLevel) move(key ui.Key) {
	v := l.view.Peek()
	if id, ok := v.step(Optional[string]{Value: l.active.Peek(), Set: l.active.Peek() != ""}, key, ui.Untrack(l.opts).Loop); ok {
		l.highlight(id)
	}
}
func (l *menuLevel) activate() {
	if ui.Untrack(l.opts).Disabled {
		return
	}
	v := l.view.Peek()
	at, ok := v.enabled(l.active.Peek())
	if !ok {
		l.move(ui.KeyHome)
		at, ok = v.enabled(l.active.Peek())
	}
	if !ok {
		return
	}
	it := v.items[at]
	if len(it.Children) > 0 {
		already := l.child.Peek() == it.ID
		l.childFocus = true
		l.child.Set(it.ID)
		if already && l.submenu != nil {
			l.submenu.focus()
		}
		return
	}
	if valueOr(it.Close, true) {
		l.closeAll()
	}
	if it.Checked.Set && it.OnCheckedChange != nil {
		it.OnCheckedChange(it.Radio || !it.Checked.Value)
	}
	if it.OnSelect != nil {
		it.OnSelect()
	}
}
func (l *menuLevel) key(k ui.KeyEvent) bool {
	if l.field.Focused() && k.Key != ui.KeyTab {
		return false
	}
	if k.Mods != 0 && (k.Key != ui.KeyTab || k.Mods != ui.Shift) {
		return false
	}
	showKeyboardFocus(l.panel)
	showKeyboardFocus(l.field)
	switch k.Key {
	case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd:
		l.move(k.Key)
		return true
	case ui.KeyEnter, ui.KeySpace:
		l.activate()
		return true
	case ui.KeyEscape:
		l.close()
		return true
	case ui.KeyTab:
		l.closeAll()
		return true
	}
	forward, back := ui.KeyRight, ui.KeyLeft
	if ui.Untrack(l.direction) == ui.RightToLeft {
		forward, back = back, forward
	}
	if k.Key == forward {
		v := l.view.Peek()
		if at, ok := v.enabled(l.active.Peek()); ok && len(v.items[at].Children) > 0 {
			l.activate()
			return true
		}
	}
	if k.Key == back && l.parent != nil {
		l.close()
		return true
	}
	ch := keyRune(k.Key)
	if ch == 0 {
		return false
	}
	l.typeahead(string(ch))
	return true
}

func (l *menuLevel) typeahead(text string) {
	prefix := l.prefix.add(l.c.Now(), text)
	v := l.view.Peek()
	at := -1
	if i, ok := v.index[l.active.Peek()]; ok {
		at = i
	}
	found := typeaheadIndex(prefix, at, len(v.items), func(i int) (string, bool) { it := v.items[i]; return it.Label, menuEnabled(it) })
	if found >= 0 {
		l.highlight(v.items[found].ID)
	}
}
