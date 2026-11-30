<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputTags

Turn typed or pasted text into removable tags.

- Category: Forms and data
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `InputTags`, `AddTags`
- Types: `InputTagsOptions`
- Theme key: `nui.ComponentInputTags` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind a `*[]string` for tags and use `TagsState.Query` for the active input draft; tags and editor wrap together. `ConvertValue` normalizes new values, while `DisplayValue` customizes display labels without changing underlying values.

## Things to know

- Deduplication is case-sensitive and runs after `ConvertValue`. `MaxTags <= 0` is unlimited; `MaxLength` limits draft UTF-16 units.
- Batch paste emits `OnTagsChange` once; duplicate or over-limit items are rejected instead of inserted as plain text.
- Supports string slices only (no object models or regex delimiters).

## API

```go
func InputTags(c *ui.Context, t Theme, value *[]string, s *TagsState, o InputTagsOptions) ui.Element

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

### Related types

```go
type TagsState struct {
	Query  string
	Handle ui.Handle
	// contains filtered or unexported fields
}
```

Types documented in other references: `InputOptions` → [input.md](input.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Numbers, tags, PINs, and ratings › InputTags

InputTags binds a `*[]string`; `TagsState.Query` holds the draft. Enter adds a tag, and Backspace at the start of the draft selects the last tag and then removes it. Left/Right move between tags, and after a deletion focus returns to the input.

Each candidate is trimmed, converted with ConvertValue, checked for case-sensitive duplicates, and checked against MaxTags. DisplayValue changes only the displayed text. OnTagsChange reports a copy of the slice (once per batch paste); OnAddTag, OnRemoveTag, and OnInvalid report individual candidates.

| Option | Behavior |
| --- | --- |
| AddOnPaste | Off by default, so pasting inserts text. On, pasted text is split on Separators (`","` by default; for example `",;\n"`) and nothing rejected is inserted as text |
| AddOnTab / AddOnBlur | Tab or blur commit a non-empty draft |
| Duplicate / MaxTags | Allow duplicates; limit the count |
| MaxLength | Limits the draft in UTF-16 code units, not submitted tags |

There are no object values, regex separators, drag reordering, or remote matching.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| InputTags | Root, Editor, Leading, Trailing, Body, Item, Label, Close, Indicator |

InputNumber's and InputTags' `UI` support every part listed, but their embedded `InputOptions.Style` receives only Root, Editor, Leading, and Trailing. Columns can override Item and Label, after the table-level overrides. Parts that are not listed cannot be styled.

#### Examples (excerpt)

InputTags, PinInput in text mode, the Listbox filter field, SelectMenu, and ColorPicker's HEX field are affected by the IME cancel issue.

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| InputTags / InputRating / Slider | AddOnPaste=false / Hoverable=false / Step=1 |

### Inputs, selection, and fields

#### FormField and FieldGroup › FieldGroup: join several controls (excerpt)

Each item needs a unique, non-empty ID and a non-nil Build, or FieldGroup panics. The group rounds the outer corners of Input, Textarea, InputMenu, InputTags, Select, SelectMultiple, SelectMenu, Button, and Badge, following the writing direction. Vertical stacks the items.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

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
	Values                            []string
	Tags                              nui.TagsState
	Changes, Added, Removed, Rejected int
	LastRejected                      string
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.InputTags(c.Key("tags"), t, &s.Values, &s.Tags, nui.InputTagsOptions{InputOptions: nui.InputOptions{Label: "Project name", Placeholder: "Type something…"}, MaxTags: 6, OnTagsChange: func([]string) { s.Changes++ }, OnAddTag: func(string) { s.Added++ }, OnRemoveTag: func(string) { s.Removed++ }, OnInvalid: func(value string) { s.Rejected++; s.LastRejected = value }})
	nui.Button(c.Key("leave"), t, "Leave tag input", nui.ButtonOptions{Variant: nui.Outline})
	ui.Textf(c, "Changes: %d · Added: %d · Removed: %d · Rejected: %d", s.Changes, s.Added, s.Removed, s.Rejected)
	if s.LastRejected != "" {
		ui.Text(c, "Last rejected: "+s.LastRejected)
	}
}

func main() {
	s := &example{}

	s.Values = []string{"go", "vue"}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputTags · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
