<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# FormField

Add a label, required marker, help text, and error message around an input.

- Category: Inputs and selection
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `FormField`
- Types: `FormFieldOptions`
- Theme key: `nui.ComponentFormField` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Build the input inside `FormField`'s callback using the theme passed to it. This automatically links label-to-input focus, size inheritance, disabled state, and error styling.

## Things to know

- `Required` displays the asterisk and accessible hint without validating; use `Form.Validate` or your own logic to check values.
- `Error` overrides `Help`. Without a `Label`, no standalone asterisk is drawn, though required semantics still reach the input.
- Field names match exactly; `errorPattern` and per-field validation delays are not supported.

## API

```go
// FormField keeps the label and supporting text separate from the editor column.
// Only model data and the first control's handle cross build passes.
func FormField(c *ui.Context, t Theme, opts FormFieldOptions, content func(Theme)) ui.Element
```

### FormFieldOptions

```go
type FormFieldOptions struct {
	// Name and Value register a serialized value with the enclosing Form.
	Name, Value                           string
	Label, Description, Help, Hint, Error string
	Required, Disabled                    bool
	Size                                  Size
	Orientation                           Optional[Orientation] // Defaults to Vertical.
	Decoration
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Orientation` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Inputs, selection, and fields

#### State, themes, and events › Sizes, variants, and disabled state (excerpt)

Size comes from the instance, then the enclosing FormField or FieldGroup, then the component default (set with `WithComponent(ComponentInput, ...)`). A control under a disabled field or ancestor cannot re-enable itself.

#### FormField and FieldGroup

##### FormField: labels, descriptions, and errors

FormField associates its Label, Description, Help, Hint, Error, and Handle with the first control inside it that supports field binding. Clicking the label activates that control. Use one FormField per input, and associate labels with custom MyGo controls yourself.

`Required` shows an asterisk and adds a "required" description to the control. **It does not validate**; your app or Form does.

The label area (Label, Hint, Description) sits above the control, or beside it with `Orientation: nui.Set(nui.Horizontal)`. Help or Error appears below the control, and Error takes precedence. When Error is empty, a Form error for a touched field is shown instead.

The parts are Root, Header (the label area), Body (control plus help or error), Label, Hint, Description, Help, and ErrorSlot. There is no equivalent of Nuxt UI's `error=true`/`false`, `errorPattern`, or field-level deferred validation.

#### Slider (excerpt)

The accessible name is Label, then the FormField label, then a localized "Slider". The label is not drawn. User actions snap to multiples of Step from Min without floating-point noise, so 0.2 + 0.1 shows 0.3.

### Options and defaults

#### Limitations (excerpt)

FormField associates labels only with this library's controls; associate custom MyGo controls yourself. Go options follow this library's API, so Nuxt Vue props cannot be copied directly. For platform, IME, and screen reader verification.

### Advanced interaction, charts, and layout

#### FileUpload and resource ownership › The component handles selection and state; your app handles transfer (excerpt)

Files that break a rule or cannot be read are listed as Rejected with the reason and do not count toward MaxFiles. FileUpload inherits Disabled, Size, label, and error from its FormField. OnChange fires once with a copy of the list when the user's selection or removal changes it, and OnReject reports new rejections first. After a removal, focus returns to the picker.

### Forms, dates, and data components

#### Form › Register fields and submit (excerpt)

Register a field through FormField's Name and Value. Name must be non-empty and unique within the form, and Value is a string your app converts explicitly.

```go
// form nui.FormState and name string are stored in the window model.
nui.Form(c, theme, &form, nui.FormOptions{
    Validate: func(values nui.FormValues) nui.FormErrors {
        if values["name"] == "" {
            return nui.FormErrors{"name": "Enter a name"}
        }
        return nil
    },
    OnSubmit: func(values nui.FormValues) { save(values["name"]) },
}, func(inner nui.Theme) {
    nui.FormField(c, inner, nui.FormFieldOptions{
        Name: "name",
        Value: name,
        Label: "Name",
        Required: true,
    }, func(field nui.Theme) {
        nui.Input(c, field, &name, nui.InputOptions{})
    })
    nui.Button(c, inner, "Save", nui.ButtonOptions{}).OnClick(form.Submit)
})
```

#### Numbers, tags, PINs, and ratings › RangeSlider (excerpt)

RangeSlider binds two `*float64` values, 0–100 with Step 1 by default. If the thumbs cross, they swap and focus moves with them, so low ≤ high always holds. Moves closer than `Step × MinStepsBetweenThumbs` are rejected. Each thumb has its own focus and accessible name. Inside a FormField, the label focuses the first thumb. It shares Slider's keys and styles, and its vertical accessibility limits.

#### Calendar, InputDate, and InputTime › InputDateRange: type a start and end date (excerpt)

InputDateRange binds a `*DateSelection` with a DateRangeInputState. Both ends share one frame, and range rules such as MaximumDays apply to typing. Moving the start past the end clears the end. OnRangeChange reports each range change once, and Clearable clears both ends with one notification. Inside one FormField, an error focuses the start date; for separate errors per end, use two InputDates.

### Themes and basic components

#### Components and parts › Displaying information (excerpt)

An icon-only Badge gets equal padding on all sides. Inside a FieldGroup or FormField, a Badge inherits the size and joins the group's corners.

#### Components and parts › Toggle and ToggleGroup (excerpt)

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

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

type example struct{ Value string }

func (s *example) view(c *ui.Context, t nui.Theme) {
	orientation := nui.Vertical

	var parts nui.Styles

	nui.FormField(c.Key("field"), t, nui.FormFieldOptions{Label: "Project", Help: "Use a name your team will recognize.", Orientation: nui.Set(orientation), Decoration: nui.Decoration{UI: parts}}, func(ft nui.Theme) {
		nui.Input(c.Key("input"), ft, &s.Value, nui.InputOptions{Label: "Project", Placeholder: "Project name"}).Width(240)
	}).FillWidth()
	ui.Text(c, "Value: "+s.Value)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "FormField · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
