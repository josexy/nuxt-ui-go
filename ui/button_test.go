package nui_test

import (
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// reactive-options "Static options": an outline button is drawn as one.
func TestButtonStaticOptions(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		nui.Button(theme, "Save", nui.ButtonOptions{Variant: nui.Outline})
	}, 240, 80)
	light := nui.Light()
	r := bounds(t, tt, "Save")
	if got := pixel(tt, edge(t, tt, "Save")); !shows(got, light.Background) {
		t.Errorf("an outline button's fill: %v, want the background %v", got, light.Background)
	}
	// Nuxt's outline variant is an inset ring of primary/50 over the fill.
	ring := pixel(tt, ui.Point{X: r.X + r.W/2, Y: r.Y + .5})
	if shows(ring, light.Background) {
		t.Errorf("an outline button has no ring: %v", ring)
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok || a.Disabled {
		t.Errorf("button access: %+v", a)
	}
	clean(t, tt)
}

// A change of appearance restyles a button in place: nothing is made anew.
func TestButtonFollowsAppearance(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		nui.Button(theme, "Save", nui.ButtonOptions{})
	}, 240, 80)
	p := edge(t, tt, "Save")
	if got, want := pixel(tt, p), nui.Light().Primary; !shows(got, want) {
		t.Fatalf("light: %v, want %v", got, want)
	}
	if n := made(tt, func() { tt.SetDark(true); tt.Advance(time.Second) }); n != 0 {
		t.Errorf("the appearance made %d nodes", n)
	}
	if got, want := pixel(tt, p), nui.Dark().Primary; !shows(got, want) {
		t.Errorf("dark: %v, want %v", got, want)
	}
	clean(t, tt)
}

// States are style attributes: hover needs no binding.
func TestButtonStates(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		nui.Button(theme, "Save", nui.ButtonOptions{Variant: nui.Outline})
	}, 240, 80)
	light := nui.Light()
	p := edge(t, tt, "Save")
	bindings := tt.Stats().Bindings
	if err := tt.Hover("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if got, want := pixel(tt, p), over(light.Primary.Alpha(.10), light.Background); !shows(got, want) {
		t.Errorf("hover: %v, want %v", got, want)
	}
	if n := tt.Stats().Bindings - bindings; n != 0 {
		t.Errorf("hovering ran %d bindings", n)
	}
	clean(t, tt)
}

// reactive-options "Options that follow app state" and "Loading icon
// appears": loading disables the button, makes it busy and shows a turning
// icon, and only that icon is made.
func TestButtonReactiveOptions(t *testing.T) {
	saving := ui.NewSignal(false)
	clicks := 0
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Row().Children(func() {
			nui.Button(theme, "Save", func() nui.ButtonOptions {
				return nui.ButtonOptions{Loading: saving.Get()}
			}).OnClick(func() { clicks++ })
		})
	}, 240, 80)
	click(t, tt, "Save")
	if clicks != 1 {
		t.Fatalf("clicks %d", clicks)
	}
	label := bounds(t, tt, "Save")
	if n := made(tt, func() { saving.Set(true) }); n != 1 {
		t.Errorf("loading made %d nodes, want the icon", n)
	}
	a, ok := tt.AccessNamed("Save")
	if !ok || !a.Disabled || !a.Busy {
		t.Errorf("a loading button: %+v", a)
	}
	if !tt.HasExactText("Save") {
		t.Errorf("the label went: %q", tt.Texts())
	}
	if moved := bounds(t, tt, "Save"); moved.W <= label.W {
		t.Errorf("the icon did not join the button: %v, then %v", label, moved)
	}
	_ = tt.Click("Save")
	if clicks != 1 {
		t.Errorf("a loading button took a click")
	}
	tt.Advance(2 * nui.Light().Motion.Spin)
	if !tt.Animating() {
		t.Error("the loading icon stopped")
	}
	if n := made(tt, func() { saving.Set(false) }); n != 0 {
		t.Errorf("ending loading made %d nodes", n)
	}
	click(t, tt, "Save")
	if clicks != 2 {
		t.Errorf("the button stayed disabled: clicks %d", clicks)
	}
	clean(t, tt)
}

