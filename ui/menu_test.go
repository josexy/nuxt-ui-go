package nui_test

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestMenuCallbacksCheckedStateAndStableHighlight(t *testing.T) {
	open, pinned := ui.NewSignal(false), ui.NewSignal(false)
	reverse, disabled := ui.NewSignal(false), ui.NewSignal(false)
	var actions []string
	opens, checks := 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		items := ui.NewMemoFunc(func() []nui.MenuItem {
			a := []nui.MenuItem{
				{ID: "edit", Label: "Edit", OnSelect: func() { actions = append(actions, "edit") }},
				{ID: "disabled", Label: "Disabled action", Disabled: true, OnSelect: func() { actions = append(actions, "disabled") }},
				{ID: "copy", Label: "Copy", OnSelect: func() { actions = append(actions, "copy") }},
				{ID: "pin", Label: "Pinned", Checked: nui.Set(pinned.Get()), Close: nui.Set(false), OnCheckedChange: func(v bool) { pinned.Set(v); checks++ }, OnSelect: func() { actions = append(actions, "pin") }},
			}
			if reverse.Get() {
				slices.Reverse(a)
			}
			return a
		}, nil)
		anchor := nui.Button(th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(th, anchor, open, items, func() nui.MenuOptions {
			return nui.MenuOptions{Label: "Commands", Disabled: disabled.Get(), OnOpenChange: func(bool) { opens++ }}
		})
	}, 600, 440)
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyDown)
	reverse.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(actions, []string{"copy"}) || open.Peek() || opens != 2 || !tt.Focused("Actions") {
		t.Fatalf("stable highlight/action/focus: %v, open %v, notifications %d", actions, open.Peek(), opens)
	}
	open.Set(true)
	tt.Frame()
	click(t, tt, "Pinned")
	if !open.Peek() || !pinned.Peek() || checks != 1 || opens != 2 || len(actions) != 2 {
		t.Fatalf("checked action: %v, checks %d, opens %d", actions, checks, opens)
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "Actions")
	if open.Peek() || opens != 2 {
		t.Fatal("disabled menu opened or notified on app change")
	}
	clean(t, tt)
}

func TestMenuFilterLeavesCharacterKeysToEditor(t *testing.T) {
	for _, contextMenu := range []bool{false, true} {
		t.Run(fmt.Sprint(contextMenu), func(t *testing.T) {
			open, query := ui.NewSignal(false), ui.NewSignal("")
			selected, shortcuts, edits := 0, 0, 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				ui.Shortcut(0, ui.KeyA, func() { shortcuts++ })
				anchor := nui.Button(th, "Actions", nui.ButtonOptions{})
				items := []nui.MenuItem{{ID: "alpha", Label: "Alpha", OnSelect: func() { selected++ }}}
				o := nui.MenuOptions{Filter: true, SearchTerm: query, FilterInput: &nui.InputOptions{Label: "Find action"}, OnSearchTermChange: func(string) { edits++ }}
				if contextMenu {
					nui.ContextMenu(th, anchor, open, items, o)
				} else {
					nui.DropdownMenu(th, anchor, open, items, o)
				}
			}, 500, 340)
			click(t, tt, "Actions")
			if contextMenu {
				tt.Key(ui.Shift, ui.KeyF10)
			}
			tt.Key(0, ui.KeySpace)
			tt.Key(0, ui.KeyA)
			// The platform dispatches the key and commits its text separately.
			tt.Type("a")
			if !open.Peek() || selected != 0 || shortcuts != 0 || !tt.Focused("Find action") || query.Peek() != "a" || edits != 1 {
				t.Fatalf("filter focus or input lost: open=%v selections=%d shortcuts=%d query=%q edits=%d", open.Peek(), selected, shortcuts, query.Peek(), edits)
			}
			tt.Compose("lin", 3)
			tt.Key(0, ui.KeyEnter)
			if selected != 0 || !open.Peek() {
				t.Fatal("composition activated a menu item")
			}
			tt.Compose("", 0)
			tt.Type("l")
			tt.Key(0, ui.KeyEscape)
			if !open.Peek() || query.Peek() != "" {
				t.Fatal("Escape did not clear the filter first")
			}
			tt.Key(0, ui.KeyEnter)
			if selected != 1 || open.Peek() || !tt.Focused("Actions") {
				t.Fatal("Enter failed to choose once and restore focus")
			}
			tt.Key(0, ui.KeyA)
			if shortcuts != 1 || selected != 1 {
				t.Fatal("window shortcut did not resume on the trigger", shortcuts, selected)
			}
			clean(t, tt)
		})
	}
}

