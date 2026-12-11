package nui

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type DrawerOptions struct {
	ModalOptions
	// Extent is the panel height in DIP; unset uses half the available height.
	Extent Optional[float32]
	// Handle shows a decorative bar, without a resize or drag action.
	Handle Optional[bool]
	Inset  bool
}
type DrawerProps interface {
	DrawerOptions | func() DrawerOptions
}

// Drawer is a native bottom sheet. Content mounts once per opening; durable
// data belongs in application signals. The handle is presentation-only.
func Drawer[P DrawerProps](t Theme, open *ui.Signal[bool], props P, content func(Theme)) {
	opts := options[DrawerOptions](props)
	size := ui.Current().Size()
	name := message("drawer")
	closeName := namedMessage("closeNamed", name)
	modal := func() ModalOptions {
		o := opts().ModalOptions
		if !o.CloseButton.Set {
			o.CloseButton = Set(o.Close != nil)
		}
		if o.Title == "" && o.CloseLabel == "" {
			o.CloseLabel = closeName()
		}
		return o
	}
	sheet := func() SlideoverOptions {
		o := opts()
		h := size.Get().Height
		if o.Inset {
			h -= 2 * t.Get().spacing(16)
		}
		extent := valueOr(o.Extent, max(0, h)/2)
		if math.IsNaN(float64(extent)) || math.IsInf(float64(extent), 0) || extent < 0 {
			panic("nui: Drawer extent must be finite and non-negative")
		}
		return SlideoverOptions{Side: SideBottom, Extent: Set(extent), Inset: o.Inset}
	}
	dialog(t, open, modal, sheet, ComponentDrawer, content, func(panel ui.Element) {
		panel.Label(func() string {
			if v := opts().Title; v != "" {
				return v
			}
			return name()
		})
		slots := func() Slots { return opts().Slots }
		ui.Show(func() bool { return valueOr(opts().Handle, true) }, func() {
			ui.Box().Role(ui.RoleNone).IgnoreInput(true).Style(partStyle(t, ComponentDrawer, Thumb, slots, func() (look, s.Attr) {
				tk := t.Get()
				return look{}, s.Of(s.Width(tk.spacing(64)), s.Height(tk.spacing(16)), s.MarginTop(tk.spacing(11)), s.AlignSelf(s.Center), s.NoShrink(true))
			})).Children(func() {
				ui.Box().Style(partStyle(t, ComponentDrawer, Indicator, slots, func() (look, s.Attr) {
					tk := t.Get()
					return look{base: part{Radius: Set(tk.radius(999)), Background: Set(tk.Accented)}}, s.Of(s.Width(tk.spacing(48)), s.Height(tk.spacing(6)), s.Margin(5, 8))
				}))
			})
		})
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
				change(at, true)
				return true
			})
			// Register before replacing the page so its focused editor still exists.
			ui.Watch(current.Get, func(id, old string) {
				if id != old && view.FocusWithin() && !view.Focused() {
					view.Focus()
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
							tr := cachedTransition(transitionKey{200 * time.Millisecond, transitionPose}, func() *ui.Transition {
								return &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}
							})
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
