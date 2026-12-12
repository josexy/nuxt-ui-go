package nui

import (
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ContainerOptions struct {
	// MaxWidth defaults to the tokens' ContainerWidth. Padding is the
	// horizontal padding, which otherwise follows the window's width.
	MaxWidth, Padding Optional[float32]
	Decoration
}

// ContainerProps is what Container takes for its options: options set
// once, or a function giving them.
type ContainerProps interface {
	ContainerOptions | func() ContainerOptions
}

// widthStep returns a memo of the first of steps the window's width
// reaches, by breakpoints: what a part sized by Tailwind's sm and lg
// breakpoints follows, restyled only as the window crosses one.
func widthStep(breakpoints []float32, steps []float32) *ui.Memo[float32] {
	size := ui.Current().Size()
	return ui.NewMemo(func() float32 {
		w := size.Get().Width
		for i, breakpoint := range slices.Backward(breakpoints) {
			if w >= breakpoint {
				return steps[i+1]
			}
		}
		return steps[0]
	})
}

// explicit puts attrs, a component's options set explicitly, before the
// instance's slot for slot: over the theme's slot, under the instance's.
func explicit(slots Slots, slot Slot, attrs ...s.Attr) Slots {
	if len(attrs) == 0 {
		return slots
	}
	out := maps.Clone(slots)
	if out == nil {
		out = Slots{}
	}
	out[slot] = s.Of(s.Of(attrs...), slots[slot])
	return out
}

// Container centers content, made once as the container is, and limits its
// width. Its horizontal padding follows the window's width: 16 DIPs, 24
// from 640 and 32 from 1024, times the density.
func Container[P ContainerProps](t Theme, props P, children func()) ui.Element {
	opts := options[ContainerOptions](props)
	step := widthStep([]float32{640, 1024}, []float32{16, 24, 32})
	slots := func() Slots {
		o := opts()
		var set []s.Attr
		if o.Padding.Set {
			set = append(set, s.PaddingX(o.Padding.Value))
		}
		if o.MaxWidth.Set {
			set = append(set, s.MaxWidth(o.MaxWidth.Value))
		}
		return explicit(o.Slots, Root, set...)
	}
	e := ui.Column().Style(partStyle(t, ComponentContainer, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		return look{base: part{PaddingX: Set(tk.spacing(step.Get())), Gap: Set(tk.spacing(16))}},
			s.Of(s.Width(s.Fill), s.MaxWidth(tk.ContainerWidth), s.AlignSelf(s.Center), s.MinWidth(0))
	}))
	if children != nil {
		e.Children(children)
	}
	return e
}