func TestRootMenuBackArrowKeepsMenuOpen(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		open := ui.NewSignal(false)
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{DisableAnimations: true})
			a := nui.Button(th, "Actions", nui.ButtonOptions{})
			nui.DropdownMenu(th, a, open, []nui.MenuItem{{ID: "one", Label: "One"}}, nui.MenuOptions{})
		}, 400, 300)
		key := ui.KeyLeft
		if rtl {
			tt.SetDirection(ui.RightToLeft)
			key = ui.KeyRight
		}
		click(t, tt, "Actions")
		tt.Key(0, key)
		if !open.Peek() {
			t.Fatal("root back arrow closed the menu")
		}
		clean(t, tt)
	}
}

func TestMenuPointerAfterChangingClosePolicy(t *testing.T) {
	open, closeOnClick := ui.NewSignal(false), ui.NewSignal(true)
	calls, builds := 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		trigger := nui.Button(th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(th, trigger, open, func() []nui.MenuItem {
			return []nui.MenuItem{{ID: "same", Label: "Mark", Close: nui.Set(closeOnClick.Get()), OnSelect: func() { calls++ }, Build: func(nui.Theme) { builds++; ui.Text("Mark") }}}
		}, nui.MenuOptions{Filter: true, FilterInput: &nui.InputOptions{Label: "Filter actions"}})
	}, 450, 350)
	click(t, tt, "Actions")
	tt.Type("Ma")
	closeOnClick.Set(false)
	tt.Frame()
	click(t, tt, "Mark")
	if !tt.Focused("Filter actions") || !open.Peek() || calls != 1 || builds != 1 {
		t.Fatalf("filter lost focus or rebuilt: open=%v calls=%d builds=%d", open.Peek(), calls, builds)
	}
	tt.Type("r")
	if search, ok := tt.AccessNamed("Filter actions"); !ok || search.Value != "Mar" {
		t.Fatal("filter draft lost")
	}
	closeOnClick.Set(true)
	tt.Frame()
	click(t, tt, "Mark")
	if !tt.Focused("Actions") || open.Peek() || calls != 2 || builds != 1 {
		t.Fatal("closing action lost state")
	}
	clean(t, tt)
}

func TestMenuPublicationKeepsOpenSubmenuAndItsContent(t *testing.T) {
	open, checked := ui.NewSignal(false), ui.NewSignal(false)
	label := ui.NewSignal("Choice")
	leaf := ui.NewSignal(false)
	builds, changes := 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(th, anchor, open, func() []nui.MenuItem {
			if leaf.Get() {
				return []nui.MenuItem{{ID: "parent", Label: "Parent"}}
			}
			return []nui.MenuItem{{ID: "parent", Label: "Parent", Children: []nui.MenuItem{{ID: "choice", Label: label.Get(), Checked: nui.Set(checked.Get()), Close: nui.Set(false), OnCheckedChange: func(on bool) { checked.Set(on); changes++ }, Build: func(nui.Theme) { builds++; ui.Text(label) }}}}}
		}, nui.MenuOptions{Label: "Root"})
	}, 600, 400)
	click(t, tt, "Actions")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	label.Set("Renamed choice")
	tt.Frame()
	choice, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Renamed choice")
	if !open.Peek() || !ok || !choice.Checked || builds != 1 || changes != 1 {
		t.Fatalf("publication rebuilt or lost submenu: found=%v checked=%v builds=%d changes=%d", ok, choice.Checked, builds, changes)
	}
	tt.Key(0, ui.KeyEnter)
	if checked.Peek() || changes != 2 {
		t.Fatal("updated submenu lost keyboard activation")
	}
	leaf.Set(true)
	tt.Frame()
	if parent, ok := tt.AccessByRole(ui.RoleMenuItem, "Parent"); !ok || parent.Expanded || parent.Expandable || tt.HasText("Renamed choice") {
		t.Errorf("leaf retained a submenu: %+v", parent)
	}
	leaf.Set(false)
	tt.Frame()
	if tt.HasText("Renamed choice") {
		t.Error("republishing children reopened the old submenu")
	}
	clean(t, tt)
}

