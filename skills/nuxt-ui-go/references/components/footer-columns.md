<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# FooterColumns

Organize footer navigation links into responsive columns.

- Category: Advanced interaction and layout
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `FooterColumns`
- Types: `FooterColumnsOptions`
- Theme key: `nui.ComponentFooterColumns` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Assign unique `ID`s to each column and link. Columns set `Title` and reuse `NavigationItem` for links. Per-item `OnSelect` runs before `OnNavigate` and can call `PreventDefault` to cancel.

## Things to know

- `MinColumnWidth` defaults to 160 DIP (non-positive uses the default); long link labels truncate on one line.
- Links use only `NavigationItem`'s `ID`, `Label`, `Icon`, `Active`, `Disabled`, `OnSelect`, `UI`, and `Style`; children, avatars, badges, tooltips, and popovers are ignored.
- Reports clicks by `ID` without built-in URL opening, routing, or external-link indicators.

## API

```go
func FooterColumns(c *ui.Context, t Theme, columns []FooterColumn, o FooterColumnsOptions) ui.Element
```

### FooterColumnsOptions

```go
type FooterColumnsOptions struct {
	MinColumnWidth float32
	OnNavigate     func(string)
	Decoration
}
```

### Related types

```go
type FooterColumn struct {
	ID, Title string
	Items     []NavigationItem
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `NavigationItem` → [navigation-menu.md](navigation-menu.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Splitter, HeaderLayout, FooterLayout, and FooterColumns

##### FooterColumns

FooterColumns takes columns with stable, non-empty IDs, and link IDs must be unique within each column. A non-empty Title is a level-3 heading. Links use NavigationItem's ID, Label, Icon, Active, Disabled, OnSelect, and Decoration; other NavigationItem fields are ignored.

Activating a link calls its OnSelect, which can PreventDefault the root OnNavigate. Your app controls Active. Links activate with the pointer and Enter, not Space. MinColumnWidth (160 DIP) sets the column width that drives wrapping. There are no URLs or route matching.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| FooterColumns | `[]FooterColumn` | Root, Body (a column), Label (its title), List, Item (a link), ItemLeadingSlot, ItemLabelSlot |

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| HeaderLayout / FooterColumns | Empty Title / 160 DIP minimum column width, 32 DIP gap |

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Active               string
	Selects, Navigations int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	direction := ui.LeftToRight

	var styles, itemStyles nui.Styles

	onSelect := func(e *nui.NavigationEvent) {
		s.Selects++
	}
	ui.Column(c.Key("direction")).Direction(direction).MinWidth(0).Children(func() {
		nui.FooterColumns(c.Key("footer"), t, []nui.FooterColumn{
			{ID: "product", Title: "Product", Items: []nui.NavigationItem{{ID: "components", Label: "Components", Icon: lucide.Layers(), Active: s.Active == "components", OnSelect: onSelect}, {ID: "examples", Label: "Examples", Active: s.Active == "examples", OnSelect: onSelect, Decoration: nui.Decoration{UI: itemStyles}}}},
			{ID: "resources", Title: "Resources", Items: []nui.NavigationItem{{ID: "guide", Label: "Complete component documentation and usage guide", Active: s.Active == "guide", OnSelect: onSelect}, {ID: "unavailable", Label: "Unavailable", Disabled: true, OnSelect: onSelect}}},
		}, nui.FooterColumnsOptions{MinColumnWidth: float32(160), Decoration: nui.Decoration{UI: styles}, OnNavigate: func(id string) { s.Active = id; s.Navigations++ }})
	})
	ui.Textf(c, "Active: %s · Selects: %d · Navigations: %d", s.Active, s.Selects, s.Navigations)
}

func main() {
	s := &example{}

	s.Active = "components"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "FooterColumns · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
