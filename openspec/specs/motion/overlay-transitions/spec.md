# motion/overlay-transitions Specification

## Purpose
Defines how dialogs, sheets, popups and toasts appear and disappear, as Nuxt UI v4's enter and exit animations, and what input, focus and callbacks do while an overlay is leaving.

## Requirements

### Requirement: Dialogs and sheets enter and exit at Full
At Full, these SHALL animate as they open and close, each over 200 ms:
- **Modal**: enters with the panel from 95% scale and transparent while the backdrop fades in, and exits by fading panel and backdrop together;
- **Slideover and Drawer**: slide in from their side and back out while the backdrop fades.

#### Scenario: Modal exit
- **GIVEN** an open Modal at Full
- **WHEN** its close button is activated
- **THEN** the panel and backdrop fade out over 200 ms, and the page behind is fully visible afterwards

#### Scenario: Slideover exit
- **GIVEN** an open left Slideover at Full
- **WHEN** the user clicks its backdrop
- **THEN** the panel slides toward the left edge while the backdrop fades, and both are gone by 200 ms

### Requirement: Popups and toasts enter and exit at Full
At Full, these SHALL animate as they open and close:
- Popover, Tooltip, DropdownMenu, ContextMenu and the Select, SelectMenu and InputMenu popups: from 95% scale and transparent, around the side nearest the anchor, over 100 ms each way;
- a Toast: 8 DIPs from its screen edge while fading, over 200 ms each way.

#### Scenario: Popover exit
- **GIVEN** an open Popover at Full
- **WHEN** the user presses Escape
- **THEN** 50 ms later the panel is still painted, partly transparent and smaller than at rest, and by 100 ms nothing of it is painted

#### Scenario: Submenu exit with its parent
- **GIVEN** a DropdownMenu with an open submenu, at Full
- **WHEN** the user chooses an item in the submenu
- **THEN** both menus leave with their exit, and neither stays painted after 100 ms

### Requirement: Overlays fade without moving at Reduced
At Reduced, every overlay's entrance and exit SHALL keep its fade and duration and SHALL NOT scale, slide or move. This SHALL hold whether the reduction comes from the desktop preference or from the theme's `Motion.Reduce`.

#### Scenario: Slideover at Reduced
- **GIVEN** a theme with `Motion.Reduce = true` on a desktop that does not ask for reduced motion
- **WHEN** a right Slideover opens
- **THEN** the panel is at its final position in every frame while its opacity rises over 200 ms

#### Scenario: Toast at Reduced
- **GIVEN** a Tester with `ReduceMotion: true`
- **WHEN** a toast is added
- **THEN** it fades in at its final place, without sliding

### Requirement: Overlays appear and disappear at once at Off
At Off, and for Modal, Slideover and Drawer with `Transition: nui.Set(false)`, overlays SHALL be fully shown in the first frame they appear and fully gone in the first frame after they close.

#### Scenario: Tooltip at Off
- **GIVEN** a window at Off and a Tooltip shown over a button
- **WHEN** the pointer leaves the button
- **THEN** the next painted frame shows no tooltip

### Requirement: A leaving overlay is inert
While an overlay plays its exit, it SHALL take no pointer input, no focus and no keyboard input, and it SHALL NOT be exposed to assistive technology. Content behind a non-modal leaving popup SHALL receive the pointer at once. The window behind a leaving Modal, Slideover or Drawer SHALL accept input from the first frame of the exit.

#### Scenario: Click through a leaving popover
- **GIVEN** an open Popover at Full over a button behind it
- **WHEN** the user presses outside to close it and, 30 ms later, clicks the button under where the panel was
- **THEN** the button behind receives the click

#### Scenario: Leaving modal not announced
- **GIVEN** an open Modal and a screen-reader Tester
- **WHEN** the Modal closes
- **THEN** during its exit, `AccessAll()` contains no dialog role and no element of the Modal's content

### Requirement: Focus and callbacks do not wait for the exit
When an overlay closes, focus SHALL return to its trigger or configured return target in the same frame. `OnClose`, `OnChange` and selection callbacks SHALL run once, at the same time they ran before this change, not after the exit ends.

#### Scenario: Menu choice
- **GIVEN** an open DropdownMenu at Full, opened from a button
- **WHEN** the user chooses an item with Enter
- **THEN** the item's `OnSelect` runs once in that frame, and the button has focus in that frame, while the menu is still leaving

### Requirement: Reopening during an exit
An overlay opened again while its exit is still playing SHALL become interactive at once. It SHALL continue toward its open appearance from where the exit left it, and SHALL NOT show two copies.

#### Scenario: Toggle a popover twice quickly
- **GIVEN** an open Popover at Full
- **WHEN** it is closed and, 40 ms later, opened again
- **THEN** exactly one panel is painted from then on, it takes input, and it reaches full opacity no later than 100 ms after reopening
