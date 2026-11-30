package nui_test

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func inside(inner, outer ui.Rect) bool {
	return inner.W > 0 && inner.H > 0 && inner.X >= outer.X && inner.Y >= outer.Y && inner.X+inner.W <= outer.X+outer.W && inner.Y+inner.H <= outer.Y+outer.H
}

func awaitCommandResults(t *testing.T, tt *ui.Tester, ready func() bool) {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for !ready() && time.Now().Before(until) {
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	if !ready() {
		t.Fatal("worker did not publish")
	}
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

// clickOver clicks the center of label's box for whatever covers it there.
// Click requires label itself to take the press; use this only where another
// element deliberately receives it: a modal backdrop, a splitter's grip, the
// PIN slots drawn over their hidden editor, or decoration passing the press
// through to its control.
func clickOver(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r := bounds(t, tt, label)
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
}

// These helpers run in fixture setup, before the view is mounted.
func submittedSelect[T comparable](options []nui.Option[T]) *nui.SelectState[T] {
	s := &nui.SelectState[T]{}
	s.SetOptions(options)
	return s
}

func chosenSelection[T comparable](values []T) *nui.SelectionState[T] {
	s := &nui.SelectionState[T]{}
	s.Set(values)
	return s
}

// Count the colored pixels across a stroke, including its immediate neighbors.
// Bounds are window DIPs (already zoomed); the image uses device pixels.
func strokePixels(im *image.RGBA, r ui.Rect, scale float32, vertical bool, ink color.RGBA) int {
	x, y := int((r.X+r.W/2)*scale), int((r.Y+r.H/2)*scale)
	lo, hi := int(math.Floor(float64(r.Y*scale)))-3, int(math.Ceil(float64((r.Y+r.H)*scale)))+3
	if vertical {
		lo, hi = int(math.Floor(float64(r.X*scale)))-3, int(math.Ceil(float64((r.X+r.W)*scale)))+3
	}
	n := 0
	for at := lo; at <= hi; at++ {
		px, py := x, at
		if vertical {
			px, py = at, y
		}
		if im.RGBAAt(px, py) == ink {
			n++
		}
	}
	return n
}

func bounds(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal("missing", label)
	}
	return r
}

// awaitAdvancing waits for a worker without forcing frames: Advance builds
// only when something asked for a frame, as a window does.
func awaitAdvancing(t *testing.T, tt *ui.Tester, ready func() bool) {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for !ready() && time.Now().Before(until) {
		time.Sleep(time.Millisecond)
		tt.Advance(16 * time.Millisecond)
	}
	if !ready() {
		t.Fatal("the worker's result did not reach a build")
	}
}

// redEdges returns where red content starts along the middle of r, across
// it, or down it when vertical.
func redEdges(im *image.RGBA, r ui.Rect, vertical bool) []int {
	var at []int
	inside := false
	n := int(r.W)
	if vertical {
		n = int(r.H)
	}
	for i := range n {
		x, y := int(r.X)+i, int(r.Y+r.H/2)
		if vertical {
			x, y = int(r.X+r.W/2), int(r.Y)+i
		}
		p := im.RGBAAt(x, y)
		red := p.R > 150 && p.G < 120
		if red && !inside {
			at = append(at, i)
		}
		inside = red
	}
	return at
}

// Sample away from text and rounded corners, including the outside focus ring.
func fieldPixels(t *testing.T, tt *ui.Tester, label string) [2]color.RGBA {
	t.Helper()
	r := bounds(t, tt, label)
	x, y := int(r.X+r.W/2), int(r.Y)
	return [2]color.RGBA{tt.Image().RGBAAt(x, y), tt.Image().RGBAAt(x, y-2)}
}

// redPixels counts the pixels of r tinted red, as a red panel fading out
// over a white window leaves them.
func redPixels(im *image.RGBA, r ui.Rect) int {
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if redSurfacePixel(im, x, y) {
				n++
			}
		}
	}
	return n
}

// A solid panel tints an area, whereas Windows subpixel text rendering can
// tint individual glyph-edge pixels even in a closed, never-opened control.
// Require the surrounding pixels too, so text fringes cannot masquerade as
// a surviving exit. This trims one pixel from each measured panel edge.
func redSurfacePixel(im *image.RGBA, x, y int) bool {
	for _, at := range [][2]int{{x, y}, {x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
		p := im.RGBAAt(at[0], at[1])
		if int(p.R) <= int(p.G)+12 || int(p.R) <= int(p.B)+12 {
			return false
		}
	}
	return true
}

// Regressions for parameters that were accepted but ignored, broken rendering
// and right-to-left defects found by the Nuxt UI v4.12 parity review.

func rgba(c ui.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }

var white = color.RGBA{255, 255, 255, 255}

// countColor counts the pixels of r that match want exactly.
func countColor(im *image.RGBA, r ui.Rect, want color.RGBA) int {
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if im.RGBAAt(x, y) == want {
				n++
			}
		}
	}
	return n
}

// Per-component visual alignment with Nuxt UI v4.12.

// near reports whether two colors differ by at most tol in every channel,
// allowing for anti-aliased edges.
func near(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -tol && v <= tol }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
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

func parityScreenshot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("NUI_ARTIFACTS")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Errorf("close screenshot %s: %v", f.Name(), err)
		}
	}()
	if err = png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

type tableSnapshotRow struct {
	id    string
	value int
}

func tableSnapshotKey(row tableSnapshotRow) string { return row.id }