// reactive-options "Label follows a signal".
func TestButtonLabelFollowsSignal(t *testing.T) {
	label := ui.NewSignal("Save")
	tt := tester(t, func() {
		nui.Button(nui.App(nui.DefaultApp()), label, nui.ButtonOptions{})
	}, 240, 80)
	if n := made(tt, func() { label.Set("Saving") }); n != 0 {
		t.Errorf("the label made %d nodes", n)
	}
	if !tt.HasExactText("Saving") {
		t.Errorf("label: %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Saving"); !ok {
		t.Errorf("the accessible name did not follow: %+v", tt.AccessAll())
	}
	clean(t, tt)
}

// Following options never runs the button's callback, and colour changes
// keep focus.
func TestButtonOptionChangesKeepFocus(t *testing.T) {
	danger := ui.NewSignal(false)
	clicks := 0
	tt := tester(t, func() {
		nui.Button(nui.App(nui.DefaultApp()), "Delete", func() nui.ButtonOptions {
			o := nui.ButtonOptions{}
			if danger.Get() {
				o.Color = nui.Error
			}
			return o
		}).OnClick(func() { clicks++ })
	}, 240, 80)
	if err := tt.Focus("Delete"); err != nil {
		t.Fatal(err)
	}
	n := made(tt, func() {
		for range 10 {
			danger.Set(!danger.Get())
		}
		danger.Set(true)
	})
	if n != 0 {
		t.Errorf("colour changes made %d nodes", n)
	}
	tt.Advance(time.Second)
	if got, want := pixel(tt, edge(t, tt, "Delete")), nui.Light().Error; !shows(got, want) {
		t.Errorf("error colour: %v, want %v", got, want)
	}
	if !tt.Focused("Delete") || clicks != 0 {
		t.Errorf("focused %v, clicks %d", tt.Focused("Delete"), clicks)
	}
	clean(t, tt)
}

func TestIconButtonNeedsLabel(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	tt := ui.NewTester(func() {
		nui.Button(nui.App(nui.DefaultApp()), "", nui.ButtonOptions{Leading: lucide.X()})
	}, 100, 100)
	tt.Close()
}

// An icon-only button is square and named by its AccessibleLabel.
func TestIconButton(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Row().Children(func() {
			nui.Button(theme, "", nui.ButtonOptions{Leading: lucide.X(), AccessibleLabel: "Close"})
		})
	}, 240, 80)
	a, ok := tt.AccessByRole(ui.RoleButton, "Close")
	if !ok {
		t.Fatalf("no button named Close: %+v", tt.AccessAll())
	}
	if d := a.Bounds.W - a.Bounds.H; d < -.5 || d > .5 {
		t.Errorf("an icon button is %vx%v", a.Bounds.W, a.Bounds.H)
	}
	clean(t, tt)
}

// Active shows the button in its active colour and variant, and checked.
func TestButtonActive(t *testing.T) {
	active := ui.NewSignal(false)
	tt := tester(t, func() {
		nui.Button(nui.App(nui.DefaultApp()), "Bold", func() nui.ButtonOptions {
			return nui.ButtonOptions{Color: nui.Neutral, Variant: nui.Ghost, Active: active.Get(), ActiveColor: nui.Primary, ActiveVariant: nui.Solid}
		})
	}, 240, 80)
	p := edge(t, tt, "Bold")
	if got := pixel(tt, p); !shows(got, nui.Light().Background) {
		t.Errorf("an inactive ghost button: %v", got)
	}
	if n := made(tt, func() { active.Set(true) }); n != 0 {
		t.Errorf("activating made %d nodes", n)
	}
	tt.Advance(time.Second)
	if got := pixel(tt, p); !shows(got, nui.Light().Primary) {
		t.Errorf("an active button: %v, want the primary solid look", got)
	}
	if a, _ := tt.AccessNamed("Bold"); !a.Checked {
		t.Error("an active button is not checked to assistive technology")
	}
	clean(t, tt)
}

// A button's avatar shows where no leading icon does, and gives way to the
// loading icon.
func TestButtonAvatar(t *testing.T) {
	loading := ui.NewSignal(false)
	tt := tester(t, func() {
		nui.Button(nui.App(nui.DefaultApp()), "Ann", func() nui.ButtonOptions {
			return nui.ButtonOptions{Loading: loading.Get(), Avatar: &nui.AvatarOptions{Alt: "Ann Lee"}}
		})
	}, 240, 80)
	if !tt.HasExactText("AL") {
		t.Errorf("the avatar's initials: %q", tt.Texts())
	}
	// The avatar is decorative: the label alone names the button.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Ann"); !ok {
		t.Errorf("the button is not named by its label: %+v", tt.AccessAll())
	}
	loading.Set(true)
	tt.Frame()
	if tt.HasExactText("AL") {
		t.Errorf("the avatar stayed beside the loading icon: %q", tt.Texts())
	}
	clean(t, tt)
}

// Link opens its URL on activation and shows the active colour.
func TestLink(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Row().Children(func() {
			nui.Link(theme, "Docs", nui.LinkOptions{URL: "https://example.com/docs"})
			nui.Link(theme, "Home", nui.LinkOptions{Active: true})
		})
	}, 240, 80)
	click(t, tt, "Docs")
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != "https://example.com/docs" {
		t.Errorf("opened %q", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleLink, "Home"); !ok {
		t.Errorf("no link named Home: %+v", tt.AccessAll())
	}
	clean(t, tt)
}

// Icon follows its size and colour and is named only with a label.
func TestIcon(t *testing.T) {
	red := nui.RedPalette().Shade(500)
	size := ui.NewSignal(float32(20))
	tt := tester(t, func() {
		nui.Icon(nui.App(nui.DefaultApp()), lucide.Check(), func() nui.IconOptions {
			return nui.IconOptions{Size: nui.Set(size.Get()), Color: nui.Set(red), Label: "Done"}
		})
	}, 120, 120)
	a, ok := tt.AccessByRole(ui.RoleImage, "Done")
	if !ok || a.Bounds.W != 20 {
		t.Fatalf("icon: %+v", a)
	}
	if n := made(tt, func() { size.Set(32) }); n != 0 {
		t.Errorf("resizing made %d nodes", n)
	}
	if a, _ := tt.AccessByRole(ui.RoleImage, "Done"); a.Bounds.W != 32 {
		t.Errorf("resized icon: %v", a.Bounds)
	}
	clean(t, tt)
}

