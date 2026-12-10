# table-change-reporting Specification

## Purpose
Defines which user actions on a Table produce its change, sort and activation callbacks, and how often, so apps can persist column layouts and act on rows without duplicate or missing notifications.

## Requirements

### Requirement: Column layout gestures report one change each
When the user finishes moving a column to a new position, finishes resizing a column to a new width, or double-clicks a column edge so that the column's width changes, the Table SHALL call OnChange exactly once for that gesture, and the new layout SHALL be readable from the Table state's column layout. A gesture that ends with the same order and widths SHALL NOT call OnChange. These gestures SHALL NOT call OnSortChange.

#### Scenario: Resize a column
- **GIVEN** a Table with an OnChange callback and a resizable "Name" column 160 DIP wide
- **WHEN** the user drags the column's edge to 220 DIP and releases
- **THEN** OnChange is called exactly once, after the release, and the state's layout gives "Name" a width of 220

#### Scenario: Reorder columns
- **GIVEN** a Table with columns "Name", "Size", "Modified"
- **WHEN** the user drags the "Modified" header before "Name" and releases
- **THEN** OnChange is called exactly once, and the state's layout order is "Modified", "Name", "Size"

#### Scenario: Drag that ends where it started
- **GIVEN** a Table with an OnChange callback
- **WHEN** the user drags a header and releases it at its original position
- **THEN** OnChange is not called, and a header click still sorts when the column is sortable

#### Scenario: Fit a column to its cells
- **GIVEN** a "Name" column wider than its widest cell
- **WHEN** the user double-clicks the column's edge
- **THEN** OnChange is called exactly once, and the width changes to fit the cells

#### Scenario: Fixed column
- **GIVEN** a column marked Fixed
- **WHEN** the user tries to resize or move it
- **THEN** its width and position do not change, and OnChange is not called

### Requirement: Sorting, selection and cursor changes keep their callback counts
Clicking a sortable header SHALL call OnSortChange once and OnChange once. Changing the row selection or moving the native cursor SHALL call OnChange once. Rebuilding the view, or assigning rows, selection or layout from the application, SHALL call none of the callbacks.

#### Scenario: Sort by a header
- **GIVEN** a Table with OnSortChange and OnChange callbacks
- **WHEN** the user clicks the sortable "Size" header
- **THEN** OnSortChange is called once with the new order, OnChange is called once, and rebuilding afterwards calls neither again

#### Scenario: Move the cursor without changing the selection
- **GIVEN** a Table with an OnChange callback and row "a" selected
- **WHEN** the user presses Ctrl+Down
- **THEN** OnChange is called once and the selected set is unchanged

### Requirement: The active row follows its record
When OnActivate is set and the user has chosen a row, re-sorting the table or replacing its rows SHALL keep the record chosen. Pressing Enter SHALL then activate that record's ID. If the chosen record is no longer among the rows, no row SHALL be active, and Enter SHALL NOT call OnActivate until the user chooses another row.

#### Scenario: Sort after choosing a row
- **GIVEN** a Table with OnActivate, rows "a", "b", "c" in input order, and row "b" chosen
- **WHEN** the user sorts so that the order becomes "c", "b", "a", then presses Enter
- **THEN** OnActivate is called once with "b"

#### Scenario: Chosen record removed
- **GIVEN** a Table with OnActivate and row "b" chosen
- **WHEN** the app replaces the rows with "a" and "c", and the user presses Enter
- **THEN** OnActivate is not called

#### Scenario: Double-click activation
- **GIVEN** a Table with OnActivate
- **WHEN** the user double-clicks row "a"
- **THEN** OnActivate is called exactly once with "a"
