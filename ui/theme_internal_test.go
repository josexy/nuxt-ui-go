package nui

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// motionCase is tokens at a motion level: set on the tokens, or asked for
// by the desktop, which App folds into the tokens it resolves.
type motionCase struct {
	name    string
	tokens  func(Tokens) Tokens
	desktop bool
	level   motionLevel
}

func motionCases() []motionCase {
	return []motionCase{
		{name: "default", tokens: func(t Tokens) Tokens { return t }, level: motionFull},
		{name: "theme reduce", tokens: func(t Tokens) Tokens { t.Motion.Reduce = true; return t }, level: motionReduced},
		{name: "desktop reduce", tokens: func(t Tokens) Tokens { return t }, desktop: true, level: motionReduced},
		{name: "disabled", tokens: func(t Tokens) Tokens { t.Motion.Disabled = true; return t }, level: motionOff},
		{name: "disabled and reduce", tokens: func(t Tokens) Tokens { t.Motion.Disabled, t.Motion.Reduce = true, true; return t }, desktop: true, level: motionOff},
	}
}

func (c motionCase) resolve() Tokens {
	return c.tokens(Light()).FollowPreferences(ui.Preferences{ReduceMotion: c.desktop})
}

func TestMotionLevelHelpers(t *testing.T) {
	for _, tc := range motionCases() {
		th := tc.resolve()
		if got := th.motionLevel(); got != tc.level {
			t.Errorf("%s: motionLevel = %d, want %d", tc.name, got, tc.level)
		}
		if got, want := th.moves(), tc.level == motionFull; got != want {
			t.Errorf("%s: moves = %v, want %v", tc.name, got, want)
		}
		if got, want := th.fades(), tc.level != motionOff; got != want {
			t.Errorf("%s: fades = %v, want %v", tc.name, got, want)
		}
	}
}

// Surfaces fade their colours and shadows over Motion.Transition, at Full
// and Reduced, and change at once at Off or for no duration.
func TestColorTransitionHelper(t *testing.T) {
	light := Light()
	slow := light
	slow.Motion.Transition = 300 * time.Millisecond
	if light.fadeColors() != Dark().fadeColors() || light.fadeColors() == slow.fadeColors() {
		t.Error("color transition identity must depend on duration, not palette")
	}
	for i, first := range []uint8{transitionPose, transitionOpacityPose} {
		d := time.Duration(200+i) * time.Millisecond
		cachedTransition(transitionKey{d, first})
		pose := cachedTransition(transitionKey{d, transitionPose})
		both := cachedTransition(transitionKey{d, transitionOpacityPose})
		if !pose.Pose || pose.Opacity || !both.Pose || !both.Opacity {
			t.Errorf("mixed transitions at %v: pose=%+v, combined=%+v", d, pose, both)
		}
	}
	for _, tc := range motionCases() {
		for _, d := range []time.Duration{150 * time.Millisecond, 0, -time.Millisecond} {
			th := tc.resolve()
			th.Motion.Transition = d
			got := th.fadeColors()
			if want := d > 0 && tc.level != motionOff; (got != s.Attr{}) != want {
				t.Errorf("%s/%v: a transition %v, want %v", tc.name, d, got != s.Attr{}, want)
				continue
			}
			if d <= 0 || tc.level == motionOff {
				continue
			}
			tr, ok := transitions.Load(transitionKey{d, transitionColors})
			if !ok {
				t.Fatalf("%s/%v: the transition is not cached", tc.name, d)
			}
			if x := tr.(*ui.Transition); !x.Colors || !x.Shadow || x.Animation.Duration != d {
				t.Errorf("%s/%v: %+v, want colours and shadows over %v", tc.name, d, x, d)
			}
		}
	}
}

func TestDisableAnimationsCoversBothModes(t *testing.T) {
	for _, mode := range []Mode{SystemMode, LightMode, DarkMode} {
		for _, systemDark := range []bool{false, true} {
			a := AppConfig{Mode: mode, DisableAnimations: true}
			if th := a.Resolve(systemDark, ui.Preferences{}); !th.Motion.Disabled {
				t.Fatalf("mode %d systemDark=%v: resolved theme animates", mode, systemDark)
			}
		}
	}
	if th := (AppConfig{}).Resolve(false, ui.Preferences{}); th.Motion.Disabled || th.Motion.Reduce {
		t.Fatalf("a zero AppConfig does not animate fully: %+v", th.Motion)
	}
	// A theme's own Disabled stays without the app-wide switch.
	dark := Dark()
	dark.Motion.Disabled = true
	if th := (AppConfig{Mode: DarkMode, Light: Light(), Dark: dark}).Resolve(true, ui.Preferences{}); !th.Motion.Disabled {
		t.Fatal("the dark theme's Disabled was dropped")
	}
}

