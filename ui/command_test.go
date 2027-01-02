package nui_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func commandActions() []nui.CommandAction {
	return []nui.CommandAction{
		{ID: "create", Label: "Create document", Description: "Start a blank invoice", Suffix: "Local", Group: "Files", Keywords: "new"},
		{ID: "locked", Label: "Locked command", Group: "Files", Disabled: true},
		{ID: "theme", Label: "Appearance", Group: "Settings", Children: []nui.CommandAction{{ID: "light", Label: "Light workspace"}, {ID: "dark", Label: "Dark workspace"}}},
	}
}

func TestCommandSearchHistoryNotifiesOnce(t *testing.T) {
	open, query := ui.NewSignal(true), ui.NewSignal("")
	var edits []string
	tt := tester(t, func() {
		nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), open, query, commandActions(), nui.CommandPaletteOptions{
			Title: "Commands", OnSearchTermChange: func(v string) { edits = append(edits, v) },
		})
	}, 800, 700)
	tt.Type("new")
	tt.Command("undo")
	tt.Command("redo")
	if !slices.Equal(edits, []string{"new", "", "new"}) || query.Peek() != "new" || !tt.Focused("Search Commands") {
		t.Fatalf("search history: query %q edits %q", query.Peek(), edits)
	}
	query.Set("app")
	tt.Frame()
	if len(edits) != 3 {
		t.Fatal("application query notified")
	}
	clean(t, tt)
}

