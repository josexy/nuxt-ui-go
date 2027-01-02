package nui

import (
	"runtime"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type ModalOptions struct {
	Title, Description, CloseLabel string
	Width, MaxHeight               Optional[float32]
	Dismissible, CloseButton       Optional[bool]
	Transition                     Optional[bool]
	Close                          *ButtonOptions
	CloseIcon                      *ui.SVG
	// Overlay hides only the backdrop paint; the native modal scope remains.
	Overlay    Optional[bool]
	Fullscreen bool
	// Header and Footer build their content once while that region is mounted.
	Header, Footer          func(Theme)
	OnClose, OnClosePrevent func()
	// ReturnFocus points to a mounted element. Nil uses native restoration.
	ReturnFocus *ui.Element
	Decoration
}
type ModalProps interface {
	ModalOptions | func() ModalOptions
}

type Side uint8

const (
	SideRight Side = iota
	SideLeft
	SideTop
	SideBottom
)

// SlideoverOptions are a Slideover's options.
type SlideoverOptions struct {
	Title, Description, CloseLabel string
	Dismissible, CloseButton       Optional[bool]
	Transition                     Optional[bool]
	Close                          *ButtonOptions
	CloseIcon                      *ui.SVG
	// Overlay hides only the backdrop paint; the native modal scope remains.
	Overlay Optional[bool]
	// Header and Footer build their content once while that region is mounted.
	Header, Footer          func(Theme)
	OnClose, OnClosePrevent func()
	// ReturnFocus points to a mounted element. Nil uses native restoration.
	ReturnFocus *ui.Element
	Side        Side
	// Extent is the panel's width in DIP beside SideLeft and SideRight, 448
	// when unset, or its height beside SideTop and SideBottom, where unset
	// fits the content.
	Extent Optional[float32]
	Inset  bool
	Decoration
}
type SlideoverProps interface {
	SlideoverOptions | func() SlideoverOptions
}

func (o SlideoverOptions) modal() ModalOptions {
	return ModalOptions{
		Title: o.Title, Description: o.Description, CloseLabel: o.CloseLabel,
		Dismissible: o.Dismissible, CloseButton: o.CloseButton, Transition: o.Transition, Close: o.Close, CloseIcon: o.CloseIcon,
		Overlay: o.Overlay, Header: o.Header, Footer: o.Footer, OnClose: o.OnClose, OnClosePrevent: o.OnClosePrevent,
		ReturnFocus: o.ReturnFocus, Decoration: o.Decoration,
	}
}

// Modal builds content once per opening. Keep durable data in application
// signals; closing may unmount local content before native exit visuals settle.
func Modal[P ModalProps](t Theme, open *ui.Signal[bool], props P, content func(Theme)) {
	dialog(t, open, options[ModalOptions](props), nil, ComponentModal, content, nil)
}

// Slideover is a native modal panel aligned to a window edge. Side, extent,
// inset and ordinary presentation bind without replacing the open content.
func Slideover[P SlideoverProps](t Theme, open *ui.Signal[bool], props P, content func(Theme)) {
	opts := options[SlideoverOptions](props)
	if content == nil {
		content = func(Theme) {}
	}
	dialog(t, open, func() ModalOptions { return opts().modal() }, opts, ComponentSlideover, content, nil)
}

func dialogStyle(t Tokens) part {
	return part{Font: Set(t.Font), FontSize: Set(t.text(14)), LineHeight: Set(float32(20.0 / 14)), Foreground: Set(t.Text), Background: Set(t.Background), Radius: Set(t.radius(8)), BorderWidth: Set(float32(1)), BorderColor: Set(t.Border), Shadow: Set(t.Shadow)}
}

const dialogMotion = 200 * time.Millisecond

func dialog(t Theme, open *ui.Signal[bool], opts func() ModalOptions, sheet func() SlideoverOptions, id Component, content func(Theme), before func(panel ui.Element, dismiss func())) {
	if open == nil {
		panic("nui: dialog requires an open signal")
	}
	// A dialog is a separate form/group scope while retaining the supplied theme.
	t.scope = nil
	c := ui.Current()
	size := c.Size()
	nativeOpen := ui.NewSignal(false)
	var escape escapeFocus
	ui.Watch(open.Get, func(on, _ bool) { nativeOpen.Set(on) })
	// Drawer gestures and native outside/Escape requests share the same
	// dismissal policy. An explicit close button bypasses it.
	dismiss := func() {
		if !open.Peek() {
			return
		}
		o := ui.Untrack(opts)
		if !valueOr(o.Dismissible, true) {
			nativeOpen.Set(true)
			if o.OnClosePrevent != nil {
				o.OnClosePrevent()
			}
			return
		}
		escape.dismiss()
		open.Set(false)
		if o.OnClose != nil {
			o.OnClose()
		}
	}
	ui.Watch(nativeOpen.Get, func(on, was bool) {
		if was && !on {
			dismiss()
		}
	})
	// Native layer teardown restores its own saved target first. A posted custom
	// target takes effect after that boundary, unless the dialog reopened meanwhile.
	generation := 0
	ui.Watch(open.Get, func(on, was bool) {
		generation++
		if on || !was {
			return
		}
		if target := ui.Untrack(opts).ReturnFocus; target != nil {
			saved, at := *target, generation
			c.Post(func() {
				// A custom target inherits the restored focus indicator.
				if generation == at && !open.Peek() && !saved.Focused() {
					saved.Focus()
				}
			})
		}
	})
	ui.OnCleanup(func() { generation++ })
	close := func() {
		if !open.Peek() {
			return
		}
		open.Set(false)
		if fn := ui.Untrack(opts).OnClose; fn != nil {
			fn()
		}
	}
	ui.Themed(func() *ui.Theme { return t.Get().Native() }).IgnoreInput(true).Style(s.Position(s.Absolute), s.Width(0), s.Height(0), s.Background(s.Transparent)).Children(func() {
		ui.DialogBase(nativeOpen, func(back, panel ui.Element) {
			escape.observe(panel)
			slots := func() Slots { return opts().Slots }
			back.Style(partStyle(t, id, Backdrop, slots, func() (look, s.Attr) {
				tk, o := t.Get(), opts()
				background := tk.Elevated.Alpha(.75)
				if !valueOr(o.Overlay, true) {
					background = s.Transparent
				}
				align, justify := s.Center, s.Center
				inset := float32(0)
				if sheet != nil {
					o := sheet()
					if o.Side > SideBottom {
						panic("nui: invalid slideover side")
					}
					if o.Inset {
						inset = tk.spacing(16)
					}
					switch o.Side {
					case SideRight:
						align = s.End
					case SideLeft:
						align = s.Start
					case SideTop:
						justify = s.Start
					case SideBottom:
						justify = s.End
					}
				}
				// DialogBase copies the panel's initial fade into its backdrop base
				// style. Bind our own fade so later motion changes also reach it.
				motion := tk
				motion.Motion.Reduce = true
				motion.Motion.Disabled = motion.Motion.Disabled || !valueOr(o.Transition, true)
				return look{base: part{Background: Set(background)}}, s.Of(s.Direction(s.Vertical), s.Align(align), s.Justify(justify), s.Padding(inset), overlayMotion(motion, dialogMotion))
			}))
			panel.Label(func() string { return opts().Title }).Description(func() string { return opts().Description }).Style(partStyle(t, id, Panel, slots, func() (look, s.Attr) {
				tk, o, window := t.Get(), opts(), size.Get()
				p := dialogStyle(tk)
				w, h := max(0, window.Width-32), max(0, window.Height-64)
				a := s.Of(s.Direction(s.Vertical), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip), s.Padding(0), s.Gap(0))
				if sheet != nil {
					o := sheet()
					inset := float32(0)
					if o.Inset {
						inset = tk.spacing(16)
					}
					w, h = max(0, window.Width-2*inset), max(0, window.Height-2*inset)
					p.Radius = Set(float32(0))
					if o.Inset {
						p.Radius = Set(tk.radius(8))
					}
					switch o.Side {
					case SideLeft, SideRight:
						a = s.Of(a, s.Width(min(w, max(0, valueOr(o.Extent, float32(448))))), s.Height(h))
					case SideTop, SideBottom:
						a = s.Of(a, s.Width(w))
						if o.Extent.Set {
							a = s.Of(a, s.Height(min(h, max(0, o.Extent.Value))))
						}
					default:
						panic("nui: invalid slideover side")
					}
				} else if o.Fullscreen {
					w, h = window.Width, window.Height
					p.Radius, p.BorderWidth = Set(float32(0)), Set(float32(0))
					a = s.Of(a, s.Width(w), s.Height(h))
				} else {
					w = min(w, max(0, valueOr(o.Width, float32(512))))
					if o.MaxHeight.Set {
						h = min(h, max(0, o.MaxHeight.Value))
					}
					a = s.Of(a, s.Width(w))
				}
				motion := tk
				if !valueOr(o.Transition, true) {
					motion.Motion.Disabled = true
				}
				if sheet != nil {
					motion.Motion.Reduce = true
				}
				return look{base: p}, s.Of(a, s.MaxHeight(h), overlayMotion(motion, dialogMotion))
			}))
			if before != nil {
				before(panel, dismiss)
			}
			dialogSections(t, opts, id, close, content, sheet != nil)
		})
	})
}

