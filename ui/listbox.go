package nui

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ListboxItemKind is what a Listbox row is.
type ListboxItemKind uint8

const (
	// ListboxOption is a row the user can choose.
	ListboxOption ListboxItemKind = iota
	// ListboxLabel is a heading among the rows.
	ListboxLabel
	// ListboxSeparator is a line between rows.
	ListboxSeparator
)

// ListboxItem is a row of a Listbox, kept by its ID, which must be unique
// and not empty, as the items change. It is comparable: a row is made
// anew only when its item changes, and per-item behaviour and styles live
// behind Options.
type ListboxItem struct {
	ID, Label, Description, Group string
	Kind                          ListboxItemKind
	Disabled                      bool
	Icon                          *ui.SVG
	Avatar                        *AvatarOptions
	Chip                          *ChipOptions
	Options                       *ListboxItemOptions
}

// ListboxItemOptions are an item's own behaviour and slots, over the
// Listbox's.
type ListboxItemOptions struct {
	// OnSelect runs as the user chooses the item, before the selection
	// changes.
	OnSelect func(*ListboxEvent)
	Decoration
}

// ListboxEvent describes the item before activation. PreventDefault cancels
// selection and the component's OnSelect notification for that activation.
type ListboxEvent struct {
	ID        string
	Selected  bool
	prevented bool
}

// PreventDefault cancels the choice.
func (e *ListboxEvent) PreventDefault() { e.prevented = true }

// SelectionBehavior is what choosing an item of a Listbox does to the
// selection.
type SelectionBehavior uint8

const (
	// SelectionToggle adds an item of a ListboxMultiple or takes it out,
	// and takes the chosen item of a Listbox out.
	SelectionToggle SelectionBehavior = iota
	// SelectionReplace makes the item the only one chosen; Shift with the
	// arrows chooses a range in a ListboxMultiple.
	SelectionReplace
)

// ListboxOptions are a Listbox's options.
type ListboxOptions struct {
	// Build makes an option's content in place of its label and
	// description, once for each row; Label still names the row for
	// assistive technology.
	Build            func(ListboxItem)
	Label, EmptyText string
	Disabled         bool
	Color            Color
	Size             Size
	// Highlight keeps the accent border while the list is not focused.
	Highlight bool
	// Loading shows LoadingIcon in place of the rows.
	Loading      bool
	LoadingIcon  *ui.SVG
	SelectedIcon *ui.SVG
	// Filter shows a search field above the rows, whose query filters
	// them; FilterInput gives its options.
	Filter      bool
	FilterInput *InputOptions
	// FilterFields are the fields the query matches: label (the
	// default), description, value or id, and group. An empty list
	// matches nothing.
	FilterFields    []string
	SearchExecution SearchExecution
	// IgnoreFilter leaves the filtering to the app: the query filters
	// nothing.
	IgnoreFilter bool
	// SearchTerm lends the listbox a signal of the app's for the query:
	// the listbox shows its value and writes what the user types to it.
	// nil keeps the query in the listbox.
	SearchTerm *ui.Signal[string]
	// OnSearchTermChange runs as the user changes the query.
	OnSearchTermChange func(string)
	// Height is the listbox's height, 224 DIPs (64 horizontal) when 0.
	Height      float32
	Orientation Optional[Orientation]
	// ItemWidth is each item's width in a horizontal listbox, 160 DIPs
	// when 0.
	ItemWidth float32
	// Loop has the arrows wrap around at the ends.
	Loop bool
	// HighlightOnHover highlights the option under the pointer, as by
	// default.
	HighlightOnHover  Optional[bool]
	SelectionBehavior SelectionBehavior
	// OnChange runs after the user changed the selection.
	OnChange func()
	// OnSelect runs as the user chooses an item, even one already chosen.
	OnSelect func(string)
	// OnHighlight runs as the user moves the highlight, by the keys, the
	// pointer or typing a query.
	OnHighlight func(string)
	Decoration
}

