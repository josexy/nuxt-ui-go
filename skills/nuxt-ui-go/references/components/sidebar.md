<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Sidebar

Application sidebar with desktop collapse, drag resizing, and narrow-window overlays.

- Category: Advanced interaction and layout
- Functions: `Sidebar`, `NewSidebarState`
- Types: `SidebarOptions`, `SidebarState`, `SidebarScope`
- Theme key: `nui.ComponentSidebar` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Sidebar(theme, collapsed, options, content)` accepts a collapse signal. Initialize State with NewSidebarState in the model to retain width and narrow-window opening across unmounts: Width is an Optional width signal and Open a boolean signal. Builders receive Theme; content also receives a compact getter. SidebarScope Collapsed/Open/Mobile are getters too: read them in bindings or Show.

## Things to know

- Resizing and breakpoints default to off. Default width is256 DIP, collapsed64, and resize limits160–480; this example caps width at360. App width/collapse/open assignments stay silent; automatic navigation/breakpoint closes notify once.
- Desktop collapse and narrow-window Open are independent; State and ReturnFocus are configured in Go. Closing an overlay, crossing the breakpoint or changing overlay mode unmounts local controls while retaining app data. Desktop width, side and style edits retain content.
- This example hides its draft input when compact while retaining the signal text. The root uses a native complementary role. Supply an external opener and ReturnFocus if built-in buttons are hidden.
- Drawer mode is a fixed bottom sheet at85% of window height, without snaps or drag dismissal; other resize interactions remain. No floating/inset or click-to-collapse rail.

Its auxiliary workspace summary hides when less than 200 DIP is available.

## API

```go
// Sidebar keeps desktop content mounted as it collapses or resizes. A breakpoint
// or overlay-mode change can remount content; application signals keep drafts.
func Sidebar[P SidebarProps](t Theme, collapsed *ui.Signal[bool], props P, content func(Theme, func() bool)) ui.Element
```

### SidebarOptions

```go
type SidebarOptions struct {
	Title, ToggleLabel, ResizeLabel             string
	Description                                 string
	Width, CollapsedWidth                       Optional[float32]
	MinWidth, MaxWidth                          Optional[float32]
	Side                                        Optional[Side]
	Breakpoint                                  Optional[float32]
	Mode                                        SidebarMode
	State                                       *SidebarState
	Resizable, Disabled                         bool
	Collapsible, Toggle                         Optional[bool]
	Transition                                  Optional[bool]
	NavigationKey                               string
	AutoClose                                   Optional[bool]
	Header, Footer                              func(Theme)
	HeaderContent, FooterContent, ToggleContent func(Theme, SidebarScope)
	Actions                                     func(Theme, SidebarScope)
	OnResize                                    func(float32)
	OnCollapsedChange, OnOpenChange             func(bool)
	ReturnFocus                                 *ui.Element
	Decoration
}
```

### SidebarState

```go
// SidebarState contains application data only. Initialize it outside the view
// with NewSidebarState when opening or remembered width must survive unmounts.
type SidebarState struct {
	Width *ui.Signal[Optional[float32]]
	Open  *ui.Signal[bool]
}

