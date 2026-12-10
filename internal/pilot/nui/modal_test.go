package nui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// modalView is a window with a button opening a settings modal holding a
// text input whose draft lives in the modal.
func modalView(config any, open *ui.Signal[bool], o func() ModalOptions) func() {
	return func() {
		var theme Theme
		switch c := config.(type) {
		case AppConfig:
			theme = App(c)
		case *ui.Signal[AppConfig]:
			theme = App(c)
		}
		Button(theme, "Open", ButtonOptions{}).OnClick(func() { open.Set(true) })
		Modal(theme, open, o, func() {
			draft := ui.NewSignal("")
			ui.TextInput(draft).Label("Name")
		})
	}
}

func TestModalOpensAndCloses(t *testing.T) {
	open := ui.NewSignal(false)
	closes := 0
	tt := ui.NewTester(modalView(DefaultApp(), open, func() ModalOptions {
		return ModalOptions{Title: "Settings", OnClose: func() { closes++ }}
	}), 640, 480)
	t.Cleanup(tt.Close)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a, ok := tt.AccessByRole(ui.RoleDialog, "Settings"); !ok {
		t.Fatalf("no dialog: %+v", a)
	}
	// The first focusable element inside takes the focus: the close button.
	if !tt.Focused("Close Settings") {
		t.Error("the dialog did not take the focus")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open.Peek() || closes != 1 {
		t.Errorf("Escape: open %v, closes %d", open.Peek(), closes)
	}
	if !tt.Focused("Open") {
		t.Error("the focus did not come back")
	}
	// The close button, named after the modal.
	_ = tt.Click("Open")
	tt.Advance(time.Second)
	if err := tt.Click("Close Settings"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if open.Peek() || closes != 2 {
		t.Errorf("close button: open %v, closes %d", open.Peek(), closes)
	}
	clean(t, tt)
}

// A modal that is not dismissible refuses Escape and keeps what it shows:
// the draft typed in it, and its elements.
func TestModalRefusesDismissal(t *testing.T) {
	open := ui.NewSignal(true)
	prevented := 0
	tt := ui.NewTester(modalView(DefaultApp(), open, func() ModalOptions {
		return ModalOptions{Title: "Unsaved", Dismissible: Set(false), OnClosePrevent: func() { prevented++ }}
	}), 640, 480)
	t.Cleanup(tt.Close)
	tt.Advance(time.Second)
	if err := tt.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Ada")
	before := tt.Stats()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !open.Peek() || prevented != 1 {
		t.Fatalf("open %v, prevented %d", open.Peek(), prevented)
	}
	if a, _ := tt.AccessNamed("Name"); a.Value != "Ada" {
		t.Errorf("the draft went: %+v", a)
	}
	if made := tt.Stats().Made - before.Made; made != 0 {
		t.Errorf("refusing made %d nodes", made)
	}
	// The app still closes it.
	open.Set(false)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Unsaved"); ok {
		t.Error("the app could not close it")
	}
	clean(t, tt)
}

// The close button's name is a message: it follows the language, and a
// title that changes, in place.
func TestModalFollowsLanguageAndTitle(t *testing.T) {
	open := ui.NewSignal(true)
	title := ui.NewSignal("Settings")
	tt := ui.NewTester(modalView(DefaultApp(), open, func() ModalOptions {
		return ModalOptions{Title: title.Get()}
	}), 640, 480)
	t.Cleanup(tt.Close)
	tt.Advance(time.Second)
	before := tt.Stats()
	tt.SetLocale("zh-Hans")
	if _, ok := tt.AccessNamed("关闭Settings"); !ok {
		t.Errorf("close in Chinese: %q", tt.Texts())
	}
	title.Set("Profile")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Profile"); !ok || !tt.HasExactText("Profile") {
		t.Errorf("title: %q", tt.Texts())
	}
	if _, ok := tt.AccessNamed("关闭Profile"); !ok {
		t.Error("the close button kept the old title")
	}
	if made := tt.Stats().Made - before.Made; made != 0 {
		t.Errorf("language and title made %d nodes", made)
	}
	clean(t, tt)
}

// The panel scales in at Full and shows at once when animations are off.
func TestModalMotion(t *testing.T) {
	for _, tc := range []struct {
		name      string
		config    AppConfig
		animating bool
	}{
		{"full", DefaultApp(), true},
		{"off", AppConfig{DisableAnimations: true}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(modalView(tc.config, open, func() ModalOptions { return ModalOptions{Title: "Settings"} }), 640, 480)
			t.Cleanup(tt.Close)
			open.Set(true)
			tt.Frame()
			if tt.Animating() != tc.animating {
				t.Errorf("animating %v, want %v", tt.Animating(), tc.animating)
			}
			clean(t, tt)
		})
	}
}
