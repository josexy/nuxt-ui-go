package nui_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// named gives e an accessible name, as a group, for a test to find.
func named(e ui.Element, name string) ui.Element { return e.Role(ui.RoleGroup).Label(name) }

// landmarks counts the elements assistive technology reads as role.
func landmarks(tt *ui.Tester, role ui.AccessRole) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == role {
			n++
		}
	}
	return n
}

func TestContainerPaddingPriorityAndExplicitZero(t *testing.T) {
	o := ui.NewSignalFunc(nui.ContainerOptions{}, nil)
	tk := nui.Light().WithComponent(nui.ComponentContainer, nui.ComponentTheme{Slots: nui.Slots{nui.Root: s.PaddingX(40)}})
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode, Light: tk})
		named(nui.Container(th, o.Get, func() { ui.Text("Content").Style(s.Width(s.Fill)) }), "Container")
	}, 500, 120)
	check := func(want float32, change func(*nui.ContainerOptions)) {
		t.Helper()
		next := o.Peek()
		change(&next)
		o.Set(next)
		tt.Frame()
		if got := bounds(t, tt, "Content").X - bounds(t, tt, "Container").X; got != want {
			t.Fatalf("padding %g, want %g", got, want)
		}
	}
	check(40, func(*nui.ContainerOptions) {})
	check(0, func(c *nui.ContainerOptions) { c.Padding = nui.Set(float32(0)) })
	check(12, func(c *nui.ContainerOptions) { c.Padding = nui.Set(float32(12)) })
	// The instance's slot is over the explicit padding.
	check(7, func(c *nui.ContainerOptions) { c.Slots = nui.Slots{nui.Root: s.PaddingX(7)} })
	clean(t, tt)
}

func TestContainerResponsivePaddingPreservesEditing(t *testing.T) {
	draft := ui.NewSignal("中文 draft")
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			named(nui.Container(th, nui.ContainerOptions{}, func() {
				named(ui.Box().Style(s.Width(s.Fill), s.Height(1)), "Padding marker")
				ui.TextInput(draft).Label("Draft").Style(s.Width(s.Fill))
			}), "Container")
		})
	}, 320, 160)
	click(t, tt, "Draft")
	for _, c := range []struct{ width, padding float32 }{{320, 16}, {639, 16}, {640, 24}, {1023, 24}, {1024, 32}, {1600, 32}} {
		n := made(tt, func() { tt.Resize(c.width, 160) })
		outer, inner := bounds(t, tt, "Container"), bounds(t, tt, "Padding marker")
		if inner.X-outer.X != c.padding || outer.X+outer.W-inner.X-inner.W != c.padding {
			t.Fatalf("window %g: padding %g, %g; want %g", c.width, inner.X-outer.X, outer.X+outer.W-inner.X-inner.W, c.padding)
		}
		if outer.W != min(c.width, 1280) || outer.X != (c.width-outer.W)/2 {
			t.Fatalf("window %g: the container is not centred and limited: %+v", c.width, outer)
		}
		if n != 0 || draft.Peek() != "中文 draft" || !tt.Focused("Draft") {
			t.Fatalf("window %g: resizing made %d nodes, or lost the draft or focus", c.width, n)
		}
	}
	tt.Type("!")
	if draft.Peek() != "中文 draft!" {
		t.Fatalf("resizing lost the editor: %q", draft.Peek())
	}
	clean(t, tt)
}

// structural-roles "Preview inside an app shell": a preview's Main, its
// role replaced as it is made, leaves the shell's the only main landmark,
// and looks and lays out as before.
func TestMainLandmarkAndPreviewInShell(t *testing.T) {
	render := func(preview bool) (*ui.Tester, ui.Rect) {
		tt := tester(t, func() {
			th := nui.App(nui.DefaultApp())
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				nui.Main(th, func() {
					m := nui.Main(th, func() { ui.Text("Quarterly report") })
					if preview {
						m.Role(ui.RoleGroup)
					}
				})
			})
		}, 400, 300)
		r := bounds(t, tt, "Quarterly report")
		return tt, r
	}
	shell, before := render(false)
	if n := landmarks(shell, ui.RoleMain); n != 2 {
		t.Fatalf("two Mains: %d main landmarks", n)
	}
	clean(t, shell)
	tt, after := render(true)
	if n := landmarks(tt, ui.RoleMain); n != 1 {
		t.Fatalf("with the preview's role replaced: %d main landmarks, want 1", n)
	}
	main, ok := tt.AccessByRole(ui.RoleMain, "")
	if !ok || after.Y < main.Bounds.Y || after.Y+after.H > main.Bounds.Y+main.Bounds.H {
		t.Fatalf("the content %v is outside the main landmark %+v", after, main)
	}
	if after != before {
		t.Fatalf("replacing the role moved the content: %v -> %v", before, after)
	}
	clean(t, tt)
}

