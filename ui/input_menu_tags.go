package nui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

func (m *inputMenu) requestTag(at int) {
	m.open.Set(false)
	keys := m.selected.Peek().keys
	if at < 0 || at >= len(keys) {
		m.input.Focus(ui.FocusOptions{FocusVisible: true})
		return
	}
	m.tagPending.Set(keys[at])
	if m.tagScroll != nil {
		m.tagScroll(at)
	}
}
func (m *inputMenu) removeTag(key string) {
	o := ui.Untrack(m.opts)
	if o.Disabled || o.ReadOnly {
		return
	}
	current := m.selected.Peek()
	at, ok := current.positions[key]
	if !ok {
		return
	}
	m.many.Set(slices.Delete(slices.Clone(current.keys), at, at+1))
	if o.OnValuesChange != nil {
		o.OnValuesChange()
	}
	m.tagPending.Set("")
	m.input.Focus()
}
func (m *inputMenu) makeTags() {
	t, opts := m.t, m.opts
	c := *ui.Current()
	size := func() Size {
		return configure(t.Get(), ComponentInputMenu, ComponentTheme{Size: MD}, ComponentTheme{Size: t.sizeIn(opts().Size)}).Size
	}
	list := ui.List(func() []string { return m.selected.Get().keys }, func(key string) string { return key }, func(key string, lr ui.ListRow) {
		label := func() string { return m.labels.Get()[key] }
		lr.Element().Role(ui.RoleListItem).Label(label)
		var remove ui.Element
		ui.Row().Style(s.MinWidth(0), s.Gap(4), s.Align(s.Start), t.Style(func(tk Tokens) s.Attr {
			return s.Of(s.Padding(2, 6), s.Background(tk.Elevated), s.BorderColor(tk.BorderAccented), s.BorderWidth(1), s.Radius(tk.radius(4)), s.FontSize(tk.text(12)), s.TextColor(tk.Text))
		})).Children(func() {
			ui.Text(label).Style(s.Grow(1), s.MinWidth(0))
			remove = ui.ButtonBase().Label(namedMessage("removeNamed", label)).Disabled(func() bool { return opts().ReadOnly }).
				Style(t.Style(func(tk Tokens) s.Attr { return tagRemoveStyle(tk, 16) })).
				OnClick(func() { m.removeTag(key) })
			remove.OnFocus(func(on bool) {
				if on {
					m.tagFocused = key
					return
				}
				if _, survives := m.selected.Peek().positions[key]; survives && m.tagFocused == key {
					m.tagFocused = ""
				}
			})
			remove.Children(func() {
				ui.DynamicOn(func() *ui.SVG {
					icon := opts().DeleteIcon
					if icon == nil {
						icon = lucide.X()
					}
					return icon
				}, func(icon *ui.SVG) { ui.Icon(icon).Style(s.Width(s.Fill), s.Height(s.Fill)) })
			})
			remove.OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 && k.Mods != ui.Shift {
					return false
				}
				at, ok := m.selected.Peek().positions[key]
				if !ok {
					return false
				}
				if ui.Untrack(c.Direction) == ui.RightToLeft {
					switch k.Key {
					case ui.KeyLeft:
						k.Key = ui.KeyRight
					case ui.KeyRight:
						k.Key = ui.KeyLeft
					}
				}
				switch k.Key {
				case ui.KeyBackspace, ui.KeyDelete:
					m.removeTag(key)
					return true
				case ui.KeyUp, ui.KeyLeft:
					m.requestTag(at - 1)
					return true
				case ui.KeyDown, ui.KeyRight:
					m.requestTag(at + 1)
					return true
				case ui.KeyHome:
					m.requestTag(0)
					return true
				case ui.KeyEnd:
					m.requestTag(len(m.selected.Peek().keys) - 1)
					return true
				case ui.KeyTab:
					if k.Mods == ui.Shift {
						if at == 0 {
							return false
						}
						m.requestTag(at - 1)
					} else {
						m.requestTag(at + 1)
					}
					return true
				}
				return false
			})
			ui.Watch(m.tagPending.Get, func(want, _ string) {
				if want == key {
					remove.Focus(ui.FocusOptions{FocusVisible: true})
					m.tagPending.Set("")
				}
			})
		})
	})
	list.Role(ui.RoleList).Label(namedMessage("selectedOptionsNamed", func() string { return opts().Label })).Style(s.Width(s.Fill), s.MinHeight(0), s.NoShrink(true), s.Dynamic(func() s.Attr {
		tk := t.Get()
		line := tk.text([5]float32{12, 12, 16, 16, 20}[sizeIndex(size())]) + tk.spacing(6)
		return s.Height(min(tk.text(96), float32(len(m.selected.Get().keys))*line))
	}))
	m.tagScroll = func(at int) { list.ScrollTo(at, 0) }
	ui.OnCleanup(func() { m.tagScroll = nil })
}
