<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Theme (`nui.Light`)

Manage shared colors, sizes, and component defaults.

- Category: Themes and basic components
- Functions: `Light`, `Dark`, `NewTokens`, `Set`, `DefaultPalettes`, `PaletteByName`, `PrimaryPaletteNames`, `NeutralPaletteNames`
- Types: `Theme`, `Tokens`, `ComponentTheme`, `Decoration`, `Slots`, `Optional`, `Color`, `Size`, `Variant`, `ButtonVariant`, `Orientation`, `Slot`, `Component`, `ShadowTokens`, `Palette`, `Palettes`, `Mode`, `MotionTokens`
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Theme` follows the tokens (`Tokens`): colors, typography, spacing, and component defaults. Use `WithComponent` to set defaults for a component type, override them on individual instances with Options, and style specific parts with `Slots`, MyGo style attributes for each part.

## Things to know

- Apply `WithBlackPrimary()` to both light and dark tokens for a black primary in light mode and white in dark mode.
- `ComponentTheme` sets defaults for `Color`, `Size`, `Variant`, and `Slots`; configure other options on each component.
- A constant slot style wins in every state; one that changes (a function, `s.When`, `theme.Style`) applies at rest only.

## API

```go
// PrimaryPaletteNames returns the built-in primary choices in display order.
// The returned slice belongs to the caller. Black is a mode-dependent override, not a palette.
func PrimaryPaletteNames() []string

// NeutralPaletteNames returns the built-in neutral choices in display order.
// The returned slice belongs to the caller. Black is a mode-dependent override, not a palette.
func NeutralPaletteNames() []string
```

### Theme

```go
// Theme follows the tokens that a window, or a part of it, shows. Components
// take a Theme and read it in their bindings, so that a change of mode,
// configuration or desktop preference restyles them in place, without
// making them anew. App returns the window's Theme.
//
// Read it with Get in a binding, a memo or an effect, which then follows it,
// or with Peek in a handler. Read in a component's body, Get reads once.
type Theme struct {
	// contains filtered or unexported fields
}

// App gives the window the theme of config and returns the Theme its
// components take. Call it once, at the top of the window's view. It
// follows config, the system's appearance and the desktop's preferences,
// and gives MyGo's own widgets and s.Palette the same colours.
func App[V AppConfigValue](config V) Theme

// Fixed is a Theme of tokens that never change. Unlike the Theme App
// returns, it does not follow the appearance or the desktop's preferences:
// for a part of a window that always shows one look (Themed), tests and
// previews.
func Fixed(t Tokens) Theme

// Derive returns a Theme whose tokens are fn of t's, following t: a part of
// a window with its motion off, or its own palette, that still follows the
// appearance.
//
// 	quiet := theme.Derive(func(t nui.Tokens) nui.Tokens { t.Motion.Disabled = true; return t })
func (t Theme) Derive(fn func(Tokens) Tokens) Theme

// Get returns the current tokens, followed by the binding, memo or effect
// that calls it. The zero Theme gives Light().
func (t Theme) Get() Tokens

// Peek returns the current tokens without following them, for handlers.
func (t Theme) Peek() Tokens

// Style is a style attribute that follows the tokens, for an app's own
// elements and for Slots:
//
// 	ui.Text("Saved").Style(theme.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Muted) }))
func (t Theme) Style(fn func(Tokens) s.Attr) s.Attr

// WithComponent returns a Theme whose tokens have patch over the component's
// defaults (Tokens.WithComponent), following t.
func (t Theme) WithComponent(component Component, patch ComponentTheme) Theme
```

### Tokens

```go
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
	// contains filtered or unexported fields
}

func Dark() Tokens

func Light() Tokens

func NewTokens(dark bool, p Palettes) Tokens

// Component returns the theme-wide defaults of component.
func (t Tokens) Component(component Component) ComponentTheme

// FollowPreferences applies desktop accessibility preferences once to an
// unscaled snapshot.
func (t Tokens) FollowPreferences(p ui.Preferences) Tokens

