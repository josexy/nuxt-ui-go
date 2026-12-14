package nui

import (
	"runtime"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

func submenuOptions(root MenuOptions, item MenuItem) MenuOptions {
	o := root
	o.Label = item.Label
	o.Placement, o.Offset = Optional[Placement]{}, Optional[float32]{}
	o.Filter, o.SearchTerm, o.FilterInput, o.OnSearchTermChange = false, nil, nil, nil
	if v := item.Content; v != nil {
		if v.Label != "" {
			o.Label = v.Label
		}
		o.Width, o.MaxHeight = mergeValue(o.Width, v.Width), mergeValue(o.MaxHeight, v.MaxHeight)
		o.Placement, o.Offset = v.Placement, v.Offset
		o.Loop = valueOr(v.Loop, o.Loop)
		o.Filter, o.SearchTerm, o.FilterInput, o.OnSearchTermChange = v.Filter, v.SearchTerm, v.FilterInput, v.OnSearchTermChange
		if v.FilterFields != nil {
			o.FilterFields = v.FilterFields
		}
		o.SearchExecution = valueOr(v.SearchExecution, o.SearchExecution)
		o.IgnoreFilter = valueOr(v.IgnoreFilter, o.IgnoreFilter)
		o.Slots = mergeSlots(o.Slots, v.Slots)
	}
	return o
}

func menuPopupStyle(t Tokens) part {
	p := popupStyle(t)
	p.PaddingX, p.PaddingY, p.Gap = Set(t.spacing(4)), Set(t.spacing(4)), Set(float32(0))
	return p
}

func (l *menuLevel) make(last bool) {
	t, opts, id := l.t, l.opts, l.id
	slots := func() Slots { return opts().Slots }
	size := func() Size {
		return configure(t.Get(), id, ComponentTheme{Size: MD}, ComponentTheme{Size: opts().Size}).Size
	}
	window := l.c.Size()
	limit := func() float32 { return max(0, min(valueOr(opts().MaxHeight, float32(320)), window.Get().Height-24)) }
	l.panel.Role(ui.RoleMenu).Label(func() string { return opts().Label }).Focusable().FocusRing(false).OnKey(l.key)
	observeChoiceText(l.panel, func(text string) {
		if !l.field.Focused() && !ui.Untrack(opts).Disabled {
			showKeyboardFocus(l.panel)
			l.typeahead(text)
		}
	})
	// Only a highlighted row past the measured prefix changes the natural
	// width. Moving the highlight within the prefix neither measures the
	// rows again nor restyles the panel. Read only without an explicit Width.
	far := ui.NewMemo(func() string {
		key := l.active.Get()
		if at, ok := l.view.Get().index[key]; ok && at >= menuMeasuredRows {
			return key
		}
		return ""
	})
	natural := ui.NewMemo(func() float32 { return l.width(t.Get(), size(), far.Get()) })
	l.panel.Style(partStyle(t, id, Panel, slots, func() (look, s.Attr) {
		tk := t.Get()
		p := menuPopupStyle(tk)
		a := s.Of(s.Direction(s.Vertical), s.MinWidth(min(tk.spacing(128), max(0, window.Get().Width-24))), s.MaxWidth(max(0, window.Get().Width-24)), s.MaxHeight(limit()), s.Overflow(s.Clip), overlayMotion(tk, popupMotion))
		width := opts().Width
		if !width.Set {
			width = Set(natural.Get())
		}
		a = s.Of(a, s.Width(max(0, width.Value)))
		return look{base: p}, a
	}))
	ui.Show(func() bool { return opts().Filter }, func() { l.filter(slots, size) })
	loading := message("loading")
	empty := message("noOptions")
	status := func(text func() string, slot Slot) {
		statusText(text).Style(partStyle(t, id, slot, slots, func() (look, s.Attr) {
			return look{base: part{Foreground: Set(t.Get().Muted), PaddingX: Set(t.Get().spacing(8)), PaddingY: Set(t.Get().spacing(12))}}, s.Attr{}
		}))
	}
	ui.Show(func() bool { return l.view.Get().pending }, func() { status(loading, LoadingSlot) })
	ui.Show(func() bool { return !l.view.Get().pending && len(l.view.Get().items) == 0 }, func() { status(empty, EmptySlot) })
	// Keep rows across presentation changes. A change of role or branch
	// replaces the native row and drops its old handlers and expanded state.
	type rowIdentity struct {
		id     string
		kind   MenuItemKind
		branch bool
	}
	rows := ui.NewMemoFunc(func() []rowIdentity {
		items := l.view.Get().items
		keys := make([]rowIdentity, len(items))
		for i, it := range items {
			keys[i] = rowIdentity{it.ID, it.Kind, len(it.Children) > 0}
		}
		return keys
	}, slices.Equal)
	list := ui.List(rows, func(row rowIdentity) string { return row.id }, func(row rowIdentity, lr ui.ListRow) {
		key := row.id
		get := func() MenuItem {
			src := l.source()
			if at, ok := src.index[key]; ok {
				return src.items[at]
			}
			return MenuItem{ID: key}
		}
		l.row(get, lr.Element(), slots, size)
	})
	list.Role(ui.RoleNone).OnKey(l.key)
	list.RowStyle(s.Of(s.Background(s.Transparent), s.Radius(0)))
	list.Style(partStyle(t, id, List, slots, func() (look, s.Attr) {
		return look{}, s.Of(s.MinHeight(0), s.MaxHeight(max(0, limit()-t.Get().spacing(8))))
	}))
	l.reveal = func(at int) { list.ScrollTo(at, 0) }
	ui.Watch(l.view.Get, func(v, _ *menuView) {
		if _, ok := v.enabled(l.active.Peek()); !ok {
			l.active.Set("")
			l.move(ui.KeyHome)
		}
		if at, ok := v.enabled(l.child.Peek()); !ok || len(v.items[at].Children) == 0 {
			l.child.Set("")
		}
	})
	ui.Watch(l.active.Get, func(key, _ string) {
		if at, ok := l.view.Peek().index[key]; ok {
			l.reveal(at)
		} else {
			l.panel.ActiveDescendant(ui.Element{})
			l.field.ActiveDescendant(ui.Element{})
		}
	})
	alive := true
	ui.OnCleanup(func() { alive = false })
	l.c.Post(func() {
		if !alive {
			return
		}
		if last {
			l.move(ui.KeyEnd)
		} else if l.active.Peek() == "" {
			l.move(ui.KeyHome)
		}
		if l.parent == nil || l.parent.childFocus {
			l.focus()
		}
	})
}

func (l *menuLevel) focus() {
	o := ui.Untrack(l.opts)
	if o.Filter && (o.FilterInput == nil || !o.FilterInput.Disabled) {
		l.field.Focus()
	} else {
		l.panel.Focus()
	}
}

func (l *menuLevel) filter(slots func() Slots, size func() Size) {
	opts, t := l.opts, l.t
	name := message("searchActions")
	input := Input(t, l.query, func() InputOptions {
		o := opts()
		in := InputOptions{}
		if o.FilterInput != nil {
			in = *o.FilterInput
		}
		if in.Label == "" {
			in.Label = name()
		}
		if in.Placeholder == "" {
			in.Placeholder = name()
		}
		if in.Size == SizeDefault {
			in.Size = size()
		}
		if in.Variant == VariantDefault {
			in.Variant = None
		}
		changed, submitted := in.OnChange, in.OnSubmit
		in.OnChange = func(text string) {
			l.child.Set("")
			if changed != nil {
				changed(text)
			}
			if fn := ui.Untrack(opts).OnSearchTermChange; fn != nil {
				fn(text)
			}
		}
		in.OnSubmit = func(text string) {
			if !l.view.Peek().pending {
				showKeyboardFocus(l.field)
				l.activate()
				if submitted != nil {
					submitted(text)
				}
			}
		}
		in.Slots = mergeSlots(in.Slots, Slots{Root: s.Of(s.Width(s.Fill), s.NoShrink(true), s.MarginBottom(t.Get().spacing(4)), slotOverride(t, l.id, Editor, slots()))})
		return in
	})
	l.field = input.Element
	input.OnTextKey(func(k ui.TextKey) bool {
		if input.Composing() || k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyUp, ui.KeyDown:
			showKeyboardFocus(l.field)
			l.move(k.Key)
			return true
		case ui.KeyEscape:
			showKeyboardFocus(l.field)
			if l.query.Peek() != "" {
				l.child.Set("")
				l.query.Set("")
				o := ui.Untrack(opts)
				if o.FilterInput != nil && o.FilterInput.OnChange != nil {
					o.FilterInput.OnChange("")
				}
				if o.OnSearchTermChange != nil {
					o.OnSearchTermChange("")
				}
			} else {
				l.close()
			}
			return true
		}
		return false
	})
	ui.OnCleanup(func() { l.field = ui.Element{} })
}

