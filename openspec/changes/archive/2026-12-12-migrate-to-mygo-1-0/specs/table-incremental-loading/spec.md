# Spec Delta

## MODIFIED Requirements

### Requirement: Scrolling near the end asks for more rows once
When the Table's `EndReached` callback is set and the user scrolls the Table so the last row is in view and the rows in view are within the Table's `NearEnd` rows of the end, the Table SHALL call EndReached once, after the frame is laid out, with the index of the last row in view. NearEnd 0 means the last row alone.

#### Scenario: User scrolls to the end
- **GIVEN** a Table of 40 rows, of which about 9 fit in view, with NearEnd 5 and EndReached set
- **WHEN** the user scrolls down until the last row is in view
- **THEN** EndReached is called exactly once, with the index of the last row in view

#### Scenario: Staying near the end
- **GIVEN** EndReached was just called
- **WHEN** the Table's options and theme change several times without the user scrolling
- **THEN** EndReached is not called again

### Requirement: Only the user's scrolling asks for more rows
EndReached SHALL NOT be called because the Table first appears, its options or theme change, it is resized, it is re-sorted, or rows are appended or replaced. It SHALL NOT be called for app-driven scrolling (scrolling to a row, revealing a row, or scrolling to the end). A Table whose rows do not fill it cannot be scrolled, so it SHALL NOT call EndReached.

#### Scenario: Appending a page
- **GIVEN** EndReached was called and the app appended 20 items to the signal the Table shows
- **WHEN** the next frames are painted without the user scrolling
- **THEN** EndReached is not called

#### Scenario: App scrolls to the end
- **GIVEN** a Table with EndReached set, scrolled to the top
- **WHEN** the app scrolls the Table to its end
- **THEN** the Table shows its end and EndReached is not called

#### Scenario: Short first page
- **GIVEN** a Table with EndReached set whose rows all fit in view
- **WHEN** it is shown and its options change
- **THEN** EndReached is not called
