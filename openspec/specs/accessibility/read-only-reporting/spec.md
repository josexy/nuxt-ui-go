# accessibility/read-only-reporting Specification

## Purpose
Ensures components that offer a read-only mode tell assistive technology that their value cannot be changed, so screen readers neither offer nor attempt to set or step it.

## Requirements

### Requirement: Calendar grids are interactive grids
The day grid of Calendar (single, multiple and range selection) and its month and year grids SHALL be exposed to assistive technology as grids rather than static tables. Their cells SHALL be grid cells that keep their current names, selected state and disabled state, and the column headers SHALL keep their weekday names.

#### Scenario: Day grid role
- **WHEN** assistive technology inspects a Calendar showing a month
- **THEN** it reports a grid named by the Calendar's label, rows of grid cells named by date, and weekday column headers

#### Scenario: Selected day
- **GIVEN** a Calendar whose value is 2026-11-13
- **WHEN** assistive technology inspects the 13 November cell
- **THEN** the cell is reported as selected

### Requirement: Read-only Calendar reports read-only
When a Calendar is read-only, assistive technology SHALL report its grid and the grid's cells as read-only. Keyboard navigation between dates SHALL keep working, and the value SHALL NOT change.

#### Scenario: Read-only Calendar
- **GIVEN** a Calendar with ReadOnly set
- **WHEN** assistive technology inspects the grid and a day cell
- **THEN** both are reported as read-only, and arrow keys still move the focused date without changing the value

#### Scenario: Editable Calendar
- **GIVEN** a Calendar without ReadOnly
- **WHEN** assistive technology inspects the grid
- **THEN** the grid is not reported as read-only

### Requirement: Read-only rating and date-time segments report read-only
InputRating and the editable segments of InputDate and InputTime SHALL report read-only to assistive technology exactly when the component is read-only. Their value SHALL NOT be settable or steppable through assistive technology while they are read-only.

#### Scenario: Read-only InputRating
- **GIVEN** an InputRating with value 3 and ReadOnly set
- **WHEN** assistive technology inspects the rating
- **THEN** it reports a slider with value 3 that is read-only

#### Scenario: Read-only InputDate segment
- **GIVEN** an InputDate with ReadOnly set
- **WHEN** assistive technology inspects its month segment
- **THEN** the segment is reported as read-only

#### Scenario: Editable InputTime segment
- **GIVEN** an InputTime without ReadOnly
- **WHEN** assistive technology inspects its hour segment
- **THEN** the segment is not reported as read-only
