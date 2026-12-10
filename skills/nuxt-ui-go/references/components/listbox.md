<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Listbox

Filter and select one or more items in an always-visible list.

- Category: Forms and data
- Functions: `Listbox`, `ListboxMultiple`
- Types: `ListboxOptions`, `ListboxEvent`
- Theme key: `nui.ComponentListbox` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind the chosen item's ID to a `*ui.Signal[string]` with `nui.Listbox`, or a set of IDs to a `*ui.Set[string]` with `nui.ListboxMultiple`. Items are a slice, or a function, signal or memo of one; every item, headings and separators included, needs a unique `ID`, by which its row is kept as the items change. `Filter` adds a search field; `Loading` shows a spinner in place of the rows.

#### Items and callbacks

The listbox follows its items: give it a signal or a memo, and set it from a handler as the data changes. OnChange takes no arguments and runs once per change of the user's; read the signal or the set there. Changes from code are silent. The query and the highlight live in the listbox, each instance its own; `SearchTerm` lends it a signal of the app's for the query.

#### Local search execution

Set Local search execution to background and type into the filter to watch a background search. SearchAuto, the default, searches in the background above 2,048 items. While a search runs, the list shows a loading message and the query stays editable, but Enter and clicks are ignored so that a stale result cannot be chosen. A newer query, or the listbox going, cancels the search.

## Things to know

- Built-in filtering matches `Label` by default (ignoring case and accents) and ranks exact, prefix, then substring matches.
- Call `PreventDefault` inside an item's `OnSelect` to cancel selection.
- Hiding the filter keeps an existing query active; set `IgnoreFilter: true` to bypass local filtering.

## API

```go
// Listbox binds value to an always-visible list of items, one chosen at a
// time: the one whose ID it holds, none for "". items are a slice, or a
// function, signal or memo giving one; each row is kept by its item's ID
// as they change. The keys move a highlight among the enabled options,
// and Enter or Space chooses it; OnChange hears the user's changes only.
func Listbox[I ui.ListValue[ListboxItem], P ListboxProps](t Theme, value *ui.Signal[string], items I, props P) ui.Element

// ListboxMultiple binds selected to a Listbox whose options each go in it
// or out, as Listbox binds one.
func ListboxMultiple[I ui.ListValue[ListboxItem], P ListboxProps](t Theme, selected *ui.Set[string], items I, props P) ui.Element
```

### ListboxOptions

```go
// ListboxOptions are a Listbox's options.
type ListboxOptions struct {
	// Build makes an option's content in place of its label and
	// description, once for each row; Label still names the row for
	// assistive technology.
	Build            func(ListboxItem)
	Label, EmptyText string
	Disabled         bool
	Color            Color
	Size             Size
	// Highlight keeps the accent border while the list is not focused.
	Highlight bool
	// Loading shows LoadingIcon in place of the rows.
	Loading      bool
	LoadingIcon  *ui.SVG
	SelectedIcon *ui.SVG
	// Filter shows a search field above the rows, whose query filters
	// them; FilterInput gives its options.
	Filter      bool
	FilterInput *InputOptions
	// FilterFields are the fields the query matches: label (the
	// default), description, value or id, and group. An empty list
	// matches nothing.
	FilterFields    []string
	SearchExecution SearchExecution
	// IgnoreFilter leaves the filtering to the app: the query filters
	// nothing.
	IgnoreFilter bool
	// SearchTerm lends the listbox a signal of the app's for the query:
	// the listbox shows its value and writes what the user types to it.
	// nil keeps the query in the listbox.
	SearchTerm *ui.Signal[string]
	// OnSearchTermChange runs as the user changes the query.
	OnSearchTermChange func(string)
	// Height is the listbox's height, 224 DIPs (64 horizontal) when 0.
	Height      float32
	Orientation Optional[Orientation]
	// ItemWidth is each item's width in a horizontal listbox, 160 DIPs
	// when 0.
	ItemWidth float32
	// Loop has the arrows wrap around at the ends.
	Loop bool
	// HighlightOnHover highlights the option under the pointer, as by
	// default.
	HighlightOnHover  Optional[bool]
	SelectionBehavior SelectionBehavior
	// OnChange runs after the user changed the selection.
	OnChange func()
	// OnSelect runs as the user chooses an item, even one already chosen.
	OnSelect func(string)
	// OnHighlight runs as the user moves the highlight, by the keys, the
	// pointer or typing a query.
	OnHighlight func(string)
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

// PreventDefault cancels the choice.
func (e *ListboxEvent) PreventDefault()
```

### Related types

```go
// ListboxItem is a row of a Listbox, kept by its ID, which must be unique
// and not empty, as the items change. It is comparable: a row is made
// anew only when its item changes, and per-item behaviour and styles live
// behind Options.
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
// ListboxProps is what Listbox takes for its options: options set once, or
// a function giving them, which it follows.
type ListboxProps interface {
	ListboxOptions | func() ListboxOptions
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

```go
// ListboxItemKind is what a Listbox row is.
type ListboxItemKind uint8

