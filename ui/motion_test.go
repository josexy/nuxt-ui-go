package nui_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestDrawerNativeFixedExtentAndDismissal(t *testing.T) {
	open, dismiss, handle := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	extent := ui.NewSignal(float32(240))
	draft := ui.NewSignal("")
	closes, prevented, builds := 0, 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Button(th, "Open sheet", nui.ButtonOptions{}).OnClick(func() { open.Set(true) })
		nui.Drawer(th, open, func() nui.DrawerOptions {
			return nui.DrawerOptions{Title: "Details", Dismissible: nui.Set(dismiss.Get()), CloseButton: nui.Set(true), OnClose: func() { closes++ }, OnClosePrevent: func() { prevented++ }, Extent: nui.Set(extent.Get()), Handle: nui.Set(handle.Get()), Inset: true}
		}, func(th nui.Theme) { builds++; nui.Input(th, draft, nui.InputOptions{Label: "Sheet draft"}) })
	}, 600, 500)
	t.Cleanup(func() { clean(t, tt) })
	click(t, tt, "Open sheet")
	r := bounds(t, tt, "Details")
	if r.H != 240 || r.Y+r.H != 484 {
		t.Fatal("fixed inset extent", r)
	}
	click(t, tt, "Sheet draft")
	tt.Type("kept")
	extent.Set(280)
	handle.Set(false)
	tt.SetDark(true)
	tt.Frame()
	if !tt.Focused("Sheet draft") || draft.Peek() != "kept" || builds != 1 {
		t.Fatal("live presentation replaced draft")
	}
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || prevented != 1 || closes != 0 {
		t.Fatal("dismiss prevention", prevented, closes)
	}
	dismiss.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || closes != 1 || !tt.Focused("Open sheet") {
		t.Fatal("dismiss and restoration")
	}
	open.Set(true)
	tt.Frame()
	open.Set(false)
	tt.Frame()
	if closes != 1 || builds != 2 {
		t.Fatal("silent app writes", closes, builds)
	}
}

func motionItems(n int, builds *int, draft *ui.Signal[string]) []nui.CarouselItem {
	out := make([]nui.CarouselItem, n)
	for i := range out {
		id := fmt.Sprintf("slide-%d", i)
		out[i] = nui.CarouselItem{ID: id, Label: id, Build: func(th nui.Theme) { *builds++; nui.Input(th, draft, nui.InputOptions{Label: "Draft " + id}) }}
	}
	return out
}
func TestCarouselNativeNavigationIdentityAndRemoval(t *testing.T) {
	index, paused := ui.NewSignal(0), ui.NewSignal(false)
	draft := ui.NewSignal("")
	builds, calls := 0, 0
	items := ui.NewSignalFunc(motionItems(1000, &builds, draft), nil)
	height := ui.NewSignal(float32(180))
	disabled := ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Carousel(th, index, items, func() nui.CarouselOptions {
			return nui.CarouselOptions{Label: "Guide", Height: height.Get(), Arrows: nui.Set(true), Disabled: disabled.Get(), Paused: paused, OnChange: func(int) { calls++ }}
		}).Style(s.Width(400))
	}, 500, 400)
	t.Cleanup(func() { clean(t, tt) })
	if builds != 1 {
		t.Fatal("eager page construction", builds)
	}
	click(t, tt, "Draft slide-0")
	tt.Type("kept")
	tt.Key(0, ui.KeyLeft)
	tt.Type("!")
	if !tt.Focused("Draft slide-0") || draft.Peek() != "kep!t" || index.Peek() != 0 || calls != 0 {
		t.Fatal("carousel took an editor key or disturbed its caret", draft.Peek(), index.Peek(), calls)
	}
	height.Set(200)
	tt.SetDark(true)
	if builds != 1 || !tt.Focused("Draft slide-0") {
		t.Fatal("presentation remounted page")
	}
	renamed := slices.Clone(items.Peek())
	renamed[0].Label = "Renamed"
	items.Set(renamed)
	tt.Frame()
	if builds != 1 || !tt.Focused("Draft slide-0") {
		t.Fatal("same ID replaced page")
	}
	click(t, tt, "Next Guide")
	if index.Peek() != 1 || calls != 1 || builds != 2 {
		t.Fatal("arrow", index.Peek(), calls, builds)
	}
	click(t, tt, "Guide slides")
	tt.Key(0, ui.KeyEnd)
	if index.Peek() != 999 || calls != 2 || builds != 3 {
		t.Fatal("bounded jump", index.Peek(), calls, builds)
	}
	tt.Key(0, ui.KeyRight)
	if calls != 2 {
		t.Fatal("clamped action notified")
	}
	click(t, tt, "Draft slide-999")
	items.Set(items.Peek()[:1])
	tt.Frame()
	if index.Peek() != 0 || calls != 2 || !tt.Focused("Guide slides") {
		t.Fatal("silent removal and focus", index.Peek(), calls, tt.Texts())
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if calls != 2 {
		t.Fatal("disabled navigation")
	}
	items.Set(nil)
	tt.Frame()
	if !tt.HasText("No slides") {
		t.Fatal("empty page")
	}
}

