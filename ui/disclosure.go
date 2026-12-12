package nui

import (
	"cmp"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type CollapsibleOptions struct {
	Label                 string
	Icon, TrailingIcon    *ui.SVG
	Disabled, KeepMounted bool
	OnChange              func(bool)
	Decoration
}
type CollapsibleProps interface {
	CollapsibleOptions | func() CollapsibleOptions
}

// Collapsible binds expansion to open. Content runs once per mounting; keep
// durable values in signals, or use KeepMounted to retain hidden local editors.
func Collapsible[P CollapsibleProps](t Theme, open *ui.Signal[bool], props P, content func(Theme)) ui.Element {
	if open == nil {
		panic("nui: Collapsible requires an open signal")
	}
	opts := options[CollapsibleOptions](props)
	slots := func() Slots { return opts().Slots }
	root := ui.Column().Style(disclosureRootStyle(t, ComponentCollapsible, slots))
	root.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(open.Peek())
		}
	})
	root.Children(func() {
		p := ui.CollapsibleBase(open)
		p.Trigger.OnChange(func() { root.SetChanged() })
		disclosureTrigger(t, p.Trigger, open.Get, opts, ComponentCollapsible)
		if content != nil {
			disclosureBody(t, p.Trigger, open, func() bool { return opts().KeepMounted }, ComponentCollapsible, slots, func() { content(t) })
		}
	})
	return root
}

func disclosureRootStyle(t Theme, id Component, slots func() Slots) s.Attr {
	return partStyle(t, id, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		p := part{Font: Set(tk.Font), FontSize: Set(tk.text(14)), Foreground: Set(tk.Text)}
		if id == ComponentCollapsible {
			p.Gap = Set(tk.spacing(8))
		}
		return look{base: p}, s.MinWidth(0)
	})
}

// Native Collapse transitions manage only transient visuals. The owner is
// released at close; no retained live exit tree or frame-driven height model.
func disclosureMotion(t Tokens) s.Attr {
	if !t.moves() {
		return ui.Animate(nil)
	}
	const duration = 200 * time.Millisecond
	tr := cachedTransition(transitionKey{duration, transitionDisclosure})
	return s.Of(ui.Animate(tr), s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)))
}

func disclosureBody(t Theme, trigger ui.Element, open *ui.Signal[bool], keep func() bool, id Component, slots func() Slots, build func()) {
	var panel ui.Element
	var pointer func() bool
	mounted := false
	// Register before Show/Hidden so focus returns while the editor still exists.
	ui.Watch(open.Get, func(on, was bool) {
		if !on && was && mounted && panel.FocusWithin() {
			trigger.FocusRing(!pointer()).Focus()
		}
	})
	ui.Show(func() bool { return open.Get() || keep() }, func() {
		panel = ui.Column().Style(s.NoShrink(true), s.MinWidth(0), partStyle(t, id, Body, slots, func() (look, s.Attr) {
			tk := t.Get()
			p := part{Gap: Set(tk.spacing(12)), Foreground: Set(tk.Text)}
			extra := s.Attr{}
			if id == ComponentCollapsible {
				p.PaddingY = Set(tk.spacing(8))
			} else {
				extra = s.PaddingBottom(tk.spacing(14))
			}
			if keep() {
				extra = s.Of(extra, ui.Animate(nil))
			} else {
				extra = s.Of(extra, disclosureMotion(tk))
			}
			return look{base: p}, extra
		}))
		mounted = true
		ui.OnCleanup(func() { mounted = false })
		pointer = panelPointer(panel)
		panel.Hidden(func() bool { return keep() && !open.Get() }).Children(build)
	})
}

