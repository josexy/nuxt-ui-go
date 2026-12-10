package nui

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDiff(t *testing.T) {
	red, blue := s.RGB(255, 0, 0), s.RGB(0, 0, 255)
	base := part{Background: Set(red), Foreground: Set(blue), Radius: Set(float32(6)), BorderWidth: Set(float32(1)), BorderColor: Set(red)}
	if d := diff(base, base); !d.empty() {
		t.Errorf("a state like the base: %+v", d)
	}
	if d := diff(base, mergePart(base, part{})); !d.empty() {
		t.Errorf("a state that sets nothing: %+v", d)
	}
	d := diff(base, mergePart(base, part{Background: Set(blue), Foreground: Set(blue)}))
	if d != (part{Background: Set(blue)}) {
		t.Errorf("a new background: %+v, want only it", d)
	}
	// The shadow list is one property: a new border colour carries the
	// border width and every shadow with it.
	d = diff(base, mergePart(base, part{BorderColor: Set(blue), ring: Set(red)}))
	if d != (part{BorderWidth: Set(float32(1)), BorderColor: Set(blue), ring: Set(red)}) {
		t.Errorf("a new border colour: %+v", d)
	}
	// A state with no shadow over a base with one clears it.
	shadowed := part{Shadow: Set(ShadowTokens{Color: red, Blur: 4})}
	d = diff(shadowed, part{Background: Set(red)})
	if !d.Shadow.Set || d.Shadow.Value.Color != s.Transparent {
		t.Errorf("a shadow removed: %+v, want a transparent one", d)
	}
	if n := len(d.shadows()); n != 1 || d.shadows()[0].Color != s.Transparent {
		t.Errorf("the cleared shadow list: %+v", d.shadows())
	}
	// Per-corner radii replace Radius and are a property of their own.
	g := mergePart(base, part{corners: Set([4]float32{6, 0, 0, 6})})
	if d := diff(base, g); d != (part{corners: Set([4]float32{6, 0, 0, 6})}) {
		t.Errorf("group corners: %+v", d)
	}
}

// layered shows one 100 by 40 box named Box with look l and slot over, in a
// Tester at scale 1.
func layered(t *testing.T, l look, over s.Attr) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ui.ButtonBase().FocusRing(false).Label("Box").Style(s.Width(100), s.Height(40), l.attr(over))
	}, 200, 80)
	t.Cleanup(tt.Close)
	return tt
}

func colorAt(tt *ui.Tester, x, y int) color.RGBA { return tt.Image().RGBAAt(x, y) }

func is(got color.RGBA, want s.Color) bool {
	return nearColor(got, color.RGBA{want.R, want.G, want.B, 255})
}

