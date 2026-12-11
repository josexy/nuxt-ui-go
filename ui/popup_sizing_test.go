package nui_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func popupBounds(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.Rect {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %q with role %v", name, role)
	}
	return a.Bounds
}

func TestSelectMenuFitsResultsAndPreservesExplicitHeight(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		t.Run(fmt.Sprint(multiple), func(t *testing.T) {
			value, query := ui.NewSignal(""), ui.NewSignal("")
			selected := ui.NewSet[string]()
			height := ui.NewSignal(float32(0))
			items := []nui.ListboxItem{{ID: "a", Label: "Alpha", Group: "First"}, {ID: "b", Label: "Beta", Description: "Second option", Group: "Second"}}
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				opts := func() nui.SelectMenuOptions {
					return nui.SelectMenuOptions{Label: "Choice", SearchTerm: query, Height: height.Get(), Popup: nui.PopoverOptions{Label: "Suggestions"}}
				}
				if multiple {
					nui.SelectMenuMultiple(th, selected, items, opts).Style(s.Width(300))
				} else {
					nui.SelectMenu(th, value, items, opts).Style(s.Width(300))
				}
			}, 450, 500)
			click(t, tt, "Choice")
			full := bounds(t, tt, "Suggestions")
			last := popupBounds(t, tt, ui.RoleListItem, "Beta")
			if full.Y+full.H-last.Y-last.H > 6 {
				t.Fatalf("short SelectMenu leaves blank space: panel %+v last %+v", full, last)
			}
			tt.Type("Alpha")
			if filtered := bounds(t, tt, "Suggestions"); filtered.H >= full.H || !tt.Focused("Search Choice") {
				t.Fatal("filter did not shrink the popup or lost search focus")
			}
			height.Set(220)
			tt.Frame()
			if fixed := bounds(t, tt, "Suggestions"); fixed.H < 219 || fixed.H > 240 {
				t.Fatalf("explicit Height was not retained: %+v", fixed)
			}
			height.Set(0)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if multiple && !selected.PeekHas("a") || !multiple && value.Peek() != "a" {
				t.Fatal("selection after resizing failed")
			}
			clean(t, tt)
		})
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

func TestCommandPaletteFitsFilteredResults(t *testing.T) {
	open, query := ui.NewSignal(true), ui.NewSignal("")
	called := ""
	tt := tester(t, func() {
		nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), open, query, commandActions(), nui.CommandPaletteOptions{Title: "Commands", OnSelect: func(id string) { called = id }})
	}, 800, 700)
	list := popupBounds(t, tt, ui.RoleList, "Commands results")
	last := popupBounds(t, tt, ui.RoleListItem, "Appearance")
	if list.Y+list.H-last.Y-last.H > 6 {
		t.Fatalf("command results leave blank space: list %+v last %+v", list, last)
	}
	full := list.H
	tt.Type("invoice")
	if next := popupBounds(t, tt, ui.RoleList, "Commands results"); next.H >= full || !tt.Focused("Search Commands") {
		t.Fatal("command results did not shrink while preserving focus")
	}
	tt.Key(0, ui.KeyEnter)
	if called != "create" || open.Peek() {
		t.Fatal("filtered command did not activate")
	}
	clean(t, tt)
}
