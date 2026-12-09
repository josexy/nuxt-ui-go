//go:build nui_legacy

package nui_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestModalTooltipAndToastDefaults(t *testing.T) {
	open, full := true, true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Full", Fullscreen: full, Overlay: nui.Set(false)}, func(nui.Theme) { ui.Text(c, "Body") })
	}, 600, 400)
	tt.Advance(time.Second) // Measure after the 200 ms scale-in settles.
	if r := bounds(t, tt, "Full"); r.X != 0 || r.Y != 0 || r.W != 600 || r.H != 400 {
		t.Fatalf("fullscreen panel = %v", r)
	}
	full = false
	tt.Frame()
	if r := bounds(t, tt, "Full"); r.W != 512 || r.H >= 400 {
		t.Fatalf("normal panel = %v", r)
	}
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("transparent overlay broke dismissal")
	}
	placements := []nui.Placement{nui.BottomStart, nui.BottomCenter, nui.BottomEnd, nui.TopStart, nui.TopCenter, nui.TopEnd, nui.LeftStart, nui.LeftCenter, nui.LeftEnd, nui.RightStart, nui.RightCenter, nui.RightEnd}
	for _, placement := range placements {
		tipOpen := true
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			a := nui.Button(c, th, "Anchor", nui.ButtonOptions{}).Absolute().Left(250).Top(200).Size(100, 40)
			nui.Tooltip(c, th, a, "Help", nui.TooltipOptions{Open: &tipOpen, Placement: nui.Set(placement), Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Panel {
					e.Label("Tip panel")
				}
			}})
		}, 600, 500)
		a, p := bounds(t, tt, "Anchor"), bounds(t, tt, "Tip panel")
		switch placement {
		case nui.BottomStart, nui.BottomCenter, nui.BottomEnd:
			if p.Y != a.Y+a.H+8 {
				t.Fatalf("bottom placement %v: %v", placement, p)
			}
		case nui.TopStart, nui.TopCenter, nui.TopEnd:
			if p.Y+p.H != a.Y-8 {
				t.Fatalf("top placement %v: %v", placement, p)
			}
		case nui.LeftStart, nui.LeftCenter, nui.LeftEnd:
			if p.X+p.W != a.X-8 {
				t.Fatalf("left placement %v: %v", placement, p)
			}
		case nui.RightStart, nui.RightCenter, nui.RightEnd:
			if p.X != a.X+a.W+8 {
				t.Fatalf("right placement %v: %v", placement, p)
			}
		}
	}
	tt = ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() { nui.Toast(c, th, nui.ToastOptions{Title: "Saved"}) })
		nui.ToastViewport(c, th, nui.ToastViewportOptions{})
	}, 600, 400)
	click(t, tt, "Notify")
	tt.Move(0, 0)
	tt.Advance(4500 * time.Millisecond)
	if !tt.HasText("Saved") {
		t.Fatal("toast expired before five seconds")
	}
	tt.Advance(time.Second)
	if tt.HasText("Saved") {
		t.Fatal("default toast did not expire")
	}
}

func TestModalNestedSelectAndFocusRestoration(t *testing.T) {
	var open bool
	selected := "one"
	options := []nui.Option[string]{{Value: "one", Label: "First"}, {Value: "two", Label: "Second"}}
	selectState := submittedSelect(options)
	tt := ui.NewTester(func(c *ui.Context) {
		s := nui.Window(c, nui.Light())
		ui.Column(c).Padding(16).Children(func() {
			nui.Button(c.Key("open"), s, "Open dialog", nui.ButtonOptions{}).OnClick(func() { open = true })
			nui.Modal(c.Key("dialog"), s, &open, "Dialog", func(inner nui.Theme) {
				nui.Select(c.Key("choice"), inner, &selected, selectState, nui.SelectOptions{Label: "Dialog select"}).FillWidth()
				nui.Button(c, inner, "Close", nui.ButtonOptions{}).OnClick(func() { open = false })
			})
		})
	}, 600, 420)
	click(t, tt, "Open dialog")
	click(t, tt, "Dialog select")
	if !tt.HasText("Second") {
		t.Fatal("nested popup not open")
	}
	tt.Key(0, ui.KeyEscape)
	if !open || tt.HasText("Second") {
		t.Fatal("Escape must close only the select first")
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Open dialog") {
		t.Fatalf("dialog open=%v, trigger focus=%v", open, tt.Focused("Open dialog"))
	}
	click(t, tt, "Open dialog")
	click(t, tt, "Close")
	tt.Frame()
	if open {
		t.Fatal("dialog did not close after recreation")
	}
}

func TestPopoverNestedDismissAndEdgePosition(t *testing.T) {
	search := nui.SearchState{}
	open := false
	dialog := false
	chosen := "a"
	outside := 0
	selectState := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Option A"}, {Value: "b", Label: "Option B"}})
	search.SetOptions(nil)
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Fill().Padding(12).Children(func() {
			nui.Button(c, theme, "Outside", nui.ButtonOptions{}).OnClick(func() { outside++ })
			nui.Button(c, theme, "Dialog", nui.ButtonOptions{}).OnClick(func() { dialog = true })
			ui.Box(c).Grow(1)
			anchor := nui.Button(c, theme, "Details", nui.ButtonOptions{}).OnClick(func() { open = !open })
			nui.Popover(c, theme, anchor, &open, nui.PopoverOptions{Label: "Details panel", Width: nui.Set(float32(230))}, func(inner nui.Theme) {
				ui.Text(c, "Popover content")
				nui.Button(c, inner, "Dismiss", nui.ButtonOptions{}).OnClick(func() { open = false })
			})
			nui.Modal(c, theme, &dialog, "Nested dialog", func(inner nui.Theme) {
				nui.InputMenu(c, inner, &search, nui.InputMenuOptions{Label: "Empty search"})
				nui.Select(c, inner, &chosen, selectState, nui.SelectOptions{Label: "Nested select"})
			})
		})
	}, 500, 380)
	click(t, tt, "Details")
	r := bounds(t, tt, "Details panel")
	if r.Y+r.H > 380 || r.Y < 0 {
		t.Fatalf("edge popup %v", r)
	}
	click(t, tt, "Outside")
	if open || outside != 1 {
		t.Fatal("outside press should dismiss and reach target")
	}
	click(t, tt, "Details")
	click(t, tt, "Dismiss")
	tt.Key(0, ui.KeyEnter)
	if !open {
		t.Fatal("popover focus was not restored to opener")
	}
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "Dialog")
	click(t, tt, "Empty search")
	tt.Type("missing")
	// Without options, the query cannot match anything: "No data" (D10).
	if !tt.HasText("No data") {
		t.Fatal("nested empty search hidden")
	}
	tt.Key(0, ui.KeyEscape)
	if !dialog || tt.HasText("No data") {
		t.Fatal("empty search Escape must close only the child popup")
	}
	click(t, tt, "Nested select")
	tt.Key(0, ui.KeyEscape)
	if !dialog {
		t.Fatal("nested select closed dialog")
	}
	tt.Key(0, ui.KeyEscape)
	if dialog {
		t.Fatal("dialog Escape")
	}
}

func TestPopoverSidePlacement(t *testing.T) {
	for _, placement := range []nui.Placement{nui.RightStart, nui.LeftStart} {
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			theme := nui.App(c, nui.AppConfig{})
			ui.Box(c).Fill().Center().Children(func() {
				anchor := nui.Button(c, theme, "Anchor", nui.ButtonOptions{})
				nui.Popover(c, theme, anchor, &open, nui.PopoverOptions{Label: "Panel", Placement: placement, Width: nui.Set(float32(140))}, func(inner nui.Theme) {
					ui.Text(c, "Side popup content").Height(80)
				})
			})
		}, 600, 360)
		a, p := bounds(t, tt, "Anchor"), bounds(t, tt, "Panel")
		if p.Y != a.Y || (placement == nui.RightStart && p.X < a.X+a.W) || (placement == nui.LeftStart && p.X+p.W > a.X) {
			t.Fatalf("placement %v: anchor=%v panel=%v", placement, a, p)
		}
	}
}

func TestDropdownMenuSizesAndDescriptionAlignment(t *testing.T) {
	for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			var state nui.MenuState
			state.SetItems([]nui.MenuItem{{ID: "heading", Kind: nui.MenuLabel, Label: "Heading", Description: "Group description", Avatar: &nui.AvatarOptions{Alt: "Group avatar"}}, {ID: "rich", Label: "Rich action", Description: "Second line", Icon: lucide.Info(), Shortcut: "Ctrl+K"}, {ID: "plain", Label: "Plain action"}})
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				th.Motion.Reduce = true
				a := nui.Button(c, th, "Actions", nui.ButtonOptions{}).Absolute().Left(20).Top(20)
				leadingIndex := 0
				nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{Size: size, Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Leading {
						e.Label(fmt.Sprintf("Leading %d", leadingIndex))
						leadingIndex++
					}
					if slot == nui.Trailing {
						e.Label("Keys")
					}
				}})
			}, 460, 380)
			click(t, tt, "Actions")
			row, icon, keys := bounds(t, tt, "Rich action"), bounds(t, tt, "Leading 1"), bounds(t, tt, "Keys")
			pad := []float32{4, 6, 6, 8, 8}[i]
			line := []float32{16, 16, 20, 20, 24}[i]
			if row.H != 2*line+2*pad || keys.Y != row.Y+pad || keys.H != line || icon.Y != row.Y+pad {
				t.Fatalf("description alignment: row=%+v keys=%+v icon=%+v", row, keys, icon)
			}
			if got := bounds(t, tt, "Plain action").H; got != line+2*pad {
				t.Fatalf("plain row height %v", got)
			}
			if got := bounds(t, tt, "Leading 0").W; got != line {
				t.Fatalf("heading avatar diameter %v", got)
			}
		})
	}
}

func TestDropdownMenuLoopCheckedAndCallbacks(t *testing.T) {
	var state nui.MenuState
	checked, loop, swap, disabled := false, false, false, false
	selected, updated, triggerClicks := 0, 0, 0
	var opens []bool
	var submit func()
	submit = func() {
		items := []nui.MenuItem{{ID: "first", Label: "First"}, {ID: "disabled", Label: "Disabled item", Disabled: true}, {ID: "check", Label: "Pinned", Checked: nui.Set(checked), Close: nui.Set(false), OnCheckedChange: func(v bool) { checked = v; updated++; submit() }, OnSelect: func() { selected++ }}, {ID: "last", Label: "Last"}}
		if swap {
			items[0], items[2] = items[2], items[0]
		}
		state.SetItems(items)
	}
	submit()
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			a := nui.Button(c.Key("anchor"), th, "Actions", nui.ButtonOptions{}).OnClick(func() { triggerClicks++ })
			nui.DropdownMenu(c.Key("menu"), th, a, &state, nui.MenuOptions{Loop: loop, Disabled: disabled, OnOpenChange: func(v bool) { opens = append(opens, v) }})
			nui.Button(c.Key("after"), th, "After", nui.ButtonOptions{})
		})
	}, 500, 400)
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("First") {
		t.Fatal("default navigation wrapped")
	}
	loop = true
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("Last") {
		t.Fatal("Loop did not wrap")
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeySpace)
	if !checked || !state.Open || updated != 1 || selected != 1 {
		t.Fatalf("checked/open/events: %v/%v/%d/%d", checked, state.Open, updated, selected)
	}
	swap = true
	submit()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if checked || updated != 2 || selected != 2 || !tt.Focused("Pinned") {
		t.Fatal("stable checked action lost focus or emitted twice")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Open || !tt.Focused("Actions") || !slices.Equal(opens, []bool{true, false}) || triggerClicks != 1 {
		t.Fatalf("close/trigger notifications: %v %d", opens, triggerClicks)
	}
	state.Open = true
	tt.Frame()
	state.Open = false
	tt.Frame()
	if !tt.Focused("Actions") || len(opens) != 2 {
		t.Fatal("external close did not restore focus or emitted interaction")
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Actions")
	if state.Open || triggerClicks != 1 {
		t.Fatal("disabled trigger activated")
	}
}

func TestDropdownMenuFilterAndExternalUpdates(t *testing.T) {
	var state nui.MenuState
	query := ""
	ignored, filter := false, true
	changes, selections := 0, 0
	var opens []bool
	state.SetItems([]nui.MenuItem{{ID: "label", Label: "Workspace", Kind: nui.MenuLabel}, {ID: "alpha", Label: "Alpha", Description: "first project"}, {ID: "blocked", Label: "Blocked", Description: "copy", Disabled: true}, {ID: "copy", Label: "Duplicate", Description: "copy project", OnSelect: func() {
		selections++
	}}, {ID: "export", Label: "Export", Children: []nui.MenuItem{{ID: "csv", Label: "CSV"}, {ID: "json", Label: "JSON"}}, Content: &nui.MenuContentOptions{Filter: true, FilterInput: &nui.InputOptions{Label: "Export search"}}}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			a := nui.Button(c.Key("anchor"), th, "Actions", nui.ButtonOptions{})
			nui.DropdownMenu(c.Key("menu"), th, a, &state, nui.MenuOptions{Filter: filter, SearchTerm: &query, FilterFields: []string{"label", "description"}, IgnoreFilter: ignored, FilterInput: &nui.InputOptions{Label: "Action search", Clearable: true}, OnSearchTermChange: func(string) { changes++ }, OnOpenChange: func(v bool) { opens = append(opens, v) }})
			nui.Button(c.Key("after"), th, "After", nui.ButtonOptions{})
		})
	}, 520, 440)
	click(t, tt, "Actions")
	if !tt.Focused("Action search") {
		t.Fatal("filter did not receive initial focus")
	}
	tt.Type("copy")
	if query != "copy" || changes != 1 || tt.HasText("Alpha") || !tt.HasText("Duplicate") {
		t.Fatalf("filter query=%q changes=%d texts=%v", query, changes, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if selections != 1 || state.Open {
		t.Fatal("Enter did not skip disabled match")
	}
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyEscape)
	if query != "" || !state.Open || changes != 2 {
		t.Fatal("Escape did not clear only the query")
	}
	tt.Type("unmatched")
	if !tt.HasText("No matching data") || tt.HasText("Workspace") {
		t.Fatal("filtered empty state retained structural items")
	}
	ignored = true
	tt.Frame()
	if !tt.HasText("Alpha") {
		t.Fatal("external filtering ignored the supplied collection")
	}
	query = ""
	ignored = false
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Type("exp")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Export search") {
		t.Fatal("submenu filter did not receive keyboard focus")
	}
	tt.Type("json")
	tt.Key(0, ui.KeyEscape)
	if !state.Open || !tt.HasText("CSV") {
		t.Fatal("submenu Escape failed to clear query")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Export") || tt.HasText("JSON") {
		t.Fatal("submenu Escape did not return focus")
	}
	query = "first"
	tt.Frame()
	if !tt.Focused("Action search") || tt.HasText("Export") {
		t.Fatal("external filter removal did not repair focus")
	}
	filter = false
	tt.Frame()
	filter = true
	tt.Frame()
	if !tt.Focused("Action search") {
		t.Fatal("filter re-enable did not restore input focus")
	}
	tt.Key(0, ui.KeyTab)
	if state.Open || !tt.Focused("After") {
		t.Fatal("filter Tab did not leave the menu")
	}
	if !slices.Equal(opens, []bool{true, false, true, false}) {
		t.Fatalf("open notifications=%v", opens)
	}
}

func TestDropdownMenuOutsideAndEmptyDismissal(t *testing.T) {
	var state nui.MenuState
	outside, changes := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			a := nui.Button(c.Key("trigger"), th, "Actions", nui.ButtonOptions{})
			nui.DropdownMenu(c.Key("menu"), th, a, &state, nui.MenuOptions{OnOpenChange: func(bool) { changes++ }})
			nui.Button(c.Key("outside"), th, "Outside", nui.ButtonOptions{}).Margin(180, 0, 0, 0).OnClick(func() { outside++ })
		})
	}, 500, 400)
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyEscape)
	if state.Open || !tt.Focused("Actions") || changes != 2 {
		t.Fatalf("empty dismissal %v/%d", state.Open, changes)
	}
	state.SetItems([]nui.MenuItem{{ID: "first", Label: "First"}})
	click(t, tt, "Actions")
	click(t, tt, "Outside")
	if state.Open || outside != 1 || changes != 4 || !tt.Focused("Outside") {
		t.Fatalf("outside dismissal %v/%d/%d", state.Open, outside, changes)
	}
	tt.Advance(time.Second)
	if changes != 4 || tt.FramePending() {
		t.Fatal("closed menu did not settle")
	}
}

