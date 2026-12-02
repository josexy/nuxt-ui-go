package nui_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// spinnerMarker is a loading icon of one bar above its centre, whose turn
// shows where the bar is. Components tint it with their colour.
var spinnerMarker = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect x="9" y="1" width="6" height="9" fill="#000"/></svg>`))

// markerAngle returns the direction of the marker's pixels, those unlike the
// background at r's corner, from the centre of r, in degrees clockwise from
// the positive x axis.
func markerAngle(t *testing.T, im *image.RGBA, r ui.Rect) float64 {
	t.Helper()
	var sx, sy, n float64
	cx, cy := float64(r.X+r.W/2), float64(r.Y+r.H/2)
	bg := im.RGBAAt(int(r.X), int(r.Y))
	far := func(a, b uint8) bool { return int(a)-int(b) > 60 || int(b)-int(a) > 60 }
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := im.RGBAAt(x, y); far(p.R, bg.R) || far(p.G, bg.G) || far(p.B, bg.B) {
				sx, sy, n = sx+float64(x)+.5-cx, sy+float64(y)+.5-cy, n+1
			}
		}
	}
	if n == 0 {
		t.Fatal("the loading icon drew nothing")
	}
	return math.Atan2(sy/n, sx/n) * 180 / math.Pi
}

// turned returns the clockwise turn from a to b, in (-180, 180].
func turned(a, b float64) float64 {
	d := math.Mod(b-a+540, 360) - 180
	if d == -180 {
		d = 180
	}
	return d
}

func TestSpinnerTurnsAQuarterAtReduced(t *testing.T) {
	m := newMotionTester(motionReducedDesktop, 300, 100, func(c *ui.Context, th nui.Theme) {
		nui.Button(c, th, "Saving", nui.ButtonOptions{Loading: true, LoadingIcon: spinnerMarker, Style: func(_, _, leading, _ ui.Element) {
			leading.Label("Spinner")
		}})
	})
	r := bounds(t, m.Tester, "Spinner")
	start := markerAngle(t, m.Image(), r)
	m.Advance(250 * time.Millisecond)
	if d := turned(start, markerAngle(t, m.Image(), r)); math.Abs(d-90) > 12 {
		t.Fatalf("a spinner at Reduced turned %.1f degrees in 250 ms, want 90", d)
	}
}

func TestSpinnerStillAtOff(t *testing.T) {
	text := ""
	m := newMotionTester(motionOff, 300, 100, func(c *ui.Context, th nui.Theme) {
		nui.Input(c, th, &text, nui.InputOptions{Label: "Search", Loading: true, LoadingIcon: spinnerMarker, Style: func(_, _, leading, _ ui.Element) {
			leading.Label("Spinner")
		}})
	})
	r := bounds(t, m.Tester, "Spinner")
	start := markerAngle(t, m.Image(), r)
	for range 8 {
		m.idle(t, 250*time.Millisecond, "a loading Input at Off")
		if a := markerAngle(t, m.Image(), r); a != start {
			t.Fatalf("a spinner at Off moved from %.1f to %.1f degrees", start, a)
		}
	}
}

func TestMarqueeStillAtOff(t *testing.T) {
	var state nui.MarqueeState
	m := newMotionTester(motionOff, 500, 200, func(c *ui.Context, th nui.Theme) {
		nui.Marquee(c, th, &state, nui.MarqueeOptions{Label: "Logos", Overlay: nui.Set(false)}, func() {
			for i := range 3 {
				ui.Box(c.Key(i)).Size(40, 24).Background(ui.RGB(200, 30, 30))
			}
		}).Width(300)
	})
	region := bounds(t, m.Tester, "Logos")
	before := redEdges(m.Image(), region, false)
	b, _ := m.span(2 * time.Second)
	if b > 2 || m.FramePending() || state.Offset != 0 {
		t.Fatalf("a Marquee at Off built %d times in 2 s, offset %v (pending=%v)", b, state.Offset, m.FramePending())
	}
	if after := redEdges(m.Image(), region, false); fmt.Sprint(before) != fmt.Sprint(after) {
		t.Fatalf("a Marquee at Off moved: %v -> %v", before, after)
	}
}

func TestCarouselAutoplayOnlyAtFull(t *testing.T) {
	items := []nui.CarouselItem{
		{ID: "a", Label: "Slide A", Build: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "A") }},
		{ID: "b", Label: "Slide B", Build: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "B") }},
		{ID: "c", Label: "Slide C", Build: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "C") }},
	}
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			var s nui.CarouselState
			m := newMotionTester(l, 500, 300, func(c *ui.Context, th nui.Theme) {
				nui.Carousel(c, th, &s, items, nui.CarouselOptions{Label: "Slides", Autoplay: 500 * time.Millisecond, Height: 120, Arrows: nui.Set(true)}).Width(400)
			})
			m.Move(490, 290) // off the carousel, which pauses under the pointer
			m.Advance(1200 * time.Millisecond)
			if played := s.Index != 0; played != (l == motionFull) {
				t.Fatalf("autoplay advanced to %d", s.Index)
			}
			if l == motionFull {
				return
			}
			if m.FramePending() {
				t.Fatal("a carousel without autoplay asked for frames")
			}
			click(t, m.Tester, "Next Slides")
			if s.Index != 1 {
				t.Fatalf("the Next arrow went to %d", s.Index)
			}
		})
	}
}

func TestToastCountdownAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			m := newMotionTester(l, 600, 400, func(c *ui.Context, th nui.Theme) {
				nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() {
					nui.Toast(c, th, nui.ToastOptions{Title: "Countdown", Color: nui.Error, Timeout: time.Second})
				})
				nui.ToastViewport(c, th, nui.ToastViewportOptions{})
			})
			click(t, m.Tester, "Notify")
			m.Move(5, 5)
			lengths := map[int]bool{}
			for range 66 { // 1.1 s
				m.Advance(time.Second / 60)
				panel, ok := m.Find("Countdown")
				if !ok {
					break
				}
				im, n := m.Image(), 0
				for x := int(panel.X); x < int(panel.X+panel.W); x++ {
					if p := im.RGBAAt(x, int(panel.Y+panel.H-2)); p.R > 150 && p.G < 120 {
						n++
					}
				}
				lengths[n] = true
			}
			if m.HasText("Countdown") {
				t.Fatal("the toast did not close once its second ran out")
			}
			if len(lengths) < 2 {
				t.Fatal("the countdown bar did not change before the toast closed")
			}
			if stepped := len(lengths) <= 5; stepped == (l == motionFull) {
				t.Fatalf("the countdown bar was painted at %d lengths", len(lengths))
			}
		})
	}
}

// nearColor reports whether p is within 40 of c in every channel.
func nearColor(p color.RGBA, c ui.Color) bool {
	d := func(a, b uint8) bool { return math.Abs(float64(a)-float64(b)) <= 40 }
	return d(p.R, c.R) && d(p.G, c.G) && d(p.B, c.B)
}

// span returns the first and last pixel, from r's start, of c along the
// middle of r, across it or, when vertical, down it, and how many there are.
func span(im *image.RGBA, r ui.Rect, c ui.Color, vertical bool) (first, last, n int) {
	first, last = -1, -1
	length := int(r.W)
	if vertical {
		length = int(r.H)
	}
	for i := range length {
		x, y := int(r.X)+i, int(r.Y+r.H/2)
		if vertical {
			x, y = int(r.X+r.W/2), int(r.Y)+i
		}
		if nearColor(im.RGBAAt(x, y), c) {
			if first < 0 {
				first = i
			}
			last, n = i, n+1
		}
	}
	return first, last, n
}

func labelled(name string) func(nui.Slot, ui.Element) {
	return func(slot nui.Slot, e ui.Element) {
		if slot == nui.Indicator {
			e.Label(name)
		}
	}
}

func TestProgressSharesTablePresets(t *testing.T) {
	var table nui.TableState[string]
	table.SetRows([]string{"One"}, func(v string) string { return v })
	cols := []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 300, Value: func(v string) string { return v }}}
	primary := nui.Light().Primary
	for _, preset := range []nui.LoadingAnimation{nui.LoadingCarousel, nui.LoadingCarouselInverse, nui.LoadingSwing, nui.LoadingElastic} {
		t.Run(fmt.Sprint(preset), func(t *testing.T) {
			m := newMotionTester(motionFull, 400, 400, func(c *ui.Context, th nui.Theme) {
				nui.Table(c.Key("table"), th, &table, cols, nui.TableOptions{Label: "Rows", Loading: true, LoadingAnimation: preset, Height: 120, Style: labelled("Table bar")}).Width(300)
				ui.Column(c.Key("bar")).Width(300).Children(func() {
					nui.Progress(c, th, 0, nui.ProgressOptions{Label: "Progress bar", Indeterminate: true, Animation: preset})
				})
			})
			for range 5 {
				m.Advance(170 * time.Millisecond)
				tb, pb := bounds(t, m.Tester, "Table bar"), bounds(t, m.Tester, "Progress bar")
				_, _, tn := span(m.Image(), tb, primary, false)
				_, _, pn := span(m.Image(), pb, primary, false)
				if tf, pf := float64(tn)/float64(tb.W), float64(pn)/float64(pb.W); math.Abs(tf-pf) > .02 {
					t.Fatalf("preset %d covers %.3f of the table's track and %.3f of the progress track", preset, tf, pf)
				}
			}
		})
	}
	if nui.TableLoadingElastic != nui.LoadingElastic || nui.TableLoadingCarouselInverse != nui.LoadingCarouselInverse {
		t.Fatal("the Table presets are not the shared ones")
	}
}

// progressSamples returns where the indicator of a Progress labelled "Bar"
// starts and ends, every 100 ms over one 2 s cycle and once more at its end.
func progressSamples(t *testing.T, m *motionTester, vertical bool) (starts, ends []int) {
	t.Helper()
	primary := nui.Light().Primary
	for range 21 {
		first, last, _ := span(m.Image(), bounds(t, m.Tester, "Bar"), primary, vertical)
		starts, ends = append(starts, first), append(ends, last)
		m.Advance(100 * time.Millisecond)
	}
	return starts, ends
}

func TestProgressSwingCycle(t *testing.T) {
	m := newMotionTester(motionFull, 400, 100, func(c *ui.Context, th nui.Theme) {
		ui.Column(c).Width(300).Children(func() {
			nui.Progress(c, th, 0, nui.ProgressOptions{Label: "Bar", Indeterminate: true, Animation: nui.LoadingSwing})
		})
	})
	starts, ends := progressSamples(t, m, false)
	w := int(bounds(t, m.Tester, "Bar").W)
	lo, hi := w, 0
	for i := range starts {
		lo, hi = min(lo, starts[i]), max(hi, ends[i])
	}
	if lo > 2 || hi < w-3 {
		t.Fatalf("the swing did not reach both ends of %d DIPs: from %d to %d (%v)", w, lo, hi, starts)
	}
	if d := starts[20] - starts[0]; d < -1 || d > 1 {
		t.Fatalf("the swing was not back where it started after 2 s: %d -> %d", starts[0], starts[20])
	}
}

func TestProgressElasticVertical(t *testing.T) {
	m := newMotionTester(motionFull, 200, 300, func(c *ui.Context, th nui.Theme) {
		nui.Progress(c, th, 0, nui.ProgressOptions{Label: "Bar", Indeterminate: true, Animation: nui.LoadingElastic, Orientation: nui.Vertical})
	})
	starts, ends := progressSamples(t, m, true)
	h := int(bounds(t, m.Tester, "Bar").H)
	shortest, longest := h, 0
	for i := range starts {
		length := ends[i] - starts[i] + 1
		shortest, longest = min(shortest, length), max(longest, length)
		if mid := (starts[i] + ends[i]) / 2; mid < h/2-2 || mid > h/2+2 {
			t.Fatalf("the elastic left the middle of the %d DIP track: %d to %d", h, starts[i], ends[i])
		}
	}
	if shortest > h/2+4 || longest < h-4 {
		t.Fatalf("the elastic did not grow from half to all of %d DIPs: %d to %d", h, shortest, longest)
	}
}

func TestProgressCarouselRightToLeft(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint("rtl=", rtl), func(t *testing.T) {
			m := newMotionTester(motionFull, 400, 100, func(c *ui.Context, th nui.Theme) {
				ui.Column(c).Width(300).Children(func() {
					nui.Progress(c, th, 0, nui.ProgressOptions{Label: "Bar", Indeterminate: true})
				})
			})
			if rtl {
				m.SetDirection(ui.RightToLeft)
			}
			// Over 50 ms steps the indicator moves about 11 DIPs, and once a
			// cycle jumps back to where it starts.
			primary, forward, back := nui.Light().Primary, 0, 0
			r := bounds(t, m.Tester, "Bar")
			before, _, _ := span(m.Image(), r, primary, false)
			for range 40 {
				m.Advance(50 * time.Millisecond)
				first, _, _ := span(m.Image(), r, primary, false)
				_, last, _ := span(m.Image(), r, primary, false)
				at := first
				if rtl {
					at = last
				}
				if before >= 0 && at >= 0 {
					if at > before {
						forward++
					} else if at < before {
						back++
					}
				}
				before = at
			}
			if rtl == (forward > back) {
				t.Fatalf("rtl=%v: the indicator moved right %d times and left %d times", rtl, forward, back)
			}
		})
	}
}

func TestLoadingAnimationValidation(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		view       func(c *ui.Context, th nui.Theme)
	}{
		{"progress", "nui: invalid progress loading animation", func(c *ui.Context, th nui.Theme) {
			nui.Progress(c, th, 0, nui.ProgressOptions{Indeterminate: true, Animation: nui.LoadingElastic + 1})
		}},
		{"table", "nui: invalid table loading animation", func(c *ui.Context, th nui.Theme) {
			var s nui.TableState[string]
			nui.Table(c, th, &s, nil, nui.TableOptions{Label: "Rows", LoadingAnimation: nui.TableLoadingElastic + 1})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if got := fmt.Sprint(recover()); got != tc.want {
					t.Fatalf("panic %q, want %q", got, tc.want)
				}
			}()
			newMotionTester(motionFull, 300, 200, tc.view)
		})
	}
}

func TestTableLoadingPulsesAtReduced(t *testing.T) {
	var table nui.TableState[string]
	table.SetRows([]string{"One"}, func(v string) string { return v })
	cols := []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 300, Value: func(v string) string { return v }}}
	m := newMotionTester(motionReducedDesktop, 400, 300, func(c *ui.Context, th nui.Theme) {
		nui.Table(c, th, &table, cols, nui.TableOptions{Label: "Rows", Loading: true, Height: 120, Style: labelled("Table bar")}).Width(300)
	})
	r := bounds(t, m.Tester, "Table bar")
	first := m.at(r.X+r.W/2, r.Y+r.H/2)
	changed := false
	for range 10 {
		m.Advance(100 * time.Millisecond)
		im := m.Image()
		for _, x := range []float32{r.X + 1, r.X + r.W/2, r.X + r.W - 2} {
			if p := im.RGBAAt(int(x), int(r.Y+r.H/2)); p == im.RGBAAt(int(x), int(r.Y+r.H/2)+3) {
				t.Fatalf("the loading bar did not cover the header at x=%v: %v", x, p)
			}
		}
		changed = changed || m.at(r.X+r.W/2, r.Y+r.H/2) != first
	}
	if !changed || !m.FramePending() {
		t.Fatalf("the loading bar did not pulse at Reduced (pending=%v)", m.FramePending())
	}
}

func TestIndeterminateProgressAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			m := newMotionTester(l, 400, 100, func(c *ui.Context, th nui.Theme) {
				ui.Column(c).Width(300).Children(func() {
					nui.Progress(c, th, 0, nui.ProgressOptions{Label: "Bar", Indeterminate: true})
				})
			})
			r := bounds(t, m.Tester, "Bar")
			primary := nui.Light().Primary
			first, last, _ := span(m.Image(), r, primary, false)
			switch {
			case l.off:
				if w := int(r.W); first < w/4-2 || first > w/4+2 || last < 3*w/4-3 || last > 3*w/4+1 {
					t.Fatalf("at Off the indicator is not centred at half length: %d to %d of %d", first, last, w)
				}
				m.idle(t, 2*time.Second, "an indeterminate Progress at Off")
			case l.reduced():
				// A pulse fades the full-length indicator toward the track:
				// its start, middle and end show the same colour.
				y, track := r.Y+r.H/2, rgba(nui.Light().Accented)
				if a, b, c := m.at(r.X+2, y), m.at(r.X+r.W/2, y), m.at(r.X+r.W-3, y); a != b || b != c || b == track {
					t.Fatalf("at Reduced the indicator does not span the track: %v %v %v", a, b, c)
				}
				before, changed := m.at(r.X+r.W/2, r.Y+r.H/2), false
				for range 4 {
					m.Advance(250 * time.Millisecond)
					changed = changed || m.at(r.X+r.W/2, r.Y+r.H/2) != before
				}
				if !changed || !m.FramePending() {
					t.Fatal("at Reduced the indicator did not pulse")
				}
			default:
				// The indicator may be clipped at an end: compare both edges.
				m.Advance(500 * time.Millisecond)
				if f, l, _ := span(m.Image(), r, primary, false); f == first && l == last {
					t.Fatal("at Full the indicator did not travel")
				}
			}
		})
	}
}

func TestProgressValueChangeAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			value := float64(20)
			m := newMotionTester(l, 400, 100, func(c *ui.Context, th nui.Theme) {
				ui.Column(c).Width(300).Children(func() {
					nui.Progress(c, th, value, nui.ProgressOptions{Label: "Bar"})
				})
			})
			r := bounds(t, m.Tester, "Bar")
			primary := nui.Light().Primary
			value = 80
			m.Frame()
			_, last, _ := span(m.Image(), r, primary, false)
			at := float64(last+1) / float64(r.W)
			if l == motionFull {
				if at > .7 {
					t.Fatalf("at Full the indicator jumped to %.2f", at)
				}
				m.Advance(250 * time.Millisecond)
				_, last, _ = span(m.Image(), r, primary, false)
				at = float64(last+1) / float64(r.W)
				if m.FramePending() {
					t.Fatal("a settled value transition kept requesting frames")
				}
			}
			if math.Abs(at-.8) > .02 {
				t.Fatalf("the indicator shows %.2f, want 0.80", at)
			}
		})
	}
}

// arrivedShare returns how many pixels differ between before and after, and
// which share of them already show their final colour in got: a colour
// transition partway shows few of them there, and a change at once all of
// them.
func arrivedShare(before, got, after *image.RGBA) (changed int, share float64) {
	arrived := 0
	for i := 0; i+3 < len(before.Pix); i += 4 {
		a, b, g := before.Pix[i:i+3], after.Pix[i:i+3], got.Pix[i:i+3]
		if a[0] == b[0] && a[1] == b[1] && a[2] == b[2] {
			continue
		}
		changed++
		if g[0] == b[0] && g[1] == b[1] && g[2] == b[2] {
			arrived++
		}
	}
	if changed == 0 {
		return 0, 0
	}
	return changed, float64(arrived) / float64(changed)
}

// clone copies the Tester's last frame.
func clone(m *motionTester) *image.RGBA {
	im := m.Image()
	return &image.RGBA{Pix: append([]uint8(nil), im.Pix...), Stride: im.Stride, Rect: im.Rect}
}

// checkFade runs act on a settled window and checks that what it changed
// fades over the 150 ms colour transition when fade is set, and shows in the
// next frame otherwise.
func checkFade(t *testing.T, m *motionTester, fade bool, act func()) {
	t.Helper()
	m.Advance(500 * time.Millisecond)
	before := clone(m)
	act()
	first := clone(m)
	m.Advance(75 * time.Millisecond)
	mid := clone(m)
	m.Advance(600 * time.Millisecond)
	after := clone(m)
	changed, now := arrivedShare(before, first, after)
	_, halfway := arrivedShare(before, mid, after)
	switch {
	case changed == 0:
		t.Fatal("the change painted nothing")
	case fade && (now > .05 || halfway > .25):
		t.Fatalf("%d changed pixels did not fade: %.0f%% final at once, %.0f%% at 75 ms", changed, now*100, halfway*100)
	case !fade && now < .95:
		t.Fatalf("only %.0f%% of %d changed pixels showed in the next frame", now*100, changed)
	}
}

func labelRoot(name string) func(root, _, _, _ ui.Element) {
	return func(root, _, _, _ ui.Element) { root.Label(name) }
}

func TestButtonColorTransitionDurationAndCancellation(t *testing.T) {
	for _, level := range motionLevels {
		for _, duration := range []time.Duration{400 * time.Millisecond, 0, -time.Millisecond} {
			t.Run(fmt.Sprintf("%s/%s", level.name, duration), func(t *testing.T) {
				off := false
				m := newMotionTester(level, 300, 120, func(c *ui.Context, th nui.Theme) {
					th.Motion.Transition = duration
					th.Motion.Disabled = th.Motion.Disabled || off
					nui.Button(c.Key("action"), th, "Save", nui.ButtonOptions{}).Width(180)
				})
				m.Advance(time.Second)
				r := bounds(t, m.Tester, "Save")
				x, y := r.X+2, r.Y+r.H/2
				idle := m.at(x, y)
				m.Move(r.X+r.W/2, y)
				first := m.at(x, y)
				m.Advance(200 * time.Millisecond)
				mid := m.at(x, y)
				m.Advance(200 * time.Millisecond)
				final := m.at(x, y)
				if final == idle {
					t.Fatal("hover did not change the button color")
				}
				if duration > 0 && !level.off {
					if first != idle || !between(mid, idle, final) {
						t.Fatalf("400 ms fade lost its intermediate frame: idle %v, first %v, mid %v, final %v", idle, first, mid, final)
					}
				} else if first != final || mid != final {
					t.Fatal("Off or a nonpositive duration did not show the hover color immediately")
				}
				// Consume the native transition's completion frame at its deadline.
				m.Advance(20 * time.Millisecond)
				m.idle(t, time.Second, "settled button color")
				m.Move(295, 115)
				m.Advance(75 * time.Millisecond)
				off = true
				m.Frame()
				if got := m.at(x, y); got != idle {
					t.Fatalf("turning animations off retained an intermediate color: %v, want %v", got, idle)
				}
				m.idle(t, time.Second, "cancelled button color")
			})
		}
	}
}

func TestInputBorderFadesOnFocus(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			text := ""
			m := newMotionTester(l, 400, 120, func(c *ui.Context, th nui.Theme) {
				nui.Input(c, th, &text, nui.InputOptions{Label: "Name", Style: labelRoot("Field")}).Width(240)
			})
			r := bounds(t, m.Tester, "Field")
			x, y := r.X, r.Y+r.H/2
			idle, focused := rgba(nui.Light().BorderAccented), rgba(nui.Light().Primary)
			if got := m.at(x, y); got != idle {
				t.Fatalf("idle border %v, want %v", got, idle)
			}
			m.Key(0, ui.KeyTab)
			if l.off {
				// MyGo's own caret still blinks in a focused editor.
				if got := m.at(x, y); got != focused {
					t.Fatalf("at Off the focused border did not show in the next frame: %v", got)
				}
				return
			}
			m.Advance(75 * time.Millisecond)
			if mid := m.at(x, y); !between(mid, idle, focused) {
				t.Fatalf("at 75 ms the border was %v, not between %v and %v", mid, idle, focused)
			}
			m.Advance(75 * time.Millisecond)
			if got := m.at(x, y); got != focused {
				t.Fatalf("at 150 ms the border was %v, want %v", got, focused)
			}
		})
	}
}

func TestZeroTransitionLeavesOtherMotion(t *testing.T) {
	text, open := "", false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Transition = 0
		ui.Column(c).Padding(8).Gap(8).Children(func() {
			nui.Input(c, th, &text, nui.InputOptions{Label: "Name", Style: labelRoot("Field")}).Width(240)
			a := nui.Button(c, th, "Details", nui.ButtonOptions{}).OnClick(func() { open = true })
			nui.Popover(c, th, a, &open, nui.PopoverOptions{Width: nui.Set(float32(200)), Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Panel {
					e.Label("Panel")
				}
			}}, func(nui.Theme) { ui.Box(c).Size(10, 40) })
		})
	}, 400, 300)
	r := bounds(t, tt, "Field")
	tt.Key(0, ui.KeyTab)
	if got := tt.Image().RGBAAt(int(r.X), int(r.Y+r.H/2)); got != rgba(nui.Light().Primary) {
		t.Fatalf("with Motion.Transition 0 the focused border did not show at once: %v", got)
	}
	click(t, tt, "Details")
	tt.Advance(50 * time.Millisecond)
	if w := bounds(t, tt, "Panel").W; w >= 200 {
		t.Fatalf("with Motion.Transition 0 the Popover stopped scaling in: width %v", w)
	}
}

func TestFieldSurfacesFadeTheirColors(t *testing.T) {
	type field struct {
		name string
		view func(c *ui.Context, th nui.Theme)
		act  func(t *testing.T, m *motionTester)
	}
	text, tags, choice, query := "", []string{}, "a", nui.SearchState{}
	var number nui.Optional[float64]
	var numberState nui.NumberState
	var tagsState nui.TagsState
	var menu nui.SelectMenuState
	var picked []string
	var pin string
	var pinState nui.PinState
	focus := func(t *testing.T, m *motionTester) { m.Key(0, ui.KeyTab) }
	hover := func(label string) func(t *testing.T, m *motionTester) {
		return func(t *testing.T, m *motionTester) {
			r := bounds(t, m.Tester, label)
			m.Move(r.X+r.W/2, r.Y+r.H/2)
		}
	}
	options := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}
	selectState := submittedSelect(options)
	listSelection := chosenSelection(picked)
	menu.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}})
	query.SetOptions(options)
	fields := []field{
		{"Input", func(c *ui.Context, th nui.Theme) {
			nui.Input(c, th, &text, nui.InputOptions{Label: "Field"}).Width(240)
		}, focus},
		{"Textarea", func(c *ui.Context, th nui.Theme) {
			nui.Textarea(c, th, &text, nui.TextareaOptions{Label: "Field"}).Width(240)
		}, focus},
		{"InputNumber", func(c *ui.Context, th nui.Theme) {
			nui.InputNumber(c, th, &number, &numberState, nui.InputNumberOptions{Label: "Field"}).Width(240)
		}, focus},
		{"InputTags", func(c *ui.Context, th nui.Theme) {
			nui.InputTags(c, th, &tags, &tagsState, nui.InputTagsOptions{Label: "Field"}).Width(240)
		}, focus},
		{"InputMenu", func(c *ui.Context, th nui.Theme) {
			nui.InputMenu(c, th, &query, nui.InputMenuOptions{Label: "Field", OpenOnFocus: nui.Set(false)}).Width(240)
		}, focus},
		{"Select", func(c *ui.Context, th nui.Theme) {
			nui.Select(c, th, &choice, selectState, nui.SelectOptions{Label: "Field"}).Width(240)
		}, hover("Field")},
		{"SelectMenu", func(c *ui.Context, th nui.Theme) {
			nui.SelectMenu(c, th, listSelection, &menu, nui.SelectMenuOptions{Label: "Field"}).Width(240)
		}, hover("Field")},
		{"PinInput", func(c *ui.Context, th nui.Theme) {
			nui.PinInput(c, th, &pin, &pinState, nui.PinInputOptions{Label: "Code", Length: 4})
		}, focus},
	}
	for _, f := range fields {
		for _, l := range motionLevels {
			t.Run(f.name+"/"+l.name, func(t *testing.T) {
				m := newMotionTester(l, 400, 160, f.view)
				checkFade(t, m, !l.off, func() { f.act(t, m) })
			})
		}
	}
}

func TestMenuHighlightCrossFades(t *testing.T) {
	var state nui.MenuState
	state.SetItems([]nui.MenuItem{{ID: "edit", Label: "Edit"}, {ID: "copy", Label: "Copy"}, {ID: "share", Label: "Share"}})
	m := newMotionTester(motionFull, 400, 300, func(c *ui.Context, th nui.Theme) {
		a := nui.Button(c, th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{})
	})
	click(t, m.Tester, "Actions")
	m.Advance(300 * time.Millisecond) // the entrance and the first highlight
	first, second := bounds(t, m.Tester, "Edit"), bounds(t, m.Tester, "Copy")
	at := func(r ui.Rect) color.RGBA { return m.at(r.X+3, r.Y+r.H/2) }
	lit, idle := at(first), at(second)
	if lit == idle {
		t.Fatalf("the first row is not highlighted: %v", lit)
	}
	m.Key(0, ui.KeyDown)
	m.Advance(75 * time.Millisecond)
	in, out := at(second), at(first)
	if !between(in, idle, lit) || !between(out, lit, idle) {
		t.Fatalf("at 75 ms the rows did not cross-fade: second %v, first %v (idle %v, lit %v)", in, out, idle, lit)
	}
	m.Advance(200 * time.Millisecond)
	if at(second) != lit || at(first) != idle {
		t.Fatalf("the highlight did not arrive: second %v, first %v", at(second), at(first))
	}
}

func TestCardCheckboxFadesToChecked(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			checked := false
			m := newMotionTester(l, 400, 140, func(c *ui.Context, th nui.Theme) {
				nui.Checkbox(c, th, &checked, nui.CheckboxOptions{Label: "Card", Description: "A card choice", Variant: nui.ChoiceCard}).Width(260)
			})
			checkFade(t, m, !l.off, func() {
				checked = true
				m.Frame()
			})
		})
	}
}

// Holding Down in a long list keeps colour fades on the rows that change
// and does the same as with animations off.
func TestHeldKeyInLongSelectMenuMatchesOff(t *testing.T) {
	items := make([]nui.ListboxItem, 500)
	for i := range items {
		items[i] = nui.ListboxItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %03d", i)}
	}
	type outcome struct {
		active          string
		first, last     int
		highlights      int
		builds, settled int
	}
	run := func(l motionLevel) outcome {
		var value []string
		var state nui.SelectMenuState
		highlights := 0
		listSelection := chosenSelection(value)
		state.SetItems(items)
		m := newMotionTester(l, 500, 500, func(c *ui.Context, th nui.Theme) {
			nui.SelectMenu(c, th, listSelection, &state, nui.SelectMenuOptions{Label: "Items", OnHighlight: func(string) { highlights++ }}).Width(300)
		})
		click(t, m.Tester, "Items")
		m.Advance(300 * time.Millisecond)
		// The Tester settles each key with up to 20 builds at a standing
		// clock while anything animates, which a window paces at the
		// display's rate: count the builds while the clock runs.
		held := 0
		for range 30 {
			m.KeyRepeat(0, ui.KeyDown)
			b, _ := m.span(33 * time.Millisecond)
			held += b
		}
		settled, _ := m.span(500 * time.Millisecond)
		first, last := state.Listbox.List.Visible()
		return outcome{state.Listbox.Active, first, last, highlights, held, settled}
	}
	full, off := run(motionFull), run(motionOff)
	if full.active != off.active || full.first != off.first || full.last != off.last || full.highlights != off.highlights {
		t.Fatalf("holding Down differs from Off: full %+v, off %+v", full, off)
	}
	if full.active != "29" && full.active != "30" {
		t.Fatalf("held Down reached item %q", full.active)
	}
	// About a second of keys at 60 Hz: at most a build a frame while rows
	// fade, and none once they arrive.
	if full.builds > 66 || full.settled > 12 {
		t.Fatalf("held Down built %d times, and %d more after the keys (Off: %d)", full.builds, full.settled, off.builds)
	}
}

func TestCarouselDotFadesToCurrent(t *testing.T) {
	items := []nui.CarouselItem{
		{ID: "a", Label: "Slide A", Build: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "A") }},
		{ID: "b", Label: "Slide B", Build: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "B") }},
		{ID: "c", Label: "Slide C", Build: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "C") }},
	}
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			var s nui.CarouselState
			m := newMotionTester(l, 500, 300, func(c *ui.Context, th nui.Theme) {
				nui.Carousel(c, th, &s, items, nui.CarouselOptions{Label: "Slides", Dots: true, Height: 120}).Width(400)
			})
			one, two := bounds(t, m.Tester, "Go to slide 1"), bounds(t, m.Tester, "Go to slide 2")
			at := func(r ui.Rect) color.RGBA { return m.at(r.X+r.W/2, r.Y+r.H/2) }
			current, idle := at(one), at(two)
			if current == idle {
				t.Fatalf("the current dot looks idle: %v", current)
			}
			click(t, m.Tester, "Go to slide 2")
			m.Move(490, 290)
			if !l.off {
				m.Advance(75 * time.Millisecond)
				if in, out := at(two), at(one); !between(in, idle, current) || !between(out, current, idle) {
					t.Fatalf("at 75 ms the dots did not fade: second %v, first %v (idle %v, current %v)", in, out, idle, current)
				}
				m.Advance(300 * time.Millisecond)
			}
			if at(two) != current || at(one) != idle || s.Index != 1 {
				t.Fatalf("the dots did not arrive: second %v, first %v, index %d", at(two), at(one), s.Index)
			}
		})
	}
}

// A file dragged over the drop area takes the hover background on the same
// element and transition as the pointer does. The Tester cannot hold a file
// drag over an element (DropFiles drags and drops at once), so the pointer
// drives the zone here.
func TestFileUploadZoneFadesItsBackground(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			var s nui.FileUploadState
			m := newMotionTester(l, 500, 300, func(c *ui.Context, th nui.Theme) {
				nui.FileUpload(c, th, &s, nui.FileUploadOptions{Label: "Attachments", Description: "Drop files here"}).Width(400)
			})
			r := bounds(t, m.Tester, "Drop files here")
			checkFade(t, m, !l.off, func() { m.Move(r.X+r.W/2, r.Y+r.H/2) })
		})
	}
}

func TestClickableBannerFadesOnHover(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			m := newMotionTester(l, 500, 200, func(c *ui.Context, th nui.Theme) {
				nui.Banner(c, th, nil, nui.BannerOptions{Title: "Update ready", OnSelect: func() {}})
			})
			r := bounds(t, m.Tester, "Update ready")
			checkFade(t, m, !l.off, func() { m.Move(r.X+r.W/2, r.Y+r.H/2) })
		})
	}
}

func TestSidebarRailFadesOnHover(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			collapsed := false
			var state nui.SidebarState
			m := newMotionTester(l, 900, 400, func(c *ui.Context, th nui.Theme) {
				ui.Row(c).Fill().Children(func() {
					nui.Sidebar(c.Key("sidebar"), th, &collapsed, nui.SidebarOptions{Title: "Files", State: &state, Resizable: true, ResizeLabel: "Rail"}, func(c *ui.Context, th nui.Theme, compact bool) {
						ui.Text(c, "Entry")
					})
				})
			})
			r := bounds(t, m.Tester, "Rail")
			checkFade(t, m, !l.off, func() { m.Move(r.X+r.W/2, r.Y+r.H/2) })
		})
	}
}

func TestLinkHoverShowsAtOnce(t *testing.T) {
	m := newMotionTester(motionFull, 300, 100, func(c *ui.Context, th nui.Theme) {
		nui.Link(c, th, "Documentation", nui.LinkOptions{})
	})
	r := bounds(t, m.Tester, "Documentation")
	m.Advance(300 * time.Millisecond)
	before := clone(m)
	m.Move(r.X+r.W/2, r.Y+r.H/2)
	first := clone(m)
	m.idle(t, time.Second, "a hovered Link")
	if changed, share := arrivedShare(before, first, clone(m)); changed == 0 || share != 1 {
		t.Fatalf("the Link's text colour did not change in the next frame: %d changed, %.0f%% there", changed, share*100)
	}
}

// Hover changes that change only text or icon colours show at once at every
// level, as MyGo's transitions do not reach text colour.
func TestTextOnlyHoverShowsAtOnce(t *testing.T) {
	tab := "one"
	nav := "home"
	var navState nui.NavigationState
	cases := []struct {
		name, target string
		view         func(c *ui.Context, th nui.Theme)
	}{
		{"Breadcrumb", "Projects", func(c *ui.Context, th nui.Theme) {
			nui.Breadcrumb(c, th, []nui.BreadcrumbItem{{ID: "home", Label: "Home", OnSelect: func() {}}, {ID: "projects", Label: "Projects", OnSelect: func() {}}, {ID: "here", Label: "Here"}}, nui.BreadcrumbOptions{})
		}},
		{"Tabs", "Two", func(c *ui.Context, th nui.Theme) {
			nui.Tabs(c, th, &tab, []nui.TabItem{{ID: "one", Label: "One"}, {ID: "two", Label: "Two"}}, nui.TabsOptions{Label: "Sections", Content: nui.Set(false)}).Width(300)
		}},
		{"NavigationMenu link", "Settings", func(c *ui.Context, th nui.Theme) {
			nui.NavigationMenu(c, th, &nav, &navState, []nui.NavigationItem{{ID: "home", Label: "Home"}, {ID: "settings", Label: "Settings"}}, nui.NavigationOptions{Variant: nui.LinkVariant})
		}},
		{"User", "Ada Lovelace", func(c *ui.Context, th nui.Theme) {
			nui.User(c, th, nui.UserOptions{Name: "Ada Lovelace", Description: "Analyst", OnActivate: func() {}})
		}},
	}
	for _, tc := range cases {
		for _, l := range motionLevels {
			t.Run(tc.name+"/"+l.name, func(t *testing.T) {
				m := newMotionTester(l, 500, 160, tc.view)
				r := bounds(t, m.Tester, tc.target)
				checkFade(t, m, false, func() { m.Move(r.X+r.W/2, r.Y+r.H/2) })
			})
		}
	}
}

// Items highlight, hover or select with a colour fade at Full and Reduced,
// and at once at Off.
func TestItemSurfacesFadeTheirColors(t *testing.T) {
	type item struct {
		name    string
		view    func(c *ui.Context, th nui.Theme)
		prepare func(t *testing.T, m *motionTester)
		act     func(t *testing.T, m *motionTester)
	}
	hover := func(label string) func(t *testing.T, m *motionTester) {
		return func(t *testing.T, m *motionTester) {
			r := bounds(t, m.Tester, label)
			m.Move(r.X+r.W/2, r.Y+r.H/2)
		}
	}
	press := func(label string) func(t *testing.T, m *motionTester) {
		return func(t *testing.T, m *motionTester) { click(t, m.Tester, label) }
	}
	none := func(*testing.T, *motionTester) {}
	options := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Gamma"}}
	listItems := []nui.ListboxItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}
	actions := []nui.CommandAction{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}
	month := nui.Date{Year: 2024, Month: 2, Day: 1}
	items := func() []item {
		var listSel, menuSel, groupSel []string
		var listState nui.ListboxState
		var menuState nui.SelectMenuState
		var search nui.SearchState
		var palette nui.CommandPaletteState
		var tree nui.TreeState
		var nav nui.NavigationState
		var context nui.MenuState
		var calendar nui.CalendarState
		var date nui.DateSelection
		choice, radio, current := "a", "a", "home"
		selectOpen, inputOpen := true, true
		palette.SetIndex(nui.NewCommandIndex(actions))
		palette.Open = true
		tree.SetNodes([]nui.TreeNode{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}})
		calendar.Month, calendar.Active = month, month
		selectState := submittedSelect(options)
		listSelection1 := chosenSelection(listSel)
		listState.SetItems(listItems)
		listSelection2 := chosenSelection(menuSel)
		menuState.SetItems(listItems)
		search.SetOptions(options)
		context.SetItems([]nui.MenuItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}})
		return []item{
			{"Button", func(c *ui.Context, th nui.Theme) { nui.Button(c, th, "Save", nui.ButtonOptions{}) }, none, hover("Save")},
			{"Listbox", func(c *ui.Context, th nui.Theme) {
				nui.Listbox(c, th, listSelection1, &listState, nui.ListboxOptions{Label: "List"}).Width(240)
			}, none, hover("Beta")},
			{"Select rows", func(c *ui.Context, th nui.Theme) {
				nui.Select(c, th, &choice, selectState, nui.SelectOptions{Label: "Choice", Open: &selectOpen}).Width(240)
			}, none, hover("Gamma")},
			{"InputMenu rows", func(c *ui.Context, th nui.Theme) {
				nui.InputMenu(c, th, &search, nui.InputMenuOptions{Label: "Search", Open: &inputOpen}).Width(240)
			}, none, hover("Gamma")},
			{"SelectMenu rows", func(c *ui.Context, th nui.Theme) {
				nui.SelectMenu(c, th, listSelection2, &menuState, nui.SelectMenuOptions{Label: "Menu"}).Width(240)
			}, press("Menu"), hover("Gamma")},
			{"CommandPalette rows", func(c *ui.Context, th nui.Theme) {
				nui.CommandPalette(c, th, &palette, nui.CommandPaletteOptions{SearchInput: nui.Set(false)})
			}, func(t *testing.T, m *motionTester) {
				awaitAdvancing(t, m.Tester, func() bool { return !palette.Searching() && len(palette.Results.Items) > 0 })
			}, hover("Gamma")},
			{"ContextMenu rows", func(c *ui.Context, th nui.Theme) {
				a := ui.Box(c).Size(200, 60).Label("Area")
				nui.ContextMenu(c, th, a, &context, nui.MenuOptions{})
			}, func(t *testing.T, m *motionTester) {
				if err := m.RightClick("Area"); err != nil {
					t.Fatal(err)
				}
			}, func(t *testing.T, m *motionTester) { m.Key(0, ui.KeyDown) }},
			{"NavigationMenu pill", func(c *ui.Context, th nui.Theme) {
				nui.NavigationMenu(c, th, &current, &nav, []nui.NavigationItem{{ID: "home", Label: "Home"}, {ID: "settings", Label: "Settings"}}, nui.NavigationOptions{})
			}, none, hover("Settings")},
			{"Tree rows", func(c *ui.Context, th nui.Theme) {
				nui.Tree(c, th, &tree, nui.TreeOptions{Label: "Files"}).Width(240).Height(120)
			}, none, hover("Beta")},
			{"Calendar cells", func(c *ui.Context, th nui.Theme) {
				nui.Calendar(c, th, &date, &calendar, nui.CalendarOptions{Label: "Calendar", Today: nui.Set(month)})
			}, none, hover("Calendar 2024-02-14")},
			{"RadioGroup card", func(c *ui.Context, th nui.Theme) {
				nui.RadioGroup(c, th, &radio, options, nui.RadioGroupOptions{Label: "Plan", Variant: nui.ChoiceCard}).Width(240)
			}, none, press("Beta")},
			{"CheckboxGroup card", func(c *ui.Context, th nui.Theme) {
				nui.CheckboxGroup(c, th, &groupSel, options, nui.CheckboxGroupOptions{Label: "Channels", Variant: nui.ChoiceCard}).Width(240)
			}, none, press("Beta")},
		}
	}
	for i := range len(items()) {
		for _, l := range motionLevels {
			it := items()[i]
			t.Run(it.name+"/"+l.name, func(t *testing.T) {
				m := newMotionTester(l, 700, 560, it.view)
				it.prepare(t, m)
				m.Move(695, 555)
				checkFade(t, m, !l.off, func() { it.act(t, m) })
				if l.off && it.name == "Calendar cells" {
					m.idle(t, time.Second, "a hovered Calendar cell at Off")
				}
			})
		}
	}
}

// motionLevel is one way a window resolves nui's motion: Full, Reduced
// through the desktop's preference or through the theme, or Off.
type motionLevel struct {
	name    string
	desktop bool // the desktop asks for reduced motion
	reduce  bool // the theme's Motion.Reduce
	off     bool // AppConfig.DisableAnimations
}

var (
	motionFull           = motionLevel{name: "full"}
	motionReducedDesktop = motionLevel{name: "reduced-desktop", desktop: true}
	motionReducedTheme   = motionLevel{name: "reduced-theme", reduce: true}
	motionOff            = motionLevel{name: "off", off: true}
	motionLevels         = []motionLevel{motionFull, motionReducedDesktop, motionReducedTheme, motionOff}
)

// reduced reports whether the level is one of the Reduced ones.
func (l motionLevel) reduced() bool { return l.desktop || l.reduce }

// config returns the light AppConfig of the level.
func (l motionLevel) config() nui.AppConfig {
	light := nui.Light()
	light.Motion.Reduce = l.reduce
	return nui.AppConfig{Mode: nui.LightMode, Light: light, Dark: nui.Dark(), DisableAnimations: l.off}
}

// motionTester runs a view at a motion level, counting the builds of the
// view and the frames painted whole. A frame that only paints parts again,
// as a spinner's, is not a whole paint: check FramePending for those.
type motionTester struct {
	*ui.Tester
	builds, paints int
}

// newMotionTester runs view, given the theme the level resolves, in a
// width×height window.
func newMotionTester(l motionLevel, width, height int, view func(c *ui.Context, th nui.Theme)) *motionTester {
	m := &motionTester{}
	config := l.config()
	m.Tester = ui.NewTesterWith(func(c *ui.Context) {
		m.builds++
		th := nui.App(c, config)
		ui.Column(c).Key("motion-frame").Fill().Padding(8).Gap(8).
			Draw(func(*ui.Painter, ui.Rect) { m.paints++ }).
			Children(func() { view(c, th) })
	}, width, height, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: l.desktop}})
	return m
}

// span advances the clock by d and returns how many builds and whole paints
// it took.
func (m *motionTester) span(d time.Duration) (builds, paints int) {
	b, p := m.builds, m.paints
	m.Advance(d)
	return m.builds - b, m.paints - p
}

// at returns the colour painted at x, y.
func (m *motionTester) at(x, y float32) color.RGBA { return m.Image().RGBAAt(int(x), int(y)) }

// idle fails when the window builds, paints or asks for a frame while the
// clock advances by d.
func (m *motionTester) idle(t *testing.T, d time.Duration, what string) {
	t.Helper()
	if b, p := m.span(d); b != 0 || p != 0 || m.FramePending() {
		t.Fatalf("%s: %d builds and %d paints in %v (pending=%v)", what, b, p, d, m.FramePending())
	}
}

// between reports whether every channel of v lies between those of a and b,
// and v is neither.
func between(v, a, b color.RGBA) bool {
	in := func(v, a, b uint8) bool { return min(a, b) <= v && v <= max(a, b) }
	return v != a && v != b && in(v.R, a.R, b.R) && in(v.G, a.G, b.G) && in(v.B, a.B, b.B)
}

func TestMotionTesterButtonHoverAtOff(t *testing.T) {
	m := newMotionTester(motionOff, 300, 120, func(c *ui.Context, th nui.Theme) {
		nui.Button(c, th, "Hover me", nui.ButtonOptions{})
	})
	r := bounds(t, m.Tester, "Hover me")
	x, y := r.X+3, r.Y+r.H/2
	idle := m.at(x, y)
	m.Move(r.X+r.W/2, y)
	hover := m.at(x, y)
	if hover == idle {
		t.Fatalf("the hover colour did not show in the next frame: %v", hover)
	}
	m.idle(t, time.Second, "a hovered Button at Off")
	if got := m.at(x, y); got != hover {
		t.Fatalf("the hover colour changed after its frame: %v -> %v", hover, got)
	}
}

// offIdleView builds every continuous activity indicator.
func offIdleView(table *nui.TableState[string], marquee *nui.MarqueeState, carousel *nui.CarouselState) func(c *ui.Context, th nui.Theme) {
	cols := []nui.TableColumn[string]{{ID: "name", Title: "Name", Width: 200, Value: func(v string) string { return v }}}
	slides := []nui.CarouselItem{
		{ID: "a", Label: "Slide A", Build: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "A") }},
		{ID: "b", Label: "Slide B", Build: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "B") }},
	}
	return func(c *ui.Context, th nui.Theme) {
		nui.Button(c.Key("button"), th, "Saving", nui.ButtonOptions{Loading: true})
		nui.Skeleton(c.Key("skeleton"), th, nui.SkeletonOptions{})
		nui.Progress(c.Key("progress"), th, 0, nui.ProgressOptions{Label: "Busy", Indeterminate: true})
		nui.Table(c.Key("table"), th, table, cols, nui.TableOptions{Label: "Rows", Loading: true, Height: 120}).Width(300)
		nui.Marquee(c.Key("marquee"), th, marquee, nui.MarqueeOptions{Label: "Logos"}, func() { ui.Text(c, "Partner") }).Width(300)
		nui.Carousel(c.Key("carousel"), th, carousel, slides, nui.CarouselOptions{Label: "Slides", Autoplay: 300 * time.Millisecond, Height: 60}).Width(300)
	}
}

func TestOffIdleWindowStaysIdle(t *testing.T) {
	var table nui.TableState[string]
	table.SetRows([]string{"One", "Two"}, func(v string) string { return v })
	var marquee nui.MarqueeState
	var carousel nui.CarouselState
	m := newMotionTester(motionOff, 600, 700, offIdleView(&table, &marquee, &carousel))
	b, p := m.span(2 * time.Second)
	if b > 2 || p > b || m.FramePending() {
		t.Fatalf("an idle window at Off built %d times and painted %d frames in 2s (pending=%v)", b, p, m.FramePending())
	}
	m.idle(t, time.Second, "an idle window at Off")
	if carousel.Index != 0 || marquee.Offset != 0 {
		t.Fatalf("content travelled at Off: carousel %d, marquee %v", carousel.Index, marquee.Offset)
	}
}

func TestOffStateChangesShowAtOnce(t *testing.T) {
	tab, open, modal := "first", []string{}, true
	tabs := []nui.TabItem{{ID: "first", Label: "First"}, {ID: "second", Label: "Second"}, {ID: "third", Label: "Third"}}
	items := []nui.AccordionItem{{ID: "q", Label: "Question", Content: func(c *ui.Context, _ nui.Theme) { ui.Text(c, "Answer text").Label("Answer") }}}
	m := newMotionTester(motionOff, 700, 500, func(c *ui.Context, th nui.Theme) {
		nui.Tabs(c.Key("tabs"), th, &tab, tabs, nui.TabsOptions{Label: "Sections", Content: nui.Set(false)}).Width(400)
		nui.Accordion(c.Key("accordion"), th, &open, items, nui.AccordionOptions{}).Width(400)
		ui.Text(c.Key("below"), "Below")
		nui.ModalWithOptions(c.Key("modal"), th, &modal, nui.ModalOptions{Title: "Dialog"}, func(nui.Theme) { ui.Text(c, "Dialog body") })
	})
	if !m.HasText("Dialog body") {
		t.Fatal("the Modal did not show")
	}
	third := bounds(t, m.Tester, "Third")
	idle := m.at(third.X+3, third.Y+third.H/2)
	tab, open, modal = "third", []string{"q"}, false
	m.Frame()
	if m.HasText("Dialog body") {
		t.Fatal("the Modal stayed after its close")
	}
	if got := m.at(third.X+3, third.Y+third.H/2); got == idle || got != rgba(nui.Light().Primary) {
		t.Fatalf("the pill did not move to the third trigger at once: %v -> %v", idle, got)
	}
	answer, below := bounds(t, m.Tester, "Answer"), bounds(t, m.Tester, "Below")
	if below.Y < answer.Y+answer.H {
		t.Fatalf("the item was not fully open in the next frame: answer %v, below %v", answer, below)
	}
	m.idle(t, time.Second, "state changes at Off")
}

func TestTurningAnimationsOffMidEntrance(t *testing.T) {
	open, off, draft := false, false, ""
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode, DisableAnimations: off})
		nui.Button(c, th, "Open", nui.ButtonOptions{}).OnClick(func() { open = true })
		if p := nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Edit"}, func(inner nui.Theme) {
			nui.Input(c.Key("draft"), inner, &draft, nui.InputOptions{Label: "Draft"})
		}); p.Valid() {
			p.Label("Dialog panel")
		}
	}, 800, 500)
	click(t, tt, "Open")
	tt.Advance(20 * time.Millisecond)
	click(t, tt, "Draft")
	tt.Type("kept")
	tt.Advance(30 * time.Millisecond)
	if w := bounds(t, tt, "Dialog panel").W; w >= 512 {
		t.Fatalf("the Modal was not still entering at 50 ms: width %v", w)
	}
	off = true
	tt.Frame()
	tt.Advance(150 * time.Millisecond) // 200 ms after it opened
	if w := bounds(t, tt, "Dialog panel").W; w != 512 {
		t.Fatalf("the Modal was not fully shown by 200 ms: width %v", w)
	}
	if !tt.Focused("Draft") || draft != "kept" {
		t.Fatalf("turning animations off lost focus (%v) or the draft (%q)", tt.Focused("Draft"), draft)
	}
	if tt.FramePending() {
		t.Fatal("frames were still requested at Off")
	}
}

func TestTurningAnimationsBackOn(t *testing.T) {
	open, off := false, true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode, DisableAnimations: off})
		ui.Column(c).Width(300).Children(func() {
			nui.Collapsible(c.Key("details"), th, &open, nui.CollapsibleOptions{Label: "Details"}, func(nui.Theme) {
				ui.Box(c).Size(200, 100)
			})
			ui.Text(c.Key("below"), "Below")
		})
	}, 400, 400)
	closed := bounds(t, tt, "Below").Y
	off = false
	tt.Frame()
	open = true
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	mid := bounds(t, tt, "Below").Y
	tt.Advance(200 * time.Millisecond)
	if end := bounds(t, tt, "Below").Y; mid <= closed || mid >= end || end < closed+100 {
		t.Fatalf("the content height did not animate open: closed at %v, at 100 ms %v, open at %v", closed, mid, end)
	}
}

func TestThemedSubtreeOptsOutOfMotion(t *testing.T) {
	inside, outside := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Row(c).Gap(16).Children(func() {
			ui.Column(c.Key("outside")).Width(200).Children(func() {
				nui.Collapsible(c, th, &outside, nui.CollapsibleOptions{Label: "Outside"}, func(nui.Theme) { ui.Box(c).Size(100, 100) })
				ui.Text(c, "Below outside")
			})
			still := th
			still.Motion.Disabled = true
			nui.Themed(c.Key("inside"), still, func(th nui.Theme) {
				nui.Collapsible(c, th, &inside, nui.CollapsibleOptions{Label: "Inside"}, func(nui.Theme) { ui.Box(c).Size(100, 100) })
				ui.Text(c, "Below inside")
			}).Width(200)
		})
	}, 500, 400)
	startOut, startIn := bounds(t, tt, "Below outside").Y, bounds(t, tt, "Below inside").Y
	inside, outside = true, true
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	midIn, midOut := bounds(t, tt, "Below inside").Y, bounds(t, tt, "Below outside").Y
	tt.Advance(300 * time.Millisecond)
	endIn, endOut := bounds(t, tt, "Below inside").Y, bounds(t, tt, "Below outside").Y
	if endIn < startIn+100 || midIn != endIn {
		t.Fatalf("the subtree with motion disabled animated: %v, %v at 100 ms, %v", startIn, midIn, endIn)
	}
	if midOut <= startOut || midOut >= endOut {
		t.Fatalf("the window outside the subtree did not animate: %v, %v at 100 ms, %v", startOut, midOut, endOut)
	}
}

func TestSkeletonAnimatePrecedence(t *testing.T) {
	for _, l := range motionLevels {
		for _, animate := range []nui.Optional[bool]{{}, nui.Set(true), nui.Set(false)} {
			t.Run(fmt.Sprintf("%s/%v", l.name, animate), func(t *testing.T) {
				m := newMotionTester(l, 300, 100, func(c *ui.Context, th nui.Theme) {
					nui.Skeleton(c, th, nui.SkeletonOptions{Animate: animate})
				})
				m.Advance(50 * time.Millisecond)
				before, pulses := slices.Clone(m.Image().Pix), false
				for range 4 {
					m.Advance(250 * time.Millisecond)
					pulses = pulses || !slices.Equal(before, m.Image().Pix)
				}
				want := !l.off && (!animate.Set || animate.Value)
				if pulses != want || m.FramePending() != want {
					t.Fatalf("pulses=%v pending=%v, want %v", pulses, m.FramePending(), want)
				}
			})
		}
	}
}

func TestModalTransitionPrecedence(t *testing.T) {
	red := ui.RGB(220, 0, 0)
	for _, l := range motionLevels {
		for _, transition := range []nui.Optional[bool]{{}, nui.Set(true), nui.Set(false)} {
			t.Run(fmt.Sprintf("%s/%v", l.name, transition), func(t *testing.T) {
				open := false
				m := newMotionTester(l, 800, 500, func(c *ui.Context, th nui.Theme) {
					nui.Button(c, th, "Open", nui.ButtonOptions{}).OnClick(func() { open = true })
					if p := nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Edit", Transition: transition, UI: nui.Styles{nui.Panel: {Background: nui.Set(red)}}}, func(nui.Theme) {
						ui.Box(c).Size(10, 120)
					}); p.Valid() {
						p.Label("Dialog panel")
					}
				})
				click(t, m.Tester, "Open")
				m.Advance(50 * time.Millisecond)
				r := bounds(t, m.Tester, "Dialog panel")
				pixel := m.at(r.X+4, r.Y+r.H-4)
				off := l.off || (transition.Set && !transition.Value)
				switch {
				case off:
					if r.W != 512 || pixel != rgba(red) {
						t.Fatalf("not shown at once: width %v, pixel %v", r.W, pixel)
					}
				case l.reduced():
					if r.W != 512 || pixel == rgba(red) {
						t.Fatalf("Reduced did not fade without scaling: width %v, pixel %v", r.W, pixel)
					}
				default:
					if r.W >= 512 || pixel == rgba(red) {
						t.Fatalf("Full did not scale and fade in: width %v, pixel %v", r.W, pixel)
					}
				}
				m.Advance(300 * time.Millisecond)
				if r := bounds(t, m.Tester, "Dialog panel"); r.W != 512 || m.at(r.X+4, r.Y+r.H-4) != rgba(red) {
					t.Fatalf("the Modal did not settle: %v", r)
				}
				if off {
					open = false
					m.Frame()
					if _, ok := m.Find("Dialog panel"); ok {
						t.Fatal("the Modal did not disappear in a single frame")
					}
					if l.off {
						// Elsewhere the button taking focus back fades its colours.
						m.idle(t, time.Second, "a closed Modal at Off")
					}
				}
			})
		}
	}
}

func TestPopoverEntranceAtEachLevel(t *testing.T) {
	red := ui.RGB(220, 0, 0)
	// Disabled wins when the theme and the desktop both ask for reduced motion.
	offEverywhere := motionLevel{name: "off-reduced", desktop: true, reduce: true, off: true}
	for _, l := range append(slices.Clone(motionLevels), offEverywhere) {
		t.Run(l.name, func(t *testing.T) {
			open := false
			m := newMotionTester(l, 500, 300, func(c *ui.Context, th nui.Theme) {
				a := nui.Button(c, th, "Details", nui.ButtonOptions{}).OnClick(func() { open = true })
				nui.Popover(c, th, a, &open, nui.PopoverOptions{Width: nui.Set(float32(200)), UI: nui.Styles{nui.Panel: {Background: nui.Set(red)}}, Style: func(slot nui.Slot, e ui.Element) {
					if slot == nui.Panel {
						e.Label("Panel")
					}
				}}, func(nui.Theme) { ui.Box(c).Size(10, 40) })
			})
			click(t, m.Tester, "Details")
			if l.off {
				r := bounds(t, m.Tester, "Panel")
				if r.W != 200 || m.at(r.X+3, r.Y+r.H-3) != rgba(red) {
					t.Fatalf("not fully shown in its first frame: %v %v", r, m.at(r.X+3, r.Y+r.H-3))
				}
				m.idle(t, time.Second, "an open Popover at Off")
				return
			}
			m.Advance(50 * time.Millisecond)
			r := bounds(t, m.Tester, "Panel")
			pixel := m.at(r.X+3, r.Y+r.H-3)
			if pixel == rgba(red) {
				t.Fatalf("the panel did not fade in: %v", pixel)
			}
			if scaled := r.W < 200; scaled != (l == motionFull) {
				t.Fatalf("scaled=%v at %s: %v", scaled, l.name, r)
			}
		})
	}
}

// Content expanding moves what follows it, so it opens at once under reduced
// motion as at Off (design D9).
func TestCollapsibleHeightAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			open := false
			m := newMotionTester(l, 400, 400, func(c *ui.Context, th nui.Theme) {
				nui.Collapsible(c.Key("details"), th, &open, nui.CollapsibleOptions{Label: "Details"}, func(nui.Theme) {
					ui.Box(c).Size(200, 100)
				})
				ui.Text(c.Key("below"), "Below")
			})
			closed := bounds(t, m.Tester, "Below").Y
			open = true
			m.Frame()
			first := bounds(t, m.Tester, "Below").Y
			m.Advance(300 * time.Millisecond)
			end := bounds(t, m.Tester, "Below").Y
			if end < closed+100 {
				t.Fatalf("the content did not open: %v -> %v", closed, end)
			}
			if animated := first != end; animated != (l == motionFull) {
				t.Fatalf("animated=%v: closed %v, next frame %v, open %v", animated, closed, first, end)
			}
		})
	}
}

// The overlay exits rely on MyGo copying a PopoverBase panel, built
// directly in the overlay layer, as it leaves: the copy paints for its
// ExitDuration and takes no input (design D6).
func TestUpstreamPopoverBaseExitCopy(t *testing.T) {
	open, behind := true, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(20).Gap(8).Children(func() {
			anchor := ui.PrimaryButton(c, "Anchor")
			ui.PrimaryButton(c, "Behind").OnClick(func() { behind++ })
			ui.PopoverBase(c, anchor, &open, func(panel ui.Element) {
				panel.Size(200, 120).Background(ui.RGB(220, 0, 0)).Label("Panel").
					Transition(ui.ElementTransition{Exit: &ui.Motion{Scale: .95}, ExitDuration: 100 * time.Millisecond})
			})
		})
	}, 400, 300)
	panel := bounds(t, tt, "Panel")
	under := bounds(t, tt, "Behind")
	if cx, cy := under.X+under.W/2, under.Y+under.H/2; cx < panel.X || cx > panel.X+panel.W || cy < panel.Y || cy > panel.Y+panel.H {
		t.Fatalf("the button %v is not under the panel %v", under, panel)
	}
	if redPixels(tt.Image(), panel) == 0 {
		t.Fatal("the open panel painted nothing")
	}
	open = false
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	tt.ClickAt(under.X+under.W/2, under.Y+under.H/2)
	if behind != 1 {
		t.Fatalf("a click 30 ms into the exit did not reach the button behind: %d", behind)
	}
	tt.Advance(20 * time.Millisecond)
	if n := redPixels(tt.Image(), panel); n == 0 {
		t.Fatal("the exit copy was not painted at 50 ms")
	}
	tt.Advance(50 * time.Millisecond)
	if n := redPixels(tt.Image(), panel); n != 0 {
		t.Fatalf("the exit copy was still painted at 100 ms: %d pixels", n)
	}
}

// redExtent returns the box of the red-tinted pixels of r and how red the
// reddest is (0 to 255): a red panel fading shows less, and one scaling a
// smaller box.
func redExtent(im *image.RGBA, r ui.Rect) (box ui.Rect, strength int) {
	x0, y0, x1, y1 := 1<<30, 1<<30, -1, -1
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := im.RGBAAt(x, y)
			if tint := int(p.R) - int(p.G); redSurfacePixel(im, x, y) {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
				strength = max(strength, tint)
			}
		}
	}
	if x1 < 0 {
		return ui.Rect{}, 0
	}
	return ui.Rect{X: float32(x0), Y: float32(y0), W: float32(x1 - x0 + 1), H: float32(y1 - y0 + 1)}, strength
}

var redPanel = nui.Styles{nui.Panel: {Background: nui.Set(ui.RGB(220, 0, 0))}}

// popoverView is a red Popover on an anchor, over a button behind it.
func popoverView(open *bool, behind *int, inside *int) func(c *ui.Context, th nui.Theme) {
	return func(c *ui.Context, th nui.Theme) {
		a := nui.Button(c.Key("anchor"), th, "Details", nui.ButtonOptions{}).OnClick(func() { *open = !*open })
		nui.Button(c.Key("behind"), th, "Behind", nui.ButtonOptions{}).OnClick(func() { *behind++ })
		nui.Popover(c.Key("popover"), th, a, open, nui.PopoverOptions{Width: nui.Set(float32(220)), UI: redPanel, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Panel {
				e.Label("Panel")
			}
		}}, func(th nui.Theme) {
			ui.Box(c).Height(60)
			nui.Button(c.Key("inside"), th, "Inside", nui.ButtonOptions{}).OnClick(func() { *inside++ })
		})
	}
}

func TestPopoverExitAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			open, behind, inside := true, 0, 0
			m := newMotionTester(l, 500, 400, popoverView(&open, &behind, &inside))
			m.Advance(300 * time.Millisecond)
			region := ui.Rect{W: 500, H: 400}
			rest, full := redExtent(m.Image(), region)
			m.Key(0, ui.KeyEscape)
			if open {
				t.Fatal("Escape did not close the Popover")
			}
			if l.off {
				if box, _ := redExtent(m.Image(), region); box.W != 0 {
					t.Fatalf("at Off the panel stayed: %v", box)
				}
				m.idle(t, time.Second, "a closed Popover at Off")
				return
			}
			m.Advance(50 * time.Millisecond)
			box, strength := redExtent(m.Image(), region)
			if box.W == 0 || strength >= full {
				t.Fatalf("at 50 ms the panel was not painted, partly transparent: %v strength %d of %d", box, strength, full)
			}
			if smaller := box.W < rest.W-2; smaller != (l == motionFull) {
				t.Fatalf("at 50 ms the panel was %v, at rest %v", box, rest)
			}
			m.Advance(50 * time.Millisecond)
			if box, _ := redExtent(m.Image(), region); box.W != 0 {
				t.Fatalf("at 100 ms the panel was still painted: %v", box)
			}
		})
	}
}

func TestClickThroughALeavingPopover(t *testing.T) {
	open, behind, inside := true, 0, 0
	m := newMotionTester(motionFull, 500, 400, popoverView(&open, &behind, &inside))
	m.Advance(300 * time.Millisecond)
	panel, under := bounds(t, m.Tester, "Panel"), bounds(t, m.Tester, "Behind")
	// A point of the button the panel covers.
	cx, cy := panel.X+20, under.Y+under.H/2
	if cx < under.X || cx > under.X+under.W || cy < panel.Y || cy > panel.Y+panel.H {
		t.Fatalf("the button %v is not under the panel %v", under, panel)
	}
	m.ClickAt(480, 380) // outside, to close it
	if open {
		t.Fatal("pressing outside did not close the Popover")
	}
	m.Advance(30 * time.Millisecond)
	m.ClickAt(cx, cy)
	if behind != 1 || inside != 0 {
		t.Fatalf("the click 30 ms into the exit went to behind=%d inside=%d", behind, inside)
	}
}

func TestReopenDuringAPopoverExit(t *testing.T) {
	open, behind, inside := true, 0, 0
	m := newMotionTester(motionFull, 500, 400, popoverView(&open, &behind, &inside))
	m.Advance(300 * time.Millisecond)
	region := ui.Rect{W: 500, H: 400}
	rest, full := redExtent(m.Image(), region)
	open = false
	m.Frame()
	m.Advance(40 * time.Millisecond)
	_, leaving := redExtent(m.Image(), region)
	open = true
	m.Frame()
	for step := 0; step <= 100; step += 20 {
		box, strength := redExtent(m.Image(), region)
		// It goes on from where the exit left it, not from transparent.
		if strength < leaving {
			t.Fatalf("%d ms after reopening the panel faded to %d, below the %d it left at", step, strength, leaving)
		}
		// One panel shows, where it rests: a second, entering at 95% over
		// the leaving copy, would show an inner edge of its own.
		if box.W > rest.W || box.H > rest.H {
			t.Fatalf("%d ms after reopening the panels covered %v, more than %v", step, box, rest)
		}
		if step == 100 && (box != rest || strength != full) {
			t.Fatalf("100 ms after reopening the panel was %v at %d, want %v at %d", box, strength, rest, full)
		}
		m.Advance(20 * time.Millisecond)
	}
	click(t, m.Tester, "Inside")
	if inside != 1 {
		t.Fatal("the reopened panel took no input")
	}
}

func TestSubmenuLeavesWithItsParent(t *testing.T) {
	var state nui.MenuState
	chosen := 0
	state.SetItems([]nui.MenuItem{{ID: "edit", Label: "Edit"}, {ID: "more", Label: "More", Children: []nui.MenuItem{{ID: "archive", Label: "Archive", OnSelect: func() {
		chosen++
	}}}}})
	m := newMotionTester(motionFull, 600, 400, func(c *ui.Context, th nui.Theme) {
		a := nui.Button(c, th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{UI: redPanel})
	})
	click(t, m.Tester, "Actions")
	m.Advance(300 * time.Millisecond)
	click(t, m.Tester, "More")
	m.Advance(300 * time.Millisecond)
	region := ui.Rect{W: 600, H: 400}
	before, _ := redExtent(m.Image(), region)
	click(t, m.Tester, "Archive")
	if chosen != 1 || state.Open {
		t.Fatalf("choosing the submenu item: chosen=%d open=%v", chosen, state.Open)
	}
	m.Advance(40 * time.Millisecond)
	if box, _ := redExtent(m.Image(), region); box.W == 0 || box.X > before.X+30 || box.X+box.W < before.X+before.W-30 {
		t.Fatalf("the menus did not leave together: %v, open %v", box, before)
	}
	m.Advance(70 * time.Millisecond)
	if box, _ := redExtent(m.Image(), region); box.W != 0 {
		t.Fatalf("a menu was still painted after 100 ms: %v", box)
	}
}

func TestMenuChoiceDoesNotWaitForTheExit(t *testing.T) {
	var state nui.MenuState
	selects := 0
	state.SetItems([]nui.MenuItem{{ID: "edit", Label: "Edit", OnSelect: func() {
		selects++
	}}})
	m := newMotionTester(motionFull, 500, 400, func(c *ui.Context, th nui.Theme) {
		a := nui.Button(c, th, "Actions", nui.ButtonOptions{})
		nui.DropdownMenu(c, th, a, &state, nui.MenuOptions{UI: redPanel})
	})
	click(t, m.Tester, "Actions")
	m.Advance(300 * time.Millisecond)
	m.Key(0, ui.KeyEnter)
	if selects != 1 || !m.Focused("Actions") {
		t.Fatalf("Enter: OnSelect ran %d times, the button focused=%v", selects, m.Focused("Actions"))
	}
	if box, _ := redExtent(m.Image(), ui.Rect{W: 500, H: 400}); box.W == 0 {
		t.Fatal("the menu was not leaving as focus returned")
	}
	m.Advance(time.Second)
	if selects != 1 {
		t.Fatalf("OnSelect ran %d times", selects)
	}
}

func TestTooltipLeavesAtOnceAtOff(t *testing.T) {
	m := newMotionTester(motionOff, 500, 300, func(c *ui.Context, th nui.Theme) {
		a := nui.Button(c, th, "Save", nui.ButtonOptions{})
		nui.Tooltip(c, th, a, "Save the draft", nui.TooltipOptions{DelayDuration: nui.Set(time.Duration(0))})
	})
	r := bounds(t, m.Tester, "Save")
	m.Move(r.X+r.W/2, r.Y+r.H/2)
	m.Advance(100 * time.Millisecond)
	if !m.HasText("Save the draft") {
		t.Fatal("the tooltip did not show")
	}
	m.Move(495, 295)
	if m.HasText("Save the draft") {
		t.Fatal("the tooltip was still shown in the frame after the pointer left")
	}
}

// modalView is a red Modal over a button behind it.
func modalView(open *bool, closes, behind *int, transition nui.Optional[bool]) func(c *ui.Context, th nui.Theme) {
	return func(c *ui.Context, th nui.Theme) {
		nui.Button(c.Key("behind"), th, "Behind", nui.ButtonOptions{}).OnClick(func() { *behind++ })
		nui.ModalWithOptions(c.Key("modal"), th, open, nui.ModalOptions{Title: "Edit", Transition: transition, UI: redPanel, OnClose: func() { *closes++ }}, func(nui.Theme) {
			ui.Text(c, "Modal body")
			ui.Box(c).Height(100)
		})
	}
}

func TestModalExitAtEachLevel(t *testing.T) {
	type run struct {
		level      motionLevel
		transition nui.Optional[bool]
	}
	for _, r := range []run{{motionFull, nui.Optional[bool]{}}, {motionReducedDesktop, nui.Optional[bool]{}}, {motionReducedTheme, nui.Optional[bool]{}}, {motionOff, nui.Optional[bool]{}}, {motionFull, nui.Set(false)}} {
		t.Run(fmt.Sprintf("%s/transition=%v", r.level.name, r.transition), func(t *testing.T) {
			open, closes, behind := true, 0, 0
			m := newMotionTester(r.level, 700, 500, modalView(&open, &closes, &behind, r.transition))
			m.UseScreenReader()
			m.Advance(400 * time.Millisecond)
			region := ui.Rect{W: 700, H: 500}
			rest, full := redExtent(m.Image(), region)
			under := bounds(t, m.Tester, "Behind")
			m.Key(0, ui.KeyEscape)
			if open || closes != 1 {
				t.Fatalf("Escape: open=%v, OnClose ran %d times", open, closes)
			}
			for _, info := range m.AccessAll() {
				if info.Role == ui.RoleDialog || info.Name == "Modal body" {
					t.Fatalf("the leaving Modal is exposed to assistive technology: %+v", info)
				}
			}
			box, _ := redExtent(m.Image(), region)
			still := r.level.off || r.transition.Set
			if still {
				if box.W != 0 {
					t.Fatalf("the Modal left a copy: %v", box)
				}
			} else {
				if box.W == 0 || box.W != rest.W {
					t.Fatalf("the exit did not keep the panel's size: %v, at rest %v", box, rest)
				}
				// The window behind takes input from the first frame of the exit.
				m.ClickAt(under.X+under.W/2, under.Y+under.H/2)
				if behind != 1 {
					t.Fatal("the window behind took no click during the exit")
				}
				m.Advance(100 * time.Millisecond)
				if box, strength := redExtent(m.Image(), region); box.W == 0 || strength >= full {
					t.Fatalf("at 100 ms the panel was not fading: %v at %d of %d", box, strength, full)
				}
				m.Advance(120 * time.Millisecond)
			}
			if box, _ := redExtent(m.Image(), region); box.W != 0 {
				t.Fatalf("the Modal was still painted after its exit: %v", box)
			}
			if closes != 1 {
				t.Fatalf("OnClose ran %d times", closes)
			}
		})
	}
}

func TestSlideoverAndDrawerFadeInPlaceAtReduced(t *testing.T) {
	for _, kind := range []string{"slideover", "drawer"} {
		t.Run(kind, func(t *testing.T) {
			open := false
			drawer := nui.DrawerState{}
			m := newMotionTester(motionReducedTheme, 700, 500, func(c *ui.Context, th nui.Theme) {
				nui.Button(c, th, "Open", nui.ButtonOptions{}).OnClick(func() { open, drawer.Open = true, true })
				mo := nui.ModalOptions{Title: "Sheet", UI: redPanel}
				if kind == "drawer" {
					nui.Drawer(c, th, &drawer, nui.DrawerOptions{ModalOptions: mo}, func(nui.Theme) { ui.Box(c).Height(80) })
				} else {
					nui.Slideover(c, th, &open, nui.SlideoverOptions{ModalOptions: mo, Side: nui.SideRight}, func(nui.Theme) { ui.Box(c).Height(80) })
				}
			})
			click(t, m.Tester, "Open")
			region := ui.Rect{W: 700, H: 500}
			var boxes []ui.Rect
			var strengths []int
			for range 4 {
				m.Advance(50 * time.Millisecond)
				box, strength := redExtent(m.Image(), region)
				boxes, strengths = append(boxes, box), append(strengths, strength)
			}
			for i := range boxes {
				if boxes[i] != boxes[len(boxes)-1] {
					t.Fatalf("the panel moved while it faded in: %v", boxes)
				}
			}
			if strengths[0] >= strengths[1] || strengths[1] >= strengths[3] {
				t.Fatalf("the panel's opacity did not rise over 200 ms: %v", strengths)
			}
		})
	}
}

func TestSlideoverSlidesOutAtFull(t *testing.T) {
	open := true
	m := newMotionTester(motionFull, 700, 500, func(c *ui.Context, th nui.Theme) {
		nui.Slideover(c, th, &open, nui.SlideoverOptions{Title: "Sheet", UI: redPanel, Side: nui.SideLeft}, func(nui.Theme) { ui.Box(c).Height(80) })
	})
	m.Advance(400 * time.Millisecond)
	region := ui.Rect{W: 700, H: 500}
	rest, _ := redExtent(m.Image(), region)
	open = false
	m.Frame()
	m.Advance(100 * time.Millisecond)
	if mid, _ := redExtent(m.Image(), region); mid.W == 0 || mid.X+mid.W >= rest.X+rest.W {
		t.Fatalf("at 100 ms the panel was not sliding toward the left edge: %v (at rest %v)", mid, rest)
	}
	m.Advance(120 * time.Millisecond)
	if box, _ := redExtent(m.Image(), region); box.W != 0 {
		t.Fatalf("the panel stayed after 200 ms: %v", box)
	}
}

func toastView(th nui.Theme, c *ui.Context) {
	nui.Button(c, th, "Notify", nui.ButtonOptions{}).OnClick(func() {
		nui.Toast(c, th, nui.ToastOptions{ID: "note", Title: "Saved", Timeout: time.Hour, Progress: nui.Set(false)})
	})
	nui.ToastViewport(c, th, nui.ToastViewportOptions{})
}

func TestToastFadesInPlaceAtReduced(t *testing.T) {
	m := newMotionTester(motionReducedDesktop, 600, 400, func(c *ui.Context, th nui.Theme) { toastView(th, c) })
	click(t, m.Tester, "Notify")
	m.Move(5, 5)
	var ys []float32
	for range 5 {
		ys = append(ys, bounds(t, m.Tester, "Saved").Y)
		m.Advance(50 * time.Millisecond)
	}
	for _, y := range ys {
		if y != ys[len(ys)-1] {
			t.Fatalf("a toast at Reduced slid: %v", ys)
		}
	}
}

func TestToastExitTakes200msAtFull(t *testing.T) {
	m := newMotionTester(motionFull, 600, 400, func(c *ui.Context, th nui.Theme) {
		toastView(th, c)
		nui.Button(c, th, "Dismiss", nui.ButtonOptions{}).OnClick(func() { nui.CloseToast(c, "note") })
	})
	click(t, m.Tester, "Notify")
	m.Advance(400 * time.Millisecond)
	panel := bounds(t, m.Tester, "Saved")
	// The pixels of the toast's title that differ from the white window.
	at := func() int {
		n := 0
		im := m.Image()
		for y := int(panel.Y); y < int(panel.Y+panel.H); y++ {
			for x := int(panel.X); x < int(panel.X+panel.W); x++ {
				if p := im.RGBAAt(x, y); p.R < 250 || p.G < 250 || p.B < 250 {
					n++
				}
			}
		}
		return n
	}
	shown := at()
	click(t, m.Tester, "Dismiss")
	m.Move(5, 5)
	m.Advance(100 * time.Millisecond)
	if mid := at(); mid == 0 || mid >= shown {
		t.Fatalf("at 100 ms the toast was not leaving: %d of %d pixels", mid, shown)
	}
	m.Advance(120 * time.Millisecond)
	if end := at(); end != 0 {
		t.Fatalf("the toast was still painted after 200 ms: %d pixels", end)
	}
}

// Every popup leaves with Nuxt's 100 ms scale-out at Full and a fade at
// Reduced, painted for its exit and gone after it.
func TestPopupExitsAtEachLevel(t *testing.T) {
	type popup struct {
		name  string
		view  func(c *ui.Context, th nui.Theme)
		open  func(t *testing.T, m *motionTester)
		close func(t *testing.T, m *motionTester)
	}
	escape := func(t *testing.T, m *motionTester) { m.Key(0, ui.KeyEscape) }
	options := []nui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}
	popups := func() []popup {
		choice := "a"
		var search nui.SearchState
		var menu nui.SelectMenuState
		var picked []string
		var context nui.MenuState
		selectState := submittedSelect(options)
		listSelection := chosenSelection(picked)
		menu.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}})
		search.SetOptions(options)
		context.SetItems([]nui.MenuItem{{ID: "a", Label: "Alpha"}})
		return []popup{
			{"Select", func(c *ui.Context, th nui.Theme) {
				nui.Select(c, th, &choice, selectState, nui.SelectOptions{Label: "Choice", Popup: nui.PopoverOptions{UI: redPanel}}).Width(240)
			}, func(t *testing.T, m *motionTester) { click(t, m.Tester, "Choice") }, escape},
			{"SelectMenu", func(c *ui.Context, th nui.Theme) {
				nui.SelectMenu(c, th, listSelection, &menu, nui.SelectMenuOptions{Label: "Menu", Popup: nui.PopoverOptions{UI: redPanel}}).Width(240)
			}, func(t *testing.T, m *motionTester) { click(t, m.Tester, "Menu") }, escape},
			{"InputMenu", func(c *ui.Context, th nui.Theme) {
				nui.InputMenu(c, th, &search, nui.InputMenuOptions{Label: "Search", Popup: nui.PopoverOptions{UI: redPanel}}).Width(240)
			}, func(t *testing.T, m *motionTester) { click(t, m.Tester, "Search"); m.Key(0, ui.KeyDown) }, escape},
			{"ContextMenu", func(c *ui.Context, th nui.Theme) {
				a := ui.Box(c).Size(200, 60).Label("Area")
				nui.ContextMenu(c, th, a, &context, nui.MenuOptions{UI: redPanel})
			}, func(t *testing.T, m *motionTester) {
				if err := m.RightClick("Area"); err != nil {
					t.Fatal(err)
				}
			}, escape},
			{"Tooltip", func(c *ui.Context, th nui.Theme) {
				a := nui.Button(c, th, "Save", nui.ButtonOptions{})
				nui.Tooltip(c, th, a, "Save the draft before closing", nui.TooltipOptions{DelayDuration: nui.Set(time.Duration(0)), UI: redPanel})
			}, func(t *testing.T, m *motionTester) {
				r := bounds(t, m.Tester, "Save")
				m.Move(r.X+r.W/2, r.Y+r.H/2)
			}, func(t *testing.T, m *motionTester) { m.Move(695, 495) }},
		}
	}
	for i := range len(popups()) {
		for _, l := range []motionLevel{motionFull, motionReducedTheme} {
			p := popups()[i]
			t.Run(p.name+"/"+l.name, func(t *testing.T) {
				m := newMotionTester(l, 700, 500, p.view)
				p.open(t, m)
				m.Advance(300 * time.Millisecond)
				region := ui.Rect{W: 700, H: 500}
				rest, full := redExtent(m.Image(), region)
				if rest.W == 0 {
					t.Fatal("the popup did not open")
				}
				p.close(t, m)
				m.Advance(40 * time.Millisecond)
				box, strength := redExtent(m.Image(), region)
				if box.W == 0 || strength >= full {
					t.Fatalf("40 ms into the exit the popup was not leaving: %v at %d of %d", box, strength, full)
				}
				// At 40 ms a scale-out is about 4% smaller; a fade alone loses
				// at most the faintest pixel of each edge.
				if smaller := box.W < rest.W*.98-1; smaller != (l == motionFull) {
					t.Fatalf("40 ms into the exit the popup was %v, at rest %v", box, rest)
				}
				m.Advance(80 * time.Millisecond)
				if box, _ := redExtent(m.Image(), region); box.W != 0 {
					t.Fatalf("the popup was still painted after its exit: %v", box)
				}
			})
		}
	}
}

func TestModalReturnsFocusAsItLeaves(t *testing.T) {
	open := false
	m := newMotionTester(motionFull, 700, 500, func(c *ui.Context, th nui.Theme) {
		nui.Button(c, th, "Open dialog", nui.ButtonOptions{}).OnClick(func() { open = true })
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Edit", UI: redPanel}, func(nui.Theme) { ui.Box(c).Height(80) })
	})
	m.Key(0, ui.KeyTab)
	m.Key(0, ui.KeyEnter)
	m.Advance(300 * time.Millisecond)
	if m.Focused("Open dialog") {
		t.Fatal("focus stayed on the opener behind the Modal")
	}
	m.Key(0, ui.KeyEscape)
	if !m.Focused("Open dialog") {
		t.Fatal("focus did not return to the opener in the frame the Modal closed")
	}
	if box, _ := redExtent(m.Image(), ui.Rect{W: 700, H: 500}); box.W == 0 {
		t.Fatal("the Modal was not leaving as focus returned")
	}
}

// A Slideover or Drawer leaving is inert: what is behind takes input from
// the first frame of the exit, and focus returns as it closes.
func TestLeavingSheetsAreInert(t *testing.T) {
	for _, kind := range []string{"slideover", "drawer"} {
		for _, explicit := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/returnFocus=%v", kind, explicit), func(t *testing.T) {
				open, closes, behind := false, 0, 0
				drawer := nui.DrawerState{}
				var other ui.Handle
				m := newMotionTester(motionFull, 700, 500, func(c *ui.Context, th nui.Theme) {
					nui.Button(c.Key("open"), th, "Open sheet", nui.ButtonOptions{}).OnClick(func() { open, drawer.Open = true, true })
					nui.Button(c.Key("other"), th, "Other", nui.ButtonOptions{}).Bind(&other).OnClick(func() { behind++ })
					mo := nui.ModalOptions{Title: "Sheet", OnClose: func() { closes++ }}
					if explicit {
						mo.ReturnFocus = &other
					}
					if kind == "drawer" {
						nui.Drawer(c, th, &drawer, nui.DrawerOptions{ModalOptions: mo}, func(nui.Theme) { ui.Text(c, "Sheet body") })
						open = drawer.Open
					} else {
						nui.Slideover(c, th, &open, nui.SlideoverOptions{ModalOptions: mo}, func(nui.Theme) { ui.Text(c, "Sheet body") })
					}
				})
				m.UseScreenReader()
				m.Key(0, ui.KeyTab)
				if !m.Focused("Open sheet") {
					t.Fatal("Tab did not focus the opener")
				}
				m.Key(0, ui.KeyEnter)
				m.Advance(400 * time.Millisecond)
				if m.Focused("Open sheet") {
					t.Fatal("focus stayed behind the open sheet")
				}
				under := bounds(t, m.Tester, "Other")
				m.Key(0, ui.KeyEscape)
				if open || closes != 1 {
					t.Fatalf("Escape: open=%v, OnClose ran %d times", open, closes)
				}
				want := "Open sheet"
				if explicit {
					want = "Other"
				}
				if !m.Focused(want) {
					t.Fatalf("focus did not return to %q in the closing frame", want)
				}
				for _, info := range m.AccessAll() {
					if info.Role == ui.RoleDialog || info.Name == "Sheet body" {
						t.Fatalf("the leaving sheet is exposed to assistive technology: %+v", info)
					}
				}
				// Still leaving, it takes no input: the click goes behind it.
				// This point is outside both the right Slideover and the
				// bottom Drawer, so it measures the backdrop, not the panel.
				leavingCorner := m.at(240, 10)
				m.ClickAt(under.X+under.W/2, under.Y+under.H/2)
				if behind != 1 {
					t.Fatal("the window behind took no click in the exit's first frame")
				}
				m.Advance(400 * time.Millisecond)
				if m.at(240, 10) == leavingCorner {
					t.Fatal("the sheet's backdrop was not showing as the click went behind it")
				}
				if closes != 1 {
					t.Fatalf("OnClose ran %d times", closes)
				}
			})
		}
	}
}

func TestSheetExitPreservesScrollAndLocalState(t *testing.T) {
	for _, drawer := range []bool{false, true} {
		t.Run(fmt.Sprintf("drawer=%v", drawer), func(t *testing.T) {
			open, initialized := true, 0
			state := nui.DrawerState{Open: true}
			m := newMotionTester(motionFull, 700, 500, func(c *ui.Context, th nui.Theme) {
				body := func(nui.Theme) {
					first := ui.Box(c.Key("first")).Height(400).Shrink(0).Background(ui.RGB(220, 0, 0))
					ui.Local(first, "draft", func() int { initialized++; return initialized })
					ui.Box(c.Key("second")).Height(600).Shrink(0).Background(ui.RGB(0, 180, 0))
				}
				if drawer {
					state.Open = open
					nui.Drawer(c, th, &state, nui.DrawerOptions{Title: "Sheet"}, body)
				} else {
					nui.Slideover(c, th, &open, nui.SlideoverOptions{Title: "Sheet"}, body)
				}
			})
			m.Advance(300 * time.Millisecond)
			m.Scroll(500, 400, 0, 450)
			m.Advance(300 * time.Millisecond)
			before := m.at(500, 400)
			if before.G <= before.R || initialized != 1 {
				t.Fatalf("sheet did not scroll to its second block: %v, initialized %d", before, initialized)
			}
			open = false
			m.Frame()
			if got := m.at(500, 400); got != before || initialized != 1 {
				t.Fatalf("the first exit frame reset its content: %v -> %v, initialized %d", before, got, initialized)
			}
			m.Advance(40 * time.Millisecond)
			open = true
			m.Frame()
			m.Advance(300 * time.Millisecond)
			if got := m.at(500, 400); got != before || initialized != 1 {
				t.Fatalf("reversing the exit reset its content: %v, initialized %d", got, initialized)
			}
			open = false
			m.Frame()
			m.Advance(300 * time.Millisecond)
			open = true
			m.Frame()
			m.Advance(300 * time.Millisecond)
			if initialized != 2 {
				t.Fatalf("the completed exit did not unmount the contents: initialized %d", initialized)
			}
		})
	}
}

func TestDrawerDragInterruptsSnapAtVisibleHeight(t *testing.T) {
	for _, start := range []int{0, 1} {
		t.Run(fmt.Sprint(start), func(t *testing.T) {
			state := nui.DrawerState{Open: true, Snap: start}
			changes := 0
			m := newMotionTester(motionFull, 500, 600, func(c *ui.Context, th nui.Theme) {
				nui.Drawer(c, th, &state, nui.DrawerOptions{Title: "Sheet", OnSnap: func(int) { changes++ }}, func(nui.Theme) { ui.Text(c, "Content") })
			})
			m.Advance(300 * time.Millisecond)
			state.Snap = 1 - start
			m.Frame()
			m.Advance(50 * time.Millisecond)
			r := bounds(t, m.Tester, "Resize Sheet")
			x, y := r.X+r.W/2, r.Y+r.H/2
			m.Press(x, y)
			m.Move(x, y-10)
			m.Frame()
			if got := drawerTop(t, m); math.Abs(float64(got-(r.Y-10))) > 1 {
				t.Fatalf("a 10 DIP drag from %v jumped to %v", r.Y, got)
			}
			if changes != 0 {
				t.Fatalf("an external snap and held drag fired OnSnap %d times", changes)
			}
			m.Release(x, y-10)
			m.Advance(300 * time.Millisecond)
			if !state.Open || changes > 1 {
				t.Fatalf("releasing the interrupted snap: open=%v, callbacks=%d", state.Open, changes)
			}
		})
	}
}

func TestCarouselJumpKeepsOutgoingPage(t *testing.T) {
	for _, dir := range []string{"ltr", "rtl", "vertical"} {
		for _, jump := range []struct {
			from, to int
			action   string
		}{{4, 0, "Next Slides"}, {0, 4, "Previous Slides"}, {0, 4, "Go to slide 5"}, {4, 0, "Go to slide 1"}} {
			t.Run(fmt.Sprintf("%s/%s", dir, jump.action), func(t *testing.T) {
				state := nui.CarouselState{Index: jump.from}
				items := make([]nui.CarouselItem, 5)
				for i := range items {
					color := ui.RGB(0, 0, 220)
					if i == jump.from {
						color = ui.RGB(220, 0, 0)
					}
					items[i] = nui.CarouselItem{ID: fmt.Sprint(i), Label: fmt.Sprint(i), UI: nui.Styles{nui.Item: {Background: nui.Set(color)}}}
				}
				m := newMotionTester(motionFull, 600, 400, func(c *ui.Context, th nui.Theme) {
					o := nui.CarouselOptions{Label: "Slides", Height: 120, Wrap: true, Arrows: nui.Set(true), Dots: true}
					if dir == "vertical" {
						o.Orientation = nui.Vertical
					}
					nui.Carousel(c, th, &state, items, o).Width(400)
				})
				if dir == "rtl" {
					m.SetDirection(ui.RightToLeft)
				}
				m.Advance(300 * time.Millisecond)
				region := ui.Rect{W: 410, H: 140}
				if redPixels(m.Image(), region) < 1000 {
					t.Fatal("the starting page did not paint")
				}
				click(t, m.Tester, jump.action)
				m.Advance(20 * time.Millisecond)
				if state.Index != jump.to || redPixels(m.Image(), region) < 100 {
					t.Fatalf("the outgoing page vanished during the jump: index=%d", state.Index)
				}
				m.Advance(250 * time.Millisecond)
				if redPixels(m.Image(), region) != 0 {
					t.Fatal("the old page remained after the slide")
				}
				m.Move(590, 390)
				m.Advance(300 * time.Millisecond)
				m.idle(t, time.Second, "a completed carousel jump")
			})
		}
	}
}

func TestOffCancelsPopupExits(t *testing.T) {
	for _, kind := range []string{"popover", "modal", "select", "select-menu", "input-menu", "menu", "tooltip"} {
		for _, delay := range []time.Duration{0, 20 * time.Millisecond} {
			t.Run(fmt.Sprintf("%s/%v", kind, delay), func(t *testing.T) {
				open, off := false, false
				choice := "a"
				var selected []string
				var selectMenu nui.SelectMenuState
				var menu nui.MenuState
				var search nui.SearchState
				search.SetOptions([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
				var anchorHandle ui.Handle
				selectState := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
				listSelection := chosenSelection(selected)
				selectMenu.SetItems([]nui.ListboxItem{{ID: "a", Label: "Alpha"}})
				menu.SetItems([]nui.MenuItem{{ID: "a", Label: "Alpha"}})
				m := newMotionTester(motionFull, 700, 500, func(c *ui.Context, th nui.Theme) {
					th.Motion.Disabled = off
					a := nui.Button(c.Key("open"), th, "Open", nui.ButtonOptions{}).Bind(&anchorHandle).OnClick(func() { open = true })
					switch kind {
					case "popover":
						nui.Popover(c, th, a, &open, nui.PopoverOptions{UI: redPanel}, func(nui.Theme) { ui.Box(c).Size(200, 100) })
					case "modal":
						nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Panel", UI: redPanel}, func(nui.Theme) { ui.Box(c).Height(100) })
					case "select":
						nui.Select(c, th, &choice, selectState, nui.SelectOptions{Label: "Choice", Open: &open, Popup: nui.PopoverOptions{UI: redPanel}}).Width(240)
					case "select-menu":
						selectMenu.Open = open
						nui.SelectMenu(c, th, listSelection, &selectMenu, nui.SelectMenuOptions{Label: "Choice", Popup: nui.PopoverOptions{UI: redPanel}}).Width(240)
					case "input-menu":
						nui.InputMenu(c, th, &search, nui.InputMenuOptions{InputOptions: nui.InputOptions{Label: "Choice"}, Open: &open, Popup: nui.PopoverOptions{UI: redPanel}}).Width(240)
					case "menu":
						menu.Open = open
						nui.DropdownMenu(c, th, a, &menu, nui.MenuOptions{UI: redPanel})
					case "tooltip":
						nui.Tooltip(c, th, a, "Explanation of this setting", nui.TooltipOptions{Open: &open, DelayDuration: nui.Set(time.Hour), UI: redPanel})
					}
				})
				m.Move(690, 490)
				open = true
				m.Frame()
				m.Advance(300 * time.Millisecond)
				region := ui.Rect{W: 700, H: 500}
				if redPixels(m.Image(), region) == 0 {
					t.Fatal("the popup did not open")
				}
				open = false
				if delay > 0 {
					m.Frame()
					m.Advance(delay)
				}
				off = true
				m.Frame()
				if redPixels(m.Image(), region) != 0 {
					t.Fatal("Off kept the exit copy")
				}
				if kind == "input-menu" {
					// Closing restores the editor. Stop its independent caret
					// blink before measuring the cancelled popup's idle window.
					anchorHandle.Focus()
					m.Frame()
				}
				// Tooltip may request one cleanup build when its open state
				// changes. No animation may remain after that build.
				m.Advance(time.Millisecond)
				m.idle(t, 300*time.Millisecond, "a cancelled popup exit")
				// Reusing a cancelled surface must not suppress the next entrance.
				off, open = false, true
				m.Frame()
				m.Advance(300 * time.Millisecond)
				if redPixels(m.Image(), region) == 0 {
					t.Fatal("the popup did not reopen after cancellation")
				}
			})
		}
	}
}

func TestCancelledPopupIsInertAndReopensOneInputTarget(t *testing.T) {
	open, off, calls := true, false, 0
	m := newMotionTester(motionFull, 500, 350, func(c *ui.Context, th nui.Theme) {
		th.Motion.Disabled = off
		anchor := nui.Button(c.Key("anchor"), th, "Anchor", nui.ButtonOptions{})
		nui.Popover(c.Key("panel"), th, anchor, &open, nui.PopoverOptions{}, func(inner nui.Theme) {
			nui.Button(c.Key("action"), inner, "Popup action", nui.ButtonOptions{}).OnClick(func() { calls++ })
		})
	})
	m.Advance(200 * time.Millisecond)
	button := bounds(t, m.Tester, "Popup action")
	open = false
	m.Frame()
	m.Advance(20 * time.Millisecond)
	off = true
	m.Frame()
	if _, ok := m.AccessByRole(ui.RoleButton, "Popup action"); ok {
		t.Fatal("cancelled content remains accessible")
	}
	m.ClickAt(button.X+button.W/2, button.Y+button.H/2)
	if calls != 0 {
		t.Fatal("cancelled content accepted input")
	}
	open, off = true, false
	m.Frame()
	m.Advance(200 * time.Millisecond)
	count := 0
	for _, info := range m.AccessAll() {
		if info.Role == ui.RoleButton && info.Name == "Popup action" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("reopened popup has %d accessible input targets", count)
	}
	click(t, m.Tester, "Popup action")
	if calls != 1 {
		t.Fatalf("reopened popup invoked action %d times", calls)
	}
}

func TestClosedSelectDoesNotLookLikeAnExitCopy(t *testing.T) {
	choice := "a"
	selectState := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
	m := newMotionTester(motionFull, 700, 500, func(c *ui.Context, th nui.Theme) {
		nui.Select(c, th, &choice, selectState, nui.SelectOptions{Label: "Choice", Popup: nui.PopoverOptions{UI: redPanel}}).Width(240)
	})
	if box, _ := redExtent(m.Image(), ui.Rect{W: 700, H: 500}); box.W != 0 {
		t.Fatalf("a closed, never-opened select looks like an exit copy: %v", box)
	}
}

func TestCancellingPopupExitKeepsOtherMotion(t *testing.T) {
	open, off, on := true, false, false
	m := newMotionTester(motionFull, 700, 500, func(c *ui.Context, th nui.Theme) {
		a := nui.Button(c.Key("anchor"), th, "Details", nui.ButtonOptions{})
		nui.Switch(c.Key("switch"), th, &on, nui.SwitchOptions{Label: "Other motion", Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Thumb {
				e.Label("Thumb")
			}
		}})
		th.Motion.Disabled = off
		nui.Popover(c.Key("popover"), th, a, &open, nui.PopoverOptions{UI: redPanel}, func(nui.Theme) { ui.Box(c).Size(200, 100) })
	})
	m.Advance(300 * time.Millisecond)
	start := bounds(t, m.Tester, "Thumb").X
	open, on = false, true
	m.Frame()
	m.Advance(20 * time.Millisecond)
	off = true
	m.Frame()
	m.Advance(50 * time.Millisecond)
	mid := bounds(t, m.Tester, "Thumb").X
	m.Advance(200 * time.Millisecond)
	end := bounds(t, m.Tester, "Thumb").X
	if !(start < mid && mid < end) {
		t.Fatalf("cancelling one exit interrupted another component: %v -> %v -> %v", start, mid, end)
	}
}

func TestModalAfterCancelledExitRestoresNewOpener(t *testing.T) {
	open, off := false, false
	m := newMotionTester(motionFull, 700, 500, func(c *ui.Context, th nui.Theme) {
		for _, label := range []string{"First opener", "Second opener"} {
			nui.Button(c.Key(label), th, label, nui.ButtonOptions{}).OnClick(func() { open = true })
		}
		th.Motion.Disabled = off
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Dialog"}, func(nui.Theme) { ui.Text(c, "Body") })
	})
	click(t, m.Tester, "First opener")
	m.Advance(300 * time.Millisecond)
	open, off = false, true
	m.Frame()
	if !m.Focused("First opener") {
		t.Fatal("cancellation did not return focus")
	}
	click(t, m.Tester, "Second opener")
	open, off = false, false
	m.Frame()
	if !m.Focused("Second opener") {
		t.Fatal("the next close restored the obsolete opener")
	}
}

func TestCancelledPopupDoesNotRekeyFollowingControl(t *testing.T) {
	open, choice, draft := false, "a", "kept"
	var id uint64
	selectState := submittedSelect([]nui.Option[string]{{Value: "a", Label: "Alpha"}})
	m := newMotionTester(motionOff, 500, 300, func(c *ui.Context, th nui.Theme) {
		nui.Select(c.Key("select"), th, &choice, selectState, nui.SelectOptions{Label: "Choice", Open: &open})
		// Positional identity must not inherit a key from a closed popup.
		id = ui.TextInput(c, &draft).Label("Draft").ID()
	})
	before := id
	for range 2 {
		open = true
		m.Frame()
		open = false
		m.Frame()
	}
	if before != id || draft != "kept" {
		t.Fatalf("opening and cancelling a popup rekeyed the next control: %d -> %d", before, id)
	}
}

func TestScaleFeedbackPaintsWithoutViewTicks(t *testing.T) {
	for _, kind := range []string{"User", "InputRating"} {
		for _, level := range motionLevels {
			for _, duration := range []time.Duration{150 * time.Millisecond, 0, -time.Millisecond} {
				t.Run(fmt.Sprintf("%s/%s/%s", kind, level.name, duration), func(t *testing.T) {
					value, activations := 1, 0
					off := false
					m := newMotionTester(level, 350, 180, func(c *ui.Context, th nui.Theme) {
						th.Motion.Transition = duration
						th.Motion.Disabled = th.Motion.Disabled || off
						ui.Column(c.Key("inset")).Padding(30).Children(func() {
							red := nui.PartStyle{Background: nui.Set(ui.RGB(220, 0, 0)), Foreground: nui.Set(ui.RGB(220, 0, 0))}
							if kind == "User" {
								nui.User(c.Key("user"), th, nui.UserOptions{Name: "Profile", Avatar: nui.AvatarOptions{Alt: "Avatar", Text: "A", UI: nui.Styles{nui.Root: red}}, OnActivate: func() { activations++ }}).Width(220)
							} else {
								nui.InputRating(c.Key("rating"), th, &value, nui.InputRatingOptions{Label: "Rating", Max: 1, Size: nui.XL, UI: nui.Styles{nui.Item: red}})
							}
						})
					})
					region := ui.Rect{W: 350, H: 180}
					before := redPixels(m.Image(), region)
					name := "Profile"
					if kind == "InputRating" {
						name = "Rating"
					}
					r := bounds(t, m.Tester, name)
					m.Move(r.X+r.W/2, r.Y+r.H/2)
					initial := redPixels(m.Image(), region)
					builds, paints := m.span(75 * time.Millisecond)
					if builds != 0 {
						t.Fatalf("scale ticks rebuilt the view %d times", builds)
					}
					moving := !level.off && !level.reduced() && duration > 0
					if moving && (paints == 0 || redPixels(m.Image(), region) <= initial) {
						t.Fatal("the scale did not advance through painting")
					}
					if !moving && initial <= before {
						t.Fatal("the immediate scale target did not appear")
					}
					// Changing preferences during a pose cancels its remaining ticks.
					off = true
					m.Frame()
					if redPixels(m.Image(), region) <= before {
						t.Fatal("disabling motion lost the current visual target")
					}
					m.idle(t, time.Second, "disabled scale feedback")
					if kind == "User" {
						click(t, m.Tester, "Profile")
						if activations != 1 {
							t.Fatalf("activation count %d", activations)
						}
					}
					m.Move(345, 175)
					m.idle(t, time.Second, "pointer leaving with motion disabled")
					if redPixels(m.Image(), region) != before {
						t.Fatal("leaving retained the enlarged pose")
					}
				})
			}
		}
	}
}

func TestHoverFeedbackSurvivesRetainedExitAndRemount(t *testing.T) {
	open, calls := true, 0
	m := newMotionTester(motionFull, 500, 350, func(c *ui.Context, th nui.Theme) {
		anchor := nui.Button(c.Key("trigger"), th, "Open", nui.ButtonOptions{})
		nui.Popover(c.Key("popup"), th, anchor, &open, nui.PopoverOptions{Width: nui.Set(float32(250))}, func(inner nui.Theme) {
			nui.Button(c.Key("action"), inner, "Action", nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { calls++ })
			nui.User(c.Key("profile"), inner, nui.UserOptions{Name: "Profile", Avatar: nui.AvatarOptions{Text: "A"}, OnActivate: func() { calls++ }})
		})
	})
	for range 3 {
		m.Advance(time.Second)
		r := bounds(t, m.Tester, "Action")
		m.Move(r.X+r.W/2, r.Y+r.H/2)
		m.Advance(200 * time.Millisecond) // settle the restored color transition
		m.idle(t, time.Second, "settled hover")
		open = false
		m.Frame()
		m.Advance(30 * time.Millisecond)
		open = true
		m.Frame()
		m.Advance(time.Second)
		click(t, m.Tester, "Action")
		open = false
		m.Frame()
		m.Advance(time.Second)
		open = true
		m.Frame()
	}
	if calls != 3 {
		t.Fatalf("remounted actions called %d times", calls)
	}
}

// switchView is an MD Switch whose track and thumb are labelled.
func switchView(on *bool, loading *bool, changes *int) func(c *ui.Context, th nui.Theme) {
	return func(c *ui.Context, th nui.Theme) {
		nui.Switch(c, th, on, nui.SwitchOptions{Label: "Sync", Loading: *loading, OnChange: func(bool) { *changes++ }, Style: func(slot nui.Slot, e ui.Element) {
			switch slot {
			case nui.Indicator:
				e.Label("Track")
			case nui.Thumb:
				e.Label("Thumb")
			}
		}})
	}
}

func TestSwitchThumbAndTrackAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		for _, rtl := range []bool{false, true} {
			name := l.name
			if rtl {
				name += "/rtl"
			}
			t.Run(name, func(t *testing.T) {
				on, loading, changes := false, false, 0
				m := newMotionTester(l, 300, 100, switchView(&on, &loading, &changes))
				if rtl {
					m.SetDirection(ui.RightToLeft)
				}
				m.Advance(300 * time.Millisecond)
				track := bounds(t, m.Tester, "Track")
				trackAt := func() color.RGBA { return m.at(track.X+track.W/2, track.Y+2) }
				idleX, idleColor := bounds(t, m.Tester, "Thumb").X, trackAt()
				click(t, m.Tester, "Sync")
				m.Move(295, 95)
				first := bounds(t, m.Tester, "Thumb").X
				m.Advance(100 * time.Millisecond)
				midX, midColor := bounds(t, m.Tester, "Thumb").X, trackAt()
				m.Advance(150 * time.Millisecond)
				endX, endColor := bounds(t, m.Tester, "Thumb").X, trackAt()
				if on != true || changes != 1 {
					t.Fatalf("toggling set on=%v with %d OnChange calls", on, changes)
				}
				if toward := endX < idleX; toward != rtl || endX == idleX {
					t.Fatalf("the thumb went from %v to %v", idleX, endX)
				}
				if endColor == idleColor {
					t.Fatalf("the track kept its colour %v", endColor)
				}
				switch {
				case l == motionFull:
					if !(min(idleX, endX) < midX && midX < max(idleX, endX)) || !between(midColor, idleColor, endColor) {
						t.Fatalf("at 100 ms the thumb was at %v (from %v to %v) and the track %v", midX, idleX, endX, midColor)
					}
				case l.reduced():
					if first != endX || !between(midColor, idleColor, endColor) {
						t.Fatalf("at Reduced the thumb was at %v, not %v, in the next frame, or the track %v did not fade", first, endX, midColor)
					}
				default:
					if first != endX || midColor != endColor {
						t.Fatalf("at Off the thumb (%v) or the track (%v) did not change at once", first, midColor)
					}
				}
			})
		}
	}
}

// A subtree with motion disabled keeps its Switch still while one outside it
// slides in the same frame.
func TestThemedSubtreeSwitchOptsOut(t *testing.T) {
	inside, outside := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		thumb := func(label string) func(nui.Slot, ui.Element) {
			return func(slot nui.Slot, e ui.Element) {
				if slot == nui.Thumb {
					e.Label(label)
				}
			}
		}
		ui.Column(c).Padding(8).Gap(8).Children(func() {
			nui.Switch(c.Key("outside"), th, &outside, nui.SwitchOptions{Label: "Outside", Style: thumb("Outside thumb")})
			still := th
			still.Motion.Disabled = true
			nui.Themed(c.Key("inside"), still, func(th nui.Theme) {
				nui.Switch(c, th, &inside, nui.SwitchOptions{Label: "Inside", Style: thumb("Inside thumb")})
			})
		})
	}, 300, 200)
	beforeIn, beforeOut := bounds(t, tt, "Inside thumb").X, bounds(t, tt, "Outside thumb").X
	inside, outside = true, true
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	midIn, midOut := bounds(t, tt, "Inside thumb").X, bounds(t, tt, "Outside thumb").X
	tt.Advance(200 * time.Millisecond)
	endIn, endOut := bounds(t, tt, "Inside thumb").X, bounds(t, tt, "Outside thumb").X
	if midIn != endIn || endIn == beforeIn {
		t.Fatalf("the Switch with motion disabled slid: %v, %v at 100 ms, %v", beforeIn, midIn, endIn)
	}
	if !(beforeOut < midOut && midOut < endOut) {
		t.Fatalf("the Switch outside did not slide: %v, %v at 100 ms, %v", beforeOut, midOut, endOut)
	}
}

// The default themes animate: a Switch toggled under a zero AppConfig moves
// its thumb over several frames.
func TestDefaultThemesAnimateTheSwitch(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Switch(c, nui.App(c, nui.AppConfig{}), &on, nui.SwitchOptions{Label: "Sync", Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Thumb {
				e.Label("Thumb")
			}
		}})
	}, 300, 100)
	seen := map[float32]bool{}
	click(t, tt, "Sync")
	for range 12 {
		seen[bounds(t, tt, "Thumb").X] = true
		tt.Advance(20 * time.Millisecond)
	}
	if len(seen) < 4 {
		t.Fatalf("the thumb showed %d positions while it moved", len(seen))
	}
}

// chevronLabel labels a tree node's trailing icon.
func chevronLabel(label string) nui.Decoration {
	return nui.Decoration{Style: func(slot nui.Slot, e ui.Element) {
		if slot == nui.Trailing {
			e.Label(label)
		}
	}}
}

// The marker icon's bar points up (-90 degrees) at rest and down (90) turned
// over; sideways it is near 0 or 180.
func TestTreeChevronTurnsAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			var s nui.TreeState
			s.SetNodes([]nui.TreeNode{{ID: "src", Label: "src", Decoration: chevronLabel("Chevron"), Children: []nui.TreeNode{{ID: "main", Label: "main.go"}}}})
			m := newMotionTester(l, 400, 300, func(c *ui.Context, th nui.Theme) {
				nui.Tree(c, th, &s, nui.TreeOptions{Label: "Files", TrailingIcon: spinnerMarker}).Width(300).Height(200)
			})
			r := bounds(t, m.Tester, "Chevron")
			if a := markerAngle(t, m.Image(), r); math.Abs(a+90) > 15 {
				t.Fatalf("a collapsed chevron points at %.0f degrees", a)
			}
			click(t, m.Tester, "src")
			if !s.Outline.Open.Has("src") {
				t.Fatal("the folder did not expand")
			}
			first := markerAngle(t, m.Image(), r)
			m.Advance(50 * time.Millisecond)
			mid := markerAngle(t, m.Image(), r)
			m.Advance(150 * time.Millisecond)
			if end := markerAngle(t, m.Image(), r); math.Abs(end-90) > 15 {
				t.Fatalf("at 200 ms the chevron points at %.0f degrees, want 90", end)
			}
			if l == motionFull {
				if mid < -70 || mid > 70 {
					t.Fatalf("the chevron was not partway at 50 ms: %.0f degrees", mid)
				}
			} else if math.Abs(first-90) > 15 {
				t.Fatalf("the chevron did not turn over at once: %.0f degrees", first)
			}
		})
	}
}

func TestTreeRowScrolledInAlreadyOpenShowsTurned(t *testing.T) {
	nodes := make([]nui.TreeNode, 60)
	for i := range nodes {
		nodes[i] = nui.TreeNode{ID: fmt.Sprint(i), Label: fmt.Sprintf("Node %02d", i)}
	}
	nodes[50] = nui.TreeNode{ID: "deep", Label: "Deep folder", DefaultExpanded: true, Decoration: chevronLabel("Deep chevron"), Children: []nui.TreeNode{{ID: "leaf", Label: "Leaf"}}}
	var s nui.TreeState
	s.SetNodes(nodes)
	scroll := false
	m := newMotionTester(motionFull, 400, 300, func(c *ui.Context, th nui.Theme) {
		if scroll {
			scroll = false
			s.Outline.List.ScrollTo(50, ui.Start)
		}
		nui.Tree(c, th, &s, nui.TreeOptions{Label: "Files", TrailingIcon: spinnerMarker}).Width(300).Height(200)
	})
	if _, ok := m.Find("Deep chevron"); ok {
		t.Fatal("the deep folder was built before it scrolled into view")
	}
	scroll = true
	m.Frame()
	m.Frame()
	r := bounds(t, m.Tester, "Deep chevron")
	if a := markerAngle(t, m.Image(), r); math.Abs(a-90) > 15 {
		t.Fatalf("an open folder scrolled into view points at %.0f degrees", a)
	}
	if m.FramePending() {
		t.Fatal("an open folder scrolled into view animated its chevron")
	}
}

func TestNavigationMenuTurnsOneChevron(t *testing.T) {
	for _, custom := range []bool{false, true} {
		t.Run(fmt.Sprint("custom=", custom), func(t *testing.T) {
			active := "home"
			var nav nui.NavigationState
			o := nui.NavigationOptions{}
			if custom {
				o.TrailingIcon = spinnerMarker
			}
			m := newMotionTester(motionFull, 600, 300, func(c *ui.Context, th nui.Theme) {
				nui.NavigationMenu(c, th, &active, &nav, []nui.NavigationItem{{ID: "home", Label: "Home"}, {ID: "docs", Label: "Docs", Children: []nui.NavigationItem{{ID: "guide", Label: "Guide"}}}}, o)
			})
			r := bounds(t, m.Tester, "Docs")
			size := float32(20)
			icon := ui.Rect{X: r.X + r.W - 10 - size, Y: r.Y + (r.H-size)/2, W: size, H: size}
			closed := clone(m)
			click(t, m.Tester, "Docs")
			m.Move(595, 295)
			m.Advance(50 * time.Millisecond)
			mid := clone(m)
			m.Advance(300 * time.Millisecond)
			if custom {
				// The marker's bar turns from up (-90 degrees) to down (90).
				if a := markerAngle(t, closed, icon); math.Abs(a+90) > 15 {
					t.Fatalf("closed, the icon points at %.0f degrees", a)
				}
				if a := markerAngle(t, mid, icon); a < -70 || a > 70 {
					t.Fatalf("at 50 ms the icon was not partway: %.0f degrees", a)
				}
				if a := markerAngle(t, m.Image(), icon); math.Abs(a-90) > 15 {
					t.Fatalf("open, the icon points at %.0f degrees", a)
				}
				return
			}
			// Turned partway, the chevron is neither the closed nor the open
			// one: it turns rather than being swapped for an up chevron.
			open := clone(m)
			differs := func(a, b *image.RGBA) bool {
				for y := int(icon.Y); y < int(icon.Y+icon.H); y++ {
					for x := int(icon.X); x < int(icon.X+icon.W); x++ {
						if d := int(a.RGBAAt(x, y).R) - int(b.RGBAAt(x, y).R); d > 80 || d < -80 {
							return true
						}
					}
				}
				return false
			}
			if !differs(mid, closed) || !differs(mid, open) || !differs(open, closed) {
				t.Fatal("the chevron did not turn from closed to open")
			}
		})
	}
}

func verticalNavigation(active *string, nav *nui.NavigationState, navigated *[]string) func(c *ui.Context, th nui.Theme) {
	items := []nui.NavigationItem{
		{ID: "docs", Label: "Docs", Children: []nui.NavigationItem{{ID: "guide", Label: "Guide"}, {ID: "api", Label: "API"}}},
		{ID: "blog", Label: "Blog"},
	}
	return func(c *ui.Context, th nui.Theme) {
		nui.NavigationMenu(c, th, active, nav, items, nui.NavigationOptions{Vertical: true, OnNavigate: func(id string) { *navigated = append(*navigated, id) }}).Width(240)
	}
}

func TestVerticalNavigationChildrenAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			active, navigated := "blog", []string{}
			var nav nui.NavigationState
			m := newMotionTester(l, 400, 400, verticalNavigation(&active, &nav, &navigated))
			closed := bounds(t, m.Tester, "Blog").Y
			click(t, m.Tester, "Docs")
			first := bounds(t, m.Tester, "Blog").Y
			m.Advance(100 * time.Millisecond)
			mid := bounds(t, m.Tester, "Blog").Y
			m.Advance(200 * time.Millisecond)
			open := bounds(t, m.Tester, "Blog").Y
			if open <= closed+40 {
				t.Fatalf("the children did not open: Blog moved from %v to %v", closed, open)
			}
			if l == motionFull {
				if !(closed < mid && mid < open) {
					t.Fatalf("at 100 ms Blog was at %v, not between %v and %v", mid, closed, open)
				}
				return
			}
			if first != open {
				t.Fatalf("the children did not open in one frame: Blog at %v, then %v", first, open)
			}
			if l.off {
				m.idle(t, time.Second, "open children at Off")
			}
		})
	}
}

func TestVerticalNavigationCollapseWithFocusInside(t *testing.T) {
	active, navigated := "blog", []string{}
	var nav nui.NavigationState
	m := newMotionTester(motionFull, 400, 400, verticalNavigation(&active, &nav, &navigated))
	click(t, m.Tester, "Docs")
	m.Advance(300 * time.Millisecond)
	m.Key(0, ui.KeyDown) // the menu is a vertical focus group
	if !m.Focused("Guide") {
		t.Fatal("Down did not focus the first child")
	}
	nav.Expanded["docs"] = false
	m.Frame()
	if !m.Focused("Docs") {
		t.Fatal("collapsing did not move focus to the parent at once")
	}
	m.Advance(17 * time.Millisecond)
	guide, ok := m.Find("Guide")
	if !ok {
		t.Fatal("the children vanished instead of closing")
	}
	// The first child still shows at the top of the closing clip, above the
	// item after it.
	if blog := bounds(t, m.Tester, "Blog"); blog.Y <= guide.Y+3 {
		t.Fatalf("Guide is no longer visible while closing: Guide %v, Blog %v", guide, blog)
	}
	m.ClickAt(guide.X+guide.W/2, guide.Y+3)
	if len(navigated) != 0 || active != "blog" {
		t.Fatalf("closing children took a click: navigated %v, active %q", navigated, active)
	}
	m.Advance(300 * time.Millisecond)
	if _, ok := m.Find("Guide"); ok {
		t.Fatal("the children stayed after closing")
	}
}

// sidebarView builds a Sidebar beside a Main area whose content is labelled.
func sidebarView(collapsed *bool, state *nui.SidebarState, transition nui.Optional[bool], draft *string) func(c *ui.Context, th nui.Theme) {
	return func(c *ui.Context, th nui.Theme) {
		ui.Row(c).Fill().Children(func() {
			nui.Sidebar(c.Key("sidebar"), th, collapsed, nui.SidebarOptions{Title: "Files", State: state, Resizable: true, Breakpoint: nui.Set(float32(500)), Transition: transition}, func(c *ui.Context, th nui.Theme, compact bool) {
				ui.Text(c, "Entry")
			})
			nui.Main(c.Key("main"), th, func() {
				ui.Box(c).Height(10).FillWidth().Label("Main start")
				nui.Input(c.Key("draft"), th, draft, nui.InputOptions{Label: "Draft"})
			}).Grow(1)
		})
	}
}

func TestSidebarCollapseAtEachLevel(t *testing.T) {
	type run struct {
		level      motionLevel
		transition nui.Optional[bool]
	}
	runs := []run{{motionFull, nui.Optional[bool]{}}, {motionReducedDesktop, nui.Optional[bool]{}}, {motionReducedTheme, nui.Optional[bool]{}}, {motionOff, nui.Optional[bool]{}}, {motionFull, nui.Set(false)}}
	for _, r := range runs {
		t.Run(fmt.Sprintf("%s/transition=%v", r.level.name, r.transition), func(t *testing.T) {
			collapsed, draft := false, ""
			var state nui.SidebarState
			m := newMotionTester(r.level, 900, 400, sidebarView(&collapsed, &state, r.transition, &draft))
			if w := bounds(t, m.Tester, "Files").W; w != 256 {
				t.Fatalf("expanded width %v", w)
			}
			click(t, m.Tester, "Toggle sidebar")
			first := bounds(t, m.Tester, "Files")
			m.Advance(100 * time.Millisecond)
			mid, main := bounds(t, m.Tester, "Files"), bounds(t, m.Tester, "Main start")
			if mid.X+mid.W > main.X+.5 || mid.X+mid.W < main.X-.5 {
				t.Fatalf("Main's start %v does not follow the Sidebar's end %v", main.X, mid.X+mid.W)
			}
			m.Advance(200 * time.Millisecond)
			if w := bounds(t, m.Tester, "Files").W; w != 64 || !collapsed {
				t.Fatalf("collapsed width %v (collapsed=%v)", w, collapsed)
			}
			if r.level == motionFull && !r.transition.Set {
				if !(64 < mid.W && mid.W < 256) {
					t.Fatalf("at 100 ms the width was %v, not between 64 and 256", mid.W)
				}
			} else if first.W != 64 {
				t.Fatalf("the width did not change at once: %v", first.W)
			}
		})
	}
}

func TestSidebarDragFollowsThePointer(t *testing.T) {
	collapsed, draft := false, ""
	var state nui.SidebarState
	m := newMotionTester(motionFull, 900, 400, sidebarView(&collapsed, &state, nui.Optional[bool]{}, &draft))
	r := bounds(t, m.Tester, "Resize sidebar")
	x, y := r.X+r.W/2, r.Y+r.H/2
	m.Press(x, y)
	m.Move(x+20, y)
	m.Move(x+40, y)
	if w := bounds(t, m.Tester, "Files").W; w != 296 {
		t.Fatalf("a drag of 40 DIPs showed a width of %v in its frame, want 296", w)
	}
	m.Release(x+40, y)
	if b, _ := m.span(300 * time.Millisecond); b > 12 {
		t.Fatalf("the released drag kept building: %d", b)
	}
}

func TestSidebarBreakpointKeepsFocusAndModel(t *testing.T) {
	collapsed, draft := false, ""
	var state nui.SidebarState
	m := newMotionTester(motionFull, 900, 400, sidebarView(&collapsed, &state, nui.Optional[bool]{}, &draft))
	click(t, m.Tester, "Draft")
	m.Type("kept")
	m.SetSize(400, 400)
	m.Advance(300 * time.Millisecond)
	if !m.Focused("Draft") || draft != "kept" || collapsed || state.Open {
		t.Fatalf("crossing the breakpoint lost focus (%v) or the model: draft %q collapsed %v open %v", m.Focused("Draft"), draft, collapsed, state.Open)
	}
	m.SetSize(900, 400)
	m.Advance(300 * time.Millisecond)
	if !m.Focused("Draft") || draft != "kept" || bounds(t, m.Tester, "Files").W != 256 {
		t.Fatalf("crossing back lost focus (%v), the draft %q or the width %v", m.Focused("Draft"), draft, bounds(t, m.Tester, "Files").W)
	}
}

// drawerTop returns where the Drawer's handle, at the top of its panel, is.
func drawerTop(t *testing.T, m *motionTester) float32 {
	t.Helper()
	return bounds(t, m.Tester, "Resize Sheet").Y
}

func TestDrawerSnapsAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			s := nui.DrawerState{Open: true}
			snaps := []int{}
			m := newMotionTester(l, 500, 600, func(c *ui.Context, th nui.Theme) {
				nui.Drawer(c, th, &s, nui.DrawerOptions{Title: "Sheet", OnSnap: func(i int) { snaps = append(snaps, i) }}, func(nui.Theme) {
					ui.Text(c, "Content")
				})
			})
			m.Advance(400 * time.Millisecond) // the entrance
			low := drawerTop(t, m)
			click(t, m.Tester, "Resize Sheet")
			m.Key(0, ui.KeyUp)
			if s.Snap != 1 || len(snaps) != 1 || snaps[0] != 1 {
				t.Fatalf("Up snapped to %d with OnSnap %v", s.Snap, snaps)
			}
			first := drawerTop(t, m)
			m.Advance(100 * time.Millisecond)
			mid := drawerTop(t, m)
			m.Advance(100 * time.Millisecond)
			high := drawerTop(t, m)
			if d := low - high; d < 600*(.85-.5)-2 || d > 600*(.85-.5)+2 {
				t.Fatalf("the panel grew %v DIPs, want 210", d)
			}
			if l == motionFull {
				if !(high < mid && mid < low) {
					t.Fatalf("at 100 ms the panel's top was %v, not between %v and %v", mid, low, high)
				}
			} else if first != high {
				t.Fatalf("the snap did not show at once: %v, then %v", first, high)
			}
			if len(snaps) != 1 {
				t.Fatalf("OnSnap ran %d times", len(snaps))
			}
		})
	}
}

func TestDrawerDragFollowsThePointer(t *testing.T) {
	s := nui.DrawerState{Open: true}
	m := newMotionTester(motionFull, 500, 600, func(c *ui.Context, th nui.Theme) {
		nui.Drawer(c, th, &s, nui.DrawerOptions{Title: "Sheet"}, func(nui.Theme) { ui.Text(c, "Content") })
	})
	m.Advance(400 * time.Millisecond)
	r := bounds(t, m.Tester, "Resize Sheet")
	x, y := r.X+r.W/2, r.Y+r.H/2
	m.Press(x, y)
	m.Move(x, y-20)
	m.Move(x, y-40)
	m.Move(x, y-60)
	// A move shows in the frame after the one that reads it.
	if top := drawerTop(t, m); top > r.Y-35 || top < r.Y-61 {
		t.Fatalf("dragging 60 DIPs up moved the panel's top from %v to %v", r.Y, top)
	}
	if m.FramePending() {
		t.Fatal("a held drag animated the height")
	}
	dragged := drawerTop(t, m)
	m.Release(x, y-60)
	m.Advance(17 * time.Millisecond)
	// Released, it eases back to its snap from where it was let go.
	if top := drawerTop(t, m); top <= dragged-1 || top >= r.Y {
		t.Fatalf("the release jumped: dragged to %v, then %v, snap at %v", dragged, top, r.Y)
	}
	m.Advance(time.Second)
	if top := drawerTop(t, m); top != r.Y {
		t.Fatalf("a short drag did not settle back at its snap: %v, want %v", top, r.Y)
	}
}

// tabRect returns the bounds of the tab trigger named label.
func tabRect(t *testing.T, m *motionTester, label string) ui.Rect {
	t.Helper()
	info, ok := m.AccessByRole(ui.RoleTab, label)
	if !ok {
		t.Fatalf("missing tab %q", label)
	}
	return info.Bounds
}

func tabsView(value *string, o nui.TabsOptions, labelled string) func(c *ui.Context, th nui.Theme) {
	items := []nui.TabItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}}
	o.Label, o.Content = "Sections", nui.Set(false)
	style := o.Style
	o.Style = func(slot nui.Slot, e ui.Element) {
		if slot == nui.Indicator {
			e.Label(labelled)
		}
		if style != nil {
			style(slot, e)
		}
	}
	return func(c *ui.Context, th nui.Theme) {
		nui.Tabs(c.Key(labelled), th, value, items, o).Width(420)
	}
}

func TestTabsPillSlidesUnderTheLabels(t *testing.T) {
	value := "a"
	m := newMotionTester(motionFull, 500, 200, tabsView(&value, nui.TabsOptions{}, "Pill"))
	first, third := tabRect(t, m, "First"), tabRect(t, m, "Third")
	label := bounds(t, m.Tester, "Third")
	before := clone(m)
	click(t, m.Tester, "Third")
	m.Move(495, 195)
	m.Advance(100 * time.Millisecond)
	pill, mid := bounds(t, m.Tester, "Pill"), clone(m)
	m.Advance(200 * time.Millisecond)
	end, after := bounds(t, m.Tester, "Pill"), clone(m)
	if !(first.X < pill.X && pill.X < third.X) || end.X != third.X || end.W != third.W {
		t.Fatalf("the pill went to %v at 100 ms and %v at rest (first %v, third %v)", pill, end, first, third)
	}
	// The whitest pixel of the third label, a glyph's core, shows the text's
	// colour, on its way from idle to active at 100 ms.
	var at [2]int
	best := -1
	for y := int(label.Y); y < int(label.Y+label.H); y++ {
		for x := int(label.X); x < int(label.X+label.W); x++ {
			p := after.RGBAAt(x, y)
			if v := int(min(p.R, p.G, p.B)); v > best {
				best, at = v, [2]int{x, y}
			}
		}
	}
	idle, mids, active := before.RGBAAt(at[0], at[1]), mid.RGBAAt(at[0], at[1]), after.RGBAAt(at[0], at[1])
	if active != rgba(nui.Light().Inverted) || !between(mids, idle, active) {
		t.Fatalf("the third label's colour went %v -> %v -> %v", idle, mids, active)
	}
	// Drawn under the labels: the active label's text shows over it.
	if countColor(after, label, rgba(nui.Light().Inverted)) == 0 {
		t.Fatal("the pill covers the label it slid under")
	}
}

func TestTabsVerticalUnderlineTravels(t *testing.T) {
	value := "a"
	m := newMotionTester(motionFull, 500, 300, tabsView(&value, nui.TabsOptions{Underline: true, Vertical: true}, "Line"))
	first, third := tabRect(t, m, "First"), tabRect(t, m, "Third")
	start := bounds(t, m.Tester, "Line")
	value = "c"
	m.Frame()
	m.Advance(100 * time.Millisecond)
	mid := bounds(t, m.Tester, "Line")
	m.Advance(100 * time.Millisecond)
	end := bounds(t, m.Tester, "Line")
	if start.Y != first.Y || end.Y != third.Y || !(start.Y < mid.Y && mid.Y < end.Y) || mid.X != start.X {
		t.Fatalf("the line went %v -> %v -> %v (first %v, third %v)", start, mid, end, first, third)
	}
}

func TestTwoTabsKeepTheirIndicators(t *testing.T) {
	one, two := "a", "c"
	m := newMotionTester(motionFull, 500, 300, func(c *ui.Context, th nui.Theme) {
		tabsView(&one, nui.TabsOptions{}, "One")(c, th)
		tabsView(&two, nui.TabsOptions{}, "Two")(c, th)
	})
	stay := bounds(t, m.Tester, "Two")
	start := bounds(t, m.Tester, "One")
	one = "b"
	m.Frame()
	for range 12 {
		m.Advance(20 * time.Millisecond)
		if got := bounds(t, m.Tester, "Two"); got != stay {
			t.Fatalf("the second Tabs' indicator moved: %v -> %v", stay, got)
		}
		if got := bounds(t, m.Tester, "One"); got.Y != start.Y {
			t.Fatalf("the first Tabs' indicator left its list: %v -> %v", start, got)
		}
	}
}

func TestTabsIndicatorAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		for _, underline := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/underline=%v", l.name, underline), func(t *testing.T) {
				value := "a"
				m := newMotionTester(l, 500, 200, tabsView(&value, nui.TabsOptions{Underline: underline}, "Indicator"))
				third := tabRect(t, m, "Third")
				click(t, m.Tester, "Third")
				got := bounds(t, m.Tester, "Indicator")
				if arrived := got.X == third.X; arrived == (l == motionFull) {
					t.Fatalf("in the next frame the indicator was at %v (third at %v)", got, third)
				}
			})
		}
	}
}

func TestTabsIndicatorStylesFollowTheSlide(t *testing.T) {
	info := ui.RGB(0, 120, 255)
	for _, source := range []string{"theme", "instance"} {
		t.Run(source, func(t *testing.T) {
			value := "a"
			o := nui.TabsOptions{}
			if source == "instance" {
				o.UI = nui.Styles{nui.Indicator: {Background: nui.Set(info)}}
			}
			view := tabsView(&value, o, "Pill")
			m := newMotionTester(motionFull, 500, 200, func(c *ui.Context, th nui.Theme) {
				if source == "theme" {
					th = th.WithComponent(nui.ComponentTabs, nui.ComponentTheme{UI: nui.Styles{nui.Indicator: {Background: nui.Set(info)}}})
				}
				view(c, th)
			})
			click(t, m.Tester, "Third")
			m.Move(495, 195)
			for _, step := range []time.Duration{40, 40, 300} {
				m.Advance(step * time.Millisecond)
				r := bounds(t, m.Tester, "Pill")
				if got := m.at(r.X+r.W/2, r.Y+r.H-3); got != rgba(info) {
					t.Fatalf("the pill at %v was %v, want %v", r, got, rgba(info))
				}
			}
		})
	}
}

func TestTabsTriggerBackgroundStillWins(t *testing.T) {
	magenta := ui.RGB(255, 0, 255)
	value := "a"
	m := newMotionTester(motionFull, 500, 200, tabsView(&value, nui.TabsOptions{UI: nui.Styles{nui.Trigger: {Background: nui.Set(magenta)}}}, "Pill"))
	first := tabRect(t, m, "First")
	if got := m.at(first.X+first.W/2, first.Y+first.H-3); got != rgba(magenta) {
		t.Fatalf("the active trigger's surface was %v, want its Trigger background %v", got, rgba(magenta))
	}
}

func TestTabsStyleIndicatorReceivesThePill(t *testing.T) {
	value := "a"
	m := newMotionTester(motionFull, 500, 200, tabsView(&value, nui.TabsOptions{}, "Pill"))
	// The trigger keeps its own name, so the labelled box is another element,
	// filling it.
	first := tabRect(t, m, "First")
	if pill := bounds(t, m.Tester, "Pill"); pill != first {
		t.Fatalf("Style(Indicator) did not receive a box filling the active trigger: %v (trigger %v)", pill, first)
	}
}

// carouselView is a five-page Carousel whose pages count their builds.
func carouselView(s *nui.CarouselState, builds map[string]int, changes *[]int, o nui.CarouselOptions) func(c *ui.Context, th nui.Theme) {
	items := make([]nui.CarouselItem, 5)
	for i := range items {
		id := fmt.Sprintf("Page %d", i+1)
		items[i] = nui.CarouselItem{ID: id, Label: id, Build: func(c *ui.Context, _ nui.Theme) {
			builds[id]++
			ui.Text(c, id)
		}}
	}
	o.Label, o.Height, o.Arrows, o.Dots = "Slides", 120, nui.Set(true), true
	o.OnChange = func(i int) { *changes = append(*changes, i) }
	return func(c *ui.Context, th nui.Theme) {
		nui.Carousel(c, th, s, items, o).Width(400)
	}
}

func TestCarouselNextSlidesAtEachDirection(t *testing.T) {
	for _, dir := range []string{"ltr", "rtl", "vertical"} {
		t.Run(dir, func(t *testing.T) {
			var s nui.CarouselState
			builds, changes := map[string]int{}, []int{}
			o := nui.CarouselOptions{}
			if dir == "vertical" {
				o.Orientation = nui.Vertical
			}
			m := newMotionTester(motionFull, 600, 400, carouselView(&s, builds, &changes, o))
			if dir == "rtl" {
				m.SetDirection(ui.RightToLeft)
			}
			view := bounds(t, m.Tester, "Page 1")
			click(t, m.Tester, "Next Slides")
			m.Move(595, 395)
			m.Advance(100 * time.Millisecond)
			m.Frame() // bounds as the frames that only paint show them
			// Bounds are what shows through the viewport: midway both pages
			// show in part, page 1 on the start side and page 2 on the end.
			one, two := bounds(t, m.Tester, "Page 1"), bounds(t, m.Tester, "Page 2")
			along := func(r ui.Rect) (at, length float32) {
				if dir == "vertical" {
					return r.Y, r.H
				}
				return r.X, r.W
			}
			a, al := along(one)
			b, bl := along(two)
			_, size := along(view)
			ordered := a < b
			if dir == "rtl" {
				ordered = a > b
			}
			if !(al > 0 && al < size && bl > 0 && bl < size && ordered) {
				t.Fatalf("at 100 ms page 1 showed %v and page 2 %v of %v", one, two, view)
			}
			m.Advance(200 * time.Millisecond)
			m.Frame()
			if r := bounds(t, m.Tester, "Page 2"); r != view || len(changes) != 1 || changes[0] != 1 {
				t.Fatalf("page 2 arrived at %v (want %v), OnChange %v", r, view, changes)
			}
		})
	}
}

func TestCarouselDragReleaseContinues(t *testing.T) {
	var s nui.CarouselState
	builds, changes := map[string]int{}, []int{}
	m := newMotionTester(motionFull, 600, 400, carouselView(&s, builds, &changes, nui.CarouselOptions{}))
	view := bounds(t, m.Tester, "Page 1")
	x, y := view.X+view.W/2, view.Y+view.H/2
	m.Press(x, y)
	for step := float32(1); step <= 6; step++ {
		m.Move(x-step*view.W*.05, y)
	}
	dragged := bounds(t, m.Tester, "Page 2").X
	if want := view.X + view.W*.7; dragged < want-2 || dragged > want+2 {
		t.Fatalf("a 30%% drag showed page 2 at %v, want %v", dragged, want)
	}
	m.Release(x-view.W*.3, y)
	prev := bounds(t, m.Tester, "Page 2").X
	if prev > dragged+1 {
		t.Fatalf("the release jumped back: %v -> %v", dragged, prev)
	}
	for range 15 {
		m.Advance(16 * time.Millisecond)
		got := bounds(t, m.Tester, "Page 2").X
		if got > prev+.5 {
			t.Fatalf("the slide went back: %v -> %v", prev, got)
		}
		prev = got
	}
	m.Advance(100 * time.Millisecond)
	m.Frame()
	if got := bounds(t, m.Tester, "Page 2").X; got != view.X || len(changes) != 1 || changes[0] != 1 {
		t.Fatalf("the release did not land on page 2: %v, OnChange %v", got, changes)
	}
}

func TestCarouselDotJumpSlidesInOnePage(t *testing.T) {
	var s nui.CarouselState
	builds, changes := map[string]int{}, []int{}
	m := newMotionTester(motionFull, 600, 400, carouselView(&s, builds, &changes, nui.CarouselOptions{}))
	view := bounds(t, m.Tester, "Page 1")
	click(t, m.Tester, "Go to slide 5")
	if s.Index != 4 {
		t.Fatalf("the dot went to %d", s.Index)
	}
	clear(builds) // the press built the first pages before the jump
	m.Move(595, 395)
	var xs []float32
	for range 8 {
		xs = append(xs, bounds(t, m.Tester, "Page 5").X-view.X)
		m.Advance(16 * time.Millisecond)
	}
	m.Advance(200 * time.Millisecond)
	m.Frame() // bounds as the frames that only paint show them
	if xs[0] > view.W+1 || xs[2] <= 0 || xs[2] >= view.W {
		t.Fatalf("page 5 did not slide in across one page: %v", xs)
	}
	if bounds(t, m.Tester, "Page 5") != view || len(changes) != 1 || changes[0] != 4 {
		t.Fatalf("the jump did not land on page 5: OnChange %v", changes)
	}
	for id, n := range builds {
		if id != "Page 1" && id != "Page 4" && id != "Page 5" && n > 0 {
			t.Fatalf("after the jump %s was built %d times: %v", id, n, builds)
		}
	}
}

func TestCarouselPageChangeAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			var s nui.CarouselState
			builds, changes := map[string]int{}, []int{}
			m := newMotionTester(l, 600, 400, carouselView(&s, builds, &changes, nui.CarouselOptions{}))
			view := bounds(t, m.Tester, "Page 1")
			click(t, m.Tester, "Next Slides")
			m.Move(595, 395)
			arrived := bounds(t, m.Tester, "Page 2") == view
			if arrived == (l == motionFull) {
				t.Fatalf("page 2 arrived=%v in the next frame", arrived)
			}
			if l.off {
				if b, _ := m.span(2 * time.Second); b > 2 || m.FramePending() {
					t.Fatalf("a page change at Off built %d times in 2 s (pending=%v)", b, m.FramePending())
				}
			}
		})
	}
}