func TestCarouselNativeAutoplayAndIdle(t *testing.T) {
	for _, level := range motionLevels {
		t.Run(level.name, func(t *testing.T) {
			index, paused := ui.NewSignal(0), ui.NewSignal(false)
			active, show := ui.NewSignal(true), ui.NewSignal(true)
			calls := 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
					tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
					tk.Motion.Disabled = level.off
					return tk
				})
				ui.Show(show.Get, func() {
					nui.Carousel(th, index, []nui.CarouselItem{{ID: "one", Label: "One"}, {ID: "two", Label: "Two"}, {ID: "three", Label: "Three"}}, func() nui.CarouselOptions {
						return nui.CarouselOptions{Label: "Guide", Paused: paused, Active: nui.Set(active.Get()), Autoplay: time.Second, Wrap: true, OnChange: func(int) { calls++ }}
					}).Style(s.Width(300))
				})
			}, 500, 400, ui.TesterOptions{ReduceMotion: level.desktop})
			t.Cleanup(func() { clean(t, tt) })
			tt.MoveTo(ui.Point{X: 490, Y: 390})
			tt.Frame()
			tt.Advance(1200 * time.Millisecond)
			if level.name == "full" {
				if index.Peek() != 1 || calls != 1 {
					t.Fatal("autoplay", index.Peek(), calls)
				}
			} else if index.Peek() != 0 || calls != 0 {
				t.Fatal("reduced/off autoplay")
			}
			paused.Set(true)
			tt.Frame()
			at := index.Peek()
			tt.Advance(2 * time.Second)
			if index.Peek() != at || tt.FrameRequested() {
				t.Fatal("paused work")
			}
			paused.Set(false)
			active.Set(false)
			tt.Frame()
			tt.Advance(2 * time.Second)
			if index.Peek() != at || tt.FrameRequested() {
				t.Fatal("inactive work")
			}
			show.Set(false)
			tt.Frame()
			tt.Advance(2 * time.Second)
			if tt.FrameRequested() {
				t.Fatal("unmounted work")
			}
		})
	}
}

