package nui

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

// tester makes a Tester of view, w by h DIPs, closed as t ends: the
// internal tests' copy of helpers_test.go's.
func tester(t testing.TB, view func(), w, h float32) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(view, w, h)
	t.Cleanup(tt.Close)
	return tt
}

// clean fails t for the mistakes MyGo reports, as helpers_test.go's.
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

// click clicks what assistive technology knows as label, as
// helpers_test.go's.
func click(t testing.TB, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func nearColor(a, b color.RGBA) bool {
	d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -6 && v <= 6 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}
