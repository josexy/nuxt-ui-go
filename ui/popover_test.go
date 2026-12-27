package nui_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// The official native base does not close when only its anchor is disabled.
// If this changes, revisit docs/compatibility.md#popover-native-boundaries,
// docs/inputs.md, docs/migration.md and the bilingual Popover catalog guide.
func TestNativePopoverDisabledAnchorLimitation(t *testing.T) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(false)
	actions := 0
	tt := tester(t, func() {
		a := ui.Button("Open").Disabled(disabled).OnClick(func() { open.Set(!open.Peek()) })
		ui.PopoverBase(a, open, func(panel ui.Element) { panel.Style(s.Padding(12)); ui.Button("Inside").OnClick(func() { actions++ }) })
	}, 360, 220)
	click(t, tt, "Open")
	click(t, tt, "Inside")
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "Inside")
	a, found := tt.AccessByRole(ui.RoleButton, "Inside")
	if !open.Peek() || !found || a.Disabled || actions != 2 {
		t.Fatal("native disabling behavior changed; revisit Popover limitation documentation")
	}
	clean(t, tt)
}

func TestPopoverBindingsDisableAndControlledDismissal(t *testing.T) {
	open, disabled, dismissible := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	width, x := ui.NewSignal(float32(240)), ui.NewSignal(float32(24))
	draft := ui.NewSignal("alpha")
	mounts, unmounts, changes, outside := 0, 0, 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		a := nui.Button(th, "Open", func() nui.ButtonOptions { return nui.ButtonOptions{Disabled: disabled.Get()} }).Style(s.Position(s.Absolute), s.Left(x), s.Top(20)).OnClick(func() { open.Set(!open.Peek()) })
		nui.Button(th, "Outside", nui.ButtonOptions{}).Style(s.Position(s.Absolute), s.Left(420), s.Top(20)).OnClick(func() { outside++ })
		nui.Popover(th, a, open, func() nui.PopoverOptions {
			return nui.PopoverOptions{Label: "Panel", Width: nui.Set(width.Get()), Disabled: disabled.Get(), Dismissible: nui.Set(dismissible.Get())}
		}, func() {
			mounts++
			ui.OnCleanup(func() { unmounts++ })
			nui.Input(th, draft, nui.InputOptions{Label: "Draft", OnChange: func(string) { changes++ }})
			nui.Button(th, "Close", nui.ButtonOptions{}).OnClick(func() { open.Set(false) })
		})
	}, 560, 320)
	click(t, tt, "Open")
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("saved draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	width.Set(300)
	x.Set(80)
	tt.SetDark(true)
	tt.Frame()
	if !tt.Focused("Draft") || mounts != 1 || bounds(t, tt, "Panel").W != 300 {
		t.Fatal("geometry/theme change remounted content or lost focus")
	}
	tt.Type("replacement")
	if draft.Peek() != "replacement" || changes != 2 {
		t.Fatal("selection was lost or program update notified")
	}
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || mounts != 1 || unmounts != 0 || !tt.Focused("Draft") {
		t.Fatal("refused close remounted or lost the editor")
	}
	click(t, tt, "Outside")
	if outside != 1 || !open.Peek() {
		t.Fatal("refused outside dismissal swallowed background action")
	}
	disabled.Set(true)
	tt.Frame()
	if open.Peek() || tt.HasText("Close") || unmounts != 1 {
		t.Fatal("explicit disabled failed to close a nondismissible popup")
	}
	open.Set(true)
	tt.Frame()
	if open.Peek() || mounts != 1 {
		t.Fatal("disabled popup reopened")
	}
	disabled.Set(false)
	tt.Frame()
	click(t, tt, "Open")
	if mounts != 2 || draft.Peek() != "replacement" {
		t.Fatal("reopening did not use application state")
	}
	click(t, tt, "Close")
	if open.Peek() || unmounts != 2 {
		t.Fatal("explicit close was refused")
	}
	clean(t, tt)
}

