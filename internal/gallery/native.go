// Package gallery hosts the component catalog in native windows.
package gallery

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcase/preview"
	"github.com/josexy/nuxt-ui-go/internal/showcaseui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// State belongs to one window. Cached examples keep application values, never
// their mounted elements or Context, when navigation unmounts a page.
type State struct {
	ActiveID, DirectorySearch    *ui.Signal[string]
	Mode, Primary, Neutral       *ui.Signal[string]
	Compact, Animations, Visible *ui.Signal[bool]
	Sidebar                      *nui.SidebarState
	SidebarCollapsed             *ui.Signal[bool]
	CommandsOpen                 *ui.Signal[bool]
	CommandQuery                 *ui.Signal[string]
	NewWindow                    func()
	pages                        map[string]*page
	window                       *mygo.Window
	disposed                     bool
}

type page struct {
	demo           showcase.Demo
	config         showcase.Config
	example        preview.Example
	controls       *ui.Signal[bool]
	parameterError *ui.Signal[string]
}

func New() *State {
	a := &State{ActiveID: ui.NewSignal("button"), DirectorySearch: ui.NewSignal(""), Mode: ui.NewSignal("light"), Primary: ui.NewSignal("green"), Neutral: ui.NewSignal("slate"), Compact: ui.NewSignal(false), Animations: ui.NewSignal(true), Visible: ui.NewSignal(true), Sidebar: nui.NewSidebarState(), SidebarCollapsed: ui.NewSignal(false), CommandsOpen: ui.NewSignal(false), CommandQuery: ui.NewSignal(""), pages: map[string]*page{}}
	a.prepare("button")
	return a
}

func (a *State) prepare(id string) *page {
	if p := a.pages[id]; p != nil {
		return p
	}
	demo, ok := findDemo(id)
	if !ok {
		return nil
	}
	settings, err := demo.Normalize(showcase.Settings{Primary: a.Primary.Peek(), Neutral: a.Neutral.Peek(), Mode: a.Mode.Peek(), Locale: "en"})
	if err != nil {
		panic(err)
	}
	example, err := a.newExample(id)
	if err != nil {
		panic(err)
	}
	example.SetWindow(a.window)
	example.SetHostedToastViewport(true)
	p := &page{demo: demo, config: demo.NewConfig(settings), example: example, controls: ui.NewSignal(false), parameterError: ui.NewSignal("")}
	a.pages[id] = p
	return p
}

func (a *State) Navigate(id string) bool {
	if a.disposed || a.prepare(id) == nil {
		return false
	}
	if a.ActiveID.Peek() != id {
		a.pages[a.ActiveID.Peek()].example.Deactivate()
	}
	a.ActiveID.Set(id)
	return true
}

// SetParameter validates a quick-parameter update before it reaches bindings.
// It is also used by the native controls and automation, on the UI thread.
func (a *State) SetParameter(key string, value any) error {
	p := a.pages[a.ActiveID.Peek()]
	settings := p.config.Settings()
	settings.Values[key] = value
	next, err := p.demo.Normalize(settings)
	if err == nil {
		p.config.Set(next)
	}
	return err
}

func (a *State) SetWindow(window *mygo.Window) {
	a.window = window
	for _, p := range a.pages {
		p.example.SetWindow(window)
	}
}

func (a *State) Deactivate() {
	a.pages[a.ActiveID.Peek()].example.Deactivate()
	a.Visible.Set(false)
	a.Sidebar.Open.Set(false)
	a.CommandsOpen.Set(false)
}
func (a *State) Activate() {
	if !a.disposed {
		a.Visible.Set(true)
	}
}
func (a *State) Dispose() {
	if a.disposed {
		return
	}
	a.disposed = true
	for _, p := range a.pages {
		p.example.Dispose()
	}
}

func (a *State) themeConfig() nui.AppConfig {
	p := nui.DefaultPalettes()
	if name := a.Primary.Get(); name != "black" {
		p.Primary, _ = nui.PaletteByName(name)
	}
	p.Neutral, _ = nui.PaletteByName(a.Neutral.Get())
	config := nui.AppConfig{Mode: map[string]nui.Mode{"light": nui.LightMode, "dark": nui.DarkMode, "system": nui.SystemMode}[a.Mode.Get()], Light: nui.NewTokens(false, p), Dark: nui.NewTokens(true, p), DisableAnimations: !a.Animations.Get()}
	if a.Primary.Get() == "black" {
		config.Light = config.Light.WithBlackPrimary()
		config.Dark = config.Dark.WithBlackPrimary()
	}
	if a.Compact.Get() {
		config.Light.Density = .8
		config.Dark.Density = .8
	}
	return config
}

