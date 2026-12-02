<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Tree

Display hierarchical tree data with expansion, lazy loading, and linked selection.

- Category: Forms and data
- Functions: `Tree`
- Types: `TreeOptions`, `TreeNode`, `TreeState`, `TreeEvent`, `TreeItemState`
- Theme key: `nui.ComponentTree` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Call `SetNodes` only when data changes, assigning each node a stable, unique `ID`. `Selection` holds selected IDs, `Outline.Open` holds expanded IDs, and `Active` tracks keyboard highlight. By default, clicking selects and toggles expansion, while `Enter`/`Space` selects and Left/Right expand/collapse; `OnSelect`/`OnToggle` can cancel via `PreventDefault`.

## Things to know

- Parent-child selection applies to loaded, enabled nodes, stops at disabled nodes, and does not auto-select children loaded later.
- Both `Nested` and flat layouts are natively virtualized. Keep custom leading/trailing builders display-only; rows and keyboard handle interaction.
- Loaded empty branches keep expanded state without fallback folder or chevron icons.
- Custom parts alone do not traverse folded descendants for mixed state. Unlinked modes always report Indeterminate=false and clear old linked summaries before building. Expanded-ID checks and linked-selection reconciliation still have data-dependent costs.

## API

```go
func Tree(c *ui.Context, t Theme, s *TreeState, o TreeOptions) ui.Element
```

### TreeOptions

```go
type TreeOptions struct {
	Label, EmptyText                    string
	Height                              float32
	Color                               Color
	Size                                Size
	Disabled, Multiple                  bool
	SelectionBehavior                   SelectionBehavior // Default: SelectionToggle.
	PropagateSelect, BubbleSelect, Loop bool
	// Nested defaults to true: draw ancestor guides and inset child rows.
	// Both modes use the same flat, virtualized native row model, not nested DOM.
	Nested                                    Optional[bool]
	ExpandOnClick                             Optional[bool] // Default true; Enter/Space only select.
	ExpandedIcon, CollapsedIcon, TrailingIcon *ui.SVG
	// Build replaces non-interactive row content, after the leading icon.
	Build                       func(*ui.Context, Theme, TreeItemState)
	BuildLeading, BuildTrailing func(*ui.Context, Theme, TreeItemState)
	OnSelect, OnToggle          func(*TreeEvent)
	OnChange                    func()         // Once when an interaction changes selection.
	OnExpandedChange            func([]string) // User expansion changes, as sorted stable IDs.
	OnLoad                      func(string, TreeTicket)
	Decoration
}
```

### TreeNode

```go
type TreeNode struct {
	ID, Label       string
	Icon            *ui.SVG
	TrailingIcon    *ui.SVG
	Children        []TreeNode
	Lazy            bool
	Disabled        bool
	DefaultExpanded bool
	OnSelect        func(*TreeEvent)
	OnToggle        func(*TreeEvent)
	Decoration
}
```

### TreeState

```go
type TreeState struct {
	Outline   ui.OutlineState[string]
	Selection ui.Selection[string]

	RowBuilds int
	// Active is the keyboard highlight, independent of selection.
	Active string
}

// Close invalidates pending loads when the owning view is disposed.
func (s *TreeState) Close()

// CompleteLoad must be called on the window's UI thread. Collapsed/replaced requests are rejected.
func (s *TreeState) CompleteLoad(ticket TreeTicket, children []TreeNode, err error) bool

func (s *TreeState) Depth(row int) int

func (s *TreeState) Error(id string) string

func (s *TreeState) Item(row int) string

func (s *TreeState) Retry(id string)

func (s *TreeState) Roots() []string

// Rows, Item and Depth describe the last built visible model. Outline.Open and
// Outline.List remain the persistent expansion and scrolling state; the legacy
// Outline.Rows/Item/Depth methods are no longer populated.
func (s *TreeState) Rows() int

// SetExpanded changes expansion without emitting interaction callbacks. Unlike
// direct Open edits, it invalidates pending loads immediately, even if reopened
// before the next frame. All state methods must run on the window's UI thread.
func (s *TreeState) SetExpanded(id string, expanded bool)

func (s *TreeState) SetNodes(nodes []TreeNode)
```

### TreeEvent

```go
// TreeEvent describes the state before an interaction. A node handler overrides
// the corresponding TreeOptions handler. PreventDefault cancels that action only.
type TreeEvent struct {
	ID                 string
	Selected, Expanded bool
	// contains filtered or unexported fields
}

func (e *TreeEvent) PreventDefault()
```

### TreeItemState

```go
// TreeItemState is a snapshot for synchronous, non-interactive row content.
type TreeItemState struct {
	ID, Label                                  string
	Level                                      int
	Selected, Expanded, Indeterminate, Loading bool
}
```

### Related types

```go
type SelectionBehavior uint8

const (
	SelectionToggle SelectionBehavior = iota
	SelectionReplace
)
```

