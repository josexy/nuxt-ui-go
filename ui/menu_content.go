package nui

import (
	"runtime"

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

func (l *menuLevel) make(last bool) {
	t, opts, id := l.t, l.opts, l.id
	slots := func() Slots { return opts().Slots }
	size := func() Size {
		return configure(t.Get(), id, ComponentTheme{Size: MD}, ComponentTheme{Size: opts().Size}).Size
	}
	window := l.c.Size()
	limit := func() float32 { return max(0, min(valueOr(opts().MaxHeight, float32(320)), window.Get().Height-24)) }
	l.panel.Role(ui.RoleMenu).Label(func() string { return opts().Label }).Focusable().FocusRing(false).OnKey(l.key)
	l.panel.Style(partStyle(t, id, Panel, slots, func() (look, s.Attr) {
		tk := t.Get()
		p := popupStyle(tk)
		p.PaddingX, p.PaddingY, p.Gap = Set(tk.spacing(4)), Set(tk.spacing(4)), Set(float32(0))
		a := s.Of(s.Direction(s.Vertical), s.MinWidth(min(tk.spacing(128), max(0, window.Get().Width-24))), s.MaxWidth(max(0, window.Get().Width-24)), s.MaxHeight(limit()), s.Overflow(s.Clip), overlayMotion(tk, popupMotion))
		width := opts().Width
		if !width.Set {
			width = Set(l.width(tk, size()))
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
	rows := ui.NewMemoFunc(func() []MenuItem { return l.view.Get().items }, nil)
	list := ui.List(rows, func(it MenuItem) string { return it.ID }, func(it MenuItem, lr ui.ListRow) { l.row(it, lr.Element(), slots, size) })
	list.Role(ui.RoleNone).KeepFocus().OnKey(l.key)
	list.RowStyle(s.Of(s.Background(s.Transparent), s.Radius(0)))
	list.Style(partStyle(t, id, List, slots, func() (look, s.Attr) {
		tk := t.Get()
		m := optionRecipe(tk, size())
		height := float32(0)
		v := l.view.Get()
		for _, it := range v.items[:min(len(v.items), 64)] {
			h := m.Line + 2*m.Pad
			if it.Description != "" {
				h += m.Line
			}
			if it.Kind == MenuSeparator {
				h = 1 + tk.spacing(8)
			}
			if it.Build != nil {
				h = max(h, tk.spacing(48))
			}
			height += h
		}
		maxHeight := limit() - tk.spacing(8)
		if opts().Filter {
			maxHeight -= m.Line + 2*m.Pad + tk.spacing(8)
		}
		if len(v.items) > 64 {
			height = maxHeight
		}
		return look{}, s.Of(s.MinHeight(0), s.Height(max(0, min(height, maxHeight))))
	}))
	l.reveal = func(at int) { list.ScrollTo(at, 0) }
	ui.Watch(l.view.Get, func(v, _ *menuView) {
		if _, ok := v.enabled(l.active.Peek()); !ok {
			l.active.Set("")
			l.move(ui.KeyHome)
		}
		if _, ok := v.enabled(l.child.Peek()); !ok {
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
		o := ui.Untrack(opts)
		if o.Filter && (o.FilterInput == nil || !o.FilterInput.Disabled) {
			l.field.Focus()
		} else {
			l.panel.Focus()
		}
	})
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
				l.activate()
				if submitted != nil {
					submitted(text)
				}
			}
		}
		return in
	})
	l.field = input.Element
	input.Style(s.Width(s.Fill), partStyle(t, l.id, Editor, slots, func() (look, s.Attr) { return look{}, s.MarginBottom(t.Get().spacing(4)) }))
	input.OnTextKey(func(k ui.TextKey) bool {
		if input.Composing() || k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyUp, ui.KeyDown:
			l.move(k.Key)
			return true
		case ui.KeyEscape:
			if l.query.Peek() != "" {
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

func (l *menuLevel) row(it MenuItem, item ui.Element, allSlots func() Slots, size func() Size) {
	t, opts, id := l.t, l.opts, l.id
	slots := func() Slots { return mergeSlots(allSlots(), it.Slots) }
	item.Role(ui.RoleNone)
	switch it.Kind {
	case MenuSeparator:
		ui.Box().Role(ui.RoleSeparator).Style(partStyle(t, id, SeparatorSlot, slots, func() (look, s.Attr) {
			return look{base: part{Background: Set(t.Get().Border)}}, s.Of(s.Height(1), s.Margin(t.Get().spacing(4), 0))
		}))
		return
	case MenuLabel:
		ui.Text(it.Label).Style(partStyle(t, id, Header, slots, func() (look, s.Attr) { return look{base: optionHeading(t.Get(), size())}, s.SingleLine(true) }))
		return
	}
	lit := func() bool { return l.lit.Is(it.ID) && !it.Disabled }
	role := ui.RoleMenuItem
	if it.Checked.Set {
		role = ui.RoleMenuItemCheckBox
		if it.Radio {
			role = ui.RoleMenuItemRadio
		}
	}
	item.Role(role).Label(it.Label).Description(it.Description).Disabled(it.Disabled).KeepFocus().Checked(valueOr(it.Checked, false))
	item.OnClick(func() {
		if it.Disabled || ui.Untrack(opts).Disabled {
			return
		}
		l.highlight(it.ID)
		l.activate()
	})
	item.OnPointerMove(func(float32, float32) {
		if it.Disabled || ui.Untrack(opts).Disabled {
			return
		}
		l.highlight(it.ID)
		if len(it.Children) > 0 {
			l.child.Set(it.ID)
		} else {
			l.child.Set("")
		}
	})
	ui.Watch(lit, func(on, _ bool) {
		if on {
			l.panel.ActiveDescendant(item)
			l.field.ActiveDescendant(item)
		}
	})
	row := ui.Row().Style(partStyle(t, id, Item, slots, func() (look, s.Attr) {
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
	row.Children(func() { l.content(it, slots, size, lit) })
	if len(it.Children) > 0 {
		childSource := ui.Untrack(l.source).children[it.ID]
		open := ui.NewSignal(false)
		ui.Watch(func() bool { return l.child.Get() == it.ID }, func(on, _ bool) { open.Set(on) })
		ui.Watch(open.Get, func(on, was bool) {
			if !on && was && l.child.Peek() == it.ID {
				l.child.Set("")
			}
		})
		ui.Show(open, func() {
			childOpts := func() MenuOptions { return submenuOptions(opts(), it) }
			o := ui.Untrack(childOpts)
			place := menuPlacement(t.Peek(), o, true)
			if !o.Placement.Set && ui.Untrack(l.c.Direction) == ui.RightToLeft {
				place.Side = ui.SideLeft
			}
			ui.PopoverBase(item, open, func(panel ui.Element) {
				level := newMenuLevel(t, id, panel, func() *menuLevelSource { return childSource }, childOpts, func() { open.Set(false) }, l.closeAll)
				l.submenu = level
				ui.OnCleanup(func() {
					if l.submenu == level {
						l.submenu = nil
					}
				})
				level.make(false)
			}, place)
		})
	}
}

// Native virtual lists take a viewport width. Size the common descriptor
// content from a bounded prefix and the keyboard target, never every item.
// Custom content can provide an explicit Width or Panel slot.
func (l *menuLevel) width(t Tokens, size Size) float32 {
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
	for _, it := range v.items[:min(len(v.items), 64)] {
		measure(it)
	}
	if at, ok := v.index[l.active.Get()]; ok && at >= 64 {
		measure(v.items[at])
	}
	if l.opts().Filter {
		width = max(width, t.spacing(200))
	}
	return width
}

func (l *menuLevel) content(it MenuItem, slots func() Slots, size func() Size, lit func() bool) {
	t, opts, id := l.t, l.opts, l.id
	metric := func() s.Attr {
		m := optionRecipe(t.Get(), size())
		return s.Of(s.Width(m.Icon), s.Height(m.Icon), s.NoShrink(true))
	}
	leading := func() (look, s.Attr) {
		tk := t.Get()
		color := optionLeadingColor(tk, lit())
		if it.Color != ColorDefault && it.Color != Neutral {
			color = tk.color(it.Color)
		}
		return look{base: part{Foreground: Set(color)}}, metric()
	}
	switch {
	case it.Loading || it.Icon != nil:
		ui.DynamicOn(func() iconPart {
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
	case it.Avatar != nil:
		avatar(t, func() AvatarOptions { return *it.Avatar }, func() (float32, bool) { return optionRecipe(t.Get(), size()).Icon, it.Avatar.Size == SizeDefault }, true, partAttrs(t, id, Leading, slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) }))
	}
	ui.Column().Style(partStyle(t, id, Body, slots, func() (look, s.Attr) { return look{}, s.Of(s.Grow(1), s.MinWidth(0)) })).Children(func() {
		if it.Build != nil {
			it.Build(t)
			return
		}
		ui.Text(it.Label).Style(partStyle(t, id, Label, slots, func() (look, s.Attr) { return look{}, s.Of(s.SingleLine(true), s.MinWidth(0)) }))
		if it.Description != "" {
			ui.Text(it.Description).Style(partStyle(t, id, Description, slots, func() (look, s.Attr) {
				return look{base: part{Foreground: Set(t.Get().Muted)}}, s.Of(s.SingleLine(true), s.MinWidth(0))
			}))
		}
	})
	if len(it.Children) == 0 && it.Shortcut == "" && !valueOr(it.Checked, false) {
		return
	}
	ui.Row().Style(partStyle(t, id, Trailing, slots, func() (look, s.Attr) {
		return look{base: part{Gap: Set(t.Get().spacing(6))}}, s.Of(s.NoShrink(true), s.Align(s.Center))
	})).Children(func() {
		if len(it.Children) > 0 {
			ui.DynamicOn(func() bool { return l.c.Direction() == ui.RightToLeft }, func(rtl bool) {
				icon := lucide.ChevronRight()
				if rtl {
					icon = lucide.ChevronLeft()
				}
				ui.Icon(icon).Style(s.Dynamic(metric))
			})
		} else if it.Shortcut != "" {
			Kbd(t, shortcutKeys(it.Shortcut), KbdOptions{Size: SM})
		}
		if valueOr(it.Checked, false) {
			ui.DynamicOn(func() *ui.SVG {
				icon := opts().CheckedIcon
				if icon == nil {
					icon = lucide.Check()
				}
				return icon
			}, func(icon *ui.SVG) {
				ui.Icon(icon).Style(partStyle(t, id, Indicator, slots, func() (look, s.Attr) { return look{}, metric() }))
			})
		}
	})
}
