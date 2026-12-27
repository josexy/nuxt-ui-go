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

For a device entering batches of codes on desktop, call `area.InputMethod(false)` on the returned editor to take keystrokes directly. Composition is enabled by default. Turning it off discards unfinished composition. Browsers, Android and iOS ignore this setting.

## Things to know

- `Rows` defaults to 3 for nonpositive values. With `AutoResize`, a positive `MaxRows` is at least `Rows`. Other values allow unlimited growth.
- `Enter` and `Shift+Enter` insert newlines. `Cmd+Enter` on macOS or `Ctrl+Enter` elsewhere calls `OnSubmit`. Multiline input ignores `Password` and has no resize handle.
- `MaxLength` counts UTF-16 code units for user edits. Rejected input preserves the caret and undo history and skips `OnChange`. App writes are unrestricted.
- `Tab` skips the clear button. Clearing keeps focus in the editor and can be undone.
- When a mouse click or touch tap on `nui.Button` moves focus out of the field, `OnClick` reads the committed IME text. A tap commits on release.
- Undo and redo call `OnChange` once per text change. Replaying a clear leaves the `OnClear` count unchanged. Watch the bound signal for all changes, including app writes.
- Dragging the scrollbar leaves focus on the current control.
- If no control, shortcut or overlay handles `Escape`, focus stays in the field. The next `Tab` continues from there.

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

Input and Textarea return the focusable field. Use `.Ref` to capture an element for the lifetime of its component. See [dialog focus return](modal.md).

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

If `ui.DynamicOn` rebuilds a focused field in the same position, MyGo carries over the caret, selection and undo history when the editor type, text signal and text are unchanged. This requires that no IME composition is in progress. Bind changing options directly to keep the editor mounted.

##### Common options

| Option | Purpose |
| --- | --- |
| Label / Placeholder | The accessible name and the placeholder text (Dimmed by default) |
| Invalid / ErrorMessage | Mark the control invalid; ErrorMessage is read as the reason. To show error text below it, use FormField.Error |
| Disabled / ReadOnly | ReadOnly allows selecting and copying but not editing, and turns IME off |
| Password | Hides the text in single-line Input. Assistive technology gets no plain-text value. Windows disables IME composition in secure fields. |
| Leading / Trailing / Avatar | Icons on either side, and a leading avatar when there is no leading icon or spinner |
| Loading / LoadingIcon / LoadingTrailing | A spinner; the input stays editable. LoadingTrailing moves it to the end unless Leading is set |
| Clearable / ClearLabel | A clear button and its name |
| MaxLength | The most UTF-16 code units the user can insert; 0 or less means no limit |
| Highlight / Color / Variant / Size | Appearance. Highlight keeps the accent border when unfocused; an error takes precedence |
| OnChange / OnSubmit / OnClear | User changes, submitting, and clearing |

##### Editing and clearing

MyGo's native editor handles editing, selection, clipboard, undo, and IME. It applies MaxLength as text is inserted: a partly accepted paste never splits a character, and a rejected insertion changes nothing and fires no OnChange. Values your app writes are not truncated and fire no notifications.

The clear button appears only when there is text and the input is not read-only. Each clear empties the field as one undoable edit, calls OnChange and OnClear once, and leaves the focus in the field. Undo and redo report the restored text through `OnChange` without repeating `OnClear`. As in MyGo's SearchField, the clear button is no stop of Tab: keyboard users select the text and delete it, and assistive technology can still press the button by its name.

When a mouse click moves focus from Input or Textarea to a `nui.Button`, the field commits IME text before `OnClick`. A touch tap commits the text on release, also before `OnClick`. A button with `KeepFocus()` leaves the editor focused after the tap. If you replace the button's native `ObserveInput` or `OnPress` handler, use `c.Post` to read the value after the touch event.

For a desktop scanner that sends keystrokes, call `InputMethod(false)` on the returned editor to take keys directly. Both editors accept a bool, signal or getter. Composition is enabled by default. Turning it off discards any unfinished composition and leaves the editor focused. Browsers, Android and iOS ignore this setting.

```go
nui.Input(theme, app.Barcode, nui.InputOptions{Label: "Barcode"}).InputMethod(false)
nui.Textarea(theme, app.Batch, nui.TextareaOptions{
    InputOptions: nui.InputOptions{Label: "Batch codes"},
}).InputMethod(app.AllowComposition)
```

**Known IME issue:** if you select text, start an IME composition, and cancel it, the selection is lost; undo restores it.

##### Textarea rows

Rows defaults to 3. With AutoResize, the textarea grows with its content up to MaxRows (0 or less means no limit) and then scrolls. Enter and Shift+Enter insert a newline; Cmd+Enter (Ctrl+Enter on Windows and Linux) calls OnSubmit, as MyGo's TextArea does. Textarea has no password mode, resize handle, character counter, or rich text.

##### The field element and its parts

Input returns the `*ui.TextInputElement` and Textarea the `*ui.TextAreaElement` that edits the text: the field itself. Style it (`.Style(s.Width(s.Fill))`), focus it (`.Focus()`), keep it with `.Ref`, or use MyGo's editing calls on it, such as `SetTextSelection`, `ReplaceText` or `OnTextKey`. Its icons, avatar, loading icon and clear button sit inside it, over its padding, as in Nuxt UI's input and MyGo's SearchField.

The parts are Root and Editor, which both style the field (Root its frame, Editor its text, after Root), and Leading and Trailing, the icon, avatar or loading icon at either end. Set them in `Decoration.Slots`, or theme-wide in `ComponentTheme.Slots` for `ComponentInput` and `ComponentTextarea`.

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Build runs once for each mounted ID. Pass a new slice, signal or getter to reorder items without losing focus or drafts; bindings inside Build update its content. Change an ID to replace its builder. Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

### Forms, dates, and data components

#### Form › Validating, hiding, and resetting (excerpt)

If a shortcut calls `Submit` during IME composition in Input, Textarea, InputNumber, InputMenu or InputTags, the form blurs that editor and commits its text before validation. A direct call to `BeginAsync` also finishes composition before taking the snapshot. Other forms keep their focus and draft.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

**Canceling composition over selected text loses the selection’s contents.** Undo restores the text. This affects Input, Textarea, InputMenu, InputTags, PinInput, Listbox and SelectMenu filters, ColorPicker’s HEX field and CommandPalette. Test this flow with the IMEs you support.

#### Undo and redo notifications (excerpt)

Undo and redo restore the text and selection. Input and Textarea call `OnChange` once when the text changes, even when undoing a clear. Replaying history never repeats `OnClear`. When there is nothing to undo or redo, no callback runs. Application writes stay silent.

#### Accessibility and motion (excerpt)

| Area | Current limitation |
| --- | --- |
| Input / Textarea | Tab skips the clear button. Clicking it keeps focus in the editor. Keyboard users can select and delete the text. Assistive technology can activate the button by name. |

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
