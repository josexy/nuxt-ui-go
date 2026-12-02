<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Input

Single-line text input with icons, clear button, read-only, and loading states.

- Category: Inputs and selection
- Functions: `Input`
- Types: `InputOptions`
- Theme key: `nui.ComponentInput` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Pass a `*string` pointer to `nui.Input`; the component updates it as the user types. Keep the string outside the view function so rebuilds do not reset it. `Label` names the field and `Placeholder` hints what to enter.

## Things to know

- `Loading` shows an indicator while keeping the field editable; an explicit `Leading` icon keeps the loader on the leading side.
- `MaxLength` limits user input in UTF-16 code units. A rejected insertion keeps the caret and undo history and fires no `OnChange`; assigning the string from code does not truncate it.

## API

```go
func Input(c *ui.Context, t Theme, value *string, o InputOptions) ui.Element
```

### InputOptions

```go
type InputOptions struct {
	Label, Placeholder, ErrorMessage                 string
	Disabled, ReadOnly, Invalid, Password, Clearable bool
	ClearLabel                                       string
	Color                                            Color
	Variant                                          Variant
	Size                                             Size
	Leading, Trailing                                *ui.SVG
	Avatar                                           *AvatarOptions // Used when there is no leading icon or leading loader.
	Loading                                          bool
	LoadingIcon                                      *ui.SVG
	LoadingTrailing                                  bool
	Highlight                                        bool
	MaxLength                                        int // Native insertion limit in UTF-16 units; <= 0 is unlimited.
	OnChange, OnSubmit                               func(string)
	OnClear                                          func()
	UI                                               Styles
	// Style receives current-build parts; editor is where handles and editing actions bind.
	Style func(root, editor, leading, trailing ui.Element)
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Styles` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Input controls have sizes XS–XL (MD by default) with base single-line heights of 24, 28, 32, 36, and 40 DIP. Taller fonts make them taller; for example, Chinese fallback fonts on Linux can make an MD Input taller than 32 DIP.

Input, Textarea, Select, and InputMenu support these variants:

#### State, themes, and events › Focus and callbacks (excerpt)

Ordinary `ui.Handle.Focus` and component `ReturnFocus` options still reveal their target; the explicit app request above does not change those defaults. For Input or Textarea, bind the editor in `InputOptions.Style`, rather than the returned outer container.

#### Input and Textarea

##### Bind a string

Here `app.Name`, `app.Bio`, and `app.NameError` are string fields in the window's model:

```go
nui.FormField(c, theme, nui.FormFieldOptions{
    Label: "Name",
    Required: true,
    Error: app.NameError,
}, func(field nui.Theme) {
    nui.Input(c, field, &app.Name, nui.InputOptions{
        Placeholder: "Enter your name",
        Clearable: true,
        ClearLabel: "Clear name",
        OnChange: func(value string) { app.NameError = "" },
    }).FillWidth()
})
nui.Textarea(c, theme, &app.Bio, nui.TextareaOptions{
    InputOptions: nui.InputOptions{Label: "Bio", Placeholder: "Tell us about yourself"},
    Rows: 3,
    MaxRows: 6,
    AutoResize: true,
}).FillWidth()
```

The value must be a non-nil `*string`; an empty string is a valid value.

##### Common options

| Option | Purpose |
| --- | --- |
| Label / Placeholder | The accessible name and the placeholder text (Dimmed by default) |
| Invalid / ErrorMessage | Mark the control invalid. To show error text below it, use FormField.Error |
| Disabled / ReadOnly | ReadOnly allows selecting and copying but not editing, and turns IME off |
| Password | Hides the text in single-line Input; assistive technology gets no plain-text value |
| Leading / Trailing / Avatar | Icons on either side, and a leading avatar when there is no leading icon or spinner |
| Loading / LoadingIcon / LoadingTrailing | A spinner; the input stays editable. LoadingTrailing moves it to the end unless Leading is set |
| Clearable / ClearLabel | A clear button and its name |
| MaxLength | The most UTF-16 code units the user can insert; 0 or less means no limit |
| Highlight / Color / Variant / Size | Appearance. Highlight keeps the accent border when unfocused; an error takes precedence |
| OnChange / OnSubmit / OnClear | Input changes, Enter, and clearing |

