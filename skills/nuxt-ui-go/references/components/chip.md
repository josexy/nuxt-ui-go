<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Chip

Overlay a status dot or count badge on the corner of another control.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Chip`
- Types: `ChipOptions`
- Theme key: `nui.ComponentChip` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Build the host control inside `Chip`'s callback and configure `Text`, `Color`, `Position`, and `Inset`. `Hidden` hides only the marker; a `nil` callback renders a standalone chip.

## Things to know

- Chips do not intercept clicks; include meaningful counts or status in the host's accessible name.
- Left and right positions are physical and do not mirror in RTL.
- Width is measured from `UI[Indicator]` font and padding; if you change font size in `Style`, adjust dimensions too.

## API

```go
func Chip(c *ui.Context, t Theme, opts ChipOptions, content func()) ui.Element
```

### ChipOptions

```go
type ChipOptions struct {
	Color         Color
	Size          Size
	Text          string
	Position      ChipPosition
	Inset, Hidden bool
	Decoration
}
```

### Related types

```go
type ChipPosition uint8

const (
	TopRight ChipPosition = iota
	TopLeft
	BottomRight
	BottomLeft
)
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Indicators, separators, and loading (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Chip | A badge indicator in a corner of its host, with Inset, Hidden, colors, sizes, and text. Without a host it shows on its own | Root, Indicator |

Chip is decorative too: include an important count or status in the host's `AccessibleLabel` or `Alt`. Its corner positions are physical and are not mirrored in RTL, and it never intercepts clicks on the host.

#### Components and parts › Images, avatars, and icons (excerpt)

`Text` is shown as is, for example `+12`. Otherwise Avatar takes the first character of each of the first two words in Alt. The separate `Initials` helper uses different rules (first and last words, uppercase, two characters for a Chinese name); to use it, pass `Text: nui.Initials(name)`. To add a status badge, wrap the avatar in a Chip with `Inset: true`.

### Forms, dates, and data components

#### Listbox, SelectMenu, and async search › Listbox: a selectable list shown inline (excerpt)

Leading content is Icon, then Avatar, then Chip; SelectedIcon replaces the check mark. Each item can set UI, Style, and an OnSelect that can call PreventDefault to cancel the selection. Rows use the [option row style](select.md).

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

type example struct{ Count int }

func (s *example) view(c *ui.Context, t nui.Theme) {
	var content func()

	content = func() {
		nui.Button(c.Key("host"), t, "Notifications", nui.ButtonOptions{Variant: nui.Outline, AccessibleLabel: "Notifications " + "3"}).OnClick(func() { s.Count++ })
	}

	var styles nui.Styles

	nui.Chip(c.Key("chip"), t, nui.ChipOptions{Text: "3", Position: nui.TopRight, UI: styles, Style: func(slot nui.Slot, e ui.Element) {
	}}, content).AlignSelf(ui.Start)
	ui.Textf(c, "Host actions: %d", s.Count)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Chip · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
