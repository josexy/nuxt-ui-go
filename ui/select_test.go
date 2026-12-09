//go:build nui_legacy

package nui_test

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestSelectMenuFilterAndCreatePolicy(t *testing.T) {
	var values []string
	s := nui.SelectMenuState{Open: true, Query: "team"}
	fields := []string(nil)
	always := false
	created := ""
	items := []nui.ListboxItem{{ID: "alpha", Label: "Alpha", Description: "team", Group: "team"}}
	listSelection := chosenSelection(values)
	s.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.SelectMenu(c, th, listSelection, &s, nui.SelectMenuOptions{Label: "Pick", FilterFields: fields, CreateWhenAlways: always, CreateAtTop: true, OnCreate: func(v string) { created = v }})
	}, 500, 400)
	if _, found := tt.Find("Alpha"); found {
		t.Fatal("default filter unexpectedly searched group or description")
	}
	fields = []string{"description"}
	tt.Frame()
	bounds(t, tt, "Alpha")
	if _, found := tt.Find("Create “team”"); found {
		t.Fatal("default creation must be hidden when results exist")
	}
	always = true
	tt.Frame()
	create := bounds(t, tt, "Create “team”")
	if create.W == 0 || create.Y >= bounds(t, tt, "Alpha").Y {
		t.Fatal("create-at-top missing or below results")
	}
	click(t, tt, "Create “team”")
	if created != "team" || !s.Open || s.Query != "team" {
		t.Fatalf("create changed search/selection: %q %+v", created, s)
	}
	s.Query = "alpha"
	fields = []string{"value"}
	tt.Frame()
	if tt.HasText("Create “alpha”") {
		t.Fatal("always creation duplicated an existing value")
	}
}

func TestSelectLongListAndDuplicateLabels(t *testing.T) {
	options := make([]nui.Option[int], 120)
	for i := range options {
		options[i] = nui.Option[int]{Value: i, Label: fmt.Sprintf("Plan %03d", i)}
	}
	selected := 0
	selectState := submittedSelect(options)
	tt := ui.NewTester(func(c *ui.Context) {
		s := nui.Window(c, nui.Light())
		ui.Column(c).Padding(20).Children(func() {
			nui.Select(c.Key("select"), s, &selected, selectState, nui.SelectOptions{Label: "Plan"}).Width(220)
		})
	}, 480, 420)
	click(t, tt, "Plan")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if selected != 119 {
		t.Fatalf("End/Enter selected %d", selected)
	}
	if !tt.Focused("Plan") {
		t.Fatal("select did not retain trigger focus")
	}
	options = []nui.Option[int]{{Value: 1, Label: "Same", Description: "One"}, {Value: 2, Label: "Same", Description: "Two"}}
	selectState.SetOptions(options)
	selected = 1
	tt.Frame()
	click(t, tt, "Plan")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if selected != 2 {
		t.Fatalf("duplicate labels lost identity: %d", selected)
	}
}

func TestSearchUsesStableIDsAndFilters(t *testing.T) {
	state := nui.SearchState{}
	options := []nui.Option[string]{{Value: "a", Label: "Team", Description: "Asia"}, {Value: "b", Label: "Team", Description: "Europe"}, {Value: "c", Label: "Personal"}}
	state.SetOptions(options)
	tt := ui.NewTester(func(c *ui.Context) {
		s := nui.Window(c, nui.Light())
		ui.Column(c).Padding(16).Children(func() { nui.SearchSelect(c.Key("search"), s, &state, "Search").Width(280) })
	}, 440, 350)
	click(t, tt, "Search")
	tt.Type("Europe")
	tt.Key(0, ui.KeyEnter)
	if state.Selected != "b" || state.Query != "Team" {
		t.Fatalf("chosen %#v", state)
	}
	// Clear then pick the other duplicate. Identity must not be the label.
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Asia")
	tt.Key(0, ui.KeyEnter)
	if state.Selected != "a" {
		t.Fatalf("chosen duplicate %q", state.Selected)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("no results")
	if tt.HasText("Europe") || tt.HasText("Asia") {
		t.Fatal("old options remain after filtering")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Selected != "a" {
		t.Fatal("uncommitted query changed selection")
	}
}

func TestListboxSubmittedEdits(t *testing.T) {
	items := []nui.ListboxItem{{ID: "a", Label: "Alpha", Group: "First"}, {ID: "b", Label: "Beta", Group: "Second"}}
	selected := []string{"b"}
	var state nui.ListboxState
	shown := true
	listSelection := chosenSelection(selected)
	state.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		if shown {
			nui.Listbox(c.Key("choices"), th, listSelection, &state, nui.ListboxOptions{Label: "Choices"}).Width(320)
		}
	}, 400, 300)
	if state.Active != "b" {
		t.Fatal("initial highlight did not follow the selected item")
	}
	click(t, tt, "Alpha")
	items[0].Label, items[0].Group, items[0].Disabled = "Renamed", "New group", true
	state.SetItems(items)
	listSelection.Set([]string{"b"})

	tt.Frame()
	if tt.HasText("Alpha") || tt.HasText("First") || !tt.HasText("Renamed") || !tt.HasText("New group") || state.Active != "b" {
		t.Fatalf("stale item cache: active=%q texts=%v", state.Active, tt.Texts())
	}
	click(t, tt, "Beta")
	if listSelection.Len() != 0 {
		t.Fatal("external selection was not reflected in the next activation")
	}
	shown = false
	tt.Frame()
	tt.Frame()
	items[0], items[1] = items[1], items[0]
	state.SetItems(items)
	shown = true
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(listSelection.Values(), []string{"b"}) {
		t.Fatalf("reordered/remounted IDs: %v", listSelection.Values())
	}
	items = items[:1]
	state.SetItems(items)
	tt.Frame()
	if tt.HasText("Renamed") {
		t.Fatal("removed item remained cached")
	}
}

func TestListboxLargeHorizontalViewport(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			items := make([]nui.ListboxItem, 10000)
			for i := range items {
				items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Choice %05d", i), Group: fmt.Sprintf("Group %d", i/100)}
			}
			// Business IDs must not collide with virtualization spacers.
			items[0].ID, items[1].ID = "before", "after"
			var state nui.ListboxState
			var selected []string
			builds := 0
			listSelection := chosenSelection(selected)
			state.SetItems(items)
			tt := ui.NewTester(func(c *ui.Context) {
				builds = 0
				nui.Listbox(c, nui.App(c, nui.AppConfig{}), listSelection, &state, nui.ListboxOptions{
					Label: "Choices", Orientation: nui.Set(nui.Horizontal), ItemWidth: 120,
					Style: func(slot nui.Slot, _ ui.Element) {
						if slot == nui.Item {
							builds++
						}
					},
				}).Width(400)
			}, 500, 200)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if builds > 10 || !slices.Equal(listSelection.Values(), []string{"9999"}) {
				t.Fatalf("horizontal virtualization: builds=%d selected=%v", builds, listSelection.Values())
			}
			r := bounds(t, tt, "Choice 09999")
			if r.X < 0 || r.X+r.W > 501 {
				t.Fatalf("keyboard target outside viewport: %+v", r)
			}
			parityScreenshot(t, tt, fmt.Sprintf("virtual-horizontal-rtl-%v", rtl))
			tt.Key(0, ui.KeyHome)
			tt.Frame()
			list := bounds(t, tt, "Choices")
			delta := float32(2400)
			if rtl {
				delta = -delta
			}
			tt.Scroll(list.X+list.W/2, list.Y+list.H/2, delta, 0)
			tt.Frame()
			if builds > 10 || tt.HasText("Choice 00000") {
				t.Fatalf("wheel did not replace the visible rows: builds=%d texts=%v", builds, tt.Texts())
			}
			items = items[:3]
			state.SetItems(items)
			tt.Frame()
			if !tt.HasText("Choice 00000") {
				t.Fatal("shrinking the data left the viewport empty")
			}
		})
	}
}

func TestHorizontalListboxResizeAtEnd(t *testing.T) {
	items := make([]nui.ListboxItem, 100)
	for i := range items {
		items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %02d", i)}
	}
	var state nui.ListboxState
	var selected []string
	width := float32(240)
	listSelection := chosenSelection(selected)
	state.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Listbox(c, nui.App(c, nui.AppConfig{}), listSelection, &state, nui.ListboxOptions{Label: "Choices", Orientation: nui.Set(nui.Horizontal), ItemWidth: 120}).Width(width)
	}, 1200, 200)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	width = 1080
	tt.Frame()
	if !tt.HasText("Item 91") || !tt.HasText("Item 99") {
		t.Fatalf("resized end viewport has gaps: %v", tt.Texts())
	}
}

func TestSelectAndInputMenuVirtualizedNavigation(t *testing.T) {
	for _, kind := range []string{"select", "input"} {
		t.Run(kind, func(t *testing.T) {
			options := make([]nui.Option[string], 10000)
			builds, changes := 0, 0
			for i := range options {
				label := fmt.Sprintf("Option %05d", i)
				options[i] = nui.Option[string]{Value: fmt.Sprint(i), Label: label, Build: func(c *ui.Context, _ nui.Theme) {
					builds++
					ui.Text(c, label)
				}}
			}
			options[9998].Disabled = true
			selected := "0"
			var search nui.SearchState
			selectState := submittedSelect(options)
			search.SetOptions(options)
			tt := ui.NewTester(func(c *ui.Context) {
				builds = 0
				th := nui.App(c, nui.AppConfig{})
				if kind == "select" {
					nui.Select(c, th, &selected, selectState, nui.SelectOptions{Label: "Choices", OnChange: func() { changes++ }}).Width(320)
				} else {
					nui.InputMenu(c, th, &search, nui.InputMenuOptions{Label: "Choices", OnSelect: func(string) { changes++ }}).Width(320)
				}
			}, 450, 400)
			tt.Key(0, ui.KeyTab)
			if kind == "select" {
				tt.Key(0, ui.KeyDown)
				tt.Key(0, ui.KeyEnd)
			} else {
				tt.Key(0, ui.KeyUp)
			}
			tt.Frame()
			if builds > 24 || !tt.HasText("Option 09999") {
				t.Fatalf("end navigation: builds=%d texts=%v", builds, tt.Texts())
			}
			r := bounds(t, tt, "Option 09999")
			if r.W < 100 || r.H < 10 || r.Y < 0 || r.Y+r.H > 400 {
				t.Fatalf("virtualized option is not visibly laid out: %+v", r)
			}
			parityScreenshot(t, tt, "virtual-"+kind+"-end")
			tt.Key(0, ui.KeyUp)
			tt.Key(0, ui.KeyEnter)
			got := selected
			if kind == "input" {
				got = search.Selected
			}
			if got != "9997" || changes != 1 || !tt.Focused("Choices") {
				t.Fatalf("virtualized choice: got=%q changes=%d focus=%v", got, changes, tt.Focused("Choices"))
			}
		})
	}
}

func TestQueryCancellationAndListbox(t *testing.T) {
	var query nui.QueryState[nui.ListboxItem]
	ctx, old := query.Start(context.Background(), "a")
	_, newer := query.Start(context.Background(), "ab")
	if ctx.Err() == nil {
		t.Fatal("old work not cancelled")
	}
	if query.Complete(old, nil, nil) {
		t.Fatal("stale results")
	}
	if !query.Complete(newer, nil, errors.New("offline")) || query.Error != "offline" {
		t.Fatal("error state")
	}
	items := []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Blocked", Disabled: true}, {ID: "c", Label: "Charlie"}}
	var s nui.ListboxState
	selected := []string{}
	listSelection := chosenSelection(selected)
	s.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Listbox(c, th, listSelection, &s, nui.ListboxOptions{Label: "Options", Multiple: true})
	}, 400, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !slices.Contains(listSelection.Values(), "c") {
		t.Fatalf("disabled skip %v active=%s", listSelection.Values(), s.Active)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeySpace)
	if listSelection.Len() != 2 {
		t.Fatal("multiple selection")
	}
	items = items[1:]
	s.SetItems(items)
	tt.Frame()
	if s.Active == "a" {
		t.Fatal("removed active identity")
	}
}

func TestLargeListboxKeyboardVirtualization(t *testing.T) {
	for _, count := range []int{100, 10000, 100000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			items := make([]nui.ListboxItem, count)
			for i := range items {
				items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Choice %06d", i)}
			}
			var state nui.ListboxState
			var selected []string
			calls := 0
			listSelection := chosenSelection(selected)
			state.SetItems(items)
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				calls = 0
				nui.Listbox(c, th, listSelection, &state, nui.ListboxOptions{Label: "Large choices", Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Item {
						calls++
					}
				}})
			}, 400, 300)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(listSelection.Values(), []string{fmt.Sprint(count - 1)}) {
				t.Fatalf("offscreen selected %v", listSelection.Values())
			}
			if calls > 15 {
				t.Fatalf("built %d rows", calls)
			}
			t.Logf("options=%d rows=%d", count, calls)
		})
	}
}

