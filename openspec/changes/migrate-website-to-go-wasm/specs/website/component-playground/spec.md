# Spec Delta

## ADDED Requirements

### Requirement: Returning to a component restores its settings in a fresh example
Within one application session, each component SHALL retain its own quick parameters and field overrides across page changes. Leaving the component SHALL end the live example, including its transient state and background work. Returning SHALL start a fresh example with the saved valid configuration. A pending or invalid draft SHALL never become confirmed through navigation.

#### Scenario: Settings survive a round trip
- **GIVEN** a visitor changes Input's placeholder and leading icon and types a draft into the preview
- **WHEN** the visitor opens Button and returns to Input
- **THEN** the saved placeholder and icon are applied and the new Input has its initial text
- **AND** the code panel reflects those settings and Button has no Input overrides

#### Scenario: An invalid draft is revisited
- **GIVEN** an invalid field edit prevented copying
- **WHEN** the visitor leaves and returns to that component
- **THEN** the last valid settings drive the fresh preview, the invalid draft remains identifiable and copying stays disabled until the edit is corrected or reset

#### Scenario: Obsolete work completes
- **WHEN** a visitor starts a remote SelectMenu search or a Tree load and resets or leaves before it completes
- **THEN** later results cannot update the new example, its controls or its code

### Requirement: An example overlay has a safe way back to the page
An example modal SHALL take input across the application window while open and leave an operable way to finish the demonstration. A refused dismissal SHALL preserve the editor and focus. Closing SHALL return focus to the mounted trigger when applicable. Leaving the page SHALL remove transient overlays and notifications without stealing focus from the new page.

#### Scenario: Dismissal is disabled
- **GIVEN** the visitor hides the close button and disables outside and Escape dismissal in a Modal example
- **WHEN** the visitor edits the dialog, presses Escape and tries to click the underlying page
- **THEN** the dialog stays open, retains the draft and focus, and the page does not activate
- **AND** a keyboard-accessible in-dialog action still lets the visitor finish and return to the trigger

#### Scenario: A field override removes the last exit
- **WHEN** a field override would remove the last usable exit from a non-dismissible demonstration
- **THEN** the editor rejects the combination with an explanation, keeps the last valid preview and disables copying

#### Scenario: Leave a page with a transient layer
- **WHEN** the visitor uses browser history to leave an example with an open Drawer or a persistent Toast
- **THEN** the next page has no previous layer or repeated notification and accepts keyboard input

### Requirement: The interactive editor keeps the supported configuration surface
Every supported value kind in the catalog SHALL have an effective editor, including nested values, collections, slots, icons, images and callback presets. Application-owned bindings SHALL retain their original behavior and localized guidance. Image edits SHALL stay local to the browser and respect the existing file and dimension limits.

#### Scenario: A complex edit changes real behavior
- **WHEN** a visitor edits the label of a list item, changes a supported slot and enables recording of a supported callback
- **THEN** the demonstration reflects the label and style, the interaction records the callback once and the confirmed program expresses all three edits

#### Scenario: Oversized input is rejected
- **WHEN** a visitor attempts to add a 101st list entry or import an image over 2,000,000 bytes or 4096 pixels on either axis
- **THEN** the editor prevents or explains the invalid edit and keeps the last valid preview
- **AND** no image is sent to a server

## MODIFIED Requirements

### Requirement: Preview loading and failure states keep the layout stable
While the preview loads, the site SHALL show a localized loading status in the preview's reserved height, so content below does not move when the preview appears. If the application is healthy but the example times out or fails to initialize, the site SHALL show a localized failure and offer a preview-only retry. An application startup failure or exit SHALL use site recovery.

#### Scenario: No layout shift on load
- **WHEN** a component page loads and its preview becomes ready
- **THEN** the Parameters area does not move vertically between the loading state and the ready state

#### Scenario: Retry after failure
- **GIVEN** the preview failed to load while the rest of the application remained available
- **WHEN** the visitor activates retry
- **THEN** only the preview reloads, and the visitor's settings and the rest of the page are unchanged

#### Scenario: Application failure during a preview
- **WHEN** the application exits while displaying a component
- **THEN** the host displays a localized error and offers to restart the application at the current address

### Requirement: Event log shows recent callbacks
When the current preview reports callback events, the playground SHALL show the five most recent events with their arguments, newest first, announce new events politely to assistive technology, and offer a localized Clear action. Leaving or resetting the example SHALL clear its log and prevent later callbacks from appearing or being announced.

#### Scenario: Events arrive
- **WHEN** the visitor triggers six callbacks in the preview
- **THEN** the event log lists the five most recent, newest first

#### Scenario: A late event belongs to an earlier visit
- **WHEN** the visitor resets a running example and a callback from the previous run arrives
- **THEN** the new log is unchanged and there is no stale announcement

### Requirement: Code shown and copied matches the confirmed preview
The code panel SHALL show the last confirmed code or, initially, the default example. Confirmation requires a valid configuration applied to the current example and both code forms generated for that same edit. While newer settings are unconfirmed, copying SHALL be disabled and the panel SHALL show a pending indicator and the localized explanation. Copying SHALL place exactly the displayed code on the clipboard, without line numbers or decorations, and confirm it briefly.

#### Scenario: Copy is paused while settings are pending
- **WHEN** the visitor changes a parameter and the preview has not yet confirmed it
- **THEN** the copy action is disabled and a pending indicator is visible

#### Scenario: Copy the confirmed code
- **GIVEN** the preview confirmed the current settings
- **WHEN** the visitor copies the Complete program
- **THEN** the clipboard holds exactly the displayed program text and the copy action briefly shows a copied state

#### Scenario: A later edit supersedes pending work
- **GIVEN** the visitor quickly edits the same field twice
- **WHEN** an older edit finishes after the newer edit was submitted
- **THEN** the older result cannot overwrite either code tab, update the preview or enable copying for an unconfirmed edit

#### Scenario: Clipboard access is denied
- **WHEN** the browser rejects a copy of the confirmed snippet
- **THEN** a localized failure replaces the pending feedback, no success is reported and the displayed text remains selectable
