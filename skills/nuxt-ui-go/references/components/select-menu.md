<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# SelectMenu

Search and select one or more options inside a popup list.

- Category: Forms and data
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `SelectMenu`
- Types: `SelectMenuOptions`
- Theme key: `nui.ComponentSelectMenu` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`SelectMenu` combines a trigger, search field, and `Listbox`. Store selected IDs in a `SelectionState[string]` and keep open state, query, and focus handles in `SelectMenuState`. Customize the search input via `FilterInput` and initial focus via `FocusSearch`.

#### Submitted data

Call SetItems during setup or when the data changes, not in the view; it copies the items, so call it again after editing them. Passing nil clears the items but keeps the selection and query. OnChange takes no arguments and fires once per user change; call Values() there when you need the selected IDs. Selection changes made from code are silent.

#### Local search execution

Set Local search execution to background and type into the filter to watch a background search. SearchAuto, the default, searches in the background above 2,048 items. While a search runs, the list shows a loading message and the query stays editable, but Enter and clicks are ignored so that a stale result cannot be chosen. A newer query, closing, or unmounting cancels the search; call Close() when you dispose of the state yourself.

## Things to know

- Selection and closing clear the search query by default. The clear button always clears the query; `ResetModelValueOnClear` controls whether selections clear too.
- `Loading` shows a trigger spinner and status row while existing items stay selectable.
- For remote search, use `ExternalFilter`/`IgnoreFilter` with `QueryState` to drop stale responses, and publish results on the UI thread via `Window.Update`.

## API

```go
func SelectMenu(c *ui.Context, t Theme, value *SelectionState[string], s *SelectMenuState, o SelectMenuOptions) ui.Element
```

### SelectMenuOptions

