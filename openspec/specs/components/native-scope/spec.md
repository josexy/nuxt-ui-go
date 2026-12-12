# components/native-scope Specification

## Purpose

Defines the supported behavior boundary of native NuxtUI Go components: recognizable Nuxt UI styling, dependable basic interaction, and explicit differences from the previous library and browser components.

## Requirements

### Requirement: Components preserve their visual identity
The existing 75 cataloged components SHALL retain Nuxt UI-like palettes, typography, spacing, radii, sizes, variants and recognizable interactive states in light and dark appearances. Native rendering differences SHALL be acceptable when they do not cause clipping, overlap or unreadable content. Equality with old-renderer pixels SHALL NOT be required.

#### Scenario: Review a migrated component
- **WHEN** a migrated component is rendered in both appearances with its default and relevant interactive states
- **THEN** its documented visual hierarchy, dimensions and theme relationships remain recognizable, and labels and focus indicators are readable
- **AND** an intentional native rendering difference has a recorded explanation rather than an arbitrary pixel-equality exception

### Requirement: Basic interaction remains dependable
Supported controls SHALL preserve ordinary keyboard and pointer actions, controlled values, disabled/read-only behavior, valid focus restoration, basic roles and names, IME safety and instance isolation. Programmatic writes SHALL be silent and effective user actions SHALL notify once, except the documented native text undo/redo OnChange limitation. Removed advanced behavior SHALL NOT excuse other failures of these contracts.

#### Scenario: Disable and update a controlled input
- **WHEN** an application changes the value of a disabled input and the user attempts to edit it
- **THEN** the assigned value is shown without a user-change callback and the user cannot edit it

#### Scenario: Theme changes while editing
- **WHEN** a user edits a field and changes its theme or supported presentation options
- **THEN** the mounted editor keeps its draft, selection and focus and shows the new appearance

### Requirement: Editable filters receive typing keys
While an editable search field accepts text, a printable key SHALL reach text input without triggering a window shortcut, an ancestor shortcut or menu typeahead. The component SHALL preserve native composition handling and allow otherwise unclaimed Ctrl or Command shortcuts. A shortcut SHALL remain available in its normal scope when focus leaves text input.

#### Scenario: Type into a menu filter with a matching window shortcut
- **GIVEN** a DropdownMenu or ContextMenu filter has focus and the window binds the letter A
- **WHEN** the user types a matching letter into the filter
- **THEN** the filter receives the text once, keeps focus and stays open
- **AND** the window shortcut and menu action both remain silent
- **AND** Escape clears a nonempty filter before dismissing the menu

#### Scenario: Use a command shortcut while searching
- **GIVEN** a mounted CommandPalette with an enabled action bound to an unclaimed Ctrl or Command chord
- **WHEN** the user invokes the chord while editing a search query
- **THEN** the action runs exactly once without inserting the shortcut letter

#### Scenario: The typing shortcut still works outside an editor
- **WHEN** focus moves to an enabled button and the user presses a registered single letter that the button leaves unhandled
- **THEN** the applicable window shortcut runs once

### Requirement: Drawer resizes by its handle
Drawer SHALL let the user drag its visible handle or focus it and use Up, Down, Home and End. Height SHALL stay within MinExtent, MaxExtent and available space. Changing Extent or reopening SHALL reset a manual resize. The scrolling body SHALL NOT initiate resizing or dismissal.

#### Scenario: Resize with an active editor
- **WHEN** a user selects text in the drawer and drags the handle up
- **THEN** the sheet grows from the bottom without replacing the editor, moving its focus or clearing its selection

#### Scenario: Pull below the minimum
- **WHEN** the user pulls at least 40 DIP beyond the minimum (half the minimum if smaller) and releases
- **THEN** an allowed dismissal closes the drawer and calls OnClose once
- **AND** a blocked request restores the prior height and calls OnClosePrevent once

### Requirement: Removed advanced interactions are explicit
The supported component contract SHALL exclude linked parent/child Tree selection, component-owned lazy-load scheduling, Drawer snap points and velocity gestures, and Carousel dragging. Their obsolete public options and helpers SHALL be removed with documented application alternatives. Accepting them as ignored settings SHALL NOT be supported.

#### Scenario: Migrate a Drawer with snap points
- **WHEN** an application follows the migration guide for a Drawer using snap points
- **THEN** it is directed to continuous handle resizing with a configured height range or application-owned snap behavior
- **AND** the new component reference and examples do not advertise the removed snap or gesture threshold options

