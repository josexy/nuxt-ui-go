// Package app implements the interactive site. Browser and desktop tests
// share this model and view; the browser supplies only platform services.
package app

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcase/preview"
	site "github.com/josexy/nuxt-ui-go/internal/website"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type Host struct {
	PickImage  func(done func(data, problem string)) func()
	Shortcut   string
	InputName  func(string)
	LoadAPI    func(string, func([]site.Entry, error)) func()
	Push       func(site.Route)
	Present    func(site.Route, string, string)
	Appearance func(string)
	Open       func(string)
	Announce   func(string)
}

type App struct {
	skip *ui.Signal[int]
	site.Catalog
	Manifest               site.Manifest
	Host                   Host
	Window                 *mygo.Window
	Route                  *ui.Signal[site.Route]
	mode, primary, neutral *ui.Signal[string]
	sidebar                *nui.SidebarState
	collapsed, searchOpen  *ui.Signal[bool]
	search                 *ui.Signal[string]
	page                   *ui.Signal[*page]
	saved                  map[string]settings
	references             map[string][]site.Entry
	factory                func(string) (preview.Example, error)
	source                 func(showcase.Demo, showcase.Settings) (string, string, error)
}

type appearance struct{ mode, primary, neutral, lang string }
type settings struct {
	draft, valid showcase.Settings
	problem      string
	pending      bool
}
type program struct{ snippet, source string }
type example struct {
	eventEpoch atomic.Uint64
	view       preview.Example
	config     showcase.Config
	err        error
}
type page struct {
	demo     showcase.Demo
	bindings []showcase.Binding
	draft    *ui.Signal[showcase.Settings]
	valid    showcase.Settings
	program  *ui.Signal[program]
	problem  *ui.Signal[string]
	pending  *ui.Signal[bool]
	active   *ui.Signal[*example]
	tab      *ui.Signal[string] // "preview", "code" or "complete"
	events   *ui.Signal[[]string]
	revision uint64
}

func New(c site.Catalog, m site.Manifest, r site.Route, mode string, host Host) *App {
	if mode != "dark" && mode != "light" {
		mode = "system"
	}
	a := &App{skip: ui.NewSignal(1), Catalog: c, Manifest: m, Host: host,
		Route: ui.NewSignal(r), mode: ui.NewSignal(mode), primary: ui.NewSignal("green"), neutral: ui.NewSignal("slate"),
		sidebar: nui.NewSidebarState(), collapsed: ui.NewSignal(false), searchOpen: ui.NewSignal(false), search: ui.NewSignal(""),
		saved: map[string]settings{}, references: map[string][]site.Entry{}, factory: preview.New, source: showcase.Demo.Source}
	a.page = ui.NewSignal(a.visit(r.ID))
	return a
}

func (a *App) appearance() appearance {
	return appearance{a.mode.Get(), a.primary.Get(), a.neutral.Get(), a.Route.Get().Lang}
}

func (a *App) prepare(d showcase.Demo, input showcase.Settings) (showcase.Settings, program, error) {
	v := ui.Untrack(a.appearance)
	input.Mode, input.Primary, input.Neutral, input.Locale = v.mode, v.primary, v.neutral, v.lang
	cfg, err := d.Normalize(input)
	if err != nil {
		return cfg, program{}, err
	}
	// Save and Done are authored, non-replaceable actions in Modal, Drawer
	// and Slideover. The CommandPalette footer contains no such exit.
	if d.ID == "command-palette" {
		modal := object(object(cfg.Options["CommandPaletteOptions"])["Modal"])
		closeButton := object(modal["Close"])
		if modal["Dismissible"] == false && (modal["CloseButton"] == false || closeButton["Disabled"] == true || closeButton["Loading"] == true) {
			return cfg, program{}, fmt.Errorf("%s", (site.Route{Lang: cfg.Locale}).Text("exitRequired"))
		}
	}
	snippet, source, err := a.source(d, cfg)
	return cfg, program{snippet, source}, err
}

func (a *App) visit(id string) *page {
	if id == "" {
		return nil
	}
	d := a.Demos[a.Index[id]]
	saved, ok := a.saved[id]
	valid, code, err := a.prepare(d, saved.valid)
	if err != nil {
		panic(fmt.Sprintf("invalid catalog example %s: %v", id, err))
	}
	if !ok {
		saved.draft = valid
	}
	p := &page{demo: d, bindings: d.Bindings(), draft: ui.NewSignalFunc(saved.draft, nil), valid: valid, program: ui.NewSignal(code),
		problem: ui.NewSignal(saved.problem), pending: ui.NewSignal(saved.pending), tab: ui.NewSignal("preview"), events: ui.NewSignalFunc([]string(nil), slices.Equal)}
	p.active = ui.NewSignal(a.start(p))
	return p
}

