package nui_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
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

// level is a motion level a test runs at: the desktop asking for less
// motion, the theme's Motion.Reduce, or animations off.
type level struct {
	name                 string
	desktop, reduce, off bool
}

var (
	levelFull    = level{name: "full"}
	motionLevels = []level{levelFull, {name: "reduced-desktop", desktop: true}, {name: "reduced-theme", reduce: true}, {name: "off", off: true}}
)

func (l level) reduced() bool { return l.desktop || l.reduce }

// tester runs view at the level, in a light theme, in a padded column of a
// w by h window.
func (l level) tester(t *testing.T, view func(th nui.Theme), w, h float32) *ui.Tester {
	t.Helper()
	light := nui.Light()
	light.Motion.Reduce = l.reduce
	return tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode, Light: light, Dark: nui.Dark(), DisableAnimations: l.off})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8), s.Gap(8)).Children(func() { view(th) })
	}, w, h, ui.TesterOptions{ReduceMotion: l.desktop})
}

// inkSpan returns where pixels near c start and end along the middle of
// r, across it or down it when vertical, and how many there are.
func inkSpan(im *image.RGBA, r ui.Rect, c s.Color, vertical bool) (first, last, n int) {
	first, last = -1, -1
	length := int(r.W)
	if vertical {
		length = int(r.H)
	}
	near := func(p color.RGBA) bool {
		d := func(a, b uint8) bool { return math.Abs(float64(a)-float64(b)) <= 40 }
		return d(p.R, c.R) && d(p.G, c.G) && d(p.B, c.B)
	}
	for i := range length {
		x, y := int(r.X)+i, int(r.Y+r.H/2)
		if vertical {
			x, y = int(r.X+r.W/2), int(r.Y)+i
		}
		if near(im.RGBAAt(x, y)) {
			if first < 0 {
				first = i
			}
			last, n = i, n+1
		}
	}
	return first, last, n
}

// idle fails t when tt paints or asks for a frame as its clock advances by d.
func idle(t *testing.T, tt *ui.Tester, d time.Duration, what string) {
	t.Helper()
	before := tt.Stats()
	tt.Advance(d)
	after := tt.Stats()
	if after.Frames != before.Frames || after.Bindings != before.Bindings || tt.FrameRequested() {
		t.Fatalf("%s: %d frames and %d bindings in %v (requested=%v)", what, after.Frames-before.Frames, after.Bindings-before.Bindings, d, tt.FrameRequested())
	}
}

func TestProgressDirectionAndSegmentClamping(t *testing.T) {
	vert, inverted := ui.NewSignal(false), ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		ui.Column().Style(s.Width(200)).Children(func() {
			nui.Progress(th, 25, func() nui.ProgressOptions {
				return nui.ProgressOptions{Label: "Progress", Vertical: vert.Get(), Inverted: inverted.Get()}
			})
		})
	}, 300, 200)
	label := "Progress"
	sample := func(x, y float32) color.RGBA {
		r := bounds(t, tt, label)
		return pixel(tt, ui.Point{X: r.X + x, Y: r.Y + y})
	}
	fill, empty := sample(20, 1), sample(180, 1)
	if fill == empty {
		t.Fatal("the progress has no distinct fill")
	}
	set := func(v, i bool) {
		vert.Set(v)
		inverted.Set(i)
		tt.Frame()
	}
	set(false, true)
	if sample(20, 1) != empty || sample(180, 1) != fill {
		t.Fatal("an inverted horizontal bar does not fill from the end")
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if sample(20, 1) != fill || sample(180, 1) != empty {
		t.Fatal("an inverted bar right to left does not fill from the left")
	}
	tt.SetDirection(ui.LeftToRight)
	set(true, false)
	if sample(1, 20) != fill || sample(1, 140) != empty {
		t.Fatal("a vertical bar does not fill from the top")
	}
	set(true, true)
	if sample(1, 20) != empty || sample(1, 140) != fill {
		t.Fatal("an inverted vertical bar does not fill from the bottom")
	}
	clean(t, tt)

	label = "Segments"
	tt = tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		ui.Column().Style(s.Width(200)).Children(func() {
			nui.ProgressGroup(th, []nui.ProgressSegment{{ID: "a", Label: "First", Value: 300, Color: nui.Primary}, {ID: "b", Label: "Second", Value: 100, Color: nui.Secondary}},
				nui.ProgressGroupOptions{Label: "Segments", Max: nui.Set(200.0)})
		})
	}, 300, 200)
	if !tt.HasExactText("100%") || !tt.HasExactText("50%") {
		t.Fatalf("the legend's percentages are not clamped: %v", tt.Texts())
	}
	first, second := sample(20, 2), sample(180, 2)
	if sample(0, 0) == first {
		t.Fatal("a segment escaped the rounded track")
	}
	if first == second || sample(150, 2) != second {
		t.Fatal("the segments were not clamped one by one before shrinking")
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if sample(20, 2) != second || sample(180, 2) != first {
		t.Fatal("the segments are not mirrored right to left")
	}
	clean(t, tt)
}

// The Button, Badge and Kbd halves are TestNeutralSolidUsesInvertedBackground
// in display_test.go.
func TestNeutralSolidAlertUsesInvertedBackground(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		tk := nui.Light()
		tk.InvertedBackground = s.Hex("#7e22ce")
		tk.HighContrast = highContrast
		tk.Motion.Reduce = true
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{Mode: nui.LightMode, Light: tk})
			ui.Column().Style(s.Padding(16)).Children(func() {
				nui.Alert(th, nui.AlertOptions{Title: "Alert", Color: nui.Neutral, Variant: nui.Solid})
			})
		}, 300, 260)
		r := bounds(t, tt, "Alert")
		if got := pixel(tt, ui.Point{X: r.X + 2, Y: r.Y + r.H/2}); got != rgba(tk.InvertedBackground) {
			t.Errorf("highContrast=%v: the alert is %v, want %v", highContrast, got, rgba(tk.InvertedBackground))
		}
		clean(t, tt)
	}
}

