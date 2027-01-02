package app

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcaseui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

var schemas = sync.OnceValue(showcase.Schemas)

func object(v any) map[string]any { m, _ := v.(map[string]any); return m }
func list(v any) []any            { items, _ := v.([]any); return items }
func withMember(m map[string]any, key string, value any, set bool) map[string]any {
	next := maps.Clone(m)
	if !set {
		delete(next, key)
		return next
	}
	if next == nil {
		next = map[string]any{}
	}
	next[key] = value
	return next
}

func (p *page) quickValue(c showcase.Control) any {
	d := p.draft.Get()
	for _, b := range p.bindings {
		patch := object(d.Options[b.ID])
		if len(patch) == 0 {
			continue
		}
		for _, f := range b.Fields {
			v, ok := patch[f.Name]
			if !ok || f.Control != c.Key {
				continue
			}
			if f.ControlMember != "" && v != nil {
				v, ok = object(v)[f.ControlMember]
				if !ok {
					continue
				}
			}
			if c.Kind != "select" {
				return v
			}
			for _, choice := range c.Choices {
				if reflect.DeepEqual(b.ChoiceValue(f, choice), v) {
					return choice.Value
				}
			}
			return showcaseui.Custom
		}
	}
	return d.Values[c.Key]
}

func fieldCount(bindings []showcase.Binding) int {
	total := 0
	for _, b := range bindings {
		total += max(1, len(b.Fields))
	}
	return total
}

func mentions(q string, parts ...string) bool {
	for _, s := range parts {
		if strings.Contains(strings.ToLower(s), q) {
			return true
		}
	}
	return false
}

// A type may contain itself via optional children. Search the finite
// declaration graph, never materializing editors for a recursive type.
func matches(f showcase.ValueField, q string, seen map[string]bool) bool {
	if q == "" || mentions(q, f.Name, f.Type, f.Description.ZH, f.Description.EN) {
		return true
	}
	if f.Hint != nil && mentions(q, f.Hint.ZH, f.Hint.EN) {
		return true
	}
	if f.Type == "" || seen[f.Type] {
		return false
	}
	seen[f.Type] = true
	sc := schemas()[f.Type]
	for _, child := range f.Nested(sc) {
		if matches(child, q, seen) {
			return true
		}
	}
	return sc.Item != "" && matches(showcase.ValueField{Type: sc.Item}, q, seen)
}
func includes(b showcase.Binding, q string) bool {
	if q == "" || mentions(q, b.ID, b.Type) {
		return true
	}
	if len(b.Fields) == 0 {
		return matches(showcase.ValueField{Type: b.Type}, q, map[string]bool{})
	}
	for _, f := range b.Fields {
		if matches(f, q, map[string]bool{}) {
			return true
		}
	}
	return false
}

type editors struct {
	*App
	p      *page
	c      *ui.Context
	filter func() string
}

// A field owns a path, not a copy of its value. Replacing only ancestors
// keeps untouched data stable and distinguishes explicit nil from absence.
type fieldNode struct {
	*editors
	path     string
	schema   showcase.ValueSchema
	get      func() (any, bool)
	fallback func() any
	put      func(any, bool)
	disabled func() bool
	depth    int
}

func (n fieldNode) value() any {
	if v, ok := n.get(); ok {
		return v
	}
	if n.fallback != nil {
		if v := n.fallback(); v != nil {
			return v
		}
	}
	return initial(n.schema, false)
}
func (n fieldNode) overridden() bool { _, ok := n.get(); return ok }
func (n fieldNode) set(v any)        { n.put(v, true) }

func (e *editors) root(b showcase.Binding, defaults func() any) fieldNode {
	return fieldNode{editors: e, path: b.ID, schema: schemas()[b.Type], fallback: defaults,
		get:      func() (any, bool) { v, ok := e.p.draft.Get().Options[b.ID]; return v, ok },
		disabled: func() bool { return false },
		put: func(v any, set bool) {
			draft := e.p.draft.Peek()
			draft.Options = withMember(draft.Options, b.ID, v, set)
			e.c.Post(e.edit(e.p, draft))
		}}
}

func (n fieldNode) child(f showcase.ValueField) fieldNode {
	sc := schemas()[f.Type]
	if len(f.Choices) > 0 {
		sc.Choices = f.Choices
	}
	if len(f.Slots) > 0 {
		sc.Choices = f.Slots
	}
	sc.Fields = f.Nested(sc)
	return fieldNode{editors: n.editors, path: n.path + "." + f.Name, schema: sc, depth: n.depth + 1,
		get: func() (any, bool) { patch, _ := n.get(); v, ok := object(patch)[f.Name]; return v, ok },
		fallback: func() any {
			if n.fallback != nil {
				return object(n.fallback())[f.Name]
			}
			return nil
		},
		put: func(v any, set bool) {
			patch := ui.Untrack(func() any { val, _ := n.get(); return val })
			next := withMember(object(patch), f.Name, v, set)
			n.put(next, len(next) != 0)
		},
		disabled: func() bool {
			if n.disabled() || f.When == nil {
				return n.disabled()
			}
			patch, _ := n.get()
			v, ok := object(patch)[f.When.Field]
			if !ok && n.fallback != nil {
				v = object(n.fallback())[f.When.Field]
			}
			return fmt.Sprint(v) != f.When.Value
		}}
}

