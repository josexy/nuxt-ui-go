<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Select

Open a dropdown list to pick one or more options.

- Category: Inputs and selection
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Select`, `SelectMultiple`
- Types: `SelectOptions`
- Theme key: `nui.ComponentSelect` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Use `Select` for one value or `SelectMultiple` with persistent `SelectionState[T]`. `Option.Value` is the unique key, while `Label` and `Description` provide display text. Pass an optional `Open` pointer to control or observe popup visibility.

#### Data and selection ownership

Keep a separate SelectState for each control and call SetOptions during setup or a data change. Both controls use typed native virtual lists. Multiple selection uses SelectionState: Set/Add/Remove/Clear mutate it, while Values() explicitly returns an owned snapshot. External updates are silent; OnChange reports each accepted user change once. SetOptions(nil) releases options while keeping selection. Unchanged builds do not scan all options or selections; submission and bulk actions still depend on data size.

## Things to know

- Empty strings and zero values are valid `Option.Value`s; use `Optional[T]` or a sentinel value to represent unset.
- Missing single values fall back to the placeholder; multi-select preserves labels for temporarily absent items.
- External assignments, style updates, and opening/closing do not emit `OnChange`.

## API

```go
// Select never reserves a T zero value. Optional[T] or an explicit option models absence.
func Select[T comparable](c *ui.Context, t Theme, selected *T, s *SelectState[T], o SelectOptions) ui.Element

// SelectMultiple selects typed values from the state's submitted options. It
// shares Select's native virtual List path without converting business keys.
func SelectMultiple[T comparable](c *ui.Context, t Theme, selected *SelectionState[T], s *SelectState[T], o SelectOptions) ui.Element
```

### SelectOptions

```go
type SelectOptions struct {
	Label, Placeholder, ErrorMessage string
	Disabled, Invalid                bool
	Color                            Color
	Variant                          Variant
	Size                             Size
	Leading, Trailing                *ui.SVG
	Avatar                           *AvatarOptions
	Loading, LoadingTrailing         bool
	LoadingIcon, SelectedIcon        *ui.SVG
	Highlight                        bool
	Open                             *bool // Optional persistent state; nil keeps opening internal.
	Popup                            PopoverOptions
	OnChange                         func()
	Decoration
}
```

### Related types

```go
// SelectState owns the submitted typed options and popup state for one control
// in one window. Submit options outside views and do not copy a mounted state.
// SelectOptions.Open, when supplied, takes precedence over Open.
type SelectState[T comparable] struct {
	Open bool
	// contains filtered or unexported fields
}