##### Editing and clearing

MyGo's native editor handles editing, selection, clipboard, undo, and IME. It applies MaxLength as text is inserted: a partly accepted paste never splits a character, and a rejected insertion changes nothing and fires no OnChange. Values your app assigns are not truncated and fire no notifications.

The clear button appears only when there is text and the input is not read-only. Each clear updates the value, calls OnChange and OnClear once, and returns focus to the editor. A clear is not guaranteed to be one undoable edit.

**Known IME issue:** if you select text, start an IME composition, and cancel it, the selection is lost; undo restores it.

##### Styles and the editor Handle

Input and Textarea have the parts Root, Editor, Leading, and Trailing, and `Style(root, editor, leading, trailing)` runs last. The returned element is the outer container, not the editor: to bind focus or run editing commands, bind a persistent Handle to the editor in Style.

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

#### Select and InputMenu › InputMenu: drafts versus selected values (excerpt)

InputMenu has Input's four parts plus Panel, Item, and EmptySlot; style the panel through `Popup.Decoration`. `SearchSelect(c, theme, &state, label)` is an older shortcut that searches label and description and opens on click; new code should use InputMenu.

### Forms, dates, and data components

#### Lifecycle and themes (excerpt)

InputNumber, InputDate, and InputTime share Input's sizes, variants, colors, read-only and disabled states, icons, and error settings. Styles are listed in the style part index.

#### Numbers, tags, PINs, and ratings › InputNumber (excerpt)

Valid edits update the model as you type; Enter snaps a valid value or restores an invalid draft. AllowInvalid accepts finite values outside the bounds. Input is ASCII decimal or scientific notation, IME is off, and there is no locale or currency formatting. float64 is not an exact currency type.

#### Numbers, tags, PINs, and ratings › PinInput (excerpt)

One real editor sits behind the cells, so Tab enters it once and editing, paste, selection, and undo work as in an Input. Clicking a character selects it, typing replaces it and moves on, and a paste overwrites the following cells. `SeparatorEvery: 2` or `Separator: []int{3}` group the cells. OnComplete fires when the full length is reached and the value changed. The component does not read SMS or submit automatically.

#### Calendar, InputDate, and InputTime › Date and time styles and limits (excerpt)

The date and time inputs support Input's avatar, icons, loading, Highlight, and Clearable. Each segment is a stepper for assistive technology, named by field and unit. Root styles the frame, Editor the segment text, and Segment the placeholder and focus background. Segmented input has no text selection API, Placeholder, Password, MaxLength, or undo. For a time range, combine two InputTimes.

### Overlays, menus, and navigation

#### DropdownMenu and ContextMenu › Filtering and controlled state (excerpt)

`Filter: true` shows a search Input that receives focus when the menu opens. SearchTerm can bind a persistent string; otherwise `MenuState.Query` is used. FilterFields defaults to label and also accepts `description`, `id`, and `shortcut`. Matching is a case-insensitive substring match in the original order; IgnoreFilter shows the items as passed so your app can filter. Submenus filter only with their own `Content.Filter`. For background filtering, see [Search in large lists](select.md).

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

The pinned MyGo version has a known issue: **if you select text, start an IME composition, and cancel it, the selected text is lost.** Undo restores it. Headless tests reproduce it with Input, Textarea, and PinInput's text mode, and fail once MyGo fixes it, so that this section gets updated.

Affected: Input, Textarea, InputMenu, InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Value                    string
	Changes, Submits, Clears int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var parts nui.Styles

	nui.Input(c.Key("input"), t, &s.Value, nui.InputOptions{Label: "Project name", Placeholder: "Type something…", Clearable: true, UI: parts, OnChange: func(string) { s.Changes++ }, OnSubmit: func(string) { s.Submits++ }, OnClear: func() { s.Clears++ }}).FillWidth()
	ui.Textf(c, "Value: %s", s.Value)
	ui.Textf(c, "Changes: %d · Submits: %d · Clears: %d", s.Changes, s.Submits, s.Clears)
}

func main() {
	s := &example{}

	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Input · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