// ListboxProps is what Listbox takes for its options: options set once, or
// a function giving them, which it follows.
type ListboxProps interface {
	ListboxOptions | func() ListboxOptions
}

// Listbox binds value to an always-visible list of items, one chosen at a
// time: the one whose ID it holds, none for "". items are a slice, or a
// function, signal or memo giving one; each row is kept by its item's ID
// as they change. The keys move a highlight among the enabled options,
// and Enter or Space chooses it; OnChange hears the user's changes only.
func Listbox[I ui.ListValue[ListboxItem], P ListboxProps](t Theme, value *ui.Signal[string], items I, props P) ui.Element {
	if value == nil {
		panic("nui: Listbox requires a value signal")
	}
	return newListbox(t, listboxSelection{value: value, is: ui.NewSelector(value)}, listboxItems(items), props, options[ListboxOptions](props)).make()
}

// ListboxMultiple binds selected to a Listbox whose options each go in it
// or out, as Listbox binds one.
func ListboxMultiple[I ui.ListValue[ListboxItem], P ListboxProps](t Theme, selected *ui.Set[string], items I, props P) ui.Element {
	if selected == nil {
		panic("nui: ListboxMultiple requires a selection set")
	}
	return newListbox(t, listboxSelection{set: selected}, listboxItems(items), props, options[ListboxOptions](props)).make()
}

// listboxSelection is a Listbox's selection: a signal holding one ID, or
// a set.
type listboxSelection struct {
	value *ui.Signal[string]
	is    *ui.Selector[string]
	set   *ui.Set[string]
}

func (sel listboxSelection) multiple() bool { return sel.set != nil }

// has reports whether id is chosen, and follows that alone.
func (sel listboxSelection) has(id string) bool {
	if sel.set != nil {
		return sel.set.Has(id)
	}
	return sel.is.Is(id)
}

func (sel listboxSelection) peekHas(id string) bool {
	if sel.set != nil {
		return sel.set.PeekHas(id)
	}
	return sel.value.Peek() == id
}

// preferred returns the first chosen ID that v shows enabled, tracked.
func (sel listboxSelection) preferred(v *listboxView) string {
	if sel.set == nil {
		if id := sel.value.Get(); v.enabledAt(id) >= 0 {
			return id
		}
		return ""
	}
	// A native Set is unordered. Start at its first enabled row.
	first := len(v.items)
	for _, id := range sel.set.Keys() {
		if at := v.enabledAt(id); at >= 0 && at < first {
			first = at
		}
	}
	if first == len(v.items) {
		return ""
	}
	return v.items[first].ID
}

// replace makes ids the selection, and reports whether that changed it.
func (sel listboxSelection) replace(ids []string) bool {
	if sel.set == nil {
		next := ""
		if len(ids) > 0 {
			next = ids[0]
		}
		if sel.value.Peek() == next {
			return false
		}
		sel.value.Set(next)
		return true
	}
	if len(ids) == sel.set.PeekLen() {
		same := true
		for _, id := range ids {
			if !sel.set.PeekHas(id) {
				same = false
				break
			}
		}
		if same {
			return false
		}
	}
	sel.set.Replace(ids...)
	return true
}

// listbox is a Listbox instance: its query, search and highlight live
// with it.
type listbox struct {
	t         Theme
	opts      func() ListboxOptions
	sel       listboxSelection
	query     *ui.Signal[string]
	view      *ui.Memo[*listboxView]
	rows      *ui.Memo[[]listboxRow]
	loading   func() bool
	highlight *ui.Signal[string]
	lit       *ui.Selector[string]
	// own says the selection changed by the listbox's own hand, which
	// keeps the highlight where the user put it; typing says the user
	// changed the query, which highlights the first match and tells
	// OnHighlight.
	own    bool
	typing Optional[string]
	// anchor is where Shift with the arrows chooses a range from.
	anchor string
	prefix choicePrefix
	// reveal shows the row of an item.
	reveal func(at int)
	// holder is the list, which takes the keys, and field the search
	// field, while it shows: both tell assistive technology which row is
	// highlighted.
	holder, field ui.Element
	// embedded lists draw no focus ring of their own, as in SelectMenu's
	// popup.
	embedded bool
	// A popup can cap the default vertical layout without reserving its height.
	maxHeight func() float32
	c         ui.Context
}

