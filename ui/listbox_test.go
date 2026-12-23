package nui_test

import (
	"bytes"
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// lit reports whether the row label is highlighted: the row assistive
// technology has the focus on, the listbox's list or search field having
// the keyboard's.
func lit(tt *ui.Tester, label string) bool {
	a, ok := tt.AccessNamed(label)
	return ok && a.Focused
}

func chosen(set *ui.Set[string]) []string {
	keys := set.PeekKeys()
	slices.Sort(keys)
	return keys
}

func checkListboxRing(t *testing.T, tt *ui.Tester, root ui.Element) {
	t.Helper()
	r := root.Bounds()
	// The native outline can blend with the inset border. Both retain the green accent.
	if got := pixel(tt, ui.Point{X: r.X + r.W/2, Y: r.Y + r.H - .5}); int(got.G)-int(got.R) < 20 || int(got.G)-int(got.B) < 20 {
		t.Fatalf("keyboard focus did not update list border: %v", got)
	}
}

func TestListboxFocusRingFollowsFirstFocusAndReplacement(t *testing.T) {
	filter, horizontal := ui.NewSignal(false), ui.NewSignal(false)
	var root ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Style(s.Padding(12), s.Align(s.Start)).Children(func() {
			root = nui.Listbox(th, ui.NewSignal(""), []nui.ListboxItem{{ID: "a", Label: "Alpha"}}, func() nui.ListboxOptions {
				o := nui.ListboxOptions{Label: "Choices", Filter: filter.Get()}
				if horizontal.Get() {
					o.Orientation = nui.Set(nui.Horizontal)
				}
				return o
			}).Style(s.Width(260))
		})
	}, 340, 320)
	defer clean(t, tt)
	check := func(name string) {
		t.Helper()
		if !tt.Focused(name) {
			t.Fatalf("expected keyboard focus on %q", name)
		}
		checkListboxRing(t, tt, root)
	}
	tt.Key(0, ui.KeyTab)
	check("Choices")
	filter.Set(true)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyTab)
	check("Search Choices")
	filter.Set(false)
	horizontal.Set(true)
	tt.Frame()
	check("Choices")

	// Hiding the filter again must transfer focus to the current viewport.
	filter.Set(true)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyTab)
	check("Search Choices")
	filter.Set(false)
	tt.Frame()
	check("Choices")
}

func TestListboxRevealsExternalSelectionAcrossOrientationChanges(t *testing.T) {
	items := make([]nui.ListboxItem, 100)
	for i := range items {
		items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Option %02d", i)}
	}
	horizontal, value := ui.NewSignal(false), ui.NewSignal("")
	changes := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Listbox(th, value, items, func() nui.ListboxOptions {
			o := nui.ListboxOptions{Label: "Choices", OnChange: func() { changes++ }}
			if horizontal.Get() {
				o.Orientation = nui.Set(nui.Horizontal)
			}
			return o
		}).Style(s.Width(300))
	}, 360, 300)
	tt.Key(0, ui.KeyTab)
	value.Set("97")
	tt.Frame()
	for _, h := range []bool{false, true, false} {
		horizontal.Set(h)
		tt.Advance(50 * time.Millisecond)
		r := fullyVisibleBounds(t, tt, ui.RoleListItem, "Option 97")
		if !tt.Focused("Choices") || !bounds(t, tt, "Choices").Contains(r.Center()) || changes != 0 {
			t.Errorf("horizontal=%v: selection out of view or focus lost, row=%+v changes=%d, texts=%v", h, r, changes, tt.Texts())
		}
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "98" || changes != 1 {
		t.Fatalf("keyboard selection=%q changes=%d", value.Peek(), changes)
	}
	clean(t, tt)
}

