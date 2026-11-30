<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# ContextMenu

Show a contextual action menu when right-clicking a target area.

- Category: Overlays and navigation
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `ContextMenu`
- Types: `MenuOptions`, `MenuItem`, `MenuContentOptions`
- Theme key: `nui.ComponentContextMenu` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Shares `MenuState` and `MenuOptions` with `DropdownMenu`; give every item a stable, unique `ID`. Right-click the target area, or focus it and press the `Menu` key or `Shift+F10` to open.

#### Submitted menu data

Call MenuState.SetItems during setup, and again whenever an item's label, checked or disabled state, structure, or callback changes; the view passes only the state. IDs must be unique across the whole tree. Keep one state per trigger and window.

#### Local search execution

Set Local search execution to background and type into the filter to watch a background search. SearchAuto, the default, searches in the background above 2,048 items. While a search runs, the list shows a loading message and the query stays editable, but Enter and clicks are ignored so that a stale result cannot be chosen. A newer query, closing, or unmounting cancels the search; call Close() when you dispose of the state yourself. A submenu inherits the policy unless Content.SearchExecution overrides it. An explicit empty FilterFields list matches nothing; leave it nil to match labels.

#### Plain commands and large rich menus

The separate Plain commands control calls the existing anchor.Menu/ContextMenu API. Its builder runs on opening and command selection; Chosen handles the action. It demonstrates a disabled action, a checked action, a submenu and a displayed shortcut (register the actual shortcut separately). Click it for DropdownMenu, or right-click/Shift+F10 for ContextMenu. System versus in-window presentation follows MyGo and the platform. Use this on-demand route for ordinary commands. Use the rich nui path for filtering, app-controlled Open, custom Build content or component part styles; no automatic backend discards these options.

Enable Add 10,000 actions, open the menu, and press End or Home, or type a command prefix. Each open level builds only its visible rows, and keyboard navigation scrolls to the target first. Width follows the rows currently built, so set Width for a fixed width. Build and Style run only for built rows and must not perform app actions.

## Things to know

- Non-modal overlay: outside clicks close the menu and pass through. `Shortcut` only renders key hints.
- Filtering, `Radio` items, and `Placement` / `Offset` are Go-native extensions (root opens right with a 2 DIP gap by default).
- Pointer-opened menus stay anchored to the window click point even if the target moves.

## API

```go
func ContextMenu(c *ui.Context, t Theme, anchor ui.Element, state *MenuState, o MenuOptions) ui.Element
```

### MenuOptions

```go
type MenuOptions struct {
	Label              string
	Size               Size
	Disabled, Loop     bool
	CheckedIcon        *ui.SVG
	LoadingIcon        *ui.SVG
	Width, MaxHeight   Optional[float32]
	Placement          Optional[Placement]
	Offset             Optional[float32]
	Filter             bool
	FilterFields       []string // label (default), description, id, shortcut.
	SearchExecution    SearchExecution
	IgnoreFilter       bool
	SearchTerm         *string
	FilterInput        *InputOptions
	OnSearchTermChange func(string)
	OnOpenChange       func(bool)
	Decoration
}
```

### MenuItem

```go
type MenuItem struct {
	ID, Label, Description, Shortcut string
	Kind                             MenuItemKind
	Icon                             *ui.SVG
	Avatar                           *AvatarOptions
	Color                            Color
	Disabled, Radio, Loading         bool
	Checked                          Optional[bool]
	Close                            Optional[bool]
	Children                         []MenuItem
	OnSelect                         func()
	OnCheckedChange                  func(bool)
	UI                               Styles
	Content                          *MenuContentOptions
	// Build supplies non-interactive visual content; Label is still required for semantics/typeahead.
	Build func(*ui.Context, Theme)
}
```

### MenuContentOptions

```go
// MenuContentOptions overrides one submenu. Size and icons inherit from the root.
type MenuContentOptions struct {
	Label                    string
	Width, MaxHeight, Offset Optional[float32]
	Placement                Optional[Placement]
	Loop                     Optional[bool]
	Filter                   bool
	FilterFields             []string
	SearchExecution          Optional[SearchExecution]
	IgnoreFilter             Optional[bool]
	SearchTerm               *string
	FilterInput              *InputOptions
	OnSearchTermChange       func(string)
	Decoration
}
```

### Related types

