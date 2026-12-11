# submitted-choice-models Specification

## Purpose
Define explicit data and selection ownership for large choice controls so that unchanged collections do not require full scans on every view build and searches cannot publish stale choices.

## Requirements

### Requirement: Choice data is submitted explicitly

Select, SelectMultiple, Listbox, SelectMenu, and InputMenu SHALL read persistent submitted data rather than accepting an option slice on every render call. Submission SHALL own a snapshot, validate identity before publication, and retain the previous snapshot if validation fails. Nil or empty submission SHALL clear the options without resetting unrelated editor or window state.

#### Scenario: Unchanged data in a large list
- **WHEN** an application submits 100,000 options once and rebuilds the same viewport without changing data or selection
- **THEN** the component does not enumerate all options to detect changes, recreate their identity mapping, or copy their records
- **AND** only the visible rows and bounded overscan are built

#### Scenario: Invalid replacement is rejected atomically
- **WHEN** submission contains duplicate identities, a non-reflexive typed identity, or an empty ID in a control requiring nonempty string IDs
- **THEN** submission reports the existing programming-error contract before replacing usable data
- **AND** the previous visible dataset, selection, and focus remain intact

#### Scenario: Data changes are intentional
- **WHEN** the caller changes an option label, disabled flag, callback, or per-item style after submission
- **THEN** the committed option remains unchanged until resubmitted
- **AND** resubmission updates matching behavior and rendering while preserving surviving stable identities

### Requirement: Multi-selection changes have an explicit revision

Multi-select controls SHALL use persistent selection state with explicit mutation and snapshot operations instead of a freely mutable bound slice. Unchanged builds SHALL not enumerate all selected keys. External selection mutations SHALL be silent; effective user changes SHALL notify once. Reading an owned list of selected keys SHALL be an explicit operation whose O(S) cost is documented.

#### Scenario: All options selected while a popup is closed
- **WHEN** 100,000 values are selected and a closed SelectMenu or SelectMultiple repeatedly builds without a new selection revision
- **THEN** it does not compare, join, clone, or enumerate those selected values on each build
- **AND** its cached selected-label presentation remains current

#### Scenario: Repeated and external selection edits
- **WHEN** an application submits duplicate selected values or reapplies the same ordered selection
- **THEN** duplicates normalize to the first occurrence and an unchanged selection does not advance its revision
- **AND** adding, removing, or replacing the selection externally emits no user-change callback

#### Scenario: Temporarily missing values
- **WHEN** async results temporarily omit a selected value
- **THEN** selection and the last known display label remain until explicitly cleared or changed
- **AND** the control does not silently deselect an item because it is offscreen or filtered out

### Requirement: InputMenu selected tags have a bounded viewport

Multi-select InputMenu SHALL render selected tags through a bounded, scrollable native viewport with persistent state and stable selected identities. Its default maximum height SHALL be 96 text-scaled DIP, shrinking for smaller selections. The editable query SHALL remain visible outside the scrolling tag content. Unchanged builds SHALL construct only visible tags and bounded overscan without enumerating or copying all selected values.

#### Scenario: Many selected tags
- **WHEN** 100,000 values remain selected during unchanged open or closed builds
- **THEN** tag construction remains bounded by the selected-tag viewport and overscan
- **AND** scrolling exposes the current complete labels and removal actions without changing selection or the query draft

#### Scenario: Keyboard access and removal
- **WHEN** keyboard navigation reaches an offscreen selected tag or removes a focused tag
- **THEN** the logical target is scrolled into view before focus is fulfilled, and removal restores focus to a surviving tag or the query editor
- **AND** clear, empty-query Backspace, read-only and inherited disabled behavior retain their documented notification semantics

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

Documentation SHALL distinguish candidate count N, selected count S, and built row count V. Unchanged revision checks SHALL be independent of N and S; rendering SHALL be bounded by V. Data submission, full search, bulk selection, and explicitly requested value snapshots SHALL retain their documented data-dependent costs rather than being described as universally O(1).

#### Scenario: Bulk operation is measured separately
- **WHEN** a performance report includes Select All, data replacement, search, and steady rendering
- **THEN** each operation has its own timing and allocation result
- **AND** a one-time O(N) update is not hidden in setup to claim that every interaction is constant-time
