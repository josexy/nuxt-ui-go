package nui_test

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// colorBox is the box of the pixels of im near want: where a shape of that
// colour is drawn.
func colorBox(im *image.RGBA, want s.Color, tol int) ui.Rect {
	minX, minY, maxX, maxY := math.MaxInt, math.MaxInt, -1, -1
	b := im.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if near(im.RGBAAt(x, y), rgba(want), tol) {
				minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
			}
		}
	}
	if maxX < 0 {
		return ui.Rect{}
	}
	return ui.Rect{X: float32(minX), Y: float32(minY), W: float32(maxX - minX + 1), H: float32(maxY - minY + 1)}
}

func TestBadgeIconOnlyUsesAutomaticSquarePadding(t *testing.T) {
	for _, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		tt := tester(t, func() {
			th := nui.App(nui.DefaultApp())
			ui.Row().Children(func() {
				nui.Badge(th, "", nui.BadgeOptions{Size: size, Leading: lucide.Check()}).Role(ui.RoleGroup).Label("Badge")
			})
		}, 200, 100)
		if r := bounds(t, tt, "Badge"); r.W != r.H {
			t.Fatalf("size %v icon-only badge=%+v", size, r)
		}
		clean(t, tt)
	}
}

// Automatic square padding: 4 + a 16 DIP icon + 4, and no gap for the
// missing label.
func TestBadgeIconOnlyWidth(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Row().Style(s.Padding(20)).Children(func() {
			nui.Badge(th, "", nui.BadgeOptions{Leading: lucide.Check()})
			ui.Text("After badge")
		})
	}, 300, 100)
	if got := bounds(t, tt, "After badge").X - 20; got != 24 {
		t.Fatalf("icon-only badge is %v DIP wide, want 24", got)
	}
	clean(t, tt)
}

func TestBadgeAvatarDimensionsAndPriority(t *testing.T) {
	for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		o := ui.NewSignalFunc(nui.BadgeOptions{Size: size, Avatar: &nui.AvatarOptions{Alt: "Ada Lovelace"}}, nil)
		tt := tester(t, func() {
			th := nui.App(nui.DefaultApp())
			ui.Row().Children(func() { nui.Badge(th, "Online", o.Get) })
		}, 260, 100)
		want := []float32{16, 16, 16, 20, 20}[i]
		if r := bounds(t, tt, "Ada Lovelace"); r.W != want || r.H != want {
			t.Fatalf("size=%v avatar=%+v, want %g", size, r, want)
		}
		o.Set(nui.BadgeOptions{Size: size, Avatar: &nui.AvatarOptions{Alt: "Ada Lovelace"}, Leading: lucide.Check()})
		tt.Frame()
		if _, ok := tt.AccessNamed("Ada Lovelace"); ok {
			t.Fatal("a leading icon did not replace the badge's avatar")
		}
		o.Set(nui.BadgeOptions{Size: size, Avatar: &nui.AvatarOptions{Alt: "Ada Lovelace", Size: nui.LG}})
		tt.Frame()
		if r := bounds(t, tt, "Ada Lovelace"); r.W != 36 || r.H != 36 {
			t.Fatalf("an explicit avatar size was ignored: %+v", r)
		}
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Online") {
			t.Fatal("a badge took the keyboard focus")
		}
		clean(t, tt)
	}
}

// A props function that builds new avatar options each time restyles the
// badge's avatar in place.
func TestBadgeAvatarFollowsOptions(t *testing.T) {
	color := ui.NewSignal(nui.Primary)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Row().Children(func() {
			nui.Badge(th, "Online", func() nui.BadgeOptions {
				return nui.BadgeOptions{Variant: nui.Outline, Avatar: &nui.AvatarOptions{Alt: "Ada Lovelace", Color: color.Get()}}
			})
		})
	}, 260, 100)
	r := bounds(t, tt, "Ada Lovelace")
	center := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
	before := pixel(tt, center)
	if n := made(tt, func() { color.Set(nui.Error) }); n != 0 {
		t.Errorf("an avatar colour change made %d nodes", n)
	}
	if got := pixel(tt, center); got == before {
		t.Errorf("the avatar did not follow its colour: %v", got)
	}
	clean(t, tt)
}

// An avatar in a Button or a User, whose slots for it are empty, follows
// its options in place.
func TestHeldAvatarsFollowOptions(t *testing.T) {
	tone := ui.NewSignal(nui.Primary)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			nui.Button(th, "Profile", func() nui.ButtonOptions {
				return nui.ButtonOptions{Variant: nui.Ghost, Avatar: &nui.AvatarOptions{Text: "AB", Color: tone.Get()}}
			})
			nui.User(th, func() nui.UserOptions {
				return nui.UserOptions{Name: "Member", Avatar: nui.AvatarOptions{Alt: "Member avatar", Color: tone.Get()}}
			})
		})
	}, 260, 120)
	b, u := bounds(t, tt, "Profile"), bounds(t, tt, "Member avatar")
	points := []ui.Point{{X: b.X + 12, Y: b.Y + b.H/2}, {X: u.X + 3, Y: u.Y + u.H/2}}
	var before []color.RGBA
	for _, p := range points {
		before = append(before, pixel(tt, p))
	}
	if n := made(tt, func() { tone.Set(nui.Error) }); n != 0 {
		t.Errorf("an avatar colour change made %d nodes", n)
	}
	for i, p := range points {
		if got := pixel(tt, p); got == before[i] || !near(got, rgba(over(nui.Light().Error.Alpha(.10), nui.Light().Background)), 12) {
			t.Errorf("avatar %d did not follow its colour: %v -> %v", i, before[i], got)
		}
	}
	clean(t, tt)
}

