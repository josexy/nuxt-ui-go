<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# CommandPalette

Searchable command launcher with groups, nested sub-commands, and async search.

- Category: Advanced interaction and layout
- Functions: `CommandPalette`
- Types: `CommandPaletteOptions`, `CommandAction`, `CommandResults`, `CommandEvent`, `CommandResults`
- Theme key: `nui.ComponentCommandPalette` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`CommandPalette(theme, open, query, actions, options)` binds application opening and query signals. Actions are immutable snapshots with IDs unique across the hierarchy; publish a new slice when data changes. Keep the component mounted for shortcuts; closing releases its modal and local search work.

## Things to know

- Results fit their measured content up to 280 DIP by default, with scrolling for longer lists. Filtering to a few results or an empty state shrinks the region. The Panel slot can change the limit or request a fixed height.
- Local matching reuses the choice-search worker and searches label, description, suffix and keywords by default. Limit defaults to 200 and caps at 1000; grouped results are virtualized. SearchExecution chooses immediate/background work; SearchDelay delays only local query edits.
- Options.Results takes an application-owned CommandResults signal. Query/Parent must match the current inputs; pending, failed or mismatched results cannot execute. Query waits retain settled rows; source or level changes clear the old view.
- The application cancels requests, rejects obsolete generations even for the same query, and cleans up on unmount. CommandPaletteState, CommandIndex/NewCommandIndex, CommandMatch and QueryState/QueryTicket are removed.
- Native undo/redo updates the query signal without OnSearchTermChange; use Watch to follow every change. IME editing keys stay with composition; explicit shortcut chords follow native dispatch.
- Selection closes by default. Loading only shows an editor spinner, separate from external pending state. Switching RTL remounts the instance while keeping application signals.

## API

```go
// CommandPalette binds opening and query signals to a native modal launcher.
// Keep the component mounted for its shortcuts; the open content and its local
// search worker are released on close. Durable state belongs to the application.
func CommandPalette[I ui.ListValue[CommandAction], P CommandPaletteProps](t Theme, open *ui.Signal[bool], query *ui.Signal[string], actions I, props P)
```

### CommandPaletteOptions

```go
type CommandPaletteOptions struct {
	Title, Placeholder                                      string
	Limit                                                   int
	ShortcutKey                                             ui.Key
	ShortcutMods                                            ui.Modifiers
	DisableShortcut, Disabled                               bool
	Size                                                    Size
	SearchDelay                                             time.Duration
	SearchExecution                                         SearchExecution
	FilterFields                                            []string
	IgnoreFilter, PreserveGroupOrder                        bool
	Autofocus, SearchInput, Back                            Optional[bool]
	SearchInputOptions                                      *InputOptions
	Icon, ChildrenIcon, BackIcon, LoadingIcon, SelectedIcon *ui.SVG
	ShowIcon                                                Optional[bool]
	Loading, Loop                                           bool
	HighlightOnHover                                        Optional[bool]
	BackOptions                                             *ButtonOptions
	EmptyText                                               string
	BuildEmpty                                              func(Theme, func() string)
	OnSearchTermChange, OnHighlight, OnParentChange         func(string)
	OnSelectEvent                                           func(*CommandEvent)
	CloseOnSelect                                           Optional[bool]
	// Results switches to application-filtered publications; nil uses local search.
	Results  *ui.Signal[CommandResults]
	OnSelect func(string)
	Modal    ModalOptions
	Decoration
}
```

### CommandAction

```go
// CommandAction is immutable application data, with an ID unique across the
// whole hierarchy. Publish a new slice when actions or their children change.
type CommandAction struct {
	Key                                               ui.Key
	Mods                                              ui.Modifiers
	ID, Label, Description, Group, Keywords, Shortcut string
	Prefix, Suffix, Placeholder                       string
	Kbds                                              []string
	Icon                                              *ui.SVG
	Avatar                                            *AvatarOptions
	Chip                                              *ChipOptions
	Loading, Active, Disabled                         bool
	Children                                          []CommandAction
	OnSelect                                          func()
	OnSelectEvent                                     func(*CommandEvent)
	Decoration
}
```

### CommandResults

