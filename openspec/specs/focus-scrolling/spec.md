# focus-scrolling Specification

## Purpose
Defines how components that move keyboard focus on the user's behalf scroll the surrounding scroll containers, so focus stays visible after keyboard navigation and validation without jumping the view when the target is already visible.

## Requirements

### Requirement: Keyboard-driven focus moves keep the focused control visible
When a component moves focus in response to a key press (roving focus in Tabs, NavigationMenu, DropdownMenu, Tree, Stepper, date and time segments, PinInput, and the Splitter or Sidebar resize handles), the scroll containers around the newly focused control SHALL scroll by the smallest amount that shows it.

#### Scenario: Tab triggers in a narrow horizontal ScrollArea
- **GIVEN** Tabs with ten items inside a horizontal ScrollArea that shows only the first four triggers, with focus on the fourth
- **WHEN** the user presses the Right arrow key
- **THEN** the fifth trigger receives focus and the ScrollArea scrolls just enough to show it

#### Scenario: Already-visible target does not scroll
- **GIVEN** Tabs whose triggers all fit in their ScrollArea
- **WHEN** the user moves focus between triggers with the arrow keys
- **THEN** the ScrollArea's offset does not change

### Requirement: Form validation focuses and reveals the first invalid field
When a Form submission fails validation, the Form SHALL focus the first invalid field and scroll the surrounding containers just enough to show it.

#### Scenario: Invalid field below the fold
- **GIVEN** a Form inside a vertical ScrollArea scrolled to the top, whose only invalid field is out of view below
- **WHEN** the user submits the Form
- **THEN** the invalid field receives focus and is scrolled into view

### Requirement: Focus returned from overlays does not move visible content
When Modal, Slideover, Drawer, Popover, DropdownMenu, ContextMenu or a collapsible Sidebar closes and returns focus to its trigger or configured return target, a scroll container whose return target is already fully visible SHALL keep its offset.

#### Scenario: Closing a Modal opened from a visible button
- **GIVEN** a button inside a ScrollArea scrolled to offset 200, with the button fully visible, that opened a Modal
- **WHEN** the user closes the Modal with Escape
- **THEN** focus returns to the button and the ScrollArea's offset is still 200

#### Scenario: Closing a DropdownMenu with Escape
- **GIVEN** an open DropdownMenu whose trigger is fully visible inside a ScrollArea
- **WHEN** the user presses Escape
- **THEN** focus returns to the trigger and the ScrollArea does not scroll

### Requirement: Focus a component keeps does not fight user scrolling
A component that keeps focus on one of its controls while its options, its theme or its bound values change (for example a field returning focus to its inner input, or a Listbox keeping focus on its list) SHALL NOT scroll any container because of those changes after focus first arrives. Scrolling done by the user while focus stays put SHALL be preserved.

#### Scenario: User scrolls away from a focused input
- **GIVEN** a focused Input inside a vertical ScrollArea
- **WHEN** the user scrolls the ScrollArea until the Input is out of view, and the Input's options, the theme and the Input's bound value then change
- **THEN** the ScrollArea stays where the user scrolled it, and the Input keeps focus

#### Scenario: Pointer press does not scroll
- **GIVEN** a partially visible control inside a ScrollArea
- **WHEN** the user presses the pointer on the visible part of the control and the component focuses it
- **THEN** the ScrollArea does not scroll while the button is held
