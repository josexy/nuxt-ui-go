<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Error (`nui.ErrorView`)

Present an error status and reason with a retry or recovery action.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `ErrorView`
- Types: `ErrorOptions`
- Theme key: `nui.ComponentError` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`ErrorView` displays a `Status` code, `Title`, and `Description`. Passing `OnRetry` shows a default retry button (customize via `Retry` or hide with `Clear: nui.Set(false)`); use `Actions` to replace the action area.

## Things to know

- The title scales with window width (36 DIP below 640 DIP, 48 DIP otherwise), and the view uses embedded padding rather than forcing full-window height.
- Clearing errors, retrying requests, and navigating are handled by your app in `OnRetry` or `Actions`.

## API

```go
// ErrorView is the Error component; Error is already the library's semantic color.
func ErrorView(c *ui.Context, t Theme, o ErrorOptions) ui.Element
```

### ErrorOptions

```go
type ErrorOptions struct {
	Status, Title, Description, RetryLabel string
	Icon                                   *ui.SVG
	OnRetry                                func()
	Clear                                  Optional[bool]
	Retry                                  *ButtonOptions
	Actions                                func(*ui.Context, Theme)
	Decoration
}
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Banner and ErrorView

##### ErrorView: an error page

`nui.Error` is a color, so the error page is `ErrorView`. ErrorOptions has Status, Title, Description, RetryLabel, Icon, Clear, Retry, OnRetry, Actions, and Decoration.

An icon shows only when you pass Icon. The default retry button (LG Primary Solid, "Retry") appears only with OnRetry; `Clear: nui.Set(false)` hides it, and Actions replaces the whole action area. The title is a level-2 heading. To embed an ErrorView in part of a page, reduce its font sizes through parts such as `UI[Label]`. Your app handles the error, navigation, and recovery.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| ErrorView | Root, Leading, StatusSlot, Label, Description, Actions |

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

type example struct{ Retries, Recoveries int }

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.ErrorView(c.Key("error"), t, nui.ErrorOptions{Status: "404", Title: "Project not found", Description: "This example does not make network requests.", OnRetry: func() { s.Retries++ }})
	ui.Textf(c, "Retry attempts: %d · Recoveries: %d", s.Retries, s.Recoveries)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Error · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
