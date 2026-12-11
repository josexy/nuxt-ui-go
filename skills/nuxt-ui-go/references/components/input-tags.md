<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputTags

Turn typed or pasted text into removable tags.

- Category: Forms and data
- Functions: `InputTags`, `AddTags`
- Types: `InputTagsOptions`, `InputTagsElement`, `InputTagsProps`
- Theme key: `nui.ComponentInputTags` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind InputTags to `*ui.Signal[[]string]` and publish independent slices; `ui.NewSignalFunc(values, slices.Equal)` is suitable. TagsState is removed; draft and active-tag state belong to the component. Enter commits. Backspace at the beginning of an empty draft first selects the last tag, then deletes it.

## Things to know

- Conversion, duplicate checks and limits follow candidate order. OnTagsChange runs once per effective batch with an independent slice.
- Identity is the string value plus duplicate occurrence. DisplayValue changes presentation only; equal duplicate copies are indistinguishable.
- Option getters preserve the editor. Read-only permits selection and copying. Unmount drops the draft; composing keys do not submit or remove tags.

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

#### Numbers, tags, PINs, and ratings › InputTags

`InputTags(theme, values, props)` binds a `*ui.Signal[[]string]`. Publish immutable slices with `ui.NewSignalFunc(initial, slices.Equal)`; the component never mutates a published slice. TagsState is removed. The returned InputTagsElement sizes the complete field, and its Input exposes native focus and text selection. Draft and active-tag state belong to the mounted instance and are dropped on unmount.

Enter commits the draft. Backspace at its start selects the last tag, then removes it on the next press. Left/Right follow writing direction; Home/End move the active tag. Deletion returns focus to the input. Reordering unique values retains tag identities, and removing a focused tag restores editor focus. Duplicate copies use value plus occurrence as their key and are otherwise indistinguishable; DisplayValue changes only the visible label.

Each candidate is trimmed, passed through ConvertValue, checked for case-sensitive duplicates and admitted up to MaxTags. OnTagsChange reports a separate slice once per effective batch; OnAddTag, OnRemoveTag and OnInvalid describe individual candidates. Application writes and display changes are silent. Composing Enter, Tab and Backspace do not submit or remove tags.

| Option | Behavior |
| --- | --- |
| AddOnPaste | Defaults off: paste inserts text. On: split the pasted text using Separators and admit tags without inserting rejected candidates into the draft |
| AddOnTab / AddOnBlur | Commit a nonempty draft on Tab or blur; committing with Tab retains editor focus |
| Duplicate / MaxTags | Permit duplicate values; limit admitted tag count |
| MaxLength | Limits native draft editing in UTF-16 units, not the length of submitted batch-paste candidates |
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

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| InputTags / InputRating / CheckboxTri | Immutable string-slice / integer / CheckState signals, with native editing or accessibility and Slots |

#### Components › Tags, PIN, rating and mixed checkboxes (excerpt)

InputTags, PinInput, InputRating and CheckboxTri take a theme, value signal and value/getter options, without Context, TagsState or PinState. InputTags uses an immutable string-slice signal; InputRating uses int; CheckboxTri uses CheckState (a native alias). Use Slots instead of UI/Style. App writes and presentation changes are silent. InputTags owns its draft and returns InputTagsElement with a native Input for text operations.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Affected: Input, Textarea, InputMenu, InputTags, PinInput, the Listbox filter field, SelectMenu, ColorPicker's HEX field, and CommandPalette. If your app edits important text, test this flow with the IMEs on your target systems.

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
	Values                            *ui.Signal[[]string]
	Changes, Added, Removed, Rejected *ui.Signal[int]
	LastRejected                      *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	nui.InputTags(theme, app.Values, func() nui.InputTagsOptions {
		return nui.InputTagsOptions{InputOptions: nui.InputOptions{Label: "Tags", Placeholder: "Type something…"}, MaxTags: 6, OnTagsChange: func([]string) { app.Changes.Set(app.Changes.Peek() + 1) }, OnAddTag: func(string) { app.Added.Set(app.Added.Peek() + 1) }, OnRemoveTag: func(string) { app.Removed.Set(app.Removed.Peek() + 1) }, OnInvalid: func(value string) { app.Rejected.Set(app.Rejected.Peek() + 1); app.LastRejected.Set(value) }}
	})
	nui.Button(theme, "Leave tag input", nui.ButtonOptions{Variant: nui.Outline})
	nui.Button(theme, "Reverse tags", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { next := slices.Clone(app.Values.Peek()); slices.Reverse(next); app.Values.Set(next) })
	ui.Textf("Changes: %d · Added: %d · Removed: %d · Rejected: %d", app.Changes, app.Added, app.Removed, app.Rejected)
	ui.Text(func() string { return "Last rejected: " + app.LastRejected.Get() }).Hidden(func() bool { return app.LastRejected.Get() == "" })
}

func main() {
	app := &model{}
	app.Values = ui.NewSignalFunc([]string{"go", "vue"}, slices.Equal)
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
