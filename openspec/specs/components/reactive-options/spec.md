# components/reactive-options Specification

## Purpose

Defines how NuxtUI Go components take their options and labels in MyGo's run-once model: as values set once or as functions the component follows. It also defines what following a change does to the component's elements, state and callbacks.

## Requirements

### Requirement: Options are a value or a function
Every component that takes Options SHALL accept a value or function returning it in the same parameter. Values configure once; functions SHALL be followed. Popover's documented native creation-time positioning SHALL apply on its next opening or explicit keyed remount. Ordinary presentation, Disabled and Dismissible options SHALL remain reactive.

#### Scenario: Static options
- **GIVEN** `nui.Button(theme, "Save", nui.ButtonOptions{Variant: nui.Outline})`
- **WHEN** the window appears
- **THEN** the button is drawn as an outline button

#### Scenario: Options that follow app state
- **GIVEN** a Button whose options function returns `Loading: saving.Get()`
- **WHEN** the app sets `saving` to true
- **THEN** the button becomes disabled, reports itself busy, and shows its loading icon

### Requirement: Labels are a value or a function
Components that take a label or a title as a parameter SHALL accept a string, or a function, signal or memo returning one, and SHALL follow the latter. A string given directly SHALL be re-translated when the app's language changes, as MyGo does for its own widgets.

#### Scenario: Label follows a signal
- **GIVEN** a Button whose label is a signal holding "Save"
- **WHEN** the app sets it to "Saving"
- **THEN** the button shows "Saving" and its accessible name is "Saving", and the button is not made anew

### Requirement: Option changes update in place
A change of options that does not change a component's structure SHALL update the component without making new elements. Examples are a colour, a variant, a size, a disabled or invalid flag, a description or an error message. Focus, drafts, selection, scroll position and open overlays inside the component SHALL be kept.

#### Scenario: Invalid flag on a focused field
- **GIVEN** a focused Input holding a draft, whose options function returns `Invalid: invalid.Get()`
- **WHEN** the app sets `invalid` to true
- **THEN** the Input shows its invalid look and is reported invalid, keeps focus and the draft, and no element is made

### Requirement: Structural option changes remake only the affected part
When an option change adds, removes or replaces a part, for example an icon, a loading indicator, a header or a footer, the component SHALL make or remove only that part. The rest of the component SHALL keep its elements and state.

#### Scenario: Loading icon appears
- **GIVEN** a Button with a label and no leading icon
- **WHEN** its options start returning `Loading: true`
- **THEN** exactly one element is made, the loading icon, and the label element is kept

### Requirement: Following options never re-runs callbacks
A component SHALL NOT call any of its callbacks because its options, its label or its theme changed. The callbacks covered include `OnChange`, `OnClose`, `OnSelect` and `OnActivate`. Callbacks SHALL run only for the events that define them.

#### Scenario: Re-evaluated options
- **GIVEN** a Select with an `OnChange` callback whose options function reads a signal
- **WHEN** that signal changes ten times
- **THEN** `OnChange` is not called

### Requirement: Content callbacks run once per mount
Callbacks that make a component's content, such as a Modal's content, header and footer, a Card's body or a Table's cells, SHALL run once each time that content is mounted. They SHALL NOT run on every change. Content that depends on changing state SHALL follow it through bindings or MyGo's `Show`, `For` and `DynamicOn`.

#### Scenario: Modal content made once per opening
- **GIVEN** a Modal whose content callback counts its calls
- **WHEN** the Modal is opened, its title option changes three times, and it is closed and opened again
- **THEN** the content callback has run exactly twice

### Requirement: Popover native configuration has an explicit lifetime boundary
Popover SHALL borrow one mounted anchor and choose Placement, Offset and MatchAnchor for each opening. Same-anchor geometry and bound presentation SHALL preserve mounted editor state. Applying different native positioning or replacing the anchor SHALL use close/reopen or explicit keyed remount. Application-owned signals SHALL survive; local focus, selection and scroll may reset. Documentation and editors SHALL distinguish these lifetimes.

#### Scenario: Position changes on the next opening
- **GIVEN** an open Popover with a focused editor and bound placement options
- **WHEN** the app changes Placement or Offset without closing
- **THEN** the current native layer and editor remain mounted
- **AND** the next opening uses the latest configuration and the current app-owned draft

#### Scenario: Move the same anchor
- **WHEN** a still-mounted anchor moves or resizes while its Popover is open
- **THEN** the popup follows that geometry without remounting its editor or losing selection and focus
