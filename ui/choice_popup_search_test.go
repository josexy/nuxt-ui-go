package nui

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestChoicePopupsRejectObsoleteSearchAndCancelOnClose(t *testing.T) {
	for _, kind := range []string{"InputMenu", "SelectMenu", "DropdownMenu", "ContextMenu"} {
		for _, finish := range []string{"replace", "external", "close"} {
			t.Run(kind+"/"+finish, func(t *testing.T) {
				held := holdFirstChoiceSearch(t)
				oldFactory := makeChoiceSearchWorker
				makeChoiceSearchWorker = func() *choiceSearchWorker { return held.worker }
				t.Cleanup(func() { makeChoiceSearchWorker = oldFactory })
				selected, query, open := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false)
				external := ui.NewSignal(false)
				items := ui.NewSignalFunc([]Option[string]{{Value: "old", Label: "Old"}}, nil)
				listItems := ui.NewSignalFunc([]ListboxItem{{ID: "old", Label: "Old"}}, nil)
				changes, creates := 0, 0
				menuItems := ui.NewSignalFunc([]MenuItem{{ID: "old", Label: "Old", OnSelect: func() { selected.Set("old"); changes++ }}}, nil)
				tt := tester(t, func() {
					th := App(AppConfig{DisableAnimations: true})
					switch kind {
					case "InputMenu":
						InputMenu(th, selected, items, func() InputMenuOptions {
							return InputMenuOptions{Label: "Choice", SearchTerm: query, Open: open, ExternalFilter: external.Get(), SearchExecution: SearchBackground, OnSelect: func(string) { changes++ }, OnCreate: func(string) { creates++ }}
						}).Style(s.Width(300))
					case "SelectMenu":
						SelectMenu(th, selected, listItems, func() SelectMenuOptions {
							return SelectMenuOptions{Label: "Choice", SearchTerm: query, SearchExecution: SearchBackground, OnSelect: func(string) { changes++ }, Open: open, ExternalFilter: external.Get(), OnCreate: func(string) { creates++ }}
						}).Style(s.Width(300))
					default:
						anchor := Button(th, "Choice", ButtonOptions{})
						opts := func() MenuOptions {
							return MenuOptions{Label: "Menu choices", Filter: true, SearchTerm: query, SearchExecution: SearchBackground, IgnoreFilter: external.Get()}
						}
						if kind == "DropdownMenu" {
							DropdownMenu(th, anchor, open, menuItems, opts)
						} else {
							ContextMenu(th, anchor, open, menuItems, opts)
						}
					}
				}, 440, 400)
				if err := tt.Click("Choice"); err != nil {
					t.Fatal(err)
				}
				if kind == "ContextMenu" {
					tt.Key(ui.Shift, ui.KeyF10)
				}
				tt.Type("Old")
				old := held.next(t)
				tt.Key(0, ui.KeyEnter)
				if changes != 0 || creates != 0 || selected.Peek() != "" {
					t.Fatal("pending search activated a row")
				}
				items.Set([]Option[string]{{Value: "new", Label: "New"}})
				listItems.Set([]ListboxItem{{ID: "new", Label: "New"}})
				menuItems.Set([]MenuItem{{ID: "new", Label: "New", OnSelect: func() { selected.Set("new"); changes++ }}})
				query.Set("New")
				switch finish {
				case "external":
					external.Set(true)
				case "close":
					open.Set(false)
				}
				tt.Frame()
				if old.ctx.Err() == nil {
					t.Fatal("superseded search was not cancelled")
				}
				old.post(choiceSearchResult{ticket: old.ticket, indices: []int{0}})
				tt.Advance(20 * time.Millisecond)
				if finish == "replace" {
					tt.Key(0, ui.KeyEnter)
					if changes != 0 || creates != 0 {
						t.Fatal("stale result activated")
					}
				}
				held.release()
				waitChoiceWorker(t, held.worker)
				deadline := time.Now().Add(5 * time.Second)
				for finish != "close" && !tt.HasText("New") && time.Now().Before(deadline) {
					tt.Advance(20 * time.Millisecond)
					time.Sleep(time.Millisecond)
				}
				if finish == "close" {
					if open.Peek() || tt.HasText("Old") {
						t.Fatal("closed search reopened")
					}
				} else {
					tt.Key(0, ui.KeyEnter)
					if selected.Peek() != "new" || changes != 1 || creates != 0 {
						t.Fatalf("fresh selection: %q, notifications %d creation %d", selected.Peek(), changes, creates)
					}
				}
				clean(t, tt)
			})
		}
	}
}