func dialogSections(t Theme, opts func() ModalOptions, id Component, close func(), content func(Theme), sheet bool) {
	slots := func() Slots { return opts().Slots }
	hasHeader := func() bool {
		o := opts()
		return o.Header != nil || o.Title != "" || o.Description != "" || valueOr(o.CloseButton, true)
	}
	ui.Show(hasHeader, func() {
		ui.Row().Style(partStyle(t, id, Header, slots, func() (look, s.Attr) {
			tk := t.Get()
			border := s.Attr{}
			if content != nil || opts().Footer != nil {
				border = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(tk.Border))
			}
			return look{base: part{PaddingX: Set(tk.spacing(24)), PaddingY: Set(tk.spacing(16)), Gap: Set(tk.spacing(6))}}, s.Of(s.Align(s.Center), s.MinWidth(0), s.MinHeight(tk.spacing(64)), s.NoShrink(true), border)
		})).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), t.Style(func(tk Tokens) s.Attr { return s.Gap(tk.spacing(4)) })).Children(func() {
				ui.Show(func() bool { return opts().Header != nil }, func() { ui.Untrack(opts).Header(t) }, func() {
					ui.Show(func() bool { return opts().Title != "" }, func() {
						ui.Text(func() string { return opts().Title }).Role(ui.RoleHeading).Level(2).Style(partStyle(t, id, Label, slots, func() (look, s.Attr) {
							tk := t.Get()
							return look{base: part{Foreground: Set(tk.Highlighted), Weight: Set(600), FontSize: Set(tk.text(16)), LineHeight: Set(float32(24.0 / 16))}}, s.Attr{}
						}))
					})
					ui.Show(func() bool { return opts().Description != "" }, func() {
						ui.Text(func() string { return opts().Description }).Style(partStyle(t, id, Description, slots, func() (look, s.Attr) { return look{base: part{Foreground: Set(t.Get().Muted)}}, s.Attr{} }))
					})
				})
			})
			ui.Show(func() bool { return valueOr(opts().CloseButton, true) }, func() {
				name := namedMessage("closeNamed", func() string { return opts().Title })
				Button(t, "", func() ButtonOptions {
					o := opts()
					b := ButtonOptions{}
					if o.Close != nil {
						b = *o.Close
					}
					if b.Size == SizeDefault {
						b.Size = MD
					}
					if b.Color == ColorDefault {
						b.Color = Neutral
					}
					if b.Variant == VariantDefault {
						b.Variant = Ghost
					}
					if o.CloseLabel != "" {
						b.AccessibleLabel = o.CloseLabel
					}
					if b.AccessibleLabel == "" {
						b.AccessibleLabel = name()
					}
					if b.Leading == nil {
						b.Leading = o.CloseIcon
						if b.Leading == nil {
							b.Leading = lucide.X()
						}
					}
					b.Slots = mergeSlots(b.Slots, Slots{Root: s.Of(s.NoShrink(true), slotOverride(t, id, Close, slots()))})
					return b
				}).OnClick(close)
			})
		})
	})
	if content != nil {
		ui.ScrollView().Style(partStyle(t, id, Body, slots, func() (look, s.Attr) {
			tk := t.Get()
			grow := float32(0)
			if sheet || opts().Fullscreen {
				grow = 1
			}
			return look{base: part{PaddingX: Set(tk.spacing(24)), PaddingY: Set(tk.spacing(24)), Gap: Set(tk.spacing(16))}}, s.Of(s.MinHeight(0), s.MinWidth(0), s.Grow(grow), s.Direction(s.Vertical), s.Overflow(s.Scroll))
		})).Children(func() { content(t) })
	}
	ui.Show(func() bool { return opts().Footer != nil }, func() {
		ui.Row().Style(partStyle(t, id, Footer, slots, func() (look, s.Attr) {
			tk := t.Get()
			border := s.Attr{}
			if content != nil || hasHeader() {
				border = s.Of(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tk.Border))
			}
			return look{base: part{PaddingX: Set(tk.spacing(24)), PaddingY: Set(tk.spacing(16)), Gap: Set(tk.spacing(6))}}, s.Of(s.Wrap(true), s.Align(s.Center), s.Justify(s.End), s.NoShrink(true), border)
		})).Children(func() { ui.Untrack(opts).Footer(t) })
	})
}

