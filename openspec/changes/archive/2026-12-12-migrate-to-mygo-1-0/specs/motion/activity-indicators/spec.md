# Spec Delta

## REMOVED Requirements

### Requirement: Toast countdown at each level
**Reason**: The approved pure native Toast scope removes countdown progress. Native remaining time is not exposed, and the library will not mirror native queue/timer state.
**Migration**: Remove Toast Progress and ProgressOptions. Native expiry and pause behavior remain supported at every motion level; ordinary Progress remains available for application-owned progress values.

## MODIFIED Requirements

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
