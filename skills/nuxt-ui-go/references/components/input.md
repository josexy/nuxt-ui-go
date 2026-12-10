<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Input

Single-line text input with icons, clear button, read-only, and loading states.

- Category: Inputs and selection
- Functions: `Input`
- Types: `InputOptions`
- Theme key: `nui.ComponentInput` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind a `*ui.Signal[string]` from the app model with `nui.Input`: typing writes it, and the app's writes show in the field. Options are `InputOptions`, or a function returning them, which the field follows in place, keeping the caret, the selection and what is being composed. `Label` names the field and `Placeholder` hints what to enter.

## Things to know

- `Loading` shows an indicator while keeping the field editable; an explicit `Leading` icon keeps the loader on the leading side.
- `MaxLength` limits user input in UTF-16 code units. A rejected insertion keeps the caret and undo history and fires no `OnChange`; the app's writes to the signal are not truncated.
- The clear button is no stop of Tab: clicking it leaves the focus in the field, as MyGo's SearchField does, and undo brings the cleared text back.

## API

```go
// Input edits value in a one-line Nuxt UI text field: the field itself,
// which takes the focus, with its icons, avatar, loading icon and clear
// button inside it. Style it, focus it and edit its text through the
// element it returns. props are InputOptions, or a function returning
// them, which it follows in place, keeping the caret, the selection and
// what is being composed.
func Input[P InputProps](t Theme, value *ui.Signal[string], props P) *ui.TextInputElement
```

### InputOptions

```go
// InputOptions are an Input's options, and a Textarea's with
// TextareaOptions.
type InputOptions struct {
	// Label names the field for assistive technology; Placeholder shows
	// while it is empty, in Dimmed.
	Label, Placeholder string
	// ErrorMessage marks the field invalid and is read as why; Invalid
	// marks it with a generic message. To show text below the field, use
	// FormField's Error.
	ErrorMessage string
	// ReadOnly keeps the text from being changed: it can still be
	// selected and copied.
	Disabled, ReadOnly, Invalid bool
	// Password hides the text of a one-line Input; a Textarea ignores it.
	Password bool
	// Clearable shows a button clearing the text while there is any and
	// the field is not read-only; ClearLabel names it.
	Clearable  bool
	ClearLabel string
	Color      Color
	Variant    Variant
	Size       Size
	Leading    *ui.SVG
	Trailing   *ui.SVG
	// Avatar shows when there is no leading icon or leading loading icon.
	Avatar *AvatarOptions
	// Loading shows a turning LoadingIcon at the start, or at the end with
	// LoadingTrailing unless Leading is set. The field stays editable.
	Loading         bool
	LoadingIcon     *ui.SVG
	LoadingTrailing bool
	// Highlight keeps the accent border while the field is not focused;
	// an invalid field's error border wins.
	Highlight bool
	// MaxLength is the most UTF-16 code units the user can insert; 0 or
	// less is no limit. It does not cut a value the app sets.
	MaxLength int
	// OnChange runs with the text after each change of the user's:
	// typing, pasting, cutting, clearing. The app's writes to the value
	// run nothing.
	OnChange func(string)
	// OnSubmit runs with the text as Enter is pressed in an Input, or
	// Cmd+Enter (Ctrl+Enter) in a Textarea.
	OnSubmit func(string)
	// OnClear runs after the clear button empties the field.
	OnClear func()
	Decoration
}
```

### Related types

```go
// InputProps is what Input takes for its options: options set once, or a
// function giving them, which the input follows.
type InputProps interface {
	InputOptions | func() InputOptions
}
```

