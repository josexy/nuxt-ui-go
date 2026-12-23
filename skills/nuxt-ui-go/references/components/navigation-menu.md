<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# NavigationMenu

Render primary app navigation and submenus in horizontal, vertical, or compact layouts.

- Category: Advanced interaction and layout
- Functions: `NavigationMenu`
- Types: `NavigationOptions`, `NavigationItem`, `NavigationEvent`
- Theme key: `nui.ComponentNavigationMenu` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`NavigationMenu(theme, active, expanded, items, options)` takes an active-ID signal, expansion set and immutable navigation snapshots. A nil expanded set is instance-local. IDs are unique across the tree; labels and order may change. The application handles destinations.

Compact side panels pass outside presses through by default. Enable `SwallowOutside` in the menu or item `PopoverOptions` for the next opening. Supplying these options replaces all compact panel defaults.

## Things to know

- Expansion uses ui.Set[string]. DefaultOpen initializes new IDs. Single keeps one open sibling per level. Initialization and app writes are silent.
- Horizontal menus include LabelOnly headings. Compact submenus use 4 DIP of padding at default density. Use the `Panel` slot to adjust it. In compact mode PopoverOptions replaces all defaults. Item options take precedence and PopupPlacement overrides placement.
- Full uses native Collapse and chevron transitions; Reduced/Off settle immediately. Collapsing or changing mode returns child focus to the surviving parent button.
- There is no route matching, shared mega-menu viewport or sliding active indicator.

## API

```go
// NavigationMenu leaves routing to the application. active is the current ID;
// expanded holds vertical branches (nil gives the instance its own set).
// Popups and focus live only as long as their mounted instance.
func NavigationMenu[I ui.ListValue[NavigationItem], P NavigationProps](t Theme, active *ui.Signal[string], expanded *ui.Set[string], items I, props P) ui.Element
```

### NavigationOptions

```go
type NavigationOptions struct {
	Label                       string
	Vertical, Compact           bool
	Color, HighlightColor       Color
	Variant                     Variant
	Highlight, Disabled, Single bool
	Collapsible                 Optional[bool]
	TrailingIcon                *ui.SVG
	Tooltip, Popover            Optional[bool]
	TooltipOptions              *TooltipOptions
	// PopoverOptions replaces the compact menu defaults, including zero fields.
	PopoverOptions   *PopoverOptions
	PopupPlacement   Optional[Placement]
	OnNavigate       func(string)
	OnSelect         func(*NavigationEvent)
	OnExpandedChange func([]string)
	Decoration
}
```

### NavigationItem

```go
// NavigationItem is immutable application data. IDs are unique across the tree.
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
type NavigationProps interface {
	NavigationOptions | func() NavigationOptions
}
```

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

`NavigationMenu(theme, active, expanded, items, options)` binds the active ID to `*ui.Signal[string]` and vertical expansion to `*ui.Set[string]` (nil uses instance-local expansion). It accepts immutable item snapshots, signals or getters and Options values/getters. Sidebar provides the frame: title, description, actions, a scrolling body, a footer, and a collapse button. Your app stores the active ID and switches pages in `OnNavigate(id)`; the components parse no URLs.

NavigationItem has a unique ID, text, an icon or avatar, a badge, a status dot, styles, and Children. `LabelOnly` adds a non-interactive heading in horizontal menus and expanded vertical navigation. A parent expands its children instead of navigating. A leaf's OnSelect can PreventDefault navigation; otherwise OnNavigate fires once.

| Mode | How children are shown |
| --- | --- |
| Horizontal | A native menu per item, with Escape and focus restoration |
| Vertical | Levels expand in place; arrows, Home, End, and Tab navigate |
| Vertical compact | Items with an icon or avatar hide their text but keep their accessible names. The host sets the width |

The defaults are Primary and Soft (pill); LinkVariant gives the link style. Highlight adds an active indicator line. An active descendant emphasizes its ancestors. In compact mode, tooltips and side popovers are on by default; turn them off with `Tooltip: nui.Set(false)` or `Popover: nui.Set(false)`, and move the popovers with PopupPlacement.

