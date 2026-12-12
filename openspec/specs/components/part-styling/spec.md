# components/part-styling Specification

## Purpose

Defines how apps restyle the named parts of NuxtUI Go components with MyGo style attributes, on one instance or for every instance shown with a theme, and how those overrides combine with nui's own looks for each interactive state.

## Requirements

### Requirement: Parts are restyled with style attributes per slot
Every component with named parts SHALL accept a `Slots` map from a part's slot to a MyGo style attribute, in its Options. The attribute SHALL be applied to that part, over nui's look for the part. Slots a component does not have SHALL be ignored.

#### Scenario: Instance background
- **GIVEN** a Button whose `Slots[nui.Root]` sets the background to the Info colour and the radius to 0
- **WHEN** it is shown
- **THEN** the button is drawn with an Info background and square corners, and keeps its label, size and role

#### Scenario: Unknown slot
- **GIVEN** a Badge whose Slots set a style for the Thumb slot, which Badge does not have
- **WHEN** it is shown
- **THEN** the Badge is drawn as without that entry

### Requirement: An override holds in every interactive state
A property a slot sets to a constant SHALL win over nui's value for that property while the part is at rest, hovered, pressed, focused, checked, disabled or invalid. A slot that sets a value for a particular state, for example on hover, SHALL use it in that state. Properties a slot does not set SHALL keep nui's look for each state.

#### Scenario: Override survives hover
- **GIVEN** a solid Button whose `Slots[nui.Root]` sets the background to Warning
- **WHEN** the pointer hovers it and then presses it
- **THEN** its background stays Warning in both states

#### Scenario: State-specific override
- **GIVEN** a Button whose root slot sets the background to Warning, and to Error on hover
- **WHEN** the pointer hovers it
- **THEN** its background becomes Error, and becomes Warning again when the pointer leaves

#### Scenario: Untouched properties keep their states
- **GIVEN** a solid Button whose root slot sets only the radius
- **WHEN** it is hovered
- **THEN** its background changes to nui's hover colour, as without the override

### Requirement: Changing overrides apply at rest
A slot whose value changes, through a function, signal, memo, `s.When` or `s.Dynamic` (including `Theme.Style`), or that holds states of its own, SHALL apply at rest and in the states it sets itself. In nui's own states, nui's look SHALL show for the properties those states change, because MyGo applies only constant attributes inside a state.

#### Scenario: Changing override at rest
- **GIVEN** a solid Button whose root slot sets the background from the theme's tokens with `Theme.Style`
- **WHEN** it is shown, and then hovered
- **THEN** at rest its background is the token's colour, and on hover it is nui's hover colour

### Requirement: Theme-wide part overrides
A theme derived with `WithComponent` SHALL be able to give slot styles to every component of a kind. The instance's Slots SHALL be applied over the theme's, property by property, and both over nui's look.

#### Scenario: Theme and instance together
- **GIVEN** a theme whose Button component sets `Slots[nui.Root]` to radius 0 and a Warning background
- **WHEN** it shows one Button without Slots and one whose root slot sets an Error background
- **THEN** both buttons have square corners, the first has a Warning background and the second an Error background

### Requirement: Overrides follow theme and option changes
Slot styles SHALL be able to read the theme's current tokens and the app's signals. A part SHALL update when they change, without making new elements. Changing the Slots given through an options function SHALL restyle the parts in place.

#### Scenario: Token-based override in dark mode
- **GIVEN** a Card whose header slot uses the theme's elevated background token
- **WHEN** the appearance changes to dark
- **THEN** the header shows the dark theme's elevated background and is not made anew

### Requirement: Overrides cannot remove behavior
A slot style SHALL change only how a part looks and is laid out. It SHALL NOT remove a part's role, accessible name, focusability, keyboard handling or inherited disabled state.

#### Scenario: Hidden-looking control stays operable
- **GIVEN** a Checkbox whose Indicator slot sets opacity 0
- **WHEN** the user focuses it and presses Space
- **THEN** the Checkbox is reported as a check box with its label, and it toggles

### Requirement: Overrides do not disturb transitions
A slot that sets a colour SHALL still change colour with the component's colour transition when the colour comes from state, unless motion is Off. A slot that sets its own transition SHALL use it in place of nui's for the properties it names.

#### Scenario: Override with motion
- **GIVEN** a Button at Full whose root slot sets the background to Warning, and to Error on hover
- **WHEN** the pointer enters it
- **THEN** 75 ms later its background lies strictly between Warning and Error, and by 150 ms (the default `Motion.Transition`) it equals Error
