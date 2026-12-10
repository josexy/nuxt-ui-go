package nui

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// clean fails t for the mistakes MyGo 1.0 can report: signals read once in a
// body, writes outside handlers, and effects that never run again.
func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("owned writes: %v", w)
	}
	if e := tt.StaticEffects(); len(e) > 0 {
		t.Errorf("static effects: %v", e)
	}
}

// pixel is the colour the last frame shows at p, in window DIPs.
func pixel(tt *ui.Tester, p ui.Point) color.RGBA {
	img := tt.Image()
	return img.RGBAAt(int(p.X), int(p.Y))
}

// near reports whether got is within 6 of want on every channel: blending
// on the GPU's path and in Go round apart.
func near(got color.RGBA, want s.Color) bool {
	d := func(a, b uint8) bool { return a-b <= 6 || b-a <= 6 }
	return d(got.R, want.R) && d(got.G, want.G) && d(got.B, want.B)
}

// over is c painted over an opaque base, as the renderer blends it.
func over(c, base s.Color) s.Color { return c.Over(base) }

// edge is a point inside the element shown as name, clear of its text.
func edge(t *testing.T, tt *ui.Tester, name string) ui.Point {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("%q not shown; texts %q", name, tt.Texts())
	}
	return ui.Point{X: r.X + 3, Y: r.Y + r.H/2}
}