func TestListboxSubmittedEdits(t *testing.T) {
	items := ui.NewSignalFunc([]nui.ListboxItem{{ID: "a", Label: "Alpha", Group: "First"}, {ID: "b", Label: "Beta", Group: "Second"}}, slices.Equal)
	selected := ui.NewSet("b")
	shown := ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Show(shown.Get, func() {
			nui.ListboxMultiple(th, selected, items, nui.ListboxOptions{Label: "Choices"}).Style(s.Width(320))
		})
	}, 400, 300)
	tt.Key(0, ui.KeyTab)
	if !lit(tt, "Beta") {
		t.Fatal("the highlight did not start on the chosen item")
	}
	click(t, tt, "Alpha")
	next := slices.Clone(items.Peek())
	next[0].Label, next[0].Group, next[0].Disabled = "Renamed", "New group", true
	items.Set(next)
	selected.Replace("b")
	tt.Frame()
	if tt.HasText("Alpha") || tt.HasText("First") || !tt.HasText("Renamed") || !tt.HasText("New group") || !lit(tt, "Beta") {
		t.Fatalf("an edited item showed stale: %v", tt.Texts())
	}
	click(t, tt, "Beta")
	if selected.PeekLen() != 0 {
		t.Fatal("the app's selection was not the one the next click toggled")
	}
	shown.Set(false)
	tt.Frame()
	next = slices.Clone(items.Peek())
	next[0], next[1] = next[1], next[0]
	items.Set(next)
	shown.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(chosen(selected), []string{"b"}) {
		t.Fatalf("reordered and made again, Home and Enter chose %v", chosen(selected))
	}
	items.Set(items.Peek()[:1])
	tt.Frame()
	if tt.HasText("Renamed") {
		t.Fatal("a removed item stayed")
	}
	clean(t, tt)
}

func TestListboxMultipleFollowsAppAfterAddingAnotherChoice(t *testing.T) {
	selected := ui.NewSet("a")
	tt := tester(t, func() {
		nui.ListboxMultiple(nui.App(nui.DefaultApp()), selected, []nui.ListboxItem{
			{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"},
		}, nui.ListboxOptions{Label: "Choices"})
	}, 320, 280)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected.PeekLen() != 2 || !lit(tt, "Beta") {
		t.Fatal("adding a choice moved the keyboard highlight")
	}
	selected.Replace("c")
	tt.Frame()
	if !lit(tt, "Gamma") {
		t.Fatal("the next app selection did not move the highlight")
	}
	clean(t, tt)
}

// Scenario "Rows appended", for a Listbox: the rows shown stay as they
// are, with the selection and the focus.
func TestListboxRowsAppended(t *testing.T) {
	make20 := func(from int) []nui.ListboxItem {
		out := make([]nui.ListboxItem, 20)
		for i := range out {
			out[i] = nui.ListboxItem{ID: fmt.Sprint(from + i), Label: fmt.Sprintf("Item %02d", from+i)}
		}
		return out
	}
	first := make20(0)
	first[1].ID = "b"
	items := ui.NewSignalFunc(first, slices.Equal)
	value := ui.NewSignal("b")
	tt := tester(t, func() {
		nui.Listbox(nui.App(nui.AppConfig{}), value, items, nui.ListboxOptions{Label: "Items"}).Style(s.Width(300))
	}, 400, 300)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Items") || !lit(tt, "Item 01") {
		t.Fatal("the list did not take the focus with row b highlighted")
	}
	if n := made(tt, func() { items.Set(append(slices.Clone(items.Peek()), make20(20)...)) }); n != 0 {
		t.Errorf("appending rows below the view made %d nodes", n)
	}
	if value.Peek() != "b" || !tt.Focused("Items") || !lit(tt, "Item 01") {
		t.Fatal("appending lost the selection, the focus or the highlight")
	}
	clean(t, tt)
}

func TestListboxLargeHorizontalViewport(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			all := make([]nui.ListboxItem, 10000)
			for i := range all {
				all[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Choice %05d", i), Group: fmt.Sprintf("Group %d", i/100)}
			}
			items := ui.NewSignalFunc(all, slices.Equal)
			selected := ui.NewSet[string]()
			tt := tester(t, func() {
				nui.ListboxMultiple(nui.App(nui.AppConfig{}), selected, items, nui.ListboxOptions{
					Label: "Choices", Orientation: nui.Set(nui.Horizontal), ItemWidth: 120,
				}).Style(s.Width(400))
			}, 500, 200)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Key(0, ui.KeyTab)
			n := made(tt, func() {
				tt.Key(0, ui.KeyEnd)
				tt.Key(0, ui.KeyEnter)
			})
			if n > 200 || !slices.Equal(chosen(selected), []string{"9999"}) {
				t.Fatalf("End and Enter made %d nodes and chose %v", n, chosen(selected))
			}
			r := bounds(t, tt, "Choice 09999")
			if r.X < 0 || r.X+r.W > 501 {
				t.Fatalf("the highlighted row is out of view: %+v", r)
			}
			tt.Key(0, ui.KeyHome)
			tt.Frame()
			list := bounds(t, tt, "Choices")
			delta := float32(2400)
			if rtl {
				delta = -delta
			}
			tt.Scroll(ui.Point{X: list.X + list.W/2, Y: list.Y + list.H/2}, delta, 0)
			tt.Frame()
			if tt.HasText("Choice 00000") {
				t.Fatalf("the wheel did not replace the rows in view: %v", tt.Texts())
			}
			items.Set(all[:3])
			tt.Frame()
			if !tt.HasText("Choice 00000") {
				t.Fatal("shrinking the items left the view empty")
			}
			clean(t, tt)
		})
	}
}