func TestDropdownMenuFilterHoverKeepsEditorAndChildFocus(t *testing.T) {
	var state nui.MenuState
	state.SetItems([]nui.MenuItem{{ID: "first", Label: "Alpha"}, {ID: "child", Label: "Export", Children: []nui.MenuItem{{ID: "csv", Label: "CSV"}, {ID: "json", Label: "JSON"}}, Content: &nui.MenuContentOptions{Filter: true, FilterInput: &nui.InputOptions{Label: "Child search"}}}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		a := nui.Button(c, th, "Actions", nui.ButtonOptions{}).Absolute().Left(20).Top(20)
		nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{Filter: true, FilterInput: &nui.InputOptions{Label: "Root search"}})
	}, 560, 400)
	click(t, tt, "Actions")
	r := bounds(t, tt, "Export")
	tt.Move(r.X+3, r.Y+3)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Child search") || !tt.Focused("Root search") {
		t.Fatal("hover opening stole filter focus")
	}
	tt.Type("al")
	if state.Query != "al" || tt.HasText("Export") || tt.HasText("Child search") {
		t.Fatalf("hover disrupted filtering: query=%q texts=%v", state.Query, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyDown)
	tt.Type("exp")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Child search") {
		t.Fatal("keyboard submenu did not focus its filter")
	}
}

func TestDropdownMenuLoadingIconsStylesAndDarkRTL(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			var state nui.MenuState
			loading := true
			calls := 0
			submit := func() {
				state.SetItems([]nui.MenuItem{{ID: "action", Label: "项目操作与很长的中文名称", Description: "描述需要在有限的宽度中省略", Loading: loading, Icon: lucide.Info(), Avatar: &nui.AvatarOptions{Alt: "Hidden avatar"}, Checked: nui.Set(true), Close: nui.Set(false), OnSelect: func() {
					calls++
				}, UI: nui.Styles{nui.Indicator: {Foreground: nui.Set(ui.RGB(255, 0, 255))}}}})
			}
			submit()
			tt := ui.NewTester(func(c *ui.Context) {
				mode := nui.LightMode
				if dark {
					mode = nui.DarkMode
				}
				th := nui.App(c, nui.AppConfig{Mode: mode})
				th.Motion.Disabled = true
				a := nui.Button(c, th, "Actions", nui.ButtonOptions{}).Absolute().Right(12).Top(12)
				nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{Size: nui.XL, Width: nui.Set(float32(500)), CheckedIcon: lucide.Heart(), LoadingIcon: lucide.RefreshCw(), Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Panel {
						e.Label("Panel")
					}
					if slot == nui.Indicator {
						e.Label("Checked icon")
					}
					if slot == nui.Leading {
						e.Label("Leading icon")
					}
				}})
			}, 280, 280)
			tt.SetDirection(ui.RightToLeft)
			tt.SetPreferences(ui.Preferences{TextScale: 1.5})
			click(t, tt, "Actions")
			panel, row, icon := bounds(t, tt, "Panel"), bounds(t, tt, "项目操作与很长的中文名称"), bounds(t, tt, "Leading icon")
			if panel.X < 0 || panel.X+panel.W > 280 || panel.W > 256 || icon.W != 36 || row.H != 88 || tt.HasText("Hidden avatar") {
				t.Fatalf("narrow RTL scale: panel=%v row=%v icon=%v", panel, row, icon)
			}
			checked := bounds(t, tt, "Checked icon")
			if checked.X >= icon.X {
				t.Fatal("RTL did not put trailing indicator on the left")
			}
			pink := false
			for y := int(checked.Y); y < int(checked.Y+checked.H); y++ {
				for x := int(checked.X); x < int(checked.X+checked.W); x++ {
					p := tt.Image().RGBAAt(x, y)
					if p.R == 255 && p.G == 0 && p.B == 255 {
						pink = true
					}
				}
			}
			if !pink {
				t.Fatal("per-item indicator color did not render")
			}
			tt.Key(0, ui.KeyEnter)
			if calls != 1 || !state.Open {
				t.Fatal("loading item incorrectly blocked selection")
			}
			loading = false
			submit()
			tt.Frame()
			if !tt.Focused("项目操作与很长的中文名称") {
				t.Fatal("loading update lost action focus")
			}
		})
	}
}

func TestDropdownMenuDisablingOpenAncestorRepairsFocus(t *testing.T) {
	var state nui.MenuState
	items := []nui.MenuItem{{ID: "child", Label: "Export", Disabled: false, Children: []nui.MenuItem{{ID: "csv", Label: "CSV"}}}, {ID: "other", Label: "Other"}}
	state.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		a := nui.Button(c, th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{})
	}, 500, 400)
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("CSV") {
		t.Fatal("child did not open")
	}
	items[0].Disabled = true
	state.SetItems(items)
	tt.Frame()
	if !state.Open || tt.HasText("CSV") || !tt.Focused("Other") {
		t.Fatal("disabling an open ancestor did not repair focus within the remaining menu")
	}
}

func TestContextMenuPointerRepositionAndControlledReopen(t *testing.T) {
	var state nui.MenuState
	var changes []bool
	actions := 0
	state.SetItems([]nui.MenuItem{{ID: "first", Label: "First"}, {ID: "second", Label: "Second", OnSelect: func() {
		actions++
	}}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		target := nui.Button(c.Key("target"), th, "Target", nui.ButtonOptions{}).Absolute().Left(40).Top(30).Width(300).Height(180)
		nui.ContextMenu(c.Key("menu"), th, target, &state, nui.MenuOptions{Label: "Context panel", Width: nui.Set(float32(180)), OnOpenChange: func(v bool) { changes = append(changes, v) }})
	}, 700, 500)
	tt.RightClickAt(70, 60)
	first := bounds(t, tt, "Context panel")
	if first.X != 72 || first.Y != 60 || !tt.Focused("First") {
		t.Fatalf("pointer placement/focus: %v", first)
	}
	tt.Key(0, ui.KeyDown)
	tt.RightClickAt(300, 190)
	second := bounds(t, tt, "Context panel")
	if !state.Open || second.X != 302 || second.Y != 190 || !tt.Focused("Second") || !slices.Equal(changes, []bool{true}) {
		t.Fatalf("reposition open=%v bounds=%v notifications=%v focus=%v", state.Open, second, changes, tt.Focused("Second"))
	}
	tt.Key(0, ui.KeyEnter)
	if actions != 1 || state.Open || !tt.Focused("Target") {
		t.Fatal("repositioned menu did not retain keyboard action and return focus")
	}
	state.Open = true
	tt.Frame()
	opened := bounds(t, tt, "Context panel")
	if opened.X != 342 || opened.Y != 30 || len(changes) != 2 {
		t.Fatalf("controlled open retained stale point or emitted: bounds=%v events=%v", opened, changes)
	}
	state.Open = false
	tt.Frame()
	if !tt.Focused("Target") || len(changes) != 2 {
		t.Fatal("controlled close emitted or lost focus")
	}
}

func TestContextMenuInModalRetainsHoverAndKeyboardFocus(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			open, chosen := true, 0
			var state nui.MenuState
			state.SetItems([]nui.MenuItem{
				{ID: "first", Label: "First"},
				{ID: "second", Label: "Second", OnSelect: func() { chosen++ }},
				{ID: "disabled", Label: "Disabled", Disabled: true},
			})
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.DefaultApp())
				th.Motion.Reduce = true
				nui.Modal(c.Key("dialog"), th, &open, "Dialog", func(inner nui.Theme) {
					target := nui.Button(c.Key("target"), inner, "Target", nui.ButtonOptions{}).Size(300, 100)
					nui.ContextMenu(c.Key("menu"), inner, target, &state, nui.MenuOptions{Label: "Context panel"})
				})
			}, 700, 500)
			tt.SetDark(dark)
			tt.Advance(time.Second)
			for range 2 {
				if err := tt.RightClick("Target"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
				if !tt.Focused("First") {
					t.Fatal("context menu could not take focus inside the modal")
				}
				row := bounds(t, tt, "Second")
				x, y := row.X+row.W-8, row.Y+row.H/2
				before := tt.Image().RGBAAt(int(x), int(y))
				tt.Move(x, y)
				tt.Advance(time.Second)
				if !tt.Focused("Second") || tt.Image().RGBAAt(int(x), int(y)) == before {
					t.Fatal("hover did not focus and highlight the menu item")
				}
				tt.Key(0, ui.KeyUp)
				if !tt.Focused("First") {
					t.Fatal("menu lost keyboard navigation after hover")
				}
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
				if state.Open || !open || !tt.Focused("Target") || chosen != 0 {
					t.Fatal("Escape did not close only the menu and restore its trigger's focus")
				}
			}
			if err := tt.RightClick("Target"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyDown) // Disabled must not take focus.
			tt.Key(0, ui.KeyEnter)
			if chosen != 1 || state.Open || !open {
				t.Fatal("keyboard selection did not run exactly once and keep the modal open")
			}
		})
	}
}

func TestContextMenuDisabledPreservesTargetAction(t *testing.T) {
	var state nui.MenuState
	disabled, targetDisabled := true, false
	clicks, changes := 0, 0
	state.SetItems([]nui.MenuItem{{ID: "a", Label: "Action"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		target := nui.Button(c, th, "Target", nui.ButtonOptions{Disabled: targetDisabled}).Width(200).Height(100).OnClick(func() { clicks++ })
		nui.ContextMenu(c, th, target, &state, nui.MenuOptions{Disabled: disabled, OnOpenChange: func(bool) { changes++ }})
	}, 500, 400)
	click(t, tt, "Target")
	tt.Key(ui.Shift, ui.KeyF10)
	_ = tt.RightClick("Target")
	if clicks != 1 || state.Open || changes != 0 {
		t.Fatal("disabled context menu changed the target's own action")
	}
	disabled = false
	tt.Frame()
	_ = tt.RightClick("Target")
	if !state.Open || changes != 1 {
		t.Fatal("context menu did not recover from disabled")
	}
	disabled = true
	tt.Frame()
	if state.Open || changes != 1 {
		t.Fatal("external disabled change did not close silently")
	}
	click(t, tt, "Target")
	if clicks != 2 {
		t.Fatal("target action stayed disabled after closing the menu")
	}
	disabled = false
	targetDisabled = true
	tt.Frame()
	_ = tt.RightClick("Target")
	if state.Open {
		t.Fatal("disabled target opened a menu")
	}
}

func TestContextMenuKeyboardAndPointerWindowEdges(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, width := range []float32{260, 650} {
			t.Run(fmt.Sprintf("%v/%v", rtl, width), func(t *testing.T) {
				var state nui.MenuState
				state.SetItems([]nui.MenuItem{{ID: "export", Label: "Export", Children: []nui.MenuItem{{ID: "csv", Label: "CSV"}, {ID: "blocked", Label: "Blocked", Disabled: true}, {ID: "json", Label: "JSON"}}}})
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{Mode: nui.DarkMode})
					th.Motion.Reduce = true
					target := nui.Button(c, th, "Target", nui.ButtonOptions{}).Absolute().Left(20).Top(20).Width(width - 40).Height(250)
					nui.ContextMenu(c, th, target, &state, nui.MenuOptions{Label: "Context panel", Width: nui.Set(float32(200))})
				}, int(width), 300)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				tt.RightClickAt(width-25, 265)
				r := bounds(t, tt, "Context panel")
				if r.X < 0 || r.Y < 0 || r.X+r.W > width || r.Y+r.H > 300 {
					t.Fatalf("point popup exceeds viewport: %v", r)
				}
				forward, back := ui.KeyRight, ui.KeyLeft
				if rtl {
					forward, back = back, forward
				}
				tt.Key(0, forward)
				if !tt.Focused("CSV") {
					t.Fatal("directional submenu opening failed")
				}
				tt.Key(0, ui.KeyDown)
				if !tt.Focused("JSON") {
					t.Fatal("submenu did not skip disabled item")
				}
				tt.Key(0, back)
				if !tt.Focused("Export") {
					t.Fatal("submenu did not return to parent")
				}
				tt.Key(0, ui.KeyEscape)
				if !tt.Focused("Target") {
					t.Fatal("Escape did not restore context target")
				}
				tt.Key(ui.Shift, ui.KeyF10)
				if !state.Open || !tt.Focused("Export") {
					t.Fatal("Shift+F10 did not open")
				}
				tt.Key(0, ui.KeyEscape)
				tt.Key(0, ui.KeyContextMenu)
				if !state.Open || !tt.Focused("Export") {
					t.Fatal("Menu key did not open")
				}
			})
		}
	}
}

func TestContextMenuPointerAnchorStaysAtWindowCoordinates(t *testing.T) {
	var state nui.MenuState
	x := float32(40)
	state.SetItems([]nui.MenuItem{{ID: "one", Label: "Action"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		a := nui.Button(c.Key("target"), th, "Target", nui.ButtonOptions{}).Absolute().Left(x).Top(30).Width(300).Height(180)
		nui.ContextMenu(c.Key("menu"), th, a, &state, nui.MenuOptions{Label: "Context panel"})
	}, 700, 500)
	tt.RightClickAt(70, 60)
	before := bounds(t, tt, "Context panel")
	x = 140
	tt.Frame()
	if after := bounds(t, tt, "Context panel"); after.X != before.X || after.Y != before.Y {
		t.Fatalf("pointer menu moved with its target: before=%v after=%v", before, after)
	}
}

func TestContextMenuKeyboardUsesCommittedTargetBounds(t *testing.T) {
	var state nui.MenuState
	state.SetItems([]nui.MenuItem{{ID: "a", Label: "Action"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		a := nui.Button(c, th, "Target", nui.ButtonOptions{}).Absolute().Left(40).Top(30).Width(300).Height(100)
		nui.ContextMenu(c, th, a, &state, nui.MenuOptions{Label: "Context panel"})
	}, 700, 500)
	click(t, tt, "Target")
	for _, key := range []ui.Key{ui.KeyContextMenu, ui.KeyF10} {
		mods := ui.Modifiers(0)
		if key == ui.KeyF10 {
			mods = ui.Shift
		}
		tt.Key(mods, key)
		if r := bounds(t, tt, "Context panel"); r.X != 42 || r.Y != 130 {
			t.Fatalf("keyboard point was not at the committed target bottom: %v", r)
		}
		tt.Key(0, ui.KeyEscape)
	}
}

func TestMenuVirtualRowsAndOffscreenNavigation(t *testing.T) {
	const count = 10000
	items := make([]nui.MenuItem, count)
	chosen, actions, built := "", 0, 0
	for i := range items {
		id := fmt.Sprintf("Action %06d", i)
		items[i] = nui.MenuItem{ID: id, Label: id, OnSelect: func() { chosen = id; actions++ }}
	}
	items[count-1].Disabled = true
	items[count-2].Label = "Zebra target"
	items[count-3].Kind = nui.MenuLabel
	var state nui.MenuState
	state.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(c.Key("trigger"), th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(c.Key("menu"), th, anchor, &state, nui.MenuOptions{Width: nui.Set(float32(300)), MaxHeight: nui.Set(float32(200)), Decoration: nui.Decoration{Style: func(slot nui.Slot, _ ui.Element) {
			if slot == nui.Item {
				built++
			}
		}}})
	}, 500, 350)
	bounded := func() {
		t.Helper()
		built = 0
		tt.Frame()
		if built < 1 || built > 16 {
			t.Fatalf("built %d rows for %d commands", built, count)
		}
	}
	click(t, tt, "Actions")
	bounded()
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("Zebra target") {
		t.Fatal("End did not reveal the last enabled action")
	}
	bounded()
	tt.Key(0, ui.KeyUp)
	if !tt.Focused(items[count-4].Label) {
		t.Fatal("Up did not skip the structural row")
	}
	tt.Key(0, ui.KeyHome)
	if !tt.Focused(items[0].Label) {
		t.Fatal("Home did not reveal the first action")
	}
	tt.Type("z")
	if !tt.Focused("Zebra target") {
		t.Fatal("typeahead did not reveal an offscreen match")
	}
	bounded()
	tt.Key(0, ui.KeyEnter)
	if chosen != items[count-2].ID || actions != 1 || state.Open || !tt.Focused("Actions") {
		t.Fatal("offscreen activation or trigger restoration failed")
	}
	built = 0
	tt.Frame()
	if built != 0 {
		t.Fatal("closed menu built command rows")
	}
}

func TestMenuVirtualNestedRebindAndFilter(t *testing.T) {
	items := make([]nui.MenuItem, 10000)
	children := make([]nui.MenuItem, 10000)
	for i := range items {
		items[i] = nui.MenuItem{ID: fmt.Sprintf("root-%d", i), Label: fmt.Sprintf("Root %05d", i)}
		children[i] = nui.MenuItem{ID: fmt.Sprintf("child-%d", i), Label: fmt.Sprintf("Child %05d", i)}
	}
	items[len(items)-1].Children = children
	var state nui.MenuState
	state.SetItems(items)
	query := ""
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(c.Key("trigger"), th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(c.Key("menu"), th, anchor, &state, nui.MenuOptions{Width: nui.Set(float32(200)), Filter: true, SearchTerm: &query, SearchExecution: nui.SearchImmediate, FilterInput: &nui.InputOptions{Label: "Find action"}})
	}, 700, 400)
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("Child 09999") {
		t.Fatal("nested End did not reach the last child")
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Root 09999") {
		t.Fatal("return did not restore the offscreen parent")
	}
	slices.Reverse(items)
	state.SetItems(items)
	tt.Frame()
	if !tt.Focused("Root 09999") {
		t.Fatal("large same-ID reorder lost focus")
	}
	tt.Key(0, ui.KeyRight)
	items[0].Disabled = true
	state.SetItems(items)
	tt.Frame()
	if tt.HasText("Child 00000") || !tt.Focused("Root 09998") {
		t.Fatal("disabled submenu anchor retained its child or lost repaired focus")
	}
	query = "Root 00042"
	tt.Frame()
	if !tt.Focused("Find action") || !tt.HasText("Root 00042") {
		t.Fatal("filter removal failed to return focus to the editor")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Root 00042") {
		t.Fatal("filtered logical navigation used source indexes")
	}
	state.SetItems(nil)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if state.Open || !tt.Focused("Actions") {
		t.Fatal("empty replacement lost dismissal")
	}
}

