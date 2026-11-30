<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Stepper

Guide users through a multi-step flow with linear or free navigation.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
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

## API

```go
func Stepper(c *ui.Context, t Theme, value *string, items []StepItem, o StepperOptions) ui.Element
```

### StepperOptions

```go
type StepperOptions struct {
	Label              string
	Vertical, Disabled bool
	// Linear defaults to true, as Nuxt's: a step can be reached only after
	// the one before it. Set(false) allows any available step.
	Linear    Optional[bool]
	Color     Color
	Size      Size
	CanSelect func(string) bool
	OnChange  func(string)
	Decoration
}
```

### StepItem

```go
type StepItem struct {
	ID, Title, Description string
	Icon                   *ui.SVG
	Disabled               bool
	UI                     Styles
	Content                func(*ui.Context, Theme)
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Styles` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Shared conventions › Open state and stable IDs (excerpt)

Item IDs must be non-empty and unique, or the component panics: within their list for Tabs, Accordion, Breadcrumb, Stepper, and Timeline, and across the whole tree for menus. Labels can repeat. Required state pointers must not be nil, except Banner's, where nil means "always shown".

#### Breadcrumb, Pagination, Stepper, and Timeline

##### Stepper: choose a step in a process

Stepper binds the current step ID as a `*string`. StepItem has ID, Title, Description, Icon, Disabled, UI, and Content. An unknown ID means the process has not started. Content builds the current step's body; switching steps unmounts the old one, so keep drafts in your model.

`Linear` (Optional[bool], default true) allows moving only to an adjacent step; `nui.Set(false)` allows any available step, and CanSelect can veto a choice. Arrow keys move focus; Enter, Space, or a click activates. The component does not skip disabled steps automatically.

Earlier steps use the completed color and keep their icon or number. Vertical places the text beside the dot. Disabled affects only the step headers. Nuxt UI's next/prev helpers are left to your app.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Stepper | Root, List, Item, Header (dot and line), Trigger (the dot), Indicator, Leading (the icon), SeparatorSlot (the line), Body (the text), Label, Description, Panel (the current body) |

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Step, Draft string
	Reversed    bool
	Changes     int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var styles nui.Styles

	items := []nui.StepItem{
		{ID: "details", Title: "Details", Description: "Project name", Icon: lucide.Folder(), UI: styles, Content: func(c *ui.Context, inner nui.Theme) {
			nui.Input(c, inner, &s.Draft, nui.InputOptions{Label: "Step draft"}).FillWidth()
		}},
		{ID: "team", Title: "Team", Description: "Invite members", Content: func(c *ui.Context, inner nui.Theme) { ui.Text(c, "Choose the people who can access the project.") }},
		{ID: "review", Title: "Review", Description: "Confirm changes", Content: func(c *ui.Context, inner nui.Theme) { ui.Text(c, "Review the project before continuing.") }},
	}

	if s.Reversed {
		slices.Reverse(items)
	}
	nui.Stepper(c.Key("stepper"), t, &s.Step, items, nui.StepperOptions{Label: "Setup", CanSelect: func(id string) bool { return true }, OnChange: func(string) { s.Changes++ }})
	nui.Button(c, t, "Reverse steps", nui.ButtonOptions{Variant: nui.Outline}).KeepFocus().OnClick(func() { s.Reversed = !s.Reversed })
	nui.Button(c, t, "Select review externally", nui.ButtonOptions{Variant: nui.Outline}).KeepFocus().OnClick(func() { s.Step = "review" })
	ui.Textf(c, "Step: %s · Changes: %d", s.Step, s.Changes)
}

func main() {
	s := &example{}

	s.Step = "details"
	s.Draft = "Retained step draft"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Stepper · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
