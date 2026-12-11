# Migrating to the run-once API

NuxtUI Go now runs on MyGo's run-once model. A view is made once; state lives in signals; and when a signal changes, only what reads it changes, in place. Every component signature changes with it. This guide maps each 0.x pattern to its replacement. The general sections apply to every component; the [component table](#components) lists each component's own changes.

The required toolchain and runtime are pinned in [go.mod](../go.mod). The tables below label the former API explicitly; only the replacement column and current examples are supported.

Preserving Nuxt UI-like appearance does not require recreating every web feature. The component sections identify removed features, native callback/overlay boundaries, and application-owned remote work. Start with the current [minimal app](../examples/minimal/main.go); [command search](../examples/command-search/main.go) and [manual sorting](../examples/table-manual-sorting/main.go) show cancellation and stale-result rejection.

## How a view changes

In 0.x a view ran on every frame, rebuilt its elements, and found their state again through `c.Key` and handles. Now a view and every component run once, when their elements are made, and the elements stay as long as their component does.

| 0.x | Now |
| --- | --- |
| `func view(c *ui.Context) { … }`, run every frame | `func view() { … }`, run once; `ui.View(view)` as a window's content |
| `c.Key(id)` before each element | Nothing: elements keep their identity. Lists use `ui.For` with a key function |
| `if loading { … }` in the view | `ui.Show(loading, func() { … })`, or a property that takes a function |
| Reading app state anywhere in the view | Reading signals inside functions given to properties, `s.Dynamic`, memos and `ui.Watch`; a read in the body happens once |
| `ui.Handle`, `ui.Local` and other per-frame state | Signals made inside the component, or passed by the app |
| `c` passed to every component | `ui.Current()` where a component needs the window's services |

```go
saving := ui.NewSignal(false)

ui.Column().Style(s.Gap(12)).Children(func() {
	ui.Show(saving, func() { ui.Text("Saving…") })
	nui.Button(theme, "Save", func() nui.ButtonOptions {
		return nui.ButtonOptions{Loading: saving.Get()}
	}).OnClick(func() { saving.Set(true) })
})
```

## Setting up the theme

`nui.App` takes the configuration and returns the `Theme` that components take. It no longer takes a Context, and it follows a configuration given as a function or a signal.

| 0.x | Now |
| --- | --- |
| `theme := nui.App(c, nui.AppConfig{…})` | `theme := nui.App(nui.AppConfig{…})`, or `nui.App(config)` with `config` a `*ui.Signal[nui.AppConfig]` or a `func() nui.AppConfig` |
| `nui.Window(c, theme)` | Removed: `nui.App` sets the window's theme |
| The `nui.Theme` struct of colours and sizes | `nui.Tokens`, with the same fields |
| `nui.NewTheme(dark, palettes)` | `nui.NewTokens(dark, palettes)` |
| `nui.Theme` passed to components | `nui.Theme`, now a handle that follows the app's appearance, configuration and desktop preferences |
| `theme.Component(nui.ComponentButton)` | `theme.Get().Component(nui.ComponentButton)`, or `tokens.Component(…)` |
| `theme.WithComponent(…)` | Unchanged on both `Theme` and `Tokens`; on a `Theme` the result follows its parent |
| A fixed theme for a test or a preview | `nui.Fixed(nui.Dark())` |
| `nui.Themed(c, tokens, func(inner nui.Theme) { … })` | `nui.Themed(theme, func() { … })`, with `theme` the subtree's `Theme`, for example `app.Derive(func(nui.Tokens) nui.Tokens { return nui.Dark() })` |
| `theme.Primary` read in a view | `theme.Get().Primary` inside a binding, or `theme.Style(func(t nui.Tokens) s.Attr { … })` |

```go
config := ui.NewSignalFunc(nui.DefaultApp(), nil)
app := nui.App(config)

ui.Text("Updated just now").Style(app.Style(func(t nui.Tokens) s.Attr {
	return s.TextColor(t.Muted)
}))
```

A change of appearance, palette, mode or text scale restyles every component in place: focus, drafts, selections and open overlays stay.

## Options and labels

Components take their Options as a value, as before, or as a function returning them, which they follow. Labels take a string, or a function, signal or memo returning one.

| 0.x | Now |
| --- | --- |
| `nui.Button(c, theme, "Save", nui.ButtonOptions{Loading: loading})`, rebuilt as `loading` changes | `nui.Button(theme, "Save", func() nui.ButtonOptions { return nui.ButtonOptions{Loading: loading.Get()} })` |
| `nui.Button(c, theme, fmt.Sprintf("Saved %d", n), …)` | `nui.Button(theme, func() string { return fmt.Sprintf("Saved %d", count.Get()) }, …)` |
| `nil` for no options | `nui.ButtonOptions{}`; `nil` does not compile |

