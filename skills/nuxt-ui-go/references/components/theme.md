<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Theme (`nui.Light`)

Manage shared colors, sizes, and component defaults.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Light`, `Dark`, `NewTheme`, `Set`, `DefaultPalettes`, `PaletteByName`, `PrimaryPaletteNames`, `NeutralPaletteNames`
- Types: `Theme`, `ComponentTheme`, `PartStyle`, `Decoration`, `Optional`, `Color`, `Size`, `Variant`, `ButtonVariant`, `Orientation`, `Slot`, `Styles`, `Component`, `ShadowTokens`, `Palette`, `Palettes`, `Mode`, `MotionTokens`
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Theme` stores colors, typography, spacing, and component defaults. Use `WithComponent` to set defaults for a component type, override them on individual instances with Options, and style specific parts with `UI`.

## Things to know

- Apply `WithBlackPrimary()` to both light and dark themes for a black primary in light mode and white in dark mode.
- `ComponentTheme` sets defaults for `Color`, `Size`, `Variant`, and `UI`; configure other options on each component.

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
// Theme is a value snapshot. The private component table is immutable; WithComponent copies it.
type Theme struct {
	Dark                                                                bool
	Background, MutedBackground, Elevated, Accented, InvertedBackground ui.Color
	Dimmed, Muted, Toned, Text, Highlighted, Inverted                   ui.Color
	Border, BorderMuted, BorderAccented, BorderInverted                 ui.Color
	Primary, Secondary, Success, Info, Warning, Error                   ui.Color
	Radius, FontSize, Density, TextScale, ContainerWidth                float32
	Font, MonoFont                                                      string
	Motion                                                              MotionTokens
	Shadow                                                              ShadowTokens
	HighContrast                                                        bool
	Palettes                                                            Palettes
	// contains filtered or unexported fields
}

// App must be called at the start of a view, before Window or Themed replace the system theme.
func App(c *ui.Context, config AppConfig) Theme

func Dark() Theme

func Light() Theme

func NewTheme(dark bool, p Palettes) Theme

// Window applies a value snapshot to this window for the current build.
// Pass the returned theme and the live Context explicitly to constructors.
func Window(c *ui.Context, theme Theme) Theme

func (t Theme) Component(component Component) ComponentTheme

// FollowPreferences applies desktop accessibility preferences once to an unscaled snapshot.
func (t Theme) FollowPreferences(p ui.Preferences) Theme

func (t Theme) Native() *ui.Theme

// WithBlackPrimary returns a copy with a black primary in light mode and a white
// primary in dark mode. It also updates the primary palette so high contrast and
// components that use individual shades retain the monochrome primary.
// Apply it to both AppConfig snapshots after constructing their themes.
func (t Theme) WithBlackPrimary() Theme

// WithComponent returns an isolated theme snapshot. Caller maps are copied.
func (t Theme) WithComponent(component Component, patch ComponentTheme) Theme
```

### ComponentTheme

```go
type ComponentTheme struct {
	Color   Color
	Size    Size
	Variant Variant
	UI      Styles
}
```

### PartStyle

```go
// PartStyle contains appearance and spacing only. It cannot remove roles or input behavior.
type PartStyle struct {
	Background, Foreground, BorderColor           Optional[ui.Color]
	Radius, BorderWidth, Opacity                  Optional[float32]
	FontSize, LineHeight, PaddingX, PaddingY, Gap Optional[float32]
	Font                                          Optional[string]
	Weight                                        Optional[int]
	Shadow                                        Optional[ShadowTokens]
}
```

### Decoration

```go
// Decoration is shared by components with several synchronous styling slots.
type Decoration struct {
	UI    Styles
	Style func(Slot, ui.Element)
}
```

### Optional

```go
// Optional distinguishes inheritance from an explicit zero, false or transparent value.
type Optional[T any] struct {
	Value T
	Set   bool
}

func ParseClockTime(text string, twelve, seconds bool) (Optional[ClockTime], bool)

func ParseDate(text string) (Optional[Date], bool)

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

### Styles

```go
type Styles map[Slot]PartStyle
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
	Color         ui.Color
	Blur, OffsetY float32
}
```

### Palette

