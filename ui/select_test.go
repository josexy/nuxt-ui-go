package nui_test

import (
	"bytes"
	"fmt"
	"maps"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type choiceID struct{ n int }

func (choiceID) String() string { return "same display key" }

func TestSelectTriggerHover(t *testing.T) {
	variant := ui.NewSignal(nui.VariantDefault)
	disabled := ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		items := []nui.Option[string]{{Value: "go", Label: "Go"}}
		rows := []nui.ListboxItem{{ID: "go", Label: "Go"}}
		ui.Column().Style(s.Padding(12), s.Gap(8)).Disabled(disabled).Children(func() {
			nui.Select(th, ui.NewSignal("go"), items, func() nui.SelectOptions {
				return nui.SelectOptions{Label: "Select", Variant: variant.Get(), Avatar: &nui.AvatarOptions{Text: "GO", Alt: "Language avatar"}}
			})
			nui.SelectMultiple(th, ui.NewSignalFunc([]string{"go"}, slices.Equal), items, func() nui.SelectOptions {
				return nui.SelectOptions{Label: "Multiple", Variant: variant.Get()}
			})
			nui.SelectMenu(th, ui.NewSignal("go"), rows, func() nui.SelectMenuOptions {
				return nui.SelectMenuOptions{Label: "Menu", Variant: variant.Get(), Clearable: true}
			})
			nui.SelectMenuMultiple(th, ui.NewSet("go"), rows, func() nui.SelectMenuOptions {
				return nui.SelectMenuOptions{Label: "Menu multiple", Variant: variant.Get()}
			})
			nui.InputMenu(th, ui.NewSignal("go"), items, func() nui.InputMenuOptions {
				return nui.InputMenuOptions{Label: "Editable", Variant: variant.Get()}
			})
		})
	}, 320, 260)
	defer clean(t, tt)
	away := ui.Point{X: 310, Y: 250}
	for _, tk := range []nui.Tokens{nui.Light(), nui.Dark()} {
		tt.SetDark(tk.Dark)
		for _, tc := range []struct {
			variant                    nui.Variant
			rest, hover, editableHover s.Color
		}{
			{nui.VariantDefault, tk.Background, tk.Elevated, tk.Background},
			{nui.Outline, tk.Background, tk.Elevated, tk.Background},
			{nui.Subtle, tk.Elevated, over(tk.Accented.Alpha(.75), tk.Background), tk.Elevated},
			{nui.Soft, over(tk.Elevated.Alpha(.5), tk.Background), tk.Elevated, tk.Elevated},
			{nui.Ghost, tk.Background, tk.Elevated, tk.Elevated},
			{nui.None, tk.Background, tk.Background, tk.Background},
		} {
			t.Run(fmt.Sprintf("dark=%v/variant=%v", tk.Dark, tc.variant), func(t *testing.T) {
				variant.Set(tc.variant)
				tt.Frame()
				for _, name := range []string{"Select", "Multiple", "Menu", "Menu multiple", "Editable"} {
					r := bounds(t, tt, name)
					target := ui.Point{X: r.X + r.W - 18, Y: r.Center().Y}
					want := tc.hover
					switch name {
					case "Menu":
						target = bounds(t, tt, "Clear selection").Center()
					case "Editable":
						want = tc.editableHover
					}
					tt.MoveTo(target)
					if got := pixel(tt, r.Center()); !near(got, rgba(want), 2) {
						t.Errorf("%s hover %v, want %v", name, got, want)
					}
					tt.MoveTo(away)
					if got := pixel(tt, r.Center()); !near(got, rgba(tc.rest), 2) {
						t.Errorf("%s after leave %v, want %v", name, got, tc.rest)
					}
				}
			})
		}
	}
	variant.Set(nui.Outline)
	disabled.Set(true)
	tt.Frame()
	for _, name := range []string{"Select", "Menu"} {
		p := bounds(t, tt, name).Center()
		idle := pixel(tt, p)
		tt.MoveTo(p)
		if got := pixel(tt, p); got != idle {
			t.Errorf("%s: hover changed a disabled trigger from %v to %v", name, idle, got)
		}
	}
}