// part-styling "Instance background": a slot restyles the root and keeps
// the label, size and role.
func TestButtonSlotInstanceBackground(t *testing.T) {
	info := nui.Light().Info
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			nui.Button(theme, "Plain", nui.ButtonOptions{})
			nui.Button(theme, "Info", nui.ButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Of(s.Background(info), s.Radius(0))}}})
		})
	}, 240, 120)
	plain, r := bounds(t, tt, "Plain"), bounds(t, tt, "Info")
	if got := pixel(tt, edge(t, tt, "Info")); !shows(got, info) {
		t.Errorf("background %v, want %v", got, info)
	}
	if got := pixel(tt, ui.Point{X: r.X, Y: r.Y}); !shows(got, info) {
		t.Errorf("corner %v, want square in %v", got, info)
	}
	if !tt.HasExactText("Info") || r.H != plain.H {
		t.Errorf("height %v, want %v; texts %q", r.H, plain.H, tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Info"); !ok {
		t.Error("the restyled button lost its role")
	}
	clean(t, tt)
}

// part-styling "Unknown slot", with Button for Badge until Badge migrates:
// a slot the component does not have changes nothing.
func TestButtonSlotUnknown(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			nui.Button(theme, "One", nui.ButtonOptions{})
			nui.Button(theme, "Two", nui.ButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{nui.Thumb: s.Background(nui.Light().Error)}}})
		})
	}, 240, 120)
	one, two := bounds(t, tt, "One"), bounds(t, tt, "Two")
	if one.H != two.H || pixel(tt, edge(t, tt, "One")) != pixel(tt, edge(t, tt, "Two")) {
		t.Errorf("the Thumb slot changed the button: %v, %v", one, two)
	}
	clean(t, tt)
}

// slotted shows one solid button named Save with root slot root.
func slotted(t *testing.T, root s.Attr, o ...ui.TesterOptions) *ui.Tester {
	return tester(t, func() {
		nui.Button(nui.App(nui.DefaultApp()), "Save", nui.ButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: root}}})
	}, 240, 80, o...)
}

// part-styling "Override survives hover".
func TestButtonSlotSurvivesStates(t *testing.T) {
	warning := nui.Light().Warning
	tt := slotted(t, s.Background(warning))
	p := edge(t, tt, "Save")
	_ = tt.Hover("Save")
	tt.Advance(time.Second)
	if got := pixel(tt, p); !shows(got, warning) {
		t.Errorf("hover: %v, want %v", got, warning)
	}
	tt.Press(p, 0)
	tt.Advance(time.Second)
	if got := pixel(tt, p); !shows(got, warning) {
		t.Errorf("pressed: %v, want %v", got, warning)
	}
	tt.Release(p)
	clean(t, tt)
}

// part-styling "State-specific override".
func TestButtonSlotStateOverride(t *testing.T) {
	light := nui.Light()
	tt := slotted(t, s.Of(s.Background(light.Warning), s.Hover(s.Background(light.Error))))
	p := edge(t, tt, "Save")
	if got := pixel(tt, p); !shows(got, light.Warning) {
		t.Errorf("rest: %v, want %v", got, light.Warning)
	}
	_ = tt.Hover("Save")
	tt.Advance(time.Second)
	if got := pixel(tt, p); !shows(got, light.Error) {
		t.Errorf("hover: %v, want %v", got, light.Error)
	}
	tt.MoveTo(ui.Point{X: 230, Y: 75})
	tt.Advance(time.Second)
	if got := pixel(tt, p); !shows(got, light.Warning) {
		t.Errorf("left: %v, want %v", got, light.Warning)
	}
	clean(t, tt)
}

// part-styling "Untouched properties keep their states".
func TestButtonSlotUntouchedStates(t *testing.T) {
	light := nui.Light()
	tt := slotted(t, s.Radius(0))
	p := edge(t, tt, "Save")
	_ = tt.Hover("Save")
	tt.Advance(time.Second)
	// Nuxt's hover:bg-primary/75 over the window.
	if got, want := pixel(tt, p), over(light.Primary.Alpha(.75), light.Background); !shows(got, want) {
		t.Errorf("hover: %v, want nui's %v", got, want)
	}
	clean(t, tt)
}

// part-styling "Override with motion".
func TestButtonSlotTransition(t *testing.T) {
	light := nui.Light()
	tt := slotted(t, s.Of(s.Background(light.Warning), s.Hover(s.Background(light.Error))))
	p := edge(t, tt, "Save")
	_ = tt.Hover("Save")
	tt.Advance(75 * time.Millisecond)
	if got := pixel(tt, p); !between(got, light.Warning, light.Error) {
		t.Errorf("75 ms in: %v, want between %v and %v", got, light.Warning, light.Error)
	}
	tt.Advance(75 * time.Millisecond)
	if got := pixel(tt, p); !shows(got, light.Error) {
		t.Errorf("150 ms in: %v, want %v", got, light.Error)
	}
	clean(t, tt)
}

// part-styling "Theme and instance together".
func TestButtonThemeSlots(t *testing.T) {
	light := nui.Light()
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp()).WithComponent(nui.ComponentButton, nui.ComponentTheme{Slots: nui.Slots{nui.Root: s.Of(s.Radius(0), s.Background(light.Warning))}})
		ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			nui.Button(theme, "Theme", nui.ButtonOptions{})
			nui.Button(theme, "Instance", nui.ButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Background(light.Error)}}})
		})
	}, 240, 120)
	for label, want := range map[string]s.Color{"Theme": light.Warning, "Instance": light.Error} {
		r := bounds(t, tt, label)
		if got := pixel(tt, edge(t, tt, label)); !shows(got, want) {
			t.Errorf("%s: %v, want %v", label, got, want)
		}
		if got := pixel(tt, ui.Point{X: r.X, Y: r.Y}); !shows(got, want) {
			t.Errorf("%s corner: %v, want square", label, got)
		}
	}
	clean(t, tt)
}

