<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# FieldGroup

Join related inputs and buttons into a single connected group.

- Category: Inputs and selection
- Functions: `FieldGroup`
- Types: `FieldGroupOptions`
- Theme key: `nui.ComponentFieldGroup` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pass `FieldGroupItem` entries with unique `ID`s and `Build` callbacks. The group coordinates size, disabled state, and outer corners while preserving keyboard tab order.

## Things to know

- Every item requires a unique, non-empty `ID` and a `Build` callback.
- Group size sets the default, while explicit child sizes remain independent.
- Focus rings along shared edges may be clipped by later-painted neighbors.
- Each builder runs once per mounted ID. Reorder items with a new slice; use bindings within a builder, or a new ID when replacing it.

## API

```go
// FieldGroup joins keyed controls without remounting them as layout changes.
func FieldGroup[I ui.ListValue[FieldGroupItem], P FieldGroupProps](t Theme, props P, items I) ui.Element
```

### FieldGroupOptions

```go
type FieldGroupOptions struct {
	Size               Size
	Disabled, Vertical bool
	Decoration
}
```

### Related types

```go
// FieldGroupItem's builder runs once per mounted ID, even as items reorder.
// Change the ID to replace a builder. Use bindings inside it for live content.
type FieldGroupItem struct {
	ID    string
	Build func(Theme) ui.Element
}
```

```go
type FieldGroupProps interface {
	FieldGroupOptions | func() FieldGroupOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Size comes from the instance, then the enclosing FormField or FieldGroup, then the component default (set with `WithComponent(ComponentInput, ...)`). A control under a disabled field or ancestor cannot re-enable itself.

#### FormField and FieldGroup

##### FieldGroup: join several controls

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

#### Popover and ScrollArea › Popover: show content next to a control (excerpt)

The anchor must remain mounted for the Popover's lifetime. Open is a non-nil signal, and content runs once per opening. Popover returns no panel element; style its Panel slot and build the content with the app's captured theme. When called from inside a FormField or FieldGroup, capture the outer theme for independent popup controls.

### Themes and basic components

#### Components and parts › Displaying information (excerpt)

`nui.Badge(theme, label, props)` takes the label as a string, or a function, signal or memo giving one, and `BadgeOptions` or a function returning them; the badge follows both in place. An icon-only Badge gets equal padding on all sides. Inside a FieldGroup or FormField, a Badge inherits the size and joins the group's corners.

#### Components and parts › Toggle and ToggleGroup (excerpt)

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

### Migrating to the run-once API

#### Content callbacks (excerpt)

FormField, FieldGroup and ScrollArea build their children once. FieldGroup items use stable IDs and `Build func(Theme) ui.Element`; publish a new item slice to reorder them. ScrollArea takes a native state made with `ui.NewScrollState()`: read `X()`/`Y()` in bindings and call `ScrollTo` from handlers, instead of assigning raw state fields. Its state binding is fixed at mount.

FormField and Form content and FieldGroup items take a `Theme` argument: the app's theme with the size and position those components give the controls inside them. Show the controls with that theme.

#### Components › Popover (excerpt)

Use `Popover(theme, anchor, openSignal, optionsOrGetter, func() { ... })`. There is no Context argument or returned transient panel. Style Panel through Slots; capture the outer app theme for controls independent of a FormField/FieldGroup. Content is made once per opening and may unmount at close; retain durable data in signals.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value, Result *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	items := []nui.FieldGroupItem{
		{ID: "input", Build: func(inner nui.Theme) ui.Element {
			return nui.Input(inner, app.Value, nui.InputOptions{Label: "Search text", Placeholder: "Search"}).Style(s.Grow(1), s.MinWidth(0))
		}},
		{ID: "button", Build: func(inner nui.Theme) ui.Element {
			return nui.Button(inner, "Search", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Result.Set("Submitted: " + app.Value.Peek()) })
		}},
	}
	nui.FieldGroup(theme, nui.FieldGroupOptions{}, func() []nui.FieldGroupItem {
		return items
	}).Style(s.Width(s.Fill))
	ui.Text(app.Result)
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("")
	app.Result = ui.NewSignal("")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "FieldGroup · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
