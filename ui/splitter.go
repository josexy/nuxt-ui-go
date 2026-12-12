package nui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SplitterOptions struct {
	Label                       string
	Orientation                 Orientation
	Vertical, Percent, Disabled bool
	Min, Max                    Optional[float32]
	KeyboardResizeBy            Optional[float32]
	OnChange                    func(float32)
	Decoration
}
type SplitterProps interface {
	SplitterOptions | func() SplitterOptions
}

type splitMode struct{ vertical, percent, rtl bool }
type splitLimits struct{ low, high, step float32 }

// resizePointer uses native pointer capture and cancellation. Callers own their
// size units and constraints, while the element and its handlers stay mounted.
func resizePointer(handle ui.Element, dragging *ui.Signal[bool], position func(ui.PointerEvent) float32, begin func() float32, change func(float32), reset func()) {
	var origin, start float32
	handle.OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerRelease || e.Kind == ui.PointerCancel {
			dragging.Set(false)
			return
		}
		if e.Button != 0 {
			return
		}
		switch e.Kind {
		case ui.PointerPress:
			if e.Clicks == 2 && reset != nil {
				dragging.Set(false)
				reset()
				return
			}
			origin, start = position(e), begin()
			dragging.Set(true)
		case ui.PointerMove:
			if dragging.Peek() {
				change(start + position(e) - origin)
			}
		}
	})
}