func TestHorizontalListboxResizeAtEnd(t *testing.T) {
	items := make([]nui.ListboxItem, 100)
	for i := range items {
		items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %02d", i)}
	}
	width := ui.NewSignal(float32(240))
	tt := tester(t, func() {
		nui.Listbox(nui.App(nui.AppConfig{}), ui.NewSignal(""), items, nui.ListboxOptions{Label: "Choices", Orientation: nui.Set(nui.Horizontal), ItemWidth: 120}).
			Style(s.Width(width))
	}, 1200, 200)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	width.Set(1080)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Item 91") || !tt.HasText("Item 99") {
		t.Fatalf("the view widened at the end has gaps: %v", tt.Texts())
	}
	clean(t, tt)
}

// The keys skip disabled options, Space and Enter toggle in a
// ListboxMultiple, and a removed item is no longer highlighted.
func TestListboxMultipleKeysSkipDisabled(t *testing.T) {
	items := ui.NewSignalFunc([]nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Blocked", Disabled: true}, {ID: "c", Label: "Charlie"}}, slices.Equal)
	selected := ui.NewSet[string]()
	tt := tester(t, func() {
		nui.ListboxMultiple(nui.App(nui.AppConfig{}), selected, items, nui.ListboxOptions{Label: "Options"})
	}, 400, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !selected.PeekHas("c") {
		t.Fatalf("Down did not skip the disabled option: %v", chosen(selected))
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeySpace)
	if selected.PeekLen() != 2 {
		t.Fatal("Space did not add the option")
	}
	items.Set(items.Peek()[1:])
	tt.Frame()
	if lit(tt, "Alpha") || !lit(tt, "Charlie") {
		t.Fatal("the highlight stayed on a removed item")
	}
	clean(t, tt)
}

func TestLargeListboxKeyboardVirtualization(t *testing.T) {
	for _, count := range []int{100, 10000, 100000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			items := make([]nui.ListboxItem, count)
			for i := range items {
				items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Choice %06d", i)}
			}
			value := ui.NewSignal("")
			tt := tester(t, func() {
				nui.Listbox(nui.App(nui.AppConfig{}), value, items, nui.ListboxOptions{Label: "Large choices"})
			}, 400, 300)
			tt.Key(0, ui.KeyTab)
			n := made(tt, func() {
				tt.Key(0, ui.KeyEnd)
				tt.Key(0, ui.KeyEnter)
			})
			if value.Peek() != fmt.Sprint(count-1) {
				t.Fatalf("End and Enter chose %q", value.Peek())
			}
			fullyVisibleBounds(t, tt, ui.RoleListItem, items[count-1].Label)
			if n > 200 {
				t.Fatalf("going to the end made %d nodes", n)
			}
			clean(t, tt)
		})
	}
}

func TestListboxRowsAndEmptyState(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			nui.Listbox(th, ui.NewSignal(""), []nui.ListboxItem{{ID: "a", Label: "Alpha"}}, nui.ListboxOptions{Label: "Letters", Height: 120}).Style(s.Width(240))
			nui.Listbox(th, ui.NewSignal(""), []nui.ListboxItem(nil), nui.ListboxOptions{Label: "Nothing", EmptyText: "Nothing here", Height: 120}).Style(s.Width(240))
		})
	}, 400, 400)
	if h := bounds(t, tt, "Alpha").H; h != 32 {
		t.Fatalf("a row is %v DIPs tall, want Nuxt's 32", h)
	}
	text, root := bounds(t, tt, "Nothing here"), bounds(t, tt, "Nothing")
	if d := (text.X + text.W/2) - (root.X + root.W/2); d < -1 || d > 1 {
		t.Fatalf("the empty state %v is not centred in %v", text, root)
	}
	clean(t, tt)
}

