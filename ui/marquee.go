package nui

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type MarqueeOptions struct {
	Label              string
	Vertical, Reverse  bool
	Orientation        Orientation
	PauseOnHover       bool
	Speed, Gap, Height float32
	Active             Optional[bool]
	Disabled           bool
	Paused             *ui.Signal[bool]
	// Repeat defaults to four; explicit zero mounts no copies.
	Repeat  Optional[int]
	Overlay Optional[bool]
	// ContentKey remounts presentation copies and resets their phase.
	ContentKey string
	Decoration
}
type MarqueeProps interface {
	MarqueeOptions | func() MarqueeOptions
}

type marqueeConfig struct {
	period, speed, offset        float32
	repeat                       int
	vertical, reverse, full, run bool
	key                          string
}

// Marquee scrolls presentation-only content with native paint-time poses.
// offset accepts phase assignments and receives a snapshot when the motion
// configuration changes or pauses; it is not a per-frame progress feed. Nil
// offset and Paused use instance-local signals. Content runs once per copy mount.
func Marquee[P MarqueeProps](t Theme, offset *ui.Signal[float32], props P, content func()) ui.Element {
	opts := options[MarqueeOptions](props)
	if offset == nil {
		offset = ui.NewSignal(float32(0))
	}
	paused := ui.Untrack(opts).Paused
	if paused == nil {
		paused = ui.NewSignal(false)
	}
	direction := *ui.Current()
	rtl := ui.NewMemo(func() bool { return direction.Direction() == ui.RightToLeft })
	slots := func() Slots { return opts().Slots }
	vert := func() bool { o := opts(); return o.Vertical || vertical(o.Orientation) }
	gap := func() float32 {
		o := opts()
		if o.Gap > 0 {
			return o.Gap
		}
		return t.Get().spacing(64)
	}
	copies := ui.NewMemoFunc(func() []int {
		n := valueOr(opts().Repeat, 4)
		if n < 0 {
			panic("nui: Marquee repeat must be non-negative")
		}
		ids := make([]int, n)
		for i := range ids {
			ids[i] = i
		}
		return ids
	}, slices.Equal)
	hovered := ui.NewSignal(false)
	root := ui.Box().Role(ui.RoleGroup).Label(func() string { return opts().Label }).Focusable().FocusRing(true).Disabled(func() bool { return opts().Disabled || t.disabledIn() }).OnHover(hovered.Set).Style(partStyle(t, ComponentMarquee, Root, slots, func() (look, s.Attr) {
		h := opts().Height
		if h <= 0 {
			h = 44
		}
		return look{}, s.Of(s.Height(h), s.MinWidth(0), s.Overflow(s.Clip))
	}))
	root.OnKey(func(e ui.KeyEvent) bool {
		if e.Mods == 0 && e.Key == ui.KeySpace && root.Focused() {
			showKeyboardFocus(root)
			paused.Set(!paused.Peek())
			return true
		}
		return false
	})
	rootSize := root.Size()
	measured := ui.NewSignal(ui.Size{})
	x, y := ui.NewAnimated(0, ui.Animation{}), ui.NewAnimated(0, ui.Animation{})
	root.Children(func() {
		ui.Box().IgnoreInput(true).AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0), ui.LivePose(ui.AnimatedPose{X: x, Y: y})).Children(func() {
			ui.DynamicOn(func() string { return opts().ContentKey }, func(string) {
				ui.For(copies.Get, func(i int) int { return i }, func(i int) {
					copy := ui.Row().Style(partStyle(t, ComponentMarquee, Body, slots, func() (look, s.Attr) {
						size, first := rootSize.Get(), measured.Get()
						g := gap()
						axis := s.Horizontal
						pos := s.Of(s.Left(float32(i)*(first.Width+g)), s.Top(s.Percent(50)), s.TranslatePercent(0, -50), s.MinWidth(size.Width))
						if vert() {
							axis = s.Vertical
							pos = s.Of(s.Top(float32(i)*(first.Height+g)), s.Left(s.Percent(50)), s.TranslatePercent(-50, 0), s.MinHeight(size.Height))
						}
						return look{base: part{Gap: Set(g)}}, s.Of(s.Position(s.Absolute), s.Direction(axis), s.Align(s.Center), s.Justify(s.SpaceAround), pos)
					}))
					copy.Children(func() {
						if content != nil {
							content()
						}
					})
					if i == 0 {
						size := copy.Size()
						ui.Watch(size.Get, func(v, _ ui.Size) { measured.Set(v) })
					}
				})
			})
		})
		ui.Show(func() bool { return valueOr(opts().Overlay, true) }, func() {
			for _, start := range []bool{true, false} {
				ui.Box().IgnoreInput(true).AccessHidden(true).Style(s.Dynamic(func() s.Attr {
					tk := t.Get()
					angle := float32(90)
					a := s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(s.Percent(33.33)))
					if vert() {
						angle = 180
						a = s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(s.Percent(33.33)))
						if start {
							a = s.Of(a, s.Top(0))
						} else {
							a = s.Of(a, s.Bottom(0))
							angle = 0
						}
					} else if start {
						a = s.Of(a, s.Left(0))
					} else {
						a = s.Of(a, s.Right(0))
						angle = 270
					}
					return s.Of(a, ui.GradientFill(ui.LinearGradient{From: tk.Background, To: tk.Background.Alpha(0), Angle: angle}))
				}))
			}
		})
	})
	visible := root.InView(ui.InViewOptions{})
	windowActive, windowHidden := ui.Current().WindowActive(), ui.Current().WindowHidden()
	cfg := ui.NewMemo(func() marqueeConfig {
		o, first := opts(), measured.Get()
		n := len(copies.Get())
		vertical := vert()
		period := first.Width + gap()
		viewport := rootSize.Get()
		ready := viewport.Width > 0 && first.Width >= viewport.Width
		if vertical {
			period = first.Height + gap()
			ready = viewport.Height > 0 && first.Height >= viewport.Height
		}
		if !ready {
			period = 0
		}
		for _, v := range []float32{o.Speed, o.Gap, o.Height, offset.Get()} {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				panic("nui: Marquee dimensions, speed and phase must be finite")
			}
		}
		speed := o.Speed
		if speed <= 0 {
			speed = 32
		}
		reverse := o.Reverse
		if !vertical && rtl.Get() {
			reverse = !reverse
		}
		full := t.Get().moves()
		run := full && n > 0 && period > gap() && valueOr(o.Active, true) && !paused.Get() && !o.Disabled && !t.disabledIn() && visible.Get() && windowActive.Get() && !windowHidden.Get() && (!o.PauseOnHover || !hovered.Get()) && !root.FocusWithin()
		return marqueeConfig{period, speed, offset.Get(), n, vertical, reverse, full, run, o.ContentKey}
	})
	var previous marqueeConfig
	published := offset.Peek()
	firstConfiguration := true
	phase := x
	visual := func(c marqueeConfig, p float32) float32 {
		if c.reverse {
			return p - float32(max(0, c.repeat-1))*c.period
		}
		return -p
	}
	ui.Watch(cfg.Get, func(v, _ marqueeConfig) {
		if v.repeat > 0 && v.period <= ui.Untrack(gap) {
			previous.run = false
			x.Stop()
			y.Stop()
			if !v.full {
				previous = v
				published = 0
				offset.Set(0)
				x.Jump(0)
				y.Jump(0)
			}
			return // Normalize against committed content geometry, not the gap alone.
		}
		at := -phase.Peek()
		if previous.reverse {
			at = phase.Peek() + float32(max(0, previous.repeat-1))*previous.period
		}
		if firstConfiguration || v.offset != published {
			firstConfiguration = false
			at = v.offset
		}
		if v.key != previous.key || !v.full || v.repeat == 0 {
			at = 0
		}
		if v.period > 0 {
			at = float32(math.Mod(float64(at), float64(v.period)))
			if at < 0 {
				at += v.period
			}
			if at >= v.period {
				at = 0
			}
		} else {
			at = 0
		}
		x.Stop()
		y.Stop()
		x.Jump(0)
		y.Jump(0)
		phase = x
		if v.vertical {
			phase = y
		}
		previous = v
		published = at
		offset.Set(at)
		phase.Jump(visual(v, at))
		if v.run {
			d := time.Duration(float64((v.period-at)/v.speed) * float64(time.Second))
			phase.Animate(visual(v, v.period), ui.Animation{Duration: max(time.Millisecond, d), Ease: ui.Linear})
		}
	})
	ui.Watch(func() bool { return x.Settled() && y.Settled() }, func(done, _ bool) {
		if !done || !previous.run {
			return
		}
		v := previous
		phase.Jump(visual(v, 0))
		phase.Play([]ui.Keyframe{{Value: visual(v, 0)}, {At: max(time.Millisecond, time.Duration(float64(v.period/v.speed)*float64(time.Second))), Value: visual(v, v.period), Ease: ui.Linear}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
	})
	return root
}
