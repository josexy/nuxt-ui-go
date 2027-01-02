package nui

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DrawerOptions are a Drawer's options. Its width follows the window.
type DrawerOptions struct {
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
	// Extent sets the starting height in DIP on open and when changed.
	// Unset uses half the available height.
	Extent Optional[float32]
	// MinExtent and MaxExtent bound the height in DIP. The default range
	// runs from 160 DIP (or a smaller initial height) to the available height.
	MinExtent, MaxExtent Optional[float32]
	// Handle defaults to true. Drag or use the arrow keys to resize.
	Handle Optional[bool]
	Inset  bool
	Decoration
}
type DrawerProps interface {
	DrawerOptions | func() DrawerOptions
}

func (o DrawerOptions) modal() ModalOptions {
	return ModalOptions{
		Title: o.Title, Description: o.Description, CloseLabel: o.CloseLabel,
		Dismissible: o.Dismissible, CloseButton: o.CloseButton, Transition: o.Transition, Close: o.Close, CloseIcon: o.CloseIcon,
		Overlay: o.Overlay, Header: o.Header, Footer: o.Footer, OnClose: o.OnClose, OnClosePrevent: o.OnClosePrevent,
		ReturnFocus: o.ReturnFocus, Decoration: o.Decoration,
	}
}

type drawerLimits struct {
	initial, low, high float32
}

func (d drawerLimits) clamp(v float32) float32 {
	return max(d.low, min(v, d.high))
}

// Drawer is a native bottom sheet. Content mounts once per opening. Dragging
// the handle past the lower limit and releasing requests dismissal.
func Drawer[P DrawerProps](t Theme, open *ui.Signal[bool], props P, content func(Theme)) {
	opts := options[DrawerOptions](props)
	size := ui.Current().Size()
	name := message("drawer")
	closeName := namedMessage("closeNamed", name)
	modal := func() ModalOptions {
		o := opts().modal()
		if !o.CloseButton.Set {
			o.CloseButton = Set(o.Close != nil)
		}
		if o.Title == "" && o.CloseLabel == "" {
			o.CloseLabel = closeName()
		}
		return o
	}
	resized := ui.NewSignal(Optional[float32]{})
	type configuration struct {
		open   bool
		extent Optional[float32]
	}
	ui.Watch(func() configuration {
		if !open.Get() {
			return configuration{}
		}
		return configuration{true, opts().Extent}
	}, func(next, _ configuration) {
		if next.open {
			resized.Set(Optional[float32]{})
		}
	})
	limits := ui.NewMemo(func() drawerLimits {
		o := opts()
		h := size.Get().Height
		if o.Inset {
			h -= 2 * t.Get().spacing(16)
		}
		h = max(0, h)
		initial := valueOr(o.Extent, h/2)
		low, high := valueOr(o.MinExtent, min(160, initial)), valueOr(o.MaxExtent, h)
		for _, v := range []float32{initial, low, high} {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 {
				panic("nui: Drawer extents must be finite and non-negative")
			}
		}
		if o.MinExtent.Set && o.MaxExtent.Set && low > high {
			panic("nui: Drawer MinExtent exceeds MaxExtent")
		}
		high = min(h, high)
		// Keep the grip reachable even with a zero minimum. Respect an
		// explicitly smaller initial height or a short window.
		low = min(high, max(low, min(40, initial)))
		return drawerLimits{initial, low, high}
	})
	height := ui.NewMemo(func() float32 {
		d := limits.Get()
		return d.clamp(valueOr(resized.Get(), d.initial))
	})
	sheet := func() SlideoverOptions {
		return SlideoverOptions{Side: SideBottom, Extent: Set(height.Get()), Inset: opts().Inset}
	}
	title := func() string {
		if v := opts().Title; v != "" {
			return v
		}
		return name()
	}
	dialog(t, open, modal, sheet, ComponentDrawer, content, func(panel ui.Element, dismiss func()) {
		panel.Label(title)
		ui.Show(func() bool { return valueOr(opts().Handle, true) }, func() {
			drawerHandle(t, namedMessage("resizeNamed", title), func() Slots { return opts().Slots }, limits, height, resized, dismiss)
		})
	})
}