The expanded set holds vertical state. DefaultOpen only initializes IDs newly introduced to this mounted instance; updating an existing node does not reopen it. `Single: true` allows one open branch per level, and with it `Collapsible: false` keeps the current branch open. OnExpandedChange reports sorted IDs after user changes. Initialization, app writes and removed-ID pruning are silent. Full uses the native collapse and chevron transitions; Reduced/Off immediately settle height and arrow orientation, while native color feedback can still fade under Reduced. Collapsing, switching to compact mode, and removing focused nodes restore focus to a surviving parent or first available root item. Native vertical focus groups wrap Up/Down; horizontal Left/Right clamp at the ends. Home/End and writing direction are supported.

Horizontal children reuse DropdownMenu, including native focus restoration and disabled behavior. Compact panels reuse Popover and sample placement on opening. They use the same 4 DIP padding as DropdownMenu at default density. Override the `Panel` slot on NavigationMenu to adjust this inset without changing the distance from the trigger. Clicking into a compact panel or selecting a destination moves focus without an outline. Keyboard navigation shows the outline.

Non-nil `PopoverOptions` replace the compact defaults in full, including zero delays and click mode. Item options override menu options. `PopupPlacement` takes precedence over both. Enable `PopoverOptions.SwallowOutside` to consume outside presses in compact panels. Tooltip timing and placement are native. A successfully activated leaf, including the current destination, emits one OnNavigate after its cancellable OnSelect. App assignments and presentation changes are silent. There is no shared mega-menu viewport, route matching or sliding indicator.

##### Toggles, side, and callbacks

| Option | Default behavior |
| --- | --- |
| Collapsible | true; false stops the user from collapsing it |
| Toggle | true; false hides the built-in button so you can provide your own |
| Disabled | Disables built-in interaction |
| Side | `nui.Set(nui.SideLeft)`: the start side in the reading direction. SideRight is the end side |

In RTL, the border, button icon, handle, and overlay all flip. Place a trailing sidebar after the main content, or use `s.Order` to change sides without replacing its editors. OnResize, OnCollapsedChange, and OnOpenChange fire only for user actions and automatic closes, not for app changes.

##### Content regions and narrow windows

HeaderContent, FooterContent, and ToggleContent receive a `SidebarScope` with tracked Collapsed(), Open(), and Mobile() getters, and can call Collapse(bool) and SetOpen(bool). HeaderContent replaces the default title and description and takes precedence over Header; FooterContent takes precedence over Footer. Actions builds an action area when the sidebar is expanded or shown in a narrow window. Builders run once while mounted; read scope getters in bindings or Show. Content must adapt to the compact width itself.

With `Breakpoint: nui.Set(float32(900))`, windows narrower than 900 DIP hide the sidebar and show an open button; unset or 0 always uses the desktop layout.

| Narrow-window Mode | Presentation |
| --- | --- |
| SidebarSlideover (default) | Opens from the side |
| SidebarModal | A full-screen modal |
| SidebarDrawer | A bottom sheet at 85% of the window height |

The overlay is built expanded and behaves like the matching component. NavigationKey takes the current page ID; when it changes, the overlay closes unless `AutoClose` is false. Keep Sidebar mounted while it is closed. If focused content disappears, focus goes to ReturnFocus, or else to a visible built-in button or handle; if you hide all of those, provide an external button and ReturnFocus.

```go
// Store these signals in the application model, outside the view.
collapsed := ui.NewSignal(false)
sidebar := nui.NewSidebarState()
active := ui.NewSignal("overview")
expanded := ui.NewSet[string]()

// Inside the view:
nui.Sidebar(theme, collapsed, func() nui.SidebarOptions {
    return nui.SidebarOptions{
        Title: "Workspace", State: sidebar, Resizable: true,
        Breakpoint: nui.Set(float32(900)), NavigationKey: active.Get(),
        FooterContent: func(t nui.Theme, scope nui.SidebarScope) {
            nui.Button(t, func() string {
                if scope.Collapsed() { return "" }
                return "Account"
            }, nui.ButtonOptions{
                Leading: lucide.User(), AccessibleLabel: "Account",
                Variant: nui.Ghost, Color: nui.Neutral,
            })
        },
    }
}, func(t nui.Theme, compact func() bool) {
    nui.NavigationMenu(t, active, expanded, items, func() nui.NavigationOptions {
        return nui.NavigationOptions{Vertical: true, Compact: compact()}
    })
})
```

Crossing the breakpoint, switching overlay mode, or collapsing to zero width can unmount controls. Application signals preserve drafts; local selection and scroll position are not retained across these unmounts. Ordinary size, theme and side changes keep the mounted editors. NavigationMenu uses the native navigation role and Sidebar the complementary role. ReturnFocus points to a live element owned by the same window; do not store it in a shared application model.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| NavigationMenu | active-ID signal, expanded-ID set, immutable items | Root, List, Panel, Body, Label, Item, ItemLeadingSlot, ItemLabelSlot, Description, ItemTrailingSlot, Indicator |