// A look's states apply what they change of the base, and a slot's
// overrides win in every state it holds a constant for, while the
// properties it leaves keep their states.
func TestLookLayering(t *testing.T) {
	rest, hover, focus := s.RGB(200, 200, 200), s.RGB(0, 120, 0), s.RGB(0, 0, 200)
	warning, danger := s.RGB(250, 180, 0), s.RGB(220, 0, 0)
	l := look{
		base:   part{Background: Set(rest), Radius: Set(float32(8))},
		layers: interactive,
		states: []part{{Background: Set(hover)}, {Background: Set(hover)}, {Background: Set(focus)}},
	}
	for _, c := range []struct {
		name              string
		over              s.Attr
		atRest, atHover   s.Color
		atPress, atReturn s.Color
	}{
		{"no slot", s.Attr{}, rest, hover, hover, rest},
		{"a constant slot", s.Background(warning), warning, warning, warning, warning},
		{"a slot of another property", s.Radius(0), rest, hover, hover, rest},
		{"a slot with its own hover", s.Of(s.Background(warning), s.Hover(s.Background(danger))), warning, danger, hover, warning},
	} {
		t.Run(c.name, func(t *testing.T) {
			tt := layered(t, l, c.over)
			step := func(what string, want s.Color) {
				t.Helper()
				tt.Advance(time.Second)
				if got := colorAt(tt, 50, 20); !is(got, want) {
					t.Errorf("%s: %v, want %v", what, got, want)
				}
			}
			step("rest", c.atRest)
			tt.MoveTo(ui.Point{X: 50, Y: 20})
			step("hover", c.atHover)
			// Pressed comes after Hover in MyGo's order: nui's pressed look
			// wins over a slot's hover, as Tailwind's active: over hover:.
			tt.Press(ui.Point{X: 50, Y: 20}, 0)
			step("pressed", c.atPress)
			tt.Release(ui.Point{X: 50, Y: 20})
			tt.MoveTo(ui.Point{X: 190, Y: 70})
			step("left", c.atReturn)
		})
	}
	// Keyboard focus shows the focus layer, under a constant slot too.
	tt := layered(t, l, s.Radius(0))
	if err := tt.Focus("Box"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Advance(time.Second)
	if got := colorAt(tt, 50, 20); !is(got, focus) {
		t.Errorf("focus visible: %v, want %v", got, focus)
	}
}

// A slot that changes (here a dynamic attribute) cannot be repeated inside
// MyGo's states, which take only constants: it applies at rest, and nui's
// state looks show in their states. This is the documented limit of slot
// overrides (docs/options.md); a MyGo that accepts changing values in
// states fails here, and the docs and migration guide must change with it.
func TestLookChangingSlotLimit(t *testing.T) {
	rest, hover, warning := s.RGB(200, 200, 200), s.RGB(0, 120, 0), s.RGB(250, 180, 0)
	l := look{
		base:   part{Background: Set(rest)},
		layers: interactive,
		states: []part{{Background: Set(hover)}, {Background: Set(hover)}, {}},
	}
	tt := layered(t, l, s.Dynamic(func() s.Attr { return s.Background(warning) }))
	tt.Advance(time.Second)
	if got := colorAt(tt, 50, 20); !is(got, warning) {
		t.Errorf("rest: %v, want the slot's %v", got, warning)
	}
	tt.MoveTo(ui.Point{X: 50, Y: 20})
	tt.Advance(time.Second)
	if got := colorAt(tt, 50, 20); !is(got, hover) {
		t.Errorf("hover: %v, want nui's %v", got, hover)
	}
}

func TestConstant(t *testing.T) {
	for _, c := range []struct {
		name string
		x    s.Attr
		want bool
	}{
		{"plain", s.Of(s.Background(s.RGB(1, 2, 3)), s.Radius(0)), true},
		{"empty", s.Attr{}, true},
		{"a state", s.Hover(s.Background(s.RGB(1, 2, 3))), false},
		{"a function", s.Opacity(func() float32 { return 1 }), false},
		{"dynamic", s.Dynamic(func() s.Attr { return s.Attr{} }), false},
		{"a bundle holding a state", s.Of(s.Radius(0), s.Pressed(s.Radius(2))), false},
	} {
		if got := constant(c.x); got != c.want {
			t.Errorf("%s: constant %v, want %v", c.name, got, c.want)
		}
	}
}

// Transitions are cached per duration and motion level: the same timing
// is the same attribute, so a restyle with it changes nothing.
func TestFadeColorsCached(t *testing.T) {
	light := Light()
	if a, b := light.fadeColors(), Dark().fadeColors(); a != b || a == (s.Attr{}) {
		t.Error("the same timing gave two transitions")
	}
	slow := light
	slow.Motion.Transition = 300 * time.Millisecond
	if slow.fadeColors() == light.fadeColors() {
		t.Error("two timings gave one transition")
	}
	off := light
	off.Motion.Disabled = true
	if off.fadeColors() != (s.Attr{}) {
		t.Error("a transition at Off")
	}
	reduced := light
	reduced.Motion.Reduce = true
	if reduced.fadeColors() == (s.Attr{}) {
		t.Error("Reduced motion dropped colour fades, which do not move")
	}
	none := light
	none.Motion.Transition = 0
	if none.fadeColors() != (s.Attr{}) {
		t.Error("a transition of no duration")
	}
}

// MyGo stops restyling an element by one s.Dynamic when a later s.Dynamic
// on it first gives nothing: the earlier one's changes no longer show.
// avatar therefore takes the part of the component holding it (outer) into
// its own binding. A MyGo that restyles here fails this test: avatar's
// comment and outer parameter can then go, its holders giving a second
// Style.
func TestMyGoLaterEmptyDynamic(t *testing.T) {
	red, blue := s.RGB(255, 0, 0), s.RGB(0, 0, 255)
	c, other := ui.NewSignal(red), ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Dynamic(func() s.Attr { return s.Of(s.Background(c.Get()), s.Width(20), s.Height(20)) })).
			Style(s.Dynamic(func() s.Attr { other.Get(); return s.Of() }))
	}, 40, 40)
	defer tt.Close()
	c.Set(blue)
	tt.Frame()
	if got := colorAt(tt, 10, 10); !is(got, red) {
		t.Fatalf("MyGo restyles past a later empty s.Dynamic now (%v): simplify avatar", got)
	}
}