// Native is the MyGo theme of the tokens, for MyGo's own widgets and the
// s.Palette colours used in the window.
func (t Tokens) Native() *ui.Theme

// WithBlackPrimary returns a copy with a black primary in light mode and a white
// primary in dark mode. It also updates the primary palette so high contrast and
// components that use individual shades retain the monochrome primary.
// Apply it to both AppConfig snapshots after constructing their tokens.
func (t Tokens) WithBlackPrimary() Tokens

// WithComponent returns isolated tokens with patch over the component's
// defaults: its colour, size and variant where set, and its Slots after the
// ones it had. Caller maps are copied.
func (t Tokens) WithComponent(component Component, patch ComponentTheme) Tokens
```

### ComponentTheme

```go
// ComponentTheme holds a component's theme-wide defaults (Theme.WithComponent).
type ComponentTheme struct {
	Color   Color
	Size    Size
	Variant Variant
	// Slots style the component's parts wherever the theme shows it, under
	// each instance's own Slots.
	Slots Slots
}
```

### Decoration

```go
// Decoration is shared by components with named parts.
type Decoration struct {
	// Slots style the component's parts, over the theme's (ComponentTheme.Slots).
	Slots Slots
}
```

### Slots

```go
// Slots are MyGo style attributes for a component's named parts, applied
// over nui's look for each part, as Nuxt UI's ui prop:
//
// 	nui.ButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Of(s.Background(s.Palette.Warning), s.Radius(0))}}}
//
// A slot made of constant properties holds in every state: nui repeats it in
// each state look it gives the part (hover, pressed, keyboard focus,
// checked, invalid). A slot holding states of its own wins in those states.
// A slot holding values that change (a function, signal or memo, s.When,
// s.Dynamic or Theme.Style) applies over nui's look at rest and follows
// what it reads; give it the states whose look it should keep, as MyGo's
// state styles win over plain ones. Slots a component does not have are
// ignored, and no slot removes a part's role, name, focus or keyboard
// handling.
type Slots map[Slot]s.Attr
```

### Optional

```go
// Optional distinguishes inheritance from an explicit zero, false or transparent value.
type Optional[T any] struct {
	Value T
	Set   bool
}

// ParseNumber accepts empty input and finite numbers; AllowInvalid bypasses bounds.
func ParseNumber(text string, o InputNumberOptions) (Optional[float64], bool)

func Set[T any](v T) Optional[T]
```

### Color

```go
type Color uint8

const (
	ColorDefault Color = iota
	Primary
	Secondary
	Success
	Info
	Warning
	Error
	Neutral
)
```

### Size

```go
type Size uint8

const (
	SizeDefault Size = iota
	XS
	SM
	MD
	LG
	XL
)
```

### Variant

```go
type Variant uint8

const (
	VariantDefault Variant = iota
	Solid
	Outline
	Soft
	Subtle
	Ghost
	LinkVariant
	None
)
```

### ButtonVariant

```go
type ButtonVariant = Variant
```

### Orientation

```go
// Orientation describes the arrangement of a component's controls.
type Orientation uint8

const (
	Horizontal Orientation = iota
	Vertical
)
```

### Slot

```go
type Slot string

