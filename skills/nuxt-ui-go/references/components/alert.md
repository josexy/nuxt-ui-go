<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Alert

Display an inline notice, warning, or error message.

- Category: Themes and basic components
- Functions: `Alert`
- Types: `AlertOptions`
- Theme key: `nui.ComponentAlert` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Set `Title`, `Description`, and `Icon` to communicate status; `Avatar` takes priority over `Icon` (44 DIP by default). Add buttons with `Actions`, which runs once as the actions are made; they sit below the text by default or beside it when `Horizontal`, and keep their focus as the orientation or avatar changes.

## Things to know

- `OnClose` only reports the close request; your app controls whether the alert stays visible, for example with `ui.Show` on a signal.
- Customize the close button via `Close` (`ButtonOptions`), which also shows the button without `OnClose`; it defaults to `MD`, `Neutral`, `LinkVariant`, and an `X` icon.

## API

```go
// Alert shows a callout: an icon or avatar, a title and description,
// actions and a close button. It is a status named by its title, which
// reads its text when it changes. Its parts keep their elements as the
// options change, so the actions keep their focus and drafts.
func Alert[P AlertProps](t Theme, props P) ui.Element
```

### AlertOptions

```go
type AlertOptions struct {
	Title, Description string
	Color              Color
	Variant            Variant
	Icon               *ui.SVG
	Avatar             *AvatarOptions // Takes precedence over Icon; defaults to 44 DIP.
	// Actions runs once, each time the actions are made: as they appear.
	Actions     func()
	Orientation Optional[Orientation] // Defaults to Vertical.
	// OnClose runs once for each activation of the close button. The alert
	// does not hide itself: the app stops showing it.
	OnClose   func()
	Close     *ButtonOptions // A non-nil value also displays the close button without OnClose.
	CloseIcon *ui.SVG
	Decoration
}
```

### Related types

```go
// AlertProps is what Alert takes for its options: options set once, or a
// function giving them.
type AlertProps interface {
	AlertOptions | func() AlertOptions
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ButtonOptions` → [button.md](button.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### App and theme › Color fields (excerpt)

Neutral Solid Button, Badge, Alert, and Kbd use `InvertedBackground` with `Inverted` text.

#### Components and parts › Displaying information (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Alert | Defaults to Solid. Icon or avatar, Actions, and close options | Root, Body, Leading, Label, Description, Actions, Trailing |

`nui.Alert(theme, props)` takes `AlertOptions` or a function returning them. Alert's Avatar takes precedence over Icon; the icon lines up with the title, or is centered beside horizontal actions. Actions sit below the body; `Orientation: nui.Set(nui.Horizontal)` places them beside it. `Actions` runs once each time the actions are made, and they keep their focus and drafts as the orientation, the avatar and the texts change. A close button appears when OnClose or Close is set. OnClose runs once per activation, but **the alert does not hide itself**; your app shows it with `ui.Show` on a signal. The alert is a status named by its title: a changed title or description is read once.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Alert | `Alert(theme, props)`. `Actions` runs once each time the actions are made. Show and hide the alert with `ui.Show` on a signal that `OnClose` sets |

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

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
	Hidden           *ui.Signal[bool]
	Reviewed, Closed *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Button(theme, "Reopen notice", nui.ButtonOptions{Variant: nui.Outline, Size: nui.XS}).OnClick(func() { app.Hidden.Set(false) })
	ui.Show(func() bool { return !app.Hidden.Get() }, func() {
		nui.Alert(theme, nui.AlertOptions{Title: "Changes saved", Description: "Your changes are ready to review.", Icon: lucide.Info(), Orientation: nui.Set(nui.Vertical), OnClose: func() {
			app.Hidden.Set(true)
			app.Closed.Set(app.Closed.Peek() + 1)
		}, Actions: func() {
			nui.Button(theme, "Review changes", nui.ButtonOptions{Size: nui.XS, Color: nui.Neutral, Variant: nui.Subtle}).OnClick(func() { app.Reviewed.Set(app.Reviewed.Peek() + 1) })
		}})
	})
	ui.Textf("Reviewed %d times; closed %d times", app.Reviewed, app.Closed)
}

func main() {
	app := &model{}
	app.Hidden = ui.NewSignal(false)
	app.Reviewed = ui.NewSignal(0)
	app.Closed = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Alert · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
