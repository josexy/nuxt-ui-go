<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Main

Hold the main page content and fill the remaining space.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Main`
- Theme key: `nui.ComponentMain` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Build your primary page content in the `Main` callback alongside `HeaderLayout`, `Sidebar`, and `FooterLayout`. Because the callback runs on every UI rebuild, keep application state outside the view function.

## Things to know

- `Main` handles layout only and does not scroll; wrap overflowing content in `ScrollArea` or `Scroll`.
- `Main` sets the window's main landmark (`ui.RoleMain`), so a window should have only one. Call `.Role(ui.RoleGroup)` on the returned element for nested instances.

## API

```go
func Main(c *ui.Context, t Theme, children func()) ui.Element
```

Types documented in other references: `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Main | A flexible main content area and the window's main landmark. Wrap it in `ui.Scroll` to scroll | Root |

A window has one main landmark. For a nested or preview `Main`, replace the role on the returned element: `nui.Main(c, t, body).Role(ui.RoleGroup)`.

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

type example struct{}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Main(c.Key("main"), t, func() {
		nui.Card(c.Key("content"), t, nui.CardOptions{Title: "Workspace"}, func() { ui.Text(c, "Main application content") })
	})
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Main · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
