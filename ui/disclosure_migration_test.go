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

func TestCollapsibleNativeBindingFocusAndKeptEditor(t *testing.T) {
	open, keep, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	label, draft := ui.NewSignal("Details"), ui.NewSignal("Original")
	builds, changes := 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Collapsible(th, open, func() nui.CollapsibleOptions {
			return nui.CollapsibleOptions{Label: label.Get(), KeepMounted: keep.Get(), Disabled: disabled.Get(), OnChange: func(bool) { changes++ }}
		}, func(th nui.Theme) { builds++; nui.Input(th, draft, nui.InputOptions{Label: "Draft"}) }).Style(s.Width(350), s.Height(320))
	}, 500, 400)
	if r := bounds(t, tt, "Details"); r.H > 80 {
		t.Fatalf("closed trigger stretched across panel: %+v", r)
	}
	click(t, tt, "Details")
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	keep.Set(true)
	label.Set("More details")
	tt.SetDark(true)
	tt.Frame()
	if builds != 1 || !tt.Focused("Draft") {
		t.Fatal("presentation/mounting option replaced the editor")
	}
	tt.Type("Kept")
	open.Set(false)
	tt.Frame()
	if !tt.Focused("More details") || changes != 1 || builds != 1 {
		t.Fatal("program collapse lost focus or notified")
	}
	if _, ok := tt.AccessNamed("Draft"); ok {
		t.Fatal("kept hidden editor remained accessible")
	}
	tt.Key(0, ui.KeySpace)
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft.Peek() != "Original" || builds != 1 || changes != 2 {
		t.Fatal("kept editor lost its native undo history")
	}
	disabled.Set(true)
	tt.Frame()
	if a, _ := tt.AccessByRole(ui.RoleTextField, "Draft"); a.Disabled {
		t.Fatal("header disabled the body")
	}
	open.Set(false)
	keep.Set(false)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	click(t, tt, "More details")
	if builds != 2 || changes != 3 {
		t.Fatal("unmounted content did not rebuild once")
	}
	clean(t, tt)
}

func TestCollapsibleNativeRevealAndInertExit(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, l := range motionLevels {
			t.Run(fmt.Sprintf("%v/%s", dark, l.name), func(t *testing.T) {
				open, off := ui.NewSignal(false), ui.NewSignal(false)
				builds, cleaned, actions := 0, 0, 0
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
						tk.Motion.Reduce = tk.Motion.Reduce || l.reduce
						tk.Motion.Disabled = tk.Motion.Disabled || l.off || off.Get()
						return tk
					})
					nui.Collapsible(th, open, nui.CollapsibleOptions{Label: "Details"}, func(th nui.Theme) {
						builds++
						ui.OnCleanup(func() { cleaned++ })
						nui.Button(th, "Inside", nui.ButtonOptions{}).OnClick(func() { actions++ })
						ui.Box().Style(s.Height(100))
					}).Style(s.Width(300))
				}, 450, 350, ui.TesterOptions{ReduceMotion: l.desktop})
				tt.SetDark(dark)
				click(t, tt, "Details")
				first := slices.Clone(tt.Image().Pix)
				tt.Advance(40 * time.Millisecond)
				if l.name == "full" && bytes.Equal(first, tt.Image().Pix) {
					t.Fatal("Full reveal did not animate")
				}
				if (l.reduced() || l.off) && !bytes.Equal(first, tt.Image().Pix) {
					t.Fatal("Reduced/Off reveal changed after its first frame")
				}
				tt.Advance(time.Second)
				click(t, tt, "Inside")
				at := bounds(t, tt, "Inside").Center()
				open.Set(false)
				tt.Frame()
				if !tt.Focused("Details") || cleaned != 1 {
					t.Fatal("close did not restore focus and release content")
				}
				if _, ok := tt.AccessNamed("Inside"); ok {
					t.Fatal("departing child accessible")
				}
				tt.ClickAt(at)
				if actions != 1 {
					t.Fatal("departing child accepted input")
				}
				open.Set(true)
				tt.Frame()
				tt.Advance(time.Second)
				if builds != 2 {
					t.Fatal("reopen duplicated or retained the old owner")
				}
				off.Set(true)
				tt.Frame()
				open.Set(false)
				tt.Frame()
				idle(t, tt, time.Second, "disclosure at Off")
				clean(t, tt)
			})
		}
	}
}

