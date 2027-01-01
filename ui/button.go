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
	Avatar                                    *AvatarOptions // Used when no leading icon or leading loading indicator is shown.
	LoadingIcon                               *ui.SVG
	LoadingTrailing                           bool // Place loading at the trailing edge unless Leading is set.
	// Active shows the button chosen, in ActiveColor and ActiveVariant where
	// set, and tells assistive technology it is checked.
	Active        bool
	ActiveColor   Color
	ActiveVariant Variant
	Animate       Optional[bool]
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

func controlStyle(t Tokens, m controlMetrics) part {
	return part{Font: Set(t.Font), FontSize: Set(m.Font), LineHeight: Set(m.Line / m.Font), Weight: Set(500), Radius: Set(t.Radius), PaddingX: Set(m.X), PaddingY: Set(m.Y), Gap: Set(m.Gap)}
}

// grouped gives p the corners of a control in a FieldGroup: the group's
// outer corners rounded, its inner ones square.
func grouped(p part, g groupPart, rtl bool) part {
	r := p.Radius.Value
	first, last := float32(0), float32(0)
	if g.first {
		first = r
	}
	if g.last {
		last = r
	}
	if g.vertical {
		p.corners = Set([4]float32{first, first, last, last})
		return p
	}
	// Corners are physical; right to left, the first item is at the right.
	if rtl {
		first, last = last, first
	}
	p.corners = Set([4]float32{first, last, last, first})
	return p
}

// buttonLook is a button's look for some tokens, options and label.
type buttonLook struct {
	root, label, leading, trailing look
	icon                           float32
}

func resolveButton(t Theme, tk Tokens, o ButtonOptions, label string, id Component, fallback ComponentTheme, rtl func() bool, pointerFocus bool) buttonLook {
	if o.Neutral {
		o.Color = Neutral
	}
	if o.Active {
		if o.ActiveColor != ColorDefault {
			o.Color = o.ActiveColor
		}
		if o.ActiveVariant != VariantDefault {
			o.Variant = o.ActiveVariant
		}
	}
	square := o.Square || label == ""
	sc := t.inScope()
	config, l := resolve(tk, id, fallback, ComponentTheme{Color: o.Color, Size: t.sizeIn(o.Size), Variant: o.Variant}, interactive, func(v ComponentTheme, st state) parts {
		if pointerFocus {
			st.focus = false
		}
		m := buttonMetrics(tk, v.Size)
		root := mergePart(controlStyle(tk, m), appearance(tk, v.Color, v.Variant, st))
		if st.focus {
			root.ring = Set(tk.focusColor(v.Color))
		}
		if square {
			root.PaddingX = root.PaddingY
		}
		if sc.group != nil {
			root = grouped(root, sc.group(), rtl())
		}
		return parts{Root: root, Label: {}, Leading: {}, Trailing: {}}
	})
	return buttonLook{root: l[Root], label: l[Label], leading: l[Leading], trailing: l[Trailing], icon: buttonMetrics(tk, config.Size).Icon}
}

// iconPart is what an icon slot shows: a key that makes it anew only when it
// changes, not as the theme or the options around it do.
type iconPart struct {
	icon *ui.SVG
	// avatar shows the options' avatar, which follows them: an avatar
	// changing restyles it in place.
	avatar bool
	spin   bool
	period time.Duration // A loading icon's turn; 0 keeps it still.
}

// Button shows label in a Nuxt UI button. label is a string, or a function,
// signal or memo giving one, which it follows; so are props.
func Button[L ui.StringValue, P ButtonProps](t Theme, label L, props P) ui.Element {
	button := makeButton(t, label, props, nil)
	commitOnTap(button)
	return button
}

// MyGo moves focus after a touch click. Finish composition on release
// before OnClick reads the text, leaving focus and KeepFocus to MyGo.
// ObserveInput alone also sees releases over a button that never took
// the press. OnPress alone also sees cancellations and Space.
func commitOnTap(button ui.Element) {
	c := ui.Current()
	var released bool
	button.ObserveInput(func(ev ui.InputEvent) {
		released = ev.Kind == ui.InputPointerUp && ev.Pointer == ui.PointerTouch && ev.Button == 0 && !ev.Canceled
	})
	button.OnPress(func(down bool) {
		if !down && released {
			released = false
			commitComposition(c)
		}
	})
}

