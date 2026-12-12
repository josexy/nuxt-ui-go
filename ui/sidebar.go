package nui

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type SidebarMode uint8

const (
	SidebarSlideover SidebarMode = iota
	SidebarModal
	SidebarDrawer
)

// SidebarState contains application data only. Initialize it outside the view
// with NewSidebarState when opening or remembered width must survive unmounts.
type SidebarState struct {
	Width *ui.Signal[Optional[float32]]
	Open  *ui.Signal[bool]
}

func NewSidebarState() *SidebarState {
	return &SidebarState{Width: ui.NewSignal(Optional[float32]{}), Open: ui.NewSignal(false)}
}

// SidebarScope exposes tracked getters for retained builders. Read them in
// property bindings, Show or memos; handlers can use ui.Untrack.
type SidebarScope struct {
	Collapsed, Open, Mobile func() bool
	Collapse, SetOpen       func(bool)
}
type SidebarOptions struct {
	Title, ToggleLabel, ResizeLabel             string
	Description                                 string
	Width, CollapsedWidth                       Optional[float32]
	MinWidth, MaxWidth                          Optional[float32]
	Side                                        Optional[Side]
	Breakpoint                                  Optional[float32]
	Mode                                        SidebarMode
	State                                       *SidebarState
	Resizable, Disabled                         bool
	Collapsible, Toggle                         Optional[bool]
	Transition                                  Optional[bool]
	NavigationKey                               string
	AutoClose                                   Optional[bool]
	Header, Footer                              func(Theme)
	HeaderContent, FooterContent, ToggleContent func(Theme, SidebarScope)
	Actions                                     func(Theme, SidebarScope)
	OnResize                                    func(float32)
	OnCollapsedChange, OnOpenChange             func(bool)
	ReturnFocus                                 *ui.Element
	Decoration
}
type SidebarProps interface {
	SidebarOptions | func() SidebarOptions
}

type sidebarSize struct {
	initial, compact, minimum, maximum, expanded, breakpoint float32
	right, mobile                                            bool
}
type sidebarView struct {
	t                                   Theme
	c                                   *ui.Context
	opts                                func() SidebarOptions
	state                               *SidebarState
	collapsed                           *ui.Signal[bool]
	dims                                *ui.Memo[sidebarSize]
	compact                             *ui.Memo[bool]
	root, trigger, rail                 ui.Element
	triggerMounted, railMounted, closed bool
	dragging                            *ui.Signal[bool]
	width                               *ui.Animated
	layer                               *ui.Signal[bool]
	scope                               SidebarScope
}

