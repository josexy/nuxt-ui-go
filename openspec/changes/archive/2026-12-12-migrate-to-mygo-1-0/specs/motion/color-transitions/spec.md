# Spec Delta

## MODIFIED Requirements

### Requirement: Colour transitions are off at Off
At Off, every surface listed above SHALL show its new colours in the first frame painted after the state change.

#### Scenario: Hover at Off
- **GIVEN** a window at Off
- **WHEN** the pointer moves onto a Calendar day cell
- **THEN** the next painted frame shows the hover background, and no further frames are requested

### Requirement: Text-only colour changes stay immediate
A hover or focus change that changes only text or icon colour SHALL show at once at every level. This covers a Link, a Breadcrumb link, a hovered Tabs trigger label, NavigationMenu link-variant labels and User name or description text. This is a documented deviation from Nuxt UI. Tabs labels changing with the active tab follow motion/state-transitions instead.

#### Scenario: Link hover
- **GIVEN** a window at Full
- **WHEN** the pointer moves onto a Link
- **THEN** its text colour changes in the next frame, and no further frames are requested for that change
