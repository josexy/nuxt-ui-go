package nui_test

import (
	"runtime"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestMenuEmptyStatusAndFocusReturnKeepScroll(t *testing.T) {
	open, ink := ui.NewSignal(false), ui.NewSignal(nui.MD)
	scroll := ui.NewScrollState()
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.ScrollArea(th, nui.ScrollAreaOptions{State: scroll}, func() {
			ui.Box().Style(s.Height(200))
			anchor := nui.Button(th, "Scrolled menu", nui.ButtonOptions{})
			nui.DropdownMenu(th, anchor, open, []nui.MenuItem{{ID: "copy", Label: "Copy"}}, func() nui.MenuOptions { return nui.MenuOptions{Filter: true, Size: ink.Get()} })
			ui.Box().Style(s.Height(400))
		}).Style(s.Width(320), s.Height(220))
	}, 500, 400)
	scroll.ScrollTo(0, 150)
	tt.Frame()
	tt.UseScreenReader()
	tt.Frame()
	tt.Announcements()
	click(t, tt, "Scrolled menu")
	tt.Type("zz")
	tt.Frame()
	if !tt.HasText("No options") {
		t.Fatal("missing empty status")
	}
	tt.Announcements()
	ink.Set(nui.LG)
	tt.SetDark(true)
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatal("unchanged empty status repeated", got)
	}
	y := ui.Untrack(scroll.Y)
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Scrolled menu") || ui.Untrack(scroll.Y) != y {
		t.Fatal("Escape lost visible focus or scrolled page", y, ui.Untrack(scroll.Y))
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

func TestContextMenuNativePointAndKeyboardGeometry(t *testing.T) {
	open := ui.NewSignal(false)
	left, top := ui.NewSignal(float32(30)), ui.NewSignal(float32(30))
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Moving target", nui.ButtonOptions{}).Style(s.Position(s.Absolute), s.Left(left), s.Top(top), s.Width(180), s.Height(60))
		nui.ContextMenu(th, anchor, open, []nui.MenuItem{{ID: "copy", Label: "Copy item"}}, nui.MenuOptions{Label: "Point menu", Width: nui.Set(float32(180))})
	}, 600, 450)
	tt.RightClickAt(ui.Point{X: 60, Y: 50})
	first, _ := tt.AccessByRole(ui.RoleMenu, "Point menu")
	left.Set(320)
	top.Set(200)
	tt.Frame()
	after, _ := tt.AccessByRole(ui.RoleMenu, "Point menu")
	if first.Bounds != after.Bounds {
		t.Fatal("pointer popup followed moved target", first.Bounds, after.Bounds)
	}
	tt.Key(0, ui.KeyEscape)
	if err := tt.Focus("Moving target"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	after, _ = tt.AccessByRole(ui.RoleMenu, "Point menu")
	target := bounds(t, tt, "Moving target")
	// Keyboard context requests use the native point near the target's top,
	// rather than the bottom-edge anchor of an application-only open.
	if after.Bounds.X < target.X || after.Bounds.Y < target.Y || after.Bounds.Y > target.Y+target.H+4 || after.Bounds.X+after.Bounds.W > 600 || after.Bounds.Y+after.Bounds.H > 450 {
		t.Fatal("keyboard popup ignored current geometry", after.Bounds)
	}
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

func TestMenuKeyboardHighlightAndWindowIsolation(t *testing.T) {
	for _, level := range motionLevels {
		openA, openB := ui.NewSignal(false), ui.NewSignal(false)
		callsA, callsB := 0, 0
		makeWindow := func(open *ui.Signal[bool], calls *int) *ui.Tester {
			return tester(t, func() {
				th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
					tk.Motion.Disabled = level.off
					tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
					return tk
				})
				anchor := nui.Button(th, "Window actions", nui.ButtonOptions{})
				nui.DropdownMenu(th, anchor, open, []nui.MenuItem{{ID: "first", Label: "First command"}, {ID: "second", Label: "Second command", OnSelect: func() { *calls++ }}}, nui.MenuOptions{})
			}, 500, 300, ui.TesterOptions{ReduceMotion: level.desktop})
		}
		a, b := makeWindow(openA, &callsA), makeWindow(openB, &callsB)
		click(t, a, "Window actions")
		click(t, b, "Window actions")
		a.Advance(time.Second)
		b.Advance(time.Second)
		first := pixel(a, edge(t, a, "First command"))
		second := pixel(a, edge(t, a, "Second command"))
		a.Key(0, ui.KeyDown)
		a.Advance(time.Second)
		if first == second || pixel(a, edge(t, a, "Second command")) != first || pixel(a, edge(t, a, "First command")) != second {
			t.Fatal("keyboard highlight did not settle on second row", level.name)
		}
		a.Key(0, ui.KeyEnter)
		a.Advance(time.Second)
		b.Frame()
		if openA.Peek() || !openB.Peek() || callsA != 1 || callsB != 0 || !a.Focused("Window actions") {
			t.Fatal("menu state or actions crossed windows", level.name)
		}
		b.Key(0, ui.KeyEscape)
		b.Advance(time.Second)
		clean(t, a)
		clean(t, b)
	}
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

func TestDisabledFieldClosesDetachedPopups(t *testing.T) {
	for _, kind := range []string{"SelectMenu", "DropdownMenu", "ContextMenu", "Popover"} {
		t.Run(kind, func(t *testing.T) {
			disabled, open, value := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("")
			events := 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				nui.FormField(th, func() nui.FormFieldOptions {
					return nui.FormFieldOptions{Disabled: disabled.Get()}
				}, func(inner nui.Theme) {
					notify := func(bool) { events++ }
					if kind == "SelectMenu" {
						nui.SelectMenu(inner, value, []nui.ListboxItem{{ID: "a", Label: "Alpha"}}, nui.SelectMenuOptions{
							Label: "Choice", Open: open, OnOpenChange: notify,
						})
						return
					}
					anchor := nui.Button(inner, "Choice", nui.ButtonOptions{})
					choose := func() { value.Set("a") }
					items := []nui.MenuItem{{ID: "a", Label: "Alpha", OnSelect: choose}}
					opts := nui.MenuOptions{OnOpenChange: notify}
					switch kind {
					case "DropdownMenu":
						nui.DropdownMenu(inner, anchor, open, items, opts)
					case "ContextMenu":
						nui.ContextMenu(inner, anchor, open, items, opts)
					case "Popover":
						nui.Popover(inner, anchor, open, nui.PopoverOptions{Dismissible: nui.Set(false)}, func() {
							nui.Button(inner, "Alpha", nui.ButtonOptions{}).OnClick(choose)
						})
					}
				})
			}, 420, 340)
			open.Set(true)
			tt.Frame()
			if !tt.HasText("Alpha") || kind == "SelectMenu" && !tt.Focused("Search Choice") {
				t.Fatal("popup did not open", tt.Texts())
			}
			disabled.Set(true)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			open.Set(true)
			tt.Frame()
			if open.Peek() || tt.HasText("Alpha") || events != 0 || value.Peek() != "" {
				t.Fatalf("disabled field: open=%v events=%d value=%q texts=%v", open.Peek(), events, value.Peek(), tt.Texts())
			}
			clean(t, tt)
		})
	}
}
