package nui

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A FieldGroup's items take its size and its corners through the theme
// they are given: the outer corners rounded, the inner ones square, the
// first item at the right right to left. Until FieldGroup migrates (6.1),
// the scope is made here as it will make it.
func TestButtonInGroup(t *testing.T) {
	tt := ui.NewTester(func() {
		theme := App(DefaultApp())
		group := func(first, last bool) Theme {
			return theme.withScope(func(sc *scope) {
				sc.size = func() Size { return LG }
				sc.group = func() groupPart { return groupPart{first: first, last: last} }
			})
		}
		ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			Button(theme, "Plain", ButtonOptions{Size: LG})
			ui.Row().Children(func() {
				Button(group(true, false), "First", ButtonOptions{})
				Button(group(false, true), "Last", ButtonOptions{})
			})
			Button(group(true, true), "Own", ButtonOptions{Size: XS})
		})
	}, 320, 200)
	t.Cleanup(tt.Close)
	find := func(label string) ui.Rect {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		return r
	}
	if got, want := find("First").H, find("Plain").H; got != want {
		t.Errorf("a grouped button's height %v, want the group's LG %v", got, want)
	}
	if find("Own").H >= find("Plain").H {
		t.Error("an explicit size lost to the group's")
	}
	primary := Light().Primary
	filled := func(x, y float32) bool {
		p := tt.Image().RGBAAt(int(x), int(y))
		return nearColor(p, color.RGBA{primary.R, primary.G, primary.B, 255})
	}
	corners := func(label string) (start, end bool) {
		r := find(label)
		return filled(r.X, r.Y), filled(r.X+r.W-1, r.Y)
	}
	if l, r := corners("First"); l || !r {
		t.Errorf("first item: square left %v, right %v; want rounded left, square right", l, r)
	}
	if l, r := corners("Last"); !l || r {
		t.Errorf("last item: square left %v, right %v; want square left, rounded right", l, r)
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Advance(time.Second)
	if l, r := corners("First"); !l || r {
		t.Errorf("right to left, first item: square left %v, right %v; want square left, rounded right", l, r)
	}
}

func nearColor(a, b color.RGBA) bool {
	d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -6 && v <= 6 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}