```go
// CommandResults is one application-owned publication. Query and Parent name
// what its items answer. Pending, errors and mismatched answers cannot activate.
// The application cancels requests and rejects stale completions before Set.
type CommandResults struct {
	Query, Parent string
	Items         []CommandAction
	Pending       bool
	Error         string
}
```

### CommandEvent

```go
type CommandEvent struct {
	ID string
	// contains filtered or unexported fields
}

func (e *CommandEvent) PreventDefault()
```

### CommandResults

```go
// CommandResults is one application-owned publication. Query and Parent name
// what its items answer. Pending, errors and mismatched answers cannot activate.
// The application cancels requests and rejects stale completions before Set.
type CommandResults struct {
	Query, Parent string
	Items         []CommandAction
	Pending       bool
	Error         string
}
```

### Related types

```go
type CommandPaletteProps interface {
	CommandPaletteOptions | func() CommandPaletteOptions
}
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

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ButtonOptions` → [button.md](button.md), `ChipOptions` → [chip.md](chip.md), `Decoration` → [theme.md](theme.md), `InputOptions` → [input.md](input.md), `ModalOptions` → [modal.md](modal.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### CommandPalette

##### Bind commands and the palette

Keep opening and query signals in the application. Actions are immutable data with unique, non-empty IDs across the whole hierarchy (up to 32 levels). Publish a new slice when they change. The component stays mounted while closed for its shortcuts; the native dialog and its search worker are released on close.

```go
open, query := ui.NewSignal(false), ui.NewSignal("")
actions := []nui.CommandAction{{ID: "save", Label: "Save workspace",
    Group: "Workspace", Key: ui.KeyS, Mods: ui.Ctrl, Shortcut: "Ctrl S",
    OnSelect: save}}
nui.CommandPalette(theme, open, query, actions, nui.CommandPaletteOptions{
    Title: "Workspace commands",
})
```

The constructor also accepts an actions signal/getter and an Options getter. Keep one instance per window. Ctrl+K opens/closes by default; ShortcutKey, ShortcutMods and DisableShortcut configure it. An action's Key/Mods registers its shortcut; Shortcut/Kbds only display text. Shortcuts use the current local actions even when the palette is closed or external results are shown. Resolve conflicts in the application.

##### Search, navigation and activation

| Option or behavior | Description |
| --- | --- |
| FilterFields | Searches label, description, suffix and keywords by default; case-insensitive fuzzy subsequences favor contiguous and word-start matches |
| SearchExecution | Shared choice-search policy: Auto uses a worker above 2,048 candidates; Immediate runs synchronously; Background always uses a worker |
| SearchDelay / IgnoreFilter | Delay local query edits / skip local matching; first search and source or filtering configuration replacement run immediately |
| Limit | 200 by default, capped at 1,000; only visible result rows are built |
| Groups / PreserveGroupOrder | Group results by ranked first occurrence, or preserve the source's group order |
| Children / Back | Enter a nested level; a back button or Backspace on an empty query returns |
| OnParentChange | Reports the parent ID, or empty at the root, including pruning a level removed by local data publication |

The query editor keeps focus and its draft through search and presentation changes. Up/Down/Home/End move the result highlight; Enter activates. IME composition keeps its editing keys; explicit command shortcut chords follow native dispatch and execute once. Disabling blocks editing, results and shortcuts. Hiding SearchInput transfers editor focus to the results list. The component retains its current nested level across closing; unmounting resets that private navigation state. Search has no pinyin, segmentation or accent folding.

OnSelectEvent can cancel a leaf command. An action's handler takes precedence over the root handler. A successful activation closes by default and calls the action's OnSelect and the root OnSelect exactly once. CloseOnSelect false keeps the palette open. Changes made by the cancellation handler invalidate the old activation. Repeated activation while open still reports each execution. App assignments and presentation changes are silent. Native query undo/redo updates the signal without OnSearchTermChange; use Watch when every query change must be observed.

##### Application-owned remote results

Set `Options.Results` to a `*ui.Signal[nui.CommandResults]`:

```go
results.Set(nui.CommandResults{Query: query.Peek(), Parent: parent,
    Pending: true})
// After your request finishes, publish on the UI thread only if still current:
results.Set(nui.CommandResults{Query: requestedQuery, Parent: requestedParent,
    Items: fetchedActions}) // or Error: "Search unavailable"
```

The library rejects activation while Pending, Error is non-empty, or Query/Parent differs from the current inputs. The application filters these results, cancels obsolete work and rejects old generations **including requests for the same query**. It also cancels on close and unmount.

Query changes retain the last settled rows or empty view while waiting, with activation blocked. Local source replacement and level changes clear the old view. Results, errors and empty content fit their measured height up to 280 DIP; longer results scroll. The Panel slot can override this limit or request a fixed height. Loading only adds an editor spinner and does not block ready results. The searching status is visually hidden; errors are visible. Both announce once on appearance/change while exposed. Actual screen-reader output remains platform-dependent.

CommandPaletteState, CommandIndex/NewCommandIndex, CommandMatch, QueryState/QueryTicket, Search callbacks, Refresh and Close methods are removed. State uses signals; local filtering reuses the choice-search worker; remote policy belongs to the application.

Root styles the dialog panel; Editor, BackSlot and Panel style the editor, return button and result region. List, Label, Item, Body, ItemLeadingSlot, ItemLabelSlot, ItemLabelPrefixSlot, ItemLabelSuffixSlot, Description, ItemTrailingSlot, Indicator and EmptySlot style the command list. Per-action Slots override corresponding row parts. Modal.Slots configures the other dialog parts. Use SearchInputOptions for input adornments; there is no separate list loading view.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| CommandPalette | opening/query signals, immutable actions, optional CommandResults signal | Root (modal), Editor, BackSlot, Panel, List, Label, Item, Body, ItemLeadingSlot, ItemLabelSlot, ItemLabelPrefixSlot, ItemLabelSuffixSlot, Description, ItemTrailingSlot, Indicator, EmptySlot |

### Inputs, selection, and fields

#### Select and InputMenu › Option row appearance (excerpt)

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

### Migrating to the run-once API

#### Tree hierarchy and application-owned loading › CommandPalette

Use `CommandPalette(theme, open, query, actions, options)` with app-owned signals and immutable actions. Remove CommandPaletteState, CommandIndex/NewCommandIndex, CommandMatch, QueryState/QueryTicket, Search callbacks and Refresh/Close calls. Local fuzzy matching uses the shared choice-search worker; SearchExecution controls its execution policy. Remote results use `Options.Results *ui.Signal[CommandResults]` and OnParentChange. Applications own filtering, cancellation, generation checks and cleanup; mismatched/pending/error results are inert. Native undo/redo changes the query signal without OnSearchTermChange.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Affected: Input, Textarea, InputMenu, InputTags, PinInput, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

#### Accessibility and motion (excerpt)

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Open                            *ui.Signal[bool]
	Query, Parent, Selected, Status *ui.Signal[string]
	Actions                         *ui.Signal[[]nui.CommandAction]
	Results                         *ui.Signal[nui.CommandResults]
	Calls, Edits, Requests          *ui.Signal[int]
	Cleanup                         func()
}