func TestPopoverOutsidePress(t *testing.T) {
	for _, tc := range []struct {
		name       string
		opts       nui.PopoverOptions
		wantOpen   bool
		wantClicks int
	}{
		{"default", nui.PopoverOptions{}, false, 1},
		{"swallow", nui.PopoverOptions{SwallowOutside: true}, false, 0},
		{"refuse", nui.PopoverOptions{Dismissible: nui.Set(false)}, true, 1},
		{"refuse and swallow", nui.PopoverOptions{Dismissible: nui.Set(false), SwallowOutside: true}, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			mounts, clicks := 0, 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				ui.Row().Style(s.Gap(180)).Children(func() {
					anchor := nui.Button(th, "Open", nui.ButtonOptions{}).OnClick(func() { open.Set(!open.Peek()) })
					nui.Button(th, "Outside", nui.ButtonOptions{}).OnClick(func() { clicks++ })
					nui.Popover(th, anchor, open, tc.opts, func() {
						mounts++
						nui.Input(th, ui.NewSignal("draft"), nui.InputOptions{Label: "Draft"}).Style(s.Width(160))
					})
				})
			}, 440, 250)
			defer clean(t, tt)
			click(t, tt, "Open")
			click(t, tt, "Draft")
			click(t, tt, "Outside")
			if open.Peek() != tc.wantOpen || clicks != tc.wantClicks || mounts != 1 {
				t.Fatalf("open=%t outside clicks=%d mounts=%d", open.Peek(), clicks, mounts)
			}
			if tc.wantOpen && tc.opts.SwallowOutside && !tt.Focused("Draft") {
				t.Fatal("refusing and swallowing the press lost editor focus")
			}
			if open.Peek() {
				click(t, tt, "Open")
			}
			click(t, tt, "Outside")
			if open.Peek() || clicks != tc.wantClicks+1 || !tt.Focused("Outside") {
				t.Fatal("anchor toggle or subsequent outside click was blocked")
			}
		})
	}
}

func TestPopoverSwallowOutsideAppliesOnOpen(t *testing.T) {
	dialog, open, swallow := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Modal(th, dialog, nui.ModalOptions{Title: "Workspace"}, func(inner nui.Theme) {
			anchor := nui.Button(inner, "Details", nui.ButtonOptions{}).OnClick(func() { open.Set(true) })
			nui.Popover(inner, anchor, open, func() nui.PopoverOptions {
				return nui.PopoverOptions{SwallowOutside: swallow.Get()}
			}, func() { ui.Text("Details panel") })
		})
	}, 780, 460)
	defer clean(t, tt)
	click(t, tt, "Details")
	swallow.Set(false)
	tt.Frame()
	backdrop := ui.Point{X: 5, Y: 5}
	tt.ClickAt(backdrop)
	if open.Peek() || !dialog.Peek() {
		t.Fatal("the first backdrop press should close only the popover")
	}
	click(t, tt, "Details")
	if !open.Peek() {
		t.Fatal("popover did not reopen in the dialog")
	}
	tt.ClickAt(backdrop)
	if open.Peek() || dialog.Peek() {
		t.Fatal("reopening did not restore backdrop dismissal")
	}
}

func TestPopoverOutsidePressInCompoundControls(t *testing.T) {
	for _, name := range []string{"Select", "SelectMenu", "InputMenu", "NavigationMenu"} {
		t.Run(name, func(t *testing.T) {
			value := ui.NewSignal("")
			clicks := 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				popup := nui.PopoverOptions{SwallowOutside: true}
				items := []nui.Option[string]{{Value: "a", Label: "Alpha"}}
				ui.Column().Style(s.Width(220), s.Padding(12)).Children(func() {
					switch name {
					case "Select":
						nui.Select(th, value, items, nui.SelectOptions{Label: "Choice", Popup: popup})
					case "SelectMenu":
						nui.SelectMenu(th, value, []nui.ListboxItem{{ID: "a", Label: "Alpha"}}, nui.SelectMenuOptions{Label: "Choice", Popup: popup})
					case "InputMenu":
						nui.InputMenu(th, value, items, nui.InputMenuOptions{Label: "Choice", OpenOnClick: nui.Set(true), Popup: popup})
					case "NavigationMenu":
						nav := []nui.NavigationItem{{ID: "group", Label: "Choice", Children: []nui.NavigationItem{{ID: "a", Label: "Alpha"}}}}
						nui.NavigationMenu(th, value, nil, nav, nui.NavigationOptions{Vertical: true, Compact: true, PopoverOptions: &popup})
					}
				})
				nui.Button(th, "Outside", nui.ButtonOptions{}).Style(s.Position(s.Absolute), s.Right(16), s.Top(16)).OnClick(func() { clicks++ })
			}, 540, 360)
			defer clean(t, tt)
			click(t, tt, "Choice")
			if !tt.HasText("Alpha") {
				t.Fatal("popup did not open")
			}
			click(t, tt, "Outside")
			if tt.HasText("Alpha") || clicks != 0 || value.Peek() != "" {
				t.Fatalf("outside press: visible=%t clicks=%d value=%q", tt.HasText("Alpha"), clicks, value.Peek())
			}
		})
	}
}

