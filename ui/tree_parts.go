package nui

import (
	"cmp"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// A pointer press already focused the tree. Calling Focus again would
// mark that focus as keyboard-visible. Activation without a press still
// needs to move focus to the tree.
func (tr *tree) focusRow() {
	if !tr.holder.Focused() {
		tr.holder.Focus()
	}
}

func (tr *tree) row(id string, r ui.TreeRow, size func() Size, allSlots func() Slots) {
	t, opts := tr.t, tr.opts
	node := func() TreeNode { return tr.data.Get().nodes[id].node }
	slots := func() Slots { return mergeSlots(allSlots(), node().Slots) }
	state := func() TreeItemState {
		return TreeItemState{ID: id, Label: node().Label, Level: r.Depth() + 1, Selected: tr.sel.has(id), Expanded: tr.open.Has(id)}
	}
	metrics := func() optionMetrics { return optionRecipe(t.Get(), size()) }
	indent := func() float32 { return t.Get().spacing([5]float32{22, 24, 26, 28, 30}[sizeIndex(size())]) }
	row := r.Element().Label(func() string { return node().Label }).Disabled(func() bool { return node().Disabled }).AccessSelected(func() bool { return tr.sel.has(id) })
	var mods ui.Modifiers
	row.OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerPress {
			mods = e.Mods
		}
	})
	row.OnClick(func() {
		if !tr.enabled(id) {
			return
		}
		tr.focusRow()
		tr.active.Set(id)
		data := tr.data.Peek()
		tr.choose(id, mods)
		if tr.data.Peek() == data && valueOr(ui.Untrack(opts).ExpandOnClick, true) {
			tr.toggle(id)
		}
	})
	ui.Watch(func() bool { return tr.lit.Is(id) }, func(active, _ bool) {
		if active {
			tr.holder.ActiveDescendant(row)
		}
	})
	if depth := r.Depth(); depth > 0 {
		ui.Box().IgnoreInput(true).Hidden(func() bool { return !valueOr(opts().Nested, true) }).Style(s.Position(s.Absolute), s.Insets(0), s.Overflow(s.Clip)).Children(func() {
			for level := range depth {
				line := ui.Box().Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetStart(float32(level+1)*indent()-min(t.Get().spacing(6), indent()/2)), s.Width(1))
				}))
				styleLine(t, ComponentTree, Indicator, line, allSlots, func() (part, lineMaterial) {
					return part{Background: Set(t.Get().Border)}, lineMaterial{vertical: true}
				})
			}
		})
	}

	surface := ui.Row().Style(partStyle(t, ComponentTree, Item, slots, func() (look, s.Attr) {
		tk := t.Get()
		m := metrics()
		active := tr.lit.Is(id) && !node().Disabled
		p := optionItem(tk, m, false)
		p.PaddingX = Set(tk.spacing([5]float32{8, 10, 10, 12, 12}[sizeIndex(size())]))
		p.PaddingY = Set(max(0, m.Pad-1))
		if tr.sel.has(id) {
			color := configure(tk, ComponentTree, ComponentTheme{Color: Primary}, ComponentTheme{Color: opts().Color}).Color
			p.Background = Set(tk.Elevated)
			p.Foreground = Set(tk.color(color))
		}
		if active && tr.holder.FocusVisible() {
			p.BorderWidth = Set(float32(2))
			p.BorderColor = Set(tk.focusColor(opts().Color))
		}
		start := float32(0)
		if valueOr(opts().Nested, true) {
			start = float32(r.Depth()) * indent()
		}
		return look{base: p, extraStates: []func(...s.Attr) s.Attr{s.Hover, s.Disabled}}, s.Of(tk.fadeColors(), s.MinWidth(0), s.Align(s.Center), s.MarginY(1), s.MarginStart(start), s.Hover(s.Background(tk.Elevated)))
	}))
	surface.Children(func() {
		ui.Box().Style(s.Dynamic(func() s.Attr {
			w := float32(0)
			if !valueOr(opts().Nested, true) {
				w = max(0, float32(r.Depth())*indent()-metrics().Gap)
			}
			return s.Of(s.Width(w), s.NoShrink(true))
		})).Hidden(func() bool { return valueOr(opts().Nested, true) || r.Depth() == 0 })
		iconStyle := func(slot Slot, rotate bool) s.Attr {
			return partStyle(t, ComponentTree, slot, slots, func() (look, s.Attr) {
				a := s.Of(s.Width(metrics().Icon), s.Height(metrics().Icon), s.NoShrink(true))
				if rotate {
					tk := t.Get()
					angle := float32(-90)
					if tr.direction.Get() == ui.RightToLeft {
						angle = 90
					}
					if tr.open.Has(id) {
						angle = 0
					}
					a = s.Of(a, s.Rotate(angle), ui.Animate(nil))
					if d := tk.Motion.Transition; tk.moves() && d > 0 {
						a = s.Of(a, ui.Animate(cachedTransition(transitionKey{d, transitionPose})))
					}
				}
				return look{}, a
			})
		}
		build := func(slot Slot, which func() func(Theme, func() TreeItemState), fallback func()) {
			ui.DynamicOn(func() bool { return which() != nil }, func(custom bool) {
				if custom {
					ui.Row().Style(partStyle(t, ComponentTree, slot, slots, func() (look, s.Attr) { return look{}, s.Of(s.MinWidth(0), s.Align(s.Center)) })).Children(func() { ui.Untrack(which)(t, state) })
				} else {
					fallback()
				}
			})
		}
		build(Leading, func() func(Theme, func() TreeItemState) { return opts().BuildLeading }, func() {
			ui.DynamicOn(func() *ui.SVG {
				n := node()
				if n.Icon != nil {
					return n.Icon
				}
				if tr.data.Get().nodes[id].children == nil {
					return nil
				}
				if tr.open.Has(id) {
					return cmp.Or(opts().ExpandedIcon, lucide.FolderOpen())
				}
				return cmp.Or(opts().CollapsedIcon, lucide.Folder())
			}, func(icon *ui.SVG) {
				if icon != nil {
					ui.Icon(icon).Style(iconStyle(Leading, false))
				}
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			build(Label, func() func(Theme, func() TreeItemState) { return opts().Build }, func() {
				ui.Text(func() string { return node().Label }).Style(partStyle(t, ComponentTree, Label, slots, func() (look, s.Attr) { return look{}, s.Of(s.SingleLine(true), s.MinWidth(0)) }))
			})
		})
		build(Trailing, func() func(Theme, func() TreeItemState) { return opts().BuildTrailing }, func() {
			type trailing struct {
				icon   *ui.SVG
				branch bool
			}
			ui.DynamicOn(func() trailing {
				icon := node().TrailingIcon
				branch := tr.data.Get().nodes[id].children != nil
				if branch && icon == nil {
					icon = cmp.Or(opts().TrailingIcon, lucide.ChevronDown())
				}
				return trailing{icon, branch}
			}, func(v trailing) {
				if v.icon == nil {
					return
				}
				arrow := ui.Icon(v.icon).Style(iconStyle(Trailing, v.branch))
				if !v.branch {
					arrow.IgnoreInput(true)
					return
				}
				arrow.OnClick(func() {
					if tr.enabled(id) {
						tr.focusRow()
						tr.active.Set(id)
						tr.toggle(id)
					}
				})
			})
		})
	})
}
