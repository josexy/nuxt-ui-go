package nui_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// redApp is the default configuration with a red primary palette.
func redApp() nui.AppConfig {
	a := nui.DefaultApp()
	pal := nui.DefaultPalettes()
	pal.Primary = nui.RedPalette()
	a.Light, a.Dark = nui.NewTokens(false, pal), nui.NewTokens(true, pal)
	return a
}

// inked counts the pixels of r within 6 of c on every channel.
func inked(tt *ui.Tester, r ui.Rect, c s.Color) int {
	return countWhere(tt.Image(), r, func(p color.RGBA) bool { return shows(p, c) })
}

func TestAppConfiguration(t *testing.T) {
	for _, kind := range []string{"signal", "getter"} {
		t.Run(kind, func(t *testing.T) {
			config := ui.NewSignalFunc(nui.DefaultApp(), nil)
			tt := tester(t, func() {
				var th nui.Theme
				if kind == "getter" {
					th = nui.App(config.Get)
				} else {
					th = nui.App(config)
				}
				nui.Button(th, "Save", nui.ButtonOptions{})
			}, 240, 80)
			p := edge(t, tt, "Save")
			n := made(tt, func() { config.Set(redApp()) })
			tt.Advance(nui.Light().Motion.Transition)
			if got, want := pixel(tt, p), nui.RedPalette().Shade(500); !shows(got, want) {
				t.Errorf("red primary: %v, want %v", got, want)
			}
			n += made(tt, func() {
				config.Update(func(a nui.AppConfig) nui.AppConfig { a.Mode = nui.DarkMode; return a })
			})
			tt.Advance(time.Second)
			if got, want := pixel(tt, p), nui.RedPalette().Shade(400); !shows(got, want) {
				t.Errorf("forced dark: %v, want the dark red primary %v", got, want)
			}
			if got := pixel(tt, ui.Point{X: 230, Y: 75}); !shows(got, nui.Dark().Background) {
				t.Errorf("the window under forced dark: %v", got)
			}
			if n != 0 {
				t.Errorf("the configuration made %d nodes", n)
			}
			clean(t, tt)
		})
	}
}

// app-theme "System switches to dark": nui and MyGo widgets restyle in
// place, and the field keeps focus and its draft.
func TestAppSystemSwitchesToDark(t *testing.T) {
	draft := ui.NewSignal("")
	checked := ui.NewSignal(true)
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			nui.Button(theme, "Save", nui.ButtonOptions{})
			ui.TextInput(draft).Label("Name").Style(s.Width(160))
			ui.Checkbox(checked, "Agree")
		})
	}, 240, 160)
	if err := tt.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Ada")
	tt.Frame()
	if n := made(tt, func() { tt.SetDark(true); tt.Advance(time.Second) }); n != 0 {
		t.Errorf("the appearance made %d nodes", n)
	}
	dark := nui.Dark()
	if got := pixel(tt, edge(t, tt, "Save")); !shows(got, dark.Primary) {
		t.Errorf("button: %v, want %v", got, dark.Primary)
	}
	box, _ := tt.AccessByRole(ui.RoleCheckBox, "Agree")
	if inked(tt, box.Bounds, dark.Primary) < 10 {
		t.Errorf("the checked box is not in the dark primary %v", dark.Primary)
	}
	if got := pixel(tt, ui.Point{X: 230, Y: 150}); !shows(got, dark.Background) {
		t.Errorf("window: %v, want %v", got, dark.Background)
	}
	if !tt.Focused("Name") || draft.Get() != "Ada" {
		t.Errorf("focused %v, draft %q", tt.Focused("Name"), draft.Get())
	}
	clean(t, tt)
}

// app-theme "A plain MyGo widget in a nui window".
func TestAppStylesMyGoWidgets(t *testing.T) {
	checked := ui.NewSignal(true)
	tt := tester(t, func() {
		nui.App(redApp())
		ui.Checkbox(checked, "Agree")
	}, 240, 80)
	box, ok := tt.AccessByRole(ui.RoleCheckBox, "Agree")
	if !ok {
		t.Fatal("no check box")
	}
	if n := inked(tt, box.Bounds, nui.RedPalette().Shade(500)); n < 10 {
		t.Errorf("%d pixels of the check box in the red primary", n)
	}
	clean(t, tt)
}

