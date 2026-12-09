//go:build nui_legacy

package nui_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestCommandPaletteRetainsResultsWhileSearching(t *testing.T) {
	for _, mode := range []string{"results", "empty", "custom empty"} {
		t.Run(mode, func(t *testing.T) {
			state := nui.CommandPaletteState{Open: true, Query: "old"}
			defer state.Close()
			var ticket nui.QueryTicket
			calls := 0
			options := nui.CommandPaletteOptions{
				Title: "Commands", SearchDelay: 150 * time.Millisecond,
				Search:             func(_ context.Context, next nui.QueryTicket, _, _ string) { ticket = next },
				OnSelect:           func(string) { calls++ },
				SearchInputOptions: &nui.InputOptions{Style: func(_, _, leading, _ ui.Element) { leading.Label("Search icon") }},
				Decoration: nui.Decoration{Style: func(slot nui.Slot, part ui.Element) {
					if slot == nui.Panel || slot == nui.EmptySlot {
						part.Label("Result content")
					}
				}},
			}
			if mode == "custom empty" {
				options.BuildEmpty = func(c *ui.Context, _ nui.Theme, query string) { ui.Text(c.Key("message"), "No matches for "+query) }
			}
			tt := ui.NewTester(func(c *ui.Context) {
				nui.CommandPalette(c.Key("commands"), nui.App(c, nui.AppConfig{DisableAnimations: true}), &state, options)
			}, 800, 700)
			var matches []nui.CommandMatch
			if mode == "results" {
				matches = []nui.CommandMatch{{Action: nui.CommandAction{ID: "old", Label: "Old command"}}}
			}
			if !state.Results.Complete(ticket, matches, nil) {
				t.Fatal("initial results rejected")
			}
			tt.Frame()
			pixels := func(label string) []byte {
				r := bounds(t, tt, label)
				area := image.Rect(0, 0, int(r.W), int(r.H))
				shot := image.NewRGBA(area)
				draw.Draw(shot, area, tt.Image(), image.Pt(int(r.X), int(r.Y)), draw.Src)
				return shot.Pix
			}
			content, icon := pixels("Result content"), pixels("Search icon")
			contentBounds, iconBounds := bounds(t, tt, "Result content"), bounds(t, tt, "Search icon")
			check := func(step string) {
				t.Helper()
				if !bytes.Equal(content, pixels("Result content")) || !bytes.Equal(icon, pixels("Search icon")) {
					t.Fatalf("%s: content changed=%v (%v -> %v), icon changed=%v (%v -> %v)", step, !bytes.Equal(content, pixels("Result content")), contentBounds, bounds(t, tt, "Result content"), !bytes.Equal(icon, pixels("Search icon")), iconBounds, bounds(t, tt, "Search icon"))
				}
				if !tt.Focused("Search Commands") || !state.Searching() {
					t.Fatalf("%s lost focus or the pending search", step)
				}
			}
			tt.Type("x")
			check("debounce")
			tt.Advance(150 * time.Millisecond)
			check("worker request")
			oldTicket := ticket
			tt.Type("y")
			check("second edit")
			tt.Advance(150 * time.Millisecond)
			check("second request")
			if state.Results.Complete(oldTicket, nil, nil) {
				t.Fatal("obsolete search replaced retained results")
			}
			options.Loading = true
			tt.Frame()
			if bytes.Equal(icon, pixels("Search icon")) || !bytes.Equal(content, pixels("Result content")) {
				t.Fatal("explicit loading must change only the input icon")
			}
			options.Loading = false
			tt.Frame()
			check("loading cleared")
			tt.Key(0, ui.KeyEnter)
			if mode == "results" {
				click(t, tt, "Old command")
				tt.Key(0, ui.KeyDown)
				tt.Key(0, ui.KeyEnter)
			}
			if calls != 0 || !state.Open {
				t.Fatal("retained command executed while searching")
			}
			if !state.Results.Complete(ticket, []nui.CommandMatch{{Action: nui.CommandAction{ID: "new", Label: "New command"}}}, nil) {
				t.Fatal("latest results rejected")
			}
			tt.Frame()
			if !tt.HasText("New command") || tt.HasText("Old command") {
				t.Fatal("new results did not replace retained content")
			}
			click(t, tt, "New command")
			if calls != 1 || state.Open {
				t.Fatal("current command did not execute exactly once")
			}
			state.Open = true
			state.Refresh()
			tt.Frame()
			if tt.HasText("New command") {
				t.Fatal("refresh retained invalidated commands")
			}
		})
	}
}