func TestSelectStableHighlightDisabledAndEmptyValue(t *testing.T) {
	value := nui.Optional[string]{}
	options := []nui.Option[nui.Optional[string]]{{Value: nui.Optional[string]{}, Label: "None"}, {Value: nui.Set("a"), Label: "Same", Description: "Asia"}, {Value: nui.Set("b"), Label: "Blocked", Disabled: true}, {Value: nui.Set("c"), Label: "Same", Description: "Europe"}}
	selectState := submittedSelect(options)
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(12).Children(func() { nui.Select(c, theme, &value, selectState, nui.SelectOptions{Label: "Region"}).Width(250) })
	}, 400, 340)
	click(t, tt, "Region")
	tt.Key(0, ui.KeyDown)
	options[1], options[3] = options[3], options[1]
	selectState.SetOptions(options)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if value != nui.Set("a") {
		t.Fatalf("reorder retargeted highlight %v", value)
	}
	click(t, tt, "Region")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if value.Set {
		t.Fatal("empty optional value")
	}
	click(t, tt, "Region")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if value != nui.Set("a") {
		t.Fatal("disabled keyboard filtering")
	}
	options = nil
	selectState.SetOptions(options)
	tt.Frame()
	click(t, tt, "Region")
	if !tt.HasText("No data") {
		t.Fatal("empty select hidden")
	}
	tt.Key(0, ui.KeyEscape)
}

func TestInputMenuEmptyDisabledCustomAndReorder(t *testing.T) {
	state := nui.SearchState{}
	selected, submitted, cleared := 0, 0, 0
	options := []nui.Option[string]{{Value: "a", Label: "Same", Description: "Asia"}, {Value: "b", Label: "Same", Description: "Europe"}, {Value: "x", Label: "Blocked", Disabled: true}}
	state.SetOptions(options)
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(12).Children(func() {
			nui.InputMenu(c, theme, &state, nui.InputMenuOptions{Label: "Owner", Clearable: true, OnClear: func() { cleared++ }, OnSubmit: func(string) { submitted++ }, AllowCustom: true, FilterFields: []string{"label", "description"}, OnSelect: func(string) { selected++ }}).Width(260)
		})
	}, 400, 350)
	click(t, tt, "Owner")
	tt.Type("Europe")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if state.Selected != "b" || state.Query != "Same" || selected != 1 || submitted != 0 {
		t.Fatalf("selection %+v callbacks %d/%d", state, selected, submitted)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("missing")
	if !tt.HasText("No matching data") {
		t.Fatal("empty popup missing")
	}
	tt.Key(0, ui.KeyEnter)
	if state.Selected != "b" || selected != 1 || submitted != 1 {
		t.Fatal("custom query changed chosen ID or repeated callbacks")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Blocked")
	if tt.HasText("No matching data") || !tt.HasText("Blocked") {
		t.Fatal("disabled result was incorrectly reported as empty")
	}
	tt.Key(0, ui.KeyEnter)
	if state.Selected != "b" {
		t.Fatal("disabled option selected")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Same")
	options[0], options[1] = options[1], options[0]
	state.SetOptions(options)
	tt.Frame()
	if tt.HasText("Europe") {
		t.Fatal("changed data should dismiss index-based popup")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if state.Selected != "b" {
		t.Fatalf("reopen identity %v", state)
	}
	click(t, tt, "Clear Owner")
	tt.Frame()
	if state.Query != "" || state.Selected != "" || cleared != 1 {
		t.Fatalf("clear query and identity: %+v, callbacks=%d", state, cleared)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("menu did not settle")
	}
}

func TestSelectionPopupDisabledWhileOpen(t *testing.T) {
	for _, kind := range []string{"select", "input-menu", "select-menu"} {
		t.Run(kind, func(t *testing.T) {
			disabled := false
			value := "go"
			values := []string{"go"}
			search := nui.SearchState{}
			state := nui.SelectMenuState{}
			changes := 0
			selectState := submittedSelect([]nui.Option[string]{{Value: "go", Label: "Go"}, {Value: "vue", Label: "Vue"}})
			listSelection := chosenSelection(values)
			state.SetItems([]nui.ListboxItem{{ID: "go", Label: "Go"}, {ID: "vue", Label: "Vue"}})
			search.SetOptions([]nui.Option[string]{{Value: "go", Label: "Go"}, {Value: "vue", Label: "Vue"}})
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				ui.Column(c).Padding(24).Children(func() {
					switch kind {
					case "select":
						nui.Select(c, th, &value, selectState, nui.SelectOptions{Label: "Choice", Disabled: disabled, OnChange: func() { changes++ }})
					case "input-menu":
						nui.InputMenu(c, th, &search, nui.InputMenuOptions{Label: "Choice", Disabled: disabled, OnSelect: func(string) { changes++ }})
					case "select-menu":
						nui.SelectMenu(c, th, listSelection, &state, nui.SelectMenuOptions{Label: "Choice", Disabled: disabled, OnChange: func() { changes++ }, Clearable: true})
					}
				})
			}, 420, 420)
			click(t, tt, "Choice")
			if kind == "input-menu" {
				tt.Key(0, ui.KeyDown)
			}
			if !tt.HasText("Vue") {
				t.Fatal("popup did not open")
			}
			disabled = true
			tt.Frame()
			if _, ok := tt.Find("Vue"); ok {
				click(t, tt, "Vue")
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if changes != 0 || value != "go" || search.Selected != "" || !slices.Equal(listSelection.Values(), []string{"go"}) {
				t.Fatalf("disabled popup remained interactive: changes=%d select=%s input=%s menu=%v", changes, value, search.Selected, listSelection.Values())
			}
		})
	}
}

func TestSelectHoverVariants(t *testing.T) {
	for _, variant := range []nui.Variant{nui.Outline, nui.Subtle} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			value := "go"
			disabled := false
			selectState := submittedSelect([]nui.Option[string]{{Value: "go", Label: "Go"}})
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				ui.Column(c).Padding(24).Children(func() {
					nui.Select(c, th, &value, selectState, nui.SelectOptions{Label: "Choice", Variant: variant, Disabled: disabled}).Width(300)
				})
			}, 400, 160)
			r := bounds(t, tt, "Choice")
			background := func() color.RGBA { return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)) }
			idle := background()
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Advance(200 * time.Millisecond) // the colour transition
			if background() == idle {
				t.Fatal("select should highlight its background on hover")
			}
			disabled = true
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			hoverDisabled := background()
			tt.Move(390, 150)
			tt.Advance(200 * time.Millisecond)
			if background() != hoverDisabled {
				t.Fatal("disabled select should ignore hover")
			}
		})
	}
}

func TestSelectOpenPopupInheritsDisabledAncestor(t *testing.T) {
	value := "go"
	disabled := false
	changes := 0
	selectState := submittedSelect([]nui.Option[string]{{Value: "go", Label: "Go"}, {Value: "vue", Label: "Vue"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(24).Disabled(disabled).Children(func() {
			nui.Select(c, th, &value, selectState, nui.SelectOptions{Label: "Choice", OnChange: func() { changes++ }})
		})
	}, 420, 240)
	click(t, tt, "Choice")
	disabled = true
	tt.Frame()
	click(t, tt, "Vue")
	if value != "go" || changes != 0 {
		t.Fatal("an open select escaped its disabled ancestor")
	}
	disabled = false
	tt.Frame()
	click(t, tt, "Vue")
	tt.Frame()
	if value != "vue" || changes != 1 {
		t.Fatalf("re-enabled select did not recover: value=%q changes=%d", value, changes)
	}
}

func TestOptionRowsFollowSizeAndHighlight(t *testing.T) {
	for _, tc := range []struct {
		size      nui.Size
		row, line float32
	}{{nui.XS, 24, 16}, {nui.MD, 32, 20}, {nui.XL, 40, 24}} {
		value := "c"
		selectState := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha", Description: "First letter"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Gamma"}})
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
			ui.Column(c).Padding(20).Children(func() {

				nui.Select(c, th, &value, selectState, nui.SelectOptions{Label: "Letter", Size: tc.size, Popup: nui.PopoverOptions{Label: "Letter options"}}).Width(240)
			})
		}, 400, 400)
		click(t, tt, "Letter")
		tt.Advance(time.Second)
		// Beta and the description appear only in the popup; Gamma is also the trigger's value.
		beta, description := bounds(t, tt, "Beta"), bounds(t, tt, "First letter")
		if beta.H != tc.row || description.H != tc.line {
			t.Fatalf("size %v: row %v, description line %v; want %v and the row's own %v", tc.size, beta.H, description.H, tc.row, tc.line)
		}
		th := nui.Light()
		im := tt.Image()
		// The selected row, after Beta, is highlighted with elevated/50 and checked in the text color.
		gamma := ui.Rect{X: beta.X, Y: beta.Y + beta.H, W: beta.W, H: beta.H}
		got, want := im.RGBAAt(int(gamma.X)+2, int(gamma.Y+gamma.H/2)), rgba(th.Elevated.Mix(th.Background, .5))
		if d := int(got.B) - int(want.B); d < -1 || d > 1 || got == rgba(th.Elevated) {
			t.Fatalf("size %v: highlighted row surface %v, want elevated/50 %v", tc.size, got, want)
		}
		if n := countColor(im, bounds(t, tt, "Letter options"), rgba(th.Primary)); n != 0 {
			t.Fatalf("size %v: the selected check uses the primary color (%d pixels)", tc.size, n)
		}
	}
}

func TestListboxRowsRadiusAndEmptyState(t *testing.T) {
	var selected []string
	var s, empty nui.ListboxState
	var menu nui.SelectMenuState
	listSelection := chosenSelection(selected)
	s.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}})
	empty.SetItems(nil)
	menu.SetItems([]nui.ListboxItem{{ID: "x", Label: "Xray"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			nui.Listbox(c, th, listSelection, &s, nui.ListboxOptions{Label: "Letters", Height: 120}).Width(240)
			nui.Listbox(c, th, listSelection, &empty, nui.ListboxOptions{Label: "Nothing", EmptyText: "Nothing here", Height: 120}).Width(240)
			nui.SelectMenu(c, th, listSelection, &menu, nui.SelectMenuOptions{Label: "Small menu", Size: nui.XS}).Width(240)
		})
	}, 400, 600)
	if h := bounds(t, tt, "Alpha").H; h != 32 {
		t.Fatalf("listbox row is %v DIPs tall, want Nuxt's 32", h)
	}
	text, root := bounds(t, tt, "Nothing here"), bounds(t, tt, "Nothing")
	if d := (text.X + text.W/2) - (root.X + root.W/2); d < -1 || d > 1 {
		t.Fatalf("empty state %v is not centered in %v", text, root)
	}
	click(t, tt, "Small menu")
	tt.Advance(time.Second)
	if h := bounds(t, tt, "Xray").H; h != 24 {
		t.Fatalf("an XS SelectMenu lists %v DIP rows, want 24", h)
	}
}

func TestSelectMultipleDrawsOneIcon(t *testing.T) {
	var value []string
	selectState := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha", Description: "First", Icon: lucide.Star()}})
	selectedState := chosenSelection(value)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.SelectMultiple(c, th, selectedState, selectState, nui.SelectOptions{Label: "Letters"}).Width(240)
		})
	}, 400, 300)
	click(t, tt, "Letters")
	tt.Advance(time.Second)
	// Padding 6, one 20 DIP icon and a 6 DIP gap precede the texts.
	if offset := bounds(t, tt, "First").X - bounds(t, tt, "Alpha").X; offset != 32 {
		t.Fatalf("option text starts %v DIPs into its row, want 32 after a single icon", offset)
	}
}

// Selected rows show only their trailing check: MyGo's Selected paints the
// accent color, which the option recipe must replace when the row is not
// highlighted, as in Nuxt, where only highlighted rows have a surface.
func TestSelectedOptionRowsHaveNoAccentSurface(t *testing.T) {
	members := []nui.ListboxItem{{ID: "lin", Label: "Lin Chen", Group: "Design"}, {ID: "ada", Label: "Ada Lovelace", Group: "Engineering"}, {ID: "grace", Label: "Grace Hopper", Group: "Engineering"}, {ID: "guest", Label: "Guest account", Group: "External", Disabled: true}}
	th := nui.Light()
	// surface samples a row just inside its start edge, away from text and the check.
	surface := func(tt *ui.Tester, label string) color.RGBA {
		r := bounds(t, tt, label)
		return tt.Image().RGBAAt(int(r.X)+2, int(r.Y+r.H/2))
	}
	accent := func(c color.RGBA) bool { return near(c, rgba(th.Primary), 24) }

	t.Run("listbox", func(t *testing.T) {
		var chosen []string
		var s nui.ListboxState
		listSelection := chosenSelection(chosen)
		s.SetItems(members)
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
			ui.Column(c).Padding(20).Children(func() {
				nui.Listbox(c, th, listSelection, &s, nui.ListboxOptions{Label: "Members list", Multiple: true, Height: 230}).Width(300)
			})
		}, 400, 320)
		click(t, tt, "Lin Chen")
		click(t, tt, "Grace Hopper")
		ada := bounds(t, tt, "Ada Lovelace")
		tt.Move(ada.X+ada.W/2, ada.Y+ada.H/2)
		tt.Frame()
		tt.Advance(200 * time.Millisecond) // the colour transition
		parityScreenshot(t, tt, "listbox-selected-rows")
		if !slices.Equal(listSelection.Values(), []string{"lin", "grace"}) {
			t.Fatalf("chosen %v", listSelection.Values())
		}
		for _, label := range []string{"Lin Chen", "Grace Hopper"} {
			if c := surface(tt, label); accent(c) {
				t.Errorf("selected, unhighlighted %s row is filled with the accent color: %v", label, c)
			}
		}
		if c := surface(tt, "Ada Lovelace"); c == white || accent(c) {
			t.Errorf("the hovered row lost its elevated/50 highlight: %v", c)
		}
	})

	t.Run("select", func(t *testing.T) {
		value := "a"
		selectState := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
			ui.Column(c).Padding(20).Children(func() {
				nui.Select(c, th, &value, selectState, nui.SelectOptions{Label: "Letter"}).Width(240)
			})
		}, 400, 300)
		click(t, tt, "Letter")
		tt.Advance(time.Second)
		beta := bounds(t, tt, "Beta")
		tt.Move(beta.X+beta.W/2, beta.Y+beta.H/2)
		tt.Frame()
		// The trigger also shows "Alpha"; the popup row is the second match.
		alpha := ui.Rect{X: beta.X, Y: beta.Y - beta.H, W: beta.W, H: beta.H}
		if c := tt.Image().RGBAAt(int(alpha.X)+2, int(alpha.Y+alpha.H/2)); accent(c) {
			t.Errorf("the selected Select option is filled with the accent color once unhighlighted: %v", c)
		}
	})

	t.Run("input-menu", func(t *testing.T) {
		state := nui.SearchState{}
		state.SelectedValues.Set([]string{"a", "b"})
		state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Gamma"}})
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
			ui.Column(c).Padding(20).Children(func() {
				nui.InputMenu(c, th, &state, nui.InputMenuOptions{Label: "Letters", Multiple: true}).Width(300)
			})
		}, 400, 400)
		click(t, tt, "Show options")
		tt.Advance(time.Second)
		gamma := bounds(t, tt, "Gamma")
		tt.Move(gamma.X+gamma.W/2, gamma.Y+gamma.H/2)
		tt.Frame()
		// Chips repeat the selected labels; the popup rows sit above Gamma.
		for i, label := range []string{"Alpha", "Beta"} {
			y := gamma.Y - float32(2-i)*gamma.H + gamma.H/2
			if c := tt.Image().RGBAAt(int(gamma.X)+2, int(y)); accent(c) {
				t.Errorf("selected %s option is filled with the accent color: %v", label, c)
			}
		}
	})
}

