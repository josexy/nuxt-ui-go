<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Card

Group a heading, description, and body content in a card.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Card`
- Types: `CardOptions`
- Theme key: `nui.ComponentCard` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Set `Title` and `Description` for the header, and build the body inside the content callback. Use `Header` and `Footer` callbacks for custom top or bottom sections.

## Things to know

Default padding adapts to window width: at 640 DIP and wider, horizontal and body vertical padding grow from 16 DIP to 24 DIP while header/footer vertical padding stays 16 DIP. Toggling the header preserves body input state.

## API

```go
func Card(c *ui.Context, t Theme, opts CardOptions, body func()) ui.Element
```

### CardOptions

```go
type CardOptions struct {
	Variant            Variant
	Title, Description string
	Header, Footer     func()
	Decoration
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

A nil Card body creates no body region, and separators appear only between regions that exist. Header, body, and footer keep separate identities, so removing the header keeps focus and selection in a body editor.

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

type example struct{ Draft string }

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Card(c.Key("card"), t, nui.CardOptions{Title: "Project overview", Description: "A native Go component"}, func() {
		ui.Text(c, "A focused space for related content.")
		nui.Input(c.Key("draft"), t, &s.Draft, nui.InputOptions{Label: "Card draft"}).FillWidth()
	})
	ui.Text(c, "Draft: "+s.Draft)
}

func main() {
	s := &example{}

	s.Draft = "Persistent draft"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Card · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
