<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# CommandPalette

Searchable command launcher with groups, nested sub-commands, and async search.

- Category: Advanced interaction and layout
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `CommandPalette`
- Types: `CommandPaletteOptions`, `CommandAction`, `CommandMatch`, `CommandPaletteState`, `CommandEvent`, `CommandIndex`
- Theme key: `nui.ComponentCommandPalette` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Build an immutable index with `NewCommandIndex` and store it in a persistent `CommandPaletteState` (call `SetIndex` only when data changes). Keep rendering `CommandPalette` while closed so shortcuts and focus restoration work. `OnSelect` receives executed IDs; `OnSelectEvent` can cancel beforehand.

## Things to know

- Built-in search matches `label`, `description`, `suffix`, and `keywords` (up to 200 virtualized results); custom `Search` callbacks own filtering.
- Query edits retain the last completed results or empty view until replacement, blocking activation while pending; `Refresh`, index replacement, and level changes clear it. Typing does not show a loader automatically; set `Loading` explicitly for an input spinner.
- Call `Refresh` after replacing a custom `Search` callback, and `Close` on unmount or window close.

## API

```go
func CommandPalette(c *ui.Context, t Theme, s *CommandPaletteState, o CommandPaletteOptions) ui.Element
```

### CommandPaletteOptions

```go
type CommandPaletteOptions struct {
	Title, Placeholder                                      string
	Limit                                                   int
	ShortcutKey                                             ui.Key
	ShortcutMods                                            ui.Modifiers
	DisableShortcut                                         bool
	Disabled                                                bool
	Size                                                    Size
	SearchDelay                                             time.Duration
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
	BuildEmpty                                              func(*ui.Context, Theme, string)
	OnSearchTermChange, OnHighlight                         func(string)
	OnSelectEvent                                           func(*CommandEvent)
	CloseOnSelect                                           Optional[bool]
	// Search starts application work; publish Results.Complete on the UI thread.
	// Nil uses the immutable index on a worker and a bounded mailbox.
	Search   func(context.Context, QueryTicket, string, string)
	OnSelect func(string)
	Modal    ModalOptions
	Decoration
}
```

### CommandAction

```go
type CommandAction struct {
	Key                                               ui.Key
	Mods                                              ui.Modifiers
	ID, Label, Description, Group, Keywords, Shortcut string
	Prefix, Suffix, Placeholder                       string
	Kbds                                              []string
	Icon                                              *ui.SVG
	Avatar                                            *AvatarOptions
	Chip                                              *ChipOptions
	Loading, Active                                   bool
	Disabled                                          bool
	Children                                          []CommandAction
	OnSelect                                          func()
	// OnSelectEvent can cancel a leaf activation before closing or callbacks.
	OnSelectEvent func(*CommandEvent)
	Decoration
}
```

### CommandMatch

```go
type CommandMatch struct {
	Action                                  CommandAction
	Highlights                              []int
	DescriptionHighlights, SuffixHighlights []int
	Score                                   int
	// contains filtered or unexported fields
}
```

### CommandPaletteState

```go
type CommandPaletteState struct {
	Open    bool
	Query   string
	Results QueryState[CommandMatch]
	// contains filtered or unexported fields
}

func (s *CommandPaletteState) Back()

func (s *CommandPaletteState) Close()

// Refresh cancels pending work and searches again on the next build. Use it
// after replacing a custom Search closure without changing Query or SetIndex.
func (s *CommandPaletteState) Refresh()

// Searching includes the debounce interval before a worker request starts.
func (s *CommandPaletteState) Searching() bool

func (s *CommandPaletteState) SetIndex(index *CommandIndex)
```

### CommandEvent

```go
type CommandEvent struct {
	ID string
	// contains filtered or unexported fields
}

func (e *CommandEvent) PreventDefault()
```

### CommandIndex

```go
// CommandIndex is immutable after construction and safe to search on a worker.
// Rebuild it when actions change, outside rendering. Callbacks run only on activation.
type CommandIndex struct {
	// contains filtered or unexported fields
}

func NewCommandIndex(actions []CommandAction) *CommandIndex

// Search checks cancellation while scanning and retains at most limit matches.
// Highlight offsets are Unicode rune indexes, not UTF-8 byte offsets.
func (x *CommandIndex) Search(ctx context.Context, query, parent string, limit int) []CommandMatch
```

