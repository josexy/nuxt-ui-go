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