// part-styling "Token-based override in dark mode", with Button for Card
// until Card migrates.
func TestButtonSlotFollowsTokens(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		nui.Button(theme, "Save", nui.ButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{
			nui.Root: theme.Style(func(tk nui.Tokens) s.Attr { return s.Background(tk.Elevated) }),
		}}})
	}, 240, 80)
	p := edge(t, tt, "Save")
	if got := pixel(tt, p); !shows(got, nui.Light().Elevated) {
		t.Errorf("light: %v", got)
	}
	if n := made(tt, func() { tt.SetDark(true); tt.Advance(time.Second) }); n != 0 {
		t.Errorf("the appearance made %d nodes", n)
	}
	if got, want := pixel(tt, p), nui.Dark().Elevated; !shows(got, want) {
		t.Errorf("dark: %v, want %v", got, want)
	}
	clean(t, tt)
}

// Slots given through an options function restyle in place.
func TestButtonSlotsFollowOptions(t *testing.T) {
	light := nui.Light()
	warn := ui.NewSignal(false)
	tt := tester(t, func() {
		nui.Button(nui.App(nui.DefaultApp()), "Save", func() nui.ButtonOptions {
			o := nui.ButtonOptions{}
			if warn.Get() {
				o.Slots = nui.Slots{nui.Root: s.Background(light.Warning)}
			}
			return o
		})
	}, 240, 80)
	if n := made(tt, func() { warn.Set(true); tt.Advance(time.Second) }); n != 0 {
		t.Errorf("new slots made %d nodes", n)
	}
	if got := pixel(tt, edge(t, tt, "Save")); !shows(got, light.Warning) {
		t.Errorf("background %v, want %v", got, light.Warning)
	}
	clean(t, tt)
}

// part-styling "Hidden-looking control stays operable", with Button for
// Checkbox until Checkbox migrates.
func TestButtonSlotKeepsBehavior(t *testing.T) {
	clicks := 0
	tt := tester(t, func() {
		nui.Button(nui.App(nui.DefaultApp()), "Save", nui.ButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Opacity(0)}}}).
			OnClick(func() { clicks++ })
	}, 240, 80)
	if err := tt.Focus("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if clicks != 1 {
		t.Errorf("Space: clicks %d", clicks)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok {
		t.Error("the invisible button lost its role or name")
	}
	clean(t, tt)
}

// app-theme "Default size for buttons".
func TestButtonComponentDefaults(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		lg := theme.WithComponent(nui.ComponentButton, nui.ComponentTheme{Size: nui.LG})
		ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			nui.Button(theme, "Plain LG", nui.ButtonOptions{Size: nui.LG})
			nui.Button(theme, "Plain XS", nui.ButtonOptions{Size: nui.XS})
			nui.Button(lg, "Default", nui.ButtonOptions{})
			nui.Button(lg, "Small", nui.ButtonOptions{Size: nui.XS})
		})
	}, 240, 240)
	if got, want := bounds(t, tt, "Default").H, bounds(t, tt, "Plain LG").H; got != want {
		t.Errorf("the default size: height %v, want LG's %v", got, want)
	}
	if got, want := bounds(t, tt, "Small").H, bounds(t, tt, "Plain XS").H; got != want {
		t.Errorf("an explicit size: height %v, want XS's %v", got, want)
	}
	clean(t, tt)
}

// app-theme "Derived theme follows the appearance".
func TestDerivedThemeFollowsAppearance(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		nui.Button(theme.WithComponent(nui.ComponentButton, nui.ComponentTheme{Size: nui.LG}), "Save", nui.ButtonOptions{})
	}, 240, 80)
	h := bounds(t, tt, "Save").H
	if n := made(tt, func() { tt.SetDark(true); tt.Advance(time.Second) }); n != 0 {
		t.Errorf("the appearance made %d nodes", n)
	}
	if got, want := pixel(tt, edge(t, tt, "Save")), nui.Dark().Primary; !shows(got, want) {
		t.Errorf("dark: %v, want %v", got, want)
	}
	if got := bounds(t, tt, "Save").H; got != h {
		t.Errorf("height %v, want the derived LG %v", got, h)
	}
	clean(t, tt)
}

var magenta = s.RGB(255, 0, 255)

// isMagenta reports a pixel tinted magenta, at half opacity too, as MyGo
// dims a disabled button: red and blue well over green.
func isMagenta(c color.RGBA) bool { return int(c.R) > int(c.G)+25 && int(c.B) > int(c.G)+25 }

// magentaSpan returns the first and last x of magenta along row y of r,
// and how many pixels between them are magenta.
func magentaSpan(tt *ui.Tester, r ui.Rect, y float32) (first, last, n int) {
	first, last = -1, -1
	for x := int(r.X); x < int(r.X+r.W); x++ {
		if isMagenta(tt.Image().RGBAAt(x, int(y))) {
			if first < 0 {
				first = x
			}
			last = x
			n++
		}
	}
	return first, last, n
}

