<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputMenu

Type to filter suggestions inside an input and choose or submit a value.

- Category: Inputs and selection
- Functions: `InputMenu`, `InputMenuMultiple`, `SearchSelect`, `SearchSelect`
- Types: `InputMenuOptions`, `InputMenuElement`
- Theme key: `nui.ComponentInputMenu` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`InputMenu` binds a selected ID signal; `InputMenuMultiple` binds an ordered ID slice signal. Supply SearchTerm and Open signals at mount to borrow query and opening state. Option IDs must be nonempty. `InputMenuElement.Input` exposes the native editor.

An outside press reaches the underlying control by default. Set `Popup: nui.PopoverOptions{SwallowOutside: true}` to consume that press. Changes apply on the next opening.

## Things to know

- Popup height fits filtered results or status content up to Popup.MaxHeight (240 DIP by default), scrolling beyond that limit or the available window space. Type Rust to see the list shrink, then add unmatched text to see the compact empty state.
- Tags are virtualized in a viewport capped at 96 text-scaled DIP; the editor stays outside it.
- Read-only and disabled controls do not edit selection. App writes emit no input or selection events.
- Undo and redo restore the text and caret. Each query change fires OnChange once and leaves selected IDs unchanged.
- Autocomplete allows free-text submission; selection, query and multiple values remain separate. Closing and reopening may remount the list.
- An IME edit committed on blur calls `OnChange` once. Suggestions stay closed and the next control keeps focus.
- Clearing keeps suggestions closed until the next edit. Shift+Tab from the first tag leaves the field.
- In a form, the default mode tracks selected IDs. With `AllowCustom`, free-text edits also count as changes.
- `Option.Build` runs once per mounted row. Republishing equal options or filtering keeps its content; a row is made anew only when its Value, Label, Description, Icon or Disabled changes.

## API

### InputMenuOptions

```go
type InputMenuOptions struct {
	InputOptions
	EmptyText                                      string
	Popup                                          PopoverOptions
	AllowCustom, ExternalFilter                    bool
	FilterFields                                   []string
	SearchExecution                                SearchExecution
	Mode                                           InputMenuMode
	OpenOnClick, OpenOnFocus                       Optional[bool]
	ResetSearchTermOnBlur, ResetSearchTermOnSelect Optional[bool]
	ResetModelValueOnClear                         Optional[bool]
	HighlightOnHover                               Optional[bool]
	Loop                                           bool
	Open                                           *ui.Signal[bool]
	SearchTerm                                     *ui.Signal[string]
	SelectedIcon, DeleteIcon, ClearIcon            *ui.SVG
	OnValuesChange                                 func()
	OnCreate                                       func(string)
	CreateWhenAlways, CreateAtTop                  bool
	OnSelect                                       func(string)
}
```

### InputMenuElement

```go
// InputMenuElement is a mounted compound field. Style Element to constrain its
// width; Input exposes native editing. Neither belongs in a persistent app model.
type InputMenuElement struct {
	ui.Element
	Input *ui.TextInputElement
}

func InputMenu[I ui.ListValue[Option[string]], P InputMenuProps](t Theme, selected *ui.Signal[string], items I, props P) *InputMenuElement

func InputMenuMultiple[I ui.ListValue[Option[string]], P InputMenuProps](t Theme, selected *ui.Signal[[]string], items I, props P) *InputMenuElement

func SearchSelect[I ui.ListValue[Option[string]], V ui.StringValue](t Theme, selected *ui.Signal[string], items I, label V) *InputMenuElement

func (e *InputMenuElement) Focus(options ...ui.FocusOptions)
```

### Related types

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
type InputMenuMode uint8

