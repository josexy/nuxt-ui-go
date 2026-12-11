<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# FooterColumns

Organize footer navigation links into responsive columns.

- Category: Advanced interaction and layout
- Functions: `FooterColumns`
- Types: `FooterColumnsOptions`, `FooterColumn`
- Theme key: `nui.ComponentFooterColumns` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

FooterColumns accepts immutable column snapshots or a getter and retains identity by column ID and per-column link ID. Titles are level-three headings and links use native link semantics. OnSelect can prevent OnNavigate.

## Things to know

- MinColumnWidth defaults to 160 DIP. Whole columns wrap when space is short and remain within the container.
- Links use NavigationItem ID, Label, Icon, Active, Disabled, OnSelect and Slots; other navigation-tree fields are unused here. Slots are root, body, label, list, item, itemLeading and itemLabel.

## API

```go
// FooterColumns lays out reactive link columns, preserving links by column/item ID.
func FooterColumns[I ui.ListValue[FooterColumn], P FooterColumnsProps](t Theme, columns I, props P) ui.Element
```

### FooterColumnsOptions

```go
type FooterColumnsOptions struct {
	MinColumnWidth float32
	OnNavigate     func(string)
	Decoration
}
```

### FooterColumn

```go
type FooterColumn struct {
	ID, Title string
	Items     []NavigationItem
}
```

### Related types

```go
type FooterColumnsProps interface {
	FooterColumnsOptions | func() FooterColumnsOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `NavigationItem` → [navigation-menu.md](navigation-menu.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Splitter, HeaderLayout, FooterLayout, and FooterColumns

##### FooterColumns

FooterColumns accepts immutable column snapshots, a signal or getter plus Options or a getter. Columns have stable, non-empty IDs, and link IDs must be unique within each column. A non-empty Title is a level-3 heading. Links use NavigationItem's ID, Label, Icon, Active, Disabled, OnSelect, and Decoration; other NavigationItem fields are ignored.

Activating a link calls its OnSelect, which can PreventDefault the root OnNavigate. Your app controls Active. Links activate with the pointer and Enter, not Space. MinColumnWidth (160 DIP) sets the column width that drives wrapping. There are no URLs or route matching.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| FooterColumns | `[]FooterColumn` | Root, Body (a column), Label (its title), List, Item (a link), ItemLeadingSlot, ItemLabelSlot |

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| HeaderLayout / FooterColumns | Empty Title / 160 DIP minimum column width, 32 DIP gap |

### Migrating to the run-once API

#### Tree hierarchy and application-owned loading › Navigation and header/footer layouts (excerpt)

HeaderLayout/FooterLayout builders now take `func(Theme)` and run once per mounted region. Use signals inside their bindings so title, styles and optional sibling regions preserve action editors. FooterColumns accepts snapshots/signals/getters and Options values/getters; columns and links retain their IDs. Replace UI/Style with Slots throughout. The header demo composes Slideover directly; Sidebar retains its separate layout example. See [advanced layouts](header.md).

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
	Active               *ui.Signal[string]
	Selects, Navigations *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Style(s.MinWidth(0)).Children(func() {
			nui.FooterColumns(theme, func() []nui.FooterColumn {
				cancel := false
				onSelect := func(e *nui.NavigationEvent) {
					app.Selects.Set(app.Selects.Peek() + 1)
					if cancel {
						e.PreventDefault()
					}
				}
				var itemSlots nui.Slots
				return []nui.FooterColumn{
					{ID: "product", Title: "Product", Items: []nui.NavigationItem{{ID: "components", Label: "Components", Icon: lucide.Layers(), Active: app.Active.Get() == "components", OnSelect: onSelect}, {ID: "examples", Label: "Examples", Active: app.Active.Get() == "examples", OnSelect: onSelect, Decoration: nui.Decoration{Slots: itemSlots}}}},
					{ID: "resources", Title: "Resources", Items: []nui.NavigationItem{{ID: "guide", Label: "Complete component documentation and usage guide", Active: app.Active.Get() == "guide", OnSelect: onSelect}, {ID: "unavailable", Label: "Unavailable", Disabled: true, OnSelect: onSelect}}},
				}
			}, func() nui.FooterColumnsOptions {
				var slots nui.Slots
				return nui.FooterColumnsOptions{MinColumnWidth: float32(160), Decoration: nui.Decoration{Slots: slots}, OnNavigate: func(id string) { app.Active.Set(id); app.Navigations.Set(app.Navigations.Peek() + 1) }}
			})
		})
	})
	ui.Textf("Active: %s · Selects: %d · Navigations: %d", app.Active, app.Selects, app.Navigations)
}

func main() {
	app := &model{}
	app.Active = ui.NewSignal("components")
	app.Selects, app.Navigations = ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "FooterColumns · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
