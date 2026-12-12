# native-visual-feedback Specification

## Purpose
Defines how mounted controls update styling, focus indicators, accessible feedback and motion while preserving element identity.

## Requirements

### Requirement: Color feedback preserves motion preferences
Surface colors SHALL follow reactive tokens and supported interaction states, using Full/Reduced color transitions where documented. Off or a nonpositive transition duration SHALL show final colors immediately. Text-only changes SHALL remain immediate. Native state styling SHALL not duplicate semantic events, and settled transitions SHALL stop scheduling work.

#### Scenario: Pure background hover
- **WHEN** a pointer enters and leaves an enabled surface
- **THEN** its color follows the supported state transition under Full/Reduced and changes immediately at Off or nonpositive duration
- **AND** settled colors request no further animation work

#### Scenario: Hover changes the active option
- **WHEN** pointer movement changes an option's active identity, highlights it or previews a date range
- **THEN** the semantic update remains effective
- **AND** the visual transition does not duplicate notifications or select another item

#### Scenario: Custom and semantic hover updates
- **WHEN** supported state styles or application pointer handlers change visual or business state
- **THEN** those changes remain effective under the current part-styling precedence
- **AND** the retired per-build Style callback API is not required

#### Scenario: Inactive or disabled controls
- **WHEN** a disabled, read-only where applicable, or hidden control receives pointer movement
- **THEN** its visual feedback does not imply an action it cannot accept
- **AND** absent surfaces do not schedule animation work

### Requirement: Decorations and focus remain authoritative
Theme, component, instance and item styles SHALL follow the current part-styling contract, including its distinction between constant and changing overrides. Transparent backgrounds, borders, shadows and final corner radii SHALL remain usable. Keyboard and editor focus SHALL remain visible; old per-build style callbacks and legacy shadow interpolation details SHALL not be required.

#### Scenario: Background override wins
- **WHEN** a constant supported slot or item decoration supplies a background
- **THEN** it retains the documented precedence over default interaction styles
- **AND** explicit transparency retains its intended compositing

#### Scenario: Grouped corners and scaled borders
- **WHEN** adjacent controls are grouped in either writing direction at fractional display scale
- **THEN** fills follow their final outer and joined corners without obscuring borders or adding a duplicate surface

#### Scenario: Focus enters and leaves
- **WHEN** keyboard focus enters an enabled control and later leaves it
- **THEN** the focused state has a visible ring and the unfocused state has no residual ring
- **AND** contrast, error and inherited disabled states remain recognizable

### Requirement: Transform-only feedback uses paint-only animation
Supported avatar and rating scale feedback SHALL animate through native paint-only motion rather than recreating component content each tick. Full SHALL permit movement, Reduced SHALL suppress spatial movement, and Off SHALL start no component animation. Nonpositive configured transition durations SHALL make the feedback immediate.

#### Scenario: Hover scale settles without build ticks
- **WHEN** an avatar or rating changes scale under Full
- **THEN** subsequent scale animation does not recreate component content
- **AND** the effect eventually stops requesting frames

#### Scenario: Preferences change during motion
- **WHEN** motion changes to Reduced or Off during an effect
- **THEN** the element settles to its permitted state without losing focus or application data
- **AND** no new disallowed animation starts

### Requirement: Overlay optimization preserves presence semantics
Overlays SHALL preserve native dismissal, valid focus return, explicit disabling and instance isolation. Popover SHALL support binding `Disabled` to the anchor’s state. Disabling the anchor alone does not close it. Replacing the anchor or placement SHALL require reopening or a keyed remount. Supported option, theme and geometry changes SHALL preserve state while open. Reopening may reset local state. Only the current opening SHALL accept input or focus.

#### Scenario: Reopen a leaving sheet
- **WHEN** a scrolled Slideover or Drawer closes and reopens before its exit settles
- **THEN** its application-owned values remain current while local scroll and draft state may start fresh
- **AND** an outgoing visual cannot intercept the new opening's input or focus

#### Scenario: Dismiss during popup animation
- **WHEN** an animated popup is dismissed
- **THEN** its departing content takes no input and valid focus restoration follows native dismissal
- **AND** the transition cannot create another interactive copy or stale focus target

#### Scenario: Reanchor an open Popover
- **WHEN** the same mounted anchor moves or resizes, or the panel Width/MaxHeight changes, in an open Popover containing a focused editor
- **THEN** the panel follows the supported geometry while retaining the still-mounted editor's draft, selection and focus
- **AND** closing uses the current valid return target without submitting the draft or duplicating callbacks

