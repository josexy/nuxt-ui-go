<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# App

Configure the window theme and pass it to components.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `App`, `DefaultApp`, `Window`, `Themed`, `SupportedLocales`
- Types: `AppConfig`
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Call `nui.App(c, config)` at the start of your view and pass the returned theme to buttons, cards, and other components. Initialize `config` when creating the window to keep appearance and palette settings. See the complete program for window and language setup.

## Things to know

- `App` configures only the current window's theme; create windows with `mygo.NewWindow`.
- Set the app language globally with `mygo.App.SetLocale`; `AppConfig` has no per-window locale option.
- `AppConfig.DisableAnimations` turns off all component animation in both light and dark themes. System reduced motion only disables movement, scaling, and rotation while keeping fades, color transitions, and spinners.

## API

```go
// Themed builds a column with a local theme. It intentionally has layout and a
// background, just like ui.Themed. The callback executes in the current build.
func Themed(c *ui.Context, theme Theme, children func(Theme)) ui.Element

// SupportedLocales returns the bundled component languages, English first.
// An app without its own catalogs can declare these with
// mygo.App.SetLanguages(SupportedLocales()...) and switch all its windows with
// mygo.App.SetLocale("zh-Hans"), SetLocale("en"), or SetLocale("") for the system.
// Applications with catalogs declare their own languages instead.
func SupportedLocales() []string
```

### AppConfig

```go
// AppConfig owns no window or transient UI values. Copy it for independent windows.
type AppConfig struct {
	Mode        Mode
	Light, Dark Theme
	// DisableAnimations turns nui's animation off in both themes, whatever
	// the mode (MotionTokens.Disabled). It does not stop MyGo's own motion,
	// such as scroll glides, which follow the desktop's preference; call
	// c.DisableAnimations for the app's own.
	DisableAnimations bool
}

func DefaultApp() AppConfig

func (a AppConfig) Resolve(systemDark bool, prefs ui.Preferences) Theme
```

Types documented in other references: `Mode` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### App and theme

##### Create the config once, use it in the view

Create the config when you create the window and keep it in your app model. This example sets the primary color to blue and the neutral color to zinc:

```go
config := nui.DefaultApp()
config.Mode = nui.SystemMode // or LightMode / DarkMode

palettes := nui.DefaultPalettes()
palettes.Primary = nui.BluePalette()
palettes.Neutral = nui.ZincPalette()
config.Light = nui.NewTheme(false, palettes)
config.Dark = nui.NewTheme(true, palettes)
config.Light.Radius, config.Dark.Radius = 8, 8
config.Light.Density, config.Dark.Density = .9, .9
```

Call `App` at the start of the view on every build, but do not repeat the setup above there, or you overwrite changes made at runtime:

```go
theme := nui.App(c, config)
nui.Button(c.Key("save"), theme, "Save", nui.ButtonOptions{
    Color: nui.Primary,
    Variant: nui.Solid,
    Size: nui.MD,
    Leading: lucide.Check(),
}).OnClick(save)
```

`App` sets the window's native theme from the config and the system preferences, so call it before any `Window` or `Themed` call in the same build. You still create windows with `mygo.NewWindow`, and notifications need a separate `ToastViewport`.

The returned theme already includes the system preferences. **Do not write it back to `config.Light` or `config.Dark`**, or text scaling is applied twice. For full control, use the lower-level `Window(c, theme)`, which applies no system preferences.

##### Common theme fields

`NewTheme` derives every color role from a complete `Palettes` set. After changing a palette, regenerate both themes; assigning `Theme.Primary` directly changes only that field.

