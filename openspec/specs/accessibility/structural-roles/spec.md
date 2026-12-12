# accessibility/structural-roles Specification

## Purpose
Defines the structural roles that app shell and tab components expose to assistive technology: landmarks for the main content, top bar and footer, and tab panels tied to their tabs, so screen reader users can navigate an app by region.

## Requirements

### Requirement: Main is the main landmark
The Main component SHALL be exposed to assistive technology as the window's main landmark.

#### Scenario: App shell with Main
- **WHEN** a window builds a Main around its page content
- **THEN** assistive technology reports one main landmark containing that content

### Requirement: Header is the banner landmark
The Header component SHALL be exposed as a banner landmark. Its title SHALL remain a level-1 heading inside the landmark.

#### Scenario: App shell with Header
- **WHEN** a window builds a Header with the title "Project"
- **THEN** assistive technology reports a banner landmark containing a level-1 heading "Project"

### Requirement: Footer is the content-info landmark
The Footer component SHALL be exposed as a content-information landmark.

#### Scenario: App shell with Footer
- **WHEN** a window builds a Footer with the text "All changes saved"
- **THEN** assistive technology reports a content-information landmark containing "All changes saved"

### Requirement: An app can opt a nested shell component out of its landmark role
An app SHALL be able to replace the landmark role of a Main, Header or Footer instance through the element the component returns, when the app makes it. The component's layout, styling, focus and children SHALL stay the same. Library examples that show several of these components in one window SHALL opt the extra instances out, so the window keeps at most one main, one banner and one content-information landmark.

#### Scenario: Preview inside an app shell
- **GIVEN** a window whose shell already has a Main, a Header and a Footer
- **WHEN** a preview makes another Header and replaces its role with a plain group
- **THEN** assistive technology reports exactly one banner landmark, and the preview's Header looks and lays out as before

#### Scenario: Gallery layout pages
- **WHEN** the Gallery shows its Header, Main and Footer examples
- **THEN** the window exposes at most one main, one banner and one content-information landmark

### Requirement: Tab content is a tab panel tied to its tab
Each rendered Tabs content area SHALL be exposed as a tab panel named after its tab's label. Each tab trigger SHALL identify the panel it controls whenever that panel is mounted. Panels kept mounted but hidden SHALL stay hidden from assistive technology. Focus and keyboard behavior of the panel SHALL be unchanged.

#### Scenario: Active tab panel
- **GIVEN** Tabs with items "Account" and "Password" and "Account" selected
- **WHEN** assistive technology inspects the content area
- **THEN** it reports a tab panel named "Account", and the "Account" tab reports that it controls that panel

#### Scenario: Keep-mounted inactive panel
- **GIVEN** Tabs with KeepMounted enabled and "Account" selected
- **WHEN** assistive technology lists the window's elements
- **THEN** the "Password" panel is not reported, and only the "Account" panel is

#### Scenario: Tabs without content
- **GIVEN** Tabs whose items have no content, or with content disabled
- **WHEN** assistive technology inspects the tabs
- **THEN** no tab panel is reported, and the tabs do not claim to control one
