<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# ToggleGroup

Single or multiple selection with a group of toggle buttons.

- Category: Themes and basic components
- Functions: `ToggleGroup`, `ToggleGroupMultiple`
- Types: `ToggleGroupOptions`, `ToggleGroupItem`
- Theme key: `nui.ComponentToggleGroup` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Use `ToggleGroup` with a `*ui.Signal[T]` for single selection, or `ToggleGroupMultiple` with a `*SelectionState[T]`, an ordered selection made with `nui.NewSelection`, for multiple selection. Items are a slice, or a function, signal or memo giving one; each keeps its toggle and focus by its `Value`. Give every item a unique, reflexive `Value` and a `Label` or `AccessibleLabel`.

## Things to know

- Clearing a single selection writes the zero value of `T` (use nonzero keys when empty is a distinct state). `PreventDeselect` is a Go extension for `ToggleGroup` and is ignored by `ToggleGroupMultiple`.
- Defaults: inactive Neutral/Ghost, active Primary/Soft, MD, Horizontal, 4 DIP gap, and `RovingFocus`/`Loop` enabled. Per-item options and `Decoration` override group settings.
- `OnChange` runs once per user change, never for the app's writes to the signal or the `SelectionState`. Disabled and loading items are skipped during keyboard navigation.
- With `RovingFocus` enabled, `Tab` initially focuses the first available toggle without changing the selection. On return, it restores the last focused toggle if still available.

## API

```go
// ToggleGroup binds value to a group of toggles, one pressed at a time: the
// item whose Value it holds. Pressing the pressed item sets value to T's
// zero value, unless PreventDeselect (give items nonzero values when none
// pressed is a state of its own). items are a slice, or a function, signal
// or memo giving one; each item keeps its toggle, and its focus, by its
// Value as the items change. OnChange hears the user's changes only.
func ToggleGroup[T comparable, I ui.ListValue[ToggleGroupItem[T]], P ToggleGroupProps](t Theme, value *ui.Signal[T], items I, props P) ui.Element

// ToggleGroupMultiple binds selected to a group of toggles that each add
// their item's Value to it or take it out, in the order the user presses
// them. As ToggleGroup, it keeps each item by its Value, and OnChange hears
// the user's changes only.
func ToggleGroupMultiple[T comparable, I ui.ListValue[ToggleGroupItem[T]], P ToggleGroupProps](t Theme, selected *SelectionState[T], items I, props P) ui.Element
```

### ToggleGroupOptions

```go
// ToggleGroupOptions styles single and multiple selection groups. RovingFocus
// and Loop default to true; Orientation defaults to Horizontal.
type ToggleGroupOptions struct {
	Color             Color
	Variant           Variant
	ActiveColor       Color
	ActiveVariant     Variant
	Size              Size
	Orientation       Orientation
	RovingFocus, Loop Optional[bool]
	// PreventDeselect keeps the selected item on in ToggleGroup only.
	// ToggleGroupMultiple ignores it.
	PreventDeselect         bool
	Disabled, Block, Square bool
	Animate                 Optional[bool]
	Label, Description      string
	// OnChange runs once for each change of the user's to the selection.
	// The app's writes to it run nothing.
	OnChange func()
	Decoration
}
```

### ToggleGroupItem

```go
// ToggleGroupItem identifies a toggle by a unique, reflexive business value.
// Visual options override the group's options; Square inherits when unset.
type ToggleGroupItem[T comparable] struct {
	Value                  T
	Label, AccessibleLabel string
	Leading, Trailing      *ui.SVG
	Avatar                 *AvatarOptions
	Disabled, Loading      bool
	LoadingIcon            *ui.SVG
	LoadingTrailing        bool
	Square                 Optional[bool]
	Color                  Color
	Variant                Variant
	ActiveColor            Color
	ActiveVariant          Variant
	// Slots style this item's toggle (Root, Label, Leading, Trailing), over
	// the group's Item, Label, Leading and Trailing.
	Decoration
}
```

### Related types

```go
// ToggleGroupProps is what ToggleGroup and ToggleGroupMultiple take for
// their options: options set once, or a function giving them.
type ToggleGroupProps interface {
	ToggleGroupOptions | func() ToggleGroupOptions
}
```