func (l *menuLevel) row(get func() MenuItem, item ui.Element, allSlots func() Slots, size func() Size) {
	t, opts, id := l.t, l.opts, l.id
	it := ui.Untrack(get)
	key := it.ID
	slots := func() Slots { return mergeSlots(allSlots(), get().Slots) }
	item.Role(ui.RoleNone)
	switch it.Kind {
	case MenuSeparator:
		ui.Box().Role(ui.RoleSeparator).Style(partStyle(t, id, SeparatorSlot, slots, func() (look, s.Attr) {
			return look{base: part{Background: Set(t.Get().Border)}}, s.Of(s.Height(1), s.Margin(t.Get().spacing(4), 0))
		}))
		return
	case MenuLabel:
		ui.Text(func() string { return get().Label }).Style(partStyle(t, id, Header, slots, func() (look, s.Attr) { return look{base: optionHeading(t.Get(), size())}, s.SingleLine(true) }))
		return
	}
	lit := func() bool { return l.lit.Is(key) && !get().Disabled }
	ui.Watch(func() ui.AccessRole {
		it := get()
		if it.Checked.Set {
			if it.Radio {
				return ui.RoleMenuItemRadio
			}
			return ui.RoleMenuItemCheckBox
		}
		return ui.RoleMenuItem
	}, func(role, _ ui.AccessRole) { item.Role(role) })
	item.Label(func() string { return get().Label }).Description(func() string { return get().Description }).Disabled(func() bool { return get().Disabled }).Checked(func() bool { return valueOr(get().Checked, false) })
	item.OnClick(func() {
		if ui.Untrack(get).Disabled || ui.Untrack(opts).Disabled {
			return
		}
		l.highlight(key)
		l.activate()
	})
	move := func(float32, float32) {
		it := ui.Untrack(get)
		if it.Disabled || ui.Untrack(opts).Disabled {
			return
		}
		l.highlight(it.ID)
		if len(it.Children) > 0 {
			l.childFocus = false
			l.child.Set(it.ID)
		} else {
			l.child.Set("")
		}
	}
	item.OnPointerMove(move)
	ui.Watch(lit, func(on, _ bool) {
		if on {
			l.panel.ActiveDescendant(item)
			l.field.ActiveDescendant(item)
		}
	})
	row := ui.Row().Style(partStyle(t, id, Item, slots, func() (look, s.Attr) {
		it := get()
		tk := t.Get()
		p := optionItem(tk, optionRecipe(tk, size()), lit())
		if it.Color != ColorDefault && it.Color != Neutral {
			p.Foreground = Set(tk.color(it.Color))
			if lit() {
				p.Background = Set(tk.color(it.Color).Alpha(.1))
			}
		}
		return look{base: p}, s.Of(tk.fadeColors(), s.Align(s.Center), s.MinWidth(0), s.Opacity(func() float32 {
			if it.Disabled {
				return .5
			}
			return 1
		}()))
	}))
	// Keep the filter's caret for branches and non-closing actions. A
	// closing press goes straight to the item, giving the panel pointer
	// focus for native return. Neither path rebuilds the row.
	row.KeepFocus().OnPointerMove(move).PassThrough(func() bool {
		it := get()
		if len(it.Children) != 0 {
			return false
		}
		if !valueOr(it.Close, true) {
			// A submenu opened on hover can still be using its parent's filter.
			for level := l; level != nil; level = level.parent {
				if level.opts().Filter {
					return false
				}
			}
		}
		return true
	})
	row.Children(func() { l.content(get, slots, size, lit) })
	ui.Show(func() bool { return len(get().Children) > 0 }, func() {
		childSource := func() *menuLevelSource {
			if src := l.source().children[key]; src != nil {
				return src
			}
			return &menuLevelSource{}
		}
		open := ui.NewSignal(false)
		item.Expanded(open)
		ui.Watch(func() bool { return l.child.Get() == key }, func(on, _ bool) { open.Set(on) })
		ui.Watch(open.Get, func(on, was bool) {
			if !on && was && l.child.Peek() == key {
				l.child.Set("")
			}
		})
		ui.Show(open, func() {
			childOpts := func() MenuOptions { return submenuOptions(opts(), get()) }
			o := ui.Untrack(childOpts)
			place := menuPlacement(t.Peek(), o, true)
			if !o.Placement.Set && ui.Untrack(l.direction) == ui.RightToLeft {
				place.Side = ui.SideLeft
			}
			ui.PopoverBase(item, open, func(panel ui.Element) {
				close := func() { open.Set(false) }
				level := newMenuLevel(t, id, panel, childSource, childOpts, close, func() {
					// The parent must still be mounted when the child gives
					// back focus, including its pointer/keyboard visibility.
					close()
					ui.Flush()
					l.closeAll()
				})
				level.parent = l
				l.submenu = level
				ui.OnCleanup(func() {
					if l.submenu == level {
						l.submenu = nil
					}
				})
				level.make(false)
			}, place)
		})
	})
}

