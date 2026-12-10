# Migrating to the run-once API

NuxtUI Go now runs on MyGo's run-once model. A view is made once; state lives in signals; and when a signal changes, only what reads it changes, in place. Every component signature changes with it. This guide maps each 0.x pattern to its replacement. The general sections apply to every component; the [component table](#components) lists each component's own changes.

The [changelog](../CHANGELOG.md) names the MyGo version this applies to.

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

Callbacks that make a component's content, such as a Modal's content or a Card's body, become `func()` and run once each time the content is mounted. Use `ui.Show`, `ui.For` and bindings inside them for what changes, and `ui.OnCleanup` for work to cancel when the content goes. The app's `Theme` reaches them by closure.

FormField and Form content and FieldGroup items take a `Theme` argument: the app's theme with the size and position those components give the controls inside them. Show the controls with that theme.

## Background work

Capture the window's Context with `ui.Current()` while the component is made, start the work from a handler or a `ui.Watch`, and publish its result with `c.Post`. Cancel it with `ui.OnCleanup`.

```go
c := ui.Current()
name := ui.NewSignal("report")
result := ui.NewSignal("")
ui.Watch(name.Get, func(n, _ string) {
	go func() {
		text := "loaded " + n // slow work
		c.Post(func() {
			if name.Peek() == n { // a stale result is dropped
				result.Set(text)
			}
		})
	}()
})
ui.Text(result)
```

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
| Input, Textarea | `Input(theme, value, props)` and `Textarea(theme, value, props)`: `value` a `*ui.Signal[string]`, `props` the options or a function returning them. They return the `*ui.TextInputElement` or `*ui.TextAreaElement` that edits the text, the field itself, so `.Focus()`, `.Ref` and `.Style` reach it; there is no outer container. `UI` and `Style` give way to `Slots` (Root, Editor, Leading, Trailing). The clear button is no stop of Tab, and a clear is one undoable edit. Textarea's Cmd+Enter (Ctrl+Enter) calls `OnSubmit` |
| Listbox, ListboxMultiple | `Listbox(theme, value, items, props)` with `value` a `*ui.Signal[string]`, and `ListboxMultiple(theme, selected, items, props)` with `selected` a `*ui.Set[string]`, in place of `Multiple`; `items` a `[]ListboxItem` or a function, signal or memo returning one, and `props` the options or a function returning them. `ListboxState` is gone, with `SetItems`, `Close` and `Searching`: set the items from a handler, and the query, the highlight, the scroll position and the search live in the listbox, which cancels its search as it goes. `SearchTerm` is a `*ui.Signal[string]` the app lends for the query. `Build` takes the item alone, `func(ListboxItem)`. `UI` and `Style`, the listbox's and an item's, give way to `Slots` |