const (
	Root                Slot = "root"
	IncrementSlot       Slot = "increment"
	DecrementSlot       Slot = "decrement"
	Label               Slot = "label"
	Leading             Slot = "leading"
	Trailing            Slot = "trailing"
	Header              Slot = "header"
	Body                Slot = "body"
	Footer              Slot = "footer"
	Description         Slot = "description"
	Hint                Slot = "hint"
	Help                Slot = "help"
	ErrorSlot           Slot = "error"
	Indicator           Slot = "indicator"
	IconSlot            Slot = "icon"
	EmptyIconSlot       Slot = "emptyIcon"
	Editor              Slot = "editor"
	Segment             Slot = "segment"
	Panel               Slot = "panel"
	ContainerSlot       Slot = "container"
	CenterSlot          Slot = "center"
	XAxisSlot           Slot = "xAxis"
	YAxisSlot           Slot = "yAxis"
	Item                Slot = "item"
	EmptySlot           Slot = "empty"
	Thumb               Slot = "thumb"
	Backdrop            Slot = "backdrop"
	Trigger             Slot = "trigger"
	List                Slot = "list"
	Close               Slot = "close"
	BackSlot            Slot = "back"
	Actions             Slot = "actions"
	SeparatorSlot       Slot = "separator"
	First               Slot = "first"
	Previous            Slot = "previous"
	Next                Slot = "next"
	Last                Slot = "last"
	Ellipsis            Slot = "ellipsis"
	DateSlot            Slot = "date"
	StatusSlot          Slot = "status"
	LoadingSlot         Slot = "loading"
	LoadingIconSlot     Slot = "loadingIcon"
	ItemLabelSlot       Slot = "itemLabel"
	ItemLabelPrefixSlot Slot = "itemLabelPrefix"
	ItemLabelSuffixSlot Slot = "itemLabelSuffix"
	ItemLeadingSlot     Slot = "itemLeading"
	ItemTrailingSlot    Slot = "itemTrailing"
	GridSlot            Slot = "grid"
	GridRowSlot         Slot = "gridRow"
	HeadingSlot         Slot = "heading"
	CaptionSlot         Slot = "caption"
	WeekDaySlot         Slot = "weekDay"
	WeekNumberSlot      Slot = "weekNumber"
)
```

### Component

```go
type Component string

const (
	ComponentButton         Component = "button"
	ComponentToggle         Component = "toggle"
	ComponentToggleGroup    Component = "toggle-group"
	ComponentLink           Component = "link"
	ComponentBadge          Component = "badge"
	ComponentCard           Component = "card"
	ComponentAlert          Component = "alert"
	ComponentAvatar         Component = "avatar"
	ComponentAvatarGroup    Component = "avatar-group"
	ComponentChip           Component = "chip"
	ComponentSeparator      Component = "separator"
	ComponentKbd            Component = "kbd"
	ComponentSkeleton       Component = "skeleton"
	ComponentProgress       Component = "progress"
	ComponentProgressGroup  Component = "progress-group"
	ComponentEmpty          Component = "empty"
	ComponentUser           Component = "user"
	ComponentContainer      Component = "container"
	ComponentMain           Component = "main"
	ComponentIcon           Component = "icon"
	ComponentInput          Component = "input"
	ComponentTextarea       Component = "textarea"
	ComponentSelect         Component = "select"
	ComponentInputMenu      Component = "input-menu"
	ComponentPopover        Component = "popover"
	ComponentFormField      Component = "form-field"
	ComponentFieldGroup     Component = "field-group"
	ComponentCheckbox       Component = "checkbox"
	ComponentCheckboxGroup  Component = "checkbox-group"
	ComponentRadioGroup     Component = "radio-group"
	ComponentSwitch         Component = "switch"
	ComponentSlider         Component = "slider"
	ComponentScrollArea     Component = "scroll-area"
	ComponentTooltip        Component = "tooltip"
	ComponentModal          Component = "modal"
	ComponentToast          Component = "toast"
	ComponentDropdownMenu   Component = "dropdown-menu"
	ComponentContextMenu    Component = "context-menu"
	ComponentSlideover      Component = "slideover"
	ComponentTabs           Component = "tabs"
	ComponentCollapsible    Component = "collapsible"
	ComponentAccordion      Component = "accordion"
	ComponentBreadcrumb     Component = "breadcrumb"
	ComponentPagination     Component = "pagination"
	ComponentStepper        Component = "stepper"
	ComponentTimeline       Component = "timeline"
	ComponentBanner         Component = "banner"
	ComponentError          Component = "error"
	ComponentForm           Component = "form"
	ComponentInputNumber    Component = "input-number"
	ComponentInputTags      Component = "input-tags"
	ComponentPinInput       Component = "pin-input"
	ComponentInputRating    Component = "input-rating"
	ComponentListbox        Component = "listbox"
	ComponentSelectMenu     Component = "select-menu"
	ComponentCalendar       Component = "calendar"
	ComponentInputDate      Component = "input-date"
	ComponentInputTime      Component = "input-time"
	ComponentColorPicker    Component = "color-picker"
	ComponentTable          Component = "table"
	ComponentTree           Component = "tree"
	ComponentCommandPalette Component = "command-palette"
	ComponentNavigationMenu Component = "navigation-menu"
	ComponentDrawer         Component = "drawer"
	ComponentFileUpload     Component = "file-upload"
	ComponentChart          Component = "chart"
	ComponentCarousel       Component = "carousel"
	ComponentMarquee        Component = "marquee"
	ComponentSplitter       Component = "splitter"
	ComponentSidebar        Component = "sidebar"
	ComponentHeader         Component = "header"
	ComponentFooter         Component = "footer"
	ComponentFooterColumns  Component = "footer-columns"
)
```

### ShadowTokens

```go
type ShadowTokens struct {
	Color         s.Color
	Blur, OffsetY float32
}
```

### Palette

```go
// Palette stores shades 50,100,200,...,900,950 in that order.
type Palette [11]s.Color

