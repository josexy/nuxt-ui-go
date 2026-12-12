# submitted-choice-models Specification

## Purpose
Defines how choice controls follow immutable item snapshots and selection changes, avoid rescanning unchanged data and discard stale search results.

## Requirements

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

### Requirement: Typed values and choice interaction remain stable

Select and SelectMultiple SHALL preserve their comparable value type without string conversion of business identities. Zero values SHALL remain valid for typed Select. String-ID list and input-menu rules SHALL remain explicit. Data migration SHALL preserve disabled-item skipping, cancellation, group rows, keyboard navigation, controlled opening, and single-notice behavior.

#### Scenario: Reorder without losing identity
- **WHEN** data is replaced or reordered around a focused option with a surviving stable identity
- **THEN** highlight, selection, and scroll anchoring follow that identity instead of the previous array position
- **AND** an editable label change does not create a new identity

#### Scenario: Cancelled or disabled activation
- **WHEN** an item is disabled, inherited disabling is active, or the item's selection handler cancels activation
- **THEN** the selection remains unchanged and no successful selection notification is emitted

#### Scenario: Creation is an action rather than a selectable value
- **WHEN** the user invokes Select All or a range selection while a creation row is displayed
- **THEN** that row is excluded from selected business values
- **AND** explicit activation invokes creation once without inserting a value on the application's behalf

### Requirement: Search results match the active query and data revision

Local search SHALL retain each control's documented matching and ordering rules, including Listbox case/accent folding and structural grouping. Search caches SHALL account for data revision, query, field configuration, and execution mode. Auto execution SHALL use background work above 2,048 options; Immediate and Background SHALL be explicit alternatives. ExternalFilter and IgnoreFilter SHALL bypass local work.

#### Scenario: Accent and group matching
- **WHEN** a Listbox query matches case or accent variants across groups and structural rows
- **THEN** the resulting IDs and their exact/prefix/substring order match the existing documented semantics
- **AND** labels and separators do not become selectable results

#### Scenario: Filter fields change without a query change
- **WHEN** the caller changes searchable fields or resubmits the same IDs with new labels
- **THEN** the cached result is invalidated and recomputed for the new configuration
- **AND** an explicit empty field list matches no options for a nonempty query while an unset list uses the control's documented default

#### Scenario: Large first query
- **WHEN** Auto mode searches more than 2,048 submitted options, including the first query after submission
- **THEN** normalization and the full candidate scan execute outside the UI build/input path
- **AND** typing, caret movement, and cancellation remain available while results are pending

### Requirement: Obsolete search work cannot affect the current view

Search work SHALL be cancelled or superseded on query/configuration/data change, popup close, unmount, disposal, or window closure. Results SHALL publish on the UI thread only for the matching request and mount generation. Workers SHALL consume immutable data and SHALL NOT retain build-scoped UI objects or invoke application selection callbacks.

#### Scenario: Out-of-order completion
- **WHEN** a slower old query completes after a newer query or dataset has already produced results
- **THEN** the old result cannot replace visible options, move highlight, or emit selection notifications

#### Scenario: Activation while a result is stale
- **WHEN** the query has changed but the previous visible result has not yet been replaced
- **THEN** Enter, Space, and pointer activation cannot select that obsolete result
- **AND** a visible pending state distinguishes unavailable results from an empty completed search

#### Scenario: Close and remount
- **WHEN** a pending control closes or unmounts and later mounts again with the same state
- **THEN** the old worker cannot update the new mount
- **AND** retained submitted data and selection remain usable without retaining old element handles as build values

### Requirement: Complexity guarantees distinguish user work from steady builds
Documentation SHALL distinguish source count, selected count and visible row count. An unchanged reactive collection SHALL not be rescanned for unrelated updates; row construction SHALL be viewport-bounded. Publishing data, searching, bulk selection and explicit selection snapshots SHALL retain their data-dependent costs. Removing legacy submission APIs SHALL not be described as making every operation constant-time.

#### Scenario: Bulk operation is measured separately
- **WHEN** a report measures Select All, item replacement, search and settled reactive updates
- **THEN** each operation has its own timing and allocation result
- **AND** one-time data-dependent work is not hidden in setup to claim that all interaction is constant-time
