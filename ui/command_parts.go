package nui

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

func commandModalSlots(t Theme, o CommandPaletteOptions) Slots {
	out := mergeSlots(nil, o.Modal.Slots)
	if out == nil {
		out = Slots{}
	}
	out[Panel] = s.Of(t.Get().components[ComponentCommandPalette].Slots[Root], out[Panel], o.Slots[Root])
	out[Body] = s.Of(s.Padding(0), out[Body])
	return out
}
func commandSlot(slot Slot) Slot {
	switch slot {
	case Root:
		return Panel
	case Leading:
		return ItemLeadingSlot
	case Trailing:
		return ItemTrailingSlot
	}
	return slot
}
func commandListSlots(in Slots) Slots {
	out := Slots{}
	for _, slot := range []Slot{Root, List, Item, Body, Leading, Trailing, Label, ItemLabelSlot, Description, Indicator, EmptySlot, LoadingSlot, LoadingIconSlot, SeparatorSlot} {
		out[slot] = in[commandSlot(slot)]
	}
	return out
}

type commandItemStyle struct {
	slots   Slots
	active  bool
	options *ListboxItemOptions
}

func (p *commandPalette) mount(t Theme) {
	p.startSearch()
	opts := p.opts
	slots := func() Slots { return opts().Slots }
	size := func() Size {
		return configure(t.Get(), ComponentCommandPalette, ComponentTheme{Size: MD}, ComponentTheme{Size: opts().Size}).Size
	}
	title := p.title
	selected := listboxSelection{value: p.selected, is: ui.NewSelector(p.selected)}
	// Publish the query with its rows. Typing can precede this publication
	// by several frames when a search is debounced or runs on a worker.
	resultQuery := ui.NewSignal("")
	items := ui.NewSignalFunc([]ListboxItem{}, slices.Equal)
	cache := map[string]commandItemStyle{}
	ui.Watch(p.shown.Get, func(v, _ *commandView) {
		next := make([]ListboxItem, 0, len(v.matches))
		nextCache := map[string]commandItemStyle{}
		group := ""
		path := p.path.Peek()
		if len(path) > 0 {
			group = path[len(path)-1].label
		}
		for _, match := range v.matches {
			a := match.action
			id := a.ID
			cached, ok := cache[id]
			if !ok || cached.active != a.Active || !maps.Equal(cached.slots, a.Slots) {
				decoration := commandListSlots(a.Slots)
				if a.Active {
					decoration[Item] = s.Of(t.Style(func(tk Tokens) s.Attr { return s.Of(s.Background(tk.Elevated), s.TextColor(tk.Highlighted)) }), decoration[Item])
				}
				cached = commandItemStyle{slots: a.Slots, active: a.Active, options: &ListboxItemOptions{OnSelect: func(e *ListboxEvent) { e.PreventDefault(); p.activate(id, false) }, Slots: decoration}}
			}
			nextCache[id] = cached
			it := ListboxItem{ID: id, Label: commandLabel(a), Description: a.Description, Group: cmp.Or(a.Group, group), Disabled: a.Disabled, Icon: a.Icon, Avatar: a.Avatar, Chip: a.Chip, Options: cached.options}
			if a.Loading {
				it.Icon, it.Avatar, it.Chip = nil, nil, nil
			}
			next = append(next, it)
		}
		cache = nextCache
		items.Set(next)
		if !v.pending {
			resultQuery.Set(v.query)
		}
	})
	resultsName := namedMessage("resultsNamed", title)
	listOptions := func() ListboxOptions {
		o := opts()
		all := commandListSlots(mergeSlots(t.Get().components[ComponentCommandPalette].Slots, o.Slots))
		all[Root] = s.Of(s.BorderWidth(0), s.Background(s.Transparent), all[Root])
		return ListboxOptions{Label: resultsName(), Size: size(), Disabled: o.Disabled || p.t.disabledIn(), IgnoreFilter: true, Loop: o.Loop, HighlightOnHover: o.HighlightOnHover, SelectedIcon: o.SelectedIcon, OnHighlight: o.OnHighlight, Slots: all, Build: func(it ListboxItem) { p.row(t, it.ID, size) }}
	}
	l := newListbox(t, selected, listboxItems(items), listOptions, listOptions)
	l.query = resultQuery
	l.embedded = true
	p.list = l
	root := ui.Column().Disabled(func() bool { return opts().Disabled || p.t.disabledIn() }).Style(s.MinWidth(0), s.Width(s.Fill))
	root.Children(func() {
		p.editor(t, size)
		ui.Column().Style(partStyle(t, ComponentCommandPalette, Panel, slots, func() (look, s.Attr) { return look{}, s.Of(s.MinWidth(0), s.MaxHeight(280), s.MinHeight(0)) })).Children(func() {
			searching := message("searching")
			waiting := announceShown(func() bool { return p.desired.Get().pending }, searching)
			ui.Show(waiting, func() { statusText(searching).Style(hiddenStatus, s.Opacity(0)).IgnoreInput(true) })
			failure := func() string { return p.desired.Get().err }
			failed := announceShown(func() bool { return failure() != "" }, failure)
			ui.Show(failed, func() {
				statusText(failure).Style(t.Style(func(tk Tokens) s.Attr { return s.Of(s.TextColor(tk.Error), s.Padding(12)) }))
			})
			ui.Show(func() bool {
				v := p.shown.Get()
				return !p.desired.Get().pending && (v.source != nil || v.external != nil) && len(v.matches) == 0 && failure() == ""
			}, func() {
				ui.DynamicOn(func() bool { return opts().BuildEmpty != nil }, func(custom bool) {
					if custom {
						ui.Column().Role(ui.RoleStatus).Style(partStyle(t, ComponentCommandPalette, EmptySlot, slots, func() (look, s.Attr) {
							return look{base: part{Foreground: Set(t.Get().Muted), PaddingX: Set(float32(24)), PaddingY: Set(float32(24))}}, s.MinWidth(0)
						})).Children(func() { ui.Untrack(opts).BuildEmpty(t, func() string { return p.shown.Get().query }) })
					} else {
						empty := emptyMessage("noData", "noResults")
						noMatch := emptyMessage("noMatch", "noResults")
						statusText(func() string {
							if text := opts().EmptyText; text != "" {
								return text
							}
							if strings.TrimSpace(p.shown.Get().query) != "" {
								return noMatch()
							}
							return empty()
						}).Style(partStyle(t, ComponentCommandPalette, EmptySlot, slots, func() (look, s.Attr) {
							return look{base: part{Foreground: Set(t.Get().Muted), PaddingX: Set(float32(24)), PaddingY: Set(float32(24))}}, s.MinWidth(0)
						}))
					}
				})
			})
			holder := l.verticalList(func() Slots { return listOptions().Slots }, size)
			focusOnKeys(holder, ui.KeyEscape).Role(ui.RoleList).Label(func() string { return listOptions().Label }).Focusable().FocusRing(false).OnKey(func(k ui.KeyEvent) bool { return l.key(k, false) }).OnShortcut(0, ui.KeyEnter, l.chooseHighlighted)
		})
	})
	l.follow()
	ui.Watch(func() bool { return p.open.Get() && valueOr(opts().Autofocus, true) && !opts().Disabled }, func(on, _ bool) {
		if on {
			p.focus()
		}
	})
	ui.OnCleanup(func() { p.input = nil; p.list = nil; p.desired = nil; p.shown = nil })
}
func (p *commandPalette) editor(t Theme, size func() Size) {
	opts := p.opts
	l := p.list
	direction := *ui.Current()
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8))
	row.Children(func() {
		ui.Show(func() bool { return len(p.path.Get()) > 0 && valueOr(opts().Back, true) }, func() {
			Button(t, message("back"), func() ButtonOptions {
				o := opts()
				b := ButtonOptions{}
				if o.BackOptions != nil {
					b = *o.BackOptions
				}
				if b.Color == ColorDefault {
					b.Color = Neutral
				}
				if b.Size == SizeDefault {
					b.Size = size()
				}
				if b.Variant == VariantDefault {
					b.Variant = LinkVariant
				}
				if b.Leading == nil {
					b.Leading = o.BackIcon
					if b.Leading == nil {
						b.Leading = lucide.ArrowLeft()
						if direction.Direction() == ui.RightToLeft {
							b.Leading = lucide.ArrowRight()
						}
					}
				}
				b.Slots = mergeSlots(Slots{Root: s.Of(t.Get().components[ComponentCommandPalette].Slots[BackSlot], o.Slots[BackSlot])}, b.Slots)
				return b
			}).OnClick(p.back)
		})
		search := ui.NewMemo(func() bool { return valueOr(opts().SearchInput, true) })
		// Hand off focus before Show removes the editor, only while this palette stays open.
		ui.Watch(search.Get, func(on, was bool) {
			if was && !on && p.list == l && p.open.Peek() && l.field.Focused() {
				l.holder.Focus()
			}
		})
		ui.Show(search, func() {
			searchName := namedMessage("searchNamed", p.title)
			placeholder := message("searchActions")
			input := Input(t, p.query, func() InputOptions {
				o := opts()
				in := InputOptions{}
				if o.SearchInputOptions != nil {
					in = *o.SearchInputOptions
				}
				if in.Label == "" {
					in.Label = searchName()
				}
				if in.Placeholder == "" {
					in.Placeholder = o.Placeholder
					path := p.path.Get()
					if len(path) > 0 && path[len(path)-1].placeholder != "" {
						in.Placeholder = path[len(path)-1].placeholder
					}
					if in.Placeholder == "" {
						in.Placeholder = placeholder()
					}
				}
				if in.Size == SizeDefault {
					in.Size = size()
				}
				if in.Variant == VariantDefault {
					in.Variant = None
				}
				if in.Leading == nil && in.Avatar == nil && valueOr(o.ShowIcon, true) {
					in.Leading = cmp.Or(o.Icon, lucide.Search())
				}
				in.Loading = in.Loading || o.Loading
				if in.LoadingIcon == nil {
					in.LoadingIcon = o.LoadingIcon
				}
				tk := t.Get()
				m := optionRecipe(tk, in.Size)
				in.Slots = mergeSlots(Slots{Root: s.Of(s.Grow(1), s.MinWidth(0), s.Height(max(tk.spacing([5]float32{40, 44, 48, 52, 56}[sizeIndex(in.Size)]), m.Line+2*m.Pad)), tk.components[ComponentCommandPalette].Slots[Editor], o.Slots[Editor])}, in.Slots)
				changed, submitted := in.OnChange, in.OnSubmit
				in.OnChange = func(v string) {
					l.typing = Set(v)
					if changed != nil {
						changed(v)
					}
					if fn := ui.Untrack(opts).OnSearchTermChange; fn != nil {
						fn(v)
					}
				}
				in.OnSubmit = func(v string) {
					showKeyboardFocus(l.field)
					q := p.query.Peek()
					if submitted != nil {
						submitted(v)
					}
					if p.query.Peek() == q {
						p.activate(l.highlight.Peek(), false)
					}
				}
				return in
			})
			p.input = input
			l.field = input.Element
			input.OnTextKey(func(k ui.TextKey) bool {
				if input.Composing() || k.Mods != 0 || p.disabled() {
					return false
				}
				switch k.Key {
				case ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd:
					return l.key(ui.KeyEvent{Key: k.Key}, false)
				case ui.KeyBackspace:
					if k.Text() == "" && len(p.path.Peek()) > 0 {
						p.back()
						return true
					}
				}
				return false
			})
			ui.OnCleanup(func() {
				p.input = nil
				l.field = ui.Element{}
			})
		})
	})
}
func (p *commandPalette) row(t Theme, id string, size func() Size) {
	match := func() commandMatch { return p.shown.Get().byID[id] }
	slots := func() Slots { return mergeSlots(p.opts().Slots, match().action.Slots) }
	m := func() optionMetrics { return optionRecipe(t.Get(), size()) }
	ui.Row().Style(s.MinWidth(0), s.Align(s.Start), s.Dynamic(func() s.Attr { return s.Gap(m().Gap) })).Children(func() {
		ui.Show(func() bool { return match().action.Loading }, func() {
			ui.DynamicOn(func() iconPart {
				tk := t.Get()
				o := p.opts()
				part := iconPart{icon: cmp.Or(o.LoadingIcon, lucide.LoaderCircle()), spin: true}
				if tk.fades() {
					part.period = tk.Motion.Spin
				}
				return part
			}, func(icon iconPart) {
				buttonIcon(icon).Style(partStyle(t, ComponentCommandPalette, ItemLeadingSlot, slots, func() (look, s.Attr) {
					return look{base: part{Foreground: Set(t.Get().Muted)}}, s.Of(s.Width(m().Icon), s.Height(m().Icon), s.NoShrink(true))
				}))
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.MinWidth(0), s.Dynamic(func() s.Attr { return s.Gap(t.Get().spacing(4)) })).Children(func() {
				ui.Show(func() bool { return match().action.Prefix != "" }, func() {
					commandText(t, ItemLabelPrefixSlot, slots, func() (string, []int) { return match().action.Prefix, nil })
				})
				commandText(t, ItemLabelSlot, slots, func() (string, []int) { v := match(); return v.action.Label, v.marks.label })
				ui.Show(func() bool { return match().action.Suffix != "" }, func() {
					commandText(t, ItemLabelSuffixSlot, slots, func() (string, []int) { v := match(); return v.action.Suffix, v.marks.suffix })
				})
			})
			ui.Show(func() bool { return match().action.Description != "" }, func() {
				commandText(t, Description, slots, func() (string, []int) { v := match(); return v.action.Description, v.marks.description })
			})
		})
		ui.Row().Style(partStyle(t, ComponentCommandPalette, ItemTrailingSlot, slots, func() (look, s.Attr) {
			return look{base: part{Gap: Set(t.Get().spacing(4))}}, s.Of(s.Align(s.Center), s.NoShrink(true))
		})).Children(func() {
			ui.Show(func() bool { return len(match().action.Children) > 0 }, func() {
				direction := *ui.Current()
				ui.DynamicOn(func() *ui.SVG {
					if icon := p.opts().ChildrenIcon; icon != nil {
						return icon
					}
					if direction.Direction() == ui.RightToLeft {
						return lucide.ChevronLeft()
					}
					return lucide.ChevronRight()
				}, func(icon *ui.SVG) {
					ui.Icon(icon).Style(s.Dynamic(func() s.Attr { return s.Of(s.Width(m().Icon), s.Height(m().Icon)) }))
				})
			}, func() {
				keys := func() []string {
					a := match().action
					if len(a.Kbds) > 0 {
						return a.Kbds
					}
					if a.Shortcut != "" {
						return []string{a.Shortcut}
					}
					return nil
				}
				ui.Show(func() bool { return len(keys()) > 0 }, func() {
					Kbd(t, keys, func() KbdOptions {
						o := KbdOptions{Size: MD}
						if size() <= SM {
							o.Size = SM
						}
						return o
					})
				})
			})
		})
	})
}
func commandText(t Theme, slot Slot, slots func() Slots, value func() (string, []int)) {
	ui.RichText(func() {
		ui.Spans(func() []ui.Span {
			text, marks := value()
			runes := []rune(text)
			spans := []ui.Span{}
			at := 0
			tk := t.Get()
			marked := func(i int) bool {
				for at < len(marks) && marks[at] < i {
					at++
				}
				return at < len(marks) && marks[at] == i
			}
			for start := 0; start < len(runes); {
				on := marked(start)
				end := start + 1
				for end < len(runes) && marked(end) == on {
					end++
				}
				span := ui.Span{Text: string(runes[start:end])}
				if on {
					span.Style = s.Of(s.TextColor(tk.Primary), s.Background(tk.Primary.Alpha(.15)), s.Radius(2))
				}
				spans = append(spans, span)
				start = end
			}
			return spans
		})
	}).Style(partStyle(t, ComponentCommandPalette, slot, slots, func() (look, s.Attr) {
		tk := t.Get()
		color := tk.Highlighted
		switch slot {
		case Description:
			color = tk.Muted
		case ItemLabelSuffixSlot:
			color = tk.Dimmed
		case ItemLabelPrefixSlot:
			color = tk.Text
		}
		return look{base: part{Foreground: Set(color)}}, s.Of(s.SingleLine(true), s.MinWidth(0))
	}))
}