func disclosureTrigger(t Theme, e ui.Element, open func() bool, opts func() CollapsibleOptions, id Component) {
	slots := func() Slots { return opts().Slots }
	focusOnKeys(e, ui.KeyEnter, ui.KeySpace).Label(func() string { return opts().Label }).Disabled(func() bool { return opts().Disabled }).FocusRing(true)
	restoreNativeRing(e)
	if id == ComponentAccordion {
		e.Style(s.Grow(1))
	}
	e.Style(partStyle(t, id, Trigger, slots, func() (look, s.Attr) {
		tk := t.Get()
		return look{base: part{Background: Set(s.Transparent), PaddingY: Set(tk.spacing(14)), PaddingX: Set(float32(0)), Gap: Set(tk.spacing(6)), Radius: Set(tk.radius(6)), Foreground: Set(tk.Text), Font: Set(tk.Font), FontSize: Set(tk.text(14)), LineHeight: Set(float32(20.0 / 14))}}, s.Of(s.MinWidth(0), s.Align(s.Center))
	}))
	iconStyle := func(slot Slot, rotate bool) s.Attr {
		return partStyle(t, id, slot, slots, func() (look, s.Attr) {
			tk := t.Get()
			a := s.Of(s.Width(tk.text(20)), s.Height(tk.text(20)), s.NoShrink(true))
			if rotate {
				angle := float32(0)
				if open() {
					angle = 180
				}
				a = s.Of(a, s.Rotate(angle), ui.Animate(nil))
				if d := tk.Motion.Transition; tk.moves() && d > 0 {
					a = s.Of(a, ui.Animate(cachedTransition(transitionKey{d, transitionPose})))
				}
			}
			return look{}, a
		})
	}
	e.Children(func() {
		ui.DynamicOn(func() *ui.SVG { return opts().Icon }, func(icon *ui.SVG) {
			if icon != nil {
				ui.Icon(icon).Style(iconStyle(Leading, false))
			}
		})
		ui.Text(func() string { return opts().Label }).Style(partStyle(t, id, Label, slots, func() (look, s.Attr) { return look{base: part{Weight: Set(500)}}, s.Of(s.Grow(1), s.MinWidth(0)) }))
		ui.DynamicOn(func() *ui.SVG { return cmp.Or(opts().TrailingIcon, lucide.ChevronDown()) }, func(icon *ui.SVG) { ui.Icon(icon).Style(iconStyle(Trailing, true)) })
	})
}

type AccordionItem struct {
	ID, Label          string
	Icon, TrailingIcon *ui.SVG
	Disabled           bool
	Content            func(Theme)
	Decoration
}
type AccordionOptions struct {
	Multiple, Disabled, KeepMounted bool
	TrailingIcon                    *ui.SVG
	Collapsible                     Optional[bool]
	OnChange                        func()
	Decoration
}
type AccordionProps interface {
	AccordionOptions | func() AccordionOptions
}
type accordionEntries struct {
	keys      []string
	items     map[string]AccordionItem
	positions map[string]int
}
type accordionElements struct {
	row, trigger ui.Element
	pointer      func() bool
}

