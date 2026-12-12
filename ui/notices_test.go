package nui_test

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestBannerNativeActionsVisibilityAndCleanup(t *testing.T) {
	open, shown, disabled := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
	title, ink := ui.NewSignal("Update ready"), ui.NewSignal(nui.Primary)
	selections, actions, closes, builds, disposed := 0, 0, 0, 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Style(s.Width(s.Fill)).Disabled(disabled).Children(func() {
			ui.Show(shown.Get, func() {
				nui.Banner(th, open, func() nui.BannerOptions {
					return nui.BannerOptions{
						Title: title.Get(), Color: ink.Get(), OnSelect: func() { selections++ }, OnClose: func() { closes++ },
						Actions: func(inner nui.Theme) {
							builds++
							ui.OnCleanup(func() { disposed++ })
							nui.Button(inner, "Action", nui.ButtonOptions{}).OnClick(func() { actions++ })
						},
					}
				})
			})
		})
	}, 900, 200)
	click(t, tt, "Action")
	tt.Key(0, ui.KeyEnter)
	if actions != 2 || selections != 0 {
		t.Fatal("nested action bubbled", actions, selections)
	}
	title.Set("Release ready")
	ink.Set(nui.Info)
	tt.SetDark(true)
	tt.Resize(1200, 200)
	if !tt.Focused("Action") || builds != 1 {
		t.Fatal("presentation replaced actions")
	}
	if err := tt.Focus("Release ready"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if selections != 2 || actions != 2 {
		t.Fatal("native banner key actions", selections, actions)
	}
	disabled.Set(true)
	tt.Frame()
	if a, _ := tt.AccessByRole(ui.RoleButton, "Action"); !a.Disabled {
		t.Fatal("ancestor disabled lost")
	}
	disabled.Set(false)
	tt.Frame()
	click(t, tt, "Dismiss banner")
	if open.Peek() || closes != 1 || selections != 2 || disposed != 1 {
		t.Fatal("close callback or cleanup", closes, selections, disposed)
	}
	open.Set(true)
	tt.Frame()
	open.Set(false)
	tt.Frame()
	open.Set(true)
	tt.Frame()
	if closes != 1 || builds != 3 || disposed != 2 {
		t.Fatal("app visibility notified or failed to rebuild", closes, builds, disposed)
	}
	shown.Set(false)
	tt.Frame()
	if disposed != 3 {
		t.Fatal("unmount did not release actions")
	}
	clean(t, tt)
}

func TestBannerNativeStatusAndLocalVisibility(t *testing.T) {
	title, description := ui.NewSignal("Sync"), ui.NewSignal("Saving drafts")
	show, ink := ui.NewSignal(false), ui.NewSignal(nui.Primary)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Show(show.Get, func() {
			nui.Banner(th, nil, func() nui.BannerOptions {
				return nui.BannerOptions{Title: title.Get(), Description: description.Get(), Color: ink.Get(), CloseButton: nui.Set(true)}
			})
		})
	}, 900, 200)
	tt.UseScreenReader()
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatal("first appearance announced", got)
	}
	description.Set("All drafts saved")
	tt.Frame()
	if got := tt.Announcements(); len(got) != 1 || !strings.Contains(got[0], "All drafts saved") || !strings.Contains(got[0], "Sync") {
		t.Fatal("status description", got)
	}
	title.Set("Sync paused")
	tt.Frame()
	if got := tt.Announcements(); len(got) != 1 || !strings.Contains(got[0], "Sync paused") {
		t.Fatal("status title", got)
	}
	ink.Set(nui.Warning)
	tt.SetDark(true)
	tt.Resize(1200, 200)
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatal("presentation announced twice", got)
	}
	click(t, tt, "Dismiss banner")
	if tt.HasText("Sync paused") {
		t.Fatal("local dismissal failed")
	}
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if !tt.HasText("Sync paused") {
		t.Fatal("local state did not reset after unmount")
	}
	clean(t, tt)
}

