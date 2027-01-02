package nui_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestInputMenuPopupFitsFilteredContent(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		t.Run(fmt.Sprintf("multiple=%t", multiple), func(t *testing.T) {
			value, query, open := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false)
			many := ui.NewSignalFunc([]string{}, slices.Equal)
			items := ui.NewSignalFunc([]nui.Option[string]{
				{Value: "go", Label: "Go", Description: "Backend services"},
				{Value: "rust", Label: "Rust", Description: "Native applications"},
				{Value: "ts", Label: "TypeScript", Description: "Web applications"},
			}, nil)
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				opts := nui.InputMenuOptions{Label: "Language", EmptyText: "No matches", SearchTerm: query, Open: open, Popup: nui.PopoverOptions{Label: "Suggestions"}}
				if multiple {
					nui.InputMenuMultiple(th, many, items, opts).Style(s.Width(280))
				} else {
					nui.InputMenu(th, value, items, opts).Style(s.Width(280))
				}
			}, 420, 420)
			fits := func(last string) float32 {
				t.Helper()
				list := fullyVisibleBounds(t, tt, ui.RoleList, "Language")
				row := fullyVisibleBounds(t, tt, ui.RoleListItem, last)
				if list.Y+list.H-row.Y-row.H > 4 {
					t.Fatalf("popup leaves blank space: list %+v last row %+v", list, row)
				}
				return list.H
			}
			click(t, tt, "Language")
			tt.Key(0, ui.KeyDown)
			full := fits("TypeScript")
			long := slices.Clone(items.Peek())
			for i := range 1000 {
				long = append(long, nui.Option[string]{Value: fmt.Sprint(i), Label: fmt.Sprintf("Choice %d", i)})
			}
			items.Set(long)
			tt.Frame()
			if height := fullyVisibleBounds(t, tt, ui.RoleList, "Language").H; height <= full || height > 240 {
				t.Fatalf("long results do not respect the maximum height: %g", height)
			}
			tt.Type("Rust")
			if one := fits("Rust"); one >= full || !tt.Focused("Language") || query.Peek() != "Rust" {
				t.Fatal("filtering did not shrink the popup while preserving the editor")
			}
			tt.Type("missing")
			panel, ok := tt.AccessNamed("Suggestions")
			if !ok || !tt.HasText("No matches") || panel.Bounds.H >= full {
				t.Fatalf("empty popup kept the previous height: %+v", panel.Bounds)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("Rust")
			tt.Key(0, ui.KeyEnter)
			if multiple && (!slices.Equal(many.Peek(), []string{"rust"}) || !open.Peek()) || !multiple && (value.Peek() != "rust" || open.Peek()) {
				t.Fatal("selection after filtering failed")
			}
			clean(t, tt)
		})
	}
}

func TestInputMenuWorkspaceSearch(t *testing.T) {
	label, selected := ui.NewSignal("Workspace"), ui.NewSignal("")
	items := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta", Description: "Design team"}}
	tt := tester(t, func() {
		theme := nui.App(nui.AppConfig{DisableAnimations: true})
		c := ui.Current()
		languages := nui.SupportedLocales()
		nui.InputMenu(theme, selected, items, func() nui.InputMenuOptions {
			placeholder := "Search workspaces…"
			if i18n.Match([]string{c.Locale()}, languages) == "zh-Hans" {
				placeholder = "搜索工作区…"
			}
			return nui.InputMenuOptions{
				Label: label.Get(), Placeholder: placeholder,
				OpenOnClick:  nui.Set(true),
				FilterFields: []string{"label", "description"},
			}
		}).Style(s.Width(280))
	}, 420, 350)
	tt.SetLocale("en")
	first := accessByRole(t, tt, ui.RoleComboBox, "Workspace")
	if first.Placeholder != "Search workspaces…" {
		t.Fatal(first.Placeholder)
	}
	label.Set("Team")
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if a := accessByRole(t, tt, ui.RoleComboBox, "Team"); a.ID != first.ID || a.Placeholder != "搜索工作区…" {
		t.Fatalf("label and placeholder did not update in place: %+v", a)
	}
	click(t, tt, "Team")
	if !tt.HasText("Alpha") || !tt.HasText("Beta") {
		t.Fatal("click did not open the workspace list")
	}
	tt.Type("Design")
	if tt.HasText("Alpha") || !tt.HasText("Beta") {
		t.Fatal("description search did not narrow the list")
	}
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" {
		t.Fatalf("selected %q", selected.Peek())
	}
	clean(t, tt)
}

