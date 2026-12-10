# motion/activity-indicators Specification

## Purpose
Defines how indicators of ongoing activity behave at each motion level, as Nuxt UI v4's `animate-spin`, `animate-pulse` and indeterminate presets do: loading spinners, Skeleton, indeterminate Progress, the Table loading bar, Marquee, Carousel autoplay and the Toast countdown.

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
Marquee travel and Carousel autoplay SHALL run only at Full. At Reduced and Off, a Marquee SHALL rest at its start and a Carousel SHALL not advance on its own. Neither SHALL schedule frames for motion. Manual Carousel navigation SHALL keep working at every level.

#### Scenario: Marquee at Off
- **GIVEN** a window at Off and a Marquee
- **WHEN** 2 s pass
- **THEN** its content stays at offset 0 and the view is built at most twice

### Requirement: Toast countdown at each level
At Full, a toast's countdown bar SHALL empty smoothly. At Reduced and Off, it SHALL update in steps at least 250 ms apart. At every level the toast SHALL close when its time runs out.

#### Scenario: Countdown at Off
- **GIVEN** a window at Off and a toast with a 1 s duration
- **WHEN** 1.1 s pass
- **THEN** the bar was painted at no more than 5 distinct lengths, and the toast has closed
