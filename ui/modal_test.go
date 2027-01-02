package nui_test

import (
	"bytes"
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestModalBindingsRefusalAndFocusReturn(t *testing.T) {
	open, draft, allow := ui.NewSignal(false), ui.NewSignal("Original"), ui.NewSignal(false)
	width, title := ui.NewSignal(float32(360)), ui.NewSignal("Edit")
	custom := ui.NewSignal(false)
	var target ui.Element
	builds, closed, prevented := 0, 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Button(th, "Open dialog", nui.ButtonOptions{}).OnClick(func() { open.Set(true) })
		target = nui.Button(th, "Return here", nui.ButtonOptions{})
		nui.Modal(th, open, func() nui.ModalOptions {
			o := nui.ModalOptions{Title: title.Get(), Width: nui.Set(width.Get()), Dismissible: nui.Set(allow.Get()), OnClose: func() { closed++ }, OnClosePrevent: func() { prevented++ }}
			if custom.Get() {
				o.ReturnFocus = &target
			}
			return o
		}, func(inner nui.Theme) {
			builds++
			nui.Input(inner, draft, nui.InputOptions{Label: "Dialog draft"}).Style(s.Width(s.Fill))
		})
	}, 600, 450)
	click(t, tt, "Open dialog")
	click(t, tt, "Dialog draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	width.Set(440)
	title.Set("Changed")
	tt.SetDark(true)
	tt.Frame()
	if builds != 1 || !tt.Focused("Dialog draft") {
		t.Fatal("presentation replaced live content")
	}
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || prevented != 1 || closed != 0 || builds != 1 || !tt.Focused("Dialog draft") {
		t.Fatal("refused dismissal changed mounted state")
	}
	tt.Type("Replacement")
	if draft.Peek() != "Replacement" {
		t.Fatal("refusal or style lost editor selection")
	}
	allow.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || closed != 1 || !tt.Focused("Open dialog") {
		t.Fatal("native dismissal/focus/count")
	}
	custom.Set(true)
	click(t, tt, "Open dialog")
	click(t, tt, "Close Changed")
	tt.Advance(16 * time.Millisecond)
	if closed != 2 || !tt.Focused("Return here") || ui.Untrack(target.FocusVisible) {
		t.Fatal("configured return target lost to native restoration")
	}
	click(t, tt, "Open dialog")
	click(t, tt, "Dialog draft")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(16 * time.Millisecond)
	if closed != 3 || !tt.Focused("Return here") || !ui.Untrack(target.FocusVisible) {
		t.Fatal("keyboard dismissal did not reveal the configured return target")
	}
	open.Set(true)
	tt.Frame()
	open.Set(false)
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	if closed != 3 || !tt.Focused("Return here") {
		t.Fatal("application closing notified or lost return target")
	}
	clean(t, tt)
}

func TestEscapeFromNativeOverlayContent(t *testing.T) {
	for _, popup := range []bool{false, true} {
		t.Run(fmt.Sprint(popup), func(t *testing.T) {
			var anchor ui.Element
			open, allow := ui.NewSignal(false), ui.NewSignal(false)
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				anchor = nui.Button(th, "Open", nui.ButtonOptions{}).OnClick(func() { open.Set(true) })
				content := func() { ui.Button("Native child") }
				if popup {
					nui.Popover(th, anchor, open, func() nui.PopoverOptions {
						return nui.PopoverOptions{Dismissible: nui.Set(allow.Get())}
					}, content)
				} else {
					nui.Modal(th, open, func() nui.ModalOptions {
						return nui.ModalOptions{Dismissible: nui.Set(allow.Get()), CloseButton: nui.Set(false)}
					}, func(nui.Theme) { content() })
				}
			}, 600, 440)
			click(t, tt, "Open")
			click(t, tt, "Native child")
			tt.Key(0, ui.KeyEscape)
			if !open.Peek() || !tt.Focused("Native child") {
				t.Fatal("refused Escape took focus from the child")
			}
			allow.Set(true)
			tt.Frame()
			tt.Key(0, ui.KeyEscape)
			if open.Peek() || !ui.Untrack(anchor.FocusVisible) {
				t.Fatal("Escape did not restore visible keyboard focus to the opener")
			}
			clean(t, tt)
		})
	}
}

