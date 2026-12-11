package nui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type HeaderOptions struct {
	Title, Description string
	Leading, Actions   func(Theme)
	Decoration
}
type HeaderProps interface {
	HeaderOptions | func() HeaderOptions
}

// HeaderLayout is the page banner. Override its role for a nested section.
// Builders run once while present; keep their changing values in bindings.
func HeaderLayout[P HeaderProps](t Theme, props P) ui.Element {
	opts := options[HeaderOptions](props)
	slots := func() Slots { return opts().Slots }
	root := ui.Row().Role(ui.RoleBanner).Style(partStyle(t, ComponentHeader, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		return look{base: part{PaddingX: Set(tk.spacing(24)), PaddingY: Set(tk.spacing(8)), Gap: Set(tk.spacing(12)), Background: Set(tk.Background)}}, s.Of(s.Wrap(true), s.MinWidth(0), s.MinHeight(tk.spacing(64)), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(tk.Border))
	}))
	root.Children(func() {
		ui.Show(func() bool { return opts().Leading != nil }, func() {
			ui.Row().Style(partStyle(t, ComponentHeader, Leading, slots, func() (look, s.Attr) {
				return look{base: part{Gap: Set(t.Get().spacing(6))}}, s.Of(s.MinWidth(0), s.NoShrink(true), s.Align(s.Center))
			})).Children(func() { ui.Untrack(opts).Leading(t) })
		})
		ui.Column().Style(partStyle(t, ComponentHeader, Body, slots, func() (look, s.Attr) { return look{}, s.Of(s.Grow(1), s.MinWidth(0)) })).Children(func() {
			ui.Show(func() bool { return opts().Title != "" }, func() {
				ui.Text(func() string { return opts().Title }).Role(ui.RoleHeading).Level(1).Style(partStyle(t, ComponentHeader, Label, slots, func() (look, s.Attr) {
					tk := t.Get()
					return look{base: part{Foreground: Set(tk.Highlighted), FontSize: Set(tk.text(20)), LineHeight: Set(float32(28.0 / 20)), Weight: Set(700)}}, s.MinWidth(0)
				}))
			})
			ui.Show(func() bool { return opts().Description != "" }, func() {
				ui.Text(func() string { return opts().Description }).Style(partStyle(t, ComponentHeader, Description, slots, func() (look, s.Attr) {
					tk := t.Get()
					return look{base: part{Foreground: Set(tk.Muted), FontSize: Set(tk.text(12))}}, s.MinWidth(0)
				}))
			})
		})
		ui.Show(func() bool { return opts().Actions != nil }, func() {
			ui.Row().Style(partStyle(t, ComponentHeader, Actions, slots, func() (look, s.Attr) {
				return look{base: part{Gap: Set(t.Get().spacing(6))}}, s.Of(s.Wrap(true), s.MinWidth(0))
			})).Children(func() { ui.Untrack(opts).Actions(t) })
		})
	})
	return root
}

type FooterOptions struct {
	Text    string
	Actions func(Theme)
	Decoration
}
type FooterProps interface {
	FooterOptions | func() FooterOptions
}

// FooterLayout is the page content-information landmark.
func FooterLayout[P FooterProps](t Theme, props P) ui.Element {
	opts := options[FooterOptions](props)
	slots := func() Slots { return opts().Slots }
	root := ui.Row().Role(ui.RoleContentInfo).Style(partStyle(t, ComponentFooter, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		return look{base: part{PaddingX: Set(tk.spacing(20)), PaddingY: Set(tk.spacing(12)), Gap: Set(tk.spacing(12)), Foreground: Set(tk.Muted)}}, s.Of(s.Wrap(true), s.MinWidth(0), s.Align(s.Center))
	}))
	root.Children(func() {
		ui.Text(func() string { return opts().Text }).Style(partStyle(t, ComponentFooter, Label, slots, func() (look, s.Attr) { return look{}, s.Of(s.Grow(1), s.MinWidth(0)) }))
		ui.Show(func() bool { return opts().Actions != nil }, func() {
			ui.Row().Style(partStyle(t, ComponentFooter, Actions, slots, func() (look, s.Attr) {
				return look{base: part{Gap: Set(t.Get().spacing(6))}}, s.Of(s.Wrap(true), s.MinWidth(0), s.Align(s.Center))
			})).Children(func() { ui.Untrack(opts).Actions(t) })
		})
	})
	return root
}