// The actions keep their focus and selection as the icon, the title and
// the orientation change around them.
func TestAlertChangesPreserveActionEditor(t *testing.T) {
	showIcon, horizontal, showTitle := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	draft := ui.NewSignal("Persistent draft")
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Alert(th, func() nui.AlertOptions {
			o := nui.AlertOptions{Description: "Description", Actions: func() {
				ui.TextInput(draft).Label("Alert draft").Style(s.Width(150))
			}}
			if showIcon.Get() {
				o.Icon = lucide.Info()
			}
			if showTitle.Get() {
				o.Title = "Title"
			}
			if horizontal.Get() {
				o.Orientation = nui.Set(nui.Horizontal)
			}
			return o
		})
	}, 500, 220)
	click(t, tt, "Alert draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	for _, flag := range []*ui.Signal[bool]{showIcon, horizontal, showTitle, horizontal, showIcon} {
		if n := made(tt, func() { flag.Set(!flag.Peek()) }); n > 4 {
			t.Errorf("a change made %d nodes", n)
		}
		if !tt.Focused("Alert draft") {
			t.Fatalf("a change lost the action's focus: icon=%v horizontal=%v title=%v", showIcon.Peek(), horizontal.Peek(), showTitle.Peek())
		}
	}
	tt.Type("Replacement")
	if draft.Peek() != "Replacement" {
		t.Fatalf("the changes lost the selection: %q", draft.Peek())
	}
	clean(t, tt)
}

func TestAlertEmptyTextActionsKeepTopMargin(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Alert(th, nui.AlertOptions{Actions: func() { ui.Text("Action content") }, OnClose: func() {}}).Label("Alert")
	}, 320, 150)
	if got := bounds(t, tt, "Action content").Y - bounds(t, tt, "Alert").Y; got != 26 {
		t.Fatalf("the actions of an alert with no text are %g DIPs down, want its padding 16 and margin 10", got)
	}
	clean(t, tt)
}

func TestAlertActionsSlot(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Alert(th, nui.AlertOptions{Title: "Alert", Actions: func() {
			named(ui.Box().Style(s.Width(10), s.Height(10)), "First")
			named(ui.Box().Style(s.Width(10), s.Height(10)), "Second")
		}, Decoration: nui.Decoration{Slots: nui.Slots{nui.Actions: s.Gap(17)}}})
	}, 320, 150)
	a, b := bounds(t, tt, "First"), bounds(t, tt, "Second")
	if b.X-a.X-a.W != 17 {
		t.Fatalf("the Actions slot's gap did not apply: %+v, %+v", a, b)
	}
	clean(t, tt)
}

// An avatar replaces the icon, 44 DIPs unless sized; clearing it brings
// the 20 DIP icon back. The title starts after the leading part and the
// root's 10 DIP gap.
func TestAlertAvatarPriorityAndSize(t *testing.T) {
	av := ui.NewSignalFunc(&nui.AvatarOptions{Alt: "Ada Lovelace"}, nil)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		named(nui.Alert(th, func() nui.AlertOptions {
			return nui.AlertOptions{Title: "Alert title", Icon: lucide.Info(), Avatar: av.Get()}
		}), "Alert")
	}, 320, 150)
	leading := func() float32 { return bounds(t, tt, "Alert title").X - bounds(t, tt, "Alert").X - 16 - 10 }
	if r := bounds(t, tt, "Ada Lovelace"); r.W != 44 || r.H != 44 || !tt.HasExactText("AL") || leading() != 44 {
		t.Fatalf("the default avatar did not replace the icon at 44 DIPs: %+v", r)
	}
	av.Set(&nui.AvatarOptions{Alt: "Ada Lovelace", Size: nui.SM})
	tt.Frame()
	if r := bounds(t, tt, "Ada Lovelace"); r.W != 28 || r.H != 28 {
		t.Fatalf("the avatar's size was ignored: %+v", r)
	}
	av.Set(nil)
	tt.Frame()
	if _, ok := tt.AccessNamed("Ada Lovelace"); ok || tt.HasExactText("AL") || leading() != 20 {
		t.Fatalf("clearing the avatar did not bring the 20 DIP icon back: %g", leading())
	}
	clean(t, tt)
}

// The close button takes the app's options, without changing them, and
// calls OnClose once for each activation, leaving the alert shown; disabled
// or loading, it calls nothing.
func TestAlertCloseConfigurationAndNotifications(t *testing.T) {
	count := 0
	custom := nui.ButtonOptions{AccessibleLabel: "Custom close", Size: nui.XL, Color: nui.Error, Variant: nui.Outline}
	closeOpts := ui.NewSignalFunc(custom, nil)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Alert(th, func() nui.AlertOptions {
			c := closeOpts.Get()
			return nui.AlertOptions{Title: "Alert", Close: &c, CloseIcon: lucide.ArrowRight(), OnClose: func() { count++ }}
		})
	}, 320, 150)
	if r := bounds(t, tt, "Custom close"); r.W != 24 || r.H != 24 || custom.Slots != nil || custom.Leading != nil {
		t.Fatalf("the close options were not applied, or were changed: %+v, %+v", r, custom)
	}
	click(t, tt, "Custom close")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if count != 3 || !tt.HasExactText("Alert") {
		t.Fatalf("closing called OnClose %d times, or hid the alert", count)
	}
	for _, change := range []func(*nui.ButtonOptions){func(o *nui.ButtonOptions) { o.Disabled = true }, func(o *nui.ButtonOptions) { o.Disabled, o.Loading = false, true }} {
		next := custom
		change(&next)
		closeOpts.Set(next)
		tt.Frame()
		click(t, tt, "Custom close")
		tt.Key(0, ui.KeyEnter)
		if count != 3 {
			t.Fatalf("a disabled or loading close button called OnClose: %d", count)
		}
	}
	clean(t, tt)
}

func TestAlertCloseIconChangesRenderedOutput(t *testing.T) {
	icon := ui.NewSignalFunc(lucide.X(), nil)
	leading := ui.NewSignalFunc[*ui.SVG](nil, nil)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Alert(th, func() nui.AlertOptions {
			return nui.AlertOptions{Title: "Alert", CloseIcon: icon.Get(), Close: &nui.ButtonOptions{Leading: leading.Get()}}
		})
	}, 320, 100)
	before := bytes.Clone(tt.Image().Pix)
	icon.Set(lucide.ArrowRight())
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("CloseIcon did not change the icon")
	}
	leading.Set(lucide.Info())
	tt.Frame()
	before = bytes.Clone(tt.Image().Pix)
	icon.Set(lucide.X())
	tt.Frame()
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("CloseIcon replaced the Close options' Leading")
	}
	clean(t, tt)
}