// Nuxt shows a chosen row by its check: MyGo's accent fill for a selected
// row does not show, and the highlighted row keeps its elevated surface.
func TestSelectedOptionRowsHaveNoAccentSurface(t *testing.T) {
	members := []nui.ListboxItem{{ID: "lin", Label: "Lin Chen", Group: "Design"}, {ID: "ada", Label: "Ada Lovelace", Group: "Engineering"}, {ID: "grace", Label: "Grace Hopper", Group: "Engineering"}, {ID: "guest", Label: "Guest account", Group: "External", Disabled: true}}
	selected := ui.NewSet[string]()
	tt := tester(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			nui.ListboxMultiple(nui.App(nui.AppConfig{Mode: nui.LightMode}), selected, members, nui.ListboxOptions{Label: "Members list", Height: 230}).Style(s.Width(300))
		})
	}, 400, 320)
	surface := func(label string) ui.Point {
		r := bounds(t, tt, label)
		return ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
	}
	click(t, tt, "Lin Chen")
	click(t, tt, "Grace Hopper")
	ada := bounds(t, tt, "Ada Lovelace")
	tt.MoveTo(ui.Point{X: ada.X + ada.W/2, Y: ada.Y + ada.H/2})
	tt.Advance(time.Second)
	if !slices.Equal(chosen(selected), []string{"grace", "lin"}) {
		t.Fatalf("chosen %v", chosen(selected))
	}
	accent := rgba(nui.Light().Primary)
	for _, label := range []string{"Lin Chen", "Grace Hopper"} {
		if c := pixel(tt, surface(label)); near(c, accent, 24) || c != rgba(nui.Light().Background) {
			t.Errorf("the chosen, unhighlighted %s row shows %v", label, c)
		}
	}
	if c := pixel(tt, surface("Ada Lovelace")); c == rgba(nui.Light().Background) || near(c, accent, 24) {
		t.Errorf("the hovered row lost its elevated/50 highlight: %v", c)
	}
	clean(t, tt)
}

func TestParityListboxSingleToggle(t *testing.T) {
	value := ui.NewSignal("a")
	tt := tester(t, func() {
		nui.Listbox(nui.App(nui.AppConfig{}), value, []nui.ListboxItem{{ID: "a", Label: "Alpha"}}, nui.ListboxOptions{Label: "Choices", SelectionBehavior: nui.SelectionToggle})
	}, 500, 300)
	click(t, tt, "Alpha")
	if value.Peek() != "" {
		t.Fatalf("clicking the chosen item of a toggling Listbox kept %q", value.Peek())
	}
	clean(t, tt)
}

func TestPropsHorizontalListboxAndLoop(t *testing.T) {
	selected := ui.NewSet[string]()
	tt := tester(t, func() {
		nui.ListboxMultiple(nui.App(nui.AppConfig{}), selected, []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "x", Label: "Disabled", Disabled: true}, {ID: "b", Label: "Beta"}},
			nui.ListboxOptions{Label: "Choices", Orientation: nui.Set(nui.Horizontal), ItemWidth: 120, Loop: true, HighlightOnHover: nui.Set(false), SelectionBehavior: nui.SelectionReplace}).Style(s.Width(400))
	}, 500, 200)
	click(t, tt, "Alpha")
	tt.Key(0, ui.KeyRight)
	if !lit(tt, "Beta") || !slices.Equal(chosen(selected), []string{"a"}) {
		t.Fatalf("Right did not move to Beta, or it chose: %v", chosen(selected))
	}
	tt.Key(0, ui.KeyRight)
	if !lit(tt, "Alpha") {
		t.Fatal("Right at the end did not loop")
	}
	r := bounds(t, tt, "Beta")
	tt.MoveTo(ui.Point{X: r.X + 5, Y: r.Y + 5})
	tt.Frame()
	if !lit(tt, "Alpha") {
		t.Fatal("the pointer highlighted with HighlightOnHover false")
	}
	tt.Key(ui.Shift, ui.KeyEnd)
	if !slices.Equal(chosen(selected), []string{"a", "b"}) {
		t.Fatalf("Shift+End chose %v; the range must skip the disabled", chosen(selected))
	}
	tt.Key(0, ui.KeySpace)
	if !slices.Equal(chosen(selected), []string{"b"}) {
		t.Fatal("Space did not make the item the only one chosen")
	}
	clean(t, tt)
}

