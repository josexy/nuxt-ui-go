package nui_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestButtonLoadingPartsAndSquareOverrides(t *testing.T) {
	for _, trailing := range []bool{false, true} {
		var hasLeading, hasTrailing bool
		clicks := 0
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			ui.Column(c).AlignItems(ui.Start).Children(func() {
				nui.Button(c, th, "Saving", nui.ButtonOptions{Loading: true, LoadingTrailing: trailing, LoadingIcon: lucide.RefreshCw(), Animate: nui.Set(false), Style: func(root, text, before, after ui.Element) {
					text.Label("Loading label")
					hasLeading = before.Valid()
					hasTrailing = after.Valid()
				}}).OnClick(func() { clicks++ })
				nui.Button(c, th, "", nui.ButtonOptions{AccessibleLabel: "Icon", Leading: lucide.Check()})
				nui.Button(c, th, "", nui.ButtonOptions{AccessibleLabel: "Wide icon", Leading: lucide.Check(), Square: true, UI: nui.Styles{nui.Root: {PaddingX: nui.Set(float32(20))}}})
			})
		}, 400, 160)
		if r := bounds(t, tt, "Icon"); r.W != r.H {
			t.Fatalf("icon-only button is not square: %v", r)
		}
		if r := bounds(t, tt, "Wide icon"); r.W != 60 {
			t.Fatalf("square overrode instance padding: %v", r)
		}
		click(t, tt, "Saving")
		if clicks != 0 || bounds(t, tt, "Loading label").W == 0 {
			t.Fatal("loading lost label or accepted activation")
		}
		if trailing && (!hasTrailing || hasLeading) || !trailing && !hasLeading {
			t.Fatal("loading icon on wrong side")
		}
	}
}

func TestSeparatorContentAndPosition(t *testing.T) {
	for _, position := range []nui.SeparatorPosition{nui.SeparatorStart, nui.SeparatorCenter, nui.SeparatorEnd} {
		lines := 0
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			lines = 0
			nui.Separator(c, th, nui.SeparatorOptions{Label: "Section", Icon: lucide.Check(), Size: nui.LG, Type: nui.SeparatorDashed, Position: position, Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Indicator {
					lines++
					e.Label(fmt.Sprintf("Line %d", lines))
				}
			}}).Width(300)
		}, 400, 100)
		label, line := bounds(t, tt, "Section"), bounds(t, tt, "Line 1")
		want := 1
		if position == nui.SeparatorCenter {
			want = 2
		}
		if lines != want || line.H != 4 {
			t.Fatalf("separator position=%v lines=%d height=%g", position, lines, line.H)
		}
		if position == nui.SeparatorStart && label.X >= line.X || position != nui.SeparatorStart && label.X <= line.X {
			t.Fatal("content on wrong side")
		}
		_ = tt.Image()
	}
}

func TestProgressDirectionAndSegmentClamping(t *testing.T) {
	vertical, inverted := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		bar := nui.Progress(c, th, 25, nui.ProgressOptions{Label: "Progress", Vertical: vertical, Inverted: inverted})
		if !vertical {
			bar.Width(200)
		}
	}, 300, 200)
	barLabel := "Progress"
	sample := func(x, y int) [4]uint32 {
		r := bounds(t, tt, barLabel)
		a, b, c, d := tt.Image().At(int(r.X)+x, int(r.Y)+y).RGBA()
		return [4]uint32{a, b, c, d}
	}
	fill, empty := sample(20, 4), sample(180, 4)
	if fill == empty {
		t.Fatal("progress has no distinct fill")
	}
	inverted = true
	tt.Frame()
	if sample(20, 4) != empty || sample(180, 4) != fill {
		t.Fatal("horizontal inverted fill")
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if sample(20, 4) != fill || sample(180, 4) != empty {
		t.Fatal("RTL inverted fill")
	}
	vertical, inverted = true, false
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()
	if sample(4, 20) != fill || sample(4, 140) != empty {
		t.Fatal("vertical progress must fill from top")
	}
	inverted = true
	tt.Frame()
	if sample(4, 20) != empty || sample(4, 140) != fill {
		t.Fatal("vertical inverted progress must fill from bottom")
	}
	barLabel = "Segments"
	tt = ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.ProgressGroup(c, th, []nui.ProgressSegment{{ID: "a", Label: "First", Value: 300, Color: nui.Primary}, {ID: "b", Label: "Second", Value: 100, Color: nui.Secondary}}, nui.ProgressGroupOptions{Label: "Segments", Max: nui.Set(200.0)}).Width(200)
	}, 300, 200)
	if !tt.HasText("100%") || !tt.HasText("50%") {
		t.Fatal("legend is not clamped percentages")
	}
	first, second := sample(20, 4), sample(180, 4)
	if sample(0, 0) == first {
		t.Fatal("segment paint escaped the rounded track clip")
	}
	if first == second || sample(150, 4) != second {
		t.Fatal("segments were not clamped individually before shrinking")
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if sample(20, 4) != second || sample(180, 4) != first {
		t.Fatal("RTL segments not mirrored")
	}
}

func TestAvatarLiteralAltAndGroupInheritance(t *testing.T) {
	limit := nui.Optional[int]{}
	items := make([]nui.AvatarItem, 7)
	for i := range items {
		items[i] = nui.AvatarItem{ID: fmt.Sprint(i), Avatar: nui.AvatarOptions{Alt: fmt.Sprintf("Person %d", i)}}
	}
	items[0].Avatar.Size = nui.XL
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).AlignItems(ui.Start).Children(func() {
			nui.Avatar(c, th, nui.AvatarOptions{Text: "+12", Alt: "Overflow"})
			nui.Avatar(c, th, nui.AvatarOptions{Alt: "Ada Byron Lovelace"})
			nui.AvatarGroup(c, th, items, nui.AvatarGroupOptions{Max: limit, Size: nui.SM, Color: nui.Secondary})
		})
	}, 500, 200)
	bounds(t, tt, "+12")
	bounds(t, tt, "AB")
	bounds(t, tt, "Person 6")
	if bounds(t, tt, "Person 0").W != 40 || bounds(t, tt, "Person 1").W != 28 {
		t.Fatal("group size must be a fallback, not override explicit child size")
	}
	if a, b := bounds(t, tt, "Person 0"), bounds(t, tt, "Person 1"); b.X-a.X != a.W-6 {
		t.Fatalf("group order or SM overlap: %v / %v", a, b)
	}
	for _, n := range []int{0, -1, 3} {
		limit = nui.Set(n)
		tt.Frame()
		_, visible := tt.Find("Person 6")
		if visible != (n <= 0) {
			t.Fatalf("max=%d last avatar visible=%v", n, visible)
		}
	}
	bounds(t, tt, "+4")
}

func TestButtonActionsStatesAndParts(t *testing.T) {
	var clicks, blocked int
	tt := ui.NewTester(func(c *ui.Context) {
		s := nui.Window(c, nui.Light())
		ui.Column(c).Padding(12).Gap(12).Children(func() {
			nui.Button(c.Key("save"), s, "Save", nui.ButtonOptions{Leading: lucide.Check(), Style: func(root, label, leading, trailing ui.Element) { label.FontWeight(700) }}).Width(170).OnClick(func() { clicks++ })
			nui.Button(c.Key("disabled"), s, "Disabled", nui.ButtonOptions{Disabled: true}).OnClick(func() { blocked++ })
			nui.Button(c.Key("loading"), s, "Loading", nui.ButtonOptions{Loading: true, Animate: nui.Set(false)}).OnClick(func() { blocked++ })
		})
	}, 400, 240)
	click(t, tt, "Save")
	tt.Frame()
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("one click delivered %d actions", clicks)
	}
	click(t, tt, "Disabled")
	click(t, tt, "Loading")
	if blocked != 0 {
		t.Fatalf("blocked buttons activated %d times", blocked)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if clicks != 2 {
		t.Fatalf("keyboard activation: clicks=%d", clicks)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("static loading indicator should settle")
	}
}

func TestThemeScopesRestoreAndWindowsStayIndependent(t *testing.T) {
	light, dark := nui.Light(), nui.Dark()
	var inside, after ui.Color
	newView := func(theme nui.Theme) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			nui.Window(c, theme)
			ui.Column(c).Padding(10).Gap(12).Children(func() {
				nui.Themed(c, dark, func(inner nui.Theme) {
					inside = c.Theme().Background
					nui.Button(c, inner, "Local", nui.ButtonOptions{})
				}).Padding(12)
				after = c.Theme().Background
				ui.Text(c, "Window")
			})
		}, 340, 200)
	}
	first := newView(light)
	if inside != dark.Background || after != light.Background {
		t.Fatal("subtree theme leaked")
	}
	second := newView(dark)
	first.Frame()
	if after != light.Background {
		t.Fatal("another window replaced the first theme")
	}
	if first.Image().RGBAAt(0, 0) == second.Image().RGBAAt(0, 0) {
		t.Fatal("independent windows have same background")
	}
}

func TestAvatarImageFillsStyledRootAndExposesPart(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 20, 30))
	draw.Draw(pixels, pixels.Bounds(), image.NewUniform(color.RGBA{R: 210, G: 40, B: 50, A: 255}), image.Point{}, draw.Src)
	bitmap := ui.NewBitmap(pixels)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Avatar(c, th, nui.AvatarOptions{Image: bitmap, Alt: "Photo", Style: func(slot nui.Slot, e ui.Element) {
			switch slot {
			case nui.Root:
				e.Size(48, 48)
			case nui.Body:
				e.Label("Avatar image")
			}
		}})
	}, 100, 100)
	root, img := bounds(t, tt, "Photo"), bounds(t, tt, "Avatar image")
	if img != root {
		t.Fatalf("image did not fill customized root: image=%+v root=%+v", img, root)
	}
}

func TestAvatarFallbackPriorityAndNames(t *testing.T) {
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 20, 30)))
	opts := nui.AvatarOptions{Image: bitmap, Icon: lucide.User(), Text: "+12", Alt: "Ada Lovelace"}
	parts := map[nui.Slot]bool{}
	opts.Style = func(slot nui.Slot, _ ui.Element) { parts[slot] = true }
	tt := ui.NewTester(func(c *ui.Context) {
		clear(parts)
		nui.Avatar(c, nui.App(c, nui.AppConfig{}), opts)
	}, 100, 100)
	check := func(part nui.Slot, text string) {
		t.Helper()
		if !parts[part] || len(parts) != 2 || (text != "" && !tt.HasText(text)) {
			t.Fatalf("fallback priority: parts=%v, text=%q", parts, text)
		}
		bounds(t, tt, opts.Alt)
	}
	check(nui.Body, "")
	opts.Image = nil
	tt.Frame()
	check(nui.Leading, "")
	opts.Icon = nil
	tt.Frame()
	check(nui.Label, "+12")
	opts.Text = ""
	tt.Frame()
	check(nui.Label, "AL")
	opts.Alt = "林晓"
	tt.Frame()
	check(nui.Label, "林")
	opts.Alt, opts.Text = "", "+5"
	tt.Frame()
	bounds(t, tt, "+5")
	if bounds(t, tt, "+5").W != 32 {
		t.Fatal("literal Text was not used as the image name when Alt was empty")
	}
}