```go
// MenuState is window-owned data. Never share one instance between independent menu triggers.
// Open can be set by the application; all other fields preserve keyboard/hover identity.
type MenuState struct {
	Open  bool
	Query string // Root filter draft when MenuOptions.SearchTerm is nil.
}

// Close dismisses every level and cancels local search/focus requests. It does
// not emit interaction callbacks or discard submitted command descriptors.
func (s *MenuState) Close()

// Searching reports pending local filtering in any mounted menu level.
func (s *MenuState) Searching() bool

// SetItems owns and validates the complete rich-menu tree. IDs are unique
// across levels; nested descriptor containers and style maps are copied.
// Assets, callbacks and explicit app-state bindings remain references. Call
// only at initialization or an actual data change, on the owning UI thread.
func (s *MenuState) SetItems(items []MenuItem)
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
	SearchImmediate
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

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `InputOptions` → [input.md](input.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Styles` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Overlays, menus, and navigation

#### DropdownMenu and ContextMenu

##### Choose the native or rich path

For plain commands, MyGo's `anchor.Menu` and `anchor.ContextMenu` are enough. They look like the platform's menus and support disabled and checked items, shortcut labels, and submenus:

```go
anchor.Menu(func(m *ui.Menu) {
    if m.Item("Duplicate").ID("duplicate").Chosen() {
        state.Duplicate()
    }
    m.Item("Unavailable").Disabled(true)
})
// For the same commands on secondary click or Shift+F10:
// anchor.ContextMenu(buildCommands)
```

Use DropdownMenu or ContextMenu for filtering, an app-controlled open state, custom row content, or part styles.

##### Create an action menu

DropdownMenu opens from a button. ContextMenu opens from a focusable area with a right-click, the Menu key, or Shift+F10.

```go
// In app setup. Submit again whenever an item changes, as Pin does.
var submit func()
submit = func() {
    state.Menu.SetItems([]nui.MenuItem{
        {ID: "pin", Label: "Pin", Checked: nui.Set(state.Pinned),
            OnSelect: func() { state.Pinned = !state.Pinned; submit() }},
        {ID: "export", Label: "Export", Children: []nui.MenuItem{
            {ID: "csv", Label: "CSV", OnSelect: state.ExportCSV},
            {ID: "pdf", Label: "PDF", Disabled: true},
        }},
    })
}
submit()

// In the view:
anchor := nui.Button(c, t, "Actions", nui.ButtonOptions{})
nui.DropdownMenu(c.Key("actions"), t, anchor, &state.Menu,
    nui.MenuOptions{Label: "Document actions"})
```

Submit items with `MenuState.SetItems` during setup and whenever a label, state, structure, or callback changes (see [Submitted data and SelectionState](select.md)). Keep one MenuState per window and trigger; your app can read and write `Open`.

A ContextMenu opens at the pointer position in window coordinates; another right-click only moves it. The Menu key and Shift+F10 open it at the target's bottom-left corner.

##### Menu items

| MenuItem field | Behavior |
| --- | --- |
| ID / Label / Description / Icon | Identity (unique across the tree), name, description, and icon |
| Kind | MenuAction (default), MenuLabel, or MenuSeparator; labels and separators need IDs too |
| Shortcut | Shown at the row's end, split on `+` into keys; not registered |
| Avatar / Loading | Loading, then Icon, then Avatar. Loading does not disable the item |
| Disabled | Prevents focus and activation |
| Color | A non-Neutral color tints the text, icon, and highlight |
| Checked / Radio | An explicitly set Checked gives checkbox semantics. Radio, a native extension, is used together with Checked; your app keeps the group mutually exclusive |
| OnCheckedChange / Close | A checked leaf reports its new value once. `Close: nui.Set(false)` keeps the menu open |
| Children / Content | A submenu, up to 32 levels; Content overrides its size, position, looping, filtering, and parts |
| UI / Build | Per-item parts, and custom row content (Label is still required; do not embed inputs or buttons) |
| OnSelect | A leaf closes the menu, returns focus to the trigger, then reports the selection. A parent only opens its submenu |

Menus use the [option row style](select.md). Width follows the visible rows (at least 128 DIP), so set Width for a fixed width. MaxHeight defaults to 320 DIP, and a menu never extends past the window, so every item can be reached by scrolling. DropdownMenu opens at BottomStart with an 8 DIP offset and ContextMenu at RightStart with 2 DIP; submenus open outward in the reading direction.

Each open level is virtualized: Build and Style run only for visible rows, so they must not perform actions.

##### Filtering and controlled state