func TestSelectMenuFlatPopup(t *testing.T) {
	var values []string
	var s nui.SelectMenuState
	created := ""
	listSelection := chosenSelection(values)
	s.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Children(func() {
			nui.SelectMenu(c, th, listSelection, &s, nui.SelectMenuOptions{Label: "Letters", Clearable: true, OnCreate: func(v string) { created = v }, Popup: nui.PopoverOptions{Label: "Letters popup"}}).Width(260)
		})
	}, 400, 400)
	th := nui.Light()
	// No selection: the placeholder is dimmed, without the value's dark text.
	dark := func(c color.RGBA) bool { return c.R < 120 && c.G < 120 && c.B < 120 }
	if countWhere(tt.Image(), bounds(t, tt, "Choose options"), dark) != 0 {
		t.Fatal("the placeholder is not dimmed")
	}
	click(t, tt, "Letters")
	tt.Advance(time.Second)
	panel, alpha := bounds(t, tt, "Letters popup"), bounds(t, tt, "Alpha")
	// The search field is a 32 DIP None field on a 1 DIP divider; the
	// unbordered list insets its two 32 DIP rows by 4: 33 + 4 + 64 + 4.
	if panel.H != 33+72 || alpha.Y != panel.Y+33+4 || alpha.X != panel.X+4 {
		t.Fatalf("popup %v with first row %v; want a flat 105 DIP popup", panel, alpha)
	}
	im := tt.Image()
	if c := im.RGBAAt(int(panel.X+panel.W/2), int(panel.Y)+32); c != rgba(th.Border) {
		t.Fatalf("no divider under the search field: %v", c)
	}
	// An unmatched query offers creation as a list row the arrow keys reach.
	tt.Type("Gamma")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if created != "Gamma" || listSelection.Len() != 0 {
		t.Fatalf("create row: created %q, values %v", created, listSelection.Values())
	}
	listSelection.Set([]string{"a"})

	s.Open = false
	tt.Frame()
	click(t, tt, "Clear selection")
	if listSelection.Len() != 0 || s.Open {
		t.Fatalf("trigger clear: values %v, open %v", listSelection.Values(), s.Open)
	}
}

func TestInputMenuToggleAndTagChips(t *testing.T) {
	state := nui.SearchState{}
	state.SelectedValues.Set([]string{"b"})
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.InputMenu(c, th, &state, nui.InputMenuOptions{Label: "Letters", Multiple: true}).Width(300)
		})
	}, 400, 400)
	click(t, tt, "Show options")
	if !tt.HasText("Alpha") || !tt.Focused("Letters") {
		t.Fatalf("the chevron did not open the list: %v", tt.Texts())
	}
	click(t, tt, "Show options")
	if _, open := tt.Find("Alpha"); open {
		t.Fatal("the chevron did not close the list")
	}
	// MD chips: a 12/16 line with py-0.5; only the x removes.
	beta := bounds(t, tt, "Beta")
	if beta.H != 16 {
		t.Fatalf("chip text line %v, want 16", beta.H)
	}
	tt.ClickAt(beta.X+2, beta.Y+beta.H/2)
	if state.SelectedValues.Len() != 1 {
		t.Fatal("clicking the chip's text removed it")
	}
	click(t, tt, "Remove Beta")
	if state.SelectedValues.Len() != 0 {
		t.Fatal("the chip's x did not remove it")
	}
}

func TestInputMenuMultipleTagsPrecedeEditor(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "ltr", ui.RightToLeft: "rtl"}[direction], func(t *testing.T) {
			state := nui.SearchState{}
			state.SelectedValues.Set([]string{"rust", "ts", "go"})
			width := float32(440)
			changes := 0
			state.SetOptions([]nui.Option[string]{{Value: "rust", Label: "Rust"}, {Value: "ts", Label: "TypeScript"}, {Value: "go", Label: "Go"}})

			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
				ui.Column(c).Padding(20).Children(func() {
					nui.InputMenu(c, th, &state, nui.InputMenuOptions{
						Label: "Languages", Placeholder: "Type something...", Multiple: true,
						OnValuesChange: func() { changes++ },
						Style:          func(root, editor, leading, trailing ui.Element) { root.Label("Language field") },
					}).Width(width)
				})
			}, 500, 300)
			tt.SetDirection(direction)
			arrow := bounds(t, tt, "Show options")
			viewport := bounds(t, tt, "Languages selected options")
			if viewport.H <= 0 || viewport.H > 96 {
				t.Fatalf("selected-tag viewport escaped its bound: %v", viewport)
			}
			previousBottom := viewport.Y
			for _, label := range []string{"Rust", "TypeScript", "Go"} {
				next := bounds(t, tt, label)
				if next.H <= 0 || next.Y < previousBottom || next.Y+next.H > viewport.Y+viewport.H {
					t.Fatalf("%s is not a visible ordered tag: %v in %v", label, next, viewport)
				}
				previousBottom = next.Y + next.H
			}
			if editor := bounds(t, tt, "Languages"); editor.Y < viewport.Y+viewport.H || editor.H <= 0 {
				t.Fatalf("draft editor overlaps the selected-tag viewport: %v, %v", editor, viewport)
			}
			click(t, tt, "Languages")
			tt.Type("draft")
			width = 200
			tt.Frame()
			outer := bounds(t, tt, "Language field")
			editor := bounds(t, tt, "Languages")
			arrow = bounds(t, tt, "Show options")
			if editor.Y <= bounds(t, tt, "Rust").Y || editor.W < 20 || editor.H <= 0 {
				t.Fatalf("narrow field did not retain a separate usable editor: %v", editor)
			}
			for _, label := range []string{"Rust", "TypeScript", "Go", "Languages", "Show options"} {
				r := bounds(t, tt, label)
				if r.X < outer.X || r.X+r.W > outer.X+outer.W || r.Y < outer.Y || r.Y+r.H > outer.Y+outer.H {
					t.Fatalf("%s escaped the field: %v outside %v", label, r, outer)
				}
			}
			if direction == ui.LeftToRight && editor.X+editor.W > arrow.X || direction == ui.RightToLeft && arrow.X+arrow.W > editor.X {
				t.Fatalf("arrow is not at the trailing edge: editor %v, arrow %v", editor, arrow)
			}
			if state.Query != "draft" || !tt.Focused("Languages") {
				t.Fatalf("resizing discarded the draft or focus: %+v", state)
			}
			click(t, tt, "Remove TypeScript")
			if !slices.Equal(state.SelectedValues.Values(), []string{"rust", "go"}) || changes != 1 || !tt.Focused("Languages") {
				t.Fatalf("tag removal lost focus or emitted incorrect selection: %+v, changes %d", state, changes)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Key(0, ui.KeyBackspace)
			tt.Key(0, ui.KeyBackspace)
			if !slices.Equal(state.SelectedValues.Values(), []string{"rust"}) || changes != 2 {
				t.Fatalf("empty editor Backspace did not remove the last tag once: %+v, changes %d", state, changes)
			}
		})
	}
}

func TestParityReselectCallbacks(t *testing.T) {
	selected := []string{"a"}
	var state nui.SelectMenuState
	changes, activations, queries := 0, 0, 0
	listSelection := chosenSelection(selected)
	state.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.SelectMenu(c, th, listSelection, &state, nui.SelectMenuOptions{Label: "Menu", OnChange: func() { changes++ }, OnSelect: func(string) { activations++ }, OnQuery: func(string) { queries++ }})
	}, 500, 300)
	click(t, tt, "Menu")
	tt.Type("Al")
	queries = 0
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if state.Open || state.Query != "" || changes != 0 || activations != 1 || queries != 1 {
		t.Fatalf("open=%v query=%q callbacks=%d/%d/%d", state.Open, state.Query, changes, activations, queries)
	}
}

func TestParitySelectMultipleSlotMapping(t *testing.T) {
	single := ""
	var multiple []string
	instance := false
	options := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}
	var root ui.Handle
	selectState1 := submittedSelect(options)
	selectState2 := submittedSelect(options)
	selectedState := chosenSelection(multiple)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{}).WithComponent(nui.ComponentSelect, nui.ComponentTheme{Size: nui.XL, UI: nui.Styles{nui.Root: {PaddingY: nui.Set(float32(12))}}}).WithComponent(nui.ComponentSelectMenu, nui.ComponentTheme{Size: nui.XS})
		ui.Column(c).Gap(16).Children(func() {
			d := nui.Decoration{}
			if instance {
				d.UI = nui.Styles{nui.Root: {PaddingY: nui.Set(float32(15))}}
			}
			nui.Select(c, th, &single, selectState1, nui.SelectOptions{Label: "Single", Decoration: d})
			d.Style = func(slot nui.Slot, e ui.Element) {
				if slot == nui.Root {
					e.Bind(&root)
				}
			}
			nui.SelectMultiple(c, th, selectedState, selectState2, nui.SelectOptions{Label: "Multiple", Decoration: d})
			nui.Button(c, th, "Focus trigger", nui.ButtonOptions{}).OnClick(func() { root.Focus(c) })
		})
	}, 500, 500)
	previous := float32(32)
	for range 2 {
		tt.Frame()
		a, b := bounds(t, tt, "Single"), bounds(t, tt, "Multiple")
		if a.H != b.H || b.H <= previous {
			t.Fatalf("ComponentSelect size and root padding: single=%v multiple=%v previous=%v", a.H, b.H, previous)
		}
		previous = b.H
		instance = true
	}
	click(t, tt, "Focus trigger")
	if !tt.Focused("Multiple") {
		t.Fatal("Style(Root) did not address the focusable trigger")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.HasText("Alpha") || !tt.HasText("Beta") {
		t.Fatal("trigger height constrained option panel")
	}
}

// Regressions against the pinned Nuxt UI / Reka UI behavior.
func TestParityInputMenuEscapeReset(t *testing.T) {
	var s nui.SearchState
	s.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputMenu(c, th, &s, nui.InputMenuOptions{Label: "Search"}).Width(300)
	}, 500, 400)
	click(t, tt, "Search")
	tt.Type("Al")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if s.Query != "" {
		t.Fatalf("Escape left Query=%q, focus=%v; expected reset", s.Query, tt.Focused("Search"))
	}
}

func TestParityInputMenuDeselectionIndicator(t *testing.T) {
	var s nui.SearchState
	s.SetOptions([]nui.Option[string]{{Value: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputMenu(c, th, &s, nui.InputMenuOptions{Label: "Search", Multiple: true}).Width(300)
	}, 500, 400)
	click(t, tt, "Search")
	tt.Key(0, ui.KeyDown)
	click(t, tt, "Beta")
	click(t, tt, "Remove Beta")
	click(t, tt, "Search")
	tt.Key(0, ui.KeyDown)
	tt.Move(490, 390)
	tt.Advance(time.Second)
	if s.SelectedValues.Len() != 0 {
		t.Fatal(s.SelectedValues.Values())
	}
	r := bounds(t, tt, "Beta")
	green := func() int {
		n := 0
		im := tt.Image()
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				rr, g, b, _ := im.At(x, y).RGBA()
				if g > rr+12000 && g > b+4000 {
					n++
				}
			}
		}
		return n
	}
	before := green()
	parityScreenshot(t, tt, "inputmenu-deselected")
	s.Selected = ""
	tt.Frame()
	after := green()
	parityScreenshot(t, tt, "inputmenu-deselected-cleared")
	if before != after {
		t.Fatalf("empty SelectedValues still had checkmark: green pixels=%d; clearing stale Selected removes it (%d)", before, after)
	}
}