func TestAvatarGroupItemStylesIncludeOverflow(t *testing.T) {
	seen := 0
	items := []nui.AvatarItem{{ID: "a", Avatar: nui.AvatarOptions{Alt: "A"}}, {ID: "b", Avatar: nui.AvatarOptions{Alt: "B"}}, {ID: "c", Avatar: nui.AvatarOptions{Alt: "C"}}}
	tt := ui.NewTester(func(c *ui.Context) {
		seen = 0
		th := nui.App(c, nui.AppConfig{})
		nui.AvatarGroup(c, th, items, nui.AvatarGroupOptions{Max: nui.Set(2), Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Item {
				seen++
				e.Size(40, 40)
			}
		}})
	}, 240, 100)
	if seen != 3 {
		t.Fatalf("Item style called %d times, want 2 visible + overflow", seen)
	}
	for _, label := range []string{"A", "B", "1 more person"} {
		if r := bounds(t, tt, label); r.W != 40 || r.H != 40 {
			t.Fatalf("item %s style ignored: %+v", label, r)
		}
	}
}

func TestAvatarGroupReorderPreservesIdentity(t *testing.T) {
	items := []nui.AvatarItem{{ID: "a", Avatar: nui.AvatarOptions{Alt: "A"}}, {ID: "b", Avatar: nui.AvatarOptions{Alt: "B"}}}
	for i := range items {
		items[i].Avatar.Style = func(slot nui.Slot, e ui.Element) {
			if slot == nui.Root {
				e.Focusable()
			}
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		nui.AvatarGroup(c.Key("group"), nui.App(c, nui.AppConfig{}), items, nui.AvatarGroupOptions{})
	}, 240, 100)
	click(t, tt, "B")
	slices.Reverse(items)
	tt.Frame()
	if !tt.Focused("B") || bounds(t, tt, "B").X >= bounds(t, tt, "A").X {
		t.Fatal("reordering avatars changed focused identity or caller order")
	}
	tt.SetDirection(ui.RightToLeft)
	if !tt.Focused("B") || bounds(t, tt, "B").X <= bounds(t, tt, "A").X {
		t.Fatal("RTL changed focused identity or caller order")
	}
}

func TestAvatarGroupExplicitZeroRing(t *testing.T) {
	zero := false
	parent := ui.Hex("#ff00ff")
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(16).Background(parent).Children(func() {
			opts := nui.AvatarGroupOptions{}
			if zero {
				opts.UI = nui.Styles{nui.Item: {BorderWidth: nui.Set(float32(0))}}
			}
			nui.AvatarGroup(c, th, []nui.AvatarItem{{ID: "a", Avatar: nui.AvatarOptions{Alt: "A"}}}, opts)
		})
	}, 100, 100)
	r := bounds(t, tt, "A")
	x, y := int(r.X)-1, int(r.Y+r.H/2)
	if tt.Image().RGBAAt(x, y) != rgba(nui.Light().Background) {
		t.Fatal("default outer ring was not drawn")
	}
	zero = true
	tt.Frame()
	if tt.Image().RGBAAt(x, y) != rgba(parent) {
		t.Fatal("Item.BorderWidth=0 did not remove outer ring")
	}
}

func TestBadgeIconOnlyUsesAutomaticSquarePadding(t *testing.T) {
	for _, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			ui.Row(c).Children(func() { nui.Badge(c, th, "", nui.BadgeOptions{Size: size, Leading: lucide.Check()}).Label("Badge") })
		}, 200, 100)
		r := bounds(t, tt, "Badge")
		if r.W != r.H {
			t.Fatalf("size %v icon-only badge=%+v", size, r)
		}
	}
}

func TestBadgeAvatarDimensionsAndPriority(t *testing.T) {
	for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		avatar := nui.AvatarOptions{Alt: "Ada Lovelace"}
		opts := nui.BadgeOptions{Size: size, Avatar: &avatar}
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			ui.Row(c).Children(func() { nui.Badge(c.Key("badge"), th, "Online", opts).Label("Badge") })
		}, 260, 100)
		want := []float32{16, 16, 16, 20, 20}[i]
		if r := bounds(t, tt, "Ada Lovelace"); r.W != want || r.H != want {
			t.Fatalf("size=%v avatar=%+v, want %g", size, r, want)
		}
		opts.Leading = lucide.Check()
		tt.Frame()
		if tt.HasText("Ada Lovelace") {
			t.Fatal("leading icon did not replace badge avatar")
		}
		opts.Leading = nil
		avatar.Size = nui.LG
		tt.Frame()
		if r := bounds(t, tt, "Ada Lovelace"); r.W != 36 || r.H != 36 {
			t.Fatal("explicit avatar size ignored")
		}
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Badge") {
			t.Fatal("display badge became keyboard-interactive")
		}
	}
}

func TestBadgeSquareKeepsInstancePadding(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Row(c).Children(func() {
			nui.Badge(c, th, "", nui.BadgeOptions{Leading: lucide.Check(), UI: nui.Styles{nui.Root: {PaddingX: nui.Set(float32(20))}}}).Label("Badge")
		})
	}, 200, 100)
	if r := bounds(t, tt, "Badge"); r.W != 56 {
		t.Fatalf("automatic square overrode explicit padding: %+v", r)
	}
}

func TestChipCornersInsetAndDirection(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, pos := range []nui.ChipPosition{nui.TopLeft, nui.TopRight, nui.BottomLeft, nui.BottomRight} {
			for _, inset := range []bool{false, true} {
				t.Run(fmt.Sprintf("%v/%v/%v", dir, pos, inset), func(t *testing.T) {
					tt := ui.NewTester(func(c *ui.Context) {
						th := nui.App(c, nui.AppConfig{})
						ui.Column(c).Padding(32).AlignItems(ui.Start).Children(func() {
							nui.Chip(c, th, nui.ChipOptions{Position: pos, Inset: inset, Style: func(slot nui.Slot, e ui.Element) {
								if slot == nui.Indicator {
									e.Label("Marker")
								}
							}}, func() { ui.Box(c).Size(80, 40).Label("Host") })
						})
					}, 180, 120)
					tt.SetDirection(dir)
					host, marker := bounds(t, tt, "Host"), bounds(t, tt, "Marker")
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
					if marker.X != x || marker.Y != y || marker.W != 8 || marker.H != 8 {
						t.Fatalf("position mismatch: marker=%+v want=(%g,%g,8,8)", marker, x, y)
					}
				})
			}
		}
	}
}

func TestChipTextWidthIncludesIndicatorStyles(t *testing.T) {
	var want float32
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		want, _ = c.MeasureText(1000, ui.Span{Text: "99+", Font: th.MonoFont, Size: 24, Weight: 700})
		nui.Chip(c, th, nui.ChipOptions{Text: "99+", UI: nui.Styles{nui.Indicator: {Font: nui.Set(th.MonoFont), FontSize: nui.Set(float32(24)), Weight: nui.Set(700), PaddingX: nui.Set(float32(4))}}}, nil).AlignSelf(ui.Start).Label("Standalone")
	}, 180, 100)
	if got := bounds(t, tt, "Standalone").W; math.Abs(float64(got-want-8)) > .1 {
		t.Fatalf("styled text width=%g, want glyphs %g + padding 8", got, want)
	}
}

func TestChipHiddenKeepsHostFocusAndClick(t *testing.T) {
	hidden, calls := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(16).AlignItems(ui.Start).Children(func() {
			nui.Chip(c.Key("chip"), th, nui.ChipOptions{Text: "3", Hidden: hidden}, func() {
				nui.Button(c.Key("host"), th, "Host", nui.ButtonOptions{}).OnClick(func() { calls++ })
			})
		})
	}, 180, 100)
	r := bounds(t, tt, "Host")
	tt.ClickAt(r.X+r.W-1, r.Y+1)
	if calls != 1 {
		t.Fatal("chip intercepted host activation")
	}
	hidden = true
	tt.Frame()
	if !tt.Focused("Host") || bounds(t, tt, "Host") != r || tt.HasText("3") {
		t.Fatal("hiding chip altered host layout, focus or indicator visibility")
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatal("host did not remain keyboard operable")
	}
}

func TestChipNeutralUsesInvertedBackgroundToken(t *testing.T) {
	th := nui.Light()
	th.InvertedBackground = ui.Hex("#e879f9")
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode, Light: th})
		nui.Chip(c, th, nui.ChipOptions{Color: nui.Neutral}, nil).AlignSelf(ui.Start).Label("Chip")
	}, 100, 50)
	r := bounds(t, tt, "Chip")
	if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)); got != rgba(th.InvertedBackground) {
		t.Fatalf("neutral background=%v, want customized inverted token %v", got, rgba(th.InvertedBackground))
	}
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
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Gap(8).Children(func() {
			nui.Button(c.Key("before"), th, "Before", nui.ButtonOptions{})
			nui.Kbd(c.Key("keys"), th, []string{"command", "win", "Ctrl", "k", "custom"}, nui.KbdOptions{Platform: "windows"})
			nui.Button(c.Key("after"), th, "After", nui.ButtonOptions{})
		})
	}, 400, 160)
	for _, text := range []string{"⌘", "⊞", "CTRL", "K", "CUSTOM"} {
		if !tt.HasText(text) {
			t.Errorf("key label %q missing", text)
		}
	}
	click(t, tt, "Before")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Kbd entered the tab order")
	}
}

func TestNeutralSolidUsesInvertedBackground(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		th := nui.Light()
		th.InvertedBackground = ui.Hex("#7e22ce")
		th.HighContrast = highContrast
		th.Motion.Reduce = true
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{Mode: nui.LightMode, Light: th})
			ui.Column(c).Padding(16).Gap(16).Children(func() {
				nui.Button(c, th, "Button", nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Solid})
				nui.Badge(c, th, "Badge", nui.BadgeOptions{Color: nui.Neutral, Variant: nui.Solid}).Label("Badge")
				nui.Alert(c, th, nui.AlertOptions{Title: "Alert", Color: nui.Neutral, Variant: nui.Solid})
				nui.Kbd(c, th, []string{"K"}, nui.KbdOptions{Color: nui.Neutral, Variant: nui.Solid}).Label("Kbd")
			})
		}, 300, 260)
		for _, label := range []string{"Button", "Badge", "Alert", "Kbd"} {
			r := bounds(t, tt, label)
			if got := tt.Image().RGBAAt(int(r.X+2), int(r.Y+r.H/2)); got != rgba(th.InvertedBackground) {
				t.Errorf("highContrast=%v %s background=%v, want %v", highContrast, label, got, rgba(th.InvertedBackground))
			}
		}
		r := bounds(t, tt, "Button")
		tt.Move(r.X+2, r.Y+r.H/2)
		tt.Advance(time.Second)
		got := tt.Image().RGBAAt(int(r.X+2), int(r.Y+r.H/2))
		if highContrast {
			if got != rgba(th.InvertedBackground) {
				t.Fatal("high-contrast hover lost the opaque inverted background")
			}
		} else if got.R < 125 || got.R > 141 || got.G < 34 || got.G > 58 || got.B < 206 || got.B > 213 {
			t.Fatalf("hover did not use inverted background at 90%% opacity: %v", got)
		}
	}
}