func TestPopoverCreationTimePlacementAndReachableContent(t *testing.T) {
	open := ui.NewSignal(false)
	place := ui.NewSignal(nui.BottomStart)
	offset := ui.NewSignal(float32(8))
	match := ui.NewSignal(false)
	mounts := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		a := nui.Button(th, "Open", nui.ButtonOptions{}).Style(s.Position(s.Absolute), s.Left(60), s.Top(150), s.Width(240)).OnClick(func() { open.Set(!open.Peek()) })
		nui.Popover(th, a, open, func() nui.PopoverOptions {
			return nui.PopoverOptions{Label: "Panel", Placement: place.Get(), Offset: nui.Set(offset.Get()), MatchAnchor: match.Get(), MaxHeight: nui.Set(float32(100))}
		}, func() {
			mounts++
			nui.ScrollArea(th, nui.ScrollAreaOptions{}, func() {
				for i := range 12 {
					nui.Button(th, fmt.Sprintf("Item %d", i), nui.ButtonOptions{}).Style(s.Height(24))
				}
			}).Style(s.Height(240), s.Width(160))
		})
	}, 420, 340)
	click(t, tt, "Open")
	first := bounds(t, tt, "Panel")
	a := bounds(t, tt, "Open")
	if first.Y < a.Y+a.H || first.Y+first.H > 336 || first.X < 4 {
		t.Fatalf("native placement out of bounds: %+v", first)
	}
	place.Set(nui.TopEnd)
	offset.Set(20)
	match.Set(true)
	tt.Frame()
	if bounds(t, tt, "Panel") != first || mounts != 1 {
		t.Fatal("creation-time position changed a mounted layer")
	}
	tt.Key(0, ui.KeyTab)
	for range 11 {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Item 11") {
		t.Fatal("scrollable content could not be reached")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Open") {
		t.Fatal("Escape did not return valid focus")
	}
	click(t, tt, "Open")
	second := bounds(t, tt, "Panel")
	if mounts != 2 || second.Y+second.H > a.Y || second.W != a.W {
		t.Fatalf("next opening ignored placement: %+v anchor %+v mounts %d", second, a, mounts)
	}
	clean(t, tt)
}

func TestPopoverMotionAndReopenLifetime(t *testing.T) {
	for _, l := range motionLevels {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%t", l.name, dark), func(t *testing.T) {
				open, off := ui.NewSignal(false), ui.NewSignal(l.off)
				mounts, disposed, actions := 0, 0, 0
				tt := tester(t, func() {
					th := nui.App(func() nui.AppConfig { return nui.AppConfig{DisableAnimations: off.Get()} }).Derive(func(tk nui.Tokens) nui.Tokens { tk.Motion.Reduce = tk.Motion.Reduce || l.reduce; return tk })
					a := nui.Button(th, "Open", nui.ButtonOptions{}).OnClick(func() { open.Set(!open.Peek()) })
					nui.Popover(th, a, open, nui.PopoverOptions{Label: "Panel", Width: nui.Set(float32(220)), Slots: nui.Slots{nui.Panel: s.Background(s.Hex("#ff0000"))}}, func() {
						mounts++
						ui.OnCleanup(func() { disposed++ })
						nui.Button(th, "Inside", nui.ButtonOptions{}).OnClick(func() { actions++ })
					})
				}, 360, 220, ui.TesterOptions{Dark: dark, ReduceMotion: l.desktop})
				click(t, tt, "Open")
				initial := bounds(t, tt, "Panel")
				entering := bytes.Clone(tt.Image().Pix)
				tt.Advance(time.Second)
				settled := bounds(t, tt, "Panel")
				if !l.reduced() && !l.off && bytes.Equal(entering, tt.Image().Pix) {
					t.Fatal("Full popup did not animate its entry")
				}
				if (l.reduced() || l.off) && initial != settled {
					t.Fatal("reduced/off popup moved")
				}
				tt.Key(0, ui.KeyTab)
				inside := bounds(t, tt, "Inside")
				tt.Key(0, ui.KeyEscape)
				if open.Peek() || disposed != 1 || !tt.Focused("Open") {
					t.Fatal("close failed to dispose content and restore focus")
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "Inside"); ok {
					t.Fatal("departing content remains accessible")
				}
				tt.Press(ui.Point{X: inside.X + inside.W/2, Y: inside.Y + inside.H/2}, 0)
				tt.Release(ui.Point{X: inside.X + inside.W/2, Y: inside.Y + inside.H/2})
				if actions != 0 {
					t.Fatal("departing visual accepted input")
				}
				if l.off && countWhere(tt.Image(), ui.Rect{W: 360, H: 220}, func(c color.RGBA) bool { return c.R > 240 && c.G < 10 && c.B < 10 }) > 0 {
					t.Fatal("Off retained an exit visual")
				}
				open.Set(true)
				tt.Frame()
				tt.Advance(time.Second)
				click(t, tt, "Inside")
				if mounts != 2 || actions != 1 {
					t.Fatal("reopening duplicated an interactive panel")
				}
				open.Set(false)
				tt.Frame()
				off.Set(true)
				tt.Frame()
				tt.Advance(time.Second)
				if countWhere(tt.Image(), ui.Rect{W: 360, H: 220}, func(c color.RGBA) bool { return c.R > 240 && c.G < 10 && c.B < 10 }) > 0 {
					t.Fatal("exit did not settle")
				}
				idle(t, tt, time.Second, "closed popover")
				clean(t, tt)
			})
		}
	}
}

