package app

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcaseui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func (n fieldNode) callback(t nui.Theme) {
	mode := func() string {
		value, set := n.get()
		if !set {
			return "example"
		}
		if value == nil {
			return "none"
		}
		m, _ := object(value)["mode"].(string)
		return m
	}
	modes := append([]string{"example", "none"}, n.schema.Choices...)
	n.selectValue(t, modes, mode, func(choice string) {
		switch choice {
		case "example":
			n.put(nil, false)
			return
		case "none":
			n.set(nil)
			return
		}
		value := map[string]any{"mode": choice}
		switch choice {
		case "content":
			value["text"] = "Example"
		case "format":
			value["text"] = ""
			value["suffix"] = ""
			value["precision"] = float64(2)
			value["layout"] = "2006-01-02"
		case "result":
			results := make([]any, len(n.schema.Returns))
			for i, typ := range n.schema.Returns {
				results[i] = initial(schemas()[typ], true)
			}
			value["results"] = results
		}
		n.set(value)
	}, func(key string) string {
		switch key {
		case "example":
			return n.text("exampleBehavior")
		case "none":
			return n.text("none")
		}
		return n.text("callback_" + key)
	})
	ui.DynamicOn(mode, func(mode string) {
		field := func(key, label, kind string) {
			note(t, n.label(label))
			child := n.child(showcase.ValueField{Name: key})
			child.schema = showcase.ValueSchema{Kind: kind}
			child.control(t)
		}
		switch mode {
		case "content":
			field("text", "text", "text")
		case "format":
			field("text", "prefix", "text")
			field("suffix", "suffix", "text")
			if len(n.schema.Arguments) > 0 {
				switch n.schema.Arguments[0] {
				case "time.Time":
					field("layout", "dateFormat", "text")
				case "float32", "float64":
					field("precision", "precision", "integer")
				}
			}
		case "result":
			results := func() []any { return list(object(n.value())["results"]) }
			for i, typ := range n.schema.Returns {
				child := n
				child.depth++
				child.schema = schemas()[typ]
				child.path = fmt.Sprintf("%s.results[%d]", n.path, i)
				child.fallback = nil
				child.get = func() (any, bool) {
					items := results()
					if i >= len(items) {
						return nil, false
					}
					return items[i], true
				}
				child.put = func(v any, set bool) {
					items := slices.Clone(ui.Untrack(results))
					if !set {
						v = nil
					}
					items[i] = v
					n.set(withMember(object(ui.Untrack(n.value)), "results", items, true))
				}
				note(t, func() string { return typ })
				child.control(t)
			}
		}
	})
}

// The callback can arrive on a worker. Read signals only after returning
// to this window. Clear invalidates even reports already in the post queue.
func (a *App) receiver(c *ui.Context, p *page, run *example) func(string, []string) {
	return func(name string, args []string) {
		epoch := run.eventEpoch.Load()
		values := slices.Clone(args)
		c.Post(func() {
			if epoch == run.eventEpoch.Load() {
				a.report(p, run, name, values)
			}
		})
	}
}
func (a *App) clearEvents(p *page) {
	p.active.Peek().eventEpoch.Add(1)
	if len(p.events.Peek()) > 0 && a.Host.Announce != nil {
		a.Host.Announce("")
	}
	p.events.Set(nil)
}
func (a *App) eventLog(t nui.Theme, p *page) {
	ui.Show(func() bool { return len(p.events.Get()) > 0 }, func() {
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			title(t, a.label("events"), 3, 16).Style(s.Grow(1))
			nui.Button(t, a.label("clear"), nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Ghost, Size: nui.SM}).OnClick(func() { a.clearEvents(p) })
		})
		ui.Text(func() string { return strings.Join(p.events.Get(), "\n") }).Style(s.MinWidth(0), s.Font(nui.Light().MonoFont), s.FontSize(13), s.LineHeight(1.5)).Selectable()
	})
}

func (a *App) toasts(t nui.Theme) {
	c := ui.Current()
	current := func() *example {
		if p := a.page.Get(); p != nil {
			return p.active.Get()
		}
		return nil
	}
	ui.Watch(current, func(*example, *example) { nui.CloseToast(c, "") })
	local := t.Derive(func(tk nui.Tokens) nui.Tokens {
		if run := current(); run != nil && run.err == nil {
			return run.config.Theme().Resolve(tk.Dark, c.Preferences())
		}
		return tk
	})
	var viewport showcase.Runtime
	viewport.Begin(local, func() {})
	nui.ToastViewport(local, func() nui.ToastViewportOptions {
		if p := a.page.Get(); p != nil && p.demo.ID == "toast" && p.active.Get().err == nil {
			return showcaseui.ToastOptions(p.active.Get().config, &viewport)
		}
		return nui.ToastViewportOptions{}
	})
}
