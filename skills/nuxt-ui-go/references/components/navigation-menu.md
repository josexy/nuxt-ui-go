<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# NavigationMenu

Render primary app navigation and submenus in horizontal, vertical, or compact layouts.

- Category: Advanced interaction and layout
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `NavigationMenu`
- Types: `NavigationOptions`, `NavigationItem`, `NavigationState`, `NavigationEvent`
- Theme key: `nui.ComponentNavigationMenu` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Track the active destination by ID and vertical expansion in `NavigationState.Expanded`. Handle page changes in `OnNavigate` (leaf `OnSelect` can call `PreventDefault` to cancel). Parent items expand children; URLs are not resolved automatically.

## Things to know

- Defaults to horizontal, `Primary`, and `Soft` (pill). `Compact` applies to vertical navigation only, with `Tooltip` and `Popover` enabled by default.
- `Single` limits sibling expansion and `Collapsible` applies only in `Single` mode; external `Expanded` edits are silent.
- Horizontal submenus use native `DropdownMenu` rather than a shared mega-menu viewport or automatic route matching.

## API

```go
// NavigationMenu leaves routing to OnNavigate. IDs are unique across the whole tree.
func NavigationMenu(c *ui.Context, t Theme, active *string, s *NavigationState, items []NavigationItem, o NavigationOptions) ui.Element
```

### NavigationOptions

```go
type NavigationOptions struct {
	Label                 string
	Vertical, Compact     bool
	Color, HighlightColor Color
	// Soft is the pill appearance; LinkVariant omits its active background.
	Variant                     Variant
	Highlight, Disabled, Single bool
	Collapsible                 Optional[bool]
	TrailingIcon                *ui.SVG
	// Tooltip and Popover default to true for compact vertical navigation.
	Tooltip, Popover Optional[bool]
	TooltipOptions   *TooltipOptions
	PopoverOptions   *PopoverOptions
	// PopupPlacement defaults to the reading direction's trailing side.
	PopupPlacement   Optional[Placement]
	OnNavigate       func(string)
	OnSelect         func(*NavigationEvent)
	OnExpandedChange func([]string)
	Decoration
}
```

### NavigationItem

```go
type NavigationItem struct {
	ID, Label, Description, Group  string
	Icon                           *ui.SVG
	Avatar                         *AvatarOptions
	Badge                          string
	BadgeOptions                   *BadgeOptions
	Chip                           *ChipOptions
	TrailingIcon                   *ui.SVG
	Active, DefaultOpen, LabelOnly bool
	Tooltip, Popover               Optional[bool]
	TooltipOptions                 *TooltipOptions
	PopoverOptions                 *PopoverOptions
	Disabled                       bool
	Children                       []NavigationItem
	OnSelect                       func(*NavigationEvent)
	Decoration
}
```

### NavigationState

```go
type NavigationState struct {
	Expanded map[string]bool
	// contains filtered or unexported fields
}
```

### NavigationEvent

```go
type NavigationEvent struct {
	ID string
	// contains filtered or unexported fields
}

func (e *NavigationEvent) PreventDefault()
```

### Related types

```go
type Placement uint8

const (
	BottomStart Placement = iota
	BottomEnd
	TopStart
	TopEnd
	RightStart
	LeftStart
	BottomCenter
	TopCenter
	RightCenter
	RightEnd
	LeftCenter
	LeftEnd
)
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `BadgeOptions` → [badge.md](badge.md), `ChipOptions` → [chip.md](chip.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `PopoverOptions` → [popover.md](popover.md), `Theme` → [theme.md](theme.md), `TooltipOptions` → [tooltip.md](tooltip.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### NavigationMenu and Sidebar

##### What navigation and layout each handle

NavigationMenu displays navigation items; Sidebar provides the frame: title, description, actions, a scrolling body, a footer, and a collapse button. Your app stores the active ID and switches pages in `OnNavigate(id)`; the components parse no URLs.

NavigationItem has a unique ID, text, an icon or avatar, a badge, a status dot, styles, and Children. A parent expands its children instead of navigating. A leaf's OnSelect can PreventDefault navigation; otherwise OnNavigate fires once.

| Mode | How children are shown |
| --- | --- |
| Horizontal | A native menu per item, with Escape and focus restoration |
| Vertical | Levels expand in place; arrows, Home, End, and Tab navigate |
| Vertical compact | Items with an icon or avatar hide their text but keep their accessible names. The host sets the width |

The defaults are Primary and Soft (pill); LinkVariant gives the link style. Highlight adds an active indicator line. An active descendant emphasizes its ancestors. In compact mode, tooltips and side popovers are on by default; turn them off with `Tooltip: nui.Set(false)` or `Popover: nui.Set(false)`, and move the popovers with PopupPlacement.

`NavigationState.Expanded` holds the vertical expansion state; DefaultOpen only initializes new nodes. `Single: true` allows one open branch per level, and with it `Collapsible: false` keeps the current branch open. OnExpandedChange reports user changes. Vertical children expand over 200 ms at Full, as Collapsible does, and their chevron turns.

Horizontal menus have no shared mega-menu viewport, route matching, or sliding indicator.

##### Toggles, side, and callbacks

| Option | Default behavior |
| --- | --- |
| Collapsible | true; false stops the user from collapsing it |
| Toggle | true; false hides the built-in button so you can provide your own |
| Disabled | Disables built-in interaction |
| Side | `nui.Set(nui.SideLeft)`: the start side in the reading direction. SideRight is the end side |

In RTL, the border, button icon, handle, and overlay all flip; you still place a right-side sidebar after the main content. OnResize, OnCollapsedChange, and OnOpenChange fire only for user actions and automatic closes, not for app changes.

##### Content regions and narrow windows

HeaderContent, FooterContent, and ToggleContent receive a `SidebarScope` with Collapsed, Open, and Mobile, and can call Collapse(bool) and SetOpen(bool). HeaderContent replaces the default title and description, and takes precedence over the older Header and Footer callbacks. Actions builds an action area when the sidebar is expanded or shown in a narrow window. Content must adapt to the compact width itself.

With `Breakpoint: nui.Set(float32(900))`, windows narrower than 900 DIP hide the sidebar and show an open button; unset or 0 always uses the desktop layout.

| Narrow-window Mode | Presentation |
| --- | --- |
| SidebarSlideover (default) | Opens from the side |
| SidebarModal | A full-screen modal |
| SidebarDrawer | A bottom sheet at 85% of the window height |

The overlay is built expanded and behaves like the matching component. NavigationKey takes the current page ID; when it changes, the overlay closes unless `AutoClose` is false. Keep calling Sidebar while it is closed. If focused content disappears, focus goes to ReturnFocus, or else to a visible built-in button or handle; if you hide all of those, provide an external button and ReturnFocus.

```go
// state stores Collapsed bool, Sidebar nui.SidebarState,
// Active string, and Navigation nui.NavigationState.
nui.Sidebar(c.Key("workspace-sidebar"), theme, &state.Collapsed,
    nui.SidebarOptions{
        Title: "Workspace",
        State: &state.Sidebar,
        Resizable: true,
        Breakpoint: nui.Set(float32(900)),
        NavigationKey: state.Active,
        FooterContent: func(c *ui.Context, t nui.Theme, scope nui.SidebarScope) {
            label := "Account"
            if scope.Collapsed {
                label = ""
            }
            nui.Button(c, t, label, nui.ButtonOptions{
                Leading: lucide.User(),
                AccessibleLabel: "Account",
                Variant: nui.Ghost,
                Color: nui.Neutral,
            })
        },
    }, func(c *ui.Context, t nui.Theme, compact bool) {
        nui.NavigationMenu(c.Key("navigation"), t, &state.Active,
            &state.Navigation, items,
            nui.NavigationOptions{Vertical: true, Compact: compact})
    })
