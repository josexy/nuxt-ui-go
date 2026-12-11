<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# SelectMenu

Search and select one or more options inside a popup list.

- Category: Forms and data
- Functions: `SelectMenu`, `SelectMenuMultiple`
- Types: `SelectMenuOptions`
- Theme key: `nui.ComponentSelectMenu` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`SelectMenu` combines a signal-bound trigger, native popup and Listbox. Use `SelectMenuMultiple` with a `*ui.Set[string]` for multiple selection. Publish immutable ListboxItem data for groups, descriptions, disabled states and item callbacks. An item can call PreventDefault in OnSelect to cancel selection.

## Things to know

- The default vertical popup fits options, groups and search/status content up to Popup.MaxHeight (240 DIP by default). A positive Height still requests a fixed height. Type a query to see the list shrink.
- Application writes to selection, query and Open are silent. User opening, accepted dismissal, selection and query edits report their respective events.
- Local filtering reuses cancellable search work and blocks obsolete rows while pending. ExternalFilter bypasses local matching; the app owns remote cancellation, errors and stale results.
- Missing options retain selection and last-known labels. Popup content mounts while open, and placement options apply on the next opening.

## API

```go
// SelectMenu selects an item's ID, with "" meaning none. Items are immutable
// publications, keyed by unique nonempty IDs, including structural rows.
func SelectMenu[I ui.ListValue[ListboxItem], P SelectMenuProps](t Theme, value *ui.Signal[string], items I, props P) ui.Element

// SelectMenuMultiple keeps the selected IDs in the application's set.
func SelectMenuMultiple[I ui.ListValue[ListboxItem], P SelectMenuProps](t Theme, selected *ui.Set[string], items I, props P) ui.Element
```

### SelectMenuOptions

