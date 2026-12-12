package nui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// fixedWidth holds a row of a horizontal listbox at the item width w
// gives; a nil w is a vertical listbox's row, which takes the list's.
func fixedWidth(w func() float32) s.Attr {
	if w == nil {
		return s.Of(s.MinWidth(0))
	}
	n := w()
	return s.Of(s.Width(n), s.MinWidth(n), s.MaxWidth(n), s.NoShrink(true))
}

// statusPadding is the room around a Listbox's empty and loading
// messages.
func statusPadding(tk Tokens, size Size) float32 {
	return tk.spacing([5]float32{12, 16, 24, 28, 32}[sizeIndex(size)])
}

// row makes a Listbox row: a group's heading, an item's heading or line,
// or an option. item is the row's element in a List, which is the list
// item assistive technology reads; without one, as in a horizontal
// listbox, the option's own row is.
func (l *listbox) row(r listboxRow, slots func() Slots, size func() Size, width func() float32, item ui.Element) {
	t := l.t
	if item.Valid() && (r.heading != "" || r.item.Kind != ListboxOption) {
		item.Role(ui.RoleNone)
	}
	heading := func(text string, slots func() Slots) {
		ui.Text(text).Style(partStyle(t, ComponentListbox, Label, slots, func() (look, s.Attr) {
			return look{base: optionHeading(t.Get(), size())}, s.Of(s.SingleLine(true), fixedWidth(width))
		}))
	}
	if r.heading != "" {
		heading(r.heading, slots)
		return
	}
	it := r.item
	if it.Options != nil && it.Options.Slots != nil {
		own, all := it.Options.Slots, slots
		slots = func() Slots { return mergeSlots(all(), own) }
	}
	switch it.Kind {
	case ListboxLabel:
		heading(it.Label, slots)
	case ListboxSeparator:
		ui.Column().Style(s.Dynamic(func() s.Attr {
			return s.Of(s.PaddingTop(t.Get().spacing(4)), s.PaddingBottom(t.Get().spacing(4)), fixedWidth(width))
		})).Children(func() {
			line := ui.Box().Role(ui.RoleSeparator).Style(s.Width(s.Fill), s.Height(1))
			styleLine(t, ComponentListbox, SeparatorSlot, line, slots, func() (part, lineMaterial) {
				return part{Background: Set(t.Get().Border)}, lineMaterial{hairline: true}
			})
		})
	default:
		l.option(it, slots, size, width, item, r.action)
	}
}

// option makes the row of an option: its leading icon, avatar or chip,
// its label and description (or Build's content), and a check while it
// is chosen. Its highlight and its check follow it alone.
func (l *listbox) option(it ListboxItem, slots func() Slots, size func() Size, width func() float32, item ui.Element, action bool) {
	t, opts, id := l.t, l.opts, it.ID
	lit := func() bool { return l.lit.Is(id) && !it.Disabled }
	m := func() optionMetrics { return optionRecipe(t.Get(), size()) }
	row := ui.Row()
	if !item.Valid() {
		item = row
	}
	// Checked tells assistive technology the row is chosen, as Selected
	// does, without Selected's accent fill: Nuxt shows it by its check.
	item.Role(ui.RoleListItem).Label(it.Label).Disabled(it.Disabled).
		Checked(func() bool { return l.sel.has(id) })
	if it.Description != "" {
		item.Description(it.Description)
	}
	row.Style(partStyle(t, ComponentListbox, Item, slots, func() (look, s.Attr) {
		tk := t.Get()
		a := s.Of(tk.fadeColors(), s.Align(s.Start), fixedWidth(width))
		if width != nil {
			a = s.Of(a, s.Height(s.Fill))
		}
		return look{base: optionItem(tk, m(), lit())}, a
	}))
	row.OnPointerMove(func(_, _ float32) {
		if valueOr(ui.Untrack(opts).HighlightOnHover, true) && !it.Disabled && l.enabled() {
			l.setHighlight(id)
		}
	})
	row.OnClick(func() {
		if it.Disabled || !l.enabled() {
			return
		}
		l.setHighlight(id)
		l.choose(id, ui.Untrack(opts).SelectionBehavior != SelectionReplace)
	})
	// The list and the search field tell assistive technology which row
	// is highlighted.
	ui.Watch(lit, func(on, _ bool) {
		if on {
			l.holder.ActiveDescendant(item)
			if l.field.Valid() {
				l.field.ActiveDescendant(item)
			}
		}
	})
	icon := func() s.Attr {
		return s.Of(s.Width(m().Icon), s.Height(m().Icon), s.NoShrink(true))
	}
	row.Children(func() {
		switch {
		case it.Icon != nil:
			ui.Icon(it.Icon).Style(partStyle(t, ComponentListbox, Leading, slots, func() (look, s.Attr) {
				return look{base: part{Foreground: Set(optionLeadingColor(t.Get(), lit()))}}, s.Of(icon(), s.AlignSelf(s.Start))
			}))
		case it.Avatar != nil:
			o := *it.Avatar
			avatar(t, func() AvatarOptions { return o }, func() (float32, bool) { return m().Icon, o.Size == SizeDefault }, true,
				partAttrs(t, ComponentListbox, Leading, slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) }))
		case it.Chip != nil:
			o := *it.Chip
			o.Inset = true
			ui.Box().Style(partStyle(t, ComponentListbox, Leading, slots, func() (look, s.Attr) {
				return look{}, s.Of(icon(), s.Justify(s.Center), s.Align(s.Center))
			})).Children(func() {
				Chip(t, func() ChipOptions {
					c := o
					if c.Size == SizeDefault {
						c.Size = [5]Size{SM, SM, MD, MD, LG}[sizeIndex(size())]
					}
					return c
				}, nil)
			})
		}
		ui.DynamicOn(func() bool { return !action && opts().Build != nil }, func(custom bool) {
			if !custom && it.Label == "" && it.Description == "" {
				ui.Box().Style(s.Grow(1))
				return
			}
			ui.Column().Style(partStyle(t, ComponentListbox, Body, slots, func() (look, s.Attr) {
				return look{}, s.Of(s.Grow(1), s.MinWidth(0))
			})).Children(func() {
				if custom {
					ui.Untrack(opts).Build(it)
					return
				}
				if it.Label != "" {
					ui.Text(it.Label).Style(partStyle(t, ComponentListbox, ItemLabelSlot, slots, func() (look, s.Attr) {
						return look{}, s.Of(s.SingleLine(true), s.MinWidth(0))
					}))
				}
				if it.Description != "" {
					ui.Text(it.Description).Style(partStyle(t, ComponentListbox, Description, slots, func() (look, s.Attr) {
						tk := t.Get()
						p := part{Foreground: Set(tk.Muted)}
						if size() == XL {
							p.FontSize, p.LineHeight = Set(tk.text(14)), Set(float32(20.0/14))
						}
						return look{base: p}, s.Of(s.SingleLine(true), s.MinWidth(0))
					}))
				}
			})
		})
		ui.Row().Style(partStyle(t, ComponentListbox, Trailing, slots, func() (look, s.Attr) {
			return look{base: part{Gap: Set(t.Get().spacing(6))}}, s.Of(s.Align(s.Center), s.NoShrink(true))
		})).Children(func() {
			ui.Show(func() bool { return l.sel.has(id) }, func() {
				ui.DynamicOn(func() *ui.SVG { return opts().SelectedIcon }, func(check *ui.SVG) {
					if check == nil {
						check = lucide.Check()
					}
					ui.Icon(check).Style(partStyle(t, ComponentListbox, Indicator, slots, func() (look, s.Attr) { return look{}, icon() }))
				})
			})
		})
	})
}