// Main's text follows the theme's body style.
func TestMainTextStyle(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		nui.Main(th, func() { ui.Text("Body text") })
	}, 300, 100)
	if h := bounds(t, tt, "Body text").H; h != 20 {
		t.Errorf("a line of Main's text is %g DIPs, want 20", h)
	}
	clean(t, tt)
}

func TestCardDescriptionOnlyKeepsTopMargin(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		named(nui.Card(th, nui.CardOptions{Description: "Description"}, nil), "Card")
	}, 320, 100)
	if got := bounds(t, tt, "Description").Y - bounds(t, tt, "Card").Y; got != 20 {
		t.Fatalf("a description alone is %g DIPs down, want 16 + 4", got)
	}
	clean(t, tt)
}

func TestCardHeaderRemovalPreservesBodyEditor(t *testing.T) {
	showHeader := ui.NewSignal(true)
	draft := ui.NewSignal("Persistent draft")
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Card(th, func() nui.CardOptions {
			o := nui.CardOptions{Footer: func() { ui.Text("Footer") }}
			if showHeader.Get() {
				o.Title = "Header"
			}
			return o
		}, func() {
			ui.TextInput(draft).Label("Draft").Style(s.Width(200))
		})
	}, 320, 240)
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	showHeader.Set(false)
	tt.Frame()
	if !tt.Focused("Draft") || tt.HasExactText("Header") {
		t.Fatal("removing the header lost the body's focus, or left the header")
	}
	tt.Type("Replacement")
	if draft.Peek() != "Replacement" {
		t.Fatalf("removing the header lost the body's selection: %q", draft.Peek())
	}
	showHeader.Set(true)
	tt.Frame()
	if !tt.Focused("Draft") || !tt.HasExactText("Header") {
		t.Fatal("restoring the header lost the body's focus")
	}
	clean(t, tt)
}

// A card's horizontal padding, and its body's vertical one, is 16 DIPs, or
// 24 from a 640 DIP window.
func TestCardResponsivePaddingKeepsContent(t *testing.T) {
	draft := ui.NewSignal("Persistent draft")
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			named(nui.Card(th, nui.CardOptions{Title: "Title", Description: "Description", Footer: func() { ui.Text("Footer text") }}, func() {
				named(ui.Box().Style(s.Height(1), s.Width(s.Fill)), "Body marker")
				ui.TextInput(draft).Label("Draft")
			}), "Card")
			named(nui.Card(th, nui.CardOptions{}, func() { named(ui.Box().Style(s.Height(1), s.Width(s.Fill)), "Only body") }), "Body card")
		})
	}, 320, 400)
	click(t, tt, "Draft")
	for _, width := range []float32{320, 639, 640, 1024} {
		n := made(tt, func() { tt.Resize(width, 400) })
		want := float32(16)
		if width >= 640 {
			want = 24
		}
		card := bounds(t, tt, "Card")
		for _, text := range []string{"Title", "Body marker", "Footer text"} {
			if got := bounds(t, tt, text).X - card.X; got != want {
				t.Fatalf("window %g: %s's padding %g, want %g", width, text, got, want)
			}
		}
		if got := bounds(t, tt, "Only body").Y - bounds(t, tt, "Body card").Y; got != want {
			t.Fatalf("window %g: the body's vertical padding %g, want %g", width, got, want)
		}
		if n != 0 || draft.Peek() != "Persistent draft" || !tt.Focused("Draft") {
			t.Fatalf("window %g: resizing made %d nodes, or lost the draft or focus", width, n)
		}
	}
	clean(t, tt)
}