// The loading icon takes the side LoadingTrailing gives it and its part's
// colour; icon-only buttons are square unless a slot pads them.
func TestButtonLoadingSideAndSquare(t *testing.T) {
	for _, trailing := range []bool{false, true} {
		t.Run(fmt.Sprint("trailing=", trailing), func(t *testing.T) {
			clicks := 0
			icons := nui.Slots{nui.Leading: s.TextColor(magenta), nui.Trailing: s.TextColor(magenta)}
			tt := tester(t, func() {
				theme := nui.App(nui.DefaultApp())
				ui.Column().Style(s.Align(s.Start), s.Gap(8)).Children(func() {
					nui.Button(theme, "Saving", nui.ButtonOptions{Loading: true, LoadingTrailing: trailing, LoadingIcon: lucide.RefreshCw(), Animate: nui.Set(false), Decoration: nui.Decoration{Slots: icons}}).
						OnClick(func() { clicks++ })
					nui.Button(theme, "", nui.ButtonOptions{AccessibleLabel: "Icon", Leading: lucide.Check()})
					nui.Button(theme, "", nui.ButtonOptions{AccessibleLabel: "Wide icon", Leading: lucide.Check(), Square: true, Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.PaddingX(20)}}})
				})
			}, 400, 160)
			if r := bounds(t, tt, "Icon"); r.W != r.H {
				t.Errorf("an icon-only button is not square: %v", r)
			}
			if r := bounds(t, tt, "Wide icon"); r.W != 60 {
				t.Errorf("Square overrode the slot's padding: %v", r)
			}
			_ = tt.Click("Saving")
			if clicks != 0 || !tt.HasExactText("Saving") {
				t.Errorf("loading took %d clicks or lost its label: %q", clicks, tt.Texts())
			}
			r := bounds(t, tt, "Saving")
			first, _, n := magentaSpan(tt, r, r.Y+r.H/2)
			if n == 0 {
				t.Fatal("the loading icon ignores its part's colour")
			}
			if start := float32(first) < r.X+r.W/2; start == trailing {
				t.Errorf("the loading icon is at the %v, want trailing %v", map[bool]string{true: "start", false: "end"}[start], trailing)
			}
			clean(t, tt)
		})
	}
}

// A click runs the action once; disabled and loading buttons take none and
// no focus; Enter activates; a still loading icon asks for no frames.
func TestButtonActivation(t *testing.T) {
	clicks, blocked := 0, 0
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Padding(12), s.Gap(12), s.Align(s.Start)).Children(func() {
			nui.Button(theme, "Save", nui.ButtonOptions{Leading: lucide.Check(), Decoration: nui.Decoration{Slots: nui.Slots{nui.Label: s.FontWeight(700)}}}).OnClick(func() { clicks++ })
			nui.Button(theme, "Disabled", nui.ButtonOptions{Disabled: true}).OnClick(func() { blocked++ })
			nui.Button(theme, "Loading", nui.ButtonOptions{Loading: true, Animate: nui.Set(false)}).OnClick(func() { blocked++ })
		})
	}, 400, 240)
	click(t, tt, "Save")
	tt.Frame()
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("one click ran %d actions", clicks)
	}
	_ = tt.Click("Disabled")
	_ = tt.Click("Loading")
	if blocked != 0 {
		t.Fatalf("blocked buttons ran %d actions", blocked)
	}
	if err := tt.Focus("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Disabled") || tt.Focused("Loading") {
		t.Error("Tab reached a disabled button")
	}
	if err := tt.Focus("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if clicks != 2 {
		t.Fatalf("Enter: clicks %d", clicks)
	}
	tt.Advance(300 * time.Millisecond)
	if tt.FrameRequested() {
		t.Error("a still loading icon asks for frames")
	}
	clean(t, tt)
}

// Each size has Nuxt's height; loading replaces a leading icon or joins
// the label without changing the height; density scales padding only.
func TestButtonSizesDensityAndLoadingGeometry(t *testing.T) {
	for i, wantHeight := range []float32{24, 28, 32, 36, 40} {
		for icons := range 4 {
			t.Run(fmt.Sprintf("size-%d-icons-%d", i, icons), func(t *testing.T) {
				loading := ui.NewSignal(false)
				clicks := 0
				tt := tester(t, func() {
					theme := nui.App(nui.DefaultApp())
					ui.Row().Children(func() {
						nui.Button(theme, "Save changes", func() nui.ButtonOptions {
							o := nui.ButtonOptions{Size: nui.XS + nui.Size(i), Loading: loading.Get(), Animate: nui.Set(false)}
							if icons&1 != 0 {
								o.Leading = lucide.Check()
							}
							if icons&2 != 0 {
								o.Trailing = lucide.ArrowRight()
							}
							return o
						}).OnClick(func() { clicks++ })
					})
				}, 400, 100)
				before := bounds(t, tt, "Save changes")
				if before.H != wantHeight {
					t.Fatalf("height %g, want %g", before.H, wantHeight)
				}
				loading.Set(true)
				tt.Frame()
				after := bounds(t, tt, "Save changes")
				if before.H != after.H || (icons&1 != 0 && before.W != after.W) || (icons&1 == 0 && before.W >= after.W) {
					t.Fatalf("loading must replace a leading icon or join the label: %v -> %v", before, after)
				}
				_ = tt.Click("Save changes")
				if clicks != 0 {
					t.Fatal("a loading button ran its action")
				}
				loading.Set(false)
				tt.Frame()
				click(t, tt, "Save changes")
				if clicks != 1 {
					t.Fatal("no action after loading")
				}
				clean(t, tt)
			})
		}
	}
	app := nui.DefaultApp()
	app.Mode = nui.LightMode
	app.Light.Density = .5
	tt := tester(t, func() {
		theme := nui.App(app)
		ui.Row().Children(func() { nui.Button(theme, "Compact", nui.ButtonOptions{}) })
	}, 240, 80)
	if h := bounds(t, tt, "Compact").H; h != 26 {
		t.Errorf("density .5: height %g, want 26 (padding halved, not the font)", h)
	}
}

