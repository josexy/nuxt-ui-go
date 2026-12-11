# Spec Delta

## REMOVED Requirements

### Requirement: Toast countdown at each level
**Reason**: The approved pure native Toast scope removes countdown progress. Native remaining time is not exposed, and the library will not mirror native queue/timer state.
**Migration**: Remove Toast Progress and ProgressOptions. Native expiry and pause behavior remain supported at every motion level; ordinary Progress remains available for application-owned progress values.

## MODIFIED Requirements

### Requirement: Travelling content stops unless Full
Marquee travel and Carousel autoplay SHALL run only at Full. At Reduced and Off, a Marquee SHALL rest at its start and a Carousel SHALL not advance on its own. Neither SHALL schedule frames for motion. Manual Carousel navigation SHALL keep working at every level. Explicit Disabled or Active inputs SHALL control automatic activity. Ancestor Disabled SHALL retain native input blocking, but SHALL NOT imply pausing independent animation values or timers; applications SHALL share their flag with the activity input when they need both behaviors.

#### Scenario: Shared disabling signal
- **GIVEN** an application uses a signal to disable a container around Carousel or Marquee
- **WHEN** it binds that same signal to the component Disabled option (or its inverse to Active)
- **THEN** automatic activity stops and no further motion or autoplay work is scheduled
- **AND** the guide explains why ancestor Disabled alone does not provide that guarantee

#### Scenario: Marquee at Off
- **GIVEN** a window at Off and a Marquee
- **WHEN** 2 s pass
- **THEN** its content stays at offset 0, and no binding runs and no frame is painted after the first