func TestParityInputMenuCreateAlwaysExactMatch(t *testing.T) {
	var s nui.SearchState
	s.SetOptions([]nui.Option[string]{{Value: "Alpha", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputMenu(c, th, &s, nui.InputMenuOptions{Label: "Search", CreateWhenAlways: true, OnCreate: func(string) {}}).Width(300)
	}, 500, 400)
	click(t, tt, "Search")
	tt.Type("Alpha")
	if tt.HasText("Create") {
		t.Fatalf("exact existing value still offers creation: %v", tt.Texts())
	}
}

func TestParitySelectMenuReselectCloses(t *testing.T) {
	s := nui.SelectMenuState{}
	selected := []string{"a"}
	listSelection := chosenSelection(selected)
	s.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.SelectMenu(c, th, listSelection, &s, nui.SelectMenuOptions{Label: "Choose"}).Width(300)
	}, 500, 500)
	click(t, tt, "Choose")
	tt.Type("Al")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if s.Open || s.Query != "" {
		t.Fatalf("reselect: Open=%v Query=%q selected=%v", s.Open, s.Query, listSelection.Values())
	}
}

func TestParityListboxSingleToggle(t *testing.T) {
	var s nui.ListboxState
	selected := []string{"a"}
	listSelection := chosenSelection(selected)
	s.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Listbox(c, th, listSelection, &s, nui.ListboxOptions{Label: "Choices", SelectionBehavior: nui.SelectionToggle})
	}, 500, 300)
	click(t, tt, "Alpha")
	if listSelection.Len() != 0 {
		t.Fatalf("toggle on selected single item retained %v", listSelection.Values())
	}
}

func TestParityInputMenuCreateKeepsSearch(t *testing.T) {
	var s nui.SearchState
	created := ""
	s.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.InputMenu(c, th, &s, nui.InputMenuOptions{Label: "Search", OnCreate: func(v string) { created = v }}).Width(300)
	}, 500, 300)
	click(t, tt, "Search")
	tt.Type("new")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if created != "new" || s.Query != "new" || !tt.HasText("Create") {
		t.Fatalf("created=%q query=%q texts=%v; upstream create prevents selection/close", created, s.Query, tt.Texts())
	}
}

func TestSelectMenuResetAndOpeningKeys(t *testing.T) {
	for _, keep := range []bool{false, true} {
		var state nui.SelectMenuState
		var selected []string
		var queries []string
		var openings []bool
		disabled, search := false, true
		listSelection := chosenSelection(selected)
		state.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}})
		tt := ui.NewTester(func(c *ui.Context) {
			theme := nui.App(c, nui.AppConfig{})
			ui.Column(c).Padding(20).Children(func() {
				nui.SelectMenu(c, theme, listSelection, &state, nui.SelectMenuOptions{
					Label: "Choose", Disabled: disabled, SearchInput: nui.Set(search),
					ResetSearchTermOnBlur: nui.Set(!keep), ResetSearchTermOnSelect: nui.Set(!keep), OnQuery: func(q string) { queries = append(queries, q) },
					OnOpenChange: func(open bool) { openings = append(openings, open) },
				}).Width(300)
				nui.Button(c, theme, "Outside", nui.ButtonOptions{}).Absolute().Top(440).Left(350)
			})
		}, 500, 500)
		click(t, tt, "Choose")
		if len(openings) != 1 || !openings[0] {
			t.Fatalf("opening notifications: %v", openings)
		}
		tt.Type("Alpha")
		click(t, tt, "Alpha")
		tt.Advance(500 * time.Millisecond)
		if state.Open || listSelection.Len() != 1 || listSelection.Values()[0] != "a" {
			t.Fatal("selection did not close")
		}
		if len(openings) != 2 || openings[1] {
			t.Fatalf("selection close notifications: %v", openings)
		}
		if (state.Query != "") != keep {
			t.Fatalf("keep=%v query=%q", keep, state.Query)
		}
		click(t, tt, "Choose")
		if tt.HasText("Beta") == keep {
			t.Fatal("reopen filtering does not reflect reset option")
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("Beta")
		beforeClose := len(openings)
		tt.Key(0, ui.KeyEscape)
		tt.Advance(500 * time.Millisecond)
		if len(openings) != beforeClose+1 || openings[len(openings)-1] {
			t.Fatalf("Escape notifications: %v", openings)
		}
		if !tt.Focused("Choose") {
			t.Fatal("focus did not return")
		}
		if (state.Query != "") != keep {
			t.Fatal("Escape did not apply reset option")
		}
		for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown} {
			tt.Key(0, key)
			if !state.Open {
				t.Fatalf("%v did not open", key)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(500 * time.Millisecond)
		}
		search = false
		tt.Frame()
		tt.Key(0, ui.KeyUp)
		if tt.HasText("Search Choose") || !tt.HasText("Beta") {
			t.Fatal("hidden search still filters/appears")
		}
		tt.Key(0, ui.KeyEnd)
		tt.Key(0, ui.KeyEnter)
		if listSelection.Len() != 1 || listSelection.Values()[0] != "b" {
			t.Fatalf("searchless keyboard selection: %v", listSelection.Values())
		}
		tt.Advance(500 * time.Millisecond)
		click(t, tt, "Choose")
		search = true
		tt.Frame()
		click(t, tt, "Search Choose")
		tt.Type("Alpha")
		click(t, tt, "Outside")
		tt.Advance(500 * time.Millisecond)
		if state.Open || ((state.Query != "") != keep) || !tt.Focused("Outside") {
			t.Fatalf("outside dismissal: open=%v query=%q keep=%v focused=%v", state.Open, state.Query, keep, tt.Focused("Outside"))
		}
		disabled = true
		tt.Frame()
		tt.Key(0, ui.KeyUp)
		if state.Open {
			t.Fatal("disabled trigger opened")
		}
		before := len(queries)
		tt.Frame()
		tt.Frame()
		if len(queries) != before {
			t.Fatal("reset callback repeated on rebuild")
		}
	}
}

func TestPropsInputMenuFilteringCreationAndMultiple(t *testing.T) {
	var state nui.SearchState
	changes, created := 0, ""
	external, multiple := true, true
	opts := []nui.Option[string]{{Value: "a", Label: "Alpha", Description: "One"}, {Value: "b", Label: "Beta", Description: "Two"}}
	state.SetOptions(opts)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.InputMenu(c, th, &state, nui.InputMenuOptions{Label: "Search", Multiple: multiple, ExternalFilter: external, FilterFields: []string{"description"}, OnValuesChange: func() { changes++ }, OnCreate: func(s string) { created = s }})
			nui.Button(c, th, "Outside", nui.ButtonOptions{})
		})
	}, 500, 450)
	click(t, tt, "Search")
	tt.Type("remote")
	if !tt.HasText("Beta") {
		t.Fatal("external filter still filtered locally")
	}
	click(t, tt, "Beta")
	if !slices.Equal(state.SelectedValues.Values(), []string{"b"}) || state.Query != "" || changes != 1 {
		t.Fatalf("multiple select: %+v changes=%d", state, changes)
	}
	click(t, tt, "Search")
	tt.Key(0, ui.KeyBackspace)
	if state.SelectedValues.Len() != 0 || changes != 2 {
		t.Fatal("empty draft Backspace removal")
	}
	external, multiple = false, false
	tt.Frame()
	click(t, tt, "Search")
	tt.Type("Two")
	if !tt.HasText("Beta") || tt.HasText("Alpha") {
		t.Fatal("filterFields description")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("New item")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if created != "New item" {
		t.Fatalf("create keyboard result %q", created)
	}
	tt.Frame()
	if state.Query != "New item" {
		t.Fatal("create must retain query until caller changes it")
	}
}

func TestPropsTypedMultipleSelectIdentity(t *testing.T) {
	selected := []int{}
	options := []nui.Option[int]{{Value: 0, Label: "Zero"}, {Value: 1, Label: "One"}, {Value: 2, Label: "Disabled", Disabled: true}}
	changes := 0
	selectState := submittedSelect(options)
	selectedState := chosenSelection(selected)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.SelectMultiple(c, th, selectedState, selectState, nui.SelectOptions{Label: "Numbers", OnChange: func() { changes++ }}).Width(300)
	}, 500, 450)
	click(t, tt, "Numbers")
	click(t, tt, "Zero")
	click(t, tt, "One")
	if !slices.Equal(selectedState.Values(), []int{0, 1}) || changes != 2 {
		t.Fatalf("typed multiple %v calls=%d", selectedState.Values(), changes)
	}
	options = options[1:]
	selectState.SetOptions(options)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !tt.HasText("Zero, One") {
		t.Fatal("missing selected label after options update")
	}
	click(t, tt, "Numbers")
	click(t, tt, "One")
	if !slices.Equal(selectedState.Values(), []int{0}) {
		t.Fatal("selection lost stable typed identity")
	}
}

func TestPropsHorizontalListboxAndLoop(t *testing.T) {
	var state nui.ListboxState
	selected := []string{}
	listSelection := chosenSelection(selected)
	state.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "x", Label: "Disabled", Disabled: true}, {ID: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Listbox(c, th, listSelection, &state, nui.ListboxOptions{Label: "Choices", Multiple: true, Orientation: nui.Set(nui.Horizontal), ItemWidth: 120, Loop: true, HighlightOnHover: nui.Set(false), SelectionBehavior: nui.SelectionReplace}).Width(400)
	}, 500, 200)
	click(t, tt, "Alpha")
	tt.Key(0, ui.KeyRight)
	if state.Active != "b" || !slices.Equal(listSelection.Values(), []string{"a"}) {
		t.Fatalf("horizontal navigation %s %v", state.Active, listSelection.Values())
	}
	tt.Key(0, ui.KeyRight)
	if state.Active != "a" {
		t.Fatal("loop")
	}
	r := bounds(t, tt, "Beta")
	tt.Move(r.X+5, r.Y+5)
	if state.Active != "a" {
		t.Fatal("highlightOnHover=false")
	}
	tt.Key(ui.Shift, ui.KeyEnd)
	if !slices.Equal(listSelection.Values(), []string{"a", "b"}) {
		t.Fatalf("replace range must skip disabled: %v", listSelection.Values())
	}
	tt.Key(0, ui.KeySpace)
	if !slices.Equal(listSelection.Values(), []string{"b"}) {
		t.Fatal("replace activation")
	}
}

func TestListboxFilterAndItemOptions(t *testing.T) {
	var state nui.ListboxState
	selected := []string{"tea"}
	changes, queries, selections, attempts, highlights := 0, 0, 0, 0, 0
	prevent, filter, loading, disabled := true, true, false, false
	items := []nui.ListboxItem{
		{ID: "heading", Label: "Drinks", Kind: nui.ListboxLabel},
		{ID: "prefix", Label: "Cafeteria"},
		{ID: "contains", Label: "A café"},
		{ID: "exact", Label: "Café", Options: &nui.ListboxItemOptions{OnSelect: func(e *nui.ListboxEvent) {
			attempts++
			if prevent {
				e.PreventDefault()
			}
		}}},
		{ID: "separator", Kind: nui.ListboxSeparator},
		{ID: "tea", Label: "Tea"},
	}
	listSelection := chosenSelection(selected)
	state.SetItems(items)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Disabled(disabled).Children(func() {
			nui.Listbox(c, th, listSelection, &state, nui.ListboxOptions{
				Label: "Choices", Filter: filter, Loading: loading, Color: nui.Neutral, Highlight: true,
				OnChange: func() { changes++ }, OnSelect: func(string) { selections++ },
				OnSearchTermChange: func(string) { queries++ },
				OnHighlight:        func(string) { highlights++ },
			}).Width(340)
		})
	}, 400, 300)
	if state.Active != "tea" {
		t.Fatal("selected item was not initially highlighted")
	}
	click(t, tt, "Search Choices")
	tt.Type("cafe")
	if state.Query != "cafe" || state.Active != "exact" || queries != 1 || tt.HasText("Tea") {
		t.Fatalf("filter or relevance mismatch: query=%q active=%q queries=%d", state.Query, state.Active, queries)
	}
	if highlights != 1 {
		t.Fatalf("query highlight notified %d times, want once", highlights)
	}
	tt.Key(0, ui.KeyDown)
	if state.Active != "prefix" || !tt.Focused("Search Choices") {
		t.Fatal("filter navigation did not retain editor focus or relevance order")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(listSelection.Values(), []string{"tea"}) || changes != 0 || selections != 0 || attempts != 1 {
		t.Fatalf("prevented activation: values=%v changes=%d selections=%d attempts=%d", listSelection.Values(), changes, selections, attempts)
	}
	prevent = false
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(listSelection.Values(), []string{"exact"}) || changes != 1 || selections != 1 || attempts != 2 {
		t.Fatalf("filter Enter: values=%v changes=%d selections=%d attempts=%d", listSelection.Values(), changes, selections, attempts)
	}
	loading = true
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if tt.HasText("Cafeteria") || changes != 1 || attempts != 2 {
		t.Fatal("loading list still exposed or activated its rows")
	}
	loading = false
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	filter = false
	tt.Frame()
	if !tt.Focused("Choices") {
		t.Fatal("hiding the filter did not restore list focus")
	}
	tt.Key(0, ui.KeyHome)
	if state.Active != "prefix" {
		t.Fatal("keyboard navigation did not skip the structural heading")
	}
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if changes != 1 || selections != 1 {
		t.Fatal("ancestor-disabled list changed selection")
	}
}