func TestPopoverHoverDelaysEscapeAndUnmount(t *testing.T) {
	open, show := ui.NewSignal(false), ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Show(show, func() {
			a := nui.Button(th, "Hover", nui.ButtonOptions{})
			nui.Popover(th, a, open, nui.PopoverOptions{Label: "Panel", Mode: nui.PopoverHover, OpenDelay: 300 * time.Millisecond, CloseDelay: 200 * time.Millisecond}, func() { nui.Button(th, "Inside", nui.ButtonOptions{}) })
		})
	}, 360, 220)
	a := bounds(t, tt, "Hover")
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.Advance(50 * time.Millisecond)
	if open.Peek() {
		t.Fatal("hover opened before delay")
	}
	tt.Advance(350 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("hover did not open")
	}
	p := bounds(t, tt, "Inside")
	tt.MoveTo(ui.Point{X: p.X + p.W/2, Y: p.Y + p.H/2})
	tt.Advance(300 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("hover content closed under pointer")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open.Peek() {
		t.Fatal("Escape reopened hover content")
	}
	tt.MoveTo(ui.Point{X: 350, Y: 210})
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	show.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if open.Peek() {
		t.Fatal("unmounted hover timer changed open state")
	}
	clean(t, tt)
}

func TestPopoverHoverTracksOnlyActiveMode(t *testing.T) {
	mode, open, mounted := ui.NewSignal(nui.PopoverHover), ui.NewSignal(false), ui.NewSignal(true)
	enters := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Anchor", nui.ButtonOptions{}).OnHover(func(in bool) {
			if in {
				enters++
			}
		})
		ui.Show(mounted, func() {
			nui.Popover(th, anchor, open, func() nui.PopoverOptions {
				return nui.PopoverOptions{Mode: mode.Get(), OpenDelay: 100 * time.Millisecond}
			}, func() { ui.Text("Details") })
		})
	}, 360, 220)
	defer clean(t, tt)
	inside, outside := bounds(t, tt, "Anchor").Center(), ui.Point{X: 350, Y: 210}
	tt.MoveTo(outside)
	for i := range 3 {
		mode.Set(nui.PopoverClick)
		tt.Frame()
		tt.MoveTo(inside)
		mode.Set(nui.PopoverHover)
		tt.Frame()
		tt.Advance(time.Second)
		if open.Peek() || enters != 2*i+1 {
			t.Fatalf("click-mode hover replayed on switch: open=%t enters=%d", open.Peek(), enters)
		}
		tt.MoveTo(outside)
		tt.MoveTo(inside)
		tt.Advance(time.Second)
		if !open.Peek() || enters != 2*i+2 {
			t.Fatalf("fresh hover: open=%t enters=%d", open.Peek(), enters)
		}
		tt.MoveTo(outside)
		tt.Advance(time.Second)
		if open.Peek() {
			t.Fatal("hover did not end")
		}
	}
	tt.MoveTo(inside)
	mounted.Set(false)
	tt.Frame()
	tt.MoveTo(outside)
	tt.MoveTo(inside)
	tt.Advance(time.Second)
	if open.Peek() || enters != 8 {
		t.Fatalf("anchor outlived popover: open=%t enters=%d", open.Peek(), enters)
	}
	mounted.Set(true)
	tt.Frame()
	tt.MoveTo(outside)
	tt.MoveTo(inside)
	tt.Advance(time.Second)
	if !open.Peek() || !accessByRole(t, tt, ui.RoleButton, "Anchor").Expanded || enters != 9 {
		t.Fatal("remounted hover popup did not expand the anchor once")
	}
	mounted.Set(false)
	tt.Frame()
	if !open.Peek() || accessByRole(t, tt, ui.RoleButton, "Anchor").Expanded || tt.HasText("Details") {
		t.Fatal("unmount should collapse the anchor without changing the app signal")
	}
}

