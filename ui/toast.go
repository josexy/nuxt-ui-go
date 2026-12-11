package nui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// ToastOptions is one native notification. Appearance belongs to its window's
// ToastViewport; the queue, replacement, expiry and pause behavior belong to MyGo.
type ToastOptions struct {
	ID, Title, Description, Action string
	Color                          Color
	Timeout                        time.Duration
	OnAction, OnClose              func()
}

// Toast posts from an action on c's window thread. Zero Timeout uses five
// seconds; a negative duration persists until closed. Capture c while mounting.
// Reposting an ID replaces its content and timer without the old OnClose.
func Toast(c *ui.Context, t Theme, o ToastOptions) string {
	if o.Timeout == 0 {
		o.Timeout = 5 * time.Second
	}
	color := configure(t.Peek(), ComponentToast, ComponentTheme{Color: Primary}, ComponentTheme{Color: o.Color}).Color
	return c.AddToast(ui.Toast{ID: o.ID, Title: o.Title, Description: o.Description, Type: toastType(color), Timeout: o.Timeout, Action: o.Action, OnAction: o.OnAction, OnClose: o.OnClose})
}

// CloseToast closes one native notification, or all of them for an empty ID.
func CloseToast(c *ui.Context, id string) { c.CloseToast(id) }

func toastType(color Color) string {
	switch color {
	case Primary:
		return "primary"
	case Secondary:
		return "secondary"
	case Success:
		return "success"
	case Info:
		return "info"
	case Warning:
		return "warning"
	case Error:
		return "error"
	case Neutral:
		return "neutral"
	default:
		return ""
	}
}
func toastColor(kind string) Color {
	switch kind {
	case "primary":
		return Primary
	case "secondary":
		return Secondary
	case "success":
		return Success
	case "info":
		return Info
	case "warning":
		return Warning
	case "error":
		return Error
	case "neutral":
		return Neutral
	default:
		return ColorDefault
	}
}

type ToastPosition uint8

const (
	ToastBottomRight ToastPosition = iota
	ToastBottomLeft
	ToastBottomCenter
	ToastTopRight
	ToastTopLeft
	ToastTopCenter
)

// ToastViewportOptions configures all native notifications in this window.
// The native queue displays its newest three; there is no separate nui limit.
type ToastViewportOptions struct {
	Position ToastPosition
	Width    Optional[float32]
	Decoration
}
type ToastViewportProps interface {
	ToastViewportOptions | func() ToastViewportOptions
}

// ToastViewport installs the window's native toast presentation. Call it once
// in the window view, before posting notifications, not in a transient branch.
// The native toast buttons preserve expiry pausing while they have focus.
func ToastViewport[P ToastViewportProps](t Theme, props P) {
	t.scope = nil
	opts := options[ToastViewportOptions](props)
	c := ui.Current()
	size := c.Size()
	slots := func() Slots { return opts().Slots }
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(partStyle(t, ComponentToast, Root, slots, func() (look, s.Attr) {
			tk, o := t.Get(), opts()
			if o.Position > ToastTopCenter {
				panic("nui: invalid toast position")
			}
			top := o.Position >= ToastTopRight
			a := s.Of(s.Position(s.Absolute), s.Direction(s.Vertical), s.Reverse(top), s.Gap(tk.spacing(8)), s.Width(max(0, valueOr(o.Width, float32(384)))), s.MaxWidth(max(0, size.Get().Width-2*tk.spacing(16))))
			if top {
				a = s.Of(a, s.Top(tk.spacing(16)))
			} else {
				a = s.Of(a, s.Bottom(tk.spacing(16)))
			}
			switch o.Position {
			case ToastBottomLeft, ToastTopLeft:
				a = s.Of(a, s.Left(tk.spacing(16)))
			case ToastBottomCenter, ToastTopCenter:
				a = s.Of(a, s.Left(max(tk.spacing(16), (size.Get().Width-min(max(0, valueOr(o.Width, float32(384))), max(0, size.Get().Width-2*tk.spacing(16))))/2)))
			default:
				a = s.Of(a, s.Right(tk.spacing(16)))
			}
			return look{}, a
		}))
	}, func(p ui.ToastParts) {
		color := func() Color {
			return configure(t.Get(), ComponentToast, ComponentTheme{Color: Primary}, ComponentTheme{Color: toastColor(p.Type)}).Color
		}
		p.Root.Style(partStyle(t, ComponentToast, Panel, slots, func() (look, s.Attr) {
			tk := t.Get()
			part := dialogStyle(tk)
			part.PaddingX, part.PaddingY = Set(tk.spacing(16)), Set(tk.spacing(16))
			return look{base: part}, s.Of(s.MinWidth(0), s.Width(s.Fill), s.Overflow(s.Clip), overlayMotion(tk, 200*time.Millisecond))
		}))
		ui.Row().Style(t.Style(func(tk Tokens) s.Attr { return s.Of(s.MinWidth(0), s.Align(s.Start), s.Gap(tk.spacing(10))) })).Children(func() {
			ui.Column().Style(partStyle(t, ComponentToast, Body, slots, func() (look, s.Attr) {
				return look{base: part{Gap: Set(t.Get().spacing(4))}}, s.Of(s.MinWidth(0), s.Grow(1))
			})).Children(func() {
				if p.Title != "" {
					ui.Text(p.Title).Style(partStyle(t, ComponentToast, Label, slots, func() (look, s.Attr) {
						tk := t.Get()
						fg := tk.color(color())
						if color() == Neutral {
							fg = tk.Highlighted
						}
						return look{base: part{Foreground: Set(fg), Weight: Set(500)}}, s.MinWidth(0)
					}))
				}
				if p.Description != "" {
					ui.Text(p.Description).Style(partStyle(t, ComponentToast, Description, slots, func() (look, s.Attr) { return look{base: part{Foreground: Set(t.Get().Muted)}}, s.MinWidth(0) }))
				}
				if p.Action != "" {
					action := p.ActionButton().FocusRing(false)
					buttonView(t, action, labelOf(p.Action), func() ButtonOptions { return ButtonOptions{Color: color(), Size: XS, Variant: Solid} }, ComponentButton, ComponentTheme{Color: Primary, Size: XS, Variant: Solid})
					action.Style(partStyle(t, ComponentToast, Actions, slots, func() (look, s.Attr) { return look{}, s.Of(s.AlignSelf(s.Start), s.MarginTop(t.Get().spacing(6))) }))
				}
			})
			name := namedMessage("dismissNamed", func() string { return p.Title })
			close := p.CloseButton().Label(name).FocusRing(false)
			buttonView(t, close, labelOf(""), func() ButtonOptions {
				return ButtonOptions{Color: Neutral, Size: MD, Variant: LinkVariant, Leading: lucide.X(), Slots: Slots{Root: s.Padding(0)}}
			}, ComponentButton, ComponentTheme{Color: Neutral, Size: MD, Variant: LinkVariant})
			close.Style(partStyle(t, ComponentToast, Close, slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) }))
		})
	})
}