// menuMeasuredRows is how many leading rows size a menu without a Width.
const menuMeasuredRows = 64

// Native virtual lists take a viewport width. Size the common descriptor
// content from a bounded prefix and far, the highlighted row past it if
// any, never every item. Custom content can provide an explicit Width or
// Panel slot.
func (l *menuLevel) width(t Tokens, size Size, far string) float32 {
	m := optionRecipe(t, size)
	text := func(value string) float32 {
		return ui.ShapeRichText([]ui.Span{{Text: value}}, s.Of(s.Font(t.Font), s.FontSize(m.Font)), 0).Width
	}
	width := t.spacing(128)
	measure := func(it MenuItem) {
		w := max(text(it.Label), text(it.Description)) + 2*m.Pad + t.spacing(10)
		if it.Icon != nil || it.Avatar != nil || it.Loading {
			w += m.Icon + m.Gap
		}
		if len(it.Children) > 0 {
			w += m.Icon + m.Gap
		} else if it.Shortcut != "" {
			for _, key := range shortcutKeys(it.Shortcut) {
				w += text(FormatKey(key, runtime.GOOS)) + t.spacing(10)
			}
			w += m.Gap
		}
		if valueOr(it.Checked, false) {
			w += m.Icon + m.Gap
		}
		if it.Build != nil {
			w = max(w, t.spacing(240))
		}
		width = max(width, w)
	}
	v := l.view.Get()
	for _, it := range v.items[:min(len(v.items), menuMeasuredRows)] {
		measure(it)
	}
	if at, ok := v.index[far]; ok && at >= menuMeasuredRows {
		measure(v.items[at])
	}
	if l.opts().Filter {
		width = max(width, t.spacing(200))
	}
	return width
}

