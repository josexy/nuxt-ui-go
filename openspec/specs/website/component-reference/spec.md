# website/component-reference Specification

## Purpose

Defines the reading part of each component page: the page header, the Usage guide, the API reference with signatures and field tables, and the note about browser-preview limits. Visitors use it to learn how a component works and what its Go API accepts.

## Requirements

### Requirement: Page header names the component and its category
Each component page SHALL show the component name as its only level-one heading, the localized description below it, and the localized category above it. Sections below SHALL use level-two headings, and API entries and Usage subsections SHALL use level-three headings.

#### Scenario: Heading outline
- **WHEN** an outline tool lists a component page's headings
- **THEN** there is exactly one level-one heading, the component name, followed by level-two headings for Live preview, Go code, Usage and API reference

### Requirement: Usage guide uses readable documentation typography
The Usage section SHALL render the component's localized guide and, when present, a "Things to know" subsection. Paragraphs and lists SHALL be limited to a readable line length of at most about 75 characters. Lists SHALL show markers, inline code SHALL be visually distinct, and links SHALL use the primary color. Long inline code SHALL wrap rather than widen the page.

#### Scenario: Things to know
- **WHEN** a component has a non-empty note
- **THEN** the Usage section ends with a localized "Things to know" subsection containing it

#### Scenario: Long inline code wraps
- **WHEN** a guide paragraph contains a long inline Go identifier on a 360-pixel-wide viewport
- **THEN** the identifier wraps inside the paragraph and the page does not scroll horizontally

### Requirement: API entries show the signature and a source link
Each API entry SHALL show its name, a localized source link to the declaring file and line in the GitHub repository that opens in a new tab and is announced as opening a new tab, and its Go signature in a monospace block that scrolls within itself and can be focused and scrolled from the keyboard.

#### Scenario: Source link
- **WHEN** the visitor activates the source link of an API entry
- **THEN** the repository file opens at that entry's line in a new tab

#### Scenario: Long signature
- **WHEN** a signature is wider or taller than its block
- **THEN** the block scrolls within itself, and a keyboard user can focus it and scroll it with the arrow keys

### Requirement: API field tables explain types and Go zero values
When an API entry has fields, the page SHALL show a table with localized Field, Type and Description columns. Each Type cell SHALL also state the field's Go zero value, showing the localized "Unset" text for unset Optionals and the localized "Zero value of this type" text where no literal applies. On narrow viewports the table SHALL scroll horizontally within its own region.

#### Scenario: Unset Optional
- **WHEN** a field's zero value is an unset Optional
- **THEN** its Type cell shows the localized "Unset" text

#### Scenario: Narrow table
- **WHEN** a field table is wider than the viewport
- **THEN** the table scrolls horizontally within its region and the rest of the page does not

### Requirement: Component pages state browser-preview limits
Each component page SHALL show a localized note that the preview runs Go components in the browser, where fonts and system input can differ from desktop behavior and native file dialogs and full screen-reader support are not available.

#### Scenario: Note on every component page
- **WHEN** the visitor opens any component page in either language
- **THEN** the page shows the localized browser-preview note
