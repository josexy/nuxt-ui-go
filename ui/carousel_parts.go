package nui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

func carouselButtonOptions(custom *ButtonOptions, override, fallback *ui.SVG, label string, disabled bool) ButtonOptions {
	o := ButtonOptions{Square: true}
	if custom != nil {
		o = *custom
	}
	if o.Color == ColorDefault {
		o.Color = Neutral
	}
	if o.Variant == VariantDefault {
		o.Variant = Outline
	}
	if o.AccessibleLabel == "" {
		o.AccessibleLabel = label
	}
	if o.Leading == nil && o.Trailing == nil {
		o.Leading = override
		if o.Leading == nil && o.Avatar == nil {
			o.Leading = fallback
		}
	}
	o.Disabled = o.Disabled || disabled
	o.Slots = mergeSlots(Slots{Root: s.Radius(999)}, o.Slots)
	return o
}

func carouselArrows(t Theme, opts func() CarouselOptions, slots func() Slots, page *ui.Memo[int], keys *ui.Memo[[]string], rtl *ui.Memo[bool], change func(int, bool)) {
	for _, previous := range []bool{true, false} {
		slot := Next
		if previous {
			slot = Previous
		}
		label := namedMessage("nextNamed", func() string { return opts().Label })
		if previous {
			label = namedMessage("previousNamed", func() string { return opts().Label })
		}
		Button(t, "", func() ButtonOptions {
			o := opts()
			custom, icon, fallback := o.Next, o.NextIcon, lucide.ArrowRight()
			if previous {
				custom, icon, fallback = o.Prev, o.PrevIcon, lucide.ArrowLeft()
			}
			if vertical(o.Orientation) {
				fallback = lucide.ArrowDown()
				if previous {
					fallback = lucide.ArrowUp()
				}
			} else if rtl.Get() {
				fallback = lucide.ArrowLeft()
				if previous {
					fallback = lucide.ArrowRight()
				}
			}
			disabled := !o.Wrap && page.Get() == len(keys.Get())-1
			if previous {
				disabled = !o.Wrap && page.Get() == 0
			}
			return carouselButtonOptions(custom, icon, fallback, label(), disabled)
		}).OnClick(func() {
			delta := 1
			if previous {
				delta = -1
			}
			change(page.Peek()+delta, true)
		}).Style(partStyle(t, ComponentCarousel, slot, slots, func() (look, s.Attr) {
			o := opts()
			inset := t.Get().spacing(16)
			a := s.Of(s.Position(s.Absolute), s.Top(s.Percent(50)), s.TranslatePercent(0, -50))
			if vertical(o.Orientation) {
				a = s.Of(s.Position(s.Absolute), s.Left(s.Percent(50)), s.TranslatePercent(-50, 0))
				if previous {
					a = s.Of(a, s.Top(inset))
				} else {
					a = s.Of(a, s.Bottom(inset))
				}
			} else if previous != rtl.Get() {
				a = s.Of(a, s.Left(inset))
			} else {
				a = s.Of(a, s.Right(inset))
			}
			return look{}, a
		}))
	}
}

func carouselControls(t Theme, opts func() CarouselOptions, slots func() Slots, data *ui.Memo[*navigationItems[CarouselItem]], page *ui.Memo[int], keys *ui.Memo[[]string], paused *ui.Signal[bool], change func(int, bool)) {
	ui.Row().Style(partStyle(t, ComponentCarousel, Actions, slots, func() (look, s.Attr) {
		return look{base: part{Gap: Set(t.Get().spacing(12))}}, s.Of(s.Wrap(true), s.Align(s.Center), s.Justify(s.Center))
	})).Children(func() {
		ui.Show(func() bool { return opts().Dots }, func() {
			ui.Row().Style(partStyle(t, ComponentCarousel, List, slots, func() (look, s.Attr) {
				return look{base: part{Gap: Set(t.Get().spacing(12))}}, s.Of(s.Wrap(true), s.Align(s.Center))
			})).Children(func() {
				ui.For(keys.Get, func(id string) string { return id }, func(id string) {
					selected := func() bool { return page.Get() == data.Get().positions[id] }
					ui.ButtonBase().Label(formatMessage("goToSlide", func() map[string]any { return map[string]any{"number": data.Get().positions[id] + 1} })).AccessSelected(selected).FocusRing(true).OnClick(func() { change(data.Peek().positions[id], true) }).Style(partStyle(t, ComponentCarousel, Indicator, slots, func() (look, s.Attr) {
						tk := t.Get()
						bg := tk.Accented
						if selected() {
							bg = tk.InvertedBackground
						}
						return look{base: part{Background: Set(bg), Radius: Set(float32(999))}}, s.Of(s.Width(12), s.Height(12), tk.fadeColors())
					}))
				})
			})
		})
		ui.Show(func() bool { return opts().Autoplay > 0 }, func() {
			play := namedMessage("playNamed", func() string { return opts().Label })
			pause := namedMessage("pauseNamed", func() string { return opts().Label })
			Button(t, func() string {
				if paused.Get() {
					return play()
				}
				return pause()
			}, ButtonOptions{Variant: Ghost, Color: Neutral}).OnClick(func() { paused.Set(!paused.Peek()) }).Style(partStyle(t, ComponentCarousel, Trigger, slots, func() (look, s.Attr) { return look{}, s.Attr{} }))
		})
	})
}