func TestSelectHoverRespectsSlots(t *testing.T) {
	tk := nui.Light()
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		items := []nui.Option[string]{{Value: "go", Label: "Go"}}
		ui.Column().Children(func() {
			nui.Select(th, ui.NewSignal("go"), items, nui.SelectOptions{Label: "Root", Slots: nui.Slots{nui.Root: s.Background(tk.Warning)}})
			nui.Select(th, ui.NewSignal("go"), items, nui.SelectOptions{Label: "Editor", Slots: nui.Slots{nui.Editor: s.Background(tk.Warning)}})
			nui.SelectMenu(th, ui.NewSignal("go"), []nui.ListboxItem{{ID: "go", Label: "Go"}},
				nui.SelectMenuOptions{Label: "Trigger", Slots: nui.Slots{nui.Trigger: s.Background(tk.Warning)}})
		})
	}, 280, 180)
	defer clean(t, tt)
	for _, name := range []string{"Root", "Editor", "Trigger"} {
		p := bounds(t, tt, name).Center()
		tt.MoveTo(p)
		if got := pixel(tt, p); !shows(got, tk.Warning) {
			t.Errorf("hover overrode the %s slot: %v", name, got)
		}
	}
}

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
	// A backend can send both the physical key and its text before release.
	tt.KeyPress(0, ui.KeyA)
	tt.Type("a")
	tt.KeyRelease(0, ui.KeyA)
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
	click(t, tt, "Appearance")
	tt.Advance(time.Second)
	list := fullyVisibleBounds(t, tt, ui.RoleList, "Appearance")
	last := fullyVisibleBounds(t, tt, ui.RoleListItem, "System")
	if list.Y+list.H-last.Y-last.H > 4 {
		t.Fatalf("short popup leaves blank space: list %+v last %+v", list, last)
	}
	shortHeight := list.H
	long := make([]nui.Option[int], 1000)
	for i := range long {
		long[i] = nui.Option[int]{Value: i, Label: fmt.Sprintf("Choice %d", i)}
	}
	items.Set(long)
	tt.Frame()
	list = fullyVisibleBounds(t, tt, ui.RoleList, "Appearance")
	if list.H <= shortHeight || list.H > limit.Peek() {
		t.Fatalf("long popup not capped: %+v", list)
	}
	limit.Set(160)
	tt.Frame()
	list = fullyVisibleBounds(t, tt, ui.RoleList, "Appearance")
	if list.H > 160 || !tt.Focused("Appearance") || calls != 0 {
		t.Fatalf("resizing lost focus or changed selection: %+v calls %d", list, calls)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != 999 || calls != 1 {
		t.Fatal("last option is not reachable")
	}
	items.Set([]nui.Option[int]{{Value: 999, Label: "Detailed option", Description: "A second line"}})
	click(t, tt, "Appearance")
	list = fullyVisibleBounds(t, tt, ui.RoleList, "Appearance")
	last = fullyVisibleBounds(t, tt, ui.RoleListItem, "Detailed option")
	if last.H <= shortHeight/3 || list.H > last.H+4 {
		t.Fatalf("popup does not fit a taller row: list %+v row %+v", list, last)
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

// Build is a function, so whole Options never compare equal. Rows are kept
// by what they show instead: republishing equal options or filtering keeps
// Build content, and a changed option makes only its own row anew.
func TestOptionBuildRowsSurviveRepublishing(t *testing.T) {
	builds := map[string]int{}
	options := func(labels ...string) []nui.Option[string] {
		out := make([]nui.Option[string], len(labels))
		for i, label := range labels {
			value := strings.ToLower(strings.Fields(label)[0])
			out[i] = nui.Option[string]{Value: value, Label: label, Build: func(nui.Theme) { builds[value]++; ui.Text("Custom " + value) }}
		}
		return out
	}
	want := func(t *testing.T, step string, counts map[string]int) {
		t.Helper()
		if !maps.Equal(builds, counts) {
			t.Fatalf("%s: builds %v, want %v", step, builds, counts)
		}
	}
	t.Run("Select", func(t *testing.T) {
		clear(builds)
		items := ui.NewSignalFunc(options("Apple", "Banana", "Cherry"), nil)
		tt := tester(t, func() {
			nui.Select(nui.App(nui.AppConfig{DisableAnimations: true}), ui.NewSignal("apple"), items, nui.SelectOptions{Label: "Fruit"})
		}, 400, 320)
		click(t, tt, "Fruit")
		tt.Frame()
		want(t, "open", map[string]int{"apple": 1, "banana": 1, "cherry": 1})
		items.Set(options("Apple", "Banana", "Cherry"))
		tt.Frame()
		want(t, "equal publication", map[string]int{"apple": 1, "banana": 1, "cherry": 1})
		items.Set(options("Apple", "Banana split", "Cherry"))
		tt.Frame()
		want(t, "renamed option", map[string]int{"apple": 1, "banana": 2, "cherry": 1})
		if _, ok := tt.AccessNamed("Banana split"); !ok {
			t.Fatal("the remade row kept its old name")
		}
		clean(t, tt)
	})
	t.Run("InputMenu", func(t *testing.T) {
		clear(builds)
		tt := tester(t, func() {
			nui.InputMenu(nui.App(nui.AppConfig{DisableAnimations: true}), ui.NewSignal(""), options("Apple", "Banana", "Cherry"), nui.InputMenuOptions{InputOptions: nui.InputOptions{Label: "Fruit"}})
		}, 400, 320)
		click(t, tt, "Fruit")
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		want(t, "open", map[string]int{"apple": 1, "banana": 1, "cherry": 1})
		tt.Type("an")
		tt.Frame()
		if !tt.HasText("Custom banana") || tt.HasText("Custom apple") {
			t.Fatalf("filter did not narrow the rows: %q", tt.Texts())
		}
		want(t, "filtered", map[string]int{"apple": 1, "banana": 1, "cherry": 1})
		clean(t, tt)
	})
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
			last := fullyVisibleBounds(t, tt, ui.RoleListItem, "Beta")
			if full.Y+full.H-last.Y-last.H > 6 {
				t.Fatalf("short SelectMenu leaves blank space: panel %+v last %+v", full, last)
			}
			tt.Type("Alpha")
			fullyVisibleBounds(t, tt, ui.RoleListItem, "Alpha")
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

func TestSelectMenuHorizontalViewportHeight(t *testing.T) {
	maxHeight := ui.NewSignal(nui.Optional[float32]{})
	tt := tester(t, func() {
		items := []nui.ListboxItem{{ID: "a", Label: "Alpha"}}
		nui.SelectMenu(nui.App(nui.AppConfig{DisableAnimations: true}), ui.NewSignal(""), items, func() nui.SelectMenuOptions {
			return nui.SelectMenuOptions{
				Label: "Choice", Orientation: nui.Set(nui.Horizontal), SearchInput: nui.Set(false),
				Popup: nui.PopoverOptions{Label: "Suggestions", MaxHeight: maxHeight.Get()},
			}
		}).Style(s.Width(320))
	}, 480, 500)
	click(t, tt, "Choice")
	if h := bounds(t, tt, "Suggestions").H; h != 240 {
		t.Fatalf("horizontal list with one item has height %g, want 240", h)
	}
	maxHeight.Set(nui.Set(float32(180)))
	tt.Frame()
	if h := bounds(t, tt, "Suggestions").H; h != 180 {
		t.Fatalf("horizontal list ignored Popup.MaxHeight: %g", h)
	}
	clean(t, tt)
}

func TestSelectMenuFilterInputAndSearchNotifications(t *testing.T) {
	query, external := ui.NewSignal(""), ui.NewSignal(false)
	var events []string
	tt := tester(t, func() {
		items := []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta", Description: "Alpha"}}
		nui.SelectMenu(nui.App(nui.AppConfig{DisableAnimations: true}), ui.NewSignal(""), items, func() nui.SelectMenuOptions {
			return nui.SelectMenuOptions{
				Label: "Choice", SearchTerm: query, IgnoreFilter: external.Get(),
				FilterInput: &nui.InputOptions{
					Placeholder: "Find a choice",
					OnChange:    func(q string) { events = append(events, "input "+q) },
				},
				OnSearchTermChange: func(q string) { events = append(events, "menu "+q) },
			}
		}).Style(s.Width(320))
	}, 480, 420)
	click(t, tt, "Choice")
	editor := accessByRole(t, tt, ui.RoleTextField, "Search Choice")
	if editor.Placeholder != "Find a choice" {
		t.Fatal(editor.Placeholder)
	}
	tt.Type("Alp")
	if !tt.HasText("Alpha") || tt.HasText("Beta") {
		t.Fatal("the default search must match only labels")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	external.Set(true)
	tt.Frame()
	if !tt.HasText("Beta") || !tt.Focused("Search Choice") || accessByRole(t, tt, ui.RoleTextField, "Search Choice").ID != editor.ID {
		t.Fatal("IgnoreFilter did not restore all items in place")
	}
	checkTextSelection(t, tt, "Search Choice", 0, "Alp")
	click(t, tt, "Beta")
	if query.Peek() != "" || !slices.Equal(events, []string{"input Alp", "menu Alp"}) {
		t.Fatalf("query after selection %q, events %q", query.Peek(), events)
	}
	clean(t, tt)
}

func TestSelectMenuGroupsCancellationAndSilentUpdates(t *testing.T) {
	value, query, open := ui.NewSignal("a"), ui.NewSignal(""), ui.NewSignal(false)
	invalid, disabled := ui.NewSignal(false), ui.NewSignal(false)
	changes, selections, queries, openings, cancellations := 0, 0, 0, 0, 0
	items := ui.NewSignalFunc([]nui.ListboxItem{
		{ID: "a", Label: "Alpha", Group: "First"},
		{ID: "b", Label: "Beta", Group: "Second", Options: &nui.ListboxItemOptions{OnSelect: func(e *nui.ListboxEvent) { cancellations++; e.PreventDefault() }}},
		{ID: "c", Label: "Gamma", Group: "Second"},
	}, nil)
	tt := tester(t, func() {
		nui.SelectMenu(nui.App(nui.AppConfig{DisableAnimations: true}), value, items, func() nui.SelectMenuOptions {
			return nui.SelectMenuOptions{Label: "Choice", Disabled: disabled.Get(), SearchTerm: query, OnChange: func() { changes++ }, OnSelect: func(string) { selections++ }, Open: open, Invalid: invalid.Get(), Clearable: true, OnSearchTermChange: func(string) { queries++ }, OnOpenChange: func(bool) { openings++ }}
		}).Style(s.Width(300))
	}, 440, 420)
	click(t, tt, "Choice")
	if !tt.Focused("Search Choice") || !tt.HasText("First") || !tt.HasText("Second") {
		t.Fatalf("popup focus/groups: %v", tt.Texts())
	}
	click(t, tt, "Beta")
	if !open.Peek() || cancellations != 1 || changes != 0 || selections != 0 {
		t.Fatal("item cancellation changed or closed selection")
	}
	click(t, tt, "Gamma")
	if value.Peek() != "c" || open.Peek() || changes != 1 || selections != 1 || openings != 2 || !tt.Focused("Choice") {
		t.Fatalf("selection: %q %v %d %d %d", value.Peek(), open.Peek(), changes, selections, openings)
	}
	items.Set(nil)
	invalid.Set(true)
	tt.SetDark(true)
	open.Set(true)
	tt.Frame()
	a, _ := tt.AccessByRole(ui.RolePopUpButton, "Choice")
	if a.Value != "Gamma" || !a.Invalid || openings != 2 {
		t.Fatalf("silent updates/label retention: %+v", a)
	}
	query.Set("draft")
	tt.Frame()
	if queries != 0 || !tt.Focused("Search Choice") {
		t.Fatal("application query emitted a callback or lost focus")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || query.Peek() != "" || openings != 3 {
		t.Fatalf("native dismissal: open=%v query=%q events=%d", open.Peek(), query.Peek(), openings)
	}
	click(t, tt, "Clear selection")
	if value.Peek() != "" || changes != 2 || selections != 1 {
		t.Fatal("clear callback count")
	}
	value.Set("a")
	disabled.Set(true)
	open.Set(true)
	tt.Frame()
	if open.Peek() || changes != 2 || openings != 3 {
		t.Fatal("disabled controlled opening was accepted or notified")
	}
	clean(t, tt)
}

func TestSelectMenuSearchIsNotAFormEdit(t *testing.T) {
	form := nui.NewFormState()
	open, value, label := ui.NewSignal(false), ui.NewSignal("a"), ui.NewSignal("Alpha")
	locked, queries := ui.NewSignal(true), 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Form(th, form, func() nui.FormOptions { return nui.FormOptions{LoadingAuto: nui.Set(locked.Get())} }, func(th nui.Theme) {
			nui.FormField(th, func() nui.FormFieldOptions {
				return nui.FormFieldOptions{Name: "choice", Value: value.Get()}
			}, func(th nui.Theme) {
				nui.SelectMenu(th, value, func() []nui.ListboxItem {
					return []nui.ListboxItem{{ID: "a", Label: label.Get()}, {ID: "b", Label: "Beta"}}
				}, nui.SelectMenuOptions{Label: "Choice", Open: open, OnSearchTermChange: func(string) { queries++ }})
			})
		})
	}, 420, 360)
	tt.Frame()
	field := form.Field("choice")
	if field.Peek().Dirty {
		t.Error("initial selection marked the field dirty")
	}
	label.Set("Renamed")
	tt.Frame()
	if field.Peek().Dirty {
		t.Error("a label update marked the field dirty")
	}
	click(t, tt, "Choice")
	tt.Type("Beta")
	if field.Peek().Dirty || queries != 1 {
		t.Errorf("search changed the form: %+v edits=%d", field.Peek(), queries)
	}
	ticket := form.BeginAsync()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if open.Peek() || value.Peek() != "a" || queries != 1 || !form.CompleteAsync(ticket, nil) {
		t.Fatalf("submission lost its value or ticket: open=%v value=%q field=%+v", open.Peek(), value.Peek(), field.Peek())
	}
	locked.Set(false)
	tt.Frame()
	ticket = form.BeginAsync()
	tt.Frame()
	click(t, tt, "Choice")
	click(t, tt, "Beta")
	if !field.Peek().Dirty || value.Peek() != "b" || form.CompleteAsync(ticket, nil) {
		t.Fatal("a real edit did not invalidate the pending submission")
	}
	clean(t, tt)
}

func TestSelectMenuSearchCompositionAndCreateAction(t *testing.T) {
	value, query, open := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false)
	created, edits := "", 0
	tt := tester(t, func() {
		nui.SelectMenu(nui.App(nui.AppConfig{DisableAnimations: true}), value, []nui.ListboxItem{{ID: "zh", Label: "中文"}, {ID: "\x00nui:create", Label: "Reserved business key"}}, nui.SelectMenuOptions{
			Label: "Language", SearchTerm: query, Open: open, OnSearchTermChange: func(string) { edits++ }, OnCreate: func(v string) { created = v },
		}).Style(s.Width(300))
	}, 440, 420)
	click(t, tt, "Language")
	tt.Compose("中", 1)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "" || created != "" || !open.Peek() {
		t.Fatal("composition chose or created an item")
	}
	tt.Type("中")
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "zh" || open.Peek() || edits != 1 {
		t.Fatalf("committed selection: %q %v %d", value.Peek(), open.Peek(), edits)
	}
	click(t, tt, "Language")
	tt.Type("New language")
	tt.Key(0, ui.KeyEnter)
	if created != "New language" || value.Peek() != "zh" || !open.Peek() {
		t.Fatalf("creation action changed business selection: %q %q", created, value.Peek())
	}
	clean(t, tt)
}

func TestSelectMenuMultipleIsolationAndVirtualization(t *testing.T) {
	data := make([]nui.ListboxItem, 100000)
	selected := ui.NewSet[string]()
	for i := range data {
		data[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Option %06d", i)}
	}
	selected.Replace("99999")
	other, open, invalid := ui.NewSignal("0"), ui.NewSignal(false), ui.NewSignal(false)
	builds, reads, changes := 0, 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.SelectMenuMultiple(th, selected, func() []nui.ListboxItem { reads++; return data }, func() nui.SelectMenuOptions {
			return nui.SelectMenuOptions{Label: "Many", Build: func(it nui.ListboxItem) { builds++; ui.Text(it.Label) }, OnChange: func() { changes++ }, Open: open, SearchInput: nui.Set(false), Invalid: invalid.Get()}
		}).Style(s.Width(300))
		nui.SelectMenu(th, other, data[:2], nui.SelectMenuOptions{Label: "Other"}).Style(s.Width(300))
	}, 440, 460)
	click(t, tt, "Many")
	tt.Advance(time.Second)
	if !tt.HasText("Option 099999") {
		t.Fatal("selected virtual row was not revealed")
	}
	before := builds
	invalid.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if builds != before || reads != 1 {
		t.Fatalf("unrelated update rebuilt data: rows %d -> %d reads %d", before, builds, reads)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if !selected.PeekHas("0") || changes != 1 || other.Peek() != "0" || !open.Peek() {
		t.Fatal("multiple selection/isolation")
	}
	tt.Key(0, ui.KeyEscape)
	selected.Replace("1")
	tt.Frame()
	a, _ := tt.AccessByRole(ui.RolePopUpButton, "Many")
	if a.Value != "Option 000001" || changes != 1 || builds > 100 {
		t.Fatalf("external set/virtual work: %q %d %d", a.Value, changes, builds)
	}
	clean(t, tt)
}

func TestSelectMenuLoadingEmptyAndRefusedDismissal(t *testing.T) {
	value, open, loading := ui.NewSignal(""), ui.NewSignal(false), ui.NewSignal(false)
	empty := ui.NewSignal("Nothing yet")
	tt := tester(t, func() {
		nui.SelectMenu(nui.App(nui.AppConfig{DisableAnimations: true}), value, []nui.ListboxItem{}, func() nui.SelectMenuOptions {
			return nui.SelectMenuOptions{Label: "Choice", EmptyText: empty.Get(), Open: open, Loading: loading.Get(), Popup: nui.PopoverOptions{Dismissible: nui.Set(false)}}
		}).Style(s.Width(300))
	}, 440, 420)
	click(t, tt, "Choice")
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Nothing yet"); !ok {
		t.Fatal("missing empty status")
	}
	loading.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Loading…"); !ok {
		t.Fatal("missing loading status")
	}
	loading.Set(false)
	tt.Frame()
	tt.Type("draft")
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || !tt.Focused("Search Choice") {
		t.Fatal("refused dismissal lost mounted editor")
	}
	clean(t, tt)
}

