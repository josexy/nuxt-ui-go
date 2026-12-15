package app

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcaseui"
	site "github.com/josexy/nuxt-ui-go/internal/website"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func (a *App) home(t nui.Theme) {
	size := ui.Current().Size()
	nui.Badge(t, a.label("brand"), nui.BadgeOptions{Variant: nui.Soft, Leading: lucide.Braces()}).Style(s.AlignSelf(s.Start))
	title(t, a.label("heroTitle"), 1, 42).Style(s.Dynamic(func() s.Attr {
		if size.Get().Width < 640 {
			return s.FontSize(30)
		}
		return s.FontSize(42)
	}))
	note(t, func() string { return a.Route.Get().Count("heroDescription", len(a.Demos)) }).Style(s.FontSize(17), s.MaxWidth(700))
	ui.Row().Style(s.Wrap(true), s.Gap(10), s.Align(s.Center)).Children(func() {
		nui.Button(t, a.label("start"), nui.ButtonOptions{Trailing: lucide.ArrowRight(), Size: nui.LG}).OnClick(func() { a.goTo("button") })
		nui.Button(t, "GitHub", nui.ButtonOptions{Trailing: lucide.ArrowUpRight(), Color: nui.Neutral, Variant: nui.Outline, Size: nui.LG}).OnClick(func() { a.open(site.Repository) })
	})
	title(t, a.label("quickStart"), 2, 22).Style(s.MarginTop(10))
	copyInstall := a.clipboard(func() string { return site.Install }, nil)
	ui.Row().Style(s.Align(s.Center), s.MinWidth(0), s.Padding(12), s.Gap(8), panel(t)).Children(func() {
		ui.Text(site.Install).Style(s.Grow(1), s.MinWidth(0), s.Font(nui.Light().MonoFont), s.FontSize(14)).Selectable()
		copyInstall.button(t, a)
	})
	copyInstall.failure(t, a)
	note(t, a.label("installNote"))
	a.homeExample(t)
	title(t, a.label("featuresTitle"), 2, 22).Style(s.MarginTop(14))
	note(t, a.label("featuresDescription"))
	ui.Row().Style(s.Wrap(true), s.Gap(24), s.MinWidth(0)).Children(func() {
		for _, key := range []string{"featureNative", "featurePreview", "featureFields", "featureCode"} {
			ui.Column().Style(s.Basis(320), s.Grow(1), s.Gap(6), s.MinWidth(0)).Children(func() {
				title(t, a.label(key), 3, 16)
				note(t, a.label(key+"Text"))
			})
		}
	})
	for _, category := range showcaseui.Categories {
		var group []showcase.Demo
		for _, d := range a.Demos {
			if d.Category == category {
				group = append(group, d)
			}
		}
		nui.Separator(t, nui.SeparatorOptions{}).Style(s.MarginTop(12))
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			title(t, a.label(category), 2, 22)
			nui.Badge(t, strconv.Itoa(len(group)), nui.BadgeOptions{Color: nui.Neutral, Variant: nui.Subtle})
		})
		for _, d := range group {
			ui.Row().Style(s.Gap(10), s.Wrap(true), s.MinWidth(0)).Children(func() {
				nui.Link(t, d.Name, nui.LinkOptions{Active: true}).Style(s.Width(158)).OnClick(func() { a.goTo(d.ID) })
				note(t, func() string { return a.local(d.Description) }).Style(s.Grow(1), s.Basis(240), s.MinWidth(0))
			})
		}
	}
}

// The introduction intentionally runs the catalog default, even after
// editing Button on its own page.
func (a *App) homeExample(t nui.Theme) {
	d := a.Demos[a.Index["button"]]
	cfg, code, err := a.prepare(d, showcase.Settings{})
	if err != nil {
		note(t, a.label("previewError"))
		return
	}
	p := &page{demo: d, valid: cfg}
	run := a.start(p)
	if run.err != nil {
		note(t, a.label("previewError"))
		return
	}
	ui.OnCleanup(run.view.Deactivate)
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(16), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Width(164), s.Gap(10), s.PaddingY(8)).Children(func() { run.view.View(t, run.config) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Basis(390)).Children(func() {
			codeBlock(t, a.label("fragment"), func() string { return code.snippet }, 182)
		})
	})
}