func (app *model) view(theme nui.Theme) {
	version := 0
	closed := false
	var previous, finish func(bool)
	app.Cleanup = func() { closed = true; version++ }
	ui.OnCleanup(app.Cleanup)
	type request struct {
		open, manual  bool
		query, parent string
	}
	ui.Watch(func() request { return request{app.Open.Get(), false, app.Query.Get(), app.Parent.Get()} }, func(r, _ request) {
		version++
		previous, finish = finish, nil
		if !r.open || !r.manual {
			return
		}
		current := version
		app.Requests.Set(app.Requests.Peek() + 1)
		app.Status.Set("Waiting for result")
		app.Results.Set(nui.CommandResults{Query: r.query, Parent: r.parent, Pending: true})
		finish = func(fail bool) {
			if closed || current != version {
				if !closed {
					app.Status.Set("Stale result rejected")
				}
				return
			}
			if fail {
				app.Results.Set(nui.CommandResults{Query: r.query, Parent: r.parent, Error: "Search unavailable"})
				app.Status.Set("Request failed")
				return
			}
			items := app.Actions.Peek()
			if r.parent != "" {
				for _, a := range items {
					if a.ID == r.parent {
						items = a.Children
						break
					}
				}
			}
			rows := []nui.CommandAction{}
			for _, a := range items {
				if strings.Contains(strings.ToLower(a.Label+" "+a.Description+" "+a.Suffix+" "+a.Keywords), strings.ToLower(r.query)) {
					rows = append(rows, a)
				}
			}
			app.Results.Set(nui.CommandResults{Query: r.query, Parent: r.parent, Items: rows})
			app.Status.Set("Result received")
		}
	})
	ui.DynamicOn(func() bool { return false }, func(rtl bool) {
		direction := ui.LeftToRight
		if rtl {
			direction = ui.RightToLeft
		}
		ui.Column().Direction(direction).Children(func() {
			nui.Button(theme, "Open commands", nui.ButtonOptions{}).OnClick(func() { app.Open.Set(true) })
			nui.CommandPalette(theme, app.Open, app.Query, app.Actions, func() nui.CommandPaletteOptions {
				protect := true
				return nui.CommandPaletteOptions{Title: "Command palette", SearchDelay: time.Duration(0), CloseOnSelect: nui.Set(true), SearchInput: nui.Set(true), ShowIcon: nui.Set(true), DisableShortcut: true,
					OnParentChange: app.Parent.Set,
					OnSelectEvent: func(e *nui.CommandEvent) {
						if protect && e.ID == "protected" {
							e.PreventDefault()
							app.Status.Set("Activation prevented")
						}
					},
					OnSelect: func(id string) {
						app.Selected.Set(id)
						app.Calls.Set(app.Calls.Peek() + 1)
						app.Status.Set("Command completed")
					},
					OnSearchTermChange: func(string) { app.Edits.Set(app.Edits.Peek() + 1) },
					Modal: nui.ModalOptions{Footer: func(nui.Theme) {
						ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							ui.Show(func() bool { return false }, func() {
								ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
									nui.Button(theme, "Try stale result", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
										if previous != nil {
											previous(false)
										}
									})
									nui.Button(theme, "Complete search", nui.ButtonOptions{}).OnClick(func() {
										if finish != nil {
											finish(false)
										}
									})
									nui.Button(theme, "Fail search", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
										if finish != nil {
											finish(true)
										}
									})
								})
							})
							ui.Text(func() string {
								return fmt.Sprintf("Command: %s · Calls: %d · Edits: %d", app.Selected.Get(), app.Calls.Get(), app.Edits.Get())
							})
							ui.Text(func() string { return fmt.Sprintf("%s · Requests: %d", app.Status.Get(), app.Requests.Get()) })
						})
					}},
				}
			})
		})
	})
	ui.Text(func() string { return fmt.Sprintf("Command: %s · Calls: %d", app.Selected.Get(), app.Calls.Get()) })
}