func listboxItems(items any) *ui.Memo[*listboxSource] {
	list := listOf[ListboxItem](items)
	return ui.NewMemo(func() *listboxSource { return newListboxSource(list()) })
}

func newListbox(t Theme, sel listboxSelection, source *ui.Memo[*listboxSource], props any, opts func() ListboxOptions) *listbox {
	first := ui.Untrack(opts)
	if first.SelectionBehavior > SelectionReplace {
		panic("nui: invalid selection behavior")
	}
	query := ui.NewSignal("")
	l := &listbox{t: t, opts: opts, sel: sel, query: query, highlight: ui.NewSignal(""), c: *ui.Current()}
	// The query follows the signal SearchTerm lends, whichever it is now;
	// the filter field writes the user's typing back to it.
	if first.SearchTerm != nil || reflect.TypeOf(props).Kind() == reflect.Func {
		ui.Watch(func() lentQuery {
			if term := opts().SearchTerm; term != nil {
				return lentQuery{term: term, value: term.Get()}
			}
			return lentQuery{}
		}, func(n, _ lentQuery) {
			if n.term != nil {
				query.Set(n.value)
			}
		})
		// Mirror native edits through the borrowed binding independently of
		// OnChange, which native undo/redo currently omits.
		ui.Watch(query.Get, func(value, _ string) {
			if term := ui.Untrack(opts).SearchTerm; term != nil {
				term.Set(value)
			}
		})
	}
	l.lit = ui.NewSelector(l.highlight)
	search := newChoiceSearch(func() choiceSearchKey {
		o := opts()
		if o.IgnoreFilter {
			return choiceSearchKey{}
		}
		return choiceSearchFor(source.Get().search, query.Get(), o.FilterFields, o.SearchExecution)
	})
	l.view = ui.NewMemo(func() *listboxView { return newListboxView(source.Get(), search.state()) })
	loading := ui.NewMemo(func() bool { return opts().Loading || l.view.Get().pending })
	l.loading = loading.Get
	// While loading, no row shows: the loading status does.
	l.rows = ui.NewMemoFunc(func() []listboxRow {
		if l.loading() {
			return nil
		}
		return l.view.Get().rows
	}, nil)
	return l
}

// lentQuery is the signal SearchTerm lends and its value.
type lentQuery struct {
	term  *ui.Signal[string]
	value string
}

// enabled reports whether the user can choose items now: not while the
// listbox is disabled or loading, nor while a search is on its way.
func (l *listbox) enabled() bool {
	o := ui.Untrack(l.opts)
	return !o.Disabled && !o.Loading && !l.view.Peek().pending
}

// setHighlight highlights the item id for the user, telling OnHighlight.
func (l *listbox) setHighlight(id string) {
	if l.highlight.Peek() == id {
		return
	}
	l.highlight.Set(id)
	if fn := ui.Untrack(l.opts).OnHighlight; fn != nil {
		fn(id)
	}
}

// move highlights the item at for the user and shows its row.
func (l *listbox) move(at int) {
	v := l.view.Peek()
	if at < 0 || at >= len(v.items) || v.enabledAt(v.items[at].ID) < 0 {
		return
	}
	l.setHighlight(v.items[at].ID)
	l.reveal(at)
}

// changed tells OnChange that the user changed the selection.
func (l *listbox) changed(did bool) {
	if !did {
		return
	}
	l.own = true
	if fn := ui.Untrack(l.opts).OnChange; fn != nil {
		fn()
	}
}