func TestMenuHoverSubmenuDoesNotStealFilterFocus(t *testing.T) {
	open := ui.NewSignal(false)
	var anchor ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor = nui.Button(th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(th, anchor, open, []nui.MenuItem{{ID: "parent", Label: "Parent", Children: []nui.MenuItem{
			{ID: "keep", Label: "Pin", Close: nui.Set(false)},
			{ID: "child", Label: "Child"},
		}}}, nui.MenuOptions{Filter: true, FilterInput: &nui.InputOptions{Label: "Search"}})
	}, 600, 400)
	click(t, tt, "Actions")
	if err := tt.Hover("Parent"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Child") || !tt.Focused("Search") {
		t.Fatal("hover submenu stole search focus")
	}
	click(t, tt, "Pin")
	if !tt.Focused("Search") || !open.Peek() {
		t.Fatal("non-closing submenu action stole parent filter focus")
	}
	click(t, tt, "Child")
	if open.Peek() || !anchor.Focused() || anchor.FocusVisible() {
		t.Fatalf("submenu click returned focus=%v visible=%v", anchor.Focused(), anchor.FocusVisible())
	}
	clean(t, tt)
}

func TestSubmenuActivationReturnsFocus(t *testing.T) {
	for _, keys := range []bool{false, true} {
		open := ui.NewSignal(false)
		var anchor ui.Element
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{DisableAnimations: true})
			anchor = nui.Button(th, "Actions", nui.ButtonOptions{})
			nui.DropdownMenu(th, anchor, open, []nui.MenuItem{{ID: "p", Label: "Parent", Children: []nui.MenuItem{{ID: "c", Label: "Child"}}}}, nui.MenuOptions{})
		}, 600, 400)
		click(t, tt, "Actions")
		tt.Key(0, ui.KeyRight)
		if keys {
			tt.Key(0, ui.KeyEnter)
		} else {
			click(t, tt, "Child")
		}
		if open.Peek() || !anchor.Focused() || anchor.FocusVisible() != keys {
			t.Errorf("keys=%v open=%v focus=%v visible=%v", keys, open.Peek(), anchor.Focused(), anchor.FocusVisible())
		}
		clean(t, tt)
	}
}

func TestMenuSubmenuFilterIMEAndFocusReturn(t *testing.T) {
	open, query := ui.NewSignal(false), ui.NewSignal("")
	selected, queries := "", 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Export actions", nui.ButtonOptions{})
		nui.DropdownMenu(th, anchor, open, []nui.MenuItem{
			{ID: "export", Label: "Export", Children: []nui.MenuItem{
				{ID: "csv", Label: "CSV", OnSelect: func() { selected = "csv" }},
				{ID: "json", Label: "JSON", OnSelect: func() { selected = "json" }},
			}, Content: &nui.MenuContentOptions{Filter: true, SearchTerm: query, FilterInput: &nui.InputOptions{Label: "Export search"}, OnSearchTermChange: func(string) { queries++ }}},
		}, nui.MenuOptions{Label: "Root commands"})
	}, 760, 500)
	click(t, tt, "Export actions")
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.Focused("Export search") {
		t.Fatal("submenu filter did not receive focus")
	}
	tt.Compose("中", 1)
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || !tt.HasText("CSV") {
		t.Fatal("IME Escape closed submenu")
	}
	tt.Compose("", 0)
	tt.Type("json")
	tt.Key(0, ui.KeyEscape)
	if query.Peek() != "" || queries != 2 {
		t.Fatalf("query clearing: %q, callbacks %d", query.Peek(), queries)
	}
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || tt.HasText("CSV") {
		t.Fatal("Escape did not close only submenu")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Type("json")
	tt.Key(0, ui.KeyEnter)
	if selected != "json" || open.Peek() || !tt.Focused("Export actions") {
		t.Fatalf("submenu activation/focus: %s %v", selected, open.Peek())
	}
	open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	open.Set(false)
	tt.Frame()
	if !tt.Focused("Export actions") {
		t.Fatal("application close from submenu lost trigger focus")
	}
	clean(t, tt)
}

