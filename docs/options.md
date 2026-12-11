# Options and defaults

Use this page to look up how components take their options, how to restyle their parts, and their defaults. For a first introduction, start with the [component guide](README.md); each component's full behavior is on its own page.

| What you want to change | Where to look |
| --- | --- |
| Options that change while the app runs | [Options as a value or a function](#options-as-a-value-or-a-function) |
| A label that changes | [Labels](#labels) |
| Turn off a feature that is on by default, or set a value to 0 | [Unset, zero, and default values](#unset-zero-and-default-values) |
| The look of one part of a component | [Restyling parts with Slots](#restyling-parts-with-slots) |
| The default colour, size, variant or parts of every component of a kind | [Theme-wide defaults](#theme-wide-defaults) |
| Horizontal or vertical layout | [Orientation](#orientation) |
| Selection policies, search reset, and pagination | [Selection and pagination](#selection-and-pagination), [InputMenu values and search](#inputmenu-values-and-search) |
| Slider, tab, accordion, and overlay switches | [Common options by component](#common-options-by-component) |
| Keyboard and assistive technology limits | [Limitations](#limitations) |

## Options as a value or a function

A component's options parameter takes either its Options value or a function returning one. A value configures the component once. A function is followed: when a signal it reads changes, the component shows the options it now returns.

```go
saving := ui.NewSignal(false)

// Set once.
nui.Button(theme, "Cancel", nui.ButtonOptions{Variant: nui.Outline})

// Followed: the button turns busy and disabled while saving.
nui.Button(theme, "Save", func() nui.ButtonOptions {
	return nui.ButtonOptions{Loading: saving.Get()}
}).OnClick(func() { saving.Set(true) })
```

Following a function costs little and keeps what the user is doing:

- The function runs once for each change of what it reads, not once per part.
- A change of colour, variant, size, a flag or a message restyles the component in place: no element is made, and focus, drafts, selection, scroll position and open overlays stay.
- A change that adds, removes or replaces a part, such as an icon or a loading indicator, makes or removes only that part.
- Options changes never call the component's callbacks. Callbacks run only for the events that define them, and a handler always calls the latest callback.
- A zero `nui.XOptions{}` is the "no options" form; `nil` does not compile.

## Labels

Components that take a label or a title as a parameter accept a string, or a function, signal or memo returning one, and follow the latter. A string given directly is translated again when the app's language changes, as MyGo does for its own widgets.

```go
status := ui.NewSignal("Save")
nui.Button(theme, status, nui.ButtonOptions{})
```

## Unset, zero, and default values

A Go zero value is not always what a component uses: Pagination treats `PageSize: 0` as 10. Fields that must tell "unset" from an explicit `false` or `0` use `Optional[T]`.

| What you write | Meaning |
| --- | --- |
| Omit the field, or write `nui.Optional[T]{}` | Use the component's default |
| `nui.Set(false)` | Explicitly turn the option off |
| `nui.Set(0)` | Explicitly use 0; the field's range still applies |
| A plain bool, numeric, or enum field | Assign directly; check how the component treats the zero value |

For example, `CloseButton: nui.Set(false)` hides the Modal close button, and `SiblingCount: nui.Set(0)` shows no sibling pages, whereas `Siblings: 0` means the default of 2.

## Restyling parts with Slots

Every component with named parts takes a `Slots` map, from a part's slot to a MyGo style attribute, in its Options. The attribute applies over nui's look for that part. Slots a component does not have are ignored. Each component's page lists its slots.

```go
nui.Button(theme, "Delete", nui.ButtonOptions{
	Decoration: nui.Decoration{Slots: nui.Slots{
		nui.Root:  s.Of(s.Background(s.RGB(220, 38, 38)), s.Radius(0)),
		nui.Label: s.FontWeight(700),
	}},
})
```

How a slot combines with nui's look:

| The slot sets | Result |
| --- | --- |
| A constant, such as `s.Background(red)` | Wins at rest and in every state nui styles: hover, pressed, focus and so on |
| A value for a state, such as `s.Hover(s.Background(red))` | Used in that state; nui's look shows at rest |
| A value that changes: a function, signal or memo, `s.When`, `s.Dynamic`, or `Theme.Style` | Applies at rest and in the states the slot sets itself. In nui's own states, nui's look shows for the properties those states change, because MyGo applies only constants inside a state |
| Nothing for a property | nui's look for that property, in every state |

A slot changes only how a part looks and is laid out: the part keeps its role, accessible name, focus, keyboard handling and inherited disabled state. A slot that sets a colour still changes colour with nui's transition, unless motion is Off; a slot that sets its own transition replaces nui's for the properties it names.

Slots can follow the theme and the app's signals. A slot from the theme's tokens restyles the part when the appearance or the palette changes:

```go
nui.Button(theme, "Details", nui.ButtonOptions{
	Decoration: nui.Decoration{Slots: nui.Slots{
		nui.Root: theme.Style(func(t nui.Tokens) s.Attr { return s.Background(t.Elevated) }),
	}},
})
```

Slots given through an options function restyle the parts in place when they change.

## Theme-wide defaults

`Theme.WithComponent` derives a theme that gives every component of a kind shown with it a default colour, size, variant and slots. An option set on an instance still wins over the default, and the instance's slots apply over the theme's, property by property. A derived theme follows its parent's changes, such as the appearance.

```go
large := theme.WithComponent(nui.ComponentButton, nui.ComponentTheme{
	Size:  nui.LG,
	Slots: nui.Slots{nui.Root: s.Radius(0)},
})
nui.Button(large, "Large", nui.ButtonOptions{})
nui.Button(large, "Small", nui.ButtonOptions{Size: nui.XS})
```

## Frequently checked defaults

| Component | Defaults |
| --- | --- |
| Pagination | PageSize=10, Siblings=2, ShowEdges=false, ShowControls=true, Size=MD |
| Toggle / ToggleGroup | Inactive Neutral/Ghost, active Primary/Soft, MD. Groups: Horizontal, 4 DIP gap, RovingFocus and Loop true, PreventDeselect=false |
| InputTags / InputRating / Slider | AddOnPaste=false / Hoverable=false / Step=1 |
| SelectMenu | SearchInput=true; the query resets after a selection and after closing |
| Carousel / FileUpload | Arrows=false / Layout=UploadGrid; Dropzone, Interactive, FileDelete, and Preview true; PreviewHeight 320 DIP |
| Sidebar | Resizable=false; Collapsible, Toggle, and AutoClose true; 256 and 64 DIP wide |
| HeaderLayout / FooterColumns | Empty Title / 160 DIP minimum column width, 32 DIP gap |
| Popover / Toast | Dismissible=true / native close control, 5-second timeout |
| Listbox / Accordion | HighlightOnHover=true / Collapsible=true |
| Calendar / RangeCalendar | Primary, MD; native cell geometry and regional week starts. RangeCalendar Months=1 (maximum 3) |
| Tree / TreeMultiple | Primary, MD, 320 DIP; Nested=true, ExpandOnClick=true, SelectionToggle; expansion and selection in application signals/sets |
| ColorPicker | MD; Throttle 50 ms when unset, while the bound color updates immediately |
| InputDate / InputTime | Primary, Outline, MD. Date opens a single-month native calendar; time edits hours/minutes in the regional hour cycle |
| InputNumber | Step=1; StepSnapping, FocusOnChange, Increment, Decrement, and wheel changes on |

Use enum names such as `UploadLayoutDefault` rather than their underlying numbers.

## Orientation

Use `nui.Horizontal` and `nui.Vertical`. Components that default to vertical take an `Optional[Orientation]`, written `nui.Set(nui.Horizontal)`; plain `Orientation` fields are assigned directly. Some components also have a `Vertical` or `Horizontal` bool.

| Options | Field type and default | What changes |
| --- | --- | --- |
| FormFieldOptions | Optional; Vertical | The label above or beside the input |
| AlertOptions | Optional; Vertical | The actions below or beside the body |
| ListboxOptions | Optional; Vertical | A vertical list, or a horizontal one with a fixed ItemWidth |
| InputNumberOptions | Orientation; Horizontal | Buttons on either side, or stacked to the right |
| ToggleGroupOptions | Orientation; Horizontal | Button row or column and matching arrow keys |
| InputRatingOptions / RangeSliderOptions | Orientation; Horizontal | The direction of the stars or slider and its arrow keys |
| ProgressGroupOptions | Orientation; Horizontal | The track direction; vertical is 160 DIP tall |
| CarouselOptions | Orientation; Horizontal | Layout, dragging, and arrow keys together |

For example, `Orientation: nui.Set(nui.Horizontal)` on a FormField puts its label beside the input, and `Orientation: nui.Vertical` on a RangeSlider makes it a column with the up and down arrows.

Changing orientation keeps focus, drafts, and selections. Horizontal keys follow the writing direction in components that support RTL.

## Selection and pagination

### Single selection, multiple selection, and reselecting

| Component or option | Behavior |
| --- | --- |
| `Select(*ui.Signal[T])` / `SelectMultiple(*ui.Signal[[]T])` | One value or an ordered slice, reading [immutable reactive items](inputs.md#reactive-items-and-selection) and sharing SelectOptions/ComponentSelect styles |
| `ToggleGroup(*ui.Signal[T])` / `ToggleGroupMultiple(*SelectionState[T])` | Single deselection writes the zero value of `T` unless `PreventDeselect: true` (ignored by multiple). Arrows move focus without selecting; `RovingFocus` and `Loop` default true |
| `Tree(*ui.Signal[string])` / `TreeMultiple(*ui.Set[string])` | Independent choices; both take an expanded-key set. Choosing a parent never chooses descendants; applications own child loading |
| `SelectionToggle` | Listbox and Tree default: activating the current item again deselects it |
| `SelectionReplace` | Activating an item replaces the selection; SelectMenu always uses it for single selection |
| Multiple selection with replace | Shift+arrows, Home, and End extend a range; Ctrl/Cmd+A selects all available items |
| `CheckboxGroup.Max` | At the limit, unchecked items stay focusable but cannot be checked, and report read-only |

### SelectMenu search and reset

`SearchInput: nui.Set(false)` hides the search field, but its retained search term still filters; ExternalFilter or IgnoreFilter skip local filtering. `ResetSearchTermOnSelect` and `ResetSearchTermOnBlur` control clearing the query after a selection and after closing (by Escape, an outside click, or the app).

Selecting the current value again still closes the menu, resets the query, and fires OnSelect, but not OnChange. The clear button always clears the query; `ResetModelValueOnClear: nui.Set(false)` keeps the selection.

Listbox filters with Filter and FilterInput, SelectMenu with SearchInput and FilterInput. Both support SearchTerm, FilterFields, IgnoreFilter, and OnSearchTermChange, which ignores app assignments.

### Pagination siblings and appearance

`SiblingCount` takes precedence over the older `Siblings` and accepts 0–10. On page 5 of 10 with no siblings:

| Setting | Display |
| --- | --- |
| ShowEdges=true | `1 … 5 … 10` |
| ShowEdges=false | `5` |

Near the first or last page more pages show, and with few pages there is no ellipsis. ShowControls toggles the previous/next buttons. Size, Color, and Variant style the page buttons; ActiveColor and ActiveVariant the current page.

## Common options by component

### Sliders, tabs, and accordions

| Component | Common options and behavior |
| --- | --- |
| Slider / RangeSlider | PageUp/PageDown and Shift+arrows move 10 steps. OnChange reports live changes; OnCommit the end of a changing key press or drag |
| RangeSlider | Thumb identities stay fixed and stop at the configured gap. The tooltip shows each value |
| Tabs | ActivationMode defaults to ActivationAutomatic; with ActivationManual, arrows only move focus and Enter or Space activates |
| Accordion | Collapsible defaults to true; false in single mode stops the open item from closing on a second click. Multiple ignores it |
| Collapsible / Accordion | Disabled affects only headers. KeepMounted (false) keeps hidden content mounted |

### Overlays and notifications

| Component | Common options and behavior |
| --- | --- |
| Popover | Mode PopoverClick (default) or PopoverHover; OpenDelay and CloseDelay apply only in hover mode. In hover mode the pointer can cross the gap to the panel |
| Tooltip | Native hover/focus timing and placement; only Disabled, MaxWidth, Kbds and Slots remain. Use Popover for controlled opening or positioning |
| Modal / Slideover | CloseButton, Close, and CloseIcon configure the close button; `Transition: nui.Set(false)` skips the animation; OnClosePrevent reports blocked closes |
| Toast | One native action closes before OnAction; the native close button is always available. Common styling belongs to ToastViewport Slots |
| DropdownMenu / ContextMenu | Size MD and Loop false by default. Filter and SearchTerm enable filtering; MenuItem.Content configures a submenu |

## InputMenu values and search

### Choose what to store

| API / mode | Application state |
| --- | --- |
| InputMenu | Selected ID in `*ui.Signal[string]`; optional SearchTerm query signal |
| InputMenuMultiple | Ordered IDs in `*ui.Signal[[]string]`, shown as virtualized tags |
| InputMenuAutocomplete | Allows free text and fills a chosen suggestion's label; selection remains separate from query |

OnValuesChange reports user changes to the multiple selection; OnSelect reports the ID activated. Application assignments are silent.

### Local or external search

The default is case-insensitive substring matching on Label. FilterFields accepts label, description and value. ExternalFilter displays supplied options directly; applications own requests and stale-result rejection. Publishing a new item snapshot refreshes the open popup, preserving query and selection. Local pending searches cannot activate obsolete rows.

### Creating options

OnCreate adds an actionable row when nothing matches; CreateWhenAlways allows it whenever no option has the query as its ID. CreateAtTop moves it first. It reports the trimmed query without adding or selecting anything. The application publishes the resulting item snapshot.

### Opening and resetting

OpenOnClick/OpenOnFocus default false; typing, arrows and the trailing button open the panel. Loop defaults false and HighlightOnHover true. Open/SearchTerm signals are borrowed at mount.

ResetSearchTermOnSelect/ResetSearchTermOnBlur default true: a single selection restores its label and multiple selection clears the draft. Autocomplete fills the chosen label and retains free text on blur. Use InputMenuMultiple explicitly for multiple IDs; Mode no longer changes the selection type.

ResetModelValueOnClear defaults true and controls the clear button. Autocomplete clears the model on Clear. Deleting query text with the keyboard never clears selection. Read-only or disabled controls reject selection/tag edits. Native undo/redo updates the query without OnChange; see [compatibility](compatibility.md#undo-and-redo-notifications).

## Examples

The Gallery's **Props & behavior** page demonstrates loading, selection limits, tags, manual Tabs, search reset, pagination, overlays, and file previews, and the **Orientation** page orientation switching. See [Run the examples](../README.md#run-the-examples).

## Limitations

Slider and RangeSlider expose their value, range, and step to assistive technology, but do not report a vertical orientation. InputRating uses a single-focus slider role.

FormField associates labels only with this library's controls; associate custom MyGo controls yourself. Go options follow this library's API, so Nuxt Vue props cannot be copied directly. For platform, IME, and screen reader verification, see [Compatibility and known limitations](compatibility.md).
