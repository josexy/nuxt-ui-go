<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Select

Open a dropdown list to pick one or more options.

- Category: Inputs and selection
- Functions: `Select`, `SelectMultiple`
- Types: `SelectOptions`
- Theme key: `nui.ComponentSelect` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Select(theme, value, items, props)` binds a `*ui.Signal[T]`; `SelectMultiple` binds an ordered `*ui.Signal[[]T]`. Supply immutable items as a slice, signal, memo or getter and publish a replacement to update them. Keys retain their type, including zero; represent absence explicitly with `Optional[T]`.

An outside press reaches the underlying control by default. Set `Popup: nui.PopoverOptions{SwallowOutside: true}` to consume that press. Changes apply on the next opening.

## Things to know

- App assignments and item updates are silent; an effective user change calls OnChange once. Loading shows a waiting status and blocks selection.
- Publish immutable options and ordered selections. Styling does not rescan collections; publication, search and bulk selection remain data-dependent.
- Popup height fits its content up to Popup.MaxHeight (240 DIP by default), scrolling beyond that limit or the available window space. Change Popup.MaxHeight in All fields to compare a short list with scrolling at a lower limit.
- Popups use native dismissal and placement. Position changes apply on the next opening; content may mount afresh.
- When options change, the open list keeps a valid highlight. Otherwise it highlights an enabled selection or the first available option.
- `Option.Build` runs once per mounted row. Republishing equal options or filtering keeps its content; a row is made anew only when its Value, Label, Description, Icon or Disabled changes.

## API

```go
// Select chooses a typed value, including its zero. Model absence explicitly
// with Optional[T] or an option; labels are never used as business identities.
func Select[T comparable, I ui.ListValue[Option[T]], P SelectProps](t Theme, selected *ui.Signal[T], items I, props P) ui.Element

// SelectMultiple binds an ordered selection signal to immutable typed options.
// Effective user toggles notify once; publishing items or values stays silent.
func SelectMultiple[T comparable, I ui.ListValue[Option[T]], P SelectProps](t Theme, selected *ui.Signal[[]T], items I, props P) ui.Element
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
	// Open is borrowed at mount; nil keeps opening local to the instance.
	Open     *ui.Signal[bool]
	Popup    PopoverOptions
	OnChange func()
	Decoration
}
```

### Related types

```go
type SelectProps interface {
	SelectOptions | func() SelectOptions
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Option` → [checkbox-group.md](checkbox-group.md), `PopoverOptions` → [popover.md](popover.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Input, Textarea, Select, and InputMenu support these variants:

On hover, Select and SelectMenu triggers (single and multiple) use `Elevated` for Outline and `Accented` at 75% opacity for Subtle. Editable fields such as InputMenu keep their resting background for these two variants. Soft and Ghost use `Elevated` on hover in both cases. Disabled controls keep their resting background.

#### State, themes, and events › Focus and callbacks (excerpt)

Editable fields show focus for both pointer and keyboard input. Read-only fields still allow focus, selection and copying. Buttons, sliders and popup triggers show a ring on Tab or keyboard interaction, including after a click. An open Select panel inherits its trigger’s disabled state.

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

##### Select: single selection and empty values

Select accepts zero as an ordinary identity. Model absence explicitly, for example:

```go
region := ui.NewSignal(nui.Optional[string]{})
nui.Select(theme, region, []nui.Option[nui.Optional[string]]{
    {Value: nui.Optional[string]{}, Label: "No region"},
    {Value: nui.Set("ap"), Label: "Asia Pacific"},
}, nui.SelectOptions{Label: "Region"})
```

An unknown value without a cached label shows Placeholder. Leading, Trailing (default ChevronDown), Avatar, SelectedIcon, Loading and Highlight style the trigger and rows. Loading displays a waiting status and blocks choosing. `Open *ui.Signal[bool]` is borrowed at mount; nil keeps opening local. Native dismissal returns focus where appropriate. `Popup.Dismissible: Set(false)` refuses native dismissal, while app closing and explicit disabling still work.

Arrows, Home/End and typed prefixes move the highlight. Enter or Space chooses, and Escape dismisses. Typing a prefix on a closed single Select changes its selection. Prefix matching accepts committed text, including Chinese characters. Attach diagnostic `ObserveInput` handlers to a parent because MyGo keeps one observer per element and Select uses its own for text input. When open options change, a valid highlight stays in place. Otherwise the list highlights an enabled selection or the first enabled option. The popup matches the trigger width and fits its rows up to `Popup.MaxHeight` (240 DIP by default) or the available space. Placement and Offset take effect on each opening. See [popup disabling](popover.md).

##### SelectMultiple: several values

SelectMultiple takes the same options. Choosing toggles a value and keeps the popup open. Ctrl/Cmd+A chooses all enabled options. The trigger joins selected labels in selection order; OnChange reports effective user edits only.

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

#### Selection and pagination › Single selection, multiple selection, and reselecting (excerpt)

| Component or option | Behavior |
| --- | --- |
| `Select(*ui.Signal[T])` / `SelectMultiple(*ui.Signal[[]T])` | One value or an ordered slice, reading immutable reactive items and sharing SelectOptions/ComponentSelect styles |

### Forms, dates, and data components

#### Listbox, SelectMenu, and async search › Caching and large data sets (excerpt)

Listbox indexes a new item snapshot when it changes. Unrelated updates do not scan the items, and only visible rows are built. Publishing data, filtering, Select All, prefix search and enumerating selected keys still cost time in proportion to the data.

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
	Value                *ui.Signal[string]
	Many                 *ui.Signal[[]string]
	Items                *ui.Signal[[]nui.Option[string]]
	Open, ManyOpen       *ui.Signal[bool]
	Changes, ManyChanges *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	options := func() nui.SelectOptions {
		var avatar *nui.AvatarOptions
		avatar = &nui.AvatarOptions{Text: "GO", Alt: "Language avatar"}
		return nui.SelectOptions{Label: "Language", Avatar: avatar, Placeholder: "Choose a language", LoadingTrailing: true, Open: app.Open, OnChange: func() { app.Changes.Set(app.Changes.Peek() + 1) }}
	}
	nui.Select(theme, app.Value, app.Items, options)
	ui.Textf("Selected: %s · Changes: %d · Open: %v", app.Value, app.Changes, app.Open)
	nui.SelectMultiple(theme, app.Many, app.Items, func() nui.SelectOptions {
		o := options()
		o.Label = "Multiple languages"
		o.Open = app.ManyOpen
		o.OnChange = func() { app.ManyChanges.Set(app.ManyChanges.Peek() + 1) }
		return o
	})
	ui.Textf("Selected IDs: %v · Changes: %d · Open: %v", app.Many, app.ManyChanges, app.ManyOpen)
	nui.Button(theme, "Toggle single select", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Open.Set(!app.Open.Peek()) })
	nui.Button(theme, "Toggle multiple select", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.ManyOpen.Set(!app.ManyOpen.Peek()) })
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("")
	app.Many = ui.NewSignalFunc([]string{}, slices.Equal)
	app.Items = ui.NewSignalFunc([]nui.Option[string]{{Value: "go", Label: "Go", Description: "Backend services", Icon: lucide.Code()}, {Value: "rust", Label: "Rust", Description: "Native applications", Icon: lucide.Code()}, {Value: "blocked", Label: "Disabled language", Disabled: true}, {Value: "typescript", Label: "TypeScript", Description: "Web applications", Icon: lucide.Code()}}, nil)
	app.Open, app.ManyOpen = ui.NewSignal(false), ui.NewSignal(false)
	app.Changes, app.ManyChanges = ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Select · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