```

Crossing the breakpoint rebuilds the controls: your model is kept, but local scroll state inside controls is not. MyGo has no navigation or complementary landmark role, so NavigationMenu uses the Group role and Sidebar is not a landmark.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| NavigationMenu | NavigationState, active ID `*string` | Root, List, Panel, Body, Label, Item, ItemLeadingSlot, ItemLabelSlot, Description, ItemTrailingSlot, Indicator |

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| NavigationMenu / Sidebar | Icon navigation, tooltips, child popovers, resizing, and an overlay below a width breakpoint. Horizontal menus open one native popup per item, without Nuxt UI's shared viewport animation. Routing and persistence are up to your app |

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
	Active, Result      string
	Navigation          nui.NavigationState
	Items               []nui.NavigationItem
	Protect             bool
	Actions, Expansions int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	s.Protect = true
	direction := ui.LeftToRight

	frame := ui.Column(c.Key("direction")).Direction(direction)

	frame.Children(func() {
		nui.NavigationMenu(c.Key("navigation"), t, &s.Active, &s.Navigation, s.Items, nui.NavigationOptions{Label: "Workspace", Variant: nui.Soft, Collapsible: nui.Set(true), Tooltip: nui.Set(true), Popover: nui.Set(true), OnNavigate: func(id string) { s.Actions++; s.Result = "Opened " + id }, OnExpandedChange: func([]string) { s.Expansions++ }})
	})
	nui.Button(c.Key("collapse"), t, "Collapse Settings externally", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
		if s.Navigation.Expanded != nil {
			s.Navigation.Expanded["settings"] = false
		}
	})
	ui.Textf(c, "Active: %s", s.Active)
	ui.Textf(c, "Actions: %d · Expansion changes: %d", s.Actions, s.Expansions)
	ui.Text(c, s.Result)
}

func main() {
	s := &example{}

	s.Active = "home"
	s.Result = "Ready"
	s.Items = []nui.NavigationItem{
		{ID: "home", Label: "Overview", Icon: lucide.House(), Group: "Workspace", Badge: "4"},
		{ID: "projects", Label: "Projects", Icon: lucide.Folder(), Chip: &nui.ChipOptions{Color: nui.Success, Inset: true}},
		{ID: "settings", Label: "Settings", Icon: lucide.Settings(), DefaultOpen: true, Children: []nui.NavigationItem{
			{ID: "members", Label: "Members", Description: "Invite people and assign permissions", Avatar: &nui.AvatarOptions{Text: "LC", Alt: "Lin Chen"}},
			{ID: "protected", Label: "Protected destination", Icon: lucide.Lock(), OnSelect: func(e *nui.NavigationEvent) {
				if s.Protect {
					e.PreventDefault()
					s.Result = "Navigation prevented"
				}
			}},
			{ID: "disabled", Label: "Unavailable destination", Disabled: true},
		}},
		{ID: "help-label", Label: "Help section", LabelOnly: true},
		{ID: "help", Label: "Help center", Icon: lucide.Info(), Tooltip: nui.Set(true), Children: []nui.NavigationItem{{ID: "quickstart", Label: "Quickstart guide"}, {ID: "releases", Label: "Release notes"}}, Decoration: nui.Decoration{UI: nui.Styles{nui.ItemLabelSlot: {Weight: nui.Set(600)}}}},
	}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "NavigationMenu · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
