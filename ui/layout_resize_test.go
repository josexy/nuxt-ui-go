package nui_test

import (
	"bytes"
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestSidebarNativeRailFeedbackAndAlignment(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			for _, side := range []nui.Side{nui.SideLeft, nui.SideRight} {
				for _, scale := range []float32{1, 2} {
					t.Run(fmt.Sprint(dark, rtl, side, scale), func(t *testing.T) {
						var th nui.Theme
						collapsed := ui.NewSignal(false)
						tt := tester(t, func() {
							mode := nui.LightMode
							if dark {
								mode = nui.DarkMode
							}
							th = nui.App(nui.AppConfig{Mode: mode})
							direction := ui.LeftToRight
							if rtl {
								direction = ui.RightToLeft
							}
							ui.Row().Direction(direction).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10)).Children(func() {
								nui.Sidebar(th, collapsed, nui.SidebarOptions{Title: "Files", Side: nui.Set(side), Width: nui.Set(float32(200)), Resizable: true}, nil)
							})
						}, 500, 200)
						t.Cleanup(func() { clean(t, tt) })
						tt.SetScale(scale)
						r := bounds(t, tt, "Resize sidebar")
						count := func(c color.RGBA) int {
							n := 0
							im := tt.Image()
							for x := int(r.X * scale); x < int((r.X+r.W)*scale); x++ {
								if near(im.RGBAAt(x, int(150*scale)), c, 1) {
									n++
								}
							}
							return n
						}
						tk := th.Peek()
						if got := count(rgba(tk.Border)); got != int(scale) {
							t.Fatal("idle border width", got, scale)
						}
						tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: 150})
						tt.Advance(300 * time.Millisecond)
						if got := count(rgba(tk.Primary)); got != int(scale) || count(rgba(tk.Border)) != 0 {
							t.Fatal("highlight must cover the single border", got, scale)
						}
						tt.MoveTo(ui.Point{X: 490, Y: 190})
						tt.Advance(300 * time.Millisecond)
						if count(rgba(tk.Primary)) != 0 || count(rgba(tk.Border)) != int(scale) {
							t.Fatal("hover did not clear")
						}
					})
				}
			}
		}
	}
}

func TestSplitterNativePointerFeedbackClearsAfterRelease(t *testing.T) {
	value := ui.NewSignal(float32(120))
	var th nui.Theme
	tt := tester(t, func() {
		th = nui.App(nui.AppConfig{})
		nui.Splitter(th, value, nui.SplitterOptions{Label: "Divider", Max: nui.Set(float32(180))}, nil, nil).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 320, 120)
	t.Cleanup(func() { clean(t, tt) })
	highlight := func() bool {
		r := bounds(t, tt, "Divider")
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if near(tt.Image().RGBAAt(x, 60), rgba(th.Peek().Primary), 2) {
				return true
			}
		}
		return false
	}
	if highlight() {
		t.Fatal("idle highlight")
	}
	r := bounds(t, tt, "Divider")
	at := ui.Point{X: r.X + r.W/2, Y: 60}
	tt.MoveTo(at)
	if !highlight() {
		t.Fatal("hover feedback")
	}
	tt.PressButton(at, 0, 1)
	outside := ui.Point{X: at.X + 100, Y: 60}
	tt.MoveTo(outside)
	if !highlight() || value.Peek() != 180 {
		t.Fatal("captured drag feedback")
	}
	tt.ReleaseButton(outside, 0)
	if highlight() {
		t.Fatal("released outside highlight")
	}
	tt.Key(0, ui.KeyLeft)
	if value.Peek() != 170 {
		t.Fatal("keyboard after drag")
	}
}

