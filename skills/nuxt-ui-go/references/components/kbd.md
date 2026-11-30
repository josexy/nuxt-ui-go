<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Kbd

Display keyboard shortcuts as key caps.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Kbd`, `FormatKey`
- Types: `KbdOptions`
- Theme key: `nui.ComponentKbd` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pass key names in order, such as `[]string{"CmdOrCtrl", "K"}`. `CmdOrCtrl` renders `⌘` on macOS and `Ctrl` elsewhere; `command` and `win` always render `⌘` and `⊞`.

## Things to know

`Kbd` only displays key hints and does not register shortcuts; bind keyboard handlers separately in your app.

## API

```go
func Kbd(c *ui.Context, t Theme, keys []string, opts KbdOptions) ui.Element

// FormatKey formats familiar key tokens for a target GOOS without registering a shortcut.
func FormatKey(key, goos string) string
```

### KbdOptions

```go
type KbdOptions struct {
	Size     Size
	Color    Color
	Variant  Variant
	Platform string
	Decoration
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### App and theme › Color fields (excerpt)

Neutral Solid Button, Badge, Alert, and Kbd use `InvertedBackground` with `Inverted` text.

#### Components and parts › Indicators, separators, and loading (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Kbd / FormatKey | Displays shortcut keys and platform modifiers. Does not register shortcuts | Root, Label |

Kbd shows ordinary keys in uppercase and special keys such as Tab, Backspace, the arrows, and PageUp as symbols. `CmdOrCtrl` and `primary` show ⌘ on macOS and Ctrl elsewhere; `command` and `win` always show ⌘ and ⊞. Platform defaults to the current GOOS. The sizes are SM, MD, and LG; XS and XL are aliases for SM and LG.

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

type example struct{}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Kbd(c.Key("shortcut"), t, []string{"CmdOrCtrl", "K"}, nui.KbdOptions{}).AlignSelf(ui.Start)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Kbd · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
