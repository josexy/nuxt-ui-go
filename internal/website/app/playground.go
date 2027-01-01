package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcaseui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func (a *App) component(t nui.Theme, p *page, headings map[string]ui.Element) {
	nui.Breadcrumb(t, func() []nui.BreadcrumbItem {
		return []nui.BreadcrumbItem{{ID: "home", Label: a.text("components"), OnSelect: func() { a.goTo("") }}, {ID: p.demo.Category, Label: a.text(p.demo.Category)}}
	}, nui.BreadcrumbOptions{})
	title(t, func() string { return p.demo.Name }, 1, 34)
	note(t, func() string { return a.local(p.demo.Description) }).Style(s.FontSize(16))
	headings["preview"] = nui.Card(t, nui.CardOptions{Header: func() { a.toolbar(t, p) }}, func() {
		// The parameters sit beside the preview and move below it when the
		// card is too narrow for both.
		ui.Row().Style(s.Wrap(true), s.Gap(20), s.Align(s.Stretch), s.MinWidth(0)).Children(func() {
			ui.Column().Style(s.Basis(360), s.Grow(4), s.MinWidth(0)).Children(func() {
				// Hide the preview behind the code instead of unmounting it,
				// so that the example keeps its state.
				ui.Column().Role(ui.RoleTabPanel).Label(a.label("preview")).Hidden(func() bool { return p.tab.Get() != "preview" }).
					Style(s.Grow(1), s.MinWidth(0)).Children(func() { a.live(t, p) })
				ui.Show(func() bool { return p.tab.Get() != "preview" }, func() { a.codePanel(t, p) })
			})
			ui.Column().Style(s.Basis(280), s.Grow(1), s.AlignSelf(s.Start), s.MinWidth(0), s.Padding(16), s.Gap(8), panel(t)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.MinWidth(0)).Children(func() {
					headings["parameters"] = title(t, a.label("parameters"), 2, 15).Style(s.Grow(1))
					nui.Button(t, a.label("reset"), nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Ghost, Leading: lucide.RotateCcw(), Size: nui.SM}).OnClick(func() { a.restart(p, true) })
				})
				quick, _ := p.demo.QuickControls()
				for _, control := range quick {
					a.parameter(t, p, control)
				}
				ui.Show(func() bool { return p.problem.Get() != "" }, func() {
					ui.Text(func() string { return a.text("invalidSettings") + " · " + p.problem.Get() }).Role(ui.RoleAlert).Style(s.MinWidth(0), t.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Error) }))
				})
			})
		})
		a.eventLog(t, p)
		nui.Separator(t, nui.SeparatorOptions{}).Style(s.MarginTop(8))
		a.allFields(t, p)
	}).Role(ui.RoleRegion).Label(a.label("preview")).Style(s.NoShrink(true))
	a.reference(t, p, headings)
}

func (a *App) toolbar(t nui.Theme, p *page) {
	size := ui.Current().Size()
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.MinWidth(0)).Children(func() {
		nui.Tabs(t, p.tab, func() []nui.TabItem {
			return []nui.TabItem{{ID: "preview", Label: a.text("preview")}, {ID: "code", Label: a.text("code")}, {ID: "complete", Label: a.text("complete")}}
		}, func() nui.TabsOptions {
			return nui.TabsOptions{Label: a.text("preview"), Size: nui.SM, Content: nui.Set(false)}
		}).Style(s.Width(280), s.MinWidth(0))
		ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
			palette := func(label string, v *ui.Signal[string], names []string) {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Show(func() bool { return size.Get().Width >= 640 }, func() { note(t, a.label(label)).Style(s.FontSize(13)) })
					nui.Select(t, v, showcaseui.PaletteChoices(names), func() nui.SelectOptions { return nui.SelectOptions{Label: a.text(label), Size: nui.SM} }).Style(s.Width(108))
				})
			}
			palette("primary", a.primary, showcase.PrimaryColors())
			palette("neutral", a.neutral, nui.NeutralPaletteNames())
		})
	})
}

// live sizes the preview by its content. A short example is centered in the
// height the parameters beside it take, and one that grows fills it.
func (a *App) live(t nui.Theme, p *page) {
	c := ui.Current()
	area := ui.Column().Style(s.Grow(1), s.MinHeight(200), s.MinWidth(0))
	area.Children(func() {
		ui.DynamicOn(p.active.Get, func(run *example) {
			if run.err != nil {
				note(t, a.label("previewError"))
				nui.Button(t, a.label("retry"), nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { a.restart(p, false) })
				return
			}
			run.view.SetReport(a.receiver(c, p, run))
			ui.OnCleanup(func() { run.view.SetReport(nil) })
			local := t.Derive(func(tk nui.Tokens) nui.Tokens { return run.config.Theme().Resolve(tk.Dark, c.Preferences()) })
			nui.Themed(local, func() {
				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Justify(s.Center), s.Gap(16), s.PaddingY(8), s.MinWidth(0)).Children(func() { run.view.View(local, run.config.WithCommandScope(area.FocusWithin)) })
			}).Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0))
		})
	})
}

func (a *App) choice(value string) string {
	switch value {
	case "default":
		return a.text("inherit")
	case "true":
		return a.text("yes")
	case "false":
		return a.text("no")
	case showcaseui.Custom:
		return a.text("customValue")
	}
	return value
}

// parameter is one row of the parameter list: its name, then its control.
func (a *App) parameter(t nui.Theme, p *page, control showcase.Control) {
	c := ui.Current()
	label := func() string { return a.local(control.Label) }
	view := func() ui.Element {
		e := showcaseui.Parameter{Control: control, Label: label, Value: func() any { return p.quickValue(control) }, ChoiceLabel: a.choice, MaxLength: 500, SwitchEnd: true,
			Set: func(v any) { c.Post(a.quick(p, control.Key, v)) },
		}.View(t)
		a.focusName(e, label)
		return e
	}
	if control.Kind == "boolean" {
		view().Style(s.MinHeight(32), s.MinWidth(0), s.Align(s.Center), s.Justify(s.SpaceBetween))
		return
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(12), s.MinHeight(32), s.MinWidth(0)).Children(func() {
		name := ui.Text(label).Style(s.Grow(1), s.MinWidth(0))
		view().LabelledBy(name).Style(s.Width(148), s.NoShrink(true))
	})
}
