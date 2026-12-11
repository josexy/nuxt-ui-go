<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Tree

Display a native virtual tree with independent selection, expansion sets and application-owned children.

- Category: Forms and data
- Functions: `Tree`, `TreeMultiple`
- Types: `TreeOptions`, `TreeNode`, `TreeEvent`, `TreeItemState`
- Theme key: `nui.ComponentTree` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Tree(theme, value, expanded, items, options)` binds a single ID; `TreeMultiple` binds a `*ui.Set[string]`. Expansion uses its own set. Publish immutable TreeNode snapshots when data changes, with IDs unique and stable across the hierarchy. Parent and child choices are independent.

## Things to know

- PropagateSelect, BubbleSelect, Indeterminate, Lazy, OnLoad, TreeTicket and TreeState are removed. Applications compute their own aggregate selection when needed.
- Run real I/O in a goroutine, publish through a captured Context.Post and cancel with context.Context.
- Nil Children means a leaf; an empty non-nil slice remains an expandable branch. DefaultExpanded applies only when a new ID enters the instance.
- Custom builders receive a state getter: read it from bindings and keep content display-only. Indicator Background/Width styles ancestor lines. Native TreeBase virtualizes rows; indexing, expansion reconciliation and per-row guide costs depend on data size or depth.
- Pointer and keyboard actions use cancellable callbacks. Native assistive expansion actions write the expansion set directly; Watch the set to observe expansion from every source.

## API

```go
// Tree binds one selected ID and expanded IDs to an immutable hierarchy.
func Tree[I ui.ListValue[TreeNode], P TreeProps](t Theme, value *ui.Signal[string], expanded *ui.Set[string], items I, props P) ui.Element

// TreeMultiple binds independently chosen keys. Choosing a parent never chooses
// descendants; children published later start unselected.
func TreeMultiple[I ui.ListValue[TreeNode], P TreeProps](t Theme, selected, expanded *ui.Set[string], items I, props P) ui.Element
```

### TreeOptions

```go
// TreeOptions styles the native hierarchy. Loading and linked-selection policy
// belong to the application. Builders run once per mounted content region.
type TreeOptions struct {
	Label, EmptyText                          string
	Height                                    float32
	Color                                     Color
	Size                                      Size
	Disabled, Loop                            bool
	SelectionBehavior                         SelectionBehavior
	Nested, ExpandOnClick                     Optional[bool]
	ExpandedIcon, CollapsedIcon, TrailingIcon *ui.SVG
	Build, BuildLeading, BuildTrailing        func(Theme, func() TreeItemState)
	OnSelect, OnToggle                        func(*TreeEvent)
	OnChange                                  func()
	OnExpandedChange                          func([]string)
	Decoration
}
```

### TreeNode

```go
// TreeNode is application data. Publish a fresh hierarchy when children change;
// IDs must be unique across it. Nil Children is a leaf; an empty non-nil slice
// is a branch whose children the application may still be loading.
type TreeNode struct {
	ID, Label                 string
	Icon, TrailingIcon        *ui.SVG
	Children                  []TreeNode
	Disabled, DefaultExpanded bool
	OnSelect, OnToggle        func(*TreeEvent)
	Decoration
}
```

### TreeEvent

```go
// TreeEvent describes the node before an action. A node handler overrides the
// matching tree handler. PreventDefault cancels only that action.
type TreeEvent struct {
	ID                 string
	Selected, Expanded bool
	// contains filtered or unexported fields
}

func (e *TreeEvent) PreventDefault()
```

### TreeItemState

```go
// TreeItemState describes one row. A custom builder receives a getter for this
// state: read it from property bindings, not once in the builder's body.
type TreeItemState struct {
	ID, Label          string
	Level              int
	Selected, Expanded bool
}
```

### Related types

```go
type TreeProps interface {
	TreeOptions | func() TreeOptions
}
```

```go
// SelectionBehavior is what choosing an item of a Listbox does to the
// selection.
type SelectionBehavior uint8