func TestModalNestedIMEAndIndependentScopes(t *testing.T) {
	outer, inner, draft := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("")
	closes := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Button(th, "Open outer", nui.ButtonOptions{}).OnClick(func() { outer.Set(true) })
		nui.FormField(th, nui.FormFieldOptions{Label: "Outside field", Error: "Outside error"}, func(scoped nui.Theme) {
			nui.Modal(scoped, outer, nui.ModalOptions{Title: "Outer", OnClose: func() { closes++ }}, func(th nui.Theme) {
				nui.Button(th, "Open inner", nui.ButtonOptions{}).OnClick(func() { inner.Set(true) })
				nui.Modal(th, inner, nui.ModalOptions{Title: "Inner"}, func(th nui.Theme) { nui.Input(th, draft, nui.InputOptions{Label: "Inner draft"}) })
			})
		})
	}, 600, 450)
	click(t, tt, "Open outer")
	click(t, tt, "Open inner")
	click(t, tt, "Inner draft")
	a, _ := tt.AccessByRole(ui.RoleTextField, "Inner draft")
	if a.Invalid {
		t.Fatal("dialog inherited an unrelated field's validation")
	}
	tt.Compose("中", 1)
	tt.Key(0, ui.KeyEscape)
	if !outer.Peek() || !inner.Peek() {
		t.Fatal("composition Escape dismissed a dialog")
	}
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	if inner.Peek() || !outer.Peek() || !tt.Focused("Open inner") {
		t.Fatal("nested dismissal/focus")
	}
	tt.Key(0, ui.KeyEscape)
	if outer.Peek() || closes != 1 || !tt.Focused("Open outer") {
		t.Fatal("outer dismissal/focus")
	}
	clean(t, tt)
}

func TestModalMotionReopenAndUnmount(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, level := range motionLevels {
			t.Run(fmt.Sprintf("%v/%s", dark, level.name), func(t *testing.T) {
				open, shown, off := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
				draft := ui.NewSignal("Persistent")
				builds, actions := 0, 0
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
						tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
						tk.Motion.Disabled = tk.Motion.Disabled || level.off
						tk.Motion.Disabled = tk.Motion.Disabled || off.Get()
						return tk
					})
					nui.Button(th, "Open", nui.ButtonOptions{}).OnClick(func() { open.Set(true) })
					ui.Show(shown, func() {
						nui.Modal(th, open, nui.ModalOptions{Title: "Panel"}, func(th nui.Theme) {
							builds++
							nui.Input(th, draft, nui.InputOptions{Label: "Draft"})
							nui.Button(th, "Action", nui.ButtonOptions{}).OnClick(func() { actions++ })
						})
					})
				}, 600, 450, ui.TesterOptions{ReduceMotion: level.desktop})
				tt.SetDark(dark)
				click(t, tt, "Open")
				first := slices.Clone(tt.Image().Pix)
				before, _ := tt.AccessByRole(ui.RoleDialog, "Panel")
				tt.Advance(30 * time.Millisecond)
				after, _ := tt.AccessByRole(ui.RoleDialog, "Panel")
				if level.name == "full" && bytes.Equal(first, tt.Image().Pix) {
					t.Fatal("Full dialog did not animate")
				}
				if level.reduced() || level.off {
					if before.Bounds != after.Bounds {
						t.Fatal("reduced/off dialog moved")
					}
				}
				tt.Advance(time.Second)
				click(t, tt, "Draft")
				tt.Key(ui.Ctrl, ui.KeyA)
				off.Set(true)
				tt.Frame()
				tt.Type("Kept")
				if draft.Peek() != "Kept" || builds != 1 {
					t.Fatal("motion switch rebuilt editor")
				}
				off.Set(false)
				tt.Frame()
				click(t, tt, "Close Panel")
				if _, ok := tt.AccessByRole(ui.RoleDialog, "Panel"); ok {
					t.Fatal("departing dialog exposed accessibility")
				}
				open.Set(true)
				tt.Frame()
				tt.Advance(time.Second)
				click(t, tt, "Action")
				if builds != 2 || actions != 1 || draft.Peek() != "Kept" {
					t.Fatal("reopen duplicated interaction or lost app data")
				}
				shown.Set(false)
				tt.Frame()
				tt.Advance(time.Second)
				if !tt.Focused("Open") {
					t.Fatal("unmount kept modal focus")
				}
				idle(t, tt, time.Second, "closed overlay")
				clean(t, tt)
			})
		}
	}
}

