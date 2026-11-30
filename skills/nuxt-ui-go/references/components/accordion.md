<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Accordion

Organize multiple collapsible sections in single- or multi-open mode.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Accordion`
- Types: `AccordionOptions`, `AccordionItem`
- Theme key: `nui.ComponentAccordion` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Give each section a unique `ID` and store open IDs in a `*[]string`. Single-open mode is the default (`Multiple: false`); set `Collapsible: false` to keep one section open at all times.

## Things to know

- Use Up/Down, `Home`, and `End` to move between enabled headings.
- `Disabled` affects headings only; per-item `TrailingIcon` and `UI` override component defaults.
- `KeepMounted: true` continues building hidden bodies; reduced motion switches immediately.

## API

```go
func Accordion(c *ui.Context, t Theme, open *[]string, items []AccordionItem, o AccordionOptions) ui.Element
```

### AccordionOptions

```go
type AccordionOptions struct {
	Multiple, Disabled, KeepMounted bool
	TrailingIcon                    *ui.SVG
	Collapsible                     Optional[bool]
	OnChange                        func()
	Decoration
}
```

### AccordionItem

```go
type AccordionItem struct {
	ID, Label    string
	Icon         *ui.SVG
	TrailingIcon *ui.SVG
	Disabled     bool
	Content      func(*ui.Context, Theme)
	UI           Styles
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Styles` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### Shared conventions › Open state and stable IDs (excerpt)

Item IDs must be non-empty and unique, or the component panics: within their list for Tabs, Accordion, Breadcrumb, Stepper, and Timeline, and across the whole tree for menus. Labels can repeat. Required state pointers must not be nil, except Banner's, where nil means "always shown".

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
| Accordion | Root, Item, Header, Trigger, Leading, Label, Trailing, Body |

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Listbox / Accordion | HighlightOnHover=true / Collapsible=true |

#### Common options by component › Sliders, tabs, and accordions (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Accordion | Collapsible defaults to true; false in single mode stops the open item from closing on a second click. Multiple ignores it |
| Collapsible / Accordion | Disabled affects only headers. KeepMounted (false) keeps hidden content mounted |

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

Under reduced motion, from the system or `Theme.Motion.Reduce`, components stop moving, scaling, sliding, and rotating, and keep fades, color transitions, spinners, and the Skeleton pulse, as Nuxt UI and MyGo do (see [Motion levels](app.md)). Accordion and Collapsible open at once there, where Nuxt UI keeps their height animation. `AppConfig.DisableAnimations` turns nui's animation off; MyGo's scroll glide and caret blink stop only if the app also calls `c.DisableAnimations()`.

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
	Open             []string
	Draft            string
	Reversed         bool
	Changes, Actions int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	local := t
	local.Motion.Reduce = local.Motion.Reduce || false

	var itemUI nui.Styles

	items := []nui.AccordionItem{
		{ID: "install", Label: "Installation", Icon: lucide.Settings(), UI: itemUI, Content: func(c *ui.Context, inner nui.Theme) {
			nui.Input(c, inner, &s.Draft, nui.InputOptions{Label: "Accordion draft"}).FillWidth()
			nui.Button(c, inner, "Body action", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Actions++ })
		}},
		{ID: "usage", Label: "Usage", Content: func(c *ui.Context, inner nui.Theme) { ui.Text(c, "Create a window and pass a theme to components.") }},
		{ID: "empty", Label: "Heading without content"},
	}
	if s.Reversed {
		slices.Reverse(items)
	}
	nui.Accordion(c.Key("accordion"), local, &s.Open, items, nui.AccordionOptions{OnChange: func() { s.Changes++ }})
	nui.Button(c, t, "Reverse sections", nui.ButtonOptions{Variant: nui.Outline}).KeepFocus().OnClick(func() { s.Reversed = !s.Reversed })
	nui.Button(c, t, "Toggle installation externally", nui.ButtonOptions{Variant: nui.Outline}).KeepFocus().OnClick(func() {
		if slices.Contains(s.Open, "install") {
			s.Open = slices.DeleteFunc(s.Open, func(id string) bool { return id == "install" })
		} else {
			s.Open = []string{"install"}
		}
	})
	ui.Textf(c, "Open IDs: %v · Changes: %d · Actions: %d", s.Open, s.Changes, s.Actions)
}

func main() {
	s := &example{}

	s.Open = []string{"install"}
	s.Draft = "Retained accordion draft"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Accordion · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