func TestSplitterNativeCaptureKeysConstraintsAndIdentity(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			value := ui.NewSignal(float32(120))
			vertical, disabled := ui.NewSignal(false), ui.NewSignal(false)
			step := ui.NewSignal(nui.Optional[float32]{})
			draft := ui.NewSignal("")
			calls, builds := 0, 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				direction := ui.LeftToRight
				if rtl {
					direction = ui.RightToLeft
				}
				ui.Column().Direction(direction).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					nui.Splitter(th, value, func() nui.SplitterOptions {
						return nui.SplitterOptions{Label: "Panels", Orientation: orientation(vertical.Get()), Disabled: disabled.Get(), Max: nui.Set(float32(220)), KeyboardResizeBy: step.Get(), OnChange: func(float32) { calls++ }}
					}, func() { builds++; nui.Input(th, draft, nui.InputOptions{Label: "Pane draft"}) }, func() { builds++; ui.Text("Second pane") }).Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			}, 500, 360)
			t.Cleanup(func() { clean(t, tt) })
			click(t, tt, "Pane draft")
			tt.Type("kept")
			vertical.Set(true)
			tt.Frame()
			if builds != 2 || !tt.Focused("Pane draft") {
				t.Fatal("orientation remounted panes")
			}
			click(t, tt, "Panels")
			tt.Key(0, ui.KeyDown)
			if value.Peek() != 130 || calls != 1 {
				t.Fatal("vertical keyboard", value.Peek(), calls)
			}
			step.Set(nui.Set(float32(0)))
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			if calls != 1 {
				t.Fatal("zero arrow step")
			}
			tt.Key(0, ui.KeyEnd)
			if value.Peek() != 220 || calls != 2 {
				t.Fatal("End bounds", value.Peek(), calls)
			}
			value.Set(120)
			vertical.Set(false)
			step.Set(nui.Optional[float32]{})
			tt.Frame()
			r := bounds(t, tt, "Panels")
			delta := float32(50)
			if rtl {
				delta = -delta
			}
			tt.Drag(ui.Point{X: r.X + r.W/2, Y: r.Y + 60}, ui.Point{X: r.X + r.W/2 + delta, Y: r.Y + 60})
			if value.Peek() != 170 || calls != 3 || !tt.Focused("Panels") {
				t.Fatal("captured drag", value.Peek(), calls)
			}
			disabled.Set(true)
			tt.Frame()
			tt.Key(0, ui.KeyHome)
			if calls != 3 {
				t.Fatal("disabled resize")
			}
			value.Set(900)
			tt.Frame()
			if value.Peek() != 220 || calls != 3 {
				t.Fatal("silent clamp", value.Peek(), calls)
			}
			tt.Resize(70, 120)
			tt.Frame()
			if value.Peek() != 220 || draft.Peek() != "kept" {
				t.Fatal("small window rewrote model")
			}
		})
	}
}