// Links activate on Enter only, as the web's do.
func TestLinkActivatesOnEnterOnly(t *testing.T) {
	calls := 0
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Row().Children(func() {
			nui.Link(theme, "Documentation", nui.LinkOptions{}).OnClick(func() { calls++ })
		})
	}, 300, 80)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Documentation") {
		t.Fatal("Tab did not reach the link")
	}
	tt.Key(0, ui.KeySpace)
	if calls != 0 {
		t.Fatal("Space activated the link")
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("Enter activated the link %d times", calls)
	}
	clean(t, tt)
}

// Turning animations off shows the current colour at once, and turning
// them on again keeps it.
func TestButtonRestoringMotionKeepsCurrentColor(t *testing.T) {
	config := ui.NewSignalFunc(nui.DefaultApp(), nil)
	danger := ui.NewSignal(false)
	tt := tester(t, func() {
		theme := nui.App(config)
		nui.Button(theme, "Motion button", func() nui.ButtonOptions {
			if danger.Get() {
				return nui.ButtonOptions{Color: nui.Error}
			}
			return nui.ButtonOptions{}
		})
	}, 220, 90)
	p := edge(t, tt, "Motion button")
	danger.Set(true)
	config.Update(func(a nui.AppConfig) nui.AppConfig { a.DisableAnimations = true; return a })
	tt.Frame()
	if got := pixel(tt, p); !shows(got, nui.Light().Error) {
		t.Fatalf("animations off: %v, want the current colour %v at once", got, nui.Light().Error)
	}
	config.Update(func(a nui.AppConfig) nui.AppConfig { a.DisableAnimations = false; return a })
	tt.Frame()
	tt.Advance(time.Second)
	if got := pixel(tt, p); !shows(got, nui.Light().Error) {
		t.Fatalf("restoring motion reverted the colour: %v", got)
	}
	clean(t, tt)
}

// An avatar is sized for the button, gives way to a leading icon and a
// leading loading icon, stays beside a trailing one, and keeps an explicit
// size.
func TestButtonAvatarDimensionsAndPriority(t *testing.T) {
	for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		t.Run(fmt.Sprint("size-", i), func(t *testing.T) {
			avatar := &nui.AvatarOptions{Text: "AL", Alt: "Ada Lovelace"}
			mark := nui.Decoration{Slots: nui.Slots{nui.Leading: s.Background(magenta)}}
			opts := ui.NewSignalFunc(nui.ButtonOptions{Size: size, Avatar: avatar, Animate: nui.Set(false), Decoration: mark}, nil)
			calls := 0
			tt := tester(t, func() {
				theme := nui.App(nui.DefaultApp())
				ui.Row().Children(func() {
					nui.Button(theme, "Account", opts.Get).OnClick(func() { calls++ })
				})
			}, 320, 120)
			// Across the middle, from the avatar's first magenta pixel to its
			// last: its initials cross the middle too.
			diameter := func() int {
				r := bounds(t, tt, "Account")
				first, last, _ := magentaSpan(tt, r, r.Y+r.H/2)
				return last - first + 1
			}
			want := []int{16, 16, 20, 20, 24}[i]
			if d := diameter(); d < want-1 || d > want {
				t.Fatalf("avatar diameter %d, want %d", d, want)
			}
			click(t, tt, "Account")
			if calls != 1 {
				t.Fatal("the avatar button did not run its action once")
			}
			if err := tt.Focus("Account"); err != nil {
				t.Fatal(err)
			}
			update := func(fn func(*nui.ButtonOptions)) {
				opts.Update(func(o nui.ButtonOptions) nui.ButtonOptions { fn(&o); return o })
				tt.Frame()
			}
			update(func(o *nui.ButtonOptions) { o.Leading = lucide.Check() })
			if tt.HasExactText("AL") || !tt.Focused("Account") {
				t.Fatal("a leading icon did not replace the avatar, or focus went")
			}
			update(func(o *nui.ButtonOptions) { o.Leading, o.Loading = nil, true })
			if tt.HasExactText("AL") {
				t.Fatal("the leading loading icon did not replace the avatar")
			}
			_ = tt.Click("Account")
			tt.Key(0, ui.KeySpace)
			if calls != 1 {
				t.Fatal("a loading avatar button ran its action")
			}
			update(func(o *nui.ButtonOptions) { o.LoadingTrailing = true })
			if !tt.HasExactText("AL") {
				t.Fatal("a trailing loading icon hid the avatar")
			}
			update(func(o *nui.ButtonOptions) {
				o.Loading = false
				o.Avatar = &nui.AvatarOptions{Text: "AL", Alt: "Ada Lovelace", Size: nui.XS}
			})
			if d := diameter(); d < 23 || d > 24 {
				t.Fatalf("an explicit avatar size was overridden: %d", d)
			}
			if avatar.Size != nui.SizeDefault {
				t.Fatal("the button changed the avatar's options")
			}
			clean(t, tt)
		})
	}
}

