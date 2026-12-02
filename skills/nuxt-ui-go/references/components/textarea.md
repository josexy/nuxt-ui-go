<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Textarea

Multiline text input that can grow automatically with content.

- Category: Inputs and selection
- Functions: `Textarea`
- Types: `TextareaOptions`
- Theme key: `nui.ComponentTextarea` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Textarea` binds a `*string` and inherits shared settings from `InputOptions`. `Rows` sets the starting height, `AutoResize` grows with new lines, and `MaxRows` caps growth.

## Things to know

- `Rows <= 0` defaults to 3. `MaxRows` applies only with `AutoResize` (`<= 0` means unlimited; values below `Rows` use `Rows`).
- `Enter` and `Shift+Enter` insert newlines without calling `OnSubmit`. `Password` has no effect on multiline input, and there is no resize handle.
- `MaxLength` limits user input in UTF-16 code units. A rejected insertion keeps the caret and undo history and fires no `OnChange`; assigning the string from code does not truncate it.

## API

```go
func Textarea(c *ui.Context, t Theme, value *string, o TextareaOptions) ui.Element
```

### TextareaOptions

```go
type TextareaOptions struct {
	InputOptions
	Rows, MaxRows int
	AutoResize    bool
}
```

Types documented in other references: `InputOptions` → [input.md](input.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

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

##### Textarea rows

Rows defaults to 3. With AutoResize, the textarea grows with its content up to MaxRows (0 or less means no limit) and then scrolls. Enter inserts a newline and does not fire OnSubmit. Textarea has no password mode, resize handle, character counter, or rich text.

##### Styles and the editor Handle

Input and Textarea have the parts Root, Editor, Leading, and Trailing, and `Style(root, editor, leading, trailing)` runs last. The returned element is the outer container, not the editor: to bind focus or run editing commands, bind a persistent Handle to the editor in Style.

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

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
	Value           string
	Changes, Clears int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var parts nui.Styles

	nui.Textarea(c.Key("textarea"), t, &s.Value, nui.TextareaOptions{InputOptions: nui.InputOptions{Label: "Project name", Placeholder: "Type something…", Clearable: true, UI: parts, OnChange: func(string) { s.Changes++ }, OnClear: func() { s.Clears++ }}, Rows: 3, MaxRows: 4, AutoResize: true}).FillWidth()
	ui.Textf(c, "Changes: %d · Clears: %d", s.Changes, s.Clears)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "Textarea · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
