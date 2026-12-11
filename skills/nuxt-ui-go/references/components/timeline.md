<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Timeline

Display chronological activity logs or project milestones.

- Category: Overlays and navigation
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
- Publish immutable item snapshots with unique IDs. Content builders take Theme and run once per mounting. Use Slots for styling; presentation edits preserve mounted content.

## API

```go
func Timeline[I ui.ListValue[TimelineItem], P TimelineProps](t Theme, items I, props P) ui.Element
```

### TimelineOptions

```go
type TimelineOptions struct {
	Label      string
	Horizontal bool
	Color      Color
	Size       Size
	Current    Optional[int]
	CurrentID  string
	Reverse    bool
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
	Content                      func(Theme)
	Decoration
}
```

### Related types

```go
type TimelineProps interface {
	TimelineOptions | func() TimelineOptions
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Tabs, Collapsible, and Accordion › Choose a component and its state (excerpt)

Tabs, Breadcrumb, Stepper and Timeline accept immutable item slices, signals, memos or getters. Their items use unique nonempty IDs; never key them by labels or display order. Content builders take Theme and run once per mounting.

#### Breadcrumb, Pagination, Stepper, and Timeline

##### Timeline: display a timeline

TimelineItem has ID, Title, Description, Time, Icon, Color, Avatar, Slots, and Content. Timelines are vertical by default; Horizontal places the markers above the text. Time is a string your app formats.

`CurrentID` takes precedence over the zero-based `Current`; with neither, no item is active. Reverse changes which side counts as completed without reordering the data. With OnSelect, items are clickable and keyboard-focusable, but selecting does not change progress.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Timeline | Root, Item, Header, Indicator, SeparatorSlot, Body, DateSlot, Label, Description |

### Migrating to the run-once API

#### Components › Tabs and navigation (excerpt)

Tabs and Stepper take `(theme, selectedIDSignal, items, optionsOrGetter)`; Pagination takes `(theme, pageSignal, optionsOrGetter)`. Breadcrumb and Timeline take `(theme, items, optionsOrGetter)`. Publish immutable item slices/signals/memos/getters with stable IDs. Items use Decoration.Slots; Content callbacks take only Theme and build once per mounting.

Pagination quietly corrects pages after totals change. Stepper allows previous steps and the next step in Linear mode, with CanSelect evaluated on activation. Unknown step IDs remain unselected. Timeline OnSelect reports an action without changing Current/CurrentID. Native focus moves to a valid current header when mounted content disappears.

### Internationalization

#### What gets translated › Text your app translates (excerpt)

Text you pass, such as `Label`, `Description`, `Placeholder`, `ErrorMessage`, `EmptyText`, `ChooseLabel`, and `CloseLabel`, is shown as is. So are your validation and server errors, Toast titles, menu items, table data, and Timeline dates. An `UploadFile.Error` your app rewrites is treated as your text too.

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
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Selected   *ui.Signal[string]
	Selections *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	events := ui.NewMemoFunc(func() []nui.TimelineItem {
		var styles nui.Slots
		return []nui.TimelineItem{
			{ID: "create", Title: "Created", Time: "09:00", Description: "Project initialized", Decoration: nui.Decoration{Slots: styles}},
			{ID: "build", Title: "Built", Time: "09:10", Description: "Checks passed", Icon: lucide.Check()},
			{ID: "ship", Title: "Published", Time: "09:20", Description: "Ready to share", Icon: lucide.Send()},
		}
	}, nil)
	nui.Timeline(theme, events, func() nui.TimelineOptions {
		return nui.TimelineOptions{Label: "Activity", Current: nui.Set(1), OnSelect: func(id string) { app.Selected.Set(id); app.Selections.Set(app.Selections.Peek() + 1) }}
	})
	ui.Text(func() string {
		return fmt.Sprintf("Selected: %s · Selections: %d", app.Selected.Get(), app.Selections.Get())
	})
}

func main() {
	app := &model{}
	app.Selected = ui.NewSignal("")
	app.Selections = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Timeline · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
