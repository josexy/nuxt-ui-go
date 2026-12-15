package app

import (
	"cmp"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcaseui"
	site "github.com/josexy/nuxt-ui-go/internal/website"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

const directoryWidth = 900

func (a *App) text(k string) string         { return a.Route.Get().Text(k) }
func (a *App) label(k string) func() string { return func() string { return a.text(k) } }
func (a *App) local(s showcase.Text) string { return a.Route.Get().Local(s) }
func (a *App) goTo(id string)               { a.Navigate(a.Route.Peek().Page(id)) }
func (a *App) open(address string) {
	if a.Host.Open != nil {
		a.Host.Open(address)
	}
}

func siteTheme(mode string, reduced bool) nui.AppConfig {
	cfg := nui.DefaultApp()
	cfg.Mode = map[string]nui.Mode{"dark": nui.DarkMode, "light": nui.LightMode}[mode]
	cfg.DisableAnimations = reduced
	// Reserve the example's accent for the example. The darker foreground
	// keeps green links and controls legible against white documentation.
	green, slate := nui.GreenPalette(), nui.SlatePalette()
	cfg.Light.Primary = green.Shade(700)
	cfg.Light.Muted = slate.Shade(600)
	cfg.Light.Dimmed = slate.Shade(600)
	cfg.Light.BorderAccented = slate.Shade(500)
	cfg.Dark.BorderAccented = slate.Shade(400)
	cfg.Dark.Dimmed = slate.Shade(400)
	return cfg
}

func (a *App) View() {
	c := ui.Current()
	t := nui.App(func() nui.AppConfig { return siteTheme(a.mode.Get(), c.Preferences().ReduceMotion) })
	ui.Watch(a.appearance, func(v, old appearance) {
		if old.mode != "" {
			a.changeAppearance()
		}
		if a.Host.Appearance != nil && v.mode != old.mode {
			a.Host.Appearance(v.mode)
		}
	})
	ui.Watch(a.Route.Get, func(r, _ site.Route) {
		if a.Host.Present == nil {
			return
		}
		title, desc := r.Text("overview"), r.Count("heroDescription", len(a.Demos))
		if r.ID != "" {
			d := a.Demos[a.Index[r.ID]]
			title, desc = d.Name, r.Local(d.Description)
		}
		a.Host.Present(r, title+" · NuxtUI Go", desc)
	})
	var trigger ui.Element
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), t.Style(func(v nui.Tokens) s.Attr {
		return s.Of(s.Background(v.Background), s.TextColor(v.Text), s.Font(v.Font), s.FontSize(14))
	})).Children(func() {
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() { a.searchOpen.Set(true) })
		a.header(t, &trigger)
		a.toasts(t)
		ui.Watch(a.sidebar.Open.Get, func(open, was bool) {
			if a.Host.Announce != nil && open != was {
				key := "menuCollapsed"
				if open {
					key = "menuExpanded"
				}
				a.Host.Announce(a.Route.Peek().Text(key))
			}
		})
		ui.Watch(a.searchOpen.Get, func(open, was bool) {
			if a.Host.InputName != nil && open != was {
				if open {
					a.Host.InputName(a.Route.Peek().Text("searchLabel"))
				} else {
					a.Host.InputName("")
				}
			}
		})
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Align(s.Stretch)).Children(func() {
			a.directory(t, &trigger)
			ui.DynamicOn(a.page.Get, func(p *page) { a.content(t, p) })
		})
	})
}
func (a *App) header(t nui.Theme, trigger *ui.Element) {
	size := ui.Current().Size()
	small := func() bool { return size.Get().Width < directoryWidth }
	nui.HeaderLayout(t, nui.HeaderOptions{Leading: func(t nui.Theme) {
		ui.Show(func() bool { return size.Get().Width < directoryWidth }, func() {
			nui.Button(t, "", func() nui.ButtonOptions {
				return nui.ButtonOptions{Leading: lucide.Menu(), Variant: nui.Ghost, Color: nui.Neutral, AccessibleLabel: a.text("openMenu"), Square: true}
			}).Ref(trigger).Expanded(a.sidebar.Open.Get).OnClick(func() { a.sidebar.Open.Set(true) })
		})
		nui.Button(t, "NuxtUI Go", func() nui.ButtonOptions {
			if small() {
				return nui.ButtonOptions{Variant: nui.Ghost, Size: nui.SM, Decoration: nui.Decoration{Slots: nui.Slots{nui.Label: s.Of(s.FontWeight(700), s.FontSize(16))}}}
			}
			return nui.ButtonOptions{Leading: lucide.Braces(), Variant: nui.Ghost, Size: nui.LG, Decoration: nui.Decoration{Slots: nui.Slots{nui.Label: s.Of(s.FontWeight(700), s.FontSize(18))}}}
		}).OnClick(func() { a.goTo("") })
	}, Actions: func(t nui.Theme) {
		nui.Button(t, func() string {
			if small() {
				return ""
			}
			return a.text("search") + "    " + cmp.Or(a.Host.Shortcut, "Ctrl K")
		}, func() nui.ButtonOptions {
			return nui.ButtonOptions{Variant: nui.Subtle, Color: nui.Neutral, Leading: lucide.Search(), AccessibleLabel: a.text("search"), Square: small()}
		}).OnClick(func() { a.searchOpen.Set(true) })
		nui.Button(t, func() string {
			if a.Route.Get().Lang == site.Chinese {
				return "EN"
			}
			return "中文"
		}, nui.ButtonOptions{Variant: nui.Ghost, Color: nui.Neutral}).OnClick(func() { a.Navigate(a.Route.Peek().OtherLanguage()) })
		ui.Show(small, func() {
			nui.Button(t, "", func() nui.ButtonOptions {
				icon := lucide.Monitor()
				if a.mode.Get() == "dark" {
					icon = lucide.Moon()
				} else if a.mode.Get() == "light" {
					icon = lucide.Sun()
				}
				return nui.ButtonOptions{Leading: icon, Square: true, AccessibleLabel: a.text("appearance"), Color: nui.Neutral, Variant: nui.Ghost}
			}).OnClick(func() {
				a.mode.Set(map[string]string{"system": "light", "light": "dark", "dark": "system"}[a.mode.Peek()])
			})
			nui.Button(t, "", func() nui.ButtonOptions {
				return nui.ButtonOptions{AccessibleLabel: a.text("github") + " " + a.text("newTab"), Leading: lucide.GitBranch(), Color: nui.Neutral, Variant: nui.Ghost, Square: true}
			}).OnClick(func() { a.open(site.Repository) })
		}, func() {
			nui.Select(t, a.mode, func() []nui.Option[string] {
				return []nui.Option[string]{{Value: "system", Label: a.text("themeSystem"), Icon: lucide.Monitor()}, {Value: "light", Label: a.text("themeLight"), Icon: lucide.Sun()}, {Value: "dark", Label: a.text("themeDark"), Icon: lucide.Moon()}}
			}, func() nui.SelectOptions { return nui.SelectOptions{Label: a.text("appearance"), Variant: nui.Ghost} }).Style(s.Width(132))
			nui.Link(t, "GitHub", nui.LinkOptions{URL: site.Repository})
		})
	}}).Style(s.Dynamic(func() s.Attr {
		if small() {
			return s.Of(s.PaddingX(6), s.Gap(0))
		}
		return s.PaddingX(18)
	}))
	a.searchDialog(t)
}

