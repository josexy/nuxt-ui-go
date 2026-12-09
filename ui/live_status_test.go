package nui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A status changed in place is read once, and siblings coming and going
// before it neither make it anew nor have it read again.
func TestStatusTextKeepsIdentity(t *testing.T) {
	text := ui.NewSignal("Saved 1 file")
	banner := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Show(banner.Get, func() { ui.Text("Banner") })
			statusText(text.Get)
		})
	}, 240, 120)
	t.Cleanup(tt.Close)
	tt.UseScreenReader()
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Errorf("a status shown read %q", got)
	}
	text.Set("Saved 2 files")
	tt.Frame()
	if got := tt.Announcements(); !slices.Equal(got, []string{"Saved 2 files"}) {
		t.Errorf("changed status read %q, want it once", got)
	}
	made := tt.Stats().Made
	banner.Set(true)
	tt.Frame()
	banner.Set(false)
	tt.Frame()
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Errorf("an unchanged status was read again: %q", got)
	}
	if n := tt.Stats().Made - made; n != 1 {
		t.Errorf("the banner made %d nodes; the status must keep its own", n)
	}
	if !tt.HasExactText("Saved 2 files") {
		t.Error("the status went")
	}
}

// An empty persistent status takes no room and is read when a message
// fills it.
func TestPersistentStatusText(t *testing.T) {
	text := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Text("Above")
			persistentStatusText(text.Get)
			ui.Text("Below")
		})
	}, 240, 120)
	t.Cleanup(tt.Close)
	tt.UseScreenReader()
	tt.Frame()
	above, _ := tt.Find("Above")
	below, _ := tt.Find("Below")
	if below.Y != above.Y+above.H {
		t.Errorf("the empty status took room: Above %v, Below %v", above, below)
	}
	text.Set("Uploading 2 files")
	tt.Frame()
	if got := tt.Announcements(); !slices.Equal(got, []string{"Uploading 2 files"}) {
		t.Errorf("read %q, want the message once", got)
	}
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Errorf("read again: %q", got)
	}
	if moved, _ := tt.Find("Below"); moved.Y <= below.Y {
		t.Errorf("the message took no room: %v", moved)
	}
}

// A transient message is announced each time it starts showing, not as its
// text changes while it shows nor as it clears.
func TestAnnounceShown(t *testing.T) {
	show := ui.NewSignal(false)
	text := ui.NewSignal("Searching")
	var shown func() bool
	tt := ui.NewTester(func() {
		shown = announceShown(show.Get, text.Get)
		ui.Show(func() bool { return shown() }, func() { ui.Text(text.Get) })
	}, 240, 120)
	t.Cleanup(tt.Close)
	tt.UseScreenReader()
	tt.Frame()
	step := func(name string, fn func(), want ...string) {
		t.Helper()
		fn()
		tt.Frame()
		if got := tt.Announcements(); !slices.Equal(got, want) {
			t.Errorf("%s: read %q, want %q", name, got, want)
		}
	}
	step("show", func() { show.Set(true) }, "Searching")
	if !shown() || !tt.HasExactText("Searching") {
		t.Error("the message does not show")
	}
	step("change while shown", func() { text.Set("Searching 3 sources") })
	step("hide", func() { show.Set(false) })
	step("empty text", func() { text.Set(""); show.Set(true) })
	if shown() {
		t.Error("an empty message shows")
	}
	step("show again", func() { text.Set("Searching again") }, "Searching again")
}