func (a *App) start(p *page) *example {
	v, err := a.factory(p.demo.ID)
	run := &example{view: v, err: err}
	if err == nil {
		run.config = p.demo.NewConfig(p.valid)
		v.SetWindow(a.Window)
		v.SetHostedToastViewport(true)
	}
	return run
}
func (a *App) SetWindow(w *mygo.Window) {
	a.Window = w
	if p := a.page.Peek(); p != nil && p.active.Peek().view != nil {
		p.active.Peek().view.SetWindow(w)
	}
}

func (p *page) stop() {
	p.revision++
	if v := p.active.Peek().view; v != nil {
		v.Deactivate()
	}
}

func (a *App) Skip()                 { a.skip.Set(a.skip.Peek() + 1) }
func (a *App) Navigate(r site.Route) { a.navigate(r, true) }
func (a *App) Restore(r site.Route)  { a.navigate(r, false) }
func (a *App) navigate(r site.Route, push bool) {
	if _, ok := a.Index[r.ID]; r.ID != "" && !ok {
		return
	}
	a.searchOpen.Set(false)
	a.sidebar.Open.Set(false)
	old := a.Route.Peek()
	if r == old {
		return
	}
	if old.ID != r.ID {
		if p := a.page.Peek(); p != nil {
			a.saved[old.ID] = settings{p.draft.Peek(), p.valid, p.problem.Peek(), p.pending.Peek()}
			p.stop()
		}
	}
	a.Route.Set(r)
	if old.ID != r.ID {
		next := a.visit(r.ID)
		a.page.Set(next)
		if next != nil && next.pending.Peek() {
			a.apply(next, next.draft.Peek())
		}
	}
	if push && a.Host.Push != nil {
		a.Host.Push(r)
	}
}

func (a *App) restart(p *page, reset bool) {
	p.stop()
	if reset {
		defaults, code, err := a.prepare(p.demo, showcase.Settings{})
		if err != nil {
			p.problem.Set(err.Error())
			return
		}
		delete(a.saved, p.demo.ID)
		p.valid = defaults
		p.draft.Set(defaults)
		p.program.Set(code)
		p.problem.Set("")
	}
	p.pending.Set(false)
	a.clearEvents(p)
	p.active.Set(a.start(p))
}

func (a *App) changeAppearance() {
	p := a.page.Peek()
	if p == nil {
		return
	}
	valid, code, err := a.prepare(p.demo, p.valid)
	if err != nil {
		p.problem.Set(err.Error())
		return
	}
	p.confirm(valid, code)
}

func (p *page) confirm(cfg showcase.Settings, code program) {
	if run := p.active.Peek(); run.view != nil {
		run.config.Set(cfg)
	}
	p.valid = cfg
	p.program.Set(code)
}
func (a *App) apply(p *page, draft showcase.Settings) {
	valid, code, err := a.prepare(p.demo, draft)
	p.pending.Set(false)
	if err != nil {
		p.problem.Set(err.Error())
		return
	}
	p.confirm(valid, code)
	p.problem.Set("")
}

// edit returns the work to post after publishing the pending state. A second
// edit or unmount invalidates it before any expensive source formatting.
func (a *App) edit(p *page, draft showcase.Settings) func() {
	p.revision++
	revision := p.revision
	p.draft.Set(draft)
	p.pending.Set(true)
	p.problem.Set("")
	return func() {
		if a.page.Peek() == p && p.revision == revision {
			a.apply(p, draft)
		}
	}
}
func (p *page) canCopy() bool {
	return p.active.Get().err == nil && !p.pending.Get() && p.problem.Get() == ""
}

func (a *App) quick(p *page, key string, value any) func() {
	draft := p.draft.Peek()
	draft.Values = maps.Clone(draft.Values)
	draft.Values[key] = value
	for _, b := range p.bindings {
		for _, f := range b.Fields {
			patch := object(draft.Options[b.ID])
			v, set := patch[f.Name]
			if f.Control != key || !set {
				continue
			}
			var remaining map[string]any
			if f.ControlMember != "" && v != nil {
				if _, overridden := object(v)[f.ControlMember]; !overridden {
					continue
				}
				remaining = withMember(object(v), f.ControlMember, nil, false)
			}
			rest := withMember(patch, f.Name, remaining, len(remaining) != 0)
			draft.Options = withMember(draft.Options, b.ID, rest, len(rest) != 0)
		}
	}
	return a.edit(p, draft)
}

func (a *App) report(p *page, run *example, name string, args []string) {
	if a.page.Peek() != p || p.active.Peek() != run {
		return
	}
	line := name + "(" + strings.Join(args, ", ") + ")"
	events := p.events.Peek()
	p.events.Set(append([]string{line}, events[:min(4, len(events))]...))
	if a.Host.Announce != nil {
		a.Host.Announce(line)
	}
}
