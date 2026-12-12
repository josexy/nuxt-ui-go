package nui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type RangeSliderOptions struct {
	Label                 string
	Min, Max, Step        float64
	Disabled, ReadOnly    bool
	Orientation           Orientation
	Inverted, Tooltip     bool
	MinStepsBetweenThumbs int
	Color                 Color
	Size                  Size
	OnChange              func(float64, float64)
	OnCommit              func(float64, float64)
	Decoration
}
type RangeSliderProps interface {
	RangeSliderOptions | func() RangeSliderOptions
}
type rangeLimits struct {
	sliderRange
	gap float64
}

// RangeSlider composes two native focus and pointer targets on a shared rail.
// Each endpoint stops at the other endpoint and the configured minimum gap.
// App assignments remain app-owned; only effective user edits write/notify.
func RangeSlider[P RangeSliderProps](t Theme, low, high *ui.Signal[float64], props P) ui.Element {
	if low == nil || high == nil {
		panic("nui: RangeSlider requires two signals")
	}
	opts := options[RangeSliderOptions](props)
	limits := ui.NewMemo(func() rangeLimits {
		o := opts()
		if o.Min == 0 && o.Max == 0 {
			o.Max = 100
		}
		r := sliderLimits(SliderOptions{Min: Set(o.Min), Max: Set(o.Max), Step: o.Step})
		gap := float64(max(0, o.MinStepsBetweenThumbs)) * r.step
		if math.IsInf(gap, 0) || gap > r.hi-r.lo {
			panic("nui: invalid range slider gap")
		}
		return rangeLimits{r, gap}
	})
	c := *ui.Current()
	values := [2]*ui.Signal[float64]{low, high}
	isVertical := func() bool { return vertical(opts().Orientation) }
	reverse := func() bool { return (isVertical() || c.Direction() == ui.RightToLeft) != opts().Inverted }
	name := func() string {
		if label := opts().Label; label != "" {
			return label
		}
		if f := t.inScope().field; f != nil {
			return f.opts().Label
		}
		return ""
	}
	root := ui.Box().Role(ui.RoleGroup).Label(name).Disabled(func() bool { return opts().Disabled })
	slots := func() Slots { return opts().Slots }
	metrics := func() (float32, float32) {
		tk, o := t.Get(), opts()
		v := configure(tk, ComponentSlider, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: t.sizeIn(o.Size)})
		i := sizeIndex(v.Size)
		return tk.text([5]float32{12, 14, 16, 18, 20}[i]), tk.spacing([5]float32{6, 7, 8, 9, 10}[i])
	}
	fill := func() s.Color {
		tk, o := t.Get(), opts()
		v := configure(tk, ComponentSlider, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color})
		if inheritedFieldError(t, "") != "" {
			v.Color = Error
		}
		if v.Color == Neutral {
			return tk.InvertedBackground
		}
		return tk.color(v.Color)
	}
	root.Style(partStyle(t, ComponentSlider, Root, slots, func() (look, s.Attr) {
		thumb, _ := metrics()
		p := part{PaddingX: Set(thumb / 2)}
		a := s.Of(s.MinWidth(100), s.Width(s.Fill), s.Height(max(24, thumb)), s.Align(s.Center), s.Justify(s.Center))
		if isVertical() {
			p = part{PaddingY: Set(thumb / 2)}
			a = s.Of(s.MinWidth(0), s.Width(max(24, thumb)), s.Height(160), s.Align(s.Center), s.Justify(s.Center))
		}
		return look{base: p}, a
	}))
	root.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(low.Peek(), high.Peek())
		}
	})
	commit := func() {
		if fn := ui.Untrack(opts).OnCommit; fn != nil {
			fn(low.Peek(), high.Peek())
		}
	}
	endpointBounds := func(k int) (float64, float64) {
		r := limits.Get()
		other, delta := finite(high.Get()), -r.gap
		if k == 1 {
			other, delta = finite(low.Get()), r.gap
		}
		// Preserve decimal steps when subtracting a gap from the other endpoint.
		boundary, _ := strconv.ParseFloat(strconv.FormatFloat(other+delta, 'f', max(r.precision, sliderPrecision(other, r.step)), 64), 64)
		boundary = max(r.lo, min(r.hi, boundary))
		if k == 0 {
			return r.lo, boundary
		}
		return boundary, r.hi
	}
	set := func(k int, v float64) bool {
		if ui.Untrack(opts).ReadOnly {
			return false
		}
		r := ui.Untrack(limits.Get)
		v = snapSliderValue(v, r.lo, r.hi, r.step, r.precision)
		bounds := ui.Untrack(func() [2]float64 { from, to := endpointBounds(k); return [2]float64{from, to} })
		v = max(bounds[0], min(v, bounds[1]))
		if v == values[k].Peek() {
			return false
		}
		values[k].Set(v)
		root.SetChanged()
		return true
	}
	var track ui.Element
	var thumbs [2]ui.Element
	// Track clicks and overlapping thumbs can move focus to a different
	// element. Focus marks it keyboard-visible even for a pointer transfer.
	pointerThumb := ui.NewSignal(-1)
	focusThumb := func(k int) {
		thumbs[k].Focus()
		pointerThumb.Set(k)
	}
	dragging := -1
	chooseOnMove := false
	start := [2]float64{}
	ui.Watch(root.FocusWithin, func(focused, _ bool) {
		if !focused {
			dragging = -1
		}
	})
	// Read-only may retain focus, but cancels any ongoing user gesture.
	follow(props, func() bool { return opts().ReadOnly }, func(readOnly bool) {
		if readOnly {
			dragging = -1
		}
	})
	pointer := func(k int) func(ui.PointerEvent) {
		return func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerCancel {
				dragging = -1
				return
			}
			if ev.Button != 0 {
				return
			}
			if ev.Kind == ui.PointerRelease {
				if dragging >= 0 && start != [2]float64{low.Peek(), high.Peek()} {
					commit()
				}
				dragging = -1
				return
			}
			if ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove || ui.Untrack(opts).ReadOnly {
				return
			}
			if ev.Kind == ui.PointerMove && dragging < 0 {
				return
			}
			r := track.Bounds()
			f := (ev.Window.X - r.X) / max(r.W, 1)
			if ui.Untrack(isVertical) {
				f = (ev.Window.Y - r.Y) / max(r.H, 1)
			}
			if ui.Untrack(reverse) {
				f = 1 - f
			}
			lim := ui.Untrack(limits.Get)
			v := lim.lo + float64(max(0, min(f, 1)))*(lim.hi-lim.lo)
			if ev.Kind == ui.PointerPress {
				dragging = k
				start = [2]float64{low.Peek(), high.Peek()}
				chooseOnMove = k >= 0 && start[0] == start[1]
				if dragging < 0 {
					dragging = 0
					if v > high.Peek() || math.Abs(v-high.Peek()) < math.Abs(v-low.Peek()) {
						dragging = 1
					}
				}
				focusThumb(dragging)
			}
			if chooseOnMove {
				// A press can land off-center. Wait for a distinct step before choosing.
				v = snapSliderValue(v, lim.lo, lim.hi, lim.step, lim.precision)
				if ev.Kind == ui.PointerPress || v == start[0] {
					return
				}
				dragging = 0
				if v > start[0] {
					dragging = 1
				}
				chooseOnMove = false
				focusThumb(dragging)
			}
			set(dragging, v)
		}
	}
	root.OnPointer(pointer(-1))
	ratio := func(k int) float32 {
		r := limits.Get()
		f := float32(max(0, min((finite(values[k].Get())-r.lo)/(r.hi-r.lo), 1)))
		if reverse() {
			f = 1 - f
		}
		return f
	}
	root.Children(func() {
		track = ui.Box().Style(s.Radius(999), s.Dynamic(func() s.Attr {
			_, thickness := metrics()
			if isVertical() {
				return s.Of(s.Width(thickness), s.Height(s.Fill))
			}
			return s.Of(s.Width(s.Fill), s.Height(thickness))
		}), t.Style(func(tk Tokens) s.Attr { return s.Background(tk.Accented) }))
		track.Children(func() {
			ui.Box().IgnoreInput(true).Style(s.Position(s.Absolute), partStyle(t, ComponentSlider, Indicator, slots, func() (look, s.Attr) {
				a, b := ratio(0), ratio(1)
				start, width := min(a, b), float32(math.Abs(float64(b-a)))
				shape := s.Of(s.Left(s.Percent(start*100)), s.Top(0), s.Width(s.Percent(width*100)), s.Height(s.Fill))
				if isVertical() {
					shape = s.Of(s.Left(0), s.Top(s.Percent(start*100)), s.Width(s.Fill), s.Height(s.Percent(width*100)))
				}
				return look{base: part{Background: Set(fill()), Radius: Set(float32(999))}}, shape
			}))
			for k := range 2 {
				key := "rangeMinimum"
				if k == 1 {
					key = "rangeMaximum"
				}
				named := namedMessage(key, name)
				label := func() string { return strings.TrimSpace(named()) }
				e := ui.Box().Focusable().Role(ui.RoleSlider).FocusRing(false).Label(label).ReadOnly(func() bool { return opts().ReadOnly })
				thumbs[k] = e
				e.OnFocus(func(focused bool) {
					if !focused && pointerThumb.Peek() == k {
						pointerThumb.Set(-1)
					}
				})
				if k == 0 {
					bindField(t, e, label)
				}
				e.Error(func() string { return inheritedFieldError(t, "") })
				ui.Watch(func() struct {
					from, to, step float64
					vertical       bool
				} {
					from, to := endpointBounds(k)
					return struct {
						from, to, step float64
						vertical       bool
					}{from, to, limits.Get().step, isVertical()}
				}, func(v, _ struct {
					from, to, step float64
					vertical       bool
				}) {
					e.Range(v.from, v.to, values[k]).Step(v.step)
					o := ui.Horizontal
					if v.vertical {
						o = ui.Vertical
					}
					e.Orientation(o)
				})
				e.Style(s.Position(s.Absolute), s.TranslatePercent(-50, -50), partStyle(t, ComponentSlider, Thumb, slots, func() (look, s.Attr) {
					thumb, _ := metrics()
					f := ratio(k)
					shape := s.Of(s.Width(thumb+4), s.Height(thumb+4), s.Left(s.Percent(f*100)), s.Top(s.Percent(50)))
					if isVertical() {
						shape = s.Of(s.Width(thumb+4), s.Height(thumb+4), s.Left(s.Percent(50)), s.Top(s.Percent(f*100)))
					}
					p := part{Background: Set(t.Get().Background), BorderColor: Set(fill()), BorderWidth: Set(float32(2)), Radius: Set(float32(999))}
					if e.FocusVisible() && pointerThumb.Get() != k {
						p.ring = Set(fill().Alpha(.25))
					}
					return look{base: p}, shape
				}))
				e.OnPointer(pointer(k))
				e.OnKey(func(key ui.KeyEvent) bool {
					if key.Mods != 0 && key.Mods != ui.Shift || !slices.Contains(sliderKeys, key.Key) {
						return false
					}
					pointerThumb.Set(-1)
					if ui.Untrack(opts).ReadOnly {
						return true
					}
					r, o := ui.Untrack(limits.Get), ui.Untrack(opts)
					if set(k, sliderKeyValue(key.Key, key.Mods == ui.Shift, finite(values[k].Peek()), r.lo, r.hi, r.step, vertical(o.Orientation), o.Inverted, ui.Untrack(c.Direction) == ui.RightToLeft)) {
						commit()
					}
					return true
				})
				ui.TooltipBase(e, func() string {
					v := values[k].Get()
					if !opts().Tooltip {
						return ""
					}
					return fmt.Sprint(v)
				}, func(tip ui.Element) {
					tip.Style(t.Style(func(tk Tokens) s.Attr {
						return s.Of(s.Padding(4, 8), s.Background(tk.Background), s.TextColor(tk.Text), s.Radius(tk.radius(4)))
					}))
					ui.Text(func() string { return fmt.Sprint(values[k].Get()) })
				})
			}
		})
	})
	return root
}