// app-theme "Larger text from the desktop".
func TestAppTextScale(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Row().Children(func() { nui.Button(theme, "Save changes", nui.ButtonOptions{}) })
	}, 400, 120)
	before := bounds(t, tt, "Save changes")
	n := made(tt, func() { tt.SetPreferences(ui.Preferences{TextScale: 1.5}) })
	after := bounds(t, tt, "Save changes")
	if n != 0 {
		t.Errorf("the text scale made %d nodes", n)
	}
	// MD: 10 DIPs of padding each side, 6 above and below, which the text
	// scale leaves; the label and its line grow 1.5 times.
	label := func(r ui.Rect) float32 { return r.W - 20 }
	// Glyph advances round apart at each size: within 3%.
	if got, want := label(after), 1.5*label(before); got < want*.97 || got > want*1.03 {
		t.Errorf("label width %v, want about %v", got, want)
	}
	if got, want := after.H, before.H+10; got != want {
		t.Errorf("height %v, want %v (line 20 → 30)", got, want)
	}
	clean(t, tt)
}

// app-theme "Muted caption": an app's element styled from the tokens
// follows the theme.
func TestThemeStyleFollowsAppearance(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Text("Caption").Style(s.FontSize(48), s.FontWeight(900), theme.Style(func(tk nui.Tokens) s.Attr { return s.TextColor(tk.Muted) }))
	}, 400, 120)
	r := bounds(t, tt, "Caption")
	if n := inked(tt, r, nui.Light().Muted); n < 20 {
		t.Errorf("%d pixels in the light muted colour", n)
	}
	if n := made(tt, func() { tt.SetDark(true); tt.Advance(time.Second) }); n != 0 {
		t.Errorf("the appearance made %d nodes", n)
	}
	if n := inked(tt, r, nui.Dark().Muted); n < 20 {
		t.Errorf("%d pixels in the dark muted colour", n)
	}
	clean(t, tt)
}

// app-theme "Clean component tree".
func TestAppCleanTree(t *testing.T) {
	config := ui.NewSignalFunc(nui.DefaultApp(), nil)
	tt := tester(t, func() {
		theme := nui.App(config)
		ui.Column().Children(func() {
			nui.Button(theme, "Save", nui.ButtonOptions{Leading: nil})
			nui.Button(theme.WithComponent(nui.ComponentButton, nui.ComponentTheme{Variant: nui.Soft}), "Soft", nui.ButtonOptions{Loading: true})
			nui.Link(theme, "Docs", nui.LinkOptions{})
			nui.Themed(theme.Derive(func(tk nui.Tokens) nui.Tokens { return nui.Dark() }), func() {
				nui.Button(theme, "Dark", nui.ButtonOptions{Avatar: &nui.AvatarOptions{Text: "AL"}})
			})
		})
	}, 320, 240)
	tt.SetDark(true)
	tt.Advance(time.Second)
	config.Set(redApp())
	tt.Advance(time.Second)
	tt.SetPreferences(ui.Preferences{TextScale: 1.25, ReduceMotion: true, HighContrast: true})
	tt.Advance(time.Second)
	clean(t, tt)
}

// A Themed subtree shows nui and MyGo elements in its theme while the rest
// of the window keeps the window's, and two windows keep their own themes.
func TestThemedSubtreeAndIndependentWindows(t *testing.T) {
	view := func(mode nui.Mode) func() {
		return func() {
			app := nui.DefaultApp()
			app.Mode = mode
			theme := nui.App(app)
			ui.Column().Style(s.Padding(10), s.Gap(12), s.Align(s.Start)).Children(func() {
				dark := theme.Derive(func(nui.Tokens) nui.Tokens { return nui.Dark() })
				nui.Themed(dark, func() {
					ui.Box().Style(s.Padding(12), s.Background(s.Palette.Background)).Label("Subtree").Children(func() {
						nui.Button(dark, "Local", nui.ButtonOptions{})
					})
				})
				ui.Text("Window")
			})
		}
	}
	first := tester(t, view(nui.LightMode), 340, 200)
	light, dark := nui.Light(), nui.Dark()
	inside := bounds(t, first, "Subtree")
	if got := pixel(first, ui.Point{X: inside.X + 2, Y: inside.Y + 2}); !shows(got, dark.Background) {
		t.Errorf("the subtree's MyGo box: %v, want the dark background %v", got, dark.Background)
	}
	if got := pixel(first, edge(t, first, "Local")); !shows(got, dark.Primary) {
		t.Errorf("the subtree's button: %v, want the dark primary %v", got, dark.Primary)
	}
	if got := pixel(first, ui.Point{X: 330, Y: 190}); !shows(got, light.Background) {
		t.Errorf("the window outside the subtree: %v, want light", got)
	}
	second := tester(t, view(nui.DarkMode), 340, 200)
	first.Frame()
	if got := pixel(first, ui.Point{X: 330, Y: 190}); !shows(got, light.Background) {
		t.Error("another window changed the first one's theme")
	}
	if got := pixel(second, ui.Point{X: 330, Y: 190}); !shows(got, dark.Background) {
		t.Errorf("the second window: %v, want dark", got)
	}
	clean(t, first)
	clean(t, second)
}