#### Scenario: Disable motion while a popup leaves
- **WHEN** motion becomes Off during an existing native exit
- **THEN** that exit settles through supported native cancellation or completion and no new exit animation starts
- **AND** the departing visual accepts no input or accessible focus
- **AND** unrelated components retain their own motion policies

#### Scenario: Reopen after a cancelled exit
- **WHEN** motion is restored and the popup opens after the previous exit has settled or been cancelled
- **THEN** exactly one current interactive panel opens normally
- **AND** no hidden cancellation surface takes focus or suppresses content

#### Scenario: Independent and nested popup instances
- **WHEN** different popups or menu levels open, close or change items in one or several windows
- **THEN** their hover, focus, selection and exit state remain isolated
- **AND** dismissing a submenu restores a valid owning target without closing an unrelated popup

#### Scenario: Closed and disabled anchors preserve surrounding controls
- **WHEN** a popup stays closed during unrelated updates or the application sets the Disabled state shared by PopoverOptions and its anchor
- **THEN** a closed popup does not take a sibling control's identity or focus
- **AND** the explicitly disabled popup closes and cannot open or activate an item, even with Dismissible false
- **AND** a focused native reproducer documents that disabling the anchor alone does not close its existing popup

### Requirement: Visual state never outlives its build ownership
Retained visual data SHALL obey component mount lifetimes. Draw callbacks and outgoing visuals SHALL not access elements after their owning component unmounts. Native theme customization SHALL remain isolated between components and windows. Lifecycle faults SHALL be fixed at their ownership boundary rather than hidden by recovery or validity checks.

#### Scenario: Rebuild and exit a styled component
- **WHEN** a styled component updates, exits, unmounts and mounts again
- **THEN** later paints do not use an expired element from the previous mount

#### Scenario: Different scoped native themes
- **WHEN** Table, ColorPicker and ScrollArea customize their themes in one window
- **THEN** their colors, fonts, spacing and scrollbars cannot change another component through shared mutable theme state

### Requirement: Focus reveal includes the visible focus ring
Keyboard navigation SHALL show the ring even on a pointer-focused control. Programmatic focus SHALL preserve ring visibility unless explicitly asked to show it. Focus reveal SHALL scroll only enough to show the target and visible ring when space permits. `PreventScroll` SHALL preserve the offset. Unrelated reactive updates SHALL NOT override user scrolling.

#### Scenario: Continue a click with a navigation key
- **GIVEN** a Slider thumb has pointer focus with no keyboard indicator
- **WHEN** an arrow key adjusts it
- **THEN** the same thumb shows the keyboard indicator and the effective edit notifies once
- **AND** showing the indicator causes no additional scroll, activation or focus transfer

#### Scenario: A nested editor keeps its focus
- **WHEN** a key from a focused editor bubbles to a containing control
- **THEN** showing keyboard feedback does not transfer focus to the container or disturb the editor's draft and selection

#### Scenario: Request a visible indicator after a click
- **WHEN** a click handler moves focus to a button with ordinary `Focus()`
- **THEN** the button receives focus without a keyboard ring
- **AND** a subsequent explicit `FocusVisible` request on that button shows the ring without another focus move

#### Scenario: Arrow navigation reaches a clipped tab
- **WHEN** arrow navigation moves to a tab beyond the visible strip
- **THEN** the strip reveals the tab and its focus ring when space allows
- **AND** a viewport too small for the extra ring margin prioritizes the control itself

#### Scenario: Explicit focus without scrolling
- **WHEN** an application uses a supported native prevent-scroll request for an offscreen control
- **THEN** focus reaches it without changing the scroll offset
- **AND** this explicit request does not change normal focus restoration defaults

#### Scenario: User scrolling survives rebuilds
- **WHEN** the user scrolls while an editor remains focused and unrelated state changes
- **THEN** the chosen offset and editor focus remain unchanged without another focus request

### Requirement: Native button feedback follows press and release
Controls using native button activation SHALL show pressed feedback while Space is held and activate once on release. Repeated key-downs SHALL not repeat activation. Unclaimed Enter SHALL activate on key-down. Disabled/loading buttons SHALL not activate, and application updates SHALL not synthesize activation.

#### Scenario: Hold and release Space
- **WHEN** an enabled focused Button or Toggle receives Space down, repeated downs and one up
- **THEN** it shows pressed feedback while held and activates once on release
- **AND** a Toggle emits at most one effective change

#### Scenario: Disable a held button
- **WHEN** a held button becomes disabled or loading before release
- **THEN** release produces no activation or value-change callback

#### Scenario: Enter and rebuilds retain their contract
- **WHEN** an enabled button receives unclaimed Enter down followed by unrelated reactive updates
- **THEN** it activates once for the key event and not for those updates
