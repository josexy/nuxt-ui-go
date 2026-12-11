package nui

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type InputRatingOptions struct {
	Label              string
	Max                int
	Disabled, ReadOnly bool
	Color              Color
	Size               Size
	Orientation        Orientation
	Clearable          bool
	Hoverable          Optional[bool]
	Icon, EmptyIcon    *ui.SVG
	OnChange           func(int)
	Decoration
}
type InputRatingProps interface {
	InputRatingOptions | func() InputRatingOptions
}

// InputRating edits an integer rating. It keeps one native focus stop and uses
// native state styles for hover feedback. Only user edits clamp the model.
func InputRating[P InputRatingProps](t Theme, value *ui.Signal[int], props P) ui.Element {
	if value == nil {
		panic("nui: InputRating requires a value signal")
	}
	opts := options[InputRatingOptions](props)
	maximum := ui.NewMemo(func() int {
		n := opts().Max
		if n == 0 {
			n = 5
		}
		if n < 1 || n > 20 {
			panic("nui: rating maximum must be 1..20")
		}
		return n
	})
	current := func() int { return max(0, min(maximum.Get(), value.Get())) }
	hover := ui.NewSignal(0)
	c := ui.Current()
	root := ui.Row().Focusable().FocusRing(false).Role(ui.RoleSlider).Label(func() string { return opts().Label }).Disabled(func() bool { return opts().Disabled }).ReadOnly(func() bool { return opts().ReadOnly })
	bindField(t, root, func() string { return opts().Label })
	root.Error(func() string { return inheritedFieldError(t, "") })
	follow(props, maximum.Get, func(n int) { root.Range(0, float64(n), func() float64 { return float64(current()) }) })
	root.Step(1).Value(func() string { return strconv.Itoa(current()) })
	follow(props, func() bool { return vertical(opts().Orientation) }, func(v bool) {
		axis := ui.Horizontal
		if v {
			axis = ui.Vertical
		}
		root.Orientation(axis)
	})
	root.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(value.Peek())
		}
	})
	set := func(v int) {
		if ui.Untrack(opts).ReadOnly {
			return
		}
		v = max(0, min(maximum.Peek(), v))
		if value.Peek() != v {
			value.Set(v)
			root.SetChanged()
		}
	}
	clear := func() { hover.Set(0); set(0) }
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || ui.Untrack(opts).ReadOnly {
			return false
		}
		o := ui.Untrack(opts)
		increase, decrease := ui.KeyRight, ui.KeyLeft
		if o.Orientation == Vertical {
			increase, decrease = ui.KeyDown, ui.KeyUp
		} else if ui.Untrack(c.Direction) == ui.RightToLeft {
			increase, decrease = decrease, increase
		}
		v := ui.Untrack(current)
		switch k.Key {
		case increase:
			if v < maximum.Peek() {
				set(v + 1)
			}
		case decrease:
			if v > 1 {
				set(v - 1)
			}
		case ui.KeyHome, ui.KeyPageUp:
			set(1)
		case ui.KeyEnd, ui.KeyPageDown:
			set(maximum.Peek())
		case ui.KeySpace:
			if v == 0 {
				set(1)
			} else if o.Clearable {
				clear()
			}
		default:
			return false
		}
		return true
	})
	root.OnHover(func(in bool) {
		if !in {
			hover.Set(0)
		}
	})
	config := func() ComponentTheme {
		o := opts()
		return configure(t.Get(), ComponentInputRating, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: t.sizeIn(o.Size)})
	}
	tone := func() s.Color {
		tk := t.Get()
		if inheritedFieldError(t, "") != "" {
			return tk.Error
		}
		if config().Color == Neutral {
			return tk.Highlighted
		}
		return fieldColor(tk, config().Color)
	}
	size := func() float32 { return t.Get().text([5]float32{12, 16, 20, 24, 28}[sizeIndex(config().Size)]) }
	slots := func() Slots { return opts().Slots }
	root.Style(partStyle(t, ComponentInputRating, Root, slots, func() (look, s.Attr) {
		axis := s.Horizontal
		if vertical(opts().Orientation) {
			axis = s.Vertical
		}
		return look{base: part{Gap: Set(t.Get().spacing(2))}}, s.Of(s.Direction(axis), s.AlignSelf(s.Start), s.Align(s.Center), s.Width(s.Auto))
	}))
	root.Children(func() {
		ui.For(func() []int {
			out := make([]int, maximum.Get())
			for i := range out {
				out[i] = i + 1
			}
			return out
		}, func(i int) int { return i }, func(i int) {
			star := ui.Box().Label(func() string { return opts().Label + " " + strconv.Itoa(i) }).Role(ui.RoleNone).OnHover(func(in bool) {
				if in && !ui.Untrack(opts).ReadOnly {
					hover.Set(i)
				}
			}).OnClick(func() {
				root.Focus()
				o := ui.Untrack(opts)
				if !root.Focused() || o.ReadOnly {
					return
				}
				if o.Clearable && value.Peek() == i {
					clear()
				} else {
					set(i)
				}
			})
			star.Style(partStyle(t, ComponentInputRating, Item, slots, func() (look, s.Attr) {
				tk, o := t.Get(), opts()
				p := part{Radius: Set(tk.radius(4))}
				if root.FocusVisible() && i == max(1, current()) {
					color := config().Color
					if inheritedFieldError(t, "") != "" {
						color = Error
					}
					p.ring = Set(tk.focusColor(color))
				}
				a := s.Of(s.Width(size()), s.Height(size()), s.NoShrink(true), s.Scale(1), ui.Animate(nil))
				if !o.ReadOnly && !o.Disabled {
					a = s.Of(a, s.Hover(s.Scale(1.1)))
					if d := tk.Motion.Transition; d > 0 && tk.moves() {
						a = s.Of(a, ui.Animate(cachedTransition(transitionKey{d, transitionPose}, func() *ui.Transition {
							return &ui.Transition{Pose: true, Animation: ui.Animation{Duration: d, Ease: ui.EaseOut}}
						})))
					}
				}
				return look{base: p, extraStates: []func(...s.Attr) s.Attr{s.Hover}}, a
			}))
			star.Children(func() {
				icon := func(empty bool) *ui.SVG {
					o := opts()
					if empty && o.EmptyIcon != nil {
						return o.EmptyIcon
					}
					if o.Icon != nil {
						return o.Icon
					}
					return lucide.Star()
				}
				ui.DynamicOn(func() *ui.SVG { return icon(true) }, func(icon *ui.SVG) {
					ui.Icon(icon).Style(partStyle(t, ComponentInputRating, EmptyIconSlot, slots, func() (look, s.Attr) {
						return look{base: part{Foreground: Set(t.Get().Muted)}}, s.Of(s.Width(s.Fill), s.Height(s.Fill))
					}))
				})
				ui.Box().Hidden(func() bool {
					o := opts()
					preview := current()
					if !o.Disabled && !o.ReadOnly && valueOr(o.Hoverable, false) && hover.Get() > 0 {
						preview = hover.Get()
					}
					return i > preview
				}).Style(partStyle(t, ComponentInputRating, Indicator, slots, func() (look, s.Attr) {
					return look{base: part{Foreground: Set(tone())}}, s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip))
				})).Children(func() {
					ui.DynamicOn(func() *ui.SVG { return icon(false) }, func(icon *ui.SVG) {
						ui.Icon(icon).Style(partStyle(t, ComponentInputRating, IconSlot, slots, func() (look, s.Attr) { return look{}, s.Of(s.Width(s.Fill), s.Height(s.Fill)) }))
					})
				})
			})
		})
	})
	return root
}