// In a narrow window, in both directions and orientations, the parts stay
// inside the alert's padding; beside the body, the actions and the close
// button are 6 DIPs apart.
func TestAlertNarrowLayoutAndDirection(t *testing.T) {
	const title = "需要复查的项目"
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, orientation := range []nui.Orientation{nui.Vertical, nui.Horizontal} {
			t.Run(fmt.Sprintf("%v/%v", direction, orientation), func(t *testing.T) {
				tt := tester(t, func() {
					th := nui.App(nui.DefaultApp())
					nui.Alert(th, nui.AlertOptions{Title: title, Description: "这里是一段较长的中文说明，用于验证提示组件在窄窗口中能够正常换行。", Icon: lucide.Info(),
						Orientation: nui.Set(orientation), OnClose: func() {}, Actions: func() {
							nui.Button(th, "Review", nui.ButtonOptions{Size: nui.XS})
							nui.Button(th, "Later", nui.ButtonOptions{Size: nui.XS})
						}}).Label("Alert")
				}, 320, 500)
				tt.SetDirection(direction)
				tt.Frame()
				outer := bounds(t, tt, "Alert")
				for _, label := range []string{title, "Review", "Later", "Dismiss " + title} {
					r := bounds(t, tt, label)
					if r.X < outer.X+16 || r.X+r.W > outer.X+outer.W-16 || r.Y < outer.Y+16 || r.Y+r.H > outer.Y+outer.H-16 {
						t.Fatalf("%s is outside the padded alert: %+v in %+v", label, r, outer)
					}
				}
				if orientation == nui.Horizontal {
					last, close := bounds(t, tt, "Later"), bounds(t, tt, "Dismiss "+title)
					gap := close.X - last.X - last.W
					if direction == ui.RightToLeft {
						gap = last.X - close.X - close.W
					}
					if gap != 6 {
						t.Fatalf("the actions and the close button are %g DIPs apart, want 6", gap)
					}
				}
				clean(t, tt)
			})
		}
	}
}

// The leading icon lines up with the title in a vertical alert, and is
// centred in a horizontal one, as it follows the orientation in place.
func TestAlertIconAlignsWithTheOrientation(t *testing.T) {
	orientation := ui.NewSignal(nui.Vertical)
	tt := tester(t, func() {
		th := nui.Fixed(nui.Light())
		nui.Alert(th, func() nui.AlertOptions {
			return nui.AlertOptions{Title: "Saved", Description: "Ready to review", Icon: lucide.Info(), Orientation: nui.Set(orientation.Get()), Actions: func() { ui.Text("Act") }}
		}).Label("Alert")
	}, 400, 200)
	// iconTop is the first row the white icon paints in the alert's
	// leading column.
	iconTop := func() float32 {
		r, im := bounds(t, tt, "Alert"), tt.Image()
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X + 16); x < int(r.X+36); x++ {
				if c := im.RGBAAt(x, y); c.R > 200 && c.G > 200 && c.B > 200 {
					return float32(y) - r.Y
				}
			}
		}
		t.Fatal("no icon")
		return 0
	}
	if top := iconTop(); top > 20 {
		t.Fatalf("the icon of a vertical alert starts %g DIPs down, not beside the title", top)
	}
	orientation.Set(nui.Horizontal)
	tt.Frame()
	r := bounds(t, tt, "Alert")
	if top := iconTop(); math.Abs(float64(top+10-r.H/2)) > 2 {
		t.Fatalf("the icon of a horizontal alert starts %g DIPs down in %g, not centred", top, r.H)
	}
	clean(t, tt)
}

// A Link activates from the keyboard, a Button in a disabled parent does
// not activate, and an alert's close button lets the app hide it. The Chip
// and User halves are TestChipHostAndUserFromTheKeyboard.
func TestKeyboardActionsDisabledParentAndAlertClose(t *testing.T) {
	links, blocked, notice := ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Padding(16), s.Gap(16), s.Align(s.Start)).Children(func() {
			nui.Link(th, "Documentation", nui.LinkOptions{}).OnClick(func() { links.Set(links.Peek() + 1) })
			ui.Column().Disabled(true).Children(func() {
				nui.Button(th, "Blocked", nui.ButtonOptions{}).OnClick(func() { blocked.Set(blocked.Peek() + 1) })
			})
			ui.Show(notice.Get, func() {
				nui.Alert(th, nui.AlertOptions{Title: "Saved", OnClose: func() { notice.Set(false) }})
			})
		})
	}, 400, 360)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Documentation") {
		t.Fatal("the link is not keyboard focusable")
	}
	tt.Key(0, ui.KeyEnter)
	if links.Peek() != 1 {
		t.Fatalf("Enter activated the link %d times", links.Peek())
	}
	click(t, tt, "Blocked")
	if blocked.Peek() != 0 {
		t.Fatal("a button in a disabled parent activated")
	}
	click(t, tt, "Dismiss Saved")
	if notice.Peek() || tt.HasText("Saved") {
		t.Fatal("the close button did not let the app hide the alert")
	}
	clean(t, tt)
}

// structural "Alert description changes": a shown alert is silent; a
// change of its description, or its title, is read once.
func TestFeedbackStatusesReadChangesOnce(t *testing.T) {
	shown, title, description := ui.NewSignal(false), ui.NewSignal("Sync"), ui.NewSignal("Saving drafts")
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Text("Page")
			ui.Show(shown.Get, func() {
				nui.Alert(th, func() nui.AlertOptions { return nui.AlertOptions{Title: title.Get(), Description: description.Get()} })
			})
		})
	}, 900, 300)
	tt.UseScreenReader()
	tt.Frame()
	heard := func(step string, want ...string) {
		t.Helper()
		got, alerts := tt.Announcements(), tt.Alerts()
		if len(alerts) != 0 || len(got) != len(want) {
			t.Fatalf("%s: read %q and alerted %q, want %d reading", step, got, alerts, len(want))
		}
		for i, w := range want {
			if !strings.Contains(got[i], w) {
				t.Fatalf("%s: read %q, want it to say %q", step, got, w)
			}
		}
	}
	heard("before")
	shown.Set(true)
	tt.Frame()
	heard("first show")
	if a, ok := tt.AccessByRole(ui.RoleStatus, "Sync"); !ok || a.Name != "Sync" {
		t.Fatalf("no status named Sync: %+v", tt.AccessAll())
	}
	tt.Frame()
	heard("an unchanged frame")
	description.Set("All drafts saved")
	tt.Frame()
	heard("the description's change", "All drafts saved")
	tt.Frame()
	heard("a frame after the change")
	title.Set("Sync paused")
	tt.Frame()
	heard("the title's change", "Sync paused")
	tt.Frame()
	heard("a frame after the title's change")
	clean(t, tt)
}

func TestEmptyResponsivePadding(t *testing.T) {
	tt := tester(t, func() {
		named(nui.Empty(nui.App(nui.DefaultApp()), nui.EmptyOptions{Title: "Empty title"}), "Empty root")
	}, 500, 200)
	for _, c := range []struct{ width, padding float32 }{{500, 16}, {800, 24}, {1100, 32}} {
		if n := made(tt, func() { tt.Resize(c.width, 200) }); n != 0 {
			t.Errorf("width %g: resizing made %d nodes", c.width, n)
		}
		if got := bounds(t, tt, "Empty title").Y - bounds(t, tt, "Empty root").Y; got != c.padding {
			t.Fatalf("width %g: top padding %g, want %g", c.width, got, c.padding)
		}
	}
	clean(t, tt)
}

