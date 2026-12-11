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

## Things to know

- PinState, Variant, Placeholder, ReadOnly and separate Item/Label/SeparatorSlot styles are removed. Only Root is styled; native rendering owns cells, dash separators, selection and caret.
- Disabled prevents edits. Use ordinary Input with ReadOnly for selectable, copyable read-only text. Element.ReadOnly on the native code widget is accessibility metadata, not an editing lock.
- A full-length paste replaces the entire code; cells stay left to right. Applications should publish values fitting Length and Numeric; app writes are not truncated.
- Masking prevents copying and hides the value from assistive technology. Undo/redo restores values without OnChange or OnComplete. Composition and system autofill follow native platform support; SMS autofill is not promised on every desktop or browser.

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

`PinInput(theme, code, props)` binds a `*ui.Signal[string]` to the native OneTimeCodeInput and returns its mounted element. PinState, Variant, Placeholder, ReadOnly and separate Item/Label/SeparatorSlot styles are removed. Root is the supported style part. Native cells, dash separators, selection, composition and caret replace the old renderer.

Length is 1–32, defaulting to five. Numeric accepts ASCII digits after native full-width Latin/digit folding; otherwise printable Unicode is accepted. SeparatorEvery and Separator split the native cells into groups. Cells stay left to right, including in an RTL window. Native editing overwrites occupied cells, and pasting a complete code replaces the whole value. Mask hides characters from copying and assistive technology.

Size, color, mask, grouping and Root styles update the mounted editor. Application assignments are silent and remain application-owned: publish values fitting Length and Numeric. OnChange runs once per effective native edit; OnComplete also runs when that edit leaves Length characters. Native undo/redo restores values without these callbacks. Native input methods and system autofill are used where the platform supports them; no SMS capability is promised across all targets.

Use Disabled to prevent editing. For selectable, copyable read-only text, use ordinary Input with ReadOnly. The native code widget's inherited Element.ReadOnly method declares accessibility metadata only; it does not block edits. `TestPinNativeReadOnlyMetadataDoesNotBlockEdits` names the documentation to revisit when this changes.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| PinInput | Root |

#### Examples (excerpt)

InputTags, PinInput, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| PinInput | String signal and native code editor; remove PinState, ReadOnly, Variant, Placeholder and independent cell styles; Root styling remains |

#### Components › Tags, PIN, rating and mixed checkboxes (excerpt)

InputTags, PinInput, InputRating and CheckboxTri take a theme, value signal and value/getter options, without Context, TagsState or PinState. InputTags uses an immutable string-slice signal; InputRating uses int; CheckboxTri uses CheckState (a native alias). Use Slots instead of UI/Style. App writes and presentation changes are silent. InputTags owns its draft and returns InputTagsElement with a native Input for text operations.

PinInput is the native OneTimeCodeInput. Remove Variant, Placeholder and ReadOnly; remove Item/Label/SeparatorSlot overrides and use Root styling. Native cell geometry, dash separators, full-width digit folding, selection and caret feedback are intentional differences. Use Disabled to stop editing, or ordinary Input with ReadOnly for selectable/copyable read-only text. Native code inputs currently expose only a metadata ReadOnly method, which does not prevent edits. Native undo/redo restores values without OnChange/OnComplete. The component does not truncate app assignments when Length or Numeric changes.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

The pinned MyGo version has a known issue: **if you select text, start an IME composition, and cancel it, the selected text is lost.** Undo restores it. Headless tests reproduce it with Input, Textarea, and PinInput's native editor, and fail once MyGo fixes it, so that this section gets updated.

Affected: Input, Textarea, InputMenu, InputTags, PinInput, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

InputNumber and PinInput retain native text composition. InputDate/InputDateRange select from a calendar and have no text editor. InputTime uses native numeric keys/touch input and ignores text composition.

#### Native PIN input (excerpt)

PinInput uses the native code editor and renderer, with Root as its style part. Variant, Placeholder, ReadOnly and separate cell/label/separator styles are removed. Group separators are native dashes; full-length pastes replace the whole code and full-width Latin/digit input is folded to ASCII. Native selection, caret, composition and platform autofill remain authoritative. Application assignments are silent; undo/redo does not notify OnChange or OnComplete.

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