// loadingStatus is what shows in place of the rows while the listbox
// loads or a search is on its way: a turning icon, which a status names.
func (l *listbox) loadingStatus(slots func() Slots, size func() Size) {
	t, opts := l.t, l.opts
	ui.Column().Role(ui.RoleStatus).Label(message("loading")).Style(partStyle(t, ComponentListbox, LoadingSlot, slots, func() (look, s.Attr) {
		tk := t.Get()
		pad := statusPadding(tk, size())
		return look{base: part{Foreground: Set(tk.Muted)}}, s.Of(s.Width(s.Fill), s.Align(s.Center), s.NoShrink(true), s.PaddingTop(pad), s.PaddingBottom(pad))
	})).Children(func() {
		ui.DynamicOn(func() iconPart {
			tk := t.Get()
			p := iconPart{icon: opts().LoadingIcon, spin: true}
			if p.icon == nil {
				p.icon = lucide.LoaderCircle()
			}
			if tk.fades() {
				p.period = max(tk.Motion.Spin, 0)
			}
			return p
		}, func(p iconPart) {
			buttonIcon(p).Style(partStyle(t, ComponentListbox, LoadingIconSlot, slots, func() (look, s.Attr) {
				m := optionRecipe(t.Get(), size())
				return look{}, s.Of(s.Width(m.Icon), s.Height(m.Icon), s.NoShrink(true))
			}))
		})
	})
}

// emptyStatus says that nothing shows: no data, or nothing matching the
// query, unless EmptyText says otherwise. It is a status, kept while it
// shows, so a change of its text is read once and nothing else is.
func (l *listbox) emptyStatus(slots func() Slots, size func() Size) {
	t, opts := l.t, l.opts
	noData, noMatch := emptyMessage("noData", "noResults"), emptyMessage("noMatch", "noResults")
	statusText(func() string {
		o := opts()
		switch {
		case o.EmptyText != "":
			return o.EmptyText
		case l.query.Get() != "" && !o.IgnoreFilter:
			return noMatch()
		}
		return noData()
	}).Style(partStyle(t, ComponentListbox, EmptySlot, slots, func() (look, s.Attr) {
		tk := t.Get()
		m := optionRecipe(tk, size())
		pad := statusPadding(tk, size())
		return look{base: part{Foreground: Set(tk.Muted), FontSize: Set(m.Font), LineHeight: Set(m.Line / m.Font), PaddingX: Set(m.Pad), PaddingY: Set(pad)}}, s.Of(s.TextAlign(s.Center), s.NoShrink(true))
	}))
}
