# Spec Delta

## MODIFIED Requirements

### Requirement: Tabs indicator styling keeps applying
The Indicator slot, theme-wide slot styles and instance `Slots` SHALL still style the indicator surface for both variants. An app's Trigger background override SHALL still win over the default pill surface.

#### Scenario: Instance Indicator background
- **GIVEN** pill Tabs whose `Slots[nui.Indicator]` sets the background to Info
- **WHEN** the active tab changes
- **THEN** the sliding indicator is drawn in Info throughout and at rest

### Requirement: Carousel slides between pages
At Full, changing the Carousel's page by arrows, keys, dots, autoplay or a drag release SHALL slide the content to the new page over 200 ms in the direction of travel. The direction follows orientation and writing direction. A drag release SHALL continue from where the content was released. At Reduced and Off, the new page SHALL show at once.

#### Scenario: Next arrow
- **GIVEN** a horizontal Carousel at Full showing page 1
- **WHEN** the user activates Next
- **THEN** midway, page 1 is partly off the start side and page 2 partly in from the end side, and `OnChange(1)` is called once

#### Scenario: Release after a short drag
- **GIVEN** a Carousel at Full dragged 30% toward the next page
- **WHEN** the pointer is released
- **THEN** the content continues from 30% to the next page, without jumping back first

#### Scenario: Jump by dots
- **GIVEN** a Carousel at Full showing page 1 of 5
- **WHEN** the user activates the dot for page 5
- **THEN** page 5 slides in from the end side across one page width, and only pages 4 and 5 are mounted afterwards
