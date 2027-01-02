package nui

import (
	"cmp"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// SelectMenuOptions styles a trigger and a searchable Listbox in its popup.
// Open and SearchTerm are borrowed at mount. Update their values in place.
type SelectMenuOptions struct {
	// Label names the trigger and the list for assistive technology;
	// Placeholder shows while nothing is selected.
	Label, Placeholder string
	// ErrorMessage marks the trigger invalid and is read as why; Error shows
	// its text in the popup above the options.
	ErrorMessage, Error string
	Disabled, Invalid   bool
	Color               Color
	Variant             Variant
	Size                Size
	// Highlight keeps the trigger's accent border while it is not focused.
	Highlight         bool
	Leading, Trailing *ui.SVG
	// Avatar shows when there is no leading icon or leading loading icon.
	Avatar       *AvatarOptions
	ShowTrailing Optional[bool]
	// Loading blocks the trigger and shows LoadingIcon in it and in place of
	// the options.
	Loading, LoadingTrailing bool
	LoadingIcon              *ui.SVG

	// Clearable shows a button clearing the selection, unless
	// ResetModelValueOnClear is false, and the query.
	Clearable              bool
	ClearIcon              *ui.SVG
	ClearOptions           *ButtonOptions
	ResetModelValueOnClear Optional[bool]

	// SearchInput shows the search field, as by default, and FocusSearch
	// focuses it as the popup opens. FilterInput gives its options.
	SearchInput, FocusSearch Optional[bool]
	FilterInput              *InputOptions
	// FilterFields are the fields the query matches: label (the default),
	// description, value or id, and group. An empty list matches nothing.
	FilterFields    []string
	SearchExecution SearchExecution
	// IgnoreFilter leaves the filtering to the app: the query filters
	// nothing.
	IgnoreFilter                                   bool
	SearchTerm                                     *ui.Signal[string]
	ResetSearchTermOnBlur, ResetSearchTermOnSelect Optional[bool]
	// OnSearchTermChange runs as the user changes the query.
	OnSearchTermChange func(string)

	// Build makes an option's content in place of its label and description,
	// once for each row; Label still names the row.
	Build        func(ListboxItem)
	EmptyText    string
	SelectedIcon *ui.SVG
	// A positive Height fixes the list's height. With zero, a vertical list
	// fits its options up to Popup.MaxHeight and a horizontal list keeps a
	// fixed viewport at Popup.MaxHeight (240 DIP by default).
	Height      float32
	Orientation Optional[Orientation]
	// ItemWidth is each item's width in a horizontal list, 160 DIPs when 0.
	ItemWidth        float32
	Loop             bool
	HighlightOnHover Optional[bool]
	// SelectionBehavior applies to SelectMenuMultiple; a single choice
	// always replaces the selection.
	SelectionBehavior SelectionBehavior

	// OnCreate offers the trimmed query as a new option when nothing
	// matches, or always with CreateWhenAlways.
	OnCreate                      func(string)
	CreateWhenAlways, CreateAtTop bool

	Open  *ui.Signal[bool]
	Popup PopoverOptions
	// OnChange runs after the user changed the selection, OnSelect as the
	// user chooses an item, even one already chosen, and OnHighlight as the
	// user moves the highlight.
	OnChange              func()
	OnSelect, OnHighlight func(string)
	OnClear               func()
	// OnOpenChange reports user opening and accepted dismissal, not app writes.
	OnOpenChange func(bool)
	Decoration
}

type SelectMenuProps interface {
	SelectMenuOptions | func() SelectMenuOptions
}

// list returns the options of the list in the popup. Highlight is the
// trigger's alone: the popup has no border of the list's to light.
func (o SelectMenuOptions) list() ListboxOptions {
	return ListboxOptions{
		Build: o.Build, Label: o.Label, EmptyText: o.EmptyText, Disabled: o.Disabled, Color: o.Color, Size: o.Size,
		Loading: o.Loading, LoadingIcon: o.LoadingIcon, SelectedIcon: o.SelectedIcon,
		Filter: valueOr(o.SearchInput, true), FilterInput: o.FilterInput, FilterFields: o.FilterFields,
		SearchExecution: o.SearchExecution, IgnoreFilter: o.IgnoreFilter, SearchTerm: o.SearchTerm, OnSearchTermChange: o.OnSearchTermChange,
		Height: o.Height, Orientation: o.Orientation, ItemWidth: o.ItemWidth, Loop: o.Loop, HighlightOnHover: o.HighlightOnHover,
		SelectionBehavior: o.SelectionBehavior, OnChange: o.OnChange, OnSelect: o.OnSelect, OnHighlight: o.OnHighlight, Decoration: o.Decoration,
	}
}

// SelectMenu selects an item's ID, with "" meaning none. Items are immutable
// publications, keyed by unique nonempty IDs, including structural rows.
func SelectMenu[I ui.ListValue[ListboxItem], P SelectMenuProps](t Theme, value *ui.Signal[string], items I, props P) ui.Element {
	if value == nil {
		panic("nui: SelectMenu requires a value signal")
	}
	return selectMenu(t, listboxSelection{value: value, is: ui.NewSelector(value)}, items, props)
}

// SelectMenuMultiple keeps the selected IDs in the application's set.
func SelectMenuMultiple[I ui.ListValue[ListboxItem], P SelectMenuProps](t Theme, selected *ui.Set[string], items I, props P) ui.Element {
	if selected == nil {
		panic("nui: SelectMenuMultiple requires a selection set")
	}
	return selectMenu(t, listboxSelection{set: selected}, items, props)
}

func selectMenu(t Theme, sel listboxSelection, items, props any) ui.Element {
	opts := options[SelectMenuOptions](props)
	chooseLabel, clearLabel := message("chooseOptions"), message("clearSelection")
	first := ui.Untrack(opts)
	open, query := first.Open, first.SearchTerm
	if open == nil {
		open = ui.NewSignal(false)
	}
	if query == nil {
		query = ui.NewSignal("")
	}
	source := listboxItems(items)
	label := ui.NewSignal("")
	known := map[string]string{}
	hasSelection := func() bool {
		if sel.set != nil {
			return sel.set.Len() != 0
		}
		return sel.value.Get() != ""
	}
	type labelKey struct {
		source *listboxSource
		keys   []string
	}
	ui.WatchFunc(func() labelKey {
		v := labelKey{source: source.Get()}
		if sel.set != nil {
			v.keys = sel.set.Keys()
		} else if id := sel.value.Get(); id != "" {
			v.keys = []string{id}
		}
		return v
	}, func(v, _ labelKey) {
		// Set.Keys has no order. Display known options in list order,
		// followed by absent IDs in lexical order during remote search.
		slices.SortFunc(v.keys, func(a, b string) int {
			i, foundA := v.source.index[a]
			j, foundB := v.source.index[b]
			switch {
			case foundA && foundB:
				return cmp.Compare(i, j)
			case foundA:
				return -1
			case foundB:
				return 1
			default:
				return strings.Compare(a, b)
			}
		})
		next := make(map[string]string, len(v.keys))
		texts := make([]string, 0, len(v.keys))
		for _, key := range v.keys {
			text, knownLabel := known[key]
			if i, ok := v.source.index[key]; ok && v.source.items[i].Kind == ListboxOption {
				text = v.source.items[i].Label
			} else if !knownLabel {
				text = key
			}
			next[key] = text
			texts = append(texts, text)
		}
		known = next
		label.Set(strings.Join(texts, ", "))
	}, nil)
	notifyOpen := func(on bool) {
		if fn := ui.Untrack(opts).OnOpenChange; fn != nil {
			fn(on)
		}
	}
	setOpen := func(on bool) {
		if open.Peek() != on {
			open.Set(on)
			notifyOpen(on)
		}
	}
	resetQuery := func() { query.Set("") }
	root := ui.Column().Group().Style(s.MinWidth(0)).Disabled(func() bool { return opts().Disabled })
	var anchor ui.Element
	clearShown := ui.NewMemo(func() bool {
		o := opts()
		return o.Clearable && hasSelection() && valueOr(o.ShowTrailing, true)
	})
	root.Children(func() {
		anchor = ui.ButtonBase().Role(ui.RolePopUpButton).FocusRing(false).Expanded(open).Busy(func() bool { return opts().Loading })
		shown := func() string {
			if text := label.Get(); text != "" {
				return text
			}
			if p := opts().Placeholder; p != "" {
				return p
			}
			return chooseLabel()
		}
		trigger := func() SelectOptions {
			o := opts()
			return SelectOptions{Label: o.Label, Disabled: o.Disabled, Invalid: o.Invalid, ErrorMessage: o.ErrorMessage, Color: o.Color, Variant: o.Variant, Size: o.Size, Leading: o.Leading, Trailing: o.Trailing, Avatar: o.Avatar, Loading: o.Loading, LoadingTrailing: o.LoadingTrailing, LoadingIcon: o.LoadingIcon, Highlight: o.Highlight, Decoration: o.Decoration}
		}
		pointer := styleSelectTrigger(t, anchor, label, shown, trigger, props, ComponentSelectMenu, func() bool { return valueOr(opts().ShowTrailing, true) && !clearShown.Get() })
		anchor.Style(s.Width(s.Fill), partStyle(t, ComponentSelectMenu, Trigger, func() Slots { return opts().Slots }, func() (look, s.Attr) {
			l := fieldOverlay(ComponentSelectMenu)
			if clearShown.Get() {
				return l, s.PaddingEnd(buttonMetrics(t.Get(), t.sizeIn(opts().Size)).Icon + t.Get().spacing(20))
			}
			return l, s.Attr{}
		}))
		anchor.OnClick(func() {
			if !ui.Untrack(opts).Loading {
				setOpen(!open.Peek())
			}
		}).OnKey(func(k ui.KeyEvent) bool {
			if k.Mods == 0 && (k.Key == ui.KeyDown || k.Key == ui.KeyUp) && !ui.Untrack(opts).Loading {
				showKeyboardFocus(anchor)
				setOpen(true)
				return true
			}
			return false
		})
		var clear ui.Element
		// An app update can remove the focused button without a click.
		ui.Watch(clearShown.Get, func(on, was bool) {
			if was && !on && clear.Focused() {
				anchor.Focus()
			}
		})
		ui.Show(clearShown, func() {
			clear = Button(t, "", func() ButtonOptions {
				o := opts()
				b := ButtonOptions{Variant: LinkVariant, Color: Neutral, Size: o.Size, Square: true}
				if o.ClearOptions != nil {
					b = *o.ClearOptions
				}
				if b.AccessibleLabel == "" {
					b.AccessibleLabel = clearLabel()
				}
				if b.Leading == nil {
					b.Leading = o.ClearIcon
					if b.Leading == nil {
						b.Leading = lucide.X()
					}
				}
				b.Disabled = b.Disabled || o.Disabled || o.Loading
				return b
			}).OnClick(func() {
				o := ui.Untrack(opts)
				if valueOr(o.ResetModelValueOnClear, true) && sel.replace(nil) && o.OnChange != nil {
					o.OnChange()
				}
				resetQuery()
				pointer.Set(clear.Focused() && !clear.FocusVisible())
				anchor.Focus()
				if o.OnClear != nil {
					o.OnClear()
				}
			}).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetEnd(4), partStyle(t, ComponentSelectMenu, Close, func() Slots { return opts().Slots }, func() (look, s.Attr) { return look{}, s.Attr{} }))
			ui.OnCleanup(func() { clear = ui.Element{} })
		})
	})
	ui.Watch(open.Get, func(on, was bool) {
		if on {
			if !anchor.Focused() {
				anchor.Focus()
			}
			if !anchor.Focused() {
				open.Set(false)
			}
		} else if was && valueOr(ui.Untrack(opts).ResetSearchTermOnBlur, true) {
			resetQuery()
		}
	})
	popover(t, &popoverAnchor{Element: anchor}, open, popupStyle, func() PopoverOptions {
		o := opts()
		p := o.Popup
		p.Disabled = p.Disabled || o.Disabled
		p.MatchAnchor = true
		if !p.MaxHeight.Set {
			p.MaxHeight = Set(float32(240))
		}
		p.Slots = mergeSlots(p.Slots, Slots{Panel: s.Of(s.Padding(0), s.Gap(0), o.Slots[Panel])})
		return p
	}, func() {
		var l *listbox
		listOpts := func() ListboxOptions {
			o := opts()
			p := o.list()
			p.SearchTerm = query
			p.Slots = selectMenuListSlots(t, o)
			if !sel.multiple() {
				p.SelectionBehavior = SelectionReplace
			}
			p.OnSelect = func(id string) {
				o := ui.Untrack(opts)
				if valueOr(o.ResetSearchTermOnSelect, true) {
					resetQuery()
				}
				if !sel.multiple() {
					setOpen(false)
				}
				if o.OnSelect != nil {
					o.OnSelect(id)
				}
			}
			p.OnHighlight = func(id string) {
				if id != "" && id == l.view.Peek().action {
					id = query.Peek()
				}
				if fn := ui.Untrack(opts).OnHighlight; fn != nil {
					fn(id)
				}
			}
			return p
		}
		// The filter is local to the popup. Only the trigger registers
		// with the field and receives its validation and focus requests.
		inner := t.withScope(func(sc *scope) { sc.field = nil; sc.group = nil })
		l = newListbox(inner, sel, source, listOpts, listOpts)
		l.embedded = true
		l.maxHeight = func() float32 { return valueOr(opts().Popup.MaxHeight, float32(240)) }
		base := l.view
		createLabel := namedMessage("createItem", func() string { return strings.TrimSpace(l.query.Get()) })
		type creation struct{ enabled, always, top, loading bool }
		create := ui.NewMemo(func() creation {
			o := opts()
			return creation{o.OnCreate != nil, o.CreateWhenAlways, o.CreateAtTop, o.Loading}
		})
		l.view = ui.NewMemo(func() *listboxView {
			v, o, q := base.Get(), create.Get(), strings.TrimSpace(l.query.Get())
			if v.pending || o.loading || !o.enabled || q == "" || !o.always && len(v.items) > 0 {
				return v
			}
			ids := source.Get().index
			if _, exists := ids[q]; exists {
				return v
			}
			id := "\x00nui:create"
			for {
				if _, exists := ids[id]; !exists {
					break
				}
				id += "_"
			}
			entry := ListboxItem{ID: id, Label: createLabel(), Options: &ListboxItemOptions{OnSelect: func(e *ListboxEvent) {
				e.PreventDefault()
				if fn := ui.Untrack(opts).OnCreate; fn != nil {
					fn(q)
				}
			}}}
			next := make([]ListboxItem, 0, len(v.items)+1)
			if o.top {
				next = append(next, entry)
			}
			next = append(next, v.items...)
			if !o.top {
				next = append(next, entry)
			}
			result := newListboxView(&listboxSource{items: next}, choiceSearchState{})
			result.action = id
			result.rows[result.row[result.at[id]]].action = true
			return result
		})
		ui.Show(func() bool { return opts().Error != "" }, func() {
			statusText(func() string { return opts().Error }).Style(t.Style(func(tk Tokens) s.Attr { return s.Of(s.TextColor(tk.Error), s.Padding(tk.spacing(8))) }))
		})
		l.make().Style(s.Width(s.Fill))
		type focusIntent struct{ open, search bool }
		ui.Watch(func() focusIntent {
			o := opts()
			return focusIntent{open.Get(), valueOr(o.SearchInput, true) && valueOr(o.FocusSearch, true) && (o.FilterInput == nil || !o.FilterInput.Disabled)}
		}, func(v, _ focusIntent) {
			if !v.open {
				return
			}
			if v.search && l.field.Valid() {
				l.field.Focus()
			} else {
				l.holder.Focus()
			}
		})
	}, func() { notifyOpen(false) }, nil)
	return root
}

func selectMenuListSlots(t Theme, o SelectMenuOptions) Slots {
	outer := mergeSlots(t.Get().components[ComponentSelectMenu].Slots, o.Slots)
	slots := Slots{}
	for _, slot := range []Slot{List, Editor, LoadingSlot, LoadingIconSlot, SeparatorSlot, Item, Body, ItemLabelSlot, Description, Indicator, EmptySlot} {
		slots[slot] = outer[slot]
	}
	slots[Label], slots[Leading], slots[Trailing] = outer[Header], outer[ItemLeadingSlot], outer[ItemTrailingSlot]
	// Popup decoration belongs to the trigger's family; the embedded Listbox
	// supplies the same rows without another border or focus ring.
	slots = mergeSlots(slots, Slots{Root: s.Of(s.BorderWidth(0), s.Radius(0), s.Background(s.Transparent))})
	return slots
}
