package nui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// optionSource is validated only when a new immutable slice is published.
// Its typed business keys never pass through a string representation.
type optionSource[T comparable] struct {
	items []Option[T]
	optionMetadata[T]
}

func newOptionSource[T comparable](items []Option[T]) *optionSource[T] {
	identities := make([]optionIdentity[T], len(items))
	for i, o := range items {
		identities[i] = optionIdentity[T]{o.Value, o.Disabled}
	}
	return &optionSource[T]{items, newOptionMetadata(identities)}
}

// optionRow is what an option's row shows, by which the list keeps the row:
// it is made anew when the value, text, icon or disabled state changes.
// Build is a function, which no comparison tells apart. Comparing whole
// Options would make every Build row anew on each publication.
type optionRow[T comparable] struct {
	value              T
	label, description string
	icon               *ui.SVG
	disabled, build    bool
}

func optionRowOf[T comparable](o Option[T]) optionRow[T] {
	return optionRow[T]{o.Value, o.Label, o.Description, o.Icon, o.Disabled, o.Build != nil}
}

type optionRowsOptions struct {
	label, empty                        string
	size                                Size
	disabled, loading, highlightOnHover bool
	selectedIcon                        *ui.SVG
	slots                               Slots
}
type optionRows[T comparable] struct {
	t      Theme
	id     Component
	owner  ui.Element
	source func() *optionSource[T]
	opts   func() optionRowsOptions
	chosen func(T) bool
	choose func(T)
	active *ui.Signal[Optional[T]]
	lit    *ui.Selector[Optional[T]]
	reveal func(int)
	prefix choicePrefix
	c      *ui.Context
}