func TestMenuVirtualizesAndKeepsPublicationWorkBounded(t *testing.T) {
	open, width := ui.NewSignal(false), ui.NewSignal(float32(260))
	items := make([]nui.MenuItem, 100000)
	built, reads, selected := 0, 0, -1
	for i := range items {
		label := fmt.Sprintf("Action %05d", i)
		items[i] = nui.MenuItem{ID: fmt.Sprint(i), Label: label, Build: func(nui.Theme) { built++; ui.Text(label) }, OnSelect: func() { selected = i }}
	}
	source := ui.NewSignalFunc(items, nil)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Large menu", nui.ButtonOptions{})
		nui.DropdownMenu(th, anchor, open, func() []nui.MenuItem { reads++; return source.Get() }, func() nui.MenuOptions { return nui.MenuOptions{Label: "Large commands", Width: nui.Set(width.Get())} })
	}, 500, 460)
	click(t, tt, "Large menu")
	if built > 100 || built == 0 {
		t.Fatalf("mounted %d rows", built)
	}
	before, publications := built, reads
	width.Set(310)
	tt.SetDark(true)
	tt.Frame()
	if built != before || reads != publications {
		t.Fatalf("presentation rescanned/rebuilt: builds %d/%d reads %d/%d", built, before, reads, publications)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if selected != 99999 || built > 200 {
		t.Fatalf("virtual keyboard target %d, rows %d", selected, built)
	}
	clean(t, tt)
}

func TestMenuQuerySignalLendingAndNativeUndo(t *testing.T) {
	open, alternate := ui.NewSignal(false), ui.NewSignal(false)
	first, second := ui.NewSignal(""), ui.NewSignal("Second")
	notifications := 0
	reject := false
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Query menu", nui.ButtonOptions{})
		nui.DropdownMenu(th, anchor, open, []nui.MenuItem{{ID: "first", Label: "First"}, {ID: "second", Label: "Second"}}, func() nui.MenuOptions {
			query := first
			if alternate.Get() {
				query = second
			}
			return nui.MenuOptions{Filter: true, SearchTerm: query, FilterInput: &nui.InputOptions{Label: "Query editor"}, OnSearchTermChange: func(text string) {
				notifications++
				if query.Peek() != text {
					t.Errorf("callback saw stale query %q, want %q", query.Peek(), text)
				}
				if reject {
					query.Set("Other")
				}
			}}
		})
	}, 500, 400)
	click(t, tt, "Query menu")
	tt.Type("First")
	alternate.Set(true)
	tt.Frame()
	a, _ := tt.AccessNamed("Query editor")
	if a.Value != "Second" || !tt.Focused("Query editor") {
		t.Fatal("lending a query signal replaced or failed to update editor")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Other")
	before := notifications
	tt.Key(ui.Ctrl, ui.KeyZ)
	if second.Peek() != "Second" || first.Peek() != "First" || notifications != before+1 {
		t.Fatalf("undo: second=%q first=%q notifications=%d", second.Peek(), first.Peek(), notifications)
	}
	tt.Command("redo")
	if second.Peek() != "Other" || first.Peek() != "First" || notifications != before+2 {
		t.Fatalf("redo: second=%q first=%q notifications=%d", second.Peek(), first.Peek(), notifications)
	}
	reject = true
	tt.Command("undo")
	field := accessByRole(t, tt, ui.RoleTextField, "Query editor")
	if second.Peek() != "Other" || field.Value != "Other" || !field.Focused || notifications != before+3 {
		t.Fatalf("rejected undo: term=%q editor=%q focused=%t notifications=%d", second.Peek(), field.Value, field.Focused, notifications)
	}
	reject = false
	tt.Key(0, ui.KeyEscape)
	if second.Peek() != "" || notifications != before+4 || !open.Peek() {
		t.Fatalf("clear: second=%q notifications=%d open=%t", second.Peek(), notifications, open.Peek())
	}
	clean(t, tt)
}

