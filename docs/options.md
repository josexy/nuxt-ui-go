# Options and defaults

Use this page to look up defaults and common behavior switches. For a first introduction, start with the [component guide](README.md); each component's full behavior is on its own page.

| What you want to change | Where to look |
| --- | --- |
| Turn off a feature that is on by default, or set a value to 0 | [Unset, zero, and default values](#unset-zero-and-default-values) |
| Horizontal or vertical layout | [Orientation](#orientation) |
| Selection policies, search reset, and pagination | [Selection and pagination](#selection-and-pagination), [InputMenu values and search](#inputmenu-values-and-search) |
| Slider, tab, accordion, and overlay switches | [Common options by component](#common-options-by-component) |
| Keyboard and assistive technology limits | [Limitations](#limitations) |

## Unset, zero, and default values

A Go zero value is not always what a component uses: Pagination treats `PageSize: 0` as 10. Fields that must tell "unset" from an explicit `false` or `0` use `Optional[T]`.

| What you write | Meaning |
| --- | --- |
| Omit the field, or write `nui.Optional[T]{}` | Use the component's default |
| `nui.Set(false)` | Explicitly turn the option off |
| `nui.Set(0)` | Explicitly use 0; the field's range still applies |
| A plain bool, numeric, or enum field | Assign directly; check how the component treats the zero value |

For example, `Close: nui.Set(false)` hides the Toast close button, and `SiblingCount: nui.Set(0)` shows no sibling pages, whereas `Siblings: 0` means the default of 2.

### Frequently checked defaults

| Component | Defaults |
| --- | --- |
| Pagination | PageSize=10, Siblings=2, ShowEdges=false, ShowControls=true, Size=MD |
| Toggle / ToggleGroup | Inactive Neutral/Ghost, active Primary/Soft, MD. Groups: Horizontal, 4 DIP gap, RovingFocus and Loop true, PreventDeselect=false |
| InputTags / InputRating / Slider | AddOnPaste=false / Hoverable=false / Step=1 |
| SelectMenu | SearchInput=true; the query resets after a selection and after closing |
| Carousel / FileUpload | Arrows=false / Layout=UploadGrid; Dropzone, Interactive, FileDelete, and Preview true; PreviewHeight 320 DIP |
| Sidebar | Resizable=false; Collapsible, Toggle, and AutoClose true; 256 and 64 DIP wide |
| HeaderLayout / FooterColumns | Empty Title / 160 DIP minimum column width, 32 DIP gap |
| Popover / Toast | Dismissible=true / Close and Progress true |
| Listbox / Accordion | HighlightOnHover=true / Collapsible=true |
| Calendar | Primary, Solid, MD. FixedWeeks, MonthControls, YearControls, ViewControl true. NumberOfMonths=1, YearsPerPage=12 |
| ColorPicker | MD; Throttle 50 ms when unset, while the bound color updates immediately |
| InputDate / InputTime | ShowCalendar=false / clock from the locale, minute granularity. Step fields treat 0 as 1 |
| InputNumber | Step=1; StepSnapping, FocusOnChange, Increment, Decrement, and wheel changes on |

Use enum names such as `UploadLayoutDefault` rather than their underlying numbers.

## Orientation

Use `nui.Horizontal` and `nui.Vertical`. Components that default to vertical take an `Optional[Orientation]`, written `nui.Set(nui.Horizontal)`; plain `Orientation` fields are assigned directly. Some components also have a `Vertical` or `Horizontal` bool.

| Options | Field type and default | What changes |
| --- | --- | --- |
| FormFieldOptions | Optional; Vertical | The label above or beside the input |
| AlertOptions / ToastOptions | Optional; Vertical | The actions below or beside the body |
| ListboxOptions | Optional; Vertical | A vertical list, or a horizontal one with a fixed ItemWidth |
| InputNumberOptions | Orientation; Horizontal | Buttons on either side, or stacked to the right |
| ToggleGroupOptions | Orientation; Horizontal | Button row or column and matching arrow keys |
| InputRatingOptions / RangeSliderOptions | Orientation; Horizontal | The direction of the stars or slider and its arrow keys |
| ProgressGroupOptions | Orientation; Horizontal | The track direction; vertical is 160 DIP tall |
| CarouselOptions | Orientation; Horizontal | Layout, dragging, and arrow keys together |

```go
nui.FormField(c, t, nui.FormFieldOptions{
    Label: "Workspace",
    Orientation: nui.Set(nui.Horizontal),
}, func(inner nui.Theme) {
    nui.Input(c, inner, &state.Name, nui.InputOptions{})
})

nui.RangeSlider(c, t, &state.Low, &state.High, nui.RangeSliderOptions{
    Label: "Budget",
    Orientation: nui.Vertical,
    Min: 0, Max: 100, Step: 5, MinStepsBetweenThumbs: 2,
})
```

Changing orientation keeps focus, drafts, and selections. Horizontal keys follow the writing direction in components that support RTL.

## Selection and pagination

### Single selection, multiple selection, and reselecting

| Component or option | Behavior |
| --- | --- |
| `Select(*T)` / `SelectMultiple(*SelectionState[T])` | One value or a set, both reading options from a [SelectState](inputs.md#submitted-data-and-selectionstate) and sharing SelectOptions and ComponentSelect styles |
| `ToggleGroup(*T)` / `ToggleGroupMultiple(*SelectionState[T])` | Single deselection writes the zero value of `T` unless `PreventDeselect: true` (ignored by multiple). Arrows move focus without selecting; `RovingFocus` and `Loop` default true |
| `SelectionToggle` | Listbox's default: activating the current item again deselects it |
| `SelectionReplace` | Activating an item replaces the selection; SelectMenu always uses it for single selection |
| Multiple selection with replace | Shift+arrows, Home, and End extend a range; Ctrl/Cmd+A selects all available items |
| `CheckboxGroup.Max` | At the limit, unchecked items stay focusable but cannot be checked, and report read-only |

### SelectMenu search and reset

`SearchInput: nui.Set(false)` hides the search field, but a retained Query still filters; ExternalFilter or IgnoreFilter skip local filtering. `ResetSearchTermOnSelect` and `ResetSearchTermOnBlur` control clearing the query after a selection and after closing (by Escape, an outside click, or the app).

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
| RangeSlider | Thumbs can cross and swap. Moves closer than `Step × MinStepsBetweenThumbs` are rejected. The tooltip shows each value |
| Tabs | ActivationMode defaults to ActivationAutomatic; with ActivationManual, arrows only move focus and Enter or Space activates |
| Accordion | Collapsible defaults to true; false in single mode stops the open item from closing on a second click. Multiple ignores it |
| Collapsible / Accordion | Disabled affects only headers. KeepMounted (false) keeps hidden content mounted |

### Overlays and notifications

| Component | Common options and behavior |
| --- | --- |
| Popover | Mode PopoverClick (default) or PopoverHover; OpenDelay and CloseDelay apply only in hover mode. In hover mode the pointer can cross the gap to the panel |
| Tooltip | Placement and Offset set the position; Open binds the state; DelayDuration sets the hover delay |
| Modal / Slideover | CloseButton, Close, and CloseIcon configure the close button; `Transition: nui.Set(false)` skips the animation; OnClosePrevent reports blocked closes |
| Toast | Close and Progress toggle the close button and countdown bar. An action with `Close: nui.Set(false)` keeps the toast open |
| DropdownMenu / ContextMenu | Size MD and Loop false by default. Filter and SearchTerm enable filtering; MenuItem.Content configures a submenu |

## InputMenu values and search

### Choose what to store

| Mode | State fields |
| --- | --- |
| Single selection | `SearchState.Selected` holds the selected ID; Query holds the draft |
| Multiple selection | `SelectedValues` (a `SelectionState[string]`) holds the IDs, shown as tags |
| InputMenuAutocomplete | Query is free text, and Selected keeps the last chosen ID. Forces single selection and allows custom text |

OnValuesChange reports changes to a multiple selection, and OnSelect the ID just chosen.

### Local or external search

By default the search is a case-insensitive substring match on Label. FilterFields can list `label`, `description`, and `value`. `ExternalFilter: true` shows the options you pass without filtering; use QueryState or your own service for requests. Changing an option's identity, label, description, or disabled state closes an open panel.

### Creating options

With OnCreate, a keyboard-reachable create row appears when nothing matches; with CreateWhenAlways, whenever no option has the query as its value. Creating only sends a request: the query and open state stay, nothing is selected, and your app adds the option to the data.

### Opening and resetting

OpenOnClick and OpenOnFocus default to false; typing, the arrows, and the trailing button still open the menu. Loop defaults to false and HighlightOnHover to true.

ResetSearchTermOnSelect and ResetSearchTermOnBlur (both true) control the draft after a selection and after closing: single selection restores the selected label, and multiple selection clears the draft. Autocomplete ignores Multiple, ResetSearchTermOnSelect, and ResetModelValueOnClear, fills in the chosen suggestion's text, and keeps free text on blur.

ResetModelValueOnClear (true) affects only the clear button. Deleting text with the keyboard never clears the selection.

## Examples

The Gallery's **Props & behavior** page demonstrates loading, selection limits, tags, manual Tabs, search reset, pagination, overlays, and file previews, and the **Orientation** page orientation switching. See [Run the examples](../README.md#run-the-examples).

## Limitations

Slider and RangeSlider expose their value, range, and step to assistive technology, but MyGo has no orientation metadata, so vertical sliders are not reported as vertical. InputRating uses a single-focus slider role.

FormField associates labels only with this library's controls; associate custom MyGo controls yourself. Go options follow this library's API, so Nuxt Vue props cannot be copied directly. For platform, IME, and screen reader verification, see [Compatibility and known limitations](compatibility.md).