func TestPropsInputMenuOpenAndResetPolicies(t *testing.T) {
	var state nui.SearchState
	openOnFocus := false
	reset := false
	mode := nui.InputMenuCombobox
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).Children(func() {
			nui.InputMenu(c, th, &state, nui.InputMenuOptions{Label: "Query", Mode: mode, OpenOnClick: nui.Set(false), OpenOnFocus: nui.Set(openOnFocus), ResetSearchTermOnBlur: nui.Set(reset), ResetSearchTermOnSelect: nui.Set(reset)})
			nui.Button(c, th, "Outside", nui.ButtonOptions{}).Absolute().Top(400).Left(350)
		})
	}, 500, 470)
	click(t, tt, "Query")
	if tt.HasText("Alpha") {
		t.Fatal("openOnClick=false")
	}
	tt.Type("Al")
	click(t, tt, "Alpha")
	if state.Query != "Al" || state.Selected != "a" {
		t.Fatalf("resetSelect=false: %+v", state)
	}
	click(t, tt, "Outside")
	if state.Query != "Al" {
		t.Fatal("resetBlur=false")
	}
	openOnFocus = true
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Query") || !tt.HasText("Beta") {
		t.Fatal("keyboard openOnFocus")
	}
	mode = nui.InputMenuAutocomplete
	reset = true
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Free text")
	click(t, tt, "Outside")
	if state.Query != "Free text" {
		t.Fatal("autocomplete discarded free text")
	}
}

func TestSelectNeutralFocusUsesInvertedBackground(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		t.Run(fmt.Sprint(multiple), func(t *testing.T) {
			value, values := "a", []string{"a"}
			accent := ui.RGB(126, 34, 206)
			selectState1 := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
			selectedState := chosenSelection(values)
			selectState2 := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
				th.InvertedBackground, th.HighContrast = accent, true
				ui.Column(c).Padding(16).Children(func() {
					opts := nui.SelectOptions{Label: "Choice", Color: nui.Neutral, Style: func(part nui.Slot, e ui.Element) {
						if part == nui.Root {
							e.Label("Select trigger")
						}
					}}

					if multiple {
						nui.SelectMultiple(c, th, selectedState, selectState1, opts).Width(240)
					} else {
						nui.Select(c, th, &value, selectState2, opts).Width(240)
					}
				})
			}, 300, 120)
			tt.Key(0, ui.KeyTab)
			tt.Advance(200 * time.Millisecond) // the colour transition
			r := bounds(t, tt, "Select trigger")
			if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)-2); got != rgba(accent) {
				t.Fatalf("neutral focus=%v, want %v", got, rgba(accent))
			}
		})
	}
}

func TestSelectAccessoriesControlledOpenAndLoading(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		t.Run(fmt.Sprint(multiple), func(t *testing.T) {
			value, values, changes, open := "a", []string{"a"}, 0, false
			avatar := nui.AvatarOptions{Alt: "Choice avatar", Text: "AL"}
			o := nui.SelectOptions{Label: "Choice", Avatar: &avatar, Open: &open, OnChange: func() { changes++ }, UI: nui.Styles{nui.Trailing: {Foreground: nui.Set(ui.RGB(255, 0, 255))}}, Style: func(part nui.Slot, e ui.Element) {
				if part == nui.Trailing {
					e.Label("Choice trailing")
				}
			}}
			items := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "blocked", Label: "Blocked", Disabled: true}, {Value: "b", Label: "Beta"}}
			selectState1 := submittedSelect(items)
			selectedState := chosenSelection(values)
			selectState2 := submittedSelect(items)
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
				th.Motion.Reduce = true
				nui.FormField(c, th, nui.FormFieldOptions{Label: "Outer field"}, func(ft nui.Theme) {
					if multiple {
						nui.SelectMultiple(c, ft, selectedState, selectState1, o).Width(260)
					} else {
						nui.Select(c, ft, &value, selectState2, o).Width(260)
					}
				})
			}, 360, 300)
			for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
				o.Size = size
				tt.Frame()
				if r := bounds(t, tt, "Choice avatar"); r.W != []float32{16, 16, 20, 20, 24}[i] {
					t.Fatalf("size %d avatar=%v", size, r)
				}
			}
			o.Size = nui.MD
			tt.Key(0, ui.KeyTab)
			o.Loading, o.LoadingTrailing = true, true
			tt.Frame()
			if !tt.Focused("Choice") || !tt.HasText("Choice avatar") {
				t.Fatal("loading change lost trigger focus or avatar")
			}
			if countWhere(tt.Image(), bounds(t, tt, "Choice trailing"), func(c color.RGBA) bool { return int(c.R) > int(c.G)+20 && int(c.B) > int(c.G)+20 }) == 0 {
				t.Fatal("loader ignored Trailing foreground")
			}
			tt.Key(0, ui.KeySpace)
			if !open || !tt.HasText("Beta") {
				t.Fatal("loading prevented opening")
			}
			click(t, tt, "Beta")
			if changes != 1 || !multiple && (value != "b" || open) || multiple && (!slices.Equal(selectedState.Values(), []string{"a", "b"}) || !open) {
				t.Fatalf("loading choice: %q %v open=%v changes=%d", value, selectedState.Values(), open, changes)
			}
			if multiple {
				tt.Key(0, ui.KeyEscape)
			}
			if open || !tt.Focused("Choice") {
				t.Fatal("close did not restore the named trigger")
			}
			o.Leading = lucide.Star()
			tt.Frame()
			if tt.HasText("Choice avatar") {
				t.Fatal("leading loader did not replace avatar")
			}
			o.Loading, o.Leading = false, nil
			avatar.Size = nui.XS
			open = true
			tt.Frame()
			if r := bounds(t, tt, "Choice avatar"); r.W != 24 {
				t.Fatal("explicit avatar size was ignored")
			}
			if !tt.HasText("Beta") || changes != 1 {
				t.Fatal("controlled open failed or notified selection")
			}
			open = false
			tt.Frame()
			if !tt.Focused("Choice") || tt.HasText("Blocked") {
				t.Fatal("controlled close did not restore focus")
			}
		})
	}
}

func TestSelectHighlightRTLAndSelectedIcon(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprint(multiple, rtl), func(t *testing.T) {
				value, values, open := "a", []string{"a"}, false
				accent := ui.RGB(126, 34, 206)
				marker := ui.MustParseSVG([]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10" fill="#ff00ff"/></svg>`))
				selectState1 := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha", Description: "First choice"}})
				selectedState := chosenSelection(values)
				selectState2 := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha", Description: "First choice"}})
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
					th.Motion.Disabled = true
					th.InvertedBackground = accent
					ui.Column(c).Padding(16).Children(func() {
						o := nui.SelectOptions{Label: "Choice", Color: nui.Neutral, Variant: nui.None, Highlight: true, Open: &open, Leading: lucide.Star(), Trailing: lucide.Plus(), SelectedIcon: marker, UI: nui.Styles{nui.Item: {Foreground: nui.Set(ui.RGB(255, 0, 255))}}, Style: func(p nui.Slot, e ui.Element) {
							if p == nui.Leading {
								e.Label("Leading icon")
							}
							if p == nui.Trailing {
								e.Label("Trailing icon")
							}
							if p == nui.Item {
								e.Label("Popup row")
							}
						}}

						if multiple {
							nui.SelectMultiple(c, th, selectedState, selectState1, o).Width(260)
						} else {
							nui.Select(c, th, &value, selectState2, o).Width(260)
						}
					})
				}, 360, 280)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				r := bounds(t, tt, "Choice")
				if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)); got != rgba(accent) {
					t.Fatalf("None highlight=%v", got)
				}
				leading, trailing := bounds(t, tt, "Leading icon"), bounds(t, tt, "Trailing icon")
				if (!rtl && leading.X >= trailing.X) || (rtl && leading.X <= trailing.X) {
					t.Fatal("adornments ignored direction")
				}
				click(t, tt, "Choice")
				row := bounds(t, tt, "Popup row")
				x := row.X + row.W - 16
				if rtl {
					x = row.X + 16
				}
				if pixel := tt.Image().RGBAAt(int(x), int(row.Y+8)); pixel != rgba(ui.RGB(255, 0, 255)) {
					t.Fatalf("selected icon not aligned with first text line: %v, row=%+v", pixel, row)
				}
			})
		}
	}
}

func TestSelectMultiplePrefixKeepsCurrentMatchAndCycles(t *testing.T) {
	var values []string
	changes, open := 0, false
	items := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "x", Label: "Blocked", Disabled: true}, {Value: "c", Label: "Boreal"}}
	selectState := submittedSelect(items)
	selectedState := chosenSelection(values)
	tt := ui.NewTester(func(c *ui.Context) {
		nui.SelectMultiple(c, nui.App(c, nui.AppConfig{}), selectedState, selectState, nui.SelectOptions{Label: "Choice", Open: &open, OnChange: func() { changes++ }}).Width(260)
	}, 360, 320)
	click(t, tt, "Choice")
	tt.Type("be")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selectedState.Values(), []string{"b"}) || changes != 1 {
		t.Fatalf("prefix be: %v/%d", selectedState.Values(), changes)
	}
	tt.Advance(2 * time.Second)
	tt.Type("b")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selectedState.Values(), []string{"b", "c"}) || changes != 2 {
		t.Fatalf("cycle b: %v/%d", selectedState.Values(), changes)
	}
	items = []nui.Option[string]{items[3], items[0], items[2], items[1]}
	selectState.SetOptions(items)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selectedState.Values(), []string{"b"}) || changes != 3 {
		t.Fatal("reorder changed active identity")
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Choice") {
		t.Fatal("Escape did not restore focus")
	}
}

func TestSelectMultipleEmptyLabelsAndInheritedDisable(t *testing.T) {
	values, changes, open, disabled := []string{"a", "b"}, 0, false, false
	items := []nui.Option[string]{{Value: "a", Label: ""}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Gamma"}}
	selectState := submittedSelect(items)
	selectedState := chosenSelection(values)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Box(c).Disabled(disabled).Children(func() {
			nui.SelectMultiple(c, th, selectedState, selectState, nui.SelectOptions{Label: "Choice", Placeholder: "Pick a choice", Open: &open, OnChange: func() { changes++ }}).Width(260)
		})
	}, 360, 320)
	if !tt.HasText("Beta") || tt.HasText(", Beta") {
		t.Fatalf("empty label left a separator: %v", tt.Texts())
	}
	click(t, tt, "Choice")
	disabled = true
	tt.Frame()
	if _, ok := tt.Find("Gamma"); ok {
		click(t, tt, "Gamma")
	} else {
		click(t, tt, "Choice")
		tt.Key(0, ui.KeyEnter)
	}
	if changes != 0 || !slices.Equal(selectedState.Values(), []string{"a", "b"}) {
		t.Fatal("inherited disable allowed an open row selection")
	}
	disabled = false
	selectedState.Set([]string{"a"})

	tt.Frame()
	open = false
	tt.Frame()
	if !tt.HasText("Pick a choice") || changes != 0 {
		t.Fatal("empty display did not use placeholder or external value notified")
	}
}

func TestSelectKeyboardPrefixClosedAndOpen(t *testing.T) {
	value, changes, disabled := "a", 0, false
	items := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "blocked", Label: "Blocked", Disabled: true}, {Value: "c", Label: "Boreal"}, {Value: "d", Label: "Delta"}}
	selectState := submittedSelect(items)
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Select(c, nui.App(c, nui.AppConfig{}), &value, selectState, nui.SelectOptions{Label: "Choice", Disabled: disabled, OnChange: func() { changes++ }}).Width(240)
	}, 320, 300)
	tt.Key(0, ui.KeyTab)
	tt.Type("b")
	if value != "b" || changes != 1 {
		t.Fatalf("closed prefix value=%q changes=%d", value, changes)
	}
	tt.Type("b")
	if value != "c" || changes != 2 {
		t.Fatal("repeating a prefix did not cycle past the disabled item")
	}
	tt.Advance(2 * time.Second)
	tt.Key(0, ui.KeySpace)
	tt.Type("d")
	if value != "c" || changes != 2 {
		t.Fatal("open prefix committed before Enter")
	}
	tt.Key(0, ui.KeyEnter)
	if value != "d" || changes != 3 || !tt.Focused("Choice") {
		t.Fatal("open prefix did not select once and restore trigger focus")
	}
	disabled = true
	tt.Frame()
	tt.Type("a")
	if value != "d" || changes != 3 {
		t.Fatal("disabled select accepted a prefix")
	}
}

func TestSelectPopupDismissibleAndExplicitClose(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		t.Run(fmt.Sprint(multiple), func(t *testing.T) {
			value, values, open, changes := "a", []string{"a"}, false, 0
			selectState1 := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
			selectedState := chosenSelection(values)
			selectState2 := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{})
				o := nui.SelectOptions{Label: "Choice", Open: &open, Popup: nui.PopoverOptions{Dismissible: nui.Set(false)}, OnChange: func() { changes++ }}

				if multiple {
					nui.SelectMultiple(c, th, selectedState, selectState1, o).Width(240)
				} else {
					nui.Select(c, th, &value, selectState2, o).Width(240)
				}
			}, 320, 300)
			click(t, tt, "Choice")
			tt.Key(0, ui.KeyEscape)
			if !open || !tt.HasText("Beta") {
				t.Fatal("Dismissible=false allowed Escape")
			}
			open = false
			tt.Frame()
			if open || tt.HasText("Beta") || changes != 0 || !tt.Focused("Choice") {
				t.Fatal("explicit close failed or changed value")
			}
		})
	}
}