func TestSidebarNativeResizeCollapseAndState(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, side := range []nui.Side{nui.SideLeft, nui.SideRight} {
			t.Run(fmt.Sprint(rtl, side), func(t *testing.T) {
				state := nui.NewSidebarState()
				collapsed, show, disabled := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
				draft := ui.NewSignal("")
				resizes, collapses, builds := 0, 0, 0
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{DisableAnimations: true})
					direction := ui.LeftToRight
					if rtl {
						direction = ui.RightToLeft
					}
					ui.Row().Direction(direction).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						if side == nui.SideRight {
							ui.Box().Style(s.Grow(1))
						}
						ui.Show(show.Get, func() {
							nui.Sidebar(th, collapsed, func() nui.SidebarOptions {
								return nui.SidebarOptions{Title: "Files", State: state, Width: nui.Set(float32(220)), MaxWidth: nui.Set(float32(360)), Side: nui.Set(side), Resizable: true, Disabled: disabled.Get(), OnResize: func(float32) { resizes++ }, OnCollapsedChange: func(bool) { collapses++ }}
							}, func(th nui.Theme, compact func() bool) {
								builds++
								nui.Input(th, draft, nui.InputOptions{Label: "Sidebar draft"})
							})
						})
					})
				}, 800, 500)
				t.Cleanup(func() { clean(t, tt) })
				click(t, tt, "Sidebar draft")
				tt.Type("kept")
				right := (side == nui.SideRight) != rtl
				grow := ui.KeyRight
				delta := float32(1)
				if right {
					grow = ui.KeyLeft
					delta = -1
				}
				click(t, tt, "Resize sidebar")
				tt.Key(0, grow)
				if state.Width.Peek().Value != 230 || resizes != 1 {
					t.Fatal("key resize", state.Width.Peek(), resizes)
				}
				click(t, tt, "Toggle sidebar")
				if !collapsed.Peek() || bounds(t, tt, "Files").W != 64 {
					t.Fatal("collapse")
				}
				click(t, tt, "Toggle sidebar")
				if collapsed.Peek() || bounds(t, tt, "Files").W != 230 || builds != 1 || collapses != 2 {
					t.Fatal("expanded identity", builds)
				}
				r := bounds(t, tt, "Resize sidebar")
				a := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				tt.PressButton(a, 0, 1)
				tt.MoveTo(ui.Point{X: a.X + 40*delta, Y: a.Y})
				if bounds(t, tt, "Files").W != 270 {
					t.Fatal("immediate resize")
				}
				tt.ReleaseButton(ui.Point{X: a.X + 40*delta, Y: a.Y}, 0)
				tt.Key(0, ui.KeyEnd)
				if state.Width.Peek().Value != 360 {
					t.Fatal("maximum")
				}
				before := resizes
				tt.Key(0, grow)
				if resizes != before {
					t.Fatal("unchanged callback")
				}
				tt.Key(0, ui.KeyHome)
				if !collapsed.Peek() || state.Width.Peek().Value != 360 {
					t.Fatal("remembered collapse width")
				}
				tt.Key(0, ui.KeyEnter)
				if collapsed.Peek() {
					t.Fatal("restore")
				}
				show.Set(false)
				tt.Frame()
				show.Set(true)
				tt.Frame()
				if bounds(t, tt, "Files").W != 360 || draft.Peek() != "kept" {
					t.Fatal("application persistence")
				}
				disabled.Set(true)
				tt.Frame()
				click(t, tt, "Toggle sidebar")
				if collapsed.Peek() {
					t.Fatal("disabled collapse")
				}
			})
		}
	}
}

func TestSidebarNativeSlideoverCallbacksAndFocus(t *testing.T) {
	for _, side := range []nui.Side{nui.SideLeft, nui.SideRight} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			state := nui.NewSidebarState()
			collapsed := ui.NewSignal(true)
			draft, route := ui.NewSignal("draft"), ui.NewSignal("home")
			var changes []bool
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					nui.Sidebar(th, collapsed, func() nui.SidebarOptions {
						return nui.SidebarOptions{Title: "Files", State: state, Side: nui.Set(side), Breakpoint: nui.Set(float32(700)), NavigationKey: route.Get(), OnOpenChange: func(open bool) { changes = append(changes, open) }, FooterContent: func(th nui.Theme, scope nui.SidebarScope) {
							nui.Button(th, "Close from footer", nui.ButtonOptions{}).OnClick(func() { scope.SetOpen(false) })
						}}
					}, func(th nui.Theme, compact func() bool) {
						ui.Show(func() bool { return !compact() }, func() {
							nui.Input(th, draft, nui.InputOptions{Label: "Mobile draft"})
							nui.Button(th, "Navigate", nui.ButtonOptions{}).OnClick(func() { route.Set("members") })
						})
					})
					nui.Button(th, "Outside sidebar", nui.ButtonOptions{})
				})
			}, 600, 600)
			t.Cleanup(func() { clean(t, tt) })
			check := func(open bool) {
				t.Helper()
				if state.Open.Peek() != open || !slices.Equal(changes, []bool{open}) {
					t.Fatalf("open = %v, changes = %v, want one change to %v", state.Open.Peek(), changes, open)
				}
				changes = nil
			}
			open := func() {
				t.Helper()
				click(t, tt, "Toggle sidebar")
				check(true)
			}
			toggleAfterClose := func() []byte {
				t.Helper()
				check(false)
				if !tt.Focused("Toggle sidebar") {
					t.Fatal("close lost toggle focus")
				}
				tt.MoveTo(ui.Point{X: 580, Y: 580})
				tt.Advance(time.Second)
				return tt.Image().Pix
			}
			open()
			at := float32(0)
			if side == nui.SideRight {
				at = 600 - 256
			}
			if r := accessByRole(t, tt, ui.RoleDialog, "Files").Bounds; r != (ui.Rect{X: at, W: 256, H: 600}) {
				t.Fatal("slideover bounds", r)
			}
			click(t, tt, "Mobile draft")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("kept")
			click(t, tt, "Navigate")
			pointer := toggleAfterClose()
			open()
			tt.Key(0, ui.KeyEscape)
			if bytes.Equal(pointer, toggleAfterClose()) {
				t.Fatal("Escape did not reveal the toggle focus ring")
			}
			open()
			click(t, tt, "Close from footer")
			if !bytes.Equal(pointer, toggleAfterClose()) {
				t.Fatal("pointer dismissal kept the keyboard focus ring")
			}
			open()
			tt.Resize(900, 600)
			tt.Frame()
			tt.Advance(time.Second)
			check(false)
			if !tt.Focused("Toggle sidebar") || !collapsed.Peek() || draft.Peek() != "kept" {
				t.Fatal("breakpoint")
			}
			click(t, tt, "Outside sidebar")
			if !tt.Focused("Outside sidebar") {
				t.Fatal("modal scope leaked")
			}
		})
	}
}

