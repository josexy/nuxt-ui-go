<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Card

Group a heading, description, and body content in a card.

- Category: Themes and basic components
- Functions: `Card`
- Types: `CardOptions`
- Theme key: `nui.ComponentCard` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Set `Title` and `Description` for the header, and build the body inside the content callback, which runs once as the card is made. Use `Header` and `Footer` callbacks, run once as their section is made, for custom top or bottom sections.

## Things to know

Default padding adapts to window width: at 640 DIP and wider, horizontal and body vertical padding grow from 16 DIP to 24 DIP while header/footer vertical padding stays 16 DIP. Toggling the header preserves body input state.

## API

```go
// Card groups content in a surface: a header of a title and description,
// or the Header given, a body made once as the card is, and a footer. Lines
// divide the parts it shows, as Nuxt's divide-y, except on a solid card.
// The header and the footer come and go with the options, keeping the body.
func Card[P CardProps](t Theme, props P, body func()) ui.Element
```

### CardOptions

```go
type CardOptions struct {
	Variant            Variant
	Title, Description string
	// Header replaces the title and description, and Footer adds a row
	// below the body. They run once, each time their part is made.
	Header, Footer func()
	Decoration
}
```

### Related types

```go
// CardProps is what Card takes for its options: options set once, or a
// function giving them.
type CardProps interface {
	CardOptions | func() CardOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Displaying information (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Card | Defaults to Outline. Title, description, Header, body, and Footer | Root, Header, Body, Footer, Label, Description |

`nui.Card(theme, props, body)` takes `CardOptions` or a function returning them. The body runs once, as the card is made; a nil body creates no body region. The header shows while `Title`, `Description` or `Header` is set and the footer while `Footer` is, and `Header` and `Footer` run once each time their part is made. The body is never made anew, so removing the header keeps focus and selection in a body editor. One-device-pixel dividers appear only between regions that show, and not on a Solid card. The horizontal padding, and the body's vertical padding, are 16 DIP, or 24 DIP from a 640 DIP window.

### Migrating to the run-once API

#### Content callbacks (excerpt)

Content callbacks run once each time their region is mounted. Card, Container and ScrollArea use `func()`; Modal, Slideover, Form and FormField use `func(Theme)`. Consult the component signature for other builders. Use `ui.Show`, `ui.For` and bindings inside them for what changes, and `ui.OnCleanup` for work to cancel when the content goes. Use the supplied Theme for scoped controls, or capture the app Theme for a callback without an argument.

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Card | `Card(theme, props, body)`. `body` runs once, as the card is made; `Header` and `Footer` once each time their part is made. `UI` and `Style` give way to `Slots` |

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
	Draft *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	nui.Card(theme, nui.CardOptions{Title: "Project overview", Description: "A native Go component"}, func() {
		ui.Text("A focused space for related content.")
		nui.Input(theme, app.Draft, nui.InputOptions{Label: "Card draft"}).Style(s.Width(s.Fill))
	})
	ui.Textf("Draft: %s", app.Draft)
}

func main() {
	app := &model{}
	app.Draft = ui.NewSignal("Persistent draft")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Card · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
