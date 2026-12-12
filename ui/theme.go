package nui

//go:generate go run ../internal/cmd/genpalettes -root ..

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

// MotionTokens set how much nui's components animate, and for how long.
//
// Components animate at one of three levels, which they take from the
// theme at each moment:
//   - Off, when Disabled is set: nothing animates, transitions, pulses or
//     spins, and no component asks for frames to animate.
//   - Reduced, when Reduce is set or the window asks for reduced motion:
//     nothing moves, scales, slides or rotates, while fades, colour
//     transitions, loading spinners and pulses go on.
//   - Full otherwise.
//
// App folds the window's effective preference into Reduce (FollowPreferences). A
// component's own Animate or Transition option can turn its animation down,
// never up past the level.
type MotionTokens struct {
	// Reduce asks for reduced motion even when the window allows full motion.
	Reduce bool
	// Disabled turns nui's animation off. AppConfig.DisableAnimations sets it
	// in both themes.
	Disabled bool
	// Transition controls surface color transitions and avatar/rating scale
	// poses; nonpositive values are immediate. Spin is a spinner's turn and
	// Pulse a skeleton's or a reduced loading bar's pulse.
	Transition, Spin, Pulse time.Duration
}

type ShadowTokens struct {
	Color         s.Color
	Blur, OffsetY float32
}

// Tokens is a snapshot of the design tokens: colours, metrics, fonts,
// motion and per-component defaults. It is plain data; the private
// component table is immutable and WithComponent copies it.
//
// Components do not take Tokens but a Theme, which follows the tokens as the
// configuration, the appearance and the desktop's preferences change.
type Tokens struct {
	Dark                                                                bool
	Background, MutedBackground, Elevated, Accented, InvertedBackground s.Color
	Dimmed, Muted, Toned, Text, Highlighted, Inverted                   s.Color
	Border, BorderMuted, BorderAccented, BorderInverted                 s.Color
	Primary, Secondary, Success, Info, Warning, Error                   s.Color
	Radius, FontSize, Density, TextScale, ContainerWidth                float32
	Font, MonoFont                                                      string
	Motion                                                              MotionTokens
	Shadow                                                              ShadowTokens
	HighContrast                                                        bool
	Palettes                                                            Palettes
	components                                                          map[Component]ComponentTheme
}

func Light() Tokens { return NewTokens(false, DefaultPalettes()) }
func Dark() Tokens  { return NewTokens(true, DefaultPalettes()) }

// WithBlackPrimary returns a copy with a black primary in light mode and a white
// primary in dark mode. It also updates the primary palette so high contrast and
// components that use individual shades retain the monochrome primary.
// Apply it to both AppConfig snapshots after constructing their tokens.
func (t Tokens) WithBlackPrimary() Tokens {
	t.Primary = s.Hex("#000000")
	if t.Dark {
		t.Primary = s.Hex("#ffffff")
	}
	for i := range t.Palettes.Primary {
		t.Palettes.Primary[i] = t.Primary
	}
	return t
}

func NewTokens(dark bool, p Palettes) Tokens {
	t := Tokens{Dark: dark, Palettes: p, Radius: 6, FontSize: 14, Density: 1, TextScale: 1, ContainerWidth: 1280, Font: "system-ui", MonoFont: "monospace",
		Motion: MotionTokens{Transition: 150 * time.Millisecond, Spin: time.Second, Pulse: 2 * time.Second},
		Shadow: ShadowTokens{Color: s.RGBA(0, 0, 0, .12), Blur: 12, OffsetY: 4}}
	if runtime.GOOS == "windows" {
		t.Font = "Segoe UI"
		t.MonoFont = "Consolas"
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

// motionLevel is how much components animate with some tokens
// (MotionTokens).
type motionLevel uint8

const (
	motionFull motionLevel = iota
	motionReduced
	motionOff
)

// motionLevel is the level of the tokens. The window's preference is in
// Motion.Reduce for the tokens App resolves (FollowPreferences).
func (t Tokens) motionLevel() motionLevel {
	switch {
	case t.Motion.Disabled:
		return motionOff
	case t.Motion.Reduce:
		return motionReduced
	}
	return motionFull
}

// moves reports whether components may move: scale, slide, rotate, reveal
// height, change width, travel and autoplay. Full only.
func (t Tokens) moves() bool { return t.motionLevel() == motionFull }

// fades reports whether components may change without moving: opacity,
// colour transitions, spinners and pulses. Full and Reduced.
func (t Tokens) fades() bool { return t.motionLevel() != motionOff }

// FollowPreferences applies desktop accessibility preferences once to an
// unscaled snapshot.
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
		// Stronger accents preserve readable inverted text in the default palettes.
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
// s.Palette colours used in the window.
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

// Theme follows the tokens that a window, or a part of it, shows. Components
// take a Theme and read it in their bindings, so that a change of mode,
// configuration or desktop preference restyles them in place, without
// making them anew. App returns the window's Theme.
//
// Read it with Get in a binding, a memo or an effect, which then follows it,
// or with Peek in a handler. Read in a component's body, Get reads once.
type Theme struct {
	get   func() Tokens
	scope *scope
	// fixed is set for a Fixed theme, whose tokens never change.
	fixed bool
}

// Fixed is a Theme of tokens that never change. Unlike the Theme App
// returns, it does not follow the appearance or the desktop's preferences:
// for a part of a window that always shows one look (Themed), tests and
// previews.
func Fixed(t Tokens) Theme { return Theme{get: func() Tokens { return t }, fixed: true} }

// Get returns the current tokens, followed by the binding, memo or effect
// that calls it. The zero Theme gives Light().
func (t Theme) Get() Tokens {
	if t.get == nil {
		return Light()
	}
	return t.get()
}

// Peek returns the current tokens without following them, for handlers.
func (t Theme) Peek() Tokens { return ui.Untrack(t.Get) }

// Derive returns a Theme whose tokens are fn of t's, following t: a part of
// a window with its motion off, or its own palette, that still follows the
// appearance.
//
//	quiet := theme.Derive(func(t nui.Tokens) nui.Tokens { t.Motion.Disabled = true; return t })
func (t Theme) Derive(fn func(Tokens) Tokens) Theme {
	parent := t
	return Theme{get: func() Tokens { return fn(parent.Get()) }, scope: t.scope}
}

// WithComponent returns a Theme whose tokens have patch over the component's
// defaults (Tokens.WithComponent), following t.
func (t Theme) WithComponent(component Component, patch ComponentTheme) Theme {
	patch.Slots = cloneSlots(patch.Slots)
	derived := t.Derive(func(tk Tokens) Tokens { return tk.WithComponent(component, patch) })
	derived.fixed = t.fixed
	return derived
}

// Style is a style attribute that follows the tokens, for an app's own
// elements and for Slots:
//
//	ui.Text("Saved").Style(theme.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Muted) }))
func (t Theme) Style(fn func(Tokens) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return fn(t.Get()) })
}

