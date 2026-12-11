package nui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCommandBackgroundRejectsStaleAndCancels(t *testing.T) {
	for _, finish := range []string{"replace", "external", "close", "unmount"} {
		t.Run(finish, func(t *testing.T) {
			held := holdFirstChoiceSearch(t)
			factory := makeChoiceSearchWorker
			makeChoiceSearchWorker = func() *choiceSearchWorker { return held.worker }
			t.Cleanup(func() { makeChoiceSearchWorker = factory })
			shown, open, query, external := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal("Old"), ui.NewSignal(false)
			actions := ui.NewSignalFunc([]CommandAction{{ID: "old", Label: "Old"}}, nil)
			results := ui.NewSignalFunc(CommandResults{Query: "New", Items: []CommandAction{{ID: "new", Label: "New"}}}, nil)
			calls, selected := 0, ""
			tt := tester(t, func() {
				th := App(AppConfig{DisableAnimations: true})
				ui.Show(shown.Get, func() {
					CommandPalette(th, open, query, actions, func() CommandPaletteOptions {
						o := CommandPaletteOptions{Title: "Commands", SearchExecution: SearchBackground, OnSelect: func(id string) { selected = id; calls++ }}
						if external.Get() {
							o.Results = results
						}
						return o
					})
				})
			}, 800, 700)
			old := held.next(t)
			tt.Key(0, ui.KeyEnter)
			if calls != 0 {
				t.Fatal("pending action executed")
			}
			actions.Set([]CommandAction{{ID: "new", Label: "New"}})
			query.Set("New")
			switch finish {
			case "external":
				external.Set(true)
			case "close":
				open.Set(false)
			case "unmount":
				shown.Set(false)
			}
			tt.Frame()
			if old.ctx.Err() == nil {
				t.Fatal("obsolete search was not cancelled")
			}
			old.post(choiceSearchResult{ticket: old.ticket, key: old.key, indices: []int{0}})
			tt.Advance(20 * time.Millisecond)
			if finish == "replace" {
				tt.Key(0, ui.KeyEnter)
				if calls != 0 {
					t.Fatal("stale publication activated")
				}
			}
			held.release()
			waitChoiceWorker(t, held.worker)
			deadline := time.Now().Add(5 * time.Second)
			for (finish == "replace" || finish == "external") && !tt.HasText("New") && time.Now().Before(deadline) {
				tt.Advance(20 * time.Millisecond)
				time.Sleep(time.Millisecond)
			}
			if finish == "replace" || finish == "external" {
				tt.Key(0, ui.KeyEnter)
				if calls != 1 || selected != "new" {
					t.Fatal("fresh action", calls, selected, tt.Texts())
				}
			} else if tt.HasText("Old") || tt.HasText("New") || calls != 0 {
				t.Fatal("finished search restored removed content")
			}
			clean(t, tt)
		})
	}
}