func (a *State) View() {
	t := nui.App(a.themeConfig)
	c := ui.Current()
	size := c.Size()
	var directoryTrigger ui.Element
	ui.OnCleanup(a.Dispose)
	ui.Watch(func() string { return a.Mode.Get() + "/" + a.Primary.Get() + "/" + a.Neutral.Get() }, func(string, string) {
		for _, p := range a.pages {
			cfg := p.config.Settings()
			cfg.Mode = a.Mode.Peek()
			cfg.Primary = a.Primary.Peek()
			cfg.Neutral = a.Neutral.Peek()
			p.config.Set(cfg)
		}
	})
	type visibility struct {
		id    string
		shown bool
	}
	ui.Watch(func() visibility { return visibility{a.ActiveID.Get(), a.Visible.Get()} }, func(visibility, visibility) { nui.CloseToast(c, "") })
	var viewport showcase.Runtime
	viewport.Begin(t, func() {})
	nui.ToastViewport(t, func() nui.ToastViewportOptions {
		if a.ActiveID.Get() != "toast" {
			return nui.ToastViewportOptions{}
		}
		p := a.pages["toast"]
		return showcaseui.ToastOptions(p.config, &viewport)
	})
	a.commands(t)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		toolbar := ui.Row().Style(s.Wrap(true), s.Gap(8), s.Padding(12), s.Align(s.Center))
		ui.Watch(a.ActiveID.Get, func(id, _ string) {
			role := ui.RoleBanner
			if id == "header" {
				role = ui.RoleGroup
			}
			toolbar.Role(role)
		})
		toolbar.Children(func() {
			nui.Button(t, "", nui.ButtonOptions{AccessibleLabel: "Open component directory", Leading: lucide.Menu(), Variant: nui.Ghost, Square: true}).Ref(&directoryTrigger).OnClick(func() {
				if size.Peek().Width < directoryBreakpoint {
					a.Sidebar.Open.Set(!a.Sidebar.Open.Peek())
				}
				a.SidebarCollapsed.Set(false)
			})
			ui.Text("NuxtUI Go Gallery").Style(s.FontSize(18), s.FontWeight(600), s.NoShrink(true), s.MarginEnd(s.AutoMargin))
			nui.Button(t, "Search commands", nui.ButtonOptions{Variant: nui.Ghost, Leading: lucide.Search()}).OnClick(func() { a.CommandsOpen.Set(true) })
			a.themeControls(t)
			if a.NewWindow != nil {
				nui.Button(t, "New window", nui.ButtonOptions{Variant: nui.Outline}).OnClick(a.NewWindow)
			}
		})
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			a.directory(t, &directoryTrigger)
			ui.Show(a.Visible.Get, func() {
				ui.DynamicOn(a.ActiveID.Get, func(id string) {
					p := a.pages[id]
					body := ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
					if id != "main" {
						body.Role(ui.RoleMain)
					}
					body.Children(func() {
						nui.Container(t, nui.ContainerOptions{Padding: nui.Set(float32(20)), MaxWidth: nui.Set(float32(1120))}, func() {
							ui.Text(p.demo.Name).Role(ui.RoleHeading).Level(1).Style(s.FontSize(24), s.FontWeight(600))
							ui.Text(p.demo.Description.EN).Style(t.Style(func(v nui.Tokens) s.Attr { return s.TextColor(v.Muted) }))
							local := t.Derive(func(v nui.Tokens) nui.Tokens {
								config := p.config.Theme()
								config.DisableAnimations = config.DisableAnimations || v.Motion.Disabled
								result := config.Resolve(v.Dark, c.Preferences())
								result.Density = v.Density
								return result
							})
							nui.Themed(local, func() {
								box := ui.Column().Style(s.Padding(16), s.Gap(12), s.MinWidth(0))
								if strings.HasPrefix(id, "example/") {
									box.Style(s.Height(s.Fill))
								}
								box.Children(func() { p.example.View(local, p.config) })
							}).Style(s.MinWidth(0), s.Height(float32(p.demo.Height)), s.BorderWidth(1), t.Style(func(v nui.Tokens) s.Attr { return s.Of(s.BorderColor(v.Border), s.Radius(v.Radius)) }))
							if len(p.demo.Controls) > 0 {
								nui.Collapsible(t, p.controls, nui.CollapsibleOptions{Label: "Example parameters"}, func(t nui.Theme) { a.parameterControls(t, p) })
							}
							ui.Text(p.parameterError).Role(ui.RoleStatus)
							ui.Text(strings.ReplaceAll(p.demo.Note.EN, "`", "")).Style(s.MinWidth(0), t.Style(func(v nui.Tokens) s.Attr { return s.TextColor(v.Muted) }))
						}).Style(s.PaddingY(20))
					})
				})
			})
		})
		footer := ui.Text("Native components · Nuxt UI style").Style(s.Padding(10), s.FontSize(12))
		ui.Watch(a.ActiveID.Get, func(id, _ string) {
			role := ui.RoleContentInfo
			if id == "footer" {
				role = ui.RoleGroup
			}
			footer.Role(role)
		})
	})
}

