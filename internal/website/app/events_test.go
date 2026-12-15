package app

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	site "github.com/josexy/nuxt-ui-go/internal/website"
)

func TestEvents(t *testing.T) {
	a, tt := start(t, "input")
	var spoken []string
	a.Host.Announce = func(msg string) {
		if msg != "" {
			spoken = append(spoken, msg)
		}
	}
	p := a.page.Peek()
	draft := p.draft.Peek()
	draft.Options = map[string]any{"InputOptions": map[string]any{"OnChange": map[string]any{"mode": "record"}}}
	a.edit(p, draft)()
	tt.Frame()
	click(t, tt, "Project name")
	for _, s := range "123456" {
		tt.Type(string(s))
		tt.Frame()
	}
	events := p.events.Peek()
	if len(spoken) != 6 || len(events) != 5 || !strings.Contains(events[0], "123456") || !strings.Contains(events[4], "(12)") || !strings.Contains(p.program.Peek().source, "fmt.Println") {
		t.Fatal(spoken, events, p.problem.Peek())
	}
	activate(t, tt, "Clear")
	if len(p.events.Peek()) != 0 {
		t.Fatal("clear failed")
	}
	clean(t, tt)
}

func TestEventFromWorker(t *testing.T) {
	a := New(site.NewCatalog(), site.Manifest{}, site.Route{Lang: site.English, ID: "input"}, "light", Host{})
	var posted func(string, []string)
	var spoken []string
	a.Host.Announce = func(s string) {
		if s != "" {
			spoken = append(spoken, s)
		}
	}
	p := a.page.Peek()
	tt := ui.NewTester(func() { a.View(); posted = a.receiver(ui.Current(), p, p.active.Peek()) }, 1300, 880)
	defer tt.Close()
	send := func(i int) {
		done := make(chan struct{})
		go func() { posted("Worker", []string{fmt.Sprint(i)}); close(done) }()
		<-done
	}
	send(1)
	tt.Frame()
	if !slices.Equal(spoken, []string{"Worker(1)"}) {
		t.Fatal(spoken)
	}
	send(2)
	a.clearEvents(p)
	tt.Frame()
	send(3)
	a.restart(p, true)
	tt.Frame()
	a.goTo("button")
	send(4)
	tt.Frame()
	if len(spoken) != 1 || len(p.events.Peek()) > 0 || len(a.page.Peek().events.Peek()) > 0 {
		t.Fatal("stale event", spoken)
	}
	clean(t, tt)
}

func TestOverlayExits(t *testing.T) {
	for _, tc := range []struct{ id, binding, trigger, editor string }{
		{"drawer", "DrawerOptions", "Open drawer", "Drawer draft"},
		{"slideover", "SlideoverOptions", "Open panel", "Panel draft"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			a, tt := start(t, tc.id)
			p := a.page.Peek()
			draft := p.draft.Peek()
			draft.Options = map[string]any{tc.binding: map[string]any{"CloseButton": false, "Dismissible": false}}
			a.edit(p, draft)()
			tt.Frame()
			if p.problem.Peek() != "" {
				t.Fatal(p.problem.Peek())
			}
			click(t, tt, tc.trigger)
			tt.Advance(time.Second)
			click(t, tt, tc.editor)
			tt.Type("test")
			tt.Key(0, ui.KeyEscape)
			if !tt.Focused(tc.editor) {
				t.Fatal("focus lost")
			}
			activate(t, tt, "Done")
			if !tt.Focused(tc.trigger) {
				t.Fatal("focus not returned")
			}
			click(t, tt, tc.trigger)
			tt.Advance(time.Second)
			a.Restore(a.Route.Peek().Page("button"))
			tt.Advance(time.Second)
			click(t, tt, "Save changes")
			if !tt.HasText("Clicked 1 times") || tt.HasText(tc.editor) {
				t.Fatal("stale layer")
			}
			clean(t, tt)
		})
	}
	a, tt := start(t, "command-palette")
	p := a.page.Peek()
	for _, bad := range []map[string]any{{"CloseButton": false}, {"Close": map[string]any{"Disabled": true}}, {"Close": map[string]any{"Loading": true}}} {
		valid := p.program.Peek()
		bad["Dismissible"] = false
		draft := p.draft.Peek()
		draft.Options = map[string]any{"CommandPaletteOptions": map[string]any{"Modal": bad}}
		a.edit(p, draft)()
		tt.Frame()
		if ui.Untrack(p.canCopy) || p.program.Peek() != valid || p.problem.Peek() != a.Route.Peek().Text("exitRequired") {
			t.Fatal("accepted locked palette", bad, p.problem.Peek())
		}
	}
	clean(t, tt)
}

func TestHostedToast(t *testing.T) {
	a, tt := start(t, "toast")
	p := a.page.Peek()
	a.quick(p, "persistent", true)()
	tt.Frame()
	click(t, tt, "Show notification")
	tt.Advance(time.Second)
	first, ok := tt.Find("Undo")
	if !ok {
		t.Fatal("missing toast")
	}
	a.quick(p, "position", "top-left")()
	tt.Advance(time.Second)
	moved, ok := tt.Find("Undo")
	if !ok || moved.X >= first.X || moved.Y >= first.Y {
		t.Fatal(first, moved)
	}
	click(t, tt, "Undo")
	tt.Advance(time.Second)
	if !tt.HasText("Published: 1 · Actions: 1 · Closed: 1") {
		t.Fatal("wrong callbacks")
	}
	click(t, tt, "Show notification")
	tt.Advance(time.Second)
	a.Restore(a.Route.Peek().Page("input"))
	tt.Advance(time.Second)
	if _, ok := tt.Find("Undo"); ok {
		t.Fatal("persistent toast still mounted")
	}
	click(t, tt, "Project name")
	tt.Type("test")
	if !tt.HasText("Value: test") {
		t.Fatal("next page not interactive")
	}
	clean(t, tt)
}