func drawerHandle(t Theme, label func() string, slots func() Slots, limits *ui.Memo[drawerLimits], height *ui.Memo[float32], resized *ui.Signal[Optional[float32]], dismiss func()) {
	const step = 10
	c := ui.Current()
	dragging, hovered := ui.NewSignal(false), ui.NewSignal(false)
	handle := ui.Box().Role(ui.RoleSlider).Label(label).Orientation(ui.Vertical).Step(step).
		Focusable().FocusRing(true).Disabled(t.disabledIn).OnHover(hovered.Set)
	var editorGrip ui.Element
	handle.Style(partStyle(t, ComponentDrawer, Thumb, slots, func() (look, s.Attr) {
		tk := t.Get()
		return look{}, s.Of(s.Width(tk.spacing(64)), s.Height(tk.spacing(16)), s.MarginTop(tk.spacing(11)), s.AlignSelf(s.Center), s.NoShrink(true), s.Cursor(s.CursorResizeNS))
	})).Children(func() {
		ui.Box().IgnoreInput(true).Role(ui.RoleNone).Style(partStyle(t, ComponentDrawer, Indicator, slots, func() (look, s.Attr) {
			tk := t.Get()
			color := tk.Accented
			if !t.disabledIn() && (hovered.Get() || dragging.Get() || handle.FocusVisible()) {
				color = tk.Primary
			}
			return look{base: part{Radius: Set(tk.radius(999)), Background: Set(color)}}, s.Of(s.Width(tk.spacing(48)), s.Height(tk.spacing(6)), s.Margin(5, 8))
		}))
		// KeepFocus also preserves a keyboard ring. Only intercept presses
		// for an active editor so other presses get native pointer focus.
		editorGrip = ui.Box().Role(ui.RoleNone).KeepFocus().
			HitTest(func(_, _ float32, _ ui.Rect) bool { return c.FocusTakesText() }).
			Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0))
	})
	ui.Watch(func() [3]float32 {
		d := limits.Get()
		return [3]float32{d.low, d.high, height.Get()}
	}, func(v, _ [3]float32) { handle.Range(float64(v[0]), float64(v[1]), float64(v[2])) })

	// Use window coordinates because the handle itself moves during capture.
	// A canceled or refused pull leaves the previous height and editor intact.
	var origin, start float32
	var previous Optional[float32]
	ui.Watch(func() drawerLimits {
		if t.disabledIn() {
			return drawerLimits{}
		}
		return limits.Get()
	}, func(_, _ drawerLimits) { dragging.Set(false) })
	pointer := func(e ui.PointerEvent) {
		if e.Button != 0 {
			return
		}
		switch e.Kind {
		case ui.PointerPress:
			origin, start, previous = e.Window.Y, height.Peek(), resized.Peek()
			dragging.Set(true)
		case ui.PointerCancel:
			if dragging.Peek() {
				dragging.Set(false)
				// Disabling the handle ends the drag at its current height.
				if !ui.Untrack(t.disabledIn) {
					resized.Set(previous)
				}
			}
		case ui.PointerMove, ui.PointerRelease:
			if !dragging.Peek() {
				return
			}
			d := limits.Peek()
			raw := start + (origin - e.Window.Y)
			if e.Kind == ui.PointerRelease {
				dragging.Set(false)
				if raw < d.low && d.low-raw >= min(40, d.low/2) {
					resized.Set(previous)
					dismiss()
					return
				}
			}
			if v := d.clamp(raw); v != height.Peek() {
				resized.Set(Set(v))
			}
		}
	}
	handle.OnPointer(pointer)
	editorGrip.OnPointer(pointer)
	handle.OnKey(func(e ui.KeyEvent) bool {
		if e.Mods != 0 || dragging.Peek() {
			return false
		}
		d, v := limits.Peek(), height.Peek()
		switch e.Key {
		case ui.KeyUp:
			v += step
		case ui.KeyDown:
			v -= step
		case ui.KeyHome:
			v = d.low
		case ui.KeyEnd:
			v = d.high
		default:
			return false
		}
		showKeyboardFocus(handle)
		resized.Set(Set(d.clamp(v)))
		return true
	})
}