const (
	// SelectionToggle adds an item of a ListboxMultiple or takes it out,
	// and takes the chosen item of a Listbox out.
	SelectionToggle SelectionBehavior = iota
	// SelectionReplace makes the item the only one chosen; Shift with the
	// arrows chooses a range in a ListboxMultiple.
	SelectionReplace
)
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Tree

`Tree(theme, value, expanded, items, options)` takes a selected-ID signal and an expanded-ID set. `TreeMultiple` takes a selection set instead of that signal. Items accept a slice, getter, signal or memo of `[]TreeNode`. IDs must be non-empty and unique across the hierarchy; publish fresh immutable snapshots instead of mutating their slices. Selection is independent: choosing a parent or child does not change any other node.

The native TreeBase owns hierarchy, virtual rows, levels and expansion accessibility. The wrapper retains a separate keyboard highlight and cancellable activation. Up/Down, Home/End, PageUp/PageDown and typeahead move the highlight; Enter/Space chooses. Left/Right collapse/expand or move to the parent/first enabled child, mirrored in RTL. Disabled nodes are skipped. Loop wraps Up/Down. SelectionToggle is the default; SelectionReplace replaces on a plain activation, Ctrl/Cmd toggles, and Shift extends a visible range in multiple mode. Ctrl/Cmd+A selects enabled visible nodes.

A row click selects and toggles expansion by default; ExpandOnClick=false leaves expansion to the arrow and keys. OnSelect and OnToggle receive pre-action TreeEvent state; PreventDefault cancels only that action, and a node's handler overrides the matching tree handler. Publishing replacement data in a handler cancels the old action. OnChange reports effective user-selection changes; OnExpandedChange reports pointer/key expansion changes as sorted IDs. Application writes, pruning removed keys, default expansion and child publication are silent. Native assistive expansion actions directly write the bound expansion set; Watch that set when every source matters.

Nil Children means a leaf; an empty non-nil slice remains an expandable branch, with the native expansion metadata and a folder/arrow. DefaultExpanded applies only when a new ID enters the mounted instance, so updating children never reopens an existing collapsed branch. Removed node IDs are pruned from selection and expansion. Store initial expansion in the application set when it must persist across unmount/remount.

Nested defaults to true: child surfaces are inset and ancestor lines are drawn even with ancestors offscreen. False keeps full-width surfaces and indents their content. Both retain native virtualization. Root, List, Item, Leading, Label, Trailing, Indicator and EmptySlot styles use Slots; a node's Item/Leading/Label/Trailing override tree-level styles. Indicator Background and Width control guide lines. Custom Build/BuildLeading/BuildTrailing callbacks receive a `func() TreeItemState`; use that getter inside property bindings and keep the content non-interactive. Builders run once per content mounting, not on every selection change.

TreeState, TreeTicket, Lazy, OnLoad, CompleteLoad, Retry and Close are removed, as are PropagateSelect/BubbleSelect and Indeterminate/Loading row summaries. Applications compute cascading selection or loading/error presentation explicitly. For real I/O, capture the window Context in the view, start a context-cancellable goroutine from a handler/Watch, publish with Context.Post, and reject results after request/data replacement or unmount. Keep these requests in application code, outside the component.

Only visible rows and native overscan are built. Publishing a hierarchy validates/indexes its nodes; expansion updates traverse visible branches. Each shown row's guide elements depend on its depth. These costs are data-dependent, not constant for every tree shape. There is no tree drag and drop.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| Tree | Root, List, Item, Leading, Label, Trailing, Indicator, EmptySlot |

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Tree / TreeMultiple | Primary, MD, 320 DIP; Nested=true, ExpandOnClick=true, SelectionToggle; expansion and selection in application signals/sets |

#### Selection and pagination › Single selection, multiple selection, and reselecting (excerpt)

