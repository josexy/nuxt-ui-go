package nui_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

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
