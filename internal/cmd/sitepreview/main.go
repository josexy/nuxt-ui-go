// Sitepreview runs one website example on the desktop or in a browser.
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

// app is the preview window's model. The example's view follows config; a
// reset makes a new example, which run's change shows in place of the old.
type app struct {
	demo    showcase.Demo
	config  showcase.Config
	example preview.Example
	run     *ui.Signal[int]
	window  *mygo.Window
	closed  bool
}

func (a *app) view() {
	theme := nui.App(a.config.Theme)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16), theme.Style(func(t nui.Tokens) s.Attr {
		return s.Background(t.Background)
	})).Children(func() {
		ui.DynamicOn(a.run.Get, func(int) { a.example.View(theme, a.config) })
	})
}

func main() {
	id := "button"
	if len(os.Args) > 1 {
		id = os.Args[1]
	}
	demo, ok := showcase.Find(id)
	if !ok {
		log.Fatalf("unknown or not yet migrated component %q", id)
	}
	settings, err := demo.Normalize(showcase.Settings{})
	if err != nil {
		log.Fatal(err)
	}
	example, err := preview.New(id)
	if err != nil {
		log.Fatal(err)
	}
	a := &app{demo: demo, config: demo.NewConfig(settings), example: example, run: ui.NewSignal(0)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale(settings.Locale)
		a.window = mygo.NewWindow(mygo.WindowOptions{Title: demo.Name + " · NuxtUI Go", Width: 760, Height: demo.Height, Content: ui.View(a.view)})
		a.example.SetWindow(a.window)
		a.window.OnClosed(func() { a.closed = true; a.example.Dispose() })
		connect(a)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
