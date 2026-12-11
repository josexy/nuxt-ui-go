package nui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type TimelineItem struct {
	ID, Title, Description, Time string
	Icon                         *ui.SVG
	Avatar                       *AvatarOptions
	Color                        Color
	Content                      func(Theme)
	Decoration
}
type TimelineOptions struct {
	Label      string
	Horizontal bool
	Color      Color
	Size       Size
	Current    Optional[int]
	CurrentID  string
	Reverse    bool
	OnSelect   func(string)
	Decoration
}
type TimelineProps interface {
	TimelineOptions | func() TimelineOptions
}

func Timeline[I ui.ListValue[TimelineItem], P TimelineProps](t Theme, items I, props P) ui.Element {
	opts := options[TimelineOptions](props)
	data := navigationData[TimelineItem](items, func(it TimelineItem) string { return it.ID }, "Timeline")
	keys := navigationKeys(data)
	current := ui.NewMemo(func() int {
		o, d := opts(), data.Get()
		at := -1
		if o.Current.Set {
			at = o.Current.Value
			if o.Reverse {
				at = len(d.keys) - 1 - at
			}
		}
		if o.CurrentID != "" {
			if i, ok := d.positions[o.CurrentID]; ok {
				at = i
			} else {
				at = -1
			}
		}
		if at < 0 || at >= len(d.keys) {
			return -1
		}
		return at
	})
	config := func() ComponentTheme {
		o := opts()
		return configure(t.Get(), ComponentTimeline, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: o.Size})
	}
	root := ui.Column().Role(ui.RoleList).Label(func() string { return opts().Label }).Style(partStyle(t, ComponentTimeline, Root, func() Slots { return opts().Slots }, func() (look, s.Attr) {
		tk := t.Get()
		axis := s.Vertical
		if opts().Horizontal {
			axis = s.Horizontal
		}
		return look{base: part{Gap: Set(tk.spacing(6)), Font: Set(tk.Font), FontSize: Set(tk.text(14)), LineHeight: Set(float32(20.0 / 14)), Foreground: Set(tk.Text)}}, s.Of(s.MinWidth(0), s.Direction(axis), s.Align(s.Stretch))
	}))
	root.Children(func() {
		ui.For(keys, func(id string) string { return id }, func(id string) {
			item := func() TimelineItem { return data.Get().byID[id] }
			position := func() int { return data.Get().positions[id] }
			slots := func() Slots { return mergeSlots(opts().Slots, item().Slots) }
			accent := func() s.Color {
				color := item().Color
				if color == ColorDefault {
					color = config().Color
				}
				return navigationAccent(t.Get(), color)
			}
			active := func() bool { return position() == current.Get() }
			completed := func() bool {
				at, i := current.Get(), position()
				return at >= 0 && (!opts().Reverse && i < at || opts().Reverse && i > at)
			}
			ui.DynamicOn(func() bool { return opts().OnSelect != nil }, func(selectable bool) {
				row := ui.Row().Role(ui.RoleListItem).Label(func() string { return item().Title })
				if selectable {
					row.Focusable().FocusRing(true).OnClick(func() {
						if fn := ui.Untrack(opts).OnSelect; fn != nil {
							fn(id)
						}
					}).OnKey(func(k ui.KeyEvent) bool {
						if k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
							if fn := ui.Untrack(opts).OnSelect; fn != nil {
								fn(id)
							}
							return true
						}
						return false
					})
				}
				row.Style(partStyle(t, ComponentTimeline, Item, slots, func() (look, s.Attr) {
					tk := t.Get()
					axis := s.Horizontal
					a := s.Of(s.MinWidth(0), s.Align(s.Stretch))
					if opts().Horizontal {
						axis = s.Vertical
						a = s.Of(a, s.Grow(1), s.Basis(0))
					}
					return look{base: part{Gap: Set(tk.spacing(12))}}, s.Of(a, s.Direction(axis))
				}))
				row.Children(func() {
					ui.Column().Style(partStyle(t, ComponentTimeline, Header, slots, func() (look, s.Attr) {
						axis := s.Vertical
						a := s.Of(s.Align(s.Center), s.NoShrink(true))
						if opts().Horizontal {
							axis = s.Horizontal
							a = s.Of(a, s.Width(s.Fill))
						}
						return look{base: part{Gap: Set(t.Get().spacing(6))}}, s.Of(a, s.Direction(axis))
					})).Children(func() {
						avatar(t, func() AvatarOptions {
							it, v := item(), config()
							o := AvatarOptions{Size: v.Size, Icon: it.Icon}
							if it.Avatar != nil {
								o = *it.Avatar
								if o.Size == SizeDefault {
									o.Size = v.Size
								}
								if o.Icon == nil {
									o.Icon = it.Icon
								}
							}
							return o
						}, nil, true, partAttrs(t, ComponentTimeline, Indicator, slots, func() (look, s.Attr) {
							tk := t.Get()
							bg, fg := tk.Elevated, tk.Muted
							if active() || completed() {
								bg, fg = accent(), tk.Inverted
							}
							return look{base: part{Background: Set(bg), Foreground: Set(fg)}}, s.NoShrink(true)
						}))
						ui.Show(func() bool { return position() < len(data.Get().keys)-1 }, func() {
							line := ui.Box().Style(t.Style(func(Tokens) s.Attr {
								if opts().Horizontal {
									return s.Of(s.Grow(1), s.Height(2))
								}
								return s.Of(s.Grow(1), s.Width(2))
							}))
							styleLine(t, ComponentTimeline, SeparatorSlot, line, slots, func() (part, lineMaterial) {
								bg := t.Get().Elevated
								if completed() || opts().Reverse && active() {
									bg = accent()
								}
								return part{Background: Set(bg), Radius: Set(float32(999))}, lineMaterial{vertical: !opts().Horizontal}
							})
						})
					})
					ui.Column().Style(partStyle(t, ComponentTimeline, Body, slots, func() (look, s.Attr) {
						tk, v := t.Get(), config()
						pad := tk.spacing([5]float32{22, 24, 26, 28, 30}[sizeIndex(v.Size)])
						a := s.Of(s.Grow(1), s.MinWidth(0))
						if opts().Horizontal {
							a = s.Of(a, s.PaddingEnd(pad))
						} else {
							a = s.Of(a, s.MarginTop(tk.spacing([5]float32{2, 4, 6, 8, 10}[sizeIndex(v.Size)])), s.PaddingBottom(pad))
						}
						return look{}, a
					})).Children(func() {
						text := func(slot Slot, value func() string, dim int) {
							ui.Show(func() bool { return value() != "" }, func() {
								ui.Text(value).Style(partStyle(t, ComponentTimeline, slot, slots, func() (look, s.Attr) {
									tk := t.Get()
									fg, size, weight := tk.Muted, tk.text(14), 400
									switch dim {
									case 0:
										fg, size = tk.Dimmed, tk.text(12)
									case 1:
										fg, weight = tk.Highlighted, 500
									}
									return look{base: part{Foreground: Set(fg), FontSize: Set(size), LineHeight: Set(tk.text(20) / size), Weight: Set(weight)}}, s.MinWidth(0)
								}))
							})
						}
						text(DateSlot, func() string { return item().Time }, 0)
						text(Label, func() string { return item().Title }, 1)
						text(Description, func() string { return item().Description }, 2)
						ui.Show(func() bool { return item().Content != nil }, func() { ui.Untrack(item).Content(t) })
					})
				})
			})
		})
	})
	return root
}