// The avatar follows the size, unless its own is set; Leading replaces the
// avatar alone, and Header the whole header, as Body replaces the actions.
func TestEmptyAvatarSizeAndHeaderOverrides(t *testing.T) {
	avSize := ui.NewSignal(nui.SizeDefault)
	header, leading, body := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	clicks := 0
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Empty(th, func() nui.EmptyOptions {
			o := nui.EmptyOptions{Title: "Default title", Avatar: &nui.AvatarOptions{Text: "AU", Alt: "Empty avatar", Size: avSize.Get()}, Size: nui.XL,
				Actions: func() { nui.Button(th, "Default action", nui.ButtonOptions{}).OnClick(func() { clicks++ }) },
				Footer:  func() { ui.Text("Custom footer") },
			}
			if header.Get() {
				o.Header = func() { ui.Text("Custom header") }
			}
			if leading.Get() {
				o.Leading = func() { ui.Text("Custom leading") }
			}
			if body.Get() {
				o.Body = func() { nui.Button(th, "Custom action", nui.ButtonOptions{}).OnClick(func() { clicks++ }) }
			}
			return o
		})
	}, 500, 360)
	if r := bounds(t, tt, "Empty avatar"); r.W != 48 || r.H != 48 {
		t.Fatalf("an XL empty state's avatar: %+v", r)
	}
	avSize.Set(nui.XS)
	tt.Frame()
	if r := bounds(t, tt, "Empty avatar"); r.W != 24 || r.H != 24 {
		t.Fatalf("the avatar's own size was ignored: %+v", r)
	}
	leading.Set(true)
	tt.Frame()
	if !tt.HasExactText("Custom leading") || !tt.HasExactText("Default title") || tt.HasExactText("AU") {
		t.Fatal("Leading did not replace the avatar alone")
	}
	header.Set(true)
	body.Set(true)
	tt.Frame()
	if !tt.HasExactText("Custom header") || !tt.HasExactText("Custom footer") || tt.HasExactText("Custom leading") || tt.HasExactText("Default title") || tt.HasExactText("Default action") {
		t.Fatalf("Header or Body did not take precedence: %v", tt.Texts())
	}
	click(t, tt, "Custom action")
	if clicks != 1 {
		t.Fatalf("the custom action ran %d times", clicks)
	}
	clean(t, tt)
}

func TestEmptyHeaderChangeKeepsActionFocus(t *testing.T) {
	showTitle := ui.NewSignal(false)
	draft := ui.NewSignal("Original")
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Empty(th, func() nui.EmptyOptions {
			o := nui.EmptyOptions{Actions: func() { ui.TextInput(draft).Label("Empty action draft").Style(s.Width(180)) }}
			if showTitle.Get() {
				o.Title = "Empty title"
			}
			return o
		})
	}, 400, 260)
	click(t, tt, "Empty action draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	showTitle.Set(true)
	tt.Frame()
	if !tt.Focused("Empty action draft") {
		t.Fatal("adding the header lost the action's focus")
	}
	tt.Type("Replacement")
	if draft.Peek() != "Replacement" {
		t.Fatalf("adding the header lost the action's selection: %q", draft.Peek())
	}
	clean(t, tt)
}

// The Leading slot colors the loading icon.
func TestEmptyLoadingColorUsesLeadingSlot(t *testing.T) {
	red := s.Hex("#dc2626")
	tk := nui.Light()
	tk.Motion.Disabled = true
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode, Light: tk})
		nui.Empty(th, nui.EmptyOptions{Loading: true, LoadingIcon: lucide.Check(), Decoration: nui.Decoration{Slots: nui.Slots{nui.Leading: s.TextColor(red)}}})
	}, 240, 180)
	if countWhere(tt.Image(), ui.Rect{W: 240, H: 180}, func(c color.RGBA) bool { return near(c, rgba(red), 24) }) == 0 {
		t.Fatal("the loading icon ignored the Leading slot")
	}
	clean(t, tt)
}

func TestEmptyFooterKeepsFocusWhenActionsAreAdded(t *testing.T) {
	showActions := ui.NewSignal(false)
	draft := ui.NewSignal("Original")
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Empty(th, func() nui.EmptyOptions {
			o := nui.EmptyOptions{Footer: func() { ui.TextInput(draft).Label("Footer draft").Style(s.Width(180)) }}
			if showActions.Get() {
				o.Actions = func() { nui.Button(th, "Action", nui.ButtonOptions{}) }
			}
			return o
		})
	}, 400, 260)
	click(t, tt, "Footer draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	showActions.Set(true)
	tt.Frame()
	if !tt.Focused("Footer draft") {
		t.Fatal("adding actions lost the footer's focus")
	}
	tt.Type("Replacement")
	if draft.Peek() != "Replacement" {
		t.Fatalf("adding actions lost the footer's selection: %q", draft.Peek())
	}
	clean(t, tt)
}

// An Empty's loading icon turns at Full and Reduced and stands still at
// Off.
func TestEmptyLoadingSpinsUnlessOff(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			tt := l.tester(t, func(th nui.Theme) {
				nui.Empty(th, nui.EmptyOptions{Loading: true})
			}, 240, 180)
			before := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if turned := !bytes.Equal(before, tt.Image().Pix); turned == l.off {
				t.Fatalf("the loading icon turned=%v at %s", turned, l.name)
			}
			if l.off {
				idle(t, tt, time.Second, "a loading Empty at Off")
			}
			clean(t, tt)
		})
	}
}

// A later Style's radius beats the Root slot's.
func TestSkeletonStyleRadiusOverridesSlot(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			nui.Skeleton(th, nui.SkeletonOptions{Width: nui.Set(float32(40)), Height: nui.Set(float32(40)), Animate: nui.Set(false),
				Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Radius(20)}}}).Style(s.Radius(0))
		})
	}, 100, 100)
	r := bounds(t, tt, "Loading…")
	if got := pixel(tt, ui.Point{X: r.X + 1, Y: r.Y + 1}); got != rgba(nui.Light().Elevated) {
		t.Fatalf("the Style's radius did not beat the slot's: corner %v", got)
	}
	clean(t, tt)
}