```go
// SelectionState is an ordered selection of unique keys, held in a signal:
// Values, Has and Len read it and follow it, as a signal's Get does, and
// their Peek forms read it in a handler. Set, Add, Remove and Clear change
// it from a handler or a Watch's apply, and wake what follows it only when
// the ordered selection changes. Its zero value is empty and ready to use;
// keep it in the app model, and do not copy it once used. Its methods never
// run a component's change callbacks: those report the user's edits.
type SelectionState[K comparable] struct {
	// contains filtered or unexported fields
}

// NewSelection returns a selection holding values, deduplicated in the order
// they first appear.
func NewSelection[K comparable](values ...K) *SelectionState[K]

// Add puts key at the end of the selection unless it is in it, and reports
// whether that changed it.
func (s *SelectionState[K]) Add(key K) bool

// Clear empties the selection, and reports whether it held any key.
func (s *SelectionState[K]) Clear() bool

// Has reports whether key is in the selection, and follows the selection.
func (s *SelectionState[K]) Has(key K) bool

// Len returns how many keys the selection holds, and follows it.
func (s *SelectionState[K]) Len() int

// PeekHas is Has, following nothing.
func (s *SelectionState[K]) PeekHas(key K) bool

// PeekLen is Len, following nothing.
func (s *SelectionState[K]) PeekLen() int

// PeekValues is Values, following nothing.
func (s *SelectionState[K]) PeekValues() []K

// Remove takes key out of the selection, keeping the order of the others,
// and reports whether that changed it.
func (s *SelectionState[K]) Remove(key K) bool

// Set makes values the selection, deduplicated in the order they first
// appear, and reports whether that changed it. An invalid key panics before
// anything changes. Nil and empty both clear it.
func (s *SelectionState[K]) Set(values []K) bool

// Toggle adds key when it is out of the selection and removes it when it is
// in, reporting whether it is in now.
func (s *SelectionState[K]) Toggle(key K) bool

// Values returns the selected keys in order, and follows the selection. The
// slice is the caller's: changing it does not change the selection.
func (s *SelectionState[K]) Values() []K
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| ToggleGroup / ToggleGroupMultiple | Single or multiple selection with orientation and roving keyboard focus | Root, Item, Label, Leading, Trailing |

#### Components and parts › Toggle and ToggleGroup

`Toggle` binds a `*ui.Signal[bool]` and takes `ToggleButtonOptions` (separate from the legacy `ToggleOptions` alias behind `CheckboxOptions` and `SwitchOptions`), or a function returning them, which it follows in place. `ToggleGroup` binds a `*ui.Signal[T]` and `ToggleGroupMultiple` a `*SelectionState[T]`, an ordered selection (see [reactive items and selection](select.md)). Keep the bound state in your app model; icon-only toggles require `AccessibleLabel`.

```go
// The app model holds Favorite *ui.Signal[bool], Alignment *ui.Signal[string]
// and Filters *nui.SelectionState[string], made with ui.NewSignal and
// nui.NewSelection.
nui.Toggle(theme, app.Favorite, nui.ToggleButtonOptions{
    Label: "Favorite", Leading: lucide.Heart(),
})

