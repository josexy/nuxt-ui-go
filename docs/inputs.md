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

Keep one set of signals per window and use stable business IDs for lists. See the [component guide](README.md) for state and callback conventions.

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

On hover, Select and SelectMenu triggers (single and multiple) use `Elevated` for Outline and `Accented` at 75% opacity for Subtle. Editable fields such as InputMenu keep their resting background for these two variants. Soft and Ghost use `Elevated` on hover in both cases. Disabled controls keep their resting background.

Size comes from the instance, then the enclosing FormField or FieldGroup, then the component default (set with `WithComponent(ComponentInput, ...)`). A control under a disabled field or ancestor cannot re-enable itself.

### Focus and callbacks

Editable fields show focus for both pointer and keyboard input. Read-only fields still allow focus, selection and copying. Buttons, sliders and popup triggers show a ring on Tab or keyboard interaction, including after a click. An open Select panel inherits its trigger’s disabled state.

If no control, shortcut or overlay handles Escape, focus stays on the current control. The next Tab continues from there.

`OnClick`, `OnChange` and `OnSubmit` report user actions. Input writes its signal and calls `OnChange` once per effective edit. This includes [undo and redo](compatibility.md#undo-and-redo-notifications). Application writes stay silent.

`Focus()` and `AutoFocus()` preserve the current ring state. By default, moving focus scrolls just enough to reveal the control and its ring, prioritizing the control in a small viewport. Pointer presses and unrelated theme or signal changes leave scrolling alone.

Use `PreventScroll` to focus the Input without scrolling and `FocusVisible` to show a keyboard ring on the Button. You can set either or both on any focusable element.

```go
field := nui.Input(theme, app.Name, nui.InputOptions{Label: "Name"})
restore := nui.Button(theme, "Restore focus", nui.ButtonOptions{}).
	OnClick(func() { field.Focus(ui.FocusOptions{PreventScroll: true}) })
ui.Shortcut(ui.Cmd, ui.KeyJ, func() {
	restore.Focus(ui.FocusOptions{FocusVisible: true})
})
```

Input and Textarea return the focusable field. Use `.Ref` to capture an element for the lifetime of its component. See [dialog focus return](overlays-navigation.md#modal-and-slideover).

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

If `ui.DynamicOn` rebuilds a focused field in the same position, MyGo carries over the caret, selection and undo history when the editor type, text signal and text are unchanged. This requires that no IME composition is in progress. Bind changing options directly to keep the editor mounted.

### Common options

| Option | Purpose |
| --- | --- |
| Label / Placeholder | The accessible name and the placeholder text (Dimmed by default) |
| Invalid / ErrorMessage | Mark the control invalid; ErrorMessage is read as the reason. To show error text below it, use FormField.Error |
| Disabled / ReadOnly | ReadOnly allows selecting and copying but not editing, and turns IME off |
| Password | Hides the text in single-line Input. Assistive technology gets no plain-text value. Windows disables IME composition in secure fields. |
| Leading / Trailing / Avatar | Icons on either side, and a leading avatar when there is no leading icon or spinner |
| Loading / LoadingIcon / LoadingTrailing | A spinner; the input stays editable. LoadingTrailing moves it to the end unless Leading is set |
| Clearable / ClearLabel | A clear button and its name |
| MaxLength | The most UTF-16 code units the user can insert; 0 or less means no limit |
| Highlight / Color / Variant / Size | Appearance. Highlight keeps the accent border when unfocused; an error takes precedence |
| OnChange / OnSubmit / OnClear | User changes, submitting, and clearing |

### Editing and clearing

MyGo's native editor handles editing, selection, clipboard, undo, and IME. It applies MaxLength as text is inserted: a partly accepted paste never splits a character, and a rejected insertion changes nothing and fires no OnChange. Values your app writes are not truncated and fire no notifications.

The clear button appears only when there is text and the input is not read-only. Each clear empties the field as one undoable edit, calls OnChange and OnClear once, and leaves the focus in the field. Undo and redo report the restored text through `OnChange` without repeating `OnClear`. As in MyGo's SearchField, the clear button is no stop of Tab: keyboard users select the text and delete it, and assistive technology can still press the button by its name.

When a mouse click moves focus from Input or Textarea to a `nui.Button`, the field commits IME text before `OnClick`. A touch tap commits the text on release, also before `OnClick`. A button with `KeepFocus()` leaves the editor focused after the tap. If you replace the button's native `ObserveInput` or `OnPress` handler, use `c.Post` to read the value after the touch event.

For a desktop scanner that sends keystrokes, call `InputMethod(false)` on the returned editor to take keys directly. Both editors accept a bool, signal or getter. Composition is enabled by default. Turning it off discards any unfinished composition and leaves the editor focused. Browsers, Android and iOS ignore this setting.

```go
nui.Input(theme, app.Barcode, nui.InputOptions{Label: "Barcode"}).InputMethod(false)
nui.Textarea(theme, app.Batch, nui.TextareaOptions{
    InputOptions: nui.InputOptions{Label: "Batch codes"},
}).InputMethod(app.AllowComposition)
```

**Known IME issue:** if you select text, start an IME composition, and cancel it, the selection is lost; undo restores it. See [Canceling IME composition](compatibility.md#canceling-ime-composition).

### Textarea rows

Rows defaults to 3. With AutoResize, the textarea grows with its content up to MaxRows (0 or less means no limit) and then scrolls. Enter and Shift+Enter insert a newline; Cmd+Enter (Ctrl+Enter on Windows and Linux) calls OnSubmit, as MyGo's TextArea does. Textarea has no password mode, resize handle, character counter, or rich text.

### The field element and its parts

Input returns the `*ui.TextInputElement` and Textarea the `*ui.TextAreaElement` that edits the text: the field itself. Style it (`.Style(s.Width(s.Fill))`), focus it (`.Focus()`), keep it with `.Ref`, or use MyGo's editing calls on it, such as `SetTextSelection`, `ReplaceText` or `OnTextKey`. Its icons, avatar, loading icon and clear button sit inside it, over its padding, as in Nuxt UI's input and MyGo's SearchField.

The parts are Root and Editor, which both style the field (Root its frame, Editor its text, after Root), and Leading and Trailing, the icon, avatar or loading icon at either end. Set them in `Decoration.Slots`, or theme-wide in `ComponentTheme.Slots` for `ComponentInput` and `ComponentTextarea`.

## FormField and FieldGroup

### FormField: labels, descriptions, and errors

FormField associates its Label, Description, Help, Hint and Error with the first mounted control inside it that supports field binding. Clicking the label activates that control. For example, it switches a Toggle or focuses a Listbox without a filter. When it unmounts, the label targets the next mounted control. The content callback runs once; changing orientation, copy, errors or theme leaves editing state intact. Use one FormField per input, and associate labels with custom MyGo controls yourself.

`Required` shows an asterisk and adds a "required" description to the control. **It does not validate**; your app or Form does.

The label area (Label, Hint, Description) sits above the control, or beside it with `Orientation: nui.Set(nui.Horizontal)`. Help or Error appears below the control, and Error takes precedence. When Error is empty, a Form error for a touched field is shown instead.

The parts are Root, Header (the label area), Body (control plus help or error), Label, Hint, Description, Help, and ErrorSlot. There is no equivalent of Nuxt UI's `error=true`/`false`, `errorPattern`, or field-level deferred validation.

### FieldGroup: join several controls

FieldGroup joins controls into one continuous row. Here `app.Name` is a `*ui.Signal[string]`:

```go
nui.FieldGroup(theme, nui.FieldGroupOptions{Size: nui.MD}, []nui.FieldGroupItem{
    {ID: "name", Build: func(inner nui.Theme) ui.Element {
        return nui.Input(inner, app.Name, nui.InputOptions{Label: "Name"}).Style(s.Grow(1))
    }},
    {ID: "check", Build: func(inner nui.Theme) ui.Element {
        return nui.Button(inner, "Check", nui.ButtonOptions{
            Variant: nui.Outline,
        }).OnClick(app.Check)
    }},
}).Style(s.Width(s.Fill))
```

Build runs once for each mounted ID. Pass a new slice, signal or getter to reorder items without losing focus or drafts; bindings inside Build update its content. Change an ID to replace its builder. Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

Disabled passes down to the items. Size comes from the instance, then the ComponentFieldGroup default, then the enclosing FormField. Each control keeps its own Tab stop. MyGo has no public z-index, so a neighbor drawn later can cover part of a focus ring along a shared edge.

## Checkbox, CheckboxGroup, RadioGroup, and Switch

### Choose a binding type

| Component | Bound value | Use for |
| --- | --- | --- |
| Checkbox / Switch | Non-nil `*ui.Signal[bool]` | A single on/off state |
| CheckboxGroup | Non-nil `*ui.Set[T]`, T comparable | Several selectable items; an empty set means none |
| RadioGroup | Non-nil `*ui.Signal[T]` | Mutually exclusive items; for "none", use Optional[T] or an explicit option |

Options are slices, signals or getters of immutable snapshots. Their unique, reflexive Value is the stable row identity, so label, icon and order edits preserve focus. Option values must be unique; labels can repeat. Selected values missing from the options are kept until your app removes them, and RadioGroup never resets a missing value to the first item. For a tri-state checkbox, use [CheckboxTri](forms-data.md#checkboxtri).

### Options and keyboard

Checkbox and Switch share ToggleOptions (CheckboxOptions and SwitchOptions are aliases): Label, Description, ErrorMessage, Disabled, Invalid, Color, Size, OnChange, and Decoration. Loading, LoadingIcon, and UncheckedIcon apply only to Switch; a loading Switch cannot be toggled. The groups use ChoiceGroupOptions, which adds Horizontal, Loop, Max (CheckboxGroup only), and a parameterless OnChange.

| Option | Values |
| --- | --- |
| Variant | ChoiceList, ChoiceCard, or ChoiceTable. A selected card is tinted, so it stays visible with the indicator hidden |
| Indicator | IndicatorStart, IndicatorEnd, or IndicatorHidden |
| Highlight | Emphasizes the border or indicator, even when unchecked |
| CheckedIcon / Option.Icon | Replaces the check mark; with the indicator hidden, an explicit icon shows above the label |

ChoiceTable on a single Checkbox and Variant/Indicator on Switch are native extensions; on the groups they match Nuxt UI.

Checkbox and Switch toggle on click or Space. Each group is one Tab stop. Tab enters CheckboxGroup at the first enabled item on the first visit and returns to the last focused item if still available. RadioGroup gives priority to the selected radio.

Left/Right (horizontal) or Up/Down (vertical) move between items, Home and End go to the ends, and disabled items are skipped. In CheckboxGroup the arrows only move focus and Space toggles. In RadioGroup moving also selects. Loop defaults to false for checkbox groups and true for radio groups. At CheckboxGroup's Max, unchecked items stay focusable but refuse to be checked.

OnChange runs once per effective user toggle; application signal/set assignments and presentation changes remain silent. At Full motion the Switch thumb slides while the track fades using the theme transition; under reduced motion only the track fades. Off settles immediately.

| Component | Parts |
| --- | --- |
| Checkbox | Root, Indicator, Leading, Label, Description |
| Switch | Root, Indicator, Thumb, Leading, Label, Description |
| CheckboxGroup | Root and Item style the group and rows; other slots style each Checkbox |
| RadioGroup | Root, Item, Indicator, Leading (the icon in hidden mode), Label, Description |

## Slider

Slider binds a non-nil `*ui.Signal[float64]`. The range defaults to 0–100 with Step 1 (Step 0 means 1). Min and Max are `Optional[float64]` and must be finite with Max > Min. Application values remain unchanged and cause no callback. The displayed position is clamped to the range (non-finite values display as 0); only user editing clamps and snaps the signal. Keep application assignments within the desired range when the model itself must always be valid.

The accessible name is Label, then the FormField label, then a localized "Slider". The label is not drawn. User actions snap to multiples of Step from Min without floating-point noise, so 0.2 + 0.1 shows 0.3.

| Action | Behavior |
| --- | --- |
| Arrow keys | One Step, following the orientation, Inverted, and RTL |
| PageUp/PageDown, Shift+arrow | 10 Steps |
| Home/End | The bounds |
| OnChange / OnCommit | Live changes / the end of a key press or drag that changed the value |

Disabling the slider or a parent cancels a drag without OnCommit. With `Tooltip: true`, the native tooltip shows the value beside the slider on hover or keyboard focus, using native placement and timing. `Slots[Indicator]` styles the filled track and `Slots[Thumb]` styles the thumb. Set the thumb border explicitly to match a custom track color. `Slots[Root]` padding also adjusts the pointer track area. The same signal can drive several sliders; only the one edited notifies its callbacks. For vertical sliders and their accessibility limits, see [accessibility and motion](compatibility.md#accessibility-and-motion).

## Select and InputMenu

### Choose an interaction

| What you need | Component and selection |
| --- | --- |
| Pick one typed value | `Select`, `*ui.Signal[T]` |
| Pick several typed values in order | `SelectMultiple`, `*ui.Signal[[]T]` |
| Suggestions while typing | `InputMenu`, `*ui.Signal[string]` |
| Suggestions with selected tags | `InputMenuMultiple`, `*ui.Signal[[]string]` |
| A trigger with search inside the popup | [SelectMenu / SelectMenuMultiple](forms-data.md#selectmenu-searchable-popup), signal / set |

Select, InputMenu and SelectMenu share [Popover](#popover-show-content-next-to-a-control) settings through `Popup`. Set `Popup: nui.PopoverOptions{SwallowOutside: true}` to close the choices on an outside press without activating the control underneath. The same setting works on their multiple-selection variants.

`Option[T]` holds Value, Label, Description, Disabled, Icon and `Build func(Theme)`. Values are unique, reflexive typed identities; labels never replace keys. Supply Label even with Build, for search and accessibility. Build runs for visible rows and overscan, so it must not perform business operations. It runs once per mounted row: republishing equal options or filtering keeps its content, and a row is made anew only when its option's Value, Label, Description, Icon or Disabled changes. A different Build function alone does not remake the row; bind changing values inside it.

### Reactive items and selection

Pass immutable items as a slice, getter, signal or memo. Publish a replacement slice when labels, callbacks or disabled flags change; do not mutate a published slice. Duplicate keys, non-reflexive values and empty IDs where forbidden are programming errors.

```go
// Application setup; retain these signals in the app model.
status := ui.NewSignal(0)
choices := ui.NewSignalFunc([]nui.Option[int]{
    {Value: 0, Label: "Draft"}, {Value: 1, Label: "Published"},
}, nil)

// In the component:
nui.Select(theme, status, choices, nui.SelectOptions{Label: "Status"})
```

SelectMultiple and InputMenuMultiple deduplicate their ordered slice projection, preserving the first occurrence without rewriting app-owned values. Publish a new slice from handlers. Selected values missing from the current options retain their last known labels. App writes and presentation changes are silent; effective user changes notify once. Each component owns its local highlight, scroll and search state.

ToggleGroupMultiple retains `SelectionState[T]`, an ordered selection backed by a signal. Its Values/Has/Len methods track reads; PeekValues/PeekHas/PeekLen are for handlers. Set/Add/Remove/Toggle/Clear change it silently, and Values returns an owned snapshot. This helper is distinct from the slice signals used by SelectMultiple/InputMenuMultiple.

Unchanged collections are not rescanned on unrelated style changes. Data publication, searching, bulk selection and explicit selected-key snapshots remain data-dependent operations; virtualized construction is bounded by visible rows plus overscan. See [performance](performance.md).

### Search in large lists

Listbox, InputMenu and SelectMenu share local search over immutable item snapshots:

| SearchExecution | Behavior |
| --- | --- |
| SearchAuto | Background above 2,048 candidates; immediate otherwise |
| SearchImmediate | UI-thread matching |
| SearchBackground | Background matching |

A pending search keeps the query editable and blocks activation of obsolete rows. New queries/data cancel preceding work; closing the popup or unmounting cancels its worker. WASM background work yields in short batches. ExternalFilter bypasses local matching; [remote requests](forms-data.md#remote-search-reject-stale-results) belong to the app. FilterFields nil means label only; an explicit empty list matches no nonempty query.

### Select: single selection and empty values

Select accepts zero as an ordinary identity. Model absence explicitly, for example:

```go
region := ui.NewSignal(nui.Optional[string]{})
nui.Select(theme, region, []nui.Option[nui.Optional[string]]{
    {Value: nui.Optional[string]{}, Label: "No region"},
    {Value: nui.Set("ap"), Label: "Asia Pacific"},
}, nui.SelectOptions{Label: "Region"})
```

An unknown value without a cached label shows Placeholder. Leading, Trailing (default ChevronDown), Avatar, SelectedIcon, Loading and Highlight style the trigger and rows. Loading displays a waiting status and blocks choosing. `Open *ui.Signal[bool]` is borrowed at mount; nil keeps opening local. Native dismissal returns focus where appropriate. `Popup.Dismissible: Set(false)` refuses native dismissal, while app closing and explicit disabling still work.

Arrows, Home/End and typed prefixes move the highlight. Enter or Space chooses, and Escape dismisses. Typing a prefix on a closed single Select changes its selection. Prefix matching accepts committed text, including Chinese characters. Attach diagnostic `ObserveInput` handlers to a parent because MyGo keeps one observer per element and Select uses its own for text input. When open options change, a valid highlight stays in place. Otherwise the list highlights an enabled selection or the first enabled option. The popup matches the trigger width and fits its rows up to `Popup.MaxHeight` (240 DIP by default) or the available space. Placement and Offset take effect on each opening. See [popup disabling](compatibility.md#popover-native-boundaries).

### SelectMultiple: several values

SelectMultiple takes the same options. Choosing toggles a value and keeps the popup open. Ctrl/Cmd+A chooses all enabled options. The trigger joins selected labels in selection order; OnChange reports effective user edits only.

### InputMenu: drafts versus selected values

`InputMenu(theme, selected, items, props)` binds a string ID; empty means no selection and option IDs must be nonempty. `InputMenuMultiple` instead binds an ordered string slice signal. SearchTerm and Open optionally borrow app signals at mount; nil uses local state. The returned `InputMenuElement` exposes the native editor as Input; style its embedded Element to constrain the compound field's width. Mounted elements must not be stored in long-lived app models.

Clicking focuses by default. Typing, arrows or the trailing button open suggestions; OpenOnClick/OpenOnFocus opt into opening on those events. The editor retains focus while choosing. Changing items updates the open list without discarding the draft. Disabled/read-only blocks edits and closes the popup.

If leaving InputMenu or InputMenuMultiple commits an IME edit, `OnChange` receives the text once. Suggestions stay closed and focus stays on the new control. The usual [query reset settings](options.md#opening-and-resetting) apply.

The popup fits its measured suggestions, including descriptions and custom rows, up to `Popup.MaxHeight` (240 DIP by default). Filtering to fewer matches or an empty status shrinks it in place. Longer results scroll within that limit and the available window space. This also applies to InputMenuMultiple and SearchSelect.

| Action | Notification and state |
| --- | --- |
| Text edit, including [undo and redo](compatibility.md#undo-and-redo-notifications) | OnChange(text) once per changed draft. Restoring text leaves the selection unchanged |
| Choose a suggestion | OnSelect(ID); multiple edits also call OnValuesChange once |
| Enter without a chosen suggestion, AllowCustom true | OnSubmit(query), without selecting a business ID |
| Clear | Clears query; resets selection unless ResetModelValueOnClear is false; OnClear once |
| Remove a tag | OnValuesChange once; focus returns to the editor |
| App updates query or selection | No user callback |

Selected tags use a bounded, virtualized viewport, capped at 96 text-scaled DIP, with the query editor outside. Shift+Tab from the editor reaches the last tag; arrows, Tab/Shift+Tab, Home and End move between tags. Shift+Tab from the first tag leaves the field. Delete, Backspace or the removal action removes a tag. Backspace in an empty query removes the last value. Programmatic removal of a focused tag returns focus to the editor.

In InputMenuMultiple and InputTags, hovering over an enabled tag removal button changes its icon from `Dimmed` to `Text` and fills the button with `Accented` at 75% opacity. Read-only fields disable these buttons.

In a Form, InputMenu tracks the selected IDs. A search query, a renamed option or a reset on blur leaves the field clean and preserves any pending submission. When AllowCustom is enabled, edits to the free-text draft count as field edits.

OnCreate requests creation without inserting or selecting an item. Autocomplete permits free-text submission and preserves the draft on blur; query and selected IDs remain separate. See [reset policies](options.md#inputmenu-values-and-search). `SearchSelect(theme, selected, items, label)` is a convenience wrapper that searches label/description and opens on click.

### Option row appearance

Select and InputMenu expose `Root`, `Editor`, `Leading`, `Trailing`, `Panel`, `List`, `Item`, `ItemLeadingSlot`, `ItemLabelSlot`, `Description`, `Indicator`, `LoadingSlot` and `EmptySlot`. Select also exposes `Label` for the trigger text.

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

| Size | XS | SM | MD | LG | XL |
| --- | --- | --- | --- | --- | --- |
| Padding and gap (DIP) | 4 | 6 | 6 | 8 | 8 |
| Font size / line height (DIP) | 12/16 | 12/16 | 14/20 | 14/20 | 16/24 |
| Icon size (DIP) | 16 | 16 | 20 | 20 | 24 |

A highlighted row uses Elevated at 50% with Highlighted text, and the background fades over `Motion.Transition`. Selected rows show a check mark at the end, without a background. Descriptions sit below the label in Muted.

## Popover and ScrollArea

### Popover: show content next to a control

Keep `app.Help` and `app.Disabled` as `*ui.Signal[bool]` in the app model:

```go
anchor := nui.Button(theme, "Help", func() nui.ButtonOptions {
    return nui.ButtonOptions{Variant: nui.Outline, Disabled: app.Disabled.Get()}
}).OnClick(func() { app.Help.Set(!app.Help.Peek()) })
nui.Popover(theme, anchor, app.Help, func() nui.PopoverOptions {
    return nui.PopoverOptions{
        Label: "Help panel", Width: nui.Set(float32(300)),
        Disabled: app.Disabled.Get(),
    }
}, func() {
    ui.Text("Explanation")
    nui.Button(theme, "Close", nui.ButtonOptions{}).
        OnClick(func() { app.Help.Set(false) })
})
```

Mount Popover once with its anchor and control visibility through the non-nil open signal. If you replace the anchor, remount both together. If the anchor outlives the Popover, it reports a collapsed state after unmount and the app keeps its signal value. Content runs once per opening. Popover returns no panel element. Use the Panel slot for styling and the app's captured theme for content. When called from inside a FormField or FieldGroup, capture the outer theme for independent popup controls.

Pass the enclosing Form, FormField or FieldGroup theme to inherit its disabled state. If the anchor has its own disabled or loading flag, bind it to `PopoverOptions.Disabled` too. Disabling the popup closes it even with `Dismissible: Set(false)`.

Popover is non-modal. By default, a press outside both the panel and its anchor closes the panel and reaches the pressed control. Set `SwallowOutside: true` to consume that press. For example, clicking the backdrop of a Modal then closes only the Popover. Pressing the anchor itself still runs its handler.

`Dismissible: nui.Set(false)` independently refuses outside and Escape dismissal, keeping the same content mounted. The outside press still reaches its target unless `SwallowOutside` is true. The application can always close the panel. Escape respects IME composition, and Tab follows native order after the anchor. Dismissal can restore the previous focus or let the outside control take focus.

| Option | Default and update behavior |
| --- | --- |
| Placement | BottomStart; 12 positions. Chosen on each opening |
| Offset | 8 DIP scaled by density. Chosen on each opening |
| MatchAnchor | False; true matches the anchor width. Chosen on each opening |
| SwallowOutside | False by default. Changes apply the next time the panel opens |
| Width | Fits content; explicit DIP width updates in place unless MatchAnchor controls it |
| MaxHeight | 320 DIP, updates in place; compose ScrollArea for overflowing content |
| Mode | PopoverClick, or PopoverHover with cancellable OpenDelay/CloseDelay |
| Disabled / Dismissible | Reactive; disabled takes priority over refusal to close |
| Slots | Panel styles the surface, inherited typography and spacing |

The same anchor moving/resizing, panel width/height changes and theme/style changes retain the open editor's draft, selection and focus. Different anchor identity uses close/reopen or a keyed remount. Changes to native Placement, Offset or MatchAnchor take effect at the next opening; they do not silently replace the focused editor. Local state can start fresh after closing; preserve durable drafts in app signals.

Native positioning flips or shifts at the window edge; top/bottom start and end follow writing direction. The panel has 16 DIP padding; override `Slots[Panel]` for custom spacing. Use ScrollArea for content beyond the native available height. Both modes preserve the anchor's own `OnHover` handlers. Hover mode responds to pointer entry and keyboard focus. A close delay lets the pointer cross the gap. Switching to click mode cancels pending hover timers.

Full uses a basic native fade/scale transition, Reduced only fades and Off starts no transition. Departing visuals are inert and absent from accessibility. An exit already underway when motion turns Off may finish naturally; it cannot hold a live editor or intercept input. Reopening creates at most one interactive panel. See [native boundaries](compatibility.md#popover-native-boundaries).

### ScrollArea: give content a scrolling region

ScrollArea scrolls ScrollVertical (default), ScrollHorizontal, or ScrollBoth. Pass a persistent `State: ui.NewScrollState()` to inspect offsets through `X()` and `Y()` in bindings, and call `ScrollTo(x, y)` in handlers; out-of-range values are clamped, and in RTL X is measured from the right.

**Constrain the returned element with `Style(s.Height(...))`, fill or grow attributes** to constrain its size, and put padding and gaps on the Body part. Root's radius clips the content, and Root draws the theme background unless you set a `Root` slot background. ScrollbarColor defaults to BorderAccented and ScrollbarWidth to 6 DIP; a transparent color hides the bar but not its hit area. When an inner area reaches its bound, leftover wheel input scrolls the outer one.

The state binding is chosen at mount. Keyboard navigation reveals the focused caret; theme, palette and scrollbar changes preserve the user's position.

`Target()` reports a requested scroll destination while the view waits for layout or moves toward it. Once the scroll settles or is interrupted, use the actual offsets. For a touch interface, call `KeyboardDismiss()` on the returned area to clear focus and hide the software keyboard when a finger starts panning. The default keeps focus.

```go
scroll := ui.NewScrollState()
nui.ScrollArea(theme, nui.ScrollAreaOptions{State: scroll}, func() {
    for i := range 40 {
        ui.Textf("Message %d", i+1)
    }
}).Style(s.Height(180)).KeyboardDismiss()
nui.Button(theme, "Scroll to top", nui.ButtonOptions{}).OnClick(func() {
    scroll.ScrollTo(0, 0, ui.Smooth)
})
ui.Text(func() string {
    x, y, pending := scroll.Target()
    if !pending {
        x, y = scroll.X(), scroll.Y()
    }
    return fmt.Sprintf("Position (%.0f, %.0f)", x, y)
})
```

ScrollArea builds its content once and has no virtualization, edge shadows, or infinite loading. For long lists, use [Listbox or Table](forms-data.md).

## Related components

For forms, tri-state checkboxes, range sliders, dates, and data display, see [Forms, dates, and data components](forms-data.md). For dialogs, menus, and notifications, see [Overlays, menus, and navigation](overlays-navigation.md).
