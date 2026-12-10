# motion/state-transitions Specification

## Purpose
Defines how components animate a change in their own state (a toggle, a selection, an expansion, a collapse, a page or a snap point), as Nuxt UI v4 does, and how each change appears when motion is reduced or off.

## Requirements

### Requirement: Switch thumb and track animate together
At Full, toggling a Switch SHALL slide its thumb to the other end and fade its track colour, both over 200 ms, mirrored in right-to-left layouts. At Reduced, the thumb SHALL move at once and the track colour SHALL still fade. At Off, both SHALL change at once.

#### Scenario: Toggle at Full
- **GIVEN** an unchecked MD Switch at Full
- **WHEN** the user presses Space
- **THEN** 100 ms later the thumb is between its two positions and the track colour between its two colours, and both have arrived by 200 ms

#### Scenario: Right-to-left
- **GIVEN** an unchecked Switch in a right-to-left window at Full
- **WHEN** it is toggled on
- **THEN** the thumb travels toward the left end

#### Scenario: Toggle at Reduced
- **GIVEN** a Tester with `ReduceMotion: true`
- **WHEN** a Switch is toggled on
- **THEN** the thumb is at its checked position in the next frame while the track colour is still fading

### Requirement: Tabs indicator slides between triggers
At Full, when the active tab changes, the indicator SHALL move and resize from the previous trigger to the new one over 200 ms, for pill and underline variants, horizontal and vertical. The two triggers' label colours SHALL change in step, so a label is never drawn in its active colour off the indicator. At Reduced and Off, the indicator and labels SHALL change at once.

#### Scenario: Pill indicator slides
- **GIVEN** pill Tabs with three items at Full, the first active
- **WHEN** the user clicks the third trigger
- **THEN** midway through, the indicator's bounds lie between the first and third triggers' bounds, and it is drawn behind the trigger labels
- **AND** the third trigger's label colour is between its idle and active colours

#### Scenario: Underline indicator in a vertical list
- **GIVEN** vertical underline Tabs at Full
- **WHEN** the active tab moves down by two
- **THEN** the indicator line travels down the edge and arrives under the new trigger at 200 ms

#### Scenario: Two Tabs in one window
- **GIVEN** two Tabs instances in the same window at Full
- **WHEN** the first instance changes its active tab
- **THEN** only the first instance's indicator moves, and neither indicator flies across to the other instance

### Requirement: Tabs indicator styling keeps applying
The Indicator part, theme defaults and instance overrides SHALL still style the indicator surface for both variants. An app's Trigger background override SHALL still win over the default pill surface.

#### Scenario: Instance Indicator background
- **GIVEN** pill Tabs whose `UI[Indicator].Background` is set to Info
- **WHEN** the active tab changes
- **THEN** the sliding indicator is drawn in Info throughout and at rest

### Requirement: Chevrons rotate on expand
At Full, the trailing chevron of an expandable Tree item and of a NavigationMenu item with children SHALL rotate 180 degrees over 200 ms when the item expands, and back when it collapses. A custom trailing icon SHALL rotate the same way. At Reduced and Off, the icon SHALL show its final rotation at once.

#### Scenario: Tree chevron
- **GIVEN** a collapsed Tree folder at Full
- **WHEN** the user presses Right to expand it
- **THEN** its chevron's rotation is between 0 and 180 degrees partway through, and is 180 degrees at 200 ms

#### Scenario: NavigationMenu keeps one icon
- **GIVEN** a NavigationMenu item with children and no custom TrailingIcon
- **WHEN** it opens
- **THEN** the same downward chevron is rotated to point up, rather than being replaced with another icon

### Requirement: Vertical NavigationMenu children expand like Collapsible
At Full, expanding or collapsing the children of a vertical NavigationMenu item SHALL animate their height over 200 ms, as Collapsible does. Children that are collapsing SHALL take no input. At Reduced and Off, the children SHALL show or hide at once.

#### Scenario: Collapse with focus inside
- **GIVEN** an expanded vertical NavigationMenu item whose child link has focus, at Full
- **WHEN** the user collapses the item
- **THEN** focus moves to the parent item at once, and the children stop taking clicks while their height closes

### Requirement: Sidebar collapse animates its width
At Full, collapsing or expanding a Sidebar SHALL animate its width between the expanded and collapsed widths over 200 ms. Content beside it SHALL reflow with it. At Reduced and Off, or with `Transition: nui.Set(false)`, the width SHALL change at once. Resizing by dragging SHALL follow the pointer without animation.

#### Scenario: Collapse at Full
- **GIVEN** an expanded 256 DIP Sidebar beside a Main area at Full
- **WHEN** the user activates the collapse toggle
- **THEN** 100 ms later the Sidebar is between 64 and 256 DIPs wide and the Main area's start edge matches its end edge

#### Scenario: Drag resize is immediate
- **GIVEN** a resizable Sidebar at Full
- **WHEN** the user drags its rail 40 DIPs outward
- **THEN** the width follows the pointer in the same frame, with no lag

### Requirement: Carousel slides between pages
At Full, changing the Carousel's page by arrows, keys, dots, autoplay or a drag release SHALL slide the content to the new page over 200 ms in the direction of travel. The direction follows orientation and writing direction. A drag release SHALL continue from where the content was released. At Reduced and Off, the new page SHALL show at once.

#### Scenario: Next arrow
- **GIVEN** a horizontal Carousel at Full showing page 1
- **WHEN** the user activates Next
- **THEN** midway, page 1 is partly off the start side and page 2 partly in from the end side, and `OnChange(1)` is called once

#### Scenario: Release after a short drag
- **GIVEN** a Carousel at Full dragged 30% toward the next page
- **WHEN** the pointer is released
- **THEN** the content continues from 30% to the next page, without jumping back first

#### Scenario: Jump by dots
- **GIVEN** a Carousel at Full showing page 1 of 5
- **WHEN** the user activates the dot for page 5
- **THEN** page 5 slides in from the end side across one page width, and only pages 4 to 5 are built afterwards

### Requirement: Drawer animates to its snap point
At Full, when a Drawer's snap point changes by keyboard, by `DrawerState.Snap`, or after a drag release, its height SHALL animate to the new snap height over 200 ms, continuing from the released height. While the handle is dragged, the height SHALL follow the pointer without animation. At Reduced and Off, the height SHALL change at once.

#### Scenario: Keyboard snap
- **GIVEN** an open Drawer at its first snap point, at Full
- **WHEN** the user focuses the handle and presses Up
- **THEN** the panel height is between the two snap heights partway through and arrives at 200 ms, and `OnSnap(1)` is called once
