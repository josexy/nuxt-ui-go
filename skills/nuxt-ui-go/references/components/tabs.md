<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Tabs

Switch between related content panels using tabs.

- Category: Overlays and navigation
- Functions: `Tabs`
- Types: `TabsOptions`, `TabItem`
- Theme key: `nui.ComponentTabs` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Each `TabItem` uses a unique `ID` for selection and widget identity, with a `Content` callback for its panel. Supports icons, avatars, badges, and pill or underline styles; `KeepMounted: true` preserves local state in hidden panels.

## Things to know

- Empty, missing, or disabled selection IDs fall back to the first enabled tab without calling `OnChange`; if all tabs are disabled, the bound ID is kept.
- Setting `Content: nui.Set(false)` unmounts all panels even when `KeepMounted` is true.
- When both `Icon` and `Avatar` are provided on a tab, `Icon` takes precedence.
- In a ScrollArea, keyboard focus reveals the trigger and its focus ring with the minimum scrolling; a narrow viewport prioritizes the whole trigger. Pointer focus and unchanged rebuilds preserve user scrolling.
- Publish immutable item snapshots with unique IDs. Content builders take Theme and run once per mounting. Use Slots for styling; presentation edits preserve mounted content.
- Full uses a native matched indicator transition; Reduced/Off place it immediately. Default panel changes release local controls; KeepMounted retains hidden editors.

## API

```go
// Tabs binds a stable selected ID to immutable items. Content builders run once
// per mounting; KeepMounted retains hidden editors. App corrections are silent.
func Tabs[I ui.ListValue[TabItem], P TabsProps](t Theme, value *ui.Signal[string], items I, props P) ui.Element
```

### TabsOptions

```go
type TabsOptions struct {
	Label                            string
	Color                            Color
	Size                             Size
	Underline, Vertical, KeepMounted bool
	Content                          Optional[bool]
	ActivationMode                   ActivationMode
	OnChange                         func(string)
	Decoration
}
```

### TabItem

```go
type TabItem struct {
	ID, Label    string
	Icon         *ui.SVG
	Avatar       *AvatarOptions
	Badge        string
	BadgeOptions *BadgeOptions
	Disabled     bool
	Content      func(Theme)
	Decoration
}
```

### Related types

```go
type TabsProps interface {
	TabsOptions | func() TabsOptions
}
```

