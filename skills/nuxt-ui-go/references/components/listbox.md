<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Listbox

Filter and select one or more items in an always-visible list.

- Category: Forms and data
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Listbox`
- Types: `ListboxOptions`, `ListboxEvent`
- Theme key: `nui.ComponentListbox` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Store selected IDs in `SelectionState[string]` and keep query, highlight, and scroll state in `ListboxState`. Every item—including labels and separators—requires a unique `ID`. `Filter` adds a built-in search box; `Loading` shows a spinner and pauses item actions.

#### Submitted data

Call SetItems during setup or when the data changes, not in the view; it copies the items, so call it again after editing them. Passing nil clears the items but keeps the selection and query. OnChange takes no arguments and fires once per user change; call Values() there when you need the selected IDs. Selection changes made from code are silent.

#### Local search execution

Set Local search execution to background and type into the filter to watch a background search. SearchAuto, the default, searches in the background above 2,048 items. While a search runs, the list shows a loading message and the query stays editable, but Enter and clicks are ignored so that a stale result cannot be chosen. A newer query, closing, or unmounting cancels the search; call Close() when you dispose of the state yourself.

## Things to know

- Built-in filtering matches `Label` by default (ignoring case and accents) and ranks exact, prefix, then substring matches.
- Call `PreventDefault` inside an item's `OnSelect` to cancel selection.
- Hiding the filter keeps an existing query active; set `IgnoreFilter: true` to bypass local filtering.

## API

```go
func Listbox(c *ui.Context, t Theme, selected *SelectionState[string], s *ListboxState, o ListboxOptions) ui.Element
```

### ListboxOptions

```go
type ListboxOptions struct {
	// Build draws non-interactive row content synchronously; Label still supplies semantics.
	Build              func(*ui.Context, Theme, ListboxItem)
	Label, EmptyText   string
	Multiple, Disabled bool
	Color              Color
	Size               Size
	Highlight          bool
	Loading            bool
	LoadingIcon        *ui.SVG
	SelectedIcon       *ui.SVG
	Filter             bool
	FilterInput        *InputOptions
	FilterFields       []string // label (default), description, value/id, group.
	SearchExecution    SearchExecution
	IgnoreFilter       bool
	SearchTerm         *string // nil uses ListboxState.Query.
	OnSearchTermChange func(string)
	Height             float32
	Orientation        Optional[Orientation] // Defaults to Vertical.
	ItemWidth          float32               // Horizontal item width, default 160 DIP.
	Loop               bool
	HighlightOnHover   Optional[bool]
	SelectionBehavior  SelectionBehavior
	OnChange           func()
	OnSelect           func(string) // Activation, including selecting an unchanged value.
	OnHighlight        func(string) // A user action changed the highlighted item.
	Decoration
}
```

### ListboxEvent

```go
// ListboxEvent describes the item before activation. PreventDefault cancels
// selection and the component's OnSelect notification for that activation.
type ListboxEvent struct {
	ID       string
	Selected bool
	// contains filtered or unexported fields
}

func (e *ListboxEvent) PreventDefault()
```

### Related types

```go
// SelectionState owns an ordered, unique selection. Its zero value is empty.
// Keep it in persistent application state and do not copy it after use. While
// mounted, mutate it on the UI thread. Methods never emit component callbacks.
// Values makes an explicit O(S) snapshot; Len, Has and Revision do not copy it.
type SelectionState[K comparable] struct {
	// contains filtered or unexported fields
}

// Add appends a missing key, returning whether the selection changed.
func (s *SelectionState[K]) Add(key K) bool

// Clear releases the selection's storage and reports an effective change.
func (s *SelectionState[K]) Clear() bool

// Has reports membership without enumerating selected values.
func (s *SelectionState[K]) Has(key K) bool

func (s *SelectionState[K]) Len() int

// Remove preserves the order of surviving keys, returning whether it changed
// the selection. Moving the remaining ordered keys can take O(S) work.
func (s *SelectionState[K]) Remove(key K) bool

func (s *SelectionState[K]) Revision() uint64

// Set owns a snapshot, deduplicating in first-occurrence order. It returns true
// and advances Revision only when the ordered selection changes. Invalid keys
// panic before replacing the previous selection. Nil and empty both clear it.
func (s *SelectionState[K]) Set(values []K) bool

// Values returns an owned ordered snapshot. Mutating it cannot change s.
func (s *SelectionState[K]) Values() []K
```

```go
type ListboxState struct {
	Active      string
	Query       string
	QueryHandle ui.Handle
	List        ui.ListState
	// contains filtered or unexported fields
}

