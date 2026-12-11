# Spec Delta

## Purpose

Define visual feedback that can update without repeatedly building unrelated window content, while keeping styling, accessibility feedback, and motion preferences reliable.

## ADDED Requirements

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

Any popup animation conversion SHALL preserve dismissal, focus restoration, disabled state, and reopening during exit. Slideover and Drawer SHALL retain their mounted scroll and local-state behavior through interrupted exits in this change. A different animation API alone SHALL NOT be accepted as evidence of fewer builds.

#### Scenario: Reopen a leaving sheet
- **WHEN** a scrolled Slideover or Drawer closes and reopens before its exit completes
- **THEN** its scroll position and local draft state remain
- **AND** completing the exit before reopening still permits the documented fresh mount

#### Scenario: Dismiss during popup animation
- **WHEN** an animated popup is dismissed or animations are disabled mid-transition
- **THEN** the departing content takes no input and focus returns according to the existing contract
- **AND** a replacement effect cannot introduce an extra active copy or stale focus target

### Requirement: Visual state never outlives its build ownership

Cached visual data SHALL contain only persistent values and services. Materials and draw callbacks retained by native exit copies SHALL NOT capture build-scoped Elements. Hover SHALL use build-time colors until safe native paint-state access exists. Native theme customization SHALL remain isolated between components.

#### Scenario: Rebuild and exit a styled component
- **WHEN** a component rebuilds, exits through a retained overlay, unmounts, and remounts
- **THEN** later paints do not call a closure holding an expired element from an earlier build

#### Scenario: Different scoped native themes
- **WHEN** a Table, ColorPicker, and ScrollArea customize their native theme in the same window
- **THEN** one component's colors, font sizes, spacing, or scrollbar settings cannot alter another component through a shared mutable cached theme