func TestMenuVirtualMeasuredCustomRows(t *testing.T) {
	var state nui.MenuState
	state.SetItems([]nui.MenuItem{{ID: "tall", Label: "Tall action", Build: func(c *ui.Context, _ nui.Theme) {
		ui.Text(c, "Custom content").Height(120)
	}}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(c.Key("trigger"), th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(c.Key("menu"), th, anchor, &state, nui.MenuOptions{Width: nui.Set(float32(250))})
	}, 500, 400)
	click(t, tt, "Actions")
	tt.Frame()
	if got := bounds(t, tt, "Tall action").H; got != 132 {
		t.Fatalf("measured custom height = %g, want 132", got)
	}
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "Actions")
	if !tt.Focused("Tall action") {
		t.Fatal("measured row lost focus after reopening")
	}
}

func TestMenuOwnedUpdatesAndEmptySubmenuDismissal(t *testing.T) {
	var state nui.MenuState
	before, after := 0, 0
	items := []nui.MenuItem{{ID: "group", Label: "Export", Children: []nui.MenuItem{{ID: "action", Label: "Original", OnSelect: func() { before++ }}}}}
	state.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(c.Key("trigger"), th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(c.Key("menu"), th, anchor, &state, nui.MenuOptions{})
	}, 500, 350)
	items[0].Children[0].Label = "Replacement"
	items[0].Children[0].OnSelect = func() { after++ }
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Original") || tt.HasText("Replacement") {
		t.Fatal("source edits bypassed owned submission")
	}
	tt.Key(0, ui.KeyEnter)
	if before != 1 || after != 0 {
		t.Fatal("unsubmitted callback replacement leaked")
	}
	state.SetItems(items)
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Replacement") {
		t.Fatal("same-ID label/callback resubmission did not reach the submenu")
	}
	tt.Key(0, ui.KeyEnter)
	if before != 1 || after != 1 {
		t.Fatal("replacement callback did not run exactly once")
	}
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyRight)
	state.SetItems(nil)
	tt.Frame()
	if tt.HasText("Replacement") || tt.HasText("Export") {
		t.Fatal("empty submission retained old rows")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Open || !tt.Focused("Actions") {
		t.Fatal("emptying an open submenu lost keyboard dismissal or trigger focus")
	}
}

func TestModalBackdropOpacityDoesNotJumpAtAnimationEnd(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Dialog", UI: nui.Styles{nui.Backdrop: {Background: nui.Set(ui.RGBA(0, 0, 0, .5))}}}, nil)
	}, 600, 400)
	tt.Advance(199 * time.Millisecond)
	before := tt.Image().RGBAAt(4, 4).R
	tt.Advance(2 * time.Millisecond)
	after := tt.Image().RGBAAt(4, 4).R
	if math.Abs(float64(before)-float64(after)) > 2 {
		t.Fatalf("backdrop jumps at completion: %d -> %d", before, after)
	}
}

func TestModalEmptyHeaderAndInheritedPanelText(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Disabled = true
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{CloseButton: nui.Set(false), UI: nui.Styles{nui.Panel: {Foreground: nui.Set(ui.RGB(255, 0, 255)), FontSize: nui.Set(float32(24)), LineHeight: nui.Set(float32(1.5))}}, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Header {
				e.Label("Empty header")
			}
		}}, func(nui.Theme) { ui.Text(c, "Plain body text") }).Label("Dialog panel")
	}, 600, 400)
	if _, ok := tt.Find("Empty header"); ok {
		t.Fatal("empty title/description/close left a header")
	}
	r := bounds(t, tt, "Plain body text")
	if r.H != 36 || countColor(tt.Image(), r, rgba(ui.RGB(255, 0, 255))) == 0 {
		t.Fatalf("Panel text style lost in body: %v", r)
	}
}

func TestModalClipsContentToPanelCorners(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Reduce = true
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{CloseButton: nui.Set(false), Overlay: nui.Set(false), UI: nui.Styles{nui.Panel: {Background: nui.Set(ui.Transparent), Radius: nui.Set(float32(24)), BorderWidth: nui.Set(float32(0)), Shadow: nui.Set(nui.ShadowTokens{})}, nui.Body: {PaddingX: nui.Set(float32(0)), PaddingY: nui.Set(float32(0)), Background: nui.Set(ui.RGB(255, 0, 0))}}}, func(nui.Theme) { ui.Box(c).FillWidth().Height(80).Background(ui.RGB(255, 0, 0)) }).Label("Rounded dialog")
	}, 600, 400)
	r := bounds(t, tt, "Rounded dialog")
	if got := tt.Image().RGBAAt(int(r.X)+1, int(r.Y+r.H)-2); got == rgba(ui.RGB(255, 0, 0)) {
		t.Fatal("body painted outside rounded panel")
	}
}

func TestModalClosePoliciesAndCustomButton(t *testing.T) {
	open, dismissible := false, false
	closed, prevented := 0, 0
	custom := nui.ButtonOptions{Size: nui.XL, Color: nui.Error, Variant: nui.Outline, AccessibleLabel: "Configured close", Style: func(_, _, leading, _ ui.Element) { leading.Label("Close glyph") }}
	var opener ui.Handle
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Button(c.Key("open"), th, "Open dialog", nui.ButtonOptions{}).Bind(&opener).OnClick(func() { open = true })
		nui.ModalWithOptions(c.Key("dialog"), th, &open, nui.ModalOptions{Title: "Configured dialog", Transition: nui.Set(false), Overlay: nui.Set(false), Dismissible: nui.Set(dismissible), Close: &custom, CloseIcon: lucide.ArrowRight(), ReturnFocus: &opener, OnClose: func() { closed++ }, OnClosePrevent: func() { prevented++ }}, func(nui.Theme) { ui.Text(c, "Body") })
	}, 600, 400)
	click(t, tt, "Open dialog")
	if r := bounds(t, tt, "Configured dialog"); r.W != 512 {
		t.Fatalf("Transition=false still scales: %v", r)
	}
	if r := bounds(t, tt, "Close glyph"); r.W != 24 {
		t.Fatalf("custom close icon size=%v", r)
	}
	if custom.Leading != nil || custom.UI != nil {
		t.Fatal("close configuration was mutated")
	}
	tt.Key(0, ui.KeyEscape)
	tt.ClickAt(5, 5)
	if !open || closed != 0 || prevented != 2 {
		t.Fatalf("prevented dismissal open=%v close=%d prevented=%d", open, closed, prevented)
	}
	custom.Loading = true
	tt.Frame()
	click(t, tt, "Configured close")
	if !open || closed != 0 {
		t.Fatal("loading close button dismissed dialog")
	}
	custom.Loading = false
	tt.Frame()
	click(t, tt, "Configured close")
	if open || closed != 1 || !tt.Focused("Open dialog") {
		t.Fatalf("close/focus: %v/%d", open, closed)
	}
	dismissible = true
	click(t, tt, "Open dialog")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open || closed != 2 || prevented != 2 {
		t.Fatal("Escape callback counts are incorrect")
	}
}

func TestModalHeaderAndFullscreenPreserveDraftSelection(t *testing.T) {
	open, fullscreen := true, false
	title, value := "Edit", "Selected draft"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.ModalWithOptions(c.Key("dialog"), th, &open, nui.ModalOptions{Title: title, CloseButton: nui.Set(false), Transition: nui.Set(false), Fullscreen: fullscreen}, func(th nui.Theme) { nui.Input(c.Key("draft"), th, &value, nui.InputOptions{Label: "Draft"}) })
	}, 600, 400)
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	title, fullscreen = "", true
	tt.Frame()
	if !tt.Focused("Draft") {
		t.Fatal("removing header/fullscreen lost editor focus")
	}
	tt.Type("Replacement")
	if value != "Replacement" {
		t.Fatalf("selection lost: %q", value)
	}
	open = false
	tt.Frame()
	open = true
	tt.Frame()
	if value != "Replacement" {
		t.Fatal("application draft did not survive unmount")
	}
}

func TestModalFooterOnlyHasNoOrphanDivider(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{CloseButton: nui.Set(false), Transition: nui.Set(false), Footer: func(c *ui.Context, th nui.Theme) { nui.Button(c, th, "Done", nui.ButtonOptions{}) }, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Panel {
				e.BorderWidth(0)
			}
			if slot == nui.Footer {
				e.Label("Only footer")
			}
		}}, nil).Label("Footer dialog")
	}, 600, 400)
	panel, footer := bounds(t, tt, "Footer dialog"), bounds(t, tt, "Only footer")
	if panel.H != footer.H || panel.Y != footer.Y {
		t.Fatalf("empty regions left space: panel=%v footer=%v", panel, footer)
	}
	if footer.H != 64 {
		t.Fatalf("lone footer includes more than the 32 DIP button and 32 DIP padding: %v", footer)
	}
}

func TestModalBodyScrollKeepsHeaderAndFooterFixed(t *testing.T) {
	open := true
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Scrolling dialog", Transition: nui.Set(false), MaxHeight: nui.Set(float32(260)), Footer: func(c *ui.Context, th nui.Theme) { nui.Button(c, th, "Pinned footer", nui.ButtonOptions{}) }, Style: func(slot nui.Slot, e ui.Element) {
			switch slot {
			case nui.Header:
				e.Label("Pinned header")
			case nui.Body:
				e.Label("Scroll body").TrackScroll(&scroll)
			}
		}}, func(nui.Theme) {
			for i := range 20 {
				ui.Text(c.Key(i), fmt.Sprintf("Scrollable line %d", i)).Height(30)
			}
		})
	}, 600, 400)
	header, footer, body := bounds(t, tt, "Pinned header"), bounds(t, tt, "Pinned footer"), bounds(t, tt, "Scroll body")
	tt.Scroll(body.X+30, body.Y+30, 0, 150)
	if scroll.Y <= 0 || bounds(t, tt, "Pinned header") != header || bounds(t, tt, "Pinned footer") != footer {
		t.Fatalf("body scroll moved fixed regions, offset=%v", scroll.Y)
	}
}

func TestSlideoverInsetFitsEveryEdge(t *testing.T) {
	for _, side := range []nui.Side{nui.SideLeft, nui.SideRight, nui.SideTop, nui.SideBottom} {
		for _, size := range [][2]int{{640, 480}, {240, 180}} {
			t.Run(fmt.Sprintf("%d/%v", side, size), func(t *testing.T) {
				open := true
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					nui.Slideover(c, th, &open, nui.SlideoverOptions{Title: "Inset panel", Transition: nui.Set(false), Side: side, Extent: nui.Set(float32(300)), Inset: true}, func(nui.Theme) { ui.Text(c, "Body") })
				}, size[0], size[1])
				r := bounds(t, tt, "Inset panel")
				w, h := float32(size[0]), float32(size[1])
				if r.X < 16 || r.Y < 16 || r.X+r.W > w-16 || r.Y+r.H > h-16 {
					t.Fatalf("inset bounds outside 16 DIP margin: %v in %vx%v", r, w, h)
				}
				if (side == nui.SideLeft || side == nui.SideRight) && r.H != h-32 {
					t.Fatalf("side panel height=%v", r.H)
				}
				if (side == nui.SideTop || side == nui.SideBottom) && r.W != w-32 {
					t.Fatalf("top/bottom panel width=%v", r.W)
				}
			})
		}
	}
}

func TestSlideoverCustomBackdropFades(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.Slideover(c, th, &open, nui.SlideoverOptions{Title: "Panel", UI: nui.Styles{nui.Backdrop: {Background: nui.Set(ui.RGBA(0, 0, 0, .5))}}, Extent: nui.Set(float32(180))}, nil)
	}, 600, 400)
	first := tt.Image().RGBAAt(4, 4).R
	tt.Advance(250 * time.Millisecond)
	last := tt.Image().RGBAAt(4, 4).R
	if first != 255 || last > 129 || last < 125 {
		t.Fatalf("custom backdrop did not fade from transparent to 50%%: %d -> %d", first, last)
	}
	open = false
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if middle := tt.Image().RGBAAt(4, 4).R; middle <= last || middle == 255 {
		t.Fatalf("custom backdrop exit did not fade: %d", middle)
	}
}

func TestSlideoverEmptyTopKeepsBodyPadding(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Slideover(c, th, &open, nui.SlideoverOptions{Title: "Empty panel", Transition: nui.Set(false), Side: nui.SideTop}, nil)
	}, 600, 400)
	if r := bounds(t, tt, "Empty panel"); r.H != 113 {
		t.Fatalf("empty slideover=%v, want header 64 + divider 1 + body padding 48", r)
	}
}

func TestSlideoverTransitionExitReversalAndFocus(t *testing.T) {
	open, transition, block := false, true, false
	closed, prevented, actions := 0, 0, 0
	var opener ui.Handle
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Button(c.Key("open"), th, "Open panel", nui.ButtonOptions{}).Bind(&opener).OnClick(func() { open = true })
		nui.Slideover(c.Key("panel"), th, &open, nui.SlideoverOptions{Title: "Panel", Transition: nui.Set(transition), Dismissible: nui.Set(!block), ReturnFocus: &opener, OnClose: func() { closed++ }, OnClosePrevent: func() { prevented++ }, Inset: true, Extent: nui.Set(float32(240))}, func(th nui.Theme) {
			nui.Button(c, th, "Panel action", nui.ButtonOptions{}).OnClick(func() { actions++ })
		})
	}, 600, 400)
	click(t, tt, "Open panel")
	tt.Advance(60 * time.Millisecond)
	transition = false
	tt.Frame()
	settled := bounds(t, tt, "Panel")
	if settled.X != 344 {
		t.Fatalf("disabled transition not settled: %v", settled)
	}
	transition = true
	tt.Frame()
	if r := bounds(t, tt, "Panel"); r != settled {
		t.Fatalf("re-enabled transition moved backwards: %v", r)
	}
	block = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.ClickAt(5, 5)
	if !open || prevented != 2 || closed != 0 {
		t.Fatalf("prevented counts open=%v / %d / %d", open, prevented, closed)
	}
	block = false
	tt.Frame()
	action := bounds(t, tt, "Panel action")
	tt.Key(0, ui.KeyEscape)
	// The leaving panel is inert: focus returns as it closes, and a click
	// where its action was does not reach it.
	if closed != 1 || !tt.Focused("Open panel") {
		t.Fatalf("closing did not return focus at once: closed=%d", closed)
	}
	tt.Advance(30 * time.Millisecond)
	tt.ClickAt(action.X+action.W/2, action.Y+action.H/2)
	if actions != 0 {
		t.Fatal("the leaving panel accepted input")
	}
	open = true
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	if bounds(t, tt, "Panel") != settled {
		t.Fatal("exit reversal did not reach the same inset position")
	}
	click(t, tt, "Panel action")
	if actions != 1 {
		t.Fatal("reopened panel stayed disabled")
	}
	transition = false
	open = false
	tt.Frame()
	if _, ok := tt.Find("Panel"); ok || !tt.Focused("Open panel") {
		t.Fatal("immediate exit did not unmount and restore focus")
	}
}

