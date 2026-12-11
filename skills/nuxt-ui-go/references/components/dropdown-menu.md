<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# DropdownMenu

Open an action menu from a button, with groups, checkboxes, submenus, and filtering.

- Category: Overlays and navigation
- Functions: `DropdownMenu`
- Types: `MenuOptions`, `MenuItem`, `MenuContentOptions`
- Theme key: `nui.ComponentDropdownMenu` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pass a mounted anchor, an opening signal and immutable MenuItem data to DropdownMenu or ContextMenu. Each item has a unique ID across the tree. Publish new data with a signal or memo when labels, callbacks, checks or children change; MenuState and SetItems are removed.

#### Local and native commands

Filter uses the shared local-search worker; a pending result cannot activate. Query/source changes and closing cancel obsolete work. SearchTerm lends a signal and OnSearchTermChange reports native user edits. Use IgnoreFilter with app-filtered data. Plain commands demonstrates anchor.Menu/ContextMenu with OnClick handlers, checked/disabled items, shortcuts and submenus; platform presentation belongs to MyGo.

## Things to know

- Menus and submenus fit measured rows, including custom Build content, headings and descriptions, scrolling at MaxHeight or the available window height. Filtered results and custom content size changes update the height in place.
- Menus use native popup lifetimes and virtual lists; custom Build content runs only for mounted rows and must be passive.
- Placement/Offset apply on the next opening. ContextMenu uses native pointer/keyboard coordinates; an application-only opening anchors to its target. Native repositioning may use a new content lifetime when changing opening modes.
- Close/reopen may create fresh local filter/highlight state. Keep durable queries in SearchTerm signals. Closing all levels restores the root trigger.
- Arrows/Home/End and typeahead move the highlight; the filter retains editing focus. Escape clears its query before closing a level. Tab closes and returns to the trigger. Hover opens a submenu without a library delay or diagonal-aim scheduler.
- DropdownMenu owns the anchor click handler; use OnOpenChange for opening notifications. Bind Disabled to the same app flag used by the anchor. ContextMenu keeps the target’s ordinary click handler.
- Native undo/redo changes text without OnSearchTermChange; observe the query signal when all value changes matter.

## API

```go
// DropdownMenu adds a rich action popup to anchor. It owns the anchor's click
// handler; do not toggle open there as well. A nil open signal is instance-local.
func DropdownMenu[I ui.ListValue[MenuItem], P MenuProps](t Theme, anchor ui.Element, open *ui.Signal[bool], items I, props P)
```

### MenuOptions

```go
type MenuOptions struct {
	Label                    string
	Size                     Size
	Disabled, Loop           bool
	CheckedIcon, LoadingIcon *ui.SVG
	Width, MaxHeight         Optional[float32]
	Placement                Optional[Placement]
	Offset                   Optional[float32]
	Filter                   bool
	FilterFields             []string
	SearchExecution          SearchExecution
	IgnoreFilter             bool
	// SearchTerm lends the filter's value; changing the signal updates the editor.
	SearchTerm         *ui.Signal[string]
	FilterInput        *InputOptions
	OnSearchTermChange func(string)
	// OnOpenChange reports user changes, never application writes.
	OnOpenChange func(bool)
	Decoration
}
```

### MenuItem

```go
// MenuItem is an immutable menu descriptor. IDs are unique across the tree.
// Publish a new slice when descriptors change. Build makes passive row content.
type MenuItem struct {
	ID, Label, Description, Shortcut string
	Kind                             MenuItemKind
	Icon                             *ui.SVG
	Avatar                           *AvatarOptions
	Color                            Color
	Disabled, Radio, Loading         bool
	Checked, Close                   Optional[bool]
	Children                         []MenuItem
	OnSelect                         func()
	OnCheckedChange                  func(bool)
	Content                          *MenuContentOptions
	Build                            func(Theme)
	Decoration
}
```

### MenuContentOptions

```go
type MenuContentOptions struct {
	Label                    string
	Width, MaxHeight, Offset Optional[float32]
	Placement                Optional[Placement]
	Loop                     Optional[bool]
	Filter                   bool
	FilterFields             []string
	SearchExecution          Optional[SearchExecution]
	IgnoreFilter             Optional[bool]
	SearchTerm               *ui.Signal[string]
	FilterInput              *InputOptions
	OnSearchTermChange       func(string)
	Decoration
}
```

### Related types

