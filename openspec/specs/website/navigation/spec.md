# website/navigation Specification

## Purpose

Defines how visitors move around the component website: the header, component search, the categorized sidebar, mobile navigation, breadcrumbs, the section table of contents, previous and next links, language switching, the skip link and the footer.

## Requirements

### Requirement: Every page has a sticky header with global actions
Every page SHALL show a header that stays at the top while scrolling. It SHALL contain the brand linking to the overview page in the current language, a component search trigger, a language switch, the appearance control, and a link to the GitHub repository that opens in a new tab.

#### Scenario: Brand returns to the overview
- **GIVEN** the English Button page
- **WHEN** the visitor activates the brand
- **THEN** the English overview page at `/en` opens

#### Scenario: Header stays visible
- **WHEN** the visitor scrolls to the API reference of a long component page
- **THEN** the header remains visible at the top of the viewport

### Requirement: Component search opens from the keyboard and the header
The site SHALL open a component search dialog when the visitor presses Meta+K on macOS or Ctrl+K elsewhere, or activates the header search trigger. The trigger SHALL show the shortcut. Escape SHALL close the dialog and return focus to the element focused before it opened.

#### Scenario: Open with the shortcut
- **WHEN** the visitor presses Ctrl+K on Windows or Linux, or Meta+K on macOS, on any page
- **THEN** the search dialog opens with focus in its search field

#### Scenario: Close returns focus
- **GIVEN** the visitor opened search from the header trigger
- **WHEN** the visitor presses Escape
- **THEN** the dialog closes and focus returns to the header trigger

### Requirement: Search matches names and both languages' descriptions
Component search SHALL match a query, ignoring case, against component names and against both the Chinese and English descriptions, in either site language. Results SHALL be grouped by category in catalog order and show each component's name and description in the active language. Choosing a result SHALL open that component page in the active language.

#### Scenario: Chinese query on the English site
- **GIVEN** the English site
- **WHEN** the visitor searches for a word that appears only in a component's Chinese description
- **THEN** that component appears in the results with its English description

#### Scenario: Keyboard selection
- **WHEN** the visitor types `table`, moves to the Table result with the arrow keys and presses Enter
- **THEN** the Table page opens in the active language and the dialog closes

#### Scenario: No matches
- **WHEN** the query matches no component
- **THEN** the dialog shows a no-results message in the active language

### Requirement: Sidebar lists every component by category
On wide viewports, every page SHALL show a sidebar with a link to the overview page followed by every catalog component grouped under the five localized category headings (foundations, inputs, overlays, data, advanced), in catalog order. The link to the current page SHALL be marked as current for assistive technology and visually highlighted in the primary color.

#### Scenario: Current component is marked
- **WHEN** the visitor opens the Modal page
- **THEN** the Modal link has `aria-current="page"` and the primary highlight, and no other component link does

#### Scenario: Current link is visible on load
- **WHEN** the visitor opens a component listed near the end of the catalog
- **THEN** the sidebar is scrolled so that component's link is visible

### Requirement: Narrow viewports reach navigation through a menu
Below the sidebar breakpoint, the sidebar SHALL be hidden and the header SHALL show a menu button. The button SHALL open a navigation panel with the same overview link and categorized components, and SHALL state whether the panel is expanded. Choosing a link or pressing Escape SHALL close the panel; Escape SHALL return focus to the menu button.

#### Scenario: Navigate from the phone menu
- **GIVEN** a viewport 390 pixels wide on the Button page
- **WHEN** the visitor opens the menu and chooses Select
- **THEN** the Select page opens and the navigation panel is closed

#### Scenario: Escape closes the menu
- **GIVEN** the navigation panel is open
- **WHEN** the visitor presses Escape
- **THEN** the panel closes and focus returns to the menu button

### Requirement: Component pages show a breadcrumb
Each component page SHALL show a breadcrumb above its title: a link to the overview page labelled with the localized "Components" text, followed by the component's localized category.

#### Scenario: Breadcrumb for Button
- **WHEN** the visitor opens the Chinese Button page
- **THEN** the breadcrumb shows the localized "Components" link and the localized category of Button

### Requirement: Table of contents tracks the current section
On wide viewports each component page SHALL show an "On this page" list linking to Preview, Usage and API reference. Addresses ending in `#parameters` and `#code` SHALL keep working: they lead to the playground card, `#parameters` with its Preview tab and `#code` with its Code tab selected. The entry for the section currently in view SHALL be highlighted while scrolling. Following an entry SHALL place the section heading below the sticky header. On narrow viewports the list SHALL be available as a collapsible block above the content.

#### Scenario: Highlight follows scrolling
- **WHEN** the visitor scrolls from the preview down to the API reference
- **THEN** the highlighted entry moves from Preview through Usage to API reference

#### Scenario: Heading not hidden by the header
- **WHEN** the visitor follows the Usage entry
- **THEN** the Usage heading is fully visible below the sticky header

#### Scenario: Collapsed list on a phone
- **GIVEN** a viewport 390 pixels wide
- **WHEN** the visitor expands "On this page" and chooses API reference
- **THEN** the page moves to the API reference section

### Requirement: Component pages link to the previous and next component
Each component page SHALL end with links to the previous and next components in the order the sidebar lists them, crossing category boundaries, each showing the component's name and localized description. The first listed component SHALL have no previous link and the last SHALL have no next link.

#### Scenario: Middle of the list
- **WHEN** the visitor opens a component that is neither first nor last in the sidebar
- **THEN** the page ends with a previous link to the component listed before it and a next link to the one after it

#### Scenario: Across a category boundary
- **WHEN** the visitor opens the last component of one category
- **THEN** the next link leads to the first component of the following category

#### Scenario: First component
- **WHEN** the visitor opens the first component in the sidebar
- **THEN** only a next link is shown

### Requirement: Language switch keeps the current page
The language switch SHALL move between Chinese, which uses unprefixed routes, and English, which uses `/en` routes, and keep the visitor on the same page.

#### Scenario: Switch on a component page
- **GIVEN** the Chinese page `/components/tabs`
- **WHEN** the visitor switches to English
- **THEN** `/en/components/tabs` opens

#### Scenario: Switch on the overview
- **GIVEN** the English overview `/en`
- **WHEN** the visitor switches to Chinese
- **THEN** the Chinese overview `/` opens

### Requirement: A skip link leads to the main content
The first focusable element on every page SHALL be a skip link, labelled with localized "Skip to content" text and visible when focused, that moves focus to the main content.

#### Scenario: Skip the header and sidebar
- **WHEN** the visitor presses Tab once after a page loads and activates the focused link
- **THEN** keyboard focus moves to the start of the main content, past the header and sidebar

### Requirement: Footer shows credits, versions and the repository
Every page SHALL end with a footer that shows the localized credit line, the MyGo version pinned by the repository's `go.mod`, and a link to the GitHub repository.

#### Scenario: MyGo version comes from the build data
- **WHEN** the site is built after `go.mod` pins a different MyGo version
- **THEN** the footer shows the new version without any edit to website source or translations