// An avatar-only button is square; the avatar leads, mirrored right to left.
func TestButtonAvatarOnlyAndRTL(t *testing.T) {
	avatar := &nui.AvatarOptions{Icon: lucide.User(), Alt: "Account image"}
	calls := 0
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Row().Style(s.Gap(12)).Children(func() {
			nui.Button(theme, "", nui.ButtonOptions{Avatar: avatar, AccessibleLabel: "Account"}).OnClick(func() { calls++ })
			nui.Button(theme, "Profile", nui.ButtonOptions{Avatar: avatar, Trailing: lucide.ChevronDown(), Decoration: nui.Decoration{Slots: nui.Slots{nui.Leading: s.Background(magenta)}}})
		})
	}, 400, 120)
	if r := bounds(t, tt, "Account"); r.W != r.H {
		t.Errorf("an avatar-only button is not square: %v", r)
	}
	leads := func() bool {
		r := bounds(t, tt, "Profile")
		first, _, _ := magentaSpan(tt, r, r.Y+r.H/2)
		return first >= 0 && float32(first) < r.X+r.W/2
	}
	if !leads() {
		t.Error("left to right, the avatar is not at the start")
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if leads() {
		t.Error("right to left, the avatar is not at the right")
	}
	click(t, tt, "Account")
	tt.Key(0, ui.KeySpace)
	if calls != 2 || !tt.Focused("Account") {
		t.Errorf("an avatar-only button: %d actions, focused %v", calls, tt.Focused("Account"))
	}
	clean(t, tt)
}

// The link variant is not underlined on hover, and a block button pins its
// trailing icon to its end.
func TestButtonLinkAndBlockRecipe(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
			nui.Button(theme, "Docs", nui.ButtonOptions{Variant: nui.LinkVariant})
			ui.Box().Style(s.Width(300)).Children(func() {
				nui.Button(theme, "Continue", nui.ButtonOptions{Block: true, Trailing: lucide.ArrowRight(), AccessibleLabel: "Wide", Decoration: nui.Decoration{Slots: nui.Slots{nui.Trailing: s.TextColor(magenta)}}})
			})
		})
	}, 400, 200)
	_ = tt.Hover("Docs")
	tt.Advance(time.Second)
	// An underline is a row of ink across most of the label.
	r := bounds(t, tt, "Docs")
	ink := func(c color.RGBA) bool { return c.R < 200 || c.G < 200 || c.B < 200 }
	cols := countWhere(tt.Image(), ui.Rect{X: r.X, Y: r.Y + r.H/2, W: r.W, H: 1}, func(color.RGBA) bool { return true })
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		if n := countWhere(tt.Image(), ui.Rect{X: r.X, Y: float32(y), W: r.W, H: 1}, ink); n > cols*3/4 {
			t.Fatalf("the link button is underlined on hover: row %d has %d of %d", y, n, cols)
		}
	}
	wide := bounds(t, tt, "Wide")
	if wide.W != 300 {
		t.Errorf("a block button is %v wide, want its container's 300", wide.W)
	}
	_, last, n := magentaSpan(tt, wide, wide.Y+wide.H/2)
	// The arrow's glyph ends 4 DIPs inside its 20 DIP box (Lucide's 24
	// unit grid), which ends at the 10 DIP padding.
	if end := wide.X + wide.W - 10; n == 0 || float32(last) < end-6 || float32(last) > end {
		t.Errorf("the block's trailing icon ends at %d, want its box at the end padding %v", last, end)
	}
	clean(t, tt)
}

// A colour change on hover fades for Motion.Transition at Full and
// Reduced, shows at once at Off or for no duration, and turning animations
// off mid-fade shows the colour the button is going to.
func TestButtonColorTransitionDurationAndCancellation(t *testing.T) {
	for _, level := range []string{"full", "reduced", "off"} {
		for _, d := range []time.Duration{400 * time.Millisecond, 0, -time.Millisecond} {
			t.Run(fmt.Sprintf("%s/%s", level, d), func(t *testing.T) {
				off := ui.NewSignal(level == "off")
				tt := tester(t, func() {
					theme := nui.App(func() nui.AppConfig {
						a := nui.DefaultApp()
						a.Light.Motion.Transition, a.Dark.Motion.Transition = d, d
						a.DisableAnimations = off.Get()
						return a
					})
					ui.Row().Children(func() { nui.Button(theme, "Save", nui.ButtonOptions{}) })
				}, 300, 120)
				if level == "reduced" {
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				}
				tt.Advance(time.Second)
				r := bounds(t, tt, "Save")
				p := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
				idle := pixel(tt, p)
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: p.Y})
				tt.Frame()
				first := pixel(tt, p)
				tt.Advance(200 * time.Millisecond)
				mid := pixel(tt, p)
				tt.Advance(400 * time.Millisecond)
				final := pixel(tt, p)
				if final == idle {
					t.Fatal("hover did not change the colour")
				}
				rgb := func(c color.RGBA) s.Color { return s.RGB(c.R, c.G, c.B) }
				if d > 0 && level != "off" {
					if first == final || !between(mid, rgb(idle), rgb(final)) {
						t.Fatalf("the 400 ms fade has no middle: idle %v, first %v, mid %v, final %v", idle, first, mid, final)
					}
				} else if first != final || mid != final {
					t.Fatalf("the hover colour did not show at once: idle %v, first %v, mid %v, final %v", idle, first, mid, final)
				}
				tt.Advance(time.Second)
				tt.MoveTo(ui.Point{X: 295, Y: 115})
				tt.Advance(75 * time.Millisecond)
				off.Set(true)
				tt.Frame()
				if got := pixel(tt, p); got != idle {
					t.Fatalf("turning animations off kept a colour on its way: %v, want %v", got, idle)
				}
				clean(t, tt)
			})
		}
	}
}

