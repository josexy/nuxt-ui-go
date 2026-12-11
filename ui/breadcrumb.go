package nui

import (
	"cmp"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type BreadcrumbItem struct {
	ID, Label string
	Icon      *ui.SVG
	Avatar    *AvatarOptions
	Active    Optional[bool]
	Disabled  bool
	OnSelect  func()
	Decoration
}
type BreadcrumbOptions struct {
	Label         string
	MaxItems      int
	Color         Color
	SeparatorIcon *ui.SVG
	Decoration
}
type BreadcrumbProps interface {
	BreadcrumbOptions | func() BreadcrumbOptions
}
type breadcrumbKey struct {
	id       string
	ellipsis bool
}

func Breadcrumb[I ui.ListValue[BreadcrumbItem], P BreadcrumbProps](t Theme, items I, props P) ui.Element {
	opts := options[BreadcrumbOptions](props)
	c := ui.Current()
	label := message("breadcrumbLabel")
	current := message("currentPage")
	data := navigationData[BreadcrumbItem](items, func(it BreadcrumbItem) string { return it.ID }, "Breadcrumb")
	visible := ui.NewMemoFunc(func() []breadcrumbKey {
		d, o := data.Get(), opts()
		var out []breadcrumbKey
		for i, key := range d.keys {
			if o.MaxItems >= 2 && len(d.keys) > o.MaxItems && i > 0 && i < len(d.keys)-o.MaxItems+1 {
				if i == 1 {
					out = append(out, breadcrumbKey{ellipsis: true})
				}
				continue
			}
			out = append(out, breadcrumbKey{id: key})
		}
		return out
	}, slices.Equal)
	slots := func() Slots { return opts().Slots }
	root := ui.Row().Role(ui.RoleGroup).Label(func() string { return cmp.Or(opts().Label, label()) }).Style(navigationStyle(t, ComponentBreadcrumb, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		return look{base: part{Gap: Set(tk.spacing(6)), Font: Set(tk.Font), FontSize: Set(tk.text(14)), LineHeight: Set(float32(20.0 / 14))}}, s.Of(s.MinWidth(0), s.Align(s.Center), s.NoWrap(true))
	}, List))
	root.Children(func() {
		ui.For(visible, func(k breadcrumbKey) breadcrumbKey { return k }, func(key breadcrumbKey) {
			item := func() BreadcrumbItem { return data.Get().byID[key.id] }
			partSlots := func() Slots {
				if key.ellipsis {
					return slots()
				}
				return mergeSlots(slots(), item().Slots)
			}
			ui.Row().Style(t.Style(func(tk Tokens) s.Attr {
				return s.Of(s.MinWidth(0), s.Shrink(1), s.Gap(tk.spacing(6)), s.Align(s.Center))
			})).Children(func() {
				ui.Show(func() bool { return slices.Index(visible.Get(), key) > 0 }, func() {
					ui.DynamicOn(func() *ui.SVG {
						if icon := opts().SeparatorIcon; icon != nil {
							return icon
						}
						if c.Direction() == ui.RightToLeft {
							return lucide.ChevronLeft()
						}
						return lucide.ChevronRight()
					}, func(icon *ui.SVG) {
						ui.Icon(icon).Style(partStyle(t, ComponentBreadcrumb, SeparatorSlot, partSlots, func() (look, s.Attr) {
							tk := t.Get()
							return look{base: part{Foreground: Set(tk.Muted)}}, s.Of(s.Width(tk.text(20)), s.Height(tk.text(20)), s.NoShrink(true))
						}))
					})
				})
				if key.ellipsis {
					ui.Icon(lucide.Ellipsis()).Style(partStyle(t, ComponentBreadcrumb, Ellipsis, slots, func() (look, s.Attr) {
						tk := t.Get()
						return look{base: part{Foreground: Set(tk.Muted)}}, s.Of(s.Width(tk.text(20)), s.Height(tk.text(20)), s.NoShrink(true))
					}))
					return
				}
				active := func() bool { d := data.Get(); return valueOr(item().Active, d.positions[key.id] == len(d.keys)-1) }
				isCurrent := func() bool { d := data.Get(); return active() && d.positions[key.id] == len(d.keys)-1 }
				ui.DynamicOn(func() bool { return item().OnSelect != nil }, func(link bool) {
					var e ui.Element
					if link {
						e = ui.ButtonBase().Role(ui.RoleLink).Label(func() string { return item().Label }).FocusRing(true).OnClick(func() {
							if fn := ui.Untrack(item).OnSelect; fn != nil {
								fn()
							}
						})
						e.Description(func() string {
							if isCurrent() {
								return current()
							}
							return ""
						})
					} else {
						e = ui.Row()
					}
					e.Disabled(func() bool { return item().Disabled }).Style(navigationStyle(t, ComponentBreadcrumb, Item, partSlots, func() (look, s.Attr) {
						tk := t.Get()
						v := configure(tk, ComponentBreadcrumb, ComponentTheme{Color: Primary}, ComponentTheme{Color: opts().Color})
						fg, weight := tk.Muted, 500
						if active() {
							fg, weight = tk.color(v.Color), 600
						}
						l := look{base: part{Foreground: Set(fg), Weight: Set(weight), FontSize: Set(tk.text(14)), LineHeight: Set(float32(20.0 / 14)), Gap: Set(tk.spacing(6)), Radius: Set(tk.radius(6))}}
						if link && !active() {
							l.layers = []layer{{attr: s.Hover}}
							l.states = []part{{Foreground: Set(tk.Text)}}
						}
						return l, s.Of(s.MinWidth(0), s.Shrink(1), s.Align(s.Center))
					}, Trigger))
					e.Children(func() {
						navigationLeading(t, ComponentBreadcrumb, Leading, partSlots, func() *ui.SVG { return item().Icon }, func() *AvatarOptions { return item().Avatar }, func() float32 { return t.Get().text(20) })
						ui.Text(func() string { return item().Label }).Description(func() string {
							if !link && isCurrent() {
								return current()
							}
							return ""
						}).Style(partStyle(t, ComponentBreadcrumb, Label, partSlots, func() (look, s.Attr) { return look{}, s.Of(s.SingleLine(true), s.MinWidth(0)) }))
					})
				})
			})
		})
	})
	return root
}
