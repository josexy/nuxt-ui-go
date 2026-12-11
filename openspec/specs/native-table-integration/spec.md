# native-table-integration Specification

## Purpose
Keep native Table behavior and typed row identity available without imposing selected-key snapshots or inferred selection-only notifications on every window build.

## Requirements

### Requirement: Table exposes an honest combined change notification

Table SHALL use its existing parameterless OnChange as the native combined user-change notification and SHALL retire OnSelectionChange. The notification SHALL cover native cursor, selection, sorting, and completed column-layout changes. It SHALL NOT claim that every notification changes the chosen-key set. Reading or sorting selected keys SHALL be the caller's explicit responsibility.

#### Scenario: Cursor moves without selection changing
- **WHEN** Ctrl+Down moves an explicitly bound active row while the chosen-key set stays the same
- **THEN** OnChange reports the native change once
- **AND** no selection-only notification is synthesized by excluding sort and column changes

#### Scenario: Large unchanged selection
- **WHEN** 100,000 rows remain selected while the table rebuilds without user input
- **THEN** the wrapper neither enumerates nor snapshots nor sorts that selection to prepare a notification
- **AND** OnChange is not called by the rebuild

#### Scenario: Migration of an old selection callback
- **WHEN** an application migrates from OnSelectionChange
- **THEN** its replacement subscribes to OnChange and reads selection only when its business action requires it
- **AND** migration documentation identifies cursor and layout changes as additional reasons for that callback

### Requirement: Specific sort and activation events remain specific

OnSortChange SHALL report effective user sort changes once, and OnActivate SHALL report the typed stable row ID on supported activation. External data, selection, or layout assignments SHALL remain silent user notifications. A column resize/reorder SHALL not masquerade as sorting or activation; a no-op gesture SHALL not emit an effective change.

#### Scenario: Column resize and no-op resize
- **WHEN** a user finishes a resize that changes width, then performs a gesture ending at the same width
- **THEN** the effective resize emits the native combined change once and neither emits a sort or activation event
- **AND** the no-op gesture adds no change notification

#### Scenario: External replacement
- **WHEN** rows or selected keys are changed by application code between builds
- **THEN** the table reconciles native state without reporting the assignment as user input
- **AND** later activation resolves the current typed row identity

### Requirement: Native row and column capabilities remain available

Table SHALL preserve borrowed and owned row bindings, typed keys, stable cursor reconciliation, and documented ListState extensions. Columns SHALL expose native RowHeader with a false default. RowHeight and paging settings SHALL remain configured through ListState; the wrapper SHALL not silently reset them or introduce a conflicting default source.

#### Scenario: Native row header
- **WHEN** a column is marked RowHeader and native cell selection is enabled
- **THEN** its cells and header follow native whole-row and whole-table selection semantics
- **AND** that column does not become an ordinary sortable data column

#### Scenario: Row height and end-reached behavior
- **WHEN** the application configures RowHeight, EndReached, NearEnd, or FollowEnd through ListState
- **THEN** rebuilds preserve those settings and their existing native behavior
- **AND** a zero RowHeight retains the native automatic body-row height

#### Scenario: Typed borrowed data
- **WHEN** borrowed rows use numeric zero, named numeric types, or large integer keys
- **THEN** sorting and activation preserve the exact key type and the caller's original array order
- **AND** nil rebinding releases borrowed data according to the existing contract

### Requirement: Simple-cell optimization preserves decoration semantics

A plain value-cell rendering path SHALL remain visually and semantically equivalent to the existing path. Column, table, theme, and instance decoration overrides SHALL retain precedence. BuildCell and Cell customization SHALL remain usable in this change; the table header divider SHALL not be removed solely on an unmeasured performance assumption.

#### Scenario: A plain cell gains a style override
- **WHEN** an application adds a cell-level style, custom builder, or relevant global part override to a previously plain value column
- **THEN** the correct decorated rendering path is used without losing alignment, focusable child identity, or accessible text

### Requirement: Large-table limits are explicit

Table performance documentation SHALL distinguish default row virtualization from optional native column virtualization and synchronous local sorting from manual sorting. The wrapper SHALL NOT claim viewport-bounded column work for its default configuration, which builds all columns of visible rows. Large sorts SHALL have a documented background or remote ManualSorting integration using stable identities.

#### Scenario: A wide table
- **WHEN** a benchmark renders 200 columns in a narrow viewport using the default configuration
- **THEN** the report records actual cell builds and column-dependent cost
- **AND** documentation attributes this cost to the tested configuration rather than claiming that the native runtime has no horizontal-virtualization capability
- **AND** the dependency upgrade does not enable column virtualization or add frozen-column options, editors, or examples

#### Scenario: Background manual sort
- **WHEN** an application sorts a large immutable snapshot outside the UI thread and publishes the latest result
- **THEN** the table consumes the published order with ManualSorting without repeating a local sort
- **AND** stale results are rejected by the application's request generation

### Requirement: Table selection presentation follows native focus

By default, selected Table rows SHALL use the native emphasized presentation while the table owns keyboard focus and the inactive presentation otherwise. Focus changes SHALL preserve selected keys and the active row. Explicit caller-owned native selection presentation and cell decorations SHALL remain authoritative. Focus-only changes SHALL not synthesize selection, sort, or activation events.

#### Scenario: Selected table loses and regains focus
- **WHEN** a user selects a row, focuses an unrelated input, and returns focus to the table
- **THEN** the selected row switches between inactive and emphasized presentation without losing its selection or cursor identity
- **AND** default cell text remains readable in light and dark themes
- **AND** changing focus alone produces no sort or activation callback and no synthetic selection change

#### Scenario: Focus enters an overlay owned by the table
- **WHEN** focus moves from the table into an overlay that the native table owns
- **THEN** selection emphasis follows native focus ownership and remains associated with that table
- **AND** another table's selection and focus are unaffected

#### Scenario: Application customizes selection presentation
- **WHEN** the application supplies explicit native selection presentation settings or custom cell decorations
- **THEN** rebuilding or moving focus does not reset those settings
- **AND** custom cell callbacks continue to receive actual selection state regardless of whether the row is visually emphasized

#### Scenario: Focus changes around disabled data
- **WHEN** focus moves away from or past a disabled table
- **THEN** the table retains its model selection and accepts no new row activation or selection input while disabled
