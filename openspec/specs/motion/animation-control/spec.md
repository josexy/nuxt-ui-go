# motion/animation-control Specification

## Purpose
Defines how much nui's components animate (Full, Reduced or Off), where each level comes from, and how it takes precedence over per-component options. An app can then turn animation off for performance and still honour the user's reduced-motion preference.

## Requirements

### Requirement: Three motion levels
Every nui component SHALL resolve one motion level per build from the theme it receives:
- **Off** when the theme's motion is disabled;
- **Reduced** when it is not disabled and either the theme asks for reduced motion or the desktop does;
- **Full** otherwise.

Full SHALL be the default for a zero `AppConfig` and for `Light()` and `Dark()`.

#### Scenario: Default themes animate
- **GIVEN** a view that calls `nui.App(c, nui.AppConfig{})` on a desktop that does not ask for reduced motion
- **WHEN** a Switch is toggled
- **THEN** its thumb moves over several frames rather than in one

#### Scenario: System preference selects Reduced
- **GIVEN** a Tester created with `Preferences{ReduceMotion: true}` and a default `AppConfig`
- **WHEN** a Popover opens
- **THEN** the panel fades in without scaling

#### Scenario: Disabled wins over the preferences
- **GIVEN** a theme with motion disabled and `Motion.Reduce` also set, on a desktop that asks for reduced motion
- **WHEN** a Popover opens
- **THEN** the panel shows fully opaque, at full scale, in the first frame it appears

### Requirement: One app-wide switch turns animation off
`AppConfig` SHALL provide one switch that disables motion in both the light and dark themes it resolves, whatever the window's mode. Setting motion disabled on a single `Theme` SHALL disable animation for the components given that theme, including a subtree built with `Themed`.

#### Scenario: AppConfig switch covers both modes
- **GIVEN** an `AppConfig` with `DisableAnimations: true` and `Mode: SystemMode`
- **WHEN** the system switches from light to dark
- **THEN** the resolved dark theme also has motion disabled, and an opened Modal appears without animation

#### Scenario: A subtree can opt out
- **GIVEN** a window at Full, and a `Themed` subtree whose theme has motion disabled
- **WHEN** a Switch inside the subtree and a Switch outside it are toggled in the same frame
- **THEN** only the Switch outside the subtree animates its thumb

### Requirement: Off schedules no frames for motion
At Off, no nui component SHALL request animation frames, `After` frames or painted frames to animate. This covers transitions, poses, loops, pulses, spinners, countdown interpolation, autoplay and marquee travel. State changes SHALL appear in the frame that builds them.

#### Scenario: Idle window at Off stays idle
- **GIVEN** a window at Off that shows a loading Button, a Skeleton, an indeterminate Progress, a loading Table, a Marquee and a Carousel with Autoplay
- **WHEN** the Tester's clock advances by 2 s with no input
- **THEN** the view is built at most twice, and no frames are painted after the first

#### Scenario: State changes show at once
- **GIVEN** a window at Off
- **WHEN** a Tabs selection changes, an Accordion item opens and a Modal closes, in one frame
- **THEN** the next painted frame shows the moved indicator, the fully open item and no Modal, with no intermediate frame

### Requirement: Switching levels at run time
A change of motion level between builds SHALL take effect in the next build without remounting components or losing focus, drafts or selection. Turning motion off while an animation runs SHALL settle that animation within its remaining duration and SHALL start no new one.

#### Scenario: Turning animations off mid-transition
- **GIVEN** a Modal 50 ms into its 200 ms entrance at Full, with focus in its input and a draft typed
- **WHEN** the app sets `DisableAnimations` and the view rebuilds
- **THEN** the Modal is fully shown by 200 ms after it opened, its input keeps focus and the draft, and no further frames are requested

#### Scenario: Turning animations back on
- **GIVEN** a window at Off with a closed Collapsible
- **WHEN** the app clears `DisableAnimations` and then opens the Collapsible
- **THEN** the content height animates open

### Requirement: Component options cannot exceed the level
A component's `Animate` or `Transition` option SHALL be able to turn its animation off at any level. It SHALL NOT turn animation on at Off. At Reduced, `Animate: Set(true)` or `Transition: Set(true)` SHALL produce the Reduced form of the animation, not the Full one.

#### Scenario: Explicit true at Off
- **GIVEN** a window at Off and a Skeleton with `Animate: nui.Set(true)`
- **WHEN** 2 s pass
- **THEN** the Skeleton does not pulse and no frames are requested for it

#### Scenario: Explicit false at Full
- **GIVEN** a window at Full and a Modal with `Transition: nui.Set(false)`
- **WHEN** it opens and closes
- **THEN** it appears and disappears in single frames

#### Scenario: Explicit true at Reduced
- **GIVEN** a Tester with `ReduceMotion: true` and a Modal with `Transition: nui.Set(true)`
- **WHEN** it opens
- **THEN** it fades in without scaling

### Requirement: Settled components request no frames
At every level, once a component's animations have reached their targets it SHALL request no further frames, except for continuous activity indicators that the activity-indicator capability allows.

#### Scenario: Hovered button after its fade
- **GIVEN** a window at Full and a Button that the pointer moved onto
- **WHEN** 1 s passes with the pointer still
- **THEN** the view is not built and no frames are painted after the colour transition ends