```go
// SelectMenuOptions styles a trigger and a searchable Listbox in its popup.
// Open is borrowed at mount; SearchTerm follows the supplied query signal.
type SelectMenuOptions struct {
	ListboxOptions
	Color                                          Color
	Variant                                        Variant
	Size                                           Size
	SearchInput, FocusSearch                       Optional[bool]
	ResetSearchTermOnBlur, ResetSearchTermOnSelect Optional[bool]
	ResetModelValueOnClear                         Optional[bool]
	Placeholder                                    string
	Invalid                                        bool
	ErrorMessage, SearchPlaceholder                string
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
	// OnOpenChange reports user opening and accepted dismissal, not app writes.
	OnOpenChange                  func(bool)
	FilterFields                  []string
	CreateWhenAlways, CreateAtTop bool
	Open                          *ui.Signal[bool]
	Popup                         PopoverOptions
}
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
type SelectMenuProps interface {
	SelectMenuOptions | func() SelectMenuOptions
}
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

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ButtonOptions` → [button.md](button.md), `ChipOptions` → [chip.md](chip.md), `Color` → [theme.md](theme.md), `ListboxOptions` → [listbox.md](listbox.md), `Optional` → [theme.md](theme.md), `PopoverOptions` → [popover.md](popover.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Listbox, SelectMenu, and async search

##### SelectMenu: searchable popup

`SelectMenu(theme, value, items, props)` binds a `*ui.Signal[string]`, with empty meaning none. `SelectMenuMultiple` binds a `*ui.Set[string]`. Supply immutable ListboxItem data through a slice, getter, signal or memo. There is no SelectMenuState or submission setter. Items retain the Listbox contract: unique nonempty IDs, groups, structural rows, custom Build and item-level OnSelect cancellation.

Open optionally borrows a signal at mount; SearchTerm binds an app query signal. Arrows on the trigger open and focus search; SearchInput false or FocusSearch false focuses the list. Search arrows move the highlight without replacing the editor. Enter chooses; single selection closes, multiple stays open. IME composition consumes its own editing/acceptance keys.

The default vertical popup fits the measured rows, group headings and search/status content up to `Popup.MaxHeight` (240 DIP by default), then scrolls. Filtering to fewer results shrinks it without replacing the editor. A positive inherited `Height` still requests a fixed listbox height, capped by the popup; horizontal orientation keeps its fixed viewport.

| Option | Behavior |
| --- | --- |
| SearchInput | Shows search; hiding it still filters by the query |
| ExternalFilter / IgnoreFilter | Displays application-provided results without local filtering |
| ResetSearchTermOnSelect / ResetSearchTermOnBlur | Default true; clear query on selection / closing |
| Clearable / ClearOptions / ClearIcon | Accessible clear action in the trailing area |
| ResetModelValueOnClear | Default true; false preserves selection while clearing query |
| OnCreate / CreateWhenAlways / CreateAtTop | Keyboard-reachable creation request; never inserts/selects automatically |
| Loading / Error / EmptyText | Pending status that blocks selection, error status and empty text |

OnChange reports effective user selection changes; OnSelect also reports choosing an already selected single item. Item PreventDefault cancels both and keeps the popup open. OnQuery/OnSearchTermChange report native text edits; native undo/redo updates the query but omits these notifications. OnOpenChange reports user opening and accepted dismissal. App writes, query resets and option/theme changes emit no user callbacks.

The default popup height is 240 DIP. Height customizes the embedded list including its filter; Popup.MaxHeight constrains the panel to available room. Root/Trigger/Leading/Label/Trailing style the trigger, Header the group headings, and ItemLeadingSlot/ItemTrailingSlot the row adornments. Panel and Popup.Slots style the popup. The clear action is a sibling of the popup button so it remains accessible. Popup placement is chosen per opening; local content may remount after closing. See [native boundaries](popover.md).

##### Caching and large data sets

Listbox indexes a new item snapshot when it changes. Unrelated updates do not scan the items, and only visible rows are built. Publishing data, filtering, Select All, prefix search and enumerating selected keys still cost time in proportion to the data.

##### Remote search: reject stale results

Keep the query and selected ID in application signals. Use `ui.NewAsync` for cancellable requests, then pass the returned items to Listbox with `IgnoreFilter: true`. Put the query editor outside the loading/error boundary so it remains usable. Here `fetchItems(context.Context, string)` returns `([]nui.ListboxItem, error)` and respects cancellation:

```go
// In a component; app.Query and app.Selected are *ui.Signal[string].
results := ui.NewAsync(app.Query.Get, fetchItems)
nui.Input(theme, app.Query, nui.InputOptions{Label: "Search"})
ui.Errored(func(err error, retry func()) {
    ui.Text(err.Error())
    nui.Button(theme, "Retry", nui.ButtonOptions{}).OnClick(retry)
}, func() {
    ui.Loading(func() { ui.Text("Loading results…") }, func() {
        nui.Listbox(theme, app.Selected, results.Get, func() nui.ListboxOptions {
            return nui.ListboxOptions{Label: "Results", IgnoreFilter: true,
                Loading: ui.IsPending(func() { results.Get() })}
        })
    })
})
```

NewAsync cancels the preceding request when the query changes and cancels on unmount; an obsolete result cannot publish. Loading hides first-load content; on a later query, Listbox's Loading state makes the old results unavailable for activation. Error text and Retry belong to the app. There is no public QueryState or query-ticket scheduler in the retained API; debouncing and paging are application policy.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| SelectMenu | Root, Trigger, Leading, Label, Trailing, Close, Editor, List, Header (group heading), SeparatorSlot, Item, ItemLeadingSlot, Body, ItemLabelSlot, Description, ItemTrailingSlot, Indicator, EmptySlot. The panel uses Popup.UI |

#### Examples (excerpt)

InputTags, PinInput, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| SelectMenu | SearchInput=true; the query resets after a selection and after closing |

#### Selection and pagination › SelectMenu search and reset

`SearchInput: nui.Set(false)` hides the search field, but its retained search term still filters; ExternalFilter or IgnoreFilter skip local filtering. `ResetSearchTermOnSelect` and `ResetSearchTermOnBlur` control clearing the query after a selection and after closing (by Escape, an outside click, or the app).

Selecting the current value again still closes the menu, resets the query, and fires OnSelect, but not OnChange. The clear button always clears the query; `ResetModelValueOnClear: nui.Set(false)` keeps the selection.

Listbox filters with Filter and FilterInput, SelectMenu with SearchInput and FilterInput. Both support SearchTerm, FilterFields, IgnoreFilter, and OnSearchTermChange, which ignores app assignments.

### Inputs, selection, and fields

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Build runs once for each mounted ID. Pass a new slice, signal or getter to reorder items without losing focus or drafts; bindings inside Build update its content. Change an ID to replace its builder. Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

#### Select and InputMenu › Search in large lists (excerpt)

Listbox, InputMenu and SelectMenu share local search over immutable item snapshots:

#### Select and InputMenu › Option row appearance (excerpt)

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

### Migrating to the run-once API

#### Components › Select, InputMenu and SelectMenu

Use `Select(theme, valueSignal, items, props)` and `SelectMultiple(theme, orderedSliceSignal, items, props)`. SelectState and SetOptions are removed; publish immutable option snapshots directly. Typed zero keys remain valid; use Optional[T] to represent absence explicitly.

Use InputMenu / InputMenuMultiple with a selected string / ordered slice signal. SearchState and the Multiple option are removed. SearchTerm and Open are optional signals borrowed at mount. The return value is InputMenuElement: its embedded Element is the compound layout, and Input is the native editor. SearchSelect now takes `(theme, selectedSignal, items, label)`. Autocomplete permits free text but does not change the selected-state type.

Use SelectMenu / SelectMenuMultiple with a string signal / native set and reactive ListboxItem data. SelectMenuState, SetItems and Handles are removed. Open borrows a signal; OnOpenChange reports user changes only. Both Loading and a pending local search block choosing obsolete results. Item cancellation, groups and virtualized rows remain supported.

Use Slots in place of UI/Style. Popups follow the [native lifetime/placement boundary](popover.md). Keep durable selections/queries in the app; app assignments and option changes are silent. Native query undo/redo updates bound values without change callbacks.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Affected: Input, Textarea, InputMenu, InputTags, PinInput, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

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
	Query, RemoteValue, RemoteQuery, Status            *ui.Signal[string]
	Open, RemoteLoading                                *ui.Signal[bool]
	Opens, Clears                                      *ui.Signal[int]
	RemoteItems                                        *ui.Signal[[]nui.ListboxItem]
	Current, Previous                                  int
	RequestQuery                                       string
}

