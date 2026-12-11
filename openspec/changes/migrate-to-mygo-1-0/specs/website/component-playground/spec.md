# Spec Delta

## MODIFIED Requirements

### Requirement: All fields editor exposes every Options field
The collapsed-by-default All fields area SHALL provide discoverable reference coverage for every bound public Options field, grouped by binding with accurate counts and search. Only declared supported fields SHALL require interactive editors. Complex callbacks, reactive/native objects and unsupported nested structures SHALL be identified as reference/example-only with localized guidance, rather than nonfunctional controls.

#### Scenario: Filter nested fields
- **WHEN** a visitor searches for a documented nested field
- **THEN** its relevant parent group and reference or supported editor are shown
- **AND** unrelated groups are hidden without implying that every nested value is interactively editable

#### Scenario: Complex field without an editor
- **WHEN** a visitor opens a callback or native state field
- **THEN** its API reference and Go configuration guidance remain available
- **AND** the page explains that it is configured in application code instead of presenting an ignored control

### Requirement: All fields editor distinguishes unset, null, false and zero
For supported editable fields, All fields SHALL distinguish unset, explicit null/None where valid, false and zero. Only actual overrides SHALL have reset controls. Reset SHALL remove the override. Values a field cannot accept SHALL report a configuration error rather than silently falling back or copying misleading code.

#### Scenario: Explicit false is kept
- **WHEN** a visitor explicitly sets an editable optional boolean to false
- **THEN** it has a reset control and the preview receives false rather than the default

#### Scenario: Reset a single field
- **WHEN** a visitor resets one override
- **THEN** it returns to the example setting while other overrides remain

### Requirement: Fields that do not apply are disabled with a reason
An interactive field whose applicability depends on another setting SHALL be disabled with a localized condition until it applies. A field without interactive editor support SHALL instead be identified as reference/example-only. Removed component options SHALL not appear as supported fields.

#### Scenario: Conditional field
- **WHEN** an editable field's mode condition is unmet
- **THEN** its controls are disabled and explain the condition

#### Scenario: Removed Drawer gesture option
- **WHEN** a visitor opens the migrated Drawer page
- **THEN** snap and drag options are absent from the supported editor and API fields
- **AND** the migration note explains their removal and supported open/close alternative

## ADDED Requirements

### Requirement: Parameter changes update the running preview
Changing a supported quick parameter or field override SHALL update the running preview in place, retaining unrelated text, selection, open overlays and counters. Data-setup changes SHALL replace only their keyed setup. Reset SHALL intentionally start fresh. Closing and reopening an overlay SHALL follow its documented native content lifetime rather than retain a previous opening's local state.

#### Scenario: Count survives a colour change
- **GIVEN** a Button preview clicked three times
- **WHEN** its color quick parameter changes
- **THEN** it uses the new color and keeps the count of three

#### Scenario: Typed text survives a structural change
- **GIVEN** an Input preview containing typed text
- **WHEN** a supported leading-icon field is changed
- **THEN** it shows the icon and retains the editor and text

### Requirement: All fields editor edits part slots as style properties
For a supported part-slots field, the editor SHALL list that component's slots and offer background, text color, border color/width, radius, padding, gap, font size, line height, weight, opacity and shadow. Empty slots SHALL be omitted. Preview and copied code SHALL express the same supported style properties without exposing arbitrary native style callbacks as editable data.

#### Scenario: Set a slot background
- **GIVEN** the Button page
- **WHEN** the root slot background is set to Info
- **THEN** the preview and confirmed copied options use Info for that slot

#### Scenario: Slots of the component only
- **WHEN** a visitor expands Switch slot editing
- **THEN** only Switch slots are listed

#### Scenario: Clearing the last property
- **GIVEN** a slot with only an overridden radius
- **WHEN** that property is reset
- **THEN** the slot is absent from confirmed copied code and the preview uses its default radius
