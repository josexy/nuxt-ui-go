// Sitepreview runs one website example on the desktop.
package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcase/preview"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func main() {
	id := "button"
	if len(os.Args) > 1 {
		id = os.Args[1]
	}
	demo, ok := showcase.Find(id)
	if !ok {
		log.Fatalf("unknown component %q", id)
	}
	settings, err := demo.Normalize(showcase.Settings{})
	if err != nil {
		log.Fatal(err)
	}
	example, err := preview.New(id)
	if err != nil {
		log.Fatal(err)
	}
	config := demo.NewConfig(settings)
	view := func() {
		theme := nui.App(config.Theme)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16), theme.Style(func(t nui.Tokens) s.Attr { return s.Background(t.Background) })).Children(func() { example.View(theme, config) })
	}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale(settings.Locale)
		window := mygo.NewWindow(mygo.WindowOptions{Title: demo.Name + " · NuxtUI Go", Width: 760, Height: demo.Height, Content: ui.View(view)})
		example.SetWindow(window)
		window.OnClosed(example.Dispose)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