func makeButton[L ui.StringValue, P ButtonProps](t Theme, label L, props P, pointerFocus func() bool) ui.Element {
	opts := options[ButtonOptions](props)
	text := stringOf(label)
	first := ui.Untrack(opts)
	if ui.Untrack(text) == "" && first.AccessibleLabel == "" {
		panic("nui: icon-only Button requires AccessibleLabel")
	}
	e := ui.ButtonBase().FocusRing(false).
		Disabled(func() bool { o := opts(); return o.Disabled || o.Loading }).
		Busy(func() bool { return opts().Loading })
	// A button chosen by Active is checked to assistive technology. MyGo's
	// Selected look would draw over nui's, so the state is set alone.
	_, static := any(props).(ButtonOptions)
	if !static || first.Active {
		e.Checked(func() bool { return opts().Active })
	}
	// The label names the button as given, as MyGo's own button does, so
	// that a message the app's catalog said keeps its translation. Options
	// that may change name it with AccessibleLabel, and with none, by the
	// label's text, which keeps its translation too.
	switch {
	case static && first.AccessibleLabel != "":
		e.Label(first.AccessibleLabel)
	case static:
		e.Label(label)
	default:
		e.Label(func() string { return opts().AccessibleLabel })
	}
	return renderButton(t, e, labelOf(label), opts, ComponentButton, ComponentTheme{Color: Primary, Size: MD, Variant: Solid}, pointerFocus)
}

// label is a component's label as it was given: what it says now, and its
// text element. The text takes the value itself, so that a message an
// app's catalog said (i18n.Say) is said again in place as the language
// changes, as in MyGo's own widgets; made of a function, MyGo could not
// tell it from other text and would make the window's view anew.
type label struct {
	get  func() string
	text func() ui.Element
}

func labelOf[V ui.StringValue](v V) label {
	return label{get: stringOf(v), text: func() ui.Element { return ui.Text(v) }}
}

// buttonView gives e, a button's base, the look and parts of a Nuxt UI
// button; Button and Toggle share it. The caller names e.
func buttonView(t Theme, e ui.Element, l label, opts func() ButtonOptions, id Component, fallback ComponentTheme) ui.Element {
	return renderButton(t, e, l, opts, id, fallback, nil)
}

func renderButton(t Theme, e ui.Element, l label, opts func() ButtonOptions, id Component, fallback ComponentTheme, pointerFocus func() bool) ui.Element {
	focusOnKeys(e, ui.KeyEnter, ui.KeySpace, ui.KeyEscape)
	text := l.get
	c := *ui.Current()
	rtl := func() bool { return c.Direction() == ui.RightToLeft }
	lk := ui.NewMemoFunc(func() buttonLook {
		return resolveButton(t, t.Get(), opts(), text(), id, fallback, rtl, pointerFocus != nil && pointerFocus())
	}, nil)
	slots := func() Slots { return opts().Slots }
	block := func() bool { return opts().Block }
	e.Style(partStyle(t, id, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		layout := s.Attr{}
		if block() {
			layout = s.Of(s.Width(s.Fill), s.Justify(s.Center))
		}
		fade := s.Attr{}
		if valueOr(opts().Animate, true) {
			fade = tk.fadeColors()
		}
		return lk.Get().root, s.Of(fade, layout)
	}))
	iconStyle := func(slot Slot, l func(buttonLook) look, end bool) s.Attr {
		return partStyle(t, id, slot, slots, func() (look, s.Attr) {
			bl := lk.Get()
			size := s.Of(s.Width(bl.icon), s.Height(bl.icon), s.NoShrink(true))
			if end && block() {
				// Nuxt's ms-auto: a block's trailing icon ends the row.
				size = s.Of(size, s.MarginStart(s.AutoMargin))
			}
			return l(bl), size
		})
	}
	loading := func(o ButtonOptions, trailing bool) (iconPart, bool) {
		if !o.Loading || (o.LoadingTrailing && o.Leading == nil) != trailing {
			return iconPart{}, false
		}
		icon := o.LoadingIcon
		if icon == nil {
			icon = lucide.LoaderCircle()
		}
		p := iconPart{icon: icon, spin: true}
		if tk := t.Get(); valueOr(o.Animate, true) && tk.fades() {
			p.period = max(tk.Motion.Spin, 0)
		}
		return p, true
	}
	e.Children(func() {
		ui.DynamicOn(func() iconPart {
			o := opts()
			if p, ok := loading(o, false); ok {
				return p
			}
			if o.Leading != nil {
				return iconPart{icon: o.Leading}
			}
			return iconPart{avatar: o.Avatar != nil}
		}, func(p iconPart) {
			switch {
			case p.icon != nil:
				buttonIcon(p).Style(iconStyle(Leading, func(l buttonLook) look { return l.leading }, false))
			case p.avatar:
				avatar(t, avatarIn(func() *AvatarOptions { return opts().Avatar }), func() float32 { return lk.Get().icon }, true).
					Style(partStyle(t, id, Leading, slots, func() (look, s.Attr) { return lk.Get().leading, s.Attr{} }))
			}
		})
		ui.Show(func() bool { return text() != "" }, func() {
			l.text().Style(partStyle(t, id, Label, slots, func() (look, s.Attr) {
				return lk.Get().label, s.Of(s.SingleLine(true), s.MinWidth(0))
			}))
		})
		ui.DynamicOn(func() iconPart {
			o := opts()
			if p, ok := loading(o, true); ok {
				return p
			}
			return iconPart{icon: o.Trailing}
		}, func(p iconPart) {
			if p.icon != nil {
				buttonIcon(p).Style(iconStyle(Trailing, func(l buttonLook) look { return l.trailing }, true))
			}
		})
	})
	return e
}