func TestListboxFilterAndItemOptions(t *testing.T) {
	value := ui.NewSignal("tea")
	changes, queries, selections, attempts, highlights := 0, 0, 0, 0, 0
	prevent := true
	filter, loading, disabled := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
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
	query := ui.NewSignal("")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Column().Disabled(disabled.Get).Children(func() {
			nui.Listbox(th, value, items, func() nui.ListboxOptions {
				return nui.ListboxOptions{
					Label: "Choices", Filter: filter.Get(), Loading: loading.Get(), Color: nui.Neutral, Highlight: true, SearchTerm: query,
					OnChange: func() { changes++ }, OnSelect: func(string) { selections++ },
					OnSearchTermChange: func(string) { queries++ },
					OnHighlight:        func(string) { highlights++ },
				}
			}).Style(s.Width(340))
		})
	}, 400, 300)
	click(t, tt, "Search Choices")
	if !lit(tt, "Tea") {
		t.Fatal("the chosen item was not highlighted at first")
	}
	tt.Type("cafe")
	if query.Peek() != "cafe" || !lit(tt, "Café") || queries != 1 || tt.HasText("Tea") {
		t.Fatalf("filter or ranking: query=%q queries=%d texts=%v", query.Peek(), queries, tt.Texts())
	}
	if highlights != 1 {
		t.Fatalf("typing the query told OnHighlight %d times, want once", highlights)
	}
	tt.Key(0, ui.KeyDown)
	if !lit(tt, "Cafeteria") || !tt.Focused("Search Choices") {
		t.Fatal("Down in the search field lost its focus or the ranking")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "tea" || changes != 0 || selections != 0 || attempts != 1 {
		t.Fatalf("a prevented choice: value=%q changes=%d selections=%d attempts=%d", value.Peek(), changes, selections, attempts)
	}
	prevent = false
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "exact" || changes != 1 || selections != 1 || attempts != 2 {
		t.Fatalf("Enter in the search field: value=%q changes=%d selections=%d attempts=%d", value.Peek(), changes, selections, attempts)
	}
	loading.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if tt.HasText("Cafeteria") || changes != 1 || attempts != 2 {
		t.Fatal("a loading list showed or chose its rows")
	}
	loading.Set(false)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	filter.Set(false)
	tt.Frame()
	if !tt.Focused("Choices") {
		t.Fatal("hiding the search field did not give the list its focus")
	}
	tt.Key(0, ui.KeyHome)
	if !lit(tt, "Cafeteria") {
		t.Fatal("Home did not skip the heading")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if changes != 1 || selections != 1 {
		t.Fatal("a list disabled by its parent changed the selection")
	}
	clean(t, tt)
}

// Colour transitions on highlight: the row the pointer highlights fades
// to its surface at Full and Reduced, and changes at once at Off.
func TestListboxHighlightFadesItsColors(t *testing.T) {
	items := []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}
	for _, level := range []string{"full", "reduced", "off"} {
		t.Run(level, func(t *testing.T) {
			a := nui.DefaultApp()
			a.Mode, a.DisableAnimations = nui.LightMode, level == "off"
			tt := tester(t, func() {
				nui.Listbox(nui.App(a), ui.NewSignal(""), items, nui.ListboxOptions{Label: "List"}).Style(s.Width(240))
			}, 400, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: level == "reduced"}})
			r := bounds(t, tt, "Beta")
			p := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
			idle := pixel(tt, p)
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Frame()
			lit := nui.Light().Elevated.Alpha(.5)
			if level == "off" {
				if pixel(tt, p) == idle {
					t.Fatal("at Off the highlight did not show in the next frame")
				}
				clean(t, tt)
				return
			}
			// The surface moves a few levels only, elevated/50 over the
			// background, and eases out: sample it early.
			tt.Advance(20 * time.Millisecond)
			mid := pixel(tt, p)
			tt.Advance(time.Second)
			end := pixel(tt, p)
			if mid == idle || mid == end || !between(mid, nui.Light().Background, lit) {
				t.Fatalf("at 20 ms the row was %v, between %v and %v", mid, idle, end)
			}
			clean(t, tt)
		})
	}
}