```go
type SelectMenuOptions struct {
	ListboxOptions
	Color                                          Color
	Variant                                        Variant
	Size                                           Size
	SearchInput                                    Optional[bool]
	FocusSearch                                    Optional[bool]
	ResetSearchTermOnBlur, ResetSearchTermOnSelect Optional[bool]
	ResetModelValueOnClear                         Optional[bool]
	Placeholder                                    string
	Invalid                                        bool
	ErrorMessage                                   string
	SearchPlaceholder                              string
	Clearable, Loading, ExternalFilter             bool
	Leading, Trailing, LoadingIcon, ClearIcon      *ui.SVG
	Avatar                                         *AvatarOptions
	LoadingTrailing                                bool
	ShowTrailing                                   Optional[bool]
	ClearOptions                                   *ButtonOptions
	Error                                          string
	OnQuery                                        func(string)
	OnCreate                                       func(string)
	OnClear                                        func()
	OnOpenChange                                   func(bool)
	FilterFields                                   []string // label (default), description, value/id, group.
	CreateWhenAlways, CreateAtTop                  bool
	Popup                                          PopoverOptions
}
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
type SelectMenuState struct {
	Open        bool
	Query       string
	Handle      ui.Handle
	QueryHandle ui.Handle
	Listbox     ListboxState
	// contains filtered or unexported fields
}

// Close dismisses the popup and cancels local search/focus requests without
// changing submitted data, the draft or selection.
func (s *SelectMenuState) Close()

func (s *SelectMenuState) Searching() bool

// SetItems submits once to both the trigger and embedded list. They share the
// immutable owned snapshot; no cloning setter is needed during a view build.
func (s *SelectMenuState) SetItems(items []ListboxItem)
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

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ButtonOptions` → [button.md](button.md), `Color` → [theme.md](theme.md), `ListboxOptions` → [listbox.md](listbox.md), `Optional` → [theme.md](theme.md), `PopoverOptions` → [popover.md](popover.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Listbox, SelectMenu, and async search

##### SelectMenu: searchable popup

SelectMenu combines a trigger with a popup that holds a search field and a Listbox. Submit items with `state.SetItems(items)` and call `SelectMenu(c, theme, &selected, &state, options)`. SelectMenuState holds Open, Query, the list state, and the Handles. Size and Color apply to every part.

From the trigger, ↑ or ↓ opens the menu and focuses the search field (or the list with `FocusSearch: false` or `SearchInput: false`). In the search field, Enter activates the highlighted item, ↑↓ move into the list, and Escape closes the menu. Single selection closes it; multiple selection keeps it open.

Filtering works as in Listbox. Hiding the search field keeps the retained query, and ExternalFilter or IgnoreFilter use your results as they are.

| Option | Behavior |
| --- | --- |
| ResetSearchTermOnSelect / ResetSearchTermOnBlur | Both on: clear the query after a selection and after closing |
| Clearable / ClearOptions / ClearIcon | A clear button in place of the arrow while something is selected |
| ResetModelValueOnClear | Default true; false makes the clear button keep the selection. It always clears the query |
| OnCreate | A create row that sends the trimmed query to your app; nothing is added or selected automatically |
| CreateWhenAlways / CreateAtTop | Show the create row whenever no item has the query as its ID (not only when nothing matches), and at the top |
| Loading / Error / EmptyText | A spinner and status row, an error row, and the no-results text |

OnChange fires when the value changes; OnSelect also fires when the selected item is activated again. OnClear, OnOpenChange, OnQuery, and OnSearchTermChange report user actions only.

The default list height is up to 240 DIP. If you customize Build or row heights, set Height, since the estimate does not inspect custom layouts. Root, Trigger, Leading, Label, and Trailing style only the trigger; the list uses separate parts, and the panel uses Popup.UI.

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
| SelectMenu | Root, Trigger, Leading, Label, Trailing, Close, Editor, List, Header (group heading), SeparatorSlot, Item, ItemLeadingSlot, Body, ItemLabelSlot, Description, ItemTrailingSlot, Indicator, EmptySlot. The panel uses Popup.UI |

#### Examples (excerpt)

InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| SelectMenu | SearchInput=true; the query resets after a selection and after closing |

#### Selection and pagination › SelectMenu search and reset

`SearchInput: nui.Set(false)` hides the search field, but a retained Query still filters; ExternalFilter or IgnoreFilter skip local filtering. `ResetSearchTermOnSelect` and `ResetSearchTermOnBlur` control clearing the query after a selection and after closing (by Escape, an outside click, or the app).

Selecting the current value again still closes the menu, resets the query, and fires OnSelect, but not OnChange. The clear button always clears the query; `ResetModelValueOnClear: nui.Set(false)` keeps the selection.

Listbox filters with Filter and FilterInput, SelectMenu with SearchInput and FilterInput. Both support SearchTerm, FilterFields, IgnoreFilter, and OnSearchTermChange, which ignores app assignments.

### Inputs, selection, and fields

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

#### Select and InputMenu › Submitted data and SelectionState (excerpt)

| Component | Submit data with | Selection |
| --- | --- | --- |
| Listbox, SelectMenu | `SetItems` on their state | `*SelectionState[string]` |

#### Select and InputMenu › Search in large lists (excerpt)

Listbox, SelectMenu, InputMenu, DropdownMenu, and ContextMenu filter their submitted data locally. SearchExecution chooses where:

#### Select and InputMenu › Option row appearance (excerpt)

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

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
	Values                                                            nui.SelectionState[string]
	Menu                                                              nui.SelectMenuState
	Changes, Selections, Queries, Attempts, Highlights, Opens, Clears int
	Reversed                                                          bool
	Remote                                                            nui.SelectMenuState

	Results nui.QueryState[nui.ListboxItem]

	Status  string
	Items   []nui.ListboxItem
	Protect bool
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	s.Protect = true
	nui.SelectMenu(c.Key("select"), t, &s.Values, &s.Menu, nui.SelectMenuOptions{ListboxOptions: nui.ListboxOptions{SearchExecution: nui.SearchAuto, Label: "Languages", FilterInput: &nui.InputOptions{Label: "Search languages", Placeholder: "Search languages or cafe"}, OnChange: func() { s.Changes++ }, OnSelect: func(string) { s.Selections++ }, OnSearchTermChange: func(string) { s.Queries++ }, OnHighlight: func(string) { s.Highlights++ }}, Placeholder: "Type something…", Clearable: true, Avatar: &nui.AvatarOptions{Text: "UI", Alt: "Language choice"}, OnOpenChange: func(bool) { s.Opens++ }, OnClear: func() { s.Clears++ }})
	nui.Button(c.Key("reorder"), t, "Reorder options", nui.ButtonOptions{Variant: nui.Outline}).KeepFocus().OnClick(func() {
		s.Reversed = !s.Reversed
		if len(s.Items) > 3 {
			s.Items[1], s.Items[3] = s.Items[3], s.Items[1]
		}
		s.Menu.SetItems(s.Items)
	})
	ui.Textf(c, "Selected: %v · Changes: %d · Activations: %d", s.Values.Values(), s.Changes, s.Selections)
	ui.Textf(c, "Queries: %d · Highlights: %d · Attempts: %d", s.Queries, s.Highlights, s.Attempts)

	ui.Textf(c, "Open changes: %d · Clears: %d", s.Opens, s.Clears)
}

func main() {
	s := &example{}

	s.Status = "No request"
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
	s.Menu.SetItems(s.Items)
	defer func() { s.Results.Cancel(); s.Menu.Close(); s.Remote.Close() }()
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "SelectMenu · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
