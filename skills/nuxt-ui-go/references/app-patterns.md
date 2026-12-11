# App patterns for NuxtUI Go

Cross-cutting patterns every screen needs. Component-specific details, including each component's exact state shape, are in `components/<id>.md`.

Contents: 1 Window and startup · 2 Views run once · 3 State in signals · 4 Reading and writing state · 5 Changing structure and lists · 6 Options and labels · 7 Unset versus explicit values · 8 Background work · 9 Overlays and notifications · 10 Theming and styling · 11 Language · 12 Tests

## 1. Window and startup

Add the library with `go get github.com/josexy/nuxt-ui-go/ui@latest` and build and run with `CGO_ENABLED=0`.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type app struct {
	config *ui.Signal[nui.AppConfig] // the settings change it; the view follows it
	name   *ui.Signal[string]
	saved  *ui.Signal[int]
}

func (a *app) view() {
	theme := nui.App(a.config) // once, at the top of the view
	ui.Column().Style(s.Padding(24), s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.TextInput(a.name).Label("Name").Style(s.Width(240))
		nui.Button(theme, "Save", nui.ButtonOptions{Color: nui.Primary, Leading: lucide.Check()}).
			OnClick(func() { a.saved.Update(func(n int) int { return n + 1 }) })
		ui.Textf("Saved %d times", a.saved)
	})
}

