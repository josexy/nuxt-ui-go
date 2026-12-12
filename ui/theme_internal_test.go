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
