# Forms, dates, and data components

This page covers form validation, specialized inputs, dates and times, and lists, tables, and trees. For ordinary text input, field labels, and dropdown selects, see [Inputs, selection, and fields](inputs.md).

| Task | Component |
| --- | --- |
| Validate and submit several fields | [Form](#form) |
| Enter numbers, tags, codes, or ratings | [Specialized inputs](#numbers-tags-pins-and-ratings) |
| Search and select list items, including remote search | [Listbox, SelectMenu, and async search](#listbox-selectmenu-and-async-search) |
| Enter a date, time, or color | [Dates and times](#calendar-inputdate-and-inputtime), [ColorPicker](#colorpicker) |
| Show a sortable table or hierarchical data | [Table](#table), [Tree](#tree) |

## Lifecycle and themes

Publish immutable collection snapshots. See the [component guide](README.md) for signal ownership and element lifetimes.

Background work reads data snapshots and returns through a context captured with `ui.Current()` while mounting, using `c.Post`, or through `Window.Update`. Cancel work on component cleanup and reject obsolete results. MyGo's `ui.NewAsync` provides those lifetime rules for application-owned requests. The library's local-search workers follow the same rules; remote search and child loading belong to the application.

InputNumber shares Input's editing options. InputDate and InputTime retain field sizes, variants, colors, disabled state and errors, with native date/time interaction. Styles are listed in the [style part index](#style-part-index).

## Form

### Register fields and submit

Form builds once and manages validation, error display and native focus reveal. Keep a `*FormState` from `NewFormState()` and value signals in the window model. Its `Field(name)` returns a reader of an immutable FormFieldState snapshot; `Submitting` is a boolean signal. State never stores an Element or Context.

Register fields through FormField options getters. Name must be non-empty and unique among mounted fields; Value is a string your application serializes explicitly.

```go
// app.Form = nui.NewFormState(); app.Name = ui.NewSignal("")
nui.Form(theme, app.Form, nui.FormOptions{
    Validate: func(values nui.FormValues) nui.FormErrors {
        if values["name"] == "" {
            return nui.FormErrors{"name": "Enter a name"}
        }
        return nil
    },
    OnSubmit: func(values nui.FormValues) { save(values["name"]) },
}, func(inner nui.Theme) {
    nui.FormField(inner, func() nui.FormFieldOptions {
        return nui.FormFieldOptions{Name: "name", Value: app.Name.Get(), Label: "Name", Required: true}
    }, func(field nui.Theme) {
        nui.Input(field, app.Name, nui.InputOptions{})
    })
    nui.Button(inner, "Save", nui.ButtonOptions{}).OnClick(app.Form.Submit)
})
```

FormValues and FormErrors are `map[string]string`. Values and Errors return independent snapshots; read them and `form.Field(name).Get()` in bindings, and use `ui.Untrack(form.Values)`, `ui.Untrack(form.Errors)` or `form.Field(name).Peek()` in handlers. An invalid submission calls OnError once; a valid submission calls OnSubmit once. Errors for unknown names, including `""` for a global error, also block submission. Explicit Validate, SetErrors and CompleteAsync do not call these notifications.

### Validating, hiding, and resetting

| Action or state | Behavior |
| --- | --- |
| First registration | Current serialized value and editor draft become the clean baseline |
| Blur or Touch(name) | Marks the field Touched |
| Submit / Validate | Validates mounted enabled fields, marks them Touched, and focuses/reveals the first invalid control |
| Field removed with Show | Keeps data but is excluded from Values, validation and focus; offscreen mounted fields remain included |
| FormField.Disabled or enclosing nui disabled scope | Excludes the field; native tree inheritance also blocks interaction |
| Reset | Cancels work, clears validation/interaction state, and takes the next published values/drafts as the baseline; does not change app data |
| Errors / SetErrors / ClearErrors | Read a copy of, replace or clear validation errors; invalid editor drafts still block submission |

Submit validates after the current event's field mounts, removals and edits have settled. Explicit Validate runs immediately. Edits invalidate an earlier async ticket even when the same handler calls CompleteAsync. Unmounting the form cancels its ticket and clears Submitting. A built-in input's invalid draft blocks submission even when the serialized value still holds an earlier valid value. Locale-only presentation changes do not count as edits. Restore bound application signals before calling Reset. Dirty clears after a synchronous OnSubmit returns without beginning async work, or after CompleteAsync succeeds. Nested Forms use separate state.

If a shortcut calls `Submit` during IME composition in Input, Textarea, InputNumber, InputMenu or InputTags, the form blurs that editor and commits its text before validation. A direct call to `BeginAsync` also finishes composition before taking the snapshot. Other forms keep their focus and draft.

Pass the same disabled application flag to FormOptions.Disabled when submissions requested from outside the native subtree must also be blocked. LoadingAuto defaults to true: pending work disables controls without removing their values or invalidating its own ticket. False allows edits that invalidate the ticket. Duplicate Submit calls are ignored while pending; put cancellation controls outside the Form.

Built-in controls register their mounted focus targets automatically. For a custom native control, call `nui.BindFormControl(fieldTheme, element)` while building the FormField content. References stay with the mounted field. Form uses native Focus and ScrollIntoView; it does not maintain its own scroll engine or HTML submission behavior.

### Async validation

1. On the UI thread, call `ticket := form.BeginAsync()` to copy the current values.
2. A background operation reads only `ticket.Values`.
3. Publish through a captured `c.Post` or `Window.Update`, calling `form.CompleteAsync(ticket, errors)` on the UI thread.
4. True means the ticket is current and validation succeeded; the application can then save.

Field value, draft, name, membership or semantic disabled changes invalidate the ticket, as do Cancel, Validate, SetErrors, ClearErrors, Reset and a newer request. Unmounting invalidates tickets automatically. Ticket rejection does not cancel actual I/O: register OnCleanup to cancel your operation, and never put Context or Element values in the app model. Do not submit, validate or start work from a binding.

See [Settings](../examples/settings/) for a two-step form with validation and cancellable confirmation.

## Numbers, tags, PINs, and ratings

### InputNumber

InputNumber takes a `*ui.Signal[nui.Optional[float64]]` for an optional number, or a `*ui.Signal[float64]` that can also bind to Slider. Each mounted instance owns its unfinished draft. It returns the native `*ui.TextInputElement` for focus and selection.

```go
// Keep quantity in the app model; make controls inside the view.
quantity := ui.NewSignal(20.0)
nui.InputNumber(theme, quantity, nui.InputNumberOptions{
    InputOptions: nui.InputOptions{Label: "Quantity"},
    Orientation: nui.Vertical,
    Min: nui.Set(0.0), Max: nui.Set(100.0), Step: 1,
})
nui.Slider(theme, quantity, nui.SliderOptions{Label: "Quantity slider", Max: nui.Set(100.0)})
```

On Windows and macOS, InputNumber starts in alphanumeric mode and restores the previous mode on blur. The IME remains available.

Value or getter options follow changes in place, preserving draft, caret and focus across theme, size and orientation edits. Different application values silently replace the draft; the same value is not a reset operation. Blur retains drafts and unmount drops them. Empty optional drafts clear the value; an empty float64 draft is incomplete and keeps the previous number.

Step defaults to 1 and must be finite and positive. StepSnapping defaults to true: the grid starts at Min or zero, so stepping up from 18.98 with step 1 gives 19. A first step from an empty draft uses StartingValue, or Min/zero. Up/Down step once, PageUp/PageDown ten times, and Home/End use a configured bound. Holding a button repeats after 400 ms; hiding, disabling, losing focus or unmounting stops its timer. Focused wheel scrolling steps the value unless DisableWheelChange is set; InvertWheelChange reverses it.

Valid typing updates the model. If OnValueChange restores the previous value, the editor shows that value again. If new bounds make a draft valid, the model and form adopt it without another user callback. Enter snaps valid text or restores an invalid draft. AllowInvalid permits finite out-of-range numbers but does not accept malformed text, NaN or infinity. ParseNumber accepts empty input and ASCII decimal/scientific notation, without locale or currency formatting. The native text editor handles composition normally; composing keys do not step or submit. float64 is not an exact currency type.

`OnChange` reports each draft edit, including invalid text and [undo and redo](compatibility.md#undo-and-redo-notifications). `OnValueChange` runs once if the edit changes the committed number or clears an optional value. Stepping calls only `OnValueChange` when the number changes. Application assignments are silent.

Horizontal orientation places minus/plus on logical start/end; Vertical stacks them at logical end. Increment/Decrement control visibility; hiding them keeps the editor text centered. IncrementOptions and DecrementOptions customize the buttons. Leading replaces the icon. Disabled turns off that button only, leaving the keyboard and wheel active. FocusOnChange defaults to returning focus to the editor. With `FocusOnChange: nui.Set(false)`, clicking a step button leaves focus there without a ring. Tab or Space shows keyboard focus. Use Slots for Root, Editor, Leading, Trailing, IncrementSlot and DecrementSlot; button-local Slots apply after the component's step-button slots. Accessories and the clear button reserve their own space beside the step buttons.

### InputTags

`InputTags(theme, values, props)` binds a `*ui.Signal[[]string]`. Publish immutable slices with `ui.NewSignalFunc(initial, slices.Equal)`; the component never mutates a published slice. The returned InputTagsElement sizes the complete field, and its Input exposes native focus and text selection. Draft and active-tag state belong to the mounted instance and are dropped on unmount.

Enter commits the draft. Undo and redo report restored draft text through `OnChange`. Restoring pasted separators leaves the tag list unchanged. Backspace at its start selects the last tag, then removes it on the next press. Left/Right follow writing direction; Home/End move the active tag. Deletion returns focus to the input. Reordering unique values retains tag identities, and removing a focused tag restores editor focus. Duplicate copies use value plus occurrence as their key and are otherwise indistinguishable; DisplayValue changes only the visible label.

Each candidate is trimmed, passed through ConvertValue, checked for case-sensitive duplicates and admitted up to MaxTags. OnTagsChange reports a separate slice once per effective batch; OnAddTag, OnRemoveTag and OnInvalid describe individual candidates. Application writes and display changes are silent. Composing Enter, Tab and Backspace do not submit or remove tags.

| Option | Behavior |
| --- | --- |
| AddOnPaste | Defaults off: paste inserts text. On: split the pasted text using Separators and admit tags without inserting rejected candidates into the draft |
| AddOnTab | Tab or Shift+Tab keeps focus after adding a tag. If no tag is accepted, the draft stays and focus moves on |
| AddOnBlur | Try to add the draft when focus leaves. A rejected Tab does not trigger a second attempt |
| Duplicate / MaxTags | Permit duplicate values; limit admitted tag count |
| MaxLength | The embedded `InputOptions.MaxLength` limits the draft in UTF-16 units. Zero is unlimited. Batch paste bypasses the draft |
| Separators | A set of delimiter characters, comma by default; no regular expressions |

ReadOnly preserves draft selection and copying while blocking tag and text edits. Disabled inherits native ancestor disabling. Slots style Root, Editor, Leading, Trailing, Body, Item, Label, Close and Indicator. Root owns the border and focus/error feedback; option getters preserve the native editor.

### PinInput

`PinInput(theme, code, props)` binds a `*ui.Signal[string]` to the native OneTimeCodeInput. Style `Root` to size the editor. MyGo draws the cells, separators, selection and caret.

Length is 1–32, defaulting to five. Numeric accepts ASCII digits after native full-width Latin/digit folding; otherwise printable Unicode is accepted. SeparatorEvery and Separator split the native cells into groups. Cells stay left to right, including in an RTL window. Native editing overwrites occupied cells, and pasting a complete code replaces the whole value. Mask hides characters from copying and assistive technology.

OnChange runs once per effective native edit. OnComplete runs when the last cell fills or a full code replaces another code. Replacing one cell in a full code does not complete it again. Undo and redo call OnChange for changed text without repeating OnComplete. App assignments stay silent. Publish values that fit Length and Numeric. Static numeric options request a number keyboard. A getter allows live changes to Numeric and uses the default keyboard. System autofill depends on the platform.

The returned editor requests one-time code suggestions by default (`ui.AutofillOneTimeCode`). For a PIN chosen by the user, call `Autofill(ui.AutofillNone)` when creating the field. `Mask` controls how the code is displayed and leaves this request unchanged.

```go
nui.PinInput(theme, app.PIN, nui.PinInputOptions{
    Label: "PIN", Length: 4, Numeric: true, Mask: true,
}).Autofill(ui.AutofillNone)
```

Use Disabled to prevent editing. For selectable, copyable read-only text, use ordinary Input with ReadOnly. The native code widget's inherited Element.ReadOnly method declares accessibility metadata only; it does not block edits.

### InputRating

`InputRating(theme, value, props)` binds an integer signal. Zero means unrated, Max defaults to five and accepts 1–20. Only whole stars are supported. Display clamps to 0–Max while application values remain untouched and silent; user edits commit a clamped value.

| Action | Behavior |
| --- | --- |
| Left/Right (horizontal) or Up/Down (vertical) | One step, stopping at one and Max; horizontal follows RTL and Down increases vertically |
| Home / PageDown, End / PageUp | One or Max, respectively |
| Space | Rates an empty rating one, or clears it when Clearable |

Clicking a star focuses the control without a ring. Keyboard navigation outlines the current star. Hoverable defaults off and previews stars without changing the value. Native hover styles scale the hovered star; Reduced/Off displays the target immediately. ReadOnly preserves focus and disables editing and hover previews. Assistive technology sees one slider. Root, Item, Indicator, IconSlot and EmptyIconSlot are styled through Slots.

### CheckboxTri

`CheckboxTri(theme, state, props)` binds a `*ui.Signal[nui.CheckState]`. CheckState aliases the native type: Unchecked, Checked and Indeterminate. Native activation sets a mixed state to Checked, then toggles Checked/Unchecked. IndeterminateIcon defaults to a minus sign. OnChange reports the checked bool once per user activation; app writes are silent. Read the signal for the complete state. Options and parts follow Checkbox, including card/table appearance. Applications compute parent-child relationships.

### RangeSlider

`RangeSlider(theme, low, high, props)` binds two `*ui.Signal[float64]` values, 0–100 with Step 1 by default. Each endpoint has its own focus and localized accessible name. Clicking the track or dragging a thumb focuses the affected endpoint. Tab and keyboard adjustments show its focus ring. Inside a FormField, the label focuses the first thumb. It shares [Slider's keys and styles](inputs.md#slider); `Orientation` selects the axis and `Inverted` reverses it.

User edits snap to the step and stop at the other endpoint, leaving `Step × MinStepsBetweenThumbs` between them. Thumbs keep their identities when they meet. Application assignments remain silent and are not normalized; keep low ≤ high and the desired minimum gap in your model. Rendering clamps positions to the displayed range.

`ReadOnly` retains focus and blocks editing; `Disabled` also removes the endpoints from keyboard navigation. `OnChange(low, high)` runs once per effective user edit; `OnCommit(low, high)` runs after an effective key action or completed drag. Disabling the control or parent, enabling read-only, or moving focus outside the control cancels an active drag without committing. Options and theme changes update the mounted endpoints in place. `Tooltip` uses native timing and placement beside each thumb.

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

Give each option, heading and separator a unique nonempty ID. Blank or duplicate IDs panic. Publish a new slice from a handler when items change. An edited row may remount, but selection and highlight follow the ID. A missing ID stays selected during async search. Changing the selection from Go or switching orientation reveals the current enabled row without firing OnChange.

The default SelectionToggle takes the chosen item out when it is activated again. SelectionReplace makes it the only one chosen, and in ListboxMultiple Shift with the arrows chooses a range. OnChange takes no arguments and runs once for each change of the user's; OnSelect runs for each activation, even of an item already chosen; OnHighlight reports highlight moves by the keys, the pointer or the query. The app's own writes to the signal or the set are silent.

Leading content is Icon, then Avatar, then Chip. SelectedIcon replaces the check mark even on an already selected row. Setting or clearing Build switches between custom content and the label and description. Bind changing content inside the builder. An item's Options give it Slots and an OnSelect that can call PreventDefault to cancel the choice. Rows use the [option row style](inputs.md#option-row-appearance).

`Filter: true` shows a search field configured with FilterInput. If the focused search field is hidden or disabled, the enabled list takes focus. A typed query highlights the first enabled match when results arrive, including in SelectMenu. The query and the highlight belong to each listbox; SearchTerm lends it a `*ui.Signal[string]` of the app's for the query: the listbox shows the signal's value, writes the user's typing to it, and follows another signal lent in its place. OnSearchTermChange reports user edits, including undo and redo, after the signal updates. Application writes stay silent. FilterFields defaults to label and also accepts description, value/id, and group. Filtering ignores case and diacritics and ranks exact, then prefix, then substring matches within each group, without full locale collation. IgnoreFilter leaves filtering to the app, and `Loading` replaces the rows with a spinner while the filter stays editable. See also [Search in large lists](inputs.md#search-in-large-lists).

| Orientation or key | Behavior |
| --- | --- |
| Vertical | A virtual list; ↑↓ move |
| Horizontal | Fixed-width items (ItemWidth, 160 DIP), only those in view made; ←→ move, swapped right to left |
| Home/End, Enter/Space | First or last item; activate |
| Ctrl/⌘+A | ListboxMultiple: chooses every enabled item |
| Typing | Finds items by prefix, including text committed by an input method |
| Enter in the filter field | Activates the highlighted item; ↑↓ move the highlight |

Height includes the filter field and defaults to 224 DIP (vertical) or 64 DIP (horizontal). Loop defaults to false and HighlightOnHover to true. The list keeps the focus and tells assistive technology which row is highlighted; a chosen row is read as checked.

Empty and loading messages, here and in the other choice controls, are polite status regions: not read when they first appear, but read once when their text changes.

### SelectMenu: searchable popup

The popup passes outside presses through by default. Use `Popup: nui.PopoverOptions{SwallowOutside: true}` to keep the press from reaching a button or dialog underneath.

`SelectMenu(theme, value, items, props)` binds a `*ui.Signal[string]`, with empty meaning none. `SelectMenuMultiple` binds a `*ui.Set[string]`. The trigger lists selected labels in option order, then missing IDs in lexical order using their last known labels when available. Supply immutable ListboxItem data through a slice, getter, signal or memo. Items retain the Listbox contract: unique nonempty IDs, groups, structural rows, custom Build and item-level OnSelect cancellation.

Open and SearchTerm borrow their signal pointers at mount. Change the signal values in place. Replacing a pointer in the options does not rebind the control. Arrows on the trigger open and focus search; SearchInput false or FocusSearch false focuses the list. Search arrows move the highlight without replacing the editor. Enter chooses; single selection closes, multiple stays open. IME composition consumes its own editing/acceptance keys.

The default vertical popup fits the measured rows, group headings and search/status content up to `Popup.MaxHeight` (240 DIP by default), then scrolls. Filtering to fewer results shrinks it without replacing the editor. A positive `Height` still requests a fixed listbox height, capped by the popup; horizontal orientation keeps its fixed viewport.

| Option | Behavior |
| --- | --- |
| SearchInput | Shows search; hiding it still filters by the query |
| IgnoreFilter | Displays application-provided results without local filtering |
| ResetSearchTermOnSelect / ResetSearchTermOnBlur | Default true; clear query on selection / closing |
| Clearable / ClearOptions / ClearIcon | Accessible clear action in the trailing area |
| ResetModelValueOnClear | Default true; false preserves selection while clearing query |
| OnCreate / CreateWhenAlways / CreateAtTop | Keyboard-reachable creation request; never inserts/selects automatically |
| Loading / Error / EmptyText | Pending status that blocks selection, error status and empty text |

OnChange reports changes to the selection. OnSelect also reports choosing the current single item. Calling `PreventDefault` on the item event cancels both callbacks and keeps the popup open. OnSearchTermChange reports user edits, including undo and redo. App writes and automatic query resets stay silent.

In a FormField, use the selected ID as `Value`. Renaming an option or editing the popup search leaves the field clean. Disabling the enclosing field or submitting with the default `LoadingAuto` closes the popup without changing the selection or firing OnOpenChange.

The clear button is a sibling of the trigger. Style the trigger with Root and Trigger, group headings with Header and row adornments with ItemLeadingSlot and ItemTrailingSlot. Panel and Popup.Slots style the popup. See [native boundaries](compatibility.md#popover-native-boundaries).

### Caching and large data sets

Listbox indexes a new item snapshot when it changes. Unrelated updates do not scan the items, and only visible rows are built. Publishing data, filtering, Select All, prefix search and enumerating selected keys still cost time in proportion to the data.

### Remote search: reject stale results

Keep the query and selected ID in application signals. Use `ui.NewAsync` for cancellable requests, then pass the returned items to Listbox with `IgnoreFilter: true`. Put the query editor outside the loading/error boundary so it remains usable. Here `fetchItems(context.Context, string)` returns `([]nui.ListboxItem, error)` and respects cancellation:

```go
// In a component; app.Query and app.Selected are *ui.Signal[string].
results := ui.NewAsync(app.Query.Get, fetchItems)
nui.Input(theme, app.Query, nui.InputOptions{Label: "Search"})
ui.Errored(func(err error, retry func()) {
    ui.Text(err.Error())
    nui.Button(theme, "Retry", nui.ButtonOptions{}).OnClick(retry)
}, func() {
    ui.Loading(func() { ui.Text("Loading results…") }, func() {
        nui.Listbox(theme, app.Selected, results.Get, func() nui.ListboxOptions {
            return nui.ListboxOptions{Label: "Results", IgnoreFilter: true,
                Loading: ui.IsPending(func() { results.Get() })}
        })
    })
})
```

NewAsync cancels the preceding request when the query changes and cancels on unmount; an obsolete result cannot publish. Loading hides first-load content; on a later query, Listbox's Loading state makes the old results unavailable for activation. Error text and Retry belong to the app. The app controls debouncing and paging.

## Calendar, InputDate, and InputTime

These controls use native calendars and time segments. They bind application-owned signals and accept Options values or getters. Application writes are silent; effective user changes notify once.

| Component | Value signal | Interaction |
| --- | --- | --- |
| Calendar | `*ui.Signal[time.Time]` | Browse with keys; click, Enter or Space chooses |
| RangeCalendar | `*ui.Signal[ui.DateRange]` | Two choices complete a range in either direction; Escape cancels an unfinished choice |
| InputDate | `*ui.Signal[time.Time]` | A field button opens a single-month native calendar |
| InputDateRange | `*ui.Signal[ui.DateRange]` | A field button opens a single-month native range calendar |
| InputTime | `*ui.Signal[time.Time]` | Native hours/minutes and, with a 12-hour clock, an AM/PM segment |

Initialize single-date/time signals to the intended value. They always have a value; Go's zero time is a real date, not an empty field. An empty range is `ui.DateRange{}`. Native choices preserve the existing time of day and location; time editing also retains seconds and subseconds. The application owns time-zone and business rules.

### Calendar and RangeCalendar

Tab indicates the focused control. After a click, arrow keys show focus on the date grid. Activating a month button with Enter or Space after clicking it outlines the calendar panel.

Calendar's arrows move the cursor without choosing. Enter, Space or a click chooses the day. PageUp/PageDown moves by month, with Shift by year. Home/End goes to the beginning/end of the month. Native regional formats determine the first weekday and localized day/month names. RangeCalendar shows one to three months through `Months` (zero means one) and pages by that number. Wrap multiple months in a horizontal ScrollArea when the available width is small. The first choice previews a range. The second completes it and calls OnChange once if the range changed.

Color scopes the native accent palette; Size adjusts inherited text sizing while native cells keep their geometry. Root is the sole style slot. Native calendar roles, cell geometry, cursor and feedback remain native; this is not a claim of verified screen-reader output on every platform.

### InputDate and InputDateRange

Click or press Enter, Space or Down to open the calendar. Choosing closes it and returns focus; Escape follows native cancellation/dismissal. Both popup types show one month to fit compact layouts. Closing discards the local browsing cursor; application signals survive. Theme and supported field presentation changes retain an open calendar. Bind Disabled to the application flag; the enclosing nui Form/FormField disabled scope also closes the popup.

InputDateOptions and InputDateRangeOptions keep Label, Disabled, Color, Variant, Size, Highlight, Invalid, ErrorMessage and Root Slots. OnValueChange receives a time.Time from InputDate and a completed ui.DateRange from InputDateRange. Choosing the same range again closes the popup without calling OnValueChange. There is no date text editor, OnChange draft callback or OnSubmit text callback.

### InputTime

Up/Down changes the focused unit; numeric keys set it and move on after its digits. Left/Right or Tab moves among units. Regional settings determine the 12/24-hour clock and AM/PM placement. In 12-hour mode, stepping hours wraps within the current half-day; AM/PM changes separately. Native editing skips nonexistent daylight-saving times and preserves other fields of the time value.

InputTimeOptions keeps the same field presentation options and OnValueChange(time.Time). Its returned Element is the compound group: programmatic/Form error focus lands on the group, and Tab enters a segment. Clicking its FormField label focuses a native segment directly. The native segments support hardware numeric keys and a touch numeric keyboard, not text composition, clipboard editing, clearing or undo. Changing regional formats follows native segment lifetime; ordinary theme/size/variant changes retain the focused segment.

### Date and time scope

Use `time.Parse` and `time.Time` methods to import dates. Initialize single values explicitly and validate business limits in the app or Form.

Native Calendar and TimeInput treat Element.ReadOnly as accessibility metadata, not an editing lock. Use Disabled to prevent editing. For selectable, copyable read-only text, format the value and use ordinary Input with ReadOnly. See [compatibility](compatibility.md) for the tested native boundaries.

Business restrictions are validation rules, not disabled calendar cells. For example, serialize a booking date into a FormField and reject an earlier date from Form's Validate callback:

```go
nui.FormField(theme, func() nui.FormFieldOptions {
    return nui.FormFieldOptions{
        Name: "date", Label: "Booking date", Value: date.Get().Format("2006-01-02"),
    }
}, func(field nui.Theme) {
    nui.InputDate(field, date, nui.InputDateOptions{})
})
```

In the enclosing Form's Validate callback, compare the parsed date (or a fixed-width ISO date in the same calendar/time-zone policy) and return `nui.FormErrors{"date": "Choose a later date"}`. The input-date website example includes a complete working Form with error focus and submission counts.

## ColorPicker

ColorPicker binds a `*ui.Signal[s.Color]`; local channel drafts and notification timers belong to each mounted instance. The native saturation/value area, hue/opacity sliders, HEX field and swatches share the value with nui's R/G/B/A number fields (0–255). Use concrete colors such as `s.Hex("#22c55e")`, not palette tokens. An unset zero color is displayed as transparent without changing the model. Native controls use a separate sRGB display signal so application assignments, including wide-gamut colors, keep their exact value and remain silent.

Tab outlines each native color control. After a click, keyboard adjustments to the color area, sliders or swatches outline the native panel. The HEX and channel fields retain their editing feedback.

Size defaults to MD. XS–XL widths are 152, 160, 168, 176 and 184 DIP, and text follows the field size. The native saturation area keeps a 160-DIP height. Theme, size and supported part changes retain editing state and do not change sibling native themes.

The value updates immediately. OnChange defaults to a 50 ms leading/trailing throttle; `Throttle: nui.Set(time.Duration(0))` reports every effective change. Application writes are silent and cancel a pending notification. Explicit/nui-scope disabling and unmount also cancel it. Both HEX and RGBA fields follow a color set by the callback, even when it restores the previous color. This update sends no second notification.

HEX accepts 3, 4, 6 or 8 digits; invalid text retains the last valid color and normalizes on blur. Undo or redo in HEX or any RGBA field uses the same notification throttle as typing when the color changes. A channel edit produces sRGB and discards stale wide-gamut metadata.

A FormField tracks the channel drafts together. Validation focuses the first invalid channel, or the red channel for a field-level error. Clicking the caption focuses the native saturation control. The native panel stays LTR inside an RTL form so its pointer, keys, gradients and thumbs agree. The saturation/brightness control, hue and opacity sliders, HEX field, swatches and numeric controls follow the locale.

Styles are Root, Panel, Body (RGBA fields), Item (channel row) and Label. Native internal axes, tracks, HEX and swatches are not independently styleable. There is no HSL/CMYK/Lab, wide-gamut editing or screen color picking. The app owns color serialization.

## Table

### Prepare rows and columns

Table takes items, a key function, columns and options. Items may be a slice, a function, a signal or a memo of a slice. Every key must be unique; string keys must also be non-empty. String and integer keys, including named types, zero and the full uint64 range, are supported.

```go
type TaskRow struct {
    ID string
    Title string
}

tasks := ui.NewSignalFunc([]TaskRow{
    {ID: "task-1", Title: "Collect requirements"},
    {ID: "task-2", Title: "Review the docs"},
}, slices.Equal)
selected := ui.NewSet[string]()

// In the view:
table := nui.Table(theme, tasks, func(row TaskRow) string { return row.ID }, []nui.TableColumn[TaskRow]{
    {ID: "title", Title: "Task", Width: 240, Value: func(row TaskRow) string { return row.Title }},
}, nui.TableOptions{Label: "Task list", Height: 320, Selected: selected})
```

Replace the slice from a handler, without mutating a slice already published to the signal. Rows whose keys and items stay the same keep their elements, focus and selection. A changed item remounts that row's cells. Keys no longer present in the items remain in the selected set; remove them explicitly when the application needs that policy.

### Sorting, selection, and custom cells

Each cell takes its accessible name from its content. A plain cell uses the text returned by `TableColumn.Value`. For a custom `Cell`, give icon-only controls a label so the cell has a meaningful name. The first column's `Value` still names the row when provided.

| Option or column field | Purpose |
| --- | --- |
| `TableColumn.Compare` | Stable local sorting, without changing the input slice |
| `TableColumn.Sortable` | Defaults to whether Compare is set; true without Compare requires ManualSorting |
| `TableColumn.Cell` | Makes custom content once per mounted cell, receiving its item |
| `Selected` / `Active` | A `*ui.Set[K]` of selected keys and a `*ui.Signal[K]` for the active record |
| `Sort` / `SortBy` | A `*ui.Signal[ui.SortOrder]` or a `*ui.Signal[[]ui.SortOrder]` for multi-column sorting |
| `ManualSorting` | Preserves the input order while headers update the sort signals |
| `Columns` | A `*ui.Signal[ui.TableLayout]` holding column widths and order |
| `Cells` | A `*ui.Signal[ui.ColumnRange]` enabling native cell-block selection |
| `RowHeight` | Fixed body-row height in DIP; 0 fits each row to its tallest cell, with the default minimum height |
| `EndReached` / `NearEnd` | Requests more rows after user scrolling approaches the end |

The table reads the signal and set pointers when it is made; their values remain reactive. Leave a pointer nil to keep that state inside the instance. To bind a different signal, mount a new table. Other changing options can be returned from an options function, including Height, RowHeight, Disabled, Loading and ManualSorting.

A click sorts by a column; Shift-click or Ctrl/Cmd-click adds a column when SortBy is supplied. Clearing the sort restores input order. Comparators may read signals to follow external sort inputs. Columns also accept Width, MinWidth, MaxWidth and Align. Numeric keys use `KeyedTableOptions[K]`; `TableOptions` is the string-keyed alias.

OnChange runs once per user gesture: a cursor move, selection, sort, or completed column move, resize or fit. Sorting also calls OnSortChange once. OnActivate receives the row key on Enter or double-click. App writes to the items, selection, sort and layout are silent. Read `Selected.PeekLen()` or `Selected.PeekHas(key)` in handlers when only a selection summary is needed.

```go
layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
// Load a saved layout into this signal before making the table.
nui.Table(theme, tasks, func(row TaskRow) string { return row.ID }, columns, nui.TableOptions{
    Label: "Tasks", Columns: layout,
    OnChange: func() { saveLayout(layout.Peek()) },
})
```

The returned `TableElement` embeds the outer element and exposes the native table through `.Table`. Configure native HeaderMenu, CellMenu and selection presentation there. Use `.Table.Rows.ScrollTo(key)` and `.Table.Rows.ScrollToEnd()` from handlers to scroll. The active row follows its key across sorting and item replacement; removing it prevents Enter from activating another record. With Cells, clicking a `RowHeader` column selects whole rows; row-header columns never sort.

In row selection mode, a plain click selects one row. Ctrl-click (Cmd-click on macOS) toggles a row and Shift-click extends the range. To toggle a row without holding a modifier, call `table.Table.Toggles()` just after creating the table. To limit toggling to a region, use `ToggleAt` instead. This example uses the leftmost 28 DIP of each row, measured from the physical left edge even in RTL.

```go
table.Table.ToggleAt(func(_ TaskRow, at ui.Point) bool {
    return at.X < 28
})
```

Outside that region a plain click selects only the clicked row. Shift-click still extends the range in both modes. With `Cells` enabled, toggling also affects clicks on row headers inside the toggle region. Leave row headers outside that region if clicking one should replace the previous selection.

The header and body reserve the same space for the vertical scrollbar, on the left in RTL. Right-clicking a row to open its menu returns focus to the list. Focus changes alone trigger no callbacks. Typing to edit is off by default.

In row selection mode, hovering over an unselected row fills it with `Elevated` at 50% opacity. Selected rows keep their selection color and use the accent while the table has focus. A [popup on the table root](compatibility.md#table-popup-selection) can temporarily dim selection. Call `.Table.Rows.KeepAccent()` to keep the accent outside the table. Custom cells inherit the selection style unless explicitly styled.

### Filtering and scope

Compute filtered or paged items in a memo or publish them to a signal. EndReached runs once per approach to the end, after the frame's layout, with the last visible row index. NearEnd 0 means the last row alone. Initial display, resizing, re-sorting, appending items and app-driven scrolling do not invoke it. Start loading in its handler, cancel pending work on unmount and publish results with a captured context's `Post`.

EmptyText and BuildEmpty set the empty content. Loading shows a loading bar over existing data; LoadingColor and LoadingAnimation configure it using Progress's presets. With no data, BuildLoading replaces the empty content. Caption supplies an accessible description and BuildCaption makes a visible title. Content callbacks run once per mount. Height defaults to 320 DIP; the header stays above the scrolling body and is unaffected by RowHeight changes.

Slots styles Root, CaptionSlot, Body, Panel, Item, Label, EmptySlot, LoadingSlot, Indicator and SeparatorSlot. Set `s.Background` in SeparatorSlot for the header divider; a column's Item and Label slots override the table's corresponding slots. Native headers and whole rows are not separate nui slots.

Rows are virtualized, but every column of a visible row is built by default. The returned native table offers optional column virtualization. Local sorting runs on the UI thread; large collections should use background or remote sorting with ManualSorting. `Fixed` prevents moving and resizing a column; it does not freeze it during horizontal scrolling. The nui column API does not expose frozen columns, multi-level headers, row expansion or grouping. Sortable headers take Tab focus and sort with Enter or Space.

The [manual sorting example](../examples/table-manual-sorting/main.go) runs a cancellable worker over an immutable snapshot. It publishes through the mounting context's `Post`, rejects obsolete results, and cancels on unmount. Run it with `CGO_ENABLED=0 go run ./examples/table-manual-sorting`; the returned order is displayed without a second local sort.

## Tree

`Tree(theme, value, expanded, items, options)` takes a selected-ID signal and an expanded-ID set. `TreeMultiple` takes a selection set instead of that signal. Items accept a slice, getter, signal or memo of `[]TreeNode`. IDs must be non-empty and unique across the hierarchy; publish fresh immutable snapshots instead of mutating their slices. Selection is independent: choosing a parent or child does not change any other node.

The native TreeBase owns hierarchy, virtual rows, levels and expansion accessibility. Clicks focus the tree without outlining the row. Tab and keyboard navigation outline the active row independently of selection. Up/Down, Home/End, PageUp/PageDown and typeahead move the outline. Enter/Space chooses. Left/Right collapse/expand or move to the parent/first enabled child, mirrored in RTL. Disabled nodes are skipped. Loop wraps Up/Down. SelectionToggle is the default; SelectionReplace replaces on a plain activation, Ctrl/Cmd toggles, and Shift extends a visible range in multiple mode. Ctrl/Cmd+A selects enabled visible nodes.

A row click selects and toggles expansion by default; ExpandOnClick=false leaves expansion to the arrow and keys. OnSelect and OnToggle receive pre-action TreeEvent state; PreventDefault cancels only that action, and a node's handler overrides the matching tree handler. Publishing replacement data in a handler cancels the old action. OnChange reports effective user-selection changes; OnExpandedChange reports pointer/key expansion changes as sorted IDs. Application writes, pruning removed keys, default expansion and child publication are silent. Native assistive expansion actions directly write the bound expansion set; Watch that set when every source matters.

Nil Children means a leaf; an empty non-nil slice remains an expandable branch, with the native expansion metadata and a folder/arrow. DefaultExpanded applies only when a new ID enters the mounted instance, so updating children never reopens an existing collapsed branch. Removed node IDs are pruned from selection and expansion. Store initial expansion in the application set when it must persist across unmount/remount.

Nested defaults to true: child surfaces are inset and ancestor lines are drawn even with ancestors offscreen. False keeps full-width surfaces and indents their content. Both retain native virtualization. Root, List, Item, Leading, Label, Trailing, Indicator and EmptySlot styles use Slots; a node's Item/Leading/Label/Trailing override tree-level styles. Indicator Background and Width control guide lines. Custom Build/BuildLeading/BuildTrailing callbacks receive a `func() TreeItemState`; use that getter inside property bindings and keep the content non-interactive. Builders run once per content mounting, not on every selection change.

Applications compute cascading selection or loading/error presentation explicitly. The website example owns a cancellable timer and request generation; collapse, replacement, reset and disposal cancel it, and a valid cached publication still leaves a collapsed branch closed. For real I/O, capture the window Context in the view, start a context-cancellable goroutine from a handler/Watch, publish with Context.Post, and reject results after request/data replacement or unmount. Keep these requests in application code, outside the component.

Only visible rows and native overscan are built. Publishing a hierarchy validates/indexes its nodes; expansion updates traverse visible branches. Each shown row's guide elements depend on its depth. These costs are data-dependent, not constant for every tree shape. There is no tree drag and drop.

## Style part index

| Component | Parts |
| --- | --- |
| Form | Root |
| Listbox | Root, Editor, LoadingSlot, LoadingIconSlot, List, Label (group heading), SeparatorSlot, Item, Leading, Body, ItemLabelSlot, Description, Trailing, Indicator, EmptySlot |
| SelectMenu | Root, Trigger, Leading, Label, Trailing, Close, Editor, Panel, List, Header (group heading), SeparatorSlot, Item, ItemLeadingSlot, Body, ItemLabelSlot, Description, ItemTrailingSlot, Indicator, LoadingSlot, LoadingIconSlot, EmptySlot. Use `Popup.Slots` for the popover |
| InputDate / InputDateRange / InputTime | Root |
| InputNumber | Root, Editor, Leading, Trailing, IncrementSlot, DecrementSlot |
| InputTags | Root, Editor, Leading, Trailing, Body, Item, Label, Close, Indicator |
| PinInput | Root |
| InputRating | Root, Item, Indicator, IconSlot, EmptyIconSlot |
| Calendar / RangeCalendar | Root |
| Table | Root, CaptionSlot, Body, Panel, Item, Label, EmptySlot, LoadingSlot, Indicator, SeparatorSlot (the header divider) |
| Tree | Root, List, Item, Leading, Label, Trailing, Indicator, EmptySlot |
| ColorPicker | Root, Panel, Body, Item, Label |
| RangeSlider | Root, Indicator, Thumb. Set the fill with `s.Background` on Indicator or Thumb |

InputNumber uses `Slots` for every listed part. Columns can override Item and Label, after the table-level overrides. Parts that are not listed cannot be styled.

## Examples

| Command or page | Content |
| --- | --- |
| The Gallery's Advanced forms, Dates & color, and Task browser pages | Specialized inputs, dates, colors, and data |
| `go run ./examples/settings` | The Project setup form and a cancellable submission |
| `go run ./examples/data-browser` | Search, filters, Table and Tree, editing by ID, and Toast |

InputTags, PinInput, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the [IME cancel issue](compatibility.md#canceling-ime-composition).