| Component or option | Behavior |
| --- | --- |
| `Tree(*ui.Signal[string])` / `TreeMultiple(*ui.Set[string])` | Independent choices; both take an expanded-key set. Choosing a parent never chooses descendants; applications own child loading |

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Tree / TreeMultiple | Selected ID or independent key set plus expansion set and immutable nodes; remove TreeState, linked selection and lazy-load tickets. Applications own loading and aggregation |

#### Tree hierarchy and application-owned loading

Replace TreeState with reactive TreeNode items, a selected-ID signal (`Tree`) or independent selection set (`TreeMultiple`), and an expanded-ID set. Call `Tree(theme, selected, expanded, items, options)` without Context; remove Multiple from options. Replace UI/Style with Slots. Builders now take `(Theme, func() TreeItemState)`; use the getter in bindings to follow selected/expanded state without rebuilding rows.

Remove PropagateSelect, BubbleSelect, Indeterminate, Lazy, OnLoad, TreeTicket, CompleteLoad, Retry, Error, Close and Outline/RowBuilds access. Compute aggregate selection and loading/error state in application code, cancel I/O on replacement/unmount and reject stale results before publishing fresh children. Publishing children never expands a collapsed branch. An empty non-nil Children slice is now an expandable native branch; use nil for a leaf. DefaultExpanded is per mounted instance; application-owned expanded keys persist across remounts. See Tree for callbacks, native assistive expansion and scalability boundaries.

##### Navigation and header/footer layouts

Replace NavigationState with an active-ID signal and expanded-ID set: `NavigationMenu(theme, active, expanded, items, options)`. Nil expanded state is instance-local. Publish immutable NavigationItem snapshots; labels, order and options bind in place. DefaultOpen initializes newly introduced IDs, while Single reconciles open siblings in data order without user callbacks. Native menus/side popovers replace the old popup state; compact placement takes effect per opening. Full collapse/chevron transitions use native animation, and Reduced/Off settle geometry immediately.

HeaderLayout/FooterLayout builders now take `func(Theme)` and run once per mounted region. Use signals inside their bindings so title, styles and optional sibling regions preserve action editors. FooterColumns accepts snapshots/signals/getters and Options values/getters; columns and links retain their IDs. Replace UI/Style with Slots throughout. The header demo composes Slideover directly; Sidebar retains its separate layout example. See [advanced layouts](header.md).

### Compatibility and known limitations

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Table / Tree | Virtual lists with stable IDs. Table: multi-column and manual sorting, keyboard-sortable headers, focus-dependent selection colors, change notifications, loading content. Tree: native hierarchy and independent single/multiple selection with application-owned child loading | No TanStack configuration, nui frozen-column API, multi-level headers, grouping, or tree drag and drop. Default Table configuration builds all columns of visible rows |

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| Tree | Native tree roles, levels, selection, active item and expansion actions. Native assistive expansion writes the bound set directly; pointer/key cancellation and notifications belong to the wrapper |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value                                     *ui.Signal[string]
	Selected, Expanded                        *ui.Set[string]
	Nodes                                     *ui.Signal[[]nui.TreeNode]
	Changes, Expansions, Loads, Cancellations *ui.Signal[int]
	Pending                                   *ui.Signal[bool]
	Result                                    *ui.Signal[string]
	Cleanup                                   func()
}

