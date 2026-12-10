<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Main

Hold the main page content and fill the remaining space.

- Category: Themes and basic components
- Functions: `Main`
- Theme key: `nui.ComponentMain` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Build your primary page content in the `Main` callback alongside `HeaderLayout`, `Sidebar`, and `FooterLayout`. The callback runs once, as `Main` is made; keep app state in signals in the app model.

## Things to know

- `Main` handles layout only and does not scroll; wrap overflowing content in `ScrollArea` or `Scroll`.
- `Main` sets the window's main landmark (`ui.RoleMain`), so a window should have only one. Call `.Role(ui.RoleGroup)` on the returned element, as it is made, for nested instances.

## API

```go
// Main is the window's main landmark, as Nuxt UI's <main>, holding
// children made once. A nested or preview Main opts out by replacing the
// role on the returned element as it is made: .Role(ui.RoleGroup).
func Main(t Theme, children func()) ui.Element
```

Types documented in other references: `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Main | A flexible main content area and the window's main landmark. It takes no options; wrap it in `ui.Scroll` to scroll | Root, through the theme |

A window has one main landmark. For a nested or preview `Main`, replace the role on the returned element as it is made: `nui.Main(theme, body).Role(ui.RoleGroup)`.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Main | `Main(theme, children)`. To opt a nested Main out of the landmark, call `.Role(ui.RoleGroup)` as it is made |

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
}

func (app *model) view(theme nui.Theme) {
	nui.Main(theme, func() {
		nui.Card(theme, nui.CardOptions{Title: "Workspace"}, func() { ui.Text("Main application content") })
	})
}

func main() {
	app := &model{}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Main · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