func (app *model) view(theme nui.Theme) {
	items := ui.NewMemoFunc(func() []nui.ListboxItem {
		next := slices.Clone(app.Items.Get())
		for i := range next {
			if next[i].ID == "exact" {
				io := nui.ListboxItemOptions{}
				if next[i].Options != nil {
					io = *next[i].Options
				}
				previous := io.OnSelect
				io.OnSelect = func(e *nui.ListboxEvent) {
					if previous != nil {
						previous(e)
					}
					app.Attempts.Set(app.Attempts.Peek() + 1)
					if ui.Untrack(func() bool { return true }) {
						e.PreventDefault()
					}
				}
				next[i].Options = &io
			}
		}
		return next
	}, nil)
	options := nui.SelectMenuOptions{ListboxOptions: nui.ListboxOptions{SearchExecution: nui.SearchAuto, Label: "Languages", SearchTerm: app.Query, FilterInput: &nui.InputOptions{Label: "Search languages", Placeholder: "Search languages or cafe"}, OnChange: func() { app.Changes.Set(app.Changes.Peek() + 1) }, OnSelect: func(string) { app.Selections.Set(app.Selections.Peek() + 1) }, OnSearchTermChange: func(string) { app.Queries.Set(app.Queries.Peek() + 1) }, OnHighlight: func(string) { app.Highlights.Set(app.Highlights.Peek() + 1) }}, Open: app.Open, Placeholder: "Type something…", Clearable: true, Avatar: &nui.AvatarOptions{Text: "UI", Alt: "Language choice"}, OnOpenChange: func(bool) { app.Opens.Set(app.Opens.Peek() + 1) }, OnClear: func() { app.Clears.Set(app.Clears.Peek() + 1) }}
	ui.DynamicOn(func() bool { return false }, func(multiple bool) {
		if multiple {
			nui.SelectMenuMultiple(theme, app.Many, items, options)
		} else {
			nui.SelectMenu(theme, app.Value, items, options)
		}
	})
	nui.Button(theme, "Reorder options", nui.ButtonOptions{Variant: nui.Outline}).KeepFocus().OnClick(func() {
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
	ui.Textf("Open changes: %d · Clears: %d", app.Opens, app.Clears)
	ui.Show(func() bool { return false }, func() {
		ui.Text("Simulated remote search")
		nui.SelectMenu(theme, app.RemoteValue, app.RemoteItems, func() nui.SelectMenuOptions {
			return nui.SelectMenuOptions{ListboxOptions: nui.ListboxOptions{Label: "Remote options", SearchTerm: app.RemoteQuery, SearchExecution: nui.SearchAuto}, ExternalFilter: true, Loading: app.RemoteLoading.Get(), ResetSearchTermOnBlur: nui.Set(false), ResetSearchTermOnSelect: nui.Set(false), OnQuery: func(query string) {
				app.Previous = app.Current
				app.Current++
				app.RequestQuery = query
				app.RemoteLoading.Set(true)
				app.Status.Set("Request pending: " + query)
			}}
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			nui.Button(theme, "Complete stale request", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
				if app.Previous != app.Current {
					app.Status.Set("Stale result rejected")
				}
			})
			nui.Button(theme, "Complete current request", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
				if app.RemoteLoading.Peek() {
					app.RemoteItems.Set([]nui.ListboxItem{{ID: "result", Label: "Result: " + app.RequestQuery}})
					app.RemoteLoading.Set(false)
					app.Status.Set("Current result accepted")
				}
			})
			nui.Button(theme, "Cancel request", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Current++; app.RemoteLoading.Set(false); app.Status.Set("Request cancelled") })
		})
		ui.Text(app.Status)
		ui.Textf("Remote selection: %s", app.RemoteValue)
	})
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("")
	app.Many = ui.NewSet[string]()
	app.Changes, app.Selections, app.Queries, app.Attempts, app.Highlights = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	app.Items = ui.NewSignalFunc([]nui.ListboxItem{
		{ID: "languages", Label: "Languages", Kind: nui.ListboxLabel},
		{ID: "go", Label: "Go", Description: "Native applications", Icon: lucide.Code()},
		{ID: "rust", Label: "Rust", Description: "Systems programming", Chip: &nui.ChipOptions{Color: nui.Warning}},
		{ID: "typescript", Label: "TypeScript", Description: "Web applications", Avatar: &nui.AvatarOptions{Text: "TS", Alt: "TypeScript"}},
		{ID: "separator", Kind: nui.ListboxSeparator},
		{ID: "prefix", Label: "Cafeteria", Description: "Prefix match"},
		{ID: "contains", Label: "A café", Description: "Contains the query"},
		{ID: "exact", Label: "Café", Description: "Exact match; activation can be cancelled", Options: &nui.ListboxItemOptions{
			Decoration: nui.Decoration{Slots: nui.Slots{nui.ItemLabelSlot: s.FontWeight(600)}},
		}},
	}, slices.Equal)
	app.Query, app.RemoteValue, app.RemoteQuery, app.Status = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("No request")
	app.Open, app.RemoteLoading = ui.NewSignal(false), ui.NewSignal(false)
	app.Opens, app.Clears = ui.NewSignal(0), ui.NewSignal(0)
	app.RemoteItems = ui.NewSignalFunc([]nui.ListboxItem{}, nil)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "SelectMenu · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