type CarouselItem struct {
	ID, Label string
	// Build runs once when this page mounts. Keep durable data outside it.
	Build func(Theme)
	Decoration
}
type CarouselOptions struct {
	Label              string
	Disabled           bool
	Height             float32
	Active             Optional[bool]
	Autoplay           time.Duration
	Wrap               bool
	Orientation        Orientation
	Arrows             Optional[bool]
	Dots               bool
	Prev, Next         *ButtonOptions
	PrevIcon, NextIcon *ui.SVG
	StopOnInteraction  Optional[bool]
	// Paused may be supplied by the application; nil uses instance-local state.
	Paused   *ui.Signal[bool]
	OnChange func(int)
	Decoration
}
type CarouselProps interface {
	CarouselOptions | func() CarouselOptions
}

// Carousel binds its page to index. Only the current business ID is mounted;
// page changes may retain native exit paint, never a live outgoing editor.
func Carousel[I ui.ListValue[CarouselItem], P CarouselProps](t Theme, index *ui.Signal[int], items I, props P) ui.Element {
	if index == nil {
		panic("nui: Carousel requires an index signal")
	}
	opts := options[CarouselOptions](props)
	data := navigationData[CarouselItem](items, func(it CarouselItem) string { return it.ID }, "Carousel")
	keys := navigationKeys(data)
	slots := func() Slots { return opts().Slots }
	c := ui.Current()
	direction := *c
	rtl := ui.NewMemo(func() bool { return direction.Direction() == ui.RightToLeft })
	paused := ui.Untrack(opts).Paused
	if paused == nil {
		paused = ui.NewSignal(false)
	}
	hovered := ui.NewSignal(false)
	root := ui.Column().Role(ui.RoleGroup).Label(func() string { return opts().Label }).Disabled(func() bool { return opts().Disabled || t.disabledIn() }).OnHover(hovered.Set).Style(partStyle(t, ComponentCarousel, Root, slots, func() (look, s.Attr) { return look{base: part{Gap: Set(t.Get().spacing(8))}}, s.MinWidth(0) }))
	page := ui.NewMemo(func() int { return max(0, min(max(0, len(keys.Get())-1), index.Get())) })
	current := ui.NewMemo(func() string {
		ids := keys.Get()
		i := page.Get()
		if len(ids) == 0 {
			return ""
		}
		return ids[i]
	})
	ui.Watch(func() [2]int { return [2]int{index.Get(), page.Get()} }, func(v, _ [2]int) {
		if v[0] != v[1] {
			index.Set(v[1])
		}
	})
	root.Value(formatMessage("slidePosition", func() map[string]any {
		n := len(keys.Get())
		at := 0
		if n > 0 {
			at = page.Get() + 1
		}
		return map[string]any{"index": at, "total": n}
	}))
	change := func(at int, interaction bool) {
		o := ui.Untrack(opts)
		if o.Disabled || ui.Untrack(t.disabledIn) {
			return
		}
		n := len(keys.Peek())
		if n == 0 {
			return
		}
		if interaction && o.Autoplay > 0 && valueOr(o.StopOnInteraction, true) {
			paused.Set(true)
		}
		if o.Wrap {
			at = (at%n + n) % n
		}
		at = max(0, min(n-1, at))
		if at == page.Peek() {
			return
		}
		index.Set(at)
		if o.OnChange != nil {
			o.OnChange(at)
		}
	}
	var view ui.Element
	root.Children(func() {
		ui.Box().Style(s.MinWidth(0)).Children(func() {
			view = ui.Box().Role(ui.RoleGroup).Label(namedMessage("slidesNamed", func() string { return opts().Label })).Focusable().FocusRing(true).Style(partStyle(t, ComponentCarousel, Body, slots, func() (look, s.Attr) {
				tk, o := t.Get(), opts()
				h := o.Height
				if math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) {
					panic("nui: Carousel height must be finite")
				}
				if h <= 0 {
					h = 180
				}
				return look{base: part{Radius: Set(tk.radius(8)), Background: Set(tk.Elevated)}}, s.Of(s.Height(h), s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip))
			}))
			view.OnKey(func(e ui.KeyEvent) bool {
				if e.Mods != 0 || !view.Focused() {
					return false
				}
				o := ui.Untrack(opts)
				back, next := ui.KeyLeft, ui.KeyRight
				if vertical(o.Orientation) {
					back, next = ui.KeyUp, ui.KeyDown
				} else if rtl.Peek() {
					back, next = next, back
				}
				at := page.Peek()
				switch e.Key {
				case back:
					at--
				case next:
					at++
				case ui.KeyHome:
					at = 0
				case ui.KeyEnd:
					at = len(keys.Peek()) - 1
				default:
					return false
				}
				showKeyboardFocus(view)
				change(at, true)
				return true
			})
			pointer := panelPointer(view)
			restoreNativeRing(view)
			// Register before replacing the page so its focused editor still exists.
			ui.Watch(current.Get, func(id, old string) {
				if id != old && view.FocusWithin() && !view.Focused() {
					view.FocusRing(!pointer()).Focus()
				}
			})
			view.Children(func() {
				ui.DynamicOn(current.Get, func(id string) {
					if id == "" {
						ui.Text(message("noSlides")).Style(partStyle(t, ComponentCarousel, EmptySlot, slots, func() (look, s.Attr) {
							return look{base: part{PaddingX: Set(t.Get().spacing(16)), PaddingY: Set(t.Get().spacing(16))}}, s.Attr{}
						}))
						return
					}
					item := func() CarouselItem { return data.Get().byID[id] }
					own := func() Slots { return mergeSlots(slots(), item().Slots) }
					ui.Column().Label(func() string { return item().Label }).Style(partStyle(t, ComponentCarousel, Item, own, func() (look, s.Attr) {
						tk := t.Get()
						motion := ui.Animate(nil)
						if tk.moves() {
							shift := float32(8)
							if rtl.Get() {
								shift = -shift
							}
							enter := s.TranslatePercent(shift, 0)
							if vertical(opts().Orientation) {
								enter = s.TranslatePercent(0, 8)
							}
							tr := cachedTransition(transitionKey{200 * time.Millisecond, transitionOpacityPose})
							motion = s.Of(ui.Animate(tr), s.Enter(enter, s.Opacity(0)), s.Exit(s.Opacity(0)))
						}
						return look{base: part{PaddingX: Set(tk.spacing(20)), PaddingY: Set(tk.spacing(20))}}, s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), motion)
					})).Children(func() {
						ui.Show(func() bool { return item().Build != nil }, func() { ui.Untrack(item).Build(t) }, func() {
							ui.Text(func() string { return item().Label }).Style(t.Style(func(tk Tokens) s.Attr { return s.FontSize(tk.text(18)) }))
						})
					})
				})
			})
			ui.Show(func() bool { return len(keys.Get()) > 0 && valueOr(opts().Arrows, false) }, func() { carouselArrows(t, opts, slots, page, keys, rtl, change) })
		})
		ui.Show(func() bool { return len(keys.Get()) > 0 && (opts().Dots || opts().Autoplay > 0) }, func() { carouselControls(t, opts, slots, data, page, keys, paused, change) })
	})
	visible := view.InView(ui.InViewOptions{})
	windowActive, windowHidden := c.WindowActive(), c.WindowHidden()
	type autoplay struct {
		period time.Duration
		page   int
		run    bool
	}
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.Watch(func() autoplay {
		o := opts()
		at, n := page.Get(), len(keys.Get())
		run := o.Autoplay > 0 && n > 1 && !paused.Get() && t.Get().moves() && valueOr(o.Active, true) && visible.Get() && windowActive.Get() && !windowHidden.Get() && !o.Disabled && !t.disabledIn() && !hovered.Get() && !root.FocusWithin() && (o.Wrap || at < n-1)
		return autoplay{o.Autoplay, at, run}
	}, func(v, _ autoplay) {
		stop()
		if v.run {
			cancel = c.After(v.period, func() { cancel = nil; change(page.Peek()+1, false) })
		}
	})
	ui.OnCleanup(stop)
	return root
}
