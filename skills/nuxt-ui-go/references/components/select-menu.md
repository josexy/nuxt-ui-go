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

An outside press reaches the underlying control by default. Set `Popup: nui.PopoverOptions{SwallowOutside: true}` to consume that press. Changes apply on the next opening.

## Things to know

- The vertical popup fits its rows and search field up to Popup.MaxHeight (240 DIP by default). Set Height for a fixed list height.
- Open and SearchTerm borrow signals at mount. Update their values in place. User edits, including undo and redo, trigger OnSearchTermChange. Automatic resets are silent.
- Selection follows IDs. Multiple labels follow option order, then missing IDs in lexical order with their last known labels.
- With IgnoreFilter, the app owns remote cancellation, errors and stale results.
- Use the inner form theme. A disabled field or a pending submission with LoadingAuto closes the popup. Editing the filter or renaming an option leaves the field clean.
- Typing a query highlights the first enabled match when local results arrive in either immediate or background mode.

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
// Open and SearchTerm are borrowed at mount. Update their values in place.
type SelectMenuOptions struct {
	// Label names the trigger and the list for assistive technology;
	// Placeholder shows while nothing is selected.
	Label, Placeholder string
	// ErrorMessage marks the trigger invalid and is read as why; Error shows
	// its text in the popup above the options.
	ErrorMessage, Error string
	Disabled, Invalid   bool
	Color               Color
	Variant             Variant
	Size                Size
	// Highlight keeps the trigger's accent border while it is not focused.
	Highlight         bool
	Leading, Trailing *ui.SVG
	// Avatar shows when there is no leading icon or leading loading icon.
	Avatar       *AvatarOptions
	ShowTrailing Optional[bool]
	// Loading blocks the trigger and shows LoadingIcon in it and in place of
	// the options.
	Loading, LoadingTrailing bool
	LoadingIcon              *ui.SVG

	// Clearable shows a button clearing the selection, unless
	// ResetModelValueOnClear is false, and the query.
	Clearable              bool
	ClearIcon              *ui.SVG
	ClearOptions           *ButtonOptions
	ResetModelValueOnClear Optional[bool]

	// SearchInput shows the search field, as by default, and FocusSearch
	// focuses it as the popup opens. FilterInput gives its options.
	SearchInput, FocusSearch Optional[bool]
	FilterInput              *InputOptions
	// FilterFields are the fields the query matches: label (the default),
	// description, value or id, and group. An empty list matches nothing.
	FilterFields    []string
	SearchExecution SearchExecution
	// IgnoreFilter leaves the filtering to the app: the query filters
	// nothing.
	IgnoreFilter                                   bool
	SearchTerm                                     *ui.Signal[string]
	ResetSearchTermOnBlur, ResetSearchTermOnSelect Optional[bool]
	// OnSearchTermChange runs as the user changes the query.
	OnSearchTermChange func(string)

	// Build makes an option's content in place of its label and description,
	// once for each row; Label still names the row.
	Build        func(ListboxItem)
	EmptyText    string
	SelectedIcon *ui.SVG
	// A positive Height fixes the list's height. With zero, a vertical list
	// fits its options up to Popup.MaxHeight and a horizontal list keeps a
	// fixed viewport at Popup.MaxHeight (240 DIP by default).
	Height      float32
	Orientation Optional[Orientation]
	// ItemWidth is each item's width in a horizontal list, 160 DIPs when 0.
	ItemWidth        float32
	Loop             bool
	HighlightOnHover Optional[bool]
	// SelectionBehavior applies to SelectMenuMultiple; a single choice
	// always replaces the selection.
	SelectionBehavior SelectionBehavior

	// OnCreate offers the trimmed query as a new option when nothing
	// matches, or always with CreateWhenAlways.
	OnCreate                      func(string)
	CreateWhenAlways, CreateAtTop bool

	Open  *ui.Signal[bool]
	Popup PopoverOptions
	// OnChange runs after the user changed the selection, OnSelect as the
	// user chooses an item, even one already chosen, and OnHighlight as the
	// user moves the highlight.
	OnChange              func()
	OnSelect, OnHighlight func(string)
	OnClear               func()
	// OnOpenChange reports user opening and accepted dismissal, not app writes.
	OnOpenChange func(bool)
	Decoration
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

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `ButtonOptions` → [button.md](button.md), `ChipOptions` → [chip.md](chip.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `InputOptions` → [input.md](input.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `PopoverOptions` → [popover.md](popover.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Listbox, SelectMenu, and async search

##### SelectMenu: searchable popup

The popup passes outside presses through by default. Use `Popup: nui.PopoverOptions{SwallowOutside: true}` to keep the press from reaching a button or dialog underneath.

`SelectMenu(theme, value, items, props)` binds a `*ui.Signal[string]`, with empty meaning none. `SelectMenuMultiple` binds a `*ui.Set[string]`. The trigger lists selected labels in option order, then missing IDs in lexical order using their last known labels when available. Supply immutable ListboxItem data through a slice, getter, signal or memo. Items retain the Listbox contract: unique nonempty IDs, groups, structural rows, custom Build and item-level OnSelect cancellation.

Open and SearchTerm borrow their signal pointers at mount. Change the signal values in place. Replacing a pointer in the options does not rebind the control. Arrows on the trigger open and focus search; SearchInput false or FocusSearch false focuses the list. Search arrows move the highlight without replacing the editor. Enter chooses; single selection closes, multiple stays open. IME composition consumes its own editing/acceptance keys.

The default vertical popup fits the measured rows, group headings and search/status content up to `Popup.MaxHeight` (240 DIP by default), then scrolls. Filtering to fewer results shrinks it without replacing the editor. A positive `Height` still requests a fixed listbox height, capped by the popup; horizontal orientation keeps its fixed viewport.

| Option | Behavior |
| --- | --- |
| SearchInput | Shows search; hiding it still filters by the query |
| IgnoreFilter | Displays application-provided results without local filtering |
| ResetSearchTermOnSelect / ResetSearchTermOnBlur | Default true; clear query on selection / closing |
| Clearable / ClearOptions / ClearIcon | Accessible clear action in the trailing area |
| ResetModelValueOnClear | Default true; false preserves selection while clearing query |
| OnCreate / CreateWhenAlways / CreateAtTop | Keyboard-reachable creation request; never inserts/selects automatically |
| Loading / Error / EmptyText | Pending status that blocks selection, error status and empty text |

OnChange reports changes to the selection. OnSelect also reports choosing the current single item. Calling `PreventDefault` on the item event cancels both callbacks and keeps the popup open. OnSearchTermChange reports user edits, including undo and redo. App writes and automatic query resets stay silent.

In a FormField, use the selected ID as `Value`. Renaming an option or editing the popup search leaves the field clean. Disabling the enclosing field or submitting with the default `LoadingAuto` closes the popup without changing the selection or firing OnOpenChange.

The clear button is a sibling of the trigger. Style the trigger with Root and Trigger, group headings with Header and row adornments with ItemLeadingSlot and ItemTrailingSlot. Panel and Popup.Slots style the popup. See [native boundaries](popover.md).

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

NewAsync cancels the preceding request when the query changes and cancels on unmount; an obsolete result cannot publish. Loading hides first-load content; on a later query, Listbox's Loading state makes the old results unavailable for activation. Error text and Retry belong to the app. The app controls debouncing and paging.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| SelectMenu | Root, Trigger, Leading, Label, Trailing, Close, Editor, Panel, List, Header (group heading), SeparatorSlot, Item, ItemLeadingSlot, Body, ItemLabelSlot, Description, ItemTrailingSlot, Indicator, LoadingSlot, LoadingIconSlot, EmptySlot. Use `Popup.Slots` for the popover |

#### Examples (excerpt)

InputTags, PinInput, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| SelectMenu | SearchInput=true; the query resets after a selection and after closing |

#### Selection and pagination › SelectMenu search and reset

`SearchInput: nui.Set(false)` hides the search field, but its retained search term still filters; IgnoreFilter skips local filtering. `ResetSearchTermOnSelect` and `ResetSearchTermOnBlur` control clearing the query after a selection and after closing (by Escape, an outside click, or the app).

Selecting the current value again still closes the menu, resets the query, and fires OnSelect, but not OnChange. The clear button always clears the query; `ResetModelValueOnClear: nui.Set(false)` keeps the selection.

Listbox filters with Filter and FilterInput, SelectMenu with SearchInput and FilterInput. Both support SearchTerm, FilterFields, IgnoreFilter, and OnSearchTermChange, which ignores app assignments.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

On hover, Select and SelectMenu triggers (single and multiple) use `Elevated` for Outline and `Accented` at 75% opacity for Subtle. Editable fields such as InputMenu keep their resting background for these two variants. Soft and Ghost use `Elevated` on hover in both cases. Disabled controls keep their resting background.

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Build runs once for each mounted ID. Pass a new slice, signal or getter to reorder items without losing focus or drafts; bindings inside Build update its content. Change an ID to replace its builder. Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

#### Select and InputMenu › Choose an interaction (excerpt)

Select, InputMenu and SelectMenu share [Popover](popover.md) settings through `Popup`. Set `Popup: nui.PopoverOptions{SwallowOutside: true}` to close the choices on an outside press without activating the control underneath. The same setting works on their multiple-selection variants.

#### Select and InputMenu › Search in large lists (excerpt)

Listbox, InputMenu and SelectMenu share local search over immutable item snapshots:

A pending search keeps the query editable and blocks activation of obsolete rows. New queries/data cancel preceding work; closing the popup or unmounting cancels its worker. WASM background work yields in short batches. IgnoreFilter on Listbox and SelectMenu, or ExternalFilter on InputMenu, bypasses local matching; remote requests belong to the app. FilterFields nil means label only; an explicit empty list matches no nonempty query.

#### Select and InputMenu › Option row appearance (excerpt)

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

**Canceling composition over selected text loses the selection’s contents.** Undo restores the text. This affects Input, Textarea, InputMenu, InputTags, PinInput, Listbox and SelectMenu filters, ColorPicker’s HEX field and CommandPalette. Test this flow with the IMEs you support.

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Listbox / SelectMenu | String IDs, structural rows, filtering and ranking, cancellable item actions | No arbitrary objects or property paths. Case and diacritic folding, not full locale collation |

#### Accessibility and motion › Popover native boundaries (excerpt)

Pass the inner theme from Form, FormField or FieldGroup. Disabling the container closes its popups, even while searching in SelectMenu. Submitting a form also closes them when `LoadingAuto` is enabled. Disabling a native anchor alone can leave its popup open. Bind the same flag to `PopoverOptions.Disabled` or `MenuOptions.Disabled`.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value                                   *ui.Signal[string]
	Many                                    *ui.Set[string]
	Items                                   *ui.Signal[[]nui.ListboxItem]
	Query, RemoteValue, RemoteQuery, Status *ui.Signal[string]
	Open, RemoteLoading                     *ui.Signal[bool]
	RemoteItems                             *ui.Signal[[]nui.ListboxItem]
	Current, Previous                       int
	RequestQuery                            string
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
					if ui.Untrack(func() bool { return true }) {
						e.PreventDefault()
					}
				}
				next[i].Options = &io
			}
		}
		return next
	}, nil)
	options := nui.SelectMenuOptions{SearchExecution: nui.SearchAuto, Label: "Languages", SearchTerm: app.Query, FilterInput: &nui.InputOptions{Label: "Search languages", Placeholder: "Search languages or cafe"}, Open: app.Open, Placeholder: "Type something…", Clearable: true, Avatar: &nui.AvatarOptions{Text: "UI", Alt: "Language choice"}}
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
		return "Selected: " + strings.Join(selected, ", ")
	})
	ui.Show(func() bool { return false }, func() {
		ui.Text("Simulated remote search")
		nui.SelectMenu(theme, app.RemoteValue, app.RemoteItems, func() nui.SelectMenuOptions {
			return nui.SelectMenuOptions{Label: "Remote options", SearchTerm: app.RemoteQuery, SearchExecution: nui.SearchAuto, IgnoreFilter: true, Loading: app.RemoteLoading.Get(), ResetSearchTermOnBlur: nui.Set(false), ResetSearchTermOnSelect: nui.Set(false), OnSearchTermChange: func(query string) {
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
