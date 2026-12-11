<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Kbd

Display keyboard shortcuts as key caps.

- Category: Themes and basic components
- Functions: `Kbd`, `FormatKey`
- Types: `KbdOptions`
- Theme key: `nui.ComponentKbd` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pass key names in order, as a slice or a function or signal giving one, such as `[]string{"CmdOrCtrl", "K"}`. `CmdOrCtrl` renders `⌘` on macOS and `Ctrl` elsewhere; `command` and `win` always render `⌘` and `⊞`.

## Things to know

`Kbd` only displays key hints and does not register shortcuts; bind keyboard handlers separately in your app.

## API

```go
// Kbd shows keys as keyboard keys, for the platform of KbdOptions or the
// running one. keys is a slice, or a function, signal or memo giving one.
// It shows a shortcut and registers none.
func Kbd[K ui.ListValue[string], P KbdProps](t Theme, keys K, props P) ui.Element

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

### Related types

```go
// KbdProps is what Kbd takes for its options: options set once, or a
// function giving them.
type KbdProps interface {
	KbdOptions | func() KbdOptions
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

`nui.Kbd(theme, keys, props)` takes the keys as a slice, or a function, signal or memo giving one, and makes anew only a key that changed. It shows ordinary keys in uppercase and special keys such as Tab, Backspace, the arrows, and PageUp as symbols. `CmdOrCtrl` and `primary` show ⌘ on macOS and Ctrl elsewhere; `command` and `win` always show ⌘ and ⊞. Platform defaults to the current GOOS. The sizes are SM, MD, and LG; XS and XL are aliases for SM and LG.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Kbd | `Kbd(theme, keys, props)`: `keys` a `[]string` or a function, signal or memo returning one |

### Overlays, menus, and navigation

#### Tooltip (excerpt)

| Option | Supported behavior |
| --- | --- |
| Kbds | Displays formatted shortcut labels; does not install shortcuts |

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
}

func (app *model) view(theme nui.Theme) {
	nui.Kbd(theme, []string{"CmdOrCtrl", "K"}, nui.KbdOptions{}).Style(s.AlignSelf(s.Start))
}

func main() {
	app := &model{}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Kbd · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
