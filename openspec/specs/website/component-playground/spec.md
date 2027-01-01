# website/component-playground Specification

## Purpose

Defines the interactive part of each component page: the palette toolbar, the live Go preview and its states, the quick parameters, the All fields editor, the event log and the synchronized code panel. Visitors use it to try a component and copy matching Go code.

## Requirements

### Requirement: Playground controls and preview share one card
Each component page SHALL show one bordered card, exposed as a region named "Preview". Its toolbar SHALL hold the Preview, Code and Full code tabs and the palette selectors. Below it, the selected tab SHALL sit beside the quick parameters, which carry the reset action, and the two SHALL stack when the card is too narrow for both. The event log, when present, and the collapsed All fields editor SHALL follow. The page SHALL NOT add standing instructions around these controls.

#### Scenario: Card structure
- **WHEN** a component page loads
- **THEN** the card shows the toolbar, the preview, the Parameters area with its reset action and the collapsed All fields disclosure

#### Scenario: Parameters stay in view
- **GIVEN** a viewport 1280 pixels wide
- **WHEN** the visitor changes a quick parameter
- **THEN** the preview or the code being changed is beside the parameter

#### Scenario: Narrow card
- **WHEN** the page is 360 pixels wide
- **THEN** the Parameters area appears below the preview without horizontal page scrolling

### Requirement: The preview is as tall as its example
The preview SHALL take the height of its content above a small minimum, and SHALL center a short example in the height of the parameters beside it. An example that fills its container SHALL fill that height.

#### Scenario: Short example
- **WHEN** the visitor opens the Modal page
- **THEN** the card is no taller than its parameters need, with no reserved blank area below the trigger

### Requirement: Palette selectors show every palette with a swatch
The toolbar SHALL offer a Primary selector listing every primary palette in the catalog data and a Neutral selector listing every neutral palette, each option showing the palette name and a color swatch. The palettes chosen SHALL apply to every component page for the rest of the browsing session.

#### Scenario: Swatches
- **WHEN** the visitor opens the Primary selector
- **THEN** every primary palette from the catalog data is listed with its name and a swatch of that palette's color

#### Scenario: Palette persists across pages
- **GIVEN** the visitor chose the `violet` primary palette on the Button page
- **WHEN** the visitor opens the Badge page
- **THEN** the Primary selector shows `violet` and the Badge preview uses it

### Requirement: The preview keeps its state across palette, appearance and language changes
Changing the primary or neutral palette, the site appearance or the site language SHALL update the running preview in place, without reloading it, and SHALL keep text typed into the preview, selections and counters.

#### Scenario: Typed text survives a language switch
- **GIVEN** the visitor typed text into the Input preview
- **WHEN** the visitor switches the site language
- **THEN** the preview shows the new language's built-in text and still contains the typed text

#### Scenario: Count survives a palette change
- **GIVEN** the visitor clicked the Button preview three times
- **WHEN** the visitor changes the primary palette
- **THEN** the preview uses the new palette and still shows a count of three

### Requirement: Reset restores the example
The reset action SHALL restore every quick parameter and All fields override to the example's initial settings and SHALL start a fresh example, discarding state held inside the preview.

#### Scenario: Reset after editing
- **GIVEN** the visitor changed two quick parameters and one All fields value and typed into the preview
- **WHEN** the visitor activates reset
- **THEN** all settings return to the example's initial values, no field shows a reset marker, and the preview starts fresh

### Requirement: Preview loading and failure states keep the layout stable
The preview SHALL appear together with the rest of the page. If the preview fails to load within the timeout or reports a fatal error, the site SHALL show a localized failure message and a retry action that reloads only the preview.

#### Scenario: Parameters hold their place beside a failed preview
- **GIVEN** the Parameters area beside the preview
- **WHEN** the preview fails or recovers
- **THEN** the Parameters area does not move vertically

#### Scenario: Retry after failure
- **GIVEN** the preview failed to load
- **WHEN** the visitor activates retry
- **THEN** only the preview reloads, and the visitor's settings and the rest of the page are unchanged

### Requirement: Invalid settings show an error and keep the last valid preview
When the preview rejects a configuration, the playground SHALL show the preview's error message as an alert inside the card and keep showing the last valid preview.

#### Scenario: Rejected value
- **WHEN** the visitor enters a value the preview rejects
- **THEN** an alert inside the playground card shows the error message, the preview still shows the last valid configuration, and copying stays disabled

### Requirement: Quick parameters use a control that fits each value
A component page SHALL show at most six quick parameters beside the preview, chosen in the catalog, and SHALL list the remaining ones in the All fields area, where search also finds them by key. Each quick parameter SHALL show its localized label once, followed by a control that fits its kind:
- a choice list for choices, with a localized "Use default setting" option where the example supports it;
- three choices (default, yes, no) for optional booleans;
- a switch for booleans;
- a number field honoring minimum, maximum and integer step for numbers;
- a text field limited to 500 characters for text.