func TestUserEmptyNameDoesNotReserveSpace(t *testing.T) {
	for _, size := range []nui.Size{nui.XS, nui.MD} {
		tt := ui.NewTester(func(c *ui.Context) {
			nui.User(c, nui.App(c, nui.AppConfig{}), nui.UserOptions{Description: "Description only", Size: size}).Label("User root")
		}, 300, 80)
		root, description := bounds(t, tt, "User root"), bounds(t, tt, "Description only")
		if description.X != root.X || description.Y != root.Y || description.H != root.H {
			t.Fatalf("size %d: empty name reserved layout space: root=%+v description=%+v", size, root, description)
		}
	}
}

func TestUserReducedMotionKeepsFocusFeedback(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(16).Children(func() {
			nui.User(c, th, nui.UserOptions{Name: "Profile", Avatar: nui.AvatarOptions{Text: "AU", Alt: "User avatar"}, OnActivate: func() {}})
		})
	}, 260, 110)
	before := bounds(t, tt, "User avatar")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Key(0, ui.KeyTab)
	after := bounds(t, tt, "User avatar")
	if !tt.Focused("Profile") || math.Abs(float64(after.W/before.W-1.15)) > .001 || tt.FramePending() {
		t.Fatalf("reduced motion lost immediate focus feedback: before=%+v after=%+v pending=%t", before, after, tt.FramePending())
	}
	tt.SetPreferences(ui.Preferences{})
	if resumed := bounds(t, tt, "User avatar"); math.Abs(float64(resumed.W-after.W)) > .01 {
		t.Fatalf("restoring motion changed the settled scale: %+v -> %+v", after, resumed)
	}
}

func TestUserChipFollowsAvatarAndSize(t *testing.T) {
	showAvatar := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		opts := nui.UserOptions{Name: "Member", Size: nui.XS, Chip: &nui.ChipOptions{Text: "9", Size: nui.XL, Inset: false, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Indicator {
				e.Label("User marker")
			}
		}}}
		if showAvatar {
			opts.Avatar = nui.AvatarOptions{Text: "AU", Alt: "Member avatar", Size: nui.XL}
		}
		nui.User(c, th, opts)
	}, 240, 90)
	av, chip := bounds(t, tt, "Member avatar"), bounds(t, tt, "User marker")
	if av.W != 24 || chip.H != 6 || chip.X < av.X || chip.Y < av.Y || chip.X+chip.W > av.X+av.W {
		t.Fatalf("user size or inset did not override nested options: avatar=%+v chip=%+v", av, chip)
	}
	showAvatar = false
	tt.Frame()
	if tt.HasText("9") {
		t.Fatal("chip rendered without an avatar")
	}
}

func TestUserBodyKeepsFocusWhenAvatarAndOrientationChange(t *testing.T) {
	draft, showAvatar, vertical := "Original", false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		opts := nui.UserOptions{Body: func() { nui.Input(c.Key("draft"), th, &draft, nui.InputOptions{Label: "User draft"}).Width(180) }}
		if showAvatar {
			opts.Avatar = nui.AvatarOptions{Text: "AU"}
			opts.Chip = &nui.ChipOptions{}
		}
		if vertical {
			opts.Orientation = nui.Vertical
		}
		nui.User(c, th, opts).Width(240)
	}, 300, 180)
	click(t, tt, "User draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	showAvatar, vertical = true, true
	tt.Frame()
	if !tt.Focused("User draft") {
		t.Fatal("avatar or orientation change discarded body focus")
	}
	tt.Type("Replacement")
	if draft != "Replacement" {
		t.Fatal("avatar or orientation change discarded body selection")
	}
}

func TestUserActivationAndDisabledParent(t *testing.T) {
	calls := 0
	disabled, parentDisabled := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Disabled(parentDisabled).Children(func() {
			nui.User(c, th, nui.UserOptions{Name: "Profile", Avatar: nui.AvatarOptions{Text: "AU"}, Chip: &nui.ChipOptions{Text: "9"}, Disabled: disabled, OnActivate: func() { calls++ }})
		})
	}, 260, 100)
	clickOver(t, tt, "9") // the chip ignores input; the press activates the user
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if calls != 3 {
		t.Fatalf("activation count=%d", calls)
	}
	disabled = true
	tt.Frame()
	click(t, tt, "Profile")
	tt.Key(0, ui.KeyEnter)
	if calls != 3 {
		t.Fatal("disabled user activated")
	}
	disabled, parentDisabled = false, true
	tt.Frame()
	click(t, tt, "Profile")
	if calls != 3 {
		t.Fatal("user cleared inherited disabled state")
	}
}

func TestUserLongNamesStayWithinWidth(t *testing.T) {
	name := strings.Repeat("用户姓名", 20)
	for _, size := range []nui.Size{nui.XS, nui.MD} {
		tt := ui.NewTester(func(c *ui.Context) {
			nui.User(c, nui.App(c, nui.AppConfig{}), nui.UserOptions{Name: name, Description: "Maintainer", Avatar: nui.AvatarOptions{Text: "AU"}, Size: size}).Width(180).Label("User root")
		}, 240, 100)
		root := bounds(t, tt, "User root")
		for _, label := range []string{name, "Maintainer"} {
			r := bounds(t, tt, label)
			if r.X+r.W > root.X+root.W+.1 {
				t.Fatalf("size %d: text escaped user width: %+v > %+v", size, r, root)
			}
		}
	}
}

func TestUserInteractiveAvatarScalesOnHover(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		nui.User(c, nui.App(c, nui.AppConfig{}), nui.UserOptions{Name: "Profile", Avatar: nui.AvatarOptions{Text: "AU", Alt: "User avatar"}, OnActivate: func() {}}).Width(200)
	}, 260, 90)
	before, root := bounds(t, tt, "User avatar"), bounds(t, tt, "Profile")
	tt.Move(root.X+root.W/2, root.Y+root.H/2)
	tt.Advance(time.Second)
	// Tester accessibility bounds refresh on builds, while poses advance on paint.
	tt.Frame()
	after := bounds(t, tt, "User avatar")
	if after.W <= before.W || after.H <= before.H {
		t.Fatalf("hover did not scale the avatar: %+v -> %+v", before, after)
	}
}

func TestAlertChangesPreserveActionEditor(t *testing.T) {
	showIcon, horizontal, showTitle := false, false, true
	value, changes := "Persistent draft", 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		opts := nui.AlertOptions{Description: "Description", Actions: func() {
			nui.Input(c.Key("draft"), th, &value, nui.InputOptions{Label: "Alert draft", OnChange: func(string) { changes++ }}).Width(150)
		}}
		if showIcon {
			opts.Icon = lucide.Info()
		}
		if showTitle {
			opts.Title = "Title"
		}
		if horizontal {
			opts.Orientation = nui.Set(nui.Horizontal)
		}
		nui.Alert(c.Key("alert"), th, opts)
	}, 500, 220)
	click(t, tt, "Alert draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	for _, field := range []*bool{&showIcon, &horizontal, &showTitle, &horizontal, &showIcon} {
		*field = !*field
		tt.Frame()
		if !tt.Focused("Alert draft") {
			t.Fatalf("changing alert layout lost action focus: icon=%v horizontal=%v title=%v", showIcon, horizontal, showTitle)
		}
	}
	tt.Type("Replacement")
	if value != "Replacement" || changes != 1 {
		t.Fatalf("layout lost selection or repeated notification: value=%q changes=%d", value, changes)
	}
}

func TestAlertEmptyTextActionsKeepTopMargin(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Alert(c, th, nui.AlertOptions{Actions: func() { ui.Text(c, "Action content") }, OnClose: func() {}}).Label("Alert")
	}, 320, 150)
	if got := bounds(t, tt, "Action content").Y - bounds(t, tt, "Alert").Y; got != 26 {
		t.Fatalf("empty title/description action top=%g, want padding 16 + margin 10", got)
	}
}

func TestAlertActionsPartStyles(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Alert(c, th, nui.AlertOptions{Title: "Alert", Actions: func() {
			ui.Box(c).Size(10, 10).Label("First")
			ui.Box(c).Size(10, 10).Label("Second")
		}, UI: nui.Styles{nui.Actions: {Gap: nui.Set(float32(17))}}})
	}, 320, 150)
	a, b := bounds(t, tt, "First"), bounds(t, tt, "Second")
	if b.X-a.X-a.W != 17 {
		t.Fatalf("Actions.Gap did not apply: first=%+v second=%+v", a, b)
	}
}

func TestAlertAvatarPriorityAndSize(t *testing.T) {
	avatar := nui.AvatarOptions{Alt: "Ada Lovelace"}
	show := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		opts := nui.AlertOptions{Title: "Alert", Icon: lucide.Info(), Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Leading {
				e.Label("Leading")
			}
		}}
		if show {
			opts.Avatar = &avatar
		}
		nui.Alert(c, th, opts)
	}, 320, 150)
	if r := bounds(t, tt, "Leading"); r.W != 44 || r.H != 44 || !tt.HasText("AL") {
		t.Fatalf("default avatar did not replace icon at 44 DIP: %+v", r)
	}
	avatar.Size = nui.SM
	tt.Frame()
	if r := bounds(t, tt, "Leading"); r.W != 28 || r.H != 28 {
		t.Fatalf("explicit avatar size ignored: %+v", r)
	}
	show = false
	tt.Frame()
	if r := bounds(t, tt, "Leading"); r.W != 20 || r.H != 20 || tt.HasText("AL") {
		t.Fatalf("cleared avatar did not restore icon: %+v", r)
	}
}

func TestAlertCloseConfigurationAndNotifications(t *testing.T) {
	count := 0
	custom := nui.ButtonOptions{AccessibleLabel: "Custom close", Size: nui.XL, Color: nui.Error, Variant: nui.Outline}
	custom.Style = func(_, _, leading, _ ui.Element) { leading.Label("Close icon") }
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Alert(c, th, nui.AlertOptions{Title: "Alert", Close: &custom, CloseIcon: lucide.ArrowRight(), OnClose: func() { count++ }})
	}, 320, 150)
	iconWidth := bounds(t, tt, "Close icon").W
	if iconWidth != 24 || custom.UI != nil || custom.Leading != nil {
		t.Fatalf("close options were not applied or were mutated: icon=%g options=%+v", iconWidth, custom)
	}
	click(t, tt, "Custom close")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if count != 3 || !tt.HasText("Alert") {
		t.Fatalf("close must notify once per activation and leave visibility to caller: count=%d", count)
	}
	custom.Disabled = true
	tt.Frame()
	click(t, tt, "Custom close")
	tt.Key(0, ui.KeyEnter)
	if count != 3 {
		t.Fatal("disabled close notified")
	}
	custom.Disabled, custom.Loading = false, true
	tt.Frame()
	click(t, tt, "Custom close")
	if count != 3 {
		t.Fatal("loading close notified")
	}
}

func TestAlertCloseIconChangesRenderedOutput(t *testing.T) {
	icon := lucide.X()
	var leading *ui.SVG
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Alert(c, th, nui.AlertOptions{Title: "Alert", CloseIcon: icon, Close: &nui.ButtonOptions{Leading: leading}})
	}, 320, 100)
	before := bytes.Clone(tt.Image().Pix)
	icon = lucide.ArrowRight()
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("CloseIcon did not change the rendered icon")
	}
	leading = lucide.Info()
	tt.Frame()
	before = bytes.Clone(tt.Image().Pix)
	icon = lucide.X()
	tt.Frame()
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("CloseIcon replaced explicit Close.Leading")
	}
}