func TestMenuSubmenuUnmountRestoresFocus(t *testing.T) {
	open, shown := ui.NewSignal(false), ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		anchor := nui.Button(th, "Unmount menu", nui.ButtonOptions{})
		ui.Show(shown, func() {
			nui.DropdownMenu(th, anchor, open, []nui.MenuItem{{ID: "parent", Label: "Parent", Children: []nui.MenuItem{{ID: "child", Label: "Child"}}}}, nui.MenuOptions{})
		})
	}, 500, 400)
	click(t, tt, "Unmount menu")
	tt.Key(0, ui.KeyRight)
	tt.Advance(time.Second)
	shown.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if trigger := accessByRole(t, tt, ui.RoleMenuButton, "Unmount menu"); !trigger.Focused || trigger.Expanded || !open.Peek() {
		t.Fatalf("trigger after submenu unmount: focused=%t expanded=%t app open=%t", trigger.Focused, trigger.Expanded, open.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Child"); ok {
		t.Fatal("departed submenu remains accessible")
	}
	clean(t, tt)
}

func TestMenuSmallWindowKeepsLastRowReachable(t *testing.T) {
	for _, contextMenu := range []bool{false, true} {
		for _, filter := range []bool{false, true} {
			t.Run(fmt.Sprintf("context=%v/filter=%v", contextMenu, filter), func(t *testing.T) {
				open := ui.NewSignal(false)
				items := make([]nui.MenuItem, 30)
				for i := range items {
					items[i] = nui.MenuItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Edge command %02d", i), Description: "Supporting text"}
				}
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{DisableAnimations: true})
					anchor := nui.Button(th, "Edge menu", nui.ButtonOptions{}).Style(s.Position(s.Absolute), s.Top(170))
					o := nui.MenuOptions{Label: "Edge commands", Filter: filter, Width: nui.Set(float32(260))}
					if contextMenu {
						nui.ContextMenu(th, anchor, open, items, o)
					} else {
						nui.DropdownMenu(th, anchor, open, items, o)
					}
				}, 400, 240)
				click(t, tt, "Edge menu")
				if contextMenu {
					tt.Key(ui.Shift, ui.KeyF10)
				}
				if filter {
					for range 30 {
						tt.Key(0, ui.KeyDown)
					}
				} else {
					tt.Key(0, ui.KeyEnd)
				}
				panel, _ := tt.AccessByRole(ui.RoleMenu, "Edge commands")
				row, ok := tt.AccessByRole(ui.RoleMenuItem, "Edge command 29")
				if !ok || row.Bounds.H == 0 || row.Bounds.Y < panel.Bounds.Y || row.Bounds.Y+row.Bounds.H > panel.Bounds.Y+panel.Bounds.H+1 || panel.Bounds.Y < 0 || panel.Bounds.Y+panel.Bounds.H > 240 {
					t.Fatalf("last row %+v outside panel %+v", row.Bounds, panel.Bounds)
				}
				clean(t, tt)
			})
		}
	}
}

func TestContextMenuInsideModalDismissesOneLayer(t *testing.T) {
	dialog, open := ui.NewSignal(false), ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Button(th, "Open workspace", nui.ButtonOptions{}).OnClick(func() { dialog.Set(true) })
		nui.Modal(th, dialog, nui.ModalOptions{Title: "Workspace"}, func(inner nui.Theme) {
			anchor := nui.Button(inner, "Context target", nui.ButtonOptions{})
			nui.ContextMenu(inner, anchor, open, []nui.MenuItem{{ID: "inspect", Label: "Inspect"}}, nui.MenuOptions{Label: "Context actions"})
		})
	}, 600, 440)
	click(t, tt, "Open workspace")
	click(t, tt, "Context target")
	tt.Key(ui.Shift, ui.KeyF10)
	if !open.Peek() {
		t.Fatal("context menu did not open inside modal")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !dialog.Peek() || !tt.Focused("Context target") {
		t.Fatal("first Escape did not restore the modal target")
	}
	tt.Key(0, ui.KeyEscape)
	if dialog.Peek() || !tt.Focused("Open workspace") {
		t.Fatal("second Escape did not close dialog")
	}
	clean(t, tt)
}

