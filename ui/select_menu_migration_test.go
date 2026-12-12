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
			return nui.SelectMenuOptions{Label: "Choice", Disabled: disabled.Get(), SearchTerm: query, OnChange: func() { changes++ }, OnSelect: func(string) { selections++ }, Open: open, Invalid: invalid.Get(), Clearable: true, OnQuery: func(string) { queries++ }, OnOpenChange: func(bool) { openings++ }}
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
			Label: "Language", SearchTerm: query, Open: open, OnQuery: func(string) { edits++ }, OnCreate: func(v string) { created = v },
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

func TestChoiceBorrowedQueryUndoKeepsNativeNotificationLimit(t *testing.T) {
	for _, popup := range []bool{false, true} {
		t.Run(fmt.Sprint(popup), func(t *testing.T) {
			query, value := ui.NewSignal(""), ui.NewSignal("")
			edits := 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				o := nui.ListboxOptions{Label: "Choice", Filter: true, SearchTerm: query, OnSearchTermChange: func(string) { edits++ }}
				if popup {
					nui.SelectMenu(th, value, []nui.ListboxItem{}, nui.SelectMenuOptions{ListboxOptions: o}).Style(s.Width(300))
				} else {
					nui.Listbox(th, value, []nui.ListboxItem{}, o).Style(s.Width(300))
				}
			}, 440, 400)
			if popup {
				click(t, tt, "Choice")
			} else {
				click(t, tt, "Search Choice")
			}
			tt.Type("Draft")
			tt.Command("undo")
			if query.Peek() != "" || edits != 1 {
				t.Fatalf("query undo: %q, callbacks %d; update docs/inputs.md, docs/forms-data.md and docs/compatibility.md if native undo notifications change", query.Peek(), edits)
			}
			tt.Command("redo")
			if query.Peek() != "Draft" || edits != 1 {
				t.Fatal("redo did not restore the borrowed query silently")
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