func TestSlideoverDirectionInsetAndIgnoredModalFieldsPreserveSelection(t *testing.T) {
	open, inset, ignored := true, false, false
	side := nui.SideRight
	value := "Selected draft"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		o := nui.SlideoverOptions{Title: "Panel", Transition: nui.Set(false), Side: side, Inset: inset, Extent: nui.Set(float32(300))}
		if ignored {
			o.Width = nui.Set(float32(10))
			o.MaxHeight = nui.Set(float32(20))
			o.Fullscreen = true
		}
		nui.Slideover(c.Key("panel"), th, &open, o, func(th nui.Theme) { nui.Input(c.Key("draft"), th, &value, nui.InputOptions{Label: "Panel draft"}) })
	}, 600, 500)
	before := bounds(t, tt, "Panel")
	ignored = true
	tt.Frame()
	if bounds(t, tt, "Panel") != before {
		t.Fatal("inherited Modal-only fields changed Slideover geometry")
	}
	click(t, tt, "Panel draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	inset, side = true, nui.SideLeft
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if !tt.Focused("Panel draft") || bounds(t, tt, "Panel").X != 16 {
		t.Fatal("physical side/RTL layout lost editor focus")
	}
	tt.Type("Changed")
	if value != "Changed" {
		t.Fatalf("side/inset update discarded selection: %q", value)
	}
}

func TestSlideoverDarkInsetAndTextScaling(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.DarkMode})
		nui.Slideover(c, th, &open, nui.SlideoverOptions{Inset: true, Extent: nui.Set(float32(300)), Title: "Dark panel", Transition: nui.Set(false), Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Label {
				e.Label("Scaled heading")
			}
		}}, nil)
	}, 600, 400)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	r := bounds(t, tt, "Dark panel")
	if r.X != 284 || r.Y != 16 || r.H != 368 || bounds(t, tt, "Scaled heading").H != 36 {
		t.Fatalf("dark scaled inset layout=%v", r)
	}
	if got := tt.Image().RGBAAt(int(r.X+8), int(r.Y+30)); got != rgba(nui.Dark().Background) {
		t.Fatalf("dark panel background=%v", got)
	}
}

func TestTooltipConfiguredDelayAndSuppression(t *testing.T) {
	for _, delay := range []time.Duration{0, 150 * time.Millisecond, time.Second} {
		t.Run(delay.String(), func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				a := nui.Button(c.Key("anchor"), th, "Anchor", nui.ButtonOptions{}).Absolute().Left(80).Top(60)
				nui.Tooltip(c.Key("tip"), th, a, "Delayed help", nui.TooltipOptions{Open: &open, DelayDuration: nui.Set(delay)})
			}, 500, 300)
			r := bounds(t, tt, "Anchor")
			tt.Move(r.X+4, r.Y+4)
			if delay > 0 {
				tt.Advance(delay - time.Millisecond)
				if open || tt.HasText("Delayed help") {
					t.Fatal("tooltip opened before configured delay")
				}
				tt.Advance(time.Millisecond)
				tt.Frame()
			}
			if !open || !tt.HasText("Delayed help") {
				t.Fatal("tooltip did not open at configured delay")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(2 * time.Second)
			if open || tt.HasText("Delayed help") {
				t.Fatal("Escape did not suppress the current hover")
			}
			tt.Move(490, 290)
			tt.Key(0, ui.KeyTab)
			if !open || !tt.HasText("Delayed help") {
				t.Fatal("keyboard focus waited for hover delay")
			}
			open = false
			tt.Frame()
			tt.Advance(2 * time.Second)
			if open {
				t.Fatal("external false reopened while focused")
			}
		})
	}
}

func TestTooltipKeysAndPanelGap(t *testing.T) {
	open := true
	gap := float32(4)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		a := nui.Button(c, th, "Anchor", nui.ButtonOptions{}).Absolute().Left(150).Top(100)
		nui.Tooltip(c, th, a, "Save", nui.TooltipOptions{Open: &open, Kbds: []string{"A", "B"}, UI: nui.Styles{nui.Panel: {Gap: nui.Set(gap)}}})
	}, 500, 300)
	tt.Advance(time.Second)
	a, b := bounds(t, tt, "A"), bounds(t, tt, "B")
	// Account for centered glyphs in keys with a 16 DIP minimum width.
	want := (max(float32(16), a.W+8)+max(float32(16), b.W+8)+a.W-b.W)/2 + 2
	if actual := b.X - a.X; math.Abs(float64(actual-want)) > .1 {
		t.Fatalf("key pitch=%v, want %v", actual, want)
	}
	text, dot := bounds(t, tt, "Save"), bounds(t, tt, "·")
	before := dot.X - text.X - text.W
	gap = 20
	tt.Frame()
	text, dot = bounds(t, tt, "Save"), bounds(t, tt, "·")
	if after := dot.X - text.X - text.W; after-before != 16 {
		t.Fatalf("Panel.Gap did not change text/key spacing: %v -> %v", before, after)
	}
}

func TestTooltipCustomDelayCancellationDisabledAndWarmSwitch(t *testing.T) {
	first, second, disabled := false, false, false
	delay := nui.Set(200 * time.Millisecond)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(40).Gap(20).Children(func() {
			a := nui.Button(c.Key("first"), th, "First anchor", nui.ButtonOptions{})
			nui.Tooltip(c.Key("first-tip"), th, a, "First help", nui.TooltipOptions{Open: &first, DelayDuration: delay, Disabled: disabled})
			b := nui.Button(c.Key("second"), th, "Second anchor", nui.ButtonOptions{})
			nui.Tooltip(c.Key("second-tip"), th, b, "Second help", nui.TooltipOptions{Open: &second})
		})
	}, 500, 300)
	a, b := bounds(t, tt, "First anchor"), bounds(t, tt, "Second anchor")
	tt.Move(a.X+5, a.Y+5)
	tt.Advance(100 * time.Millisecond)
	tt.Move(490, 290)
	tt.Advance(time.Second)
	if first {
		t.Fatal("leaving during delay did not cancel opening")
	}
	tt.Move(a.X+5, a.Y+5)
	tt.Advance(210 * time.Millisecond)
	if !first {
		t.Fatal("re-enter did not restart the delay")
	}
	tt.Advance(time.Second)
	tt.Move(b.X+5, b.Y+5)
	tt.Frame()
	if first || !second || tt.HasText("First help") || !tt.HasText("Second help") {
		t.Fatal("custom-to-default warm switch did not transfer ownership immediately")
	}
	tt.Move(a.X+5, a.Y+5)
	tt.Frame()
	if !first || second {
		t.Fatal("default-to-custom warm switch did not transfer ownership")
	}
	disabled = true
	tt.Frame()
	if first || tt.HasText("First help") {
		t.Fatal("disabled tooltip stayed open")
	}
	disabled = false
	delay = nui.Set(time.Duration(0))
	tt.Frame()
	if !first {
		t.Fatal("enabled zero-delay tooltip did not open")
	}
	click(t, tt, "First anchor")
	tt.Advance(time.Second)
	if first {
		t.Fatal("trigger click reopened the custom tooltip")
	}
}

func TestTooltipLongTextKeysLayoutAndDisable(t *testing.T) {
	open, disabled := true, false
	for _, rtl := range []bool{false, true} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("rtl=%v/dark=%v", rtl, dark), func(t *testing.T) {
				open = true
				tt := ui.NewTester(func(c *ui.Context) {
					mode := nui.LightMode
					if dark {
						mode = nui.DarkMode
					}
					th := nui.App(c, nui.AppConfig{Mode: mode})
					th.Motion.Reduce = true
					if rtl {
						c.Root().Direction(ui.RightToLeft)
					}
					a := nui.Button(c, th, "Anchor", nui.ButtonOptions{Disabled: disabled}).Absolute().Left(280).Top(155).Size(100, 32)
					nui.Tooltip(c, th, a, "这是需要截断的很长中文提示文字", nui.TooltipOptions{Open: &open, MaxWidth: nui.Set(float32(150)), Placement: nui.Set(nui.BottomStart), Kbds: []string{"Ctrl", "S"}, Style: func(slot nui.Slot, e ui.Element) {
						if slot == nui.Panel {
							e.Label("Tip panel")
						}
					}})
				}, 400, 210)
				r := bounds(t, tt, "Tip panel")
				if r.W > 150 || r.X < 0 || r.X+r.W > 400 || r.Y+r.H > 210 {
					t.Fatalf("tooltip outside window: %v", r)
				}
				if !tt.HasText("S") || !tt.HasText("·") {
					t.Fatal("narrow tooltip lost shortcut keys")
				}
				disabled = true
				tt.Frame()
				if open || tt.HasText("Tip panel") {
					t.Fatal("disabled anchor did not close tooltip")
				}
				disabled = false
			})
		}
	}
}

func TestTooltipExternalOpenDismissesOnOutsidePress(t *testing.T) {
	open, clicks := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(30).Gap(24).Children(func() {
			a := nui.Button(c.Key("anchor"), th, "Anchor", nui.ButtonOptions{})
			nui.Button(c.Key("open"), th, "Open help", nui.ButtonOptions{}).OnClick(func() { open = true })
			nui.Button(c.Key("outside"), th, "Outside action", nui.ButtonOptions{}).OnClick(func() { clicks++ })
			nui.Tooltip(c.Key("tip"), th, a, "Manual help", nui.TooltipOptions{Open: &open})
		})
	}, 500, 300)
	click(t, tt, "Open help")
	if !open || !tt.HasText("Manual help") {
		t.Fatal("opening press immediately dismissed the tip")
	}
	click(t, tt, "Outside action")
	if open || tt.HasText("Manual help") || clicks != 1 {
		t.Fatalf("outside press: open=%v clicks=%d", open, clicks)
	}
}

func TestTooltipCustomDelayPrefersInnerAnchor(t *testing.T) {
	innerOpen, outerOpen := false, false
	showInnerTip := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		outer := ui.Column(c.Key("outer")).Width(300).Height(160).Padding(30)
		outer.Children(func() {
			inner := nui.Button(c.Key("inner"), th, "Inner anchor", nui.ButtonOptions{})
			if showInnerTip {
				nui.Tooltip(c.Key("inner-tip"), th, inner, "Inner help", nui.TooltipOptions{Open: &innerOpen, DelayDuration: nui.Set(time.Duration(0))})
			}
		})
		nui.Tooltip(c.Key("outer-tip"), th, outer, "Outer help", nui.TooltipOptions{Open: &outerOpen, DelayDuration: nui.Set(time.Duration(0))})
	}, 500, 300)
	r := bounds(t, tt, "Inner anchor")
	tt.Move(r.X+5, r.Y+5)
	tt.Advance(time.Millisecond)
	if !innerOpen || outerOpen || !tt.HasText("Inner help") || tt.HasText("Outer help") {
		t.Fatal("outer tooltip replaced the hovered inner tooltip")
	}
	tt.Move(r.X-15, r.Y+5)
	tt.Advance(time.Millisecond)
	if innerOpen || !outerOpen {
		t.Fatal("leaving the inner trigger did not restore outer hover")
	}
	tt.Move(r.X+5, r.Y+5)
	tt.Advance(time.Millisecond)
	if !innerOpen || outerOpen {
		t.Fatal("re-entering inner trigger did not transfer ownership")
	}
	showInnerTip = false
	tt.Frame()
	tt.Advance(time.Millisecond)
	if innerOpen || !outerOpen {
		t.Fatalf("removed inner tooltip still owned the hover: inner=%v outer=%v texts=%v", innerOpen, outerOpen, tt.Texts())
	}
}

func TestPopoverMotionRestorationDoesNotRestartEntry(t *testing.T) {
	for _, initialReduced := range []bool{false, true} {
		reduced, open := initialReduced, false
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			th.Motion.Disabled = reduced
			ui.Column(c).Padding(24).Children(func() {
				a := nui.Button(c, th, "Details", nui.ButtonOptions{}).OnClick(func() { open = !open })
				nui.Popover(c, th, a, &open, nui.PopoverOptions{Label: "Panel", Width: nui.Set(float32(220))}, func(nui.Theme) { ui.Text(c, "Panel content") })
			})
		}, 360, 300)
		click(t, tt, "Details")
		tt.Advance(30 * time.Millisecond)
		reduced = true
		tt.Frame()
		settled := bounds(t, tt, "Panel")
		reduced = false
		tt.Frame()
		resumed := bounds(t, tt, "Panel")
		if resumed != settled {
			t.Fatalf("initial reduced=%v restarted entry: %v -> %v", initialReduced, settled, resumed)
		}
		tt.Advance(10 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("restoring motion animated an already visible panel")
		}
	}
}

func TestPopoverReanchorAndSizingPreserveEditor(t *testing.T) {
	open, second, draft := false, false, "Original draft"
	width, offset := float32(180), float32(0)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		ui.Column(c).Fill().Padding(24).Children(func() {
			a := nui.Button(c.Key("first"), th, "First anchor", nui.ButtonOptions{}).OnClick(func() { open = !open })
			b := nui.Button(c.Key("second"), th, "Second anchor", nui.ButtonOptions{}).Absolute().Left(300).Top(160)
			anchor := a
			if second {
				anchor = b
			}
			nui.Popover(c.Key("popup"), th, anchor, &open, nui.PopoverOptions{Label: "Panel", Width: nui.Set(width), Offset: nui.Set(offset), MatchAnchor: true}, func(inner nui.Theme) {
				nui.Input(c.Key("draft"), inner, &draft, nui.InputOptions{Label: "Popup editor"})
			})
		})
	}, 640, 400)
	click(t, tt, "First anchor")
	click(t, tt, "Popup editor")
	tt.Key(ui.Ctrl, ui.KeyA)
	second = true
	width = 240
	offset = 18
	tt.Frame()
	a, p := bounds(t, tt, "Second anchor"), bounds(t, tt, "Panel")
	if p.X != a.X || p.Y != a.Y+a.H+18 || p.W != 240 || !tt.Focused("Popup editor") {
		t.Fatalf("reanchor/layout/focus: anchor=%v panel=%v", a, p)
	}
	tt.Type("Preserved selection")
	if draft != "Preserved selection" {
		t.Fatal("reanchoring discarded editor selection")
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Second anchor") {
		t.Fatal("closing did not return to current anchor")
	}
}

func TestPopoverInitialControlledOpenReturnsToAnchor(t *testing.T) {
	open := false
	draft := ""
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(24).Children(func() {
			a := nui.Button(c, th, "Anchor", nui.ButtonOptions{})
			nui.Button(c, th, "External open", nui.ButtonOptions{}).OnClick(func() { open = true })
			nui.Popover(c, th, a, &open, nui.PopoverOptions{Label: "Panel"}, func(inner nui.Theme) { nui.Input(c, inner, &draft, nui.InputOptions{Label: "Draft"}) })
		})
	}, 400, 320)
	click(t, tt, "External open")
	click(t, tt, "Draft")
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Anchor") {
		t.Fatal("controlled popup restored an unrelated opener")
	}
}

