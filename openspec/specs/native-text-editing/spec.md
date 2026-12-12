# native-text-editing Specification

## Purpose
Keep input length restrictions inside the native editing operation so that rejecting or shortening an insertion preserves the editor's caret, selection, history, and input-method behavior.

## Requirements

### Requirement: Length limits preserve native editing state

Input, Textarea, and input-shell consumers exposing MaxLength SHALL enforce it as an insertion limit measured in UTF-16 code units. Values at or below zero SHALL mean unlimited. Replacing a selection SHALL use the freed capacity and preserve the untouched suffix. A rejected insertion SHALL leave the caret, selection, and undo history consistent with the native editor.

#### Scenario: Rejected insertion in the middle
- **WHEN** a field limited to four units contains `ab|cd`, the user types `X`, then presses Backspace
- **THEN** the rejected insertion leaves `abcd` with the caret after `b`
- **AND** Backspace produces `acd`, not `abd`

#### Scenario: Partial paste replaces a selection
- **WHEN** a paste is longer than the remaining capacity at a selected range
- **THEN** only the fitting insertion is accepted without splitting a surrogate pair
- **AND** the untouched suffix, resulting caret, and undo/redo behavior match the native editor

#### Scenario: External oversized value
- **WHEN** application code assigns a value longer than MaxLength
- **THEN** rendering does not truncate that value or emit an input-change callback
- **AND** subsequent user editing follows the current native insertion limit

### Requirement: Input notifications reflect accepted edits
Each effective edit SHALL notify once except for native text undo and redo. Rejected insertions SHALL NOT notify. Undo and redo SHALL restore text without `OnChange`. ColorPicker HEX history uses its native color callback. Tests and docs SHALL cover the exception without upstream patches or synthetic callbacks from signal writes. Clear, paste, submission and IME commits SHALL keep their documented notifications. Read-only and disabled fields SHALL block prohibited edits.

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

### Requirement: Shared input consumers retain focus and drafts

Applying the native limit SHALL NOT reset persistent editor identity, focus, drafts, or selection when appearance, language, visibility, or limit configuration changes. Segmented date/time controls that do not support MaxLength SHALL continue to identify it as inapplicable rather than accepting a misleading option.

#### Scenario: Rebuild and controlled limit update
- **WHEN** a focused input changes theme, locale, or MaxLength between edits
- **THEN** its draft and caret remain attached to the same editor
- **AND** the newly configured limit governs subsequent input without a synthetic change notification

#### Scenario: Shared searchable and tag inputs
- **WHEN** the limit is used by InputTags, InputMenu, or a built-in search field
- **THEN** accepted typing, paste, deletion, and submission retain that consumer's selection and query behavior
- **AND** no consumer depends on a second post-edit truncation pass