const (
	// ListboxOption is a row the user can choose.
	ListboxOption ListboxItemKind = iota
	// ListboxLabel is a heading among the rows.
	ListboxLabel
	// ListboxSeparator is a line between rows.
	ListboxSeparator
)
```

```go
// ListboxItemOptions are an item's own behaviour and slots, over the
// Listbox's.
type ListboxItemOptions struct {
	// OnSelect runs as the user chooses the item, before the selection
	// changes.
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

`Listbox(theme, value, items, props)` binds the chosen item's ID to a `*ui.Signal[string]`, where "" is nothing chosen. `ListboxMultiple(theme, selected, items, props)` binds the chosen IDs to a `*ui.Set[string]`. Items are a `[]ListboxItem`, or a function, signal or memo returning one, which the listbox follows; props are a `ListboxOptions` or a function returning one. Here `app.Language` is a `*ui.Signal[string]` and `app.Languages` a `*ui.Signal[[]nui.ListboxItem]` of the window's model, made with `ui.NewSignal("")` and `ui.NewSignalFunc(items, slices.Equal)`:

```go
nui.Listbox(theme, app.Language, app.Languages, nui.ListboxOptions{
    Label: "Language",
    Filter: true,
    OnChange: func() { app.SaveLanguage(app.Language.Peek()) },
})
```

Every item, headings and separators included, needs a unique, non-empty ID; a repeated or empty ID panics. Label and Description give the text, Group adds a heading, and Kind can be ListboxOption, ListboxLabel, or ListboxSeparator. Rows are kept by ID: set new items from a handler, and an item that changes its label, its place or its group keeps its row, the highlight and the selection. Chosen IDs missing from the items stay chosen, which helps async search.

The default SelectionToggle takes the chosen item out when it is activated again. SelectionReplace makes it the only one chosen, and in ListboxMultiple Shift with the arrows chooses a range. OnChange takes no arguments and runs once for each change of the user's; OnSelect runs for each activation, even of an item already chosen; OnHighlight reports highlight moves by the keys, the pointer or the query. The app's own writes to the signal or the set are silent.

Leading content is Icon, then Avatar, then Chip; SelectedIcon replaces the check mark, and Build makes an option's content in place of its label and description. An item's Options give it Slots and an OnSelect that can call PreventDefault to cancel the choice. Rows use the option row style.

`Filter: true` shows a search field configured with FilterInput. The query and the highlight belong to each listbox; SearchTerm lends it a `*ui.Signal[string]` of the app's for the query: the listbox shows the signal's value, writes the user's typing to it, and follows another signal lent in its place. OnSearchTermChange reports typing, not the app's writes. FilterFields defaults to label and also accepts description, value/id, and group. Filtering ignores case and diacritics and ranks exact, then prefix, then substring matches within each group, without full locale collation. IgnoreFilter leaves filtering to the app, and `Loading` replaces the rows with a spinner while the filter stays editable.

| Orientation or key | Behavior |
| --- | --- |
| Vertical | A virtual list; ↑↓ move |
| Horizontal | Fixed-width items (ItemWidth, 160 DIP), only those in view made; ←→ move, swapped right to left |
| Home/End, Enter/Space | First or last item; activate |
| Ctrl/⌘+A | ListboxMultiple: chooses every enabled item |
| Typing | Finds items by prefix |
| Enter in the filter field | Activates the highlighted item; ↑↓ move the highlight |

Height includes the filter field and defaults to 224 DIP (vertical) or 64 DIP (horizontal). Loop defaults to false and HighlightOnHover to true. The list keeps the focus and tells assistive technology which row is highlighted; a chosen row is read as checked.

Empty and loading messages, here and in the other choice controls, are polite status regions: not read when they first appear, but read once when their text changes.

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
| Listbox | Root, Editor, LoadingSlot, LoadingIconSlot, List, Label (group heading), SeparatorSlot, Item, Leading, Body, ItemLabelSlot, Description, Trailing, Indicator, EmptySlot |

#### Examples (excerpt)

InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Listbox / Accordion | HighlightOnHover=true / Collapsible=true |

#### Selection and pagination › SelectMenu search and reset (excerpt)

Listbox filters with Filter and FilterInput, SelectMenu with SearchInput and FilterInput. Both support SearchTerm, FilterFields, IgnoreFilter, and OnSearchTermChange, which ignores app assignments.

### Inputs, selection, and fields

#### Select and InputMenu › Submitted data and SelectionState (excerpt)

| Component | Submit data with | Selection |
| --- | --- | --- |
| Listbox, ListboxMultiple | Items as a slice, function, signal or memo; nothing to submit | `*ui.Signal[string]`, or `*ui.Set[string]` |

#### Select and InputMenu › Search in large lists (excerpt)

Listbox, SelectMenu, InputMenu, DropdownMenu, and ContextMenu filter their submitted data locally. SearchExecution chooses where:

While a background search runs, the list shows a loading message and the query stays editable, but Enter, clicks, and creation are ignored so a stale result cannot be chosen. A new query cancels the previous search. Removing the control or closing the window cancels it; a Listbox keeps its search in the instance, so nothing is left to close. For the controls that keep a state, `Searching()` reports pending work, closing the popup also cancels it, and you call the state's `Close()` when you dispose of a state yourself. On the browser backend, background search runs in short slices on the JavaScript event loop.

#### Select and InputMenu › Option row appearance (excerpt)

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

#### Popover and ScrollArea › ScrollArea: give content a scrolling region (excerpt)

ScrollArea builds all of its content every time and has no virtualization, edge shadows, or infinite loading. For long lists, use Listbox or Table.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Listbox, ListboxMultiple | `Listbox(theme, value, items, props)` with `value` a `*ui.Signal[string]`, and `ListboxMultiple(theme, selected, items, props)` with `selected` a `*ui.Set[string]`, in place of `Multiple`; `items` a `[]ListboxItem` or a function, signal or memo returning one, and `props` the options or a function returning them. `ListboxState` is gone, with `SetItems`, `Close` and `Searching`: set the items from a handler, and the query, the highlight, the scroll position and the search live in the listbox, which cancels its search as it goes. `SearchTerm` is a `*ui.Signal[string]` the app lends for the query. `Build` takes the item alone, `func(ListboxItem)`. `UI` and `Style`, the listbox's and an item's, give way to `Slots` |

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Affected: Input, Textarea, InputMenu, InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Listbox / SelectMenu | String IDs, structural rows, filtering and ranking, cancellable item actions | No arbitrary objects or property paths. Case and diacritic folding, not full locale collation |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value                                              *ui.Signal[string]
	Many                                               *ui.Set[string]
	Items                                              *ui.Signal[[]nui.ListboxItem]
	Changes, Selections, Queries, Attempts, Highlights *ui.Signal[int]
	Protect                                            *ui.Signal[bool]
}