func TestListboxEmptyTextFollowsTheLocale(t *testing.T) {
	tt := tester(t, func() {
		nui.Listbox(nui.App(nui.AppConfig{}), ui.NewSignal(""), []nui.ListboxItem(nil), nui.ListboxOptions{Label: "Empty"})
	}, 300, 300)
	if !tt.HasText("No data") {
		t.Fatalf("empty Listbox: %v", tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("没有数据") {
		t.Fatalf("zh-Hans empty Listbox: %v", tt.Texts())
	}
	clean(t, tt)
}

// Scenario "Rebuilding an empty list is silent": an open Listbox showing
// "no match" says nothing as its options and the theme change, while the
// query and the items do not.
func TestListboxEmptyStatusIsSilent(t *testing.T) {
	color := ui.NewSignal(nui.Primary)
	dark := ui.NewSignal(false)
	query := ui.NewSignal("zzz")
	tt := tester(t, func() {
		th := nui.App(func() nui.AppConfig {
			if dark.Get() {
				return nui.AppConfig{Mode: nui.DarkMode}
			}
			return nui.AppConfig{Mode: nui.LightMode}
		})
		nui.Listbox(th, ui.NewSignal(""), []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, func() nui.ListboxOptions {
			return nui.ListboxOptions{Label: "Options", Filter: true, SearchTerm: query, Color: color.Get()}
		})
	}, 500, 400)
	tt.UseScreenReader()
	tt.Frame()
	if a, ok := tt.AccessNamed("No matching data"); !ok || a.Role != ui.RoleStatus {
		t.Fatalf("no status says no match: %v", tt.Texts())
	}
	tt.Announcements()
	for _, c := range []nui.Color{nui.Error, nui.Success, nui.Neutral, nui.Primary} {
		color.Set(c)
		dark.Set(!dark.Peek())
		tt.Frame()
	}
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatalf("changes beside the query and the items read %q", got)
	}
	clean(t, tt)
}

// Each Listbox keeps its own query and highlight.
func TestListboxInstancesKeepTheirOwnSearch(t *testing.T) {
	items := []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Row().Children(func() {
			nui.Listbox(th, ui.NewSignal(""), items, nui.ListboxOptions{Label: "First", Filter: true}).Style(s.Width(200))
			nui.Listbox(th, ui.NewSignal(""), items, nui.ListboxOptions{Label: "Second", Filter: true}).Style(s.Width(200))
		})
	}, 500, 300)
	click(t, tt, "Search First")
	tt.Type("bet")
	n := 0
	for _, text := range tt.Texts() {
		if text == "Alpha" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("Alpha shows %d times; the second listbox must keep it: %v", n, tt.Texts())
	}
	clean(t, tt)
}

func TestDIPListboxSeparators(t *testing.T) {
	ink := s.RGB(255, 0, 255)
	for _, dark := range []bool{false, true} {
		tk := nui.Light()
		if dark {
			tk = nui.Dark()
		}
		tk.Motion.Reduce = true
		items := []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "line1", Kind: nui.ListboxSeparator}, {ID: "b", Label: "Beta", Description: "Details"}, {ID: "line2", Kind: nui.ListboxSeparator}, {ID: "c", Label: "Gamma"}}
		tt := tester(t, func() {
			nui.Listbox(nui.Fixed(tk), ui.NewSignal(""), items, nui.ListboxOptions{Label: "Choices", Slots: nui.Slots{nui.SeparatorSlot: s.Background(ink)}}).
				Style(s.Position(s.Absolute), s.Top(10.3), s.Left(10.3), s.Width(300))
		}, 420, 360)
		dipScales(t, tt, func(t *testing.T, scale, zoom float32) {
			r := bounds(t, tt, "Choices")
			runs := dipRuns(tt.Image(), ui.Rect{X: r.X + r.W/2, Y: r.Y, W: 0, H: r.H}, scale, true, func(c color.RGBA) bool { return c == rgba(ink) })
			if len(runs) != 2 || runs[0] != 1 || runs[1] != 1 {
				t.Fatalf("dark=%v scale %g zoom %g: separators %v, want two single pixels", dark, scale, zoom, runs)
			}
		})
		clean(t, tt)
	}
}

