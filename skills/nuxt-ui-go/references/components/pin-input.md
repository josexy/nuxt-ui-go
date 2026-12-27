<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# PinInput

Enter a verification code or fixed-length short code cell by cell.

- Category: Forms and data
- Functions: `PinInput`
- Types: `PinInputOptions`
- Theme key: `nui.ComponentPinInput` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

PinInput binds a string signal and uses MyGo’s native code editor and renderer. Length is 1–32, defaulting to five. Numeric accepts digits; native input folds full-width Latin characters and digits to ASCII.

The editor requests one-time code suggestions by default. For a personal PIN, call `code.Autofill(ui.AutofillNone)` on the returned editor at creation. Masking leaves this request unchanged. Actual suggestions depend on the system.

## Things to know

- Style Root for the whole editor. MyGo draws its cells and separators. OnComplete runs when the code fills or a full code is pasted. Replacing a single occupied cell in a full code does not repeat it.
- Disabled prevents edits. Use ordinary Input with ReadOnly for selectable, copyable read-only text. Element.ReadOnly on the native code widget is accessibility metadata, not an editing lock.
- A full-length paste replaces the entire code; cells stay left to right. Applications should publish values fitting Length and Numeric; app writes are not truncated.
- Masking prevents copying and hides the value from assistive technology. Undo and redo call OnChange for changed codes without repeating OnComplete. Composition and system autofill follow native platform support; SMS autofill is not promised on every desktop or browser.

## API

```go
// PinInput uses the native code editor and cell renderer. Root is its style
// part; native cell selection, composition, separators and caret remain native.
// Variant, Placeholder, ReadOnly and separate cell styles are not supported.
func PinInput[P PinInputProps](t Theme, value *ui.Signal[string], props P) *ui.OneTimeCodeElement
```

### PinInputOptions

```go
type PinInputOptions struct {
	Label                              string
	Length                             int
	Disabled, Mask, Numeric, Highlight bool
	Color                              Color
	Size                               Size
	Separator                          []int
	SeparatorEvery                     int
	OnChange, OnComplete               func(string)
	Decoration
}
```

### Related types

```go
type PinInputProps interface {
	PinInputOptions | func() PinInputOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › PinInput

`PinInput(theme, code, props)` binds a `*ui.Signal[string]` to the native OneTimeCodeInput. Style `Root` to size the editor. MyGo draws the cells, separators, selection and caret.

Length is 1–32, defaulting to five. Numeric accepts ASCII digits after native full-width Latin/digit folding; otherwise printable Unicode is accepted. SeparatorEvery and Separator split the native cells into groups. Cells stay left to right, including in an RTL window. Native editing overwrites occupied cells, and pasting a complete code replaces the whole value. Mask hides characters from copying and assistive technology.

OnChange runs once per effective native edit. OnComplete runs when the last cell fills or a full code replaces another code. Replacing one cell in a full code does not complete it again. Undo and redo call OnChange for changed text without repeating OnComplete. App assignments stay silent. Publish values that fit Length and Numeric. Static numeric options request a number keyboard. A getter allows live changes to Numeric and uses the default keyboard. System autofill depends on the platform.

The returned editor requests one-time code suggestions by default (`ui.AutofillOneTimeCode`). For a PIN chosen by the user, call `Autofill(ui.AutofillNone)` when creating the field. `Mask` controls how the code is displayed and leaves this request unchanged.

```go
nui.PinInput(theme, app.PIN, nui.PinInputOptions{
    Label: "PIN", Length: 4, Numeric: true, Mask: true,
}).Autofill(ui.AutofillNone)
```

Use Disabled to prevent editing. For selectable, copyable read-only text, use ordinary Input with ReadOnly. The native code widget's inherited Element.ReadOnly method declares accessibility metadata only; it does not block edits.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| PinInput | Root |

#### Examples (excerpt)

InputTags, PinInput, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

**Canceling composition over selected text loses the selection’s contents.** Undo restores the text. This affects Input, Textarea, InputMenu, InputTags, PinInput, Listbox and SelectMenu filters, ColorPicker’s HEX field and CommandPalette. Test this flow with the IMEs you support.

#### Undo and redo notifications (excerpt)

- InputNumber reports a changed draft through `OnChange`. It also calls `OnValueChange` when the restored draft changes the committed value.
- PinInput reports edits through `OnChange` without repeating `OnComplete`.
- InputMenu and InputTags report draft edits independently of the selection or tags. Filter fields report restored queries through `OnSearchTermChange`.
- ColorPicker reports a changed color from HEX or RGBA history through its usual throttled `OnChange`.

### Internationalization

#### What gets translated › Defaults that are easy to confuse (excerpt)

| Situation | Message and key |
| --- | --- |
| PinInput's default accessible name | `pinCharacters` (`5 characters`) or, in numeric mode, `pinDigits` (`5 digits`), counting `Length`. An explicit Label or FormField label wins |

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Value             *ui.Signal[string]
	Changes, Complete *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.PinInput(theme, app.Value, func() nui.PinInputOptions {
		var parts nui.Slots
		return nui.PinInputOptions{Label: "Verification code", Length: 6, Numeric: true, OnChange: func(string) { app.Changes.Set(app.Changes.Peek() + 1) }, OnComplete: func(string) { app.Complete.Set(app.Complete.Peek() + 1) }, Decoration: nui.Decoration{Slots: parts}}
	})
	ui.Text(func() string {
		return fmt.Sprintf("Characters: %d · Changes: %d · Complete: %d", len([]rune(app.Value.Get())), app.Changes.Get(), app.Complete.Get())
	})
	nui.Button(theme, "Set code externally", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Value.Set("123456") })
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("")
	app.Changes, app.Complete = ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "PinInput · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
