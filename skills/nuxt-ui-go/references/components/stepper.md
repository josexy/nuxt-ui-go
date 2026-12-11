<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Stepper

Guide users through a multi-step flow with linear or free navigation.

- Category: Overlays and navigation
- Functions: `Stepper`
- Types: `StepperOptions`, `StepItem`
- Theme key: `nui.ComponentStepper` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Store the active step as a stable `ID` and build its panel in `StepItem.Content`. `Linear` defaults to `true`, allowing previous steps or the next step only. Arrow keys move focus; `Enter` / `Space` activates.

## Things to know

- Switching steps unmounts the previous body, so store form drafts in app state.
- An unknown bound ID means not started and does not auto-select the first step.
- There are no built-in `next`/`prev` methods; advance steps by updating the bound step ID.
- Publish immutable item snapshots with unique IDs. Content builders take Theme and run once per mounting. Use Slots for styling; presentation edits preserve mounted content.

## API

```go
func Stepper[I ui.ListValue[StepItem], P StepperProps](t Theme, value *ui.Signal[string], items I, props P) ui.Element
```

### StepperOptions

```go
type StepperOptions struct {
	Label              string
	Vertical, Disabled bool
	Linear             Optional[bool]
	Color              Color
	Size               Size
	CanSelect          func(string) bool
	OnChange           func(string)
	Decoration
}
```

### StepItem

```go
type StepItem struct {
	ID, Title, Description string
	Icon                   *ui.SVG
	Disabled               bool
	Content                func(Theme)
	Decoration
}
```

### Related types

```go
type StepperProps interface {
	StepperOptions | func() StepperOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Tabs, Collapsible, and Accordion › Choose a component and its state (excerpt)

Tabs, Breadcrumb, Stepper and Timeline accept immutable item slices, signals, memos or getters. Their items use unique nonempty IDs; never key them by labels or display order. Content builders take Theme and run once per mounting.

#### Breadcrumb, Pagination, Stepper, and Timeline

##### Stepper: choose a step in a process

Stepper binds the current step ID as a `*ui.Signal[string]`. StepItem has ID, Title, Description, Icon, Disabled, Slots, and Content. An unknown ID means the process has not started. Content builds the current step's body; switching steps unmounts the old one, so keep drafts in your model.

`Linear` (Optional[bool], default true) allows returning to previous steps or advancing to the next step; `nui.Set(false)` allows any available step, and CanSelect can veto a choice. Arrow keys move focus; Enter, Space, or a click activates. Native arrow navigation skips disabled headers without activating them; application logic decides when to advance.

Earlier steps use the completed color and keep their icon or number. Vertical places the text beside the dot. Disabled affects only the step headers. Nuxt UI's next/prev helpers are left to your app.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Stepper | Root, List, Item, Header (dot and line), Trigger (the dot), Indicator, Leading (the icon), SeparatorSlot (the line), Body (the text), Label, Description, Panel (the current body) |

### Migrating to the run-once API

#### Components › Tabs and navigation (excerpt)

Tabs and Stepper take `(theme, selectedIDSignal, items, optionsOrGetter)`; Pagination takes `(theme, pageSignal, optionsOrGetter)`. Breadcrumb and Timeline take `(theme, items, optionsOrGetter)`. Publish immutable item slices/signals/memos/getters with stable IDs. Items use Decoration.Slots; Content callbacks take only Theme and build once per mounting.

Pagination quietly corrects pages after totals change. Stepper allows previous steps and the next step in Linear mode, with CanSelect evaluated on activation. Unknown step IDs remain unselected. Timeline OnSelect reports an action without changing Current/CurrentID. Native focus moves to a valid current header when mounted content disappears.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Step, Draft *ui.Signal[string]
	Reversed    *ui.Signal[bool]
	Changes     *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	stepItems := ui.NewMemoFunc(func() []nui.StepItem {
		var styles nui.Slots
		items := []nui.StepItem{
			{ID: "details", Title: "Details", Description: "Project name", Icon: lucide.Folder(), Decoration: nui.Decoration{Slots: styles}, Content: func(inner nui.Theme) {
				nui.Input(inner, app.Draft, nui.InputOptions{Label: "Step draft"}).Style(s.Width(s.Fill))
			}},
			{ID: "team", Title: "Team", Description: "Invite members", Content: func(nui.Theme) { ui.Text("Choose the people who can access the project.") }},
			{ID: "review", Title: "Review", Description: "Confirm changes", Content: func(nui.Theme) { ui.Text("Review the project before continuing.") }},
		}
		if app.Reversed.Get() {
			slices.Reverse(items)
		}
		return items
	}, nil)
	nui.Stepper(theme, app.Step, stepItems, nui.StepperOptions{Label: "Setup", CanSelect: func(id string) bool { return true }, OnChange: func(string) { app.Changes.Set(app.Changes.Peek() + 1) }})
	nui.Button(theme, "Reverse steps", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Reversed.Set(!app.Reversed.Peek()) })
	nui.Button(theme, "Select review externally", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Step.Set("review") })
	ui.Text(func() string { return fmt.Sprintf("Step: %s · Changes: %d", app.Step.Get(), app.Changes.Get()) })
}

func main() {
	app := &model{}
	app.Step = ui.NewSignal("details")
	app.Draft = ui.NewSignal("Retained step draft")
	app.Reversed = ui.NewSignal(false)
	app.Changes = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Stepper · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
