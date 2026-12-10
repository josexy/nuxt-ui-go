# input-method-composition Specification

## Purpose

Defines how nui's text-entry components behave while an input method composes text, so that typing Chinese, Japanese or other composed scripts never triggers a component action before the user commits it.

## Requirements

### Requirement: Composing keys trigger no component action
While an input method composes text in a nui text-entry component, a key without Ctrl or Super (Command) SHALL go to the input method. It SHALL NOT submit a field, add or remove a tag, move a list or palette highlight, choose an item, move focus or close an overlay. The composing text SHALL NOT be written to the bound value.

#### Scenario: Enter while composing in Input
- **GIVEN** an Input with an OnSubmit callback, focused and empty
- **WHEN** the user composes "lin" and presses Enter before committing
- **THEN** OnSubmit is not called and the value stays empty

#### Scenario: Enter, Tab and Backspace while composing in InputTags
- **GIVEN** an InputTags with AddOnTab, focused with no tags
- **WHEN** the user composes "abc" and presses Enter, Tab and Backspace before committing
- **THEN** no tag is added or removed, the query stays empty, and focus stays in the field

#### Scenario: Arrow keys and Enter while composing in a search field
- **GIVEN** an open CommandPalette with results
- **WHEN** the user composes text in its search field and presses Down and then Enter
- **THEN** the highlight does not move, no action is selected, and the palette stays open

#### Scenario: Escape while composing inside a Modal
- **GIVEN** an open Modal whose focused Input is composing "ni"
- **WHEN** the user presses Escape
- **THEN** the Modal stays open

### Requirement: Committed text and keys after composition act normally
When the input method commits text, the component SHALL write it to the bound value once and report the change once. After the composition ends, by commit or cancellation, keys SHALL reach the component as usual.

#### Scenario: Commit, then Enter
- **GIVEN** an Input with OnSubmit, composing "lin"
- **WHEN** the input method commits "林" and the user then presses Enter
- **THEN** the value is "林" and OnSubmit is called exactly once, after the Enter

#### Scenario: Commit, then Enter in InputTags
- **GIVEN** an InputTags composing text
- **WHEN** the input method commits "阿" and the user then presses Enter
- **THEN** exactly one tag "阿" is added and the query is cleared

#### Scenario: Escape after canceling a composition
- **GIVEN** an open Modal whose focused Input has just canceled its composition
- **WHEN** the user presses Escape
- **THEN** the Modal closes

### Requirement: Shortcut chords pass through a composition
A key pressed with Ctrl or Super (Command) while an input method composes SHALL go to the app's shortcuts and commands as at any other time. The composition SHALL stay as it was.

#### Scenario: Action shortcut while composing
- **GIVEN** a closed CommandPalette with an action bound to Ctrl+J, and a focused Input composing "q"
- **WHEN** the user presses Ctrl+J
- **THEN** the action runs exactly once, and the Input's value is unchanged

### Requirement: Selected-text cancellation limitation stays tracked
While the pinned MyGo version loses the selected text when the user selects text, starts a composition and cancels it, nui SHALL document this limitation for Input, Textarea and PinInput's text mode. An automated check SHALL fail once MyGo keeps the selection, so that the documentation is updated. Undo SHALL restore the text.

#### Scenario: Cancel a composition over a selection
- **GIVEN** an Input whose value "Draft" is fully selected
- **WHEN** the user composes "x" and cancels the composition
- **THEN** the value is empty, as the compatibility documentation describes, and undo restores "Draft"

#### Scenario: MyGo fixes the limitation
- **GIVEN** a MyGo version that keeps the selection on cancellation
- **WHEN** the automated checks run
- **THEN** the selected-text cancellation check fails and names the documentation to update