func TestChoiceBorrowedQueryHistoryNotifiesOnce(t *testing.T) {
	for _, popup := range []bool{false, true} {
		t.Run(fmt.Sprintf("popup=%v", popup), func(t *testing.T) {
			query, value := ui.NewSignal(""), ui.NewSignal("")
			edits := 0
			reject := false
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				edited := func(text string) {
					edits++
					if query.Peek() != text {
						t.Errorf("callback saw stale query %q, want %q", query.Peek(), text)
					}
					if reject {
						query.Set("Draft")
					}
				}
				if popup {
					nui.SelectMenu(th, value, []nui.ListboxItem{}, nui.SelectMenuOptions{Label: "Choice", SearchTerm: query, OnSearchTermChange: edited}).Style(s.Width(300))
				} else {
					nui.Listbox(th, value, []nui.ListboxItem{}, nui.ListboxOptions{Label: "Choice", Filter: true, SearchTerm: query, OnSearchTermChange: edited}).Style(s.Width(300))
				}
			}, 440, 400)
			if popup {
				click(t, tt, "Choice")
			} else {
				click(t, tt, "Search Choice")
			}
			tt.Type("Draft")
			tt.Command("undo")
			if query.Peek() != "" || edits != 2 {
				t.Fatalf("query undo: %q, callbacks %d", query.Peek(), edits)
			}
			tt.Command("redo")
			if query.Peek() != "Draft" || edits != 3 {
				t.Fatalf("query redo: %q, callbacks %d", query.Peek(), edits)
			}
			reject = true
			tt.Command("undo")
			field := accessByRole(t, tt, ui.RoleTextField, "Search Choice")
			if query.Peek() != "Draft" || field.Value != "Draft" || !field.Focused || edits != 4 {
				t.Fatalf("rejected undo: term=%q editor=%q focused=%t callbacks=%d", query.Peek(), field.Value, field.Focused, edits)
			}
			query.Set("from app")
			tt.Frame()
			if edits != 4 || accessByRole(t, tt, ui.RoleTextField, "Search Choice").Value != "from app" {
				t.Fatal("application query must update the editor silently")
			}
			clean(t, tt)
		})
	}
}