func TestInputMenuSearchSelectionAndSilentUpdates(t *testing.T) {
	value, query := ui.NewSignal(""), ui.NewSignal("")
	open := ui.NewSignal(false)
	items := ui.NewSignalFunc([]nui.Option[string]{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}, {Value: "ruby", Label: "Ruby", Disabled: true}}, nil)
	edits, selections := 0, 0
	invalid := ui.NewSignal(false)
	tt := tester(t, func() {
		nui.InputMenu(nui.App(nui.AppConfig{DisableAnimations: true}), value, items, func() nui.InputMenuOptions {
			return nui.InputMenuOptions{Label: "Language", Invalid: invalid.Get(), Clearable: true, OnChange: func(string) { edits++ }, SearchTerm: query, Open: open, OnSelect: func(string) { selections++ }}
		}).Style(s.Width(280))
	}, 420, 350)
	click(t, tt, "Language")
	tt.Type("ru")
	if !open.Peek() {
		t.Fatal("typing did not open options")
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "rust" || query.Peek() != "Rust" || edits != 1 || selections != 1 || open.Peek() {
		t.Fatalf("selected=%q query=%q edits=%d selections=%d open=%t", value.Peek(), query.Peek(), edits, selections, open.Peek())
	}
	query.Set("go")
	tt.Frame()
	invalid.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if edits != 1 || selections != 1 || !tt.Focused("Language") {
		t.Fatal("application/presentation updates emitted events or lost focus")
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "go" || selections != 2 {
		t.Fatal("controlled query did not filter current options")
	}
	items.Set(nil)
	tt.Frame()
	if value.Peek() != "go" {
		t.Fatal("empty data cleared selected model")
	}
	click(t, tt, "Clear Language")
	if query.Peek() != "" || value.Peek() != "" || edits != 2 || selections != 2 || open.Peek() {
		t.Fatalf("clear callbacks/state: query %q selected %q edits %d selections %d", query.Peek(), value.Peek(), edits, selections)
	}
	tt.Command("undo")
	if query.Peek() != "Go" || value.Peek() != "" || edits != 3 || selections != 2 {
		t.Fatalf("undo clear: query=%q edits=%d selections=%d", query.Peek(), edits, selections)
	}
	tt.Command("redo")
	if query.Peek() != "" || value.Peek() != "" || edits != 4 || selections != 2 {
		t.Fatalf("redo clear: query=%q edits=%d selections=%d", query.Peek(), edits, selections)
	}
	open.Set(false)
	tt.Frame()
	tt.Type("next")
	if !open.Peek() || query.Peek() != "next" || edits != 5 {
		t.Fatal("input after clear did not reopen suggestions")
	}
	clean(t, tt)
}

func TestInputMenuCompositionOnBlur(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		multiple, openOnClick, custom bool
		wantQuery                     string
	}{
		{"single", false, false, false, "Go"},
		{"multiple", true, true, false, ""},
		{"custom", false, true, true, "你好"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open, query, next := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal("")
			var edits []string
			tt := tester(t, func() {
				th := nui.App(nui.DefaultApp())
				items := []nui.Option[string]{{Value: "go", Label: "Go"}}
				opts := nui.InputMenuOptions{
					Label: "Language", Open: open, SearchTerm: query,
					OpenOnClick: nui.Set(tc.openOnClick), AllowCustom: tc.custom,
					OnChange: func(s string) { edits = append(edits, s) },
				}
				ui.Row().Style(s.Gap(16)).Children(func() {
					if tc.multiple {
						nui.InputMenuMultiple(th, ui.NewSignalFunc([]string{}, nil), items, opts).Style(s.Width(200))
					} else {
						nui.InputMenu(th, ui.NewSignal("go"), items, opts).Style(s.Width(200))
					}
					nui.Input(th, next, nui.InputOptions{Label: "Next"}).Style(s.Width(200))
				})
			}, 480, 280)
			defer clean(t, tt)
			click(t, tt, "Language")
			tt.Compose("你好", 2)
			if open.Peek() != tc.openOnClick || len(edits) != 0 {
				t.Fatal("preedit changed the popup or reported an edit")
			}
			click(t, tt, "Next")
			tt.Advance(time.Second)
			tt.Type("X")
			if open.Peek() || !tt.Focused("Next") || next.Peek() != "X" || query.Peek() != tc.wantQuery || !slices.Equal(edits, []string{"你好"}) {
				t.Fatalf("open=%t focused=%t next=%q query=%q edits=%q", open.Peek(), tt.Focused("Next"), next.Peek(), query.Peek(), edits)
			}
		})
	}
}

