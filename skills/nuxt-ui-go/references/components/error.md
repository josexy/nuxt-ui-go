<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Error (`nui.ErrorView`)

Present an error status and reason with a retry or recovery action.

- Category: Overlays and navigation
- Functions: `ErrorView`
- Types: `ErrorOptions`
- Theme key: `nui.ComponentError` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`ErrorView` displays a `Status` code, `Title`, and `Description`. Passing `OnRetry` shows a default retry button (customize via `Retry` or hide with `Clear: nui.Set(false)`); use `Actions` to replace the action area.

## Things to know

- The title scales with window width (36 DIP below 640 DIP, 48 DIP otherwise), and the view uses embedded padding rather than forcing full-window height.
- Clearing errors, retrying requests, and navigating are handled by your app in `OnRetry` or `Actions`.
- Options may be values or getters. Actions takes Theme and builds once per mounting; presentation edits keep its controls and drafts. Replacing custom actions with the default retry area releases them.

## API

```go
// ErrorView presents an error; Error already names the semantic color.
// Retrying and clearing application state are actions owned by the caller.
func ErrorView[P ErrorProps](t Theme, props P) ui.Element
```

### ErrorOptions

```go
type ErrorOptions struct {
	Status, Title, Description, RetryLabel string
	Icon                                   *ui.SVG
	OnRetry                                func()
	Clear                                  Optional[bool]
	Retry                                  *ButtonOptions
	// Actions replaces the default retry area and builds once per mounting.
	Actions func(Theme)
	Decoration
}
```

### Related types

```go
type ErrorProps interface {
	ErrorOptions | func() ErrorOptions
}
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Banner and ErrorView

##### ErrorView: an error page

`nui.Error` is a color, so the error page is `ErrorView`. ErrorOptions has Status, Title, Description, RetryLabel, Icon, Clear, Retry, OnRetry, Actions, and Decoration.

An icon shows only when you pass Icon. The default retry button (LG Primary Solid, "Retry") appears only with OnRetry; `Clear: nui.Set(false)` hides it, and Actions replaces the whole action area. The title is a level-2 heading. To embed an ErrorView in part of a page, reduce its font sizes through parts such as `Slots[Label]`. Your app handles the error, navigation, and recovery.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| ErrorView | Root, Leading, StatusSlot, Label, Description, Actions |

### Migrating to the run-once API

#### Components › Banner and ErrorView

Call `Banner(theme, openSignalOrNil, optionsOrGetter)` and `ErrorView(theme, optionsOrGetter)` without Context. Banner visibility uses `*ui.Signal[bool]`; nil uses local initially-open state. Closing notifies once only for user dismissal. Actions takes `func(Theme)` and runs once per mounting; UI/Style become Slots. Presentation edits preserve actions, while close, action replacement and Banner selectability changes release their old contents. ErrorView retries remain application-owned and Clear=false only hides the default retry button.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Retries, Recoveries *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.ErrorView(theme, func() nui.ErrorOptions {
		return nui.ErrorOptions{Status: "404", Title: "Project not found", Description: "This example does not make network requests.", OnRetry: func() { app.Retries.Set(app.Retries.Peek() + 1) }}
	})
	ui.Text(func() string {
		return fmt.Sprintf("Retry attempts: %d · Recoveries: %d", app.Retries.Get(), app.Recoveries.Get())
	})
}

func main() {
	app := &model{}
	app.Retries, app.Recoveries = ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Error · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
