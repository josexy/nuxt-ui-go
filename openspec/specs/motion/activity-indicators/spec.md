# motion/activity-indicators Specification

## Purpose
Defines how spinners, Skeleton, Progress, Table loading indicators, Marquee and Carousel autoplay respond to Full, Reduced and Off motion settings.

## Requirements

### Requirement: Loading spinners spin unless off
The loading icons of Button, Input, Textarea, Select, SelectMenu, InputMenu, Switch, Listbox, DropdownMenu and ContextMenu items, CommandPalette, InputDate, InputTime and Empty SHALL rotate once per `Motion.Spin` (1 s by default) at Full and at Reduced. They SHALL be still at Off, and when the component's `Animate` is `nui.Set(false)`.

#### Scenario: Spinner at Reduced
- **GIVEN** a Tester with `ReduceMotion: true` and a loading Button
- **WHEN** 250 ms pass
- **THEN** the loading icon is drawn a quarter turn from where it started

#### Scenario: Spinner at Off
- **GIVEN** a window at Off and a loading Input
- **WHEN** 2 s pass
- **THEN** the loading icon is drawn at the same angle in every frame, and no frames are requested for it

### Requirement: Skeleton pulses unless off
A Skeleton SHALL pulse its opacity once per `Motion.Pulse` (2 s by default) at Full and at Reduced. At Off, or with `Animate: nui.Set(false)`, it SHALL be drawn at constant opacity.

#### Scenario: Skeleton at Reduced
- **GIVEN** a Tester with `ReduceMotion: true` and a Skeleton
- **WHEN** 1 s passes
- **THEN** its drawn opacity differs from the opacity at the start

### Requirement: Progress offers Nuxt's indeterminate presets
An indeterminate Progress SHALL accept an animation preset: Carousel (the default), CarouselInverse, Swing or Elastic. Each follows Nuxt UI v4's motion over a 2 s cycle, mirrored right to left and running along a vertical track. An out-of-range preset SHALL be rejected the same way Table rejects one.

#### Scenario: Swing preset
- **GIVEN** a horizontal indeterminate Progress with the Swing preset at Full
- **WHEN** the clock advances through one 2 s cycle
- **THEN** the indicator travels from one end to the other and back, and is back at its starting position at 2 s

#### Scenario: Shared presets with Table
- **GIVEN** a Table with `LoadingAnimation: nui.TableLoadingElastic` and a Progress with the Elastic preset, both at Full
- **WHEN** both are drawn at the same clock time
- **THEN** their indicators cover the same fraction of their tracks

### Requirement: Indeterminate bars pulse in place at Reduced
At Reduced, an indeterminate Progress and Table's loading bar SHALL span their whole track and pulse their opacity, as Nuxt's `motion-reduce:animate-pulse`, instead of travelling. At Off, or with Progress `Animate: nui.Set(false)`, they SHALL be still: Progress shows a centred half-length indicator, and Table a full static bar.

#### Scenario: Table loading at Reduced
- **GIVEN** a Tester with `ReduceMotion: true` and a loading Table
- **WHEN** 1 s passes
- **THEN** the loading bar covers the full header width in every frame, and its opacity changes

#### Scenario: Progress at Off
- **GIVEN** a window at Off and an indeterminate Progress
- **WHEN** 2 s pass
- **THEN** the indicator stays centred at half the track length, and no frames are requested for it

### Requirement: Determinate progress moves to its value unless reduced
At Full, a determinate Progress SHALL move its indicator to a new value over 200 ms. At Reduced and Off, it SHALL show the new value at once.

#### Scenario: Value change at Reduced
- **GIVEN** a Tester with `ReduceMotion: true` and a Progress at 20
- **WHEN** the value becomes 80
- **THEN** the next painted frame shows the indicator at 80

### Requirement: Travelling content stops unless Full
Marquee travel and Carousel autoplay SHALL run only at Full. At Reduced and Off, Marquee SHALL rest at its start, Carousel SHALL stop autoplay and neither SHALL schedule motion frames. Manual navigation SHALL work at every level. `Disabled` or `Active` SHALL control automatic activity. Ancestor `Disabled` blocks input only. Applications SHALL bind the same flag to the activity option to stop independent animation and timers too.

#### Scenario: Shared disabling signal
- **GIVEN** an application uses a signal to disable a container around Carousel or Marquee
- **WHEN** it binds that same signal to the component Disabled option (or its inverse to Active)
- **THEN** automatic activity stops and no further motion or autoplay work is scheduled
- **AND** the guide explains why ancestor Disabled alone does not provide that guarantee

#### Scenario: Marquee at Off
- **GIVEN** a window at Off and a Marquee
- **WHEN** 2 s pass
- **THEN** its content stays at offset 0, and no binding runs and no frame is painted after the first
