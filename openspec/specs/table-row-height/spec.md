# table-row-height Specification

## Purpose
Defines how the `RowHeight` option controls automatic or fixed body row sizing while preserving header height, selection and callbacks.

## Requirements

### Requirement: A fixed row height sizes every body row
When the Table's `RowHeight` option is above 0, every body row of the Table SHALL be exactly that many DIPs high, whatever its cells hold. The content of each cell SHALL be centered vertically within the row. When it is 0, rows SHALL be at least the theme's default row height and as tall as their tallest cell. A change of RowHeight SHALL resize the rows in place, keeping the rows in view, focus and selection.

#### Scenario: Denser rows
- **GIVEN** a Table of 50 rows, 300 DIPs high, with `RowHeight` set to 24
- **WHEN** the Table is shown
- **THEN** each body row is 24 DIPs high, consecutive rows are 24 DIPs apart, and more rows are in view than with RowHeight 0

#### Scenario: Taller rows
- **GIVEN** the same Table with RowHeight set to 48
- **WHEN** it is shown
- **THEN** each body row is 48 DIPs high and fewer rows are in view than with RowHeight 0

#### Scenario: Default height
- **GIVEN** the same Table with RowHeight 0
- **WHEN** it is shown
- **THEN** rows keep the default height they had before this change

#### Scenario: Density changed while running
- **GIVEN** a Table whose options function returns RowHeight 0, with row "b" selected
- **WHEN** it starts returning RowHeight 24
- **THEN** every body row becomes 24 DIPs high and row "b" stays selected

### Requirement: The header keeps its height
Setting the Table's `RowHeight` SHALL NOT change the height of the Table's header row or its divider.

#### Scenario: Header with a fixed row height
- **GIVEN** a Table with RowHeight set to 24
- **WHEN** it is shown
- **THEN** the header is as high as with RowHeight 0, and the first body row starts directly below it

### Requirement: Row height keeps Table's bindings and callbacks
Setting RowHeight SHALL NOT change which rows are chosen, sorting, column layout, or the number of times Table's callbacks run.

#### Scenario: Sorting with a fixed row height
- **GIVEN** a Table with RowHeight set to 24 and an OnChange callback
- **WHEN** the user clicks a sortable header
- **THEN** the rows sort, every row stays 24 DIPs high, and OnChange is called exactly once
