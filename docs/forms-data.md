# Forms, dates, and data components

This page covers form validation, specialized inputs, dates and times, and lists, tables, and trees. For ordinary text input, field labels, and dropdown selects, see [Inputs, selection, and fields](inputs.md).

| Task | Component |
| --- | --- |
| Validate and submit several fields | [Form](#form) |
| Enter numbers, tags, codes, or ratings | [Specialized inputs](#numbers-tags-pins-and-ratings) |
| Search and select list items, including remote search | [Listbox, SelectMenu, QueryState](#listbox-selectmenu-and-async-search) |
| Enter a date, time, or color | [Dates and times](#calendar-inputdate-and-inputtime), [ColorPicker](#colorpicker) |
| Show a sortable table or hierarchical data | [Table](#table), [Tree](#tree) |

## Lifecycle and themes

Keep values and component state per window, do not recreate them on every build, and do not copy a state a component has used. Never keep Elements or Contexts in the model or in background tasks.

FormTicket, QueryTicket, and TreeTicket identify async work. Return each result to the state that issued the ticket; stale or cancelled results are rejected. Background work should use only data snapshots and return to the UI thread through `Window.Update`. Cancel business tasks when the window closes.

InputNumber, InputDate, and InputTime share Input's sizes, variants, colors, read-only and disabled states, icons, and error settings. Styles are listed in the [style part index](#style-part-index).

## Form

### Register fields and submit

Form manages validation, error display, and focusing the first invalid field. FormState records each field's initial value, Dirty and Touched state, visibility, error, and Handle.

Register a field through FormField's Name and Value. Name must be non-empty and unique within the form, and Value is a string your app converts explicitly.

```go
// form nui.FormState and name string are stored in the window model.
nui.Form(c, theme, &form, nui.FormOptions{
    Validate: func(values nui.FormValues) nui.FormErrors {
        if values["name"] == "" {
            return nui.FormErrors{"name": "Enter a name"}
        }
        return nil
    },
    OnSubmit: func(values nui.FormValues) { save(values["name"]) },
}, func(inner nui.Theme) {
    nui.FormField(c, inner, nui.FormFieldOptions{
        Name: "name",
        Value: name,
        Label: "Name",
        Required: true,
    }, func(field nui.Theme) {
        nui.Input(c, field, &name, nui.InputOptions{})
    })
    nui.Button(c, inner, "Save", nui.ButtonOptions{}).OnClick(form.Submit)
})
```

FormValues and FormErrors are `map[string]string` types, so cross-field validation reads Values directly. Your app provides `save`; run slow saves in the background.

An invalid submission calls `OnError` once and a valid one `OnSubmit` once, each with its own snapshot. Errors for unregistered names also block submission; read them with `form.Errors()` to show global errors. Explicit Validate, SetErrors, and CompleteAsync calls trigger neither callback.

### Validating, hiding, and resetting

| Action or state | Behavior |
| --- | --- |
| First registration | The current value becomes the initial value for Dirty |
| Blur or `Touch(name)` | Marks the field Touched |
| `Submit()` / `Validate(...)` | Validates, marks fields Touched, and focuses the first invalid field |
| Hidden or disabled field | Keeps its state but is left out of Values, validation, and error focus |
| `Reset()` | Cancels pending work, clears errors and interaction state, and takes the next build's values as the new baseline. It does not change your data |
| `Errors()` / `SetErrors(errors)` / `ClearErrors(names...)` | Read a copy of, replace, or clear validation errors |

Validation runs on Submit or an explicit Validate, not on every keystroke. An invalid number, date, or other draft always blocks submission, so a stale value is never submitted.

To restore initial values, restore your bound data first and then reset the form. Dirty clears when a synchronous OnSubmit returns without starting async work, or when CompleteAsync succeeds. Nested Forms are independent; your app coordinates them.

### Async validation

1. On the UI thread, call `ticket := form.BeginAsync()` to snapshot the fields.
2. The background task reads only `ticket.Values`.
3. In `Window.Update`, call `form.CompleteAsync(ticket, errors)`.
4. A true result means the result is current and has no errors; your app then saves.

A change to a field, its draft, or its visibility invalidates the ticket, as do Cancel, Validate, SetErrors, ClearErrors, Reset, and a new request. `Cancel()` only makes the form reject old results; cancel the actual I/O yourself. Call Cancel before unmounting the form or closing the window.

`LoadingAuto` defaults to true: after BeginAsync, controls inside the form are disabled. With `LoadingAuto: nui.Set(false)`, editing stays possible and invalidates the ticket. Repeated Submit calls are ignored while waiting. Put cancel buttons outside the Form.

Built-in inputs are associated with the field Handle automatically. For a custom control, bind `form.Field(name).Handle` to its focusable element. There is no HTML form submission, schema conversion, or automatic debounced validation.

The settings example's **Project setup** shows step-by-step registration, conditional fields, cross-field validation, error focus, and a cancellable submission.

## Numbers, tags, PINs, and ratings

### InputNumber

InputNumber binds an `*Optional[float64]` and keeps its draft in a separate NumberState, so it can tell an empty value from an incomplete one (such as a lone minus sign).

```go
// value nui.Optional[float64] and numberState nui.NumberState are stored per window.
nui.InputNumber(c, theme, &value, &numberState, nui.InputNumberOptions{
    InputOptions: nui.InputOptions{Label: "Quantity"},
    Orientation: nui.Vertical,
    Min: nui.Set(0.0),
    Max: nui.Set(100.0),
    Step: 1,
})
```

Step defaults to 1 and must be finite and positive. `StepSnapping` (default true) snaps to the grid that starts at Min: with Step 1, stepping up from 18.98 gives 19. The first step from an empty draft gives StartingValue (Min or 0 by default).

Up/Down change one step, PageUp/PageDown ten, and Home/End go to a set bound. Holding a button repeats after 400 ms. When focused, the mouse wheel steps the value; DisableWheelChange turns this off and InvertWheelChange reverses it.

Valid edits update the model as you type; Enter snaps a valid value or restores an invalid draft. AllowInvalid accepts finite values outside the bounds. Input is ASCII decimal or scientific notation, IME is off, and there is no locale or currency formatting. float64 is not an exact currency type.

Orientation Horizontal (default) places minus and plus on either side; Vertical stacks the buttons on the right. The buttons follow RTL and can be turned off with Increment and Decrement, configured with IncrementOptions and DecrementOptions, or restyled through `UI[IncrementSlot]` and `UI[DecrementSlot]`. `FocusOnChange` (default true) returns focus to the input after a button press.

### InputTags

InputTags binds a `*[]string`; `TagsState.Query` holds the draft. Enter adds a tag, and Backspace at the start of the draft selects the last tag and then removes it. Left/Right move between tags, and after a deletion focus returns to the input.

Each candidate is trimmed, converted with ConvertValue, checked for case-sensitive duplicates, and checked against MaxTags. DisplayValue changes only the displayed text. OnTagsChange reports a copy of the slice (once per batch paste); OnAddTag, OnRemoveTag, and OnInvalid report individual candidates.

| Option | Behavior |
| --- | --- |
| AddOnPaste | Off by default, so pasting inserts text. On, pasted text is split on Separators (`","` by default; for example `",;\n"`) and nothing rejected is inserted as text |
| AddOnTab / AddOnBlur | Tab or blur commit a non-empty draft |
| Duplicate / MaxTags | Allow duplicates; limit the count |
| MaxLength | Limits the draft in UTF-16 code units, not submitted tags |

There are no object values, regex separators, drag reordering, or remote matching.

### PinInput

PinInput binds a `*string` with a separate PinState. It has 5 text cells by default; for a six-digit code, use `PinInputOptions{Numeric: true, Length: 6}`. Length is 1–32 runes, and Numeric accepts ASCII digits only and turns IME off.

One real editor sits behind the cells, so Tab enters it once and editing, paste, selection, and undo work as in an Input. Clicking a character selects it, typing replaces it and moves on, and a paste overwrites the following cells. `SeparatorEvery: 2` or `Separator: []int{3}` group the cells. OnComplete fires when the full length is reached and the value changed. The component does not read SMS or submit automatically.

### InputRating

InputRating binds an `*int`: 0 means not rated, and Max (1–20) defaults to 5. Only whole stars are supported.

| Action | Behavior |
| --- | --- |
| ←→ (horizontal) / ↑↓ (vertical) | One step, stopping at 1 and Max. Horizontal follows RTL |
| Home / PageUp, End / PageDown | 1, or Max |
| Space | Rates an empty rating 1; with Clearable, resets to 0 |

Hoverable previews the rating under the pointer, and the hovered star scales up when interactive. A read-only rating stays focusable and reports read-only. Assistive technology sees a slider, unlike the web's radio group.

### CheckboxTri

CheckboxTri uses a CheckState: Unchecked, Checked, or Indeterminate (reported as Mixed). The first activation goes to Checked, and later ones toggle Checked and Unchecked. `IndeterminateIcon` defaults to a minus sign. `OnChange` reports whether it is checked and `OnStateChange` the full state. Your app computes parent-child relationships.

### RangeSlider

RangeSlider binds two `*float64` values, 0–100 with Step 1 by default. If the thumbs cross, they swap and focus moves with them, so low ≤ high always holds. Moves closer than `Step × MinStepsBetweenThumbs` are rejected. Each thumb has its own focus and accessible name. Inside a FormField, the label focuses the first thumb. It shares Slider's keys and styles, and its [vertical accessibility limits](compatibility.md#accessibility-and-motion).

## Listbox, SelectMenu, and async search

### Listbox: a selectable list shown inline

`Listbox(theme, value, items, props)` binds the chosen item's ID to a `*ui.Signal[string]`, where "" is nothing chosen. `ListboxMultiple(theme, selected, items, props)` binds the chosen IDs to a `*ui.Set[string]`. Items are a `[]ListboxItem`, or a function, signal or memo returning one, which the listbox follows; props are a `ListboxOptions` or a function returning one. Here `app.Language` is a `*ui.Signal[string]` and `app.Languages` a `*ui.Signal[[]nui.ListboxItem]` of the window's model, made with `ui.NewSignal("")` and `ui.NewSignalFunc(items, slices.Equal)`:

```go
nui.Listbox(theme, app.Language, app.Languages, nui.ListboxOptions{
    Label: "Language",
    Filter: true,
    OnChange: func() { app.SaveLanguage(app.Language.Peek()) },
})
```

Every item, headings and separators included, needs a unique, non-empty ID; a repeated or empty ID panics. Label and Description give the text, Group adds a heading, and Kind can be ListboxOption, ListboxLabel, or ListboxSeparator. Rows are kept by ID: set new items from a handler, and an item that changes its label, its place or its group keeps its row, the highlight and the selection. Chosen IDs missing from the items stay chosen, which helps async search.

The default SelectionToggle takes the chosen item out when it is activated again. SelectionReplace makes it the only one chosen, and in ListboxMultiple Shift with the arrows chooses a range. OnChange takes no arguments and runs once for each change of the user's; OnSelect runs for each activation, even of an item already chosen; OnHighlight reports highlight moves by the keys, the pointer or the query. The app's own writes to the signal or the set are silent.

Leading content is Icon, then Avatar, then Chip; SelectedIcon replaces the check mark, and Build makes an option's content in place of its label and description. An item's Options give it Slots and an OnSelect that can call PreventDefault to cancel the choice. Rows use the [option row style](inputs.md#option-row-appearance).

`Filter: true` shows a search field configured with FilterInput. The query and the highlight belong to each listbox; SearchTerm lends it a `*ui.Signal[string]` of the app's for the query: the listbox shows the signal's value, writes the user's typing to it, and follows another signal lent in its place. OnSearchTermChange reports typing, not the app's writes. FilterFields defaults to label and also accepts description, value/id, and group. Filtering ignores case and diacritics and ranks exact, then prefix, then substring matches within each group, without full locale collation. IgnoreFilter leaves filtering to the app, and `Loading` replaces the rows with a spinner while the filter stays editable. See also [Search in large lists](inputs.md#search-in-large-lists).

| Orientation or key | Behavior |
| --- | --- |
| Vertical | A virtual list; ↑↓ move |
| Horizontal | Fixed-width items (ItemWidth, 160 DIP), only those in view made; ←→ move, swapped right to left |
| Home/End, Enter/Space | First or last item; activate |
| Ctrl/⌘+A | ListboxMultiple: chooses every enabled item |
| Typing | Finds items by prefix |
| Enter in the filter field | Activates the highlighted item; ↑↓ move the highlight |

Height includes the filter field and defaults to 224 DIP (vertical) or 64 DIP (horizontal). Loop defaults to false and HighlightOnHover to true. The list keeps the focus and tells assistive technology which row is highlighted; a chosen row is read as checked.

Empty and loading messages, here and in the other choice controls, are polite status regions: not read when they first appear, but read once when their text changes.

### SelectMenu: searchable popup

SelectMenu combines a trigger with a popup that holds a search field and a Listbox. Submit items with `state.SetItems(items)` and call `SelectMenu(c, theme, &selected, &state, options)`. SelectMenuState holds Open, Query, the list state, and the Handles. Size and Color apply to every part.

From the trigger, ↑ or ↓ opens the menu and focuses the search field (or the list with `FocusSearch: false` or `SearchInput: false`). In the search field, Enter activates the highlighted item, ↑↓ move into the list, and Escape closes the menu. Single selection closes it; multiple selection keeps it open.

Filtering works as in Listbox. Hiding the search field keeps the retained query, and ExternalFilter or IgnoreFilter use your results as they are.

| Option | Behavior |
| --- | --- |
| ResetSearchTermOnSelect / ResetSearchTermOnBlur | Both on: clear the query after a selection and after closing |
| Clearable / ClearOptions / ClearIcon | A clear button in place of the arrow while something is selected |
| ResetModelValueOnClear | Default true; false makes the clear button keep the selection. It always clears the query |
| OnCreate | A create row that sends the trimmed query to your app; nothing is added or selected automatically |
| CreateWhenAlways / CreateAtTop | Show the create row whenever no item has the query as its ID (not only when nothing matches), and at the top |
| Loading / Error / EmptyText | A spinner and status row, an error row, and the no-results text |

OnChange fires when the value changes; OnSelect also fires when the selected item is activated again. OnClear, OnOpenChange, OnQuery, and OnSearchTermChange report user actions only.

The default list height is up to 240 DIP. If you customize Build or row heights, set Height, since the estimate does not inspect custom layouts. Root, Trigger, Leading, Label, and Trailing style only the trigger; the list uses separate parts, and the panel uses Popup.UI.

### Caching and large data sets

SetItems indexes the data once, so a build that changes nothing walks no items, and only visible rows are built. Submitting, filtering, Select All, prefix search, and `Values()` still cost time in proportion to the data.

### QueryState: reject stale search results

QueryState[T] can feed SelectMenu or InputMenu from a remote source. Your app sends requests; QueryState handles cancellation, loading state, and stale results.

```go
// Start on the UI thread; queryState is stored per window.
ctx, ticket := queryState.Start(parentContext, query)
go func() {
    items, err := fetchItems(ctx, ticket.Query)
    window.Update(func() {
        if queryState.Complete(ticket, items, err) {
            menuState.SetItems(queryState.Items)
        }
    })
}()
```

`fetchItems` is your request function. Pass queryState's Loading and Error to the menu, usually with ExternalFilter. Start cancels the previous context, and Complete rejects stale tickets and tickets from another state. Call `queryState.Cancel()` when leaving the view. Debouncing, fuzzy matching, and paging are up to your app.

## Calendar, InputDate, and InputTime

### Choose a value type

| Type | Represents |
| --- | --- |
| `Date{Year, Month, Day}` | A Gregorian date (years 1–9999) without time zone or time of day |
| `Optional[Date]` | A date that can be empty |
| `DateSelection{Start, End}` | A single date or a range; both ends are Optional[Date] |
| `ClockTime{Hour, Minute, Second}` | A time of day without date or time zone; Hour is 0–23 |

Date has Valid, Compare, AddDays, AddMonths, String, and ParseDate. AddMonths clamps to the last day of a shorter month. `DateFromTime` reads the date in the time's own Location. Your app chooses time zones and handles daylight saving time.

### Calendar: pick a date by clicking

Calendar binds a `*DateSelection`, and CalendarState holds the displayed month, the active date, the view (day, month, or year), and a Handle. With Range, the user picks a start and an end, in either order. Selecting the same date again deselects it unless PreventDeselect is set (enable it to allow one-day ranges).

ReadOnly allows browsing but not changing the value. OnChange, OnMonthChange, and OnViewChange report user changes only.

| Option | Behavior |
| --- | --- |
| Min / Max / IsDateDisabled | Restrict dates; the keyboard skips disabled dates |
| IsDateUnavailable | Struck through; reachable by keyboard but not a valid range end |
| AllowNonContiguousRanges / IsDateHighlightable | Allow a range to span unavailable dates |
| MaximumDays / FixedDate | Limit a range's length (inclusive); fix its start or end |
| Color / Variant / Size | Primary / Solid / MD by default |
| WeekStart / WeekdayFormat / WeekNumbers | Sunday by default; narrow weekday names; optional week numbers |
| FixedWeeks | Default true, always six weeks |
| NumberOfMonths / PagedNavigation | Up to 12 months, wrapping to fit; paging by the number shown |
| MonthControls / YearControls / ViewControl | Month and year buttons and the heading's view switch, all on by default. Month and year views only navigate |
| Today | Pins today's date for examples and tests |

| Key | Behavior in the day view |
| --- | --- |
| ←→ / ↑↓ | By day / by week, following RTL and skipping disabled dates |
| PageUp / PageDown, with Shift | Previous or next month, or year |
| Home / End | Start and end of the week |
| Enter / Space | Select or deselect the active date |

The views are grids for assistive technology, with the active date as the grid's active descendant; real screen reader output is unverified. Week numbers follow the explicit WeekStart: with Sunday, week 1 contains January 1, otherwise January 4 (ISO weeks with Monday). Nuxt UI derives these from the locale instead.

BuildDay, BuildMonth, BuildYear, BuildWeekday, and BuildHeading customize cell and heading content; keep cells non-interactive and never perform I/O in builders or predicates, which run many times. There is no multi-date model, no separate month or year value, and no other calendar systems.

### InputDate: type a date

InputDate binds an `*Optional[Date]` with a DateInputState. Segment order and separators follow the window's locale. PlaceholderValue sets the reference date for the first adjustment of an empty segment.

| Action | Behavior |
| --- | --- |
| ←→, Tab / Shift+Tab | Move between segments (arrows follow RTL) |
| Digits | Fill the segment and move on; years take four digits |
| ↑↓, Home / End | Step by DateStep, or go to the segment's limits, without carrying into neighbors |
| Backspace / Delete | Clear the segment |
| Ctrl/Cmd+C/X/V | Copy, cut, or paste the date; paste accepts ISO or locale-ordered dates |

Calendar.Min/Max and the date predicates restrict typing as well as the calendar. An invalid value keeps the last valid one and shows an error; the value is cleared only when every segment is empty. OnChange reports the draft and OnValueChange the valid value; app assignments are silent. `ShowCalendar` adds a calendar button and popover that closes after a choice.

### InputDateRange: type a start and end date

InputDateRange binds a `*DateSelection` with a DateRangeInputState. Both ends share one frame, and range rules such as MaximumDays apply to typing. Moving the start past the end clears the end. OnRangeChange reports each range change once, and Clearable clears both ends with one notification. Inside one FormField, an error focuses the start date; for separate errors per end, use two InputDates.

### InputTime: type a time

InputTime binds an `*Optional[ClockTime]` with a TimeInputState. TwelveHour follows the locale unless set; in 12-hour mode, crossing noon or midnight updates AM/PM, and A or P selects it directly. Granularity is TimeHour, TimeMinute (default), or TimeSecond (also via `Seconds: true`); changing it keeps hidden units.

TimeStep sets a step per unit. With StepSnapping, leaving a segment rounds it to the nearest step. Min and Max are inclusive bounds on the full time; ranges across midnight are not supported, and IsTimeUnavailable rejects specific times. Text and paste use `HH` or `HH:MM[:SS]`, with ` AM`/` PM` in 12-hour mode; localized AM/PM words are not parsed.

### Date and time styles and limits

The date and time inputs support Input's avatar, icons, loading, Highlight, and Clearable. Each segment is a stepper for assistive technology, named by field and unit. Root styles the frame, Editor the segment text, and Segment the placeholder and focus background. Segmented input has no text selection API, Placeholder, Password, MaxLength, or undo. For a time range, combine two InputTimes.

## ColorPicker

ColorPicker binds a `*ui.Color` with a ColorPickerState. The saturation/value area, hue and alpha sliders, HEX field, swatches, and R/G/B/A inputs (0–255) all edit it. Your app initializes the color; the zero value is not replaced with white.

Size (MD by default) sets the selection area from 152 to 184 DIP. The bound color updates immediately, while OnChange is throttled to every 50 ms; `Throttle: nui.Set(time.Duration(0))` disables throttling. App assignments are silent.

HEX accepts 3, 4, 6, or 8 digits; an invalid value keeps the last valid color. A form tracks the picker as one field, and its label focuses the first channel input. In RTL the color panel stays LTR so pointer and keys agree.

The parts are Root, Panel, Body (the RGBA inputs), Item (a channel row), and Label; the internal area, tracks, HEX field, and swatches are not styleable. There is no HSL/CMYK/Lab editing, wide-gamut editing, or screen color picking. Serializing the color is up to your app.

## Table

### Prepare rows and columns

TableState[T] holds the rows, sorting, selection, and column layout. It is the string-keyed alias of `KeyedTableState[T, K]`, as `TableOptions` is of `KeyedTableOptions[string]`. Call SetRows when the data changes, not on every build:

```go
// Declare the type and state in your app model.
type TaskRow struct {
    ID string
    Title string
}

var tasks nui.TableState[TaskRow]

// Run on initialization or when the data changes.
tasks.SetRows([]TaskRow{
    {ID: "task-1", Title: "Collect requirements"},
    {ID: "task-2", Title: "Review the docs"},
}, func(row TaskRow) string { return row.ID })
```

Define the columns and create the table in the view:

```go
nui.Table(c, theme, &tasks, []nui.TableColumn[TaskRow]{
    {
        ID: "title",
        Title: "Task",
        Width: 240,
        Value: func(row TaskRow) string { return row.Title },
    },
}, nui.TableOptions{Label: "Task list", Height: 320})
```

SetRows copies the rows and checks that each ID is non-empty and unique; data behind pointers in T is still yours. Selected IDs that no longer exist are removed.

### Sorting, selection, and custom cells

| Field or method | Purpose |
| --- | --- |
| `TableColumn.Compare` | Stable local sorting |
| `TableColumn.Sortable` | Defaults to whether Compare is set; true without Compare requires ManualSorting |
| `TableColumn.Cell` / `BuildCell` | Custom cells. BuildCell decorates the existing cell Element and receives a `TableCell[T]` with Value, displayed Index, and Selected |
| `Selection` / `Sort` | A `ui.Selection` of IDs and a `ui.SortOrder` |
| `state.List.SortBy` | Point at a persistent `[]ui.SortOrder` for multi-column sorting |
| `ManualSorting` / `InvalidateSort` | Your app sorts the data / request a re-sort when a comparator's inputs change |
| `state.List.Columns` | Column widths and order, which you can persist |
| `state.List.RowHeight` | A fixed body row height in DIP (0 keeps the default) |
| `state.List.EndReached` / `NearEnd` | Load more rows near the end; see [Filtering and scope](#filtering-and-scope) |
| `Row` / `RowID` / `Len` | Read rows in the current view |

Columns also take Width, MinWidth, MaxWidth, and Align. Sorting moves rows, so act on business data by RowID or by the IDs in Selection. Clearing the sort restores the input order. A click sorts by a column; Shift-click or Ctrl/Cmd-click adds it to a multi-column sort.

OnChange fires once per user change: a cursor move, selection, sort, or finished column move, resize, or fit. A sort also fires OnSortChange. OnActivate returns the row ID on Enter or double-click. Code changes fire no callbacks. Because OnChange is not selection-specific, prefer `Selection.Len()` or `Selection.Has(id)` over copying the selection there. Save the column layout from OnChange:

```go
nui.Table(c.Key("files"), t, &app.files, columns, nui.TableOptions{
	Label: "Files",
	OnChange: func() {
		app.settings.Columns = app.files.List.Columns
		app.saveSettings()
	},
})
```

Restore it by assigning the saved `ui.TableLayout` to `List.Columns` before the first build. The active row follows its record across sorting and SetRows.

Table sets List.Key, Selection, Sort, and Label itself; do not override them. Other List fields follow MyGo's rules, except that List.MoveAnimation is not supported through Table (nui's motion levels do not govern it). List.CellSelect and DragSelect cannot be combined with row reordering. With CellSelect, a column with `RowHeader: true` selects whole rows.

Selected rows use the native accent while the table or an overlay it owns has keyboard focus. Otherwise they use an inactive background and the text's own color. Losing focus keeps the selection and active row and emits no change, sort, or activation callback. For custom accent-dependent text, use `selected && state.List.Emphasized(c)` before choosing inverted text; `TableCell.Selected` and the `Cell` boolean always describe actual selection. Explicit `List.KeepAccent`, selection colors, and cell decorations remain under app control.

### Borrowed rows and numeric identities

Use `KeyedTableState[T, K]` and `KeyedTableOptions[K]` for string or integer IDs, including named types, zero, and the full uint64 range. Selection, RowID, and OnActivate use that key type.

`SetBorrowedRows` keeps a reference to your slice instead of copying it, for large trusted data. The keys must be unique, stable, and non-empty (for strings), the key function must be pure, and the slice must stay valid while bound. **It does not check for duplicates**, so validate untrusted input first. Change the data on the main thread between builds, and call SetBorrowedRows again before the next build, even when only values changed. Neither setter belongs in the view.

```go
type Request struct {
    ID uint64
    Path string
}

// Persistent application fields:
var requests []Request
var table nui.KeyedTableState[Request, uint64]

// After loading/filtering, on the main thread:
table.SetBorrowedRows(requests, func(row Request) uint64 { return row.ID })

// During the view build:
nui.Table(c, theme, &table, []nui.TableColumn[Request]{
    {ID: "path", Title: "Path", Value: func(row Request) string { return row.Path }},
}, nui.KeyedTableOptions[uint64]{
    Label: "Requests", ManualSorting: true,
    OnActivate: func(id uint64) { fmt.Println(id) },
})
```

SetBorrowedRows returns whether the IDs or their order changed. Local sorting never reorders your slice. Binding nil releases the data, and `ClearSelection` releases the selection's memory.

### Filtering and scope

For search, filters, and pagination, compute the rows first and then call SetRows; the data browser example shows this with 100-row pages.

To load more rows while scrolling, set `state.List.EndReached` (and `NearEnd`), start the request in the background, and append the page with SetRows in `Window.Update`. EndReached fires once per approach to the end, only for user scrolling, and fires no Table callbacks.

EmptyText and BuildEmpty set the empty content. Loading shows a loading bar over the existing data (LoadingColor, and LoadingAnimation with Progress's presets); with no data, BuildLoading replaces the empty content. Caption describes the table to assistive technology, and BuildCaption shows a visible title. Height defaults to 320 DIP; the header stays fixed while the body scrolls.

The default configuration virtualizes rows but builds every column of each visible row, so wide tables cost more per row. The native runtime offers optional column virtualization; nui does not enable it by default or in these examples. Local sorting runs on the UI thread; for large data, sort in the background and use ManualSorting, as the [manual sorting example](../examples/table-manual-sorting/main.go) does. Plain Value columns without Item styling, Style, or custom cells draw their text directly, which is cheaper.

`Fixed` **only prevents moving and resizing a column**; it does not freeze it while scrolling. The nui column API does not expose frozen columns, multi-level headers, expandable rows, or grouping. Tab reaches sortable headers, where Enter or Space sorts; Enter on a body row retains row activation.

## Tree

### Store nodes, selection, and expansion

TreeState.SetNodes takes TreeNodes and checks that every ID is non-empty and unique.

| State | Purpose |
| --- | --- |
| `state.Outline.Open` | Expanded IDs |
| `state.Selection` | Selected IDs |
| `state.Active` | The keyboard-highlighted ID |

By default a click selects a row and toggles it (`ExpandOnClick: nui.Set(false)` turns the toggle off); arrow keys navigate, and Enter and Space select. Multiple enables multiple selection, SelectionBehavior chooses toggle or replace, PropagateSelect and BubbleSelect link parents and children, and Loop wraps navigation.

Nodes can be Disabled, and OnSelect and OnToggle can cancel an action. Linking applies only to loaded nodes, and children loaded later do not inherit the selection. OnChange reports selection changes and OnExpandedChange expansion changes, both for user actions only.

### Indentation and virtualization

`Nested` (default true) shows guide lines and indents each row's background; `nui.Set(false)` makes rows full-width with indented content. Rows are virtualized. Tree builds its own index of visible rows from `Outline.Open` and `Outline.List`, so other `Outline` fields such as `Generation` have no effect. Use `state.Rows()`, `Item()`, and `Depth()` to query visible rows.

### Lazy loading

A node with `Lazy: true` and nil Children calls `OnLoad(id, ticket)` once when it is visible and expanded. Load in the background and return the result with `CompleteLoad(ticket, children, err)` in `Window.Update`. A failed load shows Retry. Collapsing the node or an ancestor, replacing the data, retrying, or Close invalidates the ticket. A true result means the result was accepted, possibly with an error.

SetNodes removes selected and expanded IDs that no longer exist. An empty tree shows EmptyText.

Each node's UI and Style override the tree's Item, Leading, Label, and Trailing parts. BuildLeading, BuildTrailing, and Build replace the icons and the content and should build display content only; they receive Indeterminate only with BubbleSelect or PropagateSelect. A loaded empty branch gets no folder icon or arrow; set Icon for a folder look. There is no drag and drop.

## Style part index

| Component | Parts |
| --- | --- |
| Form | Root |
| Listbox | Root, Editor, LoadingSlot, LoadingIconSlot, List, Label (group heading), SeparatorSlot, Item, Leading, Body, ItemLabelSlot, Description, Trailing, Indicator, EmptySlot |
| SelectMenu | Root, Trigger, Leading, Label, Trailing, Close, Editor, List, Header (group heading), SeparatorSlot, Item, ItemLeadingSlot, Body, ItemLabelSlot, Description, ItemTrailingSlot, Indicator, EmptySlot. The panel uses Popup.UI |
| InputDate / InputDateRange / InputTime | Root, Editor, Segment, Leading, Trailing; the range also has SeparatorSlot |
| InputNumber | Root, Editor, Leading, Trailing, IncrementSlot, DecrementSlot |
| InputTags | Root, Editor, Leading, Trailing, Body, Item, Label, Close, Indicator |
| PinInput | Root, Item, Label, SeparatorSlot |
| InputRating | Root, Item, Indicator, IconSlot, EmptyIconSlot |
| Calendar | Root, Header, HeadingSlot, Body, GridSlot, GridRowSlot, WeekDaySlot, WeekNumberSlot, Item |
| Table | Root, CaptionSlot, Body, Panel, Item, Label, EmptySlot, LoadingSlot, Indicator, SeparatorSlot (the header divider) |
| Tree | Root, List, Item, Leading, Label, Trailing, Indicator, EmptySlot |
| ColorPicker | Root, Panel, Body, Item, Label |
| RangeSlider | Root; Indicator.Background and Thumb.Background |

InputNumber's and InputTags' `UI` support every part listed, but their embedded `InputOptions.Style` receives only Root, Editor, Leading, and Trailing. Columns can override Item and Label, after the table-level overrides. Parts that are not listed cannot be styled.

## Examples

| Command or page | Content |
| --- | --- |
| The Gallery's Advanced forms, Dates & color, and Task browser pages | Specialized inputs, dates, colors, and data |
| `go run ./examples/settings` | The Project setup form and a cancellable submission |
| `go run ./examples/data-browser` | Search, filters, Table and Tree, editing by ID, and Toast |

InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the [IME cancel issue](compatibility.md#canceling-ime-composition).
