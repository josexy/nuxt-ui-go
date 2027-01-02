# Migrating to the run-once API

A MyGo view runs once per mount. Keep values in signals, pass bindings to properties and use stable keys for changing collections. Start with the [minimal app](../examples/minimal/main.go) and check [go.mod](../go.mod) for the required toolchain and runtime. The [component guide](#components) maps the previous API to its replacements.

## How a view changes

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

After a click, request a keyboard ring with `ui.FocusOptions{FocusVisible: true}`. Set `PreventScroll` independently to keep the viewport still. See [Focus and callbacks](inputs.md#focus-and-callbacks). While typing, use an unclaimed `Ctrl` or `Command` shortcut because the editor receives single letters first.

## Content callbacks

Builders run once per mount. Use `ui.Show`, `ui.For` and bindings inside them for changes. Register cleanup with `ui.OnCleanup`.

| Component | Builder and state |
| --- | --- |
| Card, Container, ScrollArea | Capture the theme in `func()`. Bind a ScrollArea to `ui.NewScrollState()` at mount, read `X()` and `Y()` in bindings and call `ScrollTo` from handlers |
| Form, FormField, Modal, Slideover | Use the `nui.Theme` passed to the builder for scoped controls |
| FieldGroup | Each item needs a stable ID and `Build func(nui.Theme) ui.Element`. Publish a new slice to reorder the controls |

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

For manual tasks, capture `c := ui.Current()` at mount. Post results through `c.Post`, cancel on cleanup and reject stale request IDs even when two requests have the same query. See [command search](../examples/command-search/main.go) and [manual sorting](../examples/table-manual-sorting/main.go).

## Languages

Built-in labels follow the window locale. Translate app-owned strings in your catalog or pass a reactive label. See [internationalization](i18n.md).

## Tests

| 0.x | Now |
| --- | --- |
| `ui.NewTester(func(c *ui.Context) { … }, w, h)` | `ui.NewTester(func() { … }, w, h)`, then `defer tt.Close()` |
| State changed between `tt.Frame()` calls | A signal set from the test, then `tt.Frame()` |
| Counting builds | `tt.Stats()`: `Made`, `Bindings`, `Restyled` and the other counters |
| — | `tt.Untracked()`, `tt.OwnedWrites()`, `tt.StaticEffects()` and `tt.DisposedMemos()` report lifecycle mistakes |

See [Performance](performance.md#measuring-a-change).

## Components

For all components, drop the Context argument, pass options directly or as a getter and replace `UI` and `Style` with `Slots`. Builders run once per mounted region. The table lists changes specific to common components.

| Component | Migration |
| --- | --- |
| Button, Link, Badge | Pass `(theme, label, props)`. Labels can be strings, functions, signals or memos. A labelled button's avatar is decorative |
| Icon, Kbd | Pass `(theme, svg, props)` or `(theme, keys, props)`. The SVG or string slice can be reactive |
| User | `OnActivate` determines button behavior at mount. User size controls the avatar and chip |
| AvatarGroup | Replace the Item border with `s.Shadow` for the outer ring |
| Main | Use `.Role(ui.RoleGroup)` for a nested Main that should not be a landmark |
| Card, Chip, Container | Pass content after options. Card's header and footer mount independently of the body |
| Separator, Empty | Set the Indicator background for a line and the Leading text color for Empty's icon or spinner |
| Alert | Bind visibility with `ui.Show` and update the signal in `OnClose` |
| Skeleton, Progress | Replace `FillWidth()` with `.Style(s.Width(s.Fill))`. Set the background of Root or Progress's Indicator |
| ProgressGroup | Pass a slice or reactive source of segments. Each Build creates its own legend row |
| Toggle, ToggleGroup | Bind a boolean or the selected key. ToggleGroupMultiple binds a `*ui.Signal[[]T]` holding the chosen values in order |
| Input, Textarea | Bind a string signal. Use the returned native editor for focus, selection and styling. Clear is undoable. [Undo and redo](compatibility.md#undo-and-redo-notifications) call `OnChange` for changed text without repeating `OnClear` |
| Listbox, ListboxMultiple | Replace ListboxState and Multiple with a string signal or a set of IDs. Publish items directly. Lend a query signal through SearchTerm. Build takes one ListboxItem |
| Table | Replace TableState and SetRows with `Table(theme, items, key, columns, props)`. Bind selection, sorting and layout in options. Scroll with `.Table.Rows`. Cell takes the item. Remove stale selected keys explicitly. See [Table popup selection](compatibility.md#table-popup-selection) |

### Removed options and types

Each setting now has one name, and options no longer include fields their component ignores. This also applies when upgrading from a v1.0.0 beta.

| Removed | Use instead |
| --- | --- |
| `Neutral: true` on Button and Toggle | `Color: nui.Neutral` |
| `Vertical: true` on Progress, User, Separator, Marquee and Splitter | `Orientation: nui.Vertical` |
| Pagination `Siblings: n` | Keep an existing `SiblingCount`. Otherwise set `SiblingCount: nui.Set(n)` only for `n > 0`. Omit it for zero or negative values to keep the default of two pages on each side. `nui.Set(0)` hides all siblings |
| Timeline `Current` | Set `CurrentID` to the ID at the old index. Count from the end when `Reverse` is true |
| CheckboxTri `OnStateChange` | `CheckboxOptions.OnChange` with a `func(bool)` that reads `state.Peek()` for the complete state |
| CommandAction `Shortcut: "Ctrl S"` | `Kbds: []string{"Ctrl S"}` preserves the single key cap. Use `[]string{"Ctrl", "S"}` for two caps. Keep any existing nonempty `Kbds`, which took precedence |
| Sidebar `Footer` | `FooterContent`, whose builder also takes a `SidebarScope` |
| SelectMenu `ExternalFilter` and `OnQuery` | Use `IgnoreFilter` and `OnSearchTermChange`. See [how to merge existing settings](#flattening-selectmenu-options) |
| SelectMenu `SearchPlaceholder` | Set `FilterInput: &nui.InputOptions{Placeholder: …}` or fill in an existing `FilterInput`'s placeholder only if empty |
| SelectMenu `Filter` | Delete it. `SearchInput` already controlled visibility and defaults to true |
| `SearchSelect(theme, selected, items, label)` | [InputMenu with a reactive label and localized placeholder](#replacing-searchselect) |
| `SelectionState[T]` and `NewSelection` | [An ordered slice signal](#migrating-selectionstate) made with `ui.NewSignalFunc([]T{…}, slices.Equal)` |
| `ButtonVariant` | `Variant` |
| `TableLoadingAnimation` and the `TableLoading…` constants | `LoadingAnimation` and the `Loading…` constants |
| `ToggleOptions` | `CheckboxOptions` or `SwitchOptions`, now separate types |
| `ChoiceGroupOptions` and `ChoiceGroupProps` | `CheckboxGroupOptions` or `RadioGroupOptions`, now separate types, and `CheckboxGroupProps` or `RadioGroupProps` |
| `Loading`, `LoadingIcon` and `UncheckedIcon` on Checkbox and CheckboxTri; `Max` on RadioGroup | Delete them: they had no effect |
| `Width`, `MaxHeight` and `Fullscreen` on Slideover and Drawer | Delete them: they had no effect. Size a Slideover with `Extent` and a Drawer with `Extent` and `MaxExtent` |
| `FooterColumns`, `FooterColumn`, `FooterColumnsOptions`, `FooterColumnsProps` and `ComponentFooterColumns` | [Link in rows and columns](#replacing-footercolumns) |
| `InputDateOptions` on InputDateRange | `InputDateRangeOptions`, with `OnValueChange` in place of `OnRangeChange`. First delete any `OnValueChange` already set there: InputDateRange never called it |
| `OnRangeChange` on InputDate | Delete it: InputDate never called it |
| InputNumber `IncrementIcon` and `DecrementIcon` | `Leading` in `IncrementOptions` and `DecrementOptions`. Keep an existing `Leading`, which took precedence |
| InputNumber `IncrementDisabled` and `DecrementDisabled` | `Disabled` in `IncrementOptions` and `DecrementOptions`. If `Disabled` was already set there, disable the button when either was true |
| CommandAction `OnSelectEvent` | The palette's `OnSelectEvent`, [routed by command ID](#moving-command-handlers) |
| Sidebar `Header` | `HeaderContent` or the start of the content. See [the differences](#replacing-sidebars-header) |
| Sidebar `Mode`, `SidebarMode`, `SidebarSlideover`, `SidebarModal` and `SidebarDrawer` | Delete them. Narrow windows always open the sidebar as a slideover, the former default |

- Move the remaining fields of a nested `ModalOptions: nui.ModalOptions{…}` literal directly into `SlideoverOptions` or `DrawerOptions`.
- For Timeline, keep any nonempty `CurrentID` that was already set. Otherwise convert a valid zero-based `Current` index `i` to `items[i].ID`, or `items[len(items)-1-i].ID` with `Reverse`. Use `""` for an unset or out-of-range index. To follow a position as the items or direction change, calculate the ID inside the options function.
- InputTags limits its draft with the embedded `InputOptions.MaxLength`, which had no effect before. In a literal that already sets `InputOptions: nui.InputOptions{…}`, move `MaxLength` inside it.
- CommandPalette panics when `Modal.Title` is set, including when an options function starts returning it after mounting. It ignored the field before. Delete it, or move the text to the palette's `Title` to show it.
- Textarea, InputMenu and InputMenuMultiple panic when `Password` is true, including when an options function starts returning true after mounting. They ignored it before and showed the text.

#### Combining CheckboxTri callbacks

If a `CheckboxTriOptions` literal already sets `CheckboxOptions`, put `OnChange` inside it. Go rejects an outer `OnChange` alongside the embedded field. If you used both callbacks, read the state before the first callback can change it.

```go
nui.CheckboxTri(theme, state, nui.CheckboxTriOptions{
	CheckboxOptions: nui.CheckboxOptions{
		Label: "All items",
		OnChange: func(checked bool) {
			v := state.Peek()
			onChange(checked)
			onStateChange(v)
		},
	},
})
```

#### Moving command handlers

An action's `OnSelectEvent` ran instead of the palette's. Handle its ID first and return, so the shared handler still skips it. `CommandAction.OnSelect` and the palette's `OnSelect` are unchanged.

```go
nui.CommandPalette(theme, open, query, actions, nui.CommandPaletteOptions{
	OnSelectEvent: func(e *nui.CommandEvent) {
		if e.ID == "delete" {
			onDelete(e) // the action's former OnSelectEvent
			return
		}
		onCommand(e) // the palette's existing handler, if any
	},
})
```

#### Replacing Sidebar's Header

If `HeaderContent` is also set, delete `Header`: it was not shown. Otherwise choose by where the content belongs.

- `HeaderContent` replaces the title and description in both layouts, as `Header` did in narrow windows. It receives a `SidebarScope` too. Include the title yourself if you still want it.
- The start of the content builder keeps the title. It scrolls with the rest, while `Header` stayed fixed below the title on the desktop.

Both also show while the sidebar is collapsed, as `Header` did. Hide them with the scope's `Collapsed` or the content's `compact` getter.

#### Replacing FooterColumns

Define the column type in your app and keep the existing `Items` slices. Arrange `Link` with MyGo's Row and Column. Here `page` is the app's `*ui.Signal[string]`, and `s` and `ui` are MyGo's `style` and `ui` packages.

```go
type column struct {
	ID, Title string
	Items     []nui.NavigationItem
}
columns := []column{
	{ID: "docs", Title: "Documentation", Items: []nui.NavigationItem{
		{ID: "guide", Label: "Guide"},
		{ID: "api", Label: "API", Disabled: true},
	}},
}
ui.Row().Style(s.Wrap(true), s.Gap(32)).Children(func() {
	for _, col := range columns {
		ui.Column().Style(s.Grow(1), s.Basis(160), s.Gap(16), s.Align(s.Start)).Children(func() {
			if col.Title != "" {
				ui.Text(col.Title).Role(ui.RoleHeading).Level(3).Style(s.FontWeight(600))
			}
			for _, item := range col.Items {
				nui.Link(theme, item.Label, func() nui.LinkOptions {
					return nui.LinkOptions{Active: page.Get() == item.ID, Disabled: item.Disabled}
				}).OnClick(func() { page.Set(item.ID) })
			}
		})
	}
})
```

`Basis` replaces `MinColumnWidth`. Use `ui.For` keyed by ID if the columns or links change after mounting. Place an icon beside the link. Put the work of `OnSelect` and `OnNavigate` in `OnClick`, and return early where `OnSelect` called `PreventDefault`.

#### Flattening SelectMenu options

When removing a nested `ListboxOptions: nui.ListboxOptions{…}` from `SelectMenuOptions`, keep the outer `Color`, `Size`, `Loading`, `LoadingIcon` and `FilterFields`. Discard the inner copies even when the outer values were omitted. For example, moving an inner `Loading: true` to the trigger would prevent it from opening.

Drop the inner `Filter` even if it was explicitly false. Keep the existing `SearchInput` or leave it unset to show the search box. To hide it, use `SearchInput: nui.Set(false)`. A retained query still filters the list.

Move the other inner fields up one level. Two pairs of settings need special handling if you used both names.

- Set `IgnoreFilter` to the logical OR of the old `ExternalFilter` and `IgnoreFilter`.
- In the new `OnSearchTermChange`, call the old `OnQuery` first and the old `OnSearchTermChange` second, skipping nil callbacks. Leave `FilterInput.OnChange` in place. The editor calls it before the menu callback.

#### Replacing SearchSelect

InputMenu takes a string in `Label`. For a signal or memo, read it in the options function. For a function, call `label()` there. A plain string can go straight into `Label`.

Supply the placeholder from your [app's translations](i18n.md#text-your-app-translates). This example uses a label signal and the two former translations with `github.com/egoist/mygo/i18n`.

```go
c := ui.Current()
languages := nui.SupportedLocales()
nui.InputMenu(theme, selected, items, func() nui.InputMenuOptions {
	placeholder := "Search workspaces…"
	if i18n.Match([]string{c.Locale()}, languages) == "zh-Hans" {
		placeholder = "搜索工作区…"
	}
	return nui.InputMenuOptions{
		Label: label.Get(), Placeholder: placeholder,
		OpenOnClick:  nui.Set(true),
		FilterFields: []string{"label", "description"},
	}
})
```

#### Migrating SelectionState

Keep the signal in the app model. For string keys, import `slices` and use `ui.NewSignalFunc([]string(nil), slices.Equal)` to start with no selection. A nil slice and an empty slice both work. The signal pointer itself must be non-nil.

| Former method | With a signal named `selected` |
| --- | --- |
| `Values()`, `PeekValues()` | `selected.Get()` in bindings and `selected.Peek()` in handlers. Both return the published slice. Use `slices.Clone` for an editable copy |
| `Has(key)`, `Len()` | `slices.Contains(selected.Get(), key)`, `len(selected.Get())`. Use `Peek()` for `PeekHas` and `PeekLen` |
| `Set(values)`, `Clear()` | `selected.Set(slices.Clone(values))` if the caller may reuse the slice, and `selected.Set(nil)` to clear. `Set` returns no change flag |
| `Add(key)` | If the key is absent, call `selected.Set(append(slices.Clone(selected.Peek()), key))` |
| `Remove(key)` | Remove all occurrences from a copy with `slices.DeleteFunc(slices.Clone(selected.Peek()), func(v T) bool { return v == key })` and publish the result with `Set` |
| `Toggle(key)` | Test membership with `slices.Contains(selected.Peek(), key)`, then remove or add the key. The old return value was membership after the toggle |

Treat published slices as immutable. The signal stores the slice you give it and preserves duplicates, so `len` counts repeats. To retain the old immediate uniqueness guarantee, remove duplicates in first-occurrence order before initialization and each app write. ToggleGroupMultiple shows each key once and leaves app writes silent. A user press removes repeats, toggles the key, publishes a new slice and calls `OnChange` once.

### Choice controls and sliders

Checkbox and Switch take `*ui.Signal[bool]`; RadioGroup takes `*ui.Signal[T]`; CheckboxGroup takes `*ui.Set[T]`. Pass immutable option slices, signals or getters. The option's Value keeps each mounted row stable. Program assignments never invoke a component callback.

Slider takes `*ui.Signal[float64]`. Presentation changes preserve its focus and current value. It renders an out-of-range assignment at the nearest endpoint without rewriting app state; clamp application values yourself if needed. User edits clamp and snap. The value tooltip follows native placement/timing beside the slider. With Slots, Indicator styles the track and Thumb styles its own fill/border; set both colors explicitly when they should match. Full Switch motion uses the theme transition, Reduced snaps its thumb while fading the track, and Off settles without interpolation.

RangeSlider now takes two `*ui.Signal[float64]` values and bound `RangeSliderOptions`. It keeps each endpoint’s identity and stops at the configured gap instead of swapping thumbs. App writes are silent and stay app-owned. `ReadOnly` keeps both thumbs focusable while blocking edits. Indicator and Thumb are native styled elements; customize them with `Slots`, and use the returned element for root styles.

### Popover

Call `Popover(theme, anchor, open, props, func() { ... })` with a mounted anchor. Style `Panel` through Slots. Content mounts once per opening, so keep durable drafts in application signals.

- Pass the inner form theme to inherit disabled and submission state. For a separately disabled or loading anchor, bind the same flag to `PopoverOptions.Disabled`.
- Placement, Offset, MatchAnchor and SwallowOutside apply on the next opening. MatchAnchor sets the exact width. Outside presses still pass through unless SwallowOutside is enabled. Replacing the anchor requires remounting the Popover.
- Hover mode preserves the anchor’s own `OnHover` handlers. Use a close delay to let the pointer cross the gap.
- A closing panel can finish its exit animation after the content unmounts. See [Popover](inputs.md#popover-show-content-next-to-a-control) and [native boundaries](compatibility.md#popover-native-boundaries).

### Select, InputMenu and SelectMenu

Use `Select(theme, valueSignal, items, props)` and `SelectMultiple(theme, orderedSliceSignal, items, props)`. SelectState and SetOptions are removed; publish immutable option snapshots directly. Typed zero keys remain valid; use Optional[T] to represent absence explicitly.

Use InputMenu / InputMenuMultiple with a selected string / ordered slice signal. SearchState and the Multiple option are removed. SearchTerm and Open are optional signals borrowed at mount. The return value is InputMenuElement: its embedded Element is the compound layout, and Input is the native editor. SearchSelect is removed; see [Removed options and types](#removed-options-and-types). Autocomplete permits free text but does not change the selected-state type.

Use SelectMenu / SelectMenuMultiple with a string signal / native set and reactive ListboxItem data. SelectMenuState, SetItems and Handles are removed. Open and SearchTerm borrow their signals at mount; OnOpenChange reports user changes only. Both Loading and a pending local search block choosing obsolete results. Item cancellation, groups and virtualized rows remain supported.

Use Slots in place of UI/Style. Popups follow the [native lifetime/placement boundary](compatibility.md#popover-native-boundaries). Keep durable selections/queries in the app; app assignments and option changes are silent. Undo and redo report changes through the editor’s text or search callback. Remove any manual notifications for these edits. Remote scheduling is application-owned; the website simulation demonstrates rejecting obsolete request numbers without QueryState or query tickets.

### Modal, Slideover and Tooltip

ModalWithOptions is removed; call `Modal(theme, openSignal, props, func(inner Theme) { ... })`. Slideover uses the same signal/callback shape. Header/Footer take `func(Theme)` without Context. ReturnFocus is `*ui.Element`, usually a local variable filled by Ref. Both overlays return no transient panel. Use Slots to style them and keep app drafts in signals; reopening may create fresh local content.

Tooltip now calls `Tooltip(theme, anchor, text, props)` and returns nothing. Remove Open, Placement, Offset and DelayDuration from TooltipOptions. Native TooltipBase owns timing, placement and dismissal. Keep Disabled, MaxWidth, Kbds and Slots; a disabled anchor can still show native help unless TooltipOptions.Disabled suppresses it. Use Popover when you need application-controlled opening or placement. See [overlay guidance](overlays-navigation.md#tooltip).

### DropdownMenu and ContextMenu

Replace MenuState/SetItems/Searching/Close with an opening signal, reactive MenuItem slices and component-owned local search. Call `DropdownMenu(theme, anchor, open, items, props)` or `ContextMenu(...)`; both return nothing. MenuItem.Build is func(Theme), UI/Style become Slots, and SearchTerm is a signal. Use MenuItem.Content for per-level settings. IDs remain unique across the tree. Ordinary commands use anchor.Menu/ContextMenu with OnClick instead of Chosen.

DropdownMenu owns its anchor click handler. MenuOptions.Disabled should follow the same application flag as the anchor; ContextMenu preserves its target's ordinary clicks. Search retains editor focus, Tab closes and returns to the trigger, and hover opens a submenu without a library timing scheduler. Placement/Offset apply on opening. See [menu guidance](overlays-navigation.md#dropdownmenu-and-contextmenu) for native lifetime and application-open positioning.

### Toast

Install `ToastViewport(theme, optionsOrGetter)` once per window; it has no Context argument or returned handle. `Toast(c, theme, options)` and `CloseToast(c, id)` remain action services using the Context captured while mounting. ID/title/description/color/timeout, one Action/OnAction and OnClose remain. Native same-ID replacement may rebuild content.

Set `Color` to `Success`, `Info`, `Warning` or `Error` for an automatic status icon. Style it through the `Leading` slot on `ToastViewport`. The old per-toast `Icon` field remains unavailable.

The migration removed Progress/ProgressOptions and ToastProgressOptions, Limit, Actions/ToastActionOptions, Avatar, Orientation, Close/CloseOptions/CloseIcon and per-toast UI/Style/Decoration. Put common Slots on ToastViewport. Native queuing, newest-three display, pause, expiry and callbacks are used directly; there is no countdown or replacement queue. Put richer interactive content in application UI. Native notifications can cover dialog controls; choose their placement or explicitly close an old notice before starting a new modal action, as the Settings example does.

### Collapsible and Accordion

Call `Collapsible(theme, openSignal, optionsOrGetter, func(Theme))` and `Accordion(theme, openIDsSignal, items, optionsOrGetter)`. Open IDs use `*ui.Signal[[]string]`; immutable items may be a slice, signal, memo or getter. IDs keep mounted rows stable. AccordionItem.Content takes only Theme and runs once per mounting; UI/Style become Slots. Native heading navigation stops at the edges.

Default closing releases body controls while native exit visuals remain inert. KeepMounted retains hidden editors and undo history; changing it while open preserves the body. Program writes are silent. Single mode renders the first open ID without normalizing the application signal; a user opening another item replaces that list. Temporarily missing IDs remain in the application signal.

### Tabs and navigation

Tabs and Stepper take `(theme, selectedIDSignal, items, optionsOrGetter)`; Pagination takes `(theme, pageSignal, optionsOrGetter)`. Breadcrumb and Timeline take `(theme, items, optionsOrGetter)`. Publish immutable item slices/signals/memos/getters with stable IDs. Items use Decoration.Slots; Content callbacks take only Theme and build once per mounting.

Tabs keep native button activation and roving focus, with manual or automatic selection, named tab panels and Controls relationships. KeepMounted retains hidden editors. Full uses a native matched Indicator transition; Reduced/Off settle immediately. Global, instance and item Indicator slots apply to pill and underline variants; constant Trigger backgrounds still override the default pill surface. There is no library indicator timer or frame model.

Pagination quietly corrects pages after totals change. Stepper allows previous steps and the next step in Linear mode, with CanSelect evaluated on activation. Unknown step IDs remain unselected. Timeline OnSelect reports an action without changing CurrentID. Native focus moves to a valid current header when mounted content disappears.

### Banner and ErrorView

Call `Banner(theme, openSignalOrNil, optionsOrGetter)` and `ErrorView(theme, optionsOrGetter)` without Context. Banner visibility uses `*ui.Signal[bool]`; nil uses local initially-open state. Closing notifies once only for user dismissal. Actions takes `func(Theme)` and runs once per mounting; UI/Style become Slots. Presentation edits preserve actions, while close, action replacement and Banner selectability changes release their old contents. ErrorView retries remain application-owned and Clear=false only hides the default retry button.

### Form

Call `Form(theme, formState, optionsOrGetter, func(Theme))`. Initialize model state with `nui.NewFormState()`, and publish serialized FormField.Name/Value through a getter. Read `form.Submitting.Get()` and `form.Field(name).Get().Dirty` in bindings; use Peek in handlers. Field returns an immutable snapshot reader: the old mutable Fields map, Register loop and FormFieldState.Handle are removed. `BindFormControl(fieldTheme, element)` associates a custom control during mounting without saving elements in the model.

BeginAsync/CompleteAsync/Cancel remain UI-thread actions, with independent ticket values and stale-result rejection. Removing fields or unmounting invalidates pending work. LoadingAuto disables interaction without removing submitted values. Reset takes the next published values/drafts as the clean baseline; restore app signals before calling it. UI/Style are replaced by Slots.

### Numeric input

Replace `InputNumber(c, theme, &value, &numberState, options)` with `InputNumber(theme, valueSignal, props)`. NumberState and its handles are removed. Use a signal of Optional[float64] for empty values, or float64 to share the same signal directly with Slider. Options accept a value or getter and styling uses Slots. The returned native editor provides Focus and text selection. Its draft lasts only while mounted; app writes stay silent. [Undo and redo](compatibility.md#undo-and-redo-notifications) call OnChange for a changed draft and OnValueChange for a changed committed value.

### Tags, PIN, rating and mixed checkboxes

InputTags, PinInput, InputRating and CheckboxTri take a theme, value signal and value/getter options, without Context, TagsState or PinState. InputTags uses an immutable string-slice signal; InputRating uses int; CheckboxTri uses CheckState (a native alias). Use Slots instead of UI/Style. App writes and presentation changes are silent. InputTags owns its draft and returns InputTagsElement with a native Input for text operations.

PinInput is the native OneTimeCodeInput. Remove Variant, Placeholder and ReadOnly; remove Item/Label/SeparatorSlot overrides and use Root styling. Native cell geometry, dash separators, full-width digit folding, selection and caret feedback are intentional differences. Use Disabled to stop editing, or ordinary Input with ReadOnly for selectable/copyable read-only text. Native code inputs currently expose only a metadata ReadOnly method, which does not prevent edits. Undo and redo report changed codes through OnChange without repeating OnComplete. The component does not truncate app assignments when Length or Numeric changes.

Rating application values are no longer normalized during rendering: keep your intended value in the signal; the displayed rating is bounded by Max, and user edits commit in range. Three-state checkboxes use the native mixed-state base; parent-child selection remains application-owned.

### Native Calendar, InputDate and InputTime

Use `ui.NewSignal(time.Now())` for Calendar, InputDate and InputTime and `ui.NewSignal(ui.DateRange{})` for RangeCalendar and InputDateRange. Remove CalendarState/DateInputState/DateRangeInputState/TimeInputState and the old Date/ClockTime/DateSelection helpers. Native single date/time fields always hold a value; initialize the intended time. Use `time.Parse`, time.Time methods and application-owned time zones. Replace Calendar's Range option with RangeCalendar.

InputDate and InputDateRange now open native calendars instead of editing date segments. InputTime edits hours/minutes and the regional AM/PM period, retaining the value's other fields. Options are direct fields, no longer embedded InputOptions, and InputDateRange has its own InputDateRangeOptions. Root is the only style slot. Color, Size, field Variant/Highlight/errors, Disabled and effective user callbacks remain; application writes are silent.

Remove ReadOnly, optional single values, date text/paste and draft callbacks, seconds editing, TwelveHour/Granularity, custom steps/snapping, min/max and unavailable-date/time predicates, range-length/fixed-end constraints, week numbers, custom month/year views/builders and individual cell/segment/adornment styles. Native regional formats own week starts and the hour cycle. Native cells keep their geometry. RangeCalendar Months supports one to three; popup fields use one month. Use Form/application validation for booking rules rather than disabled date cells.

Native Calendar/TimeInput ReadOnly metadata does not prevent editing; use Disabled, or format the value in a regular read-only Input for selectable text. The native time editor has numeric key/touch input, without text composition, clipboard editing, clearing or undo. Regional layout changes follow native segment lifetime. See [date/time guidance](forms-data.md#calendar-inputdate-and-inputtime) and [compatibility](compatibility.md#native-date-and-time-boundaries).

### ColorPicker signals

Replace ColorPickerState and `*ui.Color` with `*ui.Signal[s.Color]`; call `nui.ColorPicker(theme, color, options)`. Options may be a getter. Size, Throttle, callbacks and Root/Panel/Body/Item/Label styles remain. The native SV area now keeps its own fixed height while Size controls width/text. Use Slots instead of UI/Style.

The native panel and nui RGBA inputs share the signal. App assignments stay silent, and stale trailing notifications are cancelled on overwrite, disabling or unmount. Undo and redo in RGBA and HEX report color changes through the same throttle. See [ColorPicker guidance](forms-data.md#colorpicker) for native formatting, locale and color-space boundaries.

### Tree hierarchy and application-owned loading

Replace TreeState with reactive TreeNode items, a selected-ID signal (`Tree`) or independent selection set (`TreeMultiple`), and an expanded-ID set. Call `Tree(theme, selected, expanded, items, options)` without Context; remove Multiple from options. Replace UI/Style with Slots. Builders now take `(Theme, func() TreeItemState)`; use the getter in bindings to follow selected/expanded state without rebuilding rows.

Remove PropagateSelect, BubbleSelect, Indeterminate, Lazy, OnLoad, TreeTicket, CompleteLoad, Retry, Error, Close and Outline/RowBuilds access. Compute aggregate selection and loading/error state in application code, cancel I/O on replacement/unmount and reject stale results before publishing fresh children. Publishing children never expands a collapsed branch. An empty non-nil Children slice is now an expandable native branch; use nil for a leaf. DefaultExpanded is per mounted instance; application-owned expanded keys persist across remounts. See [Tree](forms-data.md#tree) for callbacks, native assistive expansion and scalability boundaries.

### CommandPalette

Use `CommandPalette(theme, open, query, actions, options)` with app-owned signals and immutable actions. Remove CommandPaletteState, CommandIndex/NewCommandIndex, CommandMatch, QueryState/QueryTicket, Search callbacks and Refresh/Close calls. Local fuzzy matching uses the shared choice-search worker; SearchExecution controls its execution policy. Remote results use `Options.Results *ui.Signal[CommandResults]` and OnParentChange. Applications own filtering, cancellation, generation checks and cleanup; mismatched/pending/error results are inert. See [CommandPalette](advanced.md#commandpalette) and [the remote-search example](../examples/command-search/main.go). Undo and redo report query changes through OnSearchTermChange.

### Navigation and header/footer layouts

Replace NavigationState with an active-ID signal and expanded-ID set: `NavigationMenu(theme, active, expanded, items, options)`. Nil expanded state is instance-local. Publish immutable NavigationItem snapshots; labels, order and options bind in place. DefaultOpen initializes newly introduced IDs, while Single reconciles open siblings in data order without user callbacks. Native menus/side popovers replace the old popup state; compact placement takes effect per opening. Full collapse/chevron transitions use native animation, and Reduced/Off settle geometry immediately.

HeaderLayout/FooterLayout builders now take `func(Theme)` and run once per mounted region. Use signals inside their bindings so title, styles and optional sibling regions preserve action editors. FooterColumns is [removed](#replacing-footercolumns). Replace UI/Style with Slots throughout. The header demo composes Slideover directly; Sidebar retains its separate layout example. See [advanced layouts](advanced.md#headerlayout-and-footerlayout).

### Drawer, Carousel and Marquee

- Replace DrawerState with an opening signal passed to `Drawer(theme, open, options, content)`. Use Extent for the starting height in DIP and MinExtent/MaxExtent for its bounds. The [Drawer handle](advanced.md#drawer) supports continuous resizing, keyboard adjustment and pull-down dismissal. SnapPoints, OnSnap and configurable gesture thresholds are removed. Native dialog lifetime and focus restoration apply. Header/Footer remain outside the scrolling Body.
- Replace CarouselState.Index with `*ui.Signal[int]` passed to `Carousel(theme, index, items, options)`. Optional `CarouselOptions.Paused` borrows a signal at mount. Publish immutable keyed items; Build takes Theme and runs only when the current page mounts. Keep cross-page drafts in application signals. WatchDrag and release continuation are removed; arrows, keys, dots, orientation, RTL, Wrap and optional autoplay remain.
- Replace MarqueeState with an optional phase signal passed to `Marquee(theme, offset, options, content)` and optional `MarqueeOptions.Paused`. Content mounts once per copy, not once per frame. ContentKey remounts copies and resets phase. The phase accepts normalized assignments and receives snapshots on pause/configuration changes; native paint-time values carry travel between them.
- Share a container's disabling flag with Carousel/Marquee Disabled, or bind its inverse to Active, when automatic activity must stop too. Native ancestor Disabled only blocks input; independent animations/timers keep running. Full permits travel/autoplay; Reduced/Off stop both and reset Marquee to the start. No upstream patch is required.

### Sidebar and Splitter

Pass `*ui.Signal[bool]` to Sidebar and `*ui.Signal[float32]` to Splitter; drop Context/Key arguments. SidebarState is created with `NewSidebarState()` and contains Width/Open signals only; keep one per instance/window and retain the same State binding while mounted. Clear remembered width with `state.Width.Set(nui.Optional[float32]{})`.

Sidebar builders take Theme and SidebarScope; Collapsed/Open/Mobile are tracked getters, and the content builder receives a compact getter. Read them inside bindings or Show. Use a live Element pointer for ReturnFocus, owned by the mounted view. Resize and collapse controls use native capture, focus and keys; size/style/side changes preserve editors. Breakpoint switches and zero-width collapse can remount content, so durable drafts belong in application signals.

Splitter still supports drag resizing, Home/End, configured arrow increments, RTL, percentage sizes and per-pane slots. Both pane builders run once. Use bindings for changing content. OnChange only reports an effective user resize, while app assignments and constraint normalization remain silent. Divider Disabled leaves pane controls editable. Parent Disabled blocks the whole subtree.

### FileUpload

Create `state := nui.NewFileUploadState()` outside the view. Replace mutable Files/Error fields with `state.Files.Get()/Peek()/Set(...)` and `state.Error.Get()/Peek()/Set(...)`; Files snapshots are immutable with unique non-empty IDs. Use `FileUpload(theme, state, options)` with a value or getter, and Slots instead of UI/Style callbacks. UI elements and the captured Context stay in the mounted component; state holds metadata signals and cancellation data only.

Add, Begin, Report, Cancel, Remove and Dispose remain available. UploadTicket is specific to application transfers, not the removed QueryState/QueryTicket scheduler. Completed, removed, canceled and superseded tickets reject publication. Report belongs in a captured Context.Post or Window.Update; workers must not mutate signals directly. Selecting and inspecting use Context.Post with generation rejection, and component unmount calls Dispose automatically. Plain ancestor Disabled only blocks input; share the flag with FileUpload.Disabled to cancel inspection, or use FormField.Disabled. Disabling does not cancel app uploads by itself.

List/grid preview height remains 320 DIP by default, zero hides it, and visible construction is bounded. Native grid cards grow for measured content rather than falling back to a legacy list-style engine. Files retain their IDs across metadata changes; actions keep focus across layout changes, and removal/cancel returns focus to the picker. InspectUploadFiles and PickUploadFiles remain cancellation-aware metadata helpers; no content reading, automatic thumbnails or network transfer is added.

### Chart

Create `state := nui.NewChartState()` in the model and pass it to `Chart(theme, state, options)`. Options accept a value or getter. SetData/SetCategories/SetTimeData/SetSlices retain copied, validated input; setter failures leave prior data unchanged. Replace direct Selected/SelectedSlice assignments with signal Set calls, and read them with Get in bindings or Peek in handlers. State contains no Context, Element or animation; keep one state per chart/window.

Use Slots in place of UI/Style callbacks, `[]s.Color` for Colors, and `func(Theme)` for Center. Center runs once per mounted region and reads changing data through bindings. Native Plot retains the area and updates axis labels. Input subscriptions request Repaint; Draw reads snapshots and uses the native painter's animation frame API, with no signal writes or per-frame rebuilding. The native tooltip owns timing/placement under the previously approved Tooltip scope.

Keyboard changes announce a point or slice once; pointer changes stay silent. OnFocusChange/OnSelect use ChartSelection, and direct application assignments and normalization remain silent. Graph types, axes, stack modes, gaps, stable visibility IDs, downsampling and basic bounded transitions remain supported. Reduced/Off settle spatial motion, and unmount releases subscriptions and drawing work.
