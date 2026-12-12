# Spec Delta

## MODIFIED Requirements

### Requirement: Transient component messages are read once when they appear or change
The progress and error messages of CommandPalette ("searching" and result errors) and of FileUpload ("reading files" and errors) SHALL each be read out politely once when they appear and once each time their text changes. Nothing SHALL be read when a message clears. A message SHALL NOT be read again when other state, the component's options or the theme change without changing it.

#### Scenario: An error appears while the component is open
- **GIVEN** an open CommandPalette with no error and a screen reader attached
- **WHEN** the result source reports the error "Network unavailable"
- **THEN** "Network unavailable" is read out exactly once

#### Scenario: Rebuilding does not repeat a message
- **GIVEN** FileUpload showing the error "File too large"
- **WHEN** its options, the theme and unrelated app state change several times without the error changing
- **THEN** no further announcement is made

#### Scenario: Clearing a message is silent
- **GIVEN** CommandPalette showing its "searching" message
- **WHEN** results arrive and the message disappears
- **THEN** nothing is read out for the cleared message

#### Scenario: Siblings before a status do not change its identity
- **GIVEN** FileUpload showing its "reading files" message
- **WHEN** a sibling element appears before the message
- **THEN** the message is not read out again

### Requirement: Empty and loading states are statuses that keep their identity
The empty-state and loading messages of Listbox, InputMenu, Select, SelectMenu, Tree, Table, Chart and DropdownMenu/ContextMenu filtering SHALL be status regions whose identity is stable while they stay shown. Such a message SHALL NOT be read out when it first appears. If its text changes while it stays shown, the new text SHALL be read once. A change of other state that does not change it SHALL read nothing.

#### Scenario: Empty message text changes while shown
- **GIVEN** an open SelectMenu with no options, showing its "no data" message, with a screen reader attached
- **WHEN** the user types a query, so the message becomes "no match"
- **THEN** the "no match" message is read out exactly once

#### Scenario: Rebuilding an empty list is silent
- **GIVEN** an open Listbox showing its "no match" message, with a screen reader attached
- **WHEN** its options and the theme change several times while the query and items do not change
- **THEN** nothing is read out

#### Scenario: Empty state shown on first render
- **GIVEN** a screen reader attached before the view opens
- **WHEN** a Tree with no items is shown for the first time
- **THEN** its empty message is not read out unprompted, and assistive technology can still reach it as a status
