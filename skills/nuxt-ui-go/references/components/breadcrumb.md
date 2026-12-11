<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Breadcrumb

Show the current page's location within a navigation hierarchy.

- Category: Overlays and navigation
- Functions: `Breadcrumb`
- Types: `BreadcrumbOptions`, `BreadcrumbItem`
- Theme key: `nui.ComponentBreadcrumb` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Give each item a unique `ID` and attach `OnSelect` to make it interactive (items without `OnSelect` render as plain text). The last item is active by default unless overridden via `Active`; `MaxItems` collapses long paths.

## Things to know

- `MaxItems` is a Go-native extension: values below 2 do not truncate; values ≥ 2 keep the first and trailing items with a non-interactive ellipsis.
- Routing, URL opening, and navigation history are handled by your app inside `OnSelect`.
- Publish immutable item snapshots with unique IDs. Use Slots for styling; presentation edits preserve mounted content.

## API

```go
func Breadcrumb[I ui.ListValue[BreadcrumbItem], P BreadcrumbProps](t Theme, items I, props P) ui.Element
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
	Decoration
}
```

### Related types

```go
type BreadcrumbProps interface {
	BreadcrumbOptions | func() BreadcrumbOptions
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Tabs, Collapsible, and Accordion › Choose a component and its state (excerpt)

Tabs, Breadcrumb, Stepper and Timeline accept immutable item slices, signals, memos or getters. Their items use unique nonempty IDs; never key them by labels or display order. Content builders take Theme and run once per mounting.

#### Breadcrumb, Pagination, Stepper, and Timeline

##### Breadcrumb: show the current location

BreadcrumbItem has ID, Label, Icon, Avatar, Active, Disabled, OnSelect, and Slots. Items with OnSelect are links, including the last one: the pointer and Enter activate them, Space does not. Items without it are static text. When Active is unset, only the last item is active.

Color defaults to Primary. The default separator arrow is mirrored in RTL, and a custom SeparatorIcon is not. The path stays on one line and truncates long text. With `MaxItems` of 2 or more (a native extension), the middle items collapse into a non-interactive ellipsis; there is no dropdown for them.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Breadcrumb | Root/List, Item/Trigger, Leading, Label, SeparatorSlot, Ellipsis. Parts joined by a slash are one node |

### Migrating to the run-once API

#### Components › Tabs and navigation (excerpt)

Tabs and Stepper take `(theme, selectedIDSignal, items, optionsOrGetter)`; Pagination takes `(theme, pageSignal, optionsOrGetter)`. Breadcrumb and Timeline take `(theme, items, optionsOrGetter)`. Publish immutable item slices/signals/memos/getters with stable IDs. Items use Decoration.Slots; Content callbacks take only Theme and build once per mounting.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Active *ui.Signal[string]
	Clicks *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	crumbs := ui.NewMemoFunc(func() []nui.BreadcrumbItem {
		var avatar *nui.AvatarOptions
		avatar = &nui.AvatarOptions{Alt: "Ada Lovelace"}
		var styles nui.Slots
		return []nui.BreadcrumbItem{
			{ID: "home", Label: "Home", Avatar: avatar, OnSelect: func() { app.Active.Set("Home"); app.Clicks.Set(app.Clicks.Peek() + 1) }},
			{ID: "projects", Label: "Projects", OnSelect: func() { app.Active.Set("Projects"); app.Clicks.Set(app.Clicks.Peek() + 1) }},
			{ID: "desktop", Label: "Desktop", OnSelect: func() { app.Active.Set("Desktop"); app.Clicks.Set(app.Clicks.Peek() + 1) }},
			{ID: "current", Label: "NuxtUI Go", Active: nui.Set(true), Decoration: nui.Decoration{Slots: styles}, OnSelect: func() { app.Active.Set("NuxtUI Go"); app.Clicks.Set(app.Clicks.Peek() + 1) }},
		}
	}, nil)
	nui.Breadcrumb(theme, crumbs, func() nui.BreadcrumbOptions {
		return nui.BreadcrumbOptions{Label: "Location", MaxItems: 3}
	})
	ui.Text(func() string { return fmt.Sprintf("Selected: %s · Clicks: %d", app.Active.Get(), app.Clicks.Get()) })
}

func main() {
	app := &model{}
	app.Active = ui.NewSignal("No selection")
	app.Clicks = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Breadcrumb · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
