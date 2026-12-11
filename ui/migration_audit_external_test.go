package nui_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// This is the mounted-element example in docs/inputs.md. Keep its focus
// behavior and docs/compatibility.md aligned if the native contract changes.
func TestElementFocusPreventScrollAndOrdinaryReveal(t *testing.T) {
	for _, prevent := range []bool{true, false} {
		t.Run(fmt.Sprint(prevent), func(t *testing.T) {
			var target ui.Element
			scroll := ui.NewScrollState()
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{})
				nui.ScrollArea(th, nui.ScrollAreaOptions{State: scroll}, func() {
					ui.Box().Style(s.Height(40)).Focusable().Label("Cell").Ref(&target)
					ui.Box().Style(s.Height(900))
				}).Style(s.Height(200), s.Width(300))
			}, 400, 300)
			scroll.ScrollTo(0, 300)
			tt.Frame()
			target.Focus(ui.FocusOptions{PreventScroll: prevent})
			tt.Frame()
			want := float32(0)
			if prevent {
				want = 300
			}
			if !tt.Focused("Cell") || ui.Untrack(scroll.Y) != want {
				t.Fatalf("focus=%v offset=%v want %v; update docs/inputs.md and docs/compatibility.md", tt.Focused("Cell"), ui.Untrack(scroll.Y), want)
			}
			clean(t, tt)
		})
	}
}

func TestTicketsBelongToTheirState(t *testing.T) {
	a, b := nui.NewFormState(), nui.NewFormState()
	ta, tb := a.BeginAsync(), b.BeginAsync()
	if b.CompleteAsync(ta, nil) || a.CompleteAsync(tb, nil) {
		t.Fatal("foreign form ticket accepted")
	}
	if !a.CompleteAsync(ta, nil) || !b.CompleteAsync(tb, nil) {
		t.Fatal("foreign ticket attempt consumed an owned request")
	}
}

func TestReadOnlyControlsReportReadOnly(t *testing.T) {
	text := ui.NewSignal("Retained")
	number := ui.NewSignal(2.0)
	tags := ui.NewSignalFunc([]string{"Go"}, slices.Equal)
	rating := ui.NewSignal(3)
	readOnly := ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Children(func() {
			nui.Input(th, text, func() nui.InputOptions { return nui.InputOptions{Label: "Input", ReadOnly: readOnly.Get()} })
			nui.Textarea(th, text, func() nui.TextareaOptions { return nui.TextareaOptions{Label: "Textarea", ReadOnly: readOnly.Get()} })
			nui.InputNumber(th, number, func() nui.InputNumberOptions {
				return nui.InputNumberOptions{Label: "Number", ReadOnly: readOnly.Get()}
			})
			nui.InputTags(th, tags, func() nui.InputTagsOptions { return nui.InputTagsOptions{Label: "Tags", ReadOnly: readOnly.Get()} })
			nui.InputMenu(th, text, []nui.Option[string]{{Value: "Retained", Label: "Retained"}}, func() nui.InputMenuOptions { return nui.InputMenuOptions{Label: "Menu", ReadOnly: readOnly.Get()} })
			nui.InputRating(th, rating, func() nui.InputRatingOptions {
				return nui.InputRatingOptions{Label: "Rating", ReadOnly: readOnly.Get()}
			})
		})
	}, 500, 600)
	for _, locked := range []bool{true, false} {
		readOnly.Set(locked)
		tt.Frame()
		for _, name := range []string{"Input", "Textarea", "Number", "Tags", "Menu", "Rating"} {
			a, ok := tt.AccessNamed(name)
			if !ok || a.ReadOnly != locked || !a.Focusable || a.Disabled {
				t.Fatalf("%s read-only=%v: %+v", name, locked, a)
			}
		}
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