// choose is the user choosing the item id: toggling it, or making it the
// only one chosen.
func (l *listbox) choose(id string, toggle bool) {
	if !l.enabled() {
		return
	}
	v := l.view.Peek()
	at := v.enabledAt(id)
	if at < 0 {
		return
	}
	o := ui.Untrack(l.opts)
	if io := v.items[at].Options; io != nil && io.OnSelect != nil {
		event := &ListboxEvent{ID: id, Selected: l.sel.peekHas(id)}
		io.OnSelect(event)
		if event.prevented {
			return
		}
	}
	if toggle && (l.sel.multiple() || l.sel.peekHas(id)) {
		if l.sel.set != nil {
			l.changed(l.sel.set.Set(id, !l.sel.set.PeekHas(id)))
		} else {
			l.changed(l.sel.replace(nil))
		}
	} else {
		l.anchor = id
		l.changed(l.sel.replace([]string{id}))
	}
	if o.OnSelect != nil {
		o.OnSelect(id)
	}
}

// chooseHighlighted is Enter or Space on the highlighted item.
func (l *listbox) chooseHighlighted() {
	showKeyboardFocus(l.holder)
	showKeyboardFocus(l.field)
	if l.view.Peek().enabledAt(l.highlight.Peek()) >= 0 {
		l.choose(l.highlight.Peek(), ui.Untrack(l.opts).SelectionBehavior != SelectionReplace)
	}
}

func (l *listbox) typeahead(text string) {
	if !l.enabled() {
		return
	}
	prefix := l.prefix.add(l.c.Now(), text)
	v := l.view.Peek()
	at := v.enabledAt(l.highlight.Peek())
	l.move(typeaheadIndex(prefix, at, len(v.items), func(i int) (string, bool) {
		return v.items[i].Label, v.enabledAt(v.items[i].ID) >= 0
	}))
}

// key moves the highlight, chooses, or goes to an option by the letters
// typed, as the arrows of the orientation, Home, End, Space and the
// letters and digits do.
func (l *listbox) key(k ui.KeyEvent, horizontal bool) bool {
	if !l.handleKey(k, horizontal) {
		return false
	}
	showKeyboardFocus(l.holder)
	showKeyboardFocus(l.field)
	return true
}

func (l *listbox) handleKey(k ui.KeyEvent, horizontal bool) bool {
	if !l.enabled() {
		return false
	}
	o := ui.Untrack(l.opts)
	v := l.view.Peek()
	at := v.enabledAt(l.highlight.Peek())
	choosable := func(i int) bool { return v.enabledAt(v.items[i].ID) >= 0 }
	if l.sel.multiple() && k.Key == ui.KeyA && (k.Mods == ui.Ctrl || k.Mods == ui.Super) {
		var all []string
		for _, i := range v.enabled {
			if v.items[i].ID != v.action {
				all = append(all, v.items[i].ID)
			}
		}
		l.changed(l.sel.replace(all))
		l.move(stepChoice(at, len(v.items), choosable, ui.KeyEnd, false))
		return true
	}
	if k.Mods&^ui.Shift != 0 {
		return false
	}
	if r := keyRune(k.Key); r != 0 && k.Mods == 0 {
		l.typeahead(string(r))
		return true
	}
	back, forth := ui.KeyUp, ui.KeyDown
	if horizontal {
		back, forth = ui.KeyLeft, ui.KeyRight
		if l.c.Direction() == ui.RightToLeft {
			back, forth = forth, back
		}
	}
	before := l.highlight.Peek()
	switch k.Key {
	case forth:
		l.move(stepChoice(at, len(v.items), choosable, ui.KeyDown, o.Loop))
	case back:
		l.move(stepChoice(at, len(v.items), choosable, ui.KeyUp, o.Loop))
	case ui.KeyHome, ui.KeyEnd:
		l.move(stepChoice(at, len(v.items), choosable, k.Key, false))
	case ui.KeySpace:
		if k.Mods == 0 {
			l.chooseHighlighted()
		}
		return k.Mods == 0
	default:
		return false
	}
	if k.Mods == ui.Shift && l.sel.multiple() && o.SelectionBehavior == SelectionReplace {
		anchor := v.enabledAt(l.anchor)
		if anchor < 0 {
			l.anchor = before
			anchor = v.enabledAt(before)
		}
		if to := v.enabledAt(l.highlight.Peek()); anchor >= 0 && to >= 0 {
			var span []string
			for i := min(anchor, to); i <= max(anchor, to); i++ {
				if choosable(i) && v.items[i].ID != v.action {
					span = append(span, v.items[i].ID)
				}
			}
			l.changed(l.sel.replace(span))
		}
	}
	return true
}