func TestBadgeSquareKeepsInstancePadding(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Row().Children(func() {
			nui.Badge(th, "", nui.BadgeOptions{Leading: lucide.Check(), Slots: nui.Slots{nui.Root: s.PaddingX(20)}}).
				Role(ui.RoleGroup).Label("Badge")
		})
	}, 200, 100)
	if r := bounds(t, tt, "Badge"); r.W != 56 {
		t.Fatalf("automatic square padding overrode the slot's: %+v", r)
	}
	clean(t, tt)
}

// part-styling "Unknown slot": a Badge with a style for Thumb, which it does
// not have, is drawn as without it.
func TestBadgeUnknownSlot(t *testing.T) {
	render := func(slots nui.Slots) []byte {
		tt := tester(t, func() {
			th := nui.App(nui.DefaultApp())
			ui.Row().Style(s.Padding(8)).Children(func() {
				nui.Badge(th, "New", nui.BadgeOptions{Leading: lucide.Check(), Slots: slots})
			})
		}, 120, 50)
		defer clean(t, tt)
		return tt.Image().Pix
	}
	if !slices.Equal(render(nil), render(nui.Slots{nui.Thumb: s.Of(s.Background(nui.Light().Error), s.Padding(30))})) {
		t.Fatal("the Thumb slot changed the badge")
	}
}

// A badge restyles in place as its options and label change, and follows a
// label signal.
func TestBadgeFollowsOptionsAndLabel(t *testing.T) {
	color := ui.NewSignal(nui.Primary)
	label := ui.NewSignal("Beta")
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Row().Style(s.Padding(8)).Children(func() {
			nui.Badge(th, label, func() nui.BadgeOptions { return nui.BadgeOptions{Color: color.Get()} })
		})
	}, 200, 60)
	r := bounds(t, tt, "Beta")
	at := ui.Point{X: r.X - 4, Y: r.Y + r.H/2}
	if got := pixel(tt, at); !shows(got, nui.Light().Primary) {
		t.Fatalf("primary badge: %v", got)
	}
	if n := made(tt, func() { color.Set(nui.Error) }); n != 0 {
		t.Errorf("a colour change made %d nodes", n)
	}
	if got := pixel(tt, at); !shows(got, nui.Light().Error) {
		t.Errorf("error badge: %v", got)
	}
	if n := made(tt, func() { label.Set("Stable") }); n != 0 {
		t.Errorf("a label change made %d nodes", n)
	}
	if !tt.HasText("Stable") {
		t.Errorf("the label did not follow: %v", tt.Texts())
	}
	clean(t, tt)
}

// A neutral solid Button, Badge and Kbd fill with the inverted background
// token. A Button's hover shows it at 90% opacity, or opaque in high
// contrast.
func TestNeutralSolidUsesInvertedBackground(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		tk := nui.Light()
		tk.InvertedBackground = s.Hex("#7e22ce")
		tk.HighContrast = highContrast
		tk.Motion.Reduce = true
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{Mode: nui.LightMode, Light: tk})
			ui.Column().Style(s.Padding(16), s.Gap(16), s.Align(s.Start)).Children(func() {
				nui.Button(th, "Button", nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Solid})
				nui.Badge(th, "Badge", nui.BadgeOptions{Color: nui.Neutral, Variant: nui.Solid})
				nui.Kbd(th, []string{"K"}, nui.KbdOptions{Color: nui.Neutral, Variant: nui.Solid})
			})
		}, 300, 200)
		for _, label := range []string{"Button", "Badge", "K"} {
			r := bounds(t, tt, label)
			x := r.X + 2
			if label != "Button" {
				x = r.X - 2 // the text's box; the fill is around it
			}
			if got := pixel(tt, ui.Point{X: x, Y: r.Y + r.H/2}); !shows(got, tk.InvertedBackground) {
				t.Errorf("high contrast %v, %s: %v, want %v", highContrast, label, got, tk.InvertedBackground)
			}
		}
		r := bounds(t, tt, "Button")
		p := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
		tt.MoveTo(p)
		tt.Advance(time.Second)
		got := pixel(tt, p)
		want := over(tk.InvertedBackground.Alpha(.90), tk.Background)
		if highContrast {
			want = tk.InvertedBackground
		}
		if !shows(got, want) {
			t.Errorf("high contrast %v: the hover fill is %v, want %v", highContrast, got, want)
		}
		clean(t, tt)
	}
}

