# Spec Delta

## ADDED Requirements

### Requirement: The application loads API data independently
The WASM application SHALL render the localized guide and code while it fetches the component's API entries. A failed API request SHALL show a localized error and a retry action within the API section. Retrying SHALL preserve the current example and editor settings. A late response for an earlier page SHALL never replace the visible reference.

#### Scenario: Retry a failed API request
- **GIVEN** a visitor has edited the current example and the API request failed
- **WHEN** the visitor retries after the resource becomes available
- **THEN** the same page displays the API entries with the original edits intact

#### Scenario: A declaration changes
- **WHEN** an API signature, field description, zero value or declaration line changes and the site is rebuilt
- **THEN** the application shows the updated entry and links to the declaring file and line in both languages

## MODIFIED Requirements

### Requirement: Page header names the component and its category
The application SHALL show the component name as the only level-one page heading, the localized description below it and the localized category above it. Sections below SHALL use level-two headings, and API entries and Usage subsections SHALL use level-three headings.

#### Scenario: Heading outline
- **WHEN** the visitor opens a component in either language
- **THEN** the page shows its component name first in the heading hierarchy, followed by level-two headings for Live preview, Go code, Usage and API reference
- **AND** the example retains its own content within the preview

### Requirement: Component pages state browser-preview limits
Each component page SHALL show a localized note that the site and its examples run Go components on a browser canvas, where fonts and system input can differ from desktop behavior and native file dialogs and full screen reader support are unavailable.

#### Scenario: Note on every component page
- **WHEN** the visitor opens any component page in either language
- **THEN** the page shows the localized browser-preview note