```go
// Palette stores shades 50,100,200,...,900,950 in that order.
type Palette [11]ui.Color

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

func (p Palette) Shade(shade int) ui.Color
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
// Components animate at one of three levels, resolved for each build:
//   - Off, when Disabled is set: nothing animates, transitions, pulses or
//     spins, and no component asks for frames to animate.
//   - Reduced, when Reduce is set or the desktop asks for reduced motion:
//     nothing moves, scales, slides or rotates, while fades, colour
//     transitions, loading spinners and pulses go on.
//   - Full otherwise.
//
// A component's own Animate or Transition option can turn its animation down,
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
// ClockTime is a wall-clock value, not an instant. Conversion to a timezone is application-owned.
type ClockTime struct{ Hour, Minute, Second int }

func (v ClockTime) String() string

func (v ClockTime) Valid() bool
```

```go
// Date is a civil Gregorian date; it has no timezone or time of day.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

func DateFromTime(v time.Time) Date

func (d Date) AddDays(n int) Date

func (d Date) AddMonths(n int) Date

func (d Date) Compare(other Date) int

func (d Date) String() string

func (d Date) Valid() bool
```

Types documented in other references: `AppConfig` → [app.md](app.md), `InputNumberOptions` → [input-number.md](input-number.md).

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

#### Style overrides

##### Choose the scope

To change one component, set its color, size, or `UI` in that call's options. To style a group of components, create a local theme with `WithComponent` and apply it with `Themed`:

```go
local := theme.WithComponent(nui.ComponentButton, nui.ComponentTheme{
    Color: nui.Secondary,
    Variant: nui.Soft,
    UI: nui.Styles{nui.Root: {Radius: nui.Set(float32(999))}},
})
nui.Themed(c, local, func(inner nui.Theme) {
    nui.Button(c, inner, "Local default", nui.ButtonOptions{})
    nui.Button(c, inner, "Square corners", nui.ButtonOptions{
        Color: nui.Error,
        Variant: nui.Outline,
        UI: nui.Styles{nui.Root: {
            Radius: nui.Set(float32(0)),
            PaddingX: nui.Set(float32(0)),
        }},
    })
})
```

`WithComponent` and `Component` copy the configuration, so a local theme never affects other regions or windows. `Themed` creates a Column with a background, which you can configure further, and restores the outer native theme afterwards.

Unlike Nuxt UI's `Theme.props`, `ComponentTheme` holds only Color, Size, Variant, and UI. Set behavior such as loading, disabled, and delays through each component's Options or your own builder functions.

##### Override order

Each later setting overrides the same field from earlier ones:

```text
Built-in component style
  → Component defaults and UI from the window or local theme
  → Color / Variant / Size set on the instance
  → The instance's UI
  → The synchronous Style callback
  → Later changes on the returned element
```

`Color` and `Variant` set backgrounds, foregrounds, and borders; `Size` sets font size, line height, weight, radius, padding, and gaps. Each overrides only those fields. Set the overall width and height through options or on the returned element.

`PartStyle` covers foreground, background, border, radius, opacity, font, font size and weight, line height, padding, gap, and shadow. `Optional[T]{}` is unset, while `Set(0)`, `Set(false)`, and `Set(ui.Transparent)` are real overrides. In enums, Default usually means inherit.

##### Styling a single part

Most components take part styles through `Decoration{UI, Style}`. `UI` sets properties by part name; `Style` configures the MyGo element directly:

```go
nui.Card(c, theme, nui.CardOptions{
    Title: "Project",
    Decoration: nui.Decoration{
        UI: nui.Styles{nui.Body: {PaddingY: nui.Set(float32(12))}},
        Style: func(slot nui.Slot, part ui.Element) {
            if slot == nui.Footer {
                part.Wrap()
            }
        },
    },
}, func() {
    ui.Text(c, "Project description")
})
```

Button takes `Style(root, label, leading, trailing ui.Element)` and the text inputs `Style(root, editor, leading, trailing)` instead; parts that were not created arrive as zero Elements. Style configures only the current build, so never keep the Elements, parts, or Context. If you customize interaction, keep the control's name, role, and focus behavior.

Custom-drawn parts, such as loading spinners and the Skeleton pulse, take their color from `UI` (for example `UI[Leading].Foreground`); a `TextColor` or `Background` set in Style does not change it.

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

type example struct{}

func (s *example) view(c *ui.Context, t nui.Theme) {
	local := t.WithComponent(nui.ComponentButton, nui.ComponentTheme{})
	nui.Button(c.Key("local"), local, "Local theme", nui.ButtonOptions{})
	nui.Button(c.Key("override"), local, "Instance override", nui.ButtonOptions{Color: nui.Warning})
	nui.Button(c.Key("parts"), t, "Part style override", nui.ButtonOptions{UI: nui.Styles{nui.Root: {Radius: nui.Set(float32(999)), PaddingX: nui.Set(float32(24))}}}).AlignSelf(ui.Start)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Theme · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