func TestBannerNativeColorFeedbackAndLayout(t *testing.T) {
	for _, l := range motionLevels {
		for _, dark := range []bool{false, true} {
			t.Run(l.name+map[bool]string{false: "/light", true: "/dark"}[dark], func(t *testing.T) {
				var banner ui.Element
				light, darkTokens := nui.Light(), nui.Dark()
				light.Motion.Reduce, darkTokens.Motion.Reduce = l.reduce, l.reduce
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{Light: light, Dark: darkTokens, DisableAnimations: l.off})
					ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
						banner = nui.Banner(th, ui.NewSignal(true), nui.BannerOptions{Title: "Maintenance tonight", OnSelect: func() {}})
					})
				}, 1200, 180, ui.TesterOptions{ReduceMotion: l.desktop})
				tt.SetDark(dark)
				tt.MoveTo(ui.Point{X: 1199, Y: 179})
				tt.Advance(time.Second)
				r := banner.Bounds()
				text, ok := tt.AccessByRole(ui.RoleText, "Maintenance tonight")
				if !ok {
					t.Fatal("missing banner title text")
				}
				title := text.Bounds
				if r.H < 48 || title.H > 25 || title.X+title.W/2 < 570 || title.X+title.W/2 > 630 {
					t.Fatalf("wide banner layout: root %v title %v", r, title)
				}
				p := ui.Point{X: r.X + 2, Y: r.Y + 2}
				before := pixel(tt, p)
				tt.MoveTo(r.Center())
				tt.Advance(time.Second)
				if pixel(tt, p) == before {
					t.Fatal("clickable surface did not show hover feedback")
				}
				idle(t, tt, time.Second, "banner hover settled")
				tt.Resize(380, 180)
				if r := banner.Bounds(); r.W > 380 {
					t.Fatal("narrow banner escaped its layout", r)
				}
				clean(t, tt)
			})
		}
	}
}

func TestNoticeCloseButtonsNativeContrast(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
			nui.Banner(th, ui.NewSignal(true), nui.BannerOptions{Title: "Release notes", CloseLabel: "Close banner"})
			nui.Alert(th, nui.AlertOptions{Title: "Saved", OnClose: func() {}})
		})
	}, 500, 260)
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tk := nui.Light()
		if dark {
			tk = nui.Dark()
		}
		for _, label := range []string{"Close banner", "Dismiss Saved"} {
			r := bounds(t, tt, label)
			tt.MoveTo(r.Center())
			got := pixel(tt, ui.Point{X: r.X + 2, Y: r.Y + 2})
			if got == rgba(tk.Elevated) || int(got.G) < int(got.R)+80 {
				t.Fatal("close hover replaced the colored surface beneath its inverted icon", label, dark, got)
			}
		}
	}
	clean(t, tt)
}

func TestErrorViewNativeRetryAndStableCustomActions(t *testing.T) {
	title := ui.NewSignal("Not found")
	custom, clear, shown := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(true)
	draft := ui.NewSignal("Draft")
	retries, builds, disposed := 0, 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Show(shown.Get, func() {
			nui.ErrorView(th, func() nui.ErrorOptions {
				o := nui.ErrorOptions{Status: "404", Title: title.Get(), Description: title.Get(), Clear: nui.Set(clear.Get()), OnRetry: func() { retries++ }}
				if custom.Get() {
					o.Actions = func(inner nui.Theme) {
						builds++
						ui.OnCleanup(func() { disposed++ })
						nui.Input(inner, draft, nui.InputOptions{Label: "Recovery draft"})
					}
				}
				return o
			}).Style(s.Width(s.Fill))
		})
	}, 600, 400)
	if a, ok := tt.AccessByRole(ui.RoleHeading, "Not found"); !ok || a.Level != 2 {
		t.Fatal("missing heading", a)
	}
	click(t, tt, "Try again")
	tt.Key(0, ui.KeyEnter)
	if retries != 2 {
		t.Fatal("retry count", retries)
	}
	clear.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Try again"); ok {
		t.Fatal("Clear false did not hide default action")
	}
	custom.Set(true)
	tt.Frame()
	click(t, tt, "Recovery draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	title.Set("Offline")
	tt.SetDark(true)
	tt.Resize(900, 500)
	if !tt.Focused("Recovery draft") || builds != 1 {
		t.Fatal("error presentation replaced action")
	}
	tt.Type("Kept")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft.Peek() != "Draft" {
		t.Fatal("error custom action lost undo")
	}
	custom.Set(false)
	tt.Frame()
	if disposed != 1 {
		t.Fatal("custom action did not clean up")
	}
	clear.Set(true)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	click(t, tt, "重试")
	if retries != 3 {
		t.Fatal("translated retry callback")
	}
	shown.Set(false)
	tt.Frame()
	clean(t, tt)
}