// scope is what a FormField, a FieldGroup or a Form gives the components
// made inside it, through the Theme they pass on.
type scope struct {
	// size is the size an unsized control takes, nil for none.
	size func() Size
	// group places a control in a FieldGroup, nil outside one.
	group func() groupPart
	// field associates a mounted control with its label and validation text.
	field *fieldScope
	// form owns mounted field/control registration, never application state.
	form *formMount
	// disabled tracks semantic nui disabling, excluding temporary form loading.
	disabled func() bool
}

// groupPart is where a control sits in a FieldGroup: its outer corners are
// rounded and its inner ones square.
type groupPart struct{ first, last, vertical bool }

func (t Theme) inScope() scope {
	if t.scope == nil {
		return scope{}
	}
	return *t.scope
}

// withScope returns t with fn applied to a copy of its scope.
func (t Theme) withScope(fn func(*scope)) Theme {
	sc := t.inScope()
	fn(&sc)
	t.scope = &sc
	return t
}

// sizeIn is the size a control with size takes: its own, or that of the
// FormField or FieldGroup it is in.
func (t Theme) sizeIn(size Size) Size {
	if size != SizeDefault || t.scope == nil || t.scope.size == nil {
		return size
	}
	return t.scope.size()
}

// AppConfig owns no window or transient UI values. Copy it for independent
// windows.
type AppConfig struct {
	Mode        Mode
	Light, Dark Tokens
	// DisableAnimations turns nui's animation off in both themes, whatever
	// the mode (MotionTokens.Disabled). It does not stop MyGo's own motion,
	// such as scroll glides, which follow the window's motion preference.
	// Use c.DisableAnimations to stop those too.
	DisableAnimations bool
}

func DefaultApp() AppConfig { return AppConfig{Light: Light(), Dark: Dark()} }

// Resolve returns the tokens the configuration shows when the system's
// appearance is dark or not, with the desktop's preferences applied.
func (a AppConfig) Resolve(systemDark bool, prefs ui.Preferences) Tokens {
	return a.tokens(a.Mode == DarkMode || (a.Mode == SystemMode && systemDark), prefs)
}

// tokens returns the light or dark tokens of the configuration.
func (a AppConfig) tokens(dark bool, prefs ui.Preferences) Tokens {
	// A zero config follows the system with the built-in palettes.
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
// components take. Call it once, at the top of the window's view. It
// follows config, the system's appearance and the desktop's preferences,
// and gives MyGo's own widgets and s.Palette the same colours.
func App[V AppConfigValue](config V) Theme {
	c := ui.Current()
	cfg := valueOf[AppConfig](config)
	pair := ui.NewMemoFunc(func() *themePair {
		a, prefs := cfg(), c.Preferences()
		return &themePair{mode: a.Mode, light: a.tokens(false, prefs), dark: a.tokens(true, prefs)}
	}, nil)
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
	tokens := ui.NewMemoFunc(func() *Tokens {
		p := pair.Get()
		if p.mode == DarkMode || (p.mode == SystemMode && dark.Get()) {
			return &p.dark
		}
		return &p.light
	}, nil)
	return Theme{get: func() Tokens { return *tokens.Get() }}
}

// Themed shows children in theme: MyGo's widgets and s.Palette inside follow
// it too, and so do overlays opened from inside. It has layout and a
// background, as ui.Themed does.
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