func TestAvatarLiteralAltAndGroupInheritance(t *testing.T) {
	limit := ui.NewSignal(nui.Optional[int]{})
	items := make([]nui.AvatarItem, 7)
	for i := range items {
		items[i] = nui.AvatarItem{ID: fmt.Sprint(i), Avatar: nui.AvatarOptions{Alt: fmt.Sprintf("Person %d", i)}}
	}
	items[0].Avatar.Size = nui.XL
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			nui.Avatar(th, nui.AvatarOptions{Text: "+12", Alt: "Overflow"})
			nui.Avatar(th, nui.AvatarOptions{Alt: "Ada Byron Lovelace"})
			nui.AvatarGroup(th, items, func() nui.AvatarGroupOptions {
				return nui.AvatarGroupOptions{Max: limit.Get(), Size: nui.SM, Color: nui.Secondary}
			})
		})
	}, 500, 200)
	bounds(t, tt, "Overflow")
	if !tt.HasText("+12") || !tt.HasText("AB") {
		t.Fatalf("literal text or initials: %v", tt.Texts())
	}
	bounds(t, tt, "Person 6")
	if bounds(t, tt, "Person 0").W != 40 || bounds(t, tt, "Person 1").W != 28 {
		t.Fatal("the group's size must be a fallback, not override an avatar's own")
	}
	if a, b := bounds(t, tt, "Person 0"), bounds(t, tt, "Person 1"); b.X-a.X != a.W-6 {
		t.Fatalf("group order or SM overlap: %v / %v", a, b)
	}
	for _, n := range []int{0, -1, 3} {
		limit.Set(nui.Set(n))
		tt.Frame()
		_, visible := tt.AccessNamed("Person 6")
		if visible != (n <= 0) {
			t.Fatalf("max=%d last avatar visible=%v", n, visible)
		}
	}
	if !tt.HasText("+4") {
		t.Fatalf("overflow avatar: %v", tt.Texts())
	}
	bounds(t, tt, "4 more people")
	clean(t, tt)
}

func TestAvatarImageFillsStyledRoot(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 20, 30))
	red := color.RGBA{R: 210, G: 40, B: 50, A: 255}
	draw.Draw(pixels, pixels.Bounds(), image.NewUniform(red), image.Point{}, draw.Src)
	bitmap := ui.NewBitmap(pixels)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			nui.Avatar(th, nui.AvatarOptions{Image: bitmap, Alt: "Photo", Slots: nui.Slots{nui.Root: s.Of(s.Width(48), s.Height(48))}})
		})
	}, 100, 100)
	r := bounds(t, tt, "Photo")
	if r.W != 48 || r.H != 48 {
		t.Fatalf("the root slot's size: %+v", r)
	}
	for _, p := range []ui.Point{{X: r.X + 24, Y: r.Y + 4}, {X: r.X + 4, Y: r.Y + 24}, {X: r.X + 24, Y: r.Y + 44}} {
		if got := pixel(tt, p); !near(got, red, 8) {
			t.Errorf("the image does not fill the root at %v: %v", p, got)
		}
	}
	clean(t, tt)
}

func TestAvatarFallbackPriorityAndNames(t *testing.T) {
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 20, 30)))
	o := ui.NewSignalFunc(nui.AvatarOptions{Image: bitmap, Icon: lucide.User(), Text: "+12", Alt: "Ada Lovelace"}, nil)
	tt := tester(t, func() {
		nui.Avatar(nui.App(nui.DefaultApp()), o.Get)
	}, 100, 100)
	set := func(change func(*nui.AvatarOptions)) {
		next := o.Peek()
		change(&next)
		o.Set(next)
		tt.Frame()
	}
	// The texts the avatar shows, without its name.
	texts := func() []string {
		return slices.DeleteFunc(tt.Texts(), func(s string) bool { return s == "" || s == o.Peek().Alt })
	}
	bounds(t, tt, "Ada Lovelace")
	if len(texts()) != 0 {
		t.Fatalf("an image avatar shows text: %v", texts())
	}
	set(func(a *nui.AvatarOptions) { a.Image = nil })
	if len(texts()) != 0 {
		t.Fatalf("an icon avatar shows text: %v", texts())
	}
	set(func(a *nui.AvatarOptions) { a.Icon = nil })
	if !tt.HasText("+12") {
		t.Fatalf("literal text: %v", texts())
	}
	set(func(a *nui.AvatarOptions) { a.Text = "" })
	if !tt.HasText("AL") {
		t.Fatalf("initials of Alt: %v", texts())
	}
	set(func(a *nui.AvatarOptions) { a.Alt = "林晓" })
	if !tt.HasText("林") {
		t.Fatalf("CJK initial: %v", texts())
	}
	set(func(a *nui.AvatarOptions) { a.Alt, a.Text = "", "+5" })
	if r := bounds(t, tt, "+5"); r.W != 32 {
		t.Fatalf("literal Text was not the avatar's name with Alt empty: %+v", r)
	}
	clean(t, tt)
}

func TestAvatarGroupItemSlotIncludesOverflow(t *testing.T) {
	items := []nui.AvatarItem{{ID: "a", Avatar: nui.AvatarOptions{Alt: "A"}}, {ID: "b", Avatar: nui.AvatarOptions{Alt: "B"}}, {ID: "c", Avatar: nui.AvatarOptions{Alt: "C"}}}
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Row().Children(func() {
			nui.AvatarGroup(th, items, nui.AvatarGroupOptions{Max: nui.Set(2), Slots: nui.Slots{nui.Item: s.Of(s.Width(40), s.Height(40))}})
		})
	}, 240, 100)
	for _, label := range []string{"A", "B", "1 more person"} {
		if r := bounds(t, tt, label); r.W != 40 || r.H != 40 {
			t.Fatalf("the Item slot missed %s: %+v", label, r)
		}
	}
	clean(t, tt)
}

