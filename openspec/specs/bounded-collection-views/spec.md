# bounded-collection-views Specification

## Purpose
Bound the rendering and bookkeeping work of menus, file previews, and repeated controls without confusing ordinary native command menus with large searchable data pickers.

## Requirements

### Requirement: Ordinary commands use the native menu contract

Examples and integration guidance SHALL prefer the platform/native menu API for ordinary commands, checked actions, shortcuts, and submenus that need no rich filtering contract. Rich searchable menus SHALL retain an explicitly distinct component path. Unsupported rich options SHALL not be silently discarded by routing them to a simpler backend.

#### Scenario: A plain context menu
- **WHEN** an example needs only ordinary commands and supported native item features
- **THEN** its menu content is built through the native on-demand menu contract
- **AND** closing the menu leaves no full item-tree preparation on every unrelated view build

#### Scenario: A searchable custom menu
- **WHEN** a menu requires search, controlled opening, or rich content not represented by the native route
- **THEN** it uses the documented rich-menu path and preserves those behaviors
- **AND** the documentation does not claim equivalent platform-menu behavior

### Requirement: Rich menus submit data and virtualize open levels

Rich menu data SHALL be committed explicitly with stable unique IDs across its tree. Unchanged closed menus SHALL not traverse the full tree. Open levels SHALL build visible items and bounded overscan rather than all items. Filtering caches SHALL be invalidated by submitted data, query, and filter-field changes.

#### Scenario: Large menu stays closed
- **WHEN** a menu with 100,000 committed items remains closed during unrelated builds
- **THEN** no full tree validation, handle enumeration, or filter rebuild is performed

#### Scenario: Navigate beyond visible items
- **WHEN** Home, End, arrows, or typeahead target an enabled offscreen item in a 10,000-item open level
- **THEN** the target is scrolled into view and receives the correct native focus/active indication
- **AND** disabled items, structural rows, nested submenus, and dismissal retain their documented semantics

#### Scenario: Data replacement removes an open submenu anchor
- **WHEN** submitted data removes or disables the anchor of an open submenu
- **THEN** the invalid submenu closes and focus is reconciled to a surviving enabled target
- **AND** obsolete cached rows and deferred focus requests cannot activate the removed item

### Requirement: File preview viewports are bounded

FileUpload SHALL render list and grid previews within a bounded viewport using stable file identities. PreviewHeight SHALL default to 320 DIP, explicit zero SHALL collapse the preview viewport, and negative or nonfinite values SHALL be rejected. Preview=false SHALL continue to suppress previews. Default grid cards SHALL have predictable theme-scaled height and expose complete error information despite bounded visible text.

#### Scenario: Many files with live progress
- **WHEN** thousands of files are displayed and progress changes for an offscreen file
- **THEN** only viewport rows or grid cells and bounded overscan are constructed
- **AND** scrolling later reveals that file's current progress, errors, and enabled actions

#### Scenario: Stable focus while removing a file
- **WHEN** a focused file action removes an item or a result arrives after removal
- **THEN** focus follows the documented surviving target and stale job results are rejected
- **AND** neighboring files do not inherit the removed file's state

#### Scenario: Preview bounds and long errors
- **WHEN** preview height is changed, text is scaled, or a grid card has a long error
- **THEN** cards remain within the declared viewport and full error information remains accessible
- **AND** an explicit zero viewport does not schedule offscreen preview construction

### Requirement: Batch file admission is linear

Adding a batch of files SHALL validate duplicate paths, generated IDs, and accepted-count limits without repeatedly scanning the growing collection for every new file. Existing duplicate-path suppression, rejected entries with their reasons, ordering, and maximum-file semantics SHALL remain unchanged.

#### Scenario: A mixed batch
- **WHEN** a batch contains duplicate paths, rejected files, and more valid files than the remaining limit
- **THEN** results and reasons match the established admission rules in input order
- **AND** admission work scales with existing plus incoming file count rather than their product

### Requirement: Repeated-control bookkeeping avoids nested membership scans

InputTags, Accordion, Tabs, and CheckboxGroup SHALL avoid quadratic membership/index lookup work during unchanged builds. Form SHALL detect visible-field changes without copying all field values solely for that purpose. These optimizations SHALL preserve stable IDs, focus restoration, limits, callback counts, and existing input order.

#### Scenario: Stable repeated controls
- **WHEN** a large unchanged set of tags, tabs, accordion items, or selected checkbox values is rebuilt
- **THEN** bookkeeping does not perform a full membership scan separately for every item
- **AND** the rendering remains consistent with the control's documented nonvirtual layout

#### Scenario: Field visibility changes
- **WHEN** a form field disappears and later reappears
- **THEN** validation/submission visibility and pending-validation invalidation remain correct
- **AND** its retained draft and focus behavior do not depend on a full value-map snapshot at every build