func TestContextMenuPointerKeyboardAndDisabledTargetInteraction(t *testing.T) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(false)
	clicks, actions, notifications := 0, 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		target := nui.Button(th, "Document", nui.ButtonOptions{}).Style(s.Width(260), s.Height(100)).OnClick(func() { clicks++ })
		nui.ContextMenu(th, target, open, []nui.MenuItem{{ID: "copy", Label: "Copy document", OnSelect: func() { actions++ }}}, func() nui.MenuOptions {
			return nui.MenuOptions{Label: "Document commands", Disabled: disabled.Get(), OnOpenChange: func(bool) { notifications++ }}
		})
	}, 600, 460)
	r := bounds(t, tt, "Document")
	point := ui.Point{X: r.X + 50, Y: r.Y + 40}
	tt.RightClickAt(point)
	a, ok := tt.AccessByRole(ui.RoleMenu, "Document commands")
	if !ok || a.Bounds.X < point.X || a.Bounds.Y < point.Y || notifications != 1 {
		t.Fatalf("context popup: %+v, notifications %d", a, notifications)
	}
	tt.Key(0, ui.KeyEnter)
	if actions != 1 || open.Peek() || notifications != 2 {
		t.Fatal("context activation")
	}
	if err := tt.Focus("Document"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if !open.Peek() {
		t.Fatal("keyboard context menu did not open")
	}
	tt.Key(0, ui.KeyEscape)
	open.Set(true)
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleMenu, "Document commands")
	if a.Bounds.Y < r.Y+r.H || notifications != 4 {
		t.Fatalf("application opening must anchor to target without user notification: %+v / %d", a, notifications)
	}
	open.Set(false)
	tt.Frame()
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "Document")
	tt.RightClickAt(point)
	if clicks != 1 || open.Peek() || actions != 1 || notifications != 4 {
		t.Fatalf("disabled target input: %d %d %d %v", clicks, actions, notifications, open.Peek())
	}
	clean(t, tt)
}

func TestContextMenuReenabledByPress(t *testing.T) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(false)
	var changes []bool
	copies := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		list := ui.Box().Label("Records").Style(s.Width(300), s.Height(200))
		// Only the first row has a record. Resolve the target on the same
		// secondary press that asks the native menu to open.
		list.OnMenuPress(func(p ui.Point) { disabled.Set(p.Y >= list.Bounds().Y+32) })
		nui.ContextMenu(th, list, open, func() []nui.MenuItem {
			if !open.Get() {
				return nil
			}
			return []nui.MenuItem{{ID: "copy", Label: "Copy record", OnSelect: func() { copies++ }}}
		}, func() nui.MenuOptions {
			return nui.MenuOptions{Label: "Record actions", Disabled: disabled.Get(), OnOpenChange: func(on bool) {
				changes = append(changes, on)
			}}
		})
	}, 600, 400)
	r := bounds(t, tt, "Records")
	for range 2 {
		tt.RightClickAt(r.Center())
		if _, shown := tt.AccessByRole(ui.RoleMenu, "Record actions"); shown || open.Peek() || len(changes) != 0 {
			t.Fatalf("blank space opened the menu: shown=%v open=%v changes=%v", shown, open.Peek(), changes)
		}
	}
	tt.RightClickAt(ui.Point{X: r.X + 40, Y: r.Y + 16})
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Copy record"); !ok || !open.Peek() || !slices.Equal(changes, []bool{true}) {
		t.Fatalf("row menu: open=%v changes=%v content=%v", open.Peek(), changes, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if copies != 1 || open.Peek() || !slices.Equal(changes, []bool{true, false}) {
		t.Fatalf("row action: copies=%d open=%v changes=%v", copies, open.Peek(), changes)
	}
	clean(t, tt)
}

