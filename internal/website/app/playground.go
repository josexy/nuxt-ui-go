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
	ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
		headings["preview"] = title(t, a.label("preview"), 2, 21).Style(s.Grow(1))
		nui.Button(t, a.label("reset"), nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Outline, Leading: lucide.RotateCcw(), Size: nui.SM}).OnClick(func() { a.restart(p, true) })
	})
	nui.Card(t, nui.CardOptions{Header: func() { a.palettes(t) }}, func() {
		a.live(t, p)
		ui.Show(func() bool { return p.problem.Get() != "" }, func() {
			ui.Text(func() string { return a.text("invalidSettings") + " · " + p.problem.Get() }).Role(ui.RoleAlert).Style(s.MinWidth(0), t.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Error) }))
		})
		nui.Separator(t, nui.SeparatorOptions{})
		headings["parameters"] = title(t, a.label("parameters"), 3, 17).Style(s.MarginTop(8))
		note(t, a.label("parameterHint"))
		a.parameters(t, p)
		a.allFields(t, p)
		a.eventLog(t, p)
	}).Style(s.NoShrink(true))
	headings["code"] = title(t, a.label("code"), 2, 21)
	a.codePanel(t, p)
	a.reference(t, p, headings)
	note(t, a.label("platformNote"))
}

func (a *App) palettes(t nui.Theme) {
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(14)).Children(func() {
		palette := func(label string, v *ui.Signal[string], names []string) {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				note(t, a.label(label)).Style(s.FontSize(13))
				nui.Select(t, v, showcaseui.PaletteChoices(names), func() nui.SelectOptions { return nui.SelectOptions{Label: a.text(label), Size: nui.SM} }).Style(s.Width(124))
			})
		}
		palette("primary", a.primary, showcase.PrimaryColors())
		palette("neutral", a.neutral, nui.NeutralPaletteNames())
	})
}
func (a *App) live(t nui.Theme, p *page) {
	c := ui.Current()
	area := ui.Column().Style(s.Height(float32(p.demo.Height)), s.NoShrink(true), s.MinWidth(0))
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
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16), s.PaddingY(16), s.MinWidth(0)).Children(func() { run.view.View(local, run.config.WithCommandScope(area.FocusWithin)) })
			}).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0))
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
func (a *App) parameters(t nui.Theme, p *page) {
	c := ui.Current()
	ui.Row().Style(s.Wrap(true), s.Gap(16), s.MinWidth(0), s.Align(s.Start)).Children(func() {
		for _, control := range p.demo.Controls {
			label := func() string { return a.local(control.Label) }
			ui.Column().Style(s.Basis(196), s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
				if control.Kind != "boolean" {
					ui.Text(label).Style(s.FontWeight(500))
				}
				note(t, func() string { return control.Key }).Style(s.FontSize(12), s.Font(nui.Light().MonoFont))
				controlView := showcaseui.Parameter{Control: control, Label: label, Value: func() any { return p.quickValue(control) }, ChoiceLabel: a.choice, MaxLength: 500,
					Set: func(v any) { c.Post(a.quick(p, control.Key, v)) },
				}.View(t).Style(s.Width(s.Fill), s.MinWidth(0))
				a.focusName(controlView, label)
			})
		}
	})
}