func TestAlertNarrowLayoutAndDirection(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, orientation := range []nui.Orientation{nui.Vertical, nui.Horizontal} {
			t.Run(fmt.Sprintf("%v/%v", direction, orientation), func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					th := nui.App(c, nui.AppConfig{})
					nui.Alert(c, th, nui.AlertOptions{Title: "需要复查的项目", Description: "这里是一段较长的中文说明，用于验证提示组件在窄窗口中能够正常换行。", Icon: lucide.Info(), Orientation: nui.Set(orientation), OnClose: func() {}, Actions: func() {
						nui.Button(c.Key("review"), th, "Review", nui.ButtonOptions{Size: nui.XS})
						nui.Button(c.Key("later"), th, "Later", nui.ButtonOptions{Size: nui.XS})
					}, Style: func(slot nui.Slot, e ui.Element) {
						if slot == nui.Body || slot == nui.Actions || slot == nui.Leading || slot == nui.Trailing {
							e.Label(string(slot))
						}
					}}).Label("Alert")
				}, 320, 500)
				tt.SetDirection(direction)
				outer := bounds(t, tt, "Alert")
				for _, label := range []string{"body", "actions", "leading", "trailing", "Review", "Later"} {
					r := bounds(t, tt, label)
					if r.X < outer.X+16 || r.X+r.W > outer.X+outer.W-16 || r.Y < outer.Y+16 || r.Y+r.H > outer.Y+outer.H-16 {
						t.Fatalf("%s outside padded alert: inner=%+v outer=%+v", label, r, outer)
					}
				}
				if orientation == nui.Horizontal {
					a, close := bounds(t, tt, "actions"), bounds(t, tt, "trailing")
					gap := close.X - a.X - a.W
					if direction == ui.RightToLeft {
						gap = a.X - close.X - close.W
					}
					if gap != 6 {
						t.Fatalf("actions/close gap=%g, want 6", gap)
					}
				}
			})
		}
	}
}

func TestEmptyResponsivePadding(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Empty(c, nui.App(c, nui.AppConfig{}), nui.EmptyOptions{Title: "Empty title"}).Label("Empty root")
	}, 500, 200)
	for _, check := range []struct {
		width   int
		padding float32
	}{{500, 16}, {800, 24}, {1100, 32}} {
		tt.SetSize(check.width, 200)
		root, title := bounds(t, tt, "Empty root"), bounds(t, tt, "Empty title")
		if got := title.Y - root.Y; got != check.padding {
			t.Fatalf("width %d: top padding %g, want %g", check.width, got, check.padding)
		}
	}
}

func TestEmptyAvatarSizeAndHeaderOverrides(t *testing.T) {
	avatar := nui.AvatarOptions{Text: "AU", Alt: "Empty avatar"}
	header, leading, body := false, false, false
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		opts := nui.EmptyOptions{Title: "Default title", Avatar: &avatar, Size: nui.XL,
			Actions: func() { nui.Button(c, th, "Default action", nui.ButtonOptions{}).OnClick(func() { clicks++ }) },
			Footer:  func() { ui.Text(c, "Custom footer") },
		}
		if header {
			opts.Header = func() { ui.Text(c, "Custom header") }
		}
		if leading {
			opts.Leading = func() { ui.Text(c, "Custom leading") }
		}
		if body {
			opts.Body = func() { nui.Button(c, th, "Custom action", nui.ButtonOptions{}).OnClick(func() { clicks++ }) }
		}
		nui.Empty(c, th, opts)
	}, 500, 360)
	if r := bounds(t, tt, "Empty avatar"); r.W != 48 || r.H != 48 {
		t.Fatalf("XL default avatar: %+v", r)
	}
	avatar.Size = nui.XS
	tt.Frame()
	if r := bounds(t, tt, "Empty avatar"); r.W != 24 || r.H != 24 {
		t.Fatalf("explicit avatar size ignored: %+v", r)
	}
	leading = true
	tt.Frame()
	if !tt.HasText("Custom leading") || !tt.HasText("Default title") || tt.HasText("AU") {
		t.Fatal("leading builder did not replace only the avatar")
	}
	header, body = true, true
	tt.Frame()
	if !tt.HasText("Custom header") || !tt.HasText("Custom footer") || tt.HasText("Custom leading") || tt.HasText("Default title") || tt.HasText("Default action") {
		t.Fatal("header or body builder priority")
	}
	click(t, tt, "Custom action")
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("custom action called %d times", clicks)
	}
}

func TestEmptyHeaderChangeKeepsActionFocus(t *testing.T) {
	showTitle := false
	draft := "Original"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		opts := nui.EmptyOptions{Actions: func() {
			nui.Input(c.Key("draft"), th, &draft, nui.InputOptions{Label: "Empty action draft"}).Width(180)
		}}
		if showTitle {
			opts.Title = "Empty title"
		}
		nui.Empty(c, th, opts)
	}, 400, 260)
	click(t, tt, "Empty action draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	showTitle = true
	tt.Frame()
	if !tt.Focused("Empty action draft") {
		t.Fatal("header insertion discarded action focus")
	}
	tt.Type("Replacement")
	if draft != "Replacement" {
		t.Fatal("header insertion discarded the action selection")
	}
}

func TestEmptyLoadingColorUsesLeadingUI(t *testing.T) {
	color := ui.Hex("#dc2626")
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Disabled = true
		nui.Empty(c, th, nui.EmptyOptions{Loading: true, LoadingIcon: lucide.Check(),
			UI: nui.Styles{nui.Leading: {Foreground: nui.Set(color)}},
			Style: func(slot nui.Slot, e ui.Element) {
				if slot == nui.Leading {
					e.Label("Loading glyph")
				}
			}})
	}, 240, 180)
	if countColor(tt.Image(), bounds(t, tt, "Loading glyph"), rgba(color)) == 0 {
		t.Fatal("loading glyph ignored Leading.Foreground")
	}
}

func TestEmptyFooterKeepsFocusWhenActionsAreAdded(t *testing.T) {
	showActions := false
	draft := "Original"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		opts := nui.EmptyOptions{Footer: func() { nui.Input(c.Key("draft"), th, &draft, nui.InputOptions{Label: "Footer draft"}).Width(180) }}
		if showActions {
			opts.Actions = func() { nui.Button(c, th, "Action", nui.ButtonOptions{}) }
		}
		nui.Empty(c, th, opts)
	}, 400, 260)
	click(t, tt, "Footer draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	showActions = true
	tt.Frame()
	if !tt.Focused("Footer draft") {
		t.Fatal("adding actions discarded footer focus")
	}
	tt.Type("Replacement")
	if draft != "Replacement" {
		t.Fatal("adding actions discarded footer selection")
	}
}

func TestSkeletonStyleRadiusOverridesUI(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(16).AlignItems(ui.Start).Children(func() {
			nui.Skeleton(c, th, nui.SkeletonOptions{Width: nui.Set(float32(40)), Height: nui.Set(float32(40)), Animate: nui.Set(false), UI: nui.Styles{nui.Root: {Radius: nui.Set(float32(20))}}, Style: func(_ nui.Slot, e ui.Element) { e.Radius(0) }})
		})
	}, 100, 100)
	r := bounds(t, tt, "Loading…")
	if got := tt.Image().RGBAAt(int(r.X)+2, int(r.Y)+2); got != rgba(nui.Light().Elevated) {
		t.Fatalf("Style radius did not override UI radius: corner=%v", got)
	}
}

func TestSkeletonExplicitZeroAndTransparentBackground(t *testing.T) {
	w, h := float32(0), float32(16)
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).AlignSelf(ui.Start).AlignItems(ui.Start).Label("Skeleton layout").Children(func() {
			nui.Skeleton(c, th, nui.SkeletonOptions{Width: nui.Set(w), Height: nui.Set(h), Animate: nui.Set(false), UI: nui.Styles{nui.Root: {Background: nui.Set(ui.Transparent)}}})
			ui.Box(c).Size(4, 4).Label("Following marker")
		})
	}, 200, 100)
	// Empty painted rectangles have no hit bounds; inspect their layout contribution.
	if r := bounds(t, tt, "Skeleton layout"); r.W != 4 || r.H != 20 {
		t.Fatalf("explicit zero width was replaced: %+v", r)
	}
	w, h = 80, 0
	tt.Frame()
	if r := bounds(t, tt, "Skeleton layout"); r.W != 80 || r.H != 4 {
		t.Fatalf("explicit zero height was replaced: %+v", r)
	}
	h = 20
	tt.Frame()
	r := bounds(t, tt, "Loading…")
	if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)); got != rgba(nui.Light().Background) {
		t.Fatalf("transparent background was not preserved: %v", got)
	}
}

func TestSkeletonThemesAndParentWidth(t *testing.T) {
	for name, mode := range map[string]nui.Mode{"light": nui.LightMode, "dark": nui.DarkMode} {
		t.Run(name, func(t *testing.T) {
			var th nui.Theme
			tt := ui.NewTester(func(c *ui.Context) {
				th = nui.App(c, nui.AppConfig{Mode: mode})
				ui.Column(c).Width(100).Padding(8).Children(func() {
					nui.Skeleton(c, th, nui.SkeletonOptions{Animate: nui.Set(false)}).FillWidth()
				})
			}, 180, 80)
			tt.SetPreferences(ui.Preferences{TextScale: 1.5})
			r := bounds(t, tt, "Loading…")
			if r.W != 84 || r.H != 24 {
				t.Fatalf("parent width or text scaling: %+v", r)
			}
			if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)); got != rgba(th.Elevated) {
				t.Fatalf("theme background=%v want=%v", got, th.Elevated)
			}
		})
	}
}

func TestProgressNeutralUsesInvertedBackground(t *testing.T) {
	color := ui.Hex("#7e22ce")
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.InvertedBackground = color
		nui.Progress(c, th, 50, nui.ProgressOptions{Label: "Progress", Color: nui.Neutral, Animate: nui.Set(false)}).Width(200)
	}, 240, 60)
	r := bounds(t, tt, "Progress")
	if got := tt.Image().RGBAAt(int(r.X)+30, int(r.Y)+4); got != rgba(color) {
		t.Fatalf("Neutral progress ignored InvertedBackground: %v", got)
	}
}

func TestProgressRejectsInvalidMaximum(t *testing.T) {
	for _, maximum := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		t.Run(fmt.Sprint(maximum), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid maximum was silently accepted")
				}
			}()
			ui.NewTester(func(c *ui.Context) {
				nui.Progress(c, nui.App(c, nui.AppConfig{}), 20, nui.ProgressOptions{Max: nui.Set(maximum)})
			}, 240, 60)
		})
	}
}

func TestProgressRestoringAnimationKeepsCurrentValue(t *testing.T) {
	value, animate := float64(25), true
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Progress(c, nui.App(c, nui.AppConfig{Mode: nui.LightMode}), value, nui.ProgressOptions{Label: "Progress", Animate: nui.Set(animate)}).Width(200)
	}, 240, 60)
	value, animate = 75, false
	tt.Frame()
	r := bounds(t, tt, "Progress")
	before := tt.Image().RGBAAt(int(r.X)+140, int(r.Y)+4)
	if before != rgba(nui.Light().Primary) {
		t.Fatal("disabled animation did not show the current value immediately")
	}
	animate = true
	tt.Frame()
	if after := tt.Image().RGBAAt(int(r.X)+140, int(r.Y)+4); after != before {
		t.Fatalf("restoring animation reverted the current progress: %v -> %v", before, after)
	}
}