// TooltipOptions keeps native help presentation; opening, placement and delay
// belong to MyGo. Use Popover for application-controlled interactive content.
type TooltipOptions struct {
	Disabled bool
	MaxWidth Optional[float32]
	Kbds     []string
	Decoration
}
type TooltipProps interface {
	TooltipOptions | func() TooltipOptions
}

// Tooltip supplies passive native hover/keyboard help. A disabled anchor can
// still show an explanation; set TooltipOptions.Disabled to suppress the tip.
func Tooltip[V ui.StringValue, P TooltipProps](t Theme, anchor ui.Element, text V, props P) {
	opts := options[TooltipOptions](props)
	label := valueOf[string](text)
	closed, visible := false, false
	var currentTip ui.Element
	ui.OnCleanup(func() {
		closed = true
		anchor.Tooltip("")
		if visible {
			currentTip.Hidden(true)
		}
	})
	description := func() string {
		o := opts()
		if o.Disabled {
			return ""
		}
		parts := []string{}
		if text := label(); text != "" {
			parts = append(parts, text)
		}
		for _, key := range o.Kbds {
			parts = append(parts, FormatKey(key, runtime.GOOS))
		}
		return strings.Join(parts, " ")
	}
	// DynamicOn can mount the new owner before retiring the previous one.
	// Native cleanup deletes the builder by anchor, so install after cleanup.
	ready := ui.NewSignal(false)
	ui.Current().Post(func() {
		if !closed {
			ready.Set(true)
		}
	})
	ui.Show(ready, func() {
		ui.TooltipBase(anchor, description, func(tip ui.Element) {
			currentTip, visible = tip, true
			ui.OnCleanup(func() { visible = false; currentTip = ui.Element{} })
			slots := func() Slots { return opts().Slots }
			tip.Hidden(func() bool { return closed || opts().Disabled || label() == "" && len(opts().Kbds) == 0 }).IgnoreInput(true).Style(partStyle(t, ComponentTooltip, Panel, slots, func() (look, s.Attr) {
				tk := t.Get()
				p := part{Background: Set(tk.Background), Foreground: Set(tk.Highlighted), BorderColor: Set(tk.Border), BorderWidth: Set(float32(1)), Radius: Set(tk.radius(4)), PaddingX: Set(tk.spacing(10)), PaddingY: Set(tk.spacing(4)), Gap: Set(tk.spacing(4)), Font: Set(tk.Font), FontSize: Set(tk.text(12)), LineHeight: Set(float32(16.0 / 12)), Shadow: Set(tk.Shadow)}
				return look{base: p}, s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.MaxWidth(valueOr(opts().MaxWidth, float32(320))), overlayMotion(tk, popupMotion))
			}))
			ui.Show(func() bool { return label() != "" }, func() {
				ui.Text(label).Style(partStyle(t, ComponentTooltip, Label, slots, func() (look, s.Attr) { return look{}, s.Of(s.SingleLine(true), s.MinWidth(0)) }))
			})
			ui.Show(func() bool { return len(opts().Kbds) > 0 }, func() {
				ui.Row().Style(partStyle(t, ComponentTooltip, Trailing, slots, func() (look, s.Attr) { return look{}, s.Of(s.NoShrink(true), s.Gap(t.Get().spacing(2))) })).Children(func() {
					ui.Show(func() bool { return label() != "" }, func() { ui.Text("·").Role(ui.RoleNone) })
					Kbd(t, func() []string { return opts().Kbds }, KbdOptions{Size: SM})
				})
			})
		})
	})
}
