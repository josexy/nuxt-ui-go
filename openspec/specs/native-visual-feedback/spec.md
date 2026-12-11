# native-visual-feedback Specification

## Purpose
Define visual feedback that can update without repeatedly building unrelated window content, while keeping styling, accessibility feedback, and motion preferences reliable.

## Requirements

### Requirement: Color feedback preserves motion preferences

Previously animated surface backgrounds, borders, shadows, row highlights and Sidebar rail colors SHALL retain their original Full/Reduced transitions. Off or a nonpositive MotionTokens.Transition SHALL show final colors immediately. Text-only hover and Splitter's previously immediate rail SHALL remain immediate. Hover SHALL use safe build-time reads; zero-build hover remains deferred. Running fades may rebuild the view and SHALL settle without continued animation work.

#### Scenario: Pure background hover
- **WHEN** a real window pointer enters and leaves an enabled surface
- **THEN** its target color is resolved during the input build and transitions under Full/Reduced with a positive duration
- **AND** Off or a nonpositive duration shows the target immediately; completed color transitions stop scheduling builds

#### Scenario: Hover changes the active option
- **WHEN** pointer movement changes an option's active identity, invokes OnHighlight, or previews a date range
- **THEN** the semantic update and its necessary build are preserved
- **AND** the restored color fade does not duplicate semantic notifications or change the logical active item

#### Scenario: Custom and semantic hover updates
- **WHEN** hover invokes Style callbacks, pointer-driven business state, or accessible highlight changes
- **THEN** those updates remain effective during the restored color transition

#### Scenario: Inactive or disabled controls
- **WHEN** a disabled, read-only where applicable, or hidden control receives pointer movement
- **THEN** visual changes cannot imply an action that the control does not accept
- **AND** hidden or absent pure-hover surfaces do not schedule work

### Requirement: Decorations and focus remain authoritative

Visual optimization SHALL preserve global, component, instance, and per-item style precedence, explicit transparent backgrounds, borders, shadows, and final corner radii. Custom styles SHALL continue to use the same documented build-time precedence. Visible keyboard and editor focus SHALL remain distinguishable without requiring an invisible shadow in the unfocused state.

#### Scenario: Background override wins
- **WHEN** a theme, instance, item decoration, or Style callback supplies a background
- **THEN** the optimized hover path does not paint over that override
- **AND** explicit transparent backgrounds retain their intended compositing

#### Scenario: Grouped corners and scaled borders
- **WHEN** adjacent controls are grouped in either writing direction at fractional display scale
- **THEN** hover fills follow the final outer and joined corners without covering borders or producing a second background layer

#### Scenario: Focus enters and leaves
- **WHEN** keyboard focus enters an enabled control and later leaves it
- **THEN** the focused state has the documented visible ring and the unfocused state has no residual ring
- **AND** the original transparent ring scaffold keeps shadow interpolation continuous where required, while high contrast, error, and inherited disabling remain recognizable

### Requirement: Transform-only feedback uses paint-only animation

Avatar and rating scale feedback SHALL animate without rebuilding the view on every animation tick. Full motion SHALL retain supported movement, Reduced SHALL suppress movement while retaining permitted non-motion feedback, and Off SHALL stop component animations. MotionTokens.Transition SHALL remain the duration control for these scale effects; nonpositive values SHALL make them immediate.

#### Scenario: Hover scale settles without build ticks
- **WHEN** an avatar or rating element changes its scale target under Full motion
- **THEN** the target change can build once but subsequent scale ticks only paint
- **AND** the animation eventually stops scheduling frames

#### Scenario: Preferences change during motion
- **WHEN** motion switches from Full to Reduced or Off during an effect
- **THEN** the element reaches the permitted pose without losing focus or state
- **AND** Off leaves no component-owned animation work pending

### Requirement: Overlay optimization preserves presence semantics

Runtime upgrades and popup animation conversions SHALL preserve dismissal, focus restoration, disabled state, and reopening during exit. Slideover and Drawer SHALL retain their mounted scroll and local-state behavior through interrupted exits in this change. A different animation API alone SHALL NOT be accepted as evidence of fewer builds.

#### Scenario: Reopen a leaving sheet
- **WHEN** a scrolled Slideover or Drawer closes and reopens before its exit completes
- **THEN** its scroll position and local draft state remain
- **AND** completing the exit before reopening still permits the documented fresh mount

#### Scenario: Dismiss during popup animation
- **WHEN** an animated popup is dismissed or animations are disabled mid-transition
- **THEN** the departing content takes no input and focus returns according to the existing contract
- **AND** a replacement effect cannot introduce an extra active copy or stale focus target