func TestProgressIndeterminateHalfTrack(t *testing.T) {
	animated, vertical := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		e := nui.Progress(c, th, 0, nui.ProgressOptions{Label: "Progress", Indeterminate: true, Animate: nui.Set(animated), Vertical: vertical})
		if vertical {
			e.Height(200)
		} else {
			e.Width(200)
		}
	}, 240, 240)
	assertHalf := func() {
		t.Helper()
		r := bounds(t, tt, "Progress")
		for _, offset := range []int{60, 140} {
			x, y := int(r.X)+offset, int(r.Y)+4
			if vertical {
				x, y = int(r.X)+4, int(r.Y)+offset
			}
			if got := tt.Image().RGBAAt(x, y); got != rgba(nui.Light().Primary) {
				t.Fatalf("half-track indicator missing at %d: %v", offset, got)
			}
		}
	}
	assertHalf()
	animated = true
	tt.Frame()
	phase := time.Duration(tt.Now().UnixNano() % int64(2*time.Second))
	tt.Advance(3*time.Second - phase)
	tt.Frame()
	assertHalf()
	vertical = true
	tt.Frame()
	assertHalf()
}

func TestProgressGroupNeutralUsesInvertedBackground(t *testing.T) {
	color := ui.Hex("#7e22ce")
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.InvertedBackground = color
		nui.ProgressGroup(c, th, []nui.ProgressSegment{{ID: "first", Label: "First", Value: 50, Color: nui.Neutral}}, nui.ProgressGroupOptions{Label: "Group"}).Width(200)
	}, 240, 100)
	r := bounds(t, tt, "Group")
	if got := tt.Image().RGBAAt(int(r.X)+30, int(r.Y)+4); got != rgba(color) {
		t.Fatalf("Neutral segment ignored InvertedBackground: %v", got)
	}
}

func TestProgressGroupIconAndItemStyles(t *testing.T) {
	showIcon := true
	size := nui.XS
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		segment := nui.ProgressSegment{ID: "first", Value: 50, UI: nui.Styles{nui.Segment: {Background: nui.Set(ui.Hex("#dc2626"))}}}
		if showIcon {
			segment.Icon = lucide.Check()
		}
		nui.ProgressGroup(c, th, []nui.ProgressSegment{segment}, nui.ProgressGroupOptions{Label: "Group", Size: size, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Leading {
				e.Label("Legend marker")
			}
		}}).Width(200)
	}, 240, 140)
	if r := bounds(t, tt, "Legend marker"); r.W != 12 || r.H != 12 {
		t.Fatalf("icon-only item did not create an XS legend: %+v", r)
	}
	r := bounds(t, tt, "Group")
	if got := tt.Image().RGBAAt(int(r.X)+30, int(r.Y)+1); got != rgba(ui.Hex("#dc2626")) {
		t.Fatalf("per-segment fill style ignored: %v", got)
	}
	size = nui.XL
	tt.Frame()
	if r := bounds(t, tt, "Legend marker"); r.W != 20 || r.H != 20 {
		t.Fatalf("XL icon size: %+v", r)
	}
	showIcon = false
	tt.Frame()
	if tt.HasText("Legend marker") {
		t.Fatal("empty item left an unnecessary legend")
	}
}

func TestProgressGroupBuilderKeepsFocusAcrossReorderAndOrientation(t *testing.T) {
	draft := "Original"
	items := []nui.ProgressSegment{
		{ID: "draft", Value: 50, Build: func(c *ui.Context, th nui.Theme) {
			nui.Input(c.Key("draft"), th, &draft, nui.InputOptions{Label: "Segment draft"}).Width(140)
		}},
		{ID: "other", Label: "Other", Value: 20},
	}
	orientation := nui.Horizontal
	tt := ui.NewTester(func(c *ui.Context) {
		nui.ProgressGroup(c, nui.App(c, nui.AppConfig{}), items, nui.ProgressGroupOptions{Orientation: orientation}).Width(240)
	}, 300, 240)
	click(t, tt, "Segment draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	slices.Reverse(items)
	orientation = nui.Vertical
	tt.Frame()
	if !tt.Focused("Segment draft") {
		t.Fatal("segment reorder or orientation discarded focus")
	}
	tt.Type("Replacement")
	if draft != "Replacement" {
		t.Fatalf("segment reorder discarded selection: %q", draft)
	}
}

func TestProgressGroupLegendFollowsSize(t *testing.T) {
	size := nui.XS
	tt := ui.NewTester(func(c *ui.Context) {
		nui.ProgressGroup(c, nui.App(c, nui.AppConfig{}), []nui.ProgressSegment{{ID: "first", Label: "First", Value: 50}}, nui.ProgressGroupOptions{Size: size}).Width(200)
	}, 240, 100)
	small := bounds(t, tt, "First")
	size = nui.XL
	tt.Frame()
	large := bounds(t, tt, "First")
	if large.H <= small.H {
		t.Fatalf("legend size unchanged: XS=%+v XL=%+v", small, large)
	}
}

func TestProgressGroupVerticalAndUnusedSpace(t *testing.T) {
	for _, orientation := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
		items := []nui.ProgressSegment{{ID: "used", Value: 25}, {ID: "zero", Value: 0, Color: nui.Error}}
		tt := ui.NewTester(func(c *ui.Context) {
			nui.ProgressGroup(c, nui.App(c, nui.AppConfig{Mode: nui.LightMode}), items, nui.ProgressGroupOptions{Label: "Group", Orientation: orientation, Height: 200}).Width(200)
		}, 240, 240)
		sample := func(at float32) color.RGBA {
			r := bounds(t, tt, "Group")
			x, y := r.X+at, r.Y+4
			if orientation == nui.Vertical {
				x, y = r.X+4, r.Y+at
			}
			p := tt.Image().RGBAAt(int(x), int(y))
			return p
		}
		if sample(20) != rgba(nui.Light().Primary) || sample(150) != rgba(nui.Light().Accented) {
			t.Fatalf("orientation %d: wrong fill or unused space", orientation)
		}
		items = nil
		tt.Frame()
		if sample(20) != rgba(nui.Light().Accented) || sample(150) != rgba(nui.Light().Accented) {
			t.Fatalf("orientation %d: empty segments left a visible fill", orientation)
		}
	}
}

func TestAppSystemPreferencesAndIsolation(t *testing.T) {
	config := nui.DefaultApp()
	var resolved nui.Theme
	tt := ui.NewTester(func(c *ui.Context) {
		resolved = nui.App(c, config)
		nui.Button(c, resolved, "System", nui.ButtonOptions{})
	}, 240, 100)
	other := ui.NewTester(func(c *ui.Context) { nui.App(c, nui.AppConfig{Mode: nui.LightMode}) }, 240, 100)
	tt.SetDark(true)
	if !resolved.Dark {
		t.Fatal("system dark ignored")
	}
	if tt.Image().At(230, 90) == other.Image().At(230, 90) {
		t.Fatal("window theme isolation")
	}
	config.Mode = nui.LightMode
	tt.Frame()
	if resolved.Dark {
		t.Fatal("explicit light ignored")
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, ReduceMotion: true, HighContrast: true})
	if !resolved.Motion.Reduce || !resolved.HighContrast || bounds(t, tt, "System").H != 42 {
		t.Fatalf("preferences not applied: %+v", resolved)
	}
	tt.Frame()
	if bounds(t, tt, "System").H != 42 {
		t.Fatal("text scale compounded on rebuild")
	}
	config.Mode = nui.SystemMode
	tt.Frame()
	if !resolved.Dark {
		t.Fatal("system setting lost after explicit override")
	}
}

func TestHighContrastDefaultAccentText(t *testing.T) {
	luminance := func(c ui.Color) float64 {
		linear := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= .04045 {
				return x / 12.92
			}
			return math.Pow((x+.055)/1.055, 2.4)
		}
		return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
	}
	for _, theme := range []nui.Theme{nui.Light(), nui.Dark()} {
		contrast := func(a, b ui.Color) float64 {
			x, y := luminance(a), luminance(b)
			return (math.Max(x, y) + .05) / (math.Min(x, y) + .05)
		}
		t.Logf("dark=%v default primary/inverted contrast %.2f:1", theme.Dark, contrast(theme.Primary, theme.Inverted))
		theme = theme.FollowPreferences(ui.Preferences{HighContrast: true})
		for _, accent := range []ui.Color{theme.Primary, theme.Secondary, theme.Success, theme.Info, theme.Warning, theme.Error} {
			if ratio := contrast(accent, theme.Inverted); ratio < 4.5 {
				t.Fatalf("high contrast solid text %.2f:1", ratio)
			}
		}
	}
}

func TestBlackPrimaryTheme(t *testing.T) {
	palettes := nui.DefaultPalettes()
	palettes.Neutral = nui.MauvePalette()
	for _, dark := range []bool{false, true} {
		original := nui.NewTheme(dark, palettes).WithComponent(nui.ComponentButton, nui.ComponentTheme{Size: nui.XL})
		original.Radius, original.Density = 10, .8
		theme := original.WithBlackPrimary()
		want := ui.Hex("#000000")
		if dark {
			want = ui.Hex("#ffffff")
		}
		for _, highContrast := range []bool{false, true} {
			prefs := ui.Preferences{HighContrast: highContrast}
			got, baseline := theme.FollowPreferences(prefs), original.FollowPreferences(prefs)
			if got.Primary != want || got.Native().Accent != want || got.Native().AccentText != baseline.Inverted {
				t.Fatalf("incorrect Black primary or foreground: dark=%v highContrast=%v", dark, highContrast)
			}
			if got.Background != baseline.Background || got.Success != baseline.Success || got.Warning != baseline.Warning || got.Palettes.Neutral != palettes.Neutral {
				t.Fatal("Black primary changed other theme colors")
			}
			if got.Radius != 10 || got.Density != .8 || got.Component(nui.ComponentButton).Size != nui.XL {
				t.Fatal("Black primary discarded theme customization")
			}
		}
		if original.Palettes != palettes || original.Primary == want {
			t.Fatal("Black primary mutated the original snapshot")
		}
	}
}

func TestButtonSizesDensityAndLoadingGeometry(t *testing.T) {
	for i, wantHeight := range []float32{24, 28, 32, 36, 40} {
		for _, icons := range []int{0, 1, 2, 3} {
			t.Run(fmt.Sprintf("size-%d-icons-%d", i, icons), func(t *testing.T) {
				loading := false
				clicks := 0
				tt := ui.NewTester(func(c *ui.Context) {
					theme := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
					ui.Column(c).AlignItems(ui.Start).Children(func() {
						o := nui.ButtonOptions{Size: nui.Size(i + 1), Loading: loading, Animate: nui.Set(false)}
						if icons&1 != 0 {
							o.Leading = lucide.Check()
						}
						if icons&2 != 0 {
							o.Trailing = lucide.ArrowRight()
						}
						nui.Button(c, theme, "Save changes", o).OnClick(func() { clicks++ })
					})
				}, 400, 100)
				before := bounds(t, tt, "Save changes")
				if before.H != wantHeight {
					t.Fatalf("height=%g want=%g", before.H, wantHeight)
				}
				loading = true
				tt.Frame()
				after := bounds(t, tt, "Save changes")
				if before.H != after.H || (icons&1 != 0 && before.W != after.W) || (icons&1 == 0 && before.W >= after.W) {
					t.Fatalf("loading must replace a leading icon or add one beside the visible label: %v -> %v", before, after)
				}
				click(t, tt, "Save changes")
				if clicks != 0 {
					t.Fatal("loading activated")
				}
				loading = false
				tt.Frame()
				click(t, tt, "Save changes")
				if clicks != 1 {
					t.Fatal("activation after loading")
				}
			})
		}
	}
	theme := nui.Light()
	theme.Density = .5
	tt := ui.NewTester(func(c *ui.Context) { nui.Window(c, theme); nui.Button(c, theme, "Compact", nui.ButtonOptions{}) }, 240, 80)
	if bounds(t, tt, "Compact").H != 26 {
		t.Fatal("density should scale padding, not font")
	}
}