`Filter: true` shows a search Input that receives focus when the menu opens. SearchTerm can bind a persistent string; otherwise `MenuState.Query` is used. FilterFields defaults to label and also accepts `description`, `id`, and `shortcut`. Matching is a case-insensitive substring match in the original order; IgnoreFilter shows the items as passed so your app can filter. Submenus filter only with their own `Content.Filter`. For background filtering, see [Search in large lists](select.md).

In the filter input, Escape first clears the query and then closes one level at a time, Enter activates the highlighted or first result, and Up and Down move focus into the results. (Nuxt UI keeps focus in the input with aria-activedescendant.) OnSearchTermChange reports user edits only.

Disabled closes the menu. DropdownMenu also disables its trigger; ContextMenu leaves the target's own input alone. OnOpenChange reports only root open and close changes caused by the user.

##### Keyboard and pointer

| Action | Behavior |
| --- | --- |
| ↑↓ / Home / End | Move among available items; Loop (default false) wraps around |
| → / ← | Open a submenu / return to the parent; swapped in RTL |
| Enter / Space | Activate the current item |
| Escape | Close the current level; closing the root restores focus to the anchor |
| Tab / Shift+Tab | Close the menu and continue the normal focus order |
| Typing | Case-insensitive prefix search; repeating a letter cycles matches |

Hovering an item for 180 ms opens its submenu. There is no diagonal pointer tolerance and no touch long-press, because MyGo input does not distinguish touch from mouse; provide a menu button or set `MenuState.Open` instead.

DropdownMenu adds an OnClick to the anchor without replacing its existing callback, so do not also toggle `Open` there. ContextMenu takes over the target's HandleInput. Menus are non-modal: an outside click closes the menu and still reaches its target.

#### Part index (excerpt)

| Component | Parts |
| --- | --- |
| DropdownMenu / ContextMenu | Panel, Header (group label), Item, Body, Leading, Label, Description, Trailing (row end), Indicator, SeparatorSlot, Editor (filter), EmptySlot |

### Options and defaults

#### Common options by component › Overlays and notifications (excerpt)

| Component | Common options and behavior |
| --- | --- |
| DropdownMenu / ContextMenu | Size MD and Loop false by default. Filter and SearchTerm enable filtering; MenuItem.Content configures a submenu |

### Inputs, selection, and fields

#### Select and InputMenu › Submitted data and SelectionState (excerpt)

| Component | Submit data with | Selection |
| --- | --- | --- |
| DropdownMenu, ContextMenu | `MenuState.SetItems` | None |

#### Select and InputMenu › Search in large lists (excerpt)

Listbox, SelectMenu, InputMenu, DropdownMenu, and ContextMenu filter their submitted data locally. SearchExecution chooses where:

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"fmt"
	"log"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Menu                                                 nui.MenuState
	Action, Query, SubQuery                              string
	Pinned, Reverse                                      bool
	Actions, CheckedChanges, OpenChanges, Queries        int
	TargetClicks                                         int
	TargetMoved                                          bool
	SubmitItems                                          func()
	ItemAvatar, ItemLoading, ItemDisabled, ItemSubFilter bool
	ItemLarge, NativePinned                              bool
	NativeAction                                         string
	NativeActions                                        int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	avatar, loading, disabled, subFilter, large := false, false, false, false, false
	if s.ItemAvatar != avatar || s.ItemLoading != loading || s.ItemDisabled != disabled || s.ItemSubFilter != subFilter || s.ItemLarge != large {
		s.ItemAvatar, s.ItemLoading, s.ItemDisabled, s.ItemSubFilter, s.ItemLarge = avatar, loading, disabled, subFilter, large
		s.SubmitItems()
	}

	var width nui.Optional[float32]

	left := float32(0)
	if s.TargetMoved {
		left = 32
	}
	anchor := nui.Button(c.Key("trigger"), t, "Right click here", nui.ButtonOptions{AccessibleLabel: "Right click here", Variant: nui.Outline}).Width(280).Height(64).AlignSelf(ui.Start).Margin(0, 0, 0, left).OnClick(func() { s.TargetClicks++ })
	nui.ContextMenu(c.Key("menu"), t, anchor, &s.Menu, nui.MenuOptions{SearchExecution: nui.SearchAuto, Label: "Project actions", Width: width, Placement: nui.Set(nui.RightStart), FilterFields: []string{"label", "description"}, SearchTerm: &s.Query, FilterInput: &nui.InputOptions{Label: "Action search", Clearable: true}, OnSearchTermChange: func(string) { s.Queries++ }, OnOpenChange: func(bool) { s.OpenChanges++ }})
	ui.Text(c, s.Action)
	ui.Textf(c, "Actions: %d · Checked changes: %d · Open changes: %d", s.Actions, s.CheckedChanges, s.OpenChanges)
	ui.Textf(c, "Query: %s · Changes: %d · Pinned: %v", s.Query, s.Queries, s.Pinned)
	nui.Button(c.Key("open-at-target"), t, "Open at target", nui.ButtonOptions{Variant: nui.Soft}).AlignSelf(ui.Start).OnClick(func() { s.Menu.Open = true })
	ui.Textf(c, "Target clicks: %d · Moved: %v", s.TargetClicks, s.TargetMoved)

	plain := nui.Button(c.Key("plain-commands"), t, "Plain commands", nui.ButtonOptions{Variant: nui.Soft}).AlignSelf(ui.Start)
	plain.ContextMenu(func(m *ui.Menu) {
		if m.Item("Duplicate command").ID("copy").Shortcut(ui.Ctrl, ui.KeyD).Chosen() {
			s.NativeAction = "Duplicated"
			s.NativeActions++
		}
		if m.Item("Unavailable command").ID("unavailable").Disabled(true).Chosen() {
			s.NativeAction = "Unavailable"
			s.NativeActions++
		}
		m.Separator()
		if m.Item("Pin command").ID("pin").Checked(s.NativePinned).Chosen() {
			s.NativePinned = !s.NativePinned
			s.NativeAction = "Pinned"
			s.NativeActions++
		}
		m.Submenu("Export format", func(m *ui.Menu) {
			if m.Item("CSV command").ID("csv").Chosen() {
				s.NativeAction = "CSV"
				s.NativeActions++
			}
		})
	})
	ui.Textf(c, "Plain actions: %d · Result: %s · Pinned: %v", s.NativeActions, s.NativeAction, s.NativePinned)
}