#### Examples (excerpt)

Each window owns its models; changing pages preserves drafts and selections while closing transient overlays and canceling page-owned work. A single window-owned Toast viewport follows the Toast example's controls and returns to defaults on other pages.

### Overlays, menus, and navigation

#### DropdownMenu and ContextMenu › Items, style and size (excerpt)

Rows use the [option style](select.md). The native virtual list uses a width measured from a bounded prefix of descriptors and the highlighted offscreen target, with a 128 DIP minimum; custom content should set Width or its Panel slot. Height fits measured rows, including custom Build content and headings, up to MaxHeight (320 DIP by default) and the available window space. Filtering or resizing custom content updates the height in place; longer lists scroll. This applies to DropdownMenu, ContextMenu and their submenus, including menus used by horizontal NavigationMenu. Each level builds only visible rows. Mounted rows keep their content across theme, width, size and data updates while the ID, kind and presence of children stay the same. Bind changing values in Build or change the ID to replace custom content.

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| NavigationMenu / Sidebar | Icon navigation, tooltips, child popovers, resizing, and an overlay below a width breakpoint. Horizontal menus open one native popup per item, without Nuxt UI's shared viewport animation. Routing and persistence are up to your app |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Active, Result      *ui.Signal[string]
	Expanded            *ui.Set[string]
	Items               *ui.Signal[[]nui.NavigationItem]
	Actions, Expansions *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Style(s.Dynamic(func() s.Attr {
			return s.Width(s.Fill)
		})).Children(func() {
			nui.NavigationMenu(theme, app.Active, app.Expanded, app.Items, func() nui.NavigationOptions {
				protect := true
				return nui.NavigationOptions{Label: "Workspace", Variant: nui.Soft, Collapsible: nui.Set(true), Tooltip: nui.Set(true), Popover: nui.Set(true),
					OnSelect: func(e *nui.NavigationEvent) {
						if protect && e.ID == "protected" {
							e.PreventDefault()
							app.Result.Set("Navigation prevented")
						}
					},
					OnNavigate:       func(id string) { app.Actions.Set(app.Actions.Peek() + 1); app.Result.Set("Opened " + id) },
					OnExpandedChange: func([]string) { app.Expansions.Set(app.Expansions.Peek() + 1) }}
			})
		})
	})
	nui.Button(theme, "Collapse Settings externally", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Expanded.Delete("settings") })
	ui.Textf("Active: %s", app.Active)
	ui.Textf("Actions: %d · Expansion changes: %d", app.Actions, app.Expansions)
	ui.Text(app.Result)
}

func main() {
	app := &model{}
	app.Active, app.Result = ui.NewSignal("home"), ui.NewSignal("Ready")
	app.Expanded = ui.NewSet[string]()
	app.Actions, app.Expansions = ui.NewSignal(0), ui.NewSignal(0)
	app.Items = ui.NewSignalFunc([]nui.NavigationItem{
		{ID: "home", Label: "Overview", Icon: lucide.House(), Group: "Workspace", Badge: "4"},
		{ID: "projects", Label: "Projects", Icon: lucide.Folder(), Chip: &nui.ChipOptions{Color: nui.Success, Inset: true}},
		{ID: "settings", Label: "Settings", Icon: lucide.Settings(), DefaultOpen: true, Children: []nui.NavigationItem{
			{ID: "members", Label: "Members", Description: "Invite people and assign permissions", Avatar: &nui.AvatarOptions{Text: "LC", Alt: "Lin Chen"}},
			{ID: "protected", Label: "Protected destination", Icon: lucide.Lock()},
			{ID: "disabled", Label: "Unavailable destination", Disabled: true},
		}},
		{ID: "help-label", Label: "Help section", LabelOnly: true},
		{ID: "help", Label: "Help center", Icon: lucide.Info(), Tooltip: nui.Set(true), Children: []nui.NavigationItem{{ID: "quickstart", Label: "Quickstart guide"}, {ID: "releases", Label: "Release notes"}}, Decoration: nui.Decoration{Slots: nui.Slots{nui.ItemLabelSlot: s.FontWeight(600)}}},
	}, nil)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "NavigationMenu · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
