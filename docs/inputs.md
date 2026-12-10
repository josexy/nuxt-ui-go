# Inputs, selection, and fields

Your app stores input values and selections; components display them and handle interaction. Pick a component below, then read its section. For where to keep state and what the example variables mean, see [How component calls work](README.md#how-component-calls-work).

| What you need | Component |
| --- | --- |
| Single-line or multiline text | [Input / Textarea](#input-and-textarea) |
| A label, description, and error text, or several controls joined into one row | [FormField / FieldGroup](#formfield-and-fieldgroup) |
| A toggle, checkboxes, or mutually exclusive options | [Checkbox / RadioGroup / Switch](#checkbox-checkboxgroup-radiogroup-and-switch) |
| A number set by dragging | [Slider](#slider); for two values, [RangeSlider](forms-data.md#rangeslider) |
| A dropdown select, or suggestions while typing | [Select / InputMenu](#select-and-inputmenu); for a popup with its own search field, [SelectMenu](forms-data.md#selectmenu-searchable-popup) |
| A custom popup panel or a scrolling region | [Popover / ScrollArea](#popover-and-scrollarea) |

For a runnable example that combines these components, run `go run ./examples/settings`.

## State, themes, and events

### Storing values and control state

Keep input values, selected IDs, component states, open flags, and Handles in your app model, separately for each window. Do not keep Elements, Contexts, or parts across builds. Call `c.Key(stableID)` before each dynamic control.

### Sizes, variants, and disabled state

Input controls have sizes XS–XL (MD by default) with base single-line heights of 24, 28, 32, 36, and 40 DIP. Taller fonts make them taller; for example, Chinese fallback fonts on Linux can make an MD Input taller than 32 DIP.

Input, Textarea, Select, and InputMenu support these variants:

| Variant | Effect |
| --- | --- |
| Outline | The default bordered style |
| Soft / Subtle | A field with a background |
| Ghost | A low-emphasis look |
| None | No background or focus ring; an error border still shows |

Fields do not accept Button's Solid or LinkVariant. Color sets the focus and selection accent; with Neutral, focus and highlight borders use `InvertedBackground`. Field surfaces fade their background, border, and focus ring over `Motion.Transition` when hover, focus, or validity changes.

Size comes from the instance, then the enclosing FormField or FieldGroup, then the component default (set with `WithComponent(ComponentInput, ...)`). A control under a disabled field or ancestor cannot re-enable itself.

### Focus and callbacks

Fields show an accent border and focus ring while focused. Read-only fields can still be focused, selected, and copied. An open Select panel inherits its trigger's disabled state.

`Changed` and `Submitted` report the input notifications of the current build, and `OnClick`, `OnChange`, and `OnSubmit` run after the build. Put business logic in these callbacks; `Build` and `Style` only describe the current UI.

Focus moved by the keyboard or by a component scrolls the surrounding scroll containers as little as needed to show the target and its focus ring. If the viewport cannot fit the full ring, showing the control takes priority. This covers roving focus in Tabs and menus, Form focusing its first invalid field, and focus returning to a trigger when an overlay closes. A pointer press focuses a control without scrolling, and unchanged rebuilds preserve the user's scroll position. To move focus from app code without scrolling, pass `ui.FocusOptions` to the element's Focus:

```go
cell := ui.Box(c.Key(id)).Focusable()
if app.restoreFocus == id {
	cell.Focus(ui.FocusOptions{PreventScroll: true})
}
```

For deferred actions, keep a `ui.Handle` in app state and bind it during each build. Call `FocusWith` on that persistent handle to preserve scrolling:

```go
// app.Target is a persistent ui.Handle.
ui.Box(c.Key("target")).Focusable().Bind(&app.Target)
nui.Button(c.Key("restore"), theme, "Restore focus", nui.ButtonOptions{}).
	OnClick(func() { app.Target.FocusWith(ui.FocusOptions{PreventScroll: true}) })
```

Ordinary `ui.Handle.Focus` and component `ReturnFocus` options still reveal their target; the explicit app request above does not change those defaults. Input and Textarea return the field itself, which takes the focus: focus it, or keep it with `.Ref`, through the returned element. See [Compatibility](compatibility.md#accessibility-and-motion).

## Input and Textarea

### Bind a string

Here `app.Name` and `app.Bio` are `*ui.Signal[string]` fields of the window's model, made with `ui.NewSignal("")`:

```go
nui.Input(theme, app.Name, nui.InputOptions{
    Label: "Name",
    Placeholder: "Enter your name",
    Clearable: true,
    OnChange: func(value string) { app.NameError.Set("") },
})
nui.Textarea(theme, app.Bio, nui.TextareaOptions{
    InputOptions: nui.InputOptions{Label: "Bio", Placeholder: "Tell us about yourself"},
    Rows: 3,
    MaxRows: 6,
    AutoResize: true,
})
```

Typing writes the signal, and the app's writes show in the field without running OnChange. The signal must not be nil; an empty string is a valid value. Options are an `InputOptions` (a `TextareaOptions` for Textarea) or a function returning one, which the field follows in place: a new color, size, invalid flag, placeholder or icon keeps the focus, the caret, the selection and what an input method is composing.

### Common options

| Option | Purpose |
| --- | --- |
| Label / Placeholder | The accessible name and the placeholder text (Dimmed by default) |
| Invalid / ErrorMessage | Mark the control invalid; ErrorMessage is read as the reason. To show error text below it, use FormField.Error |
| Disabled / ReadOnly | ReadOnly allows selecting and copying but not editing, and turns IME off |
| Password | Hides the text in single-line Input; assistive technology gets no plain-text value |
| Leading / Trailing / Avatar | Icons on either side, and a leading avatar when there is no leading icon or spinner |
| Loading / LoadingIcon / LoadingTrailing | A spinner; the input stays editable. LoadingTrailing moves it to the end unless Leading is set |
| Clearable / ClearLabel | A clear button and its name |
| MaxLength | The most UTF-16 code units the user can insert; 0 or less means no limit |
| Highlight / Color / Variant / Size | Appearance. Highlight keeps the accent border when unfocused; an error takes precedence |
| OnChange / OnSubmit / OnClear | User changes, submitting, and clearing |

### Editing and clearing

MyGo's native editor handles editing, selection, clipboard, undo, and IME. It applies MaxLength as text is inserted: a partly accepted paste never splits a character, and a rejected insertion changes nothing and fires no OnChange. Values your app writes are not truncated and fire no notifications.

The clear button appears only when there is text and the input is not read-only. Each clear empties the field as one undoable edit, calls OnChange and OnClear once, and leaves the focus in the field. As in MyGo's SearchField, the clear button is no stop of Tab: keyboard users select the text and delete it, and assistive technology can still press the button by its name.

**Known IME issue:** if you select text, start an IME composition, and cancel it, the selection is lost; undo restores it. See [Canceling IME composition](compatibility.md#canceling-ime-composition).

### Textarea rows

Rows defaults to 3. With AutoResize, the textarea grows with its content up to MaxRows (0 or less means no limit) and then scrolls. Enter and Shift+Enter insert a newline; Cmd+Enter (Ctrl+Enter on Windows and Linux) calls OnSubmit, as MyGo's TextArea does. Textarea has no password mode, resize handle, character counter, or rich text.

### The field element and its parts

Input returns the `*ui.TextInputElement` and Textarea the `*ui.TextAreaElement` that edits the text: the field itself. Style it (`.Style(s.Width(s.Fill))`), focus it (`.Focus()`), keep it with `.Ref`, or use MyGo's editing calls on it, such as `SetTextSelection`, `ReplaceText` or `OnTextKey`. Its icons, avatar, loading icon and clear button sit inside it, over its padding, as in Nuxt UI's input and MyGo's SearchField.

The parts are Root and Editor, which both style the field (Root its frame, Editor its text, after Root), and Leading and Trailing, the icon, avatar or loading icon at either end. Set them in `Decoration.Slots`, or theme-wide in `ComponentTheme.Slots` for `ComponentInput` and `ComponentTextarea`.

## FormField and FieldGroup

### FormField: labels, descriptions, and errors

FormField associates its Label, Description, Help, Hint, Error, and Handle with the first control inside it that supports field binding. Clicking the label activates that control. Use one FormField per input, and associate labels with custom MyGo controls yourself.

`Required` shows an asterisk and adds a "required" description to the control. **It does not validate**; your app or Form does.

The label area (Label, Hint, Description) sits above the control, or beside it with `Orientation: nui.Set(nui.Horizontal)`. Help or Error appears below the control, and Error takes precedence. When Error is empty, a Form error for a touched field is shown instead.

The parts are Root, Header (the label area), Body (control plus help or error), Label, Hint, Description, Help, and ErrorSlot. There is no equivalent of Nuxt UI's `error=true`/`false`, `errorPattern`, or field-level deferred validation.

### FieldGroup: join several controls

FieldGroup joins controls into one continuous row:

```go
nui.FieldGroup(c, theme, nui.FieldGroupOptions{Size: nui.MD}, []nui.FieldGroupItem{
    {ID: "name", Build: func(c *ui.Context, inner nui.Theme) ui.Element {
        return nui.Input(c, inner, &app.Name, nui.InputOptions{Label: "Name"}).Grow(1)
    }},
    {ID: "check", Build: func(c *ui.Context, inner nui.Theme) ui.Element {
        return nui.Button(c, inner, "Check", nui.ButtonOptions{
            Variant: nui.Outline,
        }).OnClick(app.Check)
    }},
}).FillWidth()
```

Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

Disabled passes down to the items. Size comes from the instance, then the ComponentFieldGroup default, then the enclosing FormField. Each control keeps its own Tab stop. MyGo has no public z-index, so a neighbor drawn later can cover part of a focus ring along a shared edge.

## Checkbox, CheckboxGroup, RadioGroup, and Switch

### Choose a binding type

| Component | Bound value | Use for |
| --- | --- | --- |
| Checkbox / Switch | Non-nil `*bool` | A single on/off state |
| CheckboxGroup | Non-nil `*[]T`, T comparable | Several selectable items; nil means none |
| RadioGroup | Non-nil `*T` | Mutually exclusive items; for "none", use Optional[T] or an explicit option |

Option values must be unique; labels can repeat. Selected values missing from the options are kept until your app removes them, and RadioGroup never resets a missing value to the first item. For a tri-state checkbox, use [CheckboxTri](forms-data.md#checkboxtri).

### Options and keyboard

Checkbox and Switch share ToggleOptions (CheckboxOptions and SwitchOptions are aliases): Label, Description, ErrorMessage, Disabled, Invalid, Color, Size, OnChange, and Decoration. Loading, LoadingIcon, and UncheckedIcon apply only to Switch; a loading Switch cannot be toggled. The groups use ChoiceGroupOptions, which adds Horizontal, Loop, Max (CheckboxGroup only), and a parameterless OnChange.

| Option | Values |
| --- | --- |
| Variant | ChoiceList, ChoiceCard, or ChoiceTable. A selected card is tinted, so it stays visible with the indicator hidden |
| Indicator | IndicatorStart, IndicatorEnd, or IndicatorHidden |
| Highlight | Emphasizes the border or indicator, even when unchecked |
| CheckedIcon / Option.Icon | Replaces the check mark; with the indicator hidden, an explicit icon shows above the label |

ChoiceTable on a single Checkbox and Variant/Indicator on Switch are native extensions; on the groups they match Nuxt UI.

Checkbox and Switch toggle on click or Space. Each group is one Tab stop: Left/Right (horizontal) or Up/Down (vertical) move between items, Home and End go to the ends, and disabled items are skipped. In CheckboxGroup the arrows only move focus and Space toggles; in RadioGroup moving also selects. Loop defaults to false for checkbox groups and true for radio groups. At CheckboxGroup's Max, unchecked items stay focusable but refuse to be checked.

OnChange runs once per toggle. At Full motion the Switch thumb slides over 200 ms while the track fades; under reduced motion only the track fades.

| Component | Parts |
| --- | --- |
| Checkbox | Root, Indicator, Leading, Label, Description |
| Switch | Root, Indicator, Thumb, Label, Description |
| CheckboxGroup | Root and Item style the group and rows; other parts and Style pass to each Checkbox |
| RadioGroup | Root, Item, Indicator, Leading (the icon in hidden mode), Label, Description |

## Slider

Slider binds a non-nil `*float64`. The range defaults to 0–100 with Step 1 (Step 0 means 1). Min and Max are `Optional[float64]` and must be finite with Max > Min. Values set from outside are clamped, and non-finite values count as 0.

The accessible name is Label, then the FormField label, then a localized "Slider". The label is not drawn. User actions snap to multiples of Step from Min without floating-point noise, so 0.2 + 0.1 shows 0.3.

| Action | Behavior |
| --- | --- |
| Arrow keys | One Step, following the orientation, Inverted, and RTL |
| PageUp/PageDown, Shift+arrow | 10 Steps |
| Home/End | The bounds |
| OnChange / OnCommit | Live changes / the end of a key press or drag that changed the value |

Disabling the slider or a parent cancels a drag without OnCommit. With `Tooltip: true`, hovering or focusing the thumb shows the value. `UI[Indicator].Background` sets the filled track and thumb border and `UI[Thumb].Background` the thumb fill; other Indicator and Thumb fields have no effect, and Style receives only Root. For vertical sliders and their accessibility limits, see [Sliders, tabs, and accordions](options.md#sliders-tabs-and-accordions).

## Select and InputMenu

### Choose an interaction

| What you need | Use |
| --- | --- |
| Pick one item from a list | `Select`, bound to `*T` |
| Pick several items | `SelectMultiple`, bound to `*SelectionState[T]` |
| Suggestions while typing | `InputMenu`, bound to `*SearchState` |
| A trigger with a search field in the popup | [SelectMenu](forms-data.md#selectmenu-searchable-popup) |

Select and InputMenu share `Option[T comparable]` with Value, Label, Description, Disabled, Icon, and Build. Value is the identity: it must be unique and equal to itself (so not NaN). Fill in Label even with a custom Build, for search and assistive technology. Lists are virtualized and call Build only for rows near the viewport, so never put business logic in it.

### Submitted data and SelectionState

Choice controls read their data from persistent state instead of a slice on every build:

| Component | Submit data with | Selection |
| --- | --- | --- |
| Select | `SelectState[T].SetOptions` | `*T` |
| SelectMultiple | `SelectState[T].SetOptions` | `*SelectionState[T]` |
| InputMenu, SearchSelect | `SearchState.SetOptions` | `SearchState.Selected`, or `SelectedValues` with Multiple |
| [Listbox, ListboxMultiple](forms-data.md#listbox-a-selectable-list-shown-inline) | Items as a slice, function, signal or memo; nothing to submit | `*ui.Signal[string]`, or `*ui.Set[string]` |
| [SelectMenu](forms-data.md#selectmenu-searchable-popup) | `SetItems` on its state | `*SelectionState[string]` |
| [DropdownMenu, ContextMenu](overlays-navigation.md#dropdownmenu-and-contextmenu) | `MenuState.SetItems` | None |

Call the setter during setup or in the action that changes the data, **never unconditionally in the view**. It copies what you pass, so later edits to your slice need another call. Callbacks and icons are kept by reference and run later, so capture app state in them, never an Element or Context. Invalid data (a duplicate ID, a NaN value, or an empty string ID) panics and keeps the previous data. Passing nil clears the data but keeps the selection and query. Keep one state per control and window, and do not copy a state after use.

`SelectionState[K]` is an ordered set of keys held in a signal; its zero value is empty and ready to use, and `nui.NewSelection(keys...)` makes one holding keys. Set, Add, Remove, Toggle and Clear change it from a handler and wake what follows it only when the ordered selection changes; Set, Add, Remove and Clear report whether it did. Values, Has and Len read it and follow it, as a signal's Get does; PeekValues, PeekHas and PeekLen read it in a handler. Values returns a copy. Selected keys missing from the data stay selected with their last known labels. Code changes never fire callbacks; a user change fires the parameterless OnChange (OnValuesChange for InputMenu) once.

```go
// Persistent app state: Status nui.SelectionState[int], StatusOptions nui.SelectState[int].
// In app setup, or an action that replaces the options:
app.StatusOptions.SetOptions([]nui.Option[int]{{Value: 0, Label: "Draft"}, {Value: 1, Label: "Published"}})

// In the view:
nui.SelectMultiple(c, theme, &app.Status, &app.StatusOptions, nui.SelectOptions{
    Label: "Status",
    OnChange: func() { app.SaveStatus(app.Status.Values()) },
})
```

### Search in large lists

Listbox, SelectMenu, InputMenu, DropdownMenu, and ContextMenu filter their submitted data locally. SearchExecution chooses where:

| Value | Behavior |
| --- | --- |
| `SearchAuto` (default) | In the background for more than 2,048 items, otherwise immediately |
| `SearchImmediate` | Always at once, on the UI thread, as the query changes |
| `SearchBackground` | Always in the background |

While a background search runs, the list shows a loading message and the query stays editable, but Enter, clicks, and creation are ignored so a stale result cannot be chosen. A new query cancels the previous search. Removing the control or closing the window cancels it; a Listbox keeps its search in the instance, so nothing is left to close. For the controls that keep a state, `Searching()` reports pending work, closing the popup also cancels it, and you call the state's `Close()` when you dispose of a state yourself. On the browser backend, background search runs in short slices on the JavaScript event loop.

FilterFields nil means the default (label only); an explicit empty list matches nothing for a non-empty query.

### Select: single selection and empty values

Select reserves no zero value. To represent "nothing selected", wrap the value in an Optional:

```go
// Persistent fields: Region nui.Optional[string], RegionOptions nui.SelectState[nui.Optional[string]].
// In app setup, or an action that replaces the options:
app.RegionOptions.SetOptions([]nui.Option[nui.Optional[string]]{
    {Value: nui.Optional[string]{}, Label: "No region"},
    {Value: nui.Set("ap"), Label: "Asia Pacific", Description: "Singapore"},
    {Value: nui.Set("us"), Label: "United States", Disabled: true},
})

// In the view:
nui.Select(c, theme, &app.Region, &app.RegionOptions, nui.SelectOptions{
    Label: "Region",
    Placeholder: "Choose a region",
}).FillWidth()
```

A value with no matching option is kept and Placeholder is shown; with no options, the built-in "No data" message is shown.

SelectOptions adds Leading and Trailing (ChevronDown by default), Avatar, SelectedIcon (the check mark on the selected row), Loading, Highlight, Popup, and Open to the usual field options. Loading shows a spinner but does not disable selection. Open is an optional persistent `*bool`; without it, `SelectState.Open` is used, and focus returns to the trigger after closing. `Popup.Dismissible: nui.Set(false)` blocks Escape and outside clicks, but setting Open to false still closes it.

When open, the arrow keys, Home, End, and typed prefixes move the highlight, Enter or Space selects, and Escape closes. When a single Select is closed, typing a prefix changes the selection directly. Only a user change fires OnChange, once.

Select and InputMenu popups are at most 240 DIP tall and never taller than the room between the trigger and the window edge; the list scrolls, so every option stays reachable in a short window.

The parts are Root (the trigger), Label, Leading, Trailing, Panel, Item, and EmptySlot. There are no label or separator rows, no nested groups, and no item-aligned positioning. Select ignores Popup.Mode, OpenDelay, and CloseDelay; SelectMultiple supports them.

### SelectMultiple: several values

SelectMultiple takes the same SelectOptions. Enter, Space, or a click toggles an option and keeps the popup open, and Ctrl/Cmd+A selects every enabled option. The trigger joins the selected labels with commas. See the example in [Submitted data and SelectionState](#submitted-data-and-selectionstate).

### InputMenu: drafts versus selected values

`SearchState.Query` holds the text being edited and `Selected` the selected ID, so InputMenu IDs cannot be empty strings. With Multiple, `SelectedValues` holds the selection and the values show as tags above the editor. Submit options with `SearchState.SetOptions`, then call `InputMenu(c, theme, &state, options)`. A draft being edited is kept until the menu closes or loses focus; otherwise an outside change to Selected updates the display.

InputMenuOptions embeds InputOptions and adds EmptyText, Popup, Open, AllowCustom, OnSelect, and the options below. By default clicking only focuses the input; typing, the arrow keys, or the trailing button open the panel (`OpenOnClick: nui.Set(true)` opens it on click). The input keeps focus throughout.

| Action | Callbacks and state |
| --- | --- |
| Editing the draft | OnChange reports the text |
| Choosing a suggestion | OnSelect once; no free text is submitted |
| Enter with AllowCustom and no suggestion chosen | `InputOptions.OnSubmit(Query)`; Selected and OnSelect are untouched |
| Clear button | Clears Query, clears the selection unless `ResetModelValueOnClear` is false, and calls OnClear |
| Removing a tag | Its ×, Delete or Backspace on the tag, or Backspace in an empty draft. OnValuesChange reports the change |

Tags scroll once they are taller than 96 DIP; Tab, Shift+Tab, the arrow keys, Home, and End move between them. Submitting new options while the panel is open closes it, so a stale suggestion cannot be accepted. The component does not cancel network requests itself. For multiple selection, creating options, autocomplete, and reset policies, see [InputMenu values and search](options.md#inputmenu-values-and-search).

InputMenu has Input's four parts plus Panel, Item, and EmptySlot; style the panel through `Popup.Decoration`. `SearchSelect(c, theme, &state, label)` is an older shortcut that searches label and description and opens on click; new code should use InputMenu.

### Option row appearance

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

| Size | XS | SM | MD | LG | XL |
| --- | --- | --- | --- | --- | --- |
| Padding and gap (DIP) | 4 | 6 | 6 | 8 | 8 |
| Font size / line height (DIP) | 12/16 | 12/16 | 14/20 | 14/20 | 16/24 |
| Icon size (DIP) | 16 | 16 | 20 | 20 | 24 |

A highlighted row uses Elevated at 50% with Highlighted text, and the background fades over `Motion.Transition`. Selected rows show a check mark at the end, without a background. Descriptions sit below the label in Muted.

## Popover and ScrollArea

### Popover: show content next to a control

```go
anchor := nui.Button(c, theme, "Help", nui.ButtonOptions{Variant: nui.Outline}).
    OnClick(func() { app.Help = !app.Help })
nui.Popover(c, theme, anchor, &app.Help, nui.PopoverOptions{
    Label: "Help panel",
    Width: nui.Set(float32(300)),
    Placement: nui.BottomStart,
}, func(inner nui.Theme) {
    ui.Text(c, "Explanation").TextColor(inner.Muted)
    nui.Button(c, inner, "Close", nui.ButtonOptions{}).
        OnClick(func() { app.Help = false })
})
```

The anchor must be an element from the current build, and `open` a non-nil pointer you keep. The popover closes if the anchor is invalid or disabled. It returns this build's panel, or a zero Element when closed. Build the content with the Theme passed to the callback.

Popover is non-modal: an outside click closes it and still reaches its target, Escape closes it and returns focus, and Tab is not trapped.

| Option | Default behavior |
| --- | --- |
| Placement | BottomStart; start, center, or end on each side (12 positions) |
| Width / MatchAnchor | Follows the content; set a width or match the anchor |
| MaxHeight | 320 DIP. Limits the height but does not add scrolling |
| Offset | 8 DIP from the anchor |
| Mode | PopoverClick, or PopoverHover with OpenDelay and CloseDelay |
| Decoration | Style the panel through the Panel part |

For top and bottom placements, start and end follow the text direction; side placements are physical. The panel stays inside the window and never covers its anchor, so content taller than the available room is cut off. The panel has 16 DIP of padding; set `UI[Panel]` padding to 0 for edge-to-edge content. Changing the anchor or panel size keeps the content's identity, drafts, selection, and keyboard focus. Closing returns focus to the current anchor under the existing dismissal policy; an outside click keeps focus on its target.

As in Nuxt UI, it fades in from 95% scale over 100 ms, scaling from the side nearest the anchor, and closes with the reverse through a copy that takes no input, so focus returns and clicks reach what is underneath at once. Under reduced motion it only fades; at Off it appears and disappears at once. Switching motion Off during exit removes that popup's departing copy on the next frame, including accessible content, without cancelling unrelated motion. Restoring motion and reopening creates one interactive panel.

### ScrollArea: give content a scrolling region

ScrollArea scrolls ScrollVertical (default), ScrollHorizontal, or ScrollBoth. Pass a persistent `*ui.ScrollState` to read or set the offsets X and Y in DIP (or call ScrollTo); out-of-range values are clamped, and in RTL X is measured from the right.

**Set Height, Fill, or Grow on the returned element** to constrain its size, and put padding and gaps on the Body part. Root's radius clips the content, and Root draws the theme background unless you set `Root.Background`. ScrollbarColor defaults to BorderAccented and ScrollbarWidth to 6 DIP; a transparent color hides the bar but not its hit area. When an inner area reaches its bound, leftover wheel input scrolls the outer one.

ScrollArea builds all of its content every time and has no virtualization, edge shadows, or infinite loading. For long lists, use [Listbox or Table](forms-data.md).

## Related components

For forms, tri-state checkboxes, range sliders, dates, and data display, see [Forms, dates, and data components](forms-data.md). For dialogs, menus, and notifications, see [Overlays, menus, and navigation](overlays-navigation.md).