// buttonIcon is an icon, or a loading icon turning once every p.period. It
// turns at paint time, with no binding, and goes on while the desktop asks
// for less motion, as MyGo's spinner does; only Off, or Animate false,
// keeps it still (a zero period).
func buttonIcon(p iconPart) ui.Element {
	e := ui.Icon(p.icon)
	if p.spin && p.period > 0 {
		turn := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: p.period, Value: 360, Ease: ui.Linear}},
			ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true})
		e.Style(ui.LivePose(ui.AnimatedPose{Rotate: turn}))
	}
	return e
}

type LinkOptions struct {
	URL              string
	Color            Color
	Active, Disabled bool
	Decoration
}

// LinkProps is what Link takes for its options: options set once, or a
// function giving them.
type LinkProps interface {
	LinkOptions | func() LinkOptions
}

// Link shows label as a link. Activation passes a nonempty URL to
// [ui.Context.OpenURL]. Check untrusted URLs with [ui.SafeToOpen] first.
// An OnClick handler on the returned element replaces the default action.
func Link[L ui.StringValue, P LinkProps](t Theme, label L, props P) ui.Element {
	opts := options[LinkOptions](props)
	slots := func() Slots { return opts().Slots }
	e := linkBase().Label(label).Disabled(func() bool { return opts().Disabled }).FocusRing(false)
	lk := ui.NewMemoFunc(func() looks {
		tk, o := t.Get(), opts()
		_, l := resolve(tk, ComponentLink, ComponentTheme{Color: Primary}, ComponentTheme{Color: o.Color}, interactive, func(v ComponentTheme, st state) parts {
			foreground := tk.Muted
			if o.Active {
				foreground = tk.color(v.Color)
			} else if st.hover {
				foreground = tk.Text
			}
			root := part{Foreground: Set(foreground), Font: Set(tk.Font), FontSize: Set(tk.text(14)), LineHeight: Set(float32(20.0 / 14)), Radius: Set(tk.Radius)}
			if st.focus {
				root.ring = Set(tk.focusColor(v.Color))
			}
			return parts{Root: root, Label: {}}
		})
		return l
	}, nil)
	// Text-only colour changes show at once: a Link has no transition.
	e.Style(partStyle(t, ComponentLink, Root, slots, func() (look, s.Attr) { return lk.Get()[Root], s.Attr{} }))
	e.Children(func() {
		ui.Text(label).Style(partStyle(t, ComponentLink, Label, slots, func() (look, s.Attr) {
			return lk.Get()[Label], s.SingleLine(true)
		}))
	})
	c := ui.Current()
	e.OnClick(func() {
		if url := ui.Untrack(opts).URL; url != "" {
			c.OpenURL(url)
		}
	})
	return e
}

type IconOptions struct {
	Size  Optional[float32]
	Color Optional[s.Color]
	Label string
	Decoration
}

// IconProps is what Icon takes for its options: options set once, or a
// function giving them.
type IconProps interface {
	IconOptions | func() IconOptions
}

// Icon shows svg, a 20 DIP icon by default in the text's colour.
func Icon[V ui.SVGValue, P IconProps](t Theme, svg V, props P) ui.Element {
	opts := options[IconOptions](props)
	e := ui.Icon(svg).Label(func() string { return opts().Label })
	follow(props, func() bool { return opts().Label != "" }, func(named bool) {
		if named {
			e.Role(ui.RoleImage)
		} else {
			e.Role(ui.RoleNone)
		}
	})
	e.Style(partStyle(t, ComponentIcon, Root, func() Slots { return opts().Slots }, func() (look, s.Attr) {
		o := opts()
		size := valueOr(o.Size, t.Get().text(20))
		layout := s.Of(s.Width(size), s.Height(size), s.NoShrink(true))
		if o.Color.Set {
			layout = s.Of(layout, s.TextColor(o.Color.Value))
		}
		return look{}, layout
	}))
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
