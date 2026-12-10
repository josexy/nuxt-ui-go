<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# AvatarGroup

Stack multiple avatars and show the remaining count as +n.

- Category: Themes and basic components
- Functions: `AvatarGroup`
- Types: `AvatarGroupOptions`
- Theme key: `nui.ComponentAvatarGroup` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Give each `AvatarItem` a stable, unique ID and avatar options. Items are a slice, or a function or signal giving one; the group keeps each avatar by its ID as they change. `Max` caps visible avatars and groups the rest into `+n`. `Size` and `Color` supply defaults for items without their own.

## Things to know

- When `Max` is unset or ≤ 0, all avatars are shown. Use stable user IDs rather than list positions.
- The `Item` slot styles both regular and `+n` avatars; `s.Shadow(s.BoxShadow{})` removes the separator ring.

## API

```go
// AvatarGroup shows overlapping avatars, the first over the next as in
// Nuxt UI. items is a slice, or a function, signal or memo giving one,
// which it follows, keeping each avatar by its item's ID.
func AvatarGroup[I ui.ListValue[AvatarItem], P AvatarGroupProps](t Theme, items I, props P) ui.Element
```

### AvatarGroupOptions

```go
type AvatarGroupOptions struct {
	// Max is how many avatars show; a positive Max adds a "+n" avatar for
	// the rest.
	Max     Optional[int]
	Size    Size
	Color   Color
	Overlap Optional[float32]
	Decoration
}
```

### Related types

```go
// AvatarItem is one avatar of an AvatarGroup, with an ID unique among
// them, which keeps it as the items change.
type AvatarItem struct {
	ID     string
	Avatar AvatarOptions
}
```

```go
// AvatarGroupProps is what AvatarGroup takes for its options: options set
// once, or a function giving them.
type AvatarGroupProps interface {
	AvatarGroupOptions | func() AvatarGroupOptions
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Indicators, separators, and loading (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| Avatar / AvatarGroup | One avatar, or overlapping avatars with stable IDs and an optional visible limit | Avatar: Root, Body, Label, Leading. Group: Root, Item |

#### Components and parts › Images, avatars, and icons (excerpt)

Every AvatarGroup and ProgressGroup item needs a unique, non-empty ID. `nui.AvatarGroup(theme, items, props)` takes the items as a slice, or a function, signal or memo giving one, and keeps each avatar by its ID as they change or reorder. Its positive `Max` limits the visible avatars and adds a `+n` avatar for the rest. `Overlap: nui.Set(0)` turns the overlap off. The separating ring is an outer shadow in the background color: the `Item` slot changes it with `s.Shadow`, and `s.Shadow(s.BoxShadow{})` removes it.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| AvatarGroup | `AvatarGroup(theme, items, props)`: `items` a `[]AvatarItem` or a function, signal or memo returning one. The ring is an outer shadow: `Slots{nui.Item: s.Shadow(…)}` in place of `UI[Item]`'s `BorderWidth` and `BorderColor` |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Reverse *ui.Signal[bool]
}

func (app *model) view(theme nui.Theme) {
	people := []nui.AvatarItem{{ID: "ada", Avatar: nui.AvatarOptions{Alt: "Ada Lovelace"}}, {ID: "grace", Avatar: nui.AvatarOptions{Alt: "Grace Hopper"}}, {ID: "lin", Avatar: nui.AvatarOptions{Alt: "Lin Chen"}}}
	nui.AvatarGroup(theme, func() []nui.AvatarItem {
		if !app.Reverse.Get() {
			return people
		}
		reversed := slices.Clone(people)
		slices.Reverse(reversed)
		return reversed
	}, nui.AvatarGroupOptions{Max: nui.Set(2)})
	nui.Button(theme, "Reverse avatars", nui.ButtonOptions{Size: nui.XS, Variant: nui.Outline}).Style(s.AlignSelf(s.Start)).OnClick(func() { app.Reverse.Set(!app.Reverse.Peek()) })
}

func main() {
	app := &model{}
	app.Reverse = ui.NewSignal(false)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "AvatarGroup · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