// Component defaults are copied in and out: a caller's map changes no
// theme, and instance options win over the theme's defaults.
func TestThemeOverridesAreIsolated(t *testing.T) {
	red := s.RGB(255, 0, 0)
	patch := Slots{Root: s.Of(s.PaddingX(30), s.Radius(20), s.Background(red))}
	base := Light()
	local := base.WithComponent(ComponentButton, ComponentTheme{Color: Secondary, Size: LG, Variant: Outline, Slots: patch})
	patch[Root] = s.Radius(500)
	exported := local.Component(ComponentButton)
	exported.Slots[Root] = s.Attr{}
	if base.Component(ComponentButton).Color != ColorDefault || base.Component(ComponentButton).Slots != nil {
		t.Fatal("deriving changed the base tokens")
	}
	if got := s.Resolve(local.Component(ComponentButton).Slots[Root]).Radius(); got != 20 {
		t.Fatalf("the theme's slots alias a caller's map: radius %v", got)
	}
	recipe := func(v ComponentTheme, st state) parts {
		return parts{Root: mergePart(controlStyle(local, buttonMetrics(local, v.Size)), appearance(local, v.Color, v.Variant, st))}
	}
	config, l := resolve(local, ComponentButton, ComponentTheme{Color: Primary, Size: MD, Variant: Solid}, ComponentTheme{Color: Success, Size: XS, Variant: Soft}, nil, recipe)
	if config.Color != Success || config.Size != XS || config.Variant != Soft {
		t.Fatalf("instance options ignored: %+v", config)
	}
	if got := l[Root].base.FontSize.Value; got != 12 {
		t.Fatalf("XS font size %v, want 12", got)
	}
	config, _ = resolve(local, ComponentButton, ComponentTheme{Color: Primary, Size: MD, Variant: Solid}, ComponentTheme{}, nil, recipe)
	if config.Color != Secondary || config.Size != LG || config.Variant != Outline {
		t.Fatalf("the theme's defaults ignored: %+v", config)
	}
	// A derived Theme keeps its parent's scope and follows its tokens.
	parent := Fixed(Light()).withScope(func(sc *scope) { sc.size = func() Size { return SM } })
	child := parent.WithComponent(ComponentButton, ComponentTheme{Size: LG})
	if child.sizeIn(SizeDefault) != SM || child.Get().Component(ComponentButton).Size != LG {
		t.Fatal("WithComponent dropped the scope or the patch")
	}
}

// Radii scale with the theme's Radius, as Nuxt's rounded-* follow --ui-radius.
func TestTokensRadiusScales(t *testing.T) {
	for _, c := range []struct{ token, v, want float32 }{{6, 6, 6}, {12, 6, 12}, {3, 2, 1}, {0, 8, 0}} {
		tk := Light()
		tk.Radius = c.token
		if got := tk.radius(c.v); got != c.want {
			t.Errorf("radius(%v) with Radius %v = %v, want %v", c.v, c.token, got, c.want)
		}
	}
}

func TestVerticalOrientation(t *testing.T) {
	if vertical(Horizontal) || !vertical(Vertical) {
		t.Fatal("orientation misread")
	}
	defer func() {
		if recover() == nil {
			t.Error("an invalid orientation did not panic")
		}
	}()
	vertical(Vertical + 1)
}

func TestHighContrastDefaultAccentText(t *testing.T) {
	luminance := func(c s.Color) float64 {
		linear := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= .04045 {
				return x / 12.92
			}
			return math.Pow((x+.055)/1.055, 2.4)
		}
		return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
	}
	for _, tk := range []Tokens{Light(), Dark()} {
		tk = tk.FollowPreferences(ui.Preferences{HighContrast: true})
		for _, accent := range []s.Color{tk.Primary, tk.Secondary, tk.Success, tk.Info, tk.Warning, tk.Error} {
			x, y := luminance(accent), luminance(tk.Inverted)
			if ratio := (math.Max(x, y) + .05) / (math.Min(x, y) + .05); ratio < 4.5 {
				t.Errorf("dark=%v high contrast solid text %.2f:1", tk.Dark, ratio)
			}
		}
	}
}

func TestBlackPrimaryTheme(t *testing.T) {
	palettes := DefaultPalettes()
	palettes.Neutral = MauvePalette()
	for _, dark := range []bool{false, true} {
		original := NewTokens(dark, palettes).WithComponent(ComponentButton, ComponentTheme{Size: XL})
		original.Radius, original.Density = 10, .8
		tk := original.WithBlackPrimary()
		want := s.Hex("#000000")
		if dark {
			want = s.Hex("#ffffff")
		}
		for _, highContrast := range []bool{false, true} {
			prefs := ui.Preferences{HighContrast: highContrast}
			got, baseline := tk.FollowPreferences(prefs), original.FollowPreferences(prefs)
			if got.Primary != want || got.Native().Accent != want || got.Native().AccentText != baseline.Inverted {
				t.Fatalf("incorrect Black primary/foreground: dark=%v highContrast=%v", dark, highContrast)
			}
			if got.Background != baseline.Background || got.Success != baseline.Success || got.Warning != baseline.Warning || got.Palettes.Neutral != palettes.Neutral {
				t.Fatal("Black primary changed other theme colors")
			}
			if got.Radius != 10 || got.Density != .8 || got.Component(ComponentButton).Size != XL {
				t.Fatal("Black primary discarded theme customization")
			}
		}
		if original.Palettes != palettes || original.Primary == want {
			t.Fatal("Black primary mutated the original snapshot")
		}
	}
}