// Splitter binds the first pane's size in DIP or percent. Its divider uses
// native pointer capture, focus and keyboard events; panes retain their editors
// when orientation, constraints, units or presentation change.
func Splitter[P SplitterProps](t Theme, value *ui.Signal[float32], props P, first, second func()) ui.Element {
	if value == nil {
		panic("nui: Splitter requires a value signal")
	}
	opts := options[SplitterOptions](props)
	slots := func() Slots { return opts().Slots }
	direction := *ui.Current()
	mode := ui.NewMemo(func() splitMode {
		o := opts()
		v := o.Vertical || vertical(o.Orientation)
		return splitMode{v, o.Percent, !v && direction.Direction() == ui.RightToLeft}
	})
	limits := ui.NewMemo(func() splitLimits {
		o := opts()
		lo, hi := float32(0), float32(1e7)
		if o.Percent {
			hi = 100
		}
		for _, v := range []Optional[float32]{o.Min, o.Max, o.KeyboardResizeBy} {
			if v.Set && (math.IsNaN(float64(v.Value)) || math.IsInf(float64(v.Value), 0)) {
				panic("nui: Splitter constraints and step must be finite")
			}
		}
		if o.Min.Set {
			lo = max(lo, o.Min.Value)
		}
		if o.Max.Set {
			hi = min(hi, o.Max.Value)
		}
		step := valueOr(o.KeyboardResizeBy, float32(-1))
		if hi < lo || (o.KeyboardResizeBy.Set && step < 0) {
			panic("nui: invalid Splitter constraints or step")
		}
		return splitLimits{lo, hi, step}
	})
	normalized := ui.NewMemo(func() float32 {
		v := limits.Get()
		return max(v.low, min(v.high, float32(finite(float64(value.Get())))))
	})
	ui.Watch(func() [2]float32 { return [2]float32{value.Get(), normalized.Get()} }, func(v, _ [2]float32) {
		if v[0] != v[1] {
			value.Set(v[1])
		}
	})
	root := ui.Row().Style(partStyle(t, ComponentSplitter, Root, slots, func() (look, s.Attr) {
		axis := s.Horizontal
		if mode.Get().vertical {
			axis = s.Vertical
		}
		return look{}, s.Of(s.Direction(axis), s.Align(s.Stretch), s.AlignSelf(s.Stretch), s.MinWidth(0), s.MinHeight(0))
	}))
	size := root.Size()
	room := func() float32 {
		v := size.Get()
		if mode.Get().vertical {
			return max(0, v.Height-1)
		}
		return max(0, v.Width-1)
	}
	dip := func(v float32) float32 {
		if mode.Get().percent {
			return v * room() / 100
		}
		return v
	}
	fromDIP := func(v float32) float32 {
		if mode.Get().percent {
			if room() <= 0 {
				return normalized.Get()
			}
			return float32(float64(v) * 100 / float64(room()))
		}
		return v
	}
	fit := func(v float32) float32 {
		all, minimum := room(), t.Get().spacing(40)
		if all <= 0 {
			return max(0, v)
		}
		if all < 2*minimum {
			return all / 2
		}
		return max(minimum, min(all-minimum, v))
	}
	shown := ui.NewMemo(func() float32 { return fit(dip(normalized.Get())) })
	current := func() float32 {
		if shown.Get() == dip(normalized.Get()) {
			return normalized.Get()
		}
		return fromDIP(shown.Get())
	}
	step := func() float32 {
		if v := limits.Get().step; v >= 0 {
			return v
		}
		if mode.Get().percent && room() <= 0 {
			return 1
		}
		return fromDIP(t.Get().spacing(10))
	}
	change := func(v float32) {
		if ui.Untrack(opts).Disabled || ui.Untrack(t.disabledIn) {
			return
		}
		l := limits.Peek()
		next := ui.Untrack(func() float32 {
			pixels := dip(v)
			if fitted := fit(pixels); fitted != pixels {
				v = fromDIP(fitted)
			}
			return max(l.low, min(l.high, v))
		})
		if next == value.Peek() {
			return
		}
		value.Set(next)
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(next)
		}
	}
	dragging, hovered := ui.NewSignal(false), ui.NewSignal(false)
	var handle ui.Element
	root.Children(func() {
		pane := func(slot Slot, build func(), leading bool) {
			ui.Column().Style(partStyle(t, ComponentSplitter, slot, slots, func() (look, s.Attr) {
				a := s.Of(s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip))
				if leading {
					if mode.Get().vertical {
						a = s.Of(a, s.Height(shown.Get()))
					} else {
						a = s.Of(a, s.Width(shown.Get()))
					}
					a = s.Of(a, s.NoShrink(true))
				} else {
					a = s.Of(a, s.Grow(1))
				}
				return look{}, a
			})).Children(func() {
				if build != nil {
					build()
				}
			})
		}
		pane(Leading, first, true)
		ui.Box().Style(s.Dynamic(func() s.Attr {
			if mode.Get().vertical {
				return s.Of(s.Height(1), s.NoShrink(true))
			}
			return s.Of(s.Width(1), s.NoShrink(true))
		})).Children(func() {
			fallback := message("divider")
			handle = ui.Box().Role(ui.RoleSplitter).Label(func() string {
				if v := opts().Label; v != "" {
					return v
				}
				return fallback()
			}).Focusable().FocusRing(true).Disabled(func() bool { return opts().Disabled || t.disabledIn() }).OnHover(hovered.Set).Style(partStyle(t, ComponentSplitter, SeparatorSlot, slots, func() (look, s.Attr) {
				grip := t.Get().spacing(8)
				a := s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(grip), s.Left(s.Percent(50)), s.TranslatePercent(-50, 0), s.Cursor(s.CursorResizeEW))
				if mode.Get().vertical {
					a = s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(grip), s.Top(s.Percent(50)), s.TranslatePercent(0, -50), s.Cursor(s.CursorResizeNS))
				}
				return look{}, a
			}))
			// Paint in the one-DIP layout box, outside the translated hit area,
			// so the native layout aligns the line to device pixels.
			ui.Box().IgnoreInput(true).Role(ui.RoleNone).Style(partStyle(t, ComponentSplitter, Indicator, slots, func() (look, s.Attr) {
				tk := t.Get()
				color := tk.Border
				if !opts().Disabled && !t.disabledIn() && (hovered.Get() || dragging.Get() || handle.FocusVisible()) {
					color = tk.Primary
				}
				return look{base: part{Background: Set(color)}}, s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(0))
			}))
			ui.Watch(func() [4]float64 {
				l := limits.Get()
				return [4]float64{float64(l.low), float64(l.high), float64(normalized.Get()), float64(step())}
			}, func(v, _ [4]float64) { handle.Range(v[0], v[1], v[2]).Step(v[3]) })
			resizePointer(handle, dragging, func(e ui.PointerEvent) float32 {
				m := mode.Peek()
				if m.vertical {
					return e.Window.Y
				}
				if m.rtl {
					return -e.Window.X
				}
				return e.Window.X
			}, shown.Peek, func(v float32) { change(ui.Untrack(func() float32 { return fromDIP(v) })) }, nil)
			handle.OnKey(func(e ui.KeyEvent) bool {
				if e.Mods != 0 {
					return false
				}
				m, l := mode.Peek(), limits.Peek()
				back, next := ui.KeyLeft, ui.KeyRight
				if m.vertical {
					back, next = ui.KeyUp, ui.KeyDown
				} else if m.rtl {
					back, next = next, back
				}
				at, by := ui.Untrack(current), ui.Untrack(step)
				switch e.Key {
				case back:
					if by > 0 {
						change(at - by)
					}
				case next:
					if by > 0 {
						change(at + by)
					}
				case ui.KeyHome:
					change(l.low)
				case ui.KeyEnd:
					change(l.high)
				default:
					return false
				}
				showKeyboardFocus(handle)
				return true
			})
		})
		pane(Trailing, second, false)
	})
	ui.Watch(func() struct {
		mode     splitMode
		disabled bool
	} {
		return struct {
			mode     splitMode
			disabled bool
		}{mode.Get(), opts().Disabled || t.disabledIn()}
	}, func(_, _ struct {
		mode     splitMode
		disabled bool
	}) {
		dragging.Set(false)
		if mode.Peek().vertical {
			handle.Orientation(ui.Vertical)
		} else {
			handle.Orientation(ui.Horizontal)
		}
	})
	return root
}
