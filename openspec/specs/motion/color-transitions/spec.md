# motion/color-transitions Specification

## Purpose
Defines which interactive surfaces fade their colours between states, as Nuxt UI v4's `transition-colors`, and how long they take. Hover, focus, highlight and selection changes then look the same across components.

## Requirements

### Requirement: Buttons and fields fade their colours
At Full and Reduced, when hover, press, focus or invalid state changes, these SHALL fade background colour, border colour and shadows over the theme's `Motion.Transition` (150 ms by default):
- Button;
- Input, Textarea, InputNumber and InputTags;
- the Select, SelectMenu and InputMenu triggers;
- PinInput cells.

#### Scenario: Input border fades on focus
- **GIVEN** an unfocused Input at Full
- **WHEN** it receives keyboard focus
- **THEN** 75 ms later its border colour lies strictly between the idle and focused colours, and by 150 ms it equals the focused colour

#### Scenario: Colours still fade at Reduced
- **GIVEN** a Tester with `ReduceMotion: true`
- **WHEN** the pointer moves onto a Button
- **THEN** its background reaches the hover colour over `Motion.Transition`, not in one frame

### Requirement: Highlighted and selected items fade their colours
At Full and Reduced, when an item's hover, highlight or selection changes, its background and border colours SHALL fade over `Motion.Transition`. This covers items in DropdownMenu, ContextMenu, Listbox, SelectMenu, InputMenu and CommandPalette, NavigationMenu pill links, Tree items, Calendar cells, and card-variant Checkbox, CheckboxGroup and RadioGroup items.

#### Scenario: Menu highlight follows the keyboard
- **GIVEN** an open DropdownMenu at Full with the first item highlighted
- **WHEN** the user presses Down
- **THEN** the second item's background fades in while the first item's fades out, over the same duration

#### Scenario: Card checkbox selection
- **GIVEN** a card-variant Checkbox at Full
- **WHEN** it is checked
- **THEN** its border and background reach the checked colours over `Motion.Transition`

### Requirement: Other interactive surfaces fade their colours
At Full and Reduced, a clickable Banner, FileUpload's drop area, Carousel dots and the Sidebar resize rail SHALL fade their background and border colours over `Motion.Transition` when their hover, drag-over or current state changes. The Switch track fades with its thumb (see motion/state-transitions).

#### Scenario: Carousel dot becomes current
- **GIVEN** a Carousel with Dots at Full, showing slide 1
- **WHEN** the user activates the dot for slide 2
- **THEN** the second dot's colour is between the idle and current colours partway through `Motion.Transition`, and the first dot fades back

### Requirement: Colour transitions follow the theme duration
The colour transition duration SHALL be the theme's `Motion.Transition`. A zero or negative `Motion.Transition` SHALL make colour changes immediate without changing any other animation.

#### Scenario: Custom duration
- **GIVEN** a theme with `Motion.Transition = 300 * time.Millisecond`
- **WHEN** the pointer moves onto a SelectMenu trigger
- **THEN** its border colour is still between the two states at 200 ms and arrives at 300 ms

#### Scenario: Zero duration
- **GIVEN** a theme with `Motion.Transition = 0`
- **WHEN** the pointer moves onto a Button
- **THEN** the hover colour shows in the next frame, while a Popover opened in the same window still scales in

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

### Requirement: Colour transitions keep identity and input
Adding colour transitions SHALL NOT change any component's layout, focus order, hit testing, accessible names or callback counts.

#### Scenario: Rapid keyboard navigation in a long list
- **GIVEN** a SelectMenu with 500 items at Full
- **WHEN** the user holds Down for 30 repeats
- **THEN** the highlighted item, scroll position and `OnHighlight` calls match those at Off, and only the rows that changed colour transition
