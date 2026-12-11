<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Collapsible

Expand or collapse a single content section on demand.

- Category: Overlays and navigation
- Functions: `Collapsible`
- Types: `CollapsibleOptions`
- Theme key: `nui.ComponentCollapsible` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind a persistent `*ui.Signal[bool]` for the open state and build the body inside the callback. `Disabled` locks only the trigger heading—an already open body stays interactive. `KeepMounted` keeps local widget state while collapsed.

## Things to know

- Content runs once when mounted. Default closing releases local controls; native exit visuals are inert.
- KeepMounted retains hidden bodies and native editor history while excluding them from layout, focus and clicks. Changing this option while open keeps the body.
- Disabled affects the heading only. Application writes are silent. Full uses native reveal; Reduced/Off show the target immediately.

## API

```go
// Collapsible binds expansion to open. Content runs once per mounting; keep
// durable values in signals, or use KeepMounted to retain hidden local editors.
func Collapsible[P CollapsibleProps](t Theme, open *ui.Signal[bool], props P, content func(Theme)) ui.Element
```

### CollapsibleOptions

```go
type CollapsibleOptions struct {
	Label                 string
	Icon, TrailingIcon    *ui.SVG
	Disabled, KeepMounted bool
	OnChange              func(bool)
	Decoration
}
```

### Related types

```go
type CollapsibleProps interface {
	CollapsibleOptions | func() CollapsibleOptions
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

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
| Collapsible | Root, Trigger, Leading, Label, Trailing, Body |

### Options and defaults

#### Common options by component › Sliders, tabs, and accordions (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Collapsible / Accordion | Disabled affects only headers. KeepMounted (false) keeps hidden content mounted |

### Advanced interaction, charts, and layout

#### NavigationMenu and Sidebar › What navigation and layout each handle (excerpt)

The expanded set holds vertical state. DefaultOpen only initializes IDs newly introduced to this mounted instance; updating an existing node does not reopen it. `Single: true` allows one open branch per level, and with it `Collapsible: false` keeps the current branch open. OnExpandedChange reports sorted IDs after user changes. Initialization, app writes and removed-ID pruning are silent. Full uses the native collapse and chevron transitions; Reduced/Off immediately settle height and arrow orientation, while native color feedback can still fade under Reduced. Collapsing, switching to compact mode, and removing focused nodes restore focus to a surviving parent or first available root item. Native vertical focus groups wrap Up/Down; horizontal Left/Right clamp at the ends. Home/End and writing direction are supported.

#### NavigationMenu and Sidebar › Toggles, side, and callbacks (excerpt)

| Option | Default behavior |
| --- | --- |
| Collapsible | true; false stops the user from collapsing it |

### Migrating to the run-once API

#### Components › Collapsible and Accordion

Call `Collapsible(theme, openSignal, optionsOrGetter, func(Theme))` and `Accordion(theme, openIDsSignal, items, optionsOrGetter)`. Open IDs use `*ui.Signal[[]string]`; immutable items may be a slice, signal, memo or getter. IDs keep mounted rows stable. AccordionItem.Content takes only Theme and runs once per mounting; UI/Style become Slots. Native heading navigation stops at the edges.

Default closing releases body controls while native exit visuals remain inert. KeepMounted retains hidden editors and undo history; changing it while open preserves the body. Program writes are silent. Single mode renders the first open ID without normalizing the application signal; a user opening another item replaces that list. Temporarily missing IDs remain in the application signal.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Under reduced motion, from the system or `Theme.Motion.Reduce`, components stop moving, scaling, sliding, and rotating, and keep fades, color transitions, spinners, and the Skeleton pulse, as Nuxt UI and MyGo do (see [Motion levels](app.md)). Accordion and Collapsible open at once there, where Nuxt UI keeps their height animation. `AppConfig.DisableAnimations` turns nui's animation off; MyGo's scroll glide and caret blink stop only if the app also calls `c.DisableAnimations()`.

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
	Open             *ui.Signal[bool]
	Draft            *ui.Signal[string]
	Actions, Changes *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	local := theme.Derive(func(tk nui.Tokens) nui.Tokens { return tk })
	nui.Collapsible(local, app.Open, func() nui.CollapsibleOptions {
		var leading *ui.SVG
		leading = lucide.Settings()
		return nui.CollapsibleOptions{Label: "Advanced settings", Icon: leading, OnChange: func(bool) { app.Changes.Set(app.Changes.Peek() + 1) }}
	}, func(inner nui.Theme) {
		nui.Input(inner, app.Draft, nui.InputOptions{Label: "Disclosure draft"}).Style(s.Width(s.Fill))
		nui.Button(inner, "Body action", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Actions.Set(app.Actions.Peek() + 1) })
	})
	nui.Button(theme, "Toggle open externally", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Open.Set(!app.Open.Peek()) })
	ui.Text(func() string {
		return fmt.Sprintf("Open: %t · Changes: %d · Actions: %d", app.Open.Get(), app.Changes.Get(), app.Actions.Get())
	})
}

func main() {
	app := &model{}
	app.Open = ui.NewSignal(true)
	app.Draft = ui.NewSignal("Retained disclosure draft")
	app.Actions = ui.NewSignal(0)
	app.Changes = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Collapsible · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