func (a *App) allFields(t nui.Theme, p *page) {
	open, filter := ui.NewSignal(false), ui.NewSignal("")
	nui.Collapsible(t, open, func() nui.CollapsibleOptions {
		return nui.CollapsibleOptions{
			Label: fmt.Sprintf("%s · %d", a.text("allFields"), fieldCount(p.bindings)), Icon: lucide.Settings2(),
		}
	}, func(t nui.Theme) {
		e := &editors{App: a, p: p, c: ui.Current(), filter: func() string { return strings.ToLower(strings.TrimSpace(filter.Get())) }}
		search := nui.Input(t, filter, func() nui.InputOptions {
			return nui.InputOptions{Label: a.text("searchFields"), Placeholder: a.text("searchFields"), Leading: lucide.Search(), Clearable: true, MaxLength: 500}
		})
		a.focusName(search.Element, a.label("searchFields"))
		values := ui.NewMemoFunc(func() map[string]any { return p.draft.Get().Values }, func(x, y map[string]any) bool { return maps.Equal(x, y) })
		defaults := ui.NewMemoFunc(func() map[string]any {
			result := map[string]any{}
			for _, b := range p.demo.BindingsFor(values.Get()) {
				result[b.ID] = b.Defaults
			}
			return result
		}, nil)
		_, more := p.demo.QuickControls()
		listed := func(c showcase.Control) bool { return mentions(e.filter(), c.Key, c.Label.ZH, c.Label.EN) }
		ui.Show(func() bool {
			return !slices.ContainsFunc(more, listed) && !slices.ContainsFunc(p.bindings, func(b showcase.Binding) bool { return includes(b, e.filter()) })
		}, func() { note(t, a.label("noFields")) })
		ui.Show(func() bool { return slices.ContainsFunc(more, listed) }, func() {
			ui.Box().Style(s.MinWidth(0), s.GapX(32), s.GapY(8), s.Columns(s.RepeatAutoFill(s.Fr(1).Min(280)))).Children(func() {
				for _, control := range more {
					ui.Show(func() bool { return listed(control) }, func() { a.parameter(t, p, control) })
				}
			})
		})
		for _, b := range p.bindings {
			ui.Show(func() bool { return includes(b, e.filter()) }, func() {
				n := e.root(b, func() any { return defaults.Get()[b.ID] })
				label := fmt.Sprintf("%s · %d", b.ID, max(1, len(b.Fields)))
				n.group(t, func() string { return label }, func(t nui.Theme) {
					if len(b.Fields) > 0 {
						n.fields(t, b.Fields)
					} else {
						n.reset(t)
						n.control(t)
					}
				})
			})
		}
	}).Style(s.MinWidth(0))
}

func (n fieldNode) group(t nui.Theme, label func() string, body func(nui.Theme)) {
	open := ui.NewSignal(false)
	if n.depth < 3 {
		ui.Watch(n.filter, func(q, _ string) {
			if q != "" {
				open.Set(true)
			}
		})
	}
	nui.Collapsible(t, open, func() nui.CollapsibleOptions { return nui.CollapsibleOptions{Label: label(), Disabled: n.disabled()} }, body).Style(s.MinWidth(0))
}
func (n fieldNode) reset(t nui.Theme) {
	ui.Show(n.overridden, func() {
		nui.Button(t, "", func() nui.ButtonOptions {
			return nui.ButtonOptions{AccessibleLabel: n.text("reset") + " " + n.path, Variant: nui.Ghost, Color: nui.Neutral, Leading: lucide.RotateCcw(), Square: true, Size: nui.XS, Disabled: n.disabled()}
		}).OnClick(func() { n.put(nil, false) })
	})
}
func (n fieldNode) fields(t nui.Theme, fields []showcase.ValueField) {
	ui.Column().Style(s.MinWidth(0), s.Gap(12), s.PaddingX(4), s.PaddingY(6)).Children(func() {
		for _, f := range fields {
			ui.Show(func() bool {
				q := n.filter()
				return mentions(q, n.path, n.schema.Type) || matches(f, q, map[string]bool{})
			}, func() {
				field := n.child(f)
				ui.Row().Style(s.Wrap(true), s.MinWidth(0), s.Align(s.Start), s.Gap(10)).Children(func() {
					ui.Column().Style(s.Basis(238), s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.MinWidth(0)).Children(func() {
							ui.Text(f.Name).Style(s.MinWidth(0), s.Grow(1), s.Font(nui.Light().MonoFont), s.FontWeight(600))
							field.reset(t)
						})
						note(t, func() string {
							typ := f.Type
							if field.schema.Kind == "duration" {
								typ += " · ms"
							}
							if f.Hint != nil {
								typ += " · " + n.local(*f.Hint)
							}
							if f.When != nil && field.disabled() {
								typ += " · " + n.local(f.When.Label)
							}
							return typ
						}).Style(s.FontSize(12))
						if f.Description.EN != "" {
							note(t, func() string { return n.local(f.Description) }).Style(s.FontSize(13))
						}
					})
					ui.Column().Style(s.Basis(265), s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() { field.control(t) })
				})
			})
		}
	})
}