func TestCommandUpdatesShortcutsAndPendingEmptyState(t *testing.T) {
	open, query := ui.NewSignal(true), ui.NewSignal("")
	results := ui.NewSignalFunc(nui.CommandResults{Pending: true}, nil)
	tt := tester(t, func() {
		nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), open, query, []nui.CommandAction{}, nui.CommandPaletteOptions{Title: "Commands", Results: results, EmptyText: "Nothing found"})
	}, 800, 700)
	if tt.HasText("Nothing found") {
		t.Fatal("pending results flashed an empty state")
	}
	results.Set(nui.CommandResults{})
	tt.Frame()
	if !tt.HasText("Nothing found") {
		t.Fatal("completed empty results did not show empty state")
	}
	query.Set("new")
	tt.Frame()
	if tt.HasText("Nothing found") {
		t.Fatal("old empty state remained during a new request")
	}
	results.Set(nui.CommandResults{Query: "new", Items: []nui.CommandAction{{ID: "one", Label: "Action"}}})
	tt.Frame()
	results.Set(nui.CommandResults{Query: "new", Items: []nui.CommandAction{{ID: "one", Label: "Action", Kbds: []string{"F8"}}}})
	tt.Frame()
	if !tt.HasText("F8") || !tt.Focused("Search Commands") {
		t.Fatal("shortcut appearance did not update in place")
	}
	results.Set(nui.CommandResults{Query: "new", Items: []nui.CommandAction{{ID: "one", Label: "Action", Kbds: []string{"F9"}}}})
	tt.Frame()
	if !tt.HasText("F9") || tt.HasText("F8") {
		t.Fatal("shortcut replacement retained stale keys")
	}
	results.Set(nui.CommandResults{Query: "new", Items: []nui.CommandAction{{ID: "one", Label: "Action", Kbds: []string{"Ctrl S"}}}})
	tt.Frame()
	if !slices.Contains(tt.Texts(), "CTRL S") || tt.HasText("F9") {
		t.Fatalf("a key cap containing a space should stay intact: %q", tt.Texts())
	}
	clean(t, tt)
}
func TestCommandLocalSelectionAndNestedNavigation(t *testing.T) {
	open, query := ui.NewSignal(false), ui.NewSignal("")
	calls, edits := 0, 0
	selected, parent := "", ""
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Button(th, "Open commands", nui.ButtonOptions{}).OnClick(func() { open.Set(true) })
		nui.CommandPalette(th, open, query, commandActions(), nui.CommandPaletteOptions{Title: "Commands", DisableShortcut: true, OnSelect: func(id string) { calls++; selected = id }, OnSearchTermChange: func(string) { edits++ }, OnParentChange: func(id string) { parent = id }})
	}, 800, 700)
	click(t, tt, "Open commands")
	if !tt.Focused("Search Commands") {
		t.Fatal("search did not receive focus", tt.Texts())
	}
	if bounds(t, tt, "Search Commands").W < 400 {
		t.Fatal("search editor does not fill the dialog")
	}
	tt.Type("invoice")
	if !tt.HasText("Create document") || tt.HasText("Locked command") {
		t.Fatal("description search", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 || selected != "create" || open.Peek() {
		t.Fatal("activation", calls, selected, open.Peek())
	}
	if !tt.Focused("Open commands") {
		t.Fatal("focus not restored")
	}
	query.Set("")
	open.Set(true)
	tt.Frame()
	click(t, tt, "Appearance")
	if parent != "theme" || !tt.HasText("Dark workspace") || calls != 1 {
		t.Fatal("nested navigation", parent, tt.Texts())
	}
	tt.Key(0, ui.KeyBackspace)
	if parent != "" || !tt.HasText("Create document") {
		t.Fatal("back", parent, tt.Texts())
	}
	if edits != 1 {
		t.Fatal("search edit count", edits)
	}
	clean(t, tt)
}
func TestCommandExternalResultsInertUntilCurrent(t *testing.T) {
	open, query := ui.NewSignal(true), ui.NewSignal("old")
	results := ui.NewSignalFunc(nui.CommandResults{Query: "old", Items: []nui.CommandAction{{ID: "old", Label: "Old result"}}}, nil)
	calls := 0
	tt := tester(t, func() {
		nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), open, query, []nui.CommandAction{}, nui.CommandPaletteOptions{Title: "Commands", Results: results, OnSelect: func(string) { calls++ }})
	}, 800, 700)
	if !tt.HasText("Old result") {
		t.Fatal("missing initial external result", tt.Texts())
	}
	before := bounds(t, tt, "Search Commands")
	tt.Type("x")
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "Old result")
	if calls != 0 || !open.Peek() || !tt.HasText("Old result") || bounds(t, tt, "Search Commands") != before {
		t.Fatal("obsolete result activated or layout moved", calls, tt.Texts())
	}
	results.Set(nui.CommandResults{Query: query.Peek(), Pending: true, Items: []nui.CommandAction{{ID: "new", Label: "New result"}}})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if calls != 0 {
		t.Fatal("pending result activated")
	}
	results.Set(nui.CommandResults{Query: query.Peek(), Items: []nui.CommandAction{{ID: "new", Label: "New result"}}})
	tt.Frame()
	click(t, tt, "New result")
	if calls != 1 || open.Peek() {
		t.Fatal("current result did not activate")
	}
	clean(t, tt)
}
func TestCommandLocalDebounceAndUnmount(t *testing.T) {
	shown, open, query := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal("")
	calls := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Show(shown.Get, func() {
			nui.CommandPalette(th, open, query, commandActions(), nui.CommandPaletteOptions{Title: "Commands", SearchDelay: 150 * time.Millisecond, OnSelect: func(string) { calls++ }})
		})
	}, 800, 700)
	tt.Type("Local")
	if !tt.HasText("Appearance") {
		t.Fatal("pending search discarded last settled rows")
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 0 {
		t.Fatal("debouncing result activated")
	}
	tt.Advance(160 * time.Millisecond)
	if tt.HasText("Appearance") || !tt.HasText("Create document") {
		t.Fatal("debounced result missing", tt.Texts())
	}
	tt.Type("x")
	shown.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if calls != 0 {
		t.Fatal("unmounted request activated")
	}
	clean(t, tt)
}

