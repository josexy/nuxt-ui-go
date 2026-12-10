package nui

import (
	"reflect"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type ButtonOptions struct {
	Variant Variant
	Color   Color
	Size    Size
	// Neutral selects the neutral palette; Color: Neutral is preferred.
	Neutral, Disabled, Loading, Block, Square bool
	AccessibleLabel                           string
	Leading, Trailing                         *ui.SVG
	LoadingIcon                               *ui.SVG
	LoadingTrailing                           bool // Place loading at the trailing edge unless Leading is set.
	Animate                                   Optional[bool]
	Decoration
}

// ButtonProps is what Button takes for its options: options set once, or a
// function giving them, which the button follows as what it reads changes.
type ButtonProps interface {
	ButtonOptions | func() ButtonOptions
}

type controlMetrics struct{ Font, Line, X, Y, Gap, Icon float32 }

func buttonMetrics(t Tokens, size Size) controlMetrics {
	metrics := [5]controlMetrics{{12, 16, 8, 4, 4, 16}, {12, 16, 10, 6, 6, 16}, {14, 20, 10, 6, 6, 20}, {14, 20, 12, 8, 8, 20}, {16, 24, 12, 8, 8, 24}}
	m := metrics[sizeIndex(size)]
	m.Font, m.Line = t.text(m.Font), t.text(m.Line)
	m.X, m.Y, m.Gap = t.spacing(m.X), t.spacing(m.Y), t.spacing(m.Gap)
	m.Icon = t.text(m.Icon)
	return m
}

func controlStyle(t Tokens, m controlMetrics) PartStyle {
	return PartStyle{Font: Set(t.Font), FontSize: Set(m.Font), LineHeight: Set(m.Line / m.Font), Weight: Set(500), Radius: Set(t.Radius), PaddingX: Set(m.X), PaddingY: Set(m.Y), Gap: Set(m.Gap)}
}

// buttonLook is a button's parts' styles for one theme, options and label.
type buttonLook struct {
	root, label, leading, trailing s.Attr
}

func resolveButton(t Tokens, o ButtonOptions, label string) buttonLook {
	if o.Neutral {
		o.Color = Neutral
	}
	square := o.Square || label == ""
	config, l := resolve(t, ComponentButton, ComponentTheme{Color: Primary, Size: MD, Variant: Solid}, ComponentTheme{Color: o.Color, Size: o.Size, Variant: o.Variant, UI: o.UI}, func(v ComponentTheme, st state) Styles {
		m := buttonMetrics(t, v.Size)
		root := mergeStyle(controlStyle(t, m), appearance(t, v.Color, v.Variant, st))
		if st.focus {
			root.ring = Set(t.focusColor(v.Color))
		}
		if square {
			root.PaddingX = root.PaddingY
		}
		return Styles{Root: root}
	})
	m := buttonMetrics(t, config.Size)
	root := s.Of(l.attr(Root), t.fadeColors())
	if o.Block {
		root = s.Of(root, s.Width(s.Fill), s.Justify(s.Center))
	}
	icon := s.Of(s.Width(m.Icon), s.Height(m.Icon), s.NoShrink(true))
	trailing := s.Of(icon, l.attr(Trailing))
	if o.Block {
		// Nuxt's ms-auto: a block's trailing icon ends the row.
		trailing = s.Of(trailing, s.MarginStart(s.AutoMargin))
	}
	return buttonLook{
		root:     root,
		label:    s.Of(s.SingleLine(true), s.MinWidth(0), l.attr(Label)),
		leading:  s.Of(icon, l.attr(Leading)),
		trailing: trailing,
	}
}

// iconPart is what an icon slot shows: a key that makes it anew only when it
// changes, not as the theme or the options around it do.
type iconPart struct {
	icon     *ui.SVG
	spin     bool
	animated bool
	period   time.Duration
	visible  bool
}

// Button shows label in a Nuxt UI button. label is a string, or a function,
// signal or memo giving one, which it follows; so are props.
func Button[L ui.StringValue, P ButtonProps](t Theme, label L, props P) ui.Element {
	opts := options[ButtonOptions](props)
	text := stringOf(label)
	first := ui.Untrack(opts)
	if ui.Untrack(text) == "" && first.AccessibleLabel == "" {
		panic("nui: icon-only Button requires AccessibleLabel")
	}
	look := ui.NewMemoFunc(func() buttonLook { return resolveButton(t.Get(), opts(), text()) }, nil)
	e := ui.ButtonBase().FocusRing(false).
		Disabled(func() bool { o := opts(); return o.Disabled || o.Loading }).
		Busy(func() bool { return opts().Loading }).
		Label(func() string {
			if a := opts().AccessibleLabel; a != "" {
				return a
			}
			return text()
		})
	e.Style(first.slot(Root, func() s.Attr { return look.Get().root }))
	spinning := func(o ButtonOptions) (*ui.SVG, bool, time.Duration) {
		tk := t.Get()
		icon := o.LoadingIcon
		if icon == nil {
			icon = lucide.LoaderCircle()
		}
		return icon, tk.fades() && valueOr(o.Animate, true), tk.Motion.Spin
	}
	e.Children(func() {
		ui.DynamicOn(func() iconPart {
			o := opts()
			if o.Loading && (!o.LoadingTrailing || o.Leading != nil) {
				icon, animated, period := spinning(o)
				return iconPart{icon: icon, spin: true, animated: animated, period: period, visible: true}
			}
			return iconPart{icon: o.Leading, visible: o.Leading != nil}
		}, func(p iconPart) {
			if p.visible {
				buttonIcon(p).Style(first.slot(Leading, func() s.Attr { return look.Get().leading }))
			}
		})
		ui.Show(func() bool { return text() != "" }, func() {
			ui.Text(label).Style(first.slot(Label, func() s.Attr { return look.Get().label }))
		})
		ui.DynamicOn(func() iconPart {
			o := opts()
			if o.Loading && o.LoadingTrailing && o.Leading == nil {
				icon, animated, period := spinning(o)
				return iconPart{icon: icon, spin: true, animated: animated, period: period, visible: true}
			}
			return iconPart{icon: o.Trailing, visible: o.Trailing != nil}
		}, func(p iconPart) {
			if p.visible {
				buttonIcon(p).Style(first.slot(Trailing, func() s.Attr { return look.Get().trailing }))
			}
		})
	})
	return e
}

// buttonIcon is an icon, or a loading icon turning once a period. It turns
// at paint time, with no binding, and goes on while the desktop asks for less
// motion, as MyGo's spinner does; only Motion.Disabled stops it.
func buttonIcon(p iconPart) ui.Element {
	e := ui.Icon(p.icon)
	if p.spin {
		if p.animated && p.period > 0 {
			turn := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: p.period, Value: 360, Ease: ui.Linear}},
				ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true})
			e.Style(ui.LivePose(ui.AnimatedPose{Rotate: turn}))
		}
	}
	return e
}

// options turns a component's props, its options or a function giving them,
// into a function. A function is memoized: the parts reading the options run
// it once for each change of what it reads.
func options[O any](props any) func() O {
	switch x := props.(type) {
	case O:
		return func() O { return x }
	case func() O:
		return ui.NewMemoFunc(x, nil).Get
	}
	panic("nui: unsupported options")
}

// stringOf turns a ui.StringValue into a function.
func stringOf[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case string:
		return func() string { return x }
	case func() string:
		return x
	case interface{ Get() string }:
		return x.Get
	}
	// A named string type.
	str := reflect.ValueOf(v).String()
	return func() string { return str }
}
