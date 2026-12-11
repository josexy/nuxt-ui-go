<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Badge

Display a status, category, or count as a compact label.

- Category: Themes and basic components
- Functions: `Badge`
- Types: `BadgeOptions`
- Theme key: `nui.ComponentBadge` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pass a short label to `nui.Badge` (a string, or a function or signal giving one) and `BadgeOptions` or a function returning them, which the badge follows as the signals they read change. Customize `Color`, `Variant`, and `Size`, and add `Leading`, `Trailing`, or `Avatar` as needed.

## Things to know

- `Badge` is display-only; use `Button` for clickable actions.
- An empty label enables `Square` padding automatically. Unset `Avatar.Size` scales with the badge size.

## API

```go
// Badge shows label in a Nuxt UI badge. label is a string, or a function,
// signal or memo giving one, which it follows; so are props.
func Badge[L ui.StringValue, P BadgeProps](t Theme, label L, props P) ui.Element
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

### Related types

```go
// BadgeProps is what Badge takes for its options: options set once, or a
// function giving them, which the badge follows.
type BadgeProps interface {
	BadgeOptions | func() BadgeOptions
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

`nui.Badge(theme, label, props)` takes the label as a string, or a function, signal or memo giving one, and `BadgeOptions` or a function returning them; the badge follows both in place. An icon-only Badge gets equal padding on all sides. Inside a FieldGroup or FormField, a Badge inherits the size and joins the group's corners.

### Inputs, selection, and fields

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Build runs once for each mounted ID. Pass a new slice, signal or getter to reorder items without losing focus or drafts; bindings inside Build update its content. Change an ID to replace its builder. Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Badge | `Badge(theme, label, props)`, as Button |

### Overlays, menus, and navigation

#### Tabs, Collapsible, and Accordion › Choose a component and its state (excerpt)

TabItem has ID, Label, Icon, Avatar, Badge, BadgeOptions, Disabled, Content, and Slots. Icon takes precedence over Avatar. Badge is a string (`"0"` is shown) with an SM Neutral Outline badge by default.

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
	nui.Badge(theme, "Ready", nui.BadgeOptions{}).Style(s.AlignSelf(s.Start))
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Badge · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
