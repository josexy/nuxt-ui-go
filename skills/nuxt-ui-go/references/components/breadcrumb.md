<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Breadcrumb

Show the current page's location within a navigation hierarchy.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Breadcrumb`
- Types: `BreadcrumbOptions`, `BreadcrumbItem`
- Theme key: `nui.ComponentBreadcrumb` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Give each item a unique `ID` and attach `OnSelect` to make it interactive (items without `OnSelect` render as plain text). The last item is active by default unless overridden via `Active`; `MaxItems` collapses long paths.

## Things to know

- `MaxItems` is a Go-native extension: values below 2 do not truncate; values ≥ 2 keep the first and trailing items with a non-interactive ellipsis.
- Routing, URL opening, and navigation history are handled by your app inside `OnSelect`.

## API

```go
func Breadcrumb(c *ui.Context, t Theme, items []BreadcrumbItem, o BreadcrumbOptions) ui.Element
```

### BreadcrumbOptions

```go
type BreadcrumbOptions struct {
	Label         string
	MaxItems      int
	Color         Color
	SeparatorIcon *ui.SVG
	Decoration
}
```

### BreadcrumbItem

```go
type BreadcrumbItem struct {
	ID, Label string
	Icon      *ui.SVG
	Avatar    *AvatarOptions
	Active    Optional[bool]
	Disabled  bool
	OnSelect  func()
	UI        Styles
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Styles` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Shared conventions › Open state and stable IDs (excerpt)

Item IDs must be non-empty and unique, or the component panics: within their list for Tabs, Accordion, Breadcrumb, Stepper, and Timeline, and across the whole tree for menus. Labels can repeat. Required state pointers must not be nil, except Banner's, where nil means "always shown".

#### Breadcrumb, Pagination, Stepper, and Timeline

##### Breadcrumb: show the current location

BreadcrumbItem has ID, Label, Icon, Avatar, Active, Disabled, OnSelect, and UI. Items with OnSelect are links, including the last one: the pointer and Enter activate them, Space does not. Items without it are static text. When Active is unset, only the last item is active.

Color defaults to Primary. The default separator arrow is mirrored in RTL, and a custom SeparatorIcon is not. The path stays on one line and truncates long text. With `MaxItems` of 2 or more (a native extension), the middle items collapse into a non-interactive ellipsis; there is no dropdown for them.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Breadcrumb | Root/List, Item/Trigger, Leading, Label, SeparatorSlot, Ellipsis. Parts joined by a slash are one node |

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

type example struct {
	Active string
	Clicks int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var avatar *nui.AvatarOptions

	avatar = &nui.AvatarOptions{Alt: "Ada Lovelace"}

	var styles nui.Styles

	nui.Breadcrumb(c.Key("breadcrumb"), t, []nui.BreadcrumbItem{
		{ID: "home", Label: "Home", Avatar: avatar, OnSelect: func() { s.Active = "Home"; s.Clicks++ }},
		{ID: "projects", Label: "Projects", OnSelect: func() { s.Active = "Projects"; s.Clicks++ }},
		{ID: "desktop", Label: "Desktop", OnSelect: func() { s.Active = "Desktop"; s.Clicks++ }},
		{ID: "current", Label: "NuxtUI Go", Active: nui.Set(true), UI: styles, OnSelect: func() { s.Active = "NuxtUI Go"; s.Clicks++ }},
	}, nui.BreadcrumbOptions{Label: "Location", MaxItems: 3})
	ui.Textf(c, "Selected: %s · Clicks: %d", s.Active, s.Clicks)
}

func main() {
	s := &example{}

	s.Active = "No selection"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Breadcrumb · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