#### Scenario: Migrate linked Tree selection
- **WHEN** an application needs parent selection to select descendants
- **THEN** the documentation explains that the application computes its chosen keys and supplies independent selection to the Tree
- **AND** the component does not silently apply partial propagation or keep a hidden mixed-selection cache

### Requirement: Motion activity follows explicit application state
Carousel and Marquee SHALL accept explicit Disabled or Active inputs to stop autoplay or travel. Native ancestor disabling SHALL continue to block input without a claim that it cancels timers or animation values. Guides and copied examples SHALL show shared flags when input disabling and activity must be synchronized. No private inherited-disabled observer or upstream patch SHALL be required.

#### Scenario: Native activity boundary
- **WHEN** a native animation value or timer belongs to content under a disabled ancestor
- **THEN** a focused limitation test records its independent execution and names the affected documentation to revisit when upstream changes
- **AND** component tests verify that their explicit activity inputs stop work

### Requirement: Command search accepts application-owned results
CommandPalette SHALL support local search, groups, shortcuts and stable action selection. Applications SHALL be able to publish externally filtered results, pending state and errors without a public library-owned remote-query scheduler or command-index API. An obsolete or pending result SHALL NOT be actionable as if it matched the current query.

#### Scenario: Local action selection
- **WHEN** a user filters local commands, moves with the keyboard and activates an enabled result
- **THEN** the matching action runs once and the command's stable identity is preserved

#### Scenario: Remote search example
- **WHEN** a newer application-owned query completes before an older one
- **THEN** the documented example publishes only the current result, and an obsolete completion cannot replace or activate it
- **AND** closing or disposing the example cancels its work and prevents updates to the obsolete instance

### Requirement: Native limitations have bounded claims
A documented native limitation SHALL identify the affected observable behavior, the still-supported behavior and a reproducer or verification record. Unsupported advanced features SHALL NOT be presented as supported. A limitation SHALL NOT relax unrelated input, lifecycle, identity or accessibility requirements.

#### Scenario: Table popup changes selection emphasis
- **WHEN** a popup anchored to the table root makes selected rows use inactive colors
- **THEN** documentation identifies the visual limitation while selection, the active record, readable cell text and focus restoration remain required
- **AND** the limitation test names the documentation to revisit if native behavior changes

#### Scenario: Popover disabled state and positioning
- **WHEN** an application migrates a Popover
- **THEN** its guide requires sharing the anchor's disabled/loading flag with PopoverOptions.Disabled
- **AND** the guide distinguishes in-place same-anchor geometry changes from native anchor/placement configuration applied by close/reopen or keyed remount
- **AND** tests verify explicit disabling blocks interaction without changing upstream or retaining a custom compatibility layer

### Requirement: Tooltips use native presentation control
Tooltip SHALL use the native tooltip base for hover/focus timing, placement and dismissal. It SHALL retain reactive text, Disabled, MaxWidth, Kbds and Slots. Open, Placement, Offset and DelayDuration SHALL be removed from its public API, examples and editors. A disabled anchor may show an explanation; explicit Tooltip Disabled SHALL suppress its content. No custom opening scheduler or upstream patch is required.

#### Scenario: Native tooltip interaction
- **WHEN** the pointer rests on a tooltip anchor or the keyboard focuses it
- **THEN** the native tooltip appears at the native placement and timing with nui styling
- **AND** Escape or native dismissal hides it without allowing tooltip content to take input

#### Scenario: Removed tooltip controls are discoverable
- **WHEN** an application migrates an old controlled or repositioned Tooltip
- **THEN** migration guidance identifies Open, Placement, Offset and DelayDuration as removed
- **AND** it recommends native Tooltip for passive help and Popover for application-controlled interactive content

### Requirement: Toasts use the native queue and lifecycle
Toast SHALL retain IDs, title/description, semantic color, timeout, one native action and native close notifications. ToastViewport SHALL configure common placement, width and part styling. Native newest-three presentation, replacement, expiry and pause behavior SHALL remain authoritative. Removed options SHALL have no parallel metadata registry, queue or countdown timer.

#### Scenario: Native notification lifecycle
- **WHEN** an application posts, replaces, activates or closes a toast
- **THEN** the native queue applies its newest-three policy, silent same-ID replacement and functional expiry/pause behavior
- **AND** the retained native action and close callbacks fire once for their respective events

