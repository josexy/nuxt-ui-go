<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Timeline

Display chronological activity logs or project milestones.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Timeline`
- Types: `TimelineOptions`, `TimelineItem`
- Theme key: `nui.ComponentTimeline` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Timeline` is vertical by default. Mark progress with `Current` (0-based index) or `CurrentID` (takes priority). `Reverse` flips progress highlighting without reordering items; pass pre-formatted strings to `Time`.

## Things to know

- `OnSelect` does not update progress automatically—update your state inside the callback.
- An unmatched `CurrentID` does not fall back to `Current`, and invalid indexes highlight nothing.
- Per-item `Color` and `Content` are Go-native extensions; sizes cover `XS`–`XL`.

## API

```go
func Timeline(c *ui.Context, t Theme, items []TimelineItem, o TimelineOptions) ui.Element
```

### TimelineOptions

```go
type TimelineOptions struct {
	Label      string
	Horizontal bool
	Color      Color
	Size       Size
	Current    Optional[int] // Zero-based step; unset means no active/completed steps.
	CurrentID  string        // Takes precedence over Current when non-empty.
	Reverse    bool          // Changes progress interpretation, not item order.
	OnSelect   func(string)
	Decoration
}
```

### TimelineItem

```go
type TimelineItem struct {
	ID, Title, Description, Time string
	Icon                         *ui.SVG
	Avatar                       *AvatarOptions
	Color                        Color
	UI                           Styles
	Content                      func(*ui.Context, Theme)
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Styles` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Shared conventions › Open state and stable IDs (excerpt)

Item IDs must be non-empty and unique, or the component panics: within their list for Tabs, Accordion, Breadcrumb, Stepper, and Timeline, and across the whole tree for menus. Labels can repeat. Required state pointers must not be nil, except Banner's, where nil means "always shown".

#### Breadcrumb, Pagination, Stepper, and Timeline

##### Timeline: display a timeline

TimelineItem has ID, Title, Description, Time, Icon, Color, Avatar, UI, and Content. Timelines are vertical by default; Horizontal places the markers above the text. Time is a string your app formats.

`CurrentID` takes precedence over the zero-based `Current`; with neither, no item is active. Reverse changes which side counts as completed without reordering the data. With OnSelect, items are clickable and keyboard-focusable, but selecting does not change progress.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Timeline | Root, Item, Header, Indicator, SeparatorSlot, Body, DateSlot, Label, Description |

### Internationalization

#### What gets translated › Text your app translates (excerpt)

Text you pass, such as `Label`, `Description`, `Placeholder`, `ErrorMessage`, `EmptyText`, `ChooseLabel`, and `CloseLabel`, is shown as is. So are your validation and server errors, Toast titles, menu items, table data, and Timeline dates. An `UploadFile.Error` your app rewrites is treated as your text too.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Selected   string
	Selections int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var styles nui.Styles

	nui.Timeline(c.Key("timeline"), t, []nui.TimelineItem{
		{ID: "create", Title: "Created", Time: "09:00", Description: "Project initialized", UI: styles},
		{ID: "build", Title: "Built", Time: "09:10", Description: "Checks passed", Icon: lucide.Check()},
		{ID: "ship", Title: "Published", Time: "09:20", Description: "Ready to share", Icon: lucide.Send()},
	}, nui.TimelineOptions{Label: "Activity", Current: nui.Set(1), OnSelect: func(id string) { s.Selected = id; s.Selections++ }})
	ui.Textf(c, "Selected: %s · Selections: %d", s.Selected, s.Selections)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Timeline · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