```go
type TreeTicket struct {
	// contains filtered or unexported fields
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Tree

##### Store nodes, selection, and expansion

TreeState.SetNodes takes TreeNodes and checks that every ID is non-empty and unique.

| State | Purpose |
| --- | --- |
| `state.Outline.Open` | Expanded IDs |
| `state.Selection` | Selected IDs |
| `state.Active` | The keyboard-highlighted ID |

By default a click selects a row and toggles it (`ExpandOnClick: nui.Set(false)` turns the toggle off); arrow keys navigate, and Enter and Space select. Multiple enables multiple selection, SelectionBehavior chooses toggle or replace, PropagateSelect and BubbleSelect link parents and children, and Loop wraps navigation.

Nodes can be Disabled, and OnSelect and OnToggle can cancel an action. Linking applies only to loaded nodes, and children loaded later do not inherit the selection. OnChange reports selection changes and OnExpandedChange expansion changes, both for user actions only.

##### Indentation and virtualization

`Nested` (default true) shows guide lines and indents each row's background; `nui.Set(false)` makes rows full-width with indented content. Rows are virtualized. Tree builds its own index of visible rows from `Outline.Open` and `Outline.List`, so other `Outline` fields such as `Generation` have no effect. Use `state.Rows()`, `Item()`, and `Depth()` to query visible rows.

##### Lazy loading

A node with `Lazy: true` and nil Children calls `OnLoad(id, ticket)` once when it is visible and expanded. Load in the background and return the result with `CompleteLoad(ticket, children, err)` in `Window.Update`. A failed load shows Retry. Collapsing the node or an ancestor, replacing the data, retrying, or Close invalidates the ticket. A true result means the result was accepted, possibly with an error.

SetNodes removes selected and expanded IDs that no longer exist. An empty tree shows EmptyText.

Each node's UI and Style override the tree's Item, Leading, Label, and Trailing parts. BuildLeading, BuildTrailing, and Build replace the icons and the content and should build display content only; they receive Indeterminate only with BubbleSelect or PropagateSelect. A loaded empty branch gets no folder icon or arrow; set Icon for a folder look. There is no drag and drop.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| Tree | Root, List, Item, Leading, Label, Trailing, Indicator, EmptySlot |

### Compatibility and known limitations

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Table / Tree | Virtual lists with stable IDs. Table: multi-column and manual sorting, keyboard-sortable headers, focus-dependent selection colors, change notifications, loading content. Tree: linked selection for loaded nodes | No TanStack configuration, nui frozen-column API, multi-level headers, grouping, or tree drag and drop. Default Table configuration builds all columns of visible rows |

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| Tree | Tree roles, levels, selection, and the active item are exposed, but not `ui.Outline`'s expand and collapse actions |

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
	Tree                       nui.TreeState
	Ticket                     nui.TreeTicket
	Changes, Expansions, Loads int
	Result                     string
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	direction := ui.LeftToRight

	ui.Column(c.Key("direction")).Direction(direction).Children(func() {
		nui.Tree(c.Key("tree"), t, &s.Tree, nui.TreeOptions{Label: "Project files", Height: 280, Nested: nui.Set(true), SelectionBehavior: nui.SelectionToggle, ExpandOnClick: nui.Set(true),
			OnSelect: func(e *nui.TreeEvent) {
			},
			OnToggle: func(e *nui.TreeEvent) {
			},
			OnChange: func() { s.Changes++ }, OnExpandedChange: func([]string) { s.Expansions++ },
			OnLoad: func(_ string, ticket nui.TreeTicket) { s.Ticket = ticket; s.Loads++; s.Result = "Loading remote files" }})
	})
	ui.Row(c).Wrap().Gap(8).Children(func() {
		nui.Button(c.Key("collapse"), t, "Collapse remote", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Tree.SetExpanded("remote", false); s.Result = "Remote branch collapsed" })
		nui.Button(c.Key("complete"), t, "Complete empty load", nui.ButtonOptions{Variant: nui.Outline, Disabled: s.Loads == 0}).OnClick(func() {
			if s.Tree.CompleteLoad(s.Ticket, nil, nil) {
				s.Result = "Remote directory is empty"
			} else {
				s.Result = "Stale completion rejected"
			}
		})
	})
	ui.Textf(c, "Selected IDs: %v", slices.Sorted(s.Tree.Selection.All()))
	ui.Textf(c, "Selection changes: %d · Expansion changes: %d", s.Changes, s.Expansions)
	ui.Textf(c, "%s · Loads: %d", s.Result, s.Loads)
}

func main() {
	s := &example{}

	s.Tree.SetNodes([]nui.TreeNode{
		{ID: "src", Label: "src", DefaultExpanded: true, Children: []nui.TreeNode{
			{ID: "main", Label: "main.go", Icon: lucide.FileCode(), Decoration: nui.Decoration{UI: nui.Styles{nui.Label: {Weight: nui.Set(600)}}}},
			{ID: "theme", Label: "theme.go", Icon: lucide.FileCode()},
			{ID: "components", Label: "components", DefaultExpanded: true, Children: []nui.TreeNode{{ID: "button-file", Label: "button.go", Icon: lucide.FileCode()}, {ID: "input-file", Label: "input.go", Icon: lucide.FileCode()}}},
			{ID: "locked", Label: "generated.go (disabled)", Disabled: true},
		}},
		{ID: "docs", Label: "docs", Children: []nui.TreeNode{{ID: "readme", Label: "README.md", Icon: lucide.FileText()}}},
		{ID: "remote", Label: "Remote files", Lazy: true},
	})
	s.Result = "Ready"
	defer s.Tree.Close()
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Tree · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
