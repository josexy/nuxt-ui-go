# table-change-reporting Specification

## Purpose
Defines which user actions on a Table produce its change, sort and activation callbacks, and how often, so apps can persist column layouts and act on rows without duplicate or missing notifications.

## Requirements

### Requirement: Column layout gestures report one change each
A completed native column move, resize or fit gesture that changes layout SHALL call OnChange once, with the resulting order and widths readable through the column-layout binding. A gesture ending at the original layout SHALL emit no change. Column gestures SHALL not emit OnSortChange. Fixed columns SHALL retain their supported native movement/resize constraints.

#### Scenario: Resize a column
- **GIVEN** a resizable Name column 160 DIP wide
- **WHEN** the user drags its edge to 220 DIP and releases
- **THEN** OnChange runs once after release and the bound layout reports width 220

#### Scenario: Reorder columns
- **GIVEN** columns Name, Size and Modified
- **WHEN** the user moves Modified before Name and releases
- **THEN** OnChange runs once and the bound order is Modified, Name, Size

#### Scenario: Drag that ends where it started
- **GIVEN** a Table with OnChange
- **WHEN** a header drag ends at its original position
- **THEN** no layout-change callback runs and an ordinary sortable header click still sorts

#### Scenario: Fit a column to its cells
- **GIVEN** a Name column wider than its widest cell
- **WHEN** the user double-clicks its edge
- **THEN** its width fits the cells and OnChange reports the effective change once

#### Scenario: Fixed column
- **GIVEN** a column marked Fixed
- **WHEN** the user attempts to move or resize it
- **THEN** its position and width remain unchanged and OnChange is not called

### Requirement: Sorting, selection and cursor changes keep their callback counts
Clicking a sortable header SHALL call OnSortChange once and OnChange once. Changing row selection or moving the native cursor SHALL call OnChange once. Changes to options or theme, and application writes to rows, selection, sort or column layout, SHALL call none of these callbacks.

#### Scenario: Sort by a header
- **GIVEN** a Table with OnSortChange and OnChange
- **WHEN** a user clicks the sortable Size header
- **THEN** both callbacks run once with the effective sort change and unrelated updates call neither again

#### Scenario: Move the cursor without changing the selection
- **GIVEN** a Table with row a selected and OnChange
- **WHEN** the user presses Ctrl+Down
- **THEN** OnChange runs once and the selected set is unchanged

#### Scenario: App writes are silent
- **GIVEN** a Table with OnSortChange and OnChange
- **WHEN** the application replaces rows, selects row c, and writes sort and column layout
- **THEN** neither callback runs and the Table shows the new bound values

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