// Close cancels local search and outstanding focus requests, retaining the
// submitted data, query and app-owned selection. A later mounted view can search
// again. Owners may call Close during disposal; unmount also cancels work.
func (s *ListboxState) Close()

// Searching reports whether local matching is pending. Application-owned
// remote loading remains the caller's responsibility.
func (s *ListboxState) Searching() bool

// SetItems owns item descriptors, nested avatar/chip/options and style maps.
// IDs (including structural rows) must be unique and nonempty. Invalid input
// leaves the previous dataset intact. Nil/empty clears data and filter caches.
func (s *ListboxState) SetItems(items []ListboxItem)
```

```go
// ListboxItem remains comparable; optional per-item behavior and styles live
// behind Options so existing maps and equality-based data caches remain usable.
type ListboxItem struct {
	ID, Label, Description, Group string
	Kind                          ListboxItemKind
	Disabled                      bool
	Icon                          *ui.SVG
	Avatar                        *AvatarOptions
	Chip                          *ChipOptions
	Options                       *ListboxItemOptions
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
	SearchImmediate
	SearchBackground
)
```

```go
type SelectionBehavior uint8

const (
	SelectionToggle SelectionBehavior = iota
	SelectionReplace
)
```

```go
type ListboxItemKind uint8

const (
	ListboxOption ListboxItemKind = iota
	ListboxLabel
	ListboxSeparator
)
```

```go
type ListboxItemOptions struct {
	OnSelect func(*ListboxEvent)
	Decoration
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ChipOptions` → [chip.md](chip.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `InputOptions` → [input.md](input.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Listbox, SelectMenu, and async search

##### Listbox: a selectable list shown inline

ListboxItems need unique, non-empty IDs. Label and Description give the text, Group adds a heading, and Kind can be ListboxOption, ListboxLabel, or ListboxSeparator. The selection is a `*SelectionState[string]`, and ListboxState holds the submitted items, query, active item, and scroll state. Submit items with `state.SetItems(items)` (see [Submitted data and SelectionState](select.md)), then call `Listbox(c, theme, &selected, &state, options)`.

The default SelectionToggle deselects an item when it is activated again. SelectionReplace replaces the selection, and with Multiple also supports Shift range selection. Selected IDs missing from the data are kept, which helps async search.

Leading content is Icon, then Avatar, then Chip; SelectedIcon replaces the check mark. Each item can set UI, Style, and an OnSelect that can call PreventDefault to cancel the selection. Rows use the [option row style](select.md).

`Filter: true` shows a search field configured with FilterInput; SearchTerm can bind the query, otherwise State.Query is used. FilterFields defaults to label and also accepts description, value/id, and group. Filtering ignores case and diacritics and ranks exact, then prefix, then substring matches within each group, without full locale collation. IgnoreFilter skips local filtering, and `Loading` replaces the rows with a spinner while the filter stays editable. See also [Search in large lists](select.md).

| Orientation or key | Behavior |
| --- | --- |
| Vertical | A virtual list; ↑↓ move |
| Horizontal | Fixed-width items (ItemWidth, 160 DIP); ←→ move |
| Home/End, Enter/Space | First or last item; activate |
| Typing | Finds items by prefix |
| Enter in the filter field | Activates the highlighted item |

Only visible rows are built. Height includes the filter field and defaults to 224 DIP (vertical) or 64 DIP (horizontal). Loop defaults to false and HighlightOnHover to true. OnHighlight reports only user-caused highlight changes.

Empty and loading messages, here and in the other choice controls, are polite status regions: not read when they first appear, but read once when their text changes.

##### Caching and large data sets

SetItems indexes the data once, so a build that changes nothing walks no items, and only visible rows are built. Submitting, filtering, Select All, prefix search, and `Values()` still cost time in proportion to the data.

##### QueryState: reject stale search results

QueryState[T] can feed SelectMenu or InputMenu from a remote source. Your app sends requests; QueryState handles cancellation, loading state, and stale results.

```go
// Start on the UI thread; queryState is stored per window.
ctx, ticket := queryState.Start(parentContext, query)
go func() {
    items, err := fetchItems(ctx, ticket.Query)
    window.Update(func() {
        if queryState.Complete(ticket, items, err) {
            menuState.SetItems(queryState.Items)
        }
    })
}()
```

`fetchItems` is your request function. Pass queryState's Loading and Error to the menu, usually with ExternalFilter. Start cancels the previous context, and Complete rejects stale tickets and tickets from another state. Call `queryState.Cancel()` when leaving the view. Debouncing, fuzzy matching, and paging are up to your app.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| Listbox | Root, Editor, LoadingSlot, LoadingIconSlot, List, Label (group heading), SeparatorSlot, Item, Leading, Body, ItemLabelSlot, Description, Trailing, Indicator, EmptySlot |

#### Examples (excerpt)

InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Listbox / Accordion | HighlightOnHover=true / Collapsible=true |

#### Selection and pagination › SelectMenu search and reset (excerpt)

Listbox filters with Filter and FilterInput, SelectMenu with SearchInput and FilterInput. Both support SearchTerm, FilterFields, IgnoreFilter, and OnSearchTermChange, which ignores app assignments.

### Inputs, selection, and fields

#### Select and InputMenu › Submitted data and SelectionState (excerpt)

| Component | Submit data with | Selection |
| --- | --- | --- |
| Listbox, SelectMenu | `SetItems` on their state | `*SelectionState[string]` |

#### Select and InputMenu › Search in large lists (excerpt)

Listbox, SelectMenu, InputMenu, DropdownMenu, and ContextMenu filter their submitted data locally. SearchExecution chooses where:

#### Select and InputMenu › Option row appearance (excerpt)

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

#### Popover and ScrollArea › ScrollArea: give content a scrolling region (excerpt)

ScrollArea builds all of its content every time and has no virtualization, edge shadows, or infinite loading. For long lists, use Listbox or Table.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Affected: Input, Textarea, InputMenu, InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Listbox / SelectMenu | String IDs, structural rows, filtering and ranking, cancellable item actions | No arbitrary objects or property paths. Case and diacritic folding, not full locale collation |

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
	Values                                             nui.SelectionState[string]
	List                                               nui.ListboxState
	Changes, Selections, Queries, Attempts, Highlights int
	Reversed                                           bool
	Items                                              []nui.ListboxItem
	Protect                                            bool
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	s.Protect = true
	nui.Listbox(c.Key("list"), t, &s.Values, &s.List, nui.ListboxOptions{SearchExecution: nui.SearchAuto, Label: "Languages", Filter: true, FilterInput: &nui.InputOptions{Label: "Filter languages", Placeholder: "Search languages or cafe"}, SelectedIcon: lucide.Check(), Height: 320, OnChange: func() { s.Changes++ }, OnSelect: func(string) { s.Selections++ }, OnSearchTermChange: func(string) { s.Queries++ }, OnHighlight: func(string) { s.Highlights++ }})
	nui.Button(c.Key("reorder"), t, "Reorder options", nui.ButtonOptions{Variant: nui.Outline}).KeepFocus().OnClick(func() {
		s.Reversed = !s.Reversed
		if len(s.Items) > 3 {
			s.Items[1], s.Items[3] = s.Items[3], s.Items[1]
		}
		s.List.SetItems(s.Items)
	})
	ui.Textf(c, "Selected: %v · Changes: %d · Activations: %d", s.Values.Values(), s.Changes, s.Selections)
	ui.Textf(c, "Queries: %d · Highlights: %d · Attempts: %d", s.Queries, s.Highlights, s.Attempts)
}

func main() {
	s := &example{}

	s.Items = []nui.ListboxItem{
		{ID: "languages", Label: "Languages", Kind: nui.ListboxLabel},
		{ID: "go", Label: "Go", Description: "Native applications", Icon: lucide.Code()},
		{ID: "rust", Label: "Rust", Description: "Systems programming", Chip: &nui.ChipOptions{Color: nui.Warning}},
		{ID: "typescript", Label: "TypeScript", Description: "Web applications", Avatar: &nui.AvatarOptions{Text: "TS", Alt: "TypeScript"}},
		{ID: "separator", Kind: nui.ListboxSeparator},
		{ID: "prefix", Label: "Cafeteria", Description: "Prefix match"},
		{ID: "contains", Label: "A café", Description: "Contains the query"},
		{ID: "exact", Label: "Café", Description: "Exact match; activation can be cancelled", Options: &nui.ListboxItemOptions{OnSelect: func(e *nui.ListboxEvent) {
			s.Attempts++
			if s.Protect {
				e.PreventDefault()
			}
		}, Decoration: nui.Decoration{UI: nui.Styles{nui.ItemLabelSlot: {Weight: nui.Set(600)}}}}},
	}
	if s.Reversed && len(s.Items) > 3 {
		s.Items[1], s.Items[3] = s.Items[3], s.Items[1]
	}
	s.List.SetItems(s.Items)
	defer s.List.Close()
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Listbox · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