func TestDialogDisablingMotionWhileOpenRemovesExitPaint(t *testing.T) {
	for _, sheet := range []bool{false, true} {
		for _, transition := range []bool{false, true} {
			t.Run(fmt.Sprintf("sheet=%v/transition=%v", sheet, transition), func(t *testing.T) {
				open, stop := ui.NewSignal(false), ui.NewSignal(false)
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
						if !transition {
							tk.Motion.Disabled = stop.Get()
						}
						return tk
					})
					animate := func() nui.Optional[bool] { return nui.Set(!transition || !stop.Get()) }
					if sheet {
						nui.Slideover(th, open, func() nui.SlideoverOptions {
							return nui.SlideoverOptions{Title: "Motion switch", Transition: animate(), Extent: nui.Set(float32(180))}
						}, nil)
					} else {
						nui.Modal(th, open, func() nui.ModalOptions {
							return nui.ModalOptions{Title: "Motion switch", Transition: animate()}
						}, nil)
					}
				}, 600, 450)
				background := tt.Image().RGBAAt(10, 10)
				open.Set(true)
				tt.Frame()
				tt.Advance(time.Second)
				stop.Set(true)
				tt.Frame()
				open.Set(false)
				tt.Frame()
				if got := tt.Image().RGBAAt(10, 10); got != background {
					t.Fatalf("disabled exit kept backdrop paint: got %v, want %v", got, background)
				}
				idle(t, tt, time.Second, "motion disabled before close")
				clean(t, tt)
			})
		}
	}
}

func TestSlideoverSidesGeometryAndLiveContent(t *testing.T) {
	for _, side := range []nui.Side{nui.SideLeft, nui.SideRight, nui.SideTop, nui.SideBottom} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			open := ui.NewSignal(false)
			extent := ui.NewSignal(float32(220))
			inset := ui.NewSignal(false)
			draft := ui.NewSignal("Draft")
			built := 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				nui.Button(th, "Open sheet", nui.ButtonOptions{}).OnClick(func() { open.Set(true) })
				nui.Slideover(th, open, func() nui.SlideoverOptions {
					return nui.SlideoverOptions{Title: "Sheet", Side: side, Extent: nui.Set(extent.Get()), Inset: inset.Get()}
				}, func(th nui.Theme) {
					built++
					nui.Input(th, draft, nui.InputOptions{Label: "Sheet draft"}).Style(s.Width(s.Fill))
					for i := range 15 {
						nui.Button(th, fmt.Sprintf("Row %02d", i), nui.ButtonOptions{})
					}
				})
			}, 600, 450)
			click(t, tt, "Open sheet")
			a, _ := tt.AccessByRole(ui.RoleDialog, "Sheet")
			switch side {
			case nui.SideLeft:
				if a.Bounds.X != 0 || a.Bounds.W != 220 {
					t.Fatal(a.Bounds)
				}
			case nui.SideRight:
				if a.Bounds.X != 380 || a.Bounds.W != 220 {
					t.Fatal(a.Bounds)
				}
			case nui.SideTop:
				if a.Bounds.Y != 0 || a.Bounds.H != 220 {
					t.Fatal(a.Bounds)
				}
			case nui.SideBottom:
				if a.Bounds.Y != 230 || a.Bounds.H != 220 {
					t.Fatal(a.Bounds)
				}
			}
			click(t, tt, "Sheet draft")
			tt.Key(ui.Ctrl, ui.KeyA)
			extent.Set(280)
			inset.Set(true)
			tt.SetDark(true)
			tt.Frame()
			tt.Type("Kept")
			if built != 1 || draft.Peek() != "Kept" {
				t.Fatal("sheet resizing replaced editor")
			}
			tt.Key(0, ui.KeyEscape)
			if open.Peek() || !tt.Focused("Open sheet") {
				t.Fatal("sheet dismissal")
			}
			clean(t, tt)
		})
	}
}

