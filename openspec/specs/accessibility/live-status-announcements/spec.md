# accessibility/live-status-announcements Specification

## Purpose
Defines which component messages are exposed to assistive technology as polite status live regions, and when each message is read out, so that users of screen readers hear each change once and do not hear pointer-driven chatter.

## Requirements

### Requirement: Chart selection is announced once and only for keyboard selection
Chart SHALL announce the selected point or slice description exactly once when the user changes the selection with the keyboard. Selection changes made by moving the pointer SHALL NOT be announced. The visible description line SHALL remain on screen and keep its reserved height.

#### Scenario: Keyboard selection is announced once
- **GIVEN** a focused line Chart with a screen reader attached
- **WHEN** the user presses the Right arrow key to select the next point
- **THEN** that point's description is read out exactly once

#### Scenario: Pointer hover is not announced
- **GIVEN** a Chart with a screen reader attached
- **WHEN** the pointer moves across several points without any key press
- **THEN** no announcement is made, while the on-screen description still follows the pointer

#### Scenario: Pie slice keyboard selection is announced once
- **GIVEN** a focused pie Chart with a screen reader attached
- **WHEN** the user moves the selection to another slice with the keyboard
- **THEN** that slice's label, value and percentage are read out exactly once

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

### Requirement: Feedback containers remain statuses with stable announcements
Alert and Banner SHALL remain status regions named by their title. Changing their title or description text SHALL be read out once. Showing them for the first time SHALL NOT be read out by the status region itself.

#### Scenario: Alert description changes
- **GIVEN** a shown Alert with a screen reader attached
- **WHEN** the app changes the Alert's description text
- **THEN** the Alert's new text is read out exactly once
