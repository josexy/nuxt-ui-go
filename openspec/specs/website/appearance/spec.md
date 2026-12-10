# website/appearance Specification

## Purpose

Defines the component website's visual foundation: one theme for colors and surfaces in light and dark, the appearance preference, locale-aware built-in interface text, typography, focus visibility, reduced motion and responsive layout. Every page shares these rules.

## Requirements

### Requirement: One theme defines every site color
The site SHALL take every page surface, border, text and accent color from one theme definition: a green primary palette and a slate neutral palette, each with a light and a dark variant. No page region SHALL use a color outside this theme, except the live preview canvas and status colors such as error and success.

#### Scenario: Dark appearance covers every region
- **GIVEN** a component page in the light appearance
- **WHEN** the visitor switches to the dark appearance
- **THEN** the header, navigation, page body, playground card, code panel, API tables and footer all switch to dark surfaces, and no region keeps a light background

#### Scenario: Accent color matches the brand
- **WHEN** a visitor views the current navigation entry, primary buttons and links in either appearance
- **THEN** they use the green primary palette

### Requirement: Visitors choose System, Light or Dark appearance
The header SHALL offer three appearance choices: System, Light and Dark. System SHALL follow the operating system's color scheme and update when it changes. The choice SHALL persist across pages and reloads in the same browser.

#### Scenario: Explicit choice persists
- **WHEN** the visitor chooses Dark, opens another component page and reloads it
- **THEN** both pages render in the dark appearance and the control still shows Dark

#### Scenario: System follows the operating system
- **GIVEN** the appearance is System and the operating system uses a light scheme
- **WHEN** the operating system switches to a dark scheme
- **THEN** the site switches to the dark appearance without a reload

#### Scenario: Prerendered page does not flash the wrong appearance
- **GIVEN** a stored Dark preference
- **WHEN** a prerendered page loads
- **THEN** the first painted frame already uses dark surfaces

### Requirement: Built-in interface text follows the site language
Text the site's interface supplies on its own, such as search placeholders, empty-result messages, close and menu labels, and copy confirmations, SHALL appear in the active site language: Simplified Chinese on unprefixed routes and English on `/en` routes.

#### Scenario: Chinese search dialog
- **GIVEN** the Chinese site
- **WHEN** the visitor opens component search
- **THEN** its placeholder, empty-result message and close label are in Simplified Chinese

#### Scenario: Switching language updates built-in text
- **WHEN** the visitor switches from Chinese to English and opens component search
- **THEN** its built-in text is in English

### Requirement: Pages render without third-party font downloads
The site SHALL use system font stacks that include Chinese fonts for body text and a monospace stack for code, and SHALL NOT request fonts from external hosts.

#### Scenario: No external font requests
- **WHEN** a visitor loads the overview page and a component page with an empty cache
- **THEN** the browser makes no font requests to hosts other than the site's own origin

#### Scenario: Chinese text uses a CJK font
- **WHEN** the Chinese site renders on a system with a Chinese system font
- **THEN** Chinese text renders in that font and not in a fallback glyph box

### Requirement: Text meets contrast minimums in both appearances
Body text, secondary text, labels, placeholders that convey meaning, and control borders SHALL meet WCAG 2.2 AA contrast against their surfaces in both the light and dark appearances.

#### Scenario: Secondary text contrast
- **WHEN** secondary text such as descriptions, field hints and table type cells is measured against its surface
- **THEN** its contrast ratio is at least 4.5:1 in both appearances

#### Scenario: Control boundary contrast
- **WHEN** the border of a text input or select is measured against the surrounding surface
- **THEN** its contrast ratio is at least 3:1 in both appearances

### Requirement: Keyboard focus is always visible
Every interactive element SHALL show a visible focus indicator in the primary color when it receives keyboard focus, in both appearances, and the indicator SHALL NOT be clipped by its container.

#### Scenario: Tabbing through a component page
- **WHEN** a visitor presses Tab repeatedly from the top of a component page
- **THEN** each focused link, button, select, input, tab, code block and table scroller shows a visible focus indicator

### Requirement: Reduced motion disables non-essential animation
When the visitor's system requests reduced motion, the site SHALL scroll to anchors without smooth scrolling and SHALL open and close menus, dialogs and the mobile navigation without slide, fade or scale animation. Loading indicators MAY keep rotating.

#### Scenario: Anchor jump without smooth scroll
- **GIVEN** reduced motion is requested
- **WHEN** the visitor follows a table of contents link
- **THEN** the page jumps to the section without animated scrolling

#### Scenario: Search dialog without animation
- **GIVEN** reduced motion is requested
- **WHEN** the visitor opens and closes component search
- **THEN** the dialog appears and disappears without a transition

### Requirement: Pages fit narrow screens without horizontal page scrolling
Every page SHALL fit viewports 360 CSS pixels wide and wider without horizontal page scrolling. Code blocks, API signatures and tables that are wider than the viewport SHALL scroll horizontally within their own region.

#### Scenario: Component page on a phone-width viewport
- **WHEN** a component page with a wide API table loads in a viewport 360 pixels wide
- **THEN** the document does not scroll horizontally, and the table scrolls inside its own region

#### Scenario: Overview page on a phone-width viewport
- **WHEN** the overview page loads in a viewport 360 pixels wide
- **THEN** the hero, install command and catalog fit the width, and the install command scrolls or wraps inside its own block