#### Scenario: Optional boolean
- **WHEN** the visitor sets an optional boolean quick parameter to "No"
- **THEN** the preview receives an explicit `false`, distinct from "Use default setting"

#### Scenario: Remaining parameters
- **GIVEN** a component with more than six parameters
- **WHEN** the visitor opens All fields
- **THEN** every parameter that is not beside the preview is listed there and can be edited

#### Scenario: Number bounds
- **WHEN** the visitor tries to step an integer quick parameter below its minimum
- **THEN** the value stays at the minimum

#### Scenario: Accessible names
- **WHEN** a screen reader reaches any quick parameter control
- **THEN** it announces the parameter's localized label

### Requirement: Quick parameters reflect All fields overrides
When an All fields override sets the same field as a choice quick parameter to a value that is not among its choices, that quick parameter SHALL show a localized "Custom" state. Changing the quick parameter SHALL remove the override.

#### Scenario: Custom value from All fields
- **GIVEN** a component page with a choice quick parameter bound to an Options field
- **WHEN** the visitor sets that field in All fields to a value the quick parameter does not list
- **THEN** the quick parameter shows "Custom"

#### Scenario: Quick parameter replaces the override
- **GIVEN** a quick parameter showing "Custom"
- **WHEN** the visitor chooses one of its listed values
- **THEN** the All fields override for that field is removed and the preview uses the chosen value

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

#### Scenario: Drawer resizing
- **WHEN** a visitor opens the migrated Drawer page
- **THEN** the handle supports dragging and keyboard resizing, and the editor exposes the height limits
- **AND** the migration note explains the removal of snap points and configurable gesture thresholds

### Requirement: Event log shows recent callbacks
When the preview reports callback events, the playground SHALL show the five most recent events with their arguments, newest first, announce new events politely to assistive technology, and offer a localized Clear action.

#### Scenario: Events arrive
- **WHEN** the visitor triggers six callbacks in the preview
- **THEN** the event log lists the five most recent, newest first

### Requirement: Examples show values and results, not callback counts
Example previews SHALL show the current value or the result of an action in plain words. They SHALL NOT print how often callbacks ran. Visitors SHALL observe callbacks by setting them to record events in the All fields editor. The Button example MAY keep its click count, which demonstrates state kept by the app.

#### Scenario: Change a value
- **WHEN** the visitor selects Rust in the Select example
- **THEN** the preview shows "Selected: rust" without a number of changes

#### Scenario: Watch a callback
- **GIVEN** the Tabs example with `OnChange` set to record events
- **WHEN** the visitor selects Settings
- **THEN** the event log shows `TabsOptions.OnChange(settings)`

### Requirement: Code panel shows the snippet or the complete program
The playground card SHALL offer the component snippet as its Code tab and the complete program as its Full code tab, which the keyboard can switch with arrow keys. Switching tabs SHALL keep the example and its state. The code SHALL be syntax highlighted as Go in colors suited to the active appearance. When highlighting is unavailable, the code SHALL still appear as plain text.

#### Scenario: Switch tabs from the keyboard
- **GIVEN** focus on the Code tab
- **WHEN** the visitor presses the Right arrow key
- **THEN** the Full code tab is selected and the panel shows the complete program

#### Scenario: Return to the preview
- **GIVEN** a Button example clicked once
- **WHEN** the visitor opens the Code tab and returns to the Preview tab
- **THEN** the example still shows one click

#### Scenario: Highlighting follows the appearance
- **WHEN** the visitor switches between light and dark appearance
- **THEN** the code colors switch to the matching palette and stay readable on the panel surface

#### Scenario: Highlighter unavailable
- **GIVEN** the highlighting resources fail to load
- **WHEN** the code panel renders
- **THEN** the code appears as plain monospace text and can still be copied

### Requirement: Code shown and copied matches the confirmed preview
The code panel SHALL show the code for the configuration the preview last confirmed, or the default example before the first confirmation. While newer settings are unconfirmed, copying SHALL be disabled and the panel SHALL show a pending indicator and the localized explanation. Copying SHALL place exactly the displayed code on the clipboard, without line numbers or decorations, and confirm it briefly.

#### Scenario: Copy is paused while settings are pending
- **WHEN** the visitor changes a parameter and the preview has not yet confirmed it
- **THEN** the copy action is disabled and a pending indicator is visible

#### Scenario: Copy the confirmed code
- **GIVEN** the preview confirmed the current settings
- **WHEN** the visitor copies the Full code
- **THEN** the clipboard holds exactly the displayed program text and the copy action briefly shows a copied state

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
