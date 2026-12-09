<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Link

Open an external URL or navigate within the app.

- Category: Themes and basic components
- Functions: `Link`
- Types: `LinkOptions`
- Theme key: `nui.ComponentLink` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Set `URL` to open an external address, or handle `.OnClick(...)` on the returned element for in-app navigation; the handler takes the place of opening `URL`. `Active` highlights the current destination, and `Disabled` blocks clicks.

## Things to know

`Color` applies to active text and the focus ring; inactive text uses `Muted` and hovered text uses `Text`.

## API

```go
// Link shows label as a link. It opens URL only on activation; with URL
// empty, attach an application OnClick.
func Link[L ui.StringValue, P LinkProps](t Theme, label L, props P) ui.Element
```

### LinkOptions

```go
type LinkOptions struct {
	URL              string
	Color            Color
	Active, Disabled bool
	Decoration
}
```

### Related types

```go
// LinkProps is what Link takes for its options: options set once, or a
// function giving them.
type LinkProps interface {
	LinkOptions | func() LinkOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Link | Opens a URL or runs app navigation. Supports Active, Color, and Disabled | Root, Label |

#### Components and parts › Buttons and links

Button has six variants: `Solid`, `Outline`, `Soft`, `Subtle`, `Ghost`, and `LinkVariant`. Colors are `Primary`, `Secondary`, `Success`, `Info`, `Warning`, `Error`, and `Neutral` (the older `Neutral bool` field still works). Sizes XS–XL have base heights of 24, 28, 32, 36, and 40 DIP, and grow with taller fonts.

A focused Button shows pressed feedback while Space is held and activates once on release; repeated key downs do not activate it. Unclaimed Enter activates on key down. Disabling the button or starting loading during a Space hold cancels the activation.

`Block` fills the available width and `Square` makes the button square. **Icon-only and avatar-only buttons must set `AccessibleLabel`**, or they panic.

`Loading` blocks clicks and keyboard activation and keeps the label. The spinner replaces the leading icon (or the avatar); `LoadingTrailing` moves it to the end, and `LoadingIcon` changes it. `Avatar` shows a leading avatar when there is no leading icon. `Active`, `ActiveColor`, and `ActiveVariant` style the active state.

MyGo draws disabled controls at 50% opacity. A child with `Disabled: false` cannot re-enable itself under a disabled parent.

When Link's URL is set, activation opens it with the window's `OpenURL`; otherwise use `.OnClick` on the returned element for in-app navigation. As on the web, Enter activates a link and Space does not; use Button where Space should work too.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Link | `Link(theme, label, props)`, as Button |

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
	Clicks *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Link(theme, "View documentation", nui.LinkOptions{}).OnClick(func() { app.Clicks.Set(app.Clicks.Peek() + 1) })
	ui.Textf("Activated %d times", app.Clicks)
}

func main() {
	app := &model{}
	app.Clicks = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Link · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
