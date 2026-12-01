<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# FieldGroup

Join related inputs and buttons into a single connected group.

- Category: Inputs and selection
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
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

## API

```go
func FieldGroup(c *ui.Context, t Theme, opts FieldGroupOptions, items []FieldGroupItem) ui.Element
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
type FieldGroupItem struct {
	ID    string
	Build func(*ui.Context, Theme) ui.Element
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

### Themes and basic components

#### Components and parts › Displaying information (excerpt)

An icon-only Badge gets equal padding on all sides. Inside a FieldGroup or FormField, a Badge inherits the size and joins the group's corners.

#### Components and parts › Toggle and ToggleGroup (excerpt)

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Value  string
	Result string
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	items := []nui.FieldGroupItem{{ID: "input", Build: func(c *ui.Context, inner nui.Theme) ui.Element {
		return nui.Input(c, inner, &s.Value, nui.InputOptions{Label: "Search text", Placeholder: "Search"}).Grow(1).MinWidth(0)
	}}, {ID: "button", Build: func(c *ui.Context, inner nui.Theme) ui.Element {
		return nui.Button(c, inner, "Search", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Result = "Submitted: " + s.Value })
	}}}

	nui.FieldGroup(c.Key("group"), t, nui.FieldGroupOptions{}, items).FillWidth()
	ui.Text(c, s.Result)
}

func main() {
	s := &example{}

	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "FieldGroup · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