func TestMarqueeNativePauseOffsetAndLifecycle(t *testing.T) {
	offset := ui.NewSignal(float32(0))
	paused, active, disabled, show := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
	key := ui.NewSignal("a")
	repeat := ui.NewSignal(nui.Optional[int]{})
	builds := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Show(show.Get, func() {
			nui.Marquee(th, offset, func() nui.MarqueeOptions {
				return nui.MarqueeOptions{Label: "News", Paused: paused, Active: nui.Set(active.Get()), Disabled: disabled.Get(), ContentKey: key.Get(), Repeat: repeat.Get(), Overlay: nui.Set(false)}
			}, func() { builds++; ui.Text("Build passed").Style(s.NoWrap(true)) }).Style(s.Width(300))
		})
	}, 500, 160)
	t.Cleanup(func() { clean(t, tt) })
	tt.MoveTo(ui.Point{X: 490, Y: 150})
	tt.Frame()
	initial := slices.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if bytes.Equal(initial, tt.Image().Pix) || builds != 4 {
		t.Fatal("native travel or copy identity", builds)
	}
	paused.Set(true)
	tt.Frame()
	if offset.Peek() <= 0 {
		t.Fatal("pause did not publish phase", offset.Peek())
	}
	phase := offset.Peek()
	tt.Advance(time.Second)
	if offset.Peek() != phase || tt.FrameRequested() {
		t.Fatal("pause work")
	}
	offset.Set(-1000)
	tt.Frame()
	if offset.Peek() < 0 || offset.Peek() >= 364 {
		t.Fatal("phase normalization", offset.Peek())
	}
	active.Set(false)
	paused.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("inactive work")
	}
	key.Set("b")
	tt.Frame()
	if offset.Peek() != 0 || builds != 8 {
		t.Fatal("content reset", offset.Peek(), builds)
	}
	repeat.Set(nui.Set(0))
	tt.Frame()
	if tt.HasText("Build passed") || offset.Peek() != 0 {
		t.Fatal("zero repeat")
	}
	repeat.Set(nui.Set(2))
	active.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	disabled.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("disabled work")
	}
	disabled.Set(false)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	if offset.Peek() != 0 || tt.FrameRequested() {
		t.Fatal("reduced travel", offset.Peek())
	}
	show.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("unmounted work")
	}
}

func TestNativeAnimationDoesNotObserveAncestorDisabled(t *testing.T) {
	// Native animation/timer ownership is independent from input disabling.
	// Revisit docs/compatibility.md and docs/advanced.md if this changes.
	disabled := ui.NewSignal(false)
	fired := 0
	var x *ui.Animated
	tt := tester(t, func() {
		ui.Box().Disabled(disabled).Children(func() {
			x = ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: time.Second, Value: 100}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
			ui.Box().Label("Moving").Style(s.Width(20), s.Height(20), ui.LivePose(ui.AnimatedPose{X: x}))
			ui.Current().After(200*time.Millisecond, func() { fired++ })
		})
	}, 300, 100)
	t.Cleanup(func() { clean(t, tt) })
	disabled.Set(true)
	tt.Frame()
	before := x.Peek()
	tt.Advance(300 * time.Millisecond)
	if x.Peek() == before || fired != 1 {
		t.Fatal("native disable semantics changed; update docs/compatibility.md and docs/advanced.md", x.Peek(), fired)
	}
}

func TestCarouselNativeDirectionsDotsAndExternalAssignments(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, vertical := range []bool{false, true} {
			t.Run(fmt.Sprint(direction, vertical), func(t *testing.T) {
				index, paused := ui.NewSignal(0), ui.NewSignal(false)
				disabled := ui.NewSignal(false)
				calls := 0
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{DisableAnimations: true})
					ui.Box().Direction(direction).Disabled(disabled).Children(func() {
						orientation := nui.Horizontal
						if vertical {
							orientation = nui.Vertical
						}
						nui.Carousel(th, index, []nui.CarouselItem{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}}, nui.CarouselOptions{Label: "Tour", Dots: true, Arrows: nui.Set(true), Orientation: orientation, Wrap: true, Autoplay: time.Second, Paused: paused, OnChange: func(int) { calls++ }}).Style(s.Width(350))
					})
				}, 450, 350)
				t.Cleanup(func() { clean(t, tt) })
				if v, ok := tt.AccessByRole(ui.RoleGroup, "Tour"); !ok || v.Value != "1 of 3" || tt.HasText("1 of 3") {
					t.Fatal("accessible position", v)
				}
				click(t, tt, "Tour slides")
				r := bounds(t, tt, "Tour slides")
				tt.Drag(ui.Point{X: r.X + 250, Y: r.Y + 40}, ui.Point{X: r.X + 30, Y: r.Y + 40})
				if index.Peek() != 0 || calls != 0 {
					t.Fatal("removed dragging changed a page")
				}
				key := ui.KeyRight
				if vertical {
					key = ui.KeyDown
				} else if direction == ui.RightToLeft {
					key = ui.KeyLeft
				}
				tt.Key(0, key)
				if index.Peek() != 1 || calls != 1 || !paused.Peek() {
					t.Fatal("direction/stop interaction", index.Peek(), calls)
				}
				click(t, tt, "Go to slide 3")
				click(t, tt, "Go to slide 3")
				if index.Peek() != 2 || calls != 2 {
					t.Fatal("dot effective callback", calls)
				}
				index.Set(99)
				tt.Frame()
				if index.Peek() != 2 || calls != 2 {
					t.Fatal("silent clamp at unchanged projection", index.Peek(), calls)
				}
				index.Set(-1)
				tt.Frame()
				if index.Peek() != 0 || calls != 2 {
					t.Fatal("negative clamp", index.Peek())
				}
				disabled.Set(true)
				tt.Frame()
				r = bounds(t, tt, "Next Tour")
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				if index.Peek() != 0 || calls != 2 {
					t.Fatal("ancestor input disabling")
				}
			})
		}
	}
}

