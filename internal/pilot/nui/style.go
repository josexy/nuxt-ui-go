package nui

import (
	"maps"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Optional distinguishes inheritance from an explicit zero, false or transparent value.
type Optional[T any] struct {
	Value T
	Set   bool
}

func Set[T any](v T) Optional[T] { return Optional[T]{Value: v, Set: true} }

func valueOr[T any](v Optional[T], fallback T) T {
	if v.Set {
		return v.Value
	}
	return fallback
}

type Size uint8

const (
	SizeDefault Size = iota
	XS
	SM
	MD
	LG
	XL
)

type Color uint8

const (
	ColorDefault Color = iota
	Primary
	Secondary
	Success
	Info
	Warning
	Error
	Neutral
)

type Variant uint8

const (
	VariantDefault Variant = iota
	Solid
	Outline
	Soft
	Subtle
	Ghost
	LinkVariant
	None
)

type Component string

const (
	ComponentButton   Component = "button"
	ComponentCheckbox Component = "checkbox"
	ComponentSwitch   Component = "switch"
	ComponentModal    Component = "modal"
)

type Slot string

const (
	Root        Slot = "root"
	Label       Slot = "label"
	Leading     Slot = "leading"
	Trailing    Slot = "trailing"
	Header      Slot = "header"
	Body        Slot = "body"
	Footer      Slot = "footer"
	Description Slot = "description"
	ErrorSlot   Slot = "error"
	Indicator   Slot = "indicator"
	Thumb       Slot = "thumb"
	Backdrop    Slot = "backdrop"
	Panel       Slot = "panel"
	Close       Slot = "close"
	Title       Slot = "title"
)

// PartStyle contains appearance and spacing only. It cannot remove roles or input behavior.
type PartStyle struct {
	Background, Foreground, BorderColor           Optional[s.Color]
	Radius, BorderWidth, Opacity                  Optional[float32]
	FontSize, LineHeight, PaddingX, PaddingY, Gap Optional[float32]
	Font                                          Optional[string]
	Weight                                        Optional[int]
	Shadow                                        Optional[ShadowTokens]
	// ring is a focus ring drawn around the part, set by recipes only.
	ring Optional[s.Color]
}

type Styles map[Slot]PartStyle

type ComponentTheme struct {
	Color   Color
	Size    Size
	Variant Variant
	UI      Styles
}

// Slots are style attributes for a component's parts, merged over nui's
// look: the 1.0 counterpart of a Style callback, as Nuxt UI's ui prop. They
// may hold states (s.Hover(...)), transitions and bindings.
type Slots map[Slot]s.Attr

// Decoration is shared by components with several styling slots.
type Decoration struct {
	UI    Styles
	Slots Slots
}

func mergeValue[T any](a, b Optional[T]) Optional[T] {
	if b.Set {
		return b
	}
	return a
}

func mergeStyle(a, b PartStyle) PartStyle {
	a.Background = mergeValue(a.Background, b.Background)
	a.Foreground = mergeValue(a.Foreground, b.Foreground)
	a.BorderColor = mergeValue(a.BorderColor, b.BorderColor)
	a.Radius = mergeValue(a.Radius, b.Radius)
	a.BorderWidth = mergeValue(a.BorderWidth, b.BorderWidth)
	a.Opacity = mergeValue(a.Opacity, b.Opacity)
	a.FontSize = mergeValue(a.FontSize, b.FontSize)
	a.LineHeight = mergeValue(a.LineHeight, b.LineHeight)
	a.PaddingX = mergeValue(a.PaddingX, b.PaddingX)
	a.PaddingY = mergeValue(a.PaddingY, b.PaddingY)
	a.Gap = mergeValue(a.Gap, b.Gap)
	a.Font = mergeValue(a.Font, b.Font)
	a.Weight = mergeValue(a.Weight, b.Weight)
	a.Shadow = mergeValue(a.Shadow, b.Shadow)
	a.ring = mergeValue(a.ring, b.ring)
	return a
}

// shadows is the part's shadow list: its shadow, the border drawn as an
// inset shadow (Nuxt's ring-inset, which takes no room in the layout), and
// the focus ring outside it.
func (p PartStyle) shadows() []s.BoxShadow {
	var out []s.BoxShadow
	if p.Shadow.Set {
		v := p.Shadow.Value
		out = append(out, s.BoxShadow{Y: v.OffsetY, Blur: v.Blur, Color: v.Color})
	}
	if p.BorderWidth.Set && p.BorderWidth.Value > 0 {
		color := s.Transparent
		if p.BorderColor.Set {
			color = p.BorderColor.Value
		}
		out = append(out, s.BoxShadow{Spread: p.BorderWidth.Value, Color: color, Inset: true})
	}
	if p.ring.Set {
		out = append(out, s.BoxShadow{Spread: 3, Color: p.ring.Value})
	}
	return out
}

func (p PartStyle) shadowed() bool {
	return p.Shadow.Set || p.BorderWidth.Set || p.BorderColor.Set || p.ring.Set
}

// attr is the part's style attributes, for the properties it sets.
func (p PartStyle) attr() s.Attr {
	var a []s.Attr
	if p.Background.Set {
		a = append(a, s.Background(p.Background.Value))
	}
	if p.Foreground.Set {
		a = append(a, s.TextColor(p.Foreground.Value))
	}
	if p.Radius.Set {
		a = append(a, s.Radius(p.Radius.Value))
	}
	if p.Opacity.Set {
		a = append(a, s.Opacity(p.Opacity.Value))
	}
	if p.Font.Set {
		a = append(a, s.Font(p.Font.Value))
	}
	if p.FontSize.Set {
		a = append(a, s.FontSize(p.FontSize.Value))
	}
	if p.LineHeight.Set {
		a = append(a, s.LineHeight(p.LineHeight.Value))
	}
	if p.Weight.Set {
		a = append(a, s.FontWeight(p.Weight.Value))
	}
	if p.PaddingX.Set {
		a = append(a, s.PaddingX(p.PaddingX.Value))
	}
	if p.PaddingY.Set {
		a = append(a, s.PaddingY(p.PaddingY.Value))
	}
	if p.Gap.Set {
		a = append(a, s.Gap(p.Gap.Value))
	}
	if p.shadowed() {
		a = append(a, s.Shadow(p.shadows()))
	}
	return s.Of(a...)
}

// diff is what over changes of base: the properties it sets to another
// value. The shadow list is one property: any change of what makes it
// carries all of it.
func diff(base, over PartStyle) PartStyle {
	var d PartStyle
	pick := func(b, o Optional[s.Color], dst *Optional[s.Color]) {
		if o.Set && o != b {
			*dst = o
		}
	}
	pickF := func(b, o Optional[float32], dst *Optional[float32]) {
		if o.Set && o != b {
			*dst = o
		}
	}
	pick(base.Background, over.Background, &d.Background)
	pick(base.Foreground, over.Foreground, &d.Foreground)
	pickF(base.Radius, over.Radius, &d.Radius)
	pickF(base.Opacity, over.Opacity, &d.Opacity)
	pickF(base.FontSize, over.FontSize, &d.FontSize)
	pickF(base.LineHeight, over.LineHeight, &d.LineHeight)
	pickF(base.PaddingX, over.PaddingX, &d.PaddingX)
	pickF(base.PaddingY, over.PaddingY, &d.PaddingY)
	pickF(base.Gap, over.Gap, &d.Gap)
	if over.Font.Set && over.Font != base.Font {
		d.Font = over.Font
	}
	if over.Weight.Set && over.Weight != base.Weight {
		d.Weight = over.Weight
	}
	if over.Shadow != base.Shadow || over.BorderWidth != base.BorderWidth || over.BorderColor != base.BorderColor || over.ring != base.ring {
		d.Shadow, d.BorderWidth, d.BorderColor, d.ring = over.Shadow, over.BorderWidth, over.BorderColor, over.ring
		if !d.shadowed() {
			// Nothing over a shadow the base has: an empty list clears it.
			d.Shadow = Set(ShadowTokens{Color: s.Transparent})
		}
	}
	return d
}

// state is what a recipe styles a part for. Pressing looks as hovering does.
type state struct{ hover, focus bool }

// look is a part's style in each interactive state.
type look struct{ base, hover, focus PartStyle }

// attr is the look as attributes: the base, and each state as what it
// changes of the base, so that hover and keyboard focus combine.
func (l look) attr() s.Attr {
	hover := diff(l.base, l.hover).attr()
	return s.Of(l.base.attr(), s.Hover(hover), s.Pressed(hover), s.FocusVisible(diff(l.base, l.focus).attr()))
}

type looks map[Slot]look

func (l looks) attr(slot Slot) s.Attr { return l[slot].attr() }

func cloneStyles(src Styles) Styles {
	out := make(Styles, len(src))
	maps.Copy(out, src)
	return out
}

// WithComponent returns an isolated snapshot. Caller maps are copied.
func (t Tokens) WithComponent(component Component, patch ComponentTheme) Tokens {
	out := make(map[Component]ComponentTheme, len(t.components)+1)
	maps.Copy(out, t.components)
	base := out[component]
	if patch.Color != ColorDefault {
		base.Color = patch.Color
	}
	if patch.Size != SizeDefault {
		base.Size = patch.Size
	}
	if patch.Variant != VariantDefault {
		base.Variant = patch.Variant
	}
	base.UI = cloneStyles(base.UI)
	for slot, style := range patch.UI {
		base.UI[slot] = mergeStyle(base.UI[slot], style)
	}
	out[component] = base
	t.components = out
	return t
}

func sizeIndex(size Size) int {
	if size < XS || size > XL {
		return 2
	}
	return int(size - XS)
}

func defaults(t Tokens, id Component, fallback ComponentTheme) ComponentTheme {
	global := t.components[id]
	if global.Color != ColorDefault {
		fallback.Color = global.Color
	}
	if global.Size != SizeDefault {
		fallback.Size = global.Size
	}
	if global.Variant != VariantDefault {
		fallback.Variant = global.Variant
	}
	return fallback
}

func selected(base, instance ComponentTheme) ComponentTheme {
	if instance.Color != ColorDefault {
		base.Color = instance.Color
	}
	if instance.Size != SizeDefault {
		base.Size = instance.Size
	}
	if instance.Variant != VariantDefault {
		base.Variant = instance.Variant
	}
	return base
}

// resolve applies global parts before explicit instance semantics and final
// instance parts, as before 1.0, once for each interactive state.
func resolve(t Tokens, id Component, fallback, instance ComponentTheme, recipe func(ComponentTheme, state) Styles) (ComponentTheme, looks) {
	base := defaults(t, id, fallback)
	actual := selected(base, instance)
	one := func(st state) Styles {
		styles := recipe(base, st)
		for slot, style := range t.components[id].UI {
			styles[slot] = mergeStyle(styles[slot], style)
		}
		if instance.Color != ColorDefault || instance.Variant != VariantDefault || instance.Size != SizeDefault {
			for slot, style := range recipe(actual, st) {
				var overlay PartStyle
				if instance.Color != ColorDefault || instance.Variant != VariantDefault {
					overlay.Background, overlay.Foreground = style.Background, style.Foreground
					overlay.BorderColor, overlay.BorderWidth, overlay.ring = style.BorderColor, style.BorderWidth, style.ring
				}
				if instance.Size != SizeDefault {
					overlay.FontSize, overlay.LineHeight, overlay.Weight = style.FontSize, style.LineHeight, style.Weight
					overlay.Radius, overlay.PaddingX, overlay.PaddingY, overlay.Gap = style.Radius, style.PaddingX, style.PaddingY, style.Gap
				}
				styles[slot] = mergeStyle(styles[slot], overlay)
			}
		}
		for slot, style := range instance.UI {
			styles[slot] = mergeStyle(styles[slot], style)
		}
		return styles
	}
	b, h, f := one(state{}), one(state{hover: true}), one(state{focus: true})
	out := make(looks, len(b))
	for slot := range b {
		out[slot] = look{b[slot], h[slot], f[slot]}
	}
	return actual, out
}

func appearance(t Tokens, color Color, variant Variant, st state) PartStyle {
	hover, focus := st.hover, st.focus
	c := t.color(color)
	if color == Neutral && variant == Solid {
		c = t.InvertedBackground
	}
	p := PartStyle{Background: Set(s.Transparent), Foreground: Set(c), BorderWidth: Set(float32(0)), BorderColor: Set(s.Transparent)}
	switch variant {
	case Solid:
		p.Background = Set(c)
		p.Foreground = Set(t.Inverted)
		if hover {
			if color == Neutral {
				p.Background = Set(c.Alpha(.90))
			} else {
				p.Background = Set(c.Alpha(.75))
			}
		}
	case Outline:
		p.BorderWidth = Set(float32(1))
		p.BorderColor = Set(c.Alpha(.5))
		if focus {
			p.BorderColor = Set(c)
		}
		if color == Neutral {
			p.Background = Set(t.Background)
			p.Foreground = Set(t.Text)
			p.BorderColor = Set(t.BorderAccented)
			if focus {
				p.BorderColor = Set(t.Highlighted)
			}
		}
		if hover {
			if color == Neutral {
				p.Background = Set(t.Elevated)
			} else {
				p.Background = Set(c.Alpha(.10))
			}
		}
	case Soft, Subtle:
		p.Background = Set(c.Alpha(.10))
		if hover {
			p.Background = Set(c.Alpha(.15))
		}
		if color == Neutral {
			p.Background = Set(t.Elevated)
			p.Foreground = Set(t.Text)
			if hover {
				p.Background = Set(t.Accented.Alpha(.75))
			}
		}
		if variant == Subtle {
			p.BorderWidth = Set(float32(1))
			p.BorderColor = Set(c.Alpha(.25))
			if color == Neutral {
				p.BorderColor = Set(t.BorderAccented)
			}
			if focus {
				p.BorderColor = Set(c)
			}
		}
	case Ghost:
		if color == Neutral {
			p.Foreground = Set(t.Text)
		}
		if hover {
			if color == Neutral {
				p.Background = Set(t.Elevated)
			} else {
				p.Background = Set(c.Alpha(.10))
			}
		}
	case LinkVariant:
		if color == Neutral {
			p.Foreground = Set(t.Muted)
		}
		if hover {
			p.Foreground = Set(c.Alpha(.75))
			if color == Neutral {
				p.Foreground = Set(t.Text)
			}
		}
	}
	if t.HighContrast {
		if variant == Solid {
			p.Background = Set(c)
		}
		if p.BorderWidth.Value > 0 {
			p.BorderColor = Set(c)
		}
	}
	return p
}

// transitions keeps one Transition per duration: ui.Animate takes a pointer,
// which a style compares, so that a restyle with the same timing is no change.
var transitions sync.Map // map[time.Duration]*ui.Transition

// fadeColors is Nuxt's transition-colors for a surface with these tokens, or
// nothing where colour changes are immediate.
func (t Tokens) fadeColors() s.Attr {
	d := t.Motion.Transition
	if d <= 0 || !t.fades() {
		return s.Of()
	}
	if tr, ok := transitions.Load(d); ok {
		return ui.Animate(tr.(*ui.Transition))
	}
	tr, _ := transitions.LoadOrStore(d, &ui.Transition{Colors: true, Shadow: true, Animation: ui.Animation{Duration: d, Ease: ui.EaseOut}})
	return ui.Animate(tr.(*ui.Transition))
}

// slot is the style of a part: nui's look, then the instance's attributes.
func (d Decoration) slot(slot Slot, look func() s.Attr) s.Attr {
	if a, ok := d.Slots[slot]; ok {
		return s.Of(s.Dynamic(look), a)
	}
	return s.Dynamic(look)
}
