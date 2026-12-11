<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Header (`nui.HeaderLayout`)

Display a title, description, leading icon, and primary actions at the top of a page.

- Category: Advanced interaction and layout
- Functions: `HeaderLayout`
- Types: `HeaderOptions`
- Theme key: `nui.ComponentHeader` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

HeaderLayout accepts Options or a getter and provides a banner landmark, title, description and Leading/Actions builders. A builder runs once when its region mounts; read changing data in bindings.

## Things to know

- HeaderLayout owns no navigation opening state. This example composes Slideover with an open signal; Sidebar layout has its own example.
- The default landmark is banner; override the returned element role for a nested header. Slots are root, leading, body, label, description and actions.

## API

```go
// HeaderLayout is the page banner. Override its role for a nested section.
// Builders run once while present; keep their changing values in bindings.
func HeaderLayout[P HeaderProps](t Theme, props P) ui.Element
```

### HeaderOptions

```go
type HeaderOptions struct {
	Title, Description string
	Leading, Actions   func(Theme)
	Decoration
}
```

### Related types

```go
type HeaderProps interface {
	HeaderOptions | func() HeaderOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### Splitter, HeaderLayout, FooterLayout, and FooterColumns

##### HeaderLayout and FooterLayout

HeaderLayout accepts Options or a getter with Title, Description, Leading and Actions. Builders take `func(Theme)` and run once while their region is mounted; use bindings inside for changing content. Adding a leading region or changing title/styles preserves the Actions controls and drafts. A non-empty title is a level-1 heading. It has no home link, sticky positioning, breakpoint menu, or routing; compose a menu button in Actions with Slideover or Sidebar.

FooterLayout accepts Options or a getter, shows reactive Text and builds Actions once while present. Actions wrap within the available width; text/style changes preserve their controls.

HeaderLayout is the window's banner landmark and FooterLayout its content-information landmark, so a window should have at most one of each. For a header or footer inside the page, such as in a card, replace the role on the returned element: `nui.HeaderLayout(t, o).Role(ui.RoleGroup)`. Neither changes the system title bar. Because Header and Footer are part names, the functions are called HeaderLayout and FooterLayout.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| HeaderLayout | HeaderOptions | Root, Leading, Body (title text), Label, Description, Actions |

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| HeaderLayout / FooterColumns | Empty Title / 160 DIP minimum column width, 32 DIP gap |

### Migrating to the run-once API

#### Tree hierarchy and application-owned loading › Navigation and header/footer layouts (excerpt)

HeaderLayout/FooterLayout builders now take `func(Theme)` and run once per mounted region. Use signals inside their bindings so title, styles and optional sibling regions preserve action editors. FooterColumns accepts snapshots/signals/getters and Options values/getters; columns and links retain their IDs. Replace UI/Style with Slots throughout. The header demo composes Slideover directly; Sidebar retains its separate layout example. See advanced layouts.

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
	Draft, Page *ui.Signal[string]
	Open        *ui.Signal[bool]
}

func (app *model) view(theme nui.Theme) {
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Style(s.MinWidth(0)).Children(func() {
			nui.HeaderLayout(theme, func() nui.HeaderOptions {
				var slots nui.Slots
				return nui.HeaderOptions{Title: "Native workspace", Description: "Native application header", Decoration: nui.Decoration{Slots: slots}, Actions: func(t nui.Theme) {
					nui.Input(t, app.Draft, nui.InputOptions{Label: "Header draft", Placeholder: "Keep an action draft"}).Style(s.Width(150))
					nui.Button(t, "", nui.ButtonOptions{Leading: lucide.Menu(), AccessibleLabel: "Open composed header menu", Variant: nui.Ghost, Color: nui.Neutral, Square: true}).OnClick(func() { app.Open.Set(true) })
				}}
			})
			nui.Slideover(theme, app.Open, nui.SlideoverOptions{ModalOptions: nui.ModalOptions{Title: "Header navigation"}}, func(t nui.Theme) {
				for _, target := range []string{"overview", "settings"} {
					nui.Button(t, "Header menu "+target, nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { app.Page.Set(target); app.Open.Set(false) })
				}
			})
			ui.Textf("Header page: %s", app.Page).Style(s.Padding(16))
		})
	})
	ui.Textf("Header draft: %s", app.Draft)
}

func main() {
	app := &model{}
	app.Draft, app.Page = ui.NewSignal(""), ui.NewSignal("overview")
	app.Open = ui.NewSignal(false)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Header · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
