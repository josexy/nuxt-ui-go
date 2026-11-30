<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputMenu

Type to filter suggestions inside an input and choose or submit a value.

- Category: Inputs and selection
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `InputMenu`, `SearchSelect`
- Types: `InputMenuOptions`
- Theme key: `nui.ComponentInputMenu` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`SearchState.Query` holds the input draft, `Selected` / `SelectedValues` store single or multiple IDs, and `Open` optionally controls the popup. Supports both combobox (`InputMenuCombobox`) and autocomplete (`InputMenuAutocomplete`) modes.

#### Submitted options and selected tags

Keep one SearchState per control and call SetOptions during setup or when the options change; the view passes only the state. SelectedValues is a SelectionState[string]. OnValuesChange takes no arguments, and changes made from code are silent.

Selected tags scroll inside an area up to 96 DIP tall, with the editor below. Tab, Shift+Tab, the arrow keys, Home, and End move between tags; removing a tag returns focus to the editor and keeps the draft. Read-only and disabled states prevent removal.

#### Local search execution

Set Local search execution to background and type into the filter to watch a background search. SearchAuto, the default, searches in the background above 2,048 items. While a search runs, the list shows a loading message and the query stays editable, but Enter and clicks are ignored so that a stale result cannot be chosen. A newer query, closing, or unmounting cancels the search; call Close() when you dispose of the state yourself.

## Things to know

- Callbacks: `OnChange` tracks draft edits, `OnSelect` item activation, `OnValuesChange` multi-select changes, and `OnClear` clear clicks (removing tags does not fire `OnSelect`).
- Built-in filtering is case-insensitive and preserves item order without relevance ranking. Updating options closes the old popup.
- Creating an item only notifies your callback; your app decides whether to add it. `SearchSelect` keeps legacy click-to-open behavior.

## API

```go
func InputMenu(c *ui.Context, t Theme, state *SearchState, o InputMenuOptions) ui.Element

// SearchSelect is a convenience wrapper; use InputMenu for additional options.
func SearchSelect(c *ui.Context, t Theme, state *SearchState, label string) ui.Element
```

### InputMenuOptions

```go
type InputMenuOptions struct {
	InputOptions
	EmptyText                                      string
	Popup                                          PopoverOptions
	AllowCustom                                    bool
	Multiple, ExternalFilter                       bool
	FilterFields                                   []string // label, description, value; nil uses label.
	SearchExecution                                SearchExecution
	Mode                                           InputMenuMode
	OpenOnClick, OpenOnFocus                       Optional[bool]
	ResetSearchTermOnBlur, ResetSearchTermOnSelect Optional[bool]
	ResetModelValueOnClear                         Optional[bool]
	HighlightOnHover                               Optional[bool]
	Loop                                           bool
	Open                                           *bool
	SelectedIcon, DeleteIcon, ClearIcon            *ui.SVG
	OnValuesChange                                 func()
	OnCreate                                       func(string)
	CreateWhenAlways                               bool
	CreateAtTop                                    bool
	OnSelect                                       func(string)
}
```

### Related types