// SetOptions owns a snapshot and validates unique, reflexive typed identities.
// Zero values are valid identities. Callbacks and immutable icon assets are
// referenced; changing a descriptor's callback requires another submission.
// Every accepted call advances the data revision; nil/empty releases its data.
func (s *SelectState[T]) SetOptions(options []Option[T])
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

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `PopoverOptions` → [popover.md](popover.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Input, Textarea, Select, and InputMenu support these variants:

#### State, themes, and events › Focus and callbacks (excerpt)

Fields show an accent border and focus ring while focused. Read-only fields can still be focused, selected, and copied. An open Select panel inherits its trigger's disabled state.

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

##### Select: single selection and empty values

Select reserves no zero value. To represent "nothing selected", wrap the value in an Optional:

```go
// Persistent fields: Region nui.Optional[string], RegionOptions nui.SelectState[nui.Optional[string]].
// In app setup, or an action that replaces the options:
app.RegionOptions.SetOptions([]nui.Option[nui.Optional[string]]{
    {Value: nui.Optional[string]{}, Label: "No region"},
    {Value: nui.Set("ap"), Label: "Asia Pacific", Description: "Singapore"},
    {Value: nui.Set("us"), Label: "United States", Disabled: true},
})

// In the view:
nui.Select(c, theme, &app.Region, &app.RegionOptions, nui.SelectOptions{
    Label: "Region",
    Placeholder: "Choose a region",
}).FillWidth()
```

A value with no matching option is kept and Placeholder is shown; with no options, the built-in "No data" message is shown.

SelectOptions adds Leading and Trailing (ChevronDown by default), Avatar, SelectedIcon (the check mark on the selected row), Loading, Highlight, Popup, and Open to the usual field options. Loading shows a spinner but does not disable selection. Open is an optional persistent `*bool`; without it, `SelectState.Open` is used, and focus returns to the trigger after closing. `Popup.Dismissible: nui.Set(false)` blocks Escape and outside clicks, but setting Open to false still closes it.

When open, the arrow keys, Home, End, and typed prefixes move the highlight, Enter or Space selects, and Escape closes. When a single Select is closed, typing a prefix changes the selection directly. Only a user change fires OnChange, once.

Select and InputMenu popups are at most 240 DIP tall and never taller than the room between the trigger and the window edge; the list scrolls, so every option stays reachable in a short window.

The parts are Root (the trigger), Label, Leading, Trailing, Panel, Item, and EmptySlot. There are no label or separator rows, no nested groups, and no item-aligned positioning. Select ignores Popup.Mode, OpenDelay, and CloseDelay; SelectMultiple supports them.

##### SelectMultiple: several values

SelectMultiple takes the same SelectOptions. Enter, Space, or a click toggles an option and keeps the popup open, and Ctrl/Cmd+A selects every enabled option. The trigger joins the selected labels with commas. See the example in Submitted data and SelectionState.

##### Option row appearance

Select, InputMenu, SelectMenu, Listbox, menus, and CommandPalette share one row style:

| Size | XS | SM | MD | LG | XL |
| --- | --- | --- | --- | --- | --- |
| Padding and gap (DIP) | 4 | 6 | 6 | 8 | 8 |
| Font size / line height (DIP) | 12/16 | 12/16 | 14/20 | 14/20 | 16/24 |
| Icon size (DIP) | 16 | 16 | 20 | 20 | 24 |

A highlighted row uses Elevated at 50% with Highlighted text, and the background fades over `Motion.Transition`. Selected rows show a check mark at the end, without a background. Descriptions sit below the label in Muted.

### Options and defaults

#### Selection and pagination › Single selection, multiple selection, and reselecting (excerpt)

| Component or option | Behavior |
| --- | --- |
| `Select(*T)` / `SelectMultiple(*SelectionState[T])` | One value or a set, both reading options from a SelectState and sharing SelectOptions and ComponentSelect styles |

### Forms, dates, and data components

#### Listbox, SelectMenu, and async search › Caching and large data sets (excerpt)

SetItems indexes the data once, so a build that changes nothing walks no items, and only visible rows are built. Submitting, filtering, Select All, prefix search, and `Values()` still cost time in proportion to the data.

### Overlays, menus, and navigation

#### Modal and Slideover › Closing and focus (excerpt)

Tab is trapped in the dialog, and an inner Select or Popover handles Escape first. The first focusable control receives focus, usually the close button; to focus a field instead, focus its Handle in the action that opens the dialog.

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
	Value                          string
	Many                           nui.SelectionState[string]
	SingleOptions, MultipleOptions nui.SelectState[string]
	Open, ManyOpen                 bool
	Changes, ManyChanges           int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var avatar *nui.AvatarOptions

	avatar = &nui.AvatarOptions{Text: "GO", Alt: "Language avatar"}

	nui.Select(c.Key("select"), t, &s.Value, &s.SingleOptions, nui.SelectOptions{Label: "Language", Placeholder: "Choose a language", Avatar: avatar, LoadingTrailing: true, Open: &s.Open, OnChange: func() { s.Changes++ }})
	ui.Textf(c, "Selected: %s · Changes: %d · Open: %v", s.Value, s.Changes, s.Open)
	nui.SelectMultiple(c.Key("multiple"), t, &s.Many, &s.MultipleOptions, nui.SelectOptions{Label: "Multiple languages", Placeholder: "Choose a language", Avatar: avatar, LoadingTrailing: true, Open: &s.ManyOpen, OnChange: func() { s.ManyChanges++ }})
	ui.Textf(c, "Selected IDs: %v · Changes: %d · Open: %v", s.Many.Values(), s.ManyChanges, s.ManyOpen)
	nui.Button(c.Key("open-one"), t, "Toggle single select", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Open = !s.Open })
	nui.Button(c.Key("open-many"), t, "Toggle multiple select", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.ManyOpen = !s.ManyOpen })
}

func main() {
	s := &example{}

	s.SingleOptions.SetOptions([]nui.Option[string]{{Value: "go", Label: "Go", Description: "Backend services", Icon: lucide.Code()}, {Value: "rust", Label: "Rust", Description: "Native applications", Icon: lucide.Code()}, {Value: "blocked", Label: "Disabled language", Disabled: true}, {Value: "typescript", Label: "TypeScript", Description: "Web applications", Icon: lucide.Code()}})
	s.MultipleOptions.SetOptions([]nui.Option[string]{{Value: "go", Label: "Go", Description: "Backend services", Icon: lucide.Code()}, {Value: "rust", Label: "Rust", Description: "Native applications", Icon: lucide.Code()}, {Value: "blocked", Label: "Disabled language", Disabled: true}, {Value: "typescript", Label: "TypeScript", Description: "Web applications", Icon: lucide.Code()}})
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Select · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
