# popup-placement Specification

## Purpose

Keeps nui's anchored popups usable in any window size: a menu, select list or popover opened from a trigger stays inside the window, does not cover its trigger, and lets the user reach every entry it holds.

## Requirements

### Requirement: An anchored popup stays inside the window
The panels of DropdownMenu, ContextMenu, Select, SelectMenu, InputMenu and Popover SHALL lie entirely inside the window, apart from the window's edge margin, whatever the height of their content.

#### Scenario: Long menu in a short window
- **GIVEN** a 400×240-DIP window with a DropdownMenu of 20 items whose trigger is 20 DIPs from the top
- **WHEN** the user opens the menu
- **THEN** the panel's bottom edge is inside the window

#### Scenario: Long list from a select
- **GIVEN** the same window with a Select, a SelectMenu and an InputMenu of 20 options each, with the trigger 90 DIPs from the top
- **WHEN** the user opens each popup
- **THEN** its panel's bottom edge is inside the window

#### Scenario: Tall popover content
- **GIVEN** the same window with a Popover whose content is 12 lines of 24 DIPs
- **WHEN** the user opens the Popover from a trigger 20 DIPs from the top, and again from one 170 DIPs from the top
- **THEN** each time the panel is entirely inside the window

### Requirement: A popup that opens above or below its trigger fits the room on that side
A panel placed above or below its trigger SHALL be no taller than the space between the trigger and the window edge on the side it opens, less its offset from the trigger, and SHALL NOT cover the trigger.

#### Scenario: Trigger near the bottom
- **GIVEN** a 400×240-DIP window with a DropdownMenu of 20 items whose trigger is 170 DIPs from the top
- **WHEN** the user opens the menu
- **THEN** the panel opens above the trigger, ends above the trigger's top edge, and its first item is fully visible

#### Scenario: Popover above its trigger shows its start
- **GIVEN** a Popover of 12 lines of 24 DIPs whose trigger is 170 DIPs from the top of a 240-DIP window
- **WHEN** the user opens it
- **THEN** the panel ends above the trigger and the first line is fully visible inside the panel

### Requirement: Every entry of a list popup can be scrolled into view
When a list popup holds more entries than its panel shows, the user SHALL be able to scroll its list until the last entry is fully visible inside the panel and the window. This applies to DropdownMenu with and without its filter field, ContextMenu, Select, SelectMenu and InputMenu.

#### Scenario: Scroll to the last menu item
- **GIVEN** an open DropdownMenu of 20 items in a 400×240-DIP window
- **WHEN** the user scrolls its list to the end
- **THEN** the last item is fully visible inside the panel and the window

#### Scenario: Scroll to the last option of an InputMenu
- **GIVEN** an open InputMenu of 20 options in a 400×240-DIP window, with its field 90 DIPs from the top
- **WHEN** the user scrolls its list to the end
- **THEN** the last option is fully visible inside the panel and the window

#### Scenario: Filtered menu
- **GIVEN** an open DropdownMenu with its filter field and 20 items in a 400×240-DIP window
- **WHEN** the user scrolls its list to the end
- **THEN** the filter field stays visible and the last item is fully visible

#### Scenario: Context menu
- **GIVEN** a ContextMenu of 20 items opened by a right click 150 DIPs from the top of a 400×240-DIP window
- **WHEN** the user scrolls its list to the end
- **THEN** the last item is fully visible inside the window

### Requirement: A popup that fits keeps its size
A popup whose content is shorter than both its MaxHeight and the room on the side it opens SHALL keep its content's height, and MaxHeight SHALL still limit a popup in a window with more room.

#### Scenario: Short menu
- **GIVEN** a DropdownMenu of 3 items in a 500×400-DIP window
- **WHEN** the user opens it
- **THEN** the panel is as tall as its 3 rows and its padding, and none of them scrolls

#### Scenario: MaxHeight in a tall window
- **GIVEN** a Select of 40 options with its default MaxHeight in a 500×800-DIP window, with the trigger 20 DIPs from the top
- **WHEN** the user opens it
- **THEN** the panel is no taller than its MaxHeight
