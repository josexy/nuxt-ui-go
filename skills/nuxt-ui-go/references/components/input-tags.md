<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputTags

Turn typed or pasted text into removable tags.

- Category: Forms and data
- Functions: `InputTags`, `AddTags`
- Types: `InputTagsOptions`, `InputTagsElement`, `InputTagsProps`
- Theme key: `nui.ComponentInputTags` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Store tags in `ui.NewSignalFunc(values, slices.Equal)` and publish a fresh slice on each update. Press Enter or type a separator to add a tag. With an empty draft, press Backspace twice to remove the last tag.

## Things to know

- Conversion, duplicate checks and limits follow candidate order. OnTagsChange runs once per effective batch with an independent slice.
- Identity is the string value plus duplicate occurrence. DisplayValue changes presentation only; equal duplicate copies are indistinguishable.
- Option getters preserve the editor. Read-only permits selection and copying. Unmount drops the draft; composing keys do not submit or remove tags.
- Undo and redo report draft edits through OnChange. Restoring pasted separators leaves the tags unchanged.
- MaxLength limits draft UTF-16 units. Batch paste bypasses this limit. ClearLabel names the clear button.

## API

```go
// AddTags trims and deduplicates without changing the order of existing tags.
func AddTags(tags []string, text, separators string, limit int) []string
```

### InputTagsOptions

```go
type InputTagsOptions struct {
	InputOptions
	MaxTags                          int
	Separators                       string
	AddOnTab, AddOnBlur, Duplicate   bool
	AddOnPaste                       Optional[bool]
	MaxLength                        int // Native editing limit in UTF-16 units; 0 is unlimited.
	OnTagsChange                     func([]string)
	DeleteIcon                       *ui.SVG
	ConvertValue, DisplayValue       func(string) string
	OnAddTag, OnRemoveTag, OnInvalid func(string)
}
```

### InputTagsElement

```go
// InputTagsElement is a mounted tag field. Input owns native text editing;
// style Element to size the complete field. Neither belongs in an app model.
type InputTagsElement struct {
	ui.Element
	Input *ui.TextInputElement
}

func InputTags[P InputTagsProps](t Theme, value *ui.Signal[[]string], props P) *InputTagsElement

func (e *InputTagsElement) Focus(options ...ui.FocusOptions)
```

### InputTagsProps

```go
type InputTagsProps interface {
	InputTagsOptions | func() InputTagsOptions
}
```