func TestSkeletonExplicitZeroAndTransparentBackground(t *testing.T) {
	w, h := ui.NewSignal(float32(0)), ui.NewSignal(float32(16))
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		named(ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Start)), "Skeleton layout").Children(func() {
			nui.Skeleton(th, func() nui.SkeletonOptions {
				return nui.SkeletonOptions{Width: nui.Set(w.Get()), Height: nui.Set(h.Get()), Animate: nui.Set(false), Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Background(s.Transparent)}}}
			})
			ui.Box().Style(s.Width(4), s.Height(4))
		})
	}, 200, 100)
	if r := bounds(t, tt, "Skeleton layout"); r.W != 4 || r.H != 20 {
		t.Fatalf("an explicit zero width was replaced: %+v", r)
	}
	w.Set(80)
	h.Set(0)
	tt.Frame()
	if r := bounds(t, tt, "Skeleton layout"); r.W != 80 || r.H != 4 {
		t.Fatalf("an explicit zero height was replaced: %+v", r)
	}
	h.Set(20)
	tt.Frame()
	r := bounds(t, tt, "Loading…")
	if got := pixel(tt, ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}); got != rgba(nui.Light().Background) {
		t.Fatalf("the transparent background was not kept: %v", got)
	}
	clean(t, tt)
}

func TestSkeletonThemesAndParentWidth(t *testing.T) {
	for name, mode := range map[string]nui.Mode{"light": nui.LightMode, "dark": nui.DarkMode} {
		t.Run(name, func(t *testing.T) {
			var th nui.Theme
			tt := tester(t, func() {
				th = nui.App(nui.AppConfig{Mode: mode})
				ui.Column().Style(s.Width(100), s.Padding(8)).Children(func() {
					nui.Skeleton(th, nui.SkeletonOptions{Animate: nui.Set(false)}).Style(s.Width(s.Fill))
				})
			}, 180, 80)
			tt.SetPreferences(ui.Preferences{TextScale: 1.5})
			tt.Frame()
			r := bounds(t, tt, "Loading…")
			if r.W != 84 || r.H != 24 {
				t.Fatalf("the parent's width or the text scale: %+v", r)
			}
			if got := pixel(tt, ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}); got != rgba(th.Get().Elevated) {
				t.Fatalf("the skeleton is %v, want %v", got, th.Get().Elevated)
			}
			clean(t, tt)
		})
	}
}

func TestSkeletonAndEmptyRecipes(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		ui.Column().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
			nui.Skeleton(th, nui.SkeletonOptions{Animate: nui.Set(false)})
			nui.Empty(th, nui.EmptyOptions{Title: "No projects", Description: "Create one to start.", Icon: lucide.Folder()}).Style(s.Width(300))
		})
	}, 500, 500)
	tk := nui.Light()
	skeleton := bounds(t, tt, "Loading…")
	if skeleton.W != 160 || skeleton.H != 16 || pixel(tt, ui.Point{X: skeleton.X + skeleton.W/2, Y: skeleton.Y + skeleton.H/2}) != rgba(tk.Elevated) {
		t.Fatalf("the skeleton is %+v, not elevated", skeleton)
	}
	title, description := bounds(t, tt, "No projects"), bounds(t, tt, "Create one to start.")
	if description.Y-(title.Y+title.H) != 8 {
		t.Fatalf("the title and description are %g apart, want 8", description.Y-(title.Y+title.H))
	}
	if a, ok := tt.AccessByRole(ui.RoleHeading, "No projects"); !ok || a.Level != 2 {
		t.Fatalf("the title is no level 2 heading: %+v", a)
	}
	// The icon sits on an elevated 40 DIP circle, 16 DIPs above the title.
	if c := pixel(tt, ui.Point{X: title.X + title.W/2 - 12, Y: title.Y - 16 - 20}); c != rgba(tk.Elevated) {
		t.Fatalf("no elevated circle behind the icon: %v", c)
	}
	clean(t, tt)
}

func TestProgressNeutralUsesInvertedBackground(t *testing.T) {
	tk := nui.Light()
	tk.InvertedBackground = s.Hex("#7e22ce")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode, Light: tk})
		nui.Progress(th, 50, nui.ProgressOptions{Label: "Progress", Color: nui.Neutral, Animate: nui.Set(false)}).Style(s.Width(200))
	}, 240, 60)
	r := bounds(t, tt, "Progress")
	if got := pixel(tt, ui.Point{X: r.X + 30, Y: r.Y + r.H/2}); got != rgba(tk.InvertedBackground) {
		t.Fatalf("a neutral progress ignored InvertedBackground: %v", got)
	}
	clean(t, tt)
}

// A constant background in the Indicator slot fills the bar.
func TestProgressIndicatorSlot(t *testing.T) {
	red := s.Hex("#dc2626")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		nui.Progress(th, 50, nui.ProgressOptions{Label: "Progress", Decoration: nui.Decoration{Slots: nui.Slots{nui.Indicator: s.Background(red)}}}).Style(s.Width(200))
	}, 240, 60)
	r := bounds(t, tt, "Progress")
	if got := pixel(tt, ui.Point{X: r.X + 30, Y: r.Y + r.H/2}); got != rgba(red) {
		t.Fatalf("the Indicator slot's background did not fill the bar: %v", got)
	}
	clean(t, tt)
}

func TestProgressRejectsInvalidMaximum(t *testing.T) {
	for _, maximum := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		t.Run(fmt.Sprint(maximum), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("an invalid maximum was accepted")
				}
			}()
			ui.NewTester(func() {
				nui.Progress(nui.App(nui.DefaultApp()), 20, nui.ProgressOptions{Max: nui.Set(maximum)})
			}, 240, 60).Close()
		})
	}
}

// The value, its maximum and an indeterminate bar's state reach assistive
// technology.
func TestProgressAccessibleValue(t *testing.T) {
	value, maximum, indeterminate := ui.NewSignal(25.0), ui.NewSignal(200.0), ui.NewSignal(false)
	tt := tester(t, func() {
		nui.Progress(nui.App(nui.DefaultApp()), value, func() nui.ProgressOptions {
			return nui.ProgressOptions{Label: "Upload", Max: nui.Set(maximum.Get()), Indeterminate: indeterminate.Get()}
		})
	}, 240, 60)
	tree := func() string { return fmt.Sprintf("%+v", tt.Access()) }
	a, ok := tt.AccessByRole(ui.RoleProgress, "Upload")
	if !ok || a.Value != "" || !strings.Contains(tree(), "200") {
		t.Fatalf("the progress is %+v", a)
	}
	value.Set(500)
	maximum.Set(400)
	tt.Frame()
	if !strings.Contains(tree(), "400") {
		t.Fatal("the maximum did not follow the options")
	}
	indeterminate.Set(true)
	tt.Frame()
	if a, _ := tt.AccessByRole(ui.RoleProgress, "Upload"); a.Value != "In progress" || a.Description != "In progress" {
		t.Fatalf("an indeterminate progress reads %+v", a)
	}
	clean(t, tt)
}