// Reordering the items moves the avatars, keeping them; right to left the
// first item still paints first, at the start.
func TestAvatarGroupReorderKeepsAvatars(t *testing.T) {
	items := ui.NewSignalFunc([]nui.AvatarItem{{ID: "a", Avatar: nui.AvatarOptions{Alt: "A"}}, {ID: "b", Avatar: nui.AvatarOptions{Alt: "B"}}}, nil)
	tt := tester(t, func() {
		ui.Row().Children(func() { nui.AvatarGroup(nui.App(nui.DefaultApp()), items, nui.AvatarGroupOptions{}) })
	}, 240, 100)
	if bounds(t, tt, "A").X >= bounds(t, tt, "B").X {
		t.Fatal("the first item is not at the start")
	}
	if n := made(tt, func() { items.Set([]nui.AvatarItem{items.Peek()[1], items.Peek()[0]}) }); n != 0 {
		t.Errorf("a reorder made %d nodes", n)
	}
	if bounds(t, tt, "B").X >= bounds(t, tt, "A").X {
		t.Fatal("the reorder did not move the avatars")
	}
	n := made(tt, func() {
		items.Set(append(slices.Clone(items.Peek()), nui.AvatarItem{ID: "c", Avatar: nui.AvatarOptions{Alt: "C"}}))
	})
	if n == 0 || n > 4 {
		t.Errorf("adding an avatar made %d nodes, want only its own", n)
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if bounds(t, tt, "B").X <= bounds(t, tt, "A").X {
		t.Fatal("right to left, the first item is not at the start")
	}
	clean(t, tt)
}

func TestAvatarGroupItemRingCanBeRemoved(t *testing.T) {
	zero := ui.NewSignal(false)
	parent := s.Hex("#ff00ff")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		ui.Column().Style(s.Padding(16), s.Background(parent), s.Align(s.Start)).Children(func() {
			nui.AvatarGroup(th, []nui.AvatarItem{{ID: "a", Avatar: nui.AvatarOptions{Alt: "A"}}}, func() nui.AvatarGroupOptions {
				o := nui.AvatarGroupOptions{}
				if zero.Get() {
					o.Slots = nui.Slots{nui.Item: s.Shadow(s.BoxShadow{})}
				}
				return o
			})
		})
	}, 100, 100)
	r := bounds(t, tt, "A")
	p := ui.Point{X: r.X - 1, Y: r.Y + r.H/2}
	if got := pixel(tt, p); !shows(got, nui.Light().Background) {
		t.Fatalf("no outer ring: %v", got)
	}
	zero.Set(true)
	tt.Frame()
	if got := pixel(tt, p); !shows(got, parent) {
		t.Fatalf("the Item slot's shadow did not remove the ring: %v", got)
	}
	clean(t, tt)
}

func TestAvatarGroupRequiresUniqueIDs(t *testing.T) {
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "unique") {
			t.Fatalf("duplicate IDs: %v", r)
		}
	}()
	tester(t, func() {
		nui.AvatarGroup(nui.App(nui.DefaultApp()), []nui.AvatarItem{{ID: "a"}, {ID: "a"}}, nui.AvatarGroupOptions{})
	}, 100, 100)
}

func TestChipCornersInsetAndDirection(t *testing.T) {
	primary := nui.Light().Primary
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, pos := range []nui.ChipPosition{nui.TopLeft, nui.TopRight, nui.BottomLeft, nui.BottomRight} {
			for _, inset := range []bool{false, true} {
				t.Run(fmt.Sprintf("%v/%v/%v", dir, pos, inset), func(t *testing.T) {
					tt := tester(t, func() {
						th := nui.App(nui.AppConfig{Mode: nui.LightMode})
						ui.Column().Style(s.Padding(32), s.Align(s.Start)).Children(func() {
							nui.Chip(th, nui.ChipOptions{Position: pos, Inset: inset}, func() {
								ui.Box().Style(s.Width(80), s.Height(40)).Role(ui.RoleGroup).Label("Host")
							})
						})
					}, 180, 120)
					tt.SetDirection(dir)
					tt.Frame()
					host, marker := bounds(t, tt, "Host"), colorBox(tt.Image(), primary, 40)
					x, y := host.X+host.W-4, host.Y-4
					if pos == nui.TopLeft || pos == nui.BottomLeft {
						x = host.X - 4
					}
					if pos == nui.BottomLeft || pos == nui.BottomRight {
						y = host.Y + host.H - 4
					}
					if inset {
						if pos == nui.TopLeft || pos == nui.BottomLeft {
							x += 4
						} else {
							x -= 4
						}
						if pos == nui.TopLeft || pos == nui.TopRight {
							y += 4
						} else {
							y -= 4
						}
					}
					if math.Abs(float64(marker.X-x)) > 1 || math.Abs(float64(marker.Y-y)) > 1 || marker.W < 6 || marker.W > 8 || marker.H < 6 || marker.H > 8 {
						t.Fatalf("marker %+v, want about (%g, %g, 8, 8)", marker, x, y)
					}
					clean(t, tt)
				})
			}
		}
	}
}

// The chip's width takes its text and the Indicator slot's font and
// padding.
func TestChipTextWidthIncludesIndicatorSlot(t *testing.T) {
	var want float32
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		attrs := s.Of(s.Font(nui.Light().MonoFont), s.FontSize(24), s.FontWeight(s.Bold))
		want = ui.Current().ShapeText("99+", attrs, 0).Width
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			nui.Chip(th, nui.ChipOptions{Text: "99+", Slots: nui.Slots{nui.Indicator: s.Of(attrs, s.PaddingX(4))}}, nil).
				Role(ui.RoleGroup).Label("Standalone")
		})
	}, 180, 100)
	if got := bounds(t, tt, "Standalone").W; math.Abs(float64(got-want-8)) > .5 {
		t.Fatalf("chip width %g, want the text's %g + padding 8", got, want)
	}
	clean(t, tt)
}

