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
	var c *ui.Context
	var th nui.Theme
	tt := tester(t, func() {
		c, th = ui.Current(), nui.App(nui.AppConfig{DisableAnimations: true})
		nui.ToastViewport(th, func() nui.ToastViewportOptions {
			return nui.ToastViewportOptions{Position: position.Get(), Width: nui.Set(width.Get()), Slots: nui.Slots{nui.Panel: s.Radius(18)}}
		})
	}, 600, 500)
	c.Post(func() {
		nui.Toast(c, th, nui.ToastOptions{Title: "Earlier", Timeout: -1})
		nui.Toast(c, th, nui.ToastOptions{Title: "Latest", Action: "Undo", Timeout: -1})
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