func TestSelectMultiplePanelBackgroundOverride(t *testing.T) {
	values, open := []string{"a"}, true
	accent := ui.RGB(255, 0, 255)
	selectState := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
	selectedState := chosenSelection(values)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Disabled = true
		ui.Column(c).Padding(16).Children(func() {
			nui.SelectMultiple(c, th, selectedState, selectState, nui.SelectOptions{Label: "Choice", Open: &open, Popup: nui.PopoverOptions{Label: "Selection panel"}, UI: nui.Styles{nui.Panel: {Background: nui.Set(accent)}}}).Width(240)
		})
	}, 320, 240)
	r := bounds(t, tt, "Selection panel")
	if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+2)); got != rgba(accent) {
		t.Fatalf("panel background was covered: %v, panel=%v", got, r)
	}
}

func TestSubmittedSelectMultipleHoverAndOutsideAction(t *testing.T) {
	state := submittedSelect([]nui.Option[int]{{Value: 0, Label: "Zero"}})
	var selected nui.SelectionState[int]
	actions := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{DisableAnimations: true})
		nui.SelectMultiple(c.Key("choices"), th, &selected, state, nui.SelectOptions{Label: "Choices", Popup: nui.PopoverOptions{Mode: nui.PopoverHover, OpenDelay: 100 * time.Millisecond}}).Width(200)
		nui.Button(c.Key("outside"), th, "Outside action", nui.ButtonOptions{}).Absolute().Top(250).OnClick(func() { actions++ })
	}, 320, 300)
	r := bounds(t, tt, "Choices")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(50 * time.Millisecond)
	if state.Open {
		t.Fatal("hover ignored OpenDelay")
	}
	tt.Advance(60 * time.Millisecond)
	if !state.Open || !tt.HasText("Zero") {
		t.Fatal("hover did not open submitted options")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Open {
		t.Fatal("Escape did not suppress hover reopening")
	}
	click(t, tt, "Choices")
	click(t, tt, "Outside action")
	if state.Open || actions != 1 {
		t.Fatal("outside dismissal swallowed the target action")
	}
}

func TestSubmittedSelectMultipleTypedBulkAndExternalUpdates(t *testing.T) {
	type key struct{ Number int }
	options := []nui.Option[key]{{Value: key{0}, Label: "Zero"}, {Value: key{1}, Label: "Blocked", Disabled: true}, {Value: key{2}, Label: "Two"}}
	var state nui.SelectState[key]
	var selected nui.SelectionState[key]
	state.SetOptions(options)
	selected.Add(key{0})
	open, disabled, changes := false, false, 0
	state.Open = true // The explicit Open binding takes precedence.
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{DisableAnimations: true})
		ui.Column(c).Disabled(disabled).Children(func() {
			nui.SelectMultiple(c.Key("choices"), th, &selected, &state, nui.SelectOptions{Label: "Choices", Open: &open, OnChange: func() { changes++ }}).Width(260)
		})
	}, 320, 300)
	if state.Open || tt.HasText("Blocked") {
		t.Fatal("internal opening overrode the explicit binding")
	}
	click(t, tt, "Choices")
	tt.Key(ui.Ctrl, ui.KeyA)
	if !slices.Equal(selected.Values(), []key{{0}, {2}}) || changes != 1 || !open {
		t.Fatalf("select all: values=%v, changes=%d, open=%v", selected.Values(), changes, open)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	if changes != 1 {
		t.Fatal("unchanged Select All notified")
	}
	tt.Key(0, ui.KeySpace) // Select All leaves the last enabled value active.
	if !slices.Equal(selected.Values(), []key{{0}}) || changes != 2 {
		t.Fatal("typed keyboard toggle lost the zero key or active item")
	}
	disabled = true
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	if selected.Len() != 1 || changes != 2 {
		t.Fatal("inherited disabling permitted bulk selection")
	}
	disabled = false
	selected.Set([]key{{2}})
	options[2].Label = "Changed two"
	state.SetOptions(options)
	open = false
	tt.Frame()
	if changes != 2 || !tt.HasText("Changed two") || !tt.Focused("Choices") {
		t.Fatal("external data/selection changed notification or failed to refresh the label/focus")
	}
	options[2].Label = "Unsubmitted edit"
	tt.Frame()
	if !tt.HasText("Changed two") || tt.HasText("Unsubmitted edit") {
		t.Fatal("source mutation bypassed submission")
	}
}

func TestSubmittedSelectMultipleVirtualIdentity(t *testing.T) {
	const count = 10000
	options := make([]nui.Option[int], count)
	for i := range options {
		options[i] = nui.Option[int]{Value: i, Label: fmt.Sprintf("Option %05d", i)}
	}
	var state nui.SelectState[int]
	var selected nui.SelectionState[int]
	state.SetOptions(options)
	rows, changes := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		rows = 0
		nui.SelectMultiple(c.Key("choices"), nui.App(c, nui.AppConfig{DisableAnimations: true}), &selected, &state, nui.SelectOptions{Label: "Choices", OnChange: func() { changes++ }, Decoration: nui.Decoration{Style: func(slot nui.Slot, _ ui.Element) {
			if slot == nui.Item {
				rows++
			}
		}}}).Width(280)
	}, 340, 320)
	click(t, tt, "Choices")
	tt.Key(0, ui.KeyEnd)
	if rows > 24 || !tt.HasText("Option 09999") {
		t.Fatalf("end navigation built %d rows without exposing the last choice", rows)
	}
	slices.Reverse(options)
	state.SetOptions(options)
	tt.Frame()
	if rows > 24 || !tt.HasText("Option 09999") {
		t.Fatal("resubmission did not scroll to the surviving active identity")
	}
	tt.Key(0, ui.KeyEnter)
	if !selected.Has(count-1) || changes != 1 {
		t.Fatal("reorder selected an index rather than a typed key")
	}
	state.SetOptions(nil)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if selected.Len() != 1 || changes != 1 || rows != 0 {
		t.Fatal("empty submission retained selectable rows or changed selection")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Open || !tt.Focused("Choices") {
		t.Fatal("empty popup did not return focus to its trigger")
	}
}

func TestInputMenuDefaultClickAndExplicitOpening(t *testing.T) {
	var state nui.SearchState
	openOnClick := nui.Optional[bool]{}
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		nui.InputMenu(c, nui.App(c, nui.AppConfig{}), &state, nui.InputMenuOptions{Label: "Query", OpenOnClick: openOnClick}).Width(260)
	}, 360, 300)
	click(t, tt, "Query")
	if tt.HasText("Alpha") {
		t.Fatal("default click unexpectedly opened InputMenu")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.HasText("Alpha") {
		t.Fatal("Down did not open InputMenu")
	}
	tt.Key(0, ui.KeyEscape)
	openOnClick = nui.Set(true)
	tt.Frame()
	click(t, tt, "Query")
	if !tt.HasText("Alpha") {
		t.Fatal("explicit openOnClick failed")
	}
}

func TestInputMenuControlledOpenLoopAndHover(t *testing.T) {
	state, open := nui.SearchState{}, false
	loop, hover := false, false
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "x", Label: "Blocked", Disabled: true}, {Value: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		nui.InputMenu(c, nui.App(c, nui.AppConfig{}), &state, nui.InputMenuOptions{Label: "Query", Open: &open, Loop: loop, HighlightOnHover: nui.Set(hover)}).Width(260)
	}, 360, 320)
	open = true
	tt.Frame()
	if !open || !tt.Focused("Query") || !tt.HasText("Beta") {
		t.Fatal("controlled open did not focus and show input")
	}
	r := bounds(t, tt, "Beta")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Key(0, ui.KeyEnter)
	if state.Selected != "a" || open {
		t.Fatal("hover=false changed highlight")
	}
	open = true
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if state.Selected != "b" {
		t.Fatal("loop=false did not stop at last enabled item")
	}
	loop = true
	open = true
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if state.Selected != "a" {
		t.Fatal("loop did not wrap past disabled item")
	}
	hover = true
	open = true
	tt.Frame()
	r = bounds(t, tt, "Beta")
	tt.Move(r.X+2, r.Y+2)
	tt.Key(0, ui.KeyEnter)
	if state.Selected != "b" {
		t.Fatal("hover=true failed to move highlight")
	}
	open = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Query") {
		t.Fatal("Escape did not update open state or retain input focus")
	}
}

func TestInputMenuClearResetPolicyAndReadOnly(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		t.Run(fmt.Sprint(multiple), func(t *testing.T) {
			state := nui.SearchState{Selected: "a", Query: "Draft"}
			state.SelectedValues.Set([]string{"a"})
			reset, readonly, clears, changes := false, false, 0, 0
			state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
			tt := ui.NewTester(func(c *ui.Context) {
				nui.InputMenu(c, nui.App(c, nui.AppConfig{}), &state, nui.InputMenuOptions{Label: "Query", Multiple: multiple, Clearable: true, ReadOnly: readonly, ResetModelValueOnClear: nui.Set(reset), OnClear: func() { clears++ }, OnValuesChange: func() { changes++ }}).Width(280)
			}, 380, 300)
			click(t, tt, "Clear Query")
			if state.Selected != "a" || !slices.Equal(state.SelectedValues.Values(), []string{"a"}) || state.Query != "" || clears != 1 || changes != 0 {
				t.Fatalf("retained clear: %+v %d/%d", state, clears, changes)
			}
			reset = true
			readonly = true
			tt.Frame()
			if _, ok := tt.Find("Clear Query"); ok {
				t.Fatal("read-only model exposed clear")
			}
			readonly = false
			tt.Frame()
			click(t, tt, "Clear Query")
			if state.Selected != "" || multiple && state.SelectedValues.Len() != 0 || clears != 2 || multiple && changes != 1 {
				t.Fatalf("reset clear: %+v %d/%d", state, clears, changes)
			}
		})
	}
}

func TestInputMenuIconsAndLoadingDoNotChangeState(t *testing.T) {
	state := nui.SearchState{}
	state.SelectedValues.Set([]string{"a"})
	queries, values, selected := 0, 0, 0
	loader := false
	marker := ui.MustParseSVG([]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10"/></svg>`))
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha", Description: "First choice"}, {Value: "b", Label: "Beta", Description: "Second choice"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Reduce = true
		nui.InputMenu(c, th, &state, nui.InputMenuOptions{Label: "Query", Multiple: true, Clearable: true, SelectedIcon: marker, DeleteIcon: marker, ClearIcon: marker, Avatar: &nui.AvatarOptions{Text: "AL", Alt: "Query avatar"}, Loading: loader, LoadingTrailing: true, LoadingIcon: lucide.Heart(), OnChange: func(string) { queries++ }, OnSelect: func(string) { selected++ }, OnValuesChange: func() { values++ }, UI: nui.Styles{nui.Item: {Foreground: nui.Set(ui.RGB(255, 0, 255))}}}).Width(280)
	}, 380, 330)
	delete := bounds(t, tt, "Remove Alpha")
	if color := tt.Image().RGBAAt(int(delete.X+1), int(delete.Y+1)); color != rgba(nui.Light().Dimmed) {
		t.Fatalf("custom square delete icon was not used: %v", color)
	}
	clear := bounds(t, tt, "Clear Query")
	if color := tt.Image().RGBAAt(int(clear.X+1), int(clear.Y+1)); color != rgba(nui.Light().Muted) {
		t.Fatalf("custom square clear icon was not used: %v", color)
	}
	click(t, tt, "Query")
	loader = true
	tt.Frame()
	tt.Type("Be")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(state.SelectedValues.Values(), []string{"a", "b"}) || values != 1 || selected != 1 || queries != 1 || !tt.HasText("Query avatar") {
		t.Fatalf("loading select state=%+v values/select/query=%d/%d/%d", state, values, selected, queries)
	}
	click(t, tt, "Remove Alpha")
	if !slices.Equal(state.SelectedValues.Values(), []string{"b"}) || values != 2 || selected != 1 || !tt.Focused("Query") {
		t.Fatal("tag removal changed focus or selection event")
	}
	click(t, tt, "Clear Query")
	if state.SelectedValues.Len() != 0 || values != 3 || queries != 1 {
		t.Fatal("model-only clear reported an input edit")
	}
}

func TestInputMenuExplicitDismissalAndDisabledOpen(t *testing.T) {
	state, open, disabled := nui.SearchState{}, false, false
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.InputMenu(c, th, &state, nui.InputMenuOptions{Label: "Query", Open: &open, Disabled: disabled, Popup: nui.PopoverOptions{Dismissible: nui.Set(false)}}).Width(260)
			nui.Button(c, th, "Outside", nui.ButtonOptions{}).Absolute().Top(260)
		})
	}, 360, 320)
	open = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if !open {
		t.Fatal("Dismissible=false allowed Escape")
	}
	click(t, tt, "Outside")
	if !open || !tt.Focused("Query") {
		t.Fatal("Dismissible=false allowed an outside focus to close the list")
	}
	open = false
	tt.Frame()
	if open || tt.HasText("Alpha") {
		t.Fatal("explicit close was blocked")
	}
	disabled = true
	open = true
	tt.Frame()
	if open || tt.HasText("Alpha") {
		t.Fatal("disabled input accepted an external open")
	}
}

