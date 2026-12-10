package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDemo(t *testing.T) {
	m := newModel()
	tt := ui.NewTester(m.view, 760, 620)
	t.Cleanup(tt.Close)
	if err := tt.Click("Save"); err != nil || m.saves.Peek() != 1 || !tt.HasText("Saved 1 times") {
		t.Errorf("save: %v, %d, %q", err, m.saves.Peek(), tt.Texts())
	}
	if err := tt.Click("Dark"); err != nil || m.config.Peek().Mode != 2 {
		t.Errorf("dark: %v", err)
	}
	if err := tt.Click("Settings…"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); !ok {
		t.Error("no settings dialog")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("owned writes: %v", w)
	}
}

// TestRender writes the showcase, light, dark and with the modal open, to
// the directory NUI_PILOT_RENDER names, for comparing with the same view
// before MyGo 1.0.
func TestRender(t *testing.T) {
	dir := os.Getenv("NUI_PILOT_RENDER")
	if dir == "" {
		t.Skip("NUI_PILOT_RENDER is not set")
	}
	for _, tc := range []struct {
		name       string
		dark, open bool
	}{{"light", false, false}, {"dark", true, false}, {"modal", false, true}} {
		m := newModel()
		m.open.Set(tc.open)
		tt := ui.NewTesterWith(m.showcasePage, 760, 420, ui.TesterOptions{Dark: tc.dark})
		tt.SetScale(2)
		tt.Advance(time.Second)
		f, err := os.Create(filepath.Join(dir, "after-"+tc.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		tt.Close()
	}
}