func TestSelectMenuMultipleLabelsFollowOptionOrder(t *testing.T) {
	items := ui.NewSignalFunc([]nui.ListboxItem{{ID: "b", Label: "Beta"}, {ID: "a", Label: "Alpha"}}, slices.Equal)
	selected := ui.NewSet("z", "a", "b", "x")
	tt := tester(t, func() {
		nui.SelectMenuMultiple(nui.App(nui.DefaultApp()), selected, items, nui.SelectMenuOptions{Label: "Choice"})
	}, 440, 200)
	check := func(want string) {
		t.Helper()
		tt.Frame()
		a, ok := tt.AccessByRole(ui.RolePopUpButton, "Choice")
		if !ok || a.Value != want {
			t.Errorf("selected labels %q, want %q", a.Value, want)
		}
	}
	check("Beta, Alpha, x, z")
	items.Set([]nui.ListboxItem{{ID: "a", Label: "Alpha"}})
	check("Alpha, Beta, x, z")
	clean(t, tt)
}

func TestSelectMenuCreationStaysOutsideBusinessSelectionAndBuilder(t *testing.T) {
	for _, top := range []bool{false, true} {
		for _, key := range []struct {
			mods ui.Modifiers
			key  ui.Key
		}{{ui.Ctrl, ui.KeyA}, {ui.Super, ui.KeyA}, {ui.Shift, ui.KeyEnd}} {
			t.Run(fmt.Sprintf("%v/%v", top, key.mods), func(t *testing.T) {
				selected := ui.NewSet[string]()
				query := ui.NewSignal("Al")
				open := ui.NewSignal(false)
				changes, creates := 0, 0
				tt := tester(t, func() {
					nui.SelectMenuMultiple(nui.App(nui.AppConfig{DisableAnimations: true}), selected, []nui.ListboxItem{{ID: "\x00nui:create", Label: "Alpha"}, {ID: "b", Label: "Alpine"}, {ID: "c", Label: "Albatross", Disabled: true}}, nui.SelectMenuOptions{
						Label: "Letters", SearchTerm: query, SelectionBehavior: nui.SelectionReplace, OnChange: func() { changes++ }, Build: func(it nui.ListboxItem) {
							if it.ID != "\x00nui:create" && it.ID != "b" && it.ID != "c" {
								t.Errorf("business builder received action %q", it.ID)
							}
							ui.Text(it.Label)
						}, Open: open, FocusSearch: nui.Set(false), CreateWhenAlways: true, CreateAtTop: top, OnCreate: func(string) { creates++ },
					}).Style(s.Width(300))
				}, 440, 420)
				click(t, tt, "Letters")
				tt.Key(0, ui.KeyHome)
				tt.Key(key.mods, key.key)
				if !slices.Equal(chosen(selected), []string{"\x00nui:create", "b"}) || changes != 1 || creates != 0 {
					t.Fatalf("bulk included creation: %q %d %d", chosen(selected), changes, creates)
				}
				if top {
					tt.Key(0, ui.KeyHome)
				} else {
					tt.Key(0, ui.KeyEnd)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Key(0, ui.KeySpace)
				if creates != 2 || changes != 1 || selected.PeekLen() != 2 || !open.Peek() {
					t.Fatal("creation action changed selected values")
				}
				clean(t, tt)
			})
		}
	}
}

// Each operation has its own measured region. Setup, opening and initial
// layout are excluded; publication includes cloning the changed snapshot.
func BenchmarkChoiceOperations(b *testing.B) {
	for _, n := range []int{100, 100000} {
		for _, operation := range []string{"closed-selected-steady", "open-selected-steady", "publication", "select-all-and-clear", "selection-snapshot"} {
			b.Run(fmt.Sprintf("N=%d/%s", n, operation), func(b *testing.B) {
				rows := make([]nui.Option[int], n)
				keys := make([]int, n)
				for i := range rows {
					rows[i], keys[i] = nui.Option[int]{Value: i, Label: fmt.Sprintf("Item %06d", i)}, i
				}
				items := ui.NewSignalFunc(rows, nil)
				selected := ui.NewSignalFunc(keys, slices.Equal)
				open := ui.NewSignal(operation != "closed-selected-steady" && operation != "selection-snapshot")
				tt := ui.NewTester(func() {
					nui.SelectMultiple(nui.App(nui.AppConfig{DisableAnimations: true}), selected, items, nui.SelectOptions{Label: "Choices", Open: open}).Style(s.Width(320))
				}, 400, 350)
				defer tt.Close()
				tt.Frame()
				before := tt.Stats()
				turn := false
				var snapshot []int
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					switch operation {
					case "publication":
						next := slices.Clone(rows)
						turn = !turn
						if turn {
							next[0].Label = "Changed item"
						}
						items.Set(next)
						tt.Frame()
					case "select-all-and-clear":
						selected.Set(nil)
						tt.Frame()
						tt.Key(ui.Ctrl, ui.KeyA)
					case "selection-snapshot":
						snapshot = slices.Clone(selected.Peek())
					default:
						tt.Frame()
					}
				}
				b.StopTimer()
				runtime.KeepAlive(snapshot)
				if len(selected.Peek()) != n {
					b.Fatal("operation lost selection", len(selected.Peek()))
				}
				if operation == "closed-selected-steady" || operation == "open-selected-steady" {
					if tt.Stats().Made != before.Made || tt.Stats().Bindings != before.Bindings {
						b.Fatal("settled selection created elements or ran bindings")
					}
				}
				reportViewWork(b, tt, before)
			})
		}
	}
}

