// Minimal demonstrates creating a window, applying a theme, and handling a button click.
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func main() {
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		count := ui.NewSignal(0)
		mygo.NewWindow(mygo.WindowOptions{
			Title: "NuxtUI Go minimal", Width: 480, Height: 240,
			Content: ui.View(func() {
				theme := nui.App(nui.DefaultApp())
				nui.Container(theme, nui.ContainerOptions{}, func() {
					ui.Textf("Saved %d times", count)
					nui.Button(theme, "Save", nui.ButtonOptions{}).
						OnClick(func() { count.Update(func(n int) int { return n + 1 }) })
				}).Style(s.PaddingY(24))
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
