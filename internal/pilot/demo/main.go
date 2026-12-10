// Demo shows the MyGo 1.0 pilot of nui in a window: buttons, check boxes,
// switches and a modal, with controls that change the theme, the options and
// the language while the window runs.
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	"github.com/josexy/nuxt-ui-go/internal/pilot/nui"
)

func main() {
	app := newModel()
	mygo.App.SetLanguages("en", "zh-Hans")
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "NuxtUI Go · MyGo 1.0 pilot", Width: 760, Height: 620,
			Content: ui.View(app.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// model is the app's state, shared by its windows.
type model struct {
	config                       *ui.Signal[nui.AppConfig]
	dark, red, saving, open      *ui.Signal[bool]
	remember, subscribe, terms   *ui.Signal[bool]
	notifications, sync, chinese *ui.Signal[bool]
	saves                        *ui.Signal[int]
}

func newModel() *model {
	return &model{
		config: ui.NewSignalFunc(nui.DefaultApp(), nil),
		dark:   ui.NewSignal(false), red: ui.NewSignal(false), saving: ui.NewSignal(false), open: ui.NewSignal(false),
		remember: ui.NewSignal(true), subscribe: ui.NewSignal(false), terms: ui.NewSignal(false),
		notifications: ui.NewSignal(true), sync: ui.NewSignal(false), chinese: ui.NewSignal(false),
		saves: ui.NewSignal(0),
	}
}

var (
	page = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(20))
	row  = s.Of(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(8), s.Align(s.Center))
	col  = s.Of(s.Gap(10))
)

// config is the configuration the controls ask for.
func (m *model) applyConfig() {
	m.config.Update(func(a nui.AppConfig) nui.AppConfig {
		a.Mode = nui.LightMode
		if m.dark.Peek() {
			a.Mode = nui.DarkMode
		}
		pal := nui.DefaultPalettes()
		if m.red.Peek() {
			pal.Primary = nui.RedPalette()
		}
		a.Light, a.Dark = nui.NewTokens(false, pal), nui.NewTokens(true, pal)
		return a
	})
}

func (m *model) view() {
	theme := nui.App(m.config)
	ui.Column().Style(page).Children(func() {
		Showcase(theme, m)
		ui.Text("Controls").Style(theme.Style(func(t nui.Tokens) s.Attr { return s.Of(s.TextColor(t.Muted), s.FontSize(12)) }))
		ui.Row().Style(row, s.Gap(16)).Children(func() {
			nui.Switch(theme, m.dark, nui.SwitchOptions{Label: "Dark", OnChange: func(bool) { m.applyConfig() }})
			nui.Switch(theme, m.red, nui.SwitchOptions{Label: "Red primary", OnChange: func(bool) { m.applyConfig() }})
			nui.Switch(theme, m.saving, nui.SwitchOptions{Label: "Saving"})
			nui.Switch(theme, m.chinese, nui.SwitchOptions{Label: "中文", OnChange: func(on bool) {
				if on {
					mygo.App.SetLocale("zh-Hans")
				} else {
					mygo.App.SetLocale("en")
				}
			}})
		})
	})
}

// showcasePage is the showcase alone, as the render test draws it.
func (m *model) showcasePage() {
	theme := nui.App(m.config)
	ui.Column().Style(page).Children(func() { Showcase(theme, m) })
}

// Showcase is what the pilot migrated, the same as the render test draws
// before and after MyGo 1.0.
func Showcase(theme nui.Theme, m *model) {
	ui.Row().Style(row).Children(func() {
		nui.Button(theme, func() string {
			if m.saving.Get() {
				return "Saving"
			}
			return "Save"
		}, func() nui.ButtonOptions {
			return nui.ButtonOptions{Loading: m.saving.Get(), Leading: lucide.Check()}
		}).OnClick(func() { m.saves.Update(func(n int) int { return n + 1 }) })
		nui.Button(theme, "Outline", nui.ButtonOptions{Variant: nui.Outline})
		nui.Button(theme, "Soft", nui.ButtonOptions{Variant: nui.Soft})
		nui.Button(theme, "Subtle", nui.ButtonOptions{Variant: nui.Subtle})
		nui.Button(theme, "Ghost", nui.ButtonOptions{Variant: nui.Ghost})
		nui.Button(theme, "Link", nui.ButtonOptions{Variant: nui.LinkVariant})
		nui.Button(theme, "Neutral", nui.ButtonOptions{Color: nui.Neutral})
		nui.Button(theme, "Delete", nui.ButtonOptions{Color: nui.Error, Variant: nui.Soft, Trailing: lucide.Trash()})
		nui.Button(theme, "", nui.ButtonOptions{AccessibleLabel: "Add", Leading: lucide.Plus(), Variant: nui.Outline, Color: nui.Neutral})
		nui.Button(theme, "Settings…", nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Subtle}).OnClick(func() { m.open.Set(true) })
	})
	ui.Textf("Saved %d times", m.saves).Style(theme.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Muted) }))
	ui.Row().Style(row, s.Gap(32), s.Align(s.Start)).Children(func() {
		ui.Column().Style(col).Children(func() {
			nui.Checkbox(theme, m.remember, nui.CheckboxOptions{Label: "Remember me", Description: "Stay signed in on this device."})
			nui.Checkbox(theme, m.subscribe, nui.CheckboxOptions{Label: "Subscribe", Color: nui.Secondary})
			nui.Checkbox(theme, m.terms, func() nui.CheckboxOptions {
				return nui.CheckboxOptions{Label: "Accept the terms", Invalid: !m.terms.Get()}
			})
		})
		ui.Column().Style(col).Children(func() {
			nui.Switch(theme, m.notifications, nui.SwitchOptions{Label: "Notifications", Description: "Mentions and replies."})
			nui.Switch(theme, m.sync, func() nui.SwitchOptions { return nui.SwitchOptions{Label: "Sync", Loading: m.saving.Get()} })
		})
	})
	nui.Modal(theme, m.open, nui.ModalOptions{
		Title: "Settings", Description: "Changes apply to this device.",
		Footer: func() {
			nui.Button(theme, "Cancel", nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Outline}).OnClick(func() { m.open.Set(false) })
			nui.Button(theme, "Save", nui.ButtonOptions{}).OnClick(func() { m.open.Set(false) })
		},
	}, func() {
		nui.Switch(theme, m.notifications, nui.SwitchOptions{Label: "Notifications"})
		nui.Checkbox(theme, m.remember, nui.CheckboxOptions{Label: "Remember me"})
	})
}
