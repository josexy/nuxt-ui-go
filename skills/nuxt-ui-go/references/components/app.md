<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# App

Configure the window theme and pass it to components.

- Category: Themes and basic components
- Functions: `App`, `DefaultApp`, `Themed`, `SupportedLocales`
- Types: `AppConfig`
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Call `nui.App(config)` once at the top of your view and pass the returned theme to buttons, links, and other components. `config` is an `AppConfig`, a function returning one, or a `*ui.Signal[nui.AppConfig]` in the app model: set the signal to change the appearance or palette while the app runs, keeping focus and drafts. See the complete program for window and language setup.

## Things to know

- `App` configures only the current window's theme; create windows with `mygo.NewWindow`.
- Set the app language globally with `mygo.App.SetLocale`; `AppConfig` has no per-window locale option.
- `AppConfig.DisableAnimations` turns off all nui animation in both light and dark themes; MyGo's own motion, such as scrolling, follows the desktop's setting. System reduced motion only disables movement, scaling, and rotation while keeping fades, color transitions, and spinners.

## API

```go
// Themed shows children in theme: MyGo's widgets and s.Palette inside follow
// it too, and so do overlays opened from inside. It has layout and a
// background, as ui.Themed does.
func Themed(theme Theme, children func()) ui.Element

// SupportedLocales returns the bundled component languages, English first.
// An app without its own catalogs can declare these with
// mygo.App.SetLanguages(SupportedLocales()...) and switch all its windows with
// mygo.App.SetLocale("zh-Hans"), SetLocale("en"), or SetLocale("") for the system.
// Applications with catalogs declare their own languages instead.
func SupportedLocales() []string
```

### AppConfig

```go
// AppConfig owns no window or transient UI values. Copy it for independent
// windows.
type AppConfig struct {
	Mode        Mode
	Light, Dark Tokens
	// DisableAnimations turns nui's animation off in both themes, whatever
	// the mode (MotionTokens.Disabled). It does not stop MyGo's own motion,
	// such as scroll glides, which follow the desktop's preference; call
	// c.DisableAnimations for the app's own.
	DisableAnimations bool
}

func DefaultApp() AppConfig

// Resolve returns the tokens the configuration shows when the system's
// appearance is dark or not, with the desktop's preferences applied.
func (a AppConfig) Resolve(systemDark bool, prefs ui.Preferences) Tokens
```

Types documented in other references: `Mode` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Tokens` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### App and theme

##### Create the config once, give it to App

Make the configuration outside the view, when you create the window, and keep it in your app model. This example sets the primary color to blue and the neutral color to zinc:

```go
config := nui.DefaultApp()
config.Mode = nui.SystemMode // or LightMode / DarkMode