func (app *model) view(theme nui.Theme) {
	c := ui.Current()
	version := 0
	closed := false
	var stop func()
	cancel := func() {
		version++
		if stop != nil {
			stop()
			stop = nil
		}
		if app.Pending.Peek() {
			app.Cancellations.Set(app.Cancellations.Peek() + 1)
			app.Pending.Set(false)
		}
	}
	publish := func() {
		cancel()
		nodes := slices.Clone(app.Nodes.Peek())
		nodes[2].Children = []nui.TreeNode{{ID: "remote-child", Label: "downloaded.go", Icon: lucide.FileCode()}}
		app.Nodes.Set(nodes)
		app.Result.Set("Child published")
	}
	app.Cleanup = func() { closed = true; cancel() }
	ui.OnCleanup(app.Cleanup)
	ui.Watch(func() bool { return app.Expanded.Has("remote") }, func(open, _ bool) {
		if closed {
			return
		}
		if !open {
			cancel()
			return
		}
		if len(app.Nodes.Peek()[2].Children) != 0 {
			return
		}
		cancel()
		request := version
		app.Pending.Set(true)
		app.Loads.Set(app.Loads.Peek() + 1)
		app.Result.Set("Loading remote files")
		stop = c.After(2*time.Second, func() {
			if closed || request != version || !app.Expanded.PeekHas("remote") {
				return
			}
			app.Pending.Set(false)
			publish()
		})
	})
	options := func() nui.TreeOptions {
		protect := false
		return nui.TreeOptions{Label: "Project files", Height: 280, Nested: nui.Set(true), SelectionBehavior: nui.SelectionToggle, ExpandOnClick: nui.Set(true),
			OnSelect: func(e *nui.TreeEvent) {
				if protect && e.ID == "src" {
					e.PreventDefault()
					app.Result.Set("src selection prevented")
				}
			},
			OnToggle: func(e *nui.TreeEvent) {
				if protect && e.ID == "src" {
					e.PreventDefault()
					app.Result.Set("src toggle prevented")
				}
			},
			OnChange: func() { app.Changes.Set(app.Changes.Peek() + 1) }, OnExpandedChange: func([]string) { app.Expansions.Set(app.Expansions.Peek() + 1) }}
	}
	ui.DynamicOn(func() struct{ Multiple, RTL bool } { return struct{ Multiple, RTL bool }{false, false} }, func(setup struct{ Multiple, RTL bool }) {
		direction := ui.LeftToRight
		if setup.RTL {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Style(s.Width(s.Fill)).Children(func() {
			if setup.Multiple {
				nui.TreeMultiple(theme, app.Selected, app.Expanded, app.Nodes, options)
			} else {
				nui.Tree(theme, app.Value, app.Expanded, app.Nodes, options)
			}
		})
	})
	ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
		nui.Button(theme, "Collapse remote", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { cancel(); app.Expanded.Delete("remote"); app.Result.Set("Remote branch collapsed") })
		nui.Button(theme, "Publish cached child", nui.ButtonOptions{Variant: nui.Outline}).OnClick(publish)
		nui.Button(theme, "Reset remote", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
			cancel()
			app.Expanded.Delete("remote")
			nodes := slices.Clone(app.Nodes.Peek())
			nodes[2].Children = []nui.TreeNode{}
			app.Nodes.Set(nodes)
			app.Result.Set("Remote reset")
		})
	})
	ui.Text(func() string {
		keys := app.Selected.Keys()
		slices.Sort(keys)
		return fmt.Sprintf("Selected: %s · IDs: %v", app.Value.Get(), keys)
	})
	ui.Textf("Selection changes: %d · Expansion changes: %d", app.Changes, app.Expansions)
	ui.Textf("%s · Loads: %d · Cancelled: %d", app.Result, app.Loads, app.Cancellations)
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("")
	app.Selected, app.Expanded = ui.NewSet[string](), ui.NewSet("src")
	app.Nodes = ui.NewSignalFunc([]nui.TreeNode{
		{ID: "src", Label: "src", Children: []nui.TreeNode{{ID: "main", Label: "main.go", Icon: lucide.FileCode(), Decoration: nui.Decoration{Slots: nui.Slots{nui.Label: s.FontWeight(600)}}}, {ID: "theme", Label: "theme.go", Icon: lucide.FileCode()}, {ID: "locked", Label: "generated.go (disabled)", Disabled: true}}},
		{ID: "docs", Label: "docs", Children: []nui.TreeNode{{ID: "readme", Label: "README.md", Icon: lucide.FileText()}}},
		{ID: "remote", Label: "Remote files", Children: []nui.TreeNode{}},
	}, nil)
	app.Changes, app.Expansions, app.Loads, app.Cancellations = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	app.Pending, app.Result = ui.NewSignal(false), ui.NewSignal("Ready")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Tree · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