func TestPopoverInstancesSharingAnchorKeepIndependentEditors(t *testing.T) {
	open := [2]bool{true, true}
	drafts := [2]string{"First draft", "Second draft"}
	var editors [2]ui.Handle
	var ids [2]uint64
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.Window(c, nui.Light())
		th.Motion.Disabled = true
		anchor := nui.Button(c.Key("anchor"), th, "Anchor", nui.ButtonOptions{})
		for i := range open {
			nui.Popover(c.Key(i), th, anchor, &open[i], nui.PopoverOptions{Width: nui.Set(float32(200)), Offset: nui.Set(float32(i * 100))}, func(inner nui.Theme) {
				nui.Input(c.Key("editor"), inner, &drafts[i], nui.InputOptions{Label: fmt.Sprintf("Draft %d", i), Style: func(_, editor, _, _ ui.Element) {
					editor.Bind(&editors[i])
					ids[i] = editor.ID()
				}})
			})
		}
	}, 600, 400)
	if ids[0] == ids[1] {
		t.Fatal("popups sharing an anchor share editor identity")
	}
	editors[1].Focus()
	tt.Frame()
	if !tt.Focused("Draft 1") {
		t.Fatal("second editor did not take focus")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	open[0] = false
	tt.Frame()
	tt.Type("Second only")
	if drafts != [2]string{"First draft", "Second only"} || !tt.Focused("Draft 1") {
		t.Fatalf("closing the other popup changed the active editor: %v; focused first=%v second=%v anchor=%v", drafts, tt.Focused("Draft 0"), tt.Focused("Draft 1"), tt.Focused("Anchor"))
	}
	open[0] = true
	tt.Frame()
	if drafts[0] != "First draft" || !tt.Focused("Draft 1") {
		t.Fatal("reopening the other instance stole focus or draft")
	}
}

func TestMenuWindowsKeepIndependentNestedFocusAndCallbacks(t *testing.T) {
	var menus [2]nui.MenuState
	var calls [2]int
	var windows [2]*ui.Tester
	for i := range windows {
		menus[i].SetItems([]nui.MenuItem{{ID: "export", Label: "Export", Children: []nui.MenuItem{{ID: "csv", Label: "CSV", OnSelect: func() { calls[i]++ }}}}})
		windows[i] = ui.NewTester(func(c *ui.Context) {
			th := nui.Window(c, nui.Light())
			anchor := nui.Button(c.Key("anchor"), th, "Actions", nui.ButtonOptions{})
			nui.DropdownMenu(c.Key("menu"), th, anchor, &menus[i], nui.MenuOptions{})
		}, 500, 300)
		click(t, windows[i], "Actions")
		windows[i].Key(0, ui.KeyRight)
		if !windows[i].Focused("CSV") {
			t.Fatalf("window %d did not focus its submenu", i)
		}
	}
	windows[0].Key(0, ui.KeyEscape)
	windows[1].Frame()
	if !menus[0].Open || !windows[0].Focused("Export") || !menus[1].Open || !windows[1].Focused("CSV") {
		t.Fatal("submenu dismissal changed another window's binding")
	}
	windows[1].Key(0, ui.KeyEnter)
	windows[0].Frame()
	if calls != [2]int{0, 1} || menus[1].Open || !menus[0].Open || !windows[1].Focused("Actions") || !windows[0].Focused("Export") {
		t.Fatalf("window activation leaked: calls=%v open=%v/%v", calls, menus[0].Open, menus[1].Open)
	}
}

func TestPopoverPanelTypographyReachesPlainContent(t *testing.T) {
	open := true
	callback := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Disabled = true
		a := nui.Button(c, th, "Anchor", nui.ButtonOptions{})
		nui.Popover(c, th, a, &open, nui.PopoverOptions{UI: nui.Styles{nui.Panel: {Foreground: nui.Set(ui.RGB(255, 0, 255)), FontSize: nui.Set(float32(24)), LineHeight: nui.Set(float32(1.5))}}, Style: func(_ nui.Slot, e ui.Element) {
			if callback {
				e.TextColor(ui.RGB(0, 180, 0)).FontSize(28).LineHeight(2).Gap(24)
			}
		}}, func(nui.Theme) { ui.Text(c, "Popup text"); ui.Text(c, "Second line") })
	}, 400, 260)
	r := bounds(t, tt, "Popup text")
	if r.H != 36 || countColor(tt.Image(), r, rgba(ui.RGB(255, 0, 255))) == 0 {
		t.Fatalf("panel typography was overridden: %+v", r)
	}
	if gap := bounds(t, tt, "Second line").Y - r.Y - r.H; gap != 8 {
		t.Fatalf("default panel gap=%v", gap)
	}
	callback = true
	tt.Frame()
	r = bounds(t, tt, "Popup text")
	if r.H != 56 || countColor(tt.Image(), r, rgba(ui.RGB(0, 180, 0))) == 0 || bounds(t, tt, "Second line").Y-r.Y-r.H != 24 {
		t.Fatalf("final panel Style did not override text or gap: text=%v second=%v green=%d", r, bounds(t, tt, "Second line"), countColor(tt.Image(), r, rgba(ui.RGB(0, 180, 0))))
	}
}

func TestPopoverLocalNativeThemeDoesNotLeak(t *testing.T) {
	open := true
	inside, outside := ui.RGB(126, 34, 206), ui.RGB(0, 160, 120)
	tt := ui.NewTester(func(c *ui.Context) {
		app := nui.AppConfig{Mode: nui.LightMode}
		app.Light = nui.Light()
		app.Light.Primary = outside
		th := nui.App(c, app)
		th.Motion.Disabled = true
		ui.Column(c).Padding(24).Children(func() {
			a := nui.Button(c, th, "Anchor", nui.ButtonOptions{}).Width(120)
			local := th
			local.Primary = inside
			nui.Popover(c, local, a, &open, nui.PopoverOptions{Placement: nui.RightStart, Width: nui.Set(float32(200))}, func(nui.Theme) { ui.PrimaryButton(c, "Native inside").Label("Inside button") })
			ui.PrimaryButton(c, "Native outside").Label("Outside button")
		})
	}, 520, 260)
	for label, want := range map[string]ui.Color{"Inside button": inside, "Outside button": outside} {
		r := bounds(t, tt, label)
		if got := tt.Image().RGBAAt(int(r.X+12), int(r.Y+r.H/2)); got != rgba(want) {
			t.Fatalf("%s theme=%v want %v bounds=%v", label, got, rgba(want), r)
		}
	}
}

func TestSidesResizeReduceMotionAndFocusTrap(t *testing.T) {
	for _, edge := range []nui.Side{nui.SideRight, nui.SideLeft, nui.SideTop, nui.SideBottom} {
		t.Run(fmt.Sprint(edge), func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme := nui.App(c, nui.AppConfig{})
				nui.Button(c, theme, "Open", nui.ButtonOptions{}).OnClick(func() { open = true })
				nui.Slideover(c, theme, &open, nui.SlideoverOptions{Side: edge, Extent: nui.Set(float32(300)), Title: "Side", Footer: func(c *ui.Context, t nui.Theme) {
					nui.Button(c, t, "Finish", nui.ButtonOptions{}).OnClick(func() { open = false })
				}}, func(t nui.Theme) { nui.Button(c, t, "Inside", nui.ButtonOptions{}) })
			}, 700, 500)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			click(t, tt, "Open")
			for _, size := range [][2]int{{700, 500}, {360, 320}} {
				tt.SetSize(size[0], size[1])
				r := bounds(t, tt, "Side")
				if r.X < 0 || r.Y < 0 || r.X+r.W > float32(size[0]) || r.Y+r.H > float32(size[1]) {
					t.Fatalf("outside window: %v", r)
				}
				if (edge == nui.SideLeft || edge == nui.SideRight) && r.W != 300 {
					t.Fatalf("side width %v", r)
				}
				if (edge == nui.SideTop || edge == nui.SideBottom) && r.H != 300 {
					t.Fatalf("side height %v", r)
				}
			}
			click(t, tt, "Inside")
			for range 8 {
				tt.Key(0, ui.KeyTab)
				if tt.Focused("Open") {
					t.Fatal("focus escaped modal scope")
				}
			}
			tt.Key(0, ui.KeyEscape)
			if open || tt.HasText("Inside") || !tt.Focused("Open") {
				t.Fatal("reduced motion close or focus")
			}
		})
	}
}

func TestMenuHoverKeyboardAndRemoval(t *testing.T) {
	var state nui.MenuState
	remove := false
	submit := func() {
		items := []nui.MenuItem{{ID: "export", Label: "Export", Children: []nui.MenuItem{{ID: "csv", Label: "CSV"}}}, {ID: "rename", Label: "Rename"}}
		if remove {
			items = items[1:]
		}
		state.SetItems(items)
	}
	submit()
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			anchor := nui.Button(c, theme, "Actions", nui.ButtonOptions{})
			nui.DropdownMenu(c, theme, anchor, &state, nui.MenuOptions{})
			nui.Button(c, theme, "After menu", nui.ButtonOptions{})
		})
	}, 600, 400)
	click(t, tt, "Actions")
	r := bounds(t, tt, "Export")
	tt.Move(r.X+5, r.Y+5)
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(400 * time.Millisecond)
	if tt.HasText("CSV") || !tt.Focused("Export") {
		t.Fatal("hover reopened dismissed submenu")
	}
	tt.Key(0, ui.KeyRight)
	remove = true
	submit()
	tt.Frame()
	if tt.HasText("CSV") {
		t.Fatal("removed submenu survived")
	}
	tt.Key(0, ui.KeyTab)
	if state.Open || !tt.Focused("After menu") {
		t.Fatal("Tab did not dismiss menu and continue after trigger")
	}
	click(t, tt, "Actions")
	tt.Key(ui.Shift, ui.KeyTab)
	if state.Open || !tt.Focused("Actions") {
		t.Fatal("Shift+Tab did not dismiss menu and return to trigger")
	}
}

func TestToastFocusBackgroundPauseAndLimit(t *testing.T) {
	count := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		nui.Button(c, theme, "Queue", nui.ButtonOptions{}).OnClick(func() {
			count++
			nui.Toast(c, theme, nui.ToastOptions{ID: fmt.Sprint(count), Title: fmt.Sprintf("Notice %d", count), Timeout: time.Second, Action: "Undo"})
		})
		nui.ToastViewport(c, theme, nui.ToastViewportOptions{})
	}, 600, 600)
	// Toast actions use their own per-toast styles; keyboard navigation enters the viewport.
	for range 4 {
		click(t, tt, "Queue")
	}
	if tt.HasText("Notice 1") || !tt.HasText("Notice 4") {
		t.Fatal("native newest-three queue")
	}
	tt.Move(0, 0)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Undo") {
		t.Fatalf("toast action not keyboard reachable: %v", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("Notice 4") {
		t.Fatal("focused toast timeout was not paused")
	}
	// Focus left in the toasts holds them only while the window has it;
	// in a background window their time runs on (MyGo 0.8).
	tt.SetFocused(false)
	tt.Advance(1100 * time.Millisecond)
	if tt.HasText("Notice 4") {
		t.Fatal("background window held the toasts")
	}
	tt.SetFocused(true)
	click(t, tt, "Queue")
	tt.Move(0, 0)
	tt.Advance(1100 * time.Millisecond)
	if tt.HasText("Notice 4") || tt.HasText("Notice 5") {
		t.Fatal("queue did not resume expiry")
	}
}

func TestMenusKeyboardIdentityAndSubmenus(t *testing.T) {
	var menu nui.MenuState
	checked := false
	chosen := ""
	calls := 0
	swap := false
	var submit func()
	submit = func() {
		items := []nui.MenuItem{
			{ID: "rename", Label: "Rename", OnSelect: func() { chosen = "rename"; calls++ }},
			{ID: "disabled", Label: "Unavailable", Disabled: true, OnSelect: func() { t.Error("disabled action") }},
			{ID: "pin", Label: "Pinned", Checked: nui.Set(checked), OnSelect: func() { checked = !checked; calls++; submit() }},
			{ID: "export", Label: "Export", Description: "Choose a format", Children: []nui.MenuItem{{ID: "csv", Label: "CSV", OnSelect: func() { chosen = "csv"; calls++ }}, {ID: "advanced", Label: "Advanced formats", Children: []nui.MenuItem{{ID: "json", Label: "JSON", OnSelect: func() { chosen = "json"; calls++ }}}}}},
			{ID: "delete", Label: "Delete", Color: nui.Error, OnSelect: func() { chosen = "delete"; calls++ }},
		}
		if swap {
			items[0], items[4] = items[4], items[0]
		}
		menu.SetItems(items)
	}
	submit()
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(12).Gap(12).Children(func() {
			anchor := nui.Button(c, theme, "Actions", nui.ButtonOptions{})
			nui.DropdownMenu(c, theme, anchor, &menu, nui.MenuOptions{Label: "Actions menu"})
			nui.Button(c, theme, "Outside", nui.ButtonOptions{})
		})
	}, 600, 480)
	click(t, tt, "Actions")
	if !menu.Open || !tt.Focused("Rename") {
		t.Fatalf("menu initial focus: open=%v texts=%v", menu.Open, tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if !checked || menu.Open || calls != 1 {
		t.Fatalf("checkbox menu: checked=%v open=%v calls=%d", checked, menu.Open, calls)
	}
	if !tt.Focused("Actions") {
		t.Fatal("menu did not restore trigger focus")
	}
	click(t, tt, "Actions")
	tt.Type("exp")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("CSV") {
		t.Fatalf("typeahead/submenu focus: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("JSON") {
		t.Fatal("nested submenu focus")
	}
	tt.Key(0, ui.KeyEscape)
	if !menu.Open || !tt.Focused("Advanced formats") {
		t.Fatal("Escape did not close only grandchild")
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Export") {
		t.Fatal("Left did not restore submenu trigger")
	}
	tt.Key(0, ui.KeyHome)
	swap = true
	submit()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if chosen != "rename" || calls != 2 {
		t.Fatalf("reorder retargeted action %q/%d", chosen, calls)
	}
	click(t, tt, "Actions")
	click(t, tt, "Outside")
	if menu.Open {
		t.Fatal("outside dismissal")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("menu did not settle")
	}
}

func TestMenuPointerContextAndEmpty(t *testing.T) {
	var menu, context nui.MenuState
	result := ""
	menu.SetItems([]nui.MenuItem{{ID: "export", Label: "Export", Children: []nui.MenuItem{{ID: "csv", Label: "Export CSV", OnSelect: func() {
		result = "csv"
	}}}}})
	context.SetItems([]nui.MenuItem{{ID: "copy", Label: "Copy path", OnSelect: func() {
		result = "copy"
	}}})
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(16).Gap(24).Children(func() {
			anchor := nui.Button(c, theme, "More", nui.ButtonOptions{})
			nui.DropdownMenu(c, theme, anchor, &menu, nui.MenuOptions{})
			target := nui.Button(c, theme, "Context target", nui.ButtonOptions{}).Width(240).Height(80)
			nui.ContextMenu(c, theme, target, &context, nui.MenuOptions{Label: "Context actions"})
		})
	}, 600, 400)
	click(t, tt, "More")
	r := bounds(t, tt, "Export")
	tt.Move(r.X+5, r.Y+5)
	tt.Advance(50 * time.Millisecond)
	tt.Move(580, 380)
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Export CSV") {
		t.Fatal("submenu opened after pointer left")
	}
	tt.Move(r.X+5, r.Y+5)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Export CSV") {
		t.Fatal("hover submenu absent")
	}
	click(t, tt, "Export CSV")
	if result != "csv" || menu.Open {
		t.Fatal("submenu pointer choice")
	}
	if err := tt.RightClick("Context target"); err != nil {
		t.Fatal(err)
	}
	if !context.Open || !tt.Focused("Copy path") {
		t.Fatal("right click context menu")
	}
	tt.Key(0, ui.KeyEnter)
	if result != "copy" || context.Open {
		t.Fatal("context action")
	}
	click(t, tt, "Context target")
	tt.Key(ui.Shift, ui.KeyF10)
	if !context.Open {
		t.Fatal("Shift+F10")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyContextMenu)
	if !context.Open {
		t.Fatal("Menu key")
	}
	tt.Key(0, ui.KeyEscape)
	menu.SetItems(nil)
	click(t, tt, "More")
	if !tt.HasText("No actions") {
		t.Fatal("empty menu")
	}
	tt.Key(0, ui.KeyEscape)
	if menu.Open {
		t.Fatal("empty menu Escape")
	}
}