func main() {
	a := &app{
		config: ui.NewSignalFunc(nui.DefaultApp(), nil),
		name:   ui.NewSignal(""),
		saved:  ui.NewSignal(0),
	}
	mygo.App.SetLanguages(nui.SupportedLocales()...) // before any window
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Demo", Width: 640, Height: 400, Content: ui.View(a.view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `nui.App(config)` takes an `AppConfig`, a function returning one, or a signal holding one. It applies the theme to the window, MyGo's own widgets included, follows the system's appearance and the desktop's preferences (dark mode, text scale, contrast, reduced motion), and returns the `Theme` to pass to every component. Change the configuration by setting the signal; a change restyles everything in place, keeping focus, drafts and selections.
- Reduced motion is not "no animation". Under the system preference or `Tokens.Motion.Reduce`, components stop moving, scaling and sliding, but fades, color transitions, spinners and the Skeleton pulse go on. `DisableAnimations: true` in the configuration turns off all nui animation in both themes, and can change while the app runs. To turn motion off for one subtree, show it with `nui.Themed` and a theme whose tokens set `Motion.Disabled`. See "Motion levels" in `components/theme.md`.
- Layout uses MyGo elements and style attributes: `ui.Column()`, `ui.Row()`, `ui.Box()`, `.Style(s.Gap(…), s.Padding(…), s.Width(s.Fill), …)`. `nui.Container` centers content and caps its width; `nui.Main` is a flexible main area.

## 2. Views run once

A view and every component run once, when their elements are made. The elements then stay, with their focus, drafts, scroll position and animations, as long as their component does. What changes is bound to signals: when a signal changes, only the properties that read it change.

- A plain `if` or `for` in a view decides once. Use `ui.Show`, `ui.For` and `ui.DynamicOn` for structure that changes (section 5).
- A function given to a property, a style or a component's options is followed: it runs again when a signal it reads changes.
- Handlers (`OnClick`, `OnChange`, …) run once per user action. Content functions (a Modal's content, a Card's body, a row) run once each time that content is mounted.

## 3. State in signals

| Keep in the app model, outliving the view | Make inside a component, for that instance |
| --- | --- |
| Values the user edits, open flags, selections: `*ui.Signal[T]`, `*ui.Set[K]` | Signals only that instance uses, such as a hover flag or a draft |
| The configuration: `*ui.Signal[nui.AppConfig]` | Memos derived from signals: `ui.NewMemo(func() T { … })` |
| Library state types where a component takes one (`FormState`, …) | — |

- Use `ui.NewSignal` for comparable values and `ui.NewSignalFunc(v, nil)` for values `==` cannot compare, such as structs holding slices or maps.
- Keep each window's editing and interaction state separate, and give every component instance its own signals or state.
- Never keep an `ui.Element` in the model. To move focus or read geometry later, keep the element of a component that is still mounted, filled with `Element.Ref`.

## 4. Reading and writing state

| Read here: followed | Read here: once, with `Peek` |
| --- | --- |
| Functions given to properties (`ui.Text(func() string { … })`), options functions, `s.Dynamic`, `theme.Style`, memos, `ui.Watch`, the conditions and keys of `Show`, `For` and `DynamicOn` | Handlers, and goroutines they start |

- A signal read directly in a view's body is read once and never again; MyGo's development builds and `ui.Tester` report it.
- Write signals only from handlers, from `ui.Watch`'s apply step, and from `c.Post` callbacks, never from a binding, a memo or a view's body.
- Writing a signal a component is bound to changes what it shows and calls none of its callbacks: `OnChange`-style callbacks report the user's changes only.

```go
count := ui.NewSignal(0)
ui.Textf("Clicked %d times", count)
nui.Button(theme, "Add", nui.ButtonOptions{}).OnClick(func() {
	count.Set(count.Peek() + 1)
})
```

## 5. Changing structure and lists

```go
type task struct {
	ID    string
	Title string
}

tasks := ui.NewSignalFunc([]task{{ID: "a", Title: "Write"}, {ID: "b", Title: "Review"}}, nil)
loading := ui.NewSignal(false)

ui.Show(loading, func() { ui.Text("Loading…") })
ui.For(tasks, func(t task) string { return t.ID }, func(t task) {
	nui.Button(theme, t.Title, nui.ButtonOptions{Variant: nui.Ghost})
})
```

- Key `ui.For` and every item list by a unique business ID, never an index, a filtered position or an editable label. An item whose key stays keeps its elements and their state.
- `ui.DynamicOn(key, fn)` makes `fn`'s elements anew only when the comparable `key` changes. Never wrap a component in `ui.Dynamic` just to follow its options; give it an options function.
- Components with item lists (Tabs, Accordion, Breadcrumb, Stepper, Timeline, menus, option lists, Table rows, Tree nodes) need non-empty, unique item IDs or values, or they panic. Removing an item does not clean up the app's selection or open lists; the app decides when to do that.

## 6. Options and labels

Components take their options as a value, which configures them once, or as a function, which they follow:

```go
busy := ui.NewSignal(false)
nui.Button(theme, "Cancel", nui.ButtonOptions{Variant: nui.Outline})
nui.Button(theme, "Upload", func() nui.ButtonOptions {
	return nui.ButtonOptions{Loading: busy.Get(), Leading: lucide.Upload()}
})
```

- The function runs once for each change of what it reads. A change of colour, size or a flag restyles the component in place; one that adds or removes a part, such as an icon, makes only that part. Options changes never call callbacks, and a handler always calls the latest callback.
- Labels take a string, or a function, signal or memo returning one: `nui.Button(theme, status, …)` with `status` a `*ui.Signal[string]`.

## 7. Unset versus explicit values

```go
nui.Icon(theme, lucide.Check(), nui.IconOptions{
	Size:  nui.Set[float32](24),        // explicitly 24; omitting it keeps the default (20)
	Color: nui.Set(s.RGB(220, 38, 38)), // omitting it keeps the text's colour
})
```

`Optional[T]{}` (or omitting the field) means "use the component's default"; `nui.Set(false)` and `nui.Set(0)` are explicit. Plain `bool`, number and enum fields are assigned directly, but a Go zero value is not always the effective default. The **API** and **Documentation excerpts** sections of each reference show the field types and defaults.

## 8. Background work

Run slow I/O and computation off the UI thread. Capture the window's Context while the component is made, start the work from a handler or a `ui.Watch`, and publish the result with `c.Post`, which runs on the UI thread. Cancel work that is no longer wanted, and drop stale results:

```go
c := ui.Current()
query := ui.NewSignal("")
results := ui.NewSignalFunc([]string(nil), nil)
var cancel context.CancelFunc
ui.OnCleanup(func() { // the component unmounts
	if cancel != nil {
		cancel()
	}
})
ui.Watch(query.Get, func(q, _ string) {
	if cancel != nil {
		cancel()
	}
	ctx, stop := context.WithCancel(context.Background())
	cancel = stop
	go func() {
		found := []string{q + " (1)", q + " (2)"} // your I/O, with ctx
		c.Post(func() {
			if ctx.Err() == nil && query.Peek() == q { // drop stale results
				results.Set(found)
			}
		})
	}()
})
```

- `ui.NewAsync(source, fetch)` does this bookkeeping for one value that depends on signals: it fetches again when the source changes and cancels the previous request.
- Form exposes `BeginAsync`/`CompleteAsync` (see [Form](components/form.md)). Choice results belong to the application; [CommandPalette](components/command-palette.md) accepts a CommandResults signal and uses the shared worker for local matching. Remote fetching, cancellation and request-generation checks stay in the application.
- Never use an element from a goroutine; post a function that changes signals instead.

## 9. Overlays and notifications

- Modal, Slideover, Drawer, Popover, DropdownMenu, ContextMenu and CommandPalette are controlled: they take an open signal or state that the app owns, and the app opens and closes them by setting it. Make the overlay once, not inside `ui.Show`, so that it can play its exit transition and restore focus.
- Their content functions run once each time the overlay opens. Use bindings, `ui.Show` and `ui.For` inside for what changes while it is open.
- Closing plays an exit transition. Popups, menus and Tooltip scale and fade out over 100 ms, Modal fades over 200 ms, Slideover and Drawer slide out, and Toasts leave over 200 ms. Under reduced motion they only fade, and at the Off level they go at once. The leaving copy takes no input and is hidden from assistive technology at once, the window behind takes input again, and focus returns as the overlay closes.
- Toasts: put one `nui.ToastViewport` in each window's view, then show toasts from handlers. See `components/toast.md`.
- Each overlay's reference gives its exact signature and options.

## 10. Theming and styling

The theme applies in this order, later winning: nui's look → the configuration's tokens (`Light`, `Dark`) → `theme.WithComponent(…)` defaults → instance options (`Color`, `Size`, `Variant`) → the theme's `Slots` → the instance's `Slots`.

```go
// Instance: parts of one component.
nui.Button(theme, "Delete", nui.ButtonOptions{
	Color:   nui.Error,
	Variant: nui.Soft,
	Decoration: nui.Decoration{Slots: nui.Slots{
		nui.Label: s.FontWeight(600),
		nui.Root:  s.Of(s.Radius(0), s.Hover(s.Opacity(.9))),
	}},
})

// Every Button shown with this theme.
compact := theme.WithComponent(nui.ComponentButton, nui.ComponentTheme{Size: nui.SM, Variant: nui.Outline})
nui.Button(compact, "Small outline", nui.ButtonOptions{})

// A subtree in another theme, MyGo widgets and overlays included.
dark := theme.Derive(func(nui.Tokens) nui.Tokens { return nui.Dark() })
nui.Themed(dark, func() {
	nui.Button(dark, "On dark", nui.ButtonOptions{})
})

// App elements styled from the tokens follow the theme.
ui.Text("Last saved just now").Style(theme.Style(func(t nui.Tokens) s.Attr { return s.TextColor(t.Muted) }))
```

- Palettes: start from `nui.DefaultPalettes()`, set `palettes.Primary = nui.BluePalette()` (or `nui.PaletteByName("blue")`), and set both `config.Light = nui.NewTokens(false, palettes)` and `config.Dark = nui.NewTokens(true, palettes)` in the configuration signal. `tokens.WithBlackPrimary()` gives a black and white primary colour.
- A slot style that is a constant wins over nui's look in every state. One that changes, through a function, `s.When`, `s.Dynamic` or `theme.Style`, applies at rest only, because MyGo applies only constants inside a state: give a state its value in the slot (`s.Hover(…)`) when it must win there. Slots never remove a part's role, name, focus or keyboard handling.
- Each component supports only certain parts (`Slot` constants such as `nui.Root`, `nui.Label`, `nui.Panel`, `nui.Item`); others have no effect. The component reference's documentation excerpts list its parts.
- Use the tokens' colours (`Primary`, `Muted`, `Elevated`, `Border`, …) through `theme.Style` rather than fixed colours, so light, dark and high-contrast modes keep working. Sizes are DIP.

## 11. Language

- Call `mygo.App.SetLanguages(nui.SupportedLocales()...)` before creating windows, unless the app registers its own catalog; then keep declaring the app's own languages.
- Switch languages from a handler: `mygo.App.SetLocale("zh-Hans")`, `"en"`, or `""` to follow the system. Built-in messages are translated again in place, keeping focus, drafts and selections.
- Components translate only their built-in messages. The app translates the text it passes in. A label the app's catalog said (the functions `mygo generate` writes) is translated again in place when passed as the label itself.

## 12. Tests

```go
package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestSaveTurnsBusy(t *testing.T) {
	saving := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		nui.Button(nui.App(nui.DefaultApp()), "Save", func() nui.ButtonOptions {
			return nui.ButtonOptions{Loading: saving.Get()}
		})
	}, 240, 80)
	defer tt.Close()
	made := tt.Stats().Made
	saving.Set(true)
	tt.Frame()
	if a, _ := tt.AccessNamed("Save"); !a.Busy || !a.Disabled {
		t.Errorf("a saving button: %+v", a)
	}
	if n := tt.Stats().Made - made; n != 1 {
		t.Errorf("loading made %d elements, want only its icon", n)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("reads never followed: %v", u)
	}
}
```

- Set signals from the test, then `tt.Frame()` (or `tt.Advance(d)` to run animations).
- `tt.Stats()` counts elements made, bindings run and restyles; `tt.Untracked()`, `tt.OwnedWrites()` and `tt.StaticEffects()` report lifecycle mistakes.