func TestInputMenuClearSelectedTagsWithoutDraft(t *testing.T) {
	state := nui.SearchState{}
	state.SelectedValues.Set([]string{"a", "b"})
	clears, changes, queries := 0, 0, 0
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		nui.InputMenu(c, nui.App(c, nui.AppConfig{}), &state, nui.InputMenuOptions{Label: "Query", Multiple: true, Clearable: true, OnClear: func() { clears++ }, OnValuesChange: func() { changes++ }, OnChange: func(string) { queries++ }}).Width(300)
	}, 400, 300)
	if _, ok := tt.Find("Clear Query"); !ok {
		t.Fatal("selected tags with an empty draft cannot be cleared")
	}
	click(t, tt, "Clear Query")
	if state.SelectedValues.Len() != 0 || clears != 1 || changes != 1 || queries != 0 || !tt.Focused("Query") {
		t.Fatalf("clear result: %+v callbacks %d/%d/%d", state, clears, changes, queries)
	}
	tt.Frame()
	if clears != 1 || changes != 1 {
		t.Fatal("clear callback repeated")
	}
}

func TestInputMenuAutocompleteIgnoresSelectionReset(t *testing.T) {
	state := nui.SearchState{}
	selected, submitted := 0, 0
	state.SetOptions([]nui.Option[string]{{Value: "alpha", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		nui.InputMenu(c, nui.App(c, nui.AppConfig{}), &state, nui.InputMenuOptions{Label: "Query", Mode: nui.InputMenuAutocomplete, Multiple: true, ResetSearchTermOnSelect: nui.Set(false), ResetSearchTermOnBlur: nui.Set(true), OnSelect: func(string) { selected++ }, OnSubmit: func(string) { submitted++ }}).Width(260)
	}, 360, 300)
	click(t, tt, "Query")
	tt.Type("Al")
	tt.Key(0, ui.KeyEnter)
	if state.Query != "Alpha" || state.Selected != "alpha" || selected != 1 || submitted != 0 || state.SelectedValues.Len() != 0 {
		t.Fatalf("autocomplete suggestion: %+v %d/%d", state, selected, submitted)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Free text")
	tt.Key(0, ui.KeyEnter)
	if state.Query != "Free text" || selected != 1 || submitted != 1 {
		t.Fatal("autocomplete free submit changed the suggestion or duplicated events")
	}
}

func TestInputMenuDisabledResultsAreNotEmpty(t *testing.T) {
	var state nui.SearchState
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Unavailable", Disabled: true}})
	tt := ui.NewTester(func(c *ui.Context) {
		nui.InputMenu(c, nui.App(c, nui.AppConfig{}), &state, nui.InputMenuOptions{Label: "Query"}).Width(260)
	}, 360, 300)
	click(t, tt, "Query")
	tt.Type("Unavailable")
	if !tt.HasText("Unavailable") || tt.HasText("No matching data") {
		t.Fatal("visible disabled result was reported as no results")
	}
	tt.Key(0, ui.KeyEnter)
	if state.Selected != "" {
		t.Fatal("disabled result was selected")
	}
}

func TestInputMenuControlledSelectionPreservesActiveDraft(t *testing.T) {
	state := nui.SearchState{Selected: "a"}
	changes := 0
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.InputMenu(c, th, &state, nui.InputMenuOptions{Label: "Query", OnChange: func(string) { changes++ }}).Width(260)
			nui.Button(c, th, "Outside", nui.ButtonOptions{}).Absolute().Top(260)
		})
	}, 360, 320)
	if state.Query != "Alpha" {
		t.Fatalf("initial selection display=%q", state.Query)
	}
	state.Selected = "b"
	tt.Frame()
	if state.Query != "Beta" || changes != 0 {
		t.Fatal("external selected value did not update idle display silently")
	}
	click(t, tt, "Query")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Draft")
	state.Selected = "a"
	tt.Frame()
	if state.Query != "Draft" || changes != 1 {
		t.Fatal("external value discarded the active draft")
	}
	click(t, tt, "Outside")
	if state.Query != "Alpha" || changes != 1 {
		t.Fatal("blur did not restore the current selected label silently")
	}
}

func TestInputMenuSelectionReportsBothCallbacksOnce(t *testing.T) {
	state := nui.SearchState{}
	var events []string
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		nui.InputMenu(c, nui.App(c, nui.AppConfig{}), &state, nui.InputMenuOptions{Label: "Query", Multiple: true, OnSelect: func(id string) { events = append(events, "select:"+id) }, OnValuesChange: func() { events = append(events, "values") }}).Width(260)
	}, 360, 300)
	click(t, tt, "Query")
	tt.Type("Al")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !slices.Equal(events, []string{"select:a", "values"}) {
		t.Fatalf("selection events=%v", events)
	}
}

func TestInputMenuKeyboardTagDeleteReturnsToEditor(t *testing.T) {
	state := nui.SearchState{}
	state.SelectedValues.Set([]string{"a", "b"})
	changes := 0
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		nui.InputMenu(c, nui.App(c, nui.AppConfig{}), &state, nui.InputMenuOptions{Label: "Query", Multiple: true, OnValuesChange: func() { changes++ }}).Width(300)
	}, 400, 300)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Remove Alpha") {
		t.Fatal("tag delete is not reachable by keyboard")
	}
	tt.Key(0, ui.KeySpace)
	if !slices.Equal(state.SelectedValues.Values(), []string{"b"}) || changes != 1 || !tt.Focused("Query") {
		t.Fatal("keyboard deletion lost editor focus or notified twice")
	}
}

func TestInputMenuBoundedTagsKeyboardAndDraft(t *testing.T) {
	const count = 10000
	ids := make([]string, count)
	options := make([]nui.Option[string], count)
	for i := range ids {
		ids[i] = fmt.Sprintf("id-%05d", i)
		options[i] = nui.Option[string]{Value: ids[i], Label: fmt.Sprintf("Tag %05d", i)}
	}
	state := nui.SearchState{Query: "draft"}
	state.SetOptions(options)
	state.SelectedValues.Set(ids)
	changes, activations := 0, 0
	open, disabled, readOnly := false, false, false
	scale := float32(1)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{DisableAnimations: true})
		th.TextScale = scale
		ui.Column(c).Padding(16).Disabled(disabled).Children(func() {
			nui.InputMenu(c.Key("choices"), th, &state, nui.InputMenuOptions{Label: "Query", Multiple: true, ReadOnly: readOnly, Open: &open, ExternalFilter: true, OnValuesChange: func() { changes++ }, OnSelect: func(string) { activations++ }}).Width(320)
		})
	}, 400, 420)
	bounded := func() {
		t.Helper()
		built := 0
		for _, text := range tt.Texts() {
			if strings.HasPrefix(text, "Remove Tag ") {
				built++
			}
		}
		if built == 0 || built > 16 {
			t.Fatalf("built %d tag removal controls for %d selections", built, state.SelectedValues.Len())
		}
		viewport, editor := bounds(t, tt, "Query selected options"), bounds(t, tt, "Query")
		if viewport.H <= 0 || viewport.H > 96*scale || editor.Y < viewport.Y+viewport.H || editor.H <= 0 {
			t.Fatalf("viewport/editor geometry: %v, %v at scale %g", viewport, editor, scale)
		}
	}
	bounded()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Remove Tag 00000") {
		t.Fatal("first tag is not a keyboard stop")
	}
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("Remove Tag 09999") || state.Query != "draft" || changes != 0 {
		t.Fatal("offscreen End lost tag focus or changed the draft/selection")
	}
	bounded()
	tt.Key(0, ui.KeyDelete)
	if !tt.Focused("Query") || state.Query != "draft" || state.SelectedValues.Len() != count-1 || changes != 1 || activations != 0 {
		t.Fatalf("removal lost editor/draft or notified incorrectly: query=%q size=%d changes=%d activations=%d", state.Query, state.SelectedValues.Len(), changes, activations)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Remove Tag 09998") {
		t.Fatal("reverse Tab did not reveal the last tag")
	}
	tt.Key(0, ui.KeyHome)
	if !tt.Focused("Remove Tag 00000") {
		t.Fatal("Home did not reveal the first tag")
	}
	readOnly = true
	tt.Frame()
	tt.Key(0, ui.KeyDelete)
	if changes != 1 {
		t.Fatal("read-only tag removal changed the selection")
	}
	readOnly, disabled = false, true
	tt.Frame()
	if err := tt.Click("Remove Tag 00000"); err != nil {
		t.Fatal(err)
	}
	if changes != 1 {
		t.Fatal("inherited disabling allowed removal")
	}
	disabled, scale = false, 2
	tt.Frame()
	bounded()
	state.SetOptions(nil)
	tt.Frame()
	if state.Query != "draft" || !tt.HasText("Tag 00000") || changes != 1 {
		t.Fatal("empty submission lost the draft or selected labels")
	}
	state.SelectedValues.Set([]string{ids[0]})
	tt.Frame()
	if viewport := bounds(t, tt, "Query selected options"); viewport.H >= 96*scale {
		t.Fatal("a short selection did not shrink its viewport")
	}
	state.SelectedValues.Clear()
	tt.Frame()
	if _, found := tt.Find("Query selected options"); found || state.Query != "draft" || changes != 1 {
		t.Fatal("external clear retained tags or changed the draft/notifications")
	}
}

func TestInputMenuTagFullLabelAndResubmission(t *testing.T) {
	label := strings.TrimSpace(strings.Repeat("A complete selected label with full wrapping. ", 12))
	state := nui.SearchState{Query: "uncommitted draft"}
	state.SelectedValues.Add("a")
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: label}})
	tt := ui.NewTester(func(c *ui.Context) {
		nui.InputMenu(c.Key("choices"), nui.App(c, nui.AppConfig{DisableAnimations: true}), &state, nui.InputMenuOptions{Label: "Query", Multiple: true}).Width(180)
	}, 240, 300)
	if !tt.HasText(label) || bounds(t, tt, label).H <= 16 {
		t.Fatal("long selected label was truncated instead of wrapping")
	}
	tt.Key(0, ui.KeyTab)
	viewport, removal := bounds(t, tt, "Query selected options"), bounds(t, tt, "Remove "+label)
	if !tt.Focused("Remove "+label) || removal.H <= 0 || removal.Y < viewport.Y || removal.Y+removal.H > viewport.Y+viewport.H {
		t.Fatalf("long-label removal control is inaccessible: viewport=%v removal=%v", viewport, removal)
	}
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Renamed"}})
	tt.Frame()
	if !tt.HasText("Renamed") || state.Query != "uncommitted draft" {
		t.Fatal("resubmission failed to refresh the label while keeping the draft")
	}
}

func TestSelectMenuCreateExcludedFromBulkSelection(t *testing.T) {
	for _, top := range []bool{false, true} {
		for _, key := range []struct {
			name string
			mods ui.Modifiers
			key  ui.Key
		}{{"Ctrl+A", ui.Ctrl, ui.KeyA}, {"Cmd+A", ui.Super, ui.KeyA}, {"Shift+End", ui.Shift, ui.KeyEnd}} {
			t.Run(key.name+map[bool]string{false: "/bottom", true: "/top"}[top], func(t *testing.T) {
				var values, notified []string
				s := nui.SelectMenuState{Open: true, Query: "Al"}
				changes, selects, creates := 0, 0, 0
				// A business ID resembling the internal action ID must remain selectable.
				items := []nui.ListboxItem{{ID: "\x00nui:create", Label: "Alpha"}, {ID: "b", Label: "Alpine"}, {ID: "c", Label: "Albatross", Disabled: true}}
				listSelection := chosenSelection(values)
				s.SetItems(items)
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					nui.SelectMenu(c, th, listSelection, &s, nui.SelectMenuOptions{
						Label: "Letters", Multiple: true, SelectionBehavior: nui.SelectionReplace, CreateAtTop: top, CreateWhenAlways: true,
						OnChange: func() { ids := listSelection.Values(); changes++; notified = slices.Clone(ids) },
						OnSelect: func(string) { selects++ }, OnCreate: func(string) { creates++ },
					}).Width(260)
				}, 400, 400)
				tt.Advance(time.Second)
				tt.Key(0, ui.KeyDown)
				if !tt.Focused("Letters options") {
					t.Fatal("the list did not receive focus")
				}
				tt.Key(0, ui.KeyHome)
				tt.Key(key.mods, key.key)
				want := []string{"\x00nui:create", "b"}
				if !slices.Equal(listSelection.Values(), want) || !slices.Equal(notified, want) || changes != 1 || selects != 0 || creates != 0 {
					t.Fatalf("bulk selection: values=%q notified=%q changes=%d selects=%d creates=%d", listSelection.Values(), notified, changes, selects, creates)
				}
				// The action remains reachable and activates once without changing selection.
				end := ui.KeyEnd
				if top {
					end = ui.KeyHome
				}
				tt.Key(0, end)
				for _, activate := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
					tt.Key(0, activate)
				}
				if creates != 2 || changes != 1 || selects != 0 || !slices.Equal(listSelection.Values(), want) || !s.Open || s.Query != "Al" {
					t.Fatalf("create activation: values=%q changes=%d selects=%d creates=%d open=%v query=%q", listSelection.Values(), changes, selects, creates, s.Open, s.Query)
				}
			})
		}
	}
}

