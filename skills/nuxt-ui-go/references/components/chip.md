<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Chip

Overlay a status dot or count badge on the corner of another control.

- Category: Themes and basic components
- Functions: `Chip`
- Types: `ChipOptions`
- Theme key: `nui.ComponentChip` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Build the host control inside `Chip`'s callback, which runs once as the chip is made, and configure `Text`, `Color`, `Position`, and `Inset`.

## Things to know

- Chips do not intercept clicks; include meaningful counts or status in the host's accessible name.
- Left and right positions are physical and do not mirror in RTL.
- The default MD marker is 8 DIP; for larger counts use a larger Size or set both font size and height in the Indicator slot.
- The chip grows with its text and the `Indicator` slot's font and padding; set `s.Height` there too with a larger font.

## API

```go
// Chip shows a small indicator in a corner of content, made once as the
// chip is, or on its own without content. It is decorative: name what it
// tells in its host's label. Its corners are physical, as in Nuxt UI, and
// it never takes the host's input.
func Chip[P ChipProps](t Theme, props P, content func()) ui.Element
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
// ChipProps is what Chip takes for its options: options set once, or a
// function giving them.
type ChipProps interface {
	ChipOptions | func() ChipOptions
}
```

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

Chip is decorative too: include an important count or status in the host's `AccessibleLabel` or `Alt`. Its content is a `func()` run once as the chip is made; `nil` shows the chip on its own. Its corner positions are physical and are not mirrored in RTL, and it never intercepts clicks on the host. It grows with its text and its `Indicator` slot's font and padding. The default MD marker is intentionally small at 8 DIP; for larger counts use a larger Size or set both font size and height in the Indicator slot.

#### Components and parts › Images, avatars, and icons (excerpt)

`Text` is shown as is, for example `+12`. Otherwise Avatar takes the first character of each of the first two words in Alt. The separate `Initials` helper uses different rules (first and last words, uppercase, two characters for a Chinese name); to use it, pass `Text: nui.Initials(name)`. To add a status badge, wrap the avatar in a Chip with `Inset: true`.

### Forms, dates, and data components

#### Listbox, SelectMenu, and async search › Listbox: a selectable list shown inline (excerpt)

Leading content is Icon, then Avatar, then Chip; SelectedIcon replaces the check mark, and Build makes an option's content in place of its label and description. An item's Options give it Slots and an OnSelect that can call PreventDefault to cancel the choice. Rows use the [option row style](select.md).

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Chip | `Chip(theme, props, content)`: `content` a `func()` run once as the chip is made |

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
	Count *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	ui.Row().Style(s.Gap(24), s.Align(s.Center)).Children(func() {
		nui.Chip(theme, nui.ChipOptions{Text: "3", Position: nui.TopRight}, func() {
			nui.Button(theme, "Notifications", nui.ButtonOptions{Variant: nui.Outline, AccessibleLabel: "Notifications " + "3"}).OnClick(func() { app.Count.Set(app.Count.Peek() + 1) })
		})
		nui.Chip(theme, nui.ChipOptions{Text: "3"}, nil)
	})
	ui.Textf("Host actions: %d", app.Count)
}

func main() {
	app := &model{}
	app.Count = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Chip · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
