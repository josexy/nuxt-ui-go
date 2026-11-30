<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Footer (`nui.FooterLayout`)

Show explanatory copy and secondary actions at the bottom of a page.

- Category: Advanced interaction and layout
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `FooterLayout`
- Types: `FooterOptions`
- Theme key: `nui.ComponentFooter` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`FooterLayout` renders copy via `Text` and controls via `Actions` (6 DIP default gap, wrapping when space is tight). Customize `Root`, `Label`, and `Actions` through `UI`.

## Things to know

- Exposes `Text` and `Actions` regions (no default top border, 20×12 DIP padding); compose native layouts for multi-zone footers.
- Sets the window content-info landmark (`ui.RoleContentInfo`), so a window should have at most one; call `.Role(ui.RoleGroup)` on nested instances.

## API

```go
func FooterLayout(c *ui.Context, t Theme, o FooterOptions) ui.Element
```

### FooterOptions

```go
type FooterOptions struct {
	Text    string
	Actions func(*ui.Context, Theme)
	Decoration
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Splitter, HeaderLayout, FooterLayout, and FooterColumns

##### HeaderLayout and FooterLayout

HeaderLayout is an app header with Title, Description, Leading, and Actions. A non-empty title is a level-1 heading.

FooterLayout shows Text and builds Actions, which wrap within the available width.

HeaderLayout is the window's banner landmark and FooterLayout its content-information landmark, so a window should have at most one of each. For a header or footer inside the page, such as in a card, replace the role on the returned element: `nui.HeaderLayout(c, t, o).Role(ui.RoleGroup)`. Neither changes the system title bar. Because Header and Footer are part names, the functions are called HeaderLayout and FooterLayout.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| FooterLayout | FooterOptions | Root, Label, Actions |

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
	Actions int
	Last    string
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	direction := ui.LeftToRight

	var styles nui.Styles

	ui.Column(c.Key("layout")).Direction(direction).MinWidth(0).Children(func() {
		nui.FooterLayout(c.Key("footer"), t, nui.FooterOptions{Text: "A native workspace built with NuxtUI Go, with room for a longer status message.", Decoration: nui.Decoration{UI: styles}, Actions: func(c *ui.Context, t nui.Theme) {
			nui.Button(c.Key("review"), t, "Review", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Actions++; s.Last = "Review selected" })
			nui.Button(c.Key("help"), t, "Help", nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { s.Actions++; s.Last = "Help selected" })
		}})
	})
	ui.Textf(c, "Actions: %d · %s", s.Actions, s.Last)
}

func main() {
	s := &example{}

	s.Last = "No action"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Footer · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