func TestToastTitleFollowsThemeAndActionKeepsColor(t *testing.T) {
	tt := tester(t, func() {
		th, c := nui.App(nui.AppConfig{DisableAnimations: true}), ui.Current()
		nui.ToastViewport(th, nui.ToastViewportOptions{Slots: nui.Slots{nui.Label: s.FontSize(24)}})
		c.Post(func() {
			nui.Toast(c, th, nui.ToastOptions{Title: "Copied", Timeout: -1})
			nui.Toast(c, th, nui.ToastOptions{Title: "Saved", Color: nui.Success, Timeout: -1})
			nui.Toast(c, th, nui.ToastOptions{Title: "Upload failed", Color: nui.Error, Action: "Retry", Timeout: -1})
		})
	}, 600, 500)
	for _, tk := range []nui.Tokens{nui.Light(), nui.Dark()} {
		tt.SetDark(tk.Dark)
		tt.Frame()
		for _, title := range []string{"Copied", "Saved", "Upload failed"} {
			if inked(tt, popupBounds(t, tt, ui.RoleText, title), tk.Highlighted) == 0 {
				t.Errorf("toast title %q missing Highlighted text (dark=%t)", title, tk.Dark)
			}
		}
		if !shows(pixel(tt, edge(t, tt, "Retry")), tk.Error) {
			t.Errorf("toast action lost its error color (dark=%t)", tk.Dark)
		}
	}
	clean(t, tt)
}

func TestToastStatusIcons(t *testing.T) {
	var c *ui.Context
	var th nui.Theme
	tt := tester(t, func() {
		c, th = ui.Current(), nui.App(nui.AppConfig{DisableAnimations: true})
		nui.ToastViewport(th, nui.ToastViewportOptions{})
	}, 320, 180)
	for _, tc := range []struct {
		name  string
		color nui.Color
		ink   func(nui.Tokens) s.Color
	}{
		{"success", nui.Success, func(tk nui.Tokens) s.Color { return tk.Success }},
		{"default", nui.ColorDefault, nil},
		{"info", nui.Info, func(tk nui.Tokens) s.Color { return tk.Info }},
		{"primary", nui.Primary, nil},
		{"warning", nui.Warning, func(tk nui.Tokens) s.Color { return tk.Warning }},
		{"secondary", nui.Secondary, nil},
		{"error", nui.Error, func(tk nui.Tokens) s.Color { return tk.Error }},
		{"neutral", nui.Neutral, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Replace the same notification so a previous icon cannot linger.
			c.Post(func() {
				nui.Toast(c, th, nui.ToastOptions{ID: "status", Title: "Update", Color: tc.color, Timeout: -1})
			})
			tt.Frame()
			for _, tk := range []nui.Tokens{nui.Light(), nui.Dark()} {
				tt.SetDark(tk.Dark)
				tt.Frame()
				panel := popupBounds(t, tt, ui.RoleStatus, "Update")
				text := popupBounds(t, tt, ui.RoleText, "Update")
				leading := ui.Rect{X: panel.X, Y: panel.Y, W: text.X - panel.X, H: panel.H}
				if tc.ink == nil {
					if leading.W > 16+1 { // panel padding and border
						t.Errorf("plain toast reserved icon space: %g", leading.W)
					}
				} else if inked(tt, leading, tc.ink(tk)) == 0 {
					t.Errorf("missing leading icon in the status color (dark=%t)", tk.Dark)
				}
			}
		})
	}
	clean(t, tt)
}