const directoryBreakpoint float32 = 880

func directoryItems(query string, collapsed bool) []nui.NavigationItem {
	var icon *ui.SVG
	if collapsed {
		icon = lucide.Component()
	}
	return showcaseui.Navigation(directory, query, groupLabel, icon)
}

func (a *State) directory(t nui.Theme, trigger *ui.Element) {
	size := ui.Current().Size()
	nui.Sidebar(t, a.SidebarCollapsed, func() nui.SidebarOptions {
		return nui.SidebarOptions{Title: "Components", State: a.Sidebar, Resizable: true, MinWidth: nui.Set(float32(200)), MaxWidth: nui.Set(float32(360)), Breakpoint: nui.Set(directoryBreakpoint), Toggle: nui.Set(size.Get().Width >= directoryBreakpoint), ReturnFocus: trigger, NavigationKey: a.ActiveID.Get(), ToggleLabel: "Toggle gallery sidebar", ResizeLabel: "Resize gallery sidebar", HeaderContent: func(t nui.Theme, scope nui.SidebarScope) {
			ui.Show(func() bool { return !scope.Collapsed() || scope.Mobile() }, func() {
				nui.Input(t, a.DirectorySearch, nui.InputOptions{Label: "Search components", Placeholder: "Search…", Leading: lucide.Search(), Clearable: true})
			})
		}}
	}, func(t nui.Theme, compact func() bool) {
		items := func() []nui.NavigationItem { return directoryItems(a.DirectorySearch.Get(), compact()) }
		ui.Show(func() bool { return len(items()) == 0 }, func() { ui.Text("No matching components. Clear the search to browse all.") })
		showcaseui.Directory(t, a.ActiveID.Get, items, compact, func() string { return "Component directory" }, func(id string) { a.Navigate(id) })
	}).Label("Gallery sidebar")
}

func (a *State) themeControls(t nui.Theme) {
	nui.Select(t, a.Mode, showcaseui.Choices([]string{"light", "dark", "system"}), nui.SelectOptions{Label: "Appearance"}).Style(s.Width(110))
	nui.Select(t, a.Primary, showcaseui.PaletteChoices(showcase.PrimaryColors()), nui.SelectOptions{Label: "Primary color"}).Style(s.Width(115))
	nui.Select(t, a.Neutral, showcaseui.PaletteChoices(nui.NeutralPaletteNames()), nui.SelectOptions{Label: "Neutral color"}).Style(s.Width(105))
	nui.Switch(t, a.Animations, nui.SwitchOptions{Label: "Animations"})
	nui.Switch(t, a.Compact, nui.SwitchOptions{Label: "Compact"})
}

func (a *State) parameterControls(t nui.Theme, p *page) {
	for _, control := range p.demo.Controls {
		label := "Parameter " + control.Label.EN
		set := func(value any) {
			if err := a.SetParameter(control.Key, value); err != nil {
				p.parameterError.Set(err.Error())
			} else {
				p.parameterError.Set("")
			}
		}
		ui.Column().Style(s.Gap(4), s.MinWidth(0)).Children(func() {
			ui.Text(control.Label.EN).Style(s.FontWeight(500))
			showcaseui.Parameter{
				Control: control, Label: func() string { return label },
				Value: func() any { return p.config.Value(control.Key) }, Set: set,
			}.View(t)
		})
	}
}

func (a *State) commands(t nui.Theme) {
	actions := []nui.CommandAction{
		{ID: "appearance", Label: "Appearance", Children: []nui.CommandAction{
			{ID: "dark", Label: "Use dark theme", OnSelect: func() { a.Mode.Set("dark") }},
			{ID: "light", Label: "Use light theme", OnSelect: func() { a.Mode.Set("light") }},
		}},
	}
	components := showcaseui.Commands(directory, "", func(string) string { return "Components" }, nil, func(id string) { a.Navigate(id) })
	for i := range components {
		components[i].Label = "Open " + components[i].Label
	}
	actions = append(actions, components...)
	nui.CommandPalette(t, a.CommandsOpen, a.CommandQuery, actions, func() nui.CommandPaletteOptions {
		return nui.CommandPaletteOptions{Title: "Gallery commands", SearchExecution: nui.SearchImmediate, DisableShortcut: a.ActiveID.Get() == "command-palette", Disabled: !a.Visible.Get()}
	})
}
