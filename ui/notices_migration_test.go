package nui_test

import (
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
