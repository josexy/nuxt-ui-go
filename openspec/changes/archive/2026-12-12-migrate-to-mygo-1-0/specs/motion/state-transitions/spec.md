# Spec Delta

## MODIFIED Requirements

### Requirement: Switch thumb and track animate together
At Full, Switch SHALL use a basic native transition toward its checked thumb and track appearance, respecting writing direction. Reduced SHALL move the thumb immediately while permitting a color fade; Off SHALL show the final state immediately. The animation SHALL not require the old duration or exact intermediate positions.

#### Scenario: Toggle at Full
- **GIVEN** an unchecked Switch at Full
- **WHEN** the user presses Space
- **THEN** its thumb and track transition toward the checked appearance and settle without further animation work

#### Scenario: Right-to-left
- **GIVEN** an unchecked Switch in a right-to-left window
- **WHEN** the user toggles it on
- **THEN** its checked thumb position is mirrored relative to left-to-right layout

#### Scenario: Toggle at Reduced
- **GIVEN** a window requesting reduced motion
- **WHEN** a Switch is toggled
- **THEN** its thumb shows the new position immediately and its track may use a color fade

### Requirement: Tabs indicator slides between triggers
Tabs SHALL show the correct indicator for the active tab in pill/underline and horizontal/vertical variants. Full SHALL permit a basic native movement/resize transition; Reduced and Off SHALL show the new placement immediately. Labels SHALL remain readable and reach the correct active colors. No particular path, duration or intermediate label-color interpolation SHALL be required.

#### Scenario: Pill indicator slides
- **GIVEN** pill Tabs with three items at Full
- **WHEN** the user selects the third tab
- **THEN** the indicator transitions to the third trigger and settles behind its readable label

#### Scenario: Underline indicator in a vertical list
- **GIVEN** vertical underline Tabs at Full
- **WHEN** the active tab changes
- **THEN** the indicator settles at the new trigger's edge without an old-frame timing requirement

#### Scenario: Two Tabs in one window
- **GIVEN** two Tabs instances
- **WHEN** the first changes its active tab
- **THEN** only the first instance's indicator changes

### Requirement: Tabs indicator styling keeps applying
The Indicator slot, theme-wide slot styles and instance Slots SHALL style the indicator for both variants under the current part-styling contract. A constant Trigger background override SHALL retain its documented precedence over the default pill surface.

#### Scenario: Instance Indicator background
- **GIVEN** pill Tabs with an Info background in their Indicator slot
- **WHEN** the active tab changes
- **THEN** the indicator keeps that supported override during transition and at rest

### Requirement: Chevrons rotate on expand
Expandable Tree and NavigationMenu items SHALL show chevrons that reflect their expansion state. Full SHALL permit a basic native rotation toward the expanded/collapsed appearance. Reduced and Off SHALL show the target orientation immediately. Custom trailing indicators SHALL follow the documented styling contract without requiring the previous rotation angle or timing.

#### Scenario: Tree chevron
- **GIVEN** a collapsed Tree folder at Full
- **WHEN** the user expands it with Right
- **THEN** its chevron settles in its expanded orientation and reflects a later collapse correctly

#### Scenario: NavigationMenu keeps one icon
- **GIVEN** an expandable NavigationMenu item with its default trailing icon
- **WHEN** it opens
- **THEN** the same icon changes its orientation to indicate expansion without rebuilding unrelated content

### Requirement: Vertical NavigationMenu children expand like Collapsible
Vertical NavigationMenu children SHALL use the same supported reveal behavior as Collapsible. Full SHALL permit a basic native reveal transition. Reduced and Off SHALL show or hide children immediately. Collapsing content SHALL take no input, and focus inside it SHALL return to a valid parent before the hidden content becomes unreachable.

#### Scenario: Collapse with focus inside
- **GIVEN** an expanded item with focus in a child link
- **WHEN** the item collapses
- **THEN** focus returns to the parent and departing child content takes no clicks
- **AND** any supported transition settles without an old height-timing requirement

### Requirement: Sidebar collapse animates its width
At Full, Sidebar SHALL provide a basic supported transition between expanded and collapsed widths while adjacent content remains correctly laid out. Reduced, Off or explicit transition disabling SHALL show the final width immediately. Supported drag resizing SHALL follow the pointer directly without easing lag.

#### Scenario: Collapse at Full
- **GIVEN** an expanded Sidebar beside Main
- **WHEN** the collapse action runs
- **THEN** the Sidebar and adjacent layout reach the configured collapsed geometry without overlap or clipped controls

#### Scenario: Drag resize is immediate
- **GIVEN** a resizable Sidebar
- **WHEN** the user drags its resize rail
- **THEN** its width follows the pointer on the committed input update without a separate easing animation

### Requirement: Carousel slides between pages
Carousel SHALL support page binding, arrows, keys, dots and optional autoplay with one callback per effective user page change. Full SHALL use a basic supported page transition; Reduced/Off SHALL show the new page immediately. Orientation and writing direction SHALL remain correct. Drag gestures and release continuation SHALL not be supported, and no fixed mounted-page pair SHALL be required.

#### Scenario: Next arrow
- **GIVEN** a Carousel showing its first page
- **WHEN** the user activates Next
- **THEN** the second page becomes current, OnChange reports its index once, and any transition settles correctly

#### Scenario: Keyboard page change
- **GIVEN** an enabled Carousel with keyboard focus
- **WHEN** the user invokes its supported next-page key
- **THEN** it reaches the same page as the corresponding button and reports one effective change

#### Scenario: Release after a short drag
- **GIVEN** a Carousel showing its first page
- **WHEN** the pointer is dragged across part of the viewport and released
- **THEN** the removed drag gesture does not change the bound page or emit a page-change callback
- **AND** subsequent button or keyboard navigation still works normally

#### Scenario: Jump by dots
- **GIVEN** a Carousel showing page 1 of 5
- **WHEN** the user activates the dot for page 5
- **THEN** page 5 becomes current and settles at its documented placement
- **AND** page construction remains bounded by the displayed transition rather than eagerly building an unbounded dataset

## REMOVED Requirements

### Requirement: Drawer animates to its snap point
**Reason**: Drawer snap points, snap callbacks and drag-to-resize/dismiss behavior are removed from the supported component scope.
**Migration**: Use a configured bottom-sheet size with controlled open/close and basic native enter/exit transitions. Applications requiring snap or drag physics must own that custom interaction instead of using retired Drawer options or state.