func TestChipLabelStaysCenteredAtEverySize(t *testing.T) {
	for _, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		for _, scale := range []float32{1, 1.5, 2} {
			t.Run(fmt.Sprintf("size-%d/scale-%g", size, scale), func(t *testing.T) {
				tt := tester(t, func() {
					th := nui.App(nui.DefaultApp()).Derive(func(tokens nui.Tokens) nui.Tokens {
						tokens.TextScale = scale
						return tokens
					})
					ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
						nui.Chip(th, nui.ChipOptions{Text: "3", Size: size}, nil).Role(ui.RoleGroup).Label("Marker")
					})
				}, 160, 100)
				marker, label := bounds(t, tt, "Marker"), bounds(t, tt, "3")
				if dy := (label.Y + label.H/2) - (marker.Y + marker.H/2); math.Abs(float64(dy)) > .5 {
					t.Fatalf("chip text is displaced vertically by %g DIP: marker=%+v label=%+v", dy, marker, label)
				}
				clean(t, tt)
			})
		}
	}
}

func TestChipHiddenKeepsHostFocusAndClick(t *testing.T) {
	hidden, calls := ui.NewSignal(false), 0
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			nui.Chip(th, func() nui.ChipOptions { return nui.ChipOptions{Text: "3", Hidden: hidden.Get()} }, func() {
				nui.Button(th, "Host", nui.ButtonOptions{}).OnClick(func() { calls++ })
			})
		})
	}, 180, 100)
	r := bounds(t, tt, "Host")
	tt.ClickAt(ui.Point{X: r.X + r.W - 1, Y: r.Y + 1})
	tt.Frame()
	if calls != 1 {
		t.Fatal("the chip took the host's click")
	}
	hidden.Set(true)
	tt.Frame()
	if !tt.Focused("Host") || bounds(t, tt, "Host") != r || tt.HasText("3") {
		t.Fatal("hiding the chip changed the host's layout or focus, or left the chip")
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatal("the host stopped answering the keyboard")
	}
	clean(t, tt)
}

func TestChipNeutralUsesInvertedBackground(t *testing.T) {
	tk := nui.Light()
	tk.InvertedBackground = s.Hex("#e879f9")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode, Light: tk})
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			nui.Chip(th, nui.ChipOptions{Color: nui.Neutral, Size: nui.XL}, nil).Role(ui.RoleGroup).Label("Chip")
		})
	}, 100, 50)
	r := bounds(t, tt, "Chip")
	if got := pixel(tt, ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}); !shows(got, tk.InvertedBackground) {
		t.Fatalf("neutral chip: %v, want the inverted background %v", got, tk.InvertedBackground)
	}
	clean(t, tt)
}

func TestKbdExplicitPlatformSymbols(t *testing.T) {
	for _, platform := range []string{"windows", "linux", "darwin"} {
		for key, want := range map[string]string{"command": "⌘", "win": "⊞", "COMMAND": "⌘", "WIN": "⊞", "F12": "F12", "Custom key": "Custom key"} {
			if got := nui.FormatKey(key, platform); got != want {
				t.Errorf("FormatKey(%q, %q)=%q, want %q", key, platform, got, want)
			}
		}
	}
}

func TestKbdCombinationAndNoninteractiveBehavior(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			nui.Button(th, "Before", nui.ButtonOptions{})
			nui.Kbd(th, []string{"command", "win", "Ctrl", "k", "custom", "tab", "pageup"}, nui.KbdOptions{Platform: "windows"})
			nui.Button(th, "After", nui.ButtonOptions{})
		})
	}, 400, 160)
	for _, text := range []string{"⌘", "⊞", "CTRL", "K", "CUSTOM", "⇥", "⇞"} {
		if !tt.HasText(text) {
			t.Errorf("key label %q missing: %v", text, tt.Texts())
		}
	}
	click(t, tt, "Before")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Kbd entered the tab order")
	}
	clean(t, tt)
}

// Kbd follows its keys, making only the key that changed, and its platform.
func TestKbdFollowsKeysAndPlatform(t *testing.T) {
	keys := ui.NewSignalFunc([]string{"cmdorctrl", "k"}, nil)
	platform := ui.NewSignal("darwin")
	tt := tester(t, func() {
		nui.Kbd(nui.App(nui.DefaultApp()), keys, func() nui.KbdOptions { return nui.KbdOptions{Platform: platform.Get()} })
	}, 300, 60)
	if !tt.HasText("⌘") || !tt.HasText("K") {
		t.Fatalf("darwin keys: %v", tt.Texts())
	}
	if n := made(tt, func() { platform.Set("linux") }); n != 0 {
		t.Errorf("a platform change made %d nodes", n)
	}
	if !tt.HasText("CTRL") {
		t.Fatalf("linux keys: %v", tt.Texts())
	}
	n := made(tt, func() { keys.Set([]string{"cmdorctrl", "p"}) })
	if n == 0 || n > 3 {
		t.Errorf("changing one key made %d nodes, want that key's", n)
	}
	if !tt.HasText("P") || tt.HasText("K") {
		t.Fatalf("keys did not follow: %v", tt.Texts())
	}
	clean(t, tt)
}