func TestProgressRestoringAnimationKeepsCurrentValue(t *testing.T) {
	value, animate := ui.NewSignal(25.0), ui.NewSignal(true)
	tt := tester(t, func() {
		nui.Progress(nui.App(nui.AppConfig{Mode: nui.LightMode}), value, func() nui.ProgressOptions {
			return nui.ProgressOptions{Label: "Progress", Animate: nui.Set(animate.Get())}
		}).Style(s.Width(200))
	}, 240, 60)
	value.Set(75)
	animate.Set(false)
	tt.Frame()
	r := bounds(t, tt, "Progress")
	at := ui.Point{X: r.X + 140, Y: r.Y + r.H/2}
	before := pixel(tt, at)
	if before != rgba(nui.Light().Primary) {
		t.Fatalf("with animation off, the value did not show at once: %v", before)
	}
	animate.Set(true)
	tt.Frame()
	if after := pixel(tt, at); after != before {
		t.Fatalf("turning animation back on moved the bar: %v -> %v", before, after)
	}
	clean(t, tt)
}

// Still or at the middle of its cycle, an indeterminate bar shows its
// centred half, across and down.
func TestProgressIndeterminateHalfTrack(t *testing.T) {
	animated, vert := ui.NewSignal(false), ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		nui.Progress(th, 0, func() nui.ProgressOptions {
			return nui.ProgressOptions{Label: "Progress", Indeterminate: true, Animate: nui.Set(animated.Get()), Vertical: vert.Get()}
		}).Style(s.Dynamic(func() s.Attr {
			if vert.Get() {
				return s.Height(200)
			}
			return s.Width(200)
		}))
	}, 240, 240)
	half := func() {
		t.Helper()
		r := bounds(t, tt, "Progress")
		for _, offset := range []float32{60, 140} {
			p := ui.Point{X: r.X + offset, Y: r.Y + r.H/2}
			if vert.Peek() {
				p = ui.Point{X: r.X + r.W/2, Y: r.Y + offset}
			}
			if got := pixel(tt, p); got != rgba(nui.Light().Primary) {
				t.Fatalf("no half-length indicator at %g: %v", offset, got)
			}
		}
	}
	half()
	animated.Set(true)
	tt.Frame()
	// The clock starts at a whole cycle: a carousel's middle shows the half.
	tt.Advance(time.Second - 2*refresh)
	half()
	vert.Set(true)
	tt.Frame()
	half()
	clean(t, tt)
}

func TestProgressGroupNeutralUsesInvertedBackground(t *testing.T) {
	tk := nui.Light()
	tk.InvertedBackground = s.Hex("#7e22ce")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode, Light: tk})
		nui.ProgressGroup(th, []nui.ProgressSegment{{ID: "first", Label: "First", Value: 50, Color: nui.Neutral}}, nui.ProgressGroupOptions{Label: "Group"}).Style(s.Width(200))
	}, 240, 100)
	r := bounds(t, tt, "Group")
	if got := pixel(tt, ui.Point{X: r.X + 30, Y: r.Y + r.H/2}); got != rgba(tk.InvertedBackground) {
		t.Fatalf("a neutral segment ignored InvertedBackground: %v", got)
	}
	clean(t, tt)
}

// An icon alone makes a legend, sized as the group; a segment's slots go
// over the group's; a segment with nothing to show leaves no legend.
func TestProgressGroupIconAndItemSlots(t *testing.T) {
	showIcon, size := ui.NewSignal(true), ui.NewSignal(nui.XS)
	red := s.Hex("#dc2626")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		nui.ProgressGroup(th, func() []nui.ProgressSegment {
			segment := nui.ProgressSegment{ID: "first", Value: 50, Slots: nui.Slots{nui.Segment: s.Background(red)}}
			if showIcon.Get() {
				segment.Icon = lucide.Check()
			}
			return []nui.ProgressSegment{segment}
		}, func() nui.ProgressGroupOptions {
			return nui.ProgressGroupOptions{Label: "Group", Size: size.Get(), Decoration: nui.Decoration{Slots: nui.Slots{nui.Segment: s.Background(s.Hex("#2563eb"))}}}
		}).Style(s.Width(200))
	}, 240, 140)
	legend := func() int {
		g := bounds(t, tt, "Group")
		return countWhere(tt.Image(), ui.Rect{X: 0, Y: g.Y + g.H + 2, W: 240, H: 40}, func(c color.RGBA) bool { return near(c, rgba(nui.Light().Primary), 40) })
	}
	if legend() == 0 {
		t.Fatal("an icon alone made no legend")
	}
	r := bounds(t, tt, "Group")
	if got := pixel(tt, ui.Point{X: r.X + 30, Y: r.Y + r.H/2}); got != rgba(red) {
		t.Fatalf("the segment's slot did not go over the group's: %v", got)
	}
	small := legend()
	size.Set(nui.XL)
	tt.Frame()
	if large := legend(); large <= small {
		t.Fatalf("the legend's icon did not grow with the size: %d -> %d", small, large)
	}
	showIcon.Set(false)
	tt.Frame()
	if legend() != 0 {
		t.Fatal("a segment with nothing to show left a legend")
	}
	clean(t, tt)
}

