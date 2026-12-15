package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func (n fieldNode) image(t nui.Theme) {
	problem := ui.NewSignal("")
	var ticket int
	var cancel func()
	stop := func() {
		ticket++
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stop)
	ui.Watch(n.p.active.Get, func(*example, *example) { stop(); problem.Set("") })
	ui.Watch(n.stringValue, func(string, string) { stop(); problem.Set("") })
	ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
		nui.Button(t, n.label("inputFile"), func() nui.ButtonOptions {
			return nui.ButtonOptions{
				Leading: lucide.Image(), Size: nui.SM, Variant: nui.Outline, Disabled: n.disabled() || n.Host.PickImage == nil,
			}
		}).OnClick(func() {
			stop()
			request, run := ticket, n.p.active.Peek()
			problem.Set("")
			cancel = n.Host.PickImage(func(data, msg string) {
				n.c.Post(func() {
					if n.page.Peek() != n.p || run != n.p.active.Peek() || ticket != request {
						return
					}
					problem.Set(msg)
					if data != "" && msg == "" {
						n.set(data)
					}
				})
			})
		})
		nui.Button(t, n.label("clear"), func() nui.ButtonOptions {
			return nui.ButtonOptions{Size: nui.SM, Variant: nui.Ghost, Color: nui.Neutral, Disabled: n.disabled()}
		}).OnClick(func() { stop(); n.set(nil); problem.Set("") })
	})
	ui.Show(func() bool { return problem.Get() != "" }, func() {
		ui.Text(func() string { return n.text(problem.Get()) }).Role(ui.RoleAlert).Style(s.MinWidth(0))
	})
}
