<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Separator

Separate content with a horizontal or vertical divider, optionally with a label or icon.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Separator`
- Types: `SeparatorOptions`
- Theme key: `nui.ComponentSeparator` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Choose horizontal or vertical with `Orientation`, and insert text, icons, avatars, or custom content via `Label`, `Icon`, `Avatar`, or `Content`. `Size` sets line thickness (1–5 DIP for `XS`–`XL`), and `Color` or `UI[Indicator].Background` sets stroke color.

## Things to know

- Embedded content priority: `Content` > `Label` > `Icon` > `Avatar`.
- Vertical dividers default to 48 DIP high (override with `Height` or parent layout). Dividers are decorative.

## API

```go
func Separator(c *ui.Context, t Theme, opts SeparatorOptions) ui.Element
```

### SeparatorOptions

```go
type SeparatorOptions struct {
	Label       string
	Icon        *ui.SVG
	Avatar      *AvatarOptions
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

### Related types

```go
type SeparatorType uint8

const (
	SeparatorSolid SeparatorType = iota
	SeparatorDashed
	SeparatorDotted
)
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

Separator's `Size` maps XS–XL to 1–5 DIP lines, aligned to whole device pixels. `Type` is Solid, Dashed, or Dotted, and `Position` is Center, Start, or End. Content precedence is `Content → Label → Icon → Avatar`. A vertical separator is 48 DIP tall by default. Set the stroke color with `UI[Indicator].Background`. The line is decorative: MyGo has no static separator role.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › PinInput (excerpt)

One real editor sits behind the cells, so Tab enters it once and editing, paste, selection, and undo work as in an Input. Clicking a character selects it, typing replaces it and moves on, and a paste overwrites the following cells. `SeparatorEvery: 2` or `Separator: []int{3}` group the cells. OnComplete fires when the full length is reached and the value changed. The component does not read SMS or submit automatically.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct{ Draft string }

func (s *example) view(c *ui.Context, t nui.Theme) {
	options := nui.SeparatorOptions{Label: "Continue", Orientation: nui.Horizontal, Position: nui.SeparatorCenter, Type: nui.SeparatorSolid}
	part := nui.Separator(c.Key("separator"), t, options)
	if options.Vertical || options.Orientation == nui.Vertical {
		part.Width(180).Height(160)
	}
	ui.Text(c, "Draft: "+s.Draft)
	ui.Text(c, "Pixel alignment comparison")
	comparison := options
	comparison.Label = ""
	comparison.Content = nil
	comparison.Icon = nil
	comparison.Avatar = nil
	comparison.Vertical = false
	comparison.Orientation = nui.Horizontal
	for i := range 3 {
		ui.Column(c.Key(fmt.Sprintf("comparison-%d", i))).PaddingY(float32(i)*.3 + 2).Children(func() { nui.Separator(c, t, comparison) })
	}
}

func main() {
	s := &example{}

	s.Draft = "Persistent draft"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Separator · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
