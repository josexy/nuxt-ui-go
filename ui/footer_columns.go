package nui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type FooterColumn struct {
	ID, Title string
	Items     []NavigationItem
}
type FooterColumnsOptions struct {
	MinColumnWidth float32
	OnNavigate     func(string)
	Decoration
}
type FooterColumnsProps interface {
	FooterColumnsOptions | func() FooterColumnsOptions
}

// FooterColumns lays out reactive link columns, preserving links by column/item ID.
func FooterColumns[I ui.ListValue[FooterColumn], P FooterColumnsProps](t Theme, columns I, props P) ui.Element {
	opts := options[FooterColumnsOptions](props)
	data := navigationData[FooterColumn](columns, func(it FooterColumn) string { return it.ID }, "FooterColumns")
	keys := navigationKeys(data)
	slots := func() Slots { return opts().Slots }
	root := ui.Row().Style(partStyle(t, ComponentFooterColumns, Root, slots, func() (look, s.Attr) {
		return look{base: part{Gap: Set(t.Get().spacing(32))}}, s.Of(s.Wrap(true), s.Align(s.Start), s.MinWidth(0), s.MaxWidth(s.Fill))
	}))
	root.Children(func() {
		ui.For(keys.Get, func(id string) string { return id }, func(id string) {
			col := func() FooterColumn { return data.Get().byID[id] }
			column := ui.Column().Style(partStyle(t, ComponentFooterColumns, Body, slots, func() (look, s.Attr) {
				w := opts().MinColumnWidth
				if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) {
					panic("nui: FooterColumns width must be finite")
				}
				if w <= 0 {
					w = 160
				}
				return look{base: part{Gap: Set(t.Get().spacing(24))}}, s.Of(s.Grow(1), s.Basis(w), s.MinWidth(0), s.MaxWidth(s.Fill))
			}))
			column.Children(func() {
				ui.Show(func() bool { return col().Title != "" }, func() {
					ui.Text(func() string { return col().Title }).Role(ui.RoleHeading).Level(3).Style(partStyle(t, ComponentFooterColumns, Label, slots, func() (look, s.Attr) {
						tk := t.Get()
						return look{base: part{Foreground: Set(tk.Highlighted), FontSize: Set(tk.text(14)), Weight: Set(600)}}, s.MinWidth(0)
					}))
				})
				items := navigationData[NavigationItem](func() []NavigationItem { return col().Items }, func(it NavigationItem) string { return it.ID }, "FooterColumns item")
				ids := navigationKeys(items)
				ui.Column().Style(partStyle(t, ComponentFooterColumns, List, slots, func() (look, s.Attr) {
					return look{base: part{Gap: Set(t.Get().spacing(16))}}, s.Of(s.MinWidth(0), s.Align(s.Start))
				})).Children(func() {
					ui.For(ids.Get, func(id string) string { return id }, func(id string) {
						item := func() NavigationItem { return items.Get().byID[id] }
						own := func() Slots { return mergeSlots(slots(), item().Slots) }
						link := ui.ButtonBase().Role(ui.RoleLink).Label(func() string { return item().Label }).Disabled(func() bool { return item().Disabled }).FocusRing(true)
						link.Style(partStyle(t, ComponentFooterColumns, Item, own, func() (look, s.Attr) {
							tk := t.Get()
							fg, weight := tk.Muted, 400
							if item().Active {
								fg, weight = tk.Primary, 500
							}
							l := look{base: part{Foreground: Set(fg), Weight: Set(weight), Font: Set(tk.Font), FontSize: Set(tk.text(14)), LineHeight: Set(float32(20.0 / 14)), Radius: Set(tk.radius(2)), Gap: Set(tk.spacing(6))}}
							if !item().Active {
								l.layers = []layer{{attr: s.Hover}}
								l.states = []part{{Foreground: Set(tk.Text)}}
							}
							return l, s.Of(s.MinWidth(0), s.MaxWidth(s.Fill), s.Align(s.Center))
						}))
						link.Children(func() {
							navigationLeading(t, ComponentFooterColumns, ItemLeadingSlot, own, func() *ui.SVG { return item().Icon }, func() *AvatarOptions { return nil }, func() float32 { return t.Get().text(20) })
							ui.Text(func() string { return item().Label }).Style(partStyle(t, ComponentFooterColumns, ItemLabelSlot, own, func() (look, s.Attr) { return look{}, s.Of(s.SingleLine(true), s.MinWidth(0)) }))
						})
						link.OnClick(func() {
							before := items.Peek()
							it := before.byID[id]
							if it.Disabled {
								return
							}
							event := NavigationEvent{ID: id}
							if it.OnSelect != nil {
								it.OnSelect(&event)
							}
							if !event.prevented && items.Peek() == before {
								if fn := ui.Untrack(opts).OnNavigate; fn != nil {
									fn(id)
								}
							}
						})
					})
				})
			})
		})
	})
	return root
}