func newOptionRows[T comparable](t Theme, id Component, owner ui.Element, source func() *optionSource[T], opts func() optionRowsOptions, chosen func(T) bool, choose func(T)) *optionRows[T] {
	r := &optionRows[T]{t: t, id: id, owner: owner, source: source, opts: opts, chosen: chosen, choose: choose, active: ui.NewSignal(Optional[T]{}), c: ui.Current()}
	r.lit = ui.NewSelector(r.active)
	ui.Watch(source, func(data, _ *optionSource[T]) {
		current := r.active.Peek()
		if _, ok := data.enabled(current.Value); current.Set && !ok {
			r.active.Set(Optional[T]{})
		}
	})
	return r
}
func (r *optionRows[T]) highlight(value T) {
	data := ui.Untrack(r.source)
	at, ok := data.enabled(value)
	if !ok {
		return
	}
	r.active.Set(Set(value))
	if r.reveal != nil {
		r.reveal(at)
	}
}
func (r *optionRows[T]) start(preferred Optional[T], last bool) {
	r.prefix = choicePrefix{}
	r.active.Set(Optional[T]{})
	if preferred.Set {
		r.highlight(preferred.Value)
	}
	if !r.active.Peek().Set {
		key := ui.KeyHome
		if last {
			key = ui.KeyEnd
		}
		r.move(key, false)
	}
}
func (r *optionRows[T]) move(key ui.Key, loop bool) {
	if value, ok := ui.Untrack(r.source).step(r.active.Peek(), key, loop); ok {
		r.highlight(value)
	}
}
func (r *optionRows[T]) activate() {
	if v := r.active.Peek(); v.Set {
		r.choose(v.Value)
	}
}
func (r *optionRows[T]) typeahead(text string) (T, bool) {
	var zero T
	prefix := r.prefix.add(r.c.Now(), text)
	data := ui.Untrack(r.source)
	at := -1
	if v := r.active.Peek(); v.Set {
		if i, ok := data.index[v.Value]; ok {
			at = i
		}
	}
	at = typeaheadIndex(prefix, at, len(data.items), func(i int) (string, bool) { o := data.items[i]; return o.Label, !o.Disabled })
	if at < 0 {
		return zero, false
	}
	return data.items[at].Value, true
}
func (r *optionRows[T]) make() ui.Element {
	t, opts := r.t, r.opts
	loading := ui.NewMemo(func() bool { return opts().loading })
	slots := func() Slots { return opts().slots }
	size := func() Size { return opts().size }
	root := ui.Column().Style(s.MinHeight(0), s.Grow(1))
	root.Children(func() {
		ui.Show(func() bool { return opts().loading }, func() {
			statusText(message("loading")).Style(partStyle(t, r.id, LoadingSlot, slots, func() (look, s.Attr) {
				m := optionRecipe(t.Get(), size())
				return look{base: part{Foreground: Set(t.Get().Muted), PaddingX: Set(m.Pad), PaddingY: Set(m.Pad)}}, s.Attr{}
			}))
		})
		empty := emptyMessage("noData", "noOptions")
		ui.Show(func() bool { return !opts().loading && len(r.source().items) == 0 }, func() {
			statusText(func() string {
				if text := opts().empty; text != "" {
					return text
				}
				return empty()
			}).Style(partStyle(t, r.id, EmptySlot, slots, func() (look, s.Attr) {
				return look{base: part{Foreground: Set(t.Get().Muted), PaddingX: Set(t.Get().spacing(8)), PaddingY: Set(t.Get().spacing(12))}}, s.TextAlign(s.Center)
			}))
		})
		rows := ui.NewMemoFunc(func() []optionRow[T] {
			if loading.Get() {
				return nil
			}
			items := r.source().items
			out := make([]optionRow[T], len(items))
			for i, o := range items {
				out[i] = optionRowOf(o)
			}
			return out
		}, slices.Equal)
		list := ui.List(rows, func(row optionRow[T]) T { return row.value }, func(row optionRow[T], lr ui.ListRow) {
			o := Option[T]{Value: row.value, Label: row.label, Description: row.description, Icon: row.icon, Disabled: row.disabled}
			if row.build {
				// Build runs once per row, from the options the row is made for.
				data := ui.Untrack(r.source)
				if at, ok := data.index[row.value]; ok {
					o.Build = data.items[at].Build
				}
			}
			it := lr.Element().Role(ui.RoleOption).Label(o.Label).Description(o.Description).Disabled(o.Disabled).KeepFocus().Checked(func() bool { return r.chosen(o.Value) }).AccessSelected(func() bool { return r.chosen(o.Value) })
			lit := func() bool { return r.lit.Is(Set(o.Value)) && !o.Disabled }
			it.OnPointerMove(func(float32, float32) {
				p := ui.Untrack(opts)
				if p.highlightOnHover && !p.disabled && !p.loading && !o.Disabled {
					r.highlight(o.Value)
				}
			}).OnClick(func() {
				p := ui.Untrack(opts)
				if !p.disabled && !p.loading && !o.Disabled {
					r.highlight(o.Value)
					r.choose(o.Value)
				}
			})
			ui.Watch(lit, func(on, _ bool) {
				if on {
					r.owner.ActiveDescendant(it)
				}
			})
			ui.Row().IgnoreInput(false).Style(partStyle(t, r.id, Item, slots, func() (look, s.Attr) {
				tk := t.Get()
				m := optionRecipe(tk, size())
				return look{base: optionItem(tk, m, lit())}, s.Of(tk.fadeColors(), s.Align(s.Start), s.MinWidth(0))
			})).Children(func() {
				metric := func() s.Attr {
					m := optionRecipe(t.Get(), size())
					return s.Of(s.Width(m.Icon), s.Height(m.Icon), s.NoShrink(true))
				}
				if o.Build != nil {
					o.Build(t)
				} else {
					if o.Icon != nil {
						ui.Icon(o.Icon).Style(partStyle(t, r.id, ItemLeadingSlot, slots, func() (look, s.Attr) {
							return look{base: part{Foreground: Set(optionLeadingColor(t.Get(), lit()))}}, metric()
						}))
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(o.Label).Style(partStyle(t, r.id, ItemLabelSlot, slots, func() (look, s.Attr) { return look{}, s.Of(s.SingleLine(true), s.MinWidth(0)) }))
						if o.Description != "" {
							ui.Text(o.Description).Style(partStyle(t, r.id, Description, slots, func() (look, s.Attr) {
								return look{base: part{Foreground: Set(t.Get().Muted)}}, s.Of(s.SingleLine(true), s.MinWidth(0))
							}))
						}
					})
				}
				ui.Show(func() bool { return r.chosen(o.Value) }, func() {
					ui.DynamicOn(func() *ui.SVG {
						icon := opts().selectedIcon
						if icon == nil {
							icon = lucide.Check()
						}
						return icon
					}, func(icon *ui.SVG) {
						ui.Icon(icon).Style(partStyle(t, r.id, Indicator, slots, func() (look, s.Attr) { return look{}, metric() }))
					})
				})
			})
		})
		list.Role(ui.RoleListBox).Label(func() string { return opts().label }).KeepFocus().Style(partStyle(t, r.id, List, slots, func() (look, s.Attr) { return look{}, s.Of(s.MinHeight(0), s.Grow(1)) }))
		list.RowStyle(s.Of(s.Background(s.Transparent), s.Radius(0)))
		r.reveal = func(at int) { list.ScrollTo(at, 0) }
		ui.Watch(r.active.Get, func(v, _ Optional[T]) {
			if v.Set {
				if at, ok := ui.Untrack(r.source).index[v.Value]; ok {
					r.reveal(at)
				}
			} else {
				r.owner.ActiveDescendant(ui.Element{})
			}
		})
		ui.OnCleanup(func() { r.reveal = nil; r.owner.ActiveDescendant(ui.Element{}) })
	})
	return root
}
