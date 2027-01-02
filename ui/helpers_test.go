package nui_test

import (
	"image"
	"image/color"
	"math"
	"testing"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// tester makes a Tester of view, w by h DIPs, closed as t ends. The view
// runs once: make nui.App and the components inside it.
func tester(t testing.TB, view func(), w, h float32, o ...ui.TesterOptions) *ui.Tester {
	t.Helper()
	var tt *ui.Tester
	if len(o) > 0 {
		tt = ui.NewTesterWith(view, w, h, o[0])
	} else {
		tt = ui.NewTester(view, w, h)
	}
	t.Cleanup(tt.Close)
	return tt
}

// clean checks MyGo's lifecycle diagnostics, including references to
// memos whose owners have unmounted. Call it at the end of each UI test.
func clean(t testing.TB, tt *ui.Tester) {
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
	if m := tt.DisposedMemos(); len(m) > 0 {
		t.Errorf("disposed memos: %v", m)
	}
}

// made returns how many nodes fn made in tt: fn's changes, then a frame.
func made(tt *ui.Tester, fn func()) int {
	before := tt.Stats().Made
	fn()
	tt.Frame()
	return tt.Stats().Made - before
}

func orientation(vertical bool) nui.Orientation {
	if vertical {
		return nui.Vertical
	}
	return nui.Horizontal
}

func click(t testing.TB, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

// MyGo reports selection offsets in runes. An empty selection checks the caret.
func checkTextSelection(t testing.TB, tt *ui.Tester, name string, start int, selected string) {
	t.Helper()
	a := accessByRole(t, tt, ui.RoleTextField, name)
	end := start + utf8.RuneCountInString(selected)
	text := []rune(a.Value)
	if a.SelStart != start || a.SelEnd != end || end > len(text) || string(text[start:end]) != selected {
		t.Fatalf("%q selection [%d:%d] in %q, want [%d:%d] %q", name, a.SelStart, a.SelEnd, a.Value, start, end, selected)
	}
}

// bounds is the box of what assistive technology knows as label, such as
// a button named by its text, else of the element labeled or showing it.
func bounds(t testing.TB, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	if a, ok := tt.AccessNamed(label); ok {
		return a.Bounds
	}
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q; texts %q", label, tt.Texts())
	}
	return r
}

// edge is a point inside the element named label, clear of its text: 3 DIPs
// in from its start, halfway down.
func edge(t testing.TB, tt *ui.Tester, label string) ui.Point {
	t.Helper()
	r := bounds(t, tt, label)
	return ui.Point{X: r.X + 3, Y: r.Y + r.H/2}
}

// pixel is the colour the last frame shows at p, in DIPs of a Tester at
// scale 1.
func pixel(tt *ui.Tester, p ui.Point) color.RGBA {
	return tt.Image().RGBAAt(int(p.X), int(p.Y))
}

func rgba(c s.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }

// near reports whether two colors differ by at most tol in every channel,
// allowing for anti-aliased edges.
func near(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -tol && v <= tol }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}

// shows reports whether got is want, within 6 on every channel: blending on
// the GPU's path and in Go round apart.
func shows(got color.RGBA, want s.Color) bool { return near(got, rgba(want), 6) }

// between reports whether got lies strictly between a and b on some channel
// and within them on all: a colour on its way from one to the other.
func between(got color.RGBA, a, b s.Color) bool {
	in := func(v, x, y uint8) bool { return v >= min(x, y) && v <= max(x, y) }
	strict := func(v, x, y uint8) bool { return v > min(x, y)+1 && v+1 < max(x, y) }
	return in(got.R, a.R, b.R) && in(got.G, a.G, b.G) && in(got.B, a.B, b.B) &&
		(strict(got.R, a.R, b.R) || strict(got.G, a.G, b.G) || strict(got.B, a.B, b.B))
}

// over is c painted over an opaque base, as the renderer blends it: in
// sRGB, from the colours' sRGB bytes, never a wide gamut.
func over(c, base s.Color) s.Color {
	return s.RGBA(c.R, c.G, c.B, float32(c.A)/255).Over(s.RGB(base.R, base.G, base.B))
}

// countWhere counts the pixels of r that satisfy ok.
func countWhere(im *image.RGBA, r ui.Rect, ok func(color.RGBA) bool) int {
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if ok(im.RGBAAt(x, y)) {
				n++
			}
		}
	}
	return n
}

func accessByRole(t testing.TB, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %q with role %v", name, role)
	}
	return a
}

// A mounted row can be partly clipped or entirely outside its viewport.
func fullyVisibleBounds(t testing.TB, tt *ui.Tester, role ui.AccessRole, name string) ui.Rect {
	t.Helper()
	a := accessByRole(t, tt, role, name)
	shown, layout := a.Bounds, a.UnclippedBounds
	// Rect.Intersect subtracts float32 edges, which can round even without clipping.
	same := func(x, y float32) bool { return math.Abs(float64(x-y)) <= 0.001 }
	if a.Offscreen || shown.Empty() || !same(shown.X, layout.X) || !same(shown.Y, layout.Y) ||
		!same(shown.W, layout.W) || !same(shown.H, layout.H) {
		t.Fatalf("%q is not fully visible: shown %v, layout %v, offscreen %v", name, shown, layout, a.Offscreen)
	}
	return shown
}

func popupBounds(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.Rect {
	t.Helper()
	return accessByRole(t, tt, role, name).Bounds
}

func reportViewWork(b *testing.B, tt *ui.Tester, before ui.Stats) {
	b.Helper()
	after := tt.Stats()
	b.ReportMetric(float64(after.Made-before.Made)/float64(b.N), "made/op")
	b.ReportMetric(float64(after.Bindings-before.Bindings)/float64(b.N), "bindings/op")
	b.ReportMetric(float64(after.Painted-before.Painted)/float64(b.N), "tester-paints/op")
	clean(b, tt)
}