// Main is the window's main landmark, as Nuxt UI's <main>, holding
// children made once. A nested or preview Main opts out by replacing the
// role on the returned element as it is made: .Role(ui.RoleGroup).
func Main(t Theme, children func()) ui.Element {
	e := ui.Column().Role(ui.RoleMain).Style(partStyle(t, ComponentMain, Root, func() Slots { return nil }, func() (look, s.Attr) {
		tk := t.Get()
		return look{base: part{Foreground: Set(tk.Text), Font: Set(tk.Font), FontSize: Set(tk.text(14)), LineHeight: Set(float32(20.0 / 14))}},
			s.Of(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
	}))
	if children != nil {
		e.Children(children)
	}
	return e
}

type CardOptions struct {
	Variant            Variant
	Title, Description string
	// Header replaces the title and description, and Footer adds a row
	// below the body. They run once, each time their part is made.
	Header, Footer func()
	Decoration
}

// CardProps is what Card takes for its options: options set once, or a
// function giving them.
type CardProps interface {
	CardOptions | func() CardOptions
}

func surface(t Tokens, variant Variant) part {
	p := part{Radius: Set(t.radius(8)), Background: Set(t.Background), Foreground: Set(t.Text), BorderWidth: Set(float32(0)), BorderColor: Set(t.Border)}
	switch variant {
	case Solid:
		p.Background = Set(t.InvertedBackground)
		p.Foreground = Set(t.Inverted)
	case Soft:
		p.Background = Set(t.Elevated.Alpha(.5))
	case Subtle:
		p.Background = Set(t.Elevated.Alpha(.5))
		p.BorderWidth = Set(float32(1))
	default:
		p.BorderWidth = Set(float32(1))
	}
	return p
}

// cardLook is a card's look for some tokens, options and window width.
type cardLook struct {
	root, header, body, footer, label, description look
	solid                                          bool
}

// Card groups content in a surface: a header of a title and description,
// or the Header given, a body made once as the card is, and a footer. Lines
// divide the parts it shows, as Nuxt's divide-y, except on a solid card.
// The header and the footer come and go with the options, keeping the body.
func Card[P CardProps](t Theme, props P, body func()) ui.Element {
	opts := options[CardOptions](props)
	pad := widthStep([]float32{640}, []float32{16, 24})
	lk := ui.NewMemoFunc(func() cardLook {
		tk, o, contentPadding := t.Get(), opts(), pad.Get()
		config, ls := resolve(tk, ComponentCard, ComponentTheme{Variant: Outline}, ComponentTheme{Variant: o.Variant}, nil, func(v ComponentTheme, _ state) parts {
			fg, muted := tk.Highlighted, tk.Muted
			if v.Variant == Solid {
				fg, muted = tk.Inverted, tk.Dimmed
			}
			section := part{PaddingX: Set(tk.spacing(contentPadding)), PaddingY: Set(tk.spacing(16)), Gap: Set(tk.spacing(8))}
			header := section
			header.Gap = Set(tk.spacing(4))
			body := section
			body.PaddingY = Set(tk.spacing(contentPadding))
			return parts{
				Root:        surface(tk, v.Variant),
				Header:      header,
				Body:        body,
				Footer:      section,
				Label:       {Foreground: Set(fg), Weight: Set(600), FontSize: Set(tk.text(16)), LineHeight: Set(float32(24.0 / 16))},
				Description: {Foreground: Set(muted), FontSize: Set(tk.text(14))},
			}
		})
		return cardLook{root: ls[Root], header: ls[Header], body: ls[Body], footer: ls[Footer], label: ls[Label], description: ls[Description], solid: config.Variant == Solid}
	}, nil)
	slots := func() Slots { return opts().Slots }
	style := func(slot Slot, l func(cardLook) look, extra s.Attr) s.Attr {
		return partStyle(t, ComponentCard, slot, slots, func() (look, s.Attr) { return l(lk.Get()), extra })
	}
	hasHeader := func() bool { o := opts(); return o.Header != nil || o.Title != "" || o.Description != "" }
	hasFooter := func() bool { return opts().Footer != nil }
	divide := func() {
		ui.Box().Style(s.Height(1), s.NoShrink(true)).MaterialFunc(func() ui.Material {
			return lineMaterial{color: t.Get().Border, hairline: true}
		})
	}
	e := ui.Column().Style(style(Root, func(l cardLook) look { return l.root }, s.Of(s.MinWidth(0), s.Overflow(s.Clip))))
	e.Children(func() {
		ui.Show(hasHeader, func() {
			ui.Column().Style(style(Header, func(l cardLook) look { return l.header }, s.Attr{})).Children(func() {
				ui.DynamicOn(func() bool { return opts().Header != nil }, func(custom bool) {
					if custom {
						ui.Untrack(opts).Header()
						return
					}
					ui.Show(func() bool { return opts().Title != "" }, func() {
						ui.Text(func() string { return opts().Title }).Style(style(Label, func(l cardLook) look { return l.label }, s.Attr{}))
					})
					ui.Show(func() bool { return opts().Description != "" }, func() {
						ui.Text(func() string { return opts().Description }).Style(partStyle(t, ComponentCard, Description, slots, func() (look, s.Attr) {
							// Alone, the description keeps the title's top margin.
							var margin s.Attr
							if opts().Title == "" {
								margin = s.MarginTop(t.Get().spacing(4))
							}
							return lk.Get().description, margin
						}))
					})
				})
			})
		})
		if body != nil {
			ui.Show(func() bool { return hasHeader() && !lk.Get().solid }, divide)
			ui.Column().Style(style(Body, func(l cardLook) look { return l.body }, s.MinWidth(0))).Children(body)
		}
		ui.Show(func() bool { return hasFooter() && (hasHeader() || body != nil) && !lk.Get().solid }, divide)
		ui.Show(hasFooter, func() {
			ui.Row().Style(style(Footer, func(l cardLook) look { return l.footer }, s.Of(s.Align(s.Center), s.Wrap(true)))).
				Children(ui.Untrack(opts).Footer)
		})
	})
	return e
}

type SeparatorPosition uint8

const (
	SeparatorCenter SeparatorPosition = iota
	SeparatorStart
	SeparatorEnd
)

type SeparatorOptions struct {
	Label  string
	Icon   *ui.SVG
	Avatar *AvatarOptions
	// Content replaces the label, icon or avatar; it runs once, each time
	// the content is made.
	Content     func()
	Color       Color
	Size        Size // XS..XL correspond to 1..5 DIP.
	Type        SeparatorType
	Position    SeparatorPosition
	Vertical    bool // Kept for existing callers; either this or Orientation can select vertical.
	Orientation Orientation
	Decoration
}

// SeparatorProps is what Separator takes for its options: options set
// once, or a function giving them.
type SeparatorProps interface {
	SeparatorOptions | func() SeparatorOptions
}

// Separator draws a line, with a label, an icon, an avatar or content on
// it. The line is decorative: MyGo has no static separator role.
func Separator[P SeparatorProps](t Theme, props P) ui.Element {
	return separator(t, options[SeparatorOptions](props), false)
}

// separatorContent is what a separator shows on its line.
type separatorContent struct {
	custom, label, avatar bool
	icon                  *ui.SVG
}

func (c separatorContent) any() bool { return c.custom || c.label || c.avatar || c.icon != nil }

// separatorLook is a separator's configuration for some tokens and options.
type separatorLook struct {
	color     s.Color
	thickness float32
	hairline  bool
}

// separator is Separator; a hairline XS separator, as a menu's, is one
// device pixel at every scale.
func separator(t Theme, opts func() SeparatorOptions, hairline bool) ui.Element {
	isVertical := func() bool { o := opts(); return vertical(o.Orientation) || o.Vertical }
	lk := ui.NewMemo(func() separatorLook {
		tk, o := t.Get(), opts()
		if o.Position > SeparatorEnd || o.Type > SeparatorDotted {
			panic("nui: invalid separator position or type")
		}
		config := configure(tk, ComponentSeparator, ComponentTheme{Color: Neutral, Size: XS}, ComponentTheme{Color: o.Color, Size: o.Size})
		color := tk.color(config.Color)
		if config.Color == Neutral {
			color = tk.Border
		}
		return separatorLook{color: color, thickness: float32(sizeIndex(config.Size) + 1), hairline: hairline && config.Size == XS}
	})
	slots := func() Slots { return opts().Slots }
	content := func() separatorContent {
		o := opts()
		switch {
		case o.Content != nil:
			return separatorContent{custom: true}
		case o.Label != "":
			return separatorContent{label: true}
		case o.Icon != nil:
			return separatorContent{icon: o.Icon}
		}
		return separatorContent{avatar: o.Avatar != nil}
	}
	e := ui.Row().Style(partStyle(t, ComponentSeparator, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		if isVertical() {
			return look{}, s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Height(48), s.Gap(tk.spacing(8)))
		}
		return look{}, s.Of(s.Align(s.Center), s.Width(s.Fill), s.Gap(tk.spacing(12)))
	}))
	line := func() {
		l := ui.Box().Style(s.Dynamic(func() s.Attr {
			th := lk.Get().thickness
			if isVertical() {
				return s.Of(s.Grow(1), s.Width(th))
			}
			return s.Of(s.Grow(1), s.Height(th))
		}))
		styleLine(t, ComponentSeparator, Indicator, l, slots, func() (part, lineMaterial) {
			sl := lk.Get()
			return part{Background: Set(sl.color)}, lineMaterial{vertical: isVertical(), hairline: sl.hairline, pattern: opts().Type}
		})
	}
	body := func() {
		ui.Row().Style(partStyle(t, ComponentSeparator, Body, slots, func() (look, s.Attr) {
			tk := t.Get()
			return look{base: part{Foreground: Set(tk.Text), Weight: Set(500)}}, s.Of(s.NoShrink(true), s.Align(s.Center))
		})).Children(func() {
			ui.DynamicOn(content, func(k separatorContent) {
				switch {
				case k.custom:
					ui.Untrack(opts).Content()
				case k.label:
					ui.Text(func() string { return opts().Label }).Style(partStyle(t, ComponentSeparator, Label, slots, func() (look, s.Attr) {
						// A vertical separator's label wraps within its width.
						return look{base: part{FontSize: Set(t.Get().text(14))}}, s.Of(s.TextAlign(s.Center), s.SingleLine(!isVertical()))
					}))
				case k.icon != nil:
					ui.Icon(k.icon).Style(partStyle(t, ComponentSeparator, Leading, slots, func() (look, s.Attr) {
						tk := t.Get()
						size := tk.text(20)
						return look{base: part{Foreground: Set(tk.Text)}}, s.Of(s.Width(size), s.Height(size), s.NoShrink(true))
					}))
				case k.avatar:
					avatar(t, avatarIn(func() *AvatarOptions { return opts().Avatar }), func() (float32, bool) { return t.Get().text(20), true }, false,
						partAttrs(t, ComponentSeparator, Leading, slots, func() (look, s.Attr) { return look{}, s.Attr{} }))
				}
			})
		})
	}
	position := func() SeparatorPosition { return opts().Position }
	// The content stays where it is as the position changes, keeping its
	// focus and selection: the lines around it come and go.
	e.Children(func() {
		ui.Show(func() bool { return !content().any() || position() != SeparatorStart }, line)
		ui.Show(func() bool { return content().any() }, body)
		ui.Show(func() bool { return content().any() && position() != SeparatorEnd }, line)
	})
	return e
}