func TestAnimationLifecycle(t *testing.T) {
	for _, kind := range []string{"button", "skeleton", "progress", "empty", "input"} {
		t.Run(kind, func(t *testing.T) {
			shown, offscreen, enabled, off := true, false, true, false
			text := ""
			tt := ui.NewTester(func(c *ui.Context) {
				theme := nui.App(c, nui.AppConfig{DisableAnimations: off})
				ui.Scroll(c).Fill().Children(func() {
					if offscreen {
						ui.Box(c).Height(600)
					}
					if !shown {
						return
					}
					switch kind {
					case "button":
						nui.Button(c, theme, "Loading", nui.ButtonOptions{Loading: true, Animate: nui.Set(enabled)})
					case "skeleton":
						nui.Skeleton(c, theme, nui.SkeletonOptions{Animate: nui.Set(enabled)})
					case "progress":
						nui.Progress(c, theme, 0, nui.ProgressOptions{Indeterminate: true, Animate: nui.Set(enabled)})
					case "empty":
						nui.Empty(c, theme, nui.EmptyOptions{Title: "Loading", Loading: enabled})
					case "input":
						nui.Input(c, theme, &text, nui.InputOptions{Label: "Loading", Loading: enabled})
					}
				})
			}, 300, 120)
			tt.Advance(50 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("visible animation stopped")
			}
			offscreen = true
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("offscreen animation did not stop")
			}
			offscreen = false
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("returning animation did not start")
			}
			enabled = false
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("explicit false ignored")
			}
			// Spinners and pulses go on under reduced motion, as Nuxt's
			// animate-spin and animate-pulse do; an indeterminate bar pulses
			// in place.
			enabled = true
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Advance(300 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("reduced motion stopped the animation")
			}
			off = true
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("disabled animations ignored")
			}
			off = false
			tt.SetPreferences(ui.Preferences{})
			shown = false
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("unmounted animation did not stop")
			}
		})
	}
}

func TestKeyboardActionsChipAndDisabledParent(t *testing.T) {
	calls := 0
	notice := true
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(16).Gap(16).AlignItems(ui.Start).Children(func() {
			nui.Link(c, theme, "Documentation", nui.LinkOptions{}).OnClick(func() { calls++ })
			nui.Chip(c, theme, nui.ChipOptions{Text: "3"}, func() { nui.Button(c, theme, "Inbox", nui.ButtonOptions{}).OnClick(func() { calls++ }) })
			nui.User(c, theme, nui.UserOptions{Name: "Member", OnActivate: func() { calls++ }})
			ui.Column(c).Disabled(true).Children(func() { nui.Button(c, theme, "Blocked", nui.ButtonOptions{}).OnClick(func() { calls += 100 }) })
			if notice {
				nui.Alert(c, theme, nui.AlertOptions{Title: "Saved", OnClose: func() { notice = false }})
			}
		})
	}, 400, 360)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Documentation") {
		t.Fatal("link not keyboard focusable")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if calls != 3 {
		t.Fatalf("keyboard calls %d", calls)
	}
	click(t, tt, "Blocked")
	if calls != 3 {
		t.Fatal("parent disabled ignored")
	}
	click(t, tt, "Dismiss Saved")
	tt.Frame()
	tt.Frame()
	if notice {
		t.Fatal("dismiss failed")
	}
	// Chip overlaps the host's upper-right corner but must never intercept its hit.
	r := bounds(t, tt, "Inbox")
	tt.ClickAt(r.X+r.W-2, r.Y+2)
	if calls != 4 {
		t.Fatal("chip swallowed host click")
	}
}

// Links follow the web and WAI-ARIA: Enter activates them, while Space is
// left to the container around them (MyGo 0.8). Buttons keep both keys.
func TestLinkRolesActivateOnEnterOnly(t *testing.T) {
	calls := map[string]int{}
	tt := ui.NewTester(func(c *ui.Context) {
		theme := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(16).Gap(16).AlignItems(ui.Start).Children(func() {
			nui.Link(c.Key("link"), theme, "Documentation", nui.LinkOptions{}).OnClick(func() { calls["Documentation"]++ })
			nui.Breadcrumb(c.Key("breadcrumb"), theme, []nui.BreadcrumbItem{
				{ID: "home", Label: "Home", OnSelect: func() { calls["Home"]++ }},
				{ID: "current", Label: "Current"},
			}, nui.BreadcrumbOptions{})
			nui.FooterColumns(c.Key("footer"), theme, []nui.FooterColumn{
				{ID: "company", Title: "Company", Items: []nui.NavigationItem{{ID: "about", Label: "About"}}},
			}, nui.FooterColumnsOptions{OnNavigate: func(id string) { calls[id]++ }})
		})
	}, 600, 400)
	for _, link := range []struct{ name, id string }{{"Documentation", "Documentation"}, {"Home", "Home"}, {"About", "about"}} {
		tt.Key(0, ui.KeyTab)
		if !tt.Focused(link.name) {
			t.Fatalf("%s not reached by Tab", link.name)
		}
		tt.Key(0, ui.KeySpace)
		if calls[link.id] != 0 {
			t.Fatalf("Space activated link %s", link.name)
		}
		tt.Key(0, ui.KeyEnter)
		if calls[link.id] != 1 {
			t.Fatalf("Enter activated link %s %d times", link.name, calls[link.id])
		}
	}
}

func TestIdentityAndProgressEdgeCases(t *testing.T) {
	for in, want := range map[string]string{"": "?", "  Ada Lovelace ": "AL", "林晓": "林晓", "éva smith": "ÉS", "😀": "😀"} {
		if got := nui.Initials(in); got != want {
			t.Fatalf("initials %q: %q", in, got)
		}
	}
	if nui.FormatKey("CmdOrCtrl", "darwin") != "⌘" || nui.FormatKey("CmdOrCtrl", "windows") != "Ctrl" {
		t.Fatal("platform keys")
	}
	bitmap, err := ui.DecodeBitmap([]byte("invalid"))
	if err == nil {
		t.Fatal("invalid image unexpectedly decoded")
	}
	for _, value := range []float64{-12, 0, 100, 140, math.NaN(), math.Inf(1)} {
		tt := ui.NewTester(func(c *ui.Context) {
			theme := nui.App(c, nui.AppConfig{})
			ui.Column(c).FillWidth().AlignItems(ui.Start).Children(func() {
				nui.Avatar(c, theme, nui.AvatarOptions{Image: bitmap, Alt: "Fallback Name"})
				nui.AvatarGroup(c, theme, []nui.AvatarItem{{ID: "a", Avatar: nui.AvatarOptions{Text: "A"}}, {ID: "b", Avatar: nui.AvatarOptions{Text: "B"}}, {ID: "c", Avatar: nui.AvatarOptions{Text: "C"}}}, nui.AvatarGroupOptions{Max: nui.Set(2)}).Label("Group")
				nui.Progress(c, theme, value, nui.ProgressOptions{Label: "Progress"}).Width(200)
				nui.ProgressGroup(c, theme, []nui.ProgressSegment{{ID: "a", Value: math.MaxFloat64, Color: nui.Success}, {ID: "b", Value: math.MaxFloat64, Color: nui.Error}}, nui.ProgressGroupOptions{Label: "Huge", HideLegend: true}).Width(200)
			})
		}, 300, 200)
		bounds(t, tt, "FN")
		bounds(t, tt, "1 more person")
		if w := bounds(t, tt, "Group").W; w != 84 { // 3*32 - 2*6: Nuxt MD overlap is 6 DIP.
			t.Fatalf("avatar overlap width %g, want 84", w)
		}
		r := bounds(t, tt, "Progress")
		im := tt.Image()
		left, right := im.At(int(r.X+30), int(r.Y+4)), im.At(int(r.X+170), int(r.Y+4))
		if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) || value >= 100 {
			if left != right {
				t.Fatalf("invalid/clamped progress edge mismatch: %v", value)
			}
		}
		r = bounds(t, tt, "Huge")
		if im.At(int(r.X+30), int(r.Y+4)) == im.At(int(r.X+150), int(r.Y+4)) {
			t.Fatal("large values lost distinct segments")
		}
	}
}

func TestButtonRestoringMotionKeepsCurrentColor(t *testing.T) {
	color, reduce := nui.Primary, false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		th.Motion.Disabled = reduce
		ui.Column(c).Padding(16).Children(func() { nui.Button(c, th, "Motion button", nui.ButtonOptions{Color: color}).Width(160) })
	}, 220, 90)
	color, reduce = nui.Error, true
	tt.Frame()
	r := bounds(t, tt, "Motion button")
	before := tt.Image().RGBAAt(int(r.X)+2, int(r.Y+r.H/2))
	if before != rgba(nui.Light().Error) {
		t.Fatal("disabled animations did not show the current button color immediately")
	}
	reduce = false
	tt.Frame()
	if after := tt.Image().RGBAAt(int(r.X)+2, int(r.Y+r.H/2)); after != before {
		t.Fatalf("restoring motion reverted the current button color: %v -> %v", before, after)
	}
}

func TestButtonLoadingIconUsesPartForeground(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		nui.Button(c, th, "Loading", nui.ButtonOptions{Loading: true, Animate: nui.Set(false), UI: nui.Styles{nui.Leading: {Foreground: nui.Set(ui.RGB(255, 0, 255))}}, Style: func(root, label, leading, trailing ui.Element) {
			leading.Label("Loading icon")
		}})
	}, 240, 100)
	r := bounds(t, tt, "Loading icon")
	if countWhere(tt.Image(), r, func(c color.RGBA) bool { return int(c.R) > int(c.G)+20 && int(c.B) > int(c.G)+20 }) == 0 {
		t.Fatal("part foreground was ignored by the loading icon")
	}
}