func (a *App) focusName(el ui.Element, label func() string) {
	if a.Host.InputName == nil {
		return
	}
	ui.Watch(func() string {
		if el.FocusWithin() {
			return label()
		}
		return ""
	}, func(name, prev string) {
		if name != "" || prev != "" {
			a.Host.InputName(name)
		}
	})
}

func (a *App) searchDialog(t nui.Theme) {
	actions := func() []nui.CommandAction {
		return showcaseui.Commands(a.Demos, a.search.Get(), a.text, a.local, a.goTo)
	}
	nui.CommandPalette(t, a.searchOpen, a.search, actions, func() nui.CommandPaletteOptions {
		return nui.CommandPaletteOptions{DisableShortcut: true, Title: a.text("searchTitle"), Placeholder: a.text("searchLabel"), EmptyText: a.text("noResults"), IgnoreFilter: true, PreserveGroupOrder: true, SearchExecution: nui.SearchImmediate}
	})
}

func (a *App) directory(t nui.Theme, trigger *ui.Element) {
	nui.Sidebar(t, a.collapsed, func() nui.SidebarOptions {
		return nui.SidebarOptions{State: a.sidebar, Title: a.text("components"), NavigationKey: a.Route.Get().ID,
			Width: nui.Set(float32(248)), Breakpoint: nui.Set(float32(directoryWidth)), Toggle: nui.Set(false), Collapsible: nui.Set(false), ReturnFocus: trigger}
	}, func(t nui.Theme, compact func() bool) {
		current := func() string {
			if id := a.Route.Get().ID; id != "" {
				return id
			}
			return "home"
		}
		items := func() []nui.NavigationItem {
			list := []nui.NavigationItem{{ID: "home", Label: a.text("overview"), Icon: lucide.LayoutGrid()}}
			return append(list, showcaseui.Navigation(a.Demos, "", a.text, nil)...)
		}
		menu := showcaseui.Directory(t, current, items, compact, a.label("components"), func(id string) {
			if id == "home" {
				id = ""
			}
			a.goTo(id)
		})
		a.revealCurrent(menu, current)
	}).Label(a.label("components"))
}
func (a *App) footer(t nui.Theme) {
	nui.FooterLayout(t, func() nui.FooterOptions {
		return nui.FooterOptions{Text: fmt.Sprintf("%s   ·   MyGo %s", a.text("footer"), a.Manifest.MyGo), Actions: func(t nui.Theme) { nui.Link(t, "GitHub", nui.LinkOptions{URL: site.Repository}) }}
	})
}

func title(t nui.Theme, text func() string, level int, size float32) ui.Element {
	return ui.Text(text).Role(ui.RoleHeading).Level(level).FocusRing(true).Style(s.FontSize(size), s.LineHeight(1.3), s.FontWeight(700), s.MinWidth(0), t.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Highlighted) }))
}
func note(t nui.Theme, text func() string) ui.Element {
	return ui.Text(text).Style(s.MinWidth(0), s.LineHeight(1.55), t.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Muted) }))
}
