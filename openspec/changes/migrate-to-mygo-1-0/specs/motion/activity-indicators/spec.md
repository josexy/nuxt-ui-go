# Spec Delta

## MODIFIED Requirements

### Requirement: Travelling content stops unless Full
Marquee travel and Carousel autoplay SHALL run only at Full. At Reduced and Off, a Marquee SHALL rest at its start and a Carousel SHALL not advance on its own. Neither SHALL schedule frames for motion. Manual Carousel navigation SHALL keep working at every level.

#### Scenario: Marquee at Off
- **GIVEN** a window at Off and a Marquee
- **WHEN** 2 s pass
- **THEN** its content stays at offset 0, and no binding runs and no frame is painted after the first