// Accordion takes immutable item snapshots with unique business IDs. Missing
// IDs stay in open; single mode displays only its first ID without rewriting it.
// Item Content is a builder run when mounted, not a reactive rendering callback.
func Accordion[I ui.ListValue[AccordionItem], P AccordionProps](t Theme, open *ui.Signal[[]string], items I, props P) ui.Element {
	if open == nil {
		panic("nui: Accordion requires an open-IDs signal")
	}
	opts := options[AccordionOptions](props)
	listOfItems := listOf[AccordionItem](items)
	data := ui.NewMemoFunc(func() *accordionEntries {
		list := listOfItems()
		v := &accordionEntries{items: make(map[string]AccordionItem, len(list)), positions: make(map[string]int, len(list))}
		seen := map[string]bool{}
		for i, item := range list {
			checkID(seen, item.ID, "Accordion")
			v.keys = append(v.keys, item.ID)
			v.items[item.ID] = item
			v.positions[item.ID] = i
		}
		return v
	}, nil)
	keys := ui.NewMemoFunc(func() []string { return data.Get().keys }, slices.Equal)
	acc := ui.AccordionBase()
	root := acc.Root
	root.Style(disclosureRootStyle(t, ComponentAccordion, func() Slots { return opts().Slots }))
	root.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn()
		}
	})
	elements := map[string]accordionElements{}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(func() *accordionEntries { return data.Get() }, func(v, _ *accordionEntries) {
		restore, pointer := false, false
		for key, el := range elements {
			it, exists := v.items[key]
			if exists && it.Content == nil && el.row.FocusWithin() && !el.trigger.Focused() {
				pointer = el.pointer()
				if !it.Disabled && !ui.Untrack(opts).Disabled {
					el.trigger.FocusRing(!pointer).Focus()
				} else {
					restore = true
				}
				break
			}
			if (!exists && el.row.FocusWithin()) || (exists && it.Disabled && el.trigger.Focused()) {
				pointer = el.pointer()
				restore = true
				break
			}
		}
		if restore {
			c.Post(func() {
				if !alive || ui.Untrack(opts).Disabled {
					return
				}
				current := ui.Untrack(data.Get)
				for _, key := range current.keys {
					if !current.items[key].Disabled {
						if el, ok := elements[key]; ok {
							el.trigger.FocusRing(!pointer).Focus()
						}
						return
					}
				}
			})
		}
	})
	root.Children(func() {
		ui.For(keys, func(key string) string { return key }, func(key string) {
			item := func() AccordionItem { return data.Get().items[key] }
			slots := func() Slots { return mergeSlots(opts().Slots, item().Slots) }
			expanded := ui.NewSignal(false)
			ui.Watch(func() bool {
				ids := open.Get()
				if !opts().Multiple && len(ids) > 1 {
					ids = ids[:1]
				}
				return slices.Contains(ids, key)
			}, func(on, _ bool) { expanded.Set(on) })
			row := ui.Column().Style(partStyle(t, ComponentAccordion, Item, slots, func() (look, s.Attr) {
				tk, v := t.Get(), data.Get()
				a := s.MinWidth(0)
				if v.positions[key] < len(v.keys)-1 {
					a = s.Of(a, s.BorderWidth(0, 0, 1, 0), s.BorderColor(tk.Border))
				}
				return look{}, a
			}))
			row.Children(func() {
				var p *ui.CollapsibleParts
				ui.Row().Style(partStyle(t, ComponentAccordion, Header, slots, func() (look, s.Attr) { return look{}, s.MinWidth(0) })).Children(func() { p = acc.Item(expanded) })
				elements[key] = accordionElements{row: row, trigger: p.Trigger, pointer: panelPointer(row)}
				ui.OnCleanup(func() { delete(elements, key) })
				disclosureTrigger(t, p.Trigger, expanded.Get, func() CollapsibleOptions {
					o, it := opts(), item()
					return CollapsibleOptions{Label: it.Label, Icon: it.Icon, TrailingIcon: cmp.Or(it.TrailingIcon, o.TrailingIcon), Disabled: o.Disabled || it.Disabled, Slots: slots()}
				}, ComponentAccordion)
				p.Trigger.OnChange(func() {
					o := ui.Untrack(opts)
					on := expanded.Peek()
					previous := open.Peek()
					if !o.Multiple && !valueOr(o.Collapsible, true) && !on {
						expanded.Set(true)
						return
					}
					next := slices.DeleteFunc(slices.Clone(previous), func(id string) bool { return id == key })
					if on {
						if !o.Multiple {
							next = nil
						}
						next = append(next, key)
					}
					if !slices.Equal(next, previous) {
						open.Set(next)
						root.SetChanged()
					}
				})
				ui.Show(func() bool { return item().Content != nil }, func() {
					disclosureBody(t, p.Trigger, expanded, func() bool { return opts().KeepMounted }, ComponentAccordion, slots, func() { ui.Untrack(item).Content(t) })
				})
			})
		})
	})
	return root
}
func checkID(seen map[string]bool, id, component string) {
	if id == "" || seen[id] {
		panic("nui: " + component + " requires unique non-empty IDs")
	}
	seen[id] = true
}