func TestCarouselNativeTransitionAndMotionChange(t *testing.T) {
	for _, level := range motionLevels {
		t.Run(level.name, func(t *testing.T) {
			index, off := ui.NewSignal(0), ui.NewSignal(level.off)
			draft := ui.NewSignal("")
			builds := 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
					tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
					tk.Motion.Disabled = off.Get()
					return tk
				})
				nui.Carousel(th, index, []nui.CarouselItem{{ID: "one", Label: "First", Build: func(nui.Theme) { ui.Box().Style(s.Width(80), s.Height(50), s.Background(s.RGB(220, 0, 0))) }}, {ID: "two", Label: "Second", Build: func(th nui.Theme) { builds++; nui.Input(th, draft, nui.InputOptions{Label: "Animated draft"}) }}}, nui.CarouselOptions{Label: "Motion", Arrows: nui.Set(true)}).Style(s.Width(320))
			}, 420, 300, ui.TesterOptions{ReduceMotion: level.desktop})
			t.Cleanup(func() { clean(t, tt) })
			tt.Advance(time.Second)
			index.Set(1)
			tt.Frame()
			first := bounds(t, tt, "Animated draft")
			tt.Advance(55 * time.Millisecond)
			mid := bounds(t, tt, "Animated draft")
			if level.name == "full" && first.X == mid.X {
				t.Fatal("Full page did not move", first, mid)
			}
			if (level.reduced() || level.off) && first != mid {
				t.Fatal("reduced page moved", first, mid)
			}
			click(t, tt, "Animated draft")
			tt.Type("saved")
			off.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			if builds != 1 || draft.Peek() != "saved" || !tt.Focused("Animated draft") {
				t.Fatal("motion change replaced editor")
			}
			// Leave the editor so its caret does not count as component animation work.
			click(t, tt, "Motion slides")
			tt.Advance(time.Second)
			idle(t, tt, time.Second, "settled Carousel")
		})
	}
}

func TestMarqueeNativeDirectionsVisibilityAndPaintOnly(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprint(vertical, reverse), func(t *testing.T) {
				paused := ui.NewSignal(false)
				offset := ui.NewSignal(float32(120))
				active := ui.NewSignal(true)
				key := ui.NewSignal("")
				off := ui.NewSignal(false)
				show := ui.NewSignal(true)
				builds := 0
				width := ui.NewSignal(float32(300))
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens { tk.Motion.Disabled = off.Get(); return tk })
					ui.Show(show.Get, func() {
						nui.Marquee(th, offset, func() nui.MarqueeOptions {
							return nui.MarqueeOptions{Label: "Travel", Vertical: vertical, Reverse: reverse, Height: 180, Speed: 70, Gap: 20, Paused: paused, Active: nui.Set(active.Get()), ContentKey: key.Get(), Overlay: nui.Set(false)}
						}, func() {
							builds++
							ui.Box().Label("Travel marker").Style(s.Width(28), s.Height(28), s.Background(s.RGB(255, 0, 255)))
						}).Style(s.Width(width))
					})
				}, 500, 400)
				t.Cleanup(func() { clean(t, tt) })
				tt.MoveTo(ui.Point{X: 490, Y: 390})
				tt.Frame()
				tt.Advance(100 * time.Millisecond)
				before := tt.Stats()
				pixels := slices.Clone(tt.Image().Pix)
				tt.Advance(300 * time.Millisecond)
				if bytes.Equal(pixels, tt.Image().Pix) || tt.Stats().Bindings != before.Bindings || builds != 4 {
					t.Fatal("paint-only movement", tt.Stats().Bindings-before.Bindings, builds)
				}
				paused.Set(true)
				tt.Frame()
				if offset.Peek() < 120 {
					t.Fatal("initial offset ignored", offset.Peek())
				}
				idle(t, tt, time.Second, "paused Marquee")
				// Orientation and configuration changes preserve copied content.
				tt.Resize(600, 450)
				tt.Frame()
				if builds != 4 {
					t.Fatal("resize remounted copies")
				}
				width.Set(0)
				paused.Set(false)
				tt.Frame()
				tt.Frame()
				tt.Advance(time.Second)
				idle(t, tt, time.Second, "zero-width Marquee")
				width.Set(300)
				tt.Frame()
				tt.Frame()
				off.Set(true)
				paused.Set(false)
				tt.Frame()
				if offset.Peek() != 0 {
					t.Fatal("Off phase")
				}
				tt.Advance(time.Second)
				idle(t, tt, time.Second, "Off Marquee")
				off.Set(false)
				tt.Frame()
				tt.Advance(time.Second)
				show.Set(false)
				tt.Frame()
				idle(t, tt, time.Second, "unmounted Marquee")
			})
		}
	}
}