func (app *model) view(theme nui.Theme) {
	ui.Watch(func() bool { return true }, func(on, _ bool) { app.Protect.Set(on) })
	options := nui.ListboxOptions{SearchExecution: nui.SearchAuto, Label: "Languages", Filter: true, FilterInput: &nui.InputOptions{Label: "Filter languages", Placeholder: "Search languages or cafe"}, SelectedIcon: lucide.Check(), Height: 320, OnChange: func() { app.Changes.Set(app.Changes.Peek() + 1) }, OnSelect: func(string) { app.Selections.Set(app.Selections.Peek() + 1) }, OnSearchTermChange: func(string) { app.Queries.Set(app.Queries.Peek() + 1) }, OnHighlight: func(string) { app.Highlights.Set(app.Highlights.Peek() + 1) }}
	ui.DynamicOn(func() bool { return false }, func(multiple bool) {
		if multiple {
			nui.ListboxMultiple(theme, app.Many, app.Items, options)
		} else {
			nui.Listbox(theme, app.Value, app.Items, options)
		}
	})
	nui.Button(theme, "Reorder options", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
		items := slices.Clone(app.Items.Peek())
		items[1], items[3] = items[3], items[1]
		app.Items.Set(items)
	})
	ui.Text(func() string {
		selected := []string{}
		if v := app.Value.Get(); v != "" {
			selected = append(selected, v)
		}
		return fmt.Sprintf("Selected: %v · Changes: %d · Activations: %d", selected, app.Changes.Get(), app.Selections.Get())
	})
	ui.Textf("Queries: %d · Highlights: %d · Attempts: %d", app.Queries, app.Highlights, app.Attempts)
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("")
	app.Many = ui.NewSet[string]()
	app.Changes, app.Selections, app.Queries, app.Attempts, app.Highlights = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	app.Protect = ui.NewSignal(true)
	app.Items = ui.NewSignalFunc([]nui.ListboxItem{
		{ID: "languages", Label: "Languages", Kind: nui.ListboxLabel},
		{ID: "go", Label: "Go", Description: "Native applications", Icon: lucide.Code()},
		{ID: "rust", Label: "Rust", Description: "Systems programming", Chip: &nui.ChipOptions{Color: nui.Warning}},
		{ID: "typescript", Label: "TypeScript", Description: "Web applications", Avatar: &nui.AvatarOptions{Text: "TS", Alt: "TypeScript"}},
		{ID: "separator", Kind: nui.ListboxSeparator},
		{ID: "prefix", Label: "Cafeteria", Description: "Prefix match"},
		{ID: "contains", Label: "A café", Description: "Contains the query"},
		{ID: "exact", Label: "Café", Description: "Exact match; activation can be cancelled", Options: &nui.ListboxItemOptions{
			OnSelect: func(e *nui.ListboxEvent) {
				app.Attempts.Set(app.Attempts.Peek() + 1)
				if app.Protect.Peek() {
					e.PreventDefault()
				}
			},
			Decoration: nui.Decoration{Slots: nui.Slots{nui.ItemLabelSlot: s.FontWeight(600)}},
		}},
	}, slices.Equal)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Listbox · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
