package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/settings"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func main() {
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		state := settings.New()
		window := mygo.NewWindow(mygo.WindowOptions{Title: "NuxtUI Go settings", Width: 960, Height: 900, Content: ui.View(state.View)})
		window.OnHide(func() { window.Update(state.Deactivate) })
		window.OnClosed(state.Dispose)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