func TestUserEmptyNameDoesNotReserveSpace(t *testing.T) {
	for _, size := range []nui.Size{nui.XS, nui.MD} {
		tt := tester(t, func() {
			nui.User(nui.App(nui.DefaultApp()), nui.UserOptions{Description: "Description only", Size: size}).Role(ui.RoleGroup).Label("User root")
		}, 300, 80)
		root, description := bounds(t, tt, "User root"), bounds(t, tt, "Description only")
		if description.X != root.X || description.Y != root.Y || description.H != root.H {
			t.Fatalf("size %d: an empty name took room: root=%+v description=%+v", size, root, description)
		}
		clean(t, tt)
	}
}

// With reduced motion a keyboard-focused user scales its avatar at once,
// with no frames.
func TestUserReducedMotionKeepsFocusFeedback(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			nui.User(th, nui.UserOptions{Name: "Profile", Avatar: nui.AvatarOptions{Text: "AU", Alt: "User avatar"}, OnActivate: func() {}})
		})
	}, 260, 110, ui.TesterOptions{ReduceMotion: true})
	before := bounds(t, tt, "User avatar")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	after := bounds(t, tt, "User avatar")
	if !tt.Focused("Profile") || math.Abs(float64(after.W/before.W-1.15)) > .001 || tt.Animating() {
		t.Fatalf("reduced motion lost the focus feedback: before=%+v after=%+v animating=%t", before, after, tt.Animating())
	}
	tt.SetReduceMotion(false)
	tt.Frame()
	if resumed := bounds(t, tt, "User avatar"); math.Abs(float64(resumed.W-after.W)) > .01 {
		t.Fatalf("restoring motion changed the settled scale: %+v -> %+v", after, resumed)
	}
	clean(t, tt)
}

func TestUserInteractiveAvatarScalesOnHover(t *testing.T) {
	tt := tester(t, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			nui.User(nui.App(nui.DefaultApp()), nui.UserOptions{Name: "Profile", Avatar: nui.AvatarOptions{Text: "AU", Alt: "User avatar"}, OnActivate: func() {}}).Style(s.Width(200))
		})
	}, 260, 90)
	before, root := bounds(t, tt, "User avatar"), bounds(t, tt, "Profile")
	n := made(tt, func() {
		tt.MoveTo(ui.Point{X: root.X + root.W/2, Y: root.Y + root.H/2})
		tt.Advance(time.Second)
	})
	after := bounds(t, tt, "User avatar")
	if after.W <= before.W || after.H <= before.H {
		t.Fatalf("hover did not scale the avatar: %+v -> %+v", before, after)
	}
	if n != 0 {
		t.Errorf("hover made %d nodes", n)
	}
	clean(t, tt)
}

func TestUserChipFollowsAvatarAndSize(t *testing.T) {
	showAvatar := ui.NewSignal(true)
	text := ui.NewSignal("")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		nui.User(th, func() nui.UserOptions {
			o := nui.UserOptions{Name: "Member", Size: nui.XS, Chip: &nui.ChipOptions{Text: text.Get(), Size: nui.XL, Inset: false}}
			if showAvatar.Get() {
				o.Avatar = nui.AvatarOptions{Text: "AU", Alt: "Member avatar", Size: nui.XL}
			}
			return o
		})
	}, 240, 90)
	av := bounds(t, tt, "Member avatar")
	chip := colorBox(tt.Image(), nui.Light().Primary, 40)
	// Measure the dot before adding text, whose ink changes its colored pixels.
	// An XS chip is 6 DIPs tall; its round edge rows blend with the avatar.
	if av.W != 24 || chip.H < 5 || chip.H > 7 || chip.X < av.X || chip.Y < av.Y || chip.X+chip.W > av.X+av.W+.5 {
		t.Fatalf("the user's size or inset did not override the nested options: avatar=%+v chip=%+v", av, chip)
	}
	text.Set("9")
	tt.Frame()
	if !tt.HasText("9") {
		t.Fatal("the avatar chip did not update its text")
	}
	showAvatar.Set(false)
	tt.Frame()
	if tt.HasText("9") {
		t.Fatal("a chip shows without an avatar")
	}
	clean(t, tt)
}

func TestUserBodyKeepsFocusWhenAvatarAndOrientationChange(t *testing.T) {
	draft := ui.NewSignal("Original")
	showAvatar, vertical := ui.NewSignal(false), ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.User(th, func() nui.UserOptions {
			o := nui.UserOptions{Body: func() { ui.TextInput(draft).Label("User draft").Style(s.Width(180)) }}
			if showAvatar.Get() {
				o.Avatar = nui.AvatarOptions{Text: "AU"}
				o.Chip = &nui.ChipOptions{}
			}
			if vertical.Get() {
				o.Orientation = nui.Vertical
			}
			return o
		}).Style(s.Width(240))
	}, 300, 180)
	click(t, tt, "User draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	showAvatar.Set(true)
	vertical.Set(true)
	tt.Frame()
	if !tt.Focused("User draft") {
		t.Fatal("an avatar or orientation change lost the body's focus")
	}
	tt.Type("Replacement")
	if draft.Peek() != "Replacement" {
		t.Fatalf("an avatar or orientation change lost the body's selection: %q", draft.Peek())
	}
	clean(t, tt)
}

