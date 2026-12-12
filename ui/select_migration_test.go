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

type choiceID struct{ n int }

func (choiceID) String() string { return "same display key" }

func TestPopupTriggerFocusAfterSelection(t *testing.T) {
	for _, kind := range []string{"select", "select-menu", "date"} {
		t.Run(kind, func(t *testing.T) {
			value := ui.NewSignal("a")
			choice := "Beta"
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				ui.Column().Style(s.Padding(16)).Children(func() {
					switch kind {
					case "select":
						nui.Select(th, value, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, nui.SelectOptions{Label: "Choice"})
					case "select-menu":
						nui.SelectMenu(th, value, []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, nui.SelectMenuOptions{Label: "Choice", Clearable: true})
					case "date":
						choice = "February 20, 2024"
						nui.InputDate(th, ui.NewSignal(civil(15)), nui.InputDateOptions{Label: "Choice"})
					}
				})
			}, 520, 460)
			defer clean(t, tt)
			check := func(keyboard bool) {
				t.Helper()
				if !tt.Focused("Choice") {
					t.Fatal("trigger lost focus")
				}
				away := ui.Point{X: 495, Y: 430}
				tt.MoveTo(away)
				got := tt.Image()
				tt.ClickAt(away)
				if bytes.Equal(got.Pix, tt.Image().Pix) == keyboard {
					t.Errorf("wrong trigger indicator, keyboard=%v", keyboard)
				}
			}
			click(t, tt, "Choice")
			click(t, tt, choice)
			check(false)
			click(t, tt, "Choice")
			tt.Key(0, ui.KeyEscape)
			check(true)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyDown)
			click(t, tt, choice)
			check(false)
			if kind == "select-menu" {
				click(t, tt, "Clear selection")
				check(false)
			}
		})
	}
}

