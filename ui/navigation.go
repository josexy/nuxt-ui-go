package nui

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type TabItem struct {
	ID, Label    string
	Icon         *ui.SVG
	Avatar       *AvatarOptions
	Badge        string
	BadgeOptions *BadgeOptions
	Disabled     bool
	Content      func(Theme)
	Decoration
}
type TabsOptions struct {
	Label                            string
	Color                            Color
	Size                             Size
	Underline, Vertical, KeepMounted bool
	Content                          Optional[bool]
	ActivationMode                   ActivationMode
	OnChange                         func(string)
	Decoration
}
type TabsProps interface {
	TabsOptions | func() TabsOptions
}
type ActivationMode uint8

const (
	ActivationAutomatic ActivationMode = iota
	ActivationManual
)

type tabsIndicatorKey [1]byte
type tabElements struct {
	trigger, body ui.Element
	bodyMounted   bool
	pointer       func() bool
}

// Tabs binds a stable selected ID to immutable items. Content builders run once
// per mounting; KeepMounted retains hidden editors. App corrections are silent.
func Tabs[I ui.ListValue[TabItem], P TabsProps](t Theme, value *ui.Signal[string], items I, props P) ui.Element {
	if value == nil {
		panic("nui: Tabs requires a selected-ID signal")
	}
	opts := options[TabsOptions](props)
	c := ui.Current()
	direction := *c
	data := navigationData[TabItem](items, func(it TabItem) string { return it.ID }, "Tabs")
	keys := navigationKeys(data)
	enabled := ui.NewMemoFunc(func() []string {
		d := data.Get()
		var out []string
		for _, id := range d.keys {
			if !d.byID[id].Disabled {
				out = append(out, id)
			}
		}
		return out
	}, slices.Equal)
	ui.Watch(func() [2]string {
		ids, id := enabled.Get(), value.Get()
		if len(ids) > 0 && !slices.Contains(ids, id) {
			return [2]string{id, ids[0]}
		}
		return [2]string{id, id}
	}, func(ids, _ [2]string) {
		if ids[0] != ids[1] {
			value.Set(ids[1])
		}
	})
	config := func() ComponentTheme {
		o := opts()
		if o.ActivationMode > ActivationManual {
			panic("nui: invalid tab activation mode")
		}
		return configure(t.Get(), ComponentTabs, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: o.Size})
	}
	slots := func() Slots { return opts().Slots }
	root := ui.Column().Style(partStyle(t, ComponentTabs, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		axis := s.Vertical
		if opts().Vertical {
			axis = s.Horizontal
		}
		return look{base: part{Gap: Set(tk.spacing(8)), Font: Set(tk.Font), FontSize: Set(tk.text(tk.FontSize)), Foreground: Set(tk.Text)}}, s.Of(s.MinWidth(0), s.MinHeight(0), s.Direction(axis), s.Align(s.Start))
	}))
	root.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(value.Peek())
		}
	})
	elements := map[string]*tabElements{}
	alive := true
	ui.OnCleanup(func() { alive = false })
	restore := func(id string, pointer bool) {
		if el := elements[id]; el != nil {
			el.trigger.FocusRing(!pointer).Focus()
			return
		}
		c.Post(func() {
			if alive {
				if el := elements[id]; el != nil {
					el.trigger.FocusRing(!pointer).Focus()
				}
			}
		})
	}
	ui.Watch(func() struct {
		data    *navigationItems[TabItem]
		id      string
		content bool
	} {
		return struct {
			data    *navigationItems[TabItem]
			id      string
			content bool
		}{data.Get(), value.Get(), valueOr(opts().Content, true)}
	}, func(v, _ struct {
		data    *navigationItems[TabItem]
		id      string
		content bool
	}) {
		for key, el := range elements {
			item, present := v.data.byID[key]
			if (!present || item.Disabled) && el.trigger.Focused() || el.bodyMounted && el.body.FocusWithin() && (!present || item.Content == nil || !v.content || key != v.id) {
				ids := ui.Untrack(enabled.Get)
				if len(ids) > 0 {
					target := v.id
					if !slices.Contains(ids, target) {
						target = ids[0]
					}
					pointer := el.trigger.Focused() && !el.trigger.FocusVisible()
					if el.bodyMounted && el.body.FocusWithin() {
						pointer = el.pointer()
					}
					restore(target, pointer)
				}
				break
			}
		}
	})
	choose := func(id string) {
		if value.Peek() != id {
			value.Set(id)
			root.SetChanged()
		}
	}
	// One match identity and stable transition pointer per mounted Tabs instance.
	match := &tabsIndicatorKey{}
	transition := &ui.Transition{Match: match, Position: true, Size: true, Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}
	root.Children(func() {
		list := ui.Row().Role(ui.RoleTabList).Label(func() string { return opts().Label }).Style(partStyle(t, ComponentTabs, List, slots, func() (look, s.Attr) {
			tk, o := t.Get(), opts()
			p := part{Background: Set(tk.Elevated), Radius: Set(tk.radius(8)), PaddingX: Set(tk.spacing(4)), PaddingY: Set(tk.spacing(4))}
			axis := s.Horizontal
			layout := s.Of(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.NoShrink(true), s.Align(s.Stretch))
			if o.Vertical {
				axis = s.Vertical
				layout = s.Of(s.MinWidth(0), s.MinHeight(0), s.NoShrink(true), s.Align(s.Stretch))
			}
			if o.Underline {
				p.Background = Set(s.Transparent)
				p.Radius = Set(float32(0))
				layout = s.Of(layout, s.BorderColor(tk.Border))
				if o.Vertical {
					layout = s.Of(layout, s.BorderWidth(s.Pad(0, 0, 0, 1).Logical()))
				} else {
					layout = s.Of(layout, s.BorderWidth(0, 0, 1, 0))
				}
			}
			return look{base: p}, s.Of(layout, s.Direction(axis))
		}))
		navigationGroupDirection(list, func() bool { return opts().Vertical })
		list.Children(func() {
			ui.For(keys, func(id string) string { return id }, func(id string) {
				item := func() TabItem { return data.Get().byID[id] }
				partSlots := func() Slots { return mergeSlots(opts().Slots, item().Slots) }
				active := func() bool { return value.Get() == id && !item().Disabled }
				e := actionBase().Role(ui.RoleTab).Label(func() string { return item().Label }).Checked(active).Disabled(func() bool { return item().Disabled }).FocusRing(true).OnClick(func() { choose(id) })
				ref := &tabElements{trigger: e}
				elements[id] = ref
				ui.OnCleanup(func() { delete(elements, id) })
				e.OnKey(func(k ui.KeyEvent) bool {
					if k.Mods != 0 {
						return false
					}
					o := ui.Untrack(opts)
					ids := ui.Untrack(enabled.Get)
					at := slices.Index(ids, id)
					if at < 0 {
						return false
					}
					back, next := ui.KeyLeft, ui.KeyRight
					if ui.Untrack(direction.Direction) == ui.RightToLeft {
						back, next = next, back
					}
					if o.Vertical {
						back, next = ui.KeyUp, ui.KeyDown
					}
					var target int
					switch k.Key {
					case back:
						target = (at - 1 + len(ids)) % len(ids)
					case next:
						target = (at + 1) % len(ids)
					case ui.KeyHome:
						target = 0
					case ui.KeyEnd:
						target = len(ids) - 1
					default:
						return false
					}
					to := ids[target]
					if o.ActivationMode == ActivationAutomatic {
						choose(to)
					}
					elements[to].trigger.Focus(ui.FocusOptions{FocusVisible: true})
					elements[to].trigger.ScrollIntoView(ui.ScrollIntoViewOptions{})
					return true
				})
				restoreNativeRing(e)
				e.Style(partStyle(t, ComponentTabs, Trigger, partSlots, func() (look, s.Attr) {
					tk, o, v := t.Get(), opts(), config()
					m := buttonMetrics(tk, v.Size)
					if v.Size == MD {
						m.X = tk.spacing(12)
					}
					fg := tk.Muted
					if active() {
						fg = tk.color(v.Color)
						if !o.Underline {
							fg = tk.Inverted
						}
					}
					hover := part{}
					if !active() {
						hover.Foreground = Set(tk.Text)
					}
					layout := s.Of(s.MinWidth(0), s.NoShrink(true), s.Align(s.Center))
					if !o.Underline {
						layout = s.Of(layout, s.Grow(1), s.Justify(s.Center))
					}
					return look{base: part{Background: Set(s.Transparent), Foreground: Set(fg), Radius: Set(tk.radius(6)), PaddingX: Set(m.X), PaddingY: Set(m.Y), Gap: Set(tk.spacing([5]float32{4, 6, 6, 8, 8}[sizeIndex(v.Size)])), Font: Set(tk.Font), FontSize: Set(m.Font), LineHeight: Set(m.Line / m.Font), Weight: Set(500)}, layers: []layer{{attr: s.Hover}}, states: []part{hover}}, layout
				}))
				e.Children(func() {
					ui.Show(active, func() {
						ui.Box().IgnoreInput(true).Role(ui.RoleNone).Style(partStyle(t, ComponentTabs, Indicator, partSlots, func() (look, s.Attr) {
							tk, o, v := t.Get(), opts(), config()
							ink := tk.color(v.Color)
							if v.Color == Neutral {
								ink = tk.InvertedBackground
							}
							p := part{Background: Set(ink), Radius: Set(tk.radius(6))}
							layout := s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.ZIndex(-1), ui.Animate(nil))
							if o.Underline {
								p.Radius = Set(float32(999))
								if o.Vertical {
									layout = s.Of(s.Position(s.Absolute), s.InsetStart(-tk.spacing(4)-1), s.Top(0), s.Bottom(0), s.Width(1), ui.Animate(nil))
								} else {
									layout = s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(-tk.spacing(4)-1), s.Height(1), ui.Animate(nil))
								}
							} else {
								over := s.Of(tk.components[ComponentTabs].Slots[Trigger], partSlots()[Trigger])
								if constant(over) && s.Resolve(over).Background().IsSet() {
									p.Background = Optional[s.Color]{}
								}
							}
							if tk.moves() {
								layout = s.Of(layout, ui.Animate(transition))
							}
							return look{base: p}, layout
						}))
					})
					navigationLeading(t, ComponentTabs, Leading, partSlots, func() *ui.SVG { return item().Icon }, func() *AvatarOptions { return item().Avatar }, func() float32 { return buttonMetrics(t.Get(), config().Size).Icon })
					ui.Text(func() string { return item().Label }).Style(partStyle(t, ComponentTabs, Label, partSlots, func() (look, s.Attr) { return look{}, s.Of(s.SingleLine(true), s.MinWidth(0)) }))
					ui.Show(func() bool { it := item(); return it.Badge != "" || it.BadgeOptions != nil }, func() {
						trailing := partAttrs(t, ComponentTabs, Trailing, partSlots, func() (look, s.Attr) { return look{}, s.NoShrink(true) })
						Badge(t, func() string { return item().Badge }, func() BadgeOptions {
							it := item()
							o := BadgeOptions{}
							if it.BadgeOptions != nil {
								o = *it.BadgeOptions
							}
							if o.Size == SizeDefault {
								o.Size = SM
							}
							if o.Color == ColorDefault {
								o.Color = Neutral
							}
							if o.Variant == VariantDefault {
								o.Variant = Outline
							}
							o.Slots = mergeSlots(o.Slots, Slots{Root: s.Of(o.Slots[Root], trailing())})
							return o
						})
					})
				})
			})
		})
		ui.For(keys, func(id string) string { return id }, func(id string) {
			item := func() TabItem { return data.Get().byID[id] }
			active := func() bool { return value.Get() == id && !item().Disabled }
			ui.Show(func() bool {
				o := opts()
				return valueOr(o.Content, true) && item().Content != nil && (active() || o.KeepMounted)
			}, func() {
				body := ui.Column().Role(ui.RoleTabPanel).Label(tabPanelName(func() string { return item().Label })).Focusable().FocusRing(true)
				ref := elements[id]
				ref.body = body
				ref.pointer = panelPointer(body)
				ref.bodyMounted = true
				ref.trigger.Controls(body)
				ui.OnCleanup(func() { ref.bodyMounted = false })
				body.Hidden(func() bool { return !active() }).Style(partStyle(t, ComponentTabs, Body, func() Slots { return mergeSlots(opts().Slots, item().Slots) }, func() (look, s.Attr) {
					tk := t.Get()
					layout := s.Of(s.MinWidth(0), s.Width(s.Fill))
					if opts().Vertical {
						layout = s.Of(s.MinWidth(0), s.Grow(1))
					}
					return look{base: part{Gap: Set(tk.spacing(12)), Radius: Set(tk.radius(6))}}, layout
				})).Children(func() { ui.Untrack(item).Content(t) })
			})
		})
	})
	return root
}
