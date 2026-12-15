package nui

import (
	"runtime"
	"strconv"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type BadgeOptions struct {
	Color             Color
	Variant           Variant
	Size              Size
	Square            bool
	Leading, Trailing *ui.SVG
	Avatar            *AvatarOptions // Used when Leading is nil.
	Decoration
}

// BadgeProps is what Badge takes for its options: options set once, or a
// function giving them, which the badge follows.
type BadgeProps interface {
	BadgeOptions | func() BadgeOptions
}

func badgeMetrics(t Tokens, size Size) controlMetrics {
	metrics := [5]controlMetrics{{8, 12, 4, 2, 4, 12}, {10, 12, 6, 4, 4, 12}, {12, 16, 8, 4, 4, 16}, {14, 20, 8, 4, 6, 20}, {16, 24, 10, 4, 6, 24}}
	m := metrics[sizeIndex(size)]
	m.Font, m.Line = t.text(m.Font), t.text(m.Line)
	m.X, m.Y, m.Gap = t.spacing(m.X), t.spacing(m.Y), t.spacing(m.Gap)
	return m
}

// badgeLook is a badge's look for some tokens, options and label.
type badgeLook struct {
	root, label, leading, trailing look
	icon, avatar                   float32
}

// Badge shows label in a Nuxt UI badge. label is a string, or a function,
// signal or memo giving one, which it follows; so are props.
func Badge[L ui.StringValue, P BadgeProps](t Theme, label L, props P) ui.Element {
	opts := options[BadgeOptions](props)
	l := labelOf(label)
	c := ui.Current()
	rtl := func() bool { return c.Direction() == ui.RightToLeft }
	sc := t.inScope()
	lk := ui.NewMemoFunc(func() badgeLook {
		tk, o := t.Get(), opts()
		// An icon-only badge has equal padding on all sides.
		square := o.Square || l.get() == ""
		config, ls := resolve(tk, ComponentBadge, ComponentTheme{Color: Primary, Variant: Solid, Size: MD}, ComponentTheme{Color: o.Color, Variant: o.Variant, Size: t.sizeIn(o.Size)}, nil, func(v ComponentTheme, st state) parts {
			if v.Variant > Subtle {
				panic("nui: Badge supports solid, outline, soft and subtle")
			}
			root := mergePart(controlStyle(tk, badgeMetrics(tk, v.Size)), appearance(tk, v.Color, v.Variant, st))
			if v.Size == XS || v.Size == SM {
				root.Radius = Set(tk.radius(4))
			}
			if square {
				root.PaddingX = root.PaddingY
			}
			if sc.group != nil {
				root = grouped(root, sc.group(), rtl())
			}
			return parts{Root: root, Label: {}, Leading: {}, Trailing: {}}
		})
		i := sizeIndex(config.Size)
		return badgeLook{root: ls[Root], label: ls[Label], leading: ls[Leading], trailing: ls[Trailing],
			icon: tk.text([5]float32{12, 12, 16, 20, 24}[i]), avatar: tk.text([5]float32{16, 16, 16, 20, 20}[i])}
	}, nil)
	slots := func() Slots { return opts().Slots }
	e := ui.Row().Style(partStyle(t, ComponentBadge, Root, slots, func() (look, s.Attr) {
		return lk.Get().root, s.Of(s.Align(s.Center), s.NoShrink(true))
	}))
	icon := func(slot Slot, part func(badgeLook) look) s.Attr {
		return partStyle(t, ComponentBadge, slot, slots, func() (look, s.Attr) {
			bl := lk.Get()
			return part(bl), s.Of(s.Width(bl.icon), s.Height(bl.icon), s.NoShrink(true))
		})
	}
	e.Children(func() {
		ui.DynamicOn(func() iconPart {
			if o := opts(); o.Leading != nil {
				return iconPart{icon: o.Leading}
			}
			return iconPart{avatar: opts().Avatar != nil}
		}, func(p iconPart) {
			switch {
			case p.icon != nil:
				ui.Icon(p.icon).Style(icon(Leading, func(bl badgeLook) look { return bl.leading }))
			case p.avatar:
				avatar(t, avatarIn(func() *AvatarOptions { return opts().Avatar }), func() (float32, bool) { return lk.Get().avatar, true }, false,
					partAttrs(t, ComponentBadge, Leading, slots, func() (look, s.Attr) { return lk.Get().leading, s.Attr{} }))
			}
		})
		// An empty label must not reserve a gap beside an icon-only badge.
		ui.Show(func() bool { return l.get() != "" }, func() {
			l.text().Style(partStyle(t, ComponentBadge, Label, slots, func() (look, s.Attr) {
				return lk.Get().label, s.SingleLine(true)
			}))
		})
		ui.DynamicOn(func() *ui.SVG { return opts().Trailing }, func(svg *ui.SVG) {
			if svg != nil {
				ui.Icon(svg).Style(icon(Trailing, func(bl badgeLook) look { return bl.trailing }))
			}
		})
	})
	return e
}

// AvatarProps is what Avatar takes for its options: options set once, or a
// function giving them.
type AvatarProps interface {
	AvatarOptions | func() AvatarOptions
}

// Avatar shows an image, an icon or text in a round avatar: the first of
// Image, Icon, Text and the initials of Alt that is set. Alt names it to
// assistive technology.
func Avatar[P AvatarProps](t Theme, props P) ui.Element {
	return avatar(t, options[AvatarOptions](props), nil, false, nil)
}

// Initials returns up to two Unicode initials; a one-word CJK name uses its first two runes.
func Initials(name string) string {
	fields := strings.Fields(name)
	if len(fields) == 0 {
		return "?"
	}
	first := []rune(fields[0])
	last := []rune(fields[len(fields)-1])
	r := []rune{first[0]}
	if len(fields) > 1 {
		r = append(r, last[0])
	} else if len(first) > 1 && unicode.Is(unicode.Han, first[0]) {
		r = append(r, first[1])
	}
	return strings.ToUpper(string(r))
}

// AvatarItem is one avatar of an AvatarGroup, with an ID unique among
// them, which keeps it as the items change.
type AvatarItem struct {
	ID     string
	Avatar AvatarOptions
}

type AvatarGroupOptions struct {
	// Max is how many avatars show; a positive Max adds a "+n" avatar for
	// the rest.
	Max     Optional[int]
	Size    Size
	Color   Color
	Overlap Optional[float32]
	Decoration
}

// AvatarGroupProps is what AvatarGroup takes for its options: options set
// once, or a function giving them.
type AvatarGroupProps interface {
	AvatarGroupOptions | func() AvatarGroupOptions
}

// avatarRun is what an AvatarGroup shows: its visible items, last first,
// and how many it leaves out.
type avatarRun struct {
	visible []AvatarItem
	more    int
}

// AvatarGroup shows overlapping avatars, the first over the next as in
// Nuxt UI. items is a slice, or a function, signal or memo giving one,
// which it follows, keeping each avatar by its item's ID.
func AvatarGroup[I ui.ListValue[AvatarItem], P AvatarGroupProps](t Theme, items I, props P) ui.Element {
	opts := options[AvatarGroupOptions](props)
	list := listOf[AvatarItem](items)
	config := ui.NewMemoFunc(func() ComponentTheme {
		o := opts()
		return configure(t.Get(), ComponentAvatarGroup, ComponentTheme{Size: MD, Color: Neutral}, ComponentTheme{Size: o.Size, Color: o.Color})
	}, nil)
	run := ui.NewMemoFunc(func() avatarRun {
		all, o := list(), opts()
		seen := map[string]bool{}
		for _, item := range all {
			if item.ID == "" || seen[item.ID] {
				panic("nui: AvatarGroup requires unique non-empty IDs")
			}
			seen[item.ID] = true
		}
		limit := len(all)
		if o.Max.Set && o.Max.Value > 0 {
			limit = min(o.Max.Value, len(all))
		}
		// The group lays its row out from the end: the last avatar first, so
		// that each paints over the next, as Nuxt's row-reverse group does.
		visible := make([]AvatarItem, 0, limit)
		for i := limit - 1; i >= 0; i-- {
			visible = append(visible, all[i])
		}
		return avatarRun{visible: visible, more: len(all) - limit}
	}, nil)
	slots := func() Slots { return opts().Slots }
	e := ui.Row().Style(partStyle(t, ComponentAvatarGroup, Root, slots, func() (look, s.Attr) {
		tk, o := t.Get(), opts()
		overlap := tk.spacing([5]float32{2, 6, 6, 6, 8}[sizeIndex(config.Get().Size)])
		if o.Overlap.Set {
			overlap = o.Overlap.Value
		}
		return look{base: part{Gap: Set(-overlap)}}, s.Of(s.Reverse(true), s.Justify(s.End), s.Align(s.Center))
	}))
	// Nuxt's ring is outside the avatar, unlike an inset border; the Item
	// slot can change or remove it with s.Shadow.
	item := partAttrs(t, ComponentAvatarGroup, Item, slots, func() (look, s.Attr) {
		tk := t.Get()
		ring := [5]float32{1, 2, 2, 2, 3}[sizeIndex(config.Get().Size)]
		return look{}, s.Shadow(s.BoxShadow{Spread: ring, Color: tk.Background})
	})
	more := formatMessage("morePeople", func() map[string]any { return map[string]any{"count": run.Get().more} })
	e.Children(func() {
		ui.Show(func() bool { return run.Get().more > 0 }, func() {
			avatar(t, func() AvatarOptions {
				cfg := config.Get()
				return AvatarOptions{Text: "+" + strconv.Itoa(run.Get().more), Size: cfg.Size, Color: cfg.Color, Alt: more()}
			}, nil, false, item)
		})
		ui.For(func() []AvatarItem { return run.Get().visible }, func(i AvatarItem) string { return i.ID }, func(i AvatarItem) {
			avatar(t, func() AvatarOptions {
				o, cfg := i.Avatar, config.Get()
				if o.Size == SizeDefault {
					o.Size = cfg.Size
				}
				if o.Color == ColorDefault {
					o.Color = cfg.Color
				}
				return o
			}, nil, false, item)
		})
	})
	return e
}

type ChipPosition uint8

const (
	TopRight ChipPosition = iota
	TopLeft
	BottomRight
	BottomLeft
)

type ChipOptions struct {
	Color         Color
	Size          Size
	Text          string
	Position      ChipPosition
	Inset, Hidden bool
	Decoration
}

// ChipProps is what Chip takes for its options: options set once, or a
// function giving them.
type ChipProps interface {
	ChipOptions | func() ChipOptions
}

// Chip shows a small indicator in a corner of content, made once as the
// chip is, or on its own without content. It is decorative: name what it
// tells in its host's label. Its corners are physical, as in Nuxt UI, and
// it never takes the host's input.
func Chip[P ChipProps](t Theme, props P, content func()) ui.Element {
	opts := options[ChipOptions](props)
	slots := func() Slots { return opts().Slots }
	lk := ui.NewMemoFunc(func() chipLook {
		tk, o := t.Get(), opts()
		config, ls := resolve(tk, ComponentChip, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: o.Size}, nil, func(v ComponentTheme, _ state) parts {
			background := tk.color(v.Color)
			if v.Color == Neutral {
				background = tk.InvertedBackground
			}
			return parts{Indicator: {Background: Set(background), Foreground: Set(tk.Inverted), Font: Set(tk.Font), FontSize: Set(tk.text([5]float32{6, 7, 8, 9, 10}[sizeIndex(v.Size)])), Weight: Set(500)}}
		})
		return chipLook{indicator: ls[Indicator], height: tk.text([5]float32{6, 7, 8, 9, 10}[sizeIndex(config.Size)])}
	}, nil)
	e := ui.Box().Style(partStyle(t, ComponentChip, Root, slots, func() (look, s.Attr) {
		return look{}, s.NoShrink(true)
	}))
	e.Children(func() {
		if content != nil {
			content()
		}
		ui.Show(func() bool { return !opts().Hidden }, func() {
			// Keep the natural text line centered even when it is taller than
			// the small marker; column layout cannot center that overflow.
			chip := ui.ZStack().IgnoreInput(true).Style(partStyle(t, ComponentChip, Indicator, slots, func() (look, s.Attr) {
				tk, o, cl := t.Get(), opts(), lk.Get()
				// The chip grows with its text and the slot's padding.
				a := s.Of(s.Height(cl.height), s.MinWidth(cl.height), s.Radius(999), s.Align(s.Center), s.Justify(s.Center),
					s.Shadow(s.BoxShadow{Spread: 1, Color: tk.Background}))
				if content == nil {
					return cl.indicator, a
				}
				left := o.Position == TopLeft || o.Position == BottomLeft
				bottom := o.Position == BottomLeft || o.Position == BottomRight
				place := []s.Attr{s.Position(s.Absolute)}
				x, y := float32(50), float32(-50)
				if left {
					place = append(place, s.Left(0))
					x = -x
				} else {
					place = append(place, s.Right(0))
				}
				if bottom {
					place = append(place, s.Bottom(0))
					y = -y
				} else {
					place = append(place, s.Top(0))
				}
				if !o.Inset {
					place = append(place, s.TranslatePercent(x, y))
				}
				return cl.indicator, s.Of(a, s.Of(place...))
			}))
			chip.Children(func() {
				ui.Show(func() bool { return opts().Text != "" }, func() {
					ui.Text(func() string { return opts().Text }).Style(s.SingleLine(true))
				})
			})
		})
	})
	return e
}