const (
	InputMenuCombobox InputMenuMode = iota
	InputMenuAutocomplete
)
```

```go
type InputMenuProps interface {
	InputMenuOptions | func() InputMenuOptions
}
```

Types documented in other references: `InputOptions` → [input.md](input.md), `Mode` → [theme.md](theme.md), `Option` → [checkbox-group.md](checkbox-group.md), `Optional` → [theme.md](theme.md), `PopoverOptions` → [popover.md](popover.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Input, Textarea, Select, and InputMenu support these variants:

On hover, Select and SelectMenu triggers (single and multiple) use `Elevated` for Outline and `Accented` at 75% opacity for Subtle. Editable fields such as InputMenu keep their resting background for these two variants. Soft and Ghost use `Elevated` on hover in both cases. Disabled controls keep their resting background.

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Build runs once for each mounted ID. Pass a new slice, signal or getter to reorder items without losing focus or drafts; bindings inside Build update its content. Change an ID to replace its builder. Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

#### Select and InputMenu

##### Choose an interaction

| What you need | Component and selection |
| --- | --- |
| Pick one typed value | `Select`, `*ui.Signal[T]` |
| Pick several typed values in order | `SelectMultiple`, `*ui.Signal[[]T]` |
| Suggestions while typing | `InputMenu`, `*ui.Signal[string]` |
| Suggestions with selected tags | `InputMenuMultiple`, `*ui.Signal[[]string]` |
| A trigger with search inside the popup | [SelectMenu / SelectMenuMultiple](select-menu.md), signal / set |

Select, InputMenu and SelectMenu share [Popover](popover.md) settings through `Popup`. Set `Popup: nui.PopoverOptions{SwallowOutside: true}` to close the choices on an outside press without activating the control underneath. The same setting works on their multiple-selection variants.

`Option[T]` holds Value, Label, Description, Disabled, Icon and `Build func(Theme)`. Values are unique, reflexive typed identities; labels never replace keys. Supply Label even with Build, for search and accessibility. Build runs for visible rows and overscan, so it must not perform business operations. It runs once per mounted row: republishing equal options or filtering keeps its content, and a row is made anew only when its option's Value, Label, Description, Icon or Disabled changes. A different Build function alone does not remake the row; bind changing values inside it.

##### Reactive items and selection

Pass immutable items as a slice, getter, signal or memo. Publish a replacement slice when labels, callbacks or disabled flags change; do not mutate a published slice. Duplicate keys, non-reflexive values and empty IDs where forbidden are programming errors.

```go
// Application setup; retain these signals in the app model.
status := ui.NewSignal(0)
choices := ui.NewSignalFunc([]nui.Option[int]{
    {Value: 0, Label: "Draft"}, {Value: 1, Label: "Published"},
}, nil)

