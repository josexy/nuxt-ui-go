<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Footer (`nui.FooterLayout`)

Show explanatory copy and secondary actions at the bottom of a page.

- Category: Advanced interaction and layout
- Functions: `FooterLayout`
- Types: `FooterOptions`
- Theme key: `nui.ComponentFooter` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

FooterLayout accepts Options or a getter and places status text and Actions in a wrapping footer. Actions builds once when its region appears; text/Slots updates retain action focus.

## Things to know

- The footer uses the content-info landmark; override the returned role for nesting. Slots are root, label and actions. RTL is an example instance-remount option.

## API

```go
// FooterLayout is the page content-information landmark.
func FooterLayout[P FooterProps](t Theme, props P) ui.Element
```

### FooterOptions

```go
type FooterOptions struct {
	Text    string
	Actions func(Theme)
	Decoration
}
```

### Related types

```go
type FooterProps interface {
	FooterOptions | func() FooterOptions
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
| FooterLayout | FooterOptions | Root, Label, Actions |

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
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Actions *ui.Signal[int]
	Last    *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Style(s.MinWidth(0)).Children(func() {
			nui.FooterLayout(theme, func() nui.FooterOptions {
				var slots nui.Slots
				return nui.FooterOptions{Text: "A native workspace built with NuxtUI Go, with room for a longer status message.", Decoration: nui.Decoration{Slots: slots}, Actions: func(t nui.Theme) {
					nui.Button(t, "Review", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Actions.Set(app.Actions.Peek() + 1); app.Last.Set("Review selected") })
					nui.Button(t, "Help", nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { app.Actions.Set(app.Actions.Peek() + 1); app.Last.Set("Help selected") })
				}}
			})
		})
	})
	ui.Textf("Actions: %d · %s", app.Actions, app.Last)
}

func main() {
	app := &model{}
	app.Actions, app.Last = ui.NewSignal(0), ui.NewSignal("No action")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Footer · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
