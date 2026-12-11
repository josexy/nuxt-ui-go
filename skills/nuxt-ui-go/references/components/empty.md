<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Empty

Explain an empty state and guide the user to the next action.

- Category: Themes and basic components
- Functions: `Empty`
- Types: `EmptyOptions`
- Theme key: `nui.ComponentEmpty` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Use `Title` and `Description` to explain the empty state, add an `Icon` or `Avatar`, and provide buttons via `Actions` and `Footer`. For deeper customization, `Header`, `Leading`, and `Body` replace their respective regions. Each callback runs once as its region is made.

## Things to know

- Leading priority: `Avatar.Image` > `Avatar.Icon` > `Loading` spinner > `Empty.Icon` / text avatar.
- Set the icon and spinner color with `s.TextColor` in the `Leading` slot. `Loading` does not disable action buttons automatically.
- Default padding adapts to window width (16 / 24 / 32 DIP), and swapping headers preserves action controls.

## API

```go
// Empty shows an empty state: an avatar or icon, a title and description,
// actions and a footer. Its padding follows the window's width. Its header,
// body and footer come and go apart, each keeping the others' focus.
func Empty[P EmptyProps](t Theme, props P) ui.Element
```

### EmptyOptions

```go
type EmptyOptions struct {
	Title, Description string
	Icon               *ui.SVG
	Avatar             *AvatarOptions
	Size               Size
	Variant            Variant
	Loading            bool
	LoadingIcon        *ui.SVG
	// Header replaces the whole default header, Leading only its avatar or
	// icon, and Body the actions. Each of these, Actions and Footer runs
	// once, each time its part is made: as it appears.
	Header, Leading func()
	Body            func()
	Actions, Footer func()
	Decoration
}
```

### Related types

```go
// EmptyProps is what Empty takes for its options: options set once, or a
// function giving them.
type EmptyProps interface {
	EmptyOptions | func() EmptyOptions
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Displaying information (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Empty | An empty state with an avatar or icon, title, description, builders, and Loading. `None` gives the "naked" look | Root, Header, Leading, Label, Description, Body, Actions, Footer |

`nui.Empty(theme, props)` takes `EmptyOptions` or a function returning them. Empty's Header replaces the whole default header, Leading only the icon area, and Body the default Actions. Each of these, Actions and Footer runs once each time its part is made; the header, the body and the footer come and go separately, each keeping the others' focus. The leading avatar shows `Avatar.Image`, then `Avatar.Icon`, then the Loading spinner, then `Icon`, then the avatar's text; `s.TextColor` in the `Leading` slot colors the icon and the spinner. Loading changes only the leading icon; it does not disable Actions. The padding is 16, 24 or 32 DIP as the window widens. The default title is a level-2 heading.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › InputNumber (excerpt)

Value or getter options follow changes in place, preserving draft, caret and focus across theme, size and orientation edits. Different application values silently replace the draft; the same value is not a reset operation. Blur retains drafts and unmount drops them. Empty optional drafts clear the value; an empty float64 draft is incomplete and keeps the previous number.

#### Listbox, SelectMenu, and async search › Listbox: a selectable list shown inline (excerpt)

Empty and loading messages, here and in the other choice controls, are polite status regions: not read when they first appear, but read once when their text changes.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Empty | `Empty(theme, props)`. `Header`, `Leading`, `Body`, `Actions` and `Footer` run once each time their part is made. The icon and spinner color is `s.TextColor` in the `Leading` slot, in place of `UI[Leading].Foreground` |

### Overlays, menus, and navigation

#### Tabs, Collapsible, and Accordion › Appearance (excerpt)

Accordion and Collapsible triggers have no hover background. TrailingIcon defaults to ChevronDown, and an AccordionItem's own icon takes precedence. Empty content creates no body. Nuxt UI's Collapsible takes an app-supplied trigger; Go's Label, Icon, and default header are native extensions.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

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

type model struct {
	Created *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Empty(theme, nui.EmptyOptions{Title: "No projects yet", Description: "Create a project to get started.", Icon: lucide.Folder(), Actions: func() {
		nui.Button(theme, "Create project", nui.ButtonOptions{}).OnClick(func() { app.Created.Set(app.Created.Peek() + 1) })
	}, Footer: func() {
		ui.Textf("Created: %d", app.Created)
	}})
}

func main() {
	app := &model{}
	app.Created = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Empty · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