```go
type ActivationMode uint8

const (
	ActivationAutomatic ActivationMode = iota
	ActivationManual
)
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `BadgeOptions` → [badge.md](badge.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Tabs, Collapsible, and Accordion

##### Choose a component and its state

| Component | Bound state | Default behavior |
| --- | --- | --- |
| Tabs | `*ui.Signal[string]`, the current item ID | Pill style; only the current content is built. Underline and Vertical are available |
| Collapsible | `*ui.Signal[bool]`, expanded or not | Toggles on click, Enter, or Space; native reveal at Full |
| Accordion | `*ui.Signal[[]string]`, the expanded IDs | One open item at a time, which can be closed again; Multiple allows several |

Tabs, Breadcrumb, Stepper and Timeline accept immutable item slices, signals, memos or getters. Their items use unique nonempty IDs; never key them by labels or display order. Content builders take Theme and run once per mounting.

TabItem has ID, Label, Icon, Avatar, Badge, BadgeOptions, Disabled, Content, and Slots. Icon takes precedence over Avatar. Badge is a string (`"0"` is shown) with an SM Neutral Outline badge by default.

Tabs move with Left/Right or Up/Down depending on orientation, wrapping and skipping disabled items; Left and Right swap in RTL. If the current item is removed or disabled, the selection moves to the first available one. Each panel is a focusable tab panel named after its tab, so Tab enters the panel before its controls. In Accordion, native ↑↓, Home, and End move between enabled headers, stopping at either edge.

Collapsible takes `*ui.Signal[bool]`, Accordion takes `*ui.Signal[[]string]` plus immutable item slices/signals/getters. AccordionItem.Content is `func(Theme)`; per-item Slots replace UI. Single mode shows only the first open ID without rewriting application state.

Tabs.OnChange receives the new ID, Collapsible.OnChange a bool, and Accordion.OnChange nothing (read the ID signal). They fire only for user changes, not for app assignments or corrections. Accordion keeps IDs of items that are temporarily missing, so an item reopens if its ID returns.

Disabled on Collapsible, Accordion, or an AccordionItem affects only the headers. If content with focus closes or is removed, focus returns to an available header or tab. Collapsing content stops receiving input at once. For manual tab activation and Accordion's Collapsible option, see [Sliders, tabs, and accordions](slider.md).

##### Keeping hidden content mounted

By default only open content is built. Closing may release its local controls immediately; any native exit visuals are inert. Reopening builds fresh local state, so put durable drafts in application signals. `KeepMounted: true` keeps all bodies mounted but hidden: no layout, input or accessible focus, while their signal subscriptions remain alive. The content builder runs once per mounting. Changing KeepMounted while a body is open preserves its editor. `Content: nui.Set(false)` builds no tab panels at all. Never start I/O or submit anything from content callbacks.

Collapsible and Accordion use a basic native reveal at Full. Reduced and Off show or hide immediately; already departing native visuals may finish naturally. Exact height trajectories and durations are not part of the contract.

##### Appearance

In the pill style, the active tab uses its semantic color with inverted text (Neutral uses InvertedBackground). Underline, Nuxt UI's link style, draws a baseline with an indicator line at the bottom, or on the start side when vertical. Horizontal lists fill the width.

`Indicator` styles the active pill or line, a separate surface under the trigger's content; style the trigger itself through `Trigger`. `Trailing` styles the badge. At Full motion the indicator uses native matched movement and resizing; Reduced/Off place it immediately. Exact trajectories and intermediate label colors are not guaranteed. There are no leading or trailing list slots; put extra actions in a toolbar outside Tabs.

Accordion and Collapsible triggers have no hover background. TrailingIcon defaults to ChevronDown, and an AccordionItem's own icon takes precedence. Empty content creates no body. Nuxt UI's Collapsible takes an app-supplied trigger; Go's Label, Icon, and default header are native extensions.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| Tabs | Root, List, Trigger, Leading, Label, Trailing, Indicator, Body |

### Options and defaults

#### Common options by component › Sliders, tabs, and accordions (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Tabs | ActivationMode defaults to ActivationAutomatic; with ActivationManual, arrows only move focus and Enter or Space activates |

### Migrating to the run-once API

#### Components › Tabs and navigation

Tabs and Stepper take `(theme, selectedIDSignal, items, optionsOrGetter)`; Pagination takes `(theme, pageSignal, optionsOrGetter)`. Breadcrumb and Timeline take `(theme, items, optionsOrGetter)`. Publish immutable item slices/signals/memos/getters with stable IDs. Items use Decoration.Slots; Content callbacks take only Theme and build once per mounting.

Tabs keep native button activation and roving focus, with manual or automatic selection, named tab panels and Controls relationships. KeepMounted retains hidden editors. Full uses a native matched Indicator transition; Reduced/Off settle immediately. Global, instance and item Indicator slots apply to pill and underline variants; constant Trigger backgrounds still override the default pill surface. There is no library indicator timer or frame model.

Pagination quietly corrects pages after totals change. Stepper allows previous steps and the next step in Linear mode, with CanSelect evaluated on activation. Unknown step IDs remain unselected. Timeline OnSelect reports an action without changing Current/CurrentID. Native focus moves to a valid current header when mounted content disappears.

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| Tabs | Panels are named after their tab and linked from it with `Controls`; real screen reader output is unverified |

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
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value, Draft               *ui.Signal[string]
	Reversed, OverviewDisabled *ui.Signal[bool]
	Changes                    *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	tabItems := ui.NewMemoFunc(func() []nui.TabItem {
		var itemSlots nui.Slots
		items := []nui.TabItem{{ID: "overview", Label: "Overview", Disabled: app.OverviewDisabled.Get(), Content: func(inner nui.Theme) {
			ui.Text("Project overview")
			nui.Input(inner, app.Draft, nui.InputOptions{Label: "Tab draft"})
		}}, {ID: "settings", Label: "Settings", Decoration: nui.Decoration{Slots: itemSlots}, Content: func(nui.Theme) { ui.Text("Project settings") }}}
		if app.Reversed.Get() {
			slices.Reverse(items)
		}
		return items
	}, nil)
	nui.Tabs(theme, app.Value, tabItems, func() nui.TabsOptions {
		var parts nui.Slots
		mode := nui.ActivationAutomatic
		return nui.TabsOptions{Label: "Project tabs", Content: nui.Set(true), ActivationMode: mode, OnChange: func(string) { app.Changes.Set(app.Changes.Peek() + 1) }, Decoration: nui.Decoration{Slots: parts}}
	})
	nui.Button(theme, "Reverse tabs", nui.ButtonOptions{Variant: nui.Outline}).Style(s.AlignSelf(s.Start)).OnClick(func() { app.Reversed.Set(!app.Reversed.Peek()) })
	nui.Button(theme, "Toggle Overview disabled", nui.ButtonOptions{Variant: nui.Soft}).Style(s.AlignSelf(s.Start)).OnClick(func() { app.OverviewDisabled.Set(!app.OverviewDisabled.Peek()) })
	ui.Text(func() string { return fmt.Sprintf("Selected: %s · Changes: %d", app.Value.Get(), app.Changes.Get()) })
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("overview")
	app.Draft = ui.NewSignal("Retained tab draft")
	app.Reversed = ui.NewSignal(false)
	app.OverviewDisabled = ui.NewSignal(false)
	app.Changes = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Tabs · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