Types documented in other references: `InputOptions` → [input.md](input.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Form › Validating, hiding, and resetting (excerpt)

If a shortcut calls `Submit` during IME composition in Input, Textarea, InputNumber, InputMenu or InputTags, the form blurs that editor and commits its text before validation. A direct call to `BeginAsync` also finishes composition before taking the snapshot. Other forms keep their focus and draft.

#### Numbers, tags, PINs, and ratings › InputTags

`InputTags(theme, values, props)` binds a `*ui.Signal[[]string]`. Publish immutable slices with `ui.NewSignalFunc(initial, slices.Equal)`; the component never mutates a published slice. The returned InputTagsElement sizes the complete field, and its Input exposes native focus and text selection. Draft and active-tag state belong to the mounted instance and are dropped on unmount.

Enter commits the draft. Undo and redo report restored draft text through `OnChange`. Restoring pasted separators leaves the tag list unchanged. Backspace at its start selects the last tag, then removes it on the next press. Left/Right follow writing direction; Home/End move the active tag. Deletion returns focus to the input. Reordering unique values retains tag identities, and removing a focused tag restores editor focus. Duplicate copies use value plus occurrence as their key and are otherwise indistinguishable; DisplayValue changes only the visible label.

Each candidate is trimmed, passed through ConvertValue, checked for case-sensitive duplicates and admitted up to MaxTags. OnTagsChange reports a separate slice once per effective batch; OnAddTag, OnRemoveTag and OnInvalid describe individual candidates. Application writes and display changes are silent. Composing Enter, Tab and Backspace do not submit or remove tags.

| Option | Behavior |
| --- | --- |
| AddOnPaste | Defaults off: paste inserts text. On: split the pasted text using Separators and admit tags without inserting rejected candidates into the draft |
| AddOnTab | Tab or Shift+Tab keeps focus after adding a tag. If no tag is accepted, the draft stays and focus moves on |
| AddOnBlur | Try to add the draft when focus leaves. A rejected Tab does not trigger a second attempt |
| Duplicate / MaxTags | Permit duplicate values; limit admitted tag count |
| MaxLength | `InputTagsOptions.MaxLength` supersedes the embedded field. It limits the draft in UTF-16 units. Zero is unlimited. Batch paste bypasses the draft |
| Separators | A set of delimiter characters, comma by default; no regular expressions |

ReadOnly preserves draft selection and copying while blocking tag and text edits. Disabled inherits native ancestor disabling. Slots style Root, Editor, Leading, Trailing, Body, Item, Label, Close and Indicator. Root owns the border and focus/error feedback; option getters preserve the native editor.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| InputTags | Root, Editor, Leading, Trailing, Body, Item, Label, Close, Indicator |

#### Examples (excerpt)

InputTags, PinInput, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| InputTags / InputRating / Slider | AddOnPaste=false / Hoverable=false / Step=1 |

### Inputs, selection, and fields

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Build runs once for each mounted ID. Pass a new slice, signal or getter to reorder items without losing focus or drafts; bindings inside Build update its content. Change an ID to replace its builder. Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

#### Select and InputMenu › InputMenu: drafts versus selected values (excerpt)

In InputMenuMultiple and InputTags, hovering over an enabled tag removal button changes its icon from `Dimmed` to `Text` and fills the button with `Accented` at 75% opacity. Read-only fields disable these buttons.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

**Canceling composition over selected text loses the selection’s contents.** Undo restores the text. This affects Input, Textarea, InputMenu, InputTags, PinInput, Listbox and SelectMenu filters, ColorPicker’s HEX field and CommandPalette. Test this flow with the IMEs you support.

#### Undo and redo notifications (excerpt)

- InputNumber reports a changed draft through `OnChange`. It also calls `OnValueChange` when the restored draft changes the committed value.
- PinInput reports edits through `OnChange` without repeating `OnComplete`.
- InputMenu and InputTags report draft edits independently of the selection or tags. Filter fields report restored queries through `OnSearchTermChange`.
- ColorPicker reports a changed color from HEX or RGBA history through its usual throttled `OnChange`.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Values                                        *ui.Signal[[]string]
	DraftEdits, Changes, Added, Removed, Rejected *ui.Signal[int]
	LastRejected                                  *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	nui.InputTags(theme, app.Values, func() nui.InputTagsOptions {
		return nui.InputTagsOptions{InputOptions: nui.InputOptions{Label: "Tags", Placeholder: "Type something…", OnChange: func(string) { app.DraftEdits.Update(func(n int) int { return n + 1 }) }}, MaxTags: 6, OnTagsChange: func([]string) { app.Changes.Set(app.Changes.Peek() + 1) }, OnAddTag: func(string) { app.Added.Set(app.Added.Peek() + 1) }, OnRemoveTag: func(string) { app.Removed.Set(app.Removed.Peek() + 1) }, OnInvalid: func(value string) { app.Rejected.Set(app.Rejected.Peek() + 1); app.LastRejected.Set(value) }}
	})
	nui.Button(theme, "Leave tag input", nui.ButtonOptions{Variant: nui.Outline})
	nui.Button(theme, "Reverse tags", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { next := slices.Clone(app.Values.Peek()); slices.Reverse(next); app.Values.Set(next) })
	ui.Textf("Draft edits: %d", app.DraftEdits)
	ui.Textf("Changes: %d · Added: %d · Removed: %d · Rejected: %d", app.Changes, app.Added, app.Removed, app.Rejected)
	ui.Text(func() string { return "Last rejected: " + app.LastRejected.Get() }).Hidden(func() bool { return app.LastRejected.Get() == "" })
}

func main() {
	app := &model{}
	app.Values = ui.NewSignalFunc([]string{"go", "vue"}, slices.Equal)
	app.DraftEdits = ui.NewSignal(0)
	app.Changes, app.Added, app.Removed, app.Rejected = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	app.LastRejected = ui.NewSignal("")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputTags · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