func TestSelectMenuCreateKeepsBusinessBuilderSeparate(t *testing.T) {
	var values []string
	s := nui.SelectMenuState{Open: true, Query: "Al"}
	var unexpected []string
	created := ""
	listSelection := chosenSelection(values)
	s.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.SelectMenu(c, th, listSelection, &s, nui.SelectMenuOptions{
			Label: "Letters", CreateWhenAlways: true, OnCreate: func(query string) { created = query },
			Build: func(c *ui.Context, th nui.Theme, it nui.ListboxItem) {
				if it.ID != "a" {
					unexpected = append(unexpected, it.ID)
					return
				}
				ui.Text(c, "Custom Alpha")
			},
		}).Width(260)
	}, 400, 400)
	tt.Advance(time.Second)
	if len(unexpected) != 0 || !tt.HasText("Custom Alpha") {
		t.Fatalf("builder received %q; texts=%v", unexpected, tt.Texts())
	}
	click(t, tt, "Create “Al”")
	if created != "Al" || listSelection.Len() != 0 || !s.Open || s.Query != "Al" {
		t.Fatalf("create: query=%q created=%q values=%q open=%v", s.Query, created, listSelection.Values(), s.Open)
	}

	// Rebuild with only the action row, then restore the business row.
	s.Query = "New"
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if created != "New" || len(unexpected) != 0 || listSelection.Len() != 0 {
		t.Fatalf("unmatched create: created=%q builder IDs=%q values=%q", created, unexpected, listSelection.Values())
	}
	s.Query = "Al"
	tt.Frame()
	click(t, tt, "Custom Alpha")
	if !slices.Equal(listSelection.Values(), []string{"a"}) || s.Open {
		t.Fatalf("business row no longer selects: values=%q open=%v", listSelection.Values(), s.Open)
	}
}

func TestSelectMenuClearAndSearchSubmit(t *testing.T) {
	state := nui.SelectMenuState{}
	values := []string{"b"}
	reset, search, focusSearch, focusElsewhere := true, true, true, false
	changes, clears := 0, 0
	var outside ui.Handle
	listSelection := chosenSelection(values)
	state.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Children(func() {
			nui.Button(c.Key("outside"), th, "Outside target", nui.ButtonOptions{}).Bind(&outside)
			nui.SelectMenu(c.Key("menu"), th, listSelection, &state, nui.SelectMenuOptions{
				Label: "Menu", Clearable: true, ResetModelValueOnClear: nui.Set(reset), SearchInput: nui.Set(search), FocusSearch: nui.Set(focusSearch),
				ResetSearchTermOnBlur: nui.Set(false), FilterInput: &nui.InputOptions{Label: "Filter choices"},
				OnChange: func() { changes++ }, OnClear: func() { clears++ },
				OnSelect: func(string) {
					if focusElsewhere {
						outside.Focus(c)
					}
				},
			}).Width(300)
		})
	}, 450, 400)
	click(t, tt, "Menu")
	tt.Type("alp")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(listSelection.Values(), []string{"a"}) || changes != 1 || state.Open || state.Query != "" {
		t.Fatalf("search Enter: values=%v changes=%d open=%v query=%q", listSelection.Values(), changes, state.Open, state.Query)
	}
	reset = false
	state.Query = "draft"
	tt.Frame()
	click(t, tt, "Clear selection")
	if !slices.Equal(listSelection.Values(), []string{"a"}) || state.Query != "" || changes != 1 || clears != 1 || !tt.Focused("Menu") {
		t.Fatal("clear without model reset changed the value, kept the query, or lost focus")
	}
	reset = true
	tt.Frame()
	click(t, tt, "Clear selection")
	if listSelection.Len() != 0 || changes != 2 || clears != 2 || !tt.Focused("Menu") {
		t.Fatal("clear did not reset once and return trigger focus")
	}
	search, focusSearch = false, false
	state.Open, state.Query = true, "bet"
	tt.Frame()
	if tt.HasText("Alpha") || !tt.HasText("Beta") || !tt.Focused("Menu options") {
		t.Fatal("hidden search ignored its controlled query or initial list focus")
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(listSelection.Values(), []string{"b"}) || changes != 3 || state.Open {
		t.Fatal("searchless selection did not commit")
	}
	search, focusElsewhere = true, true
	state.Open = true
	tt.Frame()
	if !tt.Focused("Menu options") {
		t.Fatal("FocusSearch=false did not focus the list")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if state.Open || !tt.Focused("Outside target") || changes != 3 {
		t.Fatal("closing a reselected value discarded application focus or emitted a value change")
	}
}

func TestInputMenuTrailingStylesAndToggle(t *testing.T) {
	var state nui.SearchState
	var instance, callback nui.Optional[ui.Color]
	readOnly, disabled := false, false
	valid := false
	red, green, blue := ui.RGB(240, 0, 0), ui.RGB(0, 180, 0), ui.RGB(0, 0, 240)
	state.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode}).WithComponent(nui.ComponentInputMenu, nui.ComponentTheme{UI: nui.Styles{nui.Trailing: {Foreground: nui.Set(red)}}})
		ui.Column(c).Padding(20).Children(func() {
			nui.InputMenu(c, th, &state, nui.InputMenuOptions{
				Label: "Letters", Trailing: lucide.Search(), Clearable: true,
				ReadOnly: readOnly, Disabled: disabled,
				UI: nui.Styles{nui.Trailing: {Foreground: instance}},
				Style: func(root, editor, leading, trailing ui.Element) {
					valid = trailing.Valid()
					trailing.Label("Styled trailing")
					if callback.Set {
						trailing.TextColor(callback.Value)
					}
				},
			}).Width(260)
		})
	}, 400, 300)
	check := func(want ui.Color) {
		t.Helper()
		if !valid {
			t.Fatal("Style received an empty trailing element")
		}
		if countColor(tt.Image(), bounds(t, tt, "Styled trailing"), rgba(want)) == 0 {
			t.Fatalf("trailing icon does not use %v", want)
		}
	}
	check(red)
	instance = nui.Set(green)
	tt.Frame()
	check(green)
	callback = nui.Set(blue)
	tt.Frame()
	check(blue)
	click(t, tt, "Styled trailing")
	if !tt.HasText("Alpha") || !tt.Focused("Letters") {
		t.Fatal("styled trailing icon did not open the list and focus the editor")
	}
	click(t, tt, "Styled trailing")
	if tt.HasText("Alpha") {
		t.Fatal("styled trailing icon did not close the list")
	}
	tt.Type("Al")
	if _, shown := tt.Find("Styled trailing"); shown {
		t.Fatal("the trailing icon should give way to the clear button")
	}
	click(t, tt, "Clear Letters")
	if state.Query != "" {
		t.Fatalf("clear left query %q", state.Query)
	}
	check(blue)
	click(t, tt, "Styled trailing")
	if !tt.HasText("Alpha") || !tt.Focused("Letters") {
		t.Fatal("the trailing icon did not restore its behavior after clearing")
	}
	for _, mode := range []string{"readonly", "disabled"} {
		readOnly, disabled = mode == "readonly", mode == "disabled"
		tt.Frame()
		click(t, tt, "Styled trailing")
		if tt.HasText("Alpha") {
			t.Fatalf("%s trailing icon opened the list", mode)
		}
	}
}

func TestOverlayPanelOpacityOverrides(t *testing.T) {
	for _, kind := range []string{"popover", "menu", "tooltip", "modal"} {
		for _, source := range []string{"theme", "instance", "callback", "zero"} {
			t.Run(kind+"/"+source, func(t *testing.T) {
				open, off := true, false
				menu := nui.MenuState{Open: true}
				want := float32(.25)
				if source == "zero" {
					want = 0
				}
				menu.SetItems([]nui.MenuItem{{ID: "a", Label: "Action"}})
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{Mode: nui.LightMode, DisableAnimations: off})
					component := map[string]nui.Component{"popover": nui.ComponentPopover, "menu": nui.ComponentDropdownMenu, "tooltip": nui.ComponentTooltip, "modal": nui.ComponentModal}[kind]
					th = th.WithComponent(component, nui.ComponentTheme{UI: nui.Styles{nui.Panel: {Background: nui.Set(ui.RGB(255, 0, 0)), Opacity: nui.Set(float32(.25)), Radius: nui.Set(float32(0)), BorderWidth: nui.Set(float32(0)), Shadow: nui.Set(nui.ShadowTokens{})}}})
					d := nui.Decoration{Style: func(slot nui.Slot, e ui.Element) {
						if slot == nui.Panel {
							e.Label("Panel")
							if source == "callback" {
								e.Opacity(want)
							}
						}
					}}
					if source != "theme" {
						th = th.WithComponent(component, nui.ComponentTheme{UI: nui.Styles{nui.Panel: {Opacity: nui.Set(float32(.75))}}})
						d.UI = nui.Styles{nui.Panel: {Opacity: nui.Set(want)}}
						if source == "callback" {
							d.UI[nui.Panel] = nui.PartStyle{Opacity: nui.Set(float32(.5))}
						}
					}
					a := nui.Button(c, th, "Anchor", nui.ButtonOptions{}).Absolute().Left(50).Top(20)
					switch kind {
					case "popover":
						nui.Popover(c, th, a, &open, nui.PopoverOptions{Decoration: d, Width: nui.Set(float32(200))}, func(nui.Theme) { ui.Text(c, "Contents") })
					case "menu":
						nui.DropdownMenu(c, th, a, &menu, nui.MenuOptions{Decoration: d})
					case "tooltip":
						nui.Tooltip(c, th, a, "Contents", nui.TooltipOptions{Open: &open, Decoration: d})
					case "modal":
						nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Panel", Overlay: nui.Set(false), Decoration: d}, func(nui.Theme) { ui.Text(c, "Contents") })
					}
				}, 600, 400)
				pixel := func() uint8 {
					r := bounds(t, tt, "Panel")
					return tt.Image().RGBAAt(int(r.X+2), int(r.Y+r.H/2)).G
				}
				first := pixel()
				tt.Advance(50 * time.Millisecond)
				middle := pixel()
				tt.Advance(time.Second)
				last := pixel()
				expected := int(255 * (1 - want))
				if difference := int(last) - expected; difference < -2 || difference > 2 {
					t.Fatalf("final opacity %v: green=%d, want about %d", want, last, expected)
				}
				if source != "callback" && want > 0 && (first <= middle || middle <= last) {
					t.Fatalf("opacity override should still fade in: green=%d, %d, %d", first, middle, last)
				}
				open, menu.Open = false, false
				tt.Frame()
				if _, visible := tt.Find("Panel"); visible {
					t.Fatal("closed panel is still visible")
				}
				off = true
				open, menu.Open = true, true
				tt.Frame()
				if got := pixel(); got != last {
					t.Fatalf("disabled animations changed explicit opacity: %d -> %d", last, got)
				}
			})
		}
	}
}

func TestSelectionStateOrderAndRevisions(t *testing.T) {
	type key int
	var s nui.SelectionState[key]
	if s.Len() != 0 || s.Revision() != 0 || s.Has(0) || s.Clear() || s.Set(nil) {
		t.Fatal("zero selection is not an unchanged empty set")
	}
	if !s.Set([]key{2, 0, 2, 1, 0}) || !slices.Equal(s.Values(), []key{2, 0, 1}) || s.Revision() != 1 {
		t.Fatal("ordered deduplication lost a typed zero or its first position")
	}
	if s.Add(0) || s.Remove(4) || s.Set([]key{2, 0, 1, 2}) || s.Revision() != 1 {
		t.Fatal("no-op mutation advanced the revision")
	}
	if !s.Remove(0) || !s.Add(0) || !slices.Equal(s.Values(), []key{2, 1, 0}) || s.Revision() != 3 {
		t.Fatal("remove/add did not preserve ordered membership")
	}
	if !s.Set([]key{0, 1, 2}) || s.Revision() != 4 {
		t.Fatal("ordered replacement was not a change")
	}
	if !s.Clear() || s.Clear() || s.Revision() != 5 || s.Len() != 0 {
		t.Fatal("clear revision or contents")
	}
	var strings nui.SelectionState[string]
	if !strings.Add("") || !strings.Has("") {
		t.Fatal("selection state reserved a valid typed zero")
	}
}

func TestSelectionStateOwnsSnapshots(t *testing.T) {
	values := []string{"a", "b"}
	var s nui.SelectionState[string]
	s.Set(values)
	values[0] = "source changed"
	snapshot := s.Values()
	snapshot[1] = "snapshot changed"
	if !slices.Equal(s.Values(), []string{"a", "b"}) || s.Has("source changed") || s.Has("snapshot changed") {
		t.Fatal("a writable alias escaped selection ownership")
	}
	s.Remove("a")
	if snapshot[0] != "a" {
		t.Fatal("a later mutation rewrote an earlier snapshot")
	}
}

func TestSelectionStateRejectsNonreflexiveKeysAtomically(t *testing.T) {
	var s nui.SelectionState[float64]
	s.Set([]float64{1, 2})
	for _, mutate := range []func(){
		func() { s.Set([]float64{3, math.NaN(), 4}) },
		func() { s.Add(math.NaN()) },
		func() { s.Remove(math.NaN()) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("non-reflexive key was accepted")
				}
			}()
			mutate()
		}()
		if !slices.Equal(s.Values(), []float64{1, 2}) || s.Revision() != 1 {
			t.Fatal("invalid mutation damaged the previous snapshot")
		}
	}
}