### Related types

```go
// QueryState is UI-thread-owned. Start cancels obsolete work; Complete rejects stale tickets.
// Workers must publish with Window.Update, never mutate this state directly.
type QueryTicket struct {
	Query string
	// contains filtered or unexported fields
}
```

```go
type QueryState[T any] struct {
	Items   []T
	Loading bool
	Error   string
	// contains filtered or unexported fields
}

func (s *QueryState[T]) Cancel()

func (s *QueryState[T]) Complete(ticket QueryTicket, items []T, err error) bool

func (s *QueryState[T]) Start(parent context.Context, query string) (context.Context, QueryTicket)
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ButtonOptions` → [button.md](button.md), `ChipOptions` → [chip.md](chip.md), `Decoration` → [theme.md](theme.md), `InputOptions` → [input.md](input.md), `ModalOptions` → [modal.md](modal.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Advanced interaction, charts, and layout

#### CommandPalette

##### Create commands and show the palette

CommandPalette is a modal, searchable command list that opens and closes with Ctrl+K by default. Create a CommandIndex and hand it to a CommandPaletteState that you keep:

```go
// Run on initialization or when the commands change; do not create the index on every build.
state.Commands.SetIndex(nui.NewCommandIndex([]nui.CommandAction{
    {
        ID: "save",
        Label: "Save workspace",
        Group: "Workspace",
        Key: ui.KeyS,
        Mods: ui.Ctrl,
        Shortcut: "Ctrl S",
        OnSelect: save,
    },
}))
```

Call the component in the view on every build, including when it is closed:

```go
nui.CommandPalette(c, theme, &state.Commands, nui.CommandPaletteOptions{
    Title: "Workspace commands",
})
```

Register cleanup with `window.OnClosed(state.Commands.Close)`, and call Close yourself if the component stops appearing. One state serves one window.

IDs in the command tree must be unique and non-empty, up to 32 levels deep. NewCommandIndex copies its input; replace the index with SetIndex when commands change.

##### Shortcuts and search

| Option or behavior | Description |
| --- | --- |
| ShortcutKey / ShortcutMods / DisableShortcut | Change or turn off the shortcut that opens the palette |
| An action's Key / Mods | Register a shortcut that runs the action; Shortcut is display only |
| Label / Description / Suffix / Keywords | Searched by default (FilterFields chooses). Case-insensitive subsequence matching that favors contiguous and word-start matches |
| Groups and children | Results are grouped; PreserveGroupOrder keeps the index order. Backspace on an empty query goes back a level |
| SearchDelay / IgnoreFilter | Delay the search / skip the built-in matching |
| Result count | 200 by default, up to 1,000; the list is virtualized |

The scope where you call the component is the shortcut's scope; resolve conflicts with your own shortcuts. Search does not handle pinyin, word segmentation, or accent folding.

In the input, Down moves into the list, and Enter activates. OnSelectEvent runs before a leaf command and can PreventDefault it; then the action's OnSelect and the root OnSelect run, and the palette closes unless `CloseOnSelect` is false. Disabled blocks input, results, and shortcuts together.

##### Background search and closing

The built-in search scans the immutable index in the background, keeps only the top results, and cannot write back once stale. The build after Open becomes false cancels it, and Close cancels it at once.

To use your own search, provide `Search(ctx, ticket, query, parent)`, start the work yourself, and call `state.Results.Complete(ticket, matches, err)` in `Window.Update`. After replacing the Search closure, call Refresh. `Searching()` covers both the delay and a running request.

Query edits keep the last completed results or empty view visible until the next request completes, while blocking pointer and keyboard activation; `BuildEmpty` receives that completed result's query. Refresh, index replacement, and level changes clear the old view. Results, errors, and empty content share a 280 DIP region so searching does not shift the dialog.

Typing does not show a loading icon or loading screen. Set `Loading` or `SearchInputOptions.Loading` explicitly for an input spinner; it does not hide results or block ready commands.

The searching message (visually hidden) and errors (visible) are polite status regions, each read once when it appears or changes. The query field is affected by the IME cancel issue.

#### State and part index (excerpt)

| Component | Persistent state or data | Parts |
| --- | --- | --- |
| CommandPalette | CommandPaletteState, CommandIndex | Root (modal), Editor, BackSlot, Panel, List, Label, Item, Body, ItemLeadingSlot, ItemLabelSlot, ItemLabelPrefixSlot, ItemLabelSuffixSlot, Description, ItemTrailingSlot, Indicator, EmptySlot |

### Inputs, selection, and fields

#### Select and InputMenu › Option row appearance (excerpt)

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Affected: Input, Textarea, InputMenu, InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

#### Accessibility and motion (excerpt)

`ui.RoleStatus` is a polite, atomic live region. The library's progress, error, empty, and loading messages keep stable identities, so each is read once when its text changes and stays silent when it first appears, clears, or rebuilds unchanged. CommandPalette and FileUpload also announce their messages once when they appear while exposed, Alert and Banner read a changed title or description once, and Chart announces keyboard selection but not pointer hover. These rules are checked headlessly; what VoiceOver, NVDA, Narrator, and Orca actually say has not been verified.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Commands               nui.CommandPaletteState
	Index                  *nui.CommandIndex
	Opener                 ui.Handle
	Selected, Status       string
	Calls, Edits, Requests int
	Protect                bool
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	s.Protect = true

	direction := ui.LeftToRight

	ui.Column(c.Key("direction")).Direction(direction).Children(func() {
		nui.Button(c.Key("open"), t, "Open commands", nui.ButtonOptions{}).Bind(&s.Opener).OnClick(func() { s.Commands.Open = true })
		nui.CommandPalette(c.Key("commands"), t, &s.Commands, nui.CommandPaletteOptions{Title: "Command palette", SearchDelay: time.Duration(0), CloseOnSelect: nui.Set(!false), SearchInput: nui.Set(true), ShowIcon: nui.Set(true), DisableShortcut: true,
			OnSelect: func(id string) { s.Selected = id; s.Calls++; s.Status = "Command completed" }, OnSearchTermChange: func(string) { s.Edits++ },
			Modal: nui.ModalOptions{ReturnFocus: &s.Opener, Footer: func(c *ui.Context, t nui.Theme) {
				ui.Textf(c, "Command: %s · Calls: %d · Edits: %d", s.Selected, s.Calls, s.Edits)
				ui.Textf(c, "%s · Requests: %d", s.Status, s.Requests)
			}}})
	})
	ui.Textf(c, "Command: %s · Calls: %d", s.Selected, s.Calls)
}