func TestEveryVisit(t *testing.T) {
	a, tt := start(t, "")
	for _, d := range a.Demos {
		t.Run(d.ID, func(t *testing.T) {
			a.goTo(d.ID)
			tt.Frame()
			p := a.page.Peek()
			if p.active.Peek().err != nil || !ui.Untrack(p.canCopy) {
				t.Fatal(p.problem.Peek())
			}
			initial := p.active.Peek()
			for _, c := range d.Controls {
				if c.Kind == "boolean" {
					a.quick(p, c.Key, !c.Default.(bool))()
					break
				}
				if c.Kind == "select" && len(c.Choices) > 1 {
					a.quick(p, c.Key, c.Choices[1].Value)()
					break
				}
			}
			a.primary.Set("black")
			tt.Frame()
			if p.active.Peek() != initial || p.valid.Primary != "black" {
				t.Fatal("edit remounted example")
			}
			tt.Resize(360, 812)
			tt.Frame()
			a.restart(p, true)
			tt.Frame()
			if p.active.Peek() == initial || !ui.Untrack(p.canCopy) {
				t.Fatal("reset failed")
			}
			a.goTo("")
			tt.Frame()
			a.primary.Set("green")
			a.goTo(d.ID)
			tt.Frame()
			if a.page.Peek() == p || a.page.Peek().active.Peek().err != nil {
				t.Fatal("did not revisit")
			}
			tt.Resize(1440, 960)
			tt.Frame()
			clean(t, tt)
		})
		if t.Failed() {
			return
		}
	}
}

func TestRemoteResultsAcrossVisits(t *testing.T) {
	a, tt := start(t, "select-menu")
	p := a.page.Peek()
	a.quick(p, "remote", true)()
	tt.Frame()
	click(t, tt, "Remote options")
	tt.Type("old")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("new")
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "Complete stale request")
	if !tt.HasText("Stale result rejected") {
		t.Fatal("stale selection")
	}
	click(t, tt, "Complete current request")
	click(t, tt, "Remote options")
	tt.Advance(time.Second)
	if !tt.HasText("Result: new") {
		t.Fatal("current result missing")
	}
	tt.Type("later")
	a.goTo("tree")
	tt.Frame()
	click(t, tt, "Remote files")
	tt.Advance(time.Second)
	a.restart(a.page.Peek(), true)
	tt.Advance(3 * time.Second)
	if slices.Contains(tt.Texts(), "downloaded.go") {
		t.Fatal("canceled tree result")
	}
	click(t, tt, "Remote files")
	a.goTo("select-menu")
	tt.Advance(3 * time.Second)
	if tt.HasText("Result: later") || slices.Contains(tt.Texts(), "downloaded.go") {
		t.Fatal("late response")
	}
	clean(t, tt)
}
func TestTableResizeAndSelection(t *testing.T) {
	a, tt := start(t, "table")
	click(t, tt, "Documentation")
	project := func() ui.Rect {
		for _, cell := range tt.AccessAll() {
			if cell.Role == ui.RoleColumnHeader && strings.HasPrefix(cell.Name, "Project") {
				return cell.Bounds
			}
		}
		t.Fatal("project column missing")
		return ui.Rect{}
	}
	before := project()
	edge := ui.Point{X: before.X + before.W - 1, Y: before.Y + before.H/2}
	tt.Drag(edge, ui.Point{X: edge.X + 38, Y: edge.Y})
	if project().W <= before.W {
		t.Error("drag did not resize", before, project())
	}
	a.mode.Set("dark")
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleRow, "Documentation"); !ok || !row.Selected {
		t.Fatal("selection lost")
	}
	clean(t, tt)
}

func TestTabsListStyleAndCallback(t *testing.T) {
	a, tt := start(t, "tabs")
	p := a.page.Peek()
	draft := p.draft.Peek()
	draft.Options = map[string]any{
		"TabsItems": []any{map[string]any{"ID": "overview"}, map[string]any{"ID": "settings", "Label": "Publish"}},
		"TabsOptions": map[string]any{
			"Slots":    map[string]any{"indicator": map[string]any{"Background": "Info"}},
			"OnChange": map[string]any{"mode": "record"},
		},
	}
	a.edit(p, draft)()
	tt.Frame()
	if !ui.Untrack(p.canCopy) {
		t.Fatal(p.problem.Peek())
	}
	for _, part := range []string{"Publish", "t.Info", "fmt.Println"} {
		if !strings.Contains(p.program.Peek().source, part) {
			t.Errorf("missing %s", part)
		}
	}
	click(t, tt, "Publish")
	tt.Advance(time.Second)
	if !tt.HasText("Project settings") || !slices.Equal(p.events.Peek(), []string{"TabsOptions.OnChange(settings)"}) {
		t.Fatal(p.events.Peek())
	}
	clean(t, tt)
}