// keyRune is the letter or digit a key types, as MyGo's lists go to an
// item by, or 0.
func keyRune(k ui.Key) rune {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return rune('a' + k - ui.KeyA)
	case k >= ui.Key0 && k <= ui.Key9:
		return rune('0' + k - ui.Key0)
	}
	return 0
}

// highlightKey is what the highlight follows: the items shown, the first
// chosen among them, and the query.
type highlightKey struct {
	view      *listboxView
	preferred string
	query     string
}

// follow keeps the highlight on an enabled item shown: the first chosen,
// or the first, as the items, the app's selection or the query change.
// A query the user typed highlights the first match, as Nuxt's does.
func (l *listbox) follow() {
	ui.Watch(l.highlight.Get, func(id, _ string) {
		if id == "" {
			l.holder.ActiveDescendant(ui.Element{})
			l.field.ActiveDescendant(ui.Element{})
		}
	})
	// A multi-select edit can leave the preferred ID unchanged. Consume
	// the user-edit flag on every set change, including that case.
	ui.WatchFunc(func() highlightKey {
		v := l.view.Get()
		return highlightKey{view: v, preferred: l.sel.preferred(v), query: l.query.Get()}
	}, func(k, prev highlightKey) {
		own := l.own
		l.own = false
		v := k.view
		// A pending search has no rows. Keep the user's query and highlight
		// until its results arrive, without announcing a transient empty ID.
		if v.pending {
			return
		}
		queried := l.typing.Set && l.typing.Value == k.query
		l.typing = Optional[string]{}
		at := v.enabledAt(l.highlight.Peek())
		external := k.preferred != prev.preferred && !own
		if at < 0 || external || queried {
			at = -1
			if !queried {
				at = v.enabledAt(k.preferred)
			}
			if at < 0 && len(v.enabled) > 0 {
				at = v.enabled[0]
			}
			id := ""
			if at >= 0 {
				id = v.items[at].ID
			}
			if queried {
				l.setHighlight(id)
			} else {
				l.highlight.Set(id)
			}
		}
		if (external || queried || k.view != prev.view) && at >= 0 && l.reveal != nil {
			l.reveal(at)
		}
	}, nil)
}

// look is the listbox's look; ringed says it shows its focus, its list
// or its search field having the keyboard focus.
func (l *listbox) look(tk Tokens, o ListboxOptions, ringed bool) (ComponentTheme, looks) {
	return resolve(tk, ComponentListbox, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: l.t.sizeIn(o.Size)}, nil, func(v ComponentTheme, _ state) parts {
		root := part{Background: Set(tk.Background), Radius: Set(tk.radius(8)), BorderWidth: Set(float32(1)), BorderColor: Set(tk.Border)}
		accent := fieldColor(tk, v.Color)
		if o.Highlight || ringed && !l.embedded {
			root.BorderColor = Set(accent)
		}
		if ringed && !l.embedded {
			ring := accent
			if !tk.HighContrast {
				ring = ring.Alpha(.25)
			}
			root.ring = Set(ring)
		}
		return parts{Root: root}
	})
}

