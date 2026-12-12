# theming/app-theme Specification

## Purpose

Defines how an app gives a window its NuxtUI Go theme and how components follow it, so that appearance, palette, configuration and accessibility-preference changes restyle a running window without disturbing what the user is doing.

## Requirements

### Requirement: App configures the window from a value, a function or a signal
`nui.App` SHALL accept an `AppConfig`, a function returning one, or a signal holding one. It SHALL return the `Theme` that components take. A function or a signal SHALL be followed: the window's theme SHALL change when what they read or hold changes.

#### Scenario: Static configuration
- **GIVEN** a view that calls `nui.App(nui.DefaultApp())` and shows a solid Button
- **WHEN** the window first appears in a light appearance
- **THEN** the Button's background is the light theme's primary colour

#### Scenario: Configuration held in a signal
- **GIVEN** a view that calls `nui.App(config)` with `config` a signal of `AppConfig`, showing a solid Button
- **WHEN** the app sets `config` to a configuration whose primary palette is red
- **THEN** within `Motion.Transition` the Button's background is the red palette's primary shade

### Requirement: Theme changes restyle components in place
When the theme a component follows changes, the component SHALL show the new colours, sizes and fonts without making new elements. Focus, text being edited, selection, scroll position and open overlays SHALL be kept. This SHALL hold for the system's appearance, the configured mode and palettes, desktop text scale and contrast, and the effective motion preference of that window.

#### Scenario: System switches to dark
- **GIVEN** a window following the system appearance, showing a Button, a focused Input holding a draft, and a checked Checkbox
- **WHEN** the system appearance becomes dark
- **THEN** every component shows the dark theme's colours, no element is made, and the Input keeps focus and its draft

#### Scenario: Forced mode overrides the system
- **GIVEN** a window whose configuration signal has `Mode: nui.SystemMode` on a light system
- **WHEN** the app sets the mode to `nui.DarkMode`
- **THEN** the components show the dark theme while the system stays light

#### Scenario: Larger text from the desktop
- **GIVEN** a window showing a Button
- **WHEN** the desktop's text scale becomes 1.5
- **THEN** the Button's label is drawn 1.5 times larger and the Button grows to fit it, without being made anew

### Requirement: MyGo's own widgets and palette tokens follow the nui theme
The theme `App` gives the window SHALL also apply to MyGo widgets and to `s.Palette` colours used in the window. This includes widgets nui does not wrap, such as a plain `ui.TextInput`, scroll bars and the focus ring colour.

#### Scenario: A plain MyGo widget in a nui window
- **GIVEN** a window using `nui.App` with a red primary palette
- **WHEN** it shows a `ui.Checkbox` from MyGo, checked
- **THEN** the check box is drawn in the red primary colour

#### Scenario: Native corners respect a scoped theme and explicit styling
- **GIVEN** a themed subtree containing a built-in button with default corners and another with an explicit radius of zero
- **WHEN** the subtree's theme radius increases
- **THEN** the default button's corners grow rounder and the explicitly styled button keeps its square corners
- **AND** the change leaves controls outside the subtree unchanged

### Requirement: A subtree can show another theme
`nui.Themed(theme, children)` SHALL show its children, nui and MyGo widgets alike, in the given theme. Changes of that theme SHALL restyle only the subtree. Overlays opened from inside the subtree SHALL use its theme.

#### Scenario: Light and dark previews side by side
- **GIVEN** a window in the light appearance with a `Themed` subtree whose theme is always dark
- **WHEN** a Modal is opened from a Button inside the subtree
- **THEN** the subtree and the Modal use dark colours while the rest of the window stays light

### Requirement: Per-component defaults apply theme-wide
A `Theme` derived with `WithComponent` SHALL give every component of that kind shown with it the patched default colour, size, variant and part slots. An option set on an instance SHALL still win over the default. A derived theme SHALL follow its parent theme's changes.

#### Scenario: Default size for buttons
- **GIVEN** a theme derived with `WithComponent(nui.ComponentButton, nui.ComponentTheme{Size: nui.LG})`
- **WHEN** it shows one Button without a size and one with `Size: nui.XS`
- **THEN** the first Button uses the LG metrics and the second the XS metrics

#### Scenario: Derived theme follows the appearance
- **GIVEN** buttons shown with a derived theme in a window following the system appearance
- **WHEN** the system becomes dark
- **THEN** the buttons show dark colours and keep the derived default size

### Requirement: App elements can use the theme's tokens
An app SHALL be able to style its own elements from the current tokens through a style that follows the theme. That style SHALL update when the theme changes, without the app re-making its elements.

#### Scenario: Muted caption
- **GIVEN** a caption styled with the theme's muted text colour through the theme
- **WHEN** the system appearance changes to dark
- **THEN** the caption's colour becomes the dark theme's muted colour and the caption is not made anew

### Requirement: Theme reads are tracked, never silent
Components and `App` SHALL NOT read the theme, the appearance or the preferences in a way that is read once and never followed. A test view built only from nui components SHALL report no untracked reads, no signal writes outside handlers and no effects that never run again.

#### Scenario: Clean component tree
- **GIVEN** a Tester showing a window of nui components themed by `App`
- **WHEN** the appearance, the configuration and the preferences each change once
- **THEN** the Tester reports no untracked reads, no owned writes and no static effects