#### Scenario: Reanchor an open Popover
- **WHEN** an open Popover containing a focused editor changes to another valid enabled anchor while its width or placement is updated
- **THEN** the panel follows the new geometry while retaining the editor's draft, text selection, and keyboard focus
- **AND** closing returns focus to the current anchor according to the existing dismissal policy
- **AND** rebuilding or changing geometry does not submit the draft or duplicate user callbacks

#### Scenario: Disable motion while a popup leaves
- **WHEN** motion becomes Off in the same build that closes a popup or after its exit has begun
- **THEN** the next committed frame contains no visible departing copy or component-owned exit animation work
- **AND** the departing copy accepts no input and exposes no accessible content
- **AND** unrelated components and scroll animations keep their own motion policies

#### Scenario: Reopen after a cancelled exit
- **WHEN** motion is restored and a popup reopens after its previous exit was cancelled
- **THEN** it opens normally with one interactive panel and the documented entrance behavior
- **AND** no hidden cancellation surface takes its focus or suppresses its content

#### Scenario: Independent and nested popup instances
- **WHEN** distinct popup instances or menu levels open, close, reorder their items, or rebuild in the same window or in separate windows
- **THEN** each instance retains only its own hover, focus, selection, and exit state
- **AND** dismissing a submenu restores its owning item's focus without closing an unrelated popup

#### Scenario: Closed and disabled anchors preserve surrounding controls
- **WHEN** a popup remains closed across rebuilds or its anchor becomes disabled while open
- **THEN** the closed popup does not take the identity or focus of the next sibling control
- **AND** a popup whose anchor becomes disabled closes and cannot activate an item

### Requirement: Visual state never outlives its build ownership

Cached visual data SHALL contain only persistent values and services. Materials and draw callbacks retained by native exit copies SHALL NOT capture build-scoped Elements. Hover SHALL use build-time colors until safe native paint-state access exists. Native theme customization SHALL remain isolated between components.

#### Scenario: Rebuild and exit a styled component
- **WHEN** a component rebuilds, exits through a retained overlay, unmounts, and remounts
- **THEN** later paints do not call a closure holding an expired element from an earlier build

#### Scenario: Different scoped native themes
- **WHEN** a Table, ColorPicker, and ScrollArea customize their native theme in the same window
- **THEN** one component's colors, font sizes, spacing, or scrollbar settings cannot alter another component through a shared mutable cached theme

### Requirement: Focus reveal includes the visible focus ring

Keyboard and programmatic focus reveal SHALL scroll only as far as needed to show the focused control and its focus ring when the viewport has room. Fully visible controls SHALL not cause unnecessary scrolling. An explicit supported prevent-scroll focus request SHALL preserve the scroll offset. Pointer focus and unchanged rebuilds SHALL retain their existing scrolling behavior.

#### Scenario: Arrow navigation reaches a clipped tab
- **WHEN** arrow navigation moves from a visible tab to a tab beyond the edge of a scrollable strip
- **THEN** the strip reveals the target and its focus ring using the current theme's ring extent
- **AND** an already visible target and its ring do not move the strip
- **AND** a viewport too small for the extra ring margin gives priority to showing the control itself

#### Scenario: Explicit focus without scrolling
- **WHEN** an application focuses a bound control with the native prevent-scroll option after scrolling it out of view
- **THEN** focus reaches that control and the existing scroll offset remains unchanged
- **AND** this explicit request does not change component defaults for ordinary focus restoration

#### Scenario: User scrolling survives rebuilds
- **WHEN** the user scrolls a container while an editor remains focused and the component rebuilds without a new focus request
- **THEN** the user's scroll offset and editor focus remain unchanged

### Requirement: Native button feedback follows press and release

Controls using the native button activation contract SHALL show the pressed state while Space is held and activate once on release. Repeated Space key-down events SHALL not repeatedly activate them. Unclaimed Enter SHALL retain activation on key down. Disabled or loading buttons SHALL not activate, and changing state programmatically SHALL not emit a user activation.

#### Scenario: Hold and release Space
- **WHEN** a focused enabled Button or Toggle receives Space key down, repeated key downs, and one key up
- **THEN** it shows pressed feedback during the hold without invoking its activation callback
- **AND** release produces one activation and at most one effective toggle change

#### Scenario: Disable a held button
- **WHEN** a button becomes disabled or loading after Space key down and before release
- **THEN** release produces no activation and no value-change callback

#### Scenario: Enter and rebuilds retain their contract
- **WHEN** an enabled button receives an unclaimed Enter key down and then rebuilds without another activation
- **THEN** the key down activates it once
- **AND** the rebuild produces no additional activation