| Field | Default and purpose |
| --- | --- |
| `Mode` | `SystemMode` follows the system, as does a zero `AppConfig`; or choose `LightMode` / `DarkMode` |
| `FontSize` / `TextScale` | Base font size 14; component sizes scale from it, and `App` applies the system text scale |
| `Density` | 1. Scales spacing and padding without shrinking text; 0 or less means 1 |
| `Radius` | 6 DIP base corner radius; 0 gives square corners |
| `ContainerWidth` | Maximum content width, 1280 DIP |
| `Shadow` | `ShadowTokens{Color, Blur, OffsetY}`; apply it to a part with `Shadow: nui.Set(theme.Shadow)` |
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

`AppConfig.DisableAnimations` sets `Motion.Disabled` in both themes. It can change at runtime: the next build uses the new level without remounting, so focus, drafts, and selections stay. To turn motion off for part of a window, pass a theme with `Motion.Disabled` to those components, for example through `Themed`.

A component's `Animate` or `Transition` option can only turn its own animation down: `nui.Set(false)` stops it at any level, `nui.Set(true)` cannot turn it on at Off, and at Reduced it plays the reduced form.

These levels cover nui's animation. MyGo's own motion, such as scroll glide and the caret blink, follows only the system preference; call `c.DisableAnimations()` in the view to stop it too.

##### Palettes and runtime switching

The 26 built-in palettes come from pinned Tailwind CSS data, keep their OKLCH values, and have 11 shades (50, 100, 200, …, 900, 950). `Palette.Shade` panics on any other shade.

Call functions such as `OrangePalette()` directly, or look one up with `PaletteByName("violet")`, which returns `(Palette, bool)`. Names are lowercase.

| Function | Names returned, in menu order |
| --- | --- |
| `PrimaryPaletteNames()` | red, orange, amber, yellow, lime, green, emerald, teal, cyan, sky, blue, indigo, violet, purple, fuchsia, pink, rose |
| `NeutralPaletteNames()` | slate, gray, zinc, neutral, stone, taupe, mauve, mist, olive |

The groups only help users pick; any palette can go in any field. Note that `NeutralPalette()` returns the gray palette named "neutral", while `Palettes.Neutral` is the theme field.

To switch colors at runtime, store the user's choice, regenerate `config.Light` and `config.Dark` from it, and keep calling `App(c, config)`.

##### Black and white primary color

`WithBlackPrimary()` returns a theme whose primary color is black in light mode and white in dark mode, with nothing else changed. Call it on both themes:

```go
config := nui.DefaultApp()
config.Light = config.Light.WithBlackPrimary()
config.Dark = config.Dark.WithBlackPrimary()
```

Black has no 11-shade palette, so it is not in `PrimaryPaletteNames()` and `PaletteByName("black")` finds nothing. To switch back, regenerate both themes from a palette.

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| App / Theme | `AppConfig` manages light/dark mode; `Theme` holds colors, sizes, and component defaults | Configured per component |

### Forms, dates, and data components

#### ColorPicker (excerpt)

Size (MD by default) sets the selection area from 152 to 184 DIP. The bound color updates immediately, while OnChange is throttled to every 50 ms; `Throttle: nui.Set(time.Duration(0))` disables throttling. App assignments are silent.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Under reduced motion, from the system or `Theme.Motion.Reduce`, components stop moving, scaling, sliding, and rotating, and keep fades, color transitions, spinners, and the Skeleton pulse, as Nuxt UI and MyGo do (see Motion levels). Accordion and Collapsible open at once there, where Nuxt UI keeps their height animation. `AppConfig.DisableAnimations` turns nui's animation off; MyGo's scroll glide and caret blink stop only if the app also calls `c.DisableAnimations()`.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct{ Notify bool }

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Card(c.Key("card"), t, nui.CardOptions{Title: "NuxtUI Go", Description: "Window theme and component defaults"}, func() {
		nui.Button(c.Key("save"), t, "Save changes", nui.ButtonOptions{AccessibleLabel: "Save changes"})
		nui.Switch(c.Key("notify"), t, &s.Notify, nui.SwitchOptions{Label: "Notifications"})
	})
}

func main() {
	s := &example{}

	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "App · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
