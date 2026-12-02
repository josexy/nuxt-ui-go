<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Sidebar

Application sidebar with desktop collapse, drag resizing, and narrow-window overlays.

- Category: Advanced interaction and layout
- Functions: `Sidebar`
- Types: `SidebarOptions`, `SidebarState`, `SidebarScope`
- Theme key: `nui.ComponentSidebar` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Sidebar` provides a header (title, description, actions), scrollable body, and footer. Keep desktop collapse state in a `*bool` and width/overlay state in `SidebarState`. Use `HeaderContent` to customize the header.

## Things to know

- Breakpoints and resizing are off by default (this demo enables 160–360 DIP resizing and a 64 DIP collapsed width).
- Desktop `collapsed` and narrow-window `Open` are independent; if you hide built-in triggers, supply an external button with `ReturnFocus`.
- Crossing the breakpoint keeps app data, not widget-local scroll positions. `floating`/`inset` variants and click-to-collapse rails are not provided.

## API

```go
// Sidebar preserves the original collapsed-pointer API. Supply State to control
// the overlay externally or retain width across unmounts. Otherwise local widget
// state remembers it for the lifetime of this keyed Sidebar. Call every build,
// including while its overlay is closed, to finish exits and restore focus.
func Sidebar(c *ui.Context, t Theme, collapsed *bool, o SidebarOptions, content func(*ui.Context, Theme, bool)) ui.Element
```

### SidebarOptions

```go
type SidebarOptions struct {
	Title, ToggleLabel, ResizeLabel string
	Description                     string
	Width, CollapsedWidth           Optional[float32]
	MinWidth, MaxWidth              Optional[float32]
	// SideLeft (default) is the leading side; SideRight is trailing. Both mirror in RTL.
	Side Optional[Side]
	// Breakpoint enables the overlay below this window width in DIP. Unset/zero
	// keeps the original desktop-only behavior. Mode defaults to SidebarSlideover.
	Breakpoint          Optional[float32]
	Mode                SidebarMode
	State               *SidebarState
	Resizable, Disabled bool
	Collapsible, Toggle Optional[bool]
	// Transition animates the width as the Sidebar collapses and expands,
	// over 200 ms, as Nuxt's transition prop: on by default, at the Full
	// motion level only. Resizing by dragging always follows the pointer.
	Transition Optional[bool]
	// NavigationKey is an application-owned route/selection ID. Changes close the
	// overlay when AutoClose is true (the default), without coupling to a router.
	NavigationKey  string
	AutoClose      Optional[bool]
	Header, Footer func(*ui.Context, Theme)
	// HeaderContent replaces the default title; FooterContent replaces Footer.
	// ToggleContent replaces the desktop collapse / narrow-window open button.
	HeaderContent, FooterContent, ToggleContent func(*ui.Context, Theme, SidebarScope)
	// Actions adds header actions while expanded or in the narrow-window menu.
	Actions           func(*ui.Context, Theme, SidebarScope)
	OnResize          func(float32)
	OnCollapsedChange func(bool)
	OnOpenChange      func(bool)
	// ReturnFocus overrides the default built-in toggle when using an external opener.
	ReturnFocus *ui.Handle
	Decoration
}
```

### SidebarState

```go
// SidebarState belongs to one sidebar in one window. Width is the remembered
// expanded width in DIP; unset uses SidebarOptions.Width. Applications may save
// Width and their collapsed value and restore them before building the sidebar.
// Open controls the narrow-window overlay independently of desktop collapse.
type SidebarState struct {
	Width Optional[float32]
	Open  bool
}
```

### SidebarScope

```go
// SidebarScope is supplied synchronously to custom regions. Its actions may be
// used in input callbacks; never retain Context or Elements from a builder.
type SidebarScope struct {
	Collapsed, Open, Mobile bool
	Collapse                func(bool)
	SetOpen                 func(bool)
}
```

### Related types

```go
type Side uint8

const (
	SideRight Side = iota
	SideLeft
	SideTop
	SideBottom
)
```

```go
type SidebarMode uint8