func TestModalSlideoverFocusAndDismiss(t *testing.T) {
	modal, side := false, false
	dismissible := false
	outside, closed := 0, 0
	value := "a"
	selectState := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(16).Gap(12).Children(func() {
			nui.Button(c, theme, "Open modal", nui.ButtonOptions{}).OnClick(func() { modal = true })
			nui.Button(c, theme, "Open side", nui.ButtonOptions{}).OnClick(func() { side = true })
			nui.Button(c, theme, "Outside", nui.ButtonOptions{}).OnClick(func() { outside++ })
			nui.ModalWithOptions(c, theme, &modal, nui.ModalOptions{Title: "Edit workspace", Description: "Changes stay local", Dismissible: nui.Set(dismissible), OnClose: func() { closed++ }, Footer: func(c *ui.Context, t nui.Theme) {
				nui.Button(c, t, "Done", nui.ButtonOptions{}).OnClick(func() { modal = false })
			}}, func(t nui.Theme) {
				nui.Select(c, t, &value, selectState, nui.SelectOptions{Label: "Plan"})
			})
			nui.Slideover(c, theme, &side, nui.SlideoverOptions{Title: "Filters", Extent: nui.Set(float32(300))}, func(t nui.Theme) { nui.Button(c, t, "Apply", nui.ButtonOptions{}).OnClick(func() { side = false }) })
		})
	}, 700, 500)
	click(t, tt, "Open modal")
	tt.Key(0, ui.KeyEscape)
	if !modal || closed != 0 {
		t.Fatal("non dismissible modal escaped")
	}
	clickOver(t, tt, "Outside") // the backdrop covering it must take the press
	if outside != 0 || !modal {
		t.Fatal("modal background interactive")
	}
	click(t, tt, "Plan")
	tt.Key(0, ui.KeyEscape)
	if !modal {
		t.Fatal("child Escape closed modal")
	}
	dismissible = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if modal || closed != 1 || !tt.Focused("Open modal") {
		t.Fatalf("modal close state %v/%d", modal, closed)
	}
	click(t, tt, "Open side")
	tt.Advance(300 * time.Millisecond)
	r := bounds(t, tt, "Filters")
	if r.X < 390 || r.W != 300 {
		t.Fatalf("side geometry %v", r)
	}
	clickOver(t, tt, "Outside")
	if outside != 0 || side {
		t.Fatal("slideover backdrop")
	}
	tt.Advance(300 * time.Millisecond)
	// Removing the modal can start the underlying button's hover transition.
	tt.Advance(250 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("slideover exit kept requesting frames")
	}
	click(t, tt, "Open side")
	tt.Advance(300 * time.Millisecond)
	click(t, tt, "Apply")
	tt.Advance(300 * time.Millisecond)
	if side || !tt.Focused("Open side") {
		t.Fatal("slideover close focus")
	}
}

func TestTooltipTimingAndFocus(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(30).Children(func() {
			anchor := nui.Button(c, theme, "Help", nui.ButtonOptions{})
			nui.Tooltip(c, theme, anchor, "Workspace help", nui.TooltipOptions{})
		})
	}, 400, 240)
	r := bounds(t, tt, "Help")
	tt.Move(r.X+4, r.Y+4)
	tt.Advance(500 * time.Millisecond)
	if tt.HasText("Workspace help") {
		t.Fatal("tooltip too early")
	}
	tt.Advance(150 * time.Millisecond)
	if !tt.HasText("Workspace help") {
		t.Fatal("tooltip absent")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Workspace help") {
		t.Fatal("tooltip Escape")
	}
	tt.Move(390, 220)
	tt.Key(0, ui.KeyTab)
	if !tt.HasText("Workspace help") {
		t.Fatal("keyboard tooltip")
	}
	click(t, tt, "Help")
	if tt.HasText("Workspace help") {
		t.Fatal("tooltip press dismissal")
	}
}

func TestToastQueueClockPauseAndIsolation(t *testing.T) {
	closed, actions := 0, 0
	seq := 0
	view := func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(12).Children(func() {
			nui.Button(c, theme, "Notify", nui.ButtonOptions{}).OnClick(func() {
				seq++
				nui.Toast(c, theme, nui.ToastOptions{ID: "saved", Title: "Saved", Description: "Local changes", Timeout: time.Second, Action: "Undo", OnAction: func() { actions++ }, OnClose: func() { closed++ }})
			})
			nui.Button(c, theme, "Clear toasts", nui.ButtonOptions{}).OnClick(func() { nui.CloseToast(c, "") })
		})
		nui.ToastViewport(c, theme, nui.ToastViewportOptions{})
	}
	tt := ui.NewTester(view, 500, 400)
	other := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		nui.ToastViewport(c, theme, nui.ToastViewportOptions{})
	}, 500, 400)
	click(t, tt, "Notify")
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Saved") || other.HasText("Saved") {
		t.Fatal("window toast isolation")
	}
	r := bounds(t, tt, "Saved")
	tt.Move(r.X+10, r.Y+10)
	tt.Advance(2 * time.Second)
	if !tt.HasText("Saved") || closed != 0 {
		t.Fatal("hover did not pause timeout")
	}
	tt.Move(0, 0)
	tt.Advance(1100 * time.Millisecond)
	if tt.HasText("Saved") || closed != 1 {
		t.Fatalf("timeout %d", closed)
	}
	click(t, tt, "Notify")
	tt.Advance(200 * time.Millisecond)
	click(t, tt, "Undo")
	tt.Frame()
	if actions != 1 || closed != 2 {
		t.Fatal("toast action/close repeated")
	}
	click(t, tt, "Notify")
	click(t, tt, "Notify")
	click(t, tt, "Clear toasts")
	if closed != 3 {
		t.Fatal("same-ID replacement or clear callbacks")
	}
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("cleared toast left animation")
	}
}

func TestModalIdentitySurvivesOtherOverlayRemoval(t *testing.T) {
	open := false
	draft := "Draft"
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		nui.ToastViewport(c, theme, nui.ToastViewportOptions{})
		nui.Button(c, theme, "Open editor", nui.ButtonOptions{}).OnClick(func() {
			nui.Toast(c, theme, nui.ToastOptions{Title: "Transient", Timeout: 300 * time.Millisecond})
			open = true
		})
		nui.ModalWithOptions(c.Key("editor"), theme, &open, nui.ModalOptions{Title: "Editor"}, func(t nui.Theme) {
			nui.Input(c, t, &draft, nui.InputOptions{Label: "Draft text"})
		})
	}, 600, 500)
	click(t, tt, "Open editor")
	click(t, tt, "Draft text")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Edited")
	tt.Move(0, 0)
	tt.Advance(time.Second)
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("Transient") || !tt.Focused("Draft text") {
		t.Fatal("unrelated overlay removal moved modal focus")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft != "Draft" {
		t.Fatal("unrelated overlay removal remounted modal editor")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Open editor") {
		t.Fatal("modal opener identity")
	}
}

func TestKeyedOptionalOverlaysPreserveFollowingEditor(t *testing.T) {
	var state nui.MenuState
	popover := false
	draft := "Draft"
	state.SetItems([]nui.MenuItem{{ID: "one", Label: "One"}})
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			anchor := nui.Button(c, theme, "Actions", nui.ButtonOptions{})
			nui.Tooltip(c.Key("help"), theme, anchor, "Action help", nui.TooltipOptions{})
			nui.DropdownMenu(c.Key("menu"), theme, anchor, &state, nui.MenuOptions{})
			help := nui.Button(c, theme, "Help", nui.ButtonOptions{}).OnClick(func() { popover = !popover })
			nui.Popover(c.Key("help-panel"), theme, help, &popover, nui.PopoverOptions{}, func(t nui.Theme) { ui.Text(c, "Details") })
			nui.Input(c, theme, &draft, nui.InputOptions{Label: "Following editor"})
		})
	}, 500, 400)
	click(t, tt, "Following editor")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Edited")
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "Following editor")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft != "Draft" {
		t.Fatal("optional overlay leaked caller key into following editor")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Again")
	click(t, tt, "Help")
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "Following editor")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft != "Draft" {
		t.Fatal("keyed Popover lost following editor history")
	}
}

func TestToastActionsDefaultToSolidXSInToastColor(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() {
			nui.Toast(c, th, nui.ToastOptions{Title: "Saved", Timeout: time.Hour, Color: nui.Error, Actions: []nui.ToastActionOptions{{Label: "Undo"}}})
		})
		nui.ToastViewport(c, th, nui.ToastViewportOptions{})
	}, 800, 600)
	click(t, tt, "Notify")
	tt.Advance(time.Second)
	undo := bounds(t, tt, "Undo")
	if undo.H != 24 {
		t.Fatalf("action is %v DIPs tall, want XS 24", undo.H)
	}
	if c := tt.Image().RGBAAt(int(undo.X)+3, int(undo.Y+undo.H/2)); c != rgba(nui.Light().Error) {
		t.Fatalf("action surface %v, want the toast's solid error color", c)
	}
}

// Shared recipes aligned with Nuxt UI v4.12: overlay surfaces and motion.

func TestPopoverPaddingAndScaleIn(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			anchor := nui.Button(c, th, "Details", nui.ButtonOptions{}).OnClick(func() { open = !open })
			nui.Popover(c, th, anchor, &open, nui.PopoverOptions{Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Panel {
					e.Label("Popover panel")
				}
			}}, func(nui.Theme) { ui.Text(c, "Inside") })
		})
	}, 400, 300)
	click(t, tt, "Details")
	opening := bounds(t, tt, "Popover panel")
	tt.Advance(50 * time.Millisecond)
	middle := bounds(t, tt, "Popover panel")
	tt.Advance(time.Second)
	settled := bounds(t, tt, "Popover panel")
	if !(opening.W < middle.W && middle.W < settled.W) {
		t.Fatalf("popover did not scale in: widths %v, %v, %v", opening.W, middle.W, settled.W)
	}
	// Scaling from the anchor side keeps the edge facing the anchor in place.
	if opening.Y != settled.Y || opening.X != settled.X {
		t.Fatalf("scale-in moved the anchored corner: %v -> %v", opening, settled)
	}
	if tt.FramePending() {
		t.Fatal("settled popover keeps requesting frames")
	}
	inside := bounds(t, tt, "Inside")
	if inside.X-settled.X != 16 || inside.Y-settled.Y != 16 {
		t.Fatalf("popover content offset (%v, %v), want 16 DIP padding", inside.X-settled.X, inside.Y-settled.Y)
	}

	click(t, tt, "Details")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	click(t, tt, "Details")
	if got := bounds(t, tt, "Popover panel"); got != settled {
		t.Fatalf("reduced motion still animates: %v, want %v", got, settled)
	}
}

func TestTooltipIsOneTruncatedLine(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		a := nui.Button(c, th, "Anchor", nui.ButtonOptions{}).Absolute().Left(150).Top(100)
		nui.Tooltip(c, th, a, "A rather long explanation that cannot fit on one tooltip line", nui.TooltipOptions{Open: &open, MaxWidth: nui.Set(float32(160)), Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Panel {
				e.Label("Tip")
			}
		}})
	}, 500, 300)
	tt.Advance(time.Second)
	tip := bounds(t, tt, "Tip")
	if tip.H != 24 || tip.W > 160 {
		t.Fatalf("tooltip box %v, want one 24 DIP line within its 160 DIP maximum", tip)
	}
	if text := bounds(t, tt, "A rather long explanation that cannot fit on one tooltip line"); text.H != 16 || text.X+text.W > tip.X+tip.W-10 {
		t.Fatalf("tooltip text %v in %v is not one truncated line inside the 10 DIP padding", text, tip)
	}
}

func TestModalScalesInOverFadingBackdrop(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Confirm"}, func(nui.Theme) { ui.Text(c, "Body") })
	}, 600, 400)
	// The backdrop is Elevated at 75% over white; it starts transparent.
	corner := func() uint8 { return tt.Image().RGBAAt(2, 2).G }
	first, panel := corner(), bounds(t, tt, "Confirm")
	tt.Advance(time.Second)
	settled := bounds(t, tt, "Confirm")
	if first <= corner() {
		t.Fatalf("backdrop did not fade in: corner green %d then %d", first, corner())
	}
	if panel.W >= settled.W || settled.W != 512 {
		t.Fatalf("modal did not scale in to 512 DIPs: %v -> %v", panel, settled)
	}
}

func TestMenuRowsUseOptionRecipe(t *testing.T) {
	var state nui.MenuState
	state.SetItems([]nui.MenuItem{{ID: "edit", Label: "Edit", Description: "Change the title"}, {ID: "delete", Label: "Delete", Color: nui.Error}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			anchor := nui.Button(c, th, "Actions", nui.ButtonOptions{})
			nui.DropdownMenu(c, th, anchor, &state, nui.MenuOptions{})
		})
	}, 400, 400)
	click(t, tt, "Actions")
	tt.Advance(time.Second)
	th := nui.Light()
	edit, del := bounds(t, tt, "Edit"), bounds(t, tt, "Delete")
	if del.H != 32 || edit.H != 52 {
		t.Fatalf("menu rows %v and %v; want 32, and 52 with a same-size description", del, edit)
	}
	// The first row has focus: elevated/50, not the opaque elevated surface.
	if got := tt.Image().RGBAAt(int(edit.X)+2, int(edit.Y+edit.H/2)); got == rgba(th.Elevated) || got == white {
		t.Fatalf("highlighted menu row surface %v", got)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Advance(200 * time.Millisecond) // the colour transition
	// Error at 10% over white: a light red, not elevated/50.
	if got := tt.Image().RGBAAt(int(del.X)+2, int(del.Y+del.H/2)); got == white || got.R <= got.G || got.R <= got.B {
		t.Fatalf("highlighted destructive row %v is not tinted with its color", got)
	}
}

func TestModalRegionsAndDividers(t *testing.T) {
	open, withBody := true, true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		var body func(nui.Theme)
		if withBody {
			body = func(nui.Theme) { ui.Text(c, "Body text") }
		}
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Settings", Footer: func(c *ui.Context, th nui.Theme) {
			nui.Button(c, th, "Cancel", nui.ButtonOptions{})
			nui.Button(c, th, "Save", nui.ButtonOptions{})
		}}, body)
	}, 800, 600)
	tt.Advance(time.Second)
	th := nui.Light()
	panel, close, text := bounds(t, tt, "Settings"), bounds(t, tt, "Close Settings"), bounds(t, tt, "Body text")
	if close.W != 32 || close.H != 32 {
		t.Fatalf("close button %v, want MD 32x32", close)
	}
	// The 64 DIP header is followed by a 1 DIP divider, as Nuxt's divide-y
	// border on the next region; the body is padded by 24.
	header := float32(64 + 1)
	if line := tt.Image().RGBAAt(int(panel.X+panel.W/2), int(panel.Y+header)-1); line != rgba(th.Border) {
		t.Fatalf("no divider under the 64 DIP header: %v", line)
	}
	if text.Y-(panel.Y+header) != 24 || text.X-panel.X != 24 {
		t.Fatalf("body text at %v in panel %v; want 24 DIP padding", text, panel)
	}
	if gap := bounds(t, tt, "Save").X - (bounds(t, tt, "Cancel").X + bounds(t, tt, "Cancel").W); gap != 6 {
		t.Fatalf("footer gap %v, want 6", gap)
	}
	height := panel.H
	withBody = false
	tt.Frame()
	if got := bounds(t, tt, "Settings").H; got >= height-24 {
		t.Fatalf("a modal without content keeps a body region: height %v, was %v", got, height)
	}
}

func TestTopSlideoverFitsContent(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Slideover(c, th, &open, nui.SlideoverOptions{Title: "Filters", Side: nui.SideTop}, func(nui.Theme) { ui.Text(c, "One line") })
	}, 800, 700)
	tt.Advance(time.Second)
	// Header 64, the divider, and the body: 24 + one 20 DIP line + 24.
	if r := bounds(t, tt, "Filters"); r.Y != 0 || r.H != 64+1+68 {
		t.Fatalf("top slideover %v; want its content's 133 DIP height", r)
	}
}