items := []nui.ToggleGroupItem[string]{
    {Value: "left", Label: "Left"},
    {Value: "center", Label: "Center"},
    {Value: "right", Label: "Right"},
}
nui.ToggleGroup(theme, app.Alignment, items, nui.ToggleGroupOptions{})
nui.ToggleGroupMultiple(theme, app.Filters, items, nui.ToggleGroupOptions{})
```

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

In `ToggleGroup`, activating the active item sets the value to the zero value of `T` (**use nonzero keys** when empty is a distinct state). `PreventDeselect: true` keeps it selected and is ignored by `ToggleGroupMultiple`, which adds keys in the order the user presses them. The items are a slice, or a function, signal or memo giving one. Each `Value` must be unique and satisfy `v == v`. This excludes NaN even inside a struct or array. Stable keys preserve focus and pressed state when items move or change labels.

Groups default to `Horizontal` with a 4 DIP gap (`Orientation: nui.Vertical` stacks them). With `RovingFocus` enabled (the default), each group is one Tab stop. Tab first focuses the first available toggle, even when another is selected. Returning to the group restores the last focused toggle if still available. Arrows and Home/End move focus without selecting, skipping disabled and loading items. Horizontal arrows mirror in RTL. `Loop` defaults to `true`.

Click, Space release, or unclaimed Enter key down activates a toggle and runs `OnChange`, and any `.OnChange` on the returned element, once per user change (never for the app's writes to the signal or the selection). Holding Space shows pressed feedback without repeated activation. Disabling or loading during the hold cancels activation. There is no read-only mode. Use `Disabled`.

In groups, `Root` styles the container, `Item` styles each button, and `Label`, `Leading`, and `Trailing` style its parts. Per-item visual options override group settings, and an item's `Slots` (`Root`, `Label`, `Leading`, `Trailing`) go over the group's; item `Square` inherits unless set.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Toggle / ToggleGroup | Inactive Neutral/Ghost, active Primary/Soft, MD. Groups: Horizontal, 4 DIP gap, RovingFocus and Loop true, PreventDeselect=false |

#### Selection and pagination › Single selection, multiple selection, and reselecting (excerpt)

| Component or option | Behavior |
| --- | --- |
| `ToggleGroup(*ui.Signal[T])` / `ToggleGroupMultiple(*SelectionState[T])` | Single deselection writes the zero value of `T` unless `PreventDeselect: true` (ignored by multiple). Arrows move focus without selecting; `RovingFocus` and `Loop` default true |

### Inputs, selection, and fields

#### Select and InputMenu › Reactive items and selection (excerpt)

ToggleGroupMultiple retains `SelectionState[T]`, an ordered selection backed by a signal. Its Values/Has/Len methods track reads; PeekValues/PeekHas/PeekLen are for handlers. Set/Add/Remove/Toggle/Clear change it silently, and Values returns an owned snapshot. This helper is distinct from the slice signals used by SelectMultiple/InputMenuMultiple.

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| Toggle / ToggleGroup | Enter activates unless a window or form shortcut claims it; no read-only mode (use Disabled) |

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
	Value                *ui.Signal[string]
	Many                 *nui.SelectionState[string]
	Changes, ManyChanges *ui.Signal[int]
	Reverse              *ui.Signal[bool]
}

func (app *model) view(theme nui.Theme) {
	items := []nui.ToggleGroupItem[string]{{Value: "left", Label: "Left", AccessibleLabel: "Left", Leading: lucide.TextAlignStart()}, {Value: "center", Label: "Center", AccessibleLabel: "Center", Leading: lucide.TextAlignCenter()}, {Value: "right", Label: "Right", AccessibleLabel: "Right", Leading: lucide.TextAlignEnd()}}
	formats := []nui.ToggleGroupItem[string]{{Value: "italic", Label: "Italic", AccessibleLabel: "Italic", Leading: lucide.Italic()}, {Value: "underline", Label: "Underline", AccessibleLabel: "Underline", Leading: lucide.Underline()}, {Value: "strike", Label: "Strike", AccessibleLabel: "Strike", Disabled: true}}
	ordered := func(list []nui.ToggleGroupItem[string]) []nui.ToggleGroupItem[string] {
		if !app.Reverse.Get() {
			return list
		}
		reversed := slices.Clone(list)
		slices.Reverse(reversed)
		return reversed
	}
	nui.ToggleGroup(theme, app.Value, func() []nui.ToggleGroupItem[string] { return ordered(items) }, nui.ToggleGroupOptions{Label: "Alignment", OnChange: func() { app.Changes.Set(app.Changes.Peek() + 1) }})
	ui.Textf("Single: %s · Changes: %d", app.Value, app.Changes)
	nui.ToggleGroupMultiple(theme, app.Many, func() []nui.ToggleGroupItem[string] { return ordered(formats) }, nui.ToggleGroupOptions{Label: "Formatting", OnChange: func() { app.ManyChanges.Set(app.ManyChanges.Peek() + 1) }})
	ui.Text(func() string {
		return fmt.Sprintf("Multiple: %v · Changes: %d", app.Many.Values(), app.ManyChanges.Get())
	})
	nui.Button(theme, "Reverse items", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Reverse.Set(!app.Reverse.Peek()) })
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("left")
	app.Many = nui.NewSelection("italic")
	app.Changes = ui.NewSignal(0)
	app.ManyChanges = ui.NewSignal(0)
	app.Reverse = ui.NewSignal(false)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "ToggleGroup · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