func TestCommandCompositionShortcutsAndDisabled(t *testing.T) {
	open, query, shown, disabled := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(true), ui.NewSignal(false)
	calls, highlights := 0, 0
	actions := []nui.CommandAction{{ID: "save", Label: "Save workspace", Key: ui.KeyS, Mods: ui.Ctrl, OnSelect: func() { calls++ }}, {ID: "locked", Label: "Locked", Key: ui.KeyL, Mods: ui.Ctrl, Disabled: true}, {ID: "other", Label: "Other"}}
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Show(shown.Get, func() {
			nui.CommandPalette(th, open, query, actions, func() nui.CommandPaletteOptions {
				return nui.CommandPaletteOptions{Title: "Commands", Disabled: disabled.Get(), OnHighlight: func(string) { highlights++ }}
			})
		})
	}, 800, 700)
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != 1 || open.Peek() {
		t.Fatal("closed shortcut", calls)
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	if !open.Peek() || !tt.Focused("Search Commands") {
		t.Fatal("opening shortcut")
	}
	before := highlights
	tt.Compose("sa", 2)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if calls != 1 || highlights != before || !open.Peek() || query.Peek() != "" {
		t.Fatal("composition escaped", calls, highlights, query.Peek())
	}
	tt.Type("Save")
	tt.Key(0, ui.KeyEnter)
	if calls != 2 || open.Peek() {
		t.Fatal("committed selection", calls)
	}
	query.Set("")
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != 3 || open.Peek() {
		t.Fatal("open shortcut duplicated", calls)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Key(ui.Ctrl, ui.KeyS)
	tt.Key(ui.Ctrl, ui.KeyL)
	if calls != 3 || open.Peek() {
		t.Fatal("disabled shortcut")
	}
	disabled.Set(false)
	shown.Set(false)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != 3 || open.Peek() {
		t.Fatal("unmounted shortcut")
	}
	clean(t, tt)
}

func TestCommandLetterShortcutFollowsFocusAndLifetime(t *testing.T) {
	letter, shown := ui.NewSignal(ui.KeyJ), ui.NewSignal(true)
	draft := ui.NewSignal("")
	calls := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Input(th, draft, nui.InputOptions{Label: "Editor"})
		nui.Button(th, "Outside", nui.ButtonOptions{})
		ui.Show(shown, func() {
			nui.CommandPalette(th, ui.NewSignal(false), ui.NewSignal(""), func() []nui.CommandAction {
				return []nui.CommandAction{{ID: "jump", Label: "Jump", Key: letter.Get(), OnSelect: func() { calls++ }}}
			}, nui.CommandPaletteOptions{})
		})
	}, 600, 400)
	click(t, tt, "Editor")
	tt.Key(0, ui.KeyJ)
	tt.Type("j")
	if calls != 0 || draft.Peek() != "j" || !tt.Focused("Editor") {
		t.Fatal("letter shortcut intercepted typing")
	}
	click(t, tt, "Outside")
	tt.Key(0, ui.KeyJ)
	if calls != 1 {
		t.Fatal("letter shortcut inactive on button")
	}
	letter.Set(ui.KeyL)
	tt.Frame()
	tt.Key(0, ui.KeyJ)
	if calls != 1 {
		t.Fatal("old letter still active")
	}
	tt.Key(0, ui.KeyL)
	shown.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyL)
	if calls != 2 {
		t.Fatal("replacement shortcut did not run exactly once", calls)
	}
	clean(t, tt)
}

func TestCommandShortcutChordPreservesComposition(t *testing.T) {
	for _, tc := range []struct {
		inside bool
		mods   ui.Modifiers
	}{{false, ui.Ctrl}, {true, ui.Ctrl}, {false, ui.Super}, {true, ui.Super}} {
		t.Run(fmt.Sprintf("inside=%v/mods=%v", tc.inside, tc.mods), func(t *testing.T) {
			inside := tc.inside
			open, query := ui.NewSignal(inside), ui.NewSignal("")
			calls, changes := 0, 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				if !inside {
					nui.Input(th, query, nui.InputOptions{Label: "Outside", OnChange: func(string) { changes++ }}).Style(s.Width(300))
				}
				nui.CommandPalette(th, open, query, []nui.CommandAction{{ID: "quick", Label: "Quick", Key: ui.KeyJ, Mods: tc.mods}}, nui.CommandPaletteOptions{Title: "Commands", CloseOnSelect: nui.Set(false), OnSelect: func(string) { calls++ }, OnSearchTermChange: func(string) { changes++ }})
			}, 800, 700)
			if !inside {
				click(t, tt, "Outside")
			}
			tt.Compose("q", 1)
			tt.Key(tc.mods, ui.KeyJ)
			if calls != 1 || query.Peek() != "" || open.Peek() != inside || changes != 0 {
				t.Fatal("explicit chord", calls, changes, query.Peek())
			}
			tt.Type("去")
			if query.Peek() != "去" || calls != 1 || changes != 1 {
				t.Fatal("composition was lost", query.Peek(), calls, changes)
			}
			clean(t, tt)
		})
	}
}