// A segment's Build keeps its focus and selection as the segments move
// and the orientation changes.
func TestProgressGroupBuilderKeepsFocusAcrossReorderAndOrientation(t *testing.T) {
	draft := ui.NewSignal("Original")
	items := ui.NewSignalFunc([]nui.ProgressSegment{
		{ID: "draft", Value: 50, Build: func() { ui.TextInput(draft).Label("Segment draft").Style(s.Width(140)) }},
		{ID: "other", Label: "Other", Value: 20},
	}, nil)
	orientation := ui.NewSignal(nui.Horizontal)
	tt := tester(t, func() {
		nui.ProgressGroup(nui.App(nui.DefaultApp()), items, func() nui.ProgressGroupOptions {
			return nui.ProgressGroupOptions{Orientation: orientation.Get()}
		}).Style(s.Width(240))
	}, 300, 240)
	click(t, tt, "Segment draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	next := slices.Clone(items.Peek())
	slices.Reverse(next)
	next[1].Value = 70
	items.Set(next)
	orientation.Set(nui.Vertical)
	tt.Frame()
	if !tt.Focused("Segment draft") {
		t.Fatal("reordering, a value or the orientation lost the builder's focus")
	}
	tt.Type("Replacement")
	if draft.Peek() != "Replacement" {
		t.Fatalf("reordering lost the selection: %q", draft.Peek())
	}
	clean(t, tt)
}

func TestProgressGroupLegendFollowsSize(t *testing.T) {
	size := ui.NewSignal(nui.XS)
	tt := tester(t, func() {
		nui.ProgressGroup(nui.App(nui.DefaultApp()), []nui.ProgressSegment{{ID: "first", Label: "First", Value: 50}}, func() nui.ProgressGroupOptions {
			return nui.ProgressGroupOptions{Size: size.Get()}
		}).Style(s.Width(200))
	}, 240, 100)
	small := bounds(t, tt, "First")
	size.Set(nui.XL)
	tt.Frame()
	if large := bounds(t, tt, "First"); large.H <= small.H {
		t.Fatalf("the legend kept its size: XS %+v, XL %+v", small, large)
	}
	clean(t, tt)
}

func TestProgressGroupVerticalAndUnusedSpace(t *testing.T) {
	for _, orientation := range []nui.Orientation{nui.Horizontal, nui.Vertical} {
		items := ui.NewSignalFunc([]nui.ProgressSegment{{ID: "used", Value: 25}, {ID: "zero", Value: 0, Color: nui.Error}}, nil)
		tt := tester(t, func() {
			nui.ProgressGroup(nui.App(nui.AppConfig{Mode: nui.LightMode}), items, nui.ProgressGroupOptions{Label: "Group", Orientation: orientation, Height: 200}).Style(s.Width(200))
		}, 240, 240)
		sample := func(at float32) color.RGBA {
			r := bounds(t, tt, "Group")
			p := ui.Point{X: r.X + at, Y: r.Y + r.H/2}
			if orientation == nui.Vertical {
				p = ui.Point{X: r.X + r.W/2, Y: r.Y + at}
			}
			return pixel(tt, p)
		}
		if sample(20) != rgba(nui.Light().Primary) || sample(150) != rgba(nui.Light().Accented) {
			t.Fatalf("orientation %d: the fill or the unused space is wrong", orientation)
		}
		items.Set(nil)
		tt.Frame()
		if sample(20) != rgba(nui.Light().Accented) || sample(150) != rgba(nui.Light().Accented) {
			t.Fatalf("orientation %d: no segments left a fill", orientation)
		}
		clean(t, tt)
	}
}

// The Initials, FormatKey and avatar halves are TestIdentityEdgeCases.
func TestProgressEdgeCases(t *testing.T) {
	for _, value := range []float64{-12, 0, 100, 140, math.NaN(), math.Inf(1)} {
		tt := tester(t, func() {
			theme := nui.App(nui.DefaultApp())
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Start)).Children(func() {
				nui.Progress(theme, value, nui.ProgressOptions{Label: "Progress"}).Style(s.Width(200))
				nui.ProgressGroup(theme, []nui.ProgressSegment{{ID: "a", Value: math.MaxFloat64, Color: nui.Success}, {ID: "b", Value: math.MaxFloat64, Color: nui.Error}},
					nui.ProgressGroupOptions{Label: "Huge", HideLegend: true}).Style(s.Width(200))
			})
		}, 300, 200)
		r := bounds(t, tt, "Progress")
		if left, right := pixel(tt, ui.Point{X: r.X + 30, Y: r.Y + r.H/2}), pixel(tt, ui.Point{X: r.X + 170, Y: r.Y + r.H/2}); left != right {
			t.Fatalf("value %v: an invalid or clamped value shows a partial bar", value)
		}
		r = bounds(t, tt, "Huge")
		if pixel(tt, ui.Point{X: r.X + 30, Y: r.Y + r.H/2}) == pixel(tt, ui.Point{X: r.X + 150, Y: r.Y + r.H/2}) {
			t.Fatal("huge values lost their distinct segments")
		}
		clean(t, tt)
	}
}

// refresh is how far the Tester's clock moves for the frame that ends an
// Advance.
const refresh = 16 * time.Millisecond

// progressSamples returns where the indicator of a Progress labelled "Bar"
// starts and ends, every 100 ms over one 2 s cycle and once more at its end.
func progressSamples(t *testing.T, tt *ui.Tester, vertical bool) (starts, ends []int) {
	t.Helper()
	r := bounds(t, tt, "Bar")
	for range 21 {
		first, last, _ := inkSpan(tt.Image(), r, nui.Light().Primary, vertical)
		starts, ends = append(starts, first), append(ends, last)
		tt.Advance(100*time.Millisecond - refresh)
	}
	return starts, ends
}

// motion "Swing preset".
func TestProgressSwingCycle(t *testing.T) {
	tt := levelFull.tester(t, func(th nui.Theme) {
		ui.Column().Style(s.Width(300)).Children(func() {
			nui.Progress(th, 0, nui.ProgressOptions{Label: "Bar", Indeterminate: true, Animation: nui.LoadingSwing})
		})
	}, 400, 100)
	starts, ends := progressSamples(t, tt, false)
	w := int(bounds(t, tt, "Bar").W)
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
	clean(t, tt)
}

func TestProgressElasticVertical(t *testing.T) {
	tt := levelFull.tester(t, func(th nui.Theme) {
		nui.Progress(th, 0, nui.ProgressOptions{Label: "Bar", Indeterminate: true, Animation: nui.LoadingElastic, Orientation: nui.Vertical})
	}, 200, 300)
	starts, ends := progressSamples(t, tt, true)
	h := int(bounds(t, tt, "Bar").H)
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
	clean(t, tt)
}

func TestProgressCarouselRightToLeft(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint("rtl=", rtl), func(t *testing.T) {
			tt := levelFull.tester(t, func(th nui.Theme) {
				ui.Column().Style(s.Width(300)).Children(func() {
					nui.Progress(th, 0, nui.ProgressOptions{Label: "Bar", Indeterminate: true})
				})
			}, 400, 100)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
				tt.Frame()
			}
			// Over 50 ms steps the indicator moves about 11 DIPs, and once a
			// cycle jumps back to where it starts.
			primary, forward, back := nui.Light().Primary, 0, 0
			r := bounds(t, tt, "Bar")
			before, _, _ := inkSpan(tt.Image(), r, primary, false)
			for range 40 {
				tt.Advance(50 * time.Millisecond)
				first, last, _ := inkSpan(tt.Image(), r, primary, false)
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
			clean(t, tt)
		})
	}
}