func TestInputMenuCompositionReadOnlyAndAncestorDisabling(t *testing.T) {
	value := ui.NewSignal("")
	readOnly, disabled, open := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	selections := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Disabled(disabled).Children(func() {
			nui.InputMenu(th, value, []nui.Option[string]{{Value: "zh", Label: "中文"}}, func() nui.InputMenuOptions {
				return nui.InputMenuOptions{Label: "Language", ReadOnly: readOnly.Get(), Open: open, OnSelect: func(string) { selections++ }}
			}).Style(s.Width(280))
		})
		nui.Button(th, "Outside", nui.ButtonOptions{})
	}, 420, 350)
	click(t, tt, "Language")
	tt.Compose("中", 1)
	tt.Key(0, ui.KeyEnter)
	if selections != 0 {
		t.Fatal("IME preedit selected an option")
	}
	tt.Type("中")
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "zh" || selections != 1 {
		t.Fatal("committed IME query did not select")
	}
	readOnly.Set(true)
	open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if open.Peek() {
		t.Fatal("read-only input opened choices")
	}
	readOnly.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	disabled.Set(true)
	tt.Frame()
	if open.Peek() {
		t.Fatal("ancestor disabling left an active popup")
	}
	value.Set("application")
	tt.Frame()
	if selections != 1 {
		t.Fatal("disabled app value emitted selection")
	}
	clean(t, tt)
}

func TestInputMenuMultipleTagsClearAndKeyboard(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"go", "rust"}, slices.Equal)
	query := ui.NewSignal("")
	changes, clears, edits, selections := 0, 0, 0, 0
	tt := tester(t, func() {
		nui.InputMenuMultiple(nui.App(nui.AppConfig{DisableAnimations: true}), selected, []nui.Option[string]{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}, {Value: "zig", Label: "Zig"}}, nui.InputMenuOptions{Label: "Languages", Clearable: true, OnChange: func(string) { edits++ }, OnClear: func() { clears++ }, SearchTerm: query, OnValuesChange: func() { changes++ }, OnSelect: func(string) { selections++ }}).Style(s.Width(300))
	}, 440, 350)
	click(t, tt, "Languages")
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Remove Rust") {
		t.Fatal("Shift Tab did not reveal/focus the last tag")
	}
	tt.Key(0, ui.KeyDelete)
	if !slices.Equal(selected.Peek(), []string{"go"}) || changes != 1 || !tt.Focused("Languages") || selections != 0 {
		t.Fatal("tag removal lost focus or notified selection")
	}
	tt.Key(0, ui.KeyBackspace)
	if len(selected.Peek()) != 0 || changes != 2 {
		t.Fatal("empty-query Backspace did not remove the last tag")
	}
	selected.Set([]string{"zig"})
	tt.Frame()
	click(t, tt, "Clear Languages")
	if len(selected.Peek()) != 0 || changes != 3 || clears != 1 || edits != 0 || selections != 0 {
		t.Fatalf("clear selection callbacks changes %d clear %d edits %d selections %d", changes, clears, edits, selections)
	}
	clean(t, tt)
}

func TestInputMenuTagsAndFilteredRowsBoundWork(t *testing.T) {
	keys := make([]string, 100000)
	data := make([]nui.Option[string], len(keys))
	built := 0
	for i := range keys {
		keys[i] = fmt.Sprintf("id-%06d", i)
		data[i] = nui.Option[string]{Value: keys[i], Label: fmt.Sprintf("Option %06d", i), Build: func(nui.Theme) { built++; ui.Text("Row") }}
	}
	selected := ui.NewSignalFunc(keys, slices.Equal)
	query := ui.NewSignal("")
	open := ui.NewSignal(false)
	invalid := ui.NewSignal(false)
	reads := 0
	tt := tester(t, func() {
		nui.InputMenuMultiple(nui.App(nui.AppConfig{DisableAnimations: true}), selected, func() []nui.Option[string] { reads++; return data }, func() nui.InputMenuOptions {
			return nui.InputMenuOptions{Label: "Many", Invalid: invalid.Get(), SearchTerm: query, Open: open}
		}).Style(s.Width(300))
	}, 440, 400)
	if n := len(tt.AccessAll()); n > 160 {
		t.Fatalf("tag viewport built all selected values: %d accessible nodes", n)
	}
	click(t, tt, "Many")
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Remove Option 099999") {
		t.Fatal("last virtual tag could not be focused")
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("09999")
	tt.Advance(time.Second)
	before := built
	invalid.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if reads != 1 || built != before {
		t.Fatalf("unrelated updates rescanned/rebuilt filtered rows: reads %d built %d/%d", reads, built, before)
	}
	if built > 100 {
		t.Fatalf("unbounded visible option rows %d", built)
	}
	clean(t, tt)
}