func TestToastRecipe(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() { nui.Toast(c, th, nui.ToastOptions{Title: "Saved", Timeout: time.Hour}) })
		nui.ToastViewport(c, th, nui.ToastViewportOptions{})
	}, 800, 600)
	click(t, tt, "Notify")
	tt.Advance(time.Second)
	panel, close := bounds(t, tt, "Saved"), bounds(t, tt, "Dismiss Saved")
	if panel.W != 384 {
		t.Fatalf("toast is %v DIPs wide, want 384", panel.W)
	}
	if close.Y-panel.Y != 16 || panel.X+panel.W-(close.X+close.W) != 16 {
		t.Fatalf("close button %v in toast %v; want 16 DIP padding", close, panel)
	}
	// The SM progress bar runs along the toast's bottom edge.
	im := tt.Image()
	y := int(panel.Y+panel.H) - 2
	if c := im.RGBAAt(int(panel.X+panel.W/2), y); c == white || c == rgba(nui.Light().Border) {
		t.Fatalf("no progress bar at the toast's bottom edge: %v", c)
	}
}

func TestTooltipSeparatesKeys(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		a := nui.Button(c, th, "Anchor", nui.ButtonOptions{}).Absolute().Left(150).Top(100)
		nui.Tooltip(c, th, a, "Save", nui.TooltipOptions{Open: &open, Kbds: []string{"Ctrl", "S"}})
	}, 500, 300)
	tt.Advance(time.Second)
	dot, save, key := bounds(t, tt, "·"), bounds(t, tt, "Save"), bounds(t, tt, "S")
	if !(save.X+save.W <= dot.X && dot.X+dot.W < key.X) {
		t.Fatalf("want text, middle dot, then keys: %v %v %v", save, dot, key)
	}
}

func TestMenuWidthChecksAndKeys(t *testing.T) {
	var state nui.MenuState
	state.SetItems([]nui.MenuItem{{ID: "grid", Label: "Grid", Checked: nui.Set(true)}, {ID: "open", Label: "Open", Shortcut: "Ctrl+O"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			anchor := nui.Button(c, th, "View", nui.ButtonOptions{})
			nui.DropdownMenu(c, th, anchor, &state, nui.MenuOptions{Label: "View menu"})
		})
	}, 500, 400)
	click(t, tt, "View")
	tt.Advance(time.Second)
	panel := bounds(t, tt, "View menu")
	if panel.W >= 240 || panel.W < 128 {
		t.Fatalf("menu is %v DIPs wide; want its content's width, at least 128", panel.W)
	}
	grid := bounds(t, tt, "Grid")
	th := nui.Light()
	if countColor(tt.Image(), grid, rgba(th.Primary)) != 0 {
		t.Fatal("the checked item's mark still uses the primary color")
	}
	// Each key of the shortcut is its own chip.
	if !tt.HasText("O") || tt.HasText("Ctrl+O") {
		t.Fatalf("shortcut not split into keys: %v", tt.Texts())
	}
}

// popupDocs names the docs that describe MyGo's AttachTo room rule, which
// these tests pin: a failure after a MyGo upgrade means they need updating.
const popupDocs = "if MyGo's AttachTo room rule changed, update docs/inputs.md (Popover, Select, InputMenu) and docs/overlays-navigation.md (DropdownMenu, ContextMenu)"

const shortW, shortH = 400, 240

func placementItems(n int) []nui.MenuItem {
	items := make([]nui.MenuItem, n)
	for i := range items {
		items[i] = nui.MenuItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %d", i)}
	}
	return items
}

func placementOptions(n int) []nui.Option[string] {
	options := make([]nui.Option[string], n)
	for i := range options {
		options[i] = nui.Option[string]{Value: fmt.Sprint(i), Label: fmt.Sprintf("Option %d", i)}
	}
	return options
}

func placementListboxItems(n int) []nui.ListboxItem {
	items := make([]nui.ListboxItem, n)
	for i := range items {
		items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Option %d", i)}
	}
	return items
}

func placementTheme(c *ui.Context) nui.Theme {
	th := nui.App(c, nui.AppConfig{})
	th.Motion.Reduce = true
	return th
}

// insideWindow fails unless r lies within a w×h window.
func insideWindow(t *testing.T, what string, r ui.Rect, w, h float32) {
	t.Helper()
	if r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h {
		t.Fatalf("%s %+v is not inside the %vx%v window; %s", what, r, w, h, popupDocs)
	}
}

// fullyVisible fails unless the entry named label shows its full height
// inside panel and the window. Find returns the box clipped to what shows.
func fullyVisible(t *testing.T, tt *ui.Tester, label string, rowH float32, panel ui.Rect, w, h float32) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok || r.H < rowH || r.Y < panel.Y || r.Y+r.H > panel.Y+panel.H || r.Y < 0 || r.Y+r.H > h || r.X+r.W > w {
		t.Fatalf("%s is not fully visible: %+v (row height %v, panel %+v); %s", label, r, rowH, panel, popupDocs)
	}
}

// scrollToEnd scrolls the list under the entry named first to its end.
func scrollToEnd(t *testing.T, tt *ui.Tester, first string) {
	t.Helper()
	r := bounds(t, tt, first)
	for range 6 {
		tt.Scroll(r.X+r.W/2, r.Y+r.H/2, 0, 2000)
		tt.Frame()
	}
}

func TestPopupPlacementDropdownMenuFitsBelow(t *testing.T) {
	var state nui.MenuState
	state.SetItems(placementItems(20))
	tt := ui.NewTester(func(c *ui.Context) {
		th := placementTheme(c)
		a := nui.Button(c, th, "Actions", nui.ButtonOptions{}).Absolute().Left(20).Top(20)
		nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{Label: "Menu panel"})
	}, shortW, shortH)
	click(t, tt, "Actions")
	panel := bounds(t, tt, "Menu panel")
	insideWindow(t, "menu panel", panel, shortW, shortH)
	trigger := bounds(t, tt, "Actions")
	if panel.Y < trigger.Y+trigger.H {
		t.Fatalf("panel %+v covers its trigger %+v; %s", panel, trigger, popupDocs)
	}
	rowH := bounds(t, tt, "Item 0").H
	scrollToEnd(t, tt, "Item 0")
	fullyVisible(t, tt, "Item 19", rowH, bounds(t, tt, "Menu panel"), shortW, shortH)
}

func TestPopupPlacementDropdownMenuOpensAboveNearBottom(t *testing.T) {
	var state nui.MenuState
	state.SetItems(placementItems(20))
	tt := ui.NewTester(func(c *ui.Context) {
		th := placementTheme(c)
		a := nui.Button(c, th, "Actions", nui.ButtonOptions{}).Absolute().Left(20).Top(170)
		nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{Label: "Menu panel"})
	}, shortW, shortH)
	click(t, tt, "Actions")
	panel, trigger := bounds(t, tt, "Menu panel"), bounds(t, tt, "Actions")
	insideWindow(t, "menu panel", panel, shortW, shortH)
	if panel.Y+panel.H > trigger.Y {
		t.Fatalf("panel %+v does not end above its trigger %+v; %s", panel, trigger, popupDocs)
	}
	rowH := float32(32) // MD: a 20 DIP line and 6 DIP padding on each side
	fullyVisible(t, tt, "Item 0", rowH, panel, shortW, shortH)
	scrollToEnd(t, tt, "Item 0")
	fullyVisible(t, tt, "Item 19", rowH, bounds(t, tt, "Menu panel"), shortW, shortH)
}

func TestPopupPlacementFilteredDropdownMenu(t *testing.T) {
	var state nui.MenuState
	state.SetItems(placementItems(20))
	tt := ui.NewTester(func(c *ui.Context) {
		th := placementTheme(c)
		a := nui.Button(c, th, "Actions", nui.ButtonOptions{}).Absolute().Left(20).Top(90)
		nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{Label: "Menu panel", Filter: true, FilterInput: &nui.InputOptions{Label: "Filter items"}})
	}, shortW, shortH)
	click(t, tt, "Actions")
	panel := bounds(t, tt, "Menu panel")
	insideWindow(t, "filtered menu panel", panel, shortW, shortH)
	rowH := bounds(t, tt, "Item 0").H
	scrollToEnd(t, tt, "Item 0")
	panel = bounds(t, tt, "Menu panel")
	if f, ok := tt.Find("Filter items"); !ok || f.H <= 0 || f.Y < panel.Y || f.Y+f.H > panel.Y+panel.H {
		t.Fatalf("filter field %+v left the panel %+v; %s", f, panel, popupDocs)
	}
	fullyVisible(t, tt, "Item 19", rowH, panel, shortW, shortH)
}

func TestPopupPlacementContextMenu(t *testing.T) {
	var state nui.MenuState
	state.SetItems(placementItems(20))
	tt := ui.NewTester(func(c *ui.Context) {
		th := placementTheme(c)
		area := ui.Box(c).Absolute().Left(20).Top(20).Size(200, 200).Label("Area")
		nui.ContextMenu(c, th, area, &state, nui.MenuOptions{Label: "Menu panel"})
	}, shortW, shortH)
	tt.RightClickAt(60, 150)
	tt.Frame()
	panel := bounds(t, tt, "Menu panel")
	insideWindow(t, "context menu panel", panel, shortW, shortH)
	rowH := bounds(t, tt, "Item 0").H
	scrollToEnd(t, tt, "Item 0")
	fullyVisible(t, tt, "Item 19", rowH, bounds(t, tt, "Menu panel"), shortW, shortH)
}

func TestPopupPlacementSelectionLists(t *testing.T) {
	popup := nui.PopoverOptions{Label: "List panel"}
	// Each case returns the view of one component, over state of its own.
	selectState := submittedSelect(placementOptions(20))
	cases := []struct {
		name string
		view func() func(c *ui.Context, th nui.Theme)
		open string
	}{
		{"Select", func() func(*ui.Context, nui.Theme) {
			value := ""
			return func(c *ui.Context, th nui.Theme) {
				nui.Select(c, th, &value, selectState, nui.SelectOptions{Placeholder: "Pick one", Popup: popup})
			}
		}, "Pick one"},
		{"SelectMenu", func() func(*ui.Context, nui.Theme) {
			var value []string
			var state nui.SelectMenuState
			listSelection := chosenSelection(value)
			state.SetItems(placementListboxItems(20))
			return func(c *ui.Context, th nui.Theme) {
				nui.SelectMenu(c, th, listSelection, &state, nui.SelectMenuOptions{Placeholder: "Pick some", Popup: popup})
			}
		}, "Pick some"},
		{"InputMenu", func() func(*ui.Context, nui.Theme) {
			var state nui.SearchState
			state.SetOptions(placementOptions(20))
			return func(c *ui.Context, th nui.Theme) {
				nui.InputMenu(c, th, &state, nui.InputMenuOptions{Label: "Search", OpenOnClick: nui.Set(true), Popup: popup})
			}
		}, "Search"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view := tc.view()
			tt := ui.NewTester(func(c *ui.Context) {
				th := placementTheme(c)
				ui.Box(c).Absolute().Left(20).Top(90).Width(200).Children(func() { view(c, th) })
			}, shortW, shortH)
			click(t, tt, tc.open)
			panel := bounds(t, tt, "List panel")
			insideWindow(t, tc.name+" panel", panel, shortW, shortH)
			if trigger := bounds(t, tt, tc.open); panel.Y < trigger.Y+trigger.H && panel.Y+panel.H > trigger.Y {
				t.Fatalf("panel %+v covers its trigger %+v; %s", panel, trigger, popupDocs)
			}
			rowH := bounds(t, tt, "Option 0").H
			scrollToEnd(t, tt, "Option 0")
			fullyVisible(t, tt, "Option 19", rowH, bounds(t, tt, "List panel"), shortW, shortH)
		})
	}
}

func TestPopupPlacementInputMenuEmptyMessage(t *testing.T) {
	var state nui.SearchState
	state.SetOptions(placementOptions(20))
	tt := ui.NewTester(func(c *ui.Context) {
		th := placementTheme(c)
		ui.Box(c).Absolute().Left(20).Top(90).Width(200).Children(func() {
			nui.InputMenu(c, th, &state, nui.InputMenuOptions{Label: "Search", OpenOnClick: nui.Set(true), Popup: nui.PopoverOptions{Label: "List panel"}})
		})
	}, shortW, shortH)
	click(t, tt, "Search")
	tt.Type("missing")
	tt.Frame()
	panel, empty := bounds(t, tt, "List panel"), bounds(t, tt, "No matching data")
	// The message sits below the empty list, inside the panel's 4 DIP padding.
	if empty.H <= 0 || empty.Y != panel.Y+4 || empty.Y+empty.H > panel.Y+panel.H || empty.X < panel.X || empty.X+empty.W > panel.X+panel.W {
		t.Fatalf("empty message %+v moved within panel %+v", empty, panel)
	}
}

func TestPopupPlacementPopover(t *testing.T) {
	for _, top := range []float32{20, 170} {
		t.Run(fmt.Sprint(top), func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				th := placementTheme(c)
				a := nui.Button(c, th, "Open", nui.ButtonOptions{}).Absolute().Left(20).Top(top).OnClick(func() { open = !open })
				nui.Popover(c, th, a, &open, nui.PopoverOptions{Label: "Popover panel"}, func(nui.Theme) {
					ui.Column(c).Children(func() {
						for i := range 12 {
							ui.Text(c.Key(i), fmt.Sprintf("Line %d", i)).Height(24)
						}
					})
				})
			}, shortW, shortH)
			click(t, tt, "Open")
			panel, trigger := bounds(t, tt, "Popover panel"), bounds(t, tt, "Open")
			insideWindow(t, "popover panel", panel, shortW, shortH)
			if top == 170 {
				if panel.Y+panel.H > trigger.Y {
					t.Fatalf("panel %+v does not end above its trigger %+v; %s", panel, trigger, popupDocs)
				}
				fullyVisible(t, tt, "Line 0", 24, panel, shortW, shortH)
			} else if panel.Y < trigger.Y+trigger.H {
				t.Fatalf("panel %+v covers its trigger %+v; %s", panel, trigger, popupDocs)
			}
		})
	}
}

func TestPopupPlacementFittingPopupKeepsItsSize(t *testing.T) {
	t.Run("short menu", func(t *testing.T) {
		var state nui.MenuState
		state.SetItems(placementItems(3))
		tt := ui.NewTester(func(c *ui.Context) {
			th := placementTheme(c)
			a := nui.Button(c, th, "Actions", nui.ButtonOptions{}).Absolute().Left(20).Top(20)
			nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{Label: "Menu panel"})
		}, 500, 400)
		click(t, tt, "Actions")
		panel, first, last := bounds(t, tt, "Menu panel"), bounds(t, tt, "Item 0"), bounds(t, tt, "Item 2")
		top, bottom := first.Y-panel.Y, panel.Y+panel.H-(last.Y+last.H)
		if top <= 0 || top != bottom || last.H != first.H || last.Y != first.Y+2*first.H {
			t.Fatalf("panel %+v does not hug its rows %+v..%+v; %s", panel, first, last, popupDocs)
		}
	})
	t.Run("MaxHeight in a tall window", func(t *testing.T) {
		value := ""
		selectState := submittedSelect(placementOptions(40))
		tt := ui.NewTester(func(c *ui.Context) {
			th := placementTheme(c)
			ui.Box(c).Absolute().Left(20).Top(20).Width(200).Children(func() {
				nui.Select(c, th, &value, selectState, nui.SelectOptions{Placeholder: "Pick one", Popup: nui.PopoverOptions{Label: "List panel"}})
			})
		}, 500, 800)
		click(t, tt, "Pick one")
		// docs/inputs.md: selection popups default to a 240 DIP maximum height.
		if panel := bounds(t, tt, "List panel"); panel.H > 240 || panel.H < 200 {
			t.Fatalf("panel %+v ignores the default 240 DIP MaxHeight", panel)
		}
	})
}