func TestSidebarNativeZeroWidthExternalFocusAndLiveHeader(t *testing.T) {
	state := nui.NewSidebarState()
	collapsed := ui.NewSignal(false)
	draft := ui.NewSignal("")
	custom, toggle := ui.NewSignal(true), ui.NewSignal(true)
	builds := 0
	var opener ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Button(th, "External opener", nui.ButtonOptions{}).Ref(&opener).OnClick(func() { state.Open.Set(true) })
		ui.Row().Style(s.Height(350)).Children(func() {
			nui.Sidebar(th, collapsed, func() nui.SidebarOptions {
				var header func(nui.Theme, nui.SidebarScope)
				if custom.Get() {
					header = func(th nui.Theme, scope nui.SidebarScope) {
						builds++
						nui.Input(th, draft, nui.InputOptions{Label: "Header search"})
					}
				}
				return nui.SidebarOptions{Title: "Scope sidebar", State: state, CollapsedWidth: nui.Set(float32(0)), Resizable: true, Toggle: nui.Set(toggle.Get()), Breakpoint: nui.Set(float32(400)), HeaderContent: header, ReturnFocus: &opener}
			}, nil)
		})
	}, 800, 500)
	t.Cleanup(func() { clean(t, tt) })
	click(t, tt, "Header search")
	tt.Type("retained")
	state.Width.Set(nui.Set(float32(320)))
	tt.SetDark(true)
	if builds != 1 || !tt.Focused("Header search") {
		t.Fatal("header identity")
	}
	collapsed.Set(true)
	tt.Frame()
	tt.Frame()
	if r := bounds(t, tt, "Scope sidebar"); r.W != 0 || tt.HasText("Header search") || !tt.Focused("External opener") {
		t.Fatal("zero-width focus", r)
	}
	collapsed.Set(false)
	tt.Frame()
	if draft.Peek() != "retained" || builds != 2 {
		t.Fatal("zero-width remount")
	}
	toggle.Set(false)
	tt.Resize(350, 500)
	click(t, tt, "External opener")
	click(t, tt, "Header search")
	tt.Key(0, ui.KeyEscape)
	if state.Open.Peek() || !tt.Focused("External opener") || !opener.FocusVisible() {
		t.Fatal("external focus restore")
	}
}