```go
type MenuProps interface {
	MenuOptions | func() MenuOptions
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

```go
// SearchExecution controls where local choice filtering runs. Empty queries
// and application-filtered data bypass local search under every policy.
type SearchExecution uint8

const (
	// SearchAuto runs normalization and matching in the background above
	// 2,048 submitted candidates, and immediately for smaller datasets.
	SearchAuto SearchExecution = iota
	// SearchImmediate matches on the main thread as the query changes,
	// whatever the number of candidates.
	SearchImmediate
	// SearchBackground always matches on a goroutine: the choices show
	// once its result lands, and until then none can be chosen.
	SearchBackground
)
```

```go
type MenuItemKind uint8

const (
	MenuAction MenuItemKind = iota
	MenuLabel
	MenuSeparator
)
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `InputOptions` → [input.md](input.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### DropdownMenu and ContextMenu

##### Choose the native or rich path

For plain commands use MyGo's `anchor.Menu` or `anchor.ContextMenu`. Items use OnClick handlers; system menus follow platform presentation, while `ui.Current().SetMenuPresentation(ui.PopoverMenus)` selects menus drawn in the window.

```go
anchor.Menu(func(m *ui.Menu) {
    m.Item("Duplicate").ID("duplicate").OnClick(duplicate)
    m.Item("Unavailable").Disabled(true)
    m.Submenu("Export", func(m *ui.Menu) {
        m.Item("CSV").OnClick(exportCSV)
    })
})
```

Use nui menus for filtered, virtualized action lists and component part styles. Pass immutable descriptors with IDs unique across the whole tree. Publish a replacement slice when labels, callbacks, checks or children change. There is no MenuState or SetItems submission container.

```go
// Application model, made outside the view:
open := ui.NewSignal(false)
pinned := ui.NewSignal(false)

// Inside the view:
items := ui.NewMemoFunc(func() []nui.MenuItem {
    return []nui.MenuItem{
        {ID: "pin", Label: "Pinned", Checked: nui.Set(pinned.Get()),
            Close: nui.Set(false), OnCheckedChange: pinned.Set},
        {ID: "export", Label: "Export", Children: []nui.MenuItem{
            {ID: "csv", Label: "CSV", OnSelect: exportCSV},
            {ID: "pdf", Label: "PDF", Disabled: true},
        }},
    }
}, nil)
anchor := nui.Button(theme, "Actions", nui.ButtonOptions{})
nui.DropdownMenu(theme, anchor, open, items, nui.MenuOptions{Label: "Document actions"})
// ContextMenu takes the same arguments and keeps the target's ordinary clicks.
```

ContextMenu pointer requests keep their original window point while open. Keyboard requests use MyGo’s point near the current target’s top; opening only through the application signal instead anchors to that target. Placement is chosen when opening, and native collision handling keeps content reachable.

Each mounted trigger owns its navigation and search. A nil open signal creates instance state. Application writes to open are silent; OnOpenChange reports user opening and dismissal. Bind MenuOptions.Disabled and the dropdown anchor's disabled/loading state to the same application flag. ContextMenu.Disabled blocks its popup without disabling the target's ordinary clicks. DropdownMenu owns the anchor's OnClick; put opening notifications in OnOpenChange.

##### Items, style and size

| Field | Behavior |
| --- | --- |
| ID / Label / Description / Icon | Stable identity, accessible name, supporting text and icon |
| Kind | MenuAction, MenuLabel or MenuSeparator; every kind requires an ID |
| Shortcut | Displayed key hints, split on `+`; register actual shortcuts separately |
| Avatar / Loading | Loading icon, then Icon, then Avatar; Loading alone does not disable an action |
| Disabled | Prevents activation and keyboard highlighting |
| Color | Tints text, icon and highlight |
| Checked / Radio | Explicit Checked gives checkbox/radio semantics; the app owns the checked value and radio group |
| OnCheckedChange / Close | Reports the proposed checked value once; Close=false keeps the menu open |
| Children / Content | Submenu descriptors, up to 32 levels; Content configures that level |
| Slots / Build | Per-item styling and passive custom content, built once per mounted row; no interactive controls inside Build |
| OnSelect | Leaf action, once; parents only open their submenu |

Rows use the [option style](select.md). The native virtual list uses a width measured from a bounded prefix of descriptors and the highlighted offscreen target, with a 128 DIP minimum; custom content should set Width or its Panel slot. Height fits measured rows, including custom Build content and headings, up to MaxHeight (320 DIP by default) and the available window space. Filtering or resizing custom content updates the height in place; longer lists scroll. This applies to DropdownMenu, ContextMenu and their submenus, including menus used by horizontal NavigationMenu. Each level builds only visible rows. Theme, Width, size and ordinary style updates keep mounted content; data publication can replace changed rows.

Dropdown menus default to BottomStart with 8 DIP offset. ContextMenu uses native pointer/keyboard coordinates with a 2 DIP default offset; an application-only opening anchors beside the target. Subsequent native context requests can reposition an already open context menu. Changing from an application opening to a native context request may create fresh content. Submenus open outward in the writing direction. Placement and Offset apply on the next opening; same-anchor movement and bound width/height follow native layout.

##### Filtering and navigation

Filter=true mounts a search input. SearchTerm lends its signal to that editor; leaving it nil keeps the query local to the opening. Changing the lent signal updates the editor. OnSearchTermChange reports native edits and explicit Escape clearing; native undo/redo updates the signal without that callback. FilterFields defaults to label and accepts description, id and shortcut. Matching is case-insensitive substring search in source order. IgnoreFilter accepts app-filtered data. Submenus filter only with Content.Filter. The shared [local search worker](select.md) cancels obsolete queries, source revisions and unmounted work; pending rows cannot activate.

| Input | Behavior |
| --- | --- |
| Up/Down, Home/End, typeahead | Move highlight by business ID and scroll to offscreen targets; Loop wraps at an end |
| Right/Left | Open a submenu / return, reversed in RTL |
| Enter/Space | Activate the highlighted item; Enter submits the search result |
| Escape | Clear a nonempty filter first, otherwise close one level |
| Tab / Shift+Tab | Close the menu and return to its trigger |
| Hover | Highlight an available item and open its submenu; no library delay or diagonal-aim scheduler |

The filter retains editing focus while moving its active descendant. Native IME handling consumes composition keys before menu actions. Submenus and root menus use native popup lifetime and focus restoration. Departing visuals accept no input or accessibility focus; close/reopen can create new local state. Keep durable queries in application signals. Full uses a native fade/scale, Reduced a fade, and Off no component transition. Exact legacy deadlines and exit trajectories are not promised.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| DropdownMenu / ContextMenu | Panel, Header (group label), Item, Body, Leading, Label, Description, Trailing (row end), Indicator, SeparatorSlot, Editor (filter), EmptySlot |

### Options and defaults

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| DropdownMenu / ContextMenu | Size MD and Loop false by default. Filter and SearchTerm enable filtering; MenuItem.Content configures a submenu |

### Advanced interaction, charts, and layout

#### NavigationMenu and Sidebar › What navigation and layout each handle (excerpt)

Horizontal children reuse DropdownMenu, including native focus restoration and disabled behavior. Compact panels reuse Popover; their placement is sampled per opening. Tooltip timing and placement are native. A successfully activated leaf, including the current destination, emits one OnNavigate after its cancellable OnSelect. App assignments and presentation changes are silent. There is no shared mega-menu viewport, route matching or sliding indicator.

### Migrating to the run-once API

#### Components › DropdownMenu and ContextMenu

Replace MenuState/SetItems/Searching/Close with an opening signal, reactive MenuItem slices and component-owned local search. Call `DropdownMenu(theme, anchor, open, items, props)` or `ContextMenu(...)`; both return nothing. MenuItem.Build is func(Theme), UI/Style become Slots, and SearchTerm is a signal. Use MenuItem.Content for per-level settings. IDs remain unique across the tree. Ordinary commands use anchor.Menu/ContextMenu with OnClick instead of Chosen.

DropdownMenu owns its anchor click handler. MenuOptions.Disabled should follow the same application flag as the anchor; ContextMenu preserves its target's ordinary clicks. Search retains editor focus, Tab closes and returns to the trigger, and hover opens a submenu without a library timing scheduler. Placement/Offset apply on opening. See menu guidance for native lifetime and application-open positioning.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Open                                                                       *ui.Signal[bool]
	Action, Query, SubQuery, NativeAction                                      *ui.Signal[string]
	Pinned, Reverse, NativePinned, TargetMoved                                 *ui.Signal[bool]
	Actions, CheckedChanges, OpenChanges, Queries, NativeActions, TargetClicks *ui.Signal[int]
	Act                                                                        func(string)
}