type chipLook struct {
	indicator look
	height    float32
}

// FormatKey formats familiar key tokens for a target GOOS without registering a shortcut.
func FormatKey(key, goos string) string {
	mac := goos == "darwin"
	switch strings.ToLower(key) {
	case "command":
		return "⌘"
	case "win":
		return "⊞"
	case "cmdorctrl", "primary":
		if mac {
			return "⌘"
		}
		return "Ctrl"
	case "cmd", "meta", "super":
		if mac {
			return "⌘"
		}
		return "Win"
	case "ctrl", "control":
		if mac {
			return "⌃"
		}
		return "Ctrl"
	case "alt", "option":
		if mac {
			return "⌥"
		}
		return "Alt"
	case "shift":
		if mac {
			return "⇧"
		}
		return "Shift"
	case "enter", "return":
		return "↵"
	case "escape", "esc":
		return "Esc"
	case "tab":
		return "⇥"
	case "backspace":
		return "⌫"
	case "delete", "del":
		return "⌦"
	case "capslock":
		return "⇪"
	case "arrowup", "up":
		return "↑"
	case "arrowright", "right":
		return "→"
	case "arrowdown", "down":
		return "↓"
	case "arrowleft", "left":
		return "←"
	case "pageup":
		return "⇞"
	case "pagedown":
		return "⇟"
	case "home":
		return "↖"
	case "end":
		return "↘"
	}
	return key
}