func TestMotionNativeActivityWindowsVisibilityAndIsolation(t *testing.T) {
	a, b := ui.NewSignal(0), ui.NewSignal(0)
	paused := ui.NewSignal(false)
	offset := ui.NewSignal(float32(0))
	top := ui.NewSignal(float32(0))
	disabled := ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Column().Style(s.Width(350), s.MarginTop(top)).Children(func() {
			items := []nui.CarouselItem{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}}
			nui.Carousel(th, a, items, func() nui.CarouselOptions {
				return nui.CarouselOptions{Label: "First tour", Height: 80, Autoplay: time.Second, Wrap: true, Paused: paused, Disabled: disabled.Get()}
			})
			nui.Carousel(th, b, items, func() nui.CarouselOptions {
				return nui.CarouselOptions{Label: "Second tour", Height: 80, Autoplay: time.Second, Wrap: true, Disabled: disabled.Get()}
			})
			nui.Marquee(th, offset, func() nui.MarqueeOptions {
				return nui.MarqueeOptions{Label: "Window news", PauseOnHover: true, Disabled: disabled.Get(), Overlay: nui.Set(false)}
			}, func() { ui.Text("Window activity") })
		})
	}, 500, 500)
	t.Cleanup(func() { clean(t, tt) })
	tt.MoveTo(ui.Point{X: 490, Y: 490})
	tt.Frame()
	tt.Advance(1100 * time.Millisecond)
	if a.Peek() != 1 || b.Peek() != 1 {
		t.Fatal("initial autoplay", a.Peek(), b.Peek())
	}
	paused.Set(true)
	tt.Frame()
	tt.Advance(1100 * time.Millisecond)
	if a.Peek() != 1 || b.Peek() != 2 {
		t.Fatal("instance pause isolation", a.Peek(), b.Peek())
	}
	tt.SetWindowActive(false)
	tt.Advance(time.Second)
	phase := offset.Peek()
	ia, ib := a.Peek(), b.Peek()
	idle(t, tt, time.Second, "inactive window activity")
	if a.Peek() != ia || b.Peek() != ib || offset.Peek() != phase {
		t.Fatal("inactive state changed")
	}
	tt.SetWindowActive(true)
	tt.Frame()
	top.Set(700)
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	idle(t, tt, time.Second, "offscreen activity")
	top.Set(0)
	tt.Frame()
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Advance(time.Second)
	idle(t, tt, time.Second, "hidden window activity")
	tt.SetWindowHidden(false)
	tt.Frame()
	disabled.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	idle(t, tt, time.Second, "explicitly disabled activity")
	disabled.Set(false)
	tt.Frame()
	paused.Set(true)
	tt.Frame()
	if err := tt.Focus("Window news"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	phase = offset.Peek()
	tt.Advance(500 * time.Millisecond)
	if offset.Peek() != phase {
		t.Fatal("focus did not pause marquee")
	}
}

