<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Banner

Display a prominent, dismissible banner notice across a page.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Banner`
- Types: `BannerOptions`
- Theme key: `nui.ComponentBanner` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Control visibility with an app-owned `*bool`—providing it shows a close button by default (hide with `CloseButton: nui.Set(false)`). `OnSelect` handles clicking the banner itself independently of buttons in `Actions`.

## Things to know

- Banner content stays on one line, centered at window widths ≥ 1024 DIP and start-aligned below.
- Without a bound `*bool`, no close button is shown by default; enabling it manually uses local state that resets on unmount.
- Persisting dismissal across launches and handling navigation belong to your app.

## API

```go
func Banner(c *ui.Context, t Theme, open *bool, o BannerOptions) ui.Element
```

### BannerOptions

```go
type BannerOptions struct {
	Title, Description, CloseLabel string
	Color                          Color
	Icon                           *ui.SVG
	Actions                        func(*ui.Context, Theme)
	CloseButton                    Optional[bool]
	Close                          *ButtonOptions
	CloseIcon                      *ui.SVG
	OnSelect                       func()
	OnClose                        func()
	Decoration
}
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Shared conventions › Open state and stable IDs (excerpt)

Item IDs must be non-empty and unique, or the component panics: within their list for Tabs, Accordion, Breadcrumb, Stepper, and Timeline, and across the whole tree for menus. Labels can repeat. Required state pointers must not be nil, except Banner's, where nil means "always shown".

#### Banner and ErrorView

##### Banner: an in-page notice

Banner sits in the normal layout where your app puts it; it does not pin itself to the top. `open=false` hides it, and a nil pointer means always shown. A close button appears when `open` is bound or Close options are given; `CloseButton: nui.Set(false)` hides it. To keep a banner closed across launches, store that yourself.

Color defaults to Primary. The title and Description stay on one line. Actions is a builder whose Buttons default to Neutral / XS. OnSelect receives activation of the whole banner, while inner buttons act on their own. OnClose fires once when the user closes it.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Banner | Root, Body, Header, Leading, Label, Description, Actions, Trailing, Close |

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
	Open                        bool
	Closed, Actions, Selections int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var icon *ui.SVG

	icon = lucide.Info()

	var actions func(*ui.Context, nui.Theme)

	actions = func(c *ui.Context, inner nui.Theme) {
		nui.Button(c, inner, "Release notes", nui.ButtonOptions{}).OnClick(func() { s.Actions++ })
	}

	nui.Banner(c.Key("banner"), t, &s.Open, nui.BannerOptions{Title: "An update is available", Icon: icon, Actions: actions, OnClose: func() { s.Closed++ }})
	nui.Button(c.Key("show"), t, "Show banner", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Open = true })
	ui.Textf(c, "Selections: %d · Actions: %d · Closed: %d", s.Selections, s.Actions, s.Closed)
}

func main() {
	s := &example{}

	s.Open = true
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Banner · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
