package app

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcase/preview"
	site "github.com/josexy/nuxt-ui-go/internal/website"
)

func start(t *testing.T, id string) (*App, *ui.Tester) {
	t.Helper()
	a := New(site.NewCatalog(), site.Manifest{Base: "/", MyGo: "test"}, site.Route{ID: id, Lang: site.English}, "light", Host{})
	tt := ui.NewTester(a.View, 1440, 960)
	t.Cleanup(tt.Close)
	return a, tt
}

func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u, w, s, d := tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.DisposedMemos(); len(u)+len(w)+len(s)+len(d) > 0 {
		t.Fatalf("untracked %v, owned writes %v, static effects %v, disposed %v", u, w, s, d)
	}
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestEditingAcrossNavigation(t *testing.T) {
	a, tt := start(t, "button")
	p := a.page.Peek()
	click(t, tt, "Save changes")
	a.quick(p, "label", "Publish")()
	a.primary.Set("black")
	a.mode.Set("dark")
	a.Navigate(a.Route.Peek().OtherLanguage())
	tt.Frame()
	if !tt.HasText("Publish") || !tt.HasText("Clicked 1 times") || !tt.HasText("实时预览") {
		t.Fatal("lost example on language switch")
	}
	a.goTo("input")
	tt.Frame()
	in := a.page.Peek()
	click(t, tt, "Project name")
	tt.Type("draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	a.quick(in, "placeholder", "Enter a name")()
	a.Navigate(a.Route.Peek().OtherLanguage())
	tt.Frame()
	if !tt.Focused("Project name") {
		t.Error("focus lost")
	}
	tt.Type("updated")
	if !tt.HasText("Value: updated") {
		t.Fatal("selection lost")
	}
	a.goTo("button")
	tt.Frame()
	if !tt.HasText("Publish") || !tt.HasText("Clicked 0 times") {
		t.Fatal("expected a fresh example with saved settings")
	}
	click(t, tt, "Reset")
	if !tt.HasText("Save changes") || a.primary.Peek() != "black" {
		t.Fatal("reset scope")
	}
	a.goTo("input")
	tt.Frame()
	if a.page.Peek().valid.Values["placeholder"] != "Enter a name" || tt.HasText("Value: updated") {
		t.Fatal("settings or application draft")
	}
	clean(t, tt)
}

func TestRetryOnlyExample(t *testing.T) {
	a, tt := start(t, "button")
	p := a.page.Peek()
	a.quick(p, "label", "Publish")()
	tt.Frame()
	before, ok := tt.Find("Parameters")
	if !ok {
		t.Fatal("missing parameter section")
	}
	a.factory = func(string) (preview.Example, error) { return nil, errors.New("unavailable") }
	a.restart(p, false)
	tt.Frame()
	failed, _ := tt.Find("Parameters")
	if !tt.HasText("Retry") || ui.Untrack(p.canCopy) || math.Abs(float64(failed.Y-before.Y)) > .01 {
		t.Fatal("failure layout", before, failed)
	}
	a.factory = preview.New
	click(t, tt, "Retry")
	after, _ := tt.Find("Parameters")
	if math.Abs(float64(after.Y-before.Y)) > .01 || !tt.HasText("Publish") || a.page.Peek() != p || !ui.Untrack(p.canCopy) {
		t.Fatal("preview failed to recover")
	}
	clean(t, tt)
}

func TestEditConfirmation(t *testing.T) {
	a, tt := start(t, "button")
	p := a.page.Peek()
	old := a.quick(p, "label", "Old")
	apply := a.quick(p, "label", "New")
	old()
	if ui.Untrack(p.canCopy) || !p.pending.Peek() {
		t.Fatal("early copy")
	}
	apply()
	old()
	tt.Frame()
	valid := p.program.Peek()
	if !ui.Untrack(p.canCopy) || !tt.HasText("New") || !strings.Contains(valid.source, "New") || !strings.Contains(valid.snippet, "New") {
		t.Fatal("confirmed values diverged")
	}
	a.source = func(showcase.Demo, showcase.Settings) (string, string, error) {
		return "", "", errors.New("source failed")
	}
	a.quick(p, "label", "Broken")()
	tt.Frame()
	if p.program.Peek() != valid || p.problem.Peek() != "source failed" || ui.Untrack(p.canCopy) || !tt.HasText("New") {
		t.Fatal("source error replaced preview")
	}
	a.source = showcase.Demo.Source
	a.quick(p, "label", strings.Repeat("a", 2100))()
	tt.Frame()
	if p.problem.Peek() == "" || p.program.Peek() != valid || ui.Untrack(p.canCopy) {
		t.Fatal("invalid setting")
	}
	a.goTo("badge")
	tt.Frame()
	a.goTo("button")
	tt.Frame()
	p = a.page.Peek()
	if ui.Untrack(p.canCopy) || !tt.HasText("New") || p.problem.Peek() == "" {
		t.Fatal("lost invalid draft")
	}
	a.quick(p, "label", "Fixed")()
	tt.Frame()
	if !ui.Untrack(p.canCopy) || !tt.HasText("Fixed") {
		t.Fatal("not corrected")
	}
	late := a.quick(p, "label", "Stale")
	a.restart(p, true)
	late()
	tt.Frame()
	if !tt.HasText("Save changes") || !ui.Untrack(p.canCopy) {
		t.Fatal("reset overwritten")
	}
	clean(t, tt)
}

func TestModalInWebsite(t *testing.T) {
	a, tt := start(t, "modal")
	p := a.page.Peek()
	a.quick(p, "dismissible", false)()
	a.quick(p, "closeButton", false)()
	tt.Frame()
	click(t, tt, "Open dialog")
	tt.Advance(time.Second)
	click(t, tt, "Project name")
	tt.Type("Scoped")
	tt.Key(0, ui.KeyEscape)
	tt.ClickAt(ui.Point{X: 60, Y: 30})
	tt.Advance(time.Second)
	input, ok := tt.AccessNamed("Project name")
	if !ok || !tt.Focused("Project name") || input.Value != "Scoped" || a.Route.Peek().ID != "modal" {
		t.Fatal("dismissal bypassed", input)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Save") {
		t.Fatal("missing finish action")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !tt.Focused("Open dialog") {
		t.Fatal("focus did not return")
	}
	// Compare the returned ring with the known keyboard indicator after
	// recording the actual sequence, never requesting focus before that.
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Advance(time.Second)
	actual := tt.Image().Pix
	if err := tt.Focus("Open dialog"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !bytes.Equal(actual, tt.Image().Pix) {
		t.Error("return left the keyboard ring hidden")
	}
	clean(t, tt)
}
