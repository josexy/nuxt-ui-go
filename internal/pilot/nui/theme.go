// Package nui is the MyGo 1.0 pilot of NuxtUI Go: the theme, the style
// layer, Button, Checkbox, Switch and Modal rewritten for MyGo's retained,
// signal-based ui. It is not public API; see ../README.md for what it
// decides and what it leaves out.
package nui

import (
	"runtime"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Palette stores shades 50,100,200,...,900,950 in that order.
type Palette [11]s.Color

func (p Palette) Shade(shade int) s.Color {
	if shade == 50 {
		return p[0]
	}
	if shade == 950 {
		return p[10]
	}
	if shade >= 100 && shade <= 900 && shade%100 == 0 {
		return p[shade/100]
	}
	panic("nui: palette shade must be 50, 100..900 or 950")
}

type Palettes struct{ Primary, Secondary, Success, Info, Warning, Error, Neutral Palette }

func DefaultPalettes() Palettes {
	return Palettes{GreenPalette(), BluePalette(), GreenPalette(), BluePalette(), YellowPalette(), RedPalette(), SlatePalette()}
}

type Mode uint8

const (
	SystemMode Mode = iota
	LightMode
	DarkMode
)

// MotionTokens set how much components animate: Off when Disabled, Reduced
// when Reduce is set or the desktop asks for less motion, Full otherwise.
type MotionTokens struct {
	Reduce, Disabled bool
	// Transition times colour changes of interactive surfaces; Spin is a
	// loading icon's turn.
	Transition, Spin time.Duration
}

type ShadowTokens struct {
	Color         s.Color
	Blur, OffsetY float32
}

// Tokens is a snapshot of the design tokens, what Theme was before MyGo 1.0.
// Components no longer take it: they take a Theme, which follows the tokens
// as the configuration, the appearance and the preferences change.
type Tokens struct {
	Dark                                                                bool
	Background, MutedBackground, Elevated, Accented, InvertedBackground s.Color
	Dimmed, Muted, Toned, Text, Highlighted, Inverted                   s.Color
	Border, BorderMuted, BorderAccented, BorderInverted                 s.Color
	Primary, Secondary, Success, Info, Warning, Error                   s.Color
	Radius, FontSize, Density, TextScale                                float32
	Font                                                                string
	Motion                                                              MotionTokens
	Shadow                                                              ShadowTokens
	HighContrast                                                        bool
	Palettes                                                            Palettes
	components                                                          map[Component]ComponentTheme
}

func Light() Tokens { return NewTokens(false, DefaultPalettes()) }
func Dark() Tokens  { return NewTokens(true, DefaultPalettes()) }

func NewTokens(dark bool, p Palettes) Tokens {
	t := Tokens{Dark: dark, Palettes: p, Radius: 6, FontSize: 14, Density: 1, TextScale: 1, Font: "system-ui",
		Motion: MotionTokens{Transition: 150 * time.Millisecond, Spin: time.Second},
		Shadow: ShadowTokens{Color: s.RGBA(0, 0, 0, .12), Blur: 12, OffsetY: 4}}
	if runtime.GOOS == "windows" {
		t.Font = "Segoe UI"
	}
	n := p.Neutral
	white := s.Hex("#ffffff")
	t.Background, t.MutedBackground, t.Elevated, t.Accented, t.InvertedBackground = white, n.Shade(50), n.Shade(100), n.Shade(200), n.Shade(900)
	t.Dimmed, t.Muted, t.Toned, t.Text, t.Highlighted, t.Inverted = n.Shade(400), n.Shade(500), n.Shade(600), n.Shade(700), n.Shade(900), white
	t.Border, t.BorderMuted, t.BorderAccented, t.BorderInverted = n.Shade(200), n.Shade(200), n.Shade(300), n.Shade(900)
	shade := 500
	if dark {
		shade = 400
		t.Background, t.MutedBackground, t.Elevated, t.Accented, t.InvertedBackground = n.Shade(900), n.Shade(800), n.Shade(800), n.Shade(700), white
		t.Dimmed, t.Muted, t.Toned, t.Text, t.Highlighted, t.Inverted = n.Shade(500), n.Shade(400), n.Shade(300), n.Shade(200), white, n.Shade(900)
		t.Border, t.BorderMuted, t.BorderAccented, t.BorderInverted = n.Shade(800), n.Shade(700), n.Shade(700), white
	}
	t.Primary, t.Secondary, t.Success, t.Info, t.Warning, t.Error = p.Primary.Shade(shade), p.Secondary.Shade(shade), p.Success.Shade(shade), p.Info.Shade(shade), p.Warning.Shade(shade), p.Error.Shade(shade)
	return t
}

func (t Tokens) spacing(v float32) float32 {
	if t.Density <= 0 {
		return v
	}
	return v * t.Density
}

func (t Tokens) text(v float32) float32 {
	scale, base := t.TextScale, t.FontSize
	if scale <= 0 {
		scale = 1
	}
	if base <= 0 {
		base = 14
	}
	return v * (base / 14) * scale
}

func (t Tokens) radius(v float32) float32 { return v * t.Radius / 6 }

func (t Tokens) color(c Color) s.Color {
	switch c {
	case Secondary:
		return t.Secondary
	case Success:
		return t.Success
	case Info:
		return t.Info
	case Warning:
		return t.Warning
	case Error:
		return t.Error
	case Neutral:
		return t.Highlighted
	default:
		return t.Primary
	}
}

func (t Tokens) focusColor(c Color) s.Color {
	color := t.color(c)
	if !t.HighContrast {
		color = color.Alpha(.25)
	}
	return color
}

// motionLevel is how much components animate with these tokens. The desktop's
// preference is already in Motion.Reduce (FollowPreferences).
type motionLevel uint8

const (
	motionFull motionLevel = iota
	motionReduced
	motionOff
)

func (t Tokens) motionLevel() motionLevel {
	switch {
	case t.Motion.Disabled:
		return motionOff
	case t.Motion.Reduce:
		return motionReduced
	}
	return motionFull
}

func (t Tokens) moves() bool { return t.motionLevel() == motionFull }
func (t Tokens) fades() bool { return t.motionLevel() != motionOff }

// FollowPreferences applies desktop accessibility preferences to an unscaled snapshot.
func (t Tokens) FollowPreferences(p ui.Preferences) Tokens {
	t.Motion.Reduce = t.Motion.Reduce || p.ReduceMotion
	t.HighContrast = t.HighContrast || p.HighContrast
	if p.TextScale > 0 {
		if t.TextScale <= 0 {
			t.TextScale = 1
		}
		t.TextScale *= p.TextScale
	}
	if t.HighContrast {
		shade := 700
		if t.Dark {
			shade = 300
		}
		p := t.Palettes
		t.Primary, t.Secondary, t.Success, t.Info, t.Warning, t.Error = p.Primary.Shade(shade), p.Secondary.Shade(shade), p.Success.Shade(shade), p.Info.Shade(shade), p.Warning.Shade(shade), p.Error.Shade(shade)
		t.Muted = t.Muted.Mix(t.Text, .5)
		t.Dimmed = t.Muted
		t.Border = t.Border.Mix(t.Text, .45)
		t.BorderAccented = t.BorderAccented.Mix(t.Text, .45)
	}
	return t
}

// Native is the MyGo theme of the tokens, for MyGo's own widgets and the
// s.Palette colours inside nui's.
func (t Tokens) Native() *ui.Theme {
	n := *ui.LightTheme()
	if t.Dark {
		n = *ui.DarkTheme()
	}
	n.Dark, n.Background = t.Dark, t.Background
	n.Surface, n.SurfaceHover, n.SurfacePressed = t.Background, t.Elevated, t.Accented
	n.Text, n.TextMuted, n.Border = t.Text, t.Muted, t.BorderAccented
	n.Accent, n.AccentHover, n.AccentPressed, n.AccentText = t.Primary, t.Primary.Alpha(.75), t.Primary.Alpha(.75), t.Inverted
	n.Danger, n.Warning, n.Success = t.Error, t.Warning, t.Success
	n.Focus, n.Selection = t.focusColor(Primary), t.Primary.Alpha(.20)
	n.Radius, n.Spacing, n.FontSize, n.Font = t.Radius, t.spacing(4), t.text(14), t.Font
	return &n
}

// Theme follows the tokens that a window, or a part of it, shows. Read it
// with Get in a binding, a memo or an effect, which then follows it; Peek
// reads it once. Components take a Theme, not Tokens, so that a change of
// mode, configuration or preference restyles them without making them anew.
type Theme struct{ get func() Tokens }

// Fixed is a Theme of tokens that never change, as for tests and previews.
func Fixed(t Tokens) Theme { return Theme{get: func() Tokens { return t }} }

func (t Theme) Get() Tokens {
	if t.get == nil {
		return Light()
	}
	return t.get()
}

func (t Theme) Peek() Tokens { return ui.Untrack(t.Get) }

// WithComponent returns a Theme whose tokens have patch over the component's
// global defaults, as Tokens.WithComponent does, following t.
func (t Theme) WithComponent(component Component, patch ComponentTheme) Theme {
	parent := t
	return Theme{get: func() Tokens { return parent.Get().WithComponent(component, patch) }}
}

// Style is a style that follows the tokens, for an app's own elements:
//
//	ui.Text("Saved").Style(theme.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Muted) }))
func (t Theme) Style(fn func(Tokens) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return fn(t.Get()) })
}

