package nui

import (
	"cmp"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

func (n *navigation) render(ids func() []string, mode func() navigationMode, popupRoot string, after func()) {
	keys := ui.NewMemoFunc(ids, slices.Equal)
	ui.For(keys.Get, func(id string) string { return id }, func(id string) {
		record := func() navigationRecord { return n.source.Get().byID[id] }
		item := func() NavigationItem { return record().item }
		slots := func() Slots { return mergeSlots(n.opts().Slots, item().Slots) }
		heading := func(text func() string) {
			ui.Text(text).Style(partStyle(n.t, ComponentNavigationMenu, Label, slots, func() (look, s.Attr) {
				tk := n.t.Get()
				return look{base: part{Foreground: Set(tk.Highlighted), FontSize: Set(tk.text(12)), Weight: Set(600), PaddingX: Set(tk.spacing(10)), PaddingY: Set(tk.spacing(6))}}, s.MinWidth(0)
			}))
		}
		ui.Show(func() bool { m := mode(); return m.vertical && !m.compact && record().group != "" }, func() { heading(func() string { return record().group }) })
		ui.Column().Style(partStyle(n.t, ComponentNavigationMenu, Body, slots, func() (look, s.Attr) { return look{}, s.MinWidth(0) })).Children(func() {
			ui.Show(func() bool { m := mode(); return item().LabelOnly && !m.compact }, func() { heading(func() string { return item().Label }) })
			ui.Show(func() bool { return !item().LabelOnly }, func() {
				ui.DynamicOn(func() bool { return len(record().children) > 0 }, func(parent bool) {
					row := &navigationRow{popup: ui.NewSignal(false)}
					open := func() bool {
						m := mode()
						if !m.vertical || m.compact && valueOr(item().Popover, valueOr(n.opts().Popover, true)) {
							return row.popup.Get()
						}
						return n.expanded.Has(id)
					}
					b := n.button(id, item, mode, open, slots)
					row.element = b
					n.rows[id] = row
					ui.OnCleanup(func() {
						if n.rows[id] == row {
							delete(n.rows, id)
						}
					})
					if parent {
						b.Expanded(open)
					}
					var enterPopup func()
					var menuKeys *menuTrigger
					// Compact popups move focus between separate native layers.
					// Keep the input source through both opening and focus return.
					b.OnPointer(func(ev ui.PointerEvent) {
						if ev.Kind == ui.PointerPress && ev.Button == 0 {
							n.pointer = true
						}
					}).OnFocus(func(focused bool) {
						if !focused {
							b.FocusRing(true)
						}
					})
					b.OnKey(func(k ui.KeyEvent) bool {
						n.pointer = false
						b.FocusRing(true)
						if k.Mods == 0 && (k.Key == ui.KeyRight || k.Key == ui.KeyLeft) {
							showKeyboardFocus(b)
						}
						if menuKeys != nil && menuKeys.key(k) {
							return true
						}
						m := ui.Untrack(mode)
						if !m.vertical {
							return n.horizontalKey(id, k)
						}
						if k.Mods != 0 || !n.enabled(id) {
							return false
						}
						back, forward := ui.KeyLeft, ui.KeyRight
						if n.direction.Peek() == ui.RightToLeft {
							back, forward = forward, back
						}
						r := n.source.Peek().byID[id]
						if k.Key == forward && parent {
							if enterPopup != nil {
								enterPopup()
								return true
							}
							if !n.expanded.PeekHas(id) {
								n.toggle(id)
							} else {
								for _, key := range r.children {
									if n.enabled(key) {
										if child := n.rows[key]; child != nil {
											child.element.Focus()
											break
										}
									}
								}
							}
							return true
						}
						if k.Key == back {
							if parent && n.expanded.PeekHas(id) {
								n.toggle(id)
								return true
							}
							if r.parent != "" {
								if r.parent == popupRoot && after != nil {
									after()
								} else if prev := n.rows[r.parent]; prev != nil {
									prev.element.Focus()
								}
								return true
							}
						}
						return false
					})
					// Native help owns timing and positioning. Suppress it beside a compact
					// child popup, which already carries the parent's label.
					tooltipShown := func() bool {
						m := mode()
						it, o := item(), n.opts()
						return valueOr(it.Tooltip, m.compact && valueOr(o.Tooltip, true)) && (m.compact || !m.vertical) && (!parent || !m.compact || !valueOr(it.Popover, valueOr(o.Popover, true)))
					}
					Tooltip(n.t, b, func() string { return item().Label }, func() TooltipOptions {
						o := TooltipOptions{}
						if n.opts().TooltipOptions != nil {
							o = *n.opts().TooltipOptions
						}
						if item().TooltipOptions != nil {
							o = *item().TooltipOptions
						}
						o.Disabled = o.Disabled || !tooltipShown() || item().Disabled || n.opts().Disabled || n.t.disabledIn()
						return o
					})
					if !parent {
						b.OnClick(func() {
							if n.choose(id) && after != nil && !n.closed {
								after()
							}
						})
						return
					}
					kind := ui.NewMemo(func() int {
						m := mode()
						if !m.vertical {
							return 1
						}
						if m.compact && valueOr(item().Popover, valueOr(n.opts().Popover, true)) {
							return 2
						}
						return 3
					})
					var panel ui.Element
					panelMounted := false
					ui.Watch(kind.Get, func(next, old int) {
						if next != old && panelMounted && panel.FocusWithin() {
							b.Focus()
						}
						if next != old {
							row.popup.Set(false)
						}
					})
					ui.DynamicOn(kind.Get, func(kind int) {
						enterPopup = nil
						menuKeys = nil
						b.Role(ui.RoleButton)
						b.OnClick(nil)
						b.OnPointerMove(nil)
						switch kind {
						case 1:
							menuItems := ui.NewMemoFunc(func() []MenuItem { return n.menuItems(record().children, func() { menuKeys.dismiss() }, after) }, nil)
							menuKeys = menu(n.t, b, row.popup, menuItems.Get, func() MenuOptions {
								return MenuOptions{Label: item().Label, Disabled: item().Disabled || n.opts().Disabled || n.t.disabledIn(), Slots: n.menuSlots(slots())}
							}, false)
							b.Role(ui.RoleMenuButton).OnClick(menuKeys.click)
						case 2:
							pinned := ui.NewSignal(false)
							// Restoring focus while entering compact mode must not
							// immediately reopen the children as a hover popup.
							suppressed := ui.NewSignal(ui.Untrack(b.Focused))
							ui.Watch(row.popup.Get, func(on, was bool) {
								if !on && was {
									pinned.Set(false)
									suppressed.Set(true)
								}
							})
							ui.Watch(b.Focused, func(on, _ bool) {
								if !on {
									suppressed.Set(false)
								}
							})
							b.OnPointerMove(func(_, _ float32) {
								if !row.popup.Peek() {
									suppressed.Set(false)
								}
							})
							closePopup := func() {
								if n.closed {
									return
								}
								row.popup.Set(false)
								pinned.Set(false)
								suppressed.Set(true)
								b.FocusRing(!n.pointer).Focus()
								if after != nil {
									after()
								}
							}
							enterPopup = func() {
								if n.enabled(id) {
									pinned.Set(true)
									row.popup.Set(true)
								}
							}
							b.OnClick(func() {
								if row.popup.Peek() && pinned.Peek() {
									closePopup()
								} else {
									enterPopup()
								}
							})
							popover(n.t, b, row.popup, func() PopoverOptions {
								it, o := item(), n.opts()
								place := RightStart
								if n.direction.Get() == ui.RightToLeft {
									place = LeftStart
								}
								po := PopoverOptions{Label: it.Label, Placement: place, Mode: PopoverHover, CloseDelay: 150 * time.Millisecond, Width: Set(float32(224))}
								if o.PopoverOptions != nil {
									po = *o.PopoverOptions
								}
								if it.PopoverOptions != nil {
									po = *it.PopoverOptions
								}
								if po.Label == "" {
									po.Label = it.Label
								}
								if o.PopupPlacement.Set {
									po.Placement = o.PopupPlacement.Value
								}
								if pinned.Get() {
									po.Mode = PopoverClick
								}
								po.Disabled = po.Disabled || it.Disabled || o.Disabled || n.t.disabledIn()
								po.Slots = mergeSlots(po.Slots, Slots{Panel: s.Of(n.t.Get().components[ComponentNavigationMenu].Slots[Panel], slots()[Panel])})
								return po
							}, func() {
								panel = ui.Column().FocusGroup(ui.Vertical).Style(s.MinWidth(0))
								mountedPanel := panel
								panelMounted = true
								ui.OnCleanup(func() {
									if panel == mountedPanel {
										panelMounted = false
									}
								})
								panel.Children(func() {
									heading(func() string { return item().Label })
									n.render(func() []string { return record().children }, func() navigationMode { return navigationMode{vertical: true} }, id, closePopup)
									ui.Watch(pinned.Get, func(on, _ bool) {
										if on {
											for _, key := range n.source.Peek().byID[id].children {
												if n.enabled(key) {
													if child := n.rows[key]; child != nil {
														child.element.FocusRing(!n.pointer).Focus()
														break
													}
												}
											}
										}
									})
								})
							}, func() { pinned.Set(false); suppressed.Set(true) }, func() bool { return !suppressed.Get() })
						case 3:
							b.OnClick(func() { n.toggle(id) })
							visible := ui.NewMemo(func() bool { return n.expanded.Has(id) })
							ui.Watch(visible.Get, func(on, was bool) {
								if !on && was && panelMounted && panel.FocusWithin() {
									b.Focus()
								}
							})
							ui.Show(visible.Get, func() {
								panel = ui.Column().Style(partStyle(n.t, ComponentNavigationMenu, List, slots, func() (look, s.Attr) {
									tk := n.t.Get()
									border := s.BorderWidth(0, 0, 0, 1)
									if n.direction.Get() == ui.RightToLeft {
										border = s.BorderWidth(0, 1, 0, 0)
									}
									return look{base: part{Gap: Set(tk.spacing(4))}}, s.Of(s.MinWidth(0), s.NoShrink(true), s.MarginStart(tk.spacing(20)), s.PaddingStart(tk.spacing(6)), border, s.BorderColor(tk.Border), disclosureMotion(tk))
								}))
								mountedPanel := panel
								panelMounted = true
								ui.OnCleanup(func() {
									if panel == mountedPanel {
										panelMounted = false
									}
								})
								panel.Children(func() { n.render(func() []string { return record().children }, mode, popupRoot, after) })
							})
						}
					})
				})
			})
		})
	})
}
func (n *navigation) button(id string, item func() NavigationItem, mode func() navigationMode, open func() bool, slots func() Slots) ui.Element {
	t := n.t
	active := func() bool { return n.marked.Get().ids[id] }
	b := actionBase().Label(func() string { return item().Label }).Description(func() string { return item().Description }).Disabled(func() bool { return item().Disabled }).AccessSelected(active).FocusRing(true)
	b.Style(partStyle(t, ComponentNavigationMenu, Item, slots, func() (look, s.Attr) {
		tk, o, v, m := t.Get(), n.opts(), n.config.Get(), mode()
		fg, bg := tk.Muted, s.Transparent
		if active() {
			fg = tk.color(v.Color)
			if v.Color == Neutral {
				fg = tk.Highlighted
			}
			if v.Variant == Soft && !o.Highlight {
				bg = tk.Elevated
			}
		} else if open() {
			fg = tk.Highlighted
			if v.Variant == Soft {
				bg = tk.Elevated.Alpha(.5)
			}
		}
		hover := part{}
		if !active() {
			hover.Foreground = Set(tk.Highlighted)
		}
		if v.Variant == Soft && (!active() || o.Highlight) {
			hover.Background = Set(tk.Elevated.Alpha(.5))
		}
		pad := tk.spacing(10)
		if m.compact {
			pad = tk.spacing(6)
		}
		attrs := s.Of(s.MinWidth(0), s.Align(s.Center))
		if m.vertical {
			attrs = s.Of(attrs, s.Width(s.Fill), s.Justify(s.Start))
		}
		if m.compact {
			attrs = s.Of(attrs, s.Justify(s.Center))
		}
		if v.Variant == Soft {
			attrs = s.Of(attrs, tk.fadeColors())
		}
		return look{base: part{Font: Set(tk.Font), FontSize: Set(tk.text(14)), LineHeight: Set(float32(20.0 / 14)), Weight: Set(500), PaddingX: Set(pad), PaddingY: Set(tk.spacing(6)), Gap: Set(tk.spacing(6)), Foreground: Set(fg), Background: Set(bg), Radius: Set(tk.radius(6))}, layers: []layer{{attr: s.Hover}, {attr: s.Pressed}}, states: []part{hover, hover}}, attrs
	}))
	b.Children(func() {
		leading := func() {
			navigationLeading(t, ComponentNavigationMenu, ItemLeadingSlot, slots, func() *ui.SVG {
				if item().Avatar != nil {
					return nil
				}
				return item().Icon
			}, func() *AvatarOptions { return item().Avatar }, func() float32 { return t.Get().text(20) })
		}
		ui.DynamicOn(func() bool { it := item(); return it.Avatar == nil && it.Icon != nil && it.Chip != nil }, func(chip bool) {
			if chip {
				Chip(t, func() ChipOptions {
					o := *item().Chip
					if o.Size == SizeDefault {
						o.Size = SM
					}
					return o
				}, leading)
			} else {
				leading()
			}
		})
		ui.Show(func() bool { it := item(); return !mode().compact || it.Icon == nil && it.Avatar == nil }, func() {
			ui.Text(func() string { return item().Label }).Style(partStyle(t, ComponentNavigationMenu, ItemLabelSlot, slots, func() (look, s.Attr) { return look{}, s.Of(s.SingleLine(true), s.MinWidth(0)) }))
		})
		ui.Show(func() bool {
			it := item()
			return !mode().compact && (it.Badge != "" || it.BadgeOptions != nil || len(it.Children) > 0 || it.TrailingIcon != nil)
		}, func() {
			ui.Row().Style(partStyle(t, ComponentNavigationMenu, ItemTrailingSlot, slots, func() (look, s.Attr) {
				return look{base: part{Gap: Set(t.Get().spacing(6))}}, s.Of(s.MarginStart(s.AutoMargin), s.NoShrink(true), s.Align(s.Center))
			})).Children(func() {
				ui.Show(func() bool { return item().Badge != "" || item().BadgeOptions != nil }, func() {
					Badge(t, func() string { return item().Badge }, func() BadgeOptions {
						o := BadgeOptions{}
						if item().BadgeOptions != nil {
							o = *item().BadgeOptions
						}
						if o.Color == ColorDefault {
							o.Color = Neutral
						}
						if o.Size == SizeDefault {
							o.Size = SM
						}
						if o.Variant == VariantDefault {
							o.Variant = Outline
						}
						return o
					})
				})
				ui.DynamicOn(func() *ui.SVG {
					it := item()
					if it.TrailingIcon != nil {
						return it.TrailingIcon
					}
					if len(it.Children) > 0 {
						return cmp.Or(n.opts().TrailingIcon, lucide.ChevronDown())
					}
					return nil
				}, func(icon *ui.SVG) {
					if icon != nil {
						ui.Icon(icon).Style(s.Dynamic(func() s.Attr {
							tk := t.Get()
							angle := float32(0)
							if len(item().Children) > 0 && open() {
								angle = 180
							}
							motion := ui.Animate(nil)
							if tk.moves() && tk.Motion.Transition > 0 {
								d := tk.Motion.Transition
								motion = ui.Animate(cachedTransition(transitionKey{d, transitionPose}))
							}
							return s.Of(s.Width(tk.text(20)), s.Height(tk.text(20)), s.Rotate(angle), motion)
						}))
					}
				})
			})
		})
		ui.Show(func() bool {
			return n.opts().Highlight && active() && (!mode().vertical || n.source.Get().byID[id].depth > 0)
		}, func() {
			indicator := ui.Box().IgnoreInput(true).Style(s.Dynamic(func() s.Attr {
				tk := t.Get()
				if mode().vertical {
					return s.Of(s.Position(s.Absolute), s.Width(1), s.InsetStart(-tk.spacing(6)), s.Top(tk.spacing(2)), s.Bottom(tk.spacing(2)))
				}
				return s.Of(s.Position(s.Absolute), s.Height(1), s.Bottom(-tk.spacing(8)), s.InsetStart(tk.spacing(10)), s.InsetEnd(tk.spacing(10)))
			}))
			styleLine(t, ComponentNavigationMenu, Indicator, indicator, slots, func() (part, lineMaterial) {
				tk := t.Get()
				color := n.opts().HighlightColor
				if color == ColorDefault {
					color = n.config.Get().Color
				}
				ink := tk.color(color)
				if color == Neutral {
					ink = tk.InvertedBackground
				}
				return part{Background: Set(ink)}, lineMaterial{vertical: mode().vertical}
			})
		})
	})
	return b
}
func (n *navigation) menuSlots(slots Slots) Slots {
	all := mergeSlots(n.t.Get().components[ComponentNavigationMenu].Slots, slots)
	out := Slots{}
	for _, part := range []Slot{Panel, List, Header, Item, Body, Leading, Label, Description, Trailing, Indicator} {
		slot := part
		switch part {
		case Header:
			slot = Label
		case Label:
			slot = ItemLabelSlot
		case Leading:
			slot = ItemLeadingSlot
		case Trailing:
			slot = ItemTrailingSlot
		}
		out[part] = all[slot]
	}
	return out
}
func (n *navigation) menuItems(ids []string, dismiss, after func()) []MenuItem {
	out := []MenuItem{}
	for _, id := range ids {
		r := n.source.Get().byID[id]
		it := r.item
		if it.LabelOnly {
			out = append(out, MenuItem{ID: id, Kind: MenuLabel, Label: it.Label, Slots: n.menuSlots(mergeSlots(n.opts().Slots, it.Slots))})
			continue
		}
		m := MenuItem{ID: id, Label: it.Label, Description: it.Description, Icon: it.Icon, Avatar: it.Avatar, Disabled: it.Disabled, Checked: Set(n.marked.Get().ids[id]), Close: Set(false), Slots: n.menuSlots(mergeSlots(n.opts().Slots, it.Slots))}
		if len(r.children) > 0 {
			m.Children = n.menuItems(r.children, dismiss, after)
		} else {
			m.OnSelect = func() {
				if n.choose(id) && !n.closed {
					dismiss()
					if after != nil {
						after()
					}
				}
			}
		}
		out = append(out, m)
	}
	return out
}
