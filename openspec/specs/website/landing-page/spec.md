# website/landing-page Specification

## Purpose

Defines the component website's overview page: it introduces the library, shows how to install it, states what the site offers, and leads visitors into the categorized component catalog.

## Requirements

### Requirement: Hero introduces the library and leads to the components
The overview page SHALL open with a hero that shows the localized title and description, a primary action that opens the Button page in the active language, and a secondary action that opens the GitHub repository in a new tab.

#### Scenario: Primary action
- **GIVEN** the English overview page
- **WHEN** the visitor activates the primary hero action
- **THEN** `/en/components/button` opens

#### Scenario: Hero heading
- **WHEN** the overview page loads
- **THEN** its only level-one heading is the hero title

### Requirement: Install command can be copied
The overview page SHALL show the command `go get github.com/josexy/nuxt-ui-go/ui` in a code block with a copy button and the localized installation note. Copying SHALL place exactly that command on the clipboard and confirm it briefly. If clipboard access fails, the page SHALL show a localized failure message and the command SHALL remain selectable.

#### Scenario: Successful copy
- **WHEN** the visitor activates the copy button
- **THEN** the clipboard contains `go get github.com/josexy/nuxt-ui-go/ui` with no prompt character or trailing newline, and the button briefly shows a copied state

#### Scenario: Clipboard denied
- **GIVEN** the browser denies clipboard access
- **WHEN** the visitor activates the copy button
- **THEN** a localized message says copying failed and the command text can still be selected by hand

### Requirement: Feature highlights describe what the site actually provides
The overview page SHALL show a short set of localized feature highlights. Each highlight SHALL describe something the library or site actually provides, such as native Go components, live in-browser previews, editable Options fields and copyable Go code. No highlight SHALL claim that browser previews provide native file dialogs, system input methods or screen-reader support equal to the desktop.

#### Scenario: Highlights in both languages
- **WHEN** the visitor compares the Chinese and English overview pages
- **THEN** both show the same highlights, translated

### Requirement: Catalog lists every component by category
The overview page SHALL list every catalog component under the five localized category headings in sidebar order. Each heading SHALL show the number of components in that category. Each entry SHALL show the component name and localized description and SHALL link to the component page in the active language.

#### Scenario: Every component appears once
- **WHEN** the overview page loads
- **THEN** the number of catalog entries on the page equals the number of components in the catalog data, and each appears exactly once

#### Scenario: Entry links keep the language
- **GIVEN** the English overview page
- **WHEN** the visitor activates the Tabs entry
- **THEN** `/en/components/tabs` opens

#### Scenario: Catalog adapts to width
- **WHEN** the viewport narrows from desktop width to 360 pixels
- **THEN** catalog entries reflow from several columns to one column without horizontal page scrolling

### Requirement: Component counts come from the catalog data
Every component count on the overview page and in its page description SHALL be computed from the catalog data at build time and SHALL NOT be written into translation strings.

#### Scenario: Catalog grows
- **WHEN** a component is added to the catalog and the site is rebuilt
- **THEN** the overview page's total and category counts include it without any edit to translation files
