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

### Create the config once, give it to App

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

### Common token fields

`NewTokens` derives every color role from a complete `Palettes` set. After changing a palette, make both token sets again; assigning `Tokens.Primary` directly changes only that field.

| Field | Default and purpose |
| --- | --- |
| `Mode` | `SystemMode` follows the system, as does a zero `AppConfig`; or choose `LightMode` / `DarkMode` |
| `FontSize` / `TextScale` | Base font size 14; component sizes scale from it, and `App` applies the system text scale |
| `Density` | 1. Scales spacing and padding without shrinking text; 0 or less means 1 |
| `Radius` | 6 DIP base corner radius; 0 gives square corners |
| `ContainerWidth` | Maximum content width, 1280 DIP |
| `Shadow` | `ShadowTokens{Color, Blur, OffsetY}`; apply it to a part through its slot with `s.Shadow` |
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

`AppConfig.DisableAnimations` sets `Motion.Disabled` in both token sets. It can change at runtime, when `App` follows a configuration function or signal: components take the new level in place, so focus, drafts, and selections stay. To turn motion off for part of a window, give those components a derived theme, `theme.Derive(func(t nui.Tokens) nui.Tokens { t.Motion.Disabled = true; return t })`.

A component's `Animate` or `Transition` option can only turn its own animation down: `nui.Set(false)` stops it at any level, `nui.Set(true)` cannot turn it on at Off, and at Reduced it plays the reduced form.

These levels cover nui's animation. MyGo's own motion, such as scroll glide and the caret blink, follows only the system preference; call `ui.Current().DisableAnimations()` in the view to stop it too.

### Palettes and runtime switching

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

A menu's handler then calls `primary.Set("violet")`. The Gallery's **Theme** menus show a complete example.

### Black and white primary color

`WithBlackPrimary()` returns tokens whose primary color is black in light mode and white in dark mode, with nothing else changed. Call it on both token sets:

```go
config := nui.DefaultApp()
config.Light = config.Light.WithBlackPrimary()
config.Dark = config.Dark.WithBlackPrimary()
```

Black has no 11-shade palette, so it is not in `PrimaryPaletteNames()` and `PaletteByName("black")` finds nothing. To switch back, make both token sets from a palette again.

## Style overrides

### Choose the scope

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

### Override order

Each later setting overrides the same property from earlier ones:

```text
Built-in component style
  → Component defaults and slots from the theme
  → Color / Variant / Size set on the instance
  → The instance's Slots
  → Style attributes added to the returned element
```

`Color` and `Variant` set backgrounds, foregrounds, and borders; `Size` sets font size, line height, weight, radius, padding, and gaps. Each overrides only those properties. Set the overall width and height on the returned element, for example `.Style(s.Width(s.Fill))`.

