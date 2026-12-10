package nui

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The box toggles the app's signal on click and Space, OnChange hears the
// user only, and the value restyles the box without making it anew.
func TestCheckboxToggles(t *testing.T) {
	value := ui.NewSignal(false)
	var changes []bool
	tt := ui.NewTester(func() {
		Checkbox(App(DefaultApp()), value, CheckboxOptions{Label: "Remember me", OnChange: func(v bool) { changes = append(changes, v) }})
	}, 320, 80)
	t.Cleanup(tt.Close)
	if err := tt.Click("Remember me"); err != nil {
		t.Fatal(err)
	}
	if !value.Peek() || !tt.Checked("Remember me") {
		t.Fatalf("click: value %v", value.Peek())
	}
	tt.Key(0, ui.KeySpace)
	if value.Peek() {
		t.Error("Space left it checked")
	}
	before := tt.Stats()
	value.Set(true) // the app's change: no OnChange
	tt.Frame()
	if !tt.Checked("Remember me") {
		t.Error("the app's value does not show")
	}
	if made := tt.Stats().Made - before.Made; made != 1 {
		t.Errorf("checking made %d nodes, want the check icon", made)
	}
	if !slices.Equal(changes, []bool{true, false}) {
		t.Errorf("OnChange heard %v", changes)
	}
	clean(t, tt)
}

// Options as a function follow the app's state: disabled while saving,
// invalid while the form says so.
func TestCheckboxReactiveOptions(t *testing.T) {
	value := ui.NewSignal(false)
	saving := ui.NewSignal(false)
	invalid := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Checkbox(App(DefaultApp()), value, func() CheckboxOptions {
			return CheckboxOptions{Label: "Terms", Disabled: saving.Get(), Invalid: invalid.Get()}
		})
	}, 320, 80)
	t.Cleanup(tt.Close)
	saving.Set(true)
	invalid.Set(true)
	tt.Frame()
	a, _ := tt.AccessNamed("Terms")
	if !a.Disabled || !a.Invalid {
		t.Errorf("terms: %+v", a)
	}
	_ = tt.Click("Terms")
	if value.Peek() {
		t.Error("a disabled box toggled")
	}
	clean(t, tt)
}

// The thumb slides to the end as the switch turns on, and back at the start
// right to left. Turning it does not make it anew.
func TestSwitchThumb(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Switch(App(DefaultApp()), on, SwitchOptions{Label: "Notifications"})
	}, 320, 80)
	t.Cleanup(tt.Close)
	r, ok := tt.Find("Notifications")
	if !ok {
		t.Fatal("no switch")
	}
	// MD: a 36 × 20 track holding a 16 DIP thumb, 2 DIPs in.
	end := ui.Point{X: r.X + 26, Y: r.Y + r.H/2}
	light := Light()
	if got := pixel(tt, end); !near(got, light.Accented) {
		t.Fatalf("off: %v, want the track %v", got, light.Accented)
	}
	before := tt.Stats()
	if err := tt.Click("Notifications"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if got := pixel(tt, end); !near(got, light.Background) {
		t.Errorf("on: %v, want the thumb %v", got, light.Background)
	}
	if made := tt.Stats().Made - before.Made; made != 0 {
		t.Errorf("turning on made %d nodes", made)
	}
	if !tt.Checked("Notifications") {
		t.Error("not checked")
	}
	clean(t, tt)
}

// A loading switch is disabled and shows a turning icon in its thumb.
func TestSwitchLoading(t *testing.T) {
	on := ui.NewSignal(true)
	loading := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Switch(App(DefaultApp()), on, func() SwitchOptions { return SwitchOptions{Label: "Sync", Loading: loading.Get()} })
	}, 320, 80)
	t.Cleanup(tt.Close)
	loading.Set(true)
	tt.Advance(100 * time.Millisecond)
	if a, _ := tt.AccessNamed("Sync"); !a.Disabled {
		t.Error("a loading switch is enabled")
	}
	if !tt.Animating() {
		t.Error("no turning icon")
	}
	clean(t, tt)
}