func main() {
	app := &model{}
	app.Open = ui.NewSignal(false)
	app.Query, app.Parent, app.Selected, app.Status = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("Ready")
	app.Calls, app.Edits, app.Requests = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	app.Results = ui.NewSignalFunc(nui.CommandResults{}, nil)
	app.Actions = ui.NewSignalFunc([]nui.CommandAction{
		{ID: "create", Label: "Create document", Prefix: "File", Suffix: "Local", Description: "Start a blank invoice", Group: "Files", Keywords: "new", Icon: lucide.FilePlus(), Kbds: []string{"Ctrl", "N"}},
		{ID: "appearance", Label: "Appearance options", Placeholder: "Choose a theme…", Group: "Preferences", Children: []nui.CommandAction{{ID: "light", Label: "Light workspace", Icon: lucide.Sun()}, {ID: "dark", Label: "Dark workspace", Icon: lucide.Moon()}}},
		{ID: "profile", Label: "Personal workspace", Description: "Your account and documents", Group: "Files", Avatar: &nui.AvatarOptions{Text: "LC", Alt: "Lin Chen"}, Decoration: nui.Decoration{Slots: nui.Slots{nui.ItemLabelSlot: s.FontWeight(600)}}},
		{ID: "status", Label: "Service status", Group: "Status", Chip: &nui.ChipOptions{Color: nui.Success}},
		{ID: "sync", Label: "Background sync", Group: "Status", Loading: true, Disabled: true},
		{ID: "protected", Label: "Protected command", Group: "Actions"},
	}, nil)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "CommandPalette · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