func (l *listbox) make() ui.Element {
	t, opts := l.t, l.opts
	slots := func() Slots { return opts().Slots }
	horizontal := func() bool { return !vertical(valueOr(opts().Orientation, Vertical)) }
	size := func() Size {
		return configure(t.Get(), ComponentListbox, ComponentTheme{Size: MD}, ComponentTheme{Size: t.sizeIn(opts().Size)}).Size
	}
	height := func() float32 {
		h := opts().Height
		if h <= 0 {
			if l.maxHeight != nil {
				return max(0, l.maxHeight())
			}
			h = 224
			if horizontal() {
				h = 64
			}
		}
		return h
	}
	root := ui.Column().Disabled(func() bool { return opts().Disabled })
	ringed := func() bool { return root.FocusWithin() && (l.holder.FocusVisible() || l.field.FocusVisible()) }
	root.Style(partStyle(t, ComponentListbox, Root, slots, func() (look, s.Attr) {
		_, lk := l.look(t.Get(), opts(), ringed())
		sizing := s.Height(height())
		if l.maxHeight != nil && opts().Height <= 0 && !horizontal() {
			sizing = s.MaxHeight(max(0, l.maxHeight()))
		}
		return lk[Root], s.Of(t.Get().fadeColors(), s.MinWidth(0), s.MinHeight(0), sizing, s.Overflow(s.Clip))
	}))
	root.Children(func() {
		filter := ui.NewMemo(func() bool { return opts().Filter })
		// Move focus before Show removes the field. By cleanup it has already lost focus.
		ui.Watch(filter.Get, func(on, was bool) {
			if was && !on && l.field.Focused() {
				l.holder.Focus()
			}
		})
		ui.Show(filter, func() {
			// A line below the field, square at its ends, as Nuxt's.
			ui.Column().Style(s.Dynamic(func() s.Attr {
				return s.Of(s.MinWidth(0), s.NoShrink(true), s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Get().Border))
			})).Children(func() { l.field = l.filter(slots, size) })
			ui.OnCleanup(func() { l.field = ui.Element{} })
		})
		ui.Show(l.loading, func() { l.loadingStatus(slots, size) })
		ui.Show(func() bool { return !l.loading() && len(l.view.Get().items) == 0 }, func() { l.emptyStatus(slots, size) })
		ui.DynamicOn(horizontal, func(h bool) {
			var holder ui.Element
			if h {
				holder = l.horizontalList(slots, size)
			} else {
				holder = l.verticalList(slots, size)
			}
			if l.embedded {
				focusOnKeys(holder, ui.KeyEscape)
			}
			holder.Role(ui.RoleList).Label(func() string { return opts().Label }).Focusable().FocusRing(false).
				OnKey(func(k ui.KeyEvent) bool { return l.key(k, h) }).
				OnShortcut(0, ui.KeyEnter, l.chooseHighlighted)
			observeChoiceText(holder, func(text string) {
				showKeyboardFocus(holder)
				l.typeahead(text)
			})
			if !l.embedded {
				bindField(t, holder, func() string { return opts().Label })
			}
			// A replacement viewport starts at zero. Reveal the current row
			// once the native list knows its size, including after loading.
			size := holder.Size()
			ui.Watch(func() bool {
				v := size.Get()
				return v.Width > 0 && v.Height > 0
			}, func(visible, _ bool) {
				if visible {
					l.reveal(l.view.Peek().enabledAt(l.highlight.Peek()))
				}
			})
		})
	})
	l.follow()
	return root
}

// filter makes the search field above the rows, which edits the query
// and moves the highlight with the arrows.
func (l *listbox) filter(slots func() Slots, size func() Size) ui.Element {
	t, opts := l.t, l.opts
	searchName := namedMessage("searchNamed", func() string { return opts().Label })
	searchPlaceholder := message("searchOptions")
	in := Input(t, l.query, func() InputOptions {
		o := opts()
		var in InputOptions
		if o.FilterInput != nil {
			in = *o.FilterInput
		}
		if in.Label == "" {
			in.Label = searchName()
		}
		if in.Placeholder == "" {
			in.Placeholder = searchPlaceholder()
		}
		if in.Size == SizeDefault {
			in.Size = size()
		}
		if in.Color == ColorDefault {
			in.Color = o.Color
		}
		if in.Variant == VariantDefault {
			in.Variant = None
		}
		changed, submitted := in.OnChange, in.OnSubmit
		in.OnChange = func(v string) {
			l.typing = Set(v)
			if changed != nil {
				changed(v)
			}
			o := ui.Untrack(opts)
			if fn := o.OnSearchTermChange; fn != nil {
				fn(v)
			}
		}
		in.OnSubmit = func(v string) {
			l.chooseHighlighted()
			if submitted != nil {
				submitted(v)
			}
		}
		return in
	})
	in.OnFocus(func(on bool) {
		if !on {
			o := ui.Untrack(opts)
			if !o.Disabled && o.Filter && o.FilterInput != nil && o.FilterInput.Disabled {
				l.holder.Focus()
			}
		}
	})
	in.OnTextKey(func(k ui.TextKey) bool {
		// Input methods withhold these keys while composing; the check
		// covers a backend that lets one through.
		if in.Composing() || k.Mods&^ui.Shift != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd:
			return l.key(ui.KeyEvent{Key: k.Key, Mods: k.Mods}, false)
		}
		return false
	})
	in.Style(s.Width(s.Fill), partStyle(t, ComponentListbox, Editor, slots, func() (look, s.Attr) { return look{}, s.Attr{} }))
	return in.Element
}

