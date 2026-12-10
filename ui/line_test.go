package nui

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLineRect(t *testing.T) {
	for _, c := range []struct {
		name     string
		r        ui.Rect
		scale    float32
		vertical bool
		hairline bool
		edge     int
		want     ui.Rect
	}{
		{"1 DIP at 1.5x snaps to 2 pixels", ui.Rect{X: 0, Y: 10.2, W: 50, H: 1}, 1.5, false, false, 0, ui.Rect{X: 0, Y: 10, W: 50, H: 4.0 / 3}},
		{"a hairline is 1 pixel", ui.Rect{X: 0, Y: 10, W: 50, H: 1}, 2, false, true, 0, ui.Rect{X: 0, Y: 10.5, W: 50, H: .5}},
		{"vertical at the end edge", ui.Rect{X: 4, Y: 0, W: 3, H: 20}, 1, true, false, 1, ui.Rect{X: 4, Y: 0, W: 3, H: 20}},
		{"hairline at the start edge", ui.Rect{X: 4, Y: 0, W: 3, H: 20}, 2, true, true, -1, ui.Rect{X: 4, Y: 0, W: .5, H: 20}},
		{"nothing for no width", ui.Rect{X: 0, Y: 0, W: 50, H: 0}, 1, false, false, 0, ui.Rect{}},
	} {
		if got := lineRect(c.r, c.scale, c.vertical, c.hairline, c.edge); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// A line part paints whole pixels in its colour, or in the colour a slot
// sets, and dashes in whole-pixel segments.
func TestStyleLine(t *testing.T) {
	light := Light()
	tt := ui.NewTester(func() {
		theme := App(DefaultApp())
		line := func(pattern SeparatorType) func() (part, lineMaterial) {
			return func() (part, lineMaterial) {
				return part{Background: Set(theme.Get().Error)}, lineMaterial{pattern: pattern}
			}
		}
		noSlots := func() Slots { return nil }
		box := func(y float32) ui.Element {
			return ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(y), s.Width(60), s.Height(1))
		}
		styleLine(theme, ComponentSeparator, Indicator, box(10.3), noSlots, line(SeparatorSolid))
		styleLine(theme, ComponentSeparator, Indicator, box(30), noSlots, line(SeparatorDashed))
		styleLine(theme, ComponentSeparator, Indicator, box(50.3), func() Slots { return Slots{Indicator: s.Background(light.Info)} }, line(SeparatorSolid))
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.SetScale(1.5)
	tt.Frame()
	im := tt.Image()
	rgb := func(c s.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }
	column := func(x, y0, y1 int, c s.Color) int {
		n := 0
		for y := y0; y <= y1; y++ {
			if nearColor(im.RGBAAt(x, y), rgb(c)) {
				n++
			}
		}
		return n
	}
	// 1 DIP at 1.5x is 2 whole pixels, with no blended neighbour.
	if n := column(30, 12, 20, light.Error); n != 2 {
		t.Errorf("solid line: %d pixels in its colour, want 2", n)
	}
	if n := column(30, 72, 80, light.Info); n != 2 {
		t.Errorf("a slot's colour: %d pixels, want 2", n)
	}
	// Dashes are 3 stroke widths long with gaps of 2, in whole pixels.
	y := 45
	runs, on := 0, false
	for x := range 90 {
		ink := nearColor(im.RGBAAt(x, y), rgb(light.Error))
		if ink && !on {
			runs++
		}
		on = ink
	}
	if runs < 5 {
		t.Errorf("dashed line: %d dashes across 60 DIPs", runs)
	}
}