// Sidebar keeps desktop content mounted as it collapses or resizes. A breakpoint
// or overlay-mode change can remount content; application signals keep drafts.
func Sidebar[P SidebarProps](t Theme, collapsed *ui.Signal[bool], props P, content func(Theme, func() bool)) ui.Element {
	if collapsed == nil {
		panic("nui: Sidebar requires a collapsed signal")
	}
	opts := options[SidebarOptions](props)
	state := ui.Untrack(opts).State
	if state == nil {
		state = NewSidebarState()
	}
	if state.Width == nil || state.Open == nil {
		panic("nui: initialize SidebarState with NewSidebarState")
	}
	c := ui.Current()
	direction := *c
	window := c.Size()
	b := &sidebarView{t: t, c: c, opts: opts, state: state, collapsed: collapsed, dragging: ui.NewSignal(false), layer: ui.NewSignal(false)}
	b.dims = ui.NewMemo(func() sidebarSize {
		o := opts()
		side := valueOr(o.Side, SideLeft)
		if (side != SideLeft && side != SideRight) || o.Mode > SidebarDrawer {
			panic("nui: invalid Sidebar side or mode")
		}
		d := sidebarSize{initial: valueOr(o.Width, float32(256)), compact: valueOr(o.CollapsedWidth, float32(64)), minimum: valueOr(o.MinWidth, float32(160)), maximum: valueOr(o.MaxWidth, float32(480)), breakpoint: valueOr(o.Breakpoint, float32(0))}
		d.expanded = valueOr(state.Width.Get(), d.initial)
		for _, v := range []float32{d.initial, d.compact, d.minimum, d.maximum, d.expanded, d.breakpoint} {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 {
				panic("nui: Sidebar dimensions must be finite and non-negative")
			}
		}
		if d.maximum < d.minimum || (o.Resizable && d.compact > d.minimum) {
			panic("nui: invalid Sidebar width constraints")
		}
		if o.Resizable || o.MinWidth.Set || o.MaxWidth.Set {
			d.expanded = max(d.minimum, min(d.maximum, d.expanded))
		}
		d.mobile = d.breakpoint > 0 && window.Get().Width < d.breakpoint
		d.right = (side == SideRight) != (direction.Direction() == ui.RightToLeft)
		return d
	})
	b.compact = ui.NewMemo(func() bool { return !b.dims.Get().mobile && collapsed.Get() })
	b.scope = SidebarScope{Collapsed: b.compact.Get, Open: state.Open.Get, Mobile: func() bool { return b.dims.Get().mobile }, Collapse: b.collapse, SetOpen: b.open}
	target := func() float32 {
		d := b.dims.Get()
		if d.mobile {
			if valueOr(opts().Toggle, true) {
				return t.Get().spacing(48)
			}
			return 0
		}
		if b.compact.Get() {
			return d.compact
		}
		return d.expanded
	}
	b.width = ui.NewAnimated(ui.Untrack(target), ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut})
	slots := func() Slots { return opts().Slots }
	b.root = ui.Column().Role(ui.RoleComplementary).Label(func() string { return opts().Title }).Focusable().TabStop(false).Disabled(b.disabled).Style(partStyle(t, ComponentSidebar, Root, slots, func() (look, s.Attr) {
		tk, d := t.Get(), b.dims.Get()
		a := s.Of(s.Width(b.width.Get), s.MinWidth(0), s.MinHeight(0), s.NoShrink(true), s.AlignSelf(s.Stretch), s.BorderWidth(0))
		if d.mobile {
			a = s.Of(a, s.Height(target()), s.AlignSelf(s.Start))
		} else if target() > 0 {
			if d.right {
				a = s.Of(a, s.BorderWidth(0, 0, 0, 1))
			} else {
				a = s.Of(a, s.BorderWidth(0, 1, 0, 0))
			}
			a = s.Of(a, s.BorderColor(tk.Border))
		}
		return look{base: part{Background: Set(tk.Background)}}, a
	}))
	ui.OnCleanup(func() { b.closed = true })
	type shape struct {
		width                            float32
		compact, mobile, dragging, moves bool
	}
	ui.Watch(func() shape {
		return shape{target(), b.compact.Get(), b.dims.Get().mobile, b.dragging.Get(), t.Get().moves() && valueOr(opts().Transition, true)}
	}, func(v, old shape) {
		if v.moves && !v.dragging && v.mobile == old.mobile && v.compact != old.compact {
			b.width.Set(v.width)
		} else {
			b.width.Jump(v.width)
		}
	})
	type location struct {
		mobile, right, disabled, resizable bool
		navigation                         string
	}
	started := false
	ui.Watch(func() location {
		d, o := b.dims.Get(), opts()
		return location{d.mobile, d.right, b.disabled(), o.Resizable, o.NavigationKey}
	}, func(v, old location) {
		contained := b.root.FocusWithin() || b.layer.Peek()
		b.dragging.Set(false)
		if started && state.Open.Peek() && ((old.mobile && !v.mobile) || (valueOr(ui.Untrack(opts).AutoClose, true) && v.navigation != old.navigation)) {
			state.Open.Set(false)
			if fn := ui.Untrack(opts).OnOpenChange; fn != nil {
				fn(false)
			}
		}
		if started && v.mobile != old.mobile && contained {
			b.restoreLater()
		}
		started = true
	})
	// Reconcile visibility before desktop regions disappear or the dialog opens.
	ui.Watch(func() bool { return b.dims.Get().mobile && state.Open.Get() && !b.disabled() }, func(on, _ bool) { b.layer.Set(on) })
	ui.Watch(func() bool { return !b.dims.Get().mobile && target() == 0 }, func(zero, was bool) {
		if zero && !was && b.root.FocusWithin() {
			b.restoreLater()
		}
	})
	b.root.Children(func() {
		ui.Show(func() bool { return b.dims.Get().mobile }, func() { ui.Show(func() bool { return valueOr(opts().Toggle, true) }, func() { b.toggle() }) }, func() {
			ui.Show(func() bool { return target() > 0 }, func() { b.desktop(content) })
			ui.Show(func() bool { return opts().Resizable }, func() { b.resize() })
		})
		b.overlay(content)
	})
	return b.root
}
func (b *sidebarView) disabled() bool { return b.opts().Disabled || b.t.disabledIn() }
func (b *sidebarView) collapse(v bool) {
	o := ui.Untrack(b.opts)
	if b.closed || ui.Untrack(b.disabled) || !valueOr(o.Collapsible, true) || b.collapsed.Peek() == v {
		return
	}
	b.collapsed.Set(v)
	if o.OnCollapsedChange != nil {
		o.OnCollapsedChange(v)
	}
}
func (b *sidebarView) open(v bool) {
	if b.closed || ui.Untrack(b.disabled) || b.state.Open.Peek() == v {
		return
	}
	b.state.Open.Set(v)
	if fn := ui.Untrack(b.opts).OnOpenChange; fn != nil {
		fn(v)
	}
}
func (b *sidebarView) restoreLater() {
	b.c.Post(func() {
		if b.closed {
			return
		}
		o := ui.Untrack(b.opts)
		switch {
		case o.ReturnFocus != nil:
			o.ReturnFocus.Focus()
		case b.triggerMounted:
			b.trigger.Focus()
		case b.railMounted:
			b.rail.Focus()
		default:
			b.root.Focus()
		}
	})
}
func (b *sidebarView) slots() Slots { return b.opts().Slots }
func (b *sidebarView) padding() float32 {
	if b.compact.Get() {
		return b.t.Get().spacing(8)
	}
	return b.t.Get().spacing(16)
}
func (b *sidebarView) heading() {
	ui.Show(func() bool { return b.opts().Title != "" }, func() {
		ui.Text(func() string { return b.opts().Title }).Style(partStyle(b.t, ComponentSidebar, Label, b.slots, func() (look, s.Attr) {
			tk := b.t.Get()
			return look{base: part{Foreground: Set(tk.Highlighted), FontSize: Set(tk.text(16)), Weight: Set(600)}}, s.Of(s.MinWidth(0), s.NoWrap(true))
		}))
	})
	ui.Show(func() bool { return b.opts().Description != "" }, func() {
		ui.Text(func() string { return b.opts().Description }).Style(partStyle(b.t, ComponentSidebar, Description, b.slots, func() (look, s.Attr) {
			tk := b.t.Get()
			return look{base: part{Foreground: Set(tk.Muted), FontSize: Set(tk.text(14))}}, s.Of(s.MinWidth(0), s.NoWrap(true))
		}))
	})
}
func (b *sidebarView) actions() {
	ui.Row().Style(partStyle(b.t, ComponentSidebar, Actions, b.slots, func() (look, s.Attr) {
		return look{base: part{Gap: Set(b.t.Get().spacing(6))}}, s.Of(s.MinWidth(0), s.NoShrink(true), s.Align(s.Center))
	})).Children(func() { ui.Untrack(b.opts).Actions(b.t, b.scope) })
}
func (b *sidebarView) toggle() {
	ui.Show(func() bool { return b.opts().ToggleContent != nil }, func() { ui.Untrack(b.opts).ToggleContent(b.t, b.scope) }, func() {
		fallback := message("toggleSidebar")
		trigger := Button(b.t, "", func() ButtonOptions {
			o, d := b.opts(), b.dims.Get()
			icon := lucide.PanelLeftClose()
			switch {
			case d.mobile:
				icon = lucide.Menu()
			case b.compact.Get() && d.right:
				icon = lucide.PanelRightOpen()
			case b.compact.Get():
				icon = lucide.PanelLeftOpen()
			case d.right:
				icon = lucide.PanelRightClose()
			}
			label := o.ToggleLabel
			if label == "" {
				label = fallback()
			}
			return ButtonOptions{Leading: icon, AccessibleLabel: label, Square: true, Variant: Ghost, Color: Neutral, Disabled: b.disabled()}
		}).Expanded(func() bool {
			if b.dims.Get().mobile {
				return b.state.Open.Get()
			}
			return !b.compact.Get()
		}).OnClick(func() {
			if b.dims.Peek().mobile {
				b.open(!b.state.Open.Peek())
			} else {
				b.collapse(!b.collapsed.Peek())
			}
		}).Style(partStyle(b.t, ComponentSidebar, Trigger, b.slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) }))
		b.trigger, b.triggerMounted = trigger, true
		ui.OnCleanup(func() {
			if b.trigger == trigger {
				b.triggerMounted = false
			}
		})
	})
}
func (b *sidebarView) footer() {
	ui.Show(func() bool { return b.opts().FooterContent != nil }, func() { ui.Untrack(b.opts).FooterContent(b.t, b.scope) }, func() {
		ui.Show(func() bool { return b.opts().Footer != nil }, func() { ui.Untrack(b.opts).Footer(b.t) })
	})
}
func (b *sidebarView) desktop(content func(Theme, func() bool)) {
	hasHeading := func() bool {
		o := b.opts()
		return o.HeaderContent != nil || (!b.compact.Get() && (o.Title != "" || o.Description != ""))
	}
	hasActions := func() bool { return b.opts().Actions != nil && !b.compact.Get() }
	hasToggle := func() bool { o := b.opts(); return valueOr(o.Toggle, true) && valueOr(o.Collapsible, true) }
	ui.Show(func() bool { return hasHeading() || hasActions() || hasToggle() }, func() {
		ui.Row().Style(partStyle(b.t, ComponentSidebar, Header, b.slots, func() (look, s.Attr) {
			tk := b.t.Get()
			justify := s.Start
			if !hasHeading() {
				justify = s.Center
			}
			return look{base: part{PaddingX: Set(b.padding()), Gap: Set(tk.spacing(6))}}, s.Of(s.MinWidth(0), s.MinHeight(tk.spacing(64)), s.NoShrink(true), s.Align(s.Center), s.Justify(justify), s.BorderWidth(0, 0, 1, 0), s.BorderColor(tk.Border))
		})).Children(func() {
			ui.Show(hasHeading, func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Show(func() bool { return b.opts().HeaderContent != nil }, func() { ui.Untrack(b.opts).HeaderContent(b.t, b.scope) }, b.heading)
				})
			})
			ui.Show(hasActions, b.actions)
			ui.Show(hasToggle, b.toggle)
		})
	})
	ui.Show(func() bool { o := b.opts(); return o.Header != nil && o.HeaderContent == nil }, func() {
		ui.Column().Style(s.MinWidth(0), s.PaddingX(8)).Children(func() { ui.Untrack(b.opts).Header(b.t) })
	})
	ui.ScrollView().Style(partStyle(b.t, ComponentSidebar, Body, b.slots, func() (look, s.Attr) {
		return look{base: part{PaddingX: Set(b.padding()), PaddingY: Set(b.t.Get().spacing(16)), Gap: Set(b.t.Get().spacing(16))}}, s.Of(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Direction(s.Vertical))
	})).Children(func() {
		if content != nil {
			content(b.t, b.compact.Get)
		}
	})
	ui.Show(func() bool { o := b.opts(); return o.Footer != nil || o.FooterContent != nil }, func() {
		ui.Column().Style(partStyle(b.t, ComponentSidebar, Footer, b.slots, func() (look, s.Attr) {
			tk := b.t.Get()
			return look{base: part{PaddingX: Set(b.padding()), PaddingY: Set(tk.spacing(16)), Gap: Set(tk.spacing(6))}}, s.Of(s.MinWidth(0), s.NoShrink(true), s.BorderWidth(1, 0, 0, 0), s.BorderColor(tk.Border))
		})).Children(b.footer)
	})
}
func (b *sidebarView) resize() {
	fallback := message("resizeSidebar")
	hovered := ui.NewSignal(false)
	handle := ui.Box().Role(ui.RoleSplitter).Label(func() string {
		if v := b.opts().ResizeLabel; v != "" {
			return v
		}
		return fallback()
	}).Focusable().FocusRing(true).Disabled(b.disabled).OnHover(hovered.Set).Style(partStyle(b.t, ComponentSidebar, SeparatorSlot, b.slots, func() (look, s.Attr) {
		a := s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(8), s.Cursor(s.CursorResizeEW))
		if b.dims.Get().right {
			a = s.Of(a, s.Left(-4))
		} else {
			a = s.Of(a, s.Right(-4))
		}
		return look{}, a
	}))
	b.rail, b.railMounted = handle, true
	ui.OnCleanup(func() {
		if b.rail == handle {
			b.railMounted = false
		}
	})
	set := func(v float32) {
		if ui.Untrack(b.disabled) {
			return
		}
		d, o := b.dims.Peek(), ui.Untrack(b.opts)
		if valueOr(o.Collapsible, true) && v < d.compact+4 {
			b.collapse(true)
			return
		}
		v = max(d.minimum, min(d.maximum, v))
		b.collapse(false)
		if b.closed || v == d.expanded {
			return
		}
		b.state.Width.Set(Set(v))
		if o.OnResize != nil {
			o.OnResize(v)
		}
	}
	low := func() float32 {
		d := b.dims.Get()
		if valueOr(b.opts().Collapsible, true) {
			return d.compact
		}
		return d.minimum
	}
	current := func() float32 {
		if b.compact.Get() {
			return b.dims.Get().compact
		}
		return b.dims.Get().expanded
	}
	ui.Watch(func() [3]float64 {
		return [3]float64{float64(low()), float64(b.dims.Get().maximum), float64(current())}
	}, func(v, _ [3]float64) { handle.Range(v[0], v[1], v[2]).Step(10).Orientation(ui.Horizontal) })
	resizePointer(handle, b.dragging, func(e ui.PointerEvent) float32 {
		if b.dims.Peek().right {
			return -e.Window.X
		}
		return e.Window.X
	}, func() float32 { return b.root.LayoutBounds().W }, set, func() { set(b.dims.Peek().initial) })
	handle.OnKey(func(e ui.KeyEvent) bool {
		if e.Mods != 0 && e.Mods != ui.Shift {
			return false
		}
		step := float32(10)
		if e.Mods == ui.Shift {
			step = 50
		}
		if b.dims.Peek().right {
			step = -step
		}
		at := ui.Untrack(current)
		switch e.Key {
		case ui.KeyLeft:
			set(at - step)
		case ui.KeyRight:
			set(at + step)
		case ui.KeyHome:
			if e.Mods == 0 {
				set(ui.Untrack(low))
			}
		case ui.KeyEnd:
			if e.Mods == 0 {
				set(b.dims.Peek().maximum)
			}
		case ui.KeyEnter:
			if e.Mods == 0 {
				b.collapse(!b.collapsed.Peek())
			}
		default:
			return false
		}
		showKeyboardFocus(handle)
		return true
	})
	handle.Children(func() {
		ui.Box().IgnoreInput(true).Role(ui.RoleNone).Style(partStyle(b.t, ComponentSidebar, Indicator, b.slots, func() (look, s.Attr) {
			tk := b.t.Get()
			color := tk.Border
			if !b.disabled() && (hovered.Get() || b.dragging.Get() || handle.FocusVisible()) {
				color = tk.Primary
			}
			a := s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(1), tk.fadeColors())
			if b.dims.Get().right {
				a = s.Of(a, s.Left(3))
			} else {
				a = s.Of(a, s.Right(3))
			}
			return look{base: part{Background: Set(color)}}, a
		}))
	})
}
func (b *sidebarView) overlay(content func(Theme, func() bool)) {
	closeName := message("closeSidebar")
	window := b.c.Size()
	ui.DynamicOn(func() SidebarMode { return b.opts().Mode }, func(mode SidebarMode) {
		modal := func() ModalOptions {
			o, tk := b.opts(), b.t.Get()
			slots := mergeSlots(Slots{Header: s.Of(s.PaddingX(tk.spacing(16)), s.PaddingY(0)), Body: s.Of(s.Padding(tk.spacing(16)), s.Gap(tk.spacing(16))), Footer: s.Of(s.Padding(tk.spacing(16)), s.Justify(s.Start))}, o.Slots)
			mo := ModalOptions{Title: o.Title, Description: o.Description, Fullscreen: true, CloseLabel: closeName(), CloseButton: Set(true), Transition: o.Transition, ReturnFocus: o.ReturnFocus, Slots: slots, OnClose: func() { b.open(false) }}
			mo.Header = func(Theme) {
				ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Show(func() bool { return b.opts().HeaderContent != nil }, func() { ui.Untrack(b.opts).HeaderContent(b.t, b.scope) }, func() {
							ui.Show(func() bool { return b.opts().Header != nil }, func() { ui.Untrack(b.opts).Header(b.t) }, b.heading)
						})
					})
					ui.Show(func() bool { return b.opts().Actions != nil }, b.actions)
				})
			}
			if o.Footer != nil || o.FooterContent != nil {
				mo.Footer = func(Theme) { b.footer() }
			}
			return mo
		}
		var sheet func() SlideoverOptions
		if mode != SidebarModal {
			sheet = func() SlideoverOptions {
				d := b.dims.Get()
				if mode == SidebarDrawer {
					return SlideoverOptions{Side: SideBottom, Extent: Set(window.Get().Height * .85)}
				}
				side := SideLeft
				if d.right {
					side = SideRight
				}
				return SlideoverOptions{Side: side, Extent: Set(d.expanded)}
			}
		}
		var before func(ui.Element, func())
		if mode == SidebarDrawer {
			before = func(ui.Element, func()) {
				ui.Box().Role(ui.RoleNone).IgnoreInput(true).Style(partStyle(b.t, ComponentSidebar, Thumb, b.slots, func() (look, s.Attr) {
					tk := b.t.Get()
					return look{base: part{Radius: Set(tk.radius(999)), Background: Set(tk.Accented)}}, s.Of(s.Width(tk.spacing(48)), s.Height(tk.spacing(6)), s.MarginY(tk.spacing(11)), s.AlignSelf(s.Center), s.NoShrink(true))
				}))
			}
		}
		dialog(b.t, b.layer, modal, sheet, ComponentSidebar, func(Theme) {
			if content != nil {
				content(b.t, func() bool { return false })
			}
		}, before)
	})
}
