# Spec Delta

## ADDED Requirements

### Requirement: Public addresses and browser history identify the visible page
The site SHALL support `/`, `/en`, `/components/{id}` and `/en/components/{id}` relative to the deployment base, with or without a trailing slash. The section fragments `#preview`, `#parameters`, `#code`, `#usage` and `#api` SHALL keep their meanings. The address, title, document language, current navigation entry and visible content SHALL agree after direct entry, navigation, history traversal and refresh.

#### Scenario: Follow a shared section link
- **WHEN** a visitor directly opens or refreshes `/nuxt-ui-go/en/components/table/#api`
- **THEN** the English Table page opens with its API heading visible below the header
- **AND** the page title identifies Table and the document language is English

#### Scenario: Traverse history once per navigation
- **GIVEN** a visitor follows a link from Button to Input, then chooses Usage in the table of contents
- **WHEN** the visitor goes back twice and then forward twice
- **THEN** the sequence is Input, Button, Input and Input at Usage
- **AND** passive scrolling, reselecting the same target and history restoration add no duplicate entries

#### Scenario: Unknown component
- **WHEN** a visitor opens an unknown component ID
- **THEN** the result indicates that the page was not found and does not show another component under that address
- **AND** the visitor can return to the directory under the configured base

## MODIFIED Requirements

### Requirement: Component search opens from the keyboard and the header
The interactive site SHALL open component search from the header or Meta+K on macOS and Ctrl+K elsewhere. A modal, an active input method composition or a focused example handling that key SHALL take precedence. The trigger SHALL show the shortcut. Escape SHALL close the dialog and return focus to the element focused before it opened.

#### Scenario: Open with the shortcut
- **WHEN** the visitor presses Ctrl+K on Windows or Linux, or Meta+K on macOS, on any interactive page with the site shortcut available
- **THEN** the search dialog opens with focus in its search field

#### Scenario: Close returns focus
- **GIVEN** the visitor opened search from the header trigger
- **WHEN** the visitor presses Escape
- **THEN** the dialog closes and focus returns to the header trigger

#### Scenario: The example has keyboard priority
- **GIVEN** an example modal is open or a focused example has enabled its own matching shortcut
- **WHEN** the visitor presses the search shortcut
- **THEN** no site search opens over the example and the key is handled at most once
- **AND** when focus returns to the page the header trigger and the site shortcut work again

#### Scenario: Composition remains in the editor
- **WHEN** a visitor uses the shortcut during active input method composition
- **THEN** site search stays closed and the editor retains focus

### Requirement: Sidebar lists every component by category
On wide viewports, every interactive page SHALL show a sidebar with a link to the overview page followed by every catalog component grouped under the five localized category headings (foundations, inputs, overlays, data, advanced), in catalog order. The current entry SHALL be highlighted in the primary color and identified to assistive technology.

#### Scenario: Current component is marked
- **WHEN** the visitor opens the Modal page
- **THEN** only Modal is highlighted and identified as current in the interactive directory
- **AND** the browser's current-page indicator identifies Modal

#### Scenario: Current link is visible on load
- **WHEN** the visitor opens a component listed near the end of the catalog
- **THEN** the sidebar is scrolled so that component's link is visible

#### Scenario: Current page changes with history
- **WHEN** the visitor returns from Input to Button using browser Back
- **THEN** Button is the sole current entry and the browser announces the updated page

### Requirement: Language switch keeps the current page
The language switch SHALL move between Chinese, which uses unprefixed routes, and English, which uses `/en` routes, and keep the visitor on the same page and section under the configured base path. A language-only change in the interactive site SHALL preserve the mounted example and the current editor configuration.

#### Scenario: Switch on a component page
- **GIVEN** the Chinese page `/components/tabs`
- **WHEN** the visitor switches to English
- **THEN** `/en/components/tabs` opens

#### Scenario: Switch on the overview
- **GIVEN** the English overview `/en`
- **WHEN** the visitor switches to Chinese
- **THEN** the Chinese overview `/` opens

#### Scenario: Keep the current section and draft
- **GIVEN** a visitor entered text in the Input preview and followed the link to `#code`
- **WHEN** the visitor switches from Chinese to English under `/nuxt-ui-go/`
- **THEN** the current address is `/nuxt-ui-go/en/components/input#code` with an optional slash before the fragment
- **AND** the English code section is in view and the text in the preview is unchanged