func TestTooltipAtPointerKeepsItsOpeningPosition(t *testing.T) {
	var anchor ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Style(s.Padding(80, 20)).Children(func() {
			anchor = nui.Button(th, "Wide row", nui.ButtonOptions{}).Style(s.Width(s.Fill))
			anchor.TooltipAtPointer(s.Horizontal)
			nui.Tooltip(th, anchor, "Preview", nui.TooltipOptions{})
		})
	}, 480, 260)
	defer clean(t, tt)
	row := anchor.Bounds()
	check := func(x float32) {
		t.Helper()
		tt.Advance(time.Second)
		r := bounds(t, tt, "Preview")
		if math.Abs(float64(r.Center().X-x)) > .5 || r.Y+r.H > row.Y {
			t.Fatalf("expected help above the row at x=%g, got %+v", x, r)
		}
	}
	left, right := row.Center(), row.Center()
	left.X -= 100
	right.X += 100
	tt.MoveTo(left)
	check(left.X)
	tt.MoveTo(right)
	check(left.X)
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	tt.MoveTo(right)
	check(right.X)
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyTab)
	check(row.Center().X)
	if !anchor.Focused() || !anchor.FocusVisible() {
		t.Fatal("keyboard help lost the anchor focus or ring")
	}
}

func TestTooltipNativeTimingDisabledAndMotion(t *testing.T) {
	for _, level := range motionLevels {
		t.Run(level.name, func(t *testing.T) {
			disabled, text := ui.NewSignal(false), ui.NewSignal("Native help")
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
					tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
					tk.Motion.Disabled = tk.Motion.Disabled || level.off
					return tk
				})
				anchor := nui.Button(th, "Help anchor", nui.ButtonOptions{})
				nui.Tooltip(th, anchor, text, func() nui.TooltipOptions {
					return nui.TooltipOptions{Disabled: disabled.Get(), Kbds: []string{"Ctrl", "K"}}
				})
			}, 500, 300, ui.TesterOptions{ReduceMotion: level.desktop})
			r := bounds(t, tt, "Help anchor")
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Advance(time.Second)
			if !tt.HasText("Native help") {
				t.Fatal("native hover did not show tooltip")
			}
			text.Set("Updated help")
			tt.Frame()
			if !tt.HasText("Updated help") {
				t.Fatal("tooltip text did not bind")
			}
			disabled.Set(true)
			tt.Frame()
			if tt.HasText("Updated help") {
				t.Fatal("explicit disabling left tooltip visible")
			}
			disabled.Set(false)
			tt.MoveTo(ui.Point{X: 450, Y: 260})
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyTab)
			tt.Advance(time.Second)
			if !tt.HasText("Updated help") {
				t.Fatal("native keyboard focus did not show help")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if tt.HasText("Updated help") {
				t.Fatal("Escape did not suppress tooltip")
			}
			idle(t, tt, time.Second, "closed overlay")
			clean(t, tt)
		})
	}
}

func TestModalHeaderFullscreenAndBodyScroll(t *testing.T) {
	open, title, fullscreen := ui.NewSignal(true), ui.NewSignal("Scrollable"), ui.NewSignal(false)
	draft := ui.NewSignal("Draft")
	built := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Modal(th, open, func() nui.ModalOptions {
			return nui.ModalOptions{Title: title.Get(), CloseButton: nui.Set(false), Fullscreen: fullscreen.Get(), MaxHeight: nui.Set(float32(280)), Footer: func(th nui.Theme) { nui.Button(th, "Fixed footer", nui.ButtonOptions{}) }}
		}, func(th nui.Theme) {
			built++
			nui.Input(th, draft, nui.InputOptions{Label: "Scrolling draft"}).Style(s.Width(s.Fill))
			for i := range 20 {
				ui.Text(fmt.Sprintf("Detail %02d", i)).Style(s.Height(30))
			}
		})
	}, 600, 450)
	header, footer := bounds(t, tt, "Scrollable"), bounds(t, tt, "Fixed footer")
	line := bounds(t, tt, "Detail 00")
	tt.Scroll(ui.Point{X: line.X + 8, Y: line.Y + 8}, 0, 180)
	if bounds(t, tt, "Fixed footer") != footer || bounds(t, tt, "Scrollable") != header {
		t.Fatal("body scrolling moved fixed regions")
	}
	if bounds(t, tt, "Detail 00").Y >= line.Y {
		t.Fatal("body did not scroll")
	}
	tt.Scroll(ui.Point{X: line.X + 8, Y: line.Y + 8}, 0, -10000)
	click(t, tt, "Scrolling draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	title.Set("")
	fullscreen.Set(true)
	tt.Frame()
	tt.Type("Kept")
	if draft.Peek() != "Kept" || built != 1 || !tt.Focused("Scrolling draft") {
		t.Fatal("header/fullscreen discarded focused draft")
	}
	clean(t, tt)
}

