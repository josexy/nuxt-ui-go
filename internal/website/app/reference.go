package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	site "github.com/josexy/nuxt-ui-go/internal/website"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func (a *App) reference(t nui.Theme, p *page, headings map[string]ui.Element) {
	headings["usage"] = title(t, a.label("usage"), 2, 21).Style(s.MarginTop(14))
	guide := func(part func(site.Route) string) {
		markdown.View(func() string { return part(a.Route.Get()) }, &markdown.Options{Theme: &markdown.Theme{FontSize: 15}}).Style(s.MaxWidth(590), s.MinWidth(0))
	}
	guide(func(r site.Route) string { basics, _ := r.Guide(p.demo); return basics })
	nui.Collapsible(t, ui.NewSignal(false), func() nui.CollapsibleOptions {
		return nui.CollapsibleOptions{Label: a.text("moreDetails"), Icon: lucide.Info()}
	}, func(nui.Theme) {
		guide(func(r site.Route) string { _, details := r.Guide(p.demo); return details })
	})
	headings["api"] = title(t, a.label("api"), 2, 21).Style(s.MarginTop(14))
	id := p.demo.ID
	c := ui.Current()
	retry := ui.NewSignal(0)
	const (
		loading = iota
		ready
		failed
	)
	state := ui.NewSignal(loading)
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stop)
	ui.Watch(retry.Get, func(n, _ int) {
		stop()
		if _, ok := a.references[id]; ok {
			state.Set(ready)
			return
		}
		if a.Host.LoadAPI == nil || a.Manifest.API[id] == "" {
			state.Set(failed)
			return
		}
		state.Set(loading)
		cancel = a.Host.LoadAPI(a.Manifest.Base+a.Manifest.API[id], func(entries []site.Entry, err error) {
			c.Post(func() {
				if p != a.page.Peek() || retry.Peek() != n {
					return
				}
				if err != nil || len(entries) == 0 {
					state.Set(failed)
					return
				}
				a.references[id] = entries
				state.Set(ready)
			})
		})
	})
	ui.DynamicOn(state.Get, func(status int) {
		switch status {
		case loading:
			note(t, a.label("apiLoading"))
		case failed:
			note(t, a.label("apiError"))
			nui.Button(t, a.label("retry"), nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { retry.Set(retry.Peek() + 1) }).Style(s.AlignSelf(s.Start))
		case ready:
			for _, entry := range a.references[id] {
				a.declaration(t, entry)
			}
		}
	})
}

func (a *App) declaration(t nui.Theme, e site.Entry) {
	ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
		title(t, func() string { return e.Name }, 3, 18).Style(s.Grow(1))
		sourceName := func() string { return a.text("source") + " " + e.Name + " " + a.text("newTab") }
		source := nui.Button(t, a.label("source"), func() nui.ButtonOptions {
			return nui.ButtonOptions{AccessibleLabel: sourceName(), Variant: nui.LinkVariant, Trailing: lucide.ArrowUpRight()}
		}).OnClick(func() { a.open(e.SourceURL()) })
		a.focusName(source, sourceName)
	})
	// A struct's fields are its table. The source link has the declaration.
	if len(e.Fields) == 0 {
		codeBlock(t, func() string { return a.Route.Get().Named("signature", e.Name) }, func() string { return e.Signature }, 240)
		return
	}
	ui.DynamicOn(func() string { return a.Route.Get().Lang }, func(lang string) {
		r := site.Route{Lang: lang}
		columns := []nui.TableColumn[site.Field]{}
		field := func(key string, width float32, read func(site.Field) string) {
			columns = append(columns, nui.TableColumn[site.Field]{ID: key, Title: r.Text(key), Width: width, MinWidth: width, Fixed: true, Value: read, Cell: func(f site.Field) {
				line := ui.Text(read(f)).Style(s.MinWidth(0), s.FontSize(13), s.LineHeight(1.5)).Selectable()
				if key != "description" {
					line.Style(s.Font(nui.Light().MonoFont))
				}
			}})
		}
		field("field", 152, func(f site.Field) string { return f.Name })
		field("type", 250, func(f site.Field) string { return f.Type })
		field("description", 388, func(f site.Field) string { return r.Local(f.Description) })
		nui.Table(t, e.Fields, func(f site.Field) string { return f.Name }, columns, nui.TableOptions{Label: r.Named("fields", e.Name), Height: float32(min(480, 56+len(e.Fields)*48))}).Style(s.MinWidth(0), s.NoShrink(true))
	})
}