func AmberPalette() Palette

func BluePalette() Palette

func CyanPalette() Palette

func EmeraldPalette() Palette

func FuchsiaPalette() Palette

func GrayPalette() Palette

func GreenPalette() Palette

func IndigoPalette() Palette

func LimePalette() Palette

func MauvePalette() Palette

func MistPalette() Palette

func NeutralPalette() Palette

func OlivePalette() Palette

func OrangePalette() Palette

// PaletteByName looks up a built-in palette by its lowercase name.
// Unknown names return a zero palette and false.
func PaletteByName(name string) (Palette, bool)

func PinkPalette() Palette

func PurplePalette() Palette

func RedPalette() Palette

func RosePalette() Palette

func SkyPalette() Palette

func SlatePalette() Palette

func StonePalette() Palette

func TaupePalette() Palette

func TealPalette() Palette

func VioletPalette() Palette

func YellowPalette() Palette

func ZincPalette() Palette

func (p Palette) Shade(shade int) s.Color
```

### Palettes

```go
type Palettes struct{ Primary, Secondary, Success, Info, Warning, Error, Neutral Palette }

func DefaultPalettes() Palettes
```

### Mode

```go
type Mode uint8

const (
	SystemMode Mode = iota
	LightMode
	DarkMode
)
```

### MotionTokens

```go
// MotionTokens set how much nui's components animate, and for how long.
//
// Components animate at one of three levels, which they take from the
// theme at each moment:
//   - Off, when Disabled is set: nothing animates, transitions, pulses or
//     spins, and no component asks for frames to animate.
//   - Reduced, when Reduce is set or the desktop asks for reduced motion:
//     nothing moves, scales, slides or rotates, while fades, colour
//     transitions, loading spinners and pulses go on.
//   - Full otherwise.
//
// App folds the desktop's preference into Reduce (FollowPreferences). A
// component's own Animate or Transition option can turn its animation down,
// never up past the level.
type MotionTokens struct {
	// Reduce asks for reduced motion, as the desktop's preference does.
	Reduce bool
	// Disabled turns nui's animation off. AppConfig.DisableAnimations sets it
	// in both themes.
	Disabled bool
	// Transition controls surface color transitions and avatar/rating scale
	// poses; nonpositive values are immediate. Spin is a spinner's turn and
	// Pulse a skeleton's or a reduced loading bar's pulse.
	Transition, Spin, Pulse time.Duration
}
```

### Related types

```go
// AppConfigValue is what App takes: a configuration, or a function or a
// signal giving one, which App follows.
type AppConfigValue interface {
	AppConfig | func() AppConfig | *ui.Signal[AppConfig]
}
```

Types documented in other references: `AppConfig` → [app.md](app.md), `InputNumberOptions` → [input-number.md](input-number.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### App and theme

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

#### Style overrides

##### Choose the scope

To change one component, set its color, size, variant, or `Slots` in that call's options. To style every component of a kind in part of a window, derive a theme with `WithComponent` and give it to those components:

```go
local := theme.WithComponent(nui.ComponentButton, nui.ComponentTheme{
	Color:   nui.Secondary,
	Variant: nui.Soft,
	Slots:   nui.Slots{nui.Root: s.Radius(999)},
})
nui.Button(local, "Local default", nui.ButtonOptions{})
nui.Button(local, "Square corners", nui.ButtonOptions{
	Color:   nui.Error,
	Variant: nui.Outline,
	Decoration: nui.Decoration{Slots: nui.Slots{
		nui.Root: s.Of(s.Radius(0), s.PaddingX(0)),
	}},
})
```

A derived theme never affects other regions or windows, and it follows its parent's changes, such as the appearance. To give MyGo's own widgets and `s.Palette` in a region the derived tokens too, show the region with `nui.Themed(local, func() { … })`, which makes a Column with the theme's background.

Unlike Nuxt UI's `Theme.props`, `ComponentTheme` holds only Color, Size, Variant, and Slots. Set behavior such as loading, disabled, and delays through each component's Options or your own builder functions.

##### Override order

Each later setting overrides the same property from earlier ones:

```text
Built-in component style
  → Component defaults and slots from the theme
  → Color / Variant / Size set on the instance
  → The instance's Slots
  → Style attributes added to the returned element