// A card with no body has no body region; a single line divides its header
// and footer. Its title is a 16/24 line.
func TestEmptyCardParts(t *testing.T) {
	footer := ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
			nui.Card(th, func() nui.CardOptions {
				o := nui.CardOptions{Title: "Only"}
				if footer.Get() {
					o.Footer = func() { ui.Text("Foot") }
				}
				return o
			}, nil).Style(s.Width(240))
			ui.Text("After card")
		})
	}, 400, 400)
	title := bounds(t, tt, "Only")
	if title.H != 24 {
		t.Errorf("the title's line is %g DIPs, want Nuxt's 24", title.H)
	}
	header := title.H + 32
	if got := bounds(t, tt, "After card").Y - 20; got != header {
		t.Fatalf("a card without a body is %g DIPs tall, want its %g DIP header", got, header)
	}
	footer.Set(true)
	tt.Frame()
	want := header + 1 + bounds(t, tt, "Foot").H + 32
	if got := bounds(t, tt, "After card").Y - 20; got != want {
		t.Fatalf("header and footer: %g DIPs, want %g", got, want)
	}
	clean(t, tt)
}

// part-styling "Token-based override in dark mode": a Card's header slot
// from the elevated token shows the dark token after the change, in place.
func TestCardTokenSlotInDarkMode(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Card(th, nui.CardOptions{Title: "Title", Decoration: nui.Decoration{Slots: nui.Slots{
			nui.Header: th.Style(func(t nui.Tokens) s.Attr { return s.Background(t.Elevated) }),
		}}}, nil).Style(s.Width(240))
	}, 300, 120)
	// The title's box spans the header; its glyphs are at its start.
	r := bounds(t, tt, "Title")
	p := ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2}
	if got := pixel(tt, p); !shows(got, nui.Light().Elevated) {
		t.Fatalf("light header: %v, want %v", got, nui.Light().Elevated)
	}
	if n := made(tt, func() { tt.SetDark(true); tt.Advance(time.Second) }); n != 0 {
		t.Errorf("the appearance made %d nodes", n)
	}
	if got := pixel(tt, p); !shows(got, nui.Dark().Elevated) {
		t.Fatalf("dark header: %v, want %v", got, nui.Dark().Elevated)
	}
	clean(t, tt)
}

// A solid card has no dividing lines; a variant change restyles it in place.
func TestCardSolidHasNoDividers(t *testing.T) {
	variant := ui.NewSignal(nui.Outline)
	ink := s.RGB(255, 0, 255)
	tk := nui.Light()
	tk.Border = ink
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode, Light: tk})
		nui.Card(th, func() nui.CardOptions {
			return nui.CardOptions{Variant: variant.Get(), Title: "Title", Footer: func() { ui.Text("Foot") }}
		}, func() { ui.Text("Body") }).Style(s.Width(240))
	}, 300, 300)
	lines := func() int {
		r := bounds(t, tt, "Body")
		return len(dipRuns(tt.Image(), ui.Rect{X: r.X + r.W - 4, Y: 0, W: 1, H: 300}, 1, true, func(c color.RGBA) bool { return c == rgba(ink) }))
	}
	if n := lines(); n < 2 {
		t.Fatalf("an outline card has %d lines across its middle, want its ring and dividers", n)
	}
	variant.Set(nui.Solid)
	tt.Frame()
	if n := lines(); n != 0 {
		t.Fatalf("a solid card shows %d lines", n)
	}
	clean(t, tt)
}

func TestSeparatorAvatarDefaultAndLeadingSlot(t *testing.T) {
	o := ui.NewSignalFunc(nui.SeparatorOptions{Avatar: &nui.AvatarOptions{Alt: "Separator avatar"}, Decoration: nui.Decoration{Slots: nui.Slots{nui.Leading: s.Background(s.RGB(255, 0, 255))}}}, nil)
	tt := tester(t, func() {
		nui.Separator(nui.App(nui.DefaultApp()), o.Get)
	}, 320, 100)
	r := bounds(t, tt, "Separator avatar")
	if r.W != 20 || r.H != 20 {
		t.Fatalf("the default avatar is %+v, want 20 DIPs", r)
	}
	if got := pixel(tt, ui.Point{X: r.X + 3, Y: r.Y + r.H/2}); !near(got, color.RGBA{255, 0, 255, 255}, 8) {
		t.Errorf("the Leading slot missed the avatar: %v", got)
	}
	next := o.Peek()
	next.Avatar = &nui.AvatarOptions{Alt: "Separator avatar", Size: nui.LG}
	o.Set(next)
	tt.Frame()
	if r := bounds(t, tt, "Separator avatar"); r.W != 36 || r.H != 36 {
		t.Fatalf("an explicit avatar size was ignored: %+v", r)
	}
	clean(t, tt)
}

