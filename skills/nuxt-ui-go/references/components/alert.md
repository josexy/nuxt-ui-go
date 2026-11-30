<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Alert

Display an inline notice, warning, or error message.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Alert`
- Types: `AlertOptions`
- Theme key: `nui.ComponentAlert` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Set `Title`, `Description`, and `Icon` to communicate status; `Avatar` takes priority over `Icon` (44 DIP by default). Add buttons with `Actions`—they sit below the text by default or beside it when `Horizontal`.

## Things to know

- `OnClose` only reports the close request; your app controls whether the alert stays visible.
- Customize the close button via `Close` (`ButtonOptions`); it defaults to `MD`, `Neutral`, `LinkVariant`, and an `X` icon.

## API

```go
func Alert(c *ui.Context, t Theme, opts AlertOptions) ui.Element
```

### AlertOptions

```go
type AlertOptions struct {
	Title, Description string
	Color              Color
	Variant            Variant
	Icon               *ui.SVG
	Avatar             *AvatarOptions // Takes precedence over Icon; defaults to 44 DIP.
	Actions            func()
	Orientation        Optional[Orientation] // Defaults to Vertical.
	OnClose            func()
	Close              *ButtonOptions // A non-nil value also displays the close button without OnClose.
	CloseIcon          *ui.SVG
	Decoration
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

Alert's Avatar takes precedence over Icon. Actions sit below the body; `Orientation: nui.Set(nui.Horizontal)` places them beside it. A close button appears when OnClose or Close is set. OnClose runs once per activation, but **the alert does not hide itself**; your app updates its visibility.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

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
	Hidden           bool
	Reviewed, Closed int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var closeOptions *nui.ButtonOptions
	var onClose func()

	closeOptions = &nui.ButtonOptions{}
	onClose = func() { s.Hidden = true; s.Closed++ }

	nui.Button(c.Key("reopen"), t, "Reopen notice", nui.ButtonOptions{Variant: nui.Outline, Size: nui.XS}).OnClick(func() { s.Hidden = false })
	if !s.Hidden {
		nui.Alert(c.Key("alert"), t, nui.AlertOptions{Title: "Changes saved", Description: "Your changes are ready to review.", Icon: lucide.Info(), Orientation: nui.Set(nui.Vertical), Close: closeOptions, OnClose: onClose, Actions: func() {
			nui.Button(c.Key("review"), t, "Review changes", nui.ButtonOptions{Size: nui.XS, Color: nui.Neutral, Variant: nui.Subtle}).OnClick(func() { s.Reviewed++ })
		}})
	}
	ui.Textf(c, "Reviewed %d times; closed %d times", s.Reviewed, s.Closed)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Alert · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