const (
	SidebarSlideover SidebarMode = iota
	SidebarModal
	SidebarDrawer
)
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Mode` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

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

##### Sidebar state and size

Sidebar is 256 DIP wide when expanded and 64 DIP when collapsed. `collapsed *bool` holds the desktop state, and `Options.State` can take a SidebarState:

| State | Purpose |
| --- | --- |
| Width (Optional[float32]) | The remembered expanded width, updated when the user resizes. Unset means Options.Width |
| Open (bool) | Whether the narrow-window overlay is open |
| No State passed | Local state under the current Key. Pass State to keep it across unmounts or save it |

Collapsing keeps the remembered width, and double-clicking the handle restores Options.Width. The component never reads or writes the disk. Collapsing animates the width over 200 ms at Full, laying out the content beside it on the way; `Transition: nui.Set(false)` turns that off.

`Resizable: true` enables resizing between MinWidth and MaxWidth (160 and 480 DIP by default). Dragging below the collapsed width plus 4 DIP collapses the sidebar.

| Handle action | Behavior |
| --- | --- |
| Left / Right, with Shift | Move the edge 10 DIP, or 50 DIP |
| Home / End | Collapsed or minimum width / maximum width |
| Enter / double-click | Toggle collapsed / restore the default width |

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

#### Splitter, HeaderLayout, FooterLayout, and FooterColumns › HeaderLayout and FooterLayout (excerpt)

HeaderLayout is an app header with Title, Description, Leading, and Actions. A non-empty title is a level-1 heading.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Sidebar | `*bool` collapsed, optional SidebarState | Root, Header, Label, Description, Actions, Trigger, Body, Footer, SeparatorSlot; the overlay also has Panel, Backdrop, Close |

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Sidebar | Resizable=false; Collapsible, Toggle, and AutoClose true; 256 and 64 DIP wide |

### Overlays, menus, and navigation

#### Modal and Slideover › Slideover: open from an edge (excerpt)

The panel slides over 200 ms; under reduced motion it fades in place, and at Off or with `Transition: nui.Set(false)` it changes at once. As it closes, the window behind takes input and focus returns at once, while the leaving panel keeps its scroll position and local state until it is gone. Drawer and the narrow-window Sidebar leave the same way.

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| NavigationMenu / Sidebar | Icon navigation, tooltips, child popovers, resizing, and an overlay below a width breakpoint. Horizontal menus open one native popup per item, without Nuxt UI's shared viewport animation. Routing and persistence are up to your app |

#### Accessibility and motion (excerpt)

Programmatic focus reveals the target and its focus ring with the minimum scrolling that fits the viewport. Apps can preserve the current scroll offset with `ui.Element.Focus(ui.FocusOptions{PreventScroll: true})` or persistent `ui.Handle.FocusWith(ui.FocusOptions{PreventScroll: true})`. Ordinary `Handle.Focus` and component ReturnFocus options, including Modal and Sidebar, still reveal their target by default.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Collapsed             bool
	Sidebar               nui.SidebarState
	Navigation            nui.NavigationState
	Active, Result, Draft string
	Actions               int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var headerActions func(*ui.Context, nui.Theme, nui.SidebarScope)
	var styles nui.Styles

	headerActions = func(c *ui.Context, t nui.Theme, scope nui.SidebarScope) {
		nui.Button(c, t, "", nui.ButtonOptions{Leading: lucide.RefreshCw(), AccessibleLabel: "Sidebar header action", Variant: nui.Ghost, Color: nui.Neutral, Square: true}).OnClick(func() { s.Actions++; s.Result = fmt.Sprintf("Header actions: %d", s.Actions) })
	}

	options := nui.SidebarOptions{
		Title: "Workspace", Description: "Project navigation", Actions: headerActions, Decoration: nui.Decoration{UI: styles}, State: &s.Sidebar, Resizable: true, Collapsible: nui.Set(true),
		Width: nui.Set(float32(256)), MinWidth: nui.Set(float32(160)), MaxWidth: nui.Set(float32(360)),
		Side: nui.Set(nui.SideLeft), Breakpoint: nui.Set(float32(0)), Mode: nui.SidebarSlideover, NavigationKey: s.Active,
		FooterContent: func(c *ui.Context, t nui.Theme, scope nui.SidebarScope) {
			label := "Account"
			if scope.Collapsed {
				label = ""
			}
			nui.Button(c.Key("account"), t, label, nui.ButtonOptions{Leading: lucide.User(), AccessibleLabel: "Account", Variant: nui.Ghost, Color: nui.Neutral, Block: true}).OnClick(func() { s.Active = "account"; s.Result = "Account selected" })
		},
		OnResize: func(width float32) { s.Result = fmt.Sprintf("Resized to %.0f DIP", width) },
	}
	right := options.Side.Set && options.Side.Value == nui.SideRight
	workspace := func() {
		ui.Column(c.Key("workspace")).Grow(1).MinWidth(0).Padding(20).Gap(12).Children(func() {
			ui.Text(c, "Workspace overview").FontSize(20).FontWeight(600)
			ui.Textf(c, "Current page: %s", s.Active)
			ui.Textf(c, "Collapsed: %t", s.Collapsed).TextColor(t.Muted)
			ui.Text(c, s.Result).TextColor(t.Muted)
			nui.Button(c.Key("reset-width"), t, "Reset width", nui.ButtonOptions{Variant: nui.Outline, Color: nui.Neutral}).OnClick(func() { s.Sidebar.Width = nui.Optional[float32]{}; s.Result = "Configured width restored" })
		})
	}
	direction := ui.LeftToRight

	ui.Row(c.Key("layout")).Direction(direction).FillWidth().Height(360).MinWidth(0).MinHeight(0).Border(1, t.Border).Radius(t.Radius).Children(func() {
		if right {
			workspace()
		}
		nui.Sidebar(c.Key("sidebar"), t, &s.Collapsed, options, func(c *ui.Context, t nui.Theme, collapsed bool) {
			if !collapsed {
				nui.Input(c.Key("draft"), t, &s.Draft, nui.InputOptions{Label: "Sidebar draft"})
			}
			placement := nui.RightStart
			if right != (c.Direction() == ui.RightToLeft) {
				placement = nui.LeftStart
			}
			nui.NavigationMenu(c.Key("navigation"), t, &s.Active, &s.Navigation, []nui.NavigationItem{
				{ID: "overview", Label: "Overview", Icon: lucide.LayoutDashboard()},
				{ID: "projects", Label: "Projects", Icon: lucide.Folder()},
				{ID: "settings", Label: "Settings", Icon: lucide.Settings(), Children: []nui.NavigationItem{{ID: "members", Label: "Members"}, {ID: "permissions", Label: "Permissions"}}},
			}, nui.NavigationOptions{Vertical: true, Compact: collapsed, PopupPlacement: nui.Set(placement)})
		})
		if !right {
			workspace()
		}
	})
}

func main() {
	s := &example{}

	s.Active = "overview"
	s.Result = "Drag the sidebar edge to resize."
	s.Draft = "Persistent sidebar draft"
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Sidebar · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