func TestModalSubtreeThemeReachesNativeWidgets(t *testing.T) {
	open := ui.NewSignal(true)
	accent := ui.NewSignal(s.Hex("#e00000"))
	selected := ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true}).Derive(func(tk nui.Tokens) nui.Tokens { tk.Primary = accent.Get(); return tk })
		nui.Modal(th, open, nui.ModalOptions{Title: "Native theme"}, func(nui.Theme) {
			ui.Checkbox(selected, "Native choice")
		})
	}, 500, 350)
	box, _ := tt.AccessByRole(ui.RoleCheckBox, "Native choice")
	if inked(tt, box.Bounds, accent.Peek()) < 10 {
		t.Fatal("native child did not inherit dialog theme")
	}
	accent.Set(s.Hex("#0055ff"))
	tt.Frame()
	if inked(tt, box.Bounds, accent.Peek()) < 10 {
		t.Fatal("native dialog theme did not update")
	}
	clean(t, tt)
}

func TestTooltipNativeDisabledAnchorAndUnmount(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Show(shown, func() {
			anchor := nui.Button(th, "Unavailable", nui.ButtonOptions{Disabled: true})
			nui.Tooltip(th, anchor, "Explains why", nui.TooltipOptions{})
		})
	}, 360, 240)
	r := bounds(t, tt, "Unavailable")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(time.Second)
	if !tt.HasText("Explains why") {
		t.Fatal("native disabled-anchor tooltips changed; revisit docs/overlays-navigation.md and docs/compatibility.md")
	}
	shown.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Explains why") {
		t.Fatal("tooltip outlived its anchor")
	}
	clean(t, tt)
}

func TestTooltipReplacementOnSurvivingAnchor(t *testing.T) {
	text := ui.NewSignal("Original")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Target", nui.ButtonOptions{})
		ui.DynamicOn(text.Get, func(value string) { nui.Tooltip(th, anchor, value, nui.TooltipOptions{}) })
	}, 360, 240)
	text.Set("Replacement")
	tt.Frame()
	if err := tt.Hover("Target"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Replacement") || tt.HasText("Original") {
		t.Fatal("old cleanup removed replacement tooltip", tt.Texts())
	}
	clean(t, tt)
}

func TestTooltipUnmountLeavesSurvivingAnchorWithoutHelp(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Help target", nui.ButtonOptions{})
		ui.Show(shown, func() { nui.Tooltip(th, anchor, "Temporary help", nui.TooltipOptions{}) })
	}, 360, 240)
	point := bounds(t, tt, "Help target")
	hover := func() {
		tt.MoveTo(ui.Point{X: 350, Y: 230})
		tt.MoveTo(ui.Point{X: point.X + point.W/2, Y: point.Y + point.H/2})
		tt.Advance(time.Second)
	}
	hover()
	if !tt.HasText("Temporary help") {
		t.Fatal("tooltip did not show")
	}
	shown.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Temporary help") {
		t.Fatal("shown tooltip outlived its owner")
	}
	hover()
	if tt.HasText("Temporary help") {
		t.Fatal("anchor retained native fallback tooltip")
	}
	shown.Set(true)
	tt.Frame()
	hover()
	if !tt.HasText("Temporary help") {
		t.Fatal("remounted tooltip did not show")
	}
	clean(t, tt)
}