func TestSelectReconcilesOpenOptions(t *testing.T) {
	for _, mode := range []string{"empty", "removed", "disabled", "reordered"} {
		t.Run(mode, func(t *testing.T) {
			alpha, beta := nui.Option[string]{Value: "a", Label: "Alpha"}, nui.Option[string]{Value: "b", Label: "Beta"}
			start := []nui.Option[string]{alpha, beta}
			if mode == "empty" {
				start = nil
			}
			items := ui.NewSignalFunc(start, nil)
			value, open := ui.NewSignal(""), ui.NewSignal(false)
			calls := 0
			tt := tester(t, func() {
				nui.Select(nui.App(nui.AppConfig{DisableAnimations: true}), value, items, nui.SelectOptions{Label: "Choose", Open: open, OnChange: func() { calls++ }}).Style(s.Width(240))
			}, 450, 310)
			click(t, tt, "Choose")
			next := []nui.Option[string]{beta}
			if mode == "disabled" {
				alpha.Disabled = true
				next = []nui.Option[string]{alpha, beta}
			}
			if mode == "reordered" {
				tt.Key(0, ui.KeyDown)
				next = []nui.Option[string]{beta, alpha}
			}
			items.Set(next)
			tt.Frame()
			if !tt.HasText("Beta") || calls != 0 {
				t.Fatal("options did not update silently")
			}
			tt.Key(0, ui.KeyEnter)
			if value.Peek() != "b" || open.Peek() || calls != 1 || !tt.Focused("Choose") {
				t.Fatalf("selected=%q open=%v calls=%d", value.Peek(), open.Peek(), calls)
			}
			clean(t, tt)
		})
	}
}