func main() {
	s := &example{}

	s.Index = nui.NewCommandIndex([]nui.CommandAction{
		{ID: "create", Label: "Create document", Prefix: "File", Suffix: "Local", Description: "Start a blank invoice", Group: "Files", Keywords: "new", Icon: lucide.FilePlus(), Kbds: []string{"Ctrl", "N"}},
		{ID: "appearance", Label: "Appearance options", Placeholder: "Choose a theme…", Group: "Preferences", Children: []nui.CommandAction{{ID: "light", Label: "Light workspace", Icon: lucide.Sun()}, {ID: "dark", Label: "Dark workspace", Icon: lucide.Moon()}}},
		{ID: "profile", Label: "Personal workspace", Description: "Your account and documents", Group: "Files", Avatar: &nui.AvatarOptions{Text: "LC", Alt: "Lin Chen"}, Decoration: nui.Decoration{UI: nui.Styles{nui.ItemLabelSlot: {Weight: nui.Set(600)}}}},
		{ID: "status", Label: "Service status", Group: "Status", Chip: &nui.ChipOptions{Color: nui.Success}},
		{ID: "sync", Label: "Background sync", Group: "Status", Loading: true, Disabled: true},
		{ID: "protected", Label: "Protected command", Group: "Actions", OnSelectEvent: func(e *nui.CommandEvent) {
			if s.Protect {
				e.PreventDefault()
				s.Status = "Activation prevented"
			}
		}},
	})
	s.Commands.SetIndex(s.Index)
	s.Status = "Ready"
	defer s.Commands.Close()
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "CommandPalette · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