func TestSidebarNativeWidthMotionAndDragInterruption(t *testing.T) {
	for _, level := range motionLevels {
		t.Run(level.name, func(t *testing.T) {
			state := nui.NewSidebarState()
			collapsed := ui.NewSignal(false)
			draft := ui.NewSignal("")
			off := ui.NewSignal(level.off)
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
					tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
					tk.Motion.Disabled = off.Get()
					return tk
				})
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					nui.Sidebar(th, collapsed, nui.SidebarOptions{State: state, Title: "Motion sidebar", Resizable: true}, func(th nui.Theme, _ func() bool) { nui.Input(th, draft, nui.InputOptions{Label: "Kept sidebar draft"}) })
					ui.Column().Label("Main content").Style(s.Grow(1))
				})
			}, 700, 400, ui.TesterOptions{ReduceMotion: level.desktop})
			t.Cleanup(func() { clean(t, tt) })
			click(t, tt, "Kept sidebar draft")
			tt.Type("kept")
			collapsed.Set(true)
			tt.Frame()
			first := bounds(t, tt, "Motion sidebar")
			tt.Advance(60 * time.Millisecond)
			mid := bounds(t, tt, "Motion sidebar")
			if level.name == "full" {
				if !(64 < mid.W && mid.W < 256) || first.W == mid.W {
					t.Fatal("Full width motion", first, mid)
				}
			} else if mid.W != 64 || first.W != 64 {
				t.Fatal("reduced width", first, mid)
			}
			off.Set(true)
			tt.Frame()
			if bounds(t, tt, "Motion sidebar").W != 64 || draft.Peek() != "kept" || !tt.Focused("Kept sidebar draft") {
				t.Fatal("mid-motion Off discarded state")
			}
			collapsed.Set(false)
			tt.Frame()
			r := bounds(t, tt, "Resize sidebar")
			at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			tt.PressButton(at, 0, 1)
			tt.MoveTo(ui.Point{X: at.X + 40, Y: at.Y})
			if bounds(t, tt, "Motion sidebar").W != 296 {
				t.Fatal("immediate pointer width")
			}
			tt.ReleaseButton(ui.Point{X: at.X + 40, Y: at.Y}, 0)
			tt.Advance(time.Second)
			idle(t, tt, time.Second, "settled sidebar resize")
		})
	}
}

func TestSplitterPercentLiveSlotsAndDisabledCapture(t *testing.T) {
	value := ui.NewSignal(float32(50))
	locked, parent := ui.NewSignal(false), ui.NewSignal(false)
	draft := ui.NewSignal("")
	calls := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Box().Disabled(parent).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			nui.Splitter(th, value, func() nui.SplitterOptions {
				return nui.SplitterOptions{Label: "Percent divider", Percent: true, Min: nui.Set(float32(30)), Max: nui.Set(float32(70)), Disabled: locked.Get(), KeyboardResizeBy: nui.Set(float32(5)), OnChange: func(float32) { calls++ }}
			}, func() { nui.Input(th, draft, nui.InputOptions{Label: "Unlocked pane"}) }, nil).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, 500, 200)
	t.Cleanup(func() { clean(t, tt) })
	click(t, tt, "Percent divider")
	tt.Key(0, ui.KeyRight)
	if value.Peek() != 55 || calls != 1 {
		t.Fatal("percent step", value.Peek(), calls)
	}
	r := bounds(t, tt, "Percent divider")
	a := ui.Point{X: r.X + r.W/2, Y: r.Y + 60}
	tt.PressButton(a, 0, 1)
	locked.Set(true)
	tt.Frame()
	tt.MoveTo(ui.Point{X: a.X + 80, Y: a.Y})
	tt.ReleaseButton(ui.Point{X: a.X + 80, Y: a.Y}, 0)
	if calls != 1 || value.Peek() != 55 {
		t.Fatal("disabled during capture")
	}
	click(t, tt, "Unlocked pane")
	tt.Type("available")
	if draft.Peek() != "available" {
		t.Fatal("divider disabled pane")
	}
	locked.Set(false)
	parent.Set(true)
	tt.Frame()
	tt.Type("blocked")
	if draft.Peek() != "available" {
		t.Fatal("ancestor disabled pane")
	}
}