func TestCommandCancellableActivationAndPublication(t *testing.T) {
	open, query := ui.NewSignal(true), ui.NewSignal("")
	items := ui.NewSignalFunc([]nui.CommandAction{{ID: "one", Label: "One"}, {ID: "two", Label: "Two", Disabled: true}}, nil)
	calls, events, mode := 0, 0, "cancel"
	tt := tester(t, func() {
		nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), open, query, items, nui.CommandPaletteOptions{Title: "Commands", CloseOnSelect: nui.Set(false), OnSelect: func(string) { calls++ }, OnSelectEvent: func(e *nui.CommandEvent) {
			events++
			switch mode {
			case "cancel":
				e.PreventDefault()
			case "replace":
				items.Set([]nui.CommandAction{{ID: "one", Label: "Replacement"}})
			}
		}})
	}, 800, 700)
	click(t, tt, "Two")
	click(t, tt, "One")
	if calls != 0 || events != 1 || !open.Peek() {
		t.Fatal("disabled/cancelled action", calls, events)
	}
	mode = "replace"
	click(t, tt, "One")
	if calls != 0 || !tt.HasText("Replacement") {
		t.Fatal("replaced snapshot executed")
	}
	mode = "run"
	click(t, tt, "Replacement")
	click(t, tt, "Replacement")
	if calls != 2 || events != 4 || !open.Peek() {
		t.Fatal("repeat activation", calls, events)
	}
	clean(t, tt)
}

func TestCommandSelectEventRoutesByID(t *testing.T) {
	open, query := ui.NewSignal(true), ui.NewSignal("")
	var log []string
	add := func(s string) { log = append(log, s) }
	items := []nui.CommandAction{
		{ID: "delete", Label: "Delete file", OnSelect: func() { add("delete") }},
		{ID: "open", Label: "Open file", OnSelect: func() { add("open") }},
		{ID: "more", Label: "More", Children: []nui.CommandAction{{ID: "rename", Label: "Rename file", OnSelect: func() { add("rename") }}}},
	}
	tt := tester(t, func() {
		nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), open, query, items, nui.CommandPaletteOptions{
			Title: "Commands",
			OnSelectEvent: func(e *nui.CommandEvent) {
				add("event " + e.ID)
				if e.ID == "delete" {
					e.PreventDefault()
				}
			},
			OnSelect: func(id string) { add("select " + id) },
		})
	}, 800, 700)
	expect := func(shown bool, want ...string) {
		t.Helper()
		if !slices.Equal(log, want) || open.Peek() != shown {
			t.Fatalf("log = %q, open = %v; want %q, %v", log, open.Peek(), want, shown)
		}
		log = nil
	}
	click(t, tt, "Delete file")
	expect(true, "event delete")
	click(t, tt, "Open file")
	expect(false, "event open", "open", "select open")
	open.Set(true)
	tt.Frame()
	// Entering a submenu is navigation, so only its leaf reports an event.
	click(t, tt, "More")
	expect(true)
	click(t, tt, "Rename file")
	expect(false, "event rename", "rename", "select rename")
	clean(t, tt)
}

func TestCommandPaletteRejectsModalTitle(t *testing.T) {
	const want = "nui: CommandPalette does not support Modal.Title; use Title"
	rejects := func(t *testing.T, fn func()) {
		t.Helper()
		defer func() {
			if got := recover(); got != want {
				t.Fatalf("panic = %v, want %q", got, want)
			}
		}()
		fn()
	}
	for _, shown := range []bool{false, true} {
		t.Run(fmt.Sprintf("open %v", shown), func(t *testing.T) {
			view := func(opts func() nui.CommandPaletteOptions) func() {
				return func() {
					nui.CommandPalette(nui.Fixed(nui.Light()), ui.NewSignal(shown), ui.NewSignal(""), commandActions(), opts)
				}
			}
			rejects(t, func() {
				tester(t, view(func() nui.CommandPaletteOptions {
					return nui.CommandPaletteOptions{Modal: nui.ModalOptions{Title: "Ignored"}}
				}), 800, 700)
			})
			title := ui.NewSignal("")
			description := ui.NewSignal("Find a command")
			tt := tester(t, view(func() nui.CommandPaletteOptions {
				return nui.CommandPaletteOptions{Title: "Commands", Modal: nui.ModalOptions{Title: title.Get(), Description: description.Get(), Width: nui.Set(float32(420))}}
			}), 800, 700)
			checkDialog := func() {
				t.Helper()
				dialog, ok := tt.AccessByRole(ui.RoleDialog, "Commands")
				if ok != shown || shown && (dialog.Description != description.Peek() || dialog.Bounds.W != 420) {
					t.Fatalf("dialog present = %v, description = %q, width = %g", ok, dialog.Description, dialog.Bounds.W)
				}
			}
			checkDialog()
			description.Set("Search files")
			tt.Frame()
			checkDialog()
			clean(t, tt)
			rejects(t, func() {
				title.Set("Ignored")
				tt.Frame()
			})
		})
	}
}