func TestAccordionNativeKeysControlledRulesAndStableIDs(t *testing.T) {
	open := ui.NewSignalFunc([]string{}, slices.Equal)
	multiple, collapsible, keep := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	draft := ui.NewSignal("Draft")
	builds, changes := 0, 0
	items := ui.NewSignalFunc([]nui.AccordionItem{
		{ID: "a", Label: "Alpha", Content: func(th nui.Theme) { builds++; nui.Input(th, draft, nui.InputOptions{Label: "Alpha draft"}) }},
		{ID: "b", Label: "Disabled", Disabled: true},
		{ID: "c", Label: "Charlie", Content: func(nui.Theme) { ui.Text("Charlie body") }},
	}, nil)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Accordion(th, open, items, func() nui.AccordionOptions {
			return nui.AccordionOptions{Multiple: multiple.Get(), Collapsible: nui.Set(collapsible.Get()), KeepMounted: keep.Get(), OnChange: func() { changes++ }}
		}).Style(s.Width(350))
	}, 500, 400)
	click(t, tt, "Alpha")
	tt.Key(0, ui.KeySpace)
	if !slices.Equal(open.Peek(), []string{"a"}) || changes != 1 {
		t.Fatal("non-collapsible single section closed or notified")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Charlie") {
		t.Fatal("native arrow did not skip disabled header")
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(open.Peek(), []string{"c"}) || changes != 2 {
		t.Fatal("single selection did not replace the open section")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "Alpha draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	next := slices.Clone(items.Peek())
	next[0].Label = "Renamed"
	slices.Reverse(next)
	items.Set(next)
	tt.SetDark(true)
	tt.Frame()
	if !tt.Focused("Alpha draft") || builds != 1 {
		t.Fatal("stable item key lost editor")
	}
	tt.Type("Preserved")
	multiple.Set(true)
	tt.Frame()
	click(t, tt, "Charlie")
	if !slices.Equal(open.Peek(), []string{"a", "c"}) || changes != 4 {
		t.Fatalf("multiple mode %v, changes %d", open.Peek(), changes)
	}
	click(t, tt, "Renamed")
	if !slices.Equal(open.Peek(), []string{"c"}) || changes != 5 {
		t.Fatal("multiple mode incorrectly used single Collapsible restriction")
	}
	open.Set([]string{"a", "c"})
	multiple.Set(false)
	tt.Frame()
	if len(open.Peek()) != 2 || changes != 5 {
		t.Fatal("presentation normalized app state or notified")
	}
	if _, ok := tt.AccessNamed("Charlie body"); ok {
		t.Fatal("single mode displayed two panels")
	}
	clean(t, tt)
}

func TestAccordionFocusBeforeCloseAndAfterItemRemoval(t *testing.T) {
	open := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	draft := ui.NewSignal("Draft")
	first := nui.AccordionItem{ID: "a", Label: "Alpha", Content: func(th nui.Theme) { nui.Input(th, draft, nui.InputOptions{Label: "Editor"}) }}
	items := ui.NewSignalFunc([]nui.AccordionItem{first, {ID: "b", Label: "Beta"}}, nil)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Accordion(th, open, items, nui.AccordionOptions{}).Style(s.Width(300))
	}, 500, 350)
	click(t, tt, "Editor")
	open.Set(nil)
	tt.Frame()
	if !tt.Focused("Alpha") {
		t.Fatal("external close lost focus")
	}
	open.Set([]string{"a"})
	tt.Frame()
	click(t, tt, "Editor")
	items.Set([]nui.AccordionItem{{ID: "b", Label: "Beta"}})
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Beta") || !slices.Equal(open.Peek(), []string{"a"}) {
		t.Fatal("removed item lost focus or erased durable open ID")
	}
	items.Set([]nui.AccordionItem{first, {ID: "b", Label: "Beta"}})
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleTextField, "Editor"); !ok || a.Value != "Draft" {
		t.Fatalf("returning ID did not reopen: %#v", a)
	}
	click(t, tt, "Editor")
	without := first
	without.Content = nil
	items.Set([]nui.AccordionItem{without, {ID: "b", Label: "Beta"}})
	tt.Frame()
	if !tt.Focused("Alpha") {
		t.Fatal("removing content lost focus before hiding it")
	}
	without.Disabled = true
	items.Set([]nui.AccordionItem{without, {ID: "b", Label: "Beta"}})
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Beta") {
		t.Fatal("disabling a focused header lost a usable focus target")
	}
	clean(t, tt)
}
