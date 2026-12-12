// Command search keeps remote requests, cancellation and publications in the app.
package main

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type application struct {
	open                    *ui.Signal[bool]
	query, parent, selected *ui.Signal[string]
	results                 *ui.Signal[nui.CommandResults]
}

func newApplication() *application {
	return &application{open: ui.NewSignal(false), query: ui.NewSignal(""), parent: ui.NewSignal(""), selected: ui.NewSignal(""), results: ui.NewSignalFunc(nui.CommandResults{}, nil)}
}

type request struct {
	open          bool
	query, parent string
}
type fetchCommands func(context.Context, string, string) ([]nui.CommandAction, error)

// mountSearch belongs to this component instance. Real services must respect
// ctx cancellation; only immutable results cross back to the UI thread.
func (a *application) mountSearch(fetch fetchCommands) {
	c := ui.Current()
	var cancel context.CancelFunc
	version, closed := 0, false
	stop := func() {
		version++
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(func() { closed = true; stop() })
	ui.Watch(func() request { return request{a.open.Get(), a.query.Get(), a.parent.Get()} }, func(r, _ request) {
		stop()
		if !r.open {
			return
		}
		ctx, stopRequest := context.WithCancel(context.Background())
		cancel = stopRequest
		generation := version
		a.results.Set(nui.CommandResults{Query: r.query, Parent: r.parent, Pending: true})
		go func() {
			items, err := fetch(ctx, r.query, r.parent)
			c.Post(func() {
				// The generation also rejects an earlier request for the same text.
				if closed || ctx.Err() != nil || generation != version {
					return
				}
				result := nui.CommandResults{Query: r.query, Parent: r.parent, Items: items}
				if err != nil {
					result.Error = err.Error()
					result.Items = nil
				}
				a.results.Set(result)
			})
		}()
	})
}

// Replace this simulated service with a request that uses ctx, for example
// http.NewRequestWithContext. It filters its own data, independently of nui.
func fetch(ctx context.Context, query, parent string) ([]nui.CommandAction, error) {
	timer := time.NewTimer(250 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
	}
	items := []nui.CommandAction{{ID: "save", Label: "Save workspace", Group: "Workspace"}, {ID: "settings", Label: "Appearance", Group: "Preferences", Children: []nui.CommandAction{{ID: "light", Label: "Light workspace"}, {ID: "dark", Label: "Dark workspace"}}}}
	if parent == "settings" {
		items = items[1].Children
	}
	filtered := []nui.CommandAction{}
	for _, item := range items {
		if strings.Contains(strings.ToLower(item.Label), strings.ToLower(query)) {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

func main() {
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Application-owned command search", Width: 760, Height: 620, Content: ui.View(func() {
			a := newApplication()
			a.mountSearch(fetch)
			th := nui.App(nui.DefaultApp())
			ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
				nui.Button(th, "Open commands", nui.ButtonOptions{}).OnClick(func() { a.open.Set(true) })
				ui.Text(a.selected)
			})
			nui.CommandPalette(th, a.open, a.query, []nui.CommandAction{}, nui.CommandPaletteOptions{Title: "Workspace commands", Results: a.results, OnParentChange: a.parent.Set, OnSelect: a.selected.Set})
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
