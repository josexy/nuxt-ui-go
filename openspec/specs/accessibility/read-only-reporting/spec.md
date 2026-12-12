# accessibility/read-only-reporting Specification

## Purpose
Defines how assistive technology identifies read-only ratings, selected dates and the values and disabled state of native time controls.

## Requirements

### Requirement: Native calendar names and states remain available
Native calendar dates SHALL retain localized date names, chosen state and keyboard focus information. Calendar role structure SHALL follow the native control rather than the removed custom grids. Removed month/year picker views SHALL NOT be advertised.

#### Scenario: Chosen date in a native calendar
- **WHEN** a user chooses a date and moves through the native calendar
- **THEN** assistive technology can identify the date, its chosen state and the active date

### Requirement: Rating retains read-only reporting
InputRating SHALL report read-only exactly when ReadOnly is enabled. Its value SHALL NOT be settable or steppable through assistive technology while read-only.

#### Scenario: Read-only InputRating
- **WHEN** assistive technology inspects an InputRating with value 3 and ReadOnly enabled
- **THEN** it reports a read-only slider with value 3

### Requirement: Native time segments report editable and disabled states
InputTime's native segments SHALL retain unit names, stepper values and disabled state. The public wrapper SHALL NOT advertise ReadOnly or date-segment editing. A FormField caption SHALL name the compound time control and its units.

#### Scenario: Editable InputTime segment
- **WHEN** assistive technology inspects an enabled InputTime hour segment
- **THEN** it reports a named editable stepper with the current hour

#### Scenario: Disabled InputTime segment
- **WHEN** the application disables an InputTime
- **THEN** its segments report disabled and reject user editing