// AppConfig owns no window or transient UI values.
type AppConfig struct {
	Mode        Mode
	Light, Dark Tokens
	// DisableAnimations turns nui's animation off in both themes.
	DisableAnimations bool
}

func DefaultApp() AppConfig { return AppConfig{Light: Light(), Dark: Dark()} }

func (a AppConfig) Resolve(dark bool, prefs ui.Preferences) Tokens {
	if a.Light.Palettes == (Palettes{}) {
		a.Light = Light()
	}
	if a.Dark.Palettes == (Palettes{}) {
		a.Dark = Dark()
	}
	t := a.Light
	if dark {
		t = a.Dark
	}
	t.Motion.Disabled = t.Motion.Disabled || a.DisableAnimations
	return t.FollowPreferences(prefs)
}

// AppConfigValue is what App takes: a configuration, or a function or a
// signal giving one, which App follows.
type AppConfigValue interface {
	AppConfig | func() AppConfig | *ui.Signal[AppConfig]
}

type themePair struct {
	mode        Mode
	light, dark Tokens
}

// App gives the window the theme of config and returns the Theme its
// components take. Call it once, at the top of the window's view. It follows
// config, the system's appearance and the desktop's preferences.
func App[V AppConfigValue](config V) Theme {
	c := ui.Current()
	cfg := valueOf[AppConfig](config)
	pair := ui.NewMemo(func() *themePair {
		a, prefs := cfg(), c.Preferences()
		return &themePair{mode: a.Mode, light: a.Resolve(false, prefs), dark: a.Resolve(true, prefs)}
	})
	// The window's own theme: MyGo's widgets and s.Palette follow it. In the
	// system mode the window follows the appearance with the pair.
	ui.Watch(pair.Get, func(p, _ *themePair) {
		switch p.mode {
		case LightMode:
			c.SetTheme(p.light.Native())
		case DarkMode:
			c.SetTheme(p.dark.Native())
		default:
			c.SetThemes(p.light.Native(), p.dark.Native())
		}
	})
	// The appearance is read in a Watch made here, at the top of the view,
	// rather than in a memo, which could first run while the elements of a
	// Themed are made and read the Themed's theme.
	dark := ui.NewSignal(ui.Untrack(func() bool { return c.Theme().Dark }))
	ui.Watch(func() bool { return c.Theme().Dark }, func(v, _ bool) { dark.Set(v) })
	tokens := ui.NewMemo(func() *Tokens {
		p := pair.Get()
		if p.mode == DarkMode || (p.mode == SystemMode && dark.Get()) {
			return &p.dark
		}
		return &p.light
	})
	return Theme{get: func() Tokens { return *tokens.Get() }}
}

// Themed shows children in theme: MyGo's widgets and s.Palette inside follow
// it too. It has layout and a background, as ui.Themed does.
func Themed(theme Theme, children func()) ui.Element {
	return ui.Themed(func() *ui.Theme { return theme.Get().Native() }).Children(children)
}

// valueOf turns a value, or a function or signal giving one, into a function.
func valueOf[T any](v any) func() T {
	switch x := v.(type) {
	case T:
		return func() T { return x }
	case func() T:
		return x
	case interface{ Get() T }:
		return x.Get
	}
	panic("nui: unsupported value source")
}