func TestSelectClosedTypeaheadCyclesFromCurrentValue(t *testing.T) {
	value, open := ui.NewSignal("a"), ui.NewSignal(false)
	changes := 0
	tt := tester(t, func() {
		nui.Select(nui.App(nui.AppConfig{}), value, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Alpine"}, {Value: "disabled", Label: "Also", Disabled: true}, {Value: "c", Label: "Amber"}}, nui.SelectOptions{Label: "Choice", Open: open, OnChange: func() { changes++ }})
	}, 400, 220)
	if err := tt.Focus("Choice"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"b", "c", "a"} {
		tt.Key(0, ui.KeyA)
		if value.Peek() != want || open.Peek() {
			t.Fatalf("typeahead chose %q, want %q, open=%v", value.Peek(), want, open.Peek())
		}
	}
	value.Set("b")
	tt.Frame()
	tt.Key(0, ui.KeyA)
	if value.Peek() != "c" || changes != 4 {
		t.Fatal("typeahead ignored external selection or notified twice")
	}
	clean(t, tt)
}

func TestSelectPopupFitsContentAndCapsLongLists(t *testing.T) {
	items := ui.NewSignalFunc([]nui.Option[int]{{Value: 0, Label: "Light"}, {Value: 1, Label: "Dark"}, {Value: 2, Label: "System"}}, nil)
	value := ui.NewSignal(0)
	limit := ui.NewSignal(float32(240))
	calls := 0
	tt := tester(t, func() {
		nui.Select(nui.App(nui.AppConfig{DisableAnimations: true}), value, items, func() nui.SelectOptions {
			return nui.SelectOptions{Label: "Appearance", Popup: nui.PopoverOptions{MaxHeight: nui.Set(limit.Get())}, OnChange: func() { calls++ }}
		}).Style(s.Width(260))
	}, 400, 480)
	access := func(role ui.AccessRole, name string) ui.AccessInfo {
		t.Helper()
		if a, ok := tt.AccessByRole(role, name); ok {
			return a
		}
		t.Fatalf("missing role %v named %q", role, name)
		return ui.AccessInfo{}
	}
	click(t, tt, "Appearance")
	tt.Advance(time.Second)
	list := access(ui.RoleList, "Appearance")
	last := access(ui.RoleListItem, "System")
	if list.Bounds.H <= 0 || list.Bounds.Y+list.Bounds.H-last.Bounds.Y-last.Bounds.H > 4 {
		t.Fatalf("short popup leaves blank space: list %+v last %+v", list.Bounds, last.Bounds)
	}
	shortHeight := list.Bounds.H
	long := make([]nui.Option[int], 1000)
	for i := range long {
		long[i] = nui.Option[int]{Value: i, Label: fmt.Sprintf("Choice %d", i)}
	}
	items.Set(long)
	tt.Frame()
	list = access(ui.RoleList, "Appearance")
	if list.Bounds.H <= shortHeight || list.Bounds.H > limit.Peek() {
		t.Fatalf("long popup not capped: %+v", list.Bounds)
	}
	limit.Set(160)
	tt.Frame()
	list = access(ui.RoleList, "Appearance")
	if list.Bounds.H > 160 || !tt.Focused("Appearance") || calls != 0 {
		t.Fatalf("resizing lost focus or changed selection: %+v calls %d", list.Bounds, calls)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != 999 || calls != 1 {
		t.Fatal("last option is not reachable")
	}
	items.Set([]nui.Option[int]{{Value: 999, Label: "Detailed option", Description: "A second line"}})
	click(t, tt, "Appearance")
	list = access(ui.RoleList, "Appearance")
	last = access(ui.RoleListItem, "Detailed option")
	if last.Bounds.H <= shortHeight/3 || list.Bounds.H > last.Bounds.H+4 {
		t.Fatalf("popup does not fit a taller row: list %+v row %+v", list.Bounds, last.Bounds)
	}
	clean(t, tt)
}

func TestSelectTypedKeysUpdatesAndNotifications(t *testing.T) {
	value := ui.NewSignal(choiceID{})
	items := ui.NewSignalFunc([]nui.Option[choiceID]{{Value: choiceID{}, Label: "Zero"}, {Value: choiceID{1}, Label: "One"}, {Value: choiceID{2}, Label: "Two", Disabled: true}}, nil)
	calls := 0
	disabled, invalid := ui.NewSignal(false), ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Select(th, value, items, func() nui.SelectOptions {
			return nui.SelectOptions{Label: "Pick", Disabled: disabled.Get(), Invalid: invalid.Get(), OnChange: func() { calls++ }}
		}).Style(s.Width(260))
	}, 400, 320)
	a, _ := tt.AccessByRole(ui.RolePopUpButton, "Pick")
	if a.Value != "Zero" {
		t.Fatalf("zero identity not shown: %q", a.Value)
	}
	click(t, tt, "Pick")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != (choiceID{1}) || calls != 1 || !tt.Focused("Pick") {
		t.Fatalf("typed selection/focus: %v calls %d", value.Peek(), calls)
	}
	next := slices.Clone(items.Peek())
	next[1].Label = "Renamed one"
	slices.Reverse(next)
	items.Set(next)
	invalid.Set(true)
	tt.SetDark(true)
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RolePopUpButton, "Pick")
	if a.Value != "Renamed one" || !a.Invalid || calls != 1 {
		t.Fatalf("option update was not silent: %+v calls %d", a, calls)
	}
	items.Set(nil)
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RolePopUpButton, "Pick")
	if a.Value != "Renamed one" {
		t.Fatal("missing option lost its selected label")
	}
	value.Set(choiceID{})
	items.Set(next)
	tt.Frame()
	if calls != 1 {
		t.Fatal("app assignment emitted a user change")
	}
	disabled.Set(true)
	value.Set(choiceID{1})
	tt.Frame()
	click(t, tt, "Pick")
	tt.Key(0, ui.KeyDown)
	if calls != 1 || value.Peek() != (choiceID{1}) {
		t.Fatal("disabled Select edited application value")
	}
	clean(t, tt)
}