func TestToastNativeReplacementActionAndQueue(t *testing.T) {
	var c *ui.Context
	var th nui.Theme
	var calls []string
	tt := tester(t, func() {
		c, th = ui.Current(), nui.App(nui.AppConfig{DisableAnimations: true})
		nui.ToastViewport(th, nui.ToastViewportOptions{})
	}, 600, 500)
	post := func(o nui.ToastOptions) { c.Post(func() { nui.Toast(c, th, o) }); tt.Frame() }
	post(nui.ToastOptions{ID: "same", Title: "Old", Timeout: -1, OnClose: func() { calls = append(calls, "old") }})
	post(nui.ToastOptions{ID: "same", Title: "New", Description: "Updated", Timeout: -1, Action: "Undo", OnAction: func() { calls = append(calls, "action") }, OnClose: func() { calls = append(calls, "close") }})
	if len(calls) != 0 || tt.HasText("Old") || !tt.HasText("Updated") {
		t.Fatal("same-ID replacement did not replace silently")
	}
	click(t, tt, "Undo")
	if !slices.Equal(calls, []string{"close", "action"}) || tt.HasText("New") {
		t.Fatalf("native callbacks: %v", calls)
	}
	for _, name := range []string{"First", "Second", "Third", "Fourth"} {
		post(nui.ToastOptions{ID: name, Title: name, Timeout: -1, OnClose: func() { calls = append(calls, name) }})
	}
	if tt.HasText("First") || !tt.HasText("Second") || !tt.HasText("Fourth") {
		t.Fatal("native newest-three display changed; update docs/compatibility.md")
	}
	click(t, tt, "Dismiss Fourth")
	if !tt.HasText("First") || len(calls) != 3 {
		t.Fatal("closing newest did not reveal older native entry")
	}
	c.Post(func() { nui.CloseToast(c, ""); nui.CloseToast(c, "") })
	tt.Frame()
	if len(calls) != 6 || tt.HasText("First") {
		t.Fatalf("close all did not close each entry once: %v", calls)
	}
	clean(t, tt)
}