func TestDrawerNativeMotionAndRapidReopening(t *testing.T) {
	for _, level := range motionLevels {
		t.Run(level.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			draft := ui.NewSignal("durable")
			built, released := 0, 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
					tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
					tk.Motion.Disabled = level.off
					return tk
				})
				nui.Button(th, "Open native drawer", nui.ButtonOptions{}).OnClick(func() { open.Set(true) })
				nui.Drawer(th, open, nui.DrawerOptions{Title: "Native sheet", Extent: nui.Set(float32(240))}, func(th nui.Theme) {
					built++
					ui.OnCleanup(func() { released++ })
					nui.Input(th, draft, nui.InputOptions{Label: "Drawer field"})
				})
			}, 500, 400, ui.TesterOptions{ReduceMotion: level.desktop})
			t.Cleanup(func() { clean(t, tt) })
			click(t, tt, "Open native drawer")
			first := slices.Clone(tt.Image().Pix)
			tt.Advance(50 * time.Millisecond)
			if !level.off && bytes.Equal(first, tt.Image().Pix) {
				t.Fatal("drawer native entrance did not paint")
			}
			if level.reduced() || level.off {
				if r := bounds(t, tt, "Native sheet"); r.Y != 160 || r.H != 240 {
					t.Fatal("reduced geometry", r)
				}
			}
			tt.Advance(time.Second)
			click(t, tt, "Drawer field")
			tt.Key(0, ui.KeyEscape)
			if open.Peek() || released != 1 || !tt.Focused("Open native drawer") {
				t.Fatal("native closing lifetime/focus", released)
			}
			open.Set(true)
			tt.Frame()
			if built != 2 || draft.Peek() != "durable" {
				t.Fatal("reopen lifetime", built)
			}
			open.Set(false)
			tt.Frame()
			tt.Advance(time.Second)
			idle(t, tt, time.Second, "closed Drawer")
		})
	}
}

func TestCarouselNativeDotFeedback(t *testing.T) {
	for _, level := range motionLevels {
		t.Run(level.name, func(t *testing.T) {
			index := ui.NewSignal(0)
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
					tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
					tk.Motion.Disabled = level.off
					return tk
				})
				nui.Carousel(th, index, []nui.CarouselItem{{ID: "one", Label: "One"}, {ID: "two", Label: "Two"}}, nui.CarouselOptions{Label: "Dot tour", Dots: true}).Style(s.Width(300))
			}, 400, 300, ui.TesterOptions{ReduceMotion: level.desktop})
			t.Cleanup(func() { clean(t, tt) })
			tt.Advance(time.Second)
			r := bounds(t, tt, "Go to slide 2")
			at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			before := pixel(tt, at)
			index.Set(1)
			tt.Frame()
			first := pixel(tt, at)
			tt.Advance(55 * time.Millisecond)
			middle := pixel(tt, at)
			tt.Advance(time.Second)
			last := pixel(tt, at)
			if before == last {
				t.Fatal("dot selection not visible")
			}
			if level.off {
				if first != last || middle != last {
					t.Fatal("dot animated at Off")
				}
			} else if first == last || middle == first || middle == last {
				t.Fatal("native dot did not fade", first, middle, last)
			}
			idle(t, tt, time.Second, "settled dots")
		})
	}
}