// The Table half stays with Table's migration.
func TestLoadingAnimationValidation(t *testing.T) {
	defer func() {
		if got := fmt.Sprint(recover()); got != "nui: invalid progress loading animation" {
			t.Fatalf("panic %q", got)
		}
	}()
	ui.NewTester(func() {
		nui.Progress(nui.App(nui.DefaultApp()), 0, nui.ProgressOptions{Indeterminate: true, Animation: nui.LoadingElastic + 1})
	}, 300, 200).Close()
}

// motion "Progress at Off", and the indeterminate bar at Full and Reduced.
func TestIndeterminateProgressAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			tt := l.tester(t, func(th nui.Theme) {
				ui.Column().Style(s.Width(300)).Children(func() {
					nui.Progress(th, 0, nui.ProgressOptions{Label: "Bar", Indeterminate: true})
				})
			}, 400, 100)
			r := bounds(t, tt, "Bar")
			primary := nui.Light().Primary
			first, last, _ := inkSpan(tt.Image(), r, primary, false)
			switch {
			case l.off:
				if w := int(r.W); first < w/4-2 || first > w/4+2 || last < 3*w/4-3 || last > 3*w/4+1 {
					t.Fatalf("at Off the indicator is not a centred half: %d to %d of %d", first, last, w)
				}
				idle(t, tt, 2*time.Second, "an indeterminate Progress at Off")
			case l.reduced():
				// A pulse fades the full-length indicator toward the track:
				// its start, middle and end show the same color.
				y, track := r.Y+r.H/2, rgba(nui.Light().Accented)
				a, b, c := pixel(tt, ui.Point{X: r.X + 2, Y: y}), pixel(tt, ui.Point{X: r.X + r.W/2, Y: y}), pixel(tt, ui.Point{X: r.X + r.W - 3, Y: y})
				if a != b || b != c || b == track {
					t.Fatalf("at Reduced the indicator does not span the track: %v %v %v", a, b, c)
				}
				// The pulse paints at 30 frames a second, paced, which
				// FrameRequested does not tell between frames.
				changed, frames := false, tt.Stats().Frames
				for range 4 {
					tt.Advance(250 * time.Millisecond)
					changed = changed || pixel(tt, ui.Point{X: r.X + r.W/2, Y: y}) != b
				}
				if n := tt.Stats().Frames - frames; !changed || n < 25 {
					t.Fatalf("at Reduced the indicator did not pulse: %d frames in 1 s", n)
				}
			default:
				before := tt.Stats().Bindings
				tt.Advance(500 * time.Millisecond)
				if f, l, _ := inkSpan(tt.Image(), r, primary, false); f == first && l == last {
					t.Fatal("at Full the indicator did not travel")
				}
				if n := tt.Stats().Bindings - before; n != 0 {
					t.Errorf("at Full the travel ran %d bindings", n)
				}
			}
			clean(t, tt)
		})
	}
}

// motion "Value change at Reduced", and the 200 ms move at Full.
func TestProgressValueChangeAtEachLevel(t *testing.T) {
	for _, l := range motionLevels {
		t.Run(l.name, func(t *testing.T) {
			value := ui.NewSignal(20.0)
			tt := l.tester(t, func(th nui.Theme) {
				ui.Column().Style(s.Width(300)).Children(func() {
					nui.Progress(th, value, nui.ProgressOptions{Label: "Bar"})
				})
			}, 400, 100)
			r := bounds(t, tt, "Bar")
			primary := nui.Light().Primary
			value.Set(80)
			tt.Frame()
			_, last, _ := inkSpan(tt.Image(), r, primary, false)
			at := float64(last+1) / float64(r.W)
			if l == levelFull {
				if at > .7 {
					t.Fatalf("at Full the indicator jumped to %.2f", at)
				}
				tt.Advance(250 * time.Millisecond)
				_, last, _ = inkSpan(tt.Image(), r, primary, false)
				at = float64(last+1) / float64(r.W)
				if tt.FrameRequested() {
					t.Fatal("a settled value kept asking for frames")
				}
			}
			if math.Abs(at-.8) > .02 {
				t.Fatalf("the indicator shows %.2f, want 0.80", at)
			}
			clean(t, tt)
		})
	}
}

// motion "Skeleton at Reduced" and animation-control "Explicit true at
// Off": a skeleton pulses at Full and Reduced unless Animate is false, and
// never at Off.
func TestSkeletonAnimatePrecedence(t *testing.T) {
	for _, l := range motionLevels {
		for _, animate := range []nui.Optional[bool]{{}, nui.Set(true), nui.Set(false)} {
			t.Run(fmt.Sprintf("%s/%v", l.name, animate), func(t *testing.T) {
				tt := l.tester(t, func(th nui.Theme) {
					nui.Skeleton(th, nui.SkeletonOptions{Animate: animate})
				}, 300, 100)
				tt.Advance(50 * time.Millisecond)
				before, pulses := bytes.Clone(tt.Image().Pix), false
				for range 4 {
					tt.Advance(250 * time.Millisecond)
					pulses = pulses || !bytes.Equal(before, tt.Image().Pix)
				}
				want := !l.off && (!animate.Set || animate.Value)
				if pulses != want || tt.FrameRequested() != want {
					t.Fatalf("pulses=%v requested=%v, want %v", pulses, tt.FrameRequested(), want)
				}
				if !want {
					idle(t, tt, time.Second, "a still skeleton")
				}
				clean(t, tt)
			})
		}
	}
}

// MyGo paints Progress's indeterminate indicator only in view, so it asks
// for no frames out of view, but plays the Skeleton pulse, an animated
// value, wherever the skeleton is. docs/foundations.md ("When animations
// stop") says so: update it if this fails.
func TestAnimationsOutOfView(t *testing.T) {
	for _, tc := range []struct {
		name   string
		view   func(th nui.Theme)
		inView bool // whether it still asks for frames out of view
	}{
		{"progress", func(th nui.Theme) {
			nui.Progress(th, 0, nui.ProgressOptions{Indeterminate: true}).Style(s.Width(100))
		}, false},
		{"skeleton", func(th nui.Theme) { nui.Skeleton(th, nui.SkeletonOptions{}) }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, below := range []bool{false, true} {
				tt := tester(t, func() {
					th := nui.Fixed(nui.Light())
					ui.Column().Style(s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
						if below {
							ui.Box().Style(s.Height(400), s.NoShrink(true))
						}
						tc.view(th)
					})
				}, 200, 100)
				tt.Advance(time.Second)
				if want := !below || tc.inView; tt.FrameRequested() != want {
					t.Fatalf("out of view %v: frame requested %v, want %v", below, tt.FrameRequested(), want)
				}
				clean(t, tt)
			}
		})
	}
}