// A Link's hover changes only its text colour, which shows at once.
func TestLinkHoverShowsAtOnce(t *testing.T) {
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Row().Children(func() { nui.Link(theme, "Documentation", nui.LinkOptions{}) })
	}, 300, 100)
	r := bounds(t, tt, "Documentation")
	snapshot := func() []color.RGBA {
		var px []color.RGBA
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				px = append(px, tt.Image().RGBAAt(x, y))
			}
		}
		return px
	}
	tt.Advance(300 * time.Millisecond)
	before := snapshot()
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	first := snapshot()
	if tt.FrameRequested() {
		t.Fatal("the link's hover asked for another frame")
	}
	tt.Advance(time.Second)
	if slices.Equal(before, first) {
		t.Fatal("hovering did not change the link")
	}
	if !slices.Equal(first, snapshot()) {
		t.Fatal("the link's hover colour went on changing after its first frame")
	}
	clean(t, tt)
}

// At Off a button's hover colour shows in the next frame and stays.
func TestButtonHoverAtOff(t *testing.T) {
	app := nui.DefaultApp()
	app.DisableAnimations = true
	tt := tester(t, func() {
		theme := nui.App(app)
		ui.Row().Children(func() { nui.Button(theme, "Hover me", nui.ButtonOptions{}) })
	}, 300, 120)
	r := bounds(t, tt, "Hover me")
	p := ui.Point{X: r.X + 3, Y: r.Y + r.H/2}
	idle := pixel(tt, p)
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: p.Y})
	tt.Frame()
	hover := pixel(tt, p)
	if hover == idle {
		t.Fatalf("the hover colour did not show in the next frame: %v", hover)
	}
	tt.Advance(time.Second)
	if got := pixel(tt, p); got != hover {
		t.Fatalf("the hover colour changed after its frame: %v -> %v", hover, got)
	}
	clean(t, tt)
}

// part-styling "Changing override at rest": a slot from the tokens applies
// at rest, and nui's hover look shows on hover, as MyGo takes only
// constants inside a state.
func TestButtonChangingSlotAtRest(t *testing.T) {
	light := nui.Light()
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		nui.Button(theme, "Save", nui.ButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{
			nui.Root: theme.Style(func(tk nui.Tokens) s.Attr { return s.Background(tk.Warning) }),
		}}})
	}, 240, 80)
	p := edge(t, tt, "Save")
	if got := pixel(tt, p); !shows(got, light.Warning) {
		t.Errorf("rest: %v, want the token's %v", got, light.Warning)
	}
	_ = tt.Hover("Save")
	tt.Advance(time.Second)
	if got, want := pixel(tt, p), over(light.Primary.Alpha(.75), light.Background); !shows(got, want) {
		t.Errorf("hover: %v, want nui's hover %v", got, want)
	}
	clean(t, tt)
}

// reactive-options "Labels are a value or a function": a label string the
// app's catalog said is said again in place as the language changes, in
// the text and the accessible name, as MyGo's own widgets do. Registration
// is process-wide, so the check runs in a child process.
func TestLabelsTranslateInPlace(t *testing.T) {
	if os.Getenv("NUI_SAY_CHILD") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestLabelsTranslateInPlace$", "-test.count=1")
		cmd.Env = append(os.Environ(), "NUI_SAY_CHILD=1", "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("child: %v\n%s", err, out)
		}
		return
	}
	cat, err := i18n.NewCatalog(fstest.MapFS{
		"en.json":      {Data: []byte(`{"@@locale": "en", "save": "Save", "docs": "Docs"}`)},
		"zh-Hans.json": {Data: []byte(`{"@@locale": "zh-Hans", "save": "保存", "docs": "文档"}`)},
	}, "en")
	if err != nil {
		t.Fatal(err)
	}
	i18n.Register(cat)
	say := func(key string) string {
		return i18n.Say(func(locale string) string { return cat.Format(locale, key, nil) })
	}
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Row().Children(func() {
			nui.Button(theme, say("save"), nui.ButtonOptions{})
			nui.Link(theme, say("docs"), nui.LinkOptions{})
		})
	}, 320, 80)
	tt.SetLocale("en")
	tt.Frame()
	if n := made(tt, func() { tt.SetLocale("zh-Hans") }); n != 0 {
		t.Errorf("the language made %d nodes", n)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "保存"); !ok {
		t.Errorf("button: %+v", tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleLink, "文档"); !ok {
		t.Errorf("link: %+v", tt.AccessAll())
	}
	clean(t, tt)
}

// Text an options function returns follows the language when the function
// reads it (docs/i18n.md).
func TestOptionsFollowLocale(t *testing.T) {
	tt := tester(t, func() {
		c := ui.Current()
		theme := nui.App(nui.DefaultApp())
		nui.Button(theme, "", func() nui.ButtonOptions {
			label := "Close"
			if c.Locale() == "zh-Hans" {
				label = "关闭"
			}
			return nui.ButtonOptions{Leading: lucide.X(), AccessibleLabel: label}
		})
	}, 240, 80)
	tt.SetLocale("en")
	tt.Frame()
	if n := made(tt, func() { tt.SetLocale("zh-Hans") }); n != 0 {
		t.Errorf("the language made %d nodes", n)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "关闭"); !ok {
		t.Errorf("the accessible label did not follow: %+v", tt.AccessAll())
	}
	clean(t, tt)
}
