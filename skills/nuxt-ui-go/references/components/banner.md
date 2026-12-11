<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Banner

Display a prominent, dismissible banner notice across a page.

- Category: Overlays and navigation
- Functions: `Banner`
- Types: `BannerOptions`
- Theme key: `nui.ComponentBanner` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Control visibility with an app-owned `*ui.Signal[bool]`—providing it shows a close button by default (hide with `CloseButton: nui.Set(false)`). `OnSelect` handles clicking the banner itself independently of buttons in `Actions`.

## Things to know

- Banner content stays on one line, centered at window widths ≥ 1024 DIP and start-aligned below.
- Without a bound `*ui.Signal[bool]`, no close button is shown by default; enabling it manually uses local state that resets on unmount.
- Persisting dismissal across launches and handling navigation belong to your app.
- Options can be values or getters. Actions takes Theme and builds once per mounting. Color/text/resize edits retain actions; closing, hiding Actions, or changing whether the banner itself is selectable releases them. Keep durable data in app signals.

## API

```go
// Banner is an in-layout notice. A nil opening signal uses instance-local
// visibility. Closing releases actions; app-owned state survives reopening.
func Banner[P BannerProps](t Theme, open *ui.Signal[bool], props P) ui.Element
```

### BannerOptions

```go
type BannerOptions struct {
	Title, Description, CloseLabel string
	Color                          Color
	Icon                           *ui.SVG
	// Actions builds once per mounting, with Neutral/XS Button defaults.
	Actions           func(Theme)
	CloseButton       Optional[bool]
	Close             *ButtonOptions
	CloseIcon         *ui.SVG
	OnSelect, OnClose func()
	Decoration
}
```

### Related types

```go
type BannerProps interface {
	BannerOptions | func() BannerOptions
}
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Banner and ErrorView

##### Banner: an in-page notice

Banner sits in the normal layout where your app puts it; it does not pin itself to the top. It takes `*ui.Signal[bool]`; false hides it. A nil signal uses local visibility, initially open. A close button appears when `open` is bound or Close options are given; `CloseButton: nui.Set(false)` hides it. To keep a banner closed across launches, store that yourself.

Color defaults to Primary. The title and Description stay on one line. Actions is a builder whose Buttons default to Neutral / XS. OnSelect receives activation of the whole banner, while inner buttons act on their own. OnClose fires once when the user closes it; application assignments are silent. Noninteractive banners use a native status region, announcing changed text once. Selectable banners use a focusable group so inner controls remain accessible.

Both components accept options values or getters. Their `Actions func(Theme)` builders run once per mounting. Presentation edits retain mounted controls. Closing Banner or hiding/replacing an actions area releases it; changing Banner selectability also remounts its action structure. Keep durable drafts in application signals.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Banner | Root, Body, Header, Leading, Label, Description, Actions, Trailing, Close |

### Migrating to the run-once API

#### Components › Banner and ErrorView

Call `Banner(theme, openSignalOrNil, optionsOrGetter)` and `ErrorView(theme, optionsOrGetter)` without Context. Banner visibility uses `*ui.Signal[bool]`; nil uses local initially-open state. Closing notifies once only for user dismissal. Actions takes `func(Theme)` and runs once per mounting; UI/Style become Slots. Presentation edits preserve actions, while close, action replacement and Banner selectability changes release their old contents. ErrorView retries remain application-owned and Clear=false only hides the default retry button.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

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
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Open                        *ui.Signal[bool]
	Closed, Actions, Selections *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Banner(theme, app.Open, func() nui.BannerOptions {
		var icon *ui.SVG
		icon = lucide.Info()
		var actions func(nui.Theme)
		actions = func(inner nui.Theme) {
			nui.Button(inner, "Release notes", nui.ButtonOptions{}).OnClick(func() { app.Actions.Set(app.Actions.Peek() + 1) })
		}
		return nui.BannerOptions{Title: "An update is available", Icon: icon, Actions: actions, OnClose: func() { app.Closed.Set(app.Closed.Peek() + 1) }}
	})
	nui.Button(theme, "Show banner", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Open.Set(true) })
	ui.Text(func() string {
		return fmt.Sprintf("Selections: %d · Actions: %d · Closed: %d", app.Selections.Get(), app.Actions.Get(), app.Closed.Get())
	})
}

func main() {
	app := &model{}
	app.Open = ui.NewSignal(true)
	app.Closed, app.Actions, app.Selections = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Banner · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
