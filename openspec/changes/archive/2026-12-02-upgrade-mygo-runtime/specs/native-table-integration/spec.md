# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
