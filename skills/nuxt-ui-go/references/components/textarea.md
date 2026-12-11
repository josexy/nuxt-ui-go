<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Textarea

Multiline text input that can grow automatically with content.

- Category: Inputs and selection
- Functions: `Textarea`
- Types: `TextareaOptions`
- Theme key: `nui.ComponentTextarea` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Textarea` binds a `*ui.Signal[string]` and inherits shared settings from `InputOptions`. `Rows` sets the starting height, `AutoResize` grows with new lines, and `MaxRows` caps growth.

## Things to know

- `Rows <= 0` defaults to 3. `MaxRows` applies only with `AutoResize` (`<= 0` means unlimited; values below `Rows` use `Rows`).
- `Enter` and `Shift+Enter` insert newlines; `Cmd+Enter` (`Ctrl+Enter` elsewhere) calls `OnSubmit`. `Password` has no effect on multiline input, and there is no resize handle.
- `MaxLength` limits user input in UTF-16 code units. A rejected insertion keeps the caret and undo history and fires no `OnChange`; the app's writes to the signal are not truncated.
- The clear button is no stop of Tab: clicking it leaves the focus in the field, as MyGo's SearchField does, and undo brings the cleared text back.
- Native undo and redo restore the text and history without `OnChange`, including undoing a clear. Observe the bound signal if the app needs every value change, including application assignments.

## API

```go
// Textarea edits value in a Nuxt UI text area of Rows lines, which grows
// with AutoResize, as Input edits a line. Enter starts a new line.
func Textarea[P TextareaProps](t Theme, value *ui.Signal[string], props P) *ui.TextAreaElement
```

### TextareaOptions

```go
// TextareaOptions are a Textarea's options: an Input's, and its rows.
type TextareaOptions struct {
	InputOptions
	// Rows is how many lines high the text area is, 3 when 0 or less.
	// With AutoResize it grows with its text up to MaxRows (no limit when
	// 0 or less), past which it scrolls.
	Rows, MaxRows int
	AutoResize    bool
}
```

### Related types

```go
// TextareaProps is what Textarea takes for its options: options set once,
// or a function giving them.
type TextareaProps interface {
	TextareaOptions | func() TextareaOptions
}
```

Types documented in other references: `InputOptions` → [input.md](input.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Input, Textarea, Select, and InputMenu support these variants:

#### State, themes, and events › Focus and callbacks (excerpt)

Ordinary element Focus and component ReturnFocus options reveal their target. Input and Textarea return the field itself, which takes focus; `.Ref` can capture its element within the same component lifetime.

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

The clear button appears only when there is text and the input is not read-only. Each clear empties the field as one undoable edit, calls OnChange and OnClear once, and leaves the focus in the field. Undo and redo restore text without OnChange and do not repeat OnClear. As in MyGo's SearchField, the clear button is no stop of Tab: keyboard users select the text and delete it, and assistive technology can still press the button by its name.

**Known IME issue:** if you select text, start an IME composition, and cancel it, the selection is lost; undo restores it.

##### Textarea rows

Rows defaults to 3. With AutoResize, the textarea grows with its content up to MaxRows (0 or less means no limit) and then scrolls. Enter and Shift+Enter insert a newline; Cmd+Enter (Ctrl+Enter on Windows and Linux) calls OnSubmit, as MyGo's TextArea does. Textarea has no password mode, resize handle, character counter, or rich text.

##### The field element and its parts

Input returns the `*ui.TextInputElement` and Textarea the `*ui.TextAreaElement` that edits the text: the field itself. Style it (`.Style(s.Width(s.Fill))`), focus it (`.Focus()`), keep it with `.Ref`, or use MyGo's editing calls on it, such as `SetTextSelection`, `ReplaceText` or `OnTextKey`. Its icons, avatar, loading icon and clear button sit inside it, over its padding, as in Nuxt UI's input and MyGo's SearchField.

The parts are Root and Editor, which both style the field (Root its frame, Editor its text, after Root), and Leading and Trailing, the icon, avatar or loading icon at either end. Set them in `Decoration.Slots`, or theme-wide in `ComponentTheme.Slots` for `ComponentInput` and `ComponentTextarea`.

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Build runs once for each mounted ID. Pass a new slice, signal or getter to reorder items without losing focus or drafts; bindings inside Build update its content. Change an ID to replace its builder. Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Input, Textarea | `Input(theme, value, props)` and `Textarea(theme, value, props)`: `value` a `*ui.Signal[string]`, `props` the options or a function returning them. They return the `*ui.TextInputElement` or `*ui.TextAreaElement` that edits the text, the field itself, so `.Focus()`, `.Ref` and `.Style` reach it; there is no outer container. `UI` and `Style` give way to `Slots` (Root, Editor, Leading, Trailing). The clear button is no stop of Tab, and a clear is one undoable edit. Textarea's Cmd+Enter (Ctrl+Enter) calls `OnSubmit`. Native undo/redo restores values and history without `OnChange` |

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

The pinned MyGo version has a known issue: **if you select text, start an IME composition, and cancel it, the selected text is lost.** Undo restores it. Headless tests reproduce it with Input, Textarea, and PinInput's native editor, and fail once MyGo fixes it, so that this section gets updated.

Affected: Input, Textarea, InputMenu, InputTags, PinInput, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

#### Undo and redo notifications (excerpt)

Native text undo and redo restore Input/Textarea values, caret and history, but currently **do not call OnChange**. This also applies when undoing a clear. Typing, accepted paste, cutting and clearing still report their effective edits, and application assignments remain silent. Controls using the same native text change path inherit this limitation. ColorPicker RGBA channels synchronize quietly; its native HEX field observes its draft separately, so HEX history can emit the picker’s color-change notification. InputNumber restores its draft and valid numeric value without OnChange or OnValueChange; selection/submission callbacks of other controls have their own contracts.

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
	Value           *ui.Signal[string]
	Changes, Clears *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Textarea(theme, app.Value, nui.TextareaOptions{InputOptions: nui.InputOptions{Label: "Project name", Placeholder: "Type something…", Clearable: true, OnChange: func(string) { app.Changes.Set(app.Changes.Peek() + 1) }, OnClear: func() { app.Clears.Set(app.Clears.Peek() + 1) }}, Rows: 3, MaxRows: 4, AutoResize: true})
	ui.Textf("Changes: %d · Clears: %d", app.Changes, app.Clears)
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("")
	app.Changes = ui.NewSignal(0)
	app.Clears = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Textarea · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
