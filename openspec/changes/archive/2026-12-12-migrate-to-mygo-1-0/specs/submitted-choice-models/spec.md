# Spec Delta

## MODIFIED Requirements

### Requirement: Choice data is submitted explicitly
Choice controls SHALL accept items as a fixed slice or reactive value with stable keys. Publication of a changed item snapshot SHALL replace legacy submission containers and validate identity before use. Callers SHALL not mutate a previously published snapshot without publishing a replacement. Unrelated theme/option changes SHALL not rescan data. Nil or empty items SHALL clear options without resetting unrelated editor state.

#### Scenario: Unchanged data in a large list
- **WHEN** an application publishes 100,000 options once and changes unrelated state while the same viewport is mounted
- **THEN** the component does not revalidate all identities, recreate the mapping or copy the records
- **AND** row construction remains bounded by the visible viewport and overscan

#### Scenario: Invalid replacement is rejected atomically
- **WHEN** replacement data contains duplicate identities, non-reflexive typed keys or an empty ID where nonempty strings are required
- **THEN** the programming error is reported before invalid data replaces the validated collection
- **AND** rejection does not publish partial selection or focus reconciliation

#### Scenario: Data changes are intentional
- **WHEN** a caller changes a label, disabled flag, callback or per-item style
- **THEN** it publishes a replacement item snapshot through the component's reactive input
- **AND** surviving keys retain their identity and the new data drives matching and rendering

### Requirement: Multi-selection changes have an explicit revision
Multi-select controls SHALL use persistent reactive selection with explicit mutation and snapshot reads. Unrelated updates SHALL not enumerate all selected keys. Application assignments SHALL be silent; effective user changes SHALL notify once. Reading an owned list of selected keys SHALL remain an explicit operation with documented data-dependent cost. Selection order SHALL be preserved where the component documents ordered values.

#### Scenario: All options selected while a popup is closed
- **WHEN** 100,000 keys stay selected in a closed SelectMenu or SelectMultiple during unrelated updates
- **THEN** the component does not repeatedly compare, join, clone or enumerate those keys
- **AND** its selected-label presentation remains current

#### Scenario: Repeated and external selection edits
- **WHEN** an application supplies duplicate selected values or reapplies the same effective selection
- **THEN** duplicates normalize, preserving first occurrence for ordered values, and unchanged effective selection causes no user-change event
- **AND** adding, removing or replacing selection from the application emits no user-change callback

#### Scenario: Temporarily missing values
- **WHEN** asynchronous results temporarily omit a selected value
- **THEN** selection and the last known display label remain until explicitly changed
- **AND** offscreen or filtered-out items are not silently deselected

### Requirement: InputMenu selected tags have a bounded viewport
Multi-select InputMenu SHALL render selected tags in a bounded scrollable viewport with stable identities and persistent state. Its default maximum height SHALL be 96 text-scaled DIP, shrinking for fewer tags. The query editor SHALL stay outside that scrolling content. With unchanged selection, construction SHALL remain bounded by visible tags and overscan without copying all selected values on unrelated reactive updates.

#### Scenario: Many selected tags
- **WHEN** 100,000 selected values remain unchanged while other state updates
- **THEN** tag construction is bounded by the selected-tag viewport and overscan
- **AND** scrolling reveals current full labels and removal actions without changing selection or the query draft

#### Scenario: Keyboard access and removal
- **WHEN** keyboard navigation targets an offscreen tag or removes the focused tag
- **THEN** the target is revealed before focus is fulfilled, and removal restores focus to a surviving tag or the editor
- **AND** clear, empty-query Backspace, read-only and inherited disabled behavior keep their notification rules

### Requirement: Complexity guarantees distinguish user work from steady builds
Documentation SHALL distinguish source count, selected count and visible row count. An unchanged reactive collection SHALL not be rescanned for unrelated updates; row construction SHALL be viewport-bounded. Publishing data, searching, bulk selection and explicit selection snapshots SHALL retain their data-dependent costs. Removing legacy submission APIs SHALL not be described as making every operation constant-time.

#### Scenario: Bulk operation is measured separately
- **WHEN** a report measures Select All, item replacement, search and settled reactive updates
- **THEN** each operation has its own timing and allocation result
- **AND** one-time data-dependent work is not hidden in setup to claim that all interaction is constant-time