func TestInputMenuFocusedTagRemovedByApplication(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)
	tt := tester(t, func() {
		nui.InputMenuMultiple(nui.App(nui.AppConfig{DisableAnimations: true}), selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, nui.InputMenuOptions{Label: "Tags"}).Style(s.Width(300))
	}, 440, 300)
	click(t, tt, "Tags")
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Remove Beta") {
		t.Fatal("tag not focused")
	}
	selected.Set([]string{"a"})
	tt.Frame()
	if !tt.Focused("Tags") && !tt.Focused("Remove Alpha") {
		t.Fatal("removing focused tag lost focus")
	}
	clean(t, tt)
}

func TestInputMenuTagsTabExitsInBothDirections(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Button(th, "Before", nui.ButtonOptions{})
		nui.InputMenuMultiple(th, selected, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, nui.InputMenuOptions{Label: "Tags"}).Style(s.Width(300))
		nui.Button(th, "After", nui.ButtonOptions{})
	}, 440, 300)
	click(t, tt, "Tags")
	for _, want := range []string{"Remove Beta", "Remove Alpha", "Before"} {
		tt.Key(ui.Shift, ui.KeyTab)
		if !tt.Focused(want) {
			t.Fatalf("backward Tab did not reach %s", want)
		}
	}
	click(t, tt, "Tags")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("forward Tab did not exit the input")
	}
	clean(t, tt)
}

func TestInputMenuFormIgnoresLabelsAndSearchReset(t *testing.T) {
	form, selected := nui.NewFormState(), ui.NewSignal("go")
	items := ui.NewSignalFunc([]nui.Option[string]{{Value: "go", Label: "Go"}}, nil)
	custom := ui.NewSignal(false)
	var ticket nui.FormTicket
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Form(th, form, nui.FormOptions{OnSubmit: func(nui.FormValues) { ticket = form.BeginAsync() }}, func(th nui.Theme) {
			nui.FormField(th, func() nui.FormFieldOptions { return nui.FormFieldOptions{Name: "lang", Value: selected.Get()} }, func(th nui.Theme) {
				nui.InputMenu(th, selected, items, func() nui.InputMenuOptions { return nui.InputMenuOptions{Label: "Language", AllowCustom: custom.Get()} })
			})
		})
	}, 500, 350)
	ticket = form.BeginAsync()
	items.Set([]nui.Option[string]{{Value: "go", Label: "Golang"}})
	tt.Frame()
	if form.Field("lang").Peek().Dirty || !form.CompleteAsync(ticket, nil) {
		t.Fatal("renaming the option invalidated its ID")
	}
	tt.Frame()
	click(t, tt, "Language")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("other")
	form.Submit()
	tt.Frame()
	if ticket.Values["lang"] != "go" || !form.CompleteAsync(ticket, nil) {
		t.Fatal("restoring the query on blur cancelled submission")
	}
	custom.Set(true)
	tt.Frame()
	form.Reset()
	tt.Frame()
	click(t, tt, "Language")
	tt.Type("x")
	if !form.Field("lang").Peek().Dirty {
		t.Fatal("free-text edit was ignored")
	}
	clean(t, tt)
}

func TestInputMenuTagNavigationInRTLContainer(t *testing.T) {
	v := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)
	tt := tester(t, func() {
		th := nui.Fixed(nui.Light())
		ui.Column().Direction(ui.RightToLeft).Children(func() {
			nui.InputMenuMultiple(th, v, []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}, nui.InputMenuOptions{Label: "Tags"})
		})
	}, 500, 350)
	click(t, tt, "Tags")
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Remove Beta") {
		t.Fatal("failed to reach last tag")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Remove Alpha") {
		t.Fatal("right arrow did not reach previous tag in RTL")
	}
	clean(t, tt)
}