func TestPopoverExpandedTracksActualOpenState(t *testing.T) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Details", nui.ButtonOptions{})
		nui.Popover(th, anchor, open, func() nui.PopoverOptions {
			return nui.PopoverOptions{Disabled: disabled.Get()}
		}, func() { ui.Text("Content") })
	}, 350, 220)
	for _, want := range []bool{true, false, true, false} {
		open.Set(want)
		tt.Frame()
		anchor, _ := tt.AccessNamed("Details")
		if anchor.Expanded != want {
			t.Fatalf("expanded=%v after open=%v", anchor.Expanded, want)
		}
	}
	disabled.Set(true)
	open.Set(true)
	tt.Frame()
	anchor, _ := tt.AccessNamed("Details")
	if anchor.Expanded || open.Peek() {
		t.Fatal("disabled popup reported expanded")
	}
	clean(t, tt)
}

func TestPopoverExternalCloseCancelsPendingHoverOpen(t *testing.T) {
	open := ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Hover", nui.ButtonOptions{})
		nui.Popover(th, anchor, open, nui.PopoverOptions{Mode: nui.PopoverHover, OpenDelay: time.Second}, func() { ui.Text("Content") })
	}, 350, 220)
	if err := tt.Hover("Hover"); err != nil {
		t.Fatal(err)
	}
	open.Set(true)
	tt.Frame()
	open.Set(false)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if open.Peek() {
		t.Fatal("obsolete hover timer reopened externally closed popup")
	}
	clean(t, tt)
}

func TestPopoverNestedIMEAndScopedTheme(t *testing.T) {
	for _, swallow := range []bool{false, true} {
		t.Run(fmt.Sprintf("swallow=%t", swallow), func(t *testing.T) {
			checkNestedPopoverIME(t, swallow)
		})
	}
}

func checkNestedPopoverIME(t *testing.T, swallow bool) {
	first, second, off := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	draft := ui.NewSignal("draft")
	mounts, hovered := 0, 0
	var more ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens { tk.Motion.Disabled = off.Get(); return tk })
		a := nui.Button(th, "Open", nui.ButtonOptions{}).OnHover(func(in bool) {
			if in {
				hovered++
			}
		}).OnClick(func() { first.Set(true) })
		nui.Popover(th, a, first, nui.PopoverOptions{Label: "First", Width: nui.Set(float32(280))}, func() {
			mounts++
			nui.Input(th, draft, nui.InputOptions{Label: "Draft"})
			more = nui.Button(th, "More", nui.ButtonOptions{}).OnClick(func() { second.Set(true) })
			nui.Popover(th, more, second, nui.PopoverOptions{Label: "Second", Placement: nui.RightStart, SwallowOutside: swallow}, func() { ui.TextInput(ui.NewSignal("")).Label("Nested draft") })
		})
	}, 640, 360)
	a := bounds(t, tt, "Open")
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	click(t, tt, "Open")
	tt.Advance(time.Second)
	if hovered == 0 {
		t.Fatal("click-mode Popover replaced the anchor's hover handler")
	}
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	off.Set(true)
	tt.SetDark(true)
	tt.Frame()
	tt.Type("preserved")
	if mounts != 1 || draft.Peek() != "preserved" {
		t.Fatal("motion/theme update lost the mounted editor selection")
	}
	click(t, tt, "More")
	click(t, tt, "Nested draft")
	tt.Compose("中", 1)
	tt.Key(0, ui.KeyEscape)
	if !second.Peek() || !first.Peek() {
		t.Fatal("IME Escape dismissed an overlay")
	}
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	if second.Peek() || !first.Peek() || !tt.Focused("More") || !more.FocusVisible() {
		t.Fatalf("nested Escape: second=%t first=%t More focus=%t Nested focus=%t", second.Peek(), first.Peek(), tt.Focused("More"), tt.Focused("Nested draft"))
	}
	tt.Key(0, ui.KeyEscape)
	if first.Peek() || !tt.Focused("Open") {
		t.Fatal("outer Escape did not restore its trigger")
	}
	clean(t, tt)
}