// The generated palettes match the pinned reference shades, value for value.
func TestPalettesMatchPinnedShades(t *testing.T) {
	for _, c := range []struct {
		name      string
		got, want Palette
	}{
		{"RedPalette", RedPalette(), Palette{s.Oklch(0.97100, 0.013, 17.38), s.Oklch(0.93600, 0.032, 17.717), s.Oklch(0.88500, 0.062, 18.334), s.Oklch(0.80800, 0.114, 19.571), s.Oklch(0.70400, 0.191, 22.216), s.Oklch(0.63700, 0.237, 25.331), s.Oklch(0.57700, 0.245, 27.325), s.Oklch(0.50500, 0.213, 27.518), s.Oklch(0.44400, 0.177, 26.899), s.Oklch(0.39600, 0.141, 25.723), s.Oklch(0.25800, 0.092, 26.042)}},
		{"YellowPalette", YellowPalette(), Palette{s.Oklch(0.98700, 0.026, 102.212), s.Oklch(0.97300, 0.071, 103.193), s.Oklch(0.94500, 0.129, 101.54), s.Oklch(0.90500, 0.182, 98.111), s.Oklch(0.85200, 0.199, 91.936), s.Oklch(0.79500, 0.184, 86.047), s.Oklch(0.68100, 0.162, 75.834), s.Oklch(0.55400, 0.135, 66.442), s.Oklch(0.47600, 0.114, 61.907), s.Oklch(0.42100, 0.095, 57.708), s.Oklch(0.28600, 0.066, 53.813)}},
		{"GreenPalette", GreenPalette(), Palette{s.Oklch(0.98200, 0.018, 155.826), s.Oklch(0.96200, 0.044, 156.743), s.Oklch(0.92500, 0.084, 155.995), s.Oklch(0.87100, 0.15, 154.449), s.Oklch(0.79200, 0.209, 151.711), s.Oklch(0.72300, 0.219, 149.579), s.Oklch(0.62700, 0.194, 149.214), s.Oklch(0.52700, 0.154, 150.069), s.Oklch(0.44800, 0.119, 151.328), s.Oklch(0.39300, 0.095, 152.535), s.Oklch(0.26600, 0.065, 152.934)}},
		{"BluePalette", BluePalette(), Palette{s.Oklch(0.97000, 0.014, 254.604), s.Oklch(0.93200, 0.032, 255.585), s.Oklch(0.88200, 0.059, 254.128), s.Oklch(0.80900, 0.105, 251.813), s.Oklch(0.70700, 0.165, 254.624), s.Oklch(0.62300, 0.214, 259.815), s.Oklch(0.54600, 0.245, 262.881), s.Oklch(0.48800, 0.243, 264.376), s.Oklch(0.42400, 0.199, 265.638), s.Oklch(0.37900, 0.146, 265.522), s.Oklch(0.28200, 0.091, 267.935)}},
		{"SlatePalette", SlatePalette(), Palette{s.Oklch(0.98400, 0.003, 247.858), s.Oklch(0.96800, 0.007, 247.896), s.Oklch(0.92900, 0.013, 255.508), s.Oklch(0.86900, 0.022, 252.894), s.Oklch(0.70400, 0.04, 256.788), s.Oklch(0.55400, 0.046, 257.417), s.Oklch(0.44600, 0.043, 257.281), s.Oklch(0.37200, 0.044, 257.287), s.Oklch(0.27900, 0.041, 260.031), s.Oklch(0.20800, 0.042, 265.755), s.Oklch(0.12900, 0.042, 264.695)}},
	} {
		for i := range c.want {
			if c.got[i] != c.want[i] {
				t.Errorf("%s shade %d: %+v, want %+v", c.name, i, c.got[i], c.want[i])
			}
		}
	}
	if got, want := DefaultPalettes().Primary.Shade(500), GreenPalette()[5]; got != want {
		t.Errorf("default primary 500: %+v, want green 500 %+v", got, want)
	}
}

func TestTransitionCacheBoundsDistinctDurations(t *testing.T) {
	for i := range 200 {
		key := transitionKey{time.Duration(1000+i) * time.Microsecond, transitionColors}
		first := cachedTransition(key)
		if first != cachedTransition(key) || first.Animation.Duration != key.d || !first.Colors {
			t.Fatal("lost timing or pointer identity")
		}
	}
	count := 0
	transitions.Range(func(key, _ any) bool {
		if key.(transitionKey).kind == transitionColors {
			count++
		}
		return true
	})
	if count > transitionDurations {
		t.Fatalf("retained %d color transitions", count)
	}
}