A changed option restyles the component in place, and one that adds or removes a part, such as an icon, makes only that part. Options changes never call callbacks. See [Options and defaults](options.md#options-as-a-value-or-a-function).

## Restyling parts

`PartStyle`, `Styles`, the `UI` field and `Style` callbacks are replaced by `Slots`, a map from a part's slot to a MyGo style attribute.

| 0.x | Now |
| --- | --- |
| `UI: nui.Styles{nui.Root: {Background: nui.Set(red), Radius: nui.Set(float32(0))}}` | `Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Of(s.Background(red), s.Radius(0))}}` |
| `Style: func(slot nui.Slot, e ui.Element) { … }` | A slot's attribute; a slot style can hold states, transitions and bindings |
| `nui.ComponentTheme{UI: …}` in `WithComponent` | `nui.ComponentTheme{Slots: …}` |
| `PartStyle{Foreground: nui.Set(c)}` | `s.TextColor(c)` |
| `PartStyle{Shadow: …}`, `BorderWidth`, `BorderColor` | `s.Shadow(…)`, `s.BorderWidth(…)`, `s.BorderColor(…)` |

What changes in how overrides combine:

- A constant slot style wins over nui's look at rest and in every state nui styles (hover, pressed, focus), as `UI` did.
- A slot style that changes, through a function, signal or memo, `s.When`, `s.Dynamic` or `Theme.Style`, applies at rest and in the states the slot sets itself. In nui's own states, nui's look shows for the properties those states change, because MyGo applies only constants inside a state. Where 0.x let any override win in every state, give the state its value in the slot, for example `s.Of(s.Background(a), s.Hover(s.Background(b)))`.
- The theme's slots, then the instance's, apply over nui's whole look, including the colours an instance's `Color` option gives.

See [Restyling parts with Slots](options.md#restyling-parts-with-slots).

## State

Values a component edits are signals the app holds, and nui writes the user's edits to them from its handlers. Writing the signal from the app changes what the component shows and calls no callback.

| 0.x | Now |
| --- | --- |
| `*bool`, `*string`, `*float64`, `*int` | `*ui.Signal[T]` |
| `*[]string` where order matters | `*ui.Signal[[]T]` |
| Unordered key sets | `*ui.Set[K]` |
| `ui.Handle`, `ui.Local`, `ui.ListState` and similar in an `XState` | Removed: kept inside the component, or a signal or set the app passes |
| `ReturnFocus *ui.Handle` | `ReturnFocus *ui.Element`, filled with `Element.Ref` |

Each component's row in the [component table](#components) gives its new state shape.

## Content callbacks

Content callbacks run once each time their region is mounted. Card, Container and ScrollArea use `func()`; Modal, Slideover, Form and FormField use `func(Theme)`. Consult the component signature for other builders. Use `ui.Show`, `ui.For` and bindings inside them for what changes, and `ui.OnCleanup` for work to cancel when the content goes. Use the supplied Theme for scoped controls, or capture the app Theme for a callback without an argument.

FormField, FieldGroup and ScrollArea build their children once. FieldGroup items use stable IDs and `Build func(Theme) ui.Element`; publish a new item slice to reorder them. ScrollArea takes a native state made with `ui.NewScrollState()`: read `X()`/`Y()` in bindings and call `ScrollTo` from handlers, instead of assigning raw state fields. Its state binding is fixed at mount.

FormField and Form content and FieldGroup items take a `Theme` argument: the app's theme with the size and position those components give the controls inside them. Show the controls with that theme.

## Background work

For application-owned fetching, `ui.NewAsync` follows its source, cancels the old context on source changes or unmount, rejects stale results and posts completion to the window. The application fetch function must honor its context. Create the async value once in the component and handle its loading/error states:

```go
name := ui.NewSignal("report")
ui.Errored(func(err error, retry func()) {
    ui.Text(err.Error())
    nui.Button(theme, "Retry", nui.ButtonOptions{}).OnClick(retry)
}, func() {
    result := ui.NewAsync(name.Get, func(ctx context.Context, n string) (string, error) {
        return loadReport(ctx, n) // Application I/O; honor ctx cancellation.
    })
    ui.Loading(func() { ui.Text("Loading…") }, func() { ui.Text(result.Get) })
})
```

When explicit handlers or goroutines fit better, capture `ui.Current()` while mounting and publish through `c.Post`. Cancel on cleanup and check both a request generation and mounted lifetime before applying a result; comparing the query text alone does not reject an older request for the same text. Never keep the window Context or an Element in a model shared between windows.

## Languages

Message keys and the override API are unchanged. Built-in messages are said in bindings, so a language change translates them again in place. A label your catalog said and you pass as a string is translated again too. See [Internationalization](i18n.md).

## Tests

| 0.x | Now |
| --- | --- |
| `ui.NewTester(func(c *ui.Context) { … }, w, h)` | `ui.NewTester(func() { … }, w, h)`, then `defer tt.Close()` |
| State changed between `tt.Frame()` calls | A signal set from the test, then `tt.Frame()` |
| Counting builds | `tt.Stats()`: `Made`, `Bindings`, `Restyled` and the other counters |
| — | `tt.Untracked()`, `tt.OwnedWrites()` and `tt.StaticEffects()` report lifecycle mistakes |

See [Performance](performance.md#measuring-a-change).

## Components

| Component | Changes |
| --- | --- |
| Button | `Button(theme, label, props)`: `label` a string, function, signal or memo; `props` a `ButtonOptions` or a function returning one. `UI` and `Style` give way to `Slots`. An avatar inside a labelled button is decorative to assistive technology: the label alone names the button |
| Link | `Link(theme, label, props)`, as Button |
| Icon | `Icon(theme, svg, props)`: `svg` an `*ui.SVG` or a function, signal or memo returning one |
| Badge | `Badge(theme, label, props)`, as Button |
| Avatar | `Avatar(theme, props)`, with `props` an `AvatarOptions` or a function returning one. `Style` gives way to `Slots` |
| AvatarGroup | `AvatarGroup(theme, items, props)`: `items` a `[]AvatarItem` or a function, signal or memo returning one. The ring is an outer shadow: `Slots{nui.Item: s.Shadow(…)}` in place of `UI[Item]`'s `BorderWidth` and `BorderColor` |
| Chip | `Chip(theme, props, content)`: `content` a `func()` run once as the chip is made |
| Kbd | `Kbd(theme, keys, props)`: `keys` a `[]string` or a function, signal or memo returning one |
| User | `User(theme, props)`. Whether it is a button is decided by `OnActivate` when it is made. `Leading` and `Body` run once each time their part is made |
| Initials, FormatKey | Unchanged |
| Container | `Container(theme, props, children)`, with `props` a `ContainerOptions` or a function returning one. `children` runs once, as the container is made |
| Main | `Main(theme, children)`. To opt a nested Main out of the landmark, call `.Role(ui.RoleGroup)` as it is made |
| Card | `Card(theme, props, body)`. `body` runs once, as the card is made; `Header` and `Footer` once each time their part is made. `UI` and `Style` give way to `Slots` |
| Separator | `Separator(theme, props)`. The stroke color is `s.Background` in the `Indicator` slot, in place of `UI[Indicator].Background`. `Content` runs once each time the content is made |
| Alert | `Alert(theme, props)`. `Actions` runs once each time the actions are made. Show and hide the alert with `ui.Show` on a signal that `OnClose` sets |
| Empty | `Empty(theme, props)`. `Header`, `Leading`, `Body`, `Actions` and `Footer` run once each time their part is made. The icon and spinner color is `s.TextColor` in the `Leading` slot, in place of `UI[Leading].Foreground` |
| Skeleton | `Skeleton(theme, props)`. `.Style(s.Width(s.Fill))` in place of `FillWidth()`; the color is `s.Background` in the `Root` slot, in place of `UI[Root].Background` |
| Progress | `Progress(theme, value, props)`: `value` a number or a function, signal or memo giving one. The fill color is a constant `s.Background` in the `Indicator` slot, in place of `UI[Indicator].Background` |
| ProgressGroup | `ProgressGroup(theme, segments, props)`: `segments` a `[]ProgressSegment` or a function, signal or memo giving one. A segment's `UI` gives way to `Slots`, and `Build` is a `func()` run once each time its legend row is made |
| Toggle | `Toggle(theme, value, props)`: `value` a `*ui.Signal[bool]`; `props` a `ToggleButtonOptions` or a function returning one. `UI` and `Style` give way to `Slots` |
| ToggleGroup, ToggleGroupMultiple | `ToggleGroup(theme, value, items, props)` with `value` a `*ui.Signal[T]`, and `ToggleGroupMultiple(theme, selected, items, props)` with `selected` a `*SelectionState[T]`; `items` a `[]ToggleGroupItem[T]` or a function, signal or memo returning one. An item's `UI` and `Style` give way to `Slots` |
| SelectionState | Held in a signal: `Values`, `Has` and `Len` follow it, and `PeekValues`, `PeekHas` and `PeekLen` read it in handlers. `NewSelection(keys...)` makes one, and the zero value still works. `Revision` is gone: follow the selection instead |
| Input, Textarea | `Input(theme, value, props)` and `Textarea(theme, value, props)`: `value` a `*ui.Signal[string]`, `props` the options or a function returning them. They return the `*ui.TextInputElement` or `*ui.TextAreaElement` that edits the text, the field itself, so `.Focus()`, `.Ref` and `.Style` reach it; there is no outer container. `UI` and `Style` give way to `Slots` (Root, Editor, Leading, Trailing). The clear button is no stop of Tab, and a clear is one undoable edit. Textarea's Cmd+Enter (Ctrl+Enter) calls `OnSubmit`. Native undo/redo restores values and history without `OnChange`; see [undo and redo notifications](compatibility.md#undo-and-redo-notifications) |
| Listbox, ListboxMultiple | `Listbox(theme, value, items, props)` with `value` a `*ui.Signal[string]`, and `ListboxMultiple(theme, selected, items, props)` with `selected` a `*ui.Set[string]`, in place of `Multiple`; `items` a `[]ListboxItem` or a function, signal or memo returning one, and `props` the options or a function returning them. `ListboxState` is gone, with `SetItems`, `Close` and `Searching`: set the items from a handler, and the query, the highlight, the scroll position and the search live in the listbox, which cancels its search as it goes. `SearchTerm` is a `*ui.Signal[string]` the app lends for the query. `Build` takes the item alone, `func(ListboxItem)`. `UI` and `Style`, the listbox's and an item's, give way to `Slots` |
| Table | `Table(theme, items, key, columns, props)` replaces `TableState`, `KeyedTableState`, `SetRows` and `SetBorrowedRows`. Pass items as a slice, function, signal or memo; keys are always validated. Bind Selected, Active, Sort, SortBy, Columns and Cells to sets or signals in the options. RowHeight, NearEnd and EndReached move to the options. Scroll through `.Table.Rows` on the returned `TableElement`. Cell takes the item; BuildCell and TableCell are removed. UI and Style give way to Slots. Selected keys remain in the set when rows leave; remove them in the app when needed. A root-anchored popup can show inactive selection colors without changing selected keys or the active record; see [Table popup selection](compatibility.md#table-popup-selection) |
| Form | `NewFormState()` stores data; FormField binds serialized values and mounted focus targets. Async validation tickets invalidate on data changes and unmount; application I/O cancellation remains explicit |
| InputNumber | Optional or required float64 signal, per-instance native draft; remove NumberState. Native undo/redo restores valid values silently |
| InputTags / InputRating / CheckboxTri | Immutable string-slice / integer / CheckState signals, with native editing or accessibility and Slots |
| PinInput | String signal and native code editor; remove PinState, ReadOnly, Variant, Placeholder and independent cell styles; Root styling remains |
| Calendar / InputDate / InputTime | time.Time or ui.DateRange signals; native calendars, date popups and regional time segments replace custom date/time states, segments and constraints; use Form for business validation |
| ColorPicker | Concrete color signal, native panel plus RGBA fields, retained throttle/parts; remove ColorPickerState |
| Tree / TreeMultiple | Selected ID or independent key set plus expansion set and immutable nodes; remove TreeState, linked selection and lazy-load tickets. Applications own loading and aggregation |

### Choice controls and sliders

Checkbox and Switch take `*ui.Signal[bool]`; RadioGroup takes `*ui.Signal[T]`; CheckboxGroup takes `*ui.Set[T]`. Pass immutable option slices, signals or getters. The option's Value keeps each mounted row stable. Program assignments never invoke a component callback.

Slider takes `*ui.Signal[float64]`. Presentation changes preserve its focus and current value. It renders an out-of-range assignment at the nearest endpoint without rewriting app state; clamp application values yourself if needed. User edits clamp and snap. The value tooltip follows native placement/timing beside the slider. With Slots, Indicator styles the track and Thumb styles its own fill/border; set both colors explicitly when they should match. Full Switch motion uses the theme transition, Reduced snaps its thumb while fading the track, and Off settles without interpolation.

RangeSlider now takes two `*ui.Signal[float64]` values and bound `RangeSliderOptions`. It keeps each endpoint’s identity and stops at the configured gap instead of swapping thumbs. App writes are silent and stay app-owned. `ReadOnly` keeps both thumbs focusable while blocking edits. Indicator and Thumb are native styled elements; customize them with `Slots`, and use the returned element for root styles.

### Popover

Use `Popover(theme, anchor, openSignal, optionsOrGetter, func() { ... })`. There is no Context argument or returned transient panel. Style Panel through Slots; capture the outer app theme for controls independent of a FormField/FieldGroup. Content is made once per opening and may unmount at close; retain durable data in signals.

Share the anchor's disabled/loading state explicitly with the new `PopoverOptions.Disabled`, which closes and blocks opening even when dismissal is refused. Disabling the anchor alone does not close the native layer. Native positioning (Placement, Offset, MatchAnchor) is chosen per opening. Applying it to an existing popup or replacing its anchor uses close/reopen or keyed remount; local focus/selection/scroll need not survive. Same-anchor movement and ordinary bound presentation still preserve the editor. MatchAnchor now matches width, instead of setting a minimum.

Use the native transition's settled state instead of old exit trajectories/deadlines or retained local content. Motion Off starts no new transition; already departing visuals may finish naturally and remain inert. Hover mode uses the anchor's native OnHover slot and cancellable delays; add a close delay for crossing the gap. See [Popover](inputs.md#popover-show-content-next-to-a-control) and [native boundaries](compatibility.md#popover-native-boundaries).

### Select, InputMenu and SelectMenu

Use `Select(theme, valueSignal, items, props)` and `SelectMultiple(theme, orderedSliceSignal, items, props)`. SelectState and SetOptions are removed; publish immutable option snapshots directly. Typed zero keys remain valid; use Optional[T] to represent absence explicitly.

Use InputMenu / InputMenuMultiple with a selected string / ordered slice signal. SearchState and the Multiple option are removed. SearchTerm and Open are optional signals borrowed at mount. The return value is InputMenuElement: its embedded Element is the compound layout, and Input is the native editor. SearchSelect now takes `(theme, selectedSignal, items, label)`. Autocomplete permits free text but does not change the selected-state type.

Use SelectMenu / SelectMenuMultiple with a string signal / native set and reactive ListboxItem data. SelectMenuState, SetItems and Handles are removed. Open borrows a signal; OnOpenChange reports user changes only. Both Loading and a pending local search block choosing obsolete results. Item cancellation, groups and virtualized rows remain supported.

Use Slots in place of UI/Style. Popups follow the [native lifetime/placement boundary](compatibility.md#popover-native-boundaries). Keep durable selections/queries in the app; app assignments and option changes are silent. Native query undo/redo updates bound values without change callbacks. Remote scheduling is application-owned; the website simulation demonstrates rejecting obsolete request numbers without QueryState or query tickets.

### Modal, Slideover and Tooltip

ModalWithOptions is removed; call `Modal(theme, openSignal, props, func(inner Theme) { ... })`. Slideover uses the same signal/callback shape. Header/Footer take `func(Theme)` without Context. ReturnFocus is `*ui.Element`, usually a local variable filled by Ref. Both overlays return no transient panel. Use Slots to style them and keep app drafts in signals; reopening may create fresh local content.

Tooltip now calls `Tooltip(theme, anchor, text, props)` and returns nothing. Remove Open, Placement, Offset and DelayDuration from TooltipOptions. Native TooltipBase owns timing, placement and dismissal. Keep Disabled, MaxWidth, Kbds and Slots; a disabled anchor can still show native help unless TooltipOptions.Disabled suppresses it. Use Popover when you need application-controlled opening or placement. See [overlay guidance](overlays-navigation.md#tooltip).

### DropdownMenu and ContextMenu

Replace MenuState/SetItems/Searching/Close with an opening signal, reactive MenuItem slices and component-owned local search. Call `DropdownMenu(theme, anchor, open, items, props)` or `ContextMenu(...)`; both return nothing. MenuItem.Build is func(Theme), UI/Style become Slots, and SearchTerm is a signal. Use MenuItem.Content for per-level settings. IDs remain unique across the tree. Ordinary commands use anchor.Menu/ContextMenu with OnClick instead of Chosen.

DropdownMenu owns its anchor click handler. MenuOptions.Disabled should follow the same application flag as the anchor; ContextMenu preserves its target's ordinary clicks. Search retains editor focus, Tab closes and returns to the trigger, and hover opens a submenu without a library timing scheduler. Placement/Offset apply on opening. See [menu guidance](overlays-navigation.md#dropdownmenu-and-contextmenu) for native lifetime and application-open positioning.

### Toast

Install `ToastViewport(theme, optionsOrGetter)` once per window; it has no Context argument or returned handle. `Toast(c, theme, options)` and `CloseToast(c, id)` remain action services using the Context captured while mounting. ID/title/description/color/timeout, one Action/OnAction and OnClose remain. Native same-ID replacement may rebuild content.

Removed: Progress/ProgressOptions and ToastProgressOptions, Limit, Actions/ToastActionOptions, Avatar/Icon, Orientation, Close/CloseOptions/CloseIcon and per-toast UI/Style/Decoration. Put common Slots on ToastViewport. Native queuing, newest-three display, pause, expiry and callbacks are used directly; there is no countdown or replacement queue. Put richer interactive content in application UI. Native notifications can cover dialog controls; choose their placement or explicitly close an old notice before starting a new modal action, as the Settings example does.

### Collapsible and Accordion

Call `Collapsible(theme, openSignal, optionsOrGetter, func(Theme))` and `Accordion(theme, openIDsSignal, items, optionsOrGetter)`. Open IDs use `*ui.Signal[[]string]`; immutable items may be a slice, signal, memo or getter. IDs keep mounted rows stable. AccordionItem.Content takes only Theme and runs once per mounting; UI/Style become Slots. Native heading navigation stops at the edges.

Default closing releases body controls while native exit visuals remain inert. KeepMounted retains hidden editors and undo history; changing it while open preserves the body. Program writes are silent. Single mode renders the first open ID without normalizing the application signal; a user opening another item replaces that list. Temporarily missing IDs remain in the application signal.

### Tabs and navigation

Tabs and Stepper take `(theme, selectedIDSignal, items, optionsOrGetter)`; Pagination takes `(theme, pageSignal, optionsOrGetter)`. Breadcrumb and Timeline take `(theme, items, optionsOrGetter)`. Publish immutable item slices/signals/memos/getters with stable IDs. Items use Decoration.Slots; Content callbacks take only Theme and build once per mounting.

Tabs keep native button activation and roving focus, with manual or automatic selection, named tab panels and Controls relationships. KeepMounted retains hidden editors. Full uses a native matched Indicator transition; Reduced/Off settle immediately. Global, instance and item Indicator slots apply to pill and underline variants; constant Trigger backgrounds still override the default pill surface. There is no library indicator timer or frame model.

Pagination quietly corrects pages after totals change. Stepper allows previous steps and the next step in Linear mode, with CanSelect evaluated on activation. Unknown step IDs remain unselected. Timeline OnSelect reports an action without changing Current/CurrentID. Native focus moves to a valid current header when mounted content disappears.

### Banner and ErrorView

Call `Banner(theme, openSignalOrNil, optionsOrGetter)` and `ErrorView(theme, optionsOrGetter)` without Context. Banner visibility uses `*ui.Signal[bool]`; nil uses local initially-open state. Closing notifies once only for user dismissal. Actions takes `func(Theme)` and runs once per mounting; UI/Style become Slots. Presentation edits preserve actions, while close, action replacement and Banner selectability changes release their old contents. ErrorView retries remain application-owned and Clear=false only hides the default retry button.

### Form

Call `Form(theme, formState, optionsOrGetter, func(Theme))`. Initialize model state with `nui.NewFormState()`, and publish serialized FormField.Name/Value through a getter. Read `form.Submitting.Get()` and `form.Field(name).Get().Dirty` in bindings; use Peek in handlers. Field returns an immutable snapshot reader: the old mutable Fields map, Register loop and FormFieldState.Handle are removed. `BindFormControl(fieldTheme, element)` associates a custom control during mounting without saving elements in the model.

BeginAsync/CompleteAsync/Cancel remain UI-thread actions, with independent ticket values and stale-result rejection. Removing fields or unmounting invalidates pending work. LoadingAuto disables interaction without removing submitted values. Reset takes the next published values/drafts as the clean baseline; restore app signals before calling it. UI/Style are replaced by Slots.

### Numeric input

Replace `InputNumber(c, theme, &value, &numberState, options)` with `InputNumber(theme, valueSignal, props)`. NumberState and its handles are removed. Use a signal of Optional[float64] for empty values, or float64 to share the same signal directly with Slider. Options accept a value or getter and styling uses Slots. The returned native editor provides Focus and text selection. Its draft lasts only while mounted; app writes stay silent. Native undo/redo updates valid values without OnChange/OnValueChange, as documented in [the native text limitation](compatibility.md#undo-and-redo-notifications).

### Tags, PIN, rating and mixed checkboxes

InputTags, PinInput, InputRating and CheckboxTri take a theme, value signal and value/getter options, without Context, TagsState or PinState. InputTags uses an immutable string-slice signal; InputRating uses int; CheckboxTri uses CheckState (a native alias). Use Slots instead of UI/Style. App writes and presentation changes are silent. InputTags owns its draft and returns InputTagsElement with a native Input for text operations.

PinInput is the native OneTimeCodeInput. Remove Variant, Placeholder and ReadOnly; remove Item/Label/SeparatorSlot overrides and use Root styling. Native cell geometry, dash separators, full-width digit folding, selection and caret feedback are intentional differences. Use Disabled to stop editing, or ordinary Input with ReadOnly for selectable/copyable read-only text. Native code inputs currently expose only a metadata ReadOnly method, which does not prevent edits. Native undo/redo restores values without OnChange/OnComplete. The component does not truncate app assignments when Length or Numeric changes.

Rating application values are no longer normalized during rendering: keep your intended value in the signal; the displayed rating is bounded by Max, and user edits commit in range. Three-state checkboxes use the native mixed-state base; parent-child selection remains application-owned.

## Native Calendar, InputDate and InputTime

Use `ui.NewSignal(time.Time)` for Calendar, InputDate and InputTime and `ui.NewSignal(ui.DateRange{})` for RangeCalendar and InputDateRange. Remove CalendarState/DateInputState/DateRangeInputState/TimeInputState and the old Date/ClockTime/DateSelection helpers. Native single date/time fields always hold a value; initialize the intended time. Use `time.Parse`, time.Time methods and application-owned time zones. Replace Calendar's Range option with RangeCalendar.

InputDate and InputDateRange now open native calendars instead of editing date segments. InputTime edits hours/minutes and the regional AM/PM period, retaining the value's other fields. Options are direct fields, no longer embedded InputOptions. Root is the only style slot. Color, Size, field Variant/Highlight/errors, Disabled and effective user callbacks remain; application writes are silent.

Remove ReadOnly, optional single values, date text/paste and draft callbacks, seconds editing, TwelveHour/Granularity, custom steps/snapping, min/max and unavailable-date/time predicates, range-length/fixed-end constraints, week numbers, custom month/year views/builders and individual cell/segment/adornment styles. Native regional formats own week starts and the hour cycle. Native cells keep their geometry. RangeCalendar Months supports one to three; popup fields use one month. Use Form/application validation for booking rules rather than disabled date cells.

Native Calendar/TimeInput ReadOnly metadata does not prevent editing; use Disabled, or format the value in a regular read-only Input for selectable text. The native time editor has numeric key/touch input, without text composition, clipboard editing, clearing or undo. Regional layout changes follow native segment lifetime. See [date/time guidance](forms-data.md#calendar-inputdate-and-inputtime) and [compatibility](compatibility.md#native-date-and-time-boundaries).

## ColorPicker signals

Replace ColorPickerState and `*ui.Color` with `*ui.Signal[s.Color]`; call `nui.ColorPicker(theme, color, options)`. Options may be a getter. Size, Throttle, callbacks and Root/Panel/Body/Item/Label styles remain. The native SV area now keeps its own fixed height while Size controls width/text. Use Slots instead of UI/Style.

The native panel and nui RGBA inputs share the signal. App assignments stay silent, and stale trailing notifications are cancelled on overwrite, disabling or unmount. RGBA undo/redo synchronizes silently; HEX history follows native ColorPicker notifications. See [ColorPicker guidance](forms-data.md#colorpicker) for native formatting, locale and color-space boundaries.

## Tree hierarchy and application-owned loading

Replace TreeState with reactive TreeNode items, a selected-ID signal (`Tree`) or independent selection set (`TreeMultiple`), and an expanded-ID set. Call `Tree(theme, selected, expanded, items, options)` without Context; remove Multiple from options. Replace UI/Style with Slots. Builders now take `(Theme, func() TreeItemState)`; use the getter in bindings to follow selected/expanded state without rebuilding rows.

Remove PropagateSelect, BubbleSelect, Indeterminate, Lazy, OnLoad, TreeTicket, CompleteLoad, Retry, Error, Close and Outline/RowBuilds access. Compute aggregate selection and loading/error state in application code, cancel I/O on replacement/unmount and reject stale results before publishing fresh children. Publishing children never expands a collapsed branch. An empty non-nil Children slice is now an expandable native branch; use nil for a leaf. DefaultExpanded is per mounted instance; application-owned expanded keys persist across remounts. See [Tree](forms-data.md#tree) for callbacks, native assistive expansion and scalability boundaries.

### CommandPalette

Use `CommandPalette(theme, open, query, actions, options)` with app-owned signals and immutable actions. Remove CommandPaletteState, CommandIndex/NewCommandIndex, CommandMatch, QueryState/QueryTicket, Search callbacks and Refresh/Close calls. Local fuzzy matching uses the shared choice-search worker; SearchExecution controls its execution policy. Remote results use `Options.Results *ui.Signal[CommandResults]` and OnParentChange. Applications own filtering, cancellation, generation checks and cleanup; mismatched/pending/error results are inert. See [CommandPalette](advanced.md#commandpalette) and [the remote-search example](../examples/command-search/main.go). Native undo/redo changes the query signal without OnSearchTermChange.

### Navigation and header/footer layouts

Replace NavigationState with an active-ID signal and expanded-ID set: `NavigationMenu(theme, active, expanded, items, options)`. Nil expanded state is instance-local. Publish immutable NavigationItem snapshots; labels, order and options bind in place. DefaultOpen initializes newly introduced IDs, while Single reconciles open siblings in data order without user callbacks. Native menus/side popovers replace the old popup state; compact placement takes effect per opening. Full collapse/chevron transitions use native animation, and Reduced/Off settle geometry immediately.

HeaderLayout/FooterLayout builders now take `func(Theme)` and run once per mounted region. Use signals inside their bindings so title, styles and optional sibling regions preserve action editors. FooterColumns accepts snapshots/signals/getters and Options values/getters; columns and links retain their IDs. Replace UI/Style with Slots throughout. The header demo composes Slideover directly; Sidebar retains its separate layout example. See [advanced layouts](advanced.md#headerlayout-and-footerlayout).

## Drawer, Carousel and Marquee

- Replace DrawerState with an opening signal: `Drawer(theme, open, options, content)`. Use Extent in DIP for the sheet height (unset is half the available height). SnapPoints, OnSnap, drag thresholds and drag resizing/dismissal are removed. The handle is decorative. Native dialog lifetime, dismissal and focus restoration apply; Header/Footer remain outside the scrolling Body.
- Replace CarouselState.Index with `*ui.Signal[int]` passed to `Carousel(theme, index, items, options)`. Optional `CarouselOptions.Paused` borrows a signal at mount. Publish immutable keyed items; Build takes Theme and runs only when the current page mounts. Keep cross-page drafts in application signals. WatchDrag and release continuation are removed; arrows, keys, dots, orientation, RTL, Wrap and optional autoplay remain.
- Replace MarqueeState with an optional phase signal passed to `Marquee(theme, offset, options, content)` and optional `MarqueeOptions.Paused`. Content mounts once per copy, not once per frame. ContentKey remounts copies and resets phase. The phase accepts normalized assignments and receives snapshots on pause/configuration changes; native paint-time values carry travel between them.
- Share a container's disabling flag with Carousel/Marquee Disabled, or bind its inverse to Active, when automatic activity must stop too. Native ancestor Disabled only blocks input; independent animations/timers keep running. Full permits travel/autoplay; Reduced/Off stop both and reset Marquee to the start. No upstream patch is required.

### Sidebar and Splitter

Pass `*ui.Signal[bool]` to Sidebar and `*ui.Signal[float32]` to Splitter; drop Context/Key arguments. Options can be values or getters. Replace UI/Style callbacks with Slots. SidebarState is created with `NewSidebarState()` and contains Width/Open signals only; keep one per instance/window and retain the same State binding while mounted. Clear remembered width with `state.Width.Set(nui.Optional[float32]{})`.

Sidebar builders take Theme and SidebarScope; Collapsed/Open/Mobile are tracked getters, and the content builder receives a compact getter. Read them inside bindings or Show. Use a live Element pointer for ReturnFocus, owned by the mounted view. Resize and collapse controls use native capture, focus and keys; size/style/side changes preserve editors. Breakpoint/mode switches and zero-width collapse can remount content, so durable drafts belong in application signals. Sidebar's drawer handle is decorative.

Splitter still supports drag resizing, Home/End, configured arrow increments, RTL, percentage sizes and per-pane slots. These gestures were not removed with Drawer/Carousel gestures. Both pane builders run once; use bindings for changing content. OnChange only reports an effective user resize, while app assignments and constraint normalization remain silent. Divider Disabled leaves pane controls editable; parent Disabled blocks the whole subtree.

### FileUpload

Create `state := nui.NewFileUploadState()` outside the view. Replace mutable Files/Error fields with `state.Files.Get()/Peek()/Set(...)` and `state.Error.Get()/Peek()/Set(...)`; Files snapshots are immutable with unique non-empty IDs. Use `FileUpload(theme, state, options)` with a value or getter, and Slots instead of UI/Style callbacks. UI elements and the captured Context stay in the mounted component; state holds metadata signals and cancellation data only.

Add, Begin, Report, Cancel, Remove and Dispose remain available. UploadTicket is specific to application transfers, not the removed QueryState/QueryTicket scheduler. Completed, removed, canceled and superseded tickets reject publication. Report belongs in a captured Context.Post or Window.Update; workers must not mutate signals directly. Selecting and inspecting use Context.Post with generation rejection, and component unmount calls Dispose automatically. Plain ancestor Disabled only blocks input; share the flag with FileUpload.Disabled to cancel inspection, or use FormField.Disabled. Disabling does not cancel app uploads by itself.

List/grid preview height remains 320 DIP by default, zero hides it, and visible construction is bounded. Native grid cards grow for measured content rather than falling back to a legacy list-style engine. Files retain their IDs across metadata changes; actions keep focus across layout changes, and removal/cancel returns focus to the picker. InspectUploadFiles and PickUploadFiles remain cancellation-aware metadata helpers; no content reading, automatic thumbnails or network transfer is added.

### Chart

Create `state := nui.NewChartState()` in the model and pass it to `Chart(theme, state, options)`. Options accept a value or getter. SetData/SetCategories/SetTimeData/SetSlices retain copied, validated input; setter failures leave prior data unchanged. Replace direct Selected/SelectedSlice assignments with signal Set calls, and read them with Get in bindings or Peek in handlers. State contains no Context, Element or animation; keep one state per chart/window.

Use Slots in place of UI/Style callbacks, `[]s.Color` for Colors, and `func(Theme)` for Center. Center runs once per mounted region and reads changing data through bindings. Native Plot retains the area and updates axis labels. Input subscriptions request Repaint; Draw reads snapshots and uses the native painter's animation frame API, with no signal writes or per-frame rebuilding. The native tooltip owns timing/placement under the previously approved Tooltip scope.

Keyboard changes announce a point or slice once; pointer changes stay silent. OnFocusChange/OnSelect use ChartSelection, and direct application assignments and normalization remain silent. Graph types, axes, stack modes, gaps, stable visibility IDs, downsampling and basic bounded transitions remain supported. Reduced/Off settle spatial motion, and unmount releases subscriptions and drawing work.