func (l *listbox) verticalList(slots func() Slots, size func() Size) ui.Element {
	t := l.t
	list := ui.List(l.rows, listboxRow.id, func(r listboxRow, lr ui.ListRow) {
		l.row(r, slots, size, nil, lr.Element())
	})
	l.holder = list.Element
	list.Style(partStyle(t, ComponentListbox, List, slots, func() (look, s.Attr) {
		return look{}, s.Of(s.Grow(1), s.MinHeight(0), s.Padding(t.Get().spacing(4)))
	}))
	l.reveal = func(at int) {
		if v := l.view.Peek(); at >= 0 && at < len(v.row) {
			list.ScrollTo(v.row[at], 0)
		}
	}
	return list.Element
}

// horizontalList lays the rows out in a row that scrolls sideways,
// making those in view and two beyond each edge: MyGo's List is
// vertical.
func (l *listbox) horizontalList(slots func() Slots, size func() Size) ui.Element {
	t, opts := l.t, l.opts
	width := func() float32 {
		if w := opts().ItemWidth; w > 0 {
			return w
		}
		return 160
	}
	scroll := ui.NewScrollState()
	view := ui.Box()
	// The rows, made at once below, tell it which is highlighted.
	l.holder = view
	shown := view.Size()
	window := ui.NewMemo(func() [2]int {
		n, w := len(l.rows.Get()), width()
		vw := shown.Get().Width
		if vw <= 0 {
			// Before its first layout, or while hidden, the view's
			// width is not known: the window's covers it.
			vw = l.c.Size().Get().Width
		}
		x := scroll.X()
		first := max(0, int(x/w)-2)
		last := min(n, int((x+vw)/w)+3)
		return [2]int{min(first, last), last}
	})
	view.TrackScroll(scroll).Style(partStyle(t, ComponentListbox, List, slots, func() (look, s.Attr) {
		return look{}, s.Of(s.Grow(1), s.MinHeight(0), s.Overflow(s.ScrollX))
	}))
	view.Children(func() {
		ui.Row().Style(s.Dynamic(func() s.Attr {
			return s.Of(s.Width(float32(len(l.rows.Get()))*width()), s.Height(s.Fill), s.NoShrink(true))
		})).Children(func() {
			ui.Box().Style(s.Dynamic(func() s.Attr { return s.Of(s.Width(float32(window.Get()[0])*width()), s.NoShrink(true)) }))
			ui.For(func() []listboxRow {
				w, rows := window.Get(), l.rows.Get()
				return rows[w[0]:w[1]]
			}, listboxRow.id, func(r listboxRow) {
				l.row(r, slots, size, width, ui.Element{})
			})
		})
	})
	l.reveal = func(at int) {
		v := l.view.Peek()
		if at < 0 || at >= len(v.row) {
			return
		}
		w := width()
		x, vw := float32(v.row[at])*w, view.LayoutBounds().W
		switch {
		case x < scroll.X():
			scroll.ScrollTo(x, 0)
		case x+w > scroll.X()+vw:
			scroll.ScrollTo(max(0, x+w-vw), 0)
		}
	}
	return view
}
