package nui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type AvatarOptions struct {
	Image     *ui.Bitmap
	Icon      *ui.SVG
	Text, Alt string
	Color     Color
	Size      Size
	Decoration
	// spin turns the icon once every spin, as Empty's loading icon; 0
	// keeps it still.
	spin time.Duration
}

func avatarSize(t Tokens, size Size) float32 {
	return t.text([5]float32{24, 28, 32, 36, 40}[sizeIndex(size)])
}

// avatarText is what an avatar without an image or icon shows: its Text,
// else the first letters of the first two words of Alt, as Nuxt derives
// fallback initials from alt while text is literal.
func avatarText(o AvatarOptions) string {
	if o.Text != "" {
		return o.Text
	}
	var text strings.Builder
	for word := range strings.SplitSeq(o.Alt, " ") {
		for _, r := range word {
			text.WriteString(string(r))
			break
		}
	}
	runes := []rune(text.String())
	return string(runes[:min(2, len(runes))])
}

// avatarLook is an avatar's look for some tokens: its parts and diameter.
type avatarLook struct {
	root     look
	size     float32
	fontSize float32
}

// avatarKind is what an avatar shows: an image, an icon or text. A change
// of kind makes its content anew; a change of text does not.
type avatarKind struct {
	image *ui.Bitmap
	icon  *ui.SVG
	spin  time.Duration
}

// avatar shows opts as a Nuxt UI avatar, following them. A component
// holding one may give its default diameter (diameter returns it and true),
// which an explicit Size still overrides, and outer, the attributes of its
// own part on the avatar (from partAttrs), which go over the avatar's. A
// decorative avatar, as in a button its label names, is no image to
// assistive technology: its alt would repeat in the name of what holds it.
//
// outer goes in the avatar's one binding rather than a second Style: MyGo
// stops restyling an element by one s.Dynamic when a later one first gives
// nothing, as an empty slot does (TestMyGoLaterEmptyDynamic).
func avatar(t Theme, opts func() AvatarOptions, diameter func() (float32, bool), decorative bool, outer func() s.Attr) ui.Element {
	c := ui.Current()
	if diameter == nil {
		diameter = func() (float32, bool) { return 0, false }
	}
	al := ui.NewMemoFunc(func() avatarLook {
		tk, o := t.Get(), opts()
		text := avatarText(o)
		config, l := resolve(tk, ComponentAvatar, ComponentTheme{Color: Neutral, Size: MD}, ComponentTheme{Color: o.Color, Size: o.Size}, nil, func(v ComponentTheme, _ state) parts {
			color, bg := tk.color(v.Color), tk.color(v.Color).Alpha(.10)
			if v.Color == Neutral {
				color, bg = tk.Muted, tk.Elevated
			}
			return parts{Root: {Background: Set(bg), Foreground: Set(color), Radius: Set(float32(999)), Font: Set(tk.Font), Weight: Set(500)}}
		})
		size := avatarSize(tk, config.Size)
		fontSize := tk.text([5]float32{12, 14, 16, 18, 20}[sizeIndex(config.Size)])
		if d, ok := diameter(); ok && o.Size == SizeDefault {
			size, fontSize = d, d/2
		}
		if text != "" {
			// Long initials shrink to three quarters of the avatar.
			attrs := s.Of(s.Font(tk.Font), s.FontSize(fontSize), s.FontWeight(500))
			if w := c.ShapeText(text, attrs, 0).Width; w > size*.75 {
				fontSize *= size * .75 / w
			}
		}
		return avatarLook{root: l[Root], size: size, fontSize: fontSize}
	}, nil)
	slots := func() Slots { return opts().Slots }
	own := partAttrs(t, ComponentAvatar, Root, slots, func() (look, s.Attr) {
		l := al.Get()
		return l.root, s.Of(s.Width(l.size), s.Height(l.size), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip))
	})
	if outer == nil {
		outer = func() s.Attr { return s.Attr{} }
	}
	e := ui.Box().Style(s.Dynamic(func() s.Attr { return s.Of(own(), outer()) }))
	alt := func() string {
		o := opts()
		if o.Alt != "" {
			return o.Alt
		}
		return o.Text
	}
	if decorative {
		e.AccessHidden(true)
	} else {
		// An avatar with no name is no image to assistive technology.
		e.Role(ui.RoleImage).Label(alt).AccessHidden(func() bool { return alt() == "" })
	}
	e.Children(func() {
		ui.DynamicOn(func() avatarKind {
			o := opts()
			if o.Image != nil {
				return avatarKind{image: o.Image}
			}
			return avatarKind{icon: o.Icon, spin: o.spin}
		}, func(k avatarKind) {
			switch {
			case k.image != nil:
				ui.Image(k.image).Fit(ui.Cover).Style(partStyle(t, ComponentAvatar, Body, slots, func() (look, s.Attr) {
					return look{}, s.Of(s.Width(s.Fill), s.Height(s.Fill))
				}))
			case k.icon != nil:
				buttonIcon(iconPart{icon: k.icon, spin: k.spin > 0, period: k.spin}).Style(partStyle(t, ComponentAvatar, Leading, slots, func() (look, s.Attr) {
					half := al.Get().size * .5
					return look{}, s.Of(s.Width(half), s.Height(half))
				}))
			default:
				ui.Text(func() string { return avatarText(opts()) }).Style(partStyle(t, ComponentAvatar, Label, slots, func() (look, s.Attr) {
					return look{}, s.Of(s.FontSize(al.Get().fontSize), s.SingleLine(true))
				}))
			}
		})
	})
	return e
}

// avatarIn follows the avatar options a component holds: none while they
// are nil, as the component removes its avatar then.
func avatarIn(o func() *AvatarOptions) func() AvatarOptions {
	return func() AvatarOptions {
		if a := o(); a != nil {
			return *a
		}
		return AvatarOptions{}
	}
}
