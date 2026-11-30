<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# PinInput

Enter a verification code or fixed-length short code cell by cell.

- Category: Forms and data
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `PinInput`
- Types: `PinInputOptions`
- Theme key: `nui.ComponentPinInput` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`PinInput` binds a `*string` over one real text editor (a single `Tab` stop), defaulting to 5 cells. `Numeric` restricts input to ASCII digits, and `OnComplete` fires once user input reaches `Length`.

## Things to know

- `Length` supports 1–32 runes (default 5); `Separator` and `SeparatorEvery` merge without duplicates.
- Changing `Length` or `Numeric` externally normalizes the value silently without firing input callbacks.
- SMS reading and browser OTP autofill are not available; manage focus with `PinState.Handle`.

## API

```go
// PinInput uses one real editor, preserving paste, selection and Backspace across all slots.
func PinInput(c *ui.Context, t Theme, value *string, s *PinState, o PinInputOptions) ui.Element
```

### PinInputOptions

```go
type PinInputOptions struct {
	Label                string
	Length               int
	Disabled, Mask       bool
	Numeric, ReadOnly    bool // Text is the default; Numeric keeps only ASCII digits.
	Highlight            bool
	Placeholder          string
	Color                Color
	Variant              Variant
	Size                 Size
	Separator            []int // Insert a separator after these 1-based slots.
	SeparatorEvery       int   // Insert after every N slots; Separator also applies.
	OnChange, OnComplete func(string)
	Decoration
}
```

### Related types

```go
type PinState struct {
	Handle ui.Handle
	// contains filtered or unexported fields
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › PinInput

PinInput binds a `*string` with a separate PinState. It has 5 text cells by default; for a six-digit code, use `PinInputOptions{Numeric: true, Length: 6}`. Length is 1–32 runes, and Numeric accepts ASCII digits only and turns IME off.

One real editor sits behind the cells, so Tab enters it once and editing, paste, selection, and undo work as in an Input. Clicking a character selects it, typing replaces it and moves on, and a paste overwrites the following cells. `SeparatorEvery: 2` or `Separator: []int{3}` group the cells. OnComplete fires when the full length is reached and the value changed. The component does not read SMS or submit automatically.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| PinInput | Root, Item, Label, SeparatorSlot |

#### Examples (excerpt)

InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

The pinned MyGo version has a known issue: **if you select text, start an IME composition, and cancel it, the selected text is lost.** Undo restores it. Headless tests reproduce it with Input, Textarea, and PinInput's text mode, and fail once MyGo fixes it, so that this section gets updated.

Affected: Input, Textarea, InputMenu, InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

Numeric PinInput, InputNumber, InputDate, and InputTime do not enable IME.

### Internationalization

#### What gets translated › Defaults that are easy to confuse (excerpt)

| Situation | Message and key |
| --- | --- |
| PinInput's default accessible name | `pinCharacters` (`5 characters`) or, in numeric mode, `pinDigits` (`5 digits`), counting `Length`. An explicit Label or FormField label wins |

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
	Value             string
	Pin               nui.PinState
	Changes, Complete int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var parts nui.Styles

	nui.PinInput(c.Key("pin"), t, &s.Value, &s.Pin, nui.PinInputOptions{Label: "Verification code", Length: 6, Numeric: true, OnChange: func(string) { s.Changes++ }, OnComplete: func(string) { s.Complete++ }, Decoration: nui.Decoration{UI: parts}})
	ui.Textf(c, "Characters: %d · Changes: %d · Complete: %d", len([]rune(s.Value)), s.Changes, s.Complete)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "PinInput · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