type KbdOptions struct {
	Size     Size
	Color    Color
	Variant  Variant
	Platform string
	Decoration
}

// KbdProps is what Kbd takes for its options: options set once, or a
// function giving them.
type KbdProps interface {
	KbdOptions | func() KbdOptions
}

// kbdKey is a key a Kbd shows, by its position.
type kbdKey struct {
	index int
	key   string
}

// Kbd and menus use the same text and keycap dimensions. Padding and gaps
// follow density, while the minimum width follows the scaled keycap height.
type kbdLook struct {
	label            part
	height, pad, gap float32
}

func kbdRecipe(t Tokens, size Size) kbdLook {
	i := sizeIndex(size)
	return kbdLook{
		label:  part{Font: Set(t.Font), FontSize: Set(t.text([5]float32{10, 10, 11, 12, 12}[i])), Weight: Set(500)},
		height: t.text([5]float32{16, 16, 20, 24, 24}[i]),
		pad:    t.spacing(4),
		gap:    t.spacing(4),
	}
}

func kbdText(key, platform string) string {
	if platform == "" {
		platform = runtime.GOOS
	}
	return strings.ToUpper(FormatKey(key, platform))
}

func (k kbdLook) width(c *ui.Context, keys []string) float32 {
	style := k.label.attr()
	var width float32
	for i, key := range keys {
		if i > 0 {
			width += k.gap
		}
		text := c.ShapeText(kbdText(key, ""), style, 0)
		width += max(k.height, text.Width+2*k.pad)
	}
	return width
}