func TestMenuExitReopenAndUnmountAcrossMotionLevels(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, level := range motionLevels {
			t.Run(fmt.Sprintf("%v/%s", dark, level.name), func(t *testing.T) {
				open, shown := ui.NewSignal(false), ui.NewSignal(true)
				actions := 0
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens {
						tk.Motion.Reduce = tk.Motion.Reduce || level.reduce
						tk.Motion.Disabled = tk.Motion.Disabled || level.off
						return tk
					})
					anchor := nui.Button(th, "Motion menu", nui.ButtonOptions{})
					ui.Show(shown, func() {
						nui.DropdownMenu(th, anchor, open, []nui.MenuItem{{ID: "run", Label: "Run once", OnSelect: func() { actions++ }}, {ID: "nested", Label: "Nested commands", Children: []nui.MenuItem{{ID: "child", Label: "Child action", OnSelect: func() { actions++ }}}}}, nui.MenuOptions{Label: "Motion commands"})
					})
				}, 500, 400, ui.TesterOptions{ReduceMotion: level.desktop})
				tt.SetDark(dark)
				click(t, tt, "Motion menu")
				tt.Advance(time.Second)
				tt.Key(0, ui.KeyEnd)
				tt.Key(0, ui.KeyRight)
				tt.Advance(time.Second)
				tt.Key(0, ui.KeyEnter)
				if actions != 1 {
					t.Fatal("submenu action did not run once before exit completion")
				}
				if _, ok := tt.AccessByRole(ui.RoleMenu, "Nested commands"); ok {
					t.Fatal("departing submenu remained accessible")
				}
				if _, ok := tt.AccessByRole(ui.RoleMenu, "Motion commands"); ok {
					t.Fatal("exit exposed accessible menu")
				}
				open.Set(true)
				tt.Frame()
				tt.Advance(time.Second)
				tt.Key(0, ui.KeyEnter)
				if actions != 2 || !tt.Focused("Motion menu") {
					t.Fatal("reopen duplicated input or lost return focus")
				}
				open.Set(true)
				tt.Frame()
				shown.Set(false)
				tt.Frame()
				tt.Advance(time.Second)
				idle(t, tt, time.Second, "unmounted menu")
				clean(t, tt)
			})
		}
	}
}

func TestMenusFitMeasuredCustomRows(t *testing.T) {
	for _, context := range []bool{false, true} {
		t.Run(fmt.Sprint(context), func(t *testing.T) {
			open, query := ui.NewSignal(false), ui.NewSignal("")
			contentHeight := ui.NewSignal(float32(12))
			calls := 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				anchor := nui.Button(th, "Actions", nui.ButtonOptions{})
				items := []nui.MenuItem{{ID: "custom", Label: "Custom", Build: func(nui.Theme) { ui.Box().Style(s.Height(contentHeight)) }, OnSelect: func() { calls++ }}}
				opts := nui.MenuOptions{Label: "Commands", Filter: true, SearchTerm: query}
				if context {
					nui.ContextMenu(th, anchor, open, items, opts)
				} else {
					nui.DropdownMenu(th, anchor, open, items, opts)
				}
			}, 500, 500)
			open.Set(true)
			tt.Frame()
			fits := func() float32 {
				t.Helper()
				panel := popupBounds(t, tt, ui.RoleMenu, "Commands")
				row := popupBounds(t, tt, ui.RoleMenuItem, "Custom")
				if panel.Y+panel.H-row.Y-row.H > 6 || row.Y+row.H > panel.Y+panel.H {
					t.Fatalf("menu does not fit measured content: panel %+v row %+v", panel, row)
				}
				return panel.H
			}
			short := fits()
			contentHeight.Set(100)
			tt.Frame()
			if fits() <= short {
				t.Fatal("custom content growth did not resize menu")
			}
			click(t, tt, "Custom")
			if calls != 1 || open.Peek() {
				t.Fatal("custom menu row did not activate")
			}
			clean(t, tt)
		})
	}
}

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

// Compare the space a shortcut adds to a menu with an independently
// laid-out Kbd, including when the theme changes while the menu is open.
func TestMenuWidthFitsShortcutKeycaps(t *testing.T) {
	for _, tc := range []struct {
		name    string
		context bool
		keys    []string
	}{
		{"dropdown", false, []string{"ctrl", "s"}},
		{"context", true, []string{"primary", "shift", "i"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			shortcut := ui.NewSignal("")
			tokens := ui.NewSignalFunc(nui.Light(), nil)
			tt := tester(t, func() {
				th := nui.App(func() nui.AppConfig {
					return nui.AppConfig{Light: tokens.Get(), Dark: tokens.Get(), DisableAnimations: true}
				})
				ui.Column().Style(s.Align(s.Start)).Children(func() {
					nui.Kbd(th, tc.keys, nui.KbdOptions{Size: nui.SM}).Label("Reference keycaps")
					anchor := nui.Button(th, "Actions", nui.ButtonOptions{})
					items := func() []nui.MenuItem {
						// Keep the label alone wider than the menu minimum.
						return []nui.MenuItem{{ID: "save", Label: "Save API to the current collection", Shortcut: shortcut.Get()}}
					}
					opts := nui.MenuOptions{Label: "Commands"}
					if tc.context {
						nui.ContextMenu(th, anchor, open, items, opts)
					} else {
						nui.DropdownMenu(th, anchor, open, items, opts)
					}
				})
			}, 900, 400)
			open.Set(true)
			compact := nui.Dark()
			compact.FontSize, compact.Density = 21, .8
			for _, tk := range []nui.Tokens{nui.Light(), compact} {
				tokens.Set(tk)
				shortcut.Set("")
				tt.Frame()
				plain := popupBounds(t, tt, ui.RoleMenu, "Commands").W
				shortcut.Set(strings.Join(tc.keys, "+"))
				tt.Frame()
				withKeys := popupBounds(t, tt, ui.RoleMenu, "Commands").W
				caps, ok := tt.Find("Reference keycaps")
				// The MD menu row separates its label and trailing content by 6 DIP.
				want := caps.W + 6*tk.Density
				if !ok || math.Abs(float64(withKeys-plain-want)) > .01 {
					t.Errorf("shortcut %v at font size %g added %.2f DIP, want %.2f for keycaps and gap", tc.keys, tk.FontSize, withKeys-plain, want)
				}
			}
			clean(t, tt)
		})
	}
}