palettes := nui.DefaultPalettes()
palettes.Primary = nui.BluePalette()
palettes.Neutral = nui.ZincPalette()
config.Light = nui.NewTokens(false, palettes)
config.Dark = nui.NewTokens(true, palettes)
config.Light.Radius, config.Dark.Radius = 8, 8
config.Light.Density, config.Dark.Density = .9, .9
```

Call `App` once, at the top of the window's view, and pass the `Theme` it returns to each component:

```go
theme := nui.App(config)
nui.Button(theme, "Save", nui.ButtonOptions{
	Color:   nui.Primary,
	Variant: nui.Solid,
	Size:    nui.MD,
	Leading: lucide.Check(),
}).OnClick(save)
```

`App` sets the window's native theme from the configuration and the desktop's preferences, so MyGo's own widgets and `s.Palette` take the same colors. You still create windows with `mygo.NewWindow`, and notifications need a separate `ToastViewport`.

`Theme` is a handle, not a snapshot: it follows the configuration, the system's appearance and the desktop's preferences, and the components given it restyle in place when they change, keeping focus, drafts and selection. Read its tokens where MyGo follows the read, with `theme.Style(func(t nui.Tokens) s.Attr { … })` on an element or `theme.Get()` inside a binding; `theme.Peek()` reads them in a handler. The tokens already include the desktop's preferences: **do not write them back to `config.Light` or `config.Dark`**, or text scaling is applied twice. `AppConfig.Resolve(systemDark, prefs)` gives the tokens a configuration shows, for tests and tools.

##### Common token fields

`NewTokens` derives every color role from a complete `Palettes` set. After changing a palette, make both token sets again; assigning `Tokens.Primary` directly changes only that field.

| Field | Default and purpose |
| --- | --- |
| `Mode` | `SystemMode` follows the system, as does a zero `AppConfig`; or choose `LightMode` / `DarkMode` |
| `FontSize` / `TextScale` | Base font size 14; component sizes scale from it, and `App` applies the system text scale |
| `Density` | 1. Scales spacing and padding without shrinking text; 0 or less means 1 |
| `Radius` | 6 DIP base corner radius; 0 gives square corners |
| `ContainerWidth` | Maximum content width, 1280 DIP |
| `Shadow` | `ShadowTokens{Color, Blur, OffsetY}`; apply it to a part through its slot with `s.Shadow` |
| `Motion` | `Transition` (150 ms) times color fades and hover scaling, `Spin` a spinner turn (1 s), `Pulse` a Skeleton pulse (2 s). `Reduce` and `Disabled` set the motion level |

Windows uses Segoe UI and Consolas by default; other platforms use system-ui and monospace. The library bundles no fonts, and fallback fonts can make controls taller.

##### Color fields

| Purpose | Fields or default palettes |
| --- | --- |
| Semantic colors | Primary and Success are green, Secondary and Info blue, Warning yellow, Error red, Neutral slate |
| Accent shades | Usually shade 500 in light mode and 400 in dark mode |
| Text | `Dimmed`, `Muted`, `Toned`, `Text`, `Highlighted`, `Inverted` |
| Backgrounds | `Background`, `MutedBackground`, `Elevated`, `Accented`, `InvertedBackground` |
| Borders | `Border`, `BorderMuted`, `BorderAccented`, `BorderInverted` |

High contrast mode strengthens text, borders, and focus indicators, and uses shade 700 (light) or 300 (dark) for accents. Only then do the default Solid text colors pass a 4.5:1 contrast check; in normal mode, white on the default light primary is about 2.22:1. Check custom palettes yourself.

Neutral Solid Button, Badge, Alert, and Kbd use `InvertedBackground` with `Inverted` text.

##### Motion levels

Every component resolves one of three motion levels from the theme it receives:

| Level | When | What animates |
| --- | --- | --- |
| Full | The default | Everything |
| Reduced | `Motion.Reduce` is set, or the system asks for reduced motion | Nothing moves, scales, slides, or rotates, and expanding content shows at once. Fades, color transitions, spinners, and the Skeleton pulse continue, as in Nuxt UI: a popup fades in without scaling |
| Off | `Motion.Disabled` is set | Nothing animates and no component requests animation frames |

`AppConfig.DisableAnimations` sets `Motion.Disabled` in both token sets. It can change at runtime, when `App` follows a configuration function or signal: components take the new level in place, so focus, drafts, and selections stay. To turn motion off for part of a window, give those components a derived theme, `theme.Derive(func(t nui.Tokens) nui.Tokens { t.Motion.Disabled = true; return t })`.

A component's `Animate` or `Transition` option can only turn its own animation down: `nui.Set(false)` stops it at any level, `nui.Set(true)` cannot turn it on at Off, and at Reduced it plays the reduced form.

These levels cover nui's animation. MyGo's own motion, such as scroll glide and the caret blink, follows only the system preference; call `ui.Current().DisableAnimations()` in the view to stop it too.

##### Palettes and runtime switching

The 26 built-in palettes come from pinned Tailwind CSS data, keep their OKLCH values, and have 11 shades (50, 100, 200, …, 900, 950). `Palette.Shade` panics on any other shade.

Call functions such as `OrangePalette()` directly, or look one up with `PaletteByName("violet")`, which returns `(Palette, bool)`. Names are lowercase.

| Function | Names returned, in menu order |
| --- | --- |
| `PrimaryPaletteNames()` | red, orange, amber, yellow, lime, green, emerald, teal, cyan, sky, blue, indigo, violet, purple, fuchsia, pink, rose |
| `NeutralPaletteNames()` | slate, gray, zinc, neutral, stone, taupe, mauve, mist, olive |

The groups only help users pick; any palette can go in any field. Note that `NeutralPalette()` returns the gray palette named "neutral", while `Palettes.Neutral` is the token field.

To switch colors at runtime, keep the user's choice in a signal and give `App` a function that makes the configuration from it. `App` follows the function, and every component restyles in place:

```go
primary := ui.NewSignal("green") // in the app model
theme := nui.App(func() nui.AppConfig {
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName(primary.Get())
	return nui.AppConfig{Mode: nui.SystemMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}
})
```

A menu's handler then calls `primary.Set("violet")`.

##### Black and white primary color

`WithBlackPrimary()` returns tokens whose primary color is black in light mode and white in dark mode, with nothing else changed. Call it on both token sets:

```go
config := nui.DefaultApp()
config.Light = config.Light.WithBlackPrimary()
config.Dark = config.Dark.WithBlackPrimary()
```

Black has no 11-shade palette, so it is not in `PrimaryPaletteNames()` and `PaletteByName("black")` finds nothing. To switch back, make both token sets from a palette again.

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| App / Theme | `AppConfig` manages light/dark mode; `Theme` follows the tokens of colors and sizes, and component defaults | Configured per component |

### Forms, dates, and data components

#### ColorPicker (excerpt)

Size (MD by default) sets the selection area from 152 to 184 DIP. The bound color updates immediately, while OnChange is throttled to every 50 ms; `Throttle: nui.Set(time.Duration(0))` disables throttling. App assignments are silent.

### Migrating to the run-once API

#### Setting up the theme (excerpt)

`nui.App` takes the configuration and returns the `Theme` that components take. It no longer takes a Context, and it follows a configuration given as a function or a signal.

| 0.x | Now |
| --- | --- |
| `theme := nui.App(c, nui.AppConfig{…})` | `theme := nui.App(nui.AppConfig{…})`, or `nui.App(config)` with `config` a `*ui.Signal[nui.AppConfig]` or a `func() nui.AppConfig` |

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Under reduced motion, from the system or `Theme.Motion.Reduce`, components stop moving, scaling, sliding, and rotating, and keep fades, color transitions, spinners, and the Skeleton pulse, as Nuxt UI and MyGo do (see Motion levels). Accordion and Collapsible open at once there, where Nuxt UI keeps their height animation. `AppConfig.DisableAnimations` turns nui's animation off; MyGo's scroll glide and caret blink stop only if the app also calls `c.DisableAnimations()`.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Notify *ui.Signal[bool]
}

func (app *model) view(theme nui.Theme) {
	ui.Column().Style(s.Padding(20), s.Gap(12), s.Radius(8), s.BorderWidth(1), theme.Style(func(t nui.Tokens) s.Attr {
		return s.Of(s.Background(t.Background), s.BorderColor(t.Border))
	})).Children(func() {
		ui.Text("NuxtUI Go").Style(s.FontWeight(s.Semibold), theme.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Highlighted) }))
		ui.Text("Window theme and component defaults").Style(theme.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Muted) }))
		nui.Button(theme, "Save changes", nui.ButtonOptions{AccessibleLabel: "Save changes"})
		ui.Switch(app.Notify, "Notifications")
	})
}

func main() {
	app := &model{}
	app.Notify = ui.NewSignal(false)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}
	config.DisableAnimations = false

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "App · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
