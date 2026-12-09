package nui

import (
	"strings"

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
	text := ""
	for word := range strings.SplitSeq(o.Alt, " ") {
		for _, r := range word {
			text += string(r)
			break
		}
	}
	runes := []rune(text)
	return string(runes[:min(2, len(runes))])
}

// avatarLook is an avatar's look for some tokens: its parts and diameter.
type avatarLook struct {
	root     look
	size     float32
	fontSize float32
}

// avatar shows o as a Nuxt UI avatar. A component holding one may give its
// default diameter (diameter returns it and true), which an explicit
// o.Size still overrides. A decorative avatar, as in a button its label
// names, is no image to assistive technology: its alt would repeat in the
// name of what holds it.
func avatar(t Theme, o AvatarOptions, diameter func() (float32, bool), decorative bool) ui.Element {
	c := ui.Current()
	text := avatarText(o)
	al := ui.NewMemoFunc(func() avatarLook {
		tk := t.Get()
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
	e := ui.Box().Style(o.style(t, ComponentAvatar, Root, func() (look, s.Attr) {
		l := al.Get()
		return l.root, s.Of(s.Width(l.size), s.Height(l.size), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip))
	}))
	alt := o.Alt
	if alt == "" {
		alt = o.Text
	}
	switch {
	case decorative:
		e.AccessHidden(true)
	case alt != "":
		e.Role(ui.RoleImage).Label(alt)
	}
	e.Children(func() {
		switch {
		case o.Image != nil:
			ui.Image(o.Image).Fit(ui.Cover).Style(o.style(t, ComponentAvatar, Body, func() (look, s.Attr) {
				return look{}, s.Of(s.Width(s.Fill), s.Height(s.Fill))
			}))
		case o.Icon != nil:
			ui.Icon(o.Icon).Style(o.style(t, ComponentAvatar, Leading, func() (look, s.Attr) {
				half := al.Get().size * .5
				return look{}, s.Of(s.Width(half), s.Height(half))
			}))
		default:
			ui.Text(text).Style(o.style(t, ComponentAvatar, Label, func() (look, s.Attr) {
				return look{}, s.Of(s.FontSize(al.Get().fontSize), s.SingleLine(true))
			}))
		}
	})
	return e
}