func TestUserActivationAndDisabled(t *testing.T) {
	calls := 0
	disabled, parentDisabled := ui.NewSignal(false), ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Disabled(parentDisabled).Children(func() {
			nui.User(th, func() nui.UserOptions {
				return nui.UserOptions{Name: "Profile", Avatar: nui.AvatarOptions{Text: "AU"}, Chip: &nui.ChipOptions{Text: "9"}, Disabled: disabled.Get(), OnActivate: func() { calls++ }}
			})
		})
	}, 260, 100)
	// The chip takes no input: a press on it activates the user.
	r, _ := tt.Find("9")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if calls != 3 {
		t.Fatalf("activations: %d", calls)
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "Profile")
	tt.Key(0, ui.KeyEnter)
	if calls != 3 {
		t.Fatal("a disabled user activated")
	}
	disabled.Set(false)
	parentDisabled.Set(true)
	tt.Frame()
	click(t, tt, "Profile")
	if calls != 3 {
		t.Fatal("a user under a disabled parent activated")
	}
	clean(t, tt)
}

func TestUserLongNamesStayWithinWidth(t *testing.T) {
	name := strings.Repeat("用户姓名", 20)
	for _, size := range []nui.Size{nui.XS, nui.MD} {
		tt := tester(t, func() {
			nui.User(nui.App(nui.DefaultApp()), nui.UserOptions{Name: name, Description: "Maintainer", Avatar: nui.AvatarOptions{Text: "AU"}, Size: size}).
				Style(s.Width(180)).Role(ui.RoleGroup).Label("User root")
		}, 240, 100)
		root := bounds(t, tt, "User root")
		for _, label := range []string{name, "Maintainer"} {
			if r := bounds(t, tt, label); r.X+r.W > root.X+root.W+.1 {
				t.Fatalf("size %d: text escaped the user: %+v > %+v", size, r, root)
			}
		}
		clean(t, tt)
	}
}

func TestUserWithoutAvatarShowsNone(t *testing.T) {
	avatar := ui.NewSignalFunc(nui.AvatarOptions{}, nil)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Padding(10)).Children(func() {
			nui.User(th, func() nui.UserOptions {
				return nui.UserOptions{Name: "Lin Chen", Description: "Admin", Avatar: avatar.Get()}
			})
		})
	}, 300, 100)
	plain := bounds(t, tt, "Admin").X
	avatar.Set(nui.AvatarOptions{Text: "LC"})
	tt.Frame()
	if with := bounds(t, tt, "Admin").X; plain != 10 || with <= plain {
		t.Fatalf("the description at %v without an avatar and %v with one", plain, with)
	}
	clean(t, tt)
}

// The keyboard reaches a chip's host and an interactive User, in order.
func TestChipHostAndUserFromTheKeyboard(t *testing.T) {
	calls := 0
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Padding(16), s.Gap(16), s.Align(s.Start)).Children(func() {
			nui.Chip(th, nui.ChipOptions{Text: "3"}, func() { nui.Button(th, "Inbox", nui.ButtonOptions{}).OnClick(func() { calls++ }) })
			nui.User(th, nui.UserOptions{Name: "Member", OnActivate: func() { calls++ }})
		})
	}, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatalf("keyboard activations: %d", calls)
	}
	r := bounds(t, tt, "Inbox")
	tt.ClickAt(ui.Point{X: r.X + r.W - 2, Y: r.Y + 2})
	tt.Frame()
	if calls != 3 {
		t.Fatal("the chip took the host's click")
	}
	clean(t, tt)
}

// The avatar of an interactive User scales on hover through paint alone:
// over the transition at Full, at once at Reduced, at Off and with no
// duration. Turning animations off mid-way lands it on its target.
func TestUserScaleFollowsMotion(t *testing.T) {
	red := s.RGB(220, 0, 0)
	for _, level := range []string{"full", "reduced", "off"} {
		for _, d := range []time.Duration{150 * time.Millisecond, 0, -time.Millisecond} {
			t.Run(fmt.Sprintf("%s/%s", level, d), func(t *testing.T) {
				off := ui.NewSignal(level == "off")
				activations := 0
				tt := tester(t, func() {
					theme := nui.App(func() nui.AppConfig {
						a := nui.DefaultApp()
						a.Light.Motion.Transition, a.Dark.Motion.Transition = d, d
						a.DisableAnimations = off.Get()
						return a
					})
					ui.Column().Style(s.Padding(30), s.Align(s.Start)).Children(func() {
						nui.User(theme, nui.UserOptions{Name: "Profile", OnActivate: func() { activations++ },
							Avatar: nui.AvatarOptions{Alt: "Avatar", Icon: lucide.User(), Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Background(red)}}}}).
							Style(s.Width(220))
					})
				}, 350, 180)
				if level == "reduced" {
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				}
				tt.Advance(time.Second)
				reds := func() int {
					return countWhere(tt.Image(), ui.Rect{W: 350, H: 180}, func(c color.RGBA) bool { return near(c, rgba(red), 8) })
				}
				before := reds()
				r := bounds(t, tt, "Profile")
				in, out := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, ui.Point{X: 345, Y: 175}
				n := made(tt, func() { tt.MoveTo(in) })
				first := reds()
				tt.Advance(75 * time.Millisecond)
				mid := reds()
				tt.Advance(time.Second)
				final := reds()
				if n != 0 {
					t.Errorf("hover made %d nodes", n)
				}
				if final <= before {
					t.Fatalf("hover did not scale the avatar: %d -> %d red pixels", before, final)
				}
				if level == "full" && d > 0 {
					// Ease-out is near its end at 75 ms, where edge pixels can count a
					// few over the final; what matters is that it moved after the
					// first frame.
					if first >= mid || first >= final {
						t.Fatalf("the scale did not move through paint: first %d, mid %d, final %d", first, mid, final)
					}
				} else if first != final {
					t.Fatalf("the scale did not show at once: first %d, final %d", first, final)
				}
				tt.MoveTo(out)
				tt.Advance(time.Second)
				if got := reds(); got != before {
					t.Fatalf("leaving kept a scale: %d, want %d", got, before)
				}
				tt.MoveTo(in)
				tt.Advance(40 * time.Millisecond)
				off.Set(true)
				tt.Frame()
				if got := reds(); got != final || tt.Animating() {
					t.Fatalf("turning animations off mid-way: %d red pixels, want %d; animating %t", got, final, tt.Animating())
				}
				tt.MoveTo(out)
				tt.Frame()
				if got := reds(); got != before {
					t.Fatalf("leaving with animations off: %d, want %d", got, before)
				}
				click(t, tt, "Profile")
				if activations != 1 {
					t.Fatalf("activations: %d", activations)
				}
				clean(t, tt)
			})
		}
	}
}