func TestCommandExternalStatusAnnouncementsAndPresentation(t *testing.T) {
	open, query, size := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(nui.MD)
	results := ui.NewSignalFunc(nui.CommandResults{Items: []nui.CommandAction{{ID: "one", Label: "One"}}}, nil)
	calls := 0
	tt := tester(t, func() {
		nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), open, query, []nui.CommandAction{}, func() nui.CommandPaletteOptions {
			return nui.CommandPaletteOptions{Title: "Commands", Results: results, Size: size.Get(), OnSelect: func(string) { calls++ }}
		})
	}, 800, 700)
	tt.UseScreenReader()
	tt.Frame()
	tt.Announcements()
	query.Set("next")
	tt.Frame()
	if got := tt.Announcements(); len(got) != 1 || !strings.Contains(got[0], "Searching") {
		t.Fatal("pending announcement", got)
	}
	tt.SetLocale("zh-Hans")
	if got := tt.Announcements(); len(got) != 1 || !strings.Contains(got[0], "搜索中") {
		t.Fatal("pending locale change", got)
	}
	tt.SetLocale("en")
	if got := tt.Announcements(); len(got) != 1 || !strings.Contains(got[0], "Searching") {
		t.Fatal("pending locale restored", got)
	}
	size.Set(nui.LG)
	tt.SetDark(true)
	tt.Resize(900, 750)
	if got := tt.Announcements(); len(got) != 0 || !tt.Focused("Search Commands") {
		t.Fatal("presentation repeated status or lost focus", got)
	}
	results.Set(nui.CommandResults{Query: "next", Error: "Search unavailable"})
	tt.Frame()
	if got := tt.Announcements(); len(got) != 1 || !strings.Contains(got[0], "Search unavailable") || !tt.HasText("Search unavailable") {
		t.Fatal("error announcement", got, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	results.Set(nui.CommandResults{Query: "next", Error: "Search unavailable"})
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 || calls != 0 {
		t.Fatal("repeated error", got, calls)
	}
	results.Set(nui.CommandResults{Query: "next", Items: []nui.CommandAction{{ID: "one", Label: "Fresh one"}}})
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatal("ready announced error", got)
	}
	click(t, tt, "Fresh one")
	if calls != 1 {
		t.Fatal("ready result")
	}
	clean(t, tt)
}

func TestCommandGroupsFuzzyFieldsLimitAndStableEditor(t *testing.T) {
	open, query, size, limit := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(nui.MD), ui.NewSignal(2)
	input := ui.NewSignal(true)
	actions := []nui.CommandAction{{ID: "one", Label: "Alpha", Group: "First", Description: "Create invoice", Suffix: "Local"}, {ID: "two", Label: "Beta", Group: "Second", Keywords: "external"}, {ID: "three", Label: "Gamma", Group: "First"}}
	calls := 0
	tt := tester(t, func() {
		nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), open, query, actions, func() nui.CommandPaletteOptions {
			return nui.CommandPaletteOptions{Title: "Commands", Size: size.Get(), Limit: limit.Get(), SearchInput: nui.Set(input.Get()), OnSelect: func(string) { calls++ }, Slots: nui.Slots{nui.Editor: s.Background(s.Hex("#ffffff"))}}
		})
	}, 800, 700)
	if !tt.HasText("First") || !tt.HasText("Second") || tt.HasText("Gamma") {
		t.Fatal("group/limit", tt.Texts())
	}
	tt.Type("ivc")
	if !tt.HasText("Alpha") || tt.HasText("Beta") {
		t.Fatal("fuzzy description", tt.Texts())
	}
	size.Set(nui.LG)
	tt.Frame()
	if !tt.Focused("Search Commands") || query.Peek() != "ivc" || calls != 0 {
		t.Fatal("appearance reset editor")
	}
	query.Set("external")
	tt.Frame()
	if !tt.HasText("Beta") || tt.HasText("Alpha") {
		t.Fatal("keyword search", tt.Texts())
	}
	query.Set("")
	limit.Set(3)
	tt.Frame()
	if !tt.HasText("Gamma") {
		t.Fatal("changed limit")
	}
	input.Set(false)
	tt.Frame()
	if !tt.Focused("Commands results") {
		t.Fatal("hiding editor lost focus", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatal("list keyboard", calls)
	}
	clean(t, tt)
}