// In the component:
nui.Select(theme, status, choices, nui.SelectOptions{Label: "Status"})
```

SelectMultiple and InputMenuMultiple deduplicate their ordered slice projection, preserving the first occurrence without rewriting app-owned values. Publish a new slice from handlers. Selected values missing from the current options retain their last known labels. App writes and presentation changes are silent; effective user changes notify once. Each component owns its local highlight, scroll and search state.

ToggleGroupMultiple retains `SelectionState[T]`, an ordered selection backed by a signal. Its Values/Has/Len methods track reads; PeekValues/PeekHas/PeekLen are for handlers. Set/Add/Remove/Toggle/Clear change it silently, and Values returns an owned snapshot. This helper is distinct from the slice signals used by SelectMultiple/InputMenuMultiple.

Unchanged collections are not rescanned on unrelated style changes. Data publication, searching, bulk selection and explicit selected-key snapshots remain data-dependent operations; virtualized construction is bounded by visible rows plus overscan.

##### Search in large lists

Listbox, InputMenu and SelectMenu share local search over immutable item snapshots:

| SearchExecution | Behavior |
| --- | --- |
| SearchAuto | Background above 2,048 candidates; immediate otherwise |
| SearchImmediate | UI-thread matching |
| SearchBackground | Background matching |

A pending search keeps the query editable and blocks activation of obsolete rows. New queries/data cancel preceding work; closing the popup or unmounting cancels its worker. WASM background work yields in short batches. ExternalFilter bypasses local matching; [remote requests](listbox.md) belong to the app. FilterFields nil means label only; an explicit empty list matches no nonempty query.

##### InputMenu: drafts versus selected values

`InputMenu(theme, selected, items, props)` binds a string ID; empty means no selection and option IDs must be nonempty. `InputMenuMultiple` instead binds an ordered string slice signal. SearchTerm and Open optionally borrow app signals at mount; nil uses local state. The returned `InputMenuElement` exposes the native editor as Input; style its embedded Element to constrain the compound field's width. Mounted elements must not be stored in long-lived app models.

Clicking focuses by default. Typing, arrows or the trailing button open suggestions; OpenOnClick/OpenOnFocus opt into opening on those events. The editor retains focus while choosing. Changing items updates the open list without discarding the draft. Disabled/read-only blocks edits and closes the popup.

If leaving InputMenu or InputMenuMultiple commits an IME edit, `OnChange` receives the text once. Suggestions stay closed and focus stays on the new control. The usual query reset settings apply.

The popup fits its measured suggestions, including descriptions and custom rows, up to `Popup.MaxHeight` (240 DIP by default). Filtering to fewer matches or an empty status shrinks it in place. Longer results scroll within that limit and the available window space. This also applies to InputMenuMultiple and SearchSelect.

| Action | Notification and state |
| --- | --- |
| Text edit, including undo and redo | OnChange(text) once per changed draft. Restoring text leaves the selection unchanged |
| Choose a suggestion | OnSelect(ID); multiple edits also call OnValuesChange once |
| Enter without a chosen suggestion, AllowCustom true | OnSubmit(query), without selecting a business ID |
| Clear | Clears query; resets selection unless ResetModelValueOnClear is false; OnClear once |
| Remove a tag | OnValuesChange once; focus returns to the editor |
| App updates query or selection | No user callback |

Selected tags use a bounded, virtualized viewport, capped at 96 text-scaled DIP, with the query editor outside. Shift+Tab from the editor reaches the last tag; arrows, Tab/Shift+Tab, Home and End move between tags. Shift+Tab from the first tag leaves the field. Delete, Backspace or the removal action removes a tag. Backspace in an empty query removes the last value. Programmatic removal of a focused tag returns focus to the editor.

In InputMenuMultiple and InputTags, hovering over an enabled tag removal button changes its icon from `Dimmed` to `Text` and fills the button with `Accented` at 75% opacity. Read-only fields disable these buttons.

In a Form, InputMenu tracks the selected IDs. A search query, a renamed option or a reset on blur leaves the field clean and preserves any pending submission. When AllowCustom is enabled, edits to the free-text draft count as field edits.

OnCreate requests creation without inserting or selecting an item. Autocomplete permits free-text submission and preserves the draft on blur; query and selected IDs remain separate. See reset policies. `SearchSelect(theme, selected, items, label)` is a convenience wrapper that searches label/description and opens on click.

##### Option row appearance

Select and InputMenu expose `Root`, `Editor`, `Leading`, `Trailing`, `Panel`, `List`, `Item`, `ItemLeadingSlot`, `ItemLabelSlot`, `Description`, `Indicator`, `LoadingSlot` and `EmptySlot`. Select also exposes `Label` for the trigger text.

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

| API / mode | Application state |
| --- | --- |
| InputMenu | Selected ID in `*ui.Signal[string]`; optional SearchTerm query signal |
| InputMenuMultiple | Ordered IDs in `*ui.Signal[[]string]`, shown as virtualized tags |
| InputMenuAutocomplete | Allows free text and fills a chosen suggestion's label; selection remains separate from query |

OnValuesChange reports user changes to the multiple selection; OnSelect reports the ID activated. Application assignments are silent.

##### Local or external search

The default is case-insensitive substring matching on Label. FilterFields accepts label, description and value. ExternalFilter displays supplied options directly; applications own requests and stale-result rejection. Publishing a new item snapshot refreshes the open popup, preserving query and selection. Local pending searches cannot activate obsolete rows.

##### Creating options

OnCreate adds an actionable row when nothing matches; CreateWhenAlways allows it whenever no option has the query as its ID. CreateAtTop moves it first. It reports the trimmed query without adding or selecting anything. The application publishes the resulting item snapshot.

##### Opening and resetting

OpenOnClick/OpenOnFocus default false; typing, arrows and the trailing button open the panel. Loop defaults false and HighlightOnHover true. Open/SearchTerm signals are borrowed at mount.

ResetSearchTermOnSelect/ResetSearchTermOnBlur default true: a single selection restores its label and multiple selection clears the draft. Autocomplete fills the chosen label and retains free text on blur. Use InputMenuMultiple explicitly for multiple IDs; Mode no longer changes the selection type.

ResetModelValueOnClear defaults true and controls the clear button. Autocomplete clears the model on Clear. Deleting query text with the keyboard never clears selection. Read-only or disabled controls reject selection/tag edits. Undo and redo report query edits through OnChange and leave selected IDs unchanged.

### Forms, dates, and data components

#### Form › Validating, hiding, and resetting (excerpt)

If a shortcut calls `Submit` during IME composition in Input, Textarea, InputNumber, InputMenu or InputTags, the form blurs that editor and commits its text before validation. A direct call to `BeginAsync` also finishes composition before taking the snapshot. Other forms keep their focus and draft.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

**Canceling composition over selected text loses the selection’s contents.** Undo restores the text. This affects Input, Textarea, InputMenu, InputTags, PinInput, Listbox and SelectMenu filters, ColorPicker’s HEX field and CommandPalette. Test this flow with the IMEs you support.

#### Undo and redo notifications (excerpt)

- InputNumber reports a changed draft through `OnChange`. It also calls `OnValueChange` when the restored draft changes the committed value.
- PinInput reports edits through `OnChange` without repeating `OnComplete`.
- InputMenu and InputTags report draft edits independently of the selection or tags. Filter fields report restored queries through `OnSearchTermChange`.
- ColorPicker reports a changed color from HEX or RGBA history through its usual throttled `OnChange`.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value, Query, Created                        *ui.Signal[string]
	Many                                         *ui.Signal[[]string]
	Items                                        *ui.Signal[[]nui.Option[string]]
	Open                                         *ui.Signal[bool]
	Queries, Selections, Values, Clears, Submits *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	options := func() nui.InputMenuOptions {
		var avatar *nui.AvatarOptions
		var selected, remove, clear *ui.SVG
		avatar = &nui.AvatarOptions{Text: "GO", Alt: "Search avatar"}
		selected = lucide.Heart()
		remove = lucide.Minus()
		clear = lucide.Eraser()
		return nui.InputMenuOptions{InputOptions: nui.InputOptions{Avatar: avatar, Label: "Project name", Placeholder: "Type something…", LoadingTrailing: true, Clearable: true, OnChange: func(string) { app.Queries.Set(app.Queries.Peek() + 1) }, OnClear: func() { app.Clears.Set(app.Clears.Peek() + 1) }, OnSubmit: func(string) { app.Submits.Set(app.Submits.Peek() + 1) }}, SelectedIcon: selected, DeleteIcon: remove, ClearIcon: clear, SearchExecution: nui.SearchAuto, Mode: nui.InputMenuCombobox, SearchTerm: app.Query, Open: app.Open, OnSelect: func(string) { app.Selections.Set(app.Selections.Peek() + 1) }, OnValuesChange: func() { app.Values.Set(app.Values.Peek() + 1) }}
	}
	ui.DynamicOn(func() bool { return false }, func(multiple bool) {
		if multiple {
			nui.InputMenuMultiple(theme, app.Many, app.Items, options)
		} else {
			nui.InputMenu(theme, app.Value, app.Items, options)
		}
	})
	ui.Textf("Query: %s · Selected: %s · IDs: %v", app.Query, app.Value, app.Many)
	ui.Textf("Events: query %d · select %d · values %d · clear %d · submit %d", app.Queries, app.Selections, app.Values, app.Clears, app.Submits)
	ui.Textf("Open: %v · Create request: %s", app.Open, app.Created)
	nui.Button(theme, "Toggle search list", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Open.Set(!app.Open.Peek()) })
}

func main() {
	app := &model{}
	app.Value, app.Query, app.Created = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	app.Many = ui.NewSignalFunc([]string{}, slices.Equal)
	app.Items = ui.NewSignalFunc([]nui.Option[string]{{Value: "go", Label: "Go", Description: "Backend services", Icon: lucide.Code()}, {Value: "rust", Label: "Rust", Description: "Native applications", Icon: lucide.Code()}, {Value: "blocked", Label: "Disabled language", Disabled: true}, {Value: "typescript", Label: "TypeScript", Description: "Web applications", Icon: lucide.Code()}}, nil)
	app.Open = ui.NewSignal(false)
	app.Queries, app.Selections, app.Values, app.Clears, app.Submits = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputMenu · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
