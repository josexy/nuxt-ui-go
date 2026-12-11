<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Separator

Separate content with a horizontal or vertical divider, optionally with a label or icon.

- Category: Themes and basic components
- Functions: `Separator`
- Types: `SeparatorOptions`, `SeparatorType`
- Theme key: `nui.ComponentSeparator` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Choose horizontal or vertical with `Orientation`, and insert text, icons, avatars, or custom content via `Label`, `Icon`, `Avatar`, or `Content`. `Size` sets line thickness (1–5 DIP for `XS`–`XL`), and `Color` or `s.Background` in the `Indicator` slot sets stroke color. `Content` runs once as the content is made, and keeps its focus as the position or orientation changes.

## Things to know

- Embedded content priority: `Content` > `Label` > `Icon` > `Avatar`.
- Vertical dividers default to 48 DIP high (set it with `.Style(s.Height(…))` or the parent's layout). Dividers are decorative.

## API

```go
// Separator draws a line, with a label, an icon, an avatar or content on
// it. The line is decorative: MyGo has no static separator role.
func Separator[P SeparatorProps](t Theme, props P) ui.Element
```

### SeparatorOptions

```go
type SeparatorOptions struct {
	Label  string
	Icon   *ui.SVG
	Avatar *AvatarOptions
	// Content replaces the label, icon or avatar; it runs once, each time
	// the content is made.
	Content     func()
	Color       Color
	Size        Size // XS..XL correspond to 1..5 DIP.
	Type        SeparatorType
	Position    SeparatorPosition
	Vertical    bool // Kept for existing callers; either this or Orientation can select vertical.
	Orientation Orientation
	Decoration
}
```

### SeparatorType

```go
type SeparatorType uint8

const (
	SeparatorSolid SeparatorType = iota
	SeparatorDashed
	SeparatorDotted
)
```

### Related types

```go
// SeparatorProps is what Separator takes for its options: options set
// once, or a function giving them.
type SeparatorProps interface {
	SeparatorOptions | func() SeparatorOptions
}
```

```go
type SeparatorPosition uint8

const (
	SeparatorCenter SeparatorPosition = iota
	SeparatorStart
	SeparatorEnd
)
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Indicators, separators, and loading (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Separator | A horizontal or vertical line with optional text, icon, avatar, or custom content | Root, Body, Label, Leading, Indicator |

Separator's `Size` maps XS–XL to 1–5 DIP lines, aligned to whole device pixels. `Type` is Solid, Dashed, or Dotted, and `Position` is Center, Start, or End. Content precedence is `Content → Label → Icon → Avatar`. A vertical separator is 48 DIP tall by default; set its length with `.Style(s.Height(…))` or the parent's layout. Set the stroke color with `s.Background` in the `Indicator` slot. `nui.Separator(theme, props)` takes `SeparatorOptions` or a function returning them. `Content` runs once each time the content is made, and the content keeps its focus and selection as `Position` and `Orientation` change: only the lines around it come and go. The line is decorative: MyGo has no static separator role.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › InputTags (excerpt)

| Option | Behavior |
| --- | --- |
| Separators | A set of delimiter characters, comma by default; no regular expressions |

#### Numbers, tags, PINs, and ratings › PinInput (excerpt)

Length is 1–32, defaulting to five. Numeric accepts ASCII digits after native full-width Latin/digit folding; otherwise printable Unicode is accepted. SeparatorEvery and Separator split the native cells into groups. Cells stay left to right, including in an RTL window. Native editing overwrites occupied cells, and pasting a complete code replaces the whole value. Mask hides characters from copying and assistive technology.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Separator | `Separator(theme, props)`. The stroke color is `s.Background` in the `Indicator` slot, in place of `UI[Indicator].Background`. `Content` runs once each time the content is made |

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
	Draft *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	nui.Separator(theme, nui.SeparatorOptions{Label: "Continue", Position: nui.SeparatorCenter, Type: nui.SeparatorSolid})
	ui.Textf("Draft: %s", app.Draft)
	ui.Text("Pixel alignment comparison")
	for i := range 3 {
		ui.Column().Style(s.PaddingY(float32(i)*.3 + 2)).Children(func() {
			nui.Separator(theme, nui.SeparatorOptions{Type: nui.SeparatorSolid})
		})
	}
}

func main() {
	app := &model{}
	app.Draft = ui.NewSignal("Persistent draft")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Separator · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
