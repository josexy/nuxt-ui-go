# Spec Delta

## MODIFIED Requirements

### Requirement: Input notifications reflect accepted edits
Effective accepted edits SHALL emit one change notification, except the native text change-handler path for undo and redo: it restores the bound value without OnChange. ColorPicker HEX history follows its native color callback instead. Rejected insertions SHALL emit none. Clear, paste, submission and IME commits SHALL retain their documented notifications. Read-only and disabled states SHALL prevent prohibited edits. This undo/redo exception SHALL be documented and tested without patching upstream or synthesizing user callbacks from signal assignments.

#### Scenario: Rejected and accepted edits
- **WHEN** a full field rejects an insertion and the user subsequently clears it and types a fitting value
- **THEN** rejection emits no change, clear emits its documented notifications once, and the accepted edit emits one change
- **AND** unrelated reactive updates emit no additional notification

#### Scenario: Composition reaches its limit
- **WHEN** an input method commits text near the length limit
- **THEN** fitting text is accepted through the native composition path
- **AND** the wrapper does not rewrite the editor value afterward to impose a second limit
- **AND** unrelated upstream composition-cancellation limitations remain documented until independently fixed

#### Scenario: Native undo and redo omit OnChange
- **WHEN** a user types or pastes into Input or Textarea and then undoes and redoes the edit
- **THEN** the bound value, caret and editing history restore correctly while OnChange remains silent for undo and redo
- **AND** subsequent ordinary effective edits still notify once, and application assignments stay silent
- **AND** a focused regression names the documentation to revisit if native notifications change

#### Scenario: Native ColorPicker HEX history reports color changes
- **WHEN** native HEX undo or redo restores a different valid color
- **THEN** ColorPicker reports it through its native color-change callback, subject to the documented notification throttle
- **AND** RGBA number history synchronizes silently, while application assignments emit neither callback