#### Scenario: Removed Toast features are discoverable
- **WHEN** an application migrates countdown, multiple-action or per-toast appearance options
- **THEN** Progress/ProgressOptions, custom Limit, Actions/ToastActionOptions, Avatar/Icon, Orientation, per-toast Close/CloseOptions/CloseIcon and per-toast decoration are absent from the public types, supported editors and current examples
- **AND** migration guidance directs shared styling to ToastViewport and richer interactive content to ordinary application UI

### Requirement: PinInput uses native code editing and presentation
PinInput SHALL use native OneTimeCodeInput for editing and presentation, retaining Length, Numeric, Mask, Disabled, Color, Size, Highlight, grouping and callbacks. Variant, Placeholder, ReadOnly and Item/Label/SeparatorSlot styling SHALL be removed; Root SHALL be the supported style part. Selection, composition, paste, caret feedback and group separators SHALL follow the native control without a second renderer or upstream changes.

#### Scenario: Native code editing across presentation updates
- **WHEN** a user edits a code and changes its supported size, color, mask or grouping options
- **THEN** the mounted editor retains the native value, focus and editing state
- **AND** disabled editing, composition keys and effective callback counts follow the supported native contract

#### Scenario: Removed PinInput appearance options are discoverable
- **WHEN** an application migrates a PinInput using Variant, Placeholder, ReadOnly or individual cell/label/separator slot styles
- **THEN** the public API, parameter editors and current examples omit those options
- **AND** documentation explains native cell presentation and Root styling with recorded visual verification in both appearances
- **AND** the migration guide recommends Disabled to prevent edits, or Input with ReadOnly for selectable, copyable read-only text

### Requirement: Native date and range selection
Calendars SHALL use native single-date/range selection. Date inputs SHALL choose through popup calendars, binding time.Time or ui.DateRange signals directly. Theme, disabled state, keyboard/focus behavior, effective callbacks and Root styling SHALL remain supported. Native regional formats SHALL own week starts and date formatting.

#### Scenario: Native date choice and application assignment
- **WHEN** the user chooses a date or completes a range using the native calendar
- **THEN** the bound value changes and its effective callback runs once
- **AND** application assignments follow silently, native dismissal restores valid focus and disabled controls reject editing

### Requirement: Native time editing
InputTime SHALL edit hours/minutes and the regional day period, binding a required time.Time signal. It SHALL retain other fields of that value. Native regional formats SHALL own the hour cycle. Theme, disabled state, effective callbacks and Root styling SHALL remain supported.

#### Scenario: Native time editing and regional formats
- **WHEN** the user edits hours or minutes with native keys or numeric touch input
- **THEN** effective edits notify once
- **AND** documentation describes native composition and read-only boundaries without claiming removed features

### Requirement: Removed date and time features are explicit
Legacy optional single values, state containers, ReadOnly, date-segment editing, custom steps/snapping, seconds editing, date/time predicates, range limits, month/year picker views, builders and independent parts SHALL be removed. Business validation SHALL belong to applications or Form. The library SHALL NOT recreate these engines or change upstream to retain removed APIs.

#### Scenario: Migrate business date restrictions
- **WHEN** an application needs restricted booking dates, time bounds or other business rules
- **THEN** guidance uses application/Form validation of time.Time or ui.DateRange
- **AND** examples and editors reject removed options rather than silently ignoring them
- **AND** single-date/time inputs require values while a range may be empty

### Requirement: File inspection cancellation follows explicit application state

FileUpload SHALL cancel pending selection/inspection and reject late results on explicit FileUpload.Disabled, enclosing nui FormField Disabled, replacement or unmount. Plain native ancestor Disabled SHALL block input without canceling independent work; applications share a disabling signal when both should stop. Worker publication SHALL use the captured UI Context, without an upstream patch or private native-state mirror.

#### Scenario: Disable a pending file inspection
- **WHEN** FileUpload.Disabled or its FormField Disabled becomes true while a selection/inspection is pending
- **THEN** the context is canceled, pending clears and late results cannot change files or invoke callbacks
- **AND** existing metadata stays available and application upload jobs are not canceled solely by disabling

#### Scenario: Coordinate a disabled ancestor and inspection
- **WHEN** only a plain native ancestor is disabled
- **THEN** file selection, drops and file actions are unavailable while independent pending work may continue
- **AND** guidance shows the same application flag bound to FileUpload.Disabled when work should also stop

#### Scenario: Unmount with pending work
- **WHEN** FileUpload unmounts
- **THEN** pending inspection and upload contexts are canceled and obsolete publications are ignored
- **AND** the application retains metadata signals without retaining UI elements or a window Context