// The content sits at the start, the center or the end: one line beside
// it, or one on each side.
func TestSeparatorContentAndPosition(t *testing.T) {
	ink := s.RGB(255, 0, 255)
	for _, position := range []nui.SeparatorPosition{nui.SeparatorStart, nui.SeparatorCenter, nui.SeparatorEnd} {
		tt := tester(t, func() {
			th := nui.App(nui.DefaultApp())
			named(nui.Separator(th, nui.SeparatorOptions{Label: "Section", Icon: lucide.Check(), Size: nui.LG, Type: nui.SeparatorSolid, Position: position,
				Decoration: nui.Decoration{Slots: nui.Slots{nui.Indicator: s.Background(ink)}}}), "Separator").Style(s.Width(300))
		}, 400, 100)
		root, label := bounds(t, tt, "Separator"), bounds(t, tt, "Section")
		mid := root.Y + root.H/2
		runs := dipRuns(tt.Image(), ui.Rect{X: root.X, Y: mid - .5, W: root.W, H: 1}, 1, false, func(c color.RGBA) bool { return c == rgba(ink) })
		want := 1
		if position == nui.SeparatorCenter {
			want = 2
		}
		if len(runs) != want {
			t.Fatalf("position %v: %d lines, want %d", position, len(runs), want)
		}
		thick := strokePixels(tt.Image(), ui.Rect{X: root.X + 2, Y: root.Y, W: 1, H: root.H}, 1, false, rgba(ink))
		if position == nui.SeparatorStart {
			thick = strokePixels(tt.Image(), ui.Rect{X: root.X + root.W - 3, Y: root.Y, W: 1, H: root.H}, 1, false, rgba(ink))
		}
		if thick != 4 {
			t.Fatalf("position %v: an LG line is %d DIPs thick, want 4", position, thick)
		}
		lineStart := pixel(tt, ui.Point{X: root.X + 2, Y: mid}) == rgba(ink)
		if position == nui.SeparatorStart && (lineStart || label.X != root.X) || position != nui.SeparatorStart && !lineStart {
			t.Fatalf("position %v: the content is on the wrong side: label %v, root %v", position, label, root)
		}
		clean(t, tt)
	}
}

// The content keeps its focus and selection as the position and the
// orientation change around it.
func TestSeparatorPositionKeepsContentFocus(t *testing.T) {
	draft := ui.NewSignal("Persistent draft")
	position, orientation := ui.NewSignal(nui.SeparatorCenter), ui.NewSignal(nui.Horizontal)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Separator(th, func() nui.SeparatorOptions {
			return nui.SeparatorOptions{Position: position.Get(), Orientation: orientation.Get(), Content: func() {
				ui.TextInput(draft).Label("Separator draft").Style(s.Width(160))
			}}
		}).Style(s.Height(160))
	}, 400, 220)
	click(t, tt, "Separator draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	for _, next := range []nui.SeparatorPosition{nui.SeparatorStart, nui.SeparatorEnd, nui.SeparatorCenter} {
		position.Set(next)
		tt.Frame()
		if !tt.Focused("Separator draft") {
			t.Fatalf("position %d lost the content's focus", next)
		}
	}
	orientation.Set(nui.Vertical)
	tt.Frame()
	tt.Type("Replacement")
	if draft.Peek() != "Replacement" || !tt.Focused("Separator draft") {
		t.Fatalf("a layout change lost the selection: %q", draft.Peek())
	}
	clean(t, tt)
}

func TestSeparatorVerticalLongLabelWraps(t *testing.T) {
	label := "这是一段需要在窄容器中换行的分隔说明文字"
	tt := tester(t, func() {
		named(nui.Separator(nui.App(nui.DefaultApp()), nui.SeparatorOptions{Label: label, Orientation: nui.Vertical}), "Separator").
			Style(s.Width(100), s.Height(200))
	}, 200, 250)
	root, text := bounds(t, tt, "Separator"), bounds(t, tt, label)
	if text.W > root.W || text.H <= 20 || text.X < root.X || text.X+text.W > root.X+root.W {
		t.Fatalf("the vertical label did not wrap within the root: root %+v, text %+v", root, text)
	}
	clean(t, tt)
}