func (l *menuLevel) content(get func() MenuItem, slots func() Slots, size func() Size, lit func() bool) {
	t, opts, id := l.t, l.opts, l.id
	metric := func() s.Attr {
		m := optionRecipe(t.Get(), size())
		return s.Of(s.Width(m.Icon), s.Height(m.Icon), s.NoShrink(true))
	}
	leading := func() (look, s.Attr) {
		it := get()
		tk := t.Get()
		color := optionLeadingColor(tk, lit())
		if it.Color != ColorDefault && it.Color != Neutral {
			color = tk.color(it.Color)
		}
		return look{base: part{Foreground: Set(color)}}, metric()
	}
	ui.Show(func() bool { it := get(); return it.Loading || it.Icon != nil }, func() {
		ui.DynamicOn(func() iconPart {
			it := get()
			p := iconPart{icon: it.Icon}
			if it.Loading {
				p.icon = opts().LoadingIcon
				if p.icon == nil {
					p.icon = lucide.LoaderCircle()
				}
				p.spin = true
				if tk := t.Get(); tk.fades() {
					p.period = max(tk.Motion.Spin, 0)
				}
			}
			return p
		}, func(p iconPart) { buttonIcon(p).Style(partStyle(t, id, Leading, slots, leading)) })
	}, func() {
		ui.Show(func() bool { return get().Avatar != nil }, func() {
			avatarOptions := func() AvatarOptions {
				if a := get().Avatar; a != nil {
					return *a
				}
				return AvatarOptions{}
			}
			avatar(t, avatarOptions, func() (float32, bool) { return optionRecipe(t.Get(), size()).Icon, avatarOptions().Size == SizeDefault }, true, partAttrs(t, id, Leading, slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) }))
		})
	})
	ui.Column().Style(partStyle(t, id, Body, slots, func() (look, s.Attr) { return look{}, s.Of(s.Grow(1), s.MinWidth(0)) })).Children(func() {
		ui.Show(func() bool { return get().Build != nil }, func() { ui.Untrack(get).Build(t) }, func() {
			ui.Text(func() string { return get().Label }).Style(partStyle(t, id, Label, slots, func() (look, s.Attr) { return look{}, s.Of(s.SingleLine(true), s.MinWidth(0)) }))
			ui.Show(func() bool { return get().Description != "" }, func() {
				ui.Text(func() string { return get().Description }).Style(partStyle(t, id, Description, slots, func() (look, s.Attr) {
					return look{base: part{Foreground: Set(t.Get().Muted)}}, s.Of(s.SingleLine(true), s.MinWidth(0))
				}))
			})
		})
	})
	ui.Show(func() bool {
		it := get()
		return len(it.Children) > 0 || it.Shortcut != "" || valueOr(it.Checked, false)
	}, func() {
		ui.Row().Style(partStyle(t, id, Trailing, slots, func() (look, s.Attr) {
			return look{base: part{Gap: Set(t.Get().spacing(6))}}, s.Of(s.NoShrink(true), s.Align(s.Center))
		})).Children(func() {
			ui.Show(func() bool { return len(get().Children) > 0 }, func() {
				ui.DynamicOn(func() bool { return l.direction() == ui.RightToLeft }, func(rtl bool) {
					icon := lucide.ChevronRight()
					if rtl {
						icon = lucide.ChevronLeft()
					}
					ui.Icon(icon).Style(s.Dynamic(metric))
				})
			}, func() {
				ui.Show(func() bool { return get().Shortcut != "" }, func() { Kbd(t, func() []string { return shortcutKeys(get().Shortcut) }, KbdOptions{Size: SM}) })
			})
			ui.Show(func() bool { return valueOr(get().Checked, false) }, func() {
				ui.DynamicOn(func() *ui.SVG {
					icon := opts().CheckedIcon
					if icon == nil {
						icon = lucide.Check()
					}
					return icon
				}, func(icon *ui.SVG) {
					ui.Icon(icon).Style(partStyle(t, id, Indicator, slots, func() (look, s.Attr) { return look{}, metric() }))
				})
			})
		})
	})
}