```go
// SearchState separates a draft query from its last committed stable ID. Empty Selected means no choice.
type SearchState struct {
	Query, Selected string
	SelectedValues  SelectionState[string] // Used when InputMenuOptions.Multiple is true.
	Open            bool
}

// Close dismisses InputMenu and cancels search/activation/focus requests. When
// an external Open pointer is bound, its owner must also set that binding false.
// Submitted data, the draft and selection remain available on remount.
func (s *SearchState) Close()

func (s *SearchState) Searching() bool

// SetOptions owns an InputMenu dataset with unique, nonempty string IDs.
// Query, selection and opening are independent of the submitted descriptors.
func (s *SearchState) SetOptions(options []Option[string])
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
type InputMenuMode uint8

const (
	InputMenuCombobox InputMenuMode = iota
	InputMenuAutocomplete
)
```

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
// Option identity is independent of its label. Build is an optional synchronous content builder.
type Option[T comparable] struct {
	Value              T
	Label, Description string
	Disabled           bool
	Icon               *ui.SVG
	Build              func(*ui.Context, Theme)
}
```

Types documented in other references: `InputOptions` → [input.md](input.md), `Mode` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `PopoverOptions` → [popover.md](popover.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Input, Textarea, Select, and InputMenu support these variants:

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

#### Select and InputMenu

##### Choose an interaction

| What you need | Use |
| --- | --- |
| Pick one item from a list | `Select`, bound to `*T` |
| Pick several items | `SelectMultiple`, bound to `*SelectionState[T]` |
| Suggestions while typing | `InputMenu`, bound to `*SearchState` |
| A trigger with a search field in the popup | [SelectMenu](select-menu.md) |

Select and InputMenu share `Option[T comparable]` with Value, Label, Description, Disabled, Icon, and Build. Value is the identity: it must be unique and equal to itself (so not NaN). Fill in Label even with a custom Build, for search and assistive technology. Lists are virtualized and call Build only for rows near the viewport, so never put business logic in it.

##### Submitted data and SelectionState

Choice controls read their data from persistent state instead of a slice on every build:

| Component | Submit data with | Selection |
| --- | --- | --- |
| Select | `SelectState[T].SetOptions` | `*T` |
| SelectMultiple | `SelectState[T].SetOptions` | `*SelectionState[T]` |
| InputMenu, SearchSelect | `SearchState.SetOptions` | `SearchState.Selected`, or `SelectedValues` with Multiple |
| [Listbox, SelectMenu](listbox.md) | `SetItems` on their state | `*SelectionState[string]` |
| [DropdownMenu, ContextMenu](dropdown-menu.md) | `MenuState.SetItems` | None |

Call the setter during setup or in the action that changes the data, **never unconditionally in the view**. It copies what you pass, so later edits to your slice need another call. Callbacks and icons are kept by reference and run later, so capture app state in them, never an Element or Context. Invalid data (a duplicate ID, a NaN value, or an empty string ID) panics and keeps the previous data. Passing nil clears the data but keeps the selection and query. Keep one state per control and window, and do not copy a state after use.

`SelectionState[K]` is an ordered set of keys; its zero value is empty. Set, Add, Remove, and Clear report whether the selection changed; Has and Len read it without copying; Values returns a copy. Selected keys missing from the data stay selected with their last known labels. Code changes never fire callbacks; a user change fires the parameterless OnChange (OnValuesChange for InputMenu) once.

```go
// Persistent app state: Status nui.SelectionState[int], StatusOptions nui.SelectState[int].
// In app setup, or an action that replaces the options:
app.StatusOptions.SetOptions([]nui.Option[int]{{Value: 0, Label: "Draft"}, {Value: 1, Label: "Published"}})

