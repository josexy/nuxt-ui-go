# components/state-binding Specification

## Purpose

Defines how NuxtUI Go components read and write the app's state in MyGo's run-once model: which values they bind to, when they call back, and which state they keep themselves. Apps can then hold their data in signals without duplicate notifications or lost edits.

## Requirements

### Requirement: Edited values are bound through signals
A component that lets the user change a value SHALL take that value as a signal of its type, or as a set for multiple keys. This covers checked state, text, numbers, dates, the chosen option or options, open state and the active tab or page. The component SHALL show the signal's current value and SHALL write the user's edits to it.

#### Scenario: App writes a bound value
- **GIVEN** a Switch bound to the signal `notify`, unchecked
- **WHEN** the app sets `notify` to true from a handler
- **THEN** the Switch shows itself checked and is reported checked

#### Scenario: User edits a bound value
- **GIVEN** an Input bound to the signal `name` holding "Ada"
- **WHEN** the user types "m"
- **THEN** `name` holds "Adam"

### Requirement: Change callbacks run for user edits only
Callbacks that report a change SHALL run once for each effective user edit, except the documented native text undo/redo limitation: Input/Textarea undo and redo update the bound value without OnChange. Callbacks SHALL NOT run for application assignments or initial display. The library SHALL NOT synthesize undo/redo callbacks by observing every signal assignment.

#### Scenario: App write is silent
- **GIVEN** a Checkbox bound to `agreed` with an `OnChange` callback
- **WHEN** the app sets `agreed` to true and then to false
- **THEN** `OnChange` has not been called

#### Scenario: User toggle reports once
- **GIVEN** the same Checkbox, unchecked
- **WHEN** the user clicks it
- **THEN** `OnChange` is called exactly once with true

#### Scenario: Native text undo and redo
- **WHEN** a user undoes and redoes text in Input or Textarea
- **THEN** the bound value and native editing history are restored correctly
- **AND** missing OnChange notifications are accepted only as the documented native limitation, with a regression that identifies the documentation to revisit

### Requirement: Bound values are shared between components
Two components bound to the same signal SHALL show the same value at all times. An edit through one SHALL show in the other, without the app relaying it.

#### Scenario: Slider and number input
- **GIVEN** a Slider and an InputNumber bound to the same signal holding 20
- **WHEN** the user drags the Slider to 60
- **THEN** the InputNumber shows 60

### Requirement: Components keep their own interaction state
Focus, hover, pressed state, a draft not yet committed, scroll position, highlighted options, an open popup's search text and similar interaction state SHALL live with the component instance. The app SHALL NOT need to hold handles or state types for them. This state SHALL be kept while the component stays mounted and SHALL be dropped when it unmounts.

#### Scenario: Two instances
- **GIVEN** two SelectMenu components shown side by side, bound to different signals
- **WHEN** the user types a search into the first one's open popup
- **THEN** the second one's search is empty when it opens

#### Scenario: Unmount drops the draft
- **GIVEN** an InputNumber with an uncommitted draft inside a `Show` that becomes false
- **WHEN** the `Show` becomes true again
- **THEN** the InputNumber shows the bound value and not the old draft

### Requirement: Overlays return focus by themselves
When a Modal, Slideover, Drawer, Popover or menu closes, native restoration SHALL return focus to the previously focused element when it remains available. A valid configured return target SHALL take precedence. The app SHALL NOT need to bind the trigger for the default behavior. Keyboard dismissal or selection SHALL restore visible keyboard focus. A pointer dismissal SHALL NOT force a keyboard ring or steal focus from an outside click's new target.

#### Scenario: Default return
- **GIVEN** a Modal opened by clicking a Button, with no return target
- **WHEN** the user dismisses it with Escape outside IME composition
- **THEN** the Button has focus and shows its keyboard indicator

#### Scenario: Configured return target
- **GIVEN** a Modal opened from a DropdownMenu item, whose return target is the menu's trigger Button
- **WHEN** the user clicks the Modal's close button
- **THEN** the trigger Button has focus without a keyboard ring
- **AND** closing a subsequent opening with Escape returns visible keyboard focus to the same target

#### Scenario: Choose from a pointer-opened popup by keyboard
- **WHEN** the user opens a SelectMenu or a submenu with the pointer and confirms an enabled choice with Enter
- **THEN** the action runs once and the valid return target shows keyboard focus
- **AND** a later pointer choice leaves the target without a forced keyboard indicator

#### Scenario: A previous opening cannot reclaim focus
- **WHEN** an overlay reopens or unmounts before a pending focus return takes effect
- **THEN** the old request cannot take focus from the current editor or access a disposed element

### Requirement: Collections are given as items and keys
Table, Tree, Listbox, SelectMenu, InputMenu and the other components that show collections SHALL take their items as a slice, or a function, signal or memo of one, and a key function. A change of items SHALL keep the rows whose keys remain, with their selection, focus and expanded state. It SHALL make only rows that are new.

#### Scenario: Rows appended
- **GIVEN** a Table showing 20 items from a signal, with row "b" selected and focused
- **WHEN** the app appends 20 items to the signal
- **THEN** row "b" is still selected and focused, and no row that was already shown is made anew

#### Scenario: Duplicate keys
- **GIVEN** an items slice in which two items have the same key
- **WHEN** it is given to a Table
- **THEN** the Table panics with a message naming the duplicate key, as it does before this change, and an empty string key is rejected the same way