func (app *model) view(theme nui.Theme) {
	menuItems := ui.NewMemoFunc(func() []nui.MenuItem {
		icon := lucide.Pencil()
		items := []nui.MenuItem{
			{ID: "edit", Label: "Edit", Description: "Change project details", Icon: icon, Shortcut: "Ctrl+E", OnSelect: func() { app.Act("Edit") }},
			{ID: "copy", Label: "Duplicate", Description: "Copy this project", Icon: lucide.Copy(), OnSelect: func() { app.Act("Duplicate") }},
			{ID: "archive", Label: "Archive", Color: nui.Warning, OnSelect: func() { app.Act("Archive") }},
			{ID: "separator", Kind: nui.MenuSeparator},
			{ID: "pin", Label: "Pinned", Checked: nui.Set(app.Pinned.Get()), Close: nui.Set(false), OnCheckedChange: func(v bool) { app.Pinned.Set(v); app.CheckedChanges.Set(app.CheckedChanges.Peek() + 1) }, OnSelect: func() { app.Act("Pinned") }},
			{ID: "export", Label: "Export", Children: []nui.MenuItem{{ID: "csv", Label: "CSV", OnSelect: func() { app.Act("CSV") }}, {ID: "json", Label: "JSON", OnSelect: func() { app.Act("JSON") }}}, Content: &nui.MenuContentOptions{SearchTerm: app.SubQuery, FilterInput: &nui.InputOptions{Label: "Export search"}}},
			{ID: "reorder", Label: "Reverse actions", Close: nui.Set(false), OnSelect: func() { app.Reverse.Set(!app.Reverse.Peek()); app.Action.Set("Reordered") }},
		}
		if app.Reverse.Get() {
			slices.Reverse(items)
		}
		return items
	}, nil)
	anchor := nui.Button(theme, "Actions", func() nui.ButtonOptions {
		return nui.ButtonOptions{AccessibleLabel: "Actions", Variant: nui.Outline}
	})

	nui.DropdownMenu(theme, anchor, app.Open, menuItems, func() nui.MenuOptions {
		var width nui.Optional[float32]
		return nui.MenuOptions{SearchExecution: nui.SearchAuto, Label: "Project actions", Width: width, Placement: nui.Set(nui.BottomStart), FilterFields: []string{"label", "description"}, SearchTerm: app.Query, FilterInput: &nui.InputOptions{Label: "Action search", Clearable: true}, OnSearchTermChange: func(string) { app.Queries.Set(app.Queries.Peek() + 1) }, OnOpenChange: func(bool) { app.OpenChanges.Set(app.OpenChanges.Peek() + 1) }}
	})
	ui.Text(app.Action)
	ui.Textf("Actions: %d · Checked changes: %d · Open changes: %d", app.Actions, app.CheckedChanges, app.OpenChanges)
	ui.Textf("Query: %s · Changes: %d · Pinned: %v", app.Query, app.Queries, app.Pinned)

	plain := nui.Button(theme, "Plain commands", func() nui.ButtonOptions { return nui.ButtonOptions{Variant: nui.Soft} }).Style(s.AlignSelf(s.Start))
	plain.Menu(func(m *ui.Menu) {
		m.Item("Duplicate command").ID("copy").Shortcut(ui.Ctrl, ui.KeyD).OnClick(func() { app.NativeAction.Set("Duplicated"); app.NativeActions.Set(app.NativeActions.Peek() + 1) })
		m.Item("Unavailable command").ID("unavailable").Disabled(true)
		m.Separator()
		m.Item("Pin command").ID("pin").Checked(app.NativePinned.Get()).OnClick(func() {
			app.NativePinned.Set(!app.NativePinned.Peek())
			app.NativeAction.Set("Pinned")
			app.NativeActions.Set(app.NativeActions.Peek() + 1)
		})
		m.Submenu("Export format", func(m *ui.Menu) {
			m.Item("CSV command").ID("csv").OnClick(func() { app.NativeAction.Set("CSV"); app.NativeActions.Set(app.NativeActions.Peek() + 1) })
		})
	})
	ui.Textf("Plain actions: %d · Result: %s · Pinned: %v", app.NativeActions, app.NativeAction, app.NativePinned)
}

func main() {
	app := &model{}
	app.Open = ui.NewSignal(false)
	app.Action, app.Query, app.SubQuery, app.NativeAction = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	app.Pinned, app.Reverse, app.NativePinned, app.TargetMoved = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	app.Actions, app.CheckedChanges, app.OpenChanges, app.Queries, app.NativeActions, app.TargetClicks = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	app.Act = func(name string) { app.Action.Set(name); app.Actions.Set(app.Actions.Peek() + 1) }
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "DropdownMenu · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