func TestCommandHidingSearchPreservesKeyboardFocus(t *testing.T) {
	open, search := ui.NewSignal(false), ui.NewSignal(true)
	ring := s.Hex("#ff00ff")
	var trigger ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		trigger = nui.Button(th, "Open commands", nui.ButtonOptions{}).OnClick(func() { open.Set(true) })
		nui.CommandPalette(th, open, ui.NewSignal(""), commandActions(), func() nui.CommandPaletteOptions {
			return nui.CommandPaletteOptions{
				Title: "Commands", SearchInput: nui.Set(search.Get()),
				// The results normally suppress the native ring. Expose the focus style on their padding.
				Slots: nui.Slots{nui.List: s.FocusVisible(s.Background(ring))},
			}
		})
	}, 800, 700)
	defer clean(t, tt)
	click(t, tt, "Open commands")
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Search Commands") || !lit(tt, "Appearance") {
		t.Fatal("Down should move the highlight while the editor keeps focus")
	}
	search.Set(false)
	tt.Frame()
	if !tt.Focused("Commands results") || !lit(tt, "Appearance") || !shows(pixel(tt, edge(t, tt, "Commands results")), ring) {
		t.Fatal("hiding search lost keyboard focus, its indicator or the highlighted command")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Open commands") || !ui.Untrack(trigger.FocusVisible) {
		t.Fatal("Escape did not return visible keyboard focus to the trigger")
	}
}

func TestCommandSlotsStyleVisibleParts(t *testing.T) {
	for _, slot := range []nui.Slot{nui.Root, nui.Editor, nui.BackSlot, nui.Panel, nui.List, nui.Label, nui.Item, nui.Body, nui.ItemLeadingSlot, nui.ItemLabelSlot, nui.ItemLabelPrefixSlot, nui.ItemLabelSuffixSlot, nui.Description, nui.ItemTrailingSlot, nui.Indicator, nui.EmptySlot} {
		t.Run(string(slot), func(t *testing.T) {
			open, query := ui.NewSignal(true), ui.NewSignal("")
			styles := ui.NewSignalFunc(nui.Slots{}, nil)
			leaf := nui.CommandAction{ID: "action", Label: "Action", Prefix: "P", Suffix: "S", Description: "Description", Group: "Group", Icon: lucide.Check(), Kbds: []string{"Ctrl", "J"}}
			actions := []nui.CommandAction{leaf, {ID: "parent", Label: "Parent", Children: []nui.CommandAction{{ID: "child", Label: "Child"}}}}
			tt := tester(t, func() {
				nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), open, query, actions, func() nui.CommandPaletteOptions {
					return nui.CommandPaletteOptions{Title: "Commands", CloseOnSelect: nui.Set(false), Slots: styles.Get()}
				})
			}, 800, 700)
			switch slot {
			case nui.BackSlot:
				click(t, tt, "Parent")
			case nui.EmptySlot:
				query.Set("unmatched")
				tt.Frame()
			case nui.Indicator:
				tt.Key(0, ui.KeyEnter)
			}
			styles.Set(nui.Slots{slot: s.Of(s.Background(s.RGB(255, 0, 255)), s.TextColor(s.RGB(255, 0, 255)))})
			tt.Frame()
			img := tt.Image()
			pixels := 0
			for i := 0; i < len(img.Pix); i += 4 {
				if img.Pix[i] > 240 && img.Pix[i+1] < 15 && img.Pix[i+2] > 240 {
					pixels++
				}
			}
			if pixels < 2 {
				t.Fatal("slot did not style visible content", pixels)
			}
			clean(t, tt)
		})
	}
}

