package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/databrowser"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func main() {
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		state := databrowser.New(10000)
		window := mygo.NewWindow(mygo.WindowOptions{Title: "NuxtUI Go data browser", Width: 1100, Height: 800, Content: ui.View(state.View)})
		window.OnHide(func() { window.Update(state.Deactivate) })
		window.OnClosed(state.Dispose)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