func TestParityControlledTooltipFocusAndExternalClose(t *testing.T) {
	open, second := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			a := nui.Button(c, th, "First", nui.ButtonOptions{})
			nui.Tooltip(c, th, a, "First tip", nui.TooltipOptions{Open: &open})
			b := nui.Button(c, th, "Second", nui.ButtonOptions{})
			nui.Tooltip(c, th, b, "Second tip", nui.TooltipOptions{Open: &second})
		})
	}, 500, 300)
	tt.Key(0, ui.KeyTab)
	if !open || !tt.HasText("First tip") {
		t.Fatal("keyboard focus should open controlled tooltip")
	}
	open = false
	tt.Frame()
	tt.Advance(time.Second)
	if open || tt.HasText("First tip") {
		t.Fatal("external false should stay closed while focused")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if open || !second || tt.HasText("First tip") || !tt.HasText("Second tip") {
		t.Fatal("blur and next focus should transfer tooltip ownership")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if second || tt.HasText("Second tip") {
		t.Fatal("Escape should publish closed state")
	}
}

func TestParityPopoverNonDismissibleKeepsFocus(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		a := nui.Button(c, th, "Open", nui.ButtonOptions{}).OnClick(func() { open = true })
		nui.Popover(c, th, a, &open, nui.PopoverOptions{Dismissible: nui.Set(false)}, func(th nui.Theme) { nui.Button(c, th, "Inside", nui.ButtonOptions{}) })
	}, 500, 300)
	click(t, tt, "Open")
	click(t, tt, "Inside")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !open || !tt.Focused("Inside") {
		t.Fatalf("Escape: open=%v insideFocused=%v triggerFocused=%v", open, tt.Focused("Inside"), tt.Focused("Open"))
	}
}

func TestParityControlledTooltipHoverAndClick(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		a := nui.Button(c, th, "Help", nui.ButtonOptions{})
		nui.Tooltip(c, th, a, "Tip", nui.TooltipOptions{Open: &open})
	}, 500, 300)
	r := bounds(t, tt, "Help")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(2 * time.Second)
	if !open {
		t.Error("controlled tooltip does not publish open on hover")
	}
	open = true
	tt.Frame()
	click(t, tt, "Help")
	if open {
		t.Error("controlled tooltip does not close on trigger click")
	}
}

func TestPropsHoverPopoverAndControlledTooltip(t *testing.T) {
	open, tip, dismiss := false, false, true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(30).Gap(12).Children(func() {
			a := nui.Button(c, th, "Hover", nui.ButtonOptions{})
			nui.Popover(c, th, a, &open, nui.PopoverOptions{Label: "Hover panel", Mode: nui.PopoverHover, OpenDelay: 200 * time.Millisecond, CloseDelay: 100 * time.Millisecond, Dismissible: nui.Set(dismiss)}, func(th nui.Theme) { nui.Button(c, th, "Inside", nui.ButtonOptions{}) })
			a = nui.Button(c, th, "Help", nui.ButtonOptions{})
			nui.Tooltip(c, th, a, "Help text", nui.TooltipOptions{Open: &tip, Placement: nui.Set(nui.RightStart), Kbds: []string{"Ctrl", "K"}})
		})
	}, 600, 400)
	r := bounds(t, tt, "Hover")
	tt.Move(r.X+4, r.Y+4)
	tt.Advance(199 * time.Millisecond)
	if open {
		t.Fatal("hover delay ignored")
	}
	tt.Advance(2 * time.Millisecond)
	if !open || !tt.HasText("Inside") {
		t.Fatal("hover did not open")
	}
	p := bounds(t, tt, "Hover panel")
	tt.Move(r.X+4, (r.Y+r.H+p.Y)/2)
	tt.Advance(150 * time.Millisecond)
	if !open {
		t.Fatal("anchor gap closed popup")
	}
	tt.Move(p.X+8, p.Y+8)
	tt.Advance(150 * time.Millisecond)
	if !open {
		t.Fatal("hover panel did not keep popup open")
	}
	tt.Move(590, 390)
	tt.Advance(99 * time.Millisecond)
	if !open {
		t.Fatal("close delay ignored")
	}
	tt.Advance(2 * time.Millisecond)
	if open {
		t.Fatal("hover did not close")
	}
	tt.Move(r.X+4, r.Y+4)
	tt.Advance(201 * time.Millisecond)
	dismiss = false
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if !open {
		t.Fatal("non-dismissible Escape")
	}
	dismiss = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open {
		t.Fatal("dismissed hover reopened without pointer leaving")
	}
	tip = true
	tt.Frame()
	if !tt.HasText("Help text") || !tt.HasText("K") {
		t.Fatal("controlled tooltip/keys")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tip || tt.HasText("Help text") {
		t.Fatal("controlled tooltip Escape")
	}
}

func TestPropsToastActionsAndProgress(t *testing.T) {
	actions, closed := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() {
			nui.Toast(c, th, nui.ToastOptions{Title: "Ready", Description: "Two actions", Timeout: time.Second, Orientation: nui.Set(nui.Horizontal), Close: nui.Set(false), OnClose: func() { closed++ }, Actions: []nui.ToastActionOptions{{Label: "Keep", Close: nui.Set(false), OnAction: func() { actions++ }}, {Label: "Done", OnAction: func() { actions++ }}}})
		})
		nui.ToastViewport(c, th, nui.ToastViewportOptions{})
	}, 650, 350)
	click(t, tt, "Notify")
	if tt.HasText("Dismiss Ready") {
		t.Fatal("close=false")
	}
	click(t, tt, "Keep")
	tt.Advance(2 * time.Second)
	if !tt.HasText("Ready") || actions != 1 || closed != 0 {
		t.Fatal("action retention / focused toast pause")
	}
	click(t, tt, "Done")
	tt.Advance(time.Second)
	if tt.HasText("Ready") || actions != 2 || closed != 1 {
		t.Fatalf("toast close actions=%d close=%d", actions, closed)
	}
}

func TestToastPositionsAndNewestOrderInBothDirections(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for position := nui.ToastBottomRight; position <= nui.ToastTopCenter; position++ {
			t.Run(fmt.Sprintf("%d/rtl=%v", position, rtl), func(t *testing.T) {
				count := 0
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					th.Motion.Reduce = true
					nui.Button(c, th, "Notify", nui.ButtonOptions{}).Absolute().Left(250).Top(180).Width(100).OnClick(func() {
						count++
						nui.Toast(c, th, nui.ToastOptions{Title: fmt.Sprintf("Notice %d", count), Timeout: -1})
					})
					nui.ToastViewport(c, th, nui.ToastViewportOptions{Position: position})
				}, 600, 400)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				click(t, tt, "Notify")
				click(t, tt, "Notify")
				old, newest := bounds(t, tt, "Notice 1"), bounds(t, tt, "Notice 2")
				wantX := float32(200)
				if position == nui.ToastBottomLeft || position == nui.ToastTopLeft {
					wantX = 16
				}
				if position == nui.ToastBottomCenter || position == nui.ToastTopCenter {
					wantX = 108
				}
				if newest.X != wantX {
					t.Fatalf("physical position x=%v, want %v", newest.X, wantX)
				}
				if position >= nui.ToastTopRight {
					if newest.Y != 16 || newest.Y >= old.Y {
						t.Fatalf("newest top toast not at edge: old=%v new=%v", old, newest)
					}
				} else if newest.Y <= old.Y || newest.Y+newest.H != 384 {
					t.Fatalf("newest bottom toast not at edge: old=%v new=%v", old, newest)
				}
			})
		}
	}
}

func TestToastDescriptionOnlyAndActionSpacing(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() {
			nui.Toast(c, th, nui.ToastOptions{Description: "Description only", Timeout: -1, Actions: []nui.ToastActionOptions{{Label: "Run"}, {Label: "Keep"}}, UI: nui.Styles{nui.Actions: {Gap: nui.Set(float32(20))}}})
		})
		nui.ToastViewport(c, th, nui.ToastViewportOptions{Position: nui.ToastTopLeft})
	}, 600, 400)
	click(t, tt, "Notify")
	desc, run, keep := bounds(t, tt, "Description only"), bounds(t, tt, "Run"), bounds(t, tt, "Keep")
	if desc.Y != 32 {
		t.Errorf("empty title reserves a line: description=%v", desc)
	}
	if gap := run.Y - desc.Y - desc.H; gap != 10 {
		t.Errorf("vertical action gap=%v, want 10", gap)
	}
	if gap := keep.X - run.X - run.W; gap != 20 {
		t.Errorf("Actions.Gap=%v, want 20", gap)
	}
}

func TestToastHorizontalActionsAreCentered(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() {
			nui.Toast(c, th, nui.ToastOptions{Title: "Centered notice", Description: "First line\nSecond line", Timeout: -1, Orientation: nui.Set(nui.Horizontal), Actions: []nui.ToastActionOptions{{Label: "Run"}}})
		})
		nui.ToastViewport(c, th, nui.ToastViewportOptions{Position: nui.ToastTopLeft})
	}, 600, 400)
	click(t, tt, "Notify")
	panel, action, close := bounds(t, tt, "Centered notice"), bounds(t, tt, "Run"), bounds(t, tt, "Dismiss Centered notice")
	for _, r := range []ui.Rect{action, close} {
		if math.Abs(float64(r.Y+r.H/2-panel.Y-panel.H/2)) > 1 {
			t.Fatalf("horizontal control is not centered: panel=%v control=%v", panel, r)
		}
	}
}

func TestToastWidthFitsCustomViewportPadding(t *testing.T) {
	padding := float32(48)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() { nui.Toast(c, th, nui.ToastOptions{Title: "Padded notice", Timeout: -1}) })
		nui.ToastViewport(c, th, nui.ToastViewportOptions{UI: nui.Styles{nui.Root: {PaddingX: nui.Set(padding)}}})
	}, 400, 300)
	click(t, tt, "Notify")
	if r := bounds(t, tt, "Padded notice"); r.X < 48 || r.X+r.W > 352 || r.W > 304 {
		t.Fatalf("toast escapes the configured viewport padding: %v", r)
	}
	padding = 0
	tt.Frame()
	if r := bounds(t, tt, "Padded notice"); r.W != 384 || r.X+r.W != 400 {
		t.Fatalf("zero padding retained a hidden width limit: %v", r)
	}
}

func TestToastAvatarCloseAndProgressSnapshots(t *testing.T) {
	closed := 0
	avatar := nui.AvatarOptions{Text: "AB", Alt: "Toast avatar"}
	close := nui.ButtonOptions{Size: nui.XL, AccessibleLabel: "Configured close", Loading: true, Style: func(_, _, leading, _ ui.Element) { leading.Label("Configured close icon") }}
	progress := nui.ToastProgressOptions{Color: nui.Error, UI: nui.Styles{nui.Indicator: {Background: nui.Set(ui.RGB(255, 0, 255))}}}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Disabled = true
		nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() {
			nui.Toast(c, th, nui.ToastOptions{ID: "stable", Title: "Snapshot notice", Description: "Description", Icon: lucide.Info(), Avatar: &avatar, CloseOptions: &close, CloseIcon: lucide.Check(), ProgressOptions: &progress, Timeout: time.Hour, OnClose: func() { closed++ }})
		})
		nui.ToastViewport(c, th, nui.ToastViewportOptions{})
	}, 600, 400)
	click(t, tt, "Notify")
	if r := bounds(t, tt, "Toast avatar"); r.W != 44 || r.H != 44 {
		t.Fatalf("toast avatar default=%v", r)
	}
	if !tt.HasText("AB") || bounds(t, tt, "Configured close icon").W != 24 {
		t.Fatal("avatar or configured close size missing")
	}
	panel := bounds(t, tt, "Snapshot notice")
	bar := func() color.RGBA { return tt.Image().RGBAAt(int(panel.X+panel.W/2), int(panel.Y+panel.H-2)) }
	if bar() != rgba(ui.RGB(255, 0, 255)) {
		t.Fatalf("progress UI override not drawn: %v", bar())
	}
	avatar.Text = "ZZ"
	close.Loading = false
	progress.UI[nui.Indicator] = nui.PartStyle{Background: nui.Set(ui.RGB(0, 255, 0))}
	tt.Frame()
	click(t, tt, "Configured close")
	if closed != 0 || !tt.HasText("AB") || tt.HasText("ZZ") || bar() != rgba(ui.RGB(255, 0, 255)) {
		t.Fatal("queued appearance changed with caller-owned configuration")
	}
	click(t, tt, "Notify")
	if !tt.HasText("ZZ") {
		t.Fatal("same-ID replacement did not update avatar")
	}
	click(t, tt, "Configured close")
	if closed != 1 {
		t.Fatalf("custom close notifications=%d", closed)
	}
}

func TestToastActionIdentityAcrossReplacementAndOrientation(t *testing.T) {
	swapped, horizontal := false, false
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		publish := func() {
			actions := []nui.ToastActionOptions{{ID: "keep", Label: "Keep", Close: nui.Set(false), OnAction: func() { chosen = "keep" }}, {ID: "review", Label: "Review", Close: nui.Set(false), OnAction: func() { chosen = "review" }}}
			if swapped {
				actions[0], actions[1] = actions[1], actions[0]
			}
			orientation := nui.Vertical
			if horizontal {
				orientation = nui.Horizontal
			}
			nui.Toast(c, th, nui.ToastOptions{ID: "actions", Title: "Actions notice", Actions: actions, Orientation: nui.Set(orientation), Timeout: -1})
		}
		nui.Button(c.Key("notify"), th, "Notify", nui.ButtonOptions{}).OnClick(publish)
		nui.Button(c.Key("update"), th, "Update notice", nui.ButtonOptions{}).KeepFocus().OnClick(publish)
		nui.ToastViewport(c, th, nui.ToastViewportOptions{})
	}, 800, 500)
	click(t, tt, "Notify")
	click(t, tt, "Keep")
	swapped = true
	click(t, tt, "Update notice")
	if !tt.Focused("Keep") {
		t.Fatal("action reordering moved focus to another action")
	}
	horizontal = true
	click(t, tt, "Update notice")
	if !tt.Focused("Keep") {
		t.Fatal("orientation replacement discarded focused action")
	}
	chosen = ""
	tt.Key(0, ui.KeyEnter)
	if chosen != "keep" {
		t.Fatalf("focused action activated %q", chosen)
	}
}

func TestToastDoesNotRetainSourceFieldDisabledState(t *testing.T) {
	pending := false
	actions := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		th.Motion.Reduce = true
		nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() { pending = true })
		nui.FieldGroup(c, th, nui.FieldGroupOptions{Disabled: true}, []nui.FieldGroupItem{{ID: "source", Build: func(c *ui.Context, inner nui.Theme) ui.Element {
			if pending {
				pending = false
				nui.Toast(c, inner, nui.ToastOptions{Title: "Field result", Timeout: -1, Actions: []nui.ToastActionOptions{{ID: "run", Label: "Run action", Close: nui.Set(false), OnAction: func() { actions++ }}}})
			}
			return nui.Button(c, inner, "Disabled field", nui.ButtonOptions{})
		}}})
		nui.ToastViewport(c, th, nui.ToastViewportOptions{})
	}, 600, 400)
	click(t, tt, "Notify")
	click(t, tt, "Run action")
	if actions != 1 {
		t.Fatal("source field disabled the independent toast action")
	}
	click(t, tt, "Dismiss Field result")
	if tt.HasText("Field result") {
		t.Fatal("source field disabled the toast close action")
	}
}

// A window out of sight draws no frames: a toast whose time runs out
// meanwhile closes, running OnClose, as the window shows again.
func TestToastExpiringOutOfSightClosesWhenShown(t *testing.T) {
	closed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Button(c.Key("notify"), th, "Notify", nui.ButtonOptions{}).OnClick(func() {
			nui.Toast(c, th, nui.ToastOptions{Title: "Saved", Timeout: time.Second, OnClose: func() { closed++ }})
		})
		nui.ToastViewport(c.Key("toasts"), th, nui.ToastViewportOptions{})
	}, 500, 350)
	click(t, tt, "Notify")
	tt.Move(0, 0)
	if !tt.HasText("Saved") {
		t.Fatal("the toast did not show")
	}
	tt.SetWindowHidden(true)
	tt.Advance(3 * time.Second)
	if closed != 0 {
		t.Fatalf("OnClose ran %d times while the window was out of sight", closed)
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	if closed != 1 || tt.HasText("Saved") {
		t.Fatalf("after showing again: OnClose %d times, texts %q", closed, tt.Texts())
	}
}
