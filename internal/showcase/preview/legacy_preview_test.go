//go:build nui_legacy

package preview

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// These tests return as Modal and Popover migrate.

func TestDialogKeyboardAndRemount(t *testing.T) {
	demo, _ := showcase.Find("modal")
	cfg, _ := demo.Normalize(showcase.Config{})
	example, _ := New("modal")
	defer func() { example.Dispose() }()
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, cfg.Theme())
		ui.Column(c).Fill().Padding(24).Children(func() { example.View(c, theme, cfg) })
	}, 760, 480)
	if err := tt.Click("Open dialog"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Project name"); !ok {
		t.Fatal("dialog did not open")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.Find("Project name"); ok {
		t.Fatal("Escape did not dismiss dialog")
	}
	example.Dispose()
	example, _ = New("modal")
	tt.Frame()
	if err := tt.Click("Open dialog"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Project name"); !ok {
		t.Fatal("remounted dialog failed")
	}
}

func TestPopoverClickDismissAndRemount(t *testing.T) {
	demo, _ := showcase.Find("popover")
	cfg, _ := demo.Normalize(showcase.Config{})
	example, _ := New("popover")
	defer func() { example.Dispose() }()
	tt := ui.NewTester(func(c *ui.Context) {
		app := cfg.Theme()
		app.Light.Motion.Reduce = true
		app.Dark.Motion.Reduce = true
		theme := nui.App(c, app)
		ui.Column(c.Key("preview")).Fill().Padding(24).Gap(16).Children(func() { example.View(c, theme, cfg) })
	}, 760, demo.Height)
	visible := func(want bool) {
		t.Helper()
		tt.Frame()
		if _, found := tt.Find("Additional information"); found != want {
			t.Fatalf("popover visible = %v, want %v", found, want)
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	visible(false)
	click("Open details")
	visible(true)
	cfg.Values["dismissible"] = false
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	visible(true)
	click("Close")
	visible(false)
	cfg.Values["dismissible"] = nil
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	visible(true)
	tt.Key(0, ui.KeyEscape)
	visible(false)
	click("Open details")
	visible(true)
	tt.ClickAt(720, 380)
	visible(false)
	example.Dispose()
	example, _ = New("popover")
	tt.Frame()
	click("Open details")
	visible(true)
}