// An unchanged frame of a listbox of 100,000 chosen items allocates
// nothing per item.
func TestListboxSteadyFrameAllocations(t *testing.T) {
	items := make([]nui.ListboxItem, 100000)
	chosen := ui.NewSet[string]()
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = fmt.Sprint(i)
		items[i] = nui.ListboxItem{ID: ids[i], Label: "Choice"}
	}
	chosen.Replace(ids...)
	tt := tester(t, func() {
		nui.ListboxMultiple(nui.App(nui.AppConfig{}), chosen, items, nui.ListboxOptions{Label: "Choices", Height: 320}).Style(s.Width(640))
	}, 700, 400)
	tt.MoveTo(ui.Point{X: 690, Y: 390})
	tt.Frame()
	if allocations := testing.AllocsPerRun(5, tt.Frame); allocations > 256 {
		t.Fatalf("unchanged data allocated per item: %.0f allocations/frame", allocations)
	}
	clean(t, tt)
}

// A horizontal listbox in a hidden panel waits without painting, and
// shown it lays out the rows its own width holds, not the window's.
func TestHiddenHorizontalListboxWaitsAndShowsRows(t *testing.T) {
	items := make([]nui.ListboxItem, 50)
	for i := range items {
		items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %02d", i)}
	}
	hidden := ui.NewSignal(true)
	tt := tester(t, func() {
		ui.Box().Hidden(hidden.Get).Children(func() {
			nui.Listbox(nui.App(nui.AppConfig{}), ui.NewSignal(""), items, nui.ListboxOptions{Label: "Choices", Orientation: nui.Set(nui.Horizontal), ItemWidth: 120}).Style(s.Width(360))
		})
	}, 1200, 300)
	frames := tt.Stats().Frames
	tt.Advance(2 * time.Second)
	if n := tt.Stats().Frames - frames; n > 2 {
		t.Fatalf("a horizontal listbox in a hidden panel painted %d frames in 2s", n)
	}
	hidden.Set(false)
	tt.Advance(300 * time.Millisecond)
	// The 360 DIP viewport shows three 120 DIP rows; the window's 1200 DIPs
	// would lay out ten and more.
	if !tt.HasText("Item 00") || !tt.HasText("Item 02") || tt.HasText("Item 08") {
		t.Fatalf("shown listbox did not measure its viewport: %v", tt.Texts())
	}
	frames = tt.Stats().Frames
	tt.Advance(2 * time.Second)
	if n := tt.Stats().Frames - frames; n > 2 {
		t.Fatalf("a shown horizontal listbox painted %d frames in 2s", n)
	}
	clean(t, tt)
}

func BenchmarkListboxFrames(b *testing.B) {
	for _, horizontal := range []bool{false, true} {
		for _, count := range []int{100, 10000, 100000} {
			b.Run(fmt.Sprintf("horizontal=%v/%d", horizontal, count), func(b *testing.B) {
				items := make([]nui.ListboxItem, count)
				for i := range items {
					items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %06d", i)}
				}
				o := nui.ListboxOptions{Label: "Choices", Height: 320}
				if horizontal {
					o.Orientation = nui.Set(nui.Horizontal)
				}
				tt := ui.NewTester(func() {
					nui.Listbox(nui.App(nui.AppConfig{DisableAnimations: true}), ui.NewSignal(""), items, o).Style(s.Width(640))
				}, 700, 400)
				defer tt.Close()
				tt.MoveTo(ui.Point{X: 690, Y: 390})
				tt.Frame()
				made := tt.Stats().Made
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					tt.Frame()
				}
				if tt.Stats().Made != made {
					b.Fatal("a settled frame made elements")
				}
			})
		}
	}
}

