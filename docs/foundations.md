# Themes and basic components

Call `App` to set up the window's theme, then pass the returned `Theme` to each component. This page covers theme configuration, style overrides, and basic components such as buttons, cards, avatars, and progress bars. For complete startup code, see the [minimal app](../examples/minimal/main.go).

| What you want to do | Where to look |
| --- | --- |
| Set light/dark mode, the primary color, or the font size | [App and theme](#app-and-theme) |
| Change the look of a component type or a single part | [Style overrides](#style-overrides) |
| Find a basic component and its parts | [Components and parts](#components-and-parts) |
| Add buttons, links, or avatars | [Buttons and links](#buttons-and-links), [Images, avatars, and icons](#images-avatars-and-icons) |
| Show progress or loading states | [Progress and animation](#progress-and-animation) |

## App and theme

### Create the config once, use it in the view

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

### Common theme fields

`NewTheme` derives every color role from a complete `Palettes` set. After changing a palette, regenerate both themes; assigning `Theme.Primary` directly changes only that field.

| Field | Default and purpose |
| --- | --- |
| `Mode` | `SystemMode` follows the system, as does a zero `AppConfig`; or choose `LightMode` / `DarkMode` |
| `FontSize` / `TextScale` | Base font size 14; component sizes scale from it, and `App` applies the system text scale |
| `Density` | 1. Scales spacing and padding without shrinking text; 0 or less means 1 |
| `Radius` | 6 DIP base corner radius; 0 gives square corners |
| `ContainerWidth` | Maximum content width, 1280 DIP |
| `Shadow` | `ShadowTokens{Color, Blur, OffsetY}`; apply it to a part with `Shadow: nui.Set(theme.Shadow)` |
| `Motion` | `Transition` (150 ms) times color fades and hover scaling, `Spin` a spinner turn (1 s), `Pulse` a Skeleton pulse (2 s). `Reduce` and `Disabled` set the [motion level](#motion-levels) |

Windows uses Segoe UI and Consolas by default; other platforms use system-ui and monospace. The library bundles no fonts, and fallback fonts can make controls taller.

### Color fields

| Purpose | Fields or default palettes |
| --- | --- |
| Semantic colors | Primary and Success are green, Secondary and Info blue, Warning yellow, Error red, Neutral slate |
| Accent shades | Usually shade 500 in light mode and 400 in dark mode |
| Text | `Dimmed`, `Muted`, `Toned`, `Text`, `Highlighted`, `Inverted` |
| Backgrounds | `Background`, `MutedBackground`, `Elevated`, `Accented`, `InvertedBackground` |
| Borders | `Border`, `BorderMuted`, `BorderAccented`, `BorderInverted` |

High contrast mode strengthens text, borders, and focus indicators, and uses shade 700 (light) or 300 (dark) for accents. Only then do the default Solid text colors pass a 4.5:1 contrast check; in normal mode, white on the default light primary is about 2.22:1. Check custom palettes yourself.

Neutral Solid Button, Badge, Alert, and Kbd use `InvertedBackground` with `Inverted` text.

### Motion levels

Every component resolves one of three motion levels from the theme it receives:

| Level | When | What animates |
| --- | --- | --- |
| Full | The default | Everything |
| Reduced | `Motion.Reduce` is set, or the system asks for reduced motion | Nothing moves, scales, slides, or rotates, and expanding content shows at once. Fades, color transitions, spinners, and the Skeleton pulse continue, as in Nuxt UI: a popup fades in without scaling |
| Off | `Motion.Disabled` is set | Nothing animates and no component requests animation frames |

`AppConfig.DisableAnimations` sets `Motion.Disabled` in both themes. It can change at runtime: the next build uses the new level without remounting, so focus, drafts, and selections stay. To turn motion off for part of a window, pass a theme with `Motion.Disabled` to those components, for example through `Themed`.

A component's `Animate` or `Transition` option can only turn its own animation down: `nui.Set(false)` stops it at any level, `nui.Set(true)` cannot turn it on at Off, and at Reduced it plays the reduced form.

These levels cover nui's animation. MyGo's own motion, such as scroll glide and the caret blink, follows only the system preference; call `c.DisableAnimations()` in the view to stop it too.

### Palettes and runtime switching

The 26 built-in palettes come from pinned Tailwind CSS data, keep their OKLCH values, and have 11 shades (50, 100, 200, …, 900, 950). `Palette.Shade` panics on any other shade.

Call functions such as `OrangePalette()` directly, or look one up with `PaletteByName("violet")`, which returns `(Palette, bool)`. Names are lowercase.

| Function | Names returned, in menu order |
| --- | --- |
| `PrimaryPaletteNames()` | red, orange, amber, yellow, lime, green, emerald, teal, cyan, sky, blue, indigo, violet, purple, fuchsia, pink, rose |
| `NeutralPaletteNames()` | slate, gray, zinc, neutral, stone, taupe, mauve, mist, olive |

The groups only help users pick; any palette can go in any field. Note that `NeutralPalette()` returns the gray palette named "neutral", while `Palettes.Neutral` is the theme field.

To switch colors at runtime, store the user's choice, regenerate `config.Light` and `config.Dark` from it, and keep calling `App(c, config)`. The Gallery's **Theme** menus show a complete example.

### Black and white primary color

`WithBlackPrimary()` returns a theme whose primary color is black in light mode and white in dark mode, with nothing else changed. Call it on both themes:

```go
config := nui.DefaultApp()
config.Light = config.Light.WithBlackPrimary()
config.Dark = config.Dark.WithBlackPrimary()
```

Black has no 11-shade palette, so it is not in `PrimaryPaletteNames()` and `PaletteByName("black")` finds nothing. To switch back, regenerate both themes from a palette.

## Style overrides

### Choose the scope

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

### Override order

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

### Styling a single part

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

## Components and parts

The part names below can be used in `UI`; parts that are not listed have no effect.

### Page structure and actions

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| App / Theme | `AppConfig` manages light/dark mode; `Theme` holds colors, sizes, and component defaults | Configured per component |
| Container | Centers content and limits its width. `MaxWidth` and `Padding` are `Optional[float32]` | Root |
| Main | A flexible main content area and the window's main landmark. Wrap it in `ui.Scroll` to scroll | Root |
| Icon | Displays a `*ui.SVG` with a size, color, and Label. Without a Label it is decorative | Root |
| Button | Colors, variants, sizes, icons, an avatar, and loading and disabled states | Root, Label, Leading, Trailing |
| Toggle | A bool-bound pressable button with separate inactive and active appearance | Root, Label, Leading, Trailing |
| ToggleGroup / ToggleGroupMultiple | Single or multiple selection with orientation and roving keyboard focus | Root, Item, Label, Leading, Trailing |
| Link | Opens a URL or runs app navigation. Supports Active, Color, and Disabled | Root, Label |

Container's horizontal padding follows the window width: 16 DIP below 640, 24 DIP below 1024, and 32 DIP above, times Density. An explicit `Padding` is fixed, and `nui.Set(0)` removes it.

A window has one main landmark. For a nested or preview `Main`, replace the role on the returned element: `nui.Main(c, t, body).Role(ui.RoleGroup)`.

### Displaying information

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Badge | A short label with Solid/Outline/Soft/Subtle, colors, sizes, Square, icons, and a leading avatar | Root, Label, Leading, Trailing |
| Card | Defaults to Outline. Title, description, Header, body, and Footer | Root, Header, Body, Footer, Label, Description |
| Alert | Defaults to Solid. Icon or avatar, Actions, and close options | Root, Body, Leading, Label, Description, Actions, Trailing |
| Empty | An empty state with an avatar or icon, title, description, builders, and Loading. `None` gives the "naked" look | Root, Header, Leading, Label, Description, Body, Actions, Footer |
| User | Avatar, chip, name, and description. Orientation, Disabled, and OnActivate | Root, Leading, Body, Label, Description |

An icon-only Badge gets equal padding on all sides. Inside a FieldGroup or FormField, a Badge inherits the size and joins the group's corners.

A nil Card body creates no body region, and separators appear only between regions that exist. Header, body, and footer keep separate identities, so removing the header keeps focus and selection in a body editor.

Alert's Avatar takes precedence over Icon. Actions sit below the body; `Orientation: nui.Set(nui.Horizontal)` places them beside it. A close button appears when OnClose or Close is set. OnClose runs once per activation, but **the alert does not hide itself**; your app updates its visibility.

User acts as a keyboard-activatable button only with `OnActivate`, and then scales its avatar on hover and focus. Without any `AvatarOptions` field set, no avatar is shown; set `Avatar: nui.AvatarOptions{Alt: name}` for initials. `User.Size` overrides the nested avatar and chip sizes. OnActivate does not route or open URLs.

Empty's Header replaces the whole default header, Leading only the icon area, and Body the default Actions. Loading changes only the leading icon; it does not disable Actions. The default title is a level-2 heading.

### Indicators, separators, and loading

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Avatar / AvatarGroup | One avatar, or overlapping avatars with stable IDs and an optional visible limit | Avatar: Root, Body, Label, Leading. Group: Root, Item |
| Chip | A badge indicator in a corner of its host, with Inset, Hidden, colors, sizes, and text. Without a host it shows on its own | Root, Indicator |
| Separator | A horizontal or vertical line with optional text, icon, avatar, or custom content | Root, Body, Label, Leading, Indicator |
| Kbd / FormatKey | Displays shortcut keys and platform modifiers. Does not register shortcuts | Root, Label |
| Skeleton | A loading placeholder, 160×16 DIP by default | Root |
| Progress / ProgressGroup | Single or segmented progress with sizes, colors, and orientation | Progress: Root, Indicator. ProgressGroup also has Segment, List, Item, Leading, Label, Trailing |

Separator's `Size` maps XS–XL to 1–5 DIP lines, aligned to whole device pixels. `Type` is Solid, Dashed, or Dotted, and `Position` is Center, Start, or End. Content precedence is `Content → Label → Icon → Avatar`. A vertical separator is 48 DIP tall by default. Set the stroke color with `UI[Indicator].Background`. The line is decorative: MyGo has no static separator role.

Chip is decorative too: include an important count or status in the host's `AccessibleLabel` or `Alt`. Its corner positions are physical and are not mirrored in RTL, and it never intercepts clicks on the host.

Kbd shows ordinary keys in uppercase and special keys such as Tab, Backspace, the arrows, and PageUp as symbols. `CmdOrCtrl` and `primary` show ⌘ on macOS and Ctrl elsewhere; `command` and `win` always show ⌘ and ⊞. Platform defaults to the current GOOS. The sizes are SM, MD, and LG; XS and XL are aliases for SM and LG.

### Buttons and links

Button has six variants: `Solid`, `Outline`, `Soft`, `Subtle`, `Ghost`, and `LinkVariant`. Colors are `Primary`, `Secondary`, `Success`, `Info`, `Warning`, `Error`, and `Neutral` (the older `Neutral bool` field still works). Sizes XS–XL have base heights of 24, 28, 32, 36, and 40 DIP, and grow with taller fonts.

A focused Button shows pressed feedback while Space is held and activates once on release; repeated key downs do not activate it. Unclaimed Enter activates on key down. Disabling the button or starting loading during a Space hold cancels the activation.

`Block` fills the available width and `Square` makes the button square. **Icon-only and avatar-only buttons must set `AccessibleLabel`**, or they panic.

`Loading` blocks clicks and keyboard activation and keeps the label. The spinner replaces the leading icon (or the avatar); `LoadingTrailing` moves it to the end, and `LoadingIcon` changes it. `Avatar` shows a leading avatar when there is no leading icon. `Active`, `ActiveColor`, and `ActiveVariant` style the active state.

MyGo draws disabled controls at 50% opacity. A child with `Disabled: false` cannot re-enable itself under a disabled parent.

When Link's URL is set, activation opens it through `Services.OpenURL`; otherwise use `.OnClick` on the returned element for in-app navigation. As on the web, Enter activates a link and Space does not; use Button where Space should work too.

### Toggle and ToggleGroup

`Toggle` binds a `*bool` using `ToggleButtonOptions` (separate from the legacy `ToggleOptions` alias behind `CheckboxOptions` and `SwitchOptions`). `ToggleGroup` binds a single `*T` and `ToggleGroupMultiple` binds `*SelectionState[T]`. Keep the bound state in your app model; icon-only toggles require `AccessibleLabel`.

```go
nui.Toggle(c.Key("favorite"), theme, &app.Favorite, nui.ToggleButtonOptions{
    Label: "Favorite", Leading: lucide.Heart(),
})

items := []nui.ToggleGroupItem[string]{
    {Value: "left", Label: "Left"},
    {Value: "center", Label: "Center"},
    {Value: "right", Label: "Right"},
}
nui.ToggleGroup(c.Key("alignment"), theme, &app.Alignment, items, nui.ToggleGroupOptions{})
nui.ToggleGroupMultiple(c.Key("filters"), theme, &app.Filters, items, nui.ToggleGroupOptions{})
```

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

In `ToggleGroup`, activating the active item clears `*value` to the zero value of `T` (**use nonzero keys** when empty is a distinct state). `PreventDeselect: true` keeps it selected and is ignored by `ToggleGroupMultiple`. Every item needs a unique, reflexive `Value` so selection and focus survive reordering.

Groups default to `Horizontal` with a 4 DIP gap (`Orientation: nui.Vertical` stacks them) and act as one Tab stop (`RovingFocus` and `Loop` default to `true`). Arrows and Home/End move focus without selecting, skipping disabled and loading items; horizontal arrows mirror in RTL. Click, Space release, or unclaimed Enter key down activates a toggle and runs `OnChange` once per user change (never for programmatic edits). Holding Space shows pressed feedback without repeated activation; disabling or loading during the hold cancels it. There is no read-only mode; use `Disabled`.

In groups, `Root` styles the container, `Item` styles each button, and `Label`, `Leading`, and `Trailing` style its parts. Per-item visual options and `Decoration` override group settings; item `Square` inherits unless set.

### Images, avatars, and icons

Avatar shows the first available of `Bitmap → Icon → Text → initials from Alt`. Decode images outside the view with `ui.DecodeBitmap` and pass nil on failure; your app handles downloading, caching, and errors. The image fills the avatar and is center-cropped. Sizes XS–XL are 24–40 DIP.

`Text` is shown as is, for example `+12`. Otherwise Avatar takes the first character of each of the first two words in Alt. The separate `Initials` helper uses different rules (first and last words, uppercase, two characters for a Chinese name); to use it, pass `Text: nui.Initials(name)`. To add a status badge, wrap the avatar in a Chip with `Inset: true`.

Every AvatarGroup and ProgressGroup item needs a unique, non-empty ID. AvatarGroup's positive `Max` limits the visible avatars and adds a `+n` avatar for the rest. `Overlap: nui.Set(0)` turns the overlap off, and Item's BorderWidth and BorderColor control the separating ring.

Lucide icons are functions such as `lucide.House()` and `lucide.FileJson2()`. Each returns a shared, read-only SVG; set color and size through the component. Icons are embedded separately, so the linker drops the ones you do not use. See the [icon docs](../icons/lucide/README.md).

### Progress and animation

**Skeleton**'s default height follows the text scale; explicit sizes do not. Call FillWidth on the returned element to fill the parent. The pulse fades its background once per `Motion.Pulse`, continues under reduced motion, and stops with `Animate: nui.Set(false)` or at Off. Set its color with `UI[Root].Background`. Your app decides when to show and hide placeholders.

**Progress**'s Max defaults to 100; a non-positive or non-finite Max panics, and a non-finite value counts as 0. Label is the accessible name; compose visible percentage text yourself. Progress only displays the value you pass and has no change callback.

| Option | Behavior |
| --- | --- |
| `Indeterminate` / `Animation` | A two-second cycle along one of Nuxt UI's presets: `LoadingCarousel` (default), `LoadingCarouselInverse`, `LoadingSwing`, or `LoadingElastic`. An out-of-range value panics. Under reduced motion the bar spans the track and pulses; at Off it stays still at half length |
| Determinate value | Moves to the new amount over 200 ms at Full; otherwise changes at once |
| `Orientation` / `Inverted` | Horizontal progress fills from the start of the text direction; vertical is 160 DIP tall and fills from the top. Inverted reverses it |
| `UI[Indicator].Background` | The fill color; other Indicator fields have no effect |

**ProgressGroup** shows several segments on one track. Each value is clamped to 0–Max, and segments are shortened proportionally if their total exceeds Max. A legend appears once any item has a Label, Icon, or Build; Build replaces that item's whole legend row, and HideLegend removes the legend. Each item's UI overrides the group's parts of the same name. There is no per-segment role or click event.

**When animations stop:** a continuous animation requests frames only while it is visible. It stops when it scrolls out of view, unmounts, has Animate turned off, or the level is Off. A color transition rebuilds the view on each frame it runs (about ten builds over 150 ms), so an app with an expensive view can set `Motion.Transition` to 0. No component uses timer goroutines.

## Limitations

Styles are set through Go options and parts; CSS selectors and Vue slots are not supported. For platform, IME, and assistive technology limits, see [Compatibility and known limitations](compatibility.md).