func TestAppMotionFollowsWindowOverride(t *testing.T) {
	var ctx *ui.Context
	var theme, other nui.Theme
	config := ui.NewSignalFunc(nui.DefaultApp(), nil)
	draft := ui.NewSignal("")
	tt := tester(t, func() {
		ctx = ui.Current()
		theme = nui.App(config)
		nui.Input(theme, draft, nui.InputOptions{Label: "Draft"})
	}, 300, 120)
	second := tester(t, func() { other = nui.App(nui.AppConfig{}) }, 300, 120)
	second.SetPreferences(ui.Preferences{ReduceMotion: true})
	click(t, tt, "Draft")
	tt.Type("kept")
	tt.Key(ui.Ctrl, ui.KeyA)
	check := func(reduce, off bool) {
		t.Helper()
		tt.Frame()
		m := theme.Peek().Motion
		if m.Reduce != reduce || m.Disabled != off || !other.Peek().Motion.Reduce || !tt.Focused("Draft") {
			t.Fatalf("window motion or focus changed unexpectedly: %+v, other %+v", m, other.Peek().Motion)
		}
	}
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		check(true, false)
		ctx.SetMotion(ui.MotionFull)
		check(false, false)
		a := nui.DefaultApp()
		a.Light.Motion.Reduce, a.Dark.Motion.Reduce = true, true
		config.Set(a)
		check(true, false)
		a = nui.DefaultApp()
		a.DisableAnimations = true
		config.Set(a)
		check(false, true)
		config.Set(nui.DefaultApp())
		ctx.SetMotion(ui.MotionReduced)
		tt.SetPreferences(ui.Preferences{})
		check(true, false)
		ctx.SetMotion(ui.MotionSystem)
		check(false, false)
	}
	tt.Type("replaced")
	if draft.Peek() != "replaced" {
		t.Fatal("changing motion lost the editor selection")
	}
	clean(t, tt)
	clean(t, second)
}

func TestNativeScopedRadiusAndDefaultDimming(t *testing.T) {
	for _, dark := range []bool{false, true} {
		radius := ui.NewSignal(float32(0))
		ink := s.RGB(215, 35, 93)
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{DisableAnimations: true})
			scoped := th.Derive(func(tk nui.Tokens) nui.Tokens { tk.Radius = radius.Get(); return tk })
			button := func(label string) ui.Element {
				return ui.Button(label).Style(s.Width(120), s.Height(44), s.Background(ink), s.BorderWidth(0))
			}
			ui.Column().Style(s.Padding(12), s.Gap(8), s.Background(s.Palette.Background)).Children(func() {
				button("Outside")
				nui.Themed(scoped, func() {
					button("Scoped")
					button("Square").Style(s.Radius(0))
					button("Disabled").Disabled(true)
					button("Half").Style(s.Opacity(.5))
				})
			})
		}, 240, 300)
		tt.SetDark(dark)
		corner := func(label string) color.RGBA {
			r := bounds(t, tt, label)
			return pixel(tt, ui.Point{X: r.X + 2, Y: r.Y + 2})
		}
		outside := corner("Outside")
		if !shows(corner("Scoped"), ink) || !near(corner("Disabled"), corner("Half"), 2) || shows(corner("Disabled"), ink) {
			t.Fatalf("unexpected square corners or disabled opacity in dark=%v", dark)
		}
		radius.Set(18)
		tt.Advance(time.Second)
		if shows(corner("Scoped"), ink) || !shows(corner("Square"), ink) || corner("Outside") != outside {
			t.Fatalf("scoped radius did not respect explicit corners or isolation in dark=%v", dark)
		}
		clean(t, tt)
	}
}

func TestFixedComponentThemeAndReactiveDerive(t *testing.T) {
	disabled := ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.Fixed(nui.Light()).WithComponent(nui.ComponentSkeleton, nui.ComponentTheme{})
		nui.Skeleton(th, nui.SkeletonOptions{Animate: nui.Set(false)})
		nui.Skeleton(th.Derive(func(tk nui.Tokens) nui.Tokens {
			tk.Motion.Disabled = disabled.Get()
			return tk
		}), nui.SkeletonOptions{}).Label("Reactive skeleton")
	}, 300, 160)
	disabled.Set(true)
	tt.Advance(time.Second)
	if tt.Animating() {
		t.Fatal("derived theme did not stop its animation")
	}
	disabled.Set(false)
	tt.Advance(time.Second)
	if !tt.Animating() {
		t.Fatal("derived theme stopped following its external signal")
	}
	clean(t, tt)
}