// The animations of loading parts ask for frames while they play and stop
// with their component: turned off by their option, at Off, or unmounted.
// They go on at Reduced, as Nuxt's animate-spin and animate-pulse do, and
// out of view (docs/foundations.md, "When animations stop"): spinners and
// the Skeleton pulse are MyGo animated values, and Progress's painted
// indicator is in a Show here, whose content MyGo paints out of view too
// (TestMyGoPaintsDynamicContentOutOfView; TestAnimationsOutOfView has it
// stop outside one).
func TestAnimationLifecycle(t *testing.T) {
	for _, tc := range []struct {
		kind      string
		outOfView bool // whether it asks for frames out of view
	}{{"button", true}, {"skeleton", true}, {"progress", true}, {"empty", true}, {"input", true}} {
		t.Run(tc.kind, func(t *testing.T) {
			shown, below, enabled, off := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
			tt := tester(t, func() {
				theme := nui.App(func() nui.AppConfig { return nui.AppConfig{DisableAnimations: off.Get()} })
				ui.Column().Style(s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
					ui.Show(below.Get, func() { ui.Box().Style(s.Height(600), s.NoShrink(true)) })
					ui.Show(shown.Get, func() {
						switch tc.kind {
						case "button":
							nui.Button(theme, "Loading", func() nui.ButtonOptions { return nui.ButtonOptions{Loading: true, Animate: nui.Set(enabled.Get())} })
						case "skeleton":
							nui.Skeleton(theme, func() nui.SkeletonOptions { return nui.SkeletonOptions{Animate: nui.Set(enabled.Get())} })
						case "progress":
							nui.Progress(theme, 0, func() nui.ProgressOptions {
								return nui.ProgressOptions{Indeterminate: true, Animate: nui.Set(enabled.Get())}
							})
						case "empty":
							nui.Empty(theme, func() nui.EmptyOptions { return nui.EmptyOptions{Title: "Loading", Loading: enabled.Get()} })
						case "input":
							nui.Input(theme, ui.NewSignal(""), func() nui.InputOptions { return nui.InputOptions{Label: "Loading", Loading: enabled.Get()} })
						}
					})
				})
			}, 300, 120)
			// step tells an animation by the frames it asks for, or by those
			// painted once the change settled: a paced one, as Progress's
			// pulse at Reduced, asks for each as it comes, which
			// FrameRequested does not tell between them, and an animated
			// value out of view asks for frames MyGo does not paint.
			step := func(what string, want bool) {
				t.Helper()
				tt.Advance(300 * time.Millisecond)
				before := tt.Stats().Frames
				tt.Advance(300 * time.Millisecond)
				n := tt.Stats().Frames - before
				if animating := n > 0 || tt.FrameRequested(); animating != want {
					t.Fatalf("%s: %d frames in 300 ms, frame requested %v, want animating %v", what, n, tt.FrameRequested(), want)
				}
			}
			step("in view", true)
			below.Set(true)
			step("out of view", tc.outOfView)
			below.Set(false)
			step("back in view", true)
			enabled.Set(false)
			step("turned off", false)
			enabled.Set(true)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			step("at Reduced", true)
			off.Set(true)
			step("at Off", false)
			off.Set(false)
			tt.SetPreferences(ui.Preferences{})
			step("on again", true)
			shown.Set(false)
			step("unmounted", false)
			clean(t, tt)
		})
	}
}

// MyGo paints what a Show, a For or a DynamicOn holds while it is clipped
// out of view, though it paints nothing else there: a painted animation in
// one, as Progress's indeterminate indicator, goes on asking for frames. A
// MyGo that stops painting it fails this test: update docs/foundations.md
// ("When animations stop") and TestAnimationLifecycle's Progress case.
func TestMyGoPaintsDynamicContentOutOfView(t *testing.T) {
	for _, wrap := range []string{"plain", "Show", "For", "DynamicOn"} {
		below := ui.NewSignal(false)
		paints := 0
		tt := tester(t, func() {
			box := func() {
				ui.Box().Style(s.Width(100), s.Height(10)).Draw(func(p *ui.Painter, _ ui.Rect) { paints++; p.AnimationFrame() })
			}
			ui.Column().Style(s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
				ui.Show(below.Get, func() { ui.Box().Style(s.Height(600), s.NoShrink(true)) })
				switch wrap {
				case "plain":
					ui.Column().Children(box)
				case "Show":
					ui.Show(func() bool { return true }, box)
				case "For":
					ui.For(func() []int { return []int{1} }, func(i int) int { return i }, func(int) { box() })
				case "DynamicOn":
					ui.DynamicOn(func() int { return 1 }, func(int) { box() })
				}
			})
		}, 300, 120)
		tt.Advance(300 * time.Millisecond)
		below.Set(true)
		tt.Advance(300 * time.Millisecond)
		before := paints
		tt.Advance(300 * time.Millisecond)
		if painted := paints > before; painted != (wrap != "plain") || tt.FrameRequested() != painted {
			t.Fatalf("%s out of view: painted %v, frame requested %v: MyGo changed, see this test's comment", wrap, painted, tt.FrameRequested())
		}
	}
}