// A User whose hover changes only its text colours shows it at once.
func TestUserTextHoverShowsAtOnce(t *testing.T) {
	for _, level := range []string{"full", "reduced", "off"} {
		t.Run(level, func(t *testing.T) {
			tt := tester(t, func() {
				a := nui.DefaultApp()
				a.DisableAnimations = level == "off"
				theme := nui.App(a)
				ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
					nui.User(theme, nui.UserOptions{Name: "Ada Lovelace", Description: "Analyst", OnActivate: func() {}})
				})
			}, 300, 100)
			if level == "reduced" {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			}
			tt.Advance(time.Second)
			r := bounds(t, tt, "Ada Lovelace")
			snapshot := func() []byte { return slices.Clone(tt.Image().Pix) }
			before := snapshot()
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Frame()
			first := snapshot()
			tt.Advance(time.Second)
			if slices.Equal(before, first) {
				t.Fatal("hovering did not change the user")
			}
			if !slices.Equal(first, snapshot()) {
				t.Fatal("the user's hover colours went on changing after their first frame")
			}
			clean(t, tt)
		})
	}
}

func TestIdentityEdgeCases(t *testing.T) {
	for in, want := range map[string]string{"": "?", "  Ada Lovelace ": "AL", "林晓": "林晓", "éva smith": "ÉS", "😀": "😀"} {
		if got := nui.Initials(in); got != want {
			t.Errorf("Initials(%q)=%q, want %q", in, got, want)
		}
	}
	if nui.FormatKey("CmdOrCtrl", "darwin") != "⌘" || nui.FormatKey("CmdOrCtrl", "windows") != "Ctrl" {
		t.Error("platform keys")
	}
	bitmap, err := ui.DecodeBitmap([]byte("invalid"))
	if err == nil {
		t.Fatal("an invalid image decoded")
	}
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			// An image that failed to decode is nil: the avatar falls back.
			nui.Avatar(theme, nui.AvatarOptions{Image: bitmap, Alt: "Fallback Name"})
			nui.AvatarGroup(theme, []nui.AvatarItem{{ID: "a", Avatar: nui.AvatarOptions{Text: "A"}}, {ID: "b", Avatar: nui.AvatarOptions{Text: "B"}}, {ID: "c", Avatar: nui.AvatarOptions{Text: "C"}}},
				nui.AvatarGroupOptions{Max: nui.Set(2)}).Role(ui.RoleGroup).Label("Group")
		})
	}, 300, 200)
	if !tt.HasText("FN") {
		t.Errorf("no initials for a failed image: %v", tt.Texts())
	}
	bounds(t, tt, "1 more person")
	// 3 × 32 − 2 × 6: Nuxt's MD overlap is 6 DIPs.
	if w := bounds(t, tt, "Group").W; w != 84 {
		t.Fatalf("avatar group width %g, want 84", w)
	}
	clean(t, tt)
}

// XS and SM badges and keys are Nuxt's rounded-sm, 4 DIPs.
func TestBadgeAndKbdSmallRadius(t *testing.T) {
	same := func(t *testing.T, name string, build func(theme nui.Theme, explicit bool)) {
		t.Helper()
		render := func(explicit bool) []byte {
			tt := tester(t, func() {
				theme := nui.App(nui.AppConfig{Mode: nui.LightMode})
				ui.Column().Style(s.Padding(10), s.Align(s.Start)).Children(func() { build(theme, explicit) })
			}, 200, 80)
			defer clean(t, tt)
			return slices.Clone(tt.Image().Pix)
		}
		if !slices.Equal(render(false), render(true)) {
			t.Errorf("%s's default radius is not 4", name)
		}
	}
	for _, size := range []nui.Size{nui.XS, nui.SM} {
		same(t, "Badge", func(theme nui.Theme, explicit bool) {
			o := nui.BadgeOptions{Size: size}
			if explicit {
				o.Slots = nui.Slots{nui.Root: s.Radius(4)}
			}
			nui.Badge(theme, "New", o)
		})
	}
	same(t, "Kbd", func(theme nui.Theme, explicit bool) {
		o := nui.KbdOptions{}
		if explicit {
			o.Slots = nui.Slots{nui.Label: s.Radius(4)}
		}
		nui.Kbd(theme, []string{"K"}, o)
	})
}