func TestButtonAvatarDimensionsAndPriority(t *testing.T) {
	for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		avatar := nui.AvatarOptions{Text: "AL", Alt: "Ada Lovelace"}
		opts := nui.ButtonOptions{Size: size, Avatar: &avatar, Animate: nui.Set(false)}
		calls := 0
		tt := ui.NewTester(func(c *ui.Context) {
			th := nui.App(c, nui.AppConfig{})
			nui.Button(c.Key("account"), th, "Account", opts).OnClick(func() { calls++ })
		}, 320, 120)
		want := []float32{16, 16, 20, 20, 24}[i]
		r := bounds(t, tt, "Ada Lovelace")
		if r.W != want || r.H != want {
			t.Fatalf("size=%v avatar=%+v, want %g", size, r, want)
		}
		click(t, tt, "Account")
		if calls != 1 {
			t.Fatal("avatar button did not activate once")
		}
		opts.Leading = lucide.Check()
		tt.Frame()
		if tt.HasText("Ada Lovelace") || tt.HasText("AL") || calls != 1 || !tt.Focused("Account") {
			t.Fatal("leading icon did not replace avatar while preserving state")
		}
		opts.Leading = nil
		opts.Loading = true
		tt.Frame()
		if tt.HasText("Ada Lovelace") {
			t.Fatal("leading loader did not replace avatar")
		}
		click(t, tt, "Account")
		tt.Key(0, ui.KeySpace)
		if calls != 1 {
			t.Fatal("loading avatar button activated")
		}
		opts.LoadingTrailing = true
		tt.Frame()
		if !tt.HasText("Ada Lovelace") {
			t.Fatal("trailing loader hid the leading avatar")
		}
		opts.Loading = false
		avatar.Size = nui.XS
		tt.Frame()
		if r = bounds(t, tt, "Ada Lovelace"); r.W != 24 || r.H != 24 {
			t.Fatalf("explicit avatar size was overridden: %+v", r)
		}
		if avatar.Size != nui.XS || avatar.Text != "AL" {
			t.Fatal("button mutated avatar options")
		}
	}
}

func TestButtonAvatarOnlyRTLAndPartStyles(t *testing.T) {
	avatar := nui.AvatarOptions{Icon: lucide.User(), Alt: "Account image"}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Row(c).Gap(12).Children(func() {
			nui.Button(c.Key("only"), th, "", nui.ButtonOptions{Avatar: &avatar, AccessibleLabel: "Account", Style: func(root, label, leading, trailing ui.Element) { leading.Label("Styled avatar") }}).OnClick(func() { calls++ })
			nui.Button(c.Key("both"), th, "Profile", nui.ButtonOptions{Avatar: &avatar, Trailing: lucide.ChevronDown(), Style: func(root, label, leading, trailing ui.Element) {
				leading.Label("Leading avatar")
				trailing.Label("Trailing icon")
			}})
		})
	}, 400, 120)
	if r := bounds(t, tt, "Account"); r.W != r.H {
		t.Fatalf("avatar-only button not square: %+v", r)
	}
	if bounds(t, tt, "Leading avatar").X >= bounds(t, tt, "Trailing icon").X {
		t.Fatal("LTR avatar order")
	}
	tt.SetDirection(ui.RightToLeft)
	if bounds(t, tt, "Leading avatar").X <= bounds(t, tt, "Trailing icon").X {
		t.Fatal("RTL avatar order")
	}
	click(t, tt, "Account")
	tt.Key(0, ui.KeySpace)
	if calls != 2 || !tt.Focused("Account") {
		t.Fatal("avatar-only mouse/Space activation or focus")
	}
}

func TestBuiltInPalettesMatchPinnedTailwind(t *testing.T) {
	primary := strings.Fields("red orange amber yellow lime green emerald teal cyan sky blue indigo violet purple fuchsia pink rose")
	neutral := strings.Fields("slate gray zinc neutral stone taupe mauve mist olive")
	if !slices.Equal(nui.PrimaryPaletteNames(), primary) || !slices.Equal(nui.NeutralPaletteNames(), neutral) {
		t.Fatal("palette choices differ from the Nuxt UI theme menu")
	}
	css, err := os.ReadFile("../third_party/tailwind/theme.css")
	if err != nil {
		t.Fatal(err)
	}
	// Compare every generated shade with the independent vendored CSS source,
	// including the achromatic `none` hue used by Zinc, Neutral and Mauve.
	declarations := regexp.MustCompile(`--color-([a-z]+)-(\d+): oklch\(([^)]+)\)`).FindAllStringSubmatch(string(css), -1)
	counts := map[string]int{}
	for _, declaration := range declarations {
		name := declaration[1]
		palette, ok := nui.PaletteByName(name)
		if !ok {
			t.Fatalf("missing Tailwind palette %q", name)
		}
		shade, err := strconv.Atoi(declaration[2])
		if err != nil {
			t.Fatal(err)
		}
		components := strings.Fields(declaration[3])
		var values [3]float64
		for i, component := range components {
			if component == "none" {
				continue
			}
			values[i], err = strconv.ParseFloat(strings.TrimSuffix(component, "%"), 64)
			if err != nil {
				t.Fatal(err)
			}
		}
		want := ui.Oklch(float32(values[0]/100), float32(values[1]), float32(values[2]))
		if got := palette.Shade(shade); got != want {
			t.Errorf("%s-%d: got %v, want %v", name, shade, got, want)
		}
		counts[name]++
	}
	for _, name := range append(primary, neutral...) {
		if counts[name] != 11 {
			t.Errorf("%s: checked %d shades, want 11", name, counts[name])
		}
	}
	for _, name := range []string{"", "black", "white", "Blue", "unknown"} {
		if p, ok := nui.PaletteByName(name); ok || p != (nui.Palette{}) {
			t.Errorf("unexpected palette for %q", name)
		}
	}
}

func TestContainerResponsivePaddingPreservesEditing(t *testing.T) {
	value, changes := "中文 draft", 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Fill().Children(func() {
			nui.Container(c.Key("container"), th, nui.ContainerOptions{}, func() {
				ui.Box(c.Key("marker")).FillWidth().Height(1).Label("Padding marker")
				nui.Input(c.Key("draft"), th, &value, nui.InputOptions{Label: "Draft", OnChange: func(string) { changes++ }}).FillWidth()
			}).Label("Container")
		})
	}, 320, 160)
	click(t, tt, "Draft")
	for _, test := range []struct {
		width   int
		padding float32
	}{{320, 16}, {639, 16}, {640, 24}, {1023, 24}, {1024, 32}, {1600, 32}} {
		tt.SetSize(test.width, 160)
		outer, inner := bounds(t, tt, "Container"), bounds(t, tt, "Padding marker")
		if inner.X-outer.X != test.padding || outer.X+outer.W-inner.X-inner.W != test.padding {
			t.Fatalf("window=%d padding=%g: outer=%+v inner=%+v", test.width, test.padding, outer, inner)
		}
		if outer.W != min(float32(test.width), 1280) || outer.X != (float32(test.width)-outer.W)/2 {
			t.Fatalf("container is not centered and constrained: %+v", outer)
		}
		if value != "中文 draft" || changes != 0 || !tt.Focused("Draft") {
			t.Fatal("responsive layout changed draft, focus or callbacks")
		}
	}
	tt.Type("!")
	if changes != 1 {
		t.Fatal("resizing lost editable focus")
	}
}

func TestContainerPaddingPriorityAndExplicitZero(t *testing.T) {
	opts := nui.ContainerOptions{}
	th := nui.Light().WithComponent(nui.ComponentContainer, nui.ComponentTheme{UI: nui.Styles{nui.Root: {PaddingX: nui.Set(float32(40))}}})
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Window(c, th)
		nui.Container(c.Key("container"), th, opts, func() { ui.Text(c, "Content").FillWidth() }).Label("Container")
	}, 500, 120)
	check := func(want float32) {
		t.Helper()
		tt.Frame()
		outer, inner := bounds(t, tt, "Container"), bounds(t, tt, "Content")
		if inner.X-outer.X != want {
			t.Fatalf("padding=%g, want %g", inner.X-outer.X, want)
		}
	}
	check(40)
	opts.Padding = nui.Set(float32(0))
	check(0)
	opts.Padding = nui.Set(float32(12))
	check(12)
	opts.UI = nui.Styles{nui.Root: {PaddingX: nui.Set(float32(0))}}
	check(0)
	opts.Style = func(slot nui.Slot, e ui.Element) {
		if slot == nui.Root {
			e.PaddingX(7)
		}
	}
	check(7)
}

func TestCardResponsivePaddingKeepsContent(t *testing.T) {
	value := "Persistent draft"
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Card(c.Key("card"), th, nui.CardOptions{Title: "Title", Description: "Description", Footer: func() { ui.Text(c, "Footer text") }, Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Header || slot == nui.Body || slot == nui.Footer {
				e.Label(string(slot))
			}
		}}, func() {
			ui.Box(c.Key("marker")).Height(1).FillWidth().Label("Body marker")
			nui.Input(c.Key("draft"), th, &value, nui.InputOptions{Label: "Draft"})
		}).FillWidth()
	}, 320, 320)
	click(t, tt, "Draft")
	for _, width := range []int{320, 639, 640, 1024} {
		tt.SetSize(width, 320)
		want := float32(16)
		if width >= 640 {
			want = 24
		}
		for _, entry := range []struct{ part, text string }{{"header", "Title"}, {"body", "Body marker"}, {"footer", "Footer text"}} {
			outer, inner := bounds(t, tt, entry.part), bounds(t, tt, entry.text)
			if inner.X-outer.X != want {
				t.Fatalf("width=%d %s horizontal padding=%g, want %g", width, entry.part, inner.X-outer.X, want)
			}
			if entry.part == "body" && inner.Y-outer.Y != want {
				t.Fatalf("width=%d body vertical padding=%g, want %g", width, inner.Y-outer.Y, want)
			}
		}
		if value != "Persistent draft" || !tt.Focused("Draft") {
			t.Fatal("responsive card reset draft or focus")
		}
	}
}

func TestCardDescriptionOnlyKeepsTopMargin(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Card(c, th, nui.CardOptions{Description: "Description", Style: func(slot nui.Slot, e ui.Element) {
			if slot == nui.Header {
				e.Label("Header")
			}
		}}, nil)
	}, 320, 100)
	if got := bounds(t, tt, "Description").Y - bounds(t, tt, "Header").Y; got != 20 {
		t.Fatalf("description-only top offset=%g, want 16+4", got)
	}
}

func TestCardHeaderRemovalPreservesBodyEditor(t *testing.T) {
	showHeader, value, changes := true, "Persistent draft", 0
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		opts := nui.CardOptions{Footer: func() { ui.Text(c, "Footer") }}
		if showHeader {
			opts.Title = "Header"
		}
		nui.Card(c.Key("card"), th, opts, func() {
			nui.Input(c.Key("draft"), th, &value, nui.InputOptions{Label: "Draft", OnChange: func(string) { changes++ }})
		})
	}, 320, 240)
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	showHeader = false
	tt.Frame()
	if !tt.Focused("Draft") {
		t.Fatal("removing header discarded body focus")
	}
	tt.Type("Replacement")
	if value != "Replacement" || changes != 1 {
		t.Fatal("header removal discarded editor selection")
	}
	showHeader = true
	tt.Frame()
	if !tt.Focused("Draft") {
		t.Fatal("restoring header discarded body focus")
	}
}

func TestSeparatorAvatarDefaultAndLeadingStyle(t *testing.T) {
	avatar := nui.AvatarOptions{Alt: "Separator avatar"}
	leading := false
	tt := ui.NewTester(func(c *ui.Context) {
		leading = false
		nui.Separator(c, nui.App(c, nui.AppConfig{}), nui.SeparatorOptions{Avatar: &avatar, Style: func(slot nui.Slot, _ ui.Element) {
			if slot == nui.Leading {
				leading = true
			}
		}})
	}, 320, 100)
	if r := bounds(t, tt, "Separator avatar"); r.W != 20 || r.H != 20 || !leading {
		t.Fatalf("default avatar or Leading style mismatch: bounds=%+v leading=%v", r, leading)
	}
	avatar.Size = nui.LG
	tt.Frame()
	if r := bounds(t, tt, "Separator avatar"); r.W != 36 || r.H != 36 {
		t.Fatalf("explicit avatar size ignored: %+v", r)
	}
}