func TestCommandLargeDataKeepsVirtualRowsAndSourceIdentity(t *testing.T) {
	actions := make([]nui.CommandAction, 10000)
	for i := range actions {
		actions[i] = nui.CommandAction{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %05d", i)}
	}
	actions[9999] = nui.CommandAction{ID: "unicode", Label: "打开工作区", Description: "空白发票"}
	items := ui.NewSignalFunc(actions, nil)
	open, query, size := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(nui.MD)
	sourceReads, calls, selected := 0, 0, ""
	tt := tester(t, func() {
		nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), open, query, func() []nui.CommandAction { sourceReads++; return items.Get() }, func() nui.CommandPaletteOptions {
			return nui.CommandPaletteOptions{Title: "Commands", Limit: 1000, Size: size.Get(), CloseOnSelect: nui.Set(false), OnSelect: func(id string) { calls++; selected = id }}
		})
	}, 800, 700)
	if len(tt.Texts()) > 80 || tt.HasText("Item 00999") {
		t.Fatal("offscreen rows built", len(tt.Texts()))
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if calls != 1 || selected != "999" || !tt.HasText("Item 00999") {
		t.Fatal("limited last row", calls, selected)
	}
	before := sourceReads
	size.Set(nui.LG)
	tt.SetDark(true)
	for range 5 {
		tt.Frame()
	}
	if sourceReads != before || calls != 1 {
		t.Fatal("presentation rebuilt source or notified", sourceReads, before, calls)
	}
	query.Set("空发")
	tt.Frame()
	deadline := time.Now().Add(5 * time.Second)
	for !tt.HasText("打开工作区") && time.Now().Before(deadline) {
		tt.Advance(20 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	if !tt.HasText("打开工作区") || len(tt.Texts()) > 20 || sourceReads != before {
		t.Fatal("Unicode worker result", tt.Texts(), sourceReads)
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 2 || selected != "unicode" {
		t.Fatal("Unicode activation", calls, selected)
	}
	clean(t, tt)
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

func TestCommandSearchResetsHighlightWhenRowsArrive(t *testing.T) {
	for _, mode := range []string{"key", "commit", "paste", "debounce"} {
		t.Run(mode, func(t *testing.T) {
			delay := time.Duration(0)
			if mode == "debounce" {
				delay = 150 * time.Millisecond
			}
			var selected []string
			items := []nui.CommandAction{{ID: "old", Label: "Open invoice"}, {ID: "top", Label: "Invoice"}}
			tt := tester(t, func() {
				nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), ui.NewSignal(true), ui.NewSignal(""), items, nui.CommandPaletteOptions{
					Title: "Tools", SearchDelay: delay, OnSelect: func(id string) { selected = append(selected, id) },
				})
			}, 640, 480)
			switch mode {
			case "key":
				tt.Type("i")
			case "commit":
				tt.Type("invoice")
			case "paste":
				tt.SetClipboard("invoice")
				tt.Command("paste")
			case "debounce":
				for _, r := range "invoice" {
					tt.Type(string(r))
				}
				tt.Key(0, ui.KeyEnter)
				if len(selected) != 0 {
					t.Fatal("activated while pending")
				}
			}
			tt.Advance(350 * time.Millisecond)
			tt.Key(0, ui.KeyEnter)
			if len(selected) != 1 || selected[0] != "top" {
				t.Fatalf("executed %v instead of the first match", selected)
			}
			clean(t, tt)
		})
	}
}

func TestCommandUpdatesCurrentParentMetadata(t *testing.T) {
	actions := func(label string) []nui.CommandAction {
		return []nui.CommandAction{{ID: "folder", Label: label, Placeholder: label + " placeholder", Children: []nui.CommandAction{{ID: "kid", Label: "Run"}}}}
	}
	items := ui.NewSignalFunc(actions("Old"), nil)
	changes := 0
	tt := tester(t, func() {
		nui.CommandPalette(nui.App(nui.AppConfig{DisableAnimations: true}), ui.NewSignal(true), ui.NewSignal(""), items, nui.CommandPaletteOptions{
			Title: "Tools", OnParentChange: func(string) { changes++ },
		})
	}, 640, 480)
	click(t, tt, "Old")
	items.Set(actions("New"))
	tt.Frame()
	if tt.HasText("Old") || !tt.HasText("New") || !tt.Focused("Search Tools") || changes != 1 {
		t.Fatalf("parent update: %v changes=%d", tt.Texts(), changes)
	}
	clean(t, tt)
}