// Kbd shows keys as keyboard keys, for the platform of KbdOptions or the
// running one. keys is a slice, or a function, signal or memo giving one.
// It shows a shortcut and registers none.
func Kbd[K ui.ListValue[string], P KbdProps](t Theme, keys K, props P) ui.Element {
	opts := options[KbdOptions](props)
	list := listOf[string](keys)
	slots := func() Slots { return opts().Slots }
	lk := ui.NewMemoFunc(func() kbdLook {
		tk, o := t.Get(), opts()
		config := configure(tk, ComponentKbd, ComponentTheme{Size: MD, Color: Neutral, Variant: Outline}, ComponentTheme{Size: o.Size, Color: o.Color, Variant: o.Variant})
		k := kbdRecipe(tk, config.Size)
		k.label = mergePart(appearance(tk, config.Color, config.Variant, state{}), k.label)
		return k
	}, nil)
	e := ui.Row().Style(partStyle(t, ComponentKbd, Root, slots, func() (look, s.Attr) {
		return look{base: part{Gap: Set(lk.Get().gap)}}, s.Attr{}
	}))
	e.Children(func() {
		ui.For(func() []kbdKey {
			var out []kbdKey
			for i, k := range list() {
				out = append(out, kbdKey{i, k})
			}
			return out
		}, func(k kbdKey) int { return k.index }, func(k kbdKey) {
			ui.Box().Style(partStyle(t, ComponentKbd, Label, slots, func() (look, s.Attr) {
				tk, kl := t.Get(), lk.Get()
				return look{base: kl.label}, s.Of(s.Height(kl.height), s.MinWidth(kl.height), s.PaddingX(kl.pad), s.Radius(tk.radius(4)), s.Align(s.Center), s.Justify(s.Center))
			})).Children(func() {
				ui.Text(func() string { return kbdText(k.key, opts().Platform) }).Style(s.SingleLine(true))
			})
		})
	})
	return e
}

