<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Header (`nui.HeaderLayout`)

Display a title, description, leading icon, and primary actions at the top of a page.

- Category: Advanced interaction and layout
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `HeaderLayout`
- Types: `HeaderOptions`
- Theme key: `nui.ComponentHeader` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`HeaderLayout` arranges `Title`, native `Description`, `Leading`, and `Actions`. Each region keeps a stable identity, so toggling leading content does not reset editors inside `Actions`.

## Things to know

- `HeaderLayout` sets the window banner landmark (`ui.RoleBanner`), so a window should have at most one; call `.Role(ui.RoleGroup)` on nested instances.
- Title defaults to empty without automatic home links, sticky positioning, or a built-in mobile menu—compose `Sidebar` when you need a responsive menu.

## API

```go
// HeaderLayout is the Header component; Header remains the public slot constant.
func HeaderLayout(c *ui.Context, t Theme, o HeaderOptions) ui.Element
```

### HeaderOptions

```go
type HeaderOptions struct {
	Title, Description string
	Leading, Actions   func(*ui.Context, Theme)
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
| HeaderLayout | HeaderOptions | Root, Leading, Body (title text), Label, Description, Actions |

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
	Draft, Page string
	Sidebar     nui.SidebarState
	Collapsed   bool
	MenuTrigger ui.Handle
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	direction := ui.LeftToRight

	var styles nui.Styles

	ui.Column(c.Key("layout")).Direction(direction).MinWidth(0).Children(func() {
		options := nui.HeaderOptions{Title: "Native workspace", Description: "Native application header", Decoration: nui.Decoration{UI: styles}, Actions: func(c *ui.Context, t nui.Theme) {
			nui.Input(c.Key("draft"), t, &s.Draft, nui.InputOptions{Label: "Header draft", Placeholder: "Keep an action draft"}).Width(150)
			nui.Button(c.Key("menu"), t, "", nui.ButtonOptions{Leading: lucide.Menu(), AccessibleLabel: "Open composed header menu", Variant: nui.Ghost, Color: nui.Neutral, Square: true}).Bind(&s.MenuTrigger).OnClick(func() { s.Sidebar.Open = true })
		}}
		nui.HeaderLayout(c.Key("header"), t, options)
		ui.Row(c.Key("content")).Height(190).MinWidth(0).Children(func() {
			nui.Sidebar(c.Key("menu-sidebar"), t, &s.Collapsed, nui.SidebarOptions{Title: "Header navigation", Description: "Composed with Sidebar", State: &s.Sidebar, Toggle: nui.Set(false), Breakpoint: nui.Set(float32(2000)), NavigationKey: s.Page, ReturnFocus: &s.MenuTrigger}, func(c *ui.Context, t nui.Theme, compact bool) {
				for _, target := range []string{"overview", "settings"} {
					nui.Button(c.Key(target), t, "Header menu "+target, nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { s.Page = target })
				}
			})
			ui.Text(c, "Header page: "+s.Page).Padding(16)
		})
	})
	ui.Text(c, "Header draft: "+s.Draft)
}

func main() {
	s := &example{}

	s.Page = "overview"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Header · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