func TestCommandPaletteSearchKeepsLayoutStable(t *testing.T) {
	for _, test := range []struct {
		name        string
		size        nui.Size
		width       int
		height      int
		customEmpty bool
	}{
		{name: "default", width: 800, height: 700},
		{name: "large", size: nui.XL, width: 800, height: 700},
		{name: "narrow", width: 360, height: 480},
		{name: "custom empty", width: 800, height: 700, customEmpty: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := nui.CommandPaletteState{Open: true}
			defer state.Close()
			var ticket nui.QueryTicket
			calls, edits := 0, 0
			options := nui.CommandPaletteOptions{
				Title: "Commands", Size: test.size, SearchDelay: 150 * time.Millisecond,
				Search:             func(_ context.Context, next nui.QueryTicket, _, _ string) { ticket = next },
				OnSearchTermChange: func(string) { edits++ },
				OnSelect:           func(string) { calls++ },
				Modal:              nui.ModalOptions{Footer: func(c *ui.Context, _ nui.Theme) { ui.Text(c.Key("hint"), "Choose a command") }},
			}
			if test.customEmpty {
				options.BuildEmpty = func(c *ui.Context, _ nui.Theme, _ string) { ui.Text(c.Key("empty"), "Nothing found") }
			}
			tt := ui.NewTester(func(c *ui.Context) {
				nui.CommandPalette(c.Key("commands"), nui.App(c, nui.AppConfig{DisableAnimations: true}), &state, options)
			}, test.width, test.height)
			matches := []nui.CommandMatch{{Action: nui.CommandAction{ID: "first", Label: "First command"}}, {Action: nui.CommandAction{ID: "second", Label: "Second command"}}}
			complete := func(items []nui.CommandMatch, err error) {
				t.Helper()
				if !state.Results.Complete(ticket, items, err) {
					t.Fatal("current search result rejected")
				}
				tt.Frame()
			}
			complete(matches, nil)
			labels := []string{"Commands", "Search Commands", "Choose a command"}
			initial := make(map[string]ui.Rect, len(labels))
			for _, label := range labels {
				initial[label] = bounds(t, tt, label)
			}
			check := func(step string) {
				t.Helper()
				for _, label := range labels {
					if got := bounds(t, tt, label); got != initial[label] {
						t.Errorf("%s moved %s: got %v, want %v", step, label, got, initial[label])
					}
				}
				if !tt.Focused("Search Commands") {
					t.Fatalf("%s lost search focus", step)
				}
			}
			check("initial results")
			for _, query := range []string{"f", "fi"} {
				tt.Key(ui.Ctrl, ui.KeyA)
				tt.Type(query)
				check("debouncing " + query)
				tt.Key(0, ui.KeyEnter)
				if calls != 0 || !state.Searching() {
					t.Fatal("pending search activated a stale command")
				}
				tt.Advance(150 * time.Millisecond)
				check("searching " + query)
				complete(matches[:1], nil)
				check("results for " + query)
			}
			tt.Type("missing")
			tt.Advance(150 * time.Millisecond)
			complete(nil, nil)
			check("empty results")
			tt.Type("error")
			tt.Advance(150 * time.Millisecond)
			complete(nil, errors.New("Search unavailable"))
			check("failed search")
			if !tt.HasText("Search unavailable") {
				t.Fatal("search error was hidden")
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Key(0, ui.KeyBackspace)
			check("cleared search")
			tt.Advance(150 * time.Millisecond)
			complete(matches, nil)
			check("restored results")
			if state.Query != "" || edits != 5 {
				t.Fatalf("search edits: query=%q callbacks=%d", state.Query, edits)
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if calls != 1 || state.Open {
				t.Fatal("keyboard activation failed after searching")
			}
		})
	}
}