type UserOptions struct {
	Name, Description string
	Avatar            AvatarOptions
	Chip              *ChipOptions
	Size              Size
	Orientation       Orientation
	// Vertical is the older spelling of Orientation: Vertical.
	Vertical, Disabled bool
	// OnActivate makes the User a button. Whether it is one is decided as
	// the User is made.
	OnActivate func()
	// Leading replaces the avatar, and Body the name and description. They
	// run once, each time their part is made.
	Leading, Body func()
	Decoration
}

// UserProps is what User takes for its options: options set once, or a
// function giving them.
type UserProps interface {
	UserOptions | func() UserOptions
}

// userLook is a user's look for some tokens and options.
type userLook struct {
	root, label, description, leading, body look
	size                                    Size
}

// userLeading is what a User shows before its body: its own content, an
// avatar, and a chip on it.
type userLeading struct{ custom, avatar, chip bool }

// User shows a person: an avatar, a name and a description. With
// OnActivate it is a button, which scales its avatar on hover and keyboard
// focus.
func User[P UserProps](t Theme, props P) ui.Element {
	opts := options[UserOptions](props)
	first := ui.Untrack(opts)
	interactive := first.OnActivate != nil
	var e ui.Element
	if interactive {
		e = actionBase().FocusRing(false).Label(func() string { return opts().Name }).OnClick(func() {
			if fn := ui.Untrack(opts).OnActivate; fn != nil {
				fn()
			}
		})
	} else {
		e = ui.Row()
	}
	e.Disabled(func() bool { return opts().Disabled }).Group()
	isVertical := func() bool { o := opts(); return vertical(o.Orientation) || o.Vertical }
	// highlighted is the keyboard focus's half of the interactive look; the
	// hover's is a group state, which needs no binding.
	focused := func() bool { return interactive && !opts().Disabled && e.FocusVisible() }
	lk := ui.NewMemoFunc(func() userLook {
		tk, o, focus := t.Get(), opts(), focused()
		config, ls := resolve(tk, ComponentUser, ComponentTheme{Size: MD}, ComponentTheme{Size: o.Size}, groupInteractive, func(v ComponentTheme, st state) parts {
			i := sizeIndex(v.Size)
			name, description := tk.Highlighted, tk.Muted
			if interactive {
				name = tk.Text
				if !o.Disabled && (st.hover || focus) {
					name, description = tk.Highlighted, tk.Toned
				}
			}
			root := part{Gap: Set(tk.spacing([5]float32{6, 8, 8, 10, 10}[i])), Radius: Set(tk.Radius)}
			if focus {
				root.ring = Set(tk.focusColor(Primary))
			}
			return parts{
				Root:        root,
				Label:       {Foreground: Set(name), FontSize: Set(tk.text([5]float32{12, 12, 14, 14, 16}[i])), Weight: Set(500)},
				Description: {Foreground: Set(description), FontSize: Set(tk.text([5]float32{12, 12, 12, 14, 14}[i]))},
				Leading:     {},
				Body:        {},
			}
		})
		return userLook{root: ls[Root], label: ls[Label], description: ls[Description], leading: ls[Leading], body: ls[Body], size: config.Size}
	}, nil)
	slots := func() Slots { return opts().Slots }
	e.Style(partStyle(t, ComponentUser, Root, slots, func() (look, s.Attr) {
		layout := s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.MinWidth(0))
		if isVertical() {
			layout = s.Of(s.Direction(s.Vertical), s.Align(s.Start), s.MinWidth(0))
		}
		return lk.Get().root, layout
	}))
	scale := func() s.Attr {
		tk, o := t.Get(), opts()
		if !interactive || o.Disabled {
			return s.Attr{}
		}
		a := []s.Attr{s.GroupHover(s.Scale(1.15))}
		if focused() {
			a = append(a, s.Scale(1.15))
		}
		// At Reduced and Off the avatar scales at once.
		if d := tk.Motion.Transition; d > 0 && tk.moves() {
			a = append(a, ui.Animate(cachedTransition(transitionKey{d, transitionPose})))
		}
		return s.Of(a...)
	}
	e.Children(func() {
		ui.DynamicOn(func() userLeading {
			o := opts()
			a := o.Avatar
			// As Nuxt's, a User without avatar options shows no avatar.
			show := a.Image != nil || a.Icon != nil || a.Text != "" || a.Alt != "" || a.Color != ColorDefault || a.Size != SizeDefault || len(a.Slots) > 0
			return userLeading{custom: o.Leading != nil, avatar: show, chip: show && o.Chip != nil}
		}, func(k userLeading) {
			if k.custom {
				ui.Column().Style(partStyle(t, ComponentUser, Leading, slots, func() (look, s.Attr) {
					return lk.Get().leading, s.NoShrink(true)
				})).Children(ui.Untrack(opts).Leading)
				return
			}
			if !k.avatar {
				return
			}
			showAvatar := func() {
				avatar(t, func() AvatarOptions {
					o := opts()
					a := o.Avatar
					a.Size = lk.Get().size
					if a.Alt == "" {
						a.Alt = o.Name
					}
					return a
				}, nil, false, partAttrs(t, ComponentUser, Leading, slots, func() (look, s.Attr) {
					return lk.Get().leading, scale()
				}))
			}
			if k.chip {
				Chip(t, func() ChipOptions {
					chip := ChipOptions{}
					if c := opts().Chip; c != nil {
						chip = *c
					}
					chip.Size, chip.Inset = lk.Get().size, true
					return chip
				}, showAvatar)
				return
			}
			ui.Box().Style(s.NoShrink(true)).Children(showAvatar)
		})
		ui.Column().Style(partStyle(t, ComponentUser, Body, slots, func() (look, s.Attr) {
			l := lk.Get()
			layout := s.Of(s.MinWidth(0), s.Grow(1))
			if l.size == XS {
				layout = s.Of(layout, s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(t.Get().spacing(6)))
			}
			return l.body, layout
		})).Children(func() {
			ui.DynamicOn(func() bool { return opts().Body != nil }, func(custom bool) {
				if custom {
					ui.Untrack(opts).Body()
					return
				}
				ui.Show(func() bool { return opts().Name != "" }, func() {
					ui.Text(func() string { return opts().Name }).Style(partStyle(t, ComponentUser, Label, slots, func() (look, s.Attr) {
						return lk.Get().label, s.SingleLine(true)
					}))
				})
				ui.Show(func() bool { return opts().Description != "" }, func() {
					ui.Text(func() string { return opts().Description }).Style(partStyle(t, ComponentUser, Description, slots, func() (look, s.Attr) {
						return lk.Get().description, s.SingleLine(true)
					}))
				})
			})
		})
	})
	return e
}

// groupInteractive are the layers of the parts inside an interactive
// component that the component's hover restyles, with no binding.
var groupInteractive = []layer{{s.GroupHover, state{hover: true}}}

// listOf turns a ui.ListValue into a function.
func listOf[T any](v any) func() []T {
	switch x := v.(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	case interface{ Get() []T }:
		return x.Get
	}
	panic("nui: unsupported list")
}