func TestToastNativeExpiryPauseAndEscape(t *testing.T) {
	for _, focus := range []bool{false, true} {
		t.Run(fmt.Sprint(focus), func(t *testing.T) {
			closed := 0
			tt := tester(t, func() {
				th, c := nui.App(nui.AppConfig{DisableAnimations: true}), ui.Current()
				nui.ToastViewport(th, nui.ToastViewportOptions{})
				nui.Button(th, "Post", nui.ButtonOptions{}).OnClick(func() {
					nui.Toast(c, th, nui.ToastOptions{Title: "Saved", Action: "Undo", Timeout: time.Second, OnClose: func() { closed++ }})
				})
			}, 600, 400)
			click(t, tt, "Post")
			if focus {
				if err := tt.Focus("Undo"); err != nil {
					t.Fatal(err)
				}
			} else {
				tt.MoveTo(bounds(t, tt, "Saved").Center())
			}
			tt.Advance(2 * time.Second)
			if !tt.HasText("Saved") || closed != 0 {
				t.Fatal("native pause failed; update docs/compatibility.md")
			}
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			if err := tt.Focus("Post"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(2 * time.Second)
			if tt.HasText("Saved") || closed != 1 {
				t.Fatal("expiry after pause did not close once")
			}
			click(t, tt, "Post")
			if err := tt.Focus("Dismiss Saved"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(2 * time.Second)
			if tt.HasText("Saved") || closed != 2 {
				t.Fatal("Escape/expired timer duplicated closure")
			}
			clean(t, tt)
		})
	}
}

func TestToastViewportBindingsPositionsAndWindowIsolation(t *testing.T) {
	position, width := ui.NewSignal(nui.ToastBottomRight), ui.NewSignal(float32(280))
	marker := s.RGB(255, 0, 255)
	var c *ui.Context
	var th nui.Theme
	tt := tester(t, func() {
		c, th = ui.Current(), nui.App(nui.AppConfig{DisableAnimations: true})
		nui.ToastViewport(th, func() nui.ToastViewportOptions {
			return nui.ToastViewportOptions{Position: position.Get(), Width: nui.Set(width.Get()), Slots: nui.Slots{nui.Panel: s.Radius(18), nui.Leading: s.TextColor(marker)}}
		})
	}, 600, 500)
	c.Post(func() {
		nui.Toast(c, th, nui.ToastOptions{Title: "Earlier", Timeout: -1})
		nui.Toast(c, th, nui.ToastOptions{Title: "Latest", Color: nui.Info, Action: "Undo", Timeout: -1})
	})
	tt.Frame()
	if err := tt.Focus("Undo"); err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(tt.Image().Pix)
	for p := nui.ToastBottomRight; p <= nui.ToastTopCenter; p++ {
		position.Set(p)
		tt.Frame()
		old, latest := bounds(t, tt, "Earlier"), bounds(t, tt, "Latest")
		if latest.W != 280 || latest.X < 0 || latest.X+latest.W > 600 || latest.Y < 0 || latest.Y+latest.H > 500 {
			t.Fatalf("bad placement %d: %v", p, latest)
		}
		if (p >= nui.ToastTopRight) != (latest.Y < old.Y) {
			t.Fatalf("newest is not nearest the edge at %d", p)
		}
		if !tt.Focused("Undo") {
			t.Fatal("position change remounted native action")
		}
	}
	position.Set(nui.ToastBottomRight)
	width.Set(340)
	tt.SetDark(true)
	tt.Frame()
	if bounds(t, tt, "Latest").W != 340 || !tt.Focused("Undo") || bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("live presentation did not follow viewport/theme")
	}
	tt.SetDirection(ui.RightToLeft)
	panel := popupBounds(t, tt, ui.RoleStatus, "Latest")
	text := popupBounds(t, tt, ui.RoleText, "Latest")
	right := text.X + text.W
	if inked(tt, ui.Rect{X: right, Y: text.Y, W: panel.X + panel.W - right, H: text.H}, marker) == 0 {
		t.Fatal("styled status icon missing before the RTL title")
	}
	other := tester(t, func() { nui.ToastViewport(nui.App(nui.AppConfig{}), nui.ToastViewportOptions{}) }, 600, 500)
	if other.HasText("Latest") {
		t.Fatal("toast state leaked between windows")
	}
	clean(t, tt)
	clean(t, other)
}

func TestToastMotionSettlementAndExpiryAtOff(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, level := range motionLevels {
			t.Run(fmt.Sprintf("%v/%s", dark, level.name), func(t *testing.T) {
				off := ui.NewSignal(false)
				closed := 0
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
						tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
						tk.Motion.Disabled = tk.Motion.Disabled || level.off || off.Get()
						return tk
					})
					c := ui.Current()
					nui.ToastViewport(th, nui.ToastViewportOptions{})
					nui.Button(th, "Post", nui.ButtonOptions{}).OnClick(func() {
						nui.Toast(c, th, nui.ToastOptions{Title: "Notice", Timeout: 4 * time.Second, OnClose: func() { closed++ }})
					})
				}, 600, 400, ui.TesterOptions{ReduceMotion: level.desktop})
				tt.SetDark(dark)
				click(t, tt, "Post")
				first, box := slices.Clone(tt.Image().Pix), bounds(t, tt, "Notice")
				tt.Advance(40 * time.Millisecond)
				if level.name == "full" && bytes.Equal(first, tt.Image().Pix) {
					t.Fatal("Full toast did not animate")
				}
				if (level.off || level.reduced()) && bounds(t, tt, "Notice") != box {
					t.Fatal("Reduced/Off toast moved")
				}
				tt.Advance(time.Second)
				off.Set(true)
				tt.Frame()
				idle(t, tt, time.Second, "toast at Off before expiry")
				tt.Advance(4 * time.Second)
				if tt.HasText("Notice") || closed != 1 {
					t.Fatal("motion Off suppressed functional expiry")
				}
				off.Set(false)
				tt.Frame()
				click(t, tt, "Post")
				tt.Advance(time.Second)
				click(t, tt, "Dismiss Notice")
				if _, ok := tt.AccessByRole(ui.RoleStatus, "Notice"); ok {
					t.Fatal("departing toast still accessible")
				}
				tt.Advance(time.Second)
				idle(t, tt, time.Second, "closed toast")
				if closed != 2 {
					t.Fatal("native closure duplicated")
				}
				clean(t, tt)
			})
		}
	}
}