A slot takes any MyGo style attribute: `s.Background`, `s.TextColor`, `s.BorderColor`, `s.BorderWidth`, `s.Radius`, `s.Padding`, `s.Gap`, `s.FontSize`, `s.FontWeight`, `s.LineHeight`, `s.Opacity`, `s.Shadow`, and the rest, combined with `s.Of`. Fields of type `Optional[T]` tell unset from a value: `Optional[T]{}` is unset, while `Set(0)` and `Set(false)` are real values. In enums, Default usually means inherit. See [Restyling parts with Slots](options.md#restyling-parts-with-slots) for slots that follow the theme or change.

### Styling a single part

Every component with named parts takes `Decoration{Slots}` in its Options; the [table below](#components-and-parts) lists each component's parts:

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

## Components and parts

The part names below are the keys of a component's `Slots`; parts that are not listed have no effect.

### Page structure and actions

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| App / Theme | `AppConfig` manages light/dark mode; `Theme` follows the tokens of colors and sizes, and component defaults | Configured per component |
| Container | Centers content and limits its width. `MaxWidth` and `Padding` are `Optional[float32]` | Root |
| Main | A flexible main content area and the window's main landmark. It takes no options; wrap it in `ui.Scroll` to scroll | Root, through the theme |
| Icon | Displays a `*ui.SVG` with a size, color, and Label. Without a Label it is decorative | Root |
| Button | Colors, variants, sizes, icons, an avatar, and loading and disabled states | Root, Label, Leading, Trailing |
| Toggle | A bool-bound pressable button with separate inactive and active appearance | Root, Label, Leading, Trailing |
| ToggleGroup / ToggleGroupMultiple | Single or multiple selection with orientation and roving keyboard focus | Root, Item, Label, Leading, Trailing |
| Link | Opens a URL or runs app navigation. Supports Active, Color, and Disabled | Root, Label |

`nui.Container(theme, props, children)` takes `ContainerOptions` or a function returning them, and runs `children` once, as the container is made. Its horizontal padding follows the window width: 16 DIP below 640, 24 DIP below 1024, and 32 DIP above, times Density; crossing a width restyles the container without making anything anew. An explicit `Padding` is fixed, and `nui.Set(0)` removes it. The instance's `Root` slot is over both.

A window has one main landmark. For a nested or preview `Main`, replace the role on the returned element as it is made: `nui.Main(theme, body).Role(ui.RoleGroup)`.

### Displaying information

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Badge | A short label with Solid/Outline/Soft/Subtle, colors, sizes, Square, icons, and a leading avatar | Root, Label, Leading, Trailing |
| Card | Defaults to Outline. Title, description, Header, body, and Footer | Root, Header, Body, Footer, Label, Description |
| Alert | Defaults to Solid. Icon or avatar, Actions, and close options | Root, Body, Leading, Label, Description, Actions, Trailing |
| Empty | An empty state with an avatar or icon, title, description, builders, and Loading. `None` gives the "naked" look | Root, Header, Leading, Label, Description, Body, Actions, Footer |
| User | Avatar, chip, name, and description. Orientation, Disabled, and OnActivate | Root, Leading, Body, Label, Description |

`nui.Badge(theme, label, props)` takes the label as a string, or a function, signal or memo giving one, and `BadgeOptions` or a function returning them; the badge follows both in place. An icon-only Badge gets equal padding on all sides. Inside a FieldGroup or FormField, a Badge inherits the size and joins the group's corners.

`nui.Card(theme, props, body)` takes `CardOptions` or a function returning them. The body runs once, as the card is made; a nil body creates no body region. The header shows while `Title`, `Description` or `Header` is set and the footer while `Footer` is, and `Header` and `Footer` run once each time their part is made. The body is never made anew, so removing the header keeps focus and selection in a body editor. One-device-pixel dividers appear only between regions that show, and not on a Solid card. The horizontal padding, and the body's vertical padding, are 16 DIP, or 24 DIP from a 640 DIP window.

`nui.Alert(theme, props)` takes `AlertOptions` or a function returning them. Alert's Avatar takes precedence over Icon; the icon lines up with the title, or is centered beside horizontal actions. Actions sit below the body; `Orientation: nui.Set(nui.Horizontal)` places them beside it. `Actions` runs once each time the actions are made, and they keep their focus and drafts as the orientation, the avatar and the texts change. A close button appears when OnClose or Close is set. OnClose runs once per activation, but **the alert does not hide itself**; your app shows it with `ui.Show` on a signal. The alert is a status named by its title: a changed title or description is read once.

User is a keyboard-activatable button when it is made with `OnActivate`; whether it is one is decided then, so make the User anew to change it. It then scales its avatar by 1.15 on hover and keyboard focus, through painting alone, over `Motion.Transition` at Full and at once otherwise; its name and description change color at once. Without any `AvatarOptions` field set, no avatar is shown; set `Avatar: nui.AvatarOptions{Alt: name}` for initials. `User.Size` overrides the nested avatar and chip sizes. `Leading` and `Body` replace the avatar and the text, and run once each time their part is made. OnActivate does not route or open URLs.

`nui.Empty(theme, props)` takes `EmptyOptions` or a function returning them. Empty's Header replaces the whole default header, Leading only the icon area, and Body the default Actions. Each of these, Actions and Footer runs once each time its part is made; the header, the body and the footer come and go separately, each keeping the others' focus. The leading avatar shows `Avatar.Image`, then `Avatar.Icon`, then the Loading spinner, then `Icon`, then the avatar's text; `s.TextColor` in the `Leading` slot colors the icon and the spinner. Loading changes only the leading icon; it does not disable Actions. The padding is 16, 24 or 32 DIP as the window widens. The default title is a level-2 heading.

### Indicators, separators, and loading

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Avatar / AvatarGroup | One avatar, or overlapping avatars with stable IDs and an optional visible limit | Avatar: Root, Body, Label, Leading. Group: Root, Item |
| Chip | A badge indicator in a corner of its host, with Inset, Hidden, colors, sizes, and text. Without a host it shows on its own | Root, Indicator |
| Separator | A horizontal or vertical line with optional text, icon, avatar, or custom content | Root, Body, Label, Leading, Indicator |
| Kbd / FormatKey | Displays shortcut keys and platform modifiers. Does not register shortcuts | Root, Label |
| Skeleton | A loading placeholder, 160×16 DIP by default | Root |
| Progress / ProgressGroup | Single or segmented progress with sizes, colors, and orientation | Progress: Root, Indicator. ProgressGroup also has Segment, List, Item, Leading, Label, Trailing |

Separator's `Size` maps XS–XL to 1–5 DIP lines, aligned to whole device pixels. `Type` is Solid, Dashed, or Dotted, and `Position` is Center, Start, or End. Content precedence is `Content → Label → Icon → Avatar`. A vertical separator is 48 DIP tall by default; set its length with `.Style(s.Height(…))` or the parent's layout. Set the stroke color with `s.Background` in the `Indicator` slot. `nui.Separator(theme, props)` takes `SeparatorOptions` or a function returning them. `Content` runs once each time the content is made, and the content keeps its focus and selection as `Position` and `Orientation` change: only the lines around it come and go. The line is decorative: MyGo has no static separator role.

Chip is decorative too: include an important count or status in the host's `AccessibleLabel` or `Alt`. Its content is a `func()` run once as the chip is made; `nil` shows the chip on its own. Its corner positions are physical and are not mirrored in RTL, and it never intercepts clicks on the host. It grows with its text and its `Indicator` slot's font and padding. The default MD marker is intentionally small at 8 DIP; for larger counts use a larger Size or set both font size and height in the Indicator slot.

`nui.Kbd(theme, keys, props)` takes the keys as a slice, or a function, signal or memo giving one, and makes anew only a key that changed. It shows ordinary keys in uppercase and special keys such as Tab, Backspace, the arrows, and PageUp as symbols. `CmdOrCtrl` and `primary` show ⌘ on macOS and Ctrl elsewhere; `command` and `win` always show ⌘ and ⊞. Platform defaults to the current GOOS. The sizes are SM, MD, and LG; XS and XL are aliases for SM and LG.

### Buttons and links

Button has six variants: `Solid`, `Outline`, `Soft`, `Subtle`, `Ghost`, and `LinkVariant`. Colors are `Primary`, `Secondary`, `Success`, `Info`, `Warning`, `Error`, and `Neutral` (the older `Neutral bool` field still works). Sizes XS–XL have base heights of 24, 28, 32, 36, and 40 DIP, and grow with taller fonts.

A focused Button shows pressed feedback while Space is held and activates once on release; repeated key downs do not activate it. Unclaimed Enter activates on key down. Disabling the button or starting loading during a Space hold cancels the activation.

`Block` fills the available width and `Square` makes the button square. **Icon-only and avatar-only buttons must set `AccessibleLabel`**, or they panic.

`Loading` blocks clicks and keyboard activation and keeps the label. The spinner replaces the leading icon (or the avatar); `LoadingTrailing` moves it to the end, and `LoadingIcon` changes it. `Avatar` shows a leading avatar when there is no leading icon. `Active`, `ActiveColor`, and `ActiveVariant` style the active state.

MyGo draws disabled controls at 50% opacity. A child with `Disabled: false` cannot re-enable itself under a disabled parent.

When Link's URL is set, activation opens it with the window's `OpenURL`; otherwise use `.OnClick` on the returned element for in-app navigation. As on the web, Enter activates a link and Space does not; use Button where Space should work too.

### Toggle and ToggleGroup

`Toggle` binds a `*ui.Signal[bool]` and takes `ToggleButtonOptions` (separate from the legacy `ToggleOptions` alias behind `CheckboxOptions` and `SwitchOptions`), or a function returning them, which it follows in place. `ToggleGroup` binds a `*ui.Signal[T]` and `ToggleGroupMultiple` a `*SelectionState[T]`, an ordered selection (see [reactive items and selection](inputs.md#reactive-items-and-selection)). Keep the bound state in your app model; icon-only toggles require `AccessibleLabel`.

```go
// The app model holds Favorite *ui.Signal[bool], Alignment *ui.Signal[string]
// and Filters *nui.SelectionState[string], made with ui.NewSignal and
// nui.NewSelection.
nui.Toggle(theme, app.Favorite, nui.ToggleButtonOptions{
    Label: "Favorite", Leading: lucide.Heart(),
})

items := []nui.ToggleGroupItem[string]{
    {Value: "left", Label: "Left"},
    {Value: "center", Label: "Center"},
    {Value: "right", Label: "Right"},
}
nui.ToggleGroup(theme, app.Alignment, items, nui.ToggleGroupOptions{})
nui.ToggleGroupMultiple(theme, app.Filters, items, nui.ToggleGroupOptions{})
```

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

In `ToggleGroup`, activating the active item sets the value to the zero value of `T` (**use nonzero keys** when empty is a distinct state). `PreventDeselect: true` keeps it selected and is ignored by `ToggleGroupMultiple`, which adds keys in the order the user presses them. The items are a slice, or a function, signal or memo giving one. Every item needs a unique, reflexive `Value`: each keeps its toggle, its focus and its pressed state by it as the items change, move or are renamed.

Groups default to `Horizontal` with a 4 DIP gap (`Orientation: nui.Vertical` stacks them) and act as one Tab stop (`RovingFocus` and `Loop` default to `true`). Arrows and Home/End move focus without selecting, skipping disabled and loading items; horizontal arrows mirror in RTL. Click, Space release, or unclaimed Enter key down activates a toggle and runs `OnChange`, and any `.OnChange` on the returned element, once per user change (never for the app's writes to the signal or the selection). Holding Space shows pressed feedback without repeated activation; disabling or loading during the hold cancels it. There is no read-only mode; use `Disabled`.

In groups, `Root` styles the container, `Item` styles each button, and `Label`, `Leading`, and `Trailing` style its parts. Per-item visual options override group settings, and an item's `Slots` (`Root`, `Label`, `Leading`, `Trailing`) go over the group's; item `Square` inherits unless set.

### Images, avatars, and icons

`nui.Avatar(theme, props)` takes `AvatarOptions` or a function returning them, and shows the first available of `Image → Icon → Text → initials from Alt`; a change of text restyles it in place, and a change between image, icon and text makes only its content anew. Decode images outside the view with `ui.DecodeBitmap` and pass nil on failure; your app handles downloading, caching, and errors. The image fills the avatar and is center-cropped. Sizes XS–XL are 24–40 DIP. `Alt`, or `Text` without it, names the avatar to assistive technology; with neither it is hidden from it.

`Text` is shown as is, for example `+12`. Otherwise Avatar takes the first character of each of the first two words in Alt. The separate `Initials` helper uses different rules (first and last words, uppercase, two characters for a Chinese name); to use it, pass `Text: nui.Initials(name)`. To add a status badge, wrap the avatar in a Chip with `Inset: true`.

Every AvatarGroup and ProgressGroup item needs a unique, non-empty ID. `nui.AvatarGroup(theme, items, props)` takes the items as a slice, or a function, signal or memo giving one, and keeps each avatar by its ID as they change or reorder. Its positive `Max` limits the visible avatars and adds a `+n` avatar for the rest. `Overlap: nui.Set(0)` turns the overlap off. The separating ring is an outer shadow in the background color: the `Item` slot changes it with `s.Shadow`, and `s.Shadow(s.BoxShadow{})` removes it.

Lucide icons are functions such as `lucide.House()` and `lucide.FileJson2()`. Each returns a shared, read-only SVG; set color and size through the component. Icons are embedded separately, so the linker drops the ones you do not use. See the [icon docs](../icons/lucide/README.md).

### Progress and animation

**Skeleton**'s default height follows the text scale; explicit sizes do not. Add `.Style(s.Width(s.Fill))` to the returned element to fill the parent. The pulse fades the whole placeholder once per `Motion.Pulse`, at paint, running no binding; it continues under reduced motion, and stops with `Animate: nui.Set(false)` or at Off. Set its color with `s.Background` in the `Root` slot, or on the returned element. Your app decides when to show and hide placeholders.

`nui.Progress(theme, value, props)` takes the value as a number, or a function, signal or memo giving one, and `ProgressOptions` or a function returning them. **Progress**'s Max defaults to 100; a non-positive or non-finite Max panics, and a non-finite value counts as 0. Label is the accessible name; compose visible percentage text yourself. Progress only displays the value you pass and has no change callback. Its indicator is painted: a new value, a preset's frames and the pulse run no binding and make nothing.

| Option | Behavior |
| --- | --- |
| `Indeterminate` / `Animation` | A two-second cycle along one of Nuxt UI's presets: `LoadingCarousel` (default), `LoadingCarouselInverse`, `LoadingSwing`, or `LoadingElastic`. An out-of-range value panics. Under reduced motion the bar spans the track and pulses; at Off it stays still at half length |
| Determinate value | Moves to the new amount over 200 ms at Full; otherwise changes at once |
| `Orientation` / `Inverted` | Horizontal progress fills from the start of the text direction; vertical is 160 DIP tall and fills from the top. Inverted reverses it |
| `s.Background` in the `Indicator` slot | The fill color; other Indicator attributes have no effect. The fill is painted, so it takes only a constant background, not `theme.Style`: give the options as a function to follow the theme |

**ProgressGroup** shows several segments on one track. `nui.ProgressGroup(theme, segments, props)` takes the segments as a slice, or a function, signal or memo giving one, and keeps each segment and its legend row by its ID as values change and segments move. Each value is clamped to 0–Max, and segments are shortened proportionally if their total exceeds Max. A legend appears once any item has a Label, Icon, or Build; Build replaces that item's whole legend row and runs once each time the row is made, and HideLegend removes the legend. Each item's Slots style its Segment, Item, Leading, Label and Trailing over the group's. There is no per-segment role or click event.

**When animations stop:** color transitions, spinners, the Skeleton pulse and Progress's indicator run at paint and run no binding. Progress's indeterminate indicator is painted, so it asks for no frames while it is out of view, unless it sits in a `ui.Show`, `ui.For` or `ui.DynamicOn`: MyGo paints what those hold out of view too. Spinners and the Skeleton pulse are MyGo animated values: they ask for frames while they play, in view or not, until they unmount, their Loading or Animate is turned off, or the level is Off. No component uses timer goroutines.

## Limitations

Styles are set through Go options and parts; CSS selectors and Vue slots are not supported. For platform, IME, and assistive technology limits, see [Compatibility and known limitations](compatibility.md).
