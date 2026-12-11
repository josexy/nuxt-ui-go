# Spec Delta

## MODIFIED Requirements

### Requirement: Three motion levels
Components SHALL follow the current theme's motion level: Off when disabled; Reduced when enabled and requested by theme or desktop; Full otherwise. Full SHALL remain the default for a zero AppConfig and the default light/dark themes. Reduced SHALL suppress spatial movement; nonspatial native fades or immediate changes SHALL be permitted.

#### Scenario: Default themes animate
- **GIVEN** a default AppConfig with no reduced-motion preference
- **WHEN** a Switch is toggled
- **THEN** its basic Full transition moves the thumb over successive frames

#### Scenario: System preference selects Reduced
- **GIVEN** a desktop requesting reduced motion
- **WHEN** a Popover opens
- **THEN** it appears at its final geometry, fading or appearing immediately without scaling

#### Scenario: Disabled wins over the preferences
- **GIVEN** disabled motion and a reduced-motion request
- **WHEN** a Popover opens
- **THEN** its first committed open frame shows its final appearance without an entrance animation

#### Scenario: Desktop preference changes while running
- **GIVEN** a mounted Switch at Full
- **WHEN** the desktop requests reduced motion and the user next toggles it
- **THEN** its thumb changes position immediately, its track may fade, and the component was not remounted

### Requirement: One app-wide switch turns animation off
AppConfig SHALL disable motion across both resolved appearances. Disabling motion in a subtree's tokens SHALL apply to components themed by that subtree. An appearance or palette change SHALL not silently re-enable motion.

#### Scenario: AppConfig switch covers both modes
- **GIVEN** system appearance following with animations disabled
- **WHEN** the system changes to dark and a Modal opens
- **THEN** the Modal uses the dark theme without an entrance animation

#### Scenario: A subtree can opt out
- **GIVEN** a Full window with a motion-disabled Themed subtree
- **WHEN** a Switch inside and one outside that subtree toggle
- **THEN** only the outside Switch animates its thumb

### Requirement: Off schedules no frames for motion
While Off, components SHALL start no transitions, poses, activity loops, autoplay or interpolated countdowns. State changes SHALL appear in the first committed frame. Already-running native transitions SHALL settle under the runtime-level switching contract; after settlement Off SHALL request no animation frames or work.

#### Scenario: Idle window at Off stays idle
- **GIVEN** an Off window showing loading indicators, Skeleton, Progress, Table, Marquee and an autoplay-configured Carousel
- **WHEN** two seconds pass with no input
- **THEN** no element is made, no binding runs and no frame is painted after initial settlement

#### Scenario: State changes show at once
- **GIVEN** a settled window at Off
- **WHEN** Tabs selection changes, Accordion opens and Modal closes
- **THEN** the first committed frame shows their new states without intermediate component animation

### Requirement: Switching levels at run time
Changing motion level SHALL affect subsequent state changes without remounting live components or losing focus, drafts or selection. An existing transition SHALL settle through supported native cancellation or completion and SHALL not restart disallowed motion. The contract SHALL not require the old transition deadline or exact intermediate pose.

#### Scenario: Turning animations off mid-transition
- **GIVEN** a Modal entering at Full with a focused editor holding a draft
- **WHEN** the application disables animation
- **THEN** the native transition settles without restarting motion, and the mounted editor retains its draft and focus
- **AND** no further component animation work remains after settlement

#### Scenario: Turning animations back on
- **GIVEN** an Off window with a closed Collapsible
- **WHEN** the application enables animation and opens it
- **THEN** the supported Full reveal transition runs normally

### Requirement: Component options cannot exceed the level
Supported Animate or Transition options SHALL disable their effect when false, but SHALL not enable animation at Off or spatial motion at Reduced. Explicit true SHALL use only the effect allowed by the current level and native capability.

#### Scenario: Explicit true at Off
- **GIVEN** an Off window with an explicitly animated Skeleton
- **WHEN** time advances
- **THEN** it does not pulse or request motion frames

#### Scenario: Explicit false at Full
- **GIVEN** a Full window with a Modal whose transition is explicitly disabled
- **WHEN** it opens and closes
- **THEN** each committed state appears without an enter/exit animation

#### Scenario: Explicit true at Reduced
- **GIVEN** reduced motion and a Modal with transition explicitly enabled
- **WHEN** it opens
- **THEN** it fades or appears immediately at its final geometry without scaling

### Requirement: Settled components request no frames
At every level, components whose effects have settled SHALL request no further animation frames or bindings, except for the continuous activity indicators permitted by the activity-indicator contract.

#### Scenario: Hovered button after its fade
- **GIVEN** a Full window with a hovered Button whose fade has settled
- **WHEN** time advances while the pointer stays still
- **THEN** the settled visual causes no bindings or painted frames