// A separator's line is a whole number of device pixels thick at every
// scale and zoom: the size's DIPs, rounded.
func TestDIPSeparatorThickness(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, vertical := range []bool{false, true} {
			for _, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
				t.Run(fmt.Sprintf("dark=%v/vertical=%v/size=%v", dark, vertical, size), func(t *testing.T) {
					tk := nui.Light()
					if dark {
						tk = nui.Dark()
					}
					tt := tester(t, func() {
						th := nui.Fixed(tk)
						for i := range 6 {
							named(nui.Separator(th, nui.SeparatorOptions{Vertical: vertical, Size: size}), fmt.Sprint(i)).
								Style(s.Position(s.Absolute), s.Left(10.1+float32(i)*19.3), s.Top(10.1+float32(i)*19.3), s.Width(100), s.Height(100))
						}
					}, 260, 260)
					for _, scale := range []float32{1, 1.25, 1.5, 2} {
						tt.SetScale(scale)
						for _, zoom := range []float32{1, 1.19} {
							tt.SetZoom(zoom)
							want := int(math.Round(float64(float32(size-nui.XS+1) * scale * zoom)))
							for i := range 6 {
								// The line's band across the middle of its root, clear of
								// the overlapping separators' lines.
								r := bounds(t, tt, fmt.Sprint(i))
								band := ui.Rect{X: r.X, Y: r.Y + r.H/2 - 4, W: r.W, H: 8}
								if vertical {
									band = ui.Rect{X: r.X + r.W/2 - 4, Y: r.Y, W: 8, H: r.H}
								}
								if got := strokePixels(tt.Image(), band, scale, vertical, rgba(tk.Border)); got != want {
									t.Fatalf("scale %v zoom %v line %d %v: %d pixels thick, want %d", scale, zoom, i, r, got, want)
								}
							}
						}
					}
					clean(t, tt)
				})
			}
		}
	}
}

// A labelled separator's two lines keep whole-pixel widths, and its dashes
// and dots whole-pixel lengths, at every scale and zoom.
func TestDIPSeparatorPatternsAndLabel(t *testing.T) {
	ink := s.RGB(255, 0, 255)
	for _, vertical := range []bool{false, true} {
		for _, pattern := range []nui.SeparatorType{nui.SeparatorSolid, nui.SeparatorDashed, nui.SeparatorDotted} {
			for _, size := range []nui.Size{nui.XS, nui.MD, nui.XL} {
				t.Run(fmt.Sprintf("vertical=%v/%v/%v", vertical, pattern, size), func(t *testing.T) {
					tt := tester(t, func() {
						named(nui.Separator(nui.Fixed(nui.Light()), nui.SeparatorOptions{Label: "Continue", Vertical: vertical, Type: pattern, Size: size,
							Decoration: nui.Decoration{Slots: nui.Slots{nui.Indicator: s.Background(ink)}}}), "Separator").
							Style(s.Position(s.Absolute), s.Top(10.3), s.Left(10.3), s.Width(380), s.Height(380))
					}, 480, 480)
					dipScales(t, tt, func(t *testing.T, scale, zoom float32) {
						root, label := bounds(t, tt, "Separator"), bounds(t, tt, "Continue")
						gap := 12 * zoom
						if vertical {
							gap = 8 * zoom
						}
						// The two segments, from the root's edges to the label's,
						// each scanned from its start.
						segments := []ui.Rect{{X: root.X, Y: root.Y, W: label.X - gap - root.X, H: root.H}, {X: label.X + label.W + gap - 1, Y: root.Y, W: root.X + root.W - label.X - label.W - gap + 1, H: root.H}}
						if vertical {
							segments = []ui.Rect{{X: root.X, Y: root.Y, W: root.W, H: label.Y - gap - root.Y}, {X: root.X, Y: label.Y + label.H + gap - 1, W: root.W, H: root.Y + root.H - label.Y - label.H - gap + 1}}
						}
						width := int(math.Round(float64(float32(size-nui.XS+1) * scale * zoom)))
						for i, r := range segments {
							if pattern == nui.SeparatorSolid {
								probe := ui.Rect{X: r.X + r.W/2, Y: r.Y, W: 0, H: r.H}
								if vertical {
									probe = ui.Rect{X: r.X, Y: r.Y + r.H/2, W: r.W, H: 0}
								}
								if got := strokePixels(tt.Image(), probe, scale, vertical, rgba(ink)); got != width {
									t.Fatalf("segment %d: a solid line %d pixels wide, want %d", i, got, width)
								}
								continue
							}
							runs := dipRuns(tt.Image(), r, scale, vertical, func(c color.RGBA) bool { return int(c.R) > int(c.G)+30 && int(c.B) > int(c.G)+30 })
							want := width
							if pattern == nui.SeparatorDashed {
								want *= 3
							}
							if len(runs) < 2 {
								t.Fatalf("segment %d: no dashes: %v", i, runs)
							}
							for _, got := range runs[:len(runs)-1] {
								if got != want {
									t.Fatalf("segment %d: runs %v, want %d", i, runs, want)
								}
							}
						}
					})
					clean(t, tt)
				})
			}
		}
	}
}

