<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Collapsible

Expand or collapse a single content section on demand.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Collapsible`
- Types: `CollapsibleOptions`
- Theme key: `nui.ComponentCollapsible` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind a persistent `*bool` for the open state and build the body inside the callback. `Disabled` locks only the trigger heading—an already open body stays interactive. `KeepMounted` keeps local widget state while collapsed.

## Things to know

- `Label`, `Icon`, `TrailingIcon`, and the built-in trigger appearance are Go-native extensions.
- `KeepMounted: true` still runs the body callback while hidden; closing content ignores input immediately, and external state updates do not emit `OnChange`.

## API

```go
func Collapsible(c *ui.Context, t Theme, open *bool, o CollapsibleOptions, content func(Theme)) ui.Element
```

### CollapsibleOptions

```go
type CollapsibleOptions struct {
	Label                 string
	Icon                  *ui.SVG
	TrailingIcon          *ui.SVG
	Disabled, KeepMounted bool
	OnChange              func(bool)
	Decoration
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
| Tabs | `*string`, the current item ID | Pill style; only the current content is built. Underline and Vertical are available |
| Collapsible | `*bool`, expanded or not | Toggles on click, Enter, or Space; animates over 200 ms |
| Accordion | `*[]string`, the expanded IDs | One open item at a time, which can be closed again; Multiple allows several |

TabItem has ID, Label, Icon, Avatar, Badge, BadgeOptions, Disabled, Content, and UI. Icon takes precedence over Avatar. Badge is a string (`"0"` is shown) with an SM Neutral Outline badge by default.

Tabs move with Left/Right or Up/Down depending on orientation, wrapping and skipping disabled items; Left and Right swap in RTL. If the current item is removed or disabled, the selection moves to the first available one. Each panel is a focusable tab panel named after its tab, so Tab enters the panel before its controls. In Accordion, ↑↓, Home, and End move between headers.

Tabs.OnChange receives the new ID, Collapsible.OnChange a bool, and Accordion.OnChange nothing (read the ID list). They fire only for user changes, not for app assignments or corrections. Accordion keeps IDs of items that are temporarily missing, so an item reopens if its ID returns.

Disabled on Collapsible, Accordion, or an AccordionItem affects only the headers. If content with focus closes or is removed, focus returns to an available header or tab. Collapsing content stops receiving input at once. For manual tab activation and Accordion's Collapsible option, see [Sliders, tabs, and accordions](slider.md).

##### Keeping hidden content mounted

By default only the active tab's content is built, and collapsed content unmounts after its animation, which loses local editor state such as selection and undo history. `KeepMounted: true` keeps all content mounted but hidden: hidden content takes no part in layout or focus, but its callbacks still run. `Content: nui.Set(false)` builds no tab panels at all. Never start I/O or submit anything from content callbacks.

Under reduced motion, height changes complete at once. The default animation uses MyGo's 200 ms interpolation rather than Nuxt UI's CSS animation.

##### Appearance

In the pill style, the active tab uses its semantic color with inverted text (Neutral uses InvertedBackground). Underline, Nuxt UI's link style, draws a baseline with an indicator line at the bottom, or on the start side when vertical. Horizontal lists fill the width.

`Indicator` styles the active pill or line, a separate surface under the trigger's content; style the trigger itself through `Trigger`. `Trailing` styles the badge. At Full motion the indicator slides between triggers over 200 ms, with the labels changing color in step; otherwise it moves at once. There are no leading or trailing list slots; put extra actions in a toolbar outside Tabs.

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

`NavigationState.Expanded` holds the vertical expansion state; DefaultOpen only initializes new nodes. `Single: true` allows one open branch per level, and with it `Collapsible: false` keeps the current branch open. OnExpandedChange reports user changes. Vertical children expand over 200 ms at Full, as Collapsible does, and their chevron turns.

#### NavigationMenu and Sidebar › Toggles, side, and callbacks (excerpt)

| Option | Default behavior |
| --- | --- |
| Collapsible | true; false stops the user from collapsing it |

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Under reduced motion, from the system or `Theme.Motion.Reduce`, components stop moving, scaling, sliding, and rotating, and keep fades, color transitions, spinners, and the Skeleton pulse, as Nuxt UI and MyGo do (see [Motion levels](app.md)). Accordion and Collapsible open at once there, where Nuxt UI keeps their height animation. `AppConfig.DisableAnimations` turns nui's animation off; MyGo's scroll glide and caret blink stop only if the app also calls `c.DisableAnimations()`.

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
	Open             bool
	Draft            string
	Actions, Changes int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	local := t
	local.Motion.Reduce = local.Motion.Reduce || false
	var leading *ui.SVG

	leading = lucide.Settings()

	nui.Collapsible(c.Key("collapsible"), local, &s.Open, nui.CollapsibleOptions{Label: "Advanced settings", Icon: leading, OnChange: func(bool) { s.Changes++ }}, func(inner nui.Theme) {
		nui.Input(c, inner, &s.Draft, nui.InputOptions{Label: "Disclosure draft"}).FillWidth()
		nui.Button(c, inner, "Body action", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Actions++ })
	})
	nui.Button(c, t, "Toggle open externally", nui.ButtonOptions{Variant: nui.Outline}).KeepFocus().OnClick(func() { s.Open = !s.Open })
	ui.Textf(c, "Open: %t · Changes: %d · Actions: %d", s.Open, s.Changes, s.Actions)
}

func main() {
	s := &example{}

	s.Open = true
	s.Draft = "Retained disclosure draft"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Collapsible · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
