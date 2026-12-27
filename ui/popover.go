package nui

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Placement uint8

const (
	BottomStart Placement = iota
	BottomEnd
	TopStart
	TopEnd
	RightStart
	LeftStart
	BottomCenter
	TopCenter
	RightCenter
	RightEnd
	LeftCenter
	LeftEnd
)

type PopoverMode uint8

const (
	PopoverClick PopoverMode = iota
	PopoverHover
)

type PopoverOptions struct {
	Label string
	// Native positioning is chosen on each opening. Width and MaxHeight bind in place.
	Placement                Placement
	Width, MaxHeight, Offset Optional[float32]
	MatchAnchor              bool
	Mode                     PopoverMode
	OpenDelay, CloseDelay    time.Duration
	Dismissible              Optional[bool]
	// SwallowOutside stops presses outside the panel and anchor from
	// reaching controls or dialogs underneath, even when Dismissible is
	// false. It defaults to false and is read on each opening.
	SwallowOutside bool
	// Bind the same application flag as the anchor, including loading when applicable.
	Disabled bool
	Decoration
}
type PopoverProps interface {
	PopoverOptions | func() PopoverOptions
}

const popupMotion = 100 * time.Millisecond

func popupStyle(t Tokens) part {
	return part{Font: Set(t.Font), FontSize: Set(t.text(14)), LineHeight: Set(float32(20.0 / 14)), Foreground: Set(t.Text), Background: Set(t.Background), Radius: Set(t.radius(6)), BorderWidth: Set(float32(1)), BorderColor: Set(t.Border), PaddingX: Set(t.spacing(16)), PaddingY: Set(t.spacing(16)), Gap: Set(t.spacing(8)), Shadow: Set(t.Shadow)}
}

func nativePlacement(t Tokens, o PopoverOptions) ui.Placement {
	p := ui.Placement{
		Side: ui.SideBottom, Align: s.Start, Offset: valueOr(o.Offset, t.spacing(8)),
		MatchWidth: o.MatchAnchor, SwallowOutside: o.SwallowOutside,
	}
	switch o.Placement {
	case BottomStart:
	case BottomEnd:
		p.Align = s.End
	case TopStart:
		p.Side = ui.SideTop
	case TopEnd:
		p.Side = ui.SideTop
		p.Align = s.End
	case RightStart:
		p.Side = ui.SideRight
	case LeftStart:
		p.Side = ui.SideLeft
	case BottomCenter:
		p.Align = s.Center
	case TopCenter:
		p.Side = ui.SideTop
		p.Align = s.Center
	case RightCenter:
		p.Side = ui.SideRight
		p.Align = s.Center
	case RightEnd:
		p.Side = ui.SideRight
		p.Align = s.End
	case LeftCenter:
		p.Side = ui.SideLeft
		p.Align = s.Center
	case LeftEnd:
		p.Side = ui.SideLeft
		p.Align = s.End
	default:
		panic("nui: invalid popup placement")
	}
	if math.IsNaN(float64(p.Offset)) || math.IsInf(float64(p.Offset), 0) {
		panic("nui: invalid popup offset")
	}
	return p
}

// overlayMotion uses native inert exit visuals. Theme reductions remove pose;
// Off removes the transition from the live panel. Already departing native
// visuals settle independently, without keeping an outgoing content owner alive.
func overlayMotion(t Tokens, d time.Duration) s.Attr {
	if !t.fades() || d <= 0 {
		return ui.Animate(nil)
	}
	kind := transitionOpacity
	enter, exit := s.Opacity(0), s.Opacity(0)
	if t.moves() {
		kind = transitionOpacityPose
		enter = s.Of(enter, s.Scale(.96))
		exit = s.Of(exit, s.Scale(.96))
	}
	tr := cachedTransition(transitionKey{d, kind})
	return s.Of(ui.Animate(tr), s.Enter(enter), s.Exit(exit))
}

// Popover shows native popup content beside a mounted anchor. Its content runs
// once per opening and may start fresh after close. Keep durable drafts in the
// app's signals. Toggle open in the anchor's click handler. Native positioning
// options take effect on the next opening; ordinary presentation binds in place.
func Popover[P PopoverProps](t Theme, anchor ui.Element, open *ui.Signal[bool], props P, content func()) {
	native := popover(t, &popoverAnchor{Element: anchor}, open, popupStyle, options[PopoverOptions](props), content, nil, nil)
	bindPopupExpanded(anchor, native)
}

// A caller's anchor can outlive its popup. Clear its accessible state
// when the binding goes away without changing the app's open signal.
func bindPopupExpanded(anchor ui.Element, open *ui.Signal[bool]) {
	anchor.Expanded(open)
	ui.OnCleanup(func() { anchor.Expanded(false) })
}

// MyGo chains hover handlers for the life of the element. A navigation
// button can outlive several compact popups, so route hover only to the
// current popup while its hover mode is active.
type popoverAnchor struct {
	ui.Element
	listening bool
	hover     *ui.Signal[bool]
}

func (a *popoverAnchor) trackHover(hover *ui.Signal[bool]) {
	a.hover = hover
	if !a.listening {
		a.listening = true
		a.OnHover(func(in bool) {
			if a.hover != nil {
				a.hover.Set(in)
			}
		})
	}
}

