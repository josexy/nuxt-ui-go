# Spec Delta

## MODIFIED Requirements

### Requirement: Sorting, selection and cursor changes keep their callback counts
Clicking a sortable header SHALL call OnSortChange once and OnChange once. Changing the row selection or moving the native cursor SHALL call OnChange once. Changes of the Table's options or theme, and the app's writes to the rows, selection, sort order or column layout, SHALL call none of the callbacks.

#### Scenario: Sort by a header
- **GIVEN** a Table with OnSortChange and OnChange callbacks
- **WHEN** the user clicks the sortable "Size" header
- **THEN** OnSortChange is called once with the new order, OnChange is called once, and later option and theme changes call neither again

#### Scenario: Move the cursor without changing the selection
- **GIVEN** a Table with an OnChange callback and row "a" selected
- **WHEN** the user presses Ctrl+Down
- **THEN** OnChange is called once and the selected set is unchanged

#### Scenario: App writes are silent
- **GIVEN** a Table with OnSortChange and OnChange callbacks
- **WHEN** the app replaces the rows, selects row "c", and sets the sort order and the column layout from a handler
- **THEN** neither callback is called, and the Table shows the new rows, selection, order and layout