// SearchTerm lends the query: the app's writes filter the rows without
// OnSearchTermChange, the user's typing reaches the app's signal, and a
// listbox lent another signal follows that one.
func TestListboxFollowsTheLentSearchTerm(t *testing.T) {
	items := []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "g", Label: "Gamma"}}
	first, second := ui.NewSignal(""), ui.NewSignal("gam")
	lent := ui.NewSignal(first)
	queries := 0
	tt := tester(t, func() {
		nui.Listbox(nui.App(nui.AppConfig{DisableAnimations: true}), ui.NewSignal(""), items, func() nui.ListboxOptions {
			return nui.ListboxOptions{Label: "Choices", Filter: true, FilterInput: &nui.InputOptions{Label: "Search"}, SearchTerm: lent.Get(),
				OnSearchTermChange: func(string) { queries++ }}
		}).Style(s.Width(300))
	}, 400, 400)
	first.Set("alp")
	tt.Frame()
	if !tt.HasText("Alpha") || tt.HasText("Beta") || queries != 0 {
		t.Fatalf("the app's query: %v, %d query callbacks", tt.Texts(), queries)
	}
	click(t, tt, "Search")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("be")
	if first.Peek() != "be" || !tt.HasText("Beta") || tt.HasText("Alpha") || queries != 1 {
		t.Fatalf("typing reached %q: %v, %d query callbacks", first.Peek(), tt.Texts(), queries)
	}
	lent.Set(second)
	tt.Frame()
	if !tt.HasText("Gamma") || tt.HasText("Beta") || first.Peek() != "be" {
		t.Fatalf("lent another signal: %v", tt.Texts())
	}
	clean(t, tt)
}

func TestListboxRowBuilderAndCheckFollowOptions(t *testing.T) {
	value, custom, icon := ui.NewSignal("a"), ui.NewSignal(false), ui.NewSignal(lucide.Check())
	calls := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Listbox(th, value, []nui.ListboxItem{{ID: "a", Label: "Choice"}}, func() nui.ListboxOptions {
			o := nui.ListboxOptions{Label: "Choices", SelectedIcon: icon.Get()}
			if custom.Get() {
				o.Build = func(it nui.ListboxItem) { calls++; ui.Text("Custom " + it.Label) }
			}
			return o
		}).Style(s.Width(275))
	}, 340, 300)
	tt.Key(0, ui.KeyTab)
	custom.Set(true)
	tt.Frame()
	if !tt.HasText("Custom Choice") || calls != 1 || !tt.Focused("Choices") {
		t.Fatal("builder not mounted in focused list")
	}
	before := bytes.Clone(tt.Image().Pix)
	icon.Set(lucide.X())
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) || calls != 1 || !tt.Focused("Choices") {
		t.Fatal("changing check mark did not update just the icon")
	}
	custom.Set(false)
	tt.Frame()
	if tt.HasText("Custom Choice") || !tt.HasText("Choice") {
		t.Fatal("default label not restored")
	}
	clean(t, tt)
}

func TestListboxFilterDisablingTransfersKeyboardFocus(t *testing.T) {
	disabled := ui.NewSignal(false)
	var root ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		root = nui.Listbox(th, ui.NewSignal(""), []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, func() nui.ListboxOptions {
			return nui.ListboxOptions{Label: "Choices", Filter: true, FilterInput: &nui.InputOptions{Label: "Search", Disabled: disabled.Get()}}
		})
		nui.Button(th, "Outside", nui.ButtonOptions{})
	}, 480, 340)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Search") {
		t.Fatal("filter did not get focus")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Choices") || !lit(tt, "Beta") {
		t.Fatal("list did not take over navigation")
	}
	checkListboxRing(t, tt, root)
	disabled.Set(false)
	tt.Frame()
	click(t, tt, "Outside")
	disabled.Set(true)
	tt.Frame()
	if !tt.Focused("Outside") {
		t.Fatal("stole focus while disabling filter")
	}
	clean(t, tt)
}

func TestListboxLocalRTLNavigation(t *testing.T) {
	value := ui.NewSignal("")
	tt := tester(t, func() {
		ui.Column().Direction(ui.RightToLeft).Children(func() {
			nui.Listbox(nui.Fixed(nui.Light()), value, []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, nui.ListboxOptions{Label: "Choices", Orientation: nui.Set(nui.Horizontal)}).Style(s.Width(460))
		})
	}, 540, 240)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "b" {
		t.Fatalf("RTL left chose %q", value.Peek())
	}
	clean(t, tt)
}