Types documented in other references: `AvatarOptions` → [avatar.md](avatar.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Input controls have sizes XS–XL (MD by default) with base single-line heights of 24, 28, 32, 36, and 40 DIP. Taller fonts make them taller; for example, Chinese fallback fonts on Linux can make an MD Input taller than 32 DIP.

Input, Textarea, Select, and InputMenu support these variants:

#### State, themes, and events › Focus and callbacks (excerpt)

Ordinary `ui.Handle.Focus` and component `ReturnFocus` options still reveal their target; the explicit app request above does not change those defaults. Input and Textarea return the field itself, which takes the focus: focus it, or keep it with `.Ref`, through the returned element.

#### Input and Textarea

##### Bind a string

Here `app.Name` and `app.Bio` are `*ui.Signal[string]` fields of the window's model, made with `ui.NewSignal("")`:

```go
nui.Input(theme, app.Name, nui.InputOptions{
    Label: "Name",
    Placeholder: "Enter your name",
    Clearable: true,
    OnChange: func(value string) { app.NameError.Set("") },
})
nui.Textarea(theme, app.Bio, nui.TextareaOptions{
    InputOptions: nui.InputOptions{Label: "Bio", Placeholder: "Tell us about yourself"},
    Rows: 3,
    MaxRows: 6,
    AutoResize: true,
})
```

Typing writes the signal, and the app's writes show in the field without running OnChange. The signal must not be nil; an empty string is a valid value. Options are an `InputOptions` (a `TextareaOptions` for Textarea) or a function returning one, which the field follows in place: a new color, size, invalid flag, placeholder or icon keeps the focus, the caret, the selection and what an input method is composing.

##### Common options

| Option | Purpose |
| --- | --- |
| Label / Placeholder | The accessible name and the placeholder text (Dimmed by default) |
| Invalid / ErrorMessage | Mark the control invalid; ErrorMessage is read as the reason. To show error text below it, use FormField.Error |
| Disabled / ReadOnly | ReadOnly allows selecting and copying but not editing, and turns IME off |
| Password | Hides the text in single-line Input; assistive technology gets no plain-text value |
| Leading / Trailing / Avatar | Icons on either side, and a leading avatar when there is no leading icon or spinner |
| Loading / LoadingIcon / LoadingTrailing | A spinner; the input stays editable. LoadingTrailing moves it to the end unless Leading is set |
| Clearable / ClearLabel | A clear button and its name |
| MaxLength | The most UTF-16 code units the user can insert; 0 or less means no limit |
| Highlight / Color / Variant / Size | Appearance. Highlight keeps the accent border when unfocused; an error takes precedence |
| OnChange / OnSubmit / OnClear | User changes, submitting, and clearing |

##### Editing and clearing

MyGo's native editor handles editing, selection, clipboard, undo, and IME. It applies MaxLength as text is inserted: a partly accepted paste never splits a character, and a rejected insertion changes nothing and fires no OnChange. Values your app writes are not truncated and fire no notifications.

The clear button appears only when there is text and the input is not read-only. Each clear empties the field as one undoable edit, calls OnChange and OnClear once, and leaves the focus in the field. As in MyGo's SearchField, the clear button is no stop of Tab: keyboard users select the text and delete it, and assistive technology can still press the button by its name.

**Known IME issue:** if you select text, start an IME composition, and cancel it, the selection is lost; undo restores it.

##### The field element and its parts

Input returns the `*ui.TextInputElement` and Textarea the `*ui.TextAreaElement` that edits the text: the field itself. Style it (`.Style(s.Width(s.Fill))`), focus it (`.Focus()`), keep it with `.Ref`, or use MyGo's editing calls on it, such as `SetTextSelection`, `ReplaceText` or `OnTextKey`. Its icons, avatar, loading icon and clear button sit inside it, over its padding, as in Nuxt UI's input and MyGo's SearchField.

The parts are Root and Editor, which both style the field (Root its frame, Editor its text, after Root), and Leading and Trailing, the icon, avatar or loading icon at either end. Set them in `Decoration.Slots`, or theme-wide in `ComponentTheme.Slots` for `ComponentInput` and `ComponentTextarea`.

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

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Input, Textarea | `Input(theme, value, props)` and `Textarea(theme, value, props)`: `value` a `*ui.Signal[string]`, `props` the options or a function returning them. They return the `*ui.TextInputElement` or `*ui.TextAreaElement` that edits the text, the field itself, so `.Focus()`, `.Ref` and `.Style` reach it; there is no outer container. `UI` and `Style` give way to `Slots` (Root, Editor, Leading, Trailing). The clear button is no stop of Tab, and a clear is one undoable edit. Textarea's Cmd+Enter (Ctrl+Enter) calls `OnSubmit` |

### Overlays, menus, and navigation

#### DropdownMenu and ContextMenu › Filtering and controlled state (excerpt)

`Filter: true` shows a search Input that receives focus when the menu opens. SearchTerm can bind a persistent string; otherwise `MenuState.Query` is used. FilterFields defaults to label and also accepts `description`, `id`, and `shortcut`. Matching is a case-insensitive substring match in the original order; IgnoreFilter shows the items as passed so your app can filter. Submenus filter only with their own `Content.Filter`.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

The pinned MyGo version has a known issue: **if you select text, start an IME composition, and cancel it, the selected text is lost.** Undo restores it. Headless tests reproduce it with Input, Textarea, and PinInput's text mode, and fail once MyGo fixes it, so that this section gets updated.

Affected: Input, Textarea, InputMenu, InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| Input / Textarea | The clear button is no stop of Tab and leaves the focus in the field, as MyGo's SearchField's; keyboard users select the text and delete it, and assistive technology presses the button by its name |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value                    *ui.Signal[string]
	Changes, Submits, Clears *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Input(theme, app.Value, nui.InputOptions{Label: "Project name", Placeholder: "Type something…", Clearable: true, OnChange: func(string) { app.Changes.Set(app.Changes.Peek() + 1) }, OnSubmit: func(string) { app.Submits.Set(app.Submits.Peek() + 1) }, OnClear: func() { app.Clears.Set(app.Clears.Peek() + 1) }})
	ui.Textf("Value: %s", app.Value)
	ui.Textf("Changes: %d · Submits: %d · Clears: %d", app.Changes, app.Submits, app.Clears)
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("")
	app.Changes = ui.NewSignal(0)
	app.Submits = ui.NewSignal(0)
	app.Clears = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Input · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