func TestToastLocaleScopeAndDefaultTimeout(t *testing.T) {
	var c *ui.Context
	var th nui.Theme
	closed := 0
	tt := tester(t, func() {
		c = ui.Current()
		root := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.FormField(root, nui.FormFieldOptions{Label: "Unrelated field", Disabled: true, Error: "Invalid"}, func(inner nui.Theme) {
			th = inner
			nui.ToastViewport(inner, nui.ToastViewportOptions{})
		})
	}, 600, 400)
	c.Post(func() {
		nui.Toast(c, th, nui.ToastOptions{Title: "Saved", Action: "Undo", OnClose: func() { closed++ }})
	})
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleButton, "Undo"); !ok || a.Disabled {
		t.Fatal("notification inherited unrelated field disabled state")
	}
	if err := tt.Focus("Dismiss Saved"); err != nil {
		t.Fatal(err)
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.Focused("关闭Saved") {
		t.Fatal("locale did not preserve and rename native close control")
	}
	click(t, tt, "关闭Saved")
	if closed != 1 {
		t.Fatal("localized close control failed")
	}
	c.Post(func() {
		nui.Toast(c, th, nui.ToastOptions{Description: "Description only", OnClose: func() { closed++ }})
	})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(4 * time.Second)
	if !tt.HasText("Description only") || closed != 1 {
		t.Fatal("zero Timeout did not use five seconds")
	}
	tt.Advance(2 * time.Second)
	if tt.HasText("Description only") || closed != 2 {
		t.Fatal("default timeout did not close once")
	}
	clean(t, tt)
}

func TestToastNativeHiddenWindowExpiresOnce(t *testing.T) {
	closed := 0
	tt := tester(t, func() {
		th, c := nui.App(nui.AppConfig{DisableAnimations: true}), ui.Current()
		nui.ToastViewport(th, nui.ToastViewportOptions{})
		nui.Button(th, "Notify", nui.ButtonOptions{}).OnClick(func() {
			nui.Toast(c, th, nui.ToastOptions{Title: "Saved", Timeout: time.Second, OnClose: func() { closed++ }})
		})
	}, 500, 350)
	click(t, tt, "Notify")
	tt.MoveTo(ui.Point{})
	tt.SetWindowHidden(true)
	tt.Advance(3 * time.Second)
	// Native scheduling chooses when a hidden window delivers the callback.
	// The wrapper promises effective expiry once, not a separate hidden timer.
	t.Logf("native callbacks while hidden: %d", closed)
	tt.SetWindowHidden(false)
	tt.Frame()
	if closed != 1 || tt.HasText("Saved") {
		t.Fatal("expired toast remained or did not close once", closed)
	}
	tt.Advance(3 * time.Second)
	if closed != 1 {
		t.Fatal("expired toast closed twice")
	}
	clean(t, tt)
}