func TestSelectMultipleOrderedAndSilent(t *testing.T) {
	selected := ui.NewSignalFunc([]int{3}, slices.Equal)
	open := ui.NewSignal(false)
	calls := 0
	items := []nui.Option[int]{{Value: 0, Label: "Zero"}, {Value: 1, Label: "One"}, {Value: 2, Label: "Two", Disabled: true}, {Value: 3, Label: "Three"}}
	tt := tester(t, func() {
		nui.SelectMultiple(nui.App(nui.AppConfig{DisableAnimations: true}), selected, items, nui.SelectOptions{Label: "Many", Open: open, OnChange: func() { calls++ }}).Style(s.Width(260))
	}, 400, 320)
	click(t, tt, "Many")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if !open.Peek() || !slices.Equal(selected.Peek(), []int{3, 0}) || calls != 1 {
		t.Fatalf("multiple toggle: %v calls %d open %t", selected.Peek(), calls, open.Peek())
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	if !slices.Equal(selected.Peek(), []int{0, 1, 3}) || calls != 2 {
		t.Fatal("select all included disabled or duplicated notification")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	if calls != 2 {
		t.Fatal("no-op select all notified")
	}
	selected.Set([]int{1})
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || calls != 2 || !tt.Focused("Many") {
		t.Fatal("controlled selection/open assignment failed")
	}
	clean(t, tt)
}

func TestSelectVirtualizesAndPreservesDataWork(t *testing.T) {
	data := make([]nui.Option[int], 100000)
	built := 0
	for i := range data {
		data[i] = nui.Option[int]{Value: i, Label: fmt.Sprintf("Item %06d", i), Build: func(nui.Theme) { built++; ui.Text("Custom row") }}
	}
	value := ui.NewSignal(0)
	reads := 0
	open := ui.NewSignal(false)
	invalid := ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Select(th, value, func() []nui.Option[int] { reads++; return data }, func() nui.SelectOptions { return nui.SelectOptions{Label: "Large", Open: open, Invalid: invalid.Get()} }).Style(s.Width(280))
	}, 440, 360)
	click(t, tt, "Large")
	tt.Advance(time.Second)
	if reads != 1 || built < 1 || built > 100 {
		t.Fatalf("unbounded initial work: reads %d builds %d", reads, built)
	}
	before := built
	invalid.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if reads != 1 || built != before {
		t.Fatalf("unrelated options rescanned/remade data: reads %d builds %d/%d", reads, built, before)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != 99999 || open.Peek() || built-before > 100 {
		t.Fatalf("last row not reachable with bounded work: value %d builds %d", value.Peek(), built-before)
	}
	clean(t, tt)
}

func TestSelectAncestorDisabledCancelsOpen(t *testing.T) {
	disabled, open := ui.NewSignal(false), ui.NewSignal(false)
	value := ui.NewSignal(0)
	calls := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Disabled(disabled).Children(func() {
			nui.Select(th, value, []nui.Option[int]{{Value: 0, Label: "Zero"}, {Value: 1, Label: "One"}}, nui.SelectOptions{Label: "Pick", Open: open, OnChange: func() { calls++ }}).Style(s.Width(240))
		})
		nui.Button(th, "Outside", nui.ButtonOptions{})
	}, 400, 320)
	click(t, tt, "Pick")
	disabled.Set(true)
	tt.Frame()
	if open.Peek() {
		t.Fatal("disabled ancestor left an active choice popup")
	}
	open.Set(true)
	tt.Frame()
	if open.Peek() {
		t.Fatal("programmatic open bypassed disabled ancestor")
	}
	value.Set(1)
	tt.Frame()
	if calls != 0 {
		t.Fatal("disabled application assignment notified")
	}
	clean(t, tt)
}
