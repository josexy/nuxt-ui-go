//go:build nui_legacy

package nui_test

import (
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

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
	// Badge and Kbd are TestBadgeAndKbdSmallRadius.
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
		})
		nui.ModalWithOptions(c, th, &open, nui.ModalOptions{Title: "Modal title", Style: rename(nui.Label, "Modal heading")}, nil)
	}, 900, 600)
	tt.Advance(time.Second)
	// The Card title is TestEmptyCardParts.
	for _, title := range []string{"Side title", "Modal heading"} {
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