func NewSidebarState() *SidebarState
```

### SidebarScope

```go
// SidebarScope exposes tracked getters for retained builders. Read them in
// property bindings, Show or memos; handlers can use ui.Untrack.
type SidebarScope struct {
	Collapsed, Open, Mobile func() bool
	Collapse, SetOpen       func(bool)
}
```

### Related types

```go
type SidebarProps interface {
	SidebarOptions | func() SidebarOptions
}
```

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

`NavigationMenu(theme, active, expanded, items, options)` binds the active ID to `*ui.Signal[string]` and vertical expansion to `*ui.Set[string]` (nil uses instance-local expansion). It accepts immutable item snapshots, signals or getters and Options values/getters. NavigationState is removed. Sidebar provides the frame: title, description, actions, a scrolling body, a footer, and a collapse button. Your app stores the active ID and switches pages in `OnNavigate(id)`; the components parse no URLs.

NavigationItem has a unique ID, text, an icon or avatar, a badge, a status dot, styles, and Children. A parent expands its children instead of navigating. A leaf's OnSelect can PreventDefault navigation; otherwise OnNavigate fires once.

| Mode | How children are shown |
| --- | --- |
| Horizontal | A native menu per item, with Escape and focus restoration |
| Vertical | Levels expand in place; arrows, Home, End, and Tab navigate |
| Vertical compact | Items with an icon or avatar hide their text but keep their accessible names. The host sets the width |

The defaults are Primary and Soft (pill); LinkVariant gives the link style. Highlight adds an active indicator line. An active descendant emphasizes its ancestors. In compact mode, tooltips and side popovers are on by default; turn them off with `Tooltip: nui.Set(false)` or `Popover: nui.Set(false)`, and move the popovers with PopupPlacement.

The expanded set holds vertical state. DefaultOpen only initializes IDs newly introduced to this mounted instance; updating an existing node does not reopen it. `Single: true` allows one open branch per level, and with it `Collapsible: false` keeps the current branch open. OnExpandedChange reports sorted IDs after user changes. Initialization, app writes and removed-ID pruning are silent. Full uses the native collapse and chevron transitions; Reduced/Off immediately settle height and arrow orientation, while native color feedback can still fade under Reduced. Collapsing, switching to compact mode, and removing focused nodes restore focus to a surviving parent or first available root item. Native vertical focus groups wrap Up/Down; horizontal Left/Right clamp at the ends. Home/End and writing direction are supported.

Horizontal children reuse DropdownMenu, including native focus restoration and disabled behavior. Compact panels reuse Popover; their placement is sampled per opening. Tooltip timing and placement are native. A successfully activated leaf, including the current destination, emits one OnNavigate after its cancellable OnSelect. App assignments and presentation changes are silent. There is no shared mega-menu viewport, route matching or sliding indicator.

##### Sidebar state and size

Sidebar is 256 DIP wide when expanded and 64 DIP when collapsed. `collapsed *ui.Signal[bool]` holds desktop collapse state. Options accept a value or getter. Initialize an optional application-owned State with `nui.NewSidebarState()` before mounting:

| State | Purpose |
| --- | --- |
| Width (*ui.Signal[Optional[float32]]) | The remembered expanded width, updated when the user resizes. Unset means Options.Width |
| Open (*ui.Signal[bool]) | Whether the narrow-window overlay is open |
| No State passed | Instance-local signals. Pass State to keep data across unmounts; the State binding is borrowed at mount |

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

#### Splitter, HeaderLayout, FooterLayout, and FooterColumns › HeaderLayout and FooterLayout (excerpt)

HeaderLayout accepts Options or a getter with Title, Description, Leading and Actions. Builders take `func(Theme)` and run once while their region is mounted; use bindings inside for changing content. Adding a leading region or changing title/styles preserves the Actions controls and drafts. A non-empty title is a level-1 heading. It has no home link, sticky positioning, breakpoint menu, or routing; compose a menu button in Actions with Slideover or Sidebar.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| Sidebar | Collapse signal, optional NewSidebarState() | Root, Header, Label, Description, Actions, Trigger, Body, Footer, SeparatorSlot, Indicator; the overlay also has Panel, Backdrop, Close and decorative Thumb in drawer mode |

#### Website controls (excerpt)

Quick parameters select supported combinations authored in each example. All fields keeps the complete API reference, but opening/state bindings and Theme-taking content builders are configured in Go. For example, Chart.Center and Sidebar.HeaderContent retain their Go builders; their preview toggles choose predefined content. Arbitrary callback code and remote schedulers are not online editors. Unsupported payloads are rejected before preview or copied code changes.

#### Examples (excerpt)

Each window owns its models; changing pages preserves drafts and selections while closing transient overlays and canceling page-owned work. A single window-owned Toast viewport follows the Toast example's controls and returns to defaults on other pages.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Sidebar | Resizable=false; Collapsible, Toggle, and AutoClose true; 256 and 64 DIP wide |

### Migrating to the run-once API

#### Tree hierarchy and application-owned loading › Navigation and header/footer layouts (excerpt)

HeaderLayout/FooterLayout builders now take `func(Theme)` and run once per mounted region. Use signals inside their bindings so title, styles and optional sibling regions preserve action editors. FooterColumns accepts snapshots/signals/getters and Options values/getters; columns and links retain their IDs. Replace UI/Style with Slots throughout. The header demo composes Slideover directly; Sidebar retains its separate layout example. See [advanced layouts](header.md).

#### Drawer, Carousel and Marquee › Sidebar and Splitter

Pass `*ui.Signal[bool]` to Sidebar and `*ui.Signal[float32]` to Splitter; drop Context/Key arguments. Options can be values or getters. Replace UI/Style callbacks with Slots. SidebarState is created with `NewSidebarState()` and contains Width/Open signals only; keep one per instance/window and retain the same State binding while mounted. Clear remembered width with `state.Width.Set(nui.Optional[float32]{})`.

Sidebar builders take Theme and SidebarScope; Collapsed/Open/Mobile are tracked getters, and the content builder receives a compact getter. Read them inside bindings or Show. Use a live Element pointer for ReturnFocus, owned by the mounted view. Resize and collapse controls use native capture, focus and keys; size/style/side changes preserve editors. Breakpoint/mode switches and zero-width collapse can remount content, so durable drafts belong in application signals. Sidebar's drawer handle is decorative.

Splitter still supports drag resizing, Home/End, configured arrow increments, RTL, percentage sizes and per-pane slots. These gestures were not removed with Drawer/Carousel gestures. Both pane builders run once; use bindings for changing content. OnChange only reports an effective user resize, while app assignments and constraint normalization remain silent. Divider Disabled leaves pane controls editable; parent Disabled blocks the whole subtree.

### Compatibility and known limitations

#### Feature scope › Layout and navigation (excerpt)

| Area | Current behavior and limits |
| --- | --- |
| NavigationMenu / Sidebar | Icon navigation, tooltips, child popovers, resizing, and an overlay below a width breakpoint. Horizontal menus open one native popup per item, without Nuxt UI's shared viewport animation. Routing and persistence are up to your app |

#### Accessibility and motion (excerpt)

Programmatic focus reveals the target and its focus ring with the minimum scrolling that fits the viewport. Apps can preserve the current scroll offset with `ui.Element.Focus(ui.FocusOptions{PreventScroll: true})`. Ordinary `Element.Focus` and component ReturnFocus options, including Modal and Sidebar, still reveal their target by default.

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
	Collapsed                                *ui.Signal[bool]
	Sidebar                                  *nui.SidebarState
	Expanded                                 *ui.Set[string]
	Active, Result, Draft                    *ui.Signal[string]
	Actions, Resizes, Collapses, OpenChanges *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Row().Direction(direction).Style(s.Width(s.Fill), s.Height(360), s.MinWidth(0), s.MinHeight(0), theme.Style(func(tk nui.Tokens) s.Attr {
			return s.Of(s.BorderWidth(1), s.BorderColor(tk.Border), s.Radius(tk.Radius))
		})).Children(func() {
			nui.Sidebar(theme, app.Collapsed, func() nui.SidebarOptions {
				var actions func(nui.Theme, nui.SidebarScope)
				actions = func(t nui.Theme, _ nui.SidebarScope) {
					nui.Button(t, "", nui.ButtonOptions{Leading: lucide.RefreshCw(), AccessibleLabel: "Sidebar header action", Variant: nui.Ghost, Color: nui.Neutral, Square: true}).OnClick(func() {
						app.Actions.Set(app.Actions.Peek() + 1)
						app.Result.Set(fmt.Sprintf("Header actions: %d", app.Actions.Peek()))
					})
				}
				var slots nui.Slots
				return nui.SidebarOptions{Title: "Workspace", Description: "Project navigation", Actions: actions, Decoration: nui.Decoration{Slots: slots}, State: app.Sidebar, Resizable: true, Collapsible: nui.Set(true), Width: nui.Set(float32(256)), MinWidth: nui.Set(float32(160)), MaxWidth: nui.Set(float32(360)), Side: nui.Set(nui.SideLeft), Breakpoint: nui.Set(float32(600)), Mode: nui.SidebarSlideover, NavigationKey: app.Active.Get(),
					FooterContent: func(t nui.Theme, scope nui.SidebarScope) {
						nui.Button(t, func() string {
							if scope.Collapsed() {
								return ""
							}
							return "Account"
						}, nui.ButtonOptions{Leading: lucide.User(), AccessibleLabel: "Account", Variant: nui.Ghost, Color: nui.Neutral, Block: true}).OnClick(func() { app.Active.Set("account"); app.Result.Set("Account selected") })
					},
					OnResize: func(width float32) {
						app.Resizes.Set(app.Resizes.Peek() + 1)
						app.Result.Set(fmt.Sprintf("Resized to %.0f DIP", width))
					}, OnCollapsedChange: func(bool) { app.Collapses.Set(app.Collapses.Peek() + 1) }, OnOpenChange: func(bool) { app.OpenChanges.Set(app.OpenChanges.Peek() + 1) }}
			}, func(t nui.Theme, compact func() bool) {
				ui.Show(func() bool { return !compact() }, func() { nui.Input(t, app.Draft, nui.InputOptions{Label: "Sidebar draft"}) })
				nui.NavigationMenu(t, app.Active, app.Expanded, []nui.NavigationItem{{ID: "overview", Label: "Overview", Icon: lucide.LayoutDashboard()}, {ID: "projects", Label: "Projects", Icon: lucide.Folder()}, {ID: "settings", Label: "Settings", Icon: lucide.Settings(), Children: []nui.NavigationItem{{ID: "members", Label: "Members"}, {ID: "permissions", Label: "Permissions"}}}}, func() nui.NavigationOptions {
					placement := nui.RightStart
					if (nui.SideLeft == nui.SideRight) != rtl {
						placement = nui.LeftStart
					}
					return nui.NavigationOptions{Vertical: true, Compact: compact(), PopupPlacement: nui.Set(placement)}
				})
			}).Style(s.Order(func() int {
				if nui.SideLeft == nui.SideRight {
					return 1
				}
				return 0
			}))
			workspace := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(20), s.Gap(12), s.Overflow(s.Clip), s.Order(func() int {
				if nui.SideLeft == nui.SideRight {
					return 0
				}
				return 1
			}))
			workspaceSize := workspace.Size()
			workspace.Children(func() {
				ui.Show(func() bool { return workspaceSize.Get().Width >= 200 }, func() {
					ui.Text("Workspace overview").Style(s.FontSize(20), s.FontWeight(600))
					ui.Textf("Current page: %s", app.Active)
					ui.Textf("Collapsed: %t", app.Collapsed).Style(theme.Style(func(tk nui.Tokens) s.Attr { return s.TextColor(tk.Muted) }))
					ui.Text(app.Result).Style(theme.Style(func(tk nui.Tokens) s.Attr { return s.TextColor(tk.Muted) }))
					nui.Button(theme, "Reset width", nui.ButtonOptions{Variant: nui.Outline, Color: nui.Neutral}).OnClick(func() { app.Sidebar.Width.Set(nui.Optional[float32]{}); app.Result.Set("Configured width restored") })
				})
			})
		})
	})
	ui.Textf("Resize: %d · Collapse: %d · Open: %d", app.Resizes, app.Collapses, app.OpenChanges)
}

func main() {
	app := &model{}
	app.Collapsed = ui.NewSignal(false)
	app.Sidebar = nui.NewSidebarState()
	app.Expanded = ui.NewSet[string]()
	app.Active, app.Result, app.Draft = ui.NewSignal("overview"), ui.NewSignal("Drag the sidebar edge to resize."), ui.NewSignal("Persistent sidebar draft")
	app.Actions, app.Resizes, app.Collapses, app.OpenChanges = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Sidebar · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
