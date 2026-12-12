# Spec Delta

## MODIFIED Requirements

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