// popover returns the panel's visibility. SelectMenu and NavigationMenu
// already bind Expanded on their own triggers. dismissed reports only
// accepted native dismissal, never application writes.
func popover(t Theme, anchor *popoverAnchor, open *ui.Signal[bool], panelStyle func(Tokens) part, read func() PopoverOptions, content func(), dismissed func(), allowHover func() bool) *ui.Signal[bool] {
	if open == nil {
		panic("nui: Popover requires an open signal")
	}
	opts := func() PopoverOptions {
		o := read()
		o.Disabled = o.Disabled || t.popupDisabled()
		return o
	}
	c := ui.Current()
	nativeOpen, panelIntent := ui.NewSignal(false), ui.NewSignal(false)
	var escape escapeFocus
	anchorHover := ui.NewSignal(false)
	suppressed := false
	var cancel func()
	var generation uint64
	stop := func() {
		generation++
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	// A separate native signal lets dismissal be refused without reopening the
	// content, while an application close and explicit disabling remain final.
	ui.Watch(func() struct{ open, disabled bool } {
		return struct{ open, disabled bool }{open.Get(), opts().Disabled}
	}, func(v, was struct{ open, disabled bool }) {
		if v.open != was.open || v.disabled {
			stop()
		}
		nativeOpen.Set(v.open && !v.disabled)
		if v.disabled && v.open {
			open.Set(false)
		}
	})
	ui.Watch(nativeOpen.Get, func(on, was bool) {
		if on || !was {
			return
		}
		o := ui.Untrack(opts)
		if open.Peek() && !o.Disabled && !valueOr(o.Dismissible, true) {
			nativeOpen.Set(true)
			return
		}
		if open.Peek() && !o.Disabled {
			escape.dismiss()
		}
		stop()
		suppressed = ui.Untrack(func() bool { return anchorHover.Get() || anchor.FocusVisible() })
		panelIntent.Set(false)
		if open.Peek() {
			open.Set(false)
			if dismissed != nil {
				dismissed()
			}
		}
	})
	ui.OnCleanup(func() {
		stop()
		anchor.hover = nil
	})
	type hoverState struct {
		intent, disabled, allowed bool
		mode                      PopoverMode
		delay                     time.Duration
	}
	ui.Watch(func() hoverState {
		o := opts()
		a, f, p := anchorHover.Get(), anchor.FocusVisible(), panelIntent.Get()
		if o.Mode > PopoverHover {
			panic("nui: invalid popover mode")
		}
		intent := a || f || p
		delay := o.CloseDelay
		if intent {
			delay = o.OpenDelay
		}
		return hoverState{intent, o.Disabled, allowHover == nil || allowHover(), o.Mode, delay}
	}, func(v, _ hoverState) {
		stop()
		if v.mode == PopoverHover {
			anchor.trackHover(anchorHover)
		} else if anchor.hover != nil {
			anchor.hover = nil
			anchorHover.Set(false)
		}
		if !v.intent {
			suppressed = false
		}
		if v.disabled || !v.allowed || v.mode != PopoverHover || suppressed || v.intent == open.Peek() {
			return
		}
		if v.delay <= 0 {
			open.Set(v.intent)
			return
		}
		ticket := generation
		cancel = c.After(v.delay, func() {
			if ticket != generation {
				return
			}
			cancel = nil
			o := ui.Untrack(opts)
			intent := ui.Untrack(func() bool { return anchorHover.Get() || anchor.FocusVisible() || panelIntent.Get() })
			if o.Disabled || o.Mode != PopoverHover || suppressed || allowHover != nil && !ui.Untrack(allowHover) || intent != v.intent {
				return
			}
			open.Set(intent)
		})
	})
	// Give native content this Theme too, without adding a visible layout box.
	ui.Themed(func() *ui.Theme { return t.Get().Native() }).IgnoreInput(true).Style(s.Position(s.Absolute), s.Width(0), s.Height(0), s.Background(s.Transparent)).Children(func() {
		ui.Show(nativeOpen, func() {
			place := nativePlacement(t.Peek(), ui.Untrack(opts))
			ui.PopoverBase(anchor.Element, nativeOpen, func(panel ui.Element) {
				escape.observe(panel)
				panel.Label(func() string { return opts().Label }).Style(partStyle(t, ComponentPopover, Panel, func() Slots { return opts().Slots }, func() (look, s.Attr) {
					tk, o := t.Get(), opts()
					a := s.Of(s.Direction(s.Vertical), s.MinWidth(0), s.MaxHeight(valueOr(o.MaxHeight, float32(320))), overlayMotion(tk, popupMotion))
					if o.Width.Set {
						a = s.Of(a, s.Width(o.Width.Value))
					}
					return look{base: panelStyle(tk)}, a
				}))
				hover := ui.NewSignal(false)
				panel.OnHover(hover.Set)
				ui.Watch(func() bool { return hover.Get() || panel.FocusWithin() }, func(on, _ bool) { panelIntent.Set(on) })
				if content != nil {
					content()
				}
			}, place)
		})
	})
	return nativeOpen
}
