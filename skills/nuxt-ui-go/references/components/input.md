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
- Native undo and redo restore the text and history without `OnChange`, including undoing a clear. Observe the bound signal if the app needs every value change, including application assignments.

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
	// run nothing. Native undo and redo currently restore the value
	// without OnChange (the documented native limitation).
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

`OnClick`, `OnChange` and `OnSubmit` run from user actions. Input writes the bound signal and calls OnChange once for each effective user edit, except native undo and redo, which restore the value without OnChange. Application assignments are silent. Put business logic in handlers, while property functions, memos and styles only read state and describe the UI.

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

##### The field element and its parts

Input returns the `*ui.TextInputElement` and Textarea the `*ui.TextAreaElement` that edits the text: the field itself. Style it (`.Style(s.Width(s.Fill))`), focus it (`.Focus()`), keep it with `.Ref`, or use MyGo's editing calls on it, such as `SetTextSelection`, `ReplaceText` or `OnTextKey`. Its icons, avatar, loading icon and clear button sit inside it, over its padding, as in Nuxt UI's input and MyGo's SearchField.

The parts are Root and Editor, which both style the field (Root its frame, Editor its text, after Root), and Leading and Trailing, the icon, avatar or loading icon at either end. Set them in `Decoration.Slots`, or theme-wide in `ComponentTheme.Slots` for `ComponentInput` and `ComponentTextarea`.

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Build runs once for each mounted ID. Pass a new slice, signal or getter to reorder items without losing focus or drafts; bindings inside Build update its content. Change an ID to replace its builder. Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

#### Select and InputMenu › InputMenu: drafts versus selected values (excerpt)

`InputMenu(theme, selected, items, props)` binds a string ID; empty means no selection and option IDs must be nonempty. `InputMenuMultiple` instead binds an ordered string slice signal. SearchTerm and Open optionally borrow app signals at mount; nil uses local state. The returned `InputMenuElement` exposes the native editor as Input; style its embedded Element to constrain the compound field's width. Mounted elements must not be stored in long-lived app models.

### Forms, dates, and data components

#### Lifecycle and themes (excerpt)

InputNumber shares Input's editing options. InputDate and InputTime retain field sizes, variants, colors, disabled state and errors, with native date/time interaction. Styles are listed in the style part index.

#### Numbers, tags, PINs, and ratings › InputTags (excerpt)

`InputTags(theme, values, props)` binds a `*ui.Signal[[]string]`. Publish immutable slices with `ui.NewSignalFunc(initial, slices.Equal)`; the component never mutates a published slice. TagsState is removed. The returned InputTagsElement sizes the complete field, and its Input exposes native focus and text selection. Draft and active-tag state belong to the mounted instance and are dropped on unmount.

#### Numbers, tags, PINs, and ratings › PinInput (excerpt)

Use Disabled to prevent editing. For selectable, copyable read-only text, use ordinary Input with ReadOnly. The native code widget's inherited Element.ReadOnly method declares accessibility metadata only; it does not block edits. `TestPinNativeReadOnlyMetadataDoesNotBlockEdits` names the documentation to revisit when this changes.

#### Calendar, InputDate, and InputTime › Date and time scope (excerpt)

Native Calendar and TimeInput treat Element.ReadOnly as accessibility metadata, not an editing lock. Use Disabled to prevent editing. For selectable, copyable read-only text, format the value and use ordinary Input with ReadOnly.

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Input, Textarea | `Input(theme, value, props)` and `Textarea(theme, value, props)`: `value` a `*ui.Signal[string]`, `props` the options or a function returning them. They return the `*ui.TextInputElement` or `*ui.TextAreaElement` that edits the text, the field itself, so `.Focus()`, `.Ref` and `.Style` reach it; there is no outer container. `UI` and `Style` give way to `Slots` (Root, Editor, Leading, Trailing). The clear button is no stop of Tab, and a clear is one undoable edit. Textarea's Cmd+Enter (Ctrl+Enter) calls `OnSubmit`. Native undo/redo restores values and history without `OnChange` |

#### Components › Select, InputMenu and SelectMenu (excerpt)

Use InputMenu / InputMenuMultiple with a selected string / ordered slice signal. SearchState and the Multiple option are removed. SearchTerm and Open are optional signals borrowed at mount. The return value is InputMenuElement: its embedded Element is the compound layout, and Input is the native editor. SearchSelect now takes `(theme, selectedSignal, items, label)`. Autocomplete permits free text but does not change the selected-state type.

#### Components › Tags, PIN, rating and mixed checkboxes (excerpt)

InputTags, PinInput, InputRating and CheckboxTri take a theme, value signal and value/getter options, without Context, TagsState or PinState. InputTags uses an immutable string-slice signal; InputRating uses int; CheckboxTri uses CheckState (a native alias). Use Slots instead of UI/Style. App writes and presentation changes are silent. InputTags owns its draft and returns InputTagsElement with a native Input for text operations.

PinInput is the native OneTimeCodeInput. Remove Variant, Placeholder and ReadOnly; remove Item/Label/SeparatorSlot overrides and use Root styling. Native cell geometry, dash separators, full-width digit folding, selection and caret feedback are intentional differences. Use Disabled to stop editing, or ordinary Input with ReadOnly for selectable/copyable read-only text. Native code inputs currently expose only a metadata ReadOnly method, which does not prevent edits. Native undo/redo restores values without OnChange/OnComplete. The component does not truncate app assignments when Length or Numeric changes.

#### Native Calendar, InputDate and InputTime (excerpt)

Native Calendar/TimeInput ReadOnly metadata does not prevent editing; use Disabled, or format the value in a regular read-only Input for selectable text. The native time editor has numeric key/touch input, without text composition, clipboard editing, clearing or undo. Regional layout changes follow native segment lifetime.

#### Drawer, Carousel and Marquee › Chart (excerpt)

Use Slots in place of UI/Style callbacks, `[]s.Color` for Colors, and `func(Theme)` for Center. Center runs once per mounted region and reads changing data through bindings. Native Plot retains the area and updates axis labels. Input subscriptions request Repaint; Draw reads snapshots and uses the native painter's animation frame API, with no signal writes or per-frame rebuilding. The native tooltip owns timing/placement under the previously approved Tooltip scope.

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

#### Native PIN input (excerpt)

The native code widget's Element.ReadOnly method only adds accessibility metadata: typing still edits its value. Use Disabled to prevent editing, or ordinary Input with ReadOnly when selection and copying must remain available. `TestPinNativeReadOnlyMetadataDoesNotBlockEdits` reproduces this limitation and names the documentation to update when a genuine native read-only mode exists.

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