```

`Color` and `Variant` set backgrounds, foregrounds, and borders; `Size` sets font size, line height, weight, radius, padding, and gaps. Each overrides only those properties. Set the overall width and height on the returned element, for example `.Style(s.Width(s.Fill))`.

A slot takes any MyGo style attribute: `s.Background`, `s.TextColor`, `s.BorderColor`, `s.BorderWidth`, `s.Radius`, `s.Padding`, `s.Gap`, `s.FontSize`, `s.FontWeight`, `s.LineHeight`, `s.Opacity`, `s.Shadow`, and the rest, combined with `s.Of`. Fields of type `Optional[T]` tell unset from a value: `Optional[T]{}` is unset, while `Set(0)` and `Set(false)` are real values. In enums, Default usually means inherit.

##### Styling a single part

Every component with named parts takes `Decoration{Slots}` in its Options; the table below lists each component's parts:

```go
nui.Button(theme, "Export", nui.ButtonOptions{
	Leading: lucide.Download(),
	Decoration: nui.Decoration{Slots: nui.Slots{
		nui.Label:   s.FontWeight(s.Semibold),
		nui.Leading: theme.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Info) }),
	}},
})
```

Slots a component does not have are ignored. Custom-drawn parts take their color from their slot too: a Button's loading spinner takes the `TextColor` of its `Leading` slot, or of `Trailing` with `LoadingTrailing`. If you customize interaction through the returned element, keep the control's name, role, and focus behavior.

### Options and defaults

#### Theme-wide defaults

`Theme.WithComponent` derives a theme that gives every component of a kind shown with it a default colour, size, variant and slots. An option set on an instance still wins over the default, and the instance's slots apply over the theme's, property by property. A derived theme follows its parent's changes, such as the appearance.

```go
large := theme.WithComponent(nui.ComponentButton, nui.ComponentTheme{
	Size:  nui.LG,
	Slots: nui.Slots{nui.Root: s.Radius(0)},
})
nui.Button(large, "Large", nui.ButtonOptions{})
nui.Button(large, "Small", nui.ButtonOptions{Size: nui.XS})
```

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
}

func (app *model) view(theme nui.Theme) {
	local := theme.WithComponent(nui.ComponentButton, nui.ComponentTheme{})
	nui.Button(local, "Local theme", nui.ButtonOptions{})
	nui.Button(local, "Instance override", nui.ButtonOptions{Color: nui.Warning})
	nui.Button(theme, "Part style override", nui.ButtonOptions{Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Of(s.Radius(999), s.PaddingX(24))}}}).Style(s.AlignSelf(s.Start))
}

func main() {
	app := &model{}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Theme · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
