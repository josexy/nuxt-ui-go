<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# ToggleGroup

Single or multiple selection with a group of toggle buttons.

- Category: Themes and basic components
- Functions: `ToggleGroup`, `ToggleGroupMultiple`
- Types: `ToggleGroupOptions`, `ToggleGroupItem`
- Theme key: `nui.ComponentToggleGroup` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Use `ToggleGroup` with a persistent `*T` for single selection, or `ToggleGroupMultiple` with `*SelectionState[T]` for multiple selection. Give every item a unique, reflexive `Value` and a `Label` or `AccessibleLabel`.

## Things to know

- Clearing a single selection writes the zero value of `T` (use nonzero keys when empty is a distinct state). `PreventDeselect` is a Go extension for `ToggleGroup` and is ignored by `ToggleGroupMultiple`.
- Defaults: inactive Neutral/Ghost, active Primary/Soft, MD, Horizontal, 4 DIP gap, and `RovingFocus`/`Loop` enabled. Per-item options and `Decoration` override group settings.
- `OnChange` runs once per user change, never for programmatic edits. Disabled and loading items are skipped during keyboard navigation.

## API

```go
// ToggleGroup binds a persistent single selection. Activating the selected item
// clears *value to the zero value of T unless PreventDeselect is true (use
// nonzero keys when empty is a distinct state). Programmatic changes never call
// OnChange.
func ToggleGroup[T comparable](c *ui.Context, t Theme, value *T, items []ToggleGroupItem[T], opts ToggleGroupOptions) ui.Element

// ToggleGroupMultiple independently toggles membership in a persistent
// SelectionState. Programmatic mutations never invoke OnChange.
func ToggleGroupMultiple[T comparable](c *ui.Context, t Theme, selected *SelectionState[T], items []ToggleGroupItem[T], opts ToggleGroupOptions) ui.Element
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
	OnChange                func()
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
	Decoration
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

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Themes and basic components

#### Components and parts › Page structure and actions (excerpt)

| Component | Purpose and main options | Parts |
| --- | --- | --- |
| ToggleGroup / ToggleGroupMultiple | Single or multiple selection with orientation and roving keyboard focus | Root, Item, Label, Leading, Trailing |

#### Components and parts › Toggle and ToggleGroup

`Toggle` binds a `*bool` using `ToggleButtonOptions` (separate from the legacy `ToggleOptions` alias behind `CheckboxOptions` and `SwitchOptions`). `ToggleGroup` binds a single `*T` and `ToggleGroupMultiple` binds `*SelectionState[T]`. Keep the bound state in your app model; icon-only toggles require `AccessibleLabel`.

```go
nui.Toggle(c.Key("favorite"), theme, &app.Favorite, nui.ToggleButtonOptions{
    Label: "Favorite", Leading: lucide.Heart(),
})

items := []nui.ToggleGroupItem[string]{
    {Value: "left", Label: "Left"},
    {Value: "center", Label: "Center"},
    {Value: "right", Label: "Right"},
}
nui.ToggleGroup(c.Key("alignment"), theme, &app.Alignment, items, nui.ToggleGroupOptions{})
nui.ToggleGroupMultiple(c.Key("filters"), theme, &app.Filters, items, nui.ToggleGroupOptions{})
```

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

In `ToggleGroup`, activating the active item clears `*value` to the zero value of `T` (**use nonzero keys** when empty is a distinct state). `PreventDeselect: true` keeps it selected and is ignored by `ToggleGroupMultiple`. Every item needs a unique, reflexive `Value` so selection and focus survive reordering.

Groups default to `Horizontal` with a 4 DIP gap (`Orientation: nui.Vertical` stacks them) and act as one Tab stop (`RovingFocus` and `Loop` default to `true`). Arrows and Home/End move focus without selecting, skipping disabled and loading items; horizontal arrows mirror in RTL. Click, Space release, or unclaimed Enter key down activates a toggle and runs `OnChange` once per user change (never for programmatic edits). Holding Space shows pressed feedback without repeated activation; disabling or loading during the hold cancels it. There is no read-only mode; use `Disabled`.

In groups, `Root` styles the container, `Item` styles each button, and `Label`, `Leading`, and `Trailing` style its parts. Per-item visual options and `Decoration` override group settings; item `Square` inherits unless set.

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Toggle / ToggleGroup | Inactive Neutral/Ghost, active Primary/Soft, MD. Groups: Horizontal, 4 DIP gap, RovingFocus and Loop true, PreventDeselect=false |

#### Selection and pagination › Single selection, multiple selection, and reselecting (excerpt)

| Component or option | Behavior |
| --- | --- |
| `ToggleGroup(*T)` / `ToggleGroupMultiple(*SelectionState[T])` | Single deselection writes the zero value of `T` unless `PreventDeselect: true` (ignored by multiple). Arrows move focus without selecting; `RovingFocus` and `Loop` default true |

### Compatibility and known limitations

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| Toggle / ToggleGroup | Enter activates unless a window or form shortcut claims it; no read-only mode (use Disabled) |

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Value                string
	Many                 nui.SelectionState[string]
	Changes, ManyChanges int
	Reverse              bool
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	items := []nui.ToggleGroupItem[string]{{Value: "left", Label: "Left", AccessibleLabel: "Left", Leading: lucide.TextAlignStart()}, {Value: "center", Label: "Center", AccessibleLabel: "Center", Leading: lucide.TextAlignCenter()}, {Value: "right", Label: "Right", AccessibleLabel: "Right", Leading: lucide.TextAlignEnd()}}
	formats := []nui.ToggleGroupItem[string]{{Value: "italic", Label: "Italic", AccessibleLabel: "Italic", Leading: lucide.Italic()}, {Value: "underline", Label: "Underline", AccessibleLabel: "Underline", Leading: lucide.Underline()}, {Value: "strike", Label: "Strike", AccessibleLabel: "Strike", Disabled: true}}
	if s.Reverse {
		slices.Reverse(items)
		slices.Reverse(formats)
	}
	nui.ToggleGroup(c.Key("single"), t, &s.Value, items, nui.ToggleGroupOptions{Label: "Alignment", Orientation: nui.Horizontal, OnChange: func() { s.Changes++ }})
	ui.Textf(c, "Single: %s · Changes: %d", s.Value, s.Changes)
	nui.ToggleGroupMultiple(c.Key("multiple"), t, &s.Many, formats, nui.ToggleGroupOptions{Label: "Formatting", Orientation: nui.Horizontal, OnChange: func() { s.ManyChanges++ }})
	ui.Textf(c, "Multiple: %v · Changes: %d", s.Many.Values(), s.ManyChanges)
	nui.Button(c.Key("reverse"), t, "Reverse items", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Reverse = !s.Reverse })
}

func main() {
	s := &example{}

	s.Value = "left"
	s.Many.Add("italic")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "ToggleGroup · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
