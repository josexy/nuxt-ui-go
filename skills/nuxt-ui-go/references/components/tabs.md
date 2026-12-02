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
- Setting `Content: false` unmounts all panels even when `KeepMounted` is true.
- When both `Icon` and `Avatar` are provided on a tab, `Icon` takes precedence.
- In a ScrollArea, keyboard focus reveals the trigger and its focus ring with the minimum scrolling; a narrow viewport prioritizes the whole trigger. Pointer focus and unchanged rebuilds preserve user scrolling.

## API

```go
func Tabs(c *ui.Context, t Theme, value *string, items []TabItem, o TabsOptions) ui.Element
```

### TabsOptions

```go
type TabsOptions struct {
	Label                            string
	Color                            Color
	Size                             Size
	Underline, Vertical, KeepMounted bool
	Content                          Optional[bool] // Defaults to true.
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
	Content      func(*ui.Context, Theme)
	UI           Styles
}
```

### Related types

```go
type ActivationMode uint8

const (
	ActivationAutomatic ActivationMode = iota
	ActivationManual
)
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `BadgeOptions` → [badge.md](badge.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Styles` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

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
| Tabs | Root, List, Trigger, Leading, Label, Trailing, Indicator, Body |

### Options and defaults

#### Common options by component › Sliders, tabs, and accordions (excerpt)

| Component | Common options and behavior |
| --- | --- |
| Tabs | ActivationMode defaults to ActivationAutomatic; with ActivationManual, arrows only move focus and Enter or Space activates |

### Inputs, selection, and fields

#### State, themes, and events › Focus and callbacks (excerpt)

Focus moved by the keyboard or by a component scrolls the surrounding scroll containers as little as needed to show the target and its focus ring. If the viewport cannot fit the full ring, showing the control takes priority. This covers roving focus in Tabs and menus, Form focusing its first invalid field, and focus returning to a trigger when an overlay closes. A pointer press focuses a control without scrolling, and unchanged rebuilds preserve the user's scroll position. To move focus from app code without scrolling, pass `ui.FocusOptions` to the element's Focus:

```go
cell := ui.Box(c.Key(id)).Focusable()
if app.restoreFocus == id {
	cell.Focus(ui.FocusOptions{PreventScroll: true})
}
```

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| Tabs | Panels are named after their tab and linked from it with `Controls`; real screen reader output is unverified |

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Value, Draft               string
	Reversed, OverviewDisabled bool
	Changes                    int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var itemUI nui.Styles

	var parts nui.Styles

	mode := nui.ActivationAutomatic

	items := []nui.TabItem{{ID: "overview", Label: "Overview", Disabled: s.OverviewDisabled, Content: func(c *ui.Context, t nui.Theme) {
		ui.Text(c, "Project overview")
		nui.Input(c.Key("draft"), t, &s.Draft, nui.InputOptions{Label: "Tab draft"})
	}}, {ID: "settings", Label: "Settings", UI: itemUI, Content: func(c *ui.Context, t nui.Theme) { ui.Text(c, "Project settings") }}}
	if s.Reversed {
		slices.Reverse(items)
	}
	nui.Tabs(c.Key("tabs"), t, &s.Value, items, nui.TabsOptions{Label: "Project tabs", Content: nui.Set(true), ActivationMode: mode, OnChange: func(string) { s.Changes++ }, Decoration: nui.Decoration{UI: parts}})
	nui.Button(c.Key("reverse"), t, "Reverse tabs", nui.ButtonOptions{Variant: nui.Outline}).AlignSelf(ui.Start).KeepFocus().OnClick(func() { s.Reversed = !s.Reversed })
	nui.Button(c.Key("disable-overview"), t, "Toggle Overview disabled", nui.ButtonOptions{Variant: nui.Soft}).AlignSelf(ui.Start).KeepFocus().OnClick(func() { s.OverviewDisabled = !s.OverviewDisabled })
	ui.Textf(c, "Selected: %s · Changes: %d", s.Value, s.Changes)
}

func main() {
	s := &example{}

	s.Draft = "Retained tab draft"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Tabs · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
