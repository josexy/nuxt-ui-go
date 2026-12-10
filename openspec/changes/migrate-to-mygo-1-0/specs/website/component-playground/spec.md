# Spec Delta

## ADDED Requirements

### Requirement: Parameter changes update the running preview
Changing a quick parameter or an All fields value SHALL update the running preview in place, keeping typed text, selections, open overlays and counters. Only a change to a parameter that the example's data setup uses SHALL rerun that setup, which replaces the example's collection but keeps the rest of its state.

#### Scenario: Count survives a colour change
- **GIVEN** the visitor clicked the Button preview three times
- **WHEN** the visitor changes the Button's colour quick parameter
- **THEN** the preview shows the new colour and still shows a count of three

#### Scenario: Typed text survives a structural change
- **GIVEN** the visitor typed text into the Input preview
- **WHEN** the visitor sets a leading icon through All fields
- **THEN** the preview shows the icon and still contains the typed text

### Requirement: All fields editor edits part slots as style properties
For an Options field of part slots, the All fields editor SHALL list the slots that the component has. For each slot it SHALL offer background, text colour, border colour and width, radius, horizontal and vertical padding, gap, font size, line height, weight, opacity and shadow. A slot with no property set SHALL be left out. The preview SHALL apply them, and the copyable code SHALL express them as MyGo style attributes for that slot.

#### Scenario: Set a slot background
- **GIVEN** the Button page
- **WHEN** the visitor sets the root slot's background to the Info colour in All fields
- **THEN** the preview's button background is Info, and the confirmed code sets the root slot's background in the Button's options

#### Scenario: Slots of the component only
- **WHEN** the visitor expands the slot field of the Switch page
- **THEN** it lists the Switch's slots and no slot that the Switch does not have

#### Scenario: Clearing the last property
- **GIVEN** a slot whose only property is a radius the visitor set
- **WHEN** the visitor resets that property
- **THEN** the slot disappears from the confirmed code and the preview uses nui's radius
