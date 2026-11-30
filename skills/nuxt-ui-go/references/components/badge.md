<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Badge

Display a status, category, or count as a compact label.

- Category: Themes and basic components
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Badge`
- Types: `BadgeOptions`
- Theme key: `nui.ComponentBadge` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pass a short label to `Badge`, customize `Color`, `Variant`, and `Size`, and add `Leading`, `Trailing`, or `Avatar` as needed.

## Things to know

- `Badge` is display-only; use `Button` for clickable actions.
- An empty label enables `Square` padding automatically. Unset `Avatar.Size` scales with the badge size.

## API

```go
func Badge(c *ui.Context, t Theme, label string, opts BadgeOptions) ui.Element
```

### BadgeOptions

```go
type BadgeOptions struct {
	Color             Color
	Variant           Variant
	Size              Size
	Square            bool
	Leading, Trailing *ui.SVG
	Avatar            *AvatarOptions // Used when Leading is nil.
	Decoration
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### App and theme › Color fields (excerpt)

Neutral Solid Button, Badge, Alert, and Kbd use `InvertedBackground` with `Inverted` text.

#### Components and parts › Displaying information (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Badge | A short label with Solid/Outline/Soft/Subtle, colors, sizes, Square, icons, and a leading avatar | Root, Label, Leading, Trailing |

An icon-only Badge gets equal padding on all sides. Inside a FieldGroup or FormField, a Badge inherits the size and joins the group's corners.

### Inputs, selection, and fields

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

### Overlays, menus, and navigation

#### Tabs, Collapsible, and Accordion › Choose a component and its state (excerpt)

TabItem has ID, Label, Icon, Avatar, Badge, BadgeOptions, Disabled, Content, and UI. Icon takes precedence over Avatar. Badge is a string (`"0"` is shown) with an SM Neutral Outline badge by default.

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
	nui.Badge(c.Key("badge"), t, "Ready", nui.BadgeOptions{}).AlignSelf(ui.Start).Label("Badge preview")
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Badge · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