func TestModalReopenUsesCurrentOpenerAndNestedSelect(t *testing.T) {
	open := ui.NewSignal(false)
	selected := ui.NewSignal("a")
	builds := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Row().Children(func() {
			for _, label := range []string{"First opener", "Second opener"} {
				nui.Button(th, label, nui.ButtonOptions{}).OnClick(func() { open.Set(true) })
			}
		})
		nui.Modal(th, open, nui.ModalOptions{Title: "Reopened"}, func(inner nui.Theme) {
			builds++
			nui.Select(inner, selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, nui.SelectOptions{Label: "Nested choice"})
		})
	}, 650, 450)
	click(t, tt, "First opener")
	tt.Advance(time.Second)
	click(t, tt, "Nested choice")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" || !open.Peek() || !tt.Focused("Nested choice") {
		t.Fatal("nested select lost dialog or focus")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("First opener") {
		t.Fatal("focus waited for exit visuals")
	}
	click(t, tt, "Second opener")
	tt.Advance(time.Second)
	if builds != 2 || !open.Peek() {
		t.Fatal("reopen reused stale owner")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !tt.Focused("Second opener") {
		t.Fatal("old exit restored the obsolete opener")
	}
	clean(t, tt)
}

func TestOverlaySiblingLifetimeKeepsMountedEditor(t *testing.T) {
	shown, extraOpen, dialogOpen := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
	draft := ui.NewSignal("Original")
	builds := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Show(shown.Get, func() {
			a := nui.Button(th, "Extra popup", nui.ButtonOptions{})
			nui.Popover(th, a, extraOpen, nui.PopoverOptions{}, func() { ui.Text("Extra content") })
		})
		nui.Modal(th, dialogOpen, nui.ModalOptions{Title: "Stable dialog"}, func(inner nui.Theme) { builds++; nui.Input(inner, draft, nui.InputOptions{Label: "Stable draft"}) })
	}, 650, 450)
	dialogOpen.Set(true)
	tt.Frame()
	click(t, tt, "Stable draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	shown.Set(false)
	tt.Frame()
	if builds != 1 || !tt.Focused("Stable draft") {
		t.Fatal("removing a sibling overlay replaced or defocused the dialog")
	}
	tt.Type("Kept")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft.Peek() != "Original" {
		t.Fatal("sibling removal discarded native editor history")
	}
	dialogOpen.Set(false)
	tt.Frame()
	clean(t, tt)
}

func TestSlideoverReducedPlacementAndTooltipLayout(t *testing.T) {
	for _, sheet := range []bool{false, true} {
		open := ui.NewSignal(false)
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens { tk.Motion.Reduce = true; return tk })
			anchor := nui.Button(th, "Help target", nui.ButtonOptions{}).Style(s.Position(s.Absolute), s.Left(120), s.Top(140))
			if sheet {
				nui.Slideover(th, open, nui.SlideoverOptions{Title: "Sheet", Side: nui.SideTop}, nil)
			} else {
				nui.Tooltip(th, anchor, "A very long explanation that remains a single truncated line", nui.TooltipOptions{MaxWidth: nui.Set(float32(240)), Kbds: []string{"Ctrl", "Shift", "K"}})
			}
		}, 500, 400)
		if sheet {
			open.Set(true)
			tt.Frame()
			first, _ := tt.AccessByRole(ui.RoleDialog, "Sheet")
			tt.Advance(40 * time.Millisecond)
			after, _ := tt.AccessByRole(ui.RoleDialog, "Sheet")
			if first.Bounds != after.Bounds || after.Bounds.H < 48 || after.Bounds.Y != 0 {
				t.Fatal("reduced sheet moved or empty padding collapsed", first.Bounds, after.Bounds)
			}
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
		} else {
			if err := tt.Focus("Help target"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
			if !ok || tip.Bounds.W > 240 || tip.Bounds.X < 0 || tip.Bounds.X+tip.Bounds.W > 500 {
				t.Fatal("tooltip not bounded", tip)
			}
			for _, key := range []string{"Ctrl", "Shift", "K"} {
				if !tt.HasText(strings.ToUpper(nui.FormatKey(key, runtime.GOOS))) {
					t.Fatal("missing shortcut", key)
				}
			}
		}
		clean(t, tt)
	}
}
