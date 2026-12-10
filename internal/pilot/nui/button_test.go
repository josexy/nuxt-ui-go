package nui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// A change of appearance restyles a button in place: nothing is made anew.
func TestButtonFollowsAppearance(t *testing.T) {
	tt := ui.NewTester(func() {
		theme := App(DefaultApp())
		Button(theme, "Save", ButtonOptions{})
	}, 240, 80)
	t.Cleanup(tt.Close)
	p := edge(t, tt, "Save")
	if got, want := pixel(tt, p), Light().Primary; !near(got, want) {
		t.Fatalf("light: %v, want %v", got, want)
	}
	before := tt.Stats()
	tt.SetDark(true)
	tt.Advance(time.Second)
	if got, want := pixel(tt, p), Dark().Primary; !near(got, want) {
		t.Errorf("dark: %v, want %v", got, want)
	}
	if made := tt.Stats().Made - before.Made; made != 0 {
		t.Errorf("the appearance made %d nodes", made)
	}
	clean(t, tt)
}

// A configuration given as a signal restyles in place too: a palette the
// settings change, or the mode forced over the system's appearance.
func TestButtonFollowsConfig(t *testing.T) {
	config := ui.NewSignalFunc(DefaultApp(), nil)
	tt := ui.NewTester(func() {
		theme := App(config)
		Button(theme, "Save", ButtonOptions{})
	}, 240, 80)
	t.Cleanup(tt.Close)
	p := edge(t, tt, "Save")
	before := tt.Stats()
	config.Update(func(a AppConfig) AppConfig {
		pal := DefaultPalettes()
		pal.Primary = RedPalette()
		a.Light = NewTokens(false, pal)
		return a
	})
	tt.Advance(time.Second)
	if got, want := pixel(tt, p), RedPalette().Shade(500); !near(got, want) {
		t.Errorf("red primary: %v, want %v", got, want)
	}
	config.Update(func(a AppConfig) AppConfig { a.Mode = DarkMode; return a })
	tt.Advance(time.Second)
	if got, want := pixel(tt, p), Dark().Primary; !near(got, want) {
		t.Errorf("forced dark: %v, want %v", got, want)
	}
	if made := tt.Stats().Made - before.Made; made != 0 {
		t.Errorf("the configuration made %d nodes", made)
	}
	clean(t, tt)
}

// States are style attributes: hover and keyboard focus need no binding.
func TestButtonStates(t *testing.T) {
	tt := ui.NewTester(func() {
		theme := App(DefaultApp())
		Button(theme, "Save", ButtonOptions{Variant: Outline})
	}, 240, 80)
	t.Cleanup(tt.Close)
	light := Light()
	p := edge(t, tt, "Save")
	if got, want := pixel(tt, p), light.Background; !near(got, want) {
		t.Fatalf("rest: %v, want %v", got, want)
	}
	bindings := tt.Stats().Bindings
	if err := tt.Hover("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if got, want := pixel(tt, p), over(light.Primary.Alpha(.10), light.Background); !near(got, want) {
		t.Errorf("hover: %v, want %v", got, want)
	}
	if n := tt.Stats().Bindings - bindings; n != 0 {
		t.Errorf("hovering ran %d bindings", n)
	}
	clean(t, tt)
}

// Options given as a function follow what it reads: loading disables the
// button and shows a turning icon, and only that icon is made.
func TestButtonReactiveOptions(t *testing.T) {
	loading := ui.NewSignal(false)
	label := ui.NewSignal("Save")
	clicks := 0
	tt := ui.NewTester(func() {
		theme := App(DefaultApp())
		Button(theme, label, func() ButtonOptions {
			return ButtonOptions{Loading: loading.Get(), Leading: lucide.Check()}
		}).OnClick(func() { clicks++ })
	}, 240, 80)
	t.Cleanup(tt.Close)
	if err := tt.Click("Save"); err != nil || clicks != 1 {
		t.Fatalf("click: %v, clicks %d", err, clicks)
	}
	before := tt.Stats()
	loading.Set(true)
	tt.Frame()
	if a, ok := tt.AccessNamed("Save"); !ok || !a.Disabled {
		t.Errorf("loading button: %+v", a)
	}
	if a, _ := tt.AccessNamed("Save"); !a.Busy {
		t.Error("a loading button is not busy")
	}
	if made := tt.Stats().Made - before.Made; made != 1 {
		t.Errorf("loading made %d nodes, want the icon", made)
	}
	_ = tt.Click("Save")
	if clicks != 1 {
		t.Errorf("a loading button took a click")
	}
	label.Set("Saving")
	tt.Frame()
	if !tt.HasExactText("Saving") {
		t.Errorf("label: %q", tt.Texts())
	}
	tt.Advance(2 * Light().Motion.Spin)
	if !tt.Animating() {
		t.Error("the loading icon stopped")
	}
	clean(t, tt)
}

// Slots are style attributes over nui's look, states included.
func TestButtonSlots(t *testing.T) {
	red := RedPalette().Shade(500)
	tt := ui.NewTester(func() {
		theme := App(DefaultApp())
		Button(theme, "Delete", ButtonOptions{Decoration: Decoration{UI: Styles{Root: {Background: Set(red)}}}})
	}, 240, 80)
	t.Cleanup(tt.Close)
	p := edge(t, tt, "Delete")
	if got := pixel(tt, p); !near(got, red) {
		t.Fatalf("rest: %v, want %v", got, red)
	}
	_ = tt.Hover("Delete")
	tt.Advance(Light().Motion.Transition * 2)
	// A UI override wins in every state, as it did before 1.0.
	if got := pixel(tt, p); !near(got, red) {
		t.Errorf("hover: %v, want %v", got, red)
	}
	clean(t, tt)
}

func TestIconButtonNeedsLabel(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	tt := ui.NewTester(func() {
		Button(App(DefaultApp()), "", ButtonOptions{Leading: lucide.X()})
	}, 100, 100)
	tt.Close()
}