// A card's dividers and ring are single device pixels at every scale and
// zoom.
func TestDIPCardHairlines(t *testing.T) {
	ink := s.RGB(255, 0, 255)
	for _, dark := range []bool{false, true} {
		tk := nui.Light()
		if dark {
			tk = nui.Dark()
		}
		tk.Motion.Reduce = true
		tk.Border, tk.BorderMuted = ink, ink
		tt := tester(t, func() {
			named(nui.Card(nui.Fixed(tk), nui.CardOptions{Variant: nui.Soft, Header: func() { ui.Box().Style(s.Height(20.3)) }, Footer: func() { ui.Box().Style(s.Height(16.7)) }},
				func() { ui.Box().Style(s.Height(50.3)) }), "area").
				Style(s.Position(s.Absolute), s.Top(10.3), s.Left(10.3), s.Width(300))
		}, 420, 360)
		dipScales(t, tt, func(t *testing.T, scale, zoom float32) {
			r := bounds(t, tt, "area")
			runs := dipRuns(tt.Image(), r, scale, true, func(c color.RGBA) bool { return c == rgba(ink) })
			if len(runs) < 2 {
				t.Fatalf("missing lines: %v", runs)
			}
			for _, n := range runs {
				if n != 1 {
					t.Fatalf("scale %g zoom %g: lines %v, want single pixels", scale, zoom, runs)
				}
			}
		})
		clean(t, tt)
	}
}

// dipScales runs check at each device scale and zoom.
func dipScales(t *testing.T, tt *ui.Tester, check func(t *testing.T, scale, zoom float32)) {
	t.Helper()
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		tt.SetScale(scale)
		for _, zoom := range []float32{1, 1.19} {
			tt.SetZoom(zoom)
			t.Run(fmt.Sprintf("dpi=%g/zoom=%g", scale, zoom), func(t *testing.T) { check(t, scale, zoom) })
		}
	}
}

// dipRuns returns the runs of matching pixels along the middle of r, a
// rectangle in window DIPs (zoomed, as access bounds are) of an image at
// px pixels a DIP: across it, or down it when vertical.
func dipRuns(im *image.RGBA, r ui.Rect, px float32, vertical bool, matches func(color.RGBA) bool) []int {
	lo, hi := int(math.Round(float64(r.X*px))), int(math.Round(float64((r.X+r.W)*px)))
	fixed := int((r.Y + r.H/2) * px)
	if vertical {
		lo, hi = int(math.Round(float64(r.Y*px))), int(math.Round(float64((r.Y+r.H)*px)))
		fixed = int((r.X + r.W/2) * px)
	}
	var runs []int
	n := 0
	for at := lo; at < hi; at++ {
		x, y := at, fixed
		if vertical {
			x, y = fixed, at
		}
		if matches(im.RGBAAt(x, y)) {
			n++
			continue
		}
		if n > 0 {
			runs = append(runs, n)
			n = 0
		}
	}
	if n > 0 {
		runs = append(runs, n)
	}
	return runs
}

// strokePixels counts the pixels of exactly ink across a line through the
// middle of r, a rectangle in DIPs of an image at px pixels a DIP: down
// it, or across it when vertical (a vertical line's width).
func strokePixels(im *image.RGBA, r ui.Rect, px float32, vertical bool, ink color.RGBA) int {
	x, y := int((r.X+r.W/2)*px), int((r.Y+r.H/2)*px)
	lo, hi := int(math.Floor(float64(r.Y*px)))-3, int(math.Ceil(float64((r.Y+r.H)*px)))+3
	if vertical {
		lo, hi = int(math.Floor(float64(r.X*px)))-3, int(math.Ceil(float64((r.X+r.W)*px)))+3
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
