# motion/overlay-transitions Specification

## Purpose
Defines how dialogs, sheets, popups and toasts appear and disappear, as Nuxt UI v4's enter and exit animations, and what input, focus and callbacks do while an overlay is leaving.

## Requirements

### Requirement: Dialogs and sheets enter and exit at Full
Modal, Slideover and Drawer SHALL provide basic supported enter/exit transitions at Full. The final panel placement, backdrop and closed state SHALL be correct. Native fade or slide behavior SHALL be acceptable without matching legacy scale factors, trajectories or fixed durations. Transitions SHALL settle without continued animation work.

#### Scenario: Modal exit
- **GIVEN** an open Modal at Full
- **WHEN** its close button is activated
- **THEN** its native exit settles, no panel or backdrop remains, and the page is usable again

#### Scenario: Slideover exit
- **GIVEN** an open left Slideover at Full
- **WHEN** the user dismisses it through its backdrop
- **THEN** its supported native exit finishes with the panel and backdrop gone, without requiring a legacy intermediate position or deadline

### Requirement: Popups and toasts enter and exit at Full
Popover, Tooltip, menus, choice popups and Toast SHALL use basic supported native transitions at Full. Their content SHALL arrive at the documented placement and disappear after close. The contract SHALL not require a particular scale origin, displacement or duration, nor identical frames across platforms.

#### Scenario: Popover exit
- **GIVEN** an open Popover at Full
- **WHEN** the user presses Escape outside IME composition
- **THEN** the popup closes and its native exit settles with no departing content left painted

#### Scenario: Submenu exit with its parent
- **GIVEN** a DropdownMenu with an open submenu
- **WHEN** the user chooses an item that closes both
- **THEN** both become inactive and their exits settle without an orphaned submenu

### Requirement: Overlays fade without moving at Reduced
At Reduced, overlays SHALL omit spatial entrance and exit movement. A supported opacity fade SHALL be permitted. Where native behavior cannot provide a nonspatial transition, immediate appearance or disappearance SHALL also be permitted. This applies whether reduction comes from the theme or the window's effective motion preference.

#### Scenario: Slideover at Reduced
- **GIVEN** a theme requesting reduced motion
- **WHEN** a Slideover opens
- **THEN** its panel stays at its final placement in every painted frame, fading or appearing immediately

#### Scenario: Toast at Reduced
- **GIVEN** a window with an effective reduced-motion preference
- **WHEN** a toast is added
- **THEN** it appears at its final placement without sliding

### Requirement: Overlays appear and disappear at once at Off
An overlay opened or closed while motion is Off SHALL have no component enter/exit animation. The same SHALL hold for supported per-component transition disabling. An already-running transition when motion changes SHALL settle under animation-control without restarting motion or losing live editor state merely because the preference changed.

#### Scenario: Tooltip at Off
- **GIVEN** a Tooltip shown at Off
- **WHEN** the pointer leaves its trigger
- **THEN** the first committed closed frame contains no tooltip and no new exit animation

### Requirement: A leaving overlay is inert
Departing visuals SHALL accept no pointer or keyboard input, receive no focus and expose no accessible content. Background interaction SHALL follow native popup/dialog dismissal boundaries; closing SHALL not leave a stuck modal barrier. Exact click-through ordering within the host event or intermediate exit frame SHALL not be a compatibility guarantee.

#### Scenario: Click through a leaving popover
- **GIVEN** a Popover over a button
- **WHEN** it closes and the user activates the button after native dismissal has committed
- **THEN** the button receives the action once and any departing popup visual cannot intercept it

#### Scenario: Leaving modal not announced
- **GIVEN** an open Modal
- **WHEN** its native close commits
- **THEN** neither a dialog role nor accessible modal content remains in the departing visual

### Requirement: Focus and callbacks do not wait for the exit
Close and selection callbacks SHALL run once for their user action, without waiting for decorative exit completion. Native dismissal SHALL restore a valid trigger or configured return target; a departing visual SHALL not own focus. Exact ordering within a host input frame SHALL not be promised. Programmatic state assignments SHALL remain silent user notifications.

#### Scenario: Menu choice
- **GIVEN** a DropdownMenu opened from an enabled button
- **WHEN** the user chooses an item with Enter
- **THEN** its action runs once, native dismissal returns focus to the valid button, and a remaining exit visual cannot receive input

### Requirement: Reopening during an exit
Reopening an overlay SHALL create at most one interactive panel and use the current application-owned values. Content from the previous opening SHALL be allowed to unmount at close; its local draft, scroll offset and animation position SHALL not be guaranteed across reopening. Inert outgoing visuals SHALL not invoke callbacks or steal focus from the new opening.

#### Scenario: Toggle a popover twice quickly
- **GIVEN** a Popover whose exit has not yet settled
- **WHEN** the application opens it again
- **THEN** one current interactive panel accepts input with current bound data
- **AND** its local content may start fresh instead of continuing the previous exit pose
