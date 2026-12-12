# native-table-integration Specification

## Purpose
Defines how Table binds rows by typed key, preserves native row and column behavior and reports user changes without copying the selection on every update.

## Requirements

### Requirement: Table exposes an honest combined change notification
Table SHALL expose parameterless OnChange as its combined user-change notification for supported native cursor, selection, sorting and completed column-layout changes. It SHALL NOT claim that every notification changes selected keys. Reading or sorting selected keys SHALL remain the caller's explicit responsibility; the retired selection-only callback SHALL not return.

#### Scenario: Cursor moves without selection changing
- **WHEN** Ctrl+Down moves a bound active row while selected keys stay the same
- **THEN** OnChange reports the native change once
- **AND** the notification is not mislabeled a selection-only event

#### Scenario: Large unchanged selection
- **WHEN** 100,000 rows remain selected during unrelated reactive updates
- **THEN** the wrapper does not enumerate, snapshot or sort selection to prepare a notification
- **AND** OnChange is not called by those updates

#### Scenario: Migration of an old selection callback
- **WHEN** an application migrates from OnSelectionChange
- **THEN** it subscribes to OnChange and reads selection only when its business action requires it
- **AND** documentation identifies cursor and layout changes as other reasons for the callback

### Requirement: Specific sort and activation events remain specific
OnSortChange SHALL report effective user sort changes once, and OnActivate SHALL report the typed stable row ID on supported activation. Application assignments to data, selection, sort or layout SHALL stay silent. A completed effective column gesture SHALL not masquerade as sorting or activation, and a no-op gesture SHALL not emit an effective change.

#### Scenario: Column resize and no-op resize
- **WHEN** a user finishes a resize that changes width, then a resize ending at the same width
- **THEN** only the effective resize emits the combined change, once
- **AND** neither gesture emits a sort or activation event

#### Scenario: External replacement
- **WHEN** application code replaces rows or selected keys
- **THEN** the table reconciles native state without reporting the assignment as user input
- **AND** later activation resolves the current typed row identity

### Requirement: Native row and column capabilities remain available
Table SHALL bind reactive items and typed keys, reconcile the cursor by key and expose native columns including `RowHeader`. Component options SHALL control row height and paging. These bindings and the returned element’s scroll methods replace legacy row containers and `ListState`. Headers and cells SHALL stay aligned and clear the vertical scrollbar. Selection and activation defaults SHALL be preserved with typing to edit disabled.

#### Scenario: The vertical scrollbar appears beside the last column
- **GIVEN** a table with a flexible last column and enabled vertical scrollbar in either writing direction
- **WHEN** the application adds enough rows to require scrolling at the same table width
- **THEN** the header and body remain aligned, the last column's text clears the track and the columns do not shift
- **AND** the layout change alone emits no user-change callback

#### Scenario: Native row header
- **WHEN** a column is marked RowHeader and native cell selection is enabled
- **THEN** its cells and header follow native whole-row and whole-table selection semantics
- **AND** it does not become an ordinary sortable data column

#### Scenario: Row height and end-reached behavior
- **WHEN** an application configures RowHeight, EndReached or NearEnd and then changes the theme or unrelated options
- **THEN** those settings remain effective
- **AND** zero RowHeight keeps automatic body-row sizing

#### Scenario: Typed borrowed data
- **GIVEN** an application migrating data formerly passed through the borrowed-row API
- **WHEN** it publishes items with numeric zero, named numeric types or large integer keys
- **THEN** sorting and activation preserve the exact key type and the caller's original input order
- **AND** publishing nil items clears rows without keeping an obsolete borrowed-data binding

### Requirement: Simple-cell optimization preserves decoration semantics
Plain value cells SHALL keep the same supported appearance and accessible text as custom cells. Column, table, theme and instance decoration precedence SHALL remain consistent with the part-styling contract. Custom cell builders SHALL remain supported; a performance change SHALL not remove visible header separators without a separate approved appearance change.

#### Scenario: A plain cell gains a style override
- **WHEN** an application adds a cell style, custom builder or relevant global part override
- **THEN** the appropriate rendering path preserves alignment, supported focusable child identity and accessible text

### Requirement: Large-table limits are explicit
Table performance documentation SHALL distinguish default row virtualization from optional native column virtualization, and local sorting from manual sorting. It SHALL not promise viewport-bounded column work for a configuration that builds all columns of visible rows. Background or remote sorting SHALL use application-owned snapshots and stable identities, without a second local sort.

#### Scenario: A wide table
- **WHEN** a benchmark renders 200 columns in a narrow viewport with the default configuration
- **THEN** the report records actual cell construction and column-dependent cost
- **AND** documentation attributes the cost to that configuration rather than asserting that the runtime has no column virtualization
- **AND** this migration does not add custom frozen-column machinery to reproduce a legacy feature

#### Scenario: Background manual sort
- **WHEN** an application sorts an immutable snapshot outside the UI thread and publishes its current result
- **THEN** ManualSorting consumes the published order without sorting it again
- **AND** the example rejects obsolete request results

### Requirement: Table selection presentation follows native focus
Selected rows SHALL use native emphasized or inactive presentation, preserving keys and the active record across focus changes. A popup anchored to the table root can use inactive selection colors; this SHALL be documented as a visual limitation. Explicit native selection settings and cell decorations SHALL remain authoritative. Focus alone SHALL emit no selection, sort or activation event.

#### Scenario: Selected table loses and regains focus
- **WHEN** a user selects a row, focuses an unrelated input and returns to the table
- **THEN** selection presentation follows native focus without losing keys or cursor identity
- **AND** cell text remains readable in both appearances and focus alone emits no change, sort or activation callback

#### Scenario: Secondary click returns focus to a selected row
- **GIVEN** a table with one selected active row and focus on an unrelated text field
- **WHEN** the user right-clicks that same enabled row outside any embedded control and dismisses its context menu without choosing an action
- **THEN** the native row list receives focus and the selected key and active row remain intact
- **AND** the focus transfer alone emits no change, sort or activation callback

#### Scenario: Focus enters an overlay owned by the table
- **WHEN** focus moves into a popup anchored to the table root
- **THEN** inactive selection colors are permitted and recorded as a native limitation
- **AND** selected keys, the active record and readable text remain intact, and another table is unaffected
- **AND** closing the popup restores valid table focus and its normal focused presentation

#### Scenario: Application customizes selection presentation
- **WHEN** an application supplies explicit native selection settings or cell decorations
- **THEN** theme updates and focus movement do not reset them
- **AND** custom cells receive actual selection state independently of visual emphasis

#### Scenario: Focus changes around disabled data
- **WHEN** focus moves away from or past a disabled table
- **THEN** model selection remains intact and no new activation or selection input is accepted while disabled