func TestSelectMenuFocusWhenClearButtonDisappears(t *testing.T) {
	for _, kind := range []string{"single", "multiple"} {
		for _, change := range []string{"value", "clearable", "trailing", "outside", "click"} {
			t.Run(kind+"/"+change, func(t *testing.T) {
				value, selected := ui.NewSignal("a"), ui.NewSet("a")
				clearable, trailing, open := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
				clears, changes := 0, 0
				var after ui.Element
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{DisableAnimations: true})
					items := []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
					options := func() nui.SelectMenuOptions {
						return nui.SelectMenuOptions{
							Label: "Choice", Clearable: clearable.Get(), ShowTrailing: nui.Set(trailing.Get()), Open: open,
							OnClear: func() { clears++ }, OnChange: func() { changes++ },
						}
					}
					ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
						if kind == "multiple" {
							nui.SelectMenuMultiple(th, selected, items, options)
						} else {
							nui.SelectMenu(th, value, items, options)
						}
						after = nui.Button(th, "After", nui.ButtonOptions{})
					})
				}, 500, 360)
				defer clean(t, tt)
				r := bounds(t, tt, "Choice")
				border := ui.Point{X: r.Center().X, Y: r.Y + r.H - .5}
				idle := pixel(tt, border)
				tt.Key(0, ui.KeyTab)
				ring := pixel(tt, border)
				if !tt.Focused("Choice") || ring == idle {
					t.Fatalf("first Tab should show the trigger ring, border %v, idle %v", ring, idle)
				}
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Clear selection") {
					t.Fatal("expected second Tab to focus clear button")
				}
				switch change {
				case "value":
					if kind == "multiple" {
						selected.Replace()
					} else {
						value.Set("")
					}
				case "clearable":
					clearable.Set(false)
				case "trailing":
					trailing.Set(false)
				case "outside":
					tt.Key(0, ui.KeyTab)
					clearable.Set(false)
					tt.Frame()
					if !tt.Focused("After") || !ui.Untrack(after.FocusVisible) || pixel(tt, border) != idle {
						t.Fatalf("outside focus=%v, visible=%v, trigger border=%v, idle=%v", tt.Focused("After"), ui.Untrack(after.FocusVisible), pixel(tt, border), idle)
					}
					return
				case "click":
					click(t, tt, "Clear selection")
					if clears != 1 || changes != 1 || !tt.Focused("Choice") || pixel(tt, border) != idle {
						t.Fatal("clear click should focus the trigger without a ring")
					}
					return
				}
				tt.Frame()
				if !tt.Focused("Choice") || clears != 0 || changes != 0 || pixel(tt, border) != ring {
					t.Fatalf("focused trigger=%v, clears=%d, changes=%d, border=%v, want %v", tt.Focused("Choice"), clears, changes, pixel(tt, border), ring)
				}
				tt.Key(0, ui.KeyDown)
				if !open.Peek() {
					t.Fatal("Down did not open the menu")
				}
			})
		}
	}
}