// Without Width, a menu measures a prefix of its rows. Moving the highlight
// within it must cost no more than with an explicit Width, while a long row
// past it still widens the panel as it is highlighted.
func TestMenuMeasuredWidthFollowsOnlyFarHighlight(t *testing.T) {
	items := make([]nui.MenuItem, 100)
	for i := range items {
		items[i] = nui.MenuItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Command %d", i), Description: "Runs the command"}
	}
	items[99].Label = "A much longer command label that only the last row has"
	open := func(width nui.Optional[float32]) *ui.Tester {
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{DisableAnimations: true})
			anchor := nui.Button(th, "Actions", nui.ButtonOptions{})
			nui.DropdownMenu(th, anchor, nil, items, nui.MenuOptions{Label: "Commands", Width: width})
		}, 900, 600)
		click(t, tt, "Actions")
		tt.Frame()
		return tt
	}
	restyles := func(tt *ui.Tester) int {
		before := tt.Stats().Restyled
		for range 20 {
			tt.Key(0, ui.KeyDown)
		}
		return tt.Stats().Restyled - before
	}
	measured, fixed := open(nui.Optional[float32]{}), open(nui.Set(float32(320)))
	if got, want := restyles(measured), restyles(fixed); got != want {
		t.Fatalf("20 highlight moves restyled %d elements with a measured width, %d with an explicit one", got, want)
	}
	narrow := popupBounds(t, measured, ui.RoleMenu, "Commands").W
	measured.Key(0, ui.KeyEnd)
	if wide := popupBounds(t, measured, ui.RoleMenu, "Commands").W; wide <= narrow {
		t.Fatalf("highlighting the long last row kept the width at %.1f", wide)
	}
	measured.Key(0, ui.KeyHome)
	if back := popupBounds(t, measured, ui.RoleMenu, "Commands").W; back != narrow {
		t.Fatalf("returning to the prefix left the width at %.1f, want %.1f", back, narrow)
	}
	clean(t, measured)
	clean(t, fixed)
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

func TestDropdownMenuKeyboardHandlerLifetime(t *testing.T) {
	shown, open := ui.NewSignal(false), ui.NewSignal(false)
	depth := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		anchor := nui.Button(th, "Trigger", nui.ButtonOptions{})
		anchor.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyLeft {
				return false
			}
			var frames [256]uintptr
			depth = runtime.Callers(0, frames[:])
			return true
		})
		ui.Show(shown, func() {
			nui.DropdownMenu(th, anchor, open, []nui.MenuItem{{ID: "a", Label: "Command"}}, nui.MenuOptions{})
		})
	}, 460, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	before := depth
	for range 64 {
		shown.Set(true)
		tt.Frame()
		shown.Set(false)
		tt.Frame()
	}
	depth = 0
	tt.Key(0, ui.KeyLeft)
	if before == 0 || depth == 0 || depth > before+2 {
		t.Fatalf("key handler depth changed from %d to %d", before, depth)
	}
	tt.Key(0, ui.KeyDown)
	if open.Peek() {
		t.Fatal("unmounted menu retained the arrow key")
	}
	shown.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if !open.Peek() || !tt.HasText("Command") {
		t.Fatal("remounted menu failed to open")
	}
	clean(t, tt)
}