func TestSeparatorPositionKeepsContentFocus(t *testing.T) {
	value, changes := "Persistent draft", 0
	position, orientation := nui.SeparatorCenter, nui.Horizontal
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Separator(c.Key("separator"), th, nui.SeparatorOptions{Position: position, Orientation: orientation, Content: func() {
			nui.Input(c.Key("draft"), th, &value, nui.InputOptions{Label: "Separator draft", OnChange: func(string) { changes++ }}).Width(160)
		}}).Height(160)
	}, 400, 220)
	click(t, tt, "Separator draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	for _, next := range []nui.SeparatorPosition{nui.SeparatorStart, nui.SeparatorEnd, nui.SeparatorCenter} {
		position = next
		tt.Frame()
		if !tt.Focused("Separator draft") {
			t.Fatalf("position %d discarded content focus", next)
		}
	}
	orientation = nui.Vertical
	tt.Frame()
	tt.Type("Replacement")
	if value != "Replacement" || changes != 1 || !tt.Focused("Separator draft") {
		t.Fatal("layout change discarded selection or repeated change notification")
	}
}

func TestSeparatorVerticalLongLabelWraps(t *testing.T) {
	label := "这是一段需要在窄容器中换行的分隔说明文字"
	tt := ui.NewTester(func(c *ui.Context) {
		nui.Separator(c, nui.App(c, nui.AppConfig{}), nui.SeparatorOptions{Label: label, Orientation: nui.Vertical}).Size(100, 200).Label("Separator")
	}, 200, 250)
	root, text := bounds(t, tt, "Separator"), bounds(t, tt, label)
	if text.W > root.W || text.H <= 20 || text.X < root.X || text.X+text.W > root.X+root.W {
		t.Fatalf("vertical label did not wrap within root: root=%+v text=%+v", root, text)
	}
}

func TestUserWithoutAvatarShowsNone(t *testing.T) {
	avatar := nui.AvatarOptions{}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(10).Children(func() {
			nui.User(c, th, nui.UserOptions{Name: "Lin Chen", Description: "Admin", Avatar: avatar})
		})
	}, 300, 100)
	// The avatar would take the name as its Alt, so measure the description.
	plain := bounds(t, tt, "Admin").X
	avatar = nui.AvatarOptions{Text: "LC"}
	tt.Frame()
	if with := bounds(t, tt, "Admin").X; plain != 10 || with <= plain {
		t.Fatalf("name at %v without an avatar and %v with one", plain, with)
	}
}

func TestEmptyCardAndBadgeParts(t *testing.T) {
	footer := false
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Column(c).Padding(20).AlignItems(ui.Start).Children(func() {
			o := nui.CardOptions{Title: "Only"}
			if footer {
				o.Footer = func() { ui.Text(c, "Foot") }
			}
			nui.Card(c, th, o, nil).Width(240)
			ui.Text(c, "After card")
			ui.Row(c).Children(func() {
				nui.Badge(c, th, "", nui.BadgeOptions{Leading: lucide.Check()})
				ui.Text(c, "After badge")
			})
		})
	}, 400, 400)
	// Header padding 16 + the title line + 16; no body region or trailing divider.
	header := bounds(t, tt, "Only").H + 32
	if got := bounds(t, tt, "After card").Y - 20; got != header {
		t.Fatalf("card without body is %v DIP tall, want its %v DIP header", got, header)
	}
	// Automatic square padding: 4 + 16 DIP icon + 4, with no label gap.
	if got := bounds(t, tt, "After badge").X - 20; got != 24 {
		t.Fatalf("icon-only badge is %v DIP wide, want 24", got)
	}
	footer = true
	tt.Frame()
	// The header, a single divider, and the footer's padded line.
	want := header + 1 + bounds(t, tt, "Foot").H + 32
	if got := bounds(t, tt, "After card").Y - 20; got != want {
		t.Fatalf("card with header and footer but no body is %v DIP tall, want %v", got, want)
	}
}

func TestNoticeCloseButtonsKeepContrastOnHover(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(16).Gap(16).Children(func() {
			nui.Banner(c, th, &open, nui.BannerOptions{Title: "Release notes", CloseLabel: "Close banner"})
			nui.Alert(c, th, nui.AlertOptions{Title: "Saved", OnClose: func() {}})
		})
	}, 500, 260)
	th := nui.Light()
	elevated := rgba(th.Elevated)
	for _, label := range []string{"Close banner", "Dismiss Saved"} {
		r := bounds(t, tt, label)
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Advance(time.Second) // Let the hover color transition finish.
		// The button's corner holds no icon stroke; it shows only the hover surface.
		got := tt.Image().RGBAAt(int(r.X)+2, int(r.Y)+2)
		if got == elevated || got.G < got.R+100 {
			t.Errorf("%s hover surface %v hides the inverted icon on the primary color", label, got)
		}
	}
}

func TestSmallRadiusTokens(t *testing.T) {
	same := func(t *testing.T, name string, build func(c *ui.Context, th nui.Theme, explicit bool)) {
		t.Helper()
		render := func(explicit bool) []byte {
			tt := ui.NewTester(func(c *ui.Context) {
				th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
				ui.Column(c).Padding(10).Children(func() { build(c, th, explicit) })
			}, 200, 80)
			return tt.Image().Pix
		}
		if !slices.Equal(render(false), render(true)) {
			t.Errorf("%s default radius is not Nuxt's rounded-sm (4)", name)
		}
	}
	four := nui.Set(float32(4))
	same(t, "Checkbox", func(c *ui.Context, th nui.Theme, explicit bool) {
		on := true
		o := nui.CheckboxOptions{Label: "Box"}
		if explicit {
			o.UI = nui.Styles{nui.Indicator: {Radius: four}}
		}
		nui.Checkbox(c, th, &on, o)
	})
	for _, size := range []nui.Size{nui.XS, nui.SM} {
		same(t, "Badge", func(c *ui.Context, th nui.Theme, explicit bool) {
			o := nui.BadgeOptions{Size: size}
			if explicit {
				o.UI = nui.Styles{nui.Root: {Radius: four}}
			}
			nui.Badge(c, th, "New", o)
		})
	}
	same(t, "Kbd", func(c *ui.Context, th nui.Theme, explicit bool) {
		o := nui.KbdOptions{}
		if explicit {
			o.UI = nui.Styles{nui.Label: {Radius: four}}
		}
		nui.Kbd(c, th, []string{"K"}, o)
	})
}

func TestTitlesUseNuxtsPageSize(t *testing.T) {
	open := true
	collapsed := false
	drawer := nui.DrawerState{Open: true}
	// Containers named after their title come first; rename them or the heading itself.
	rename := func(slot nui.Slot, name string) func(nui.Slot, ui.Element) {
		return func(s nui.Slot, e ui.Element) {
			if s == slot {
				e.Label(name)
			}
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		ui.Row(c).Children(func() {
			nui.Sidebar(c, th, &collapsed, nui.SidebarOptions{Title: "Side title", Style: rename(nui.Root, "Sidebar region")}, nil)
			ui.Column(c).Padding(12).Children(func() {
				nui.Card(c, th, nui.CardOptions{Title: "Card title"}, nil).Width(240)
			})
		})
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Modal title", Style: rename(nui.Label, "Modal heading")}, nil)
	}, 900, 600)
	tt.Advance(time.Second)
	for _, title := range []string{"Side title", "Card title", "Modal heading"} {
		if h := bounds(t, tt, title).H; h != 24 {
			t.Errorf("%s line is %v DIPs, want the 16/24 page size", title, h)
		}
	}
	open = false
	tt2 := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{})
		nui.Drawer(c, th, &drawer, nui.DrawerOptions{Title: "Drawer title", Style: rename(nui.Label, "Drawer heading")}, nil)
	}, 600, 600)
	tt2.Advance(time.Second)
	if h := bounds(t, tt2, "Drawer heading").H; h != 24 {
		t.Errorf("Drawer title line is %v DIPs, want 24", h)
	}
}

func TestButtonLinkAndBlockRecipe(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			nui.Button(c, th, "Docs", nui.ButtonOptions{Variant: nui.LinkVariant})
			nui.Button(c, th, "Continue", nui.ButtonOptions{Block: true, Trailing: lucide.ArrowRight(), AccessibleLabel: "Wide"}).Width(300)
		})
	}, 400, 200)
	r := bounds(t, tt, "Docs")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	// The hover color changes, but no underline appears below the text.
	text := bounds(t, tt, "Docs")
	under := ui.Rect{X: text.X, Y: text.Y + text.H - 3, W: text.W, H: 3}
	if countWhere(tt.Image(), under, func(c color.RGBA) bool { return c.R < 200 }) != 0 {
		t.Fatal("the link button is underlined on hover")
	}
	wide, label := bounds(t, tt, "Wide"), bounds(t, tt, "Continue")
	// Label centered in the remaining space; the icon pinned to the end padding.
	icon := ui.Rect{X: wide.X + wide.W - 10 - 20, Y: wide.Y + 6, W: 20, H: 20}
	if countWhere(tt.Image(), icon, func(c color.RGBA) bool { return c.R > 200 && c.G > 200 && c.B > 200 && c != rgba(nui.Light().Primary) }) == 0 || label.X+label.W > icon.X-20 {
		t.Fatalf("block trailing icon is not at the end: button %v label %v", wide, label)
	}
}

func TestSkeletonEmptyAndKbdRecipes(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		th := nui.App(c, nui.AppConfig{Mode: nui.LightMode})
		ui.Column(c).Padding(20).Gap(12).AlignItems(ui.Start).Children(func() {
			nui.Skeleton(c, th, nui.SkeletonOptions{Animate: nui.Set(false)})
			nui.Empty(c, th, nui.EmptyOptions{Title: "No projects", Description: "Create one to start.", Icon: lucide.Folder()}).Width(300)
			nui.Kbd(c, th, []string{"tab", "k", "pageup"}, nui.KbdOptions{Platform: "linux"})
		})
	}, 500, 500)
	th := nui.Light()
	skeleton := bounds(t, tt, "Loading…")
	if c := tt.Image().RGBAAt(int(skeleton.X+skeleton.W/2), int(skeleton.Y+skeleton.H/2)); c != rgba(th.Elevated) {
		t.Fatalf("skeleton is %v, want elevated", c)
	}
	title, description := bounds(t, tt, "No projects"), bounds(t, tt, "Create one to start.")
	if description.Y-(title.Y+title.H) != 8 {
		t.Fatalf("empty title to description gap %v, want 8", description.Y-(title.Y+title.H))
	}
	// The icon sits on an elevated 40 DIP circle above the title.
	if c := tt.Image().RGBAAt(int(title.X+title.W/2)-12, int(title.Y)-16-20); c != rgba(th.Elevated) {
		t.Fatalf("no elevated circle behind the empty icon: %v", c)
	}
	for _, key := range []string{"⇥", "K", "⇞"} {
		if _, found := tt.Find(key); !found {
			t.Errorf("Kbd does not show %q: %v", key, tt.Texts())
		}
	}
}