// In the view:
nui.SelectMultiple(c, theme, &app.Status, &app.StatusOptions, nui.SelectOptions{
    Label: "Status",
    OnChange: func() { app.SaveStatus(app.Status.Values()) },
})
```

##### Search in large lists

Listbox, SelectMenu, InputMenu, DropdownMenu, and ContextMenu filter their submitted data locally. SearchExecution chooses where:

| Value | Behavior |
| --- | --- |
| `SearchAuto` (default) | In the background for more than 2,048 items, otherwise immediately |
| `SearchImmediate` | Always during the build, on the UI thread |
| `SearchBackground` | Always in the background |

While a background search runs, the list shows a loading message and the query stays editable, but Enter, clicks, and creation are ignored so a stale result cannot be chosen. A new query cancels the previous search, and `Searching()` reports pending work. Closing the popup, removing the control, or closing the window cancels it; call the state's `Close()` when you dispose of a state yourself. On the browser backend, background search runs in short slices on the JavaScript event loop.

FilterFields nil means the default (label only); an explicit empty list matches nothing for a non-empty query.

##### InputMenu: drafts versus selected values

`SearchState.Query` holds the text being edited and `Selected` the selected ID, so InputMenu IDs cannot be empty strings. With Multiple, `SelectedValues` holds the selection and the values show as tags above the editor. Submit options with `SearchState.SetOptions`, then call `InputMenu(c, theme, &state, options)`. A draft being edited is kept until the menu closes or loses focus; otherwise an outside change to Selected updates the display.

InputMenuOptions embeds InputOptions and adds EmptyText, Popup, Open, AllowCustom, OnSelect, and the options below. By default clicking only focuses the input; typing, the arrow keys, or the trailing button open the panel (`OpenOnClick: nui.Set(true)` opens it on click). The input keeps focus throughout.

| Action | Callbacks and state |
| --- | --- |
| Editing the draft | OnChange reports the text |
| Choosing a suggestion | OnSelect once; no free text is submitted |
| Enter with AllowCustom and no suggestion chosen | `InputOptions.OnSubmit(Query)`; Selected and OnSelect are untouched |
| Clear button | Clears Query, clears the selection unless `ResetModelValueOnClear` is false, and calls OnClear |
| Removing a tag | Its ×, Delete or Backspace on the tag, or Backspace in an empty draft. OnValuesChange reports the change |

Tags scroll once they are taller than 96 DIP; Tab, Shift+Tab, the arrow keys, Home, and End move between them. Submitting new options while the panel is open closes it, so a stale suggestion cannot be accepted. The component does not cancel network requests itself. For multiple selection, creating options, autocomplete, and reset policies, see InputMenu values and search.

InputMenu has Input's four parts plus Panel, Item, and EmptySlot; style the panel through `Popup.Decoration`. `SearchSelect(c, theme, &state, label)` is an older shortcut that searches label and description and opens on click; new code should use InputMenu.

##### Option row appearance

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

| Size | XS | SM | MD | LG | XL |
| --- | --- | --- | --- | --- | --- |
| Padding and gap (DIP) | 4 | 6 | 6 | 8 | 8 |
| Font size / line height (DIP) | 12/16 | 12/16 | 14/20 | 14/20 | 16/24 |
| Icon size (DIP) | 16 | 16 | 20 | 20 | 24 |

A highlighted row uses Elevated at 50% with Highlighted text, and the background fades over `Motion.Transition`. Selected rows show a check mark at the end, without a background. Descriptions sit below the label in Muted.

### Options and defaults

#### InputMenu values and search

##### Choose what to store

| Mode | State fields |
| --- | --- |
| Single selection | `SearchState.Selected` holds the selected ID; Query holds the draft |
| Multiple selection | `SelectedValues` (a `SelectionState[string]`) holds the IDs, shown as tags |
| InputMenuAutocomplete | Query is free text, and Selected keeps the last chosen ID. Forces single selection and allows custom text |

OnValuesChange reports changes to a multiple selection, and OnSelect the ID just chosen.

##### Local or external search

By default the search is a case-insensitive substring match on Label. FilterFields can list `label`, `description`, and `value`. `ExternalFilter: true` shows the options you pass without filtering; use QueryState or your own service for requests. Changing an option's identity, label, description, or disabled state closes an open panel.

##### Creating options

With OnCreate, a keyboard-reachable create row appears when nothing matches; with CreateWhenAlways, whenever no option has the query as its value. Creating only sends a request: the query and open state stay, nothing is selected, and your app adds the option to the data.

##### Opening and resetting

OpenOnClick and OpenOnFocus default to false; typing, the arrows, and the trailing button still open the menu. Loop defaults to false and HighlightOnHover to true.

ResetSearchTermOnSelect and ResetSearchTermOnBlur (both true) control the draft after a selection and after closing: single selection restores the selected label, and multiple selection clears the draft. Autocomplete ignores Multiple, ResetSearchTermOnSelect, and ResetModelValueOnClear, fills in the chosen suggestion's text, and keeps free text on blur.

ResetModelValueOnClear (true) affects only the clear button. Deleting text with the keyboard never clears the selection.

### Forms, dates, and data components

#### Listbox, SelectMenu, and async search › QueryState: reject stale search results (excerpt)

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

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Affected: Input, Textarea, InputMenu, InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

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
	Search                                       nui.SearchState
	Open                                         bool
	Queries, Selections, Values, Clears, Submits int
	Created                                      string
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	disabled, readOnly := false, false
	var avatar *nui.AvatarOptions

	avatar = &nui.AvatarOptions{Text: "GO", Alt: "Search avatar"}

	var selectedIcon, deleteIcon, clearIcon *ui.SVG

	selectedIcon = lucide.Heart()
	deleteIcon = lucide.Minus()
	clearIcon = lucide.Eraser()

	nui.InputMenu(c.Key("menu"), t, &s.Search, nui.InputMenuOptions{SearchExecution: nui.SearchAuto, InputOptions: nui.InputOptions{Label: "Project name", Placeholder: "Type something…", LoadingTrailing: true, Avatar: avatar, Clearable: true, OnChange: func(string) { s.Queries++ }, OnClear: func() { s.Clears++ }, OnSubmit: func(string) { s.Submits++ }}, Mode: nui.InputMenuCombobox, Open: &s.Open, SelectedIcon: selectedIcon, DeleteIcon: deleteIcon, ClearIcon: clearIcon, OnSelect: func(string) { s.Selections++ }, OnValuesChange: func() { s.Values++ }})
	ui.Textf(c, "Query: %s · Selected: %s · IDs: %v", s.Search.Query, s.Search.Selected, s.Search.SelectedValues.Values())
	ui.Textf(c, "Events: query %d · select %d · values %d · clear %d · submit %d", s.Queries, s.Selections, s.Values, s.Clears, s.Submits)
	ui.Textf(c, "Open: %v · Create request: %s", s.Open, s.Created)
	nui.Button(c.Key("toggle"), t, "Toggle search list", nui.ButtonOptions{Variant: nui.Outline, Disabled: disabled || readOnly}).OnClick(func() { s.Open = !s.Open })
}

func main() {
	s := &example{}

	s.Search.SetOptions([]nui.Option[string]{{Value: "go", Label: "Go", Description: "Backend services", Icon: lucide.Code()}, {Value: "rust", Label: "Rust", Description: "Native applications", Icon: lucide.Code()}, {Value: "blocked", Label: "Disabled language", Disabled: true}, {Value: "typescript", Label: "TypeScript", Description: "Web applications", Icon: lucide.Code()}})
	defer func() { s.Open = false; s.Search.Close() }()
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputMenu · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