func main() {
	s := &example{}

	s.SubmitItems = func() {
		var avatar *nui.AvatarOptions
		icon := lucide.Pencil()
		if s.ItemAvatar {
			avatar = &nui.AvatarOptions{Alt: "Editor avatar", Text: "ED"}
			icon = nil
		}
		items := []nui.MenuItem{
			{ID: "edit", Label: "Edit", Description: "Change project details", Icon: icon, Avatar: avatar, Loading: s.ItemLoading, Shortcut: "Ctrl+E", OnSelect: func() { s.Action = "Edit"; s.Actions++ }},
			{ID: "copy", Label: "Duplicate", Description: "Copy this project", Icon: lucide.Copy(), OnSelect: func() { s.Action = "Duplicate"; s.Actions++ }},
			{ID: "archive", Label: "Archive", Disabled: s.ItemDisabled, Color: nui.Warning, OnSelect: func() { s.Action = "Archive"; s.Actions++ }},
			{ID: "separator", Kind: nui.MenuSeparator},
			{ID: "pin", Label: "Pinned", Checked: nui.Set(s.Pinned), Close: nui.Set(false), OnCheckedChange: func(v bool) { s.Pinned = v; s.CheckedChanges++; s.SubmitItems() }, OnSelect: func() { s.Action = "Pinned"; s.Actions++ }},
			{ID: "export", Label: "Export", Children: []nui.MenuItem{{ID: "csv", Label: "CSV", OnSelect: func() { s.Action = "CSV"; s.Actions++ }}, {ID: "json", Label: "JSON", OnSelect: func() { s.Action = "JSON"; s.Actions++ }}}, Content: &nui.MenuContentOptions{Filter: s.ItemSubFilter, SearchTerm: &s.SubQuery, FilterInput: &nui.InputOptions{Label: "Export search"}}},
			{ID: "reorder", Label: "Reverse actions", Close: nui.Set(false), OnSelect: func() { s.Reverse = !s.Reverse; s.Action = "Reordered"; s.SubmitItems() }},
			{ID: "move-target", Label: "Move target", Close: nui.Set(false), OnSelect: func() { s.TargetMoved = !s.TargetMoved }},
		}
		if s.ItemLarge {
			for i := range 10000 {
				label := fmt.Sprintf("Command %05d", i)
				items = append(items, nui.MenuItem{ID: fmt.Sprintf("command-%d", i), Label: label, OnSelect: func() { s.Action = label; s.Actions++ }})
			}
		}
		if s.Reverse {
			slices.Reverse(items)
		}
		s.Menu.SetItems(items)
	}
	s.SubmitItems()
	defer s.Menu.Close()
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "ContextMenu · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
