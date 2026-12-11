<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# FormField

Add a label, required marker, help text, and error message around an input.

- Category: Inputs and selection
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
- Content runs once. Label, orientation, error and theme changes keep the mounted control and its draft; use bindings for changing values.

## API

```go
// FormField builds its content once. The Theme passed to content carries size,
// error and label association; disabled state is inherited by the native tree.
func FormField[P FormFieldProps](t Theme, props P, content func(Theme)) ui.Element
```

### FormFieldOptions

```go
// FormFieldOptions describe the label and supporting text around a control.
type FormFieldOptions struct {
	// Name and Value register a serialized value with an enclosing Form.
	Name, Value                           string
	Label, Description, Help, Hint, Error string
	Required, Disabled                    bool
	Size                                  Size
	Orientation                           Optional[Orientation]
	Decoration
}
```

### Related types

```go
type FormFieldProps interface {
	FormFieldOptions | func() FormFieldOptions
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

FormField associates its Label, Description, Help, Hint and Error with the first mounted control inside it that supports field binding. Clicking the label activates that control. When it unmounts, the label targets the next mounted control. The content callback runs once; changing orientation, copy, errors or theme leaves editing state intact. Use one FormField per input, and associate labels with custom MyGo controls yourself.

`Required` shows an asterisk and adds a "required" description to the control. **It does not validate**; your app or Form does.

The label area (Label, Hint, Description) sits above the control, or beside it with `Orientation: nui.Set(nui.Horizontal)`. Help or Error appears below the control, and Error takes precedence. When Error is empty, a Form error for a touched field is shown instead.

The parts are Root, Header (the label area), Body (control plus help or error), Label, Hint, Description, Help, and ErrorSlot. There is no equivalent of Nuxt UI's `error=true`/`false`, `errorPattern`, or field-level deferred validation.

#### Slider (excerpt)

The accessible name is Label, then the FormField label, then a localized "Slider". The label is not drawn. User actions snap to multiples of Step from Min without floating-point noise, so 0.2 + 0.1 shows 0.3.

#### Popover and ScrollArea › Popover: show content next to a control (excerpt)

The anchor must remain mounted for the Popover's lifetime. Open is a non-nil signal, and content runs once per opening. Popover returns no panel element; style its Panel slot and build the content with the app's captured theme. When called from inside a FormField or FieldGroup, capture the outer theme for independent popup controls.

### Options and defaults

#### Orientation (excerpt)

For example, `Orientation: nui.Set(nui.Horizontal)` on a FormField puts its label beside the input, and `Orientation: nui.Vertical` on a RangeSlider makes it a column with the up and down arrows.

#### Limitations (excerpt)

FormField associates labels only with this library's controls; associate custom MyGo controls yourself. Go options follow this library's API, so Nuxt Vue props cannot be copied directly. For platform, IME, and screen reader verification.

### Advanced interaction, charts, and layout

#### FileUpload and resource ownership › The component handles selection and state; your app handles transfer (excerpt)

Files that break a rule or cannot be read are listed as Rejected with the reason and do not count toward MaxFiles. FileUpload inherits Disabled, Size, label, and error from its FormField. OnChange fires once with a copy of the list when the user's selection or removal changes it, and OnReject reports new rejections first. After a removal, focus returns to the picker.

#### FileUpload and resource ownership › Cleaning up on hide and close (excerpt)

FileUpload automatically calls Dispose on unmount, canceling inspection and app upload contexts while keeping metadata. Dispose also remains available to the application. FileUpload.Disabled or its nui FormField Disabled cancels pending checks; disabling alone does not cancel app upload jobs. A plain native ancestor Disabled only blocks interaction and does not cancel independent work. Bind the same application signal to the ancestor and FileUpload.Disabled when both must stop. Cancellation cannot forcibly close an open native dialog, but its result is discarded. Your app manages macOS sandbox permissions.

### Forms, dates, and data components

#### Form › Register fields and submit (excerpt)

Register fields through FormField options getters. Name must be non-empty and unique among mounted fields; Value is a string your application serializes explicitly.

```go
// app.Form = nui.NewFormState(); app.Name = ui.NewSignal("")
nui.Form(theme, app.Form, nui.FormOptions{
    Validate: func(values nui.FormValues) nui.FormErrors {
        if values["name"] == "" {
            return nui.FormErrors{"name": "Enter a name"}
        }
        return nil
    },
    OnSubmit: func(values nui.FormValues) { save(values["name"]) },
}, func(inner nui.Theme) {
    nui.FormField(inner, func() nui.FormFieldOptions {
        return nui.FormFieldOptions{Name: "name", Value: app.Name.Get(), Label: "Name", Required: true}
    }, func(field nui.Theme) {
        nui.Input(field, app.Name, nui.InputOptions{})
    })
    nui.Button(inner, "Save", nui.ButtonOptions{}).OnClick(app.Form.Submit)
})
```

#### Form › Validating, hiding, and resetting (excerpt)

| Action or state | Behavior |
| --- | --- |
| FormField.Disabled or enclosing nui disabled scope | Excludes the field; native tree inheritance also blocks interaction |

Built-in controls register their mounted focus targets automatically. For a custom native control, call `nui.BindFormControl(fieldTheme, element)` while building the FormField content. References stay with the mounted field. Form uses native Focus and ScrollIntoView; it does not maintain its own scroll engine or HTML submission behavior.

#### Numbers, tags, PINs, and ratings › RangeSlider (excerpt)

`RangeSlider(theme, low, high, props)` binds two `*ui.Signal[float64]` values, 0–100 with Step 1 by default. Each endpoint has its own focus and localized accessible name. Inside a FormField, the label focuses the first thumb. It shares [Slider's keys and styles](slider.md); `Orientation` selects the axis and `Inverted` reverses it.

#### Calendar, InputDate, and InputTime › InputDate and InputDateRange (excerpt)

Click or press Enter, Space or Down to open the calendar. Choosing closes it and returns focus; Escape follows native cancellation/dismissal. Both popup types show one month to fit compact layouts. Closing discards the local browsing cursor; application signals survive. Theme and supported field presentation changes retain an open calendar. Bind Disabled to the application flag; the enclosing nui Form/FormField disabled scope also closes the popup.

#### Calendar, InputDate, and InputTime › InputTime (excerpt)

InputTimeOptions keeps the same field presentation options and OnValueChange(time.Time). Its returned Element is the compound group: programmatic/Form error focus lands on the group, and Tab enters a segment. Clicking its FormField label focuses a native segment directly. The native segments support hardware numeric keys and a touch numeric keyboard, not text composition, clipboard editing, clearing or undo. Changing regional formats follows native segment lifetime; ordinary theme/size/variant changes retain the focused segment.

#### Calendar, InputDate, and InputTime › Date and time scope (excerpt)

Business restrictions are validation rules, not disabled calendar cells. For example, serialize a booking date into a FormField and reject an earlier date from Form's Validate callback:

```go
nui.FormField(theme, func() nui.FormFieldOptions {
    return nui.FormFieldOptions{
        Name: "date", Label: "Booking date", Value: date.Get().Format("2006-01-02"),
    }
}, func(field nui.Theme) {
    nui.InputDate(field, date, nui.InputDateOptions{})
})
```

#### ColorPicker (excerpt)

A FormField tracks the channel drafts as one field and focuses the first channel input for validation. The native panel stays LTR inside an RTL form so its pointer, keys, gradients and thumbs agree. Saturation/brightness, HEX, swatches and nui numeric controls follow locale; native Hue and Opacity labels currently remain English.

### Themes and basic components

#### Components and parts › Displaying information (excerpt)

`nui.Badge(theme, label, props)` takes the label as a string, or a function, signal or memo giving one, and `BadgeOptions` or a function returning them; the badge follows both in place. An icon-only Badge gets equal padding on all sides. Inside a FieldGroup or FormField, a Badge inherits the size and joins the group's corners.

#### Components and parts › Toggle and ToggleGroup (excerpt)

Inactive defaults are `Neutral` / `Ghost`, and pressed defaults are `Primary` / `Soft`, at `MD` size (`ComponentToggle` / `ComponentToggleGroup`). Both controls accept Button's six variants, icons, avatars, loading, `Square`, `Block`, and `Animate: nui.Set(false)`. Unset size inherits from a parent field; standalone `Toggle` also joins `FieldGroup` corners and responds to a `FormField` label.

### Migrating to the run-once API

#### Content callbacks (excerpt)

Content callbacks run once each time their region is mounted. Card, Container and ScrollArea use `func()`; Modal, Slideover, Form and FormField use `func(Theme)`. Consult the component signature for other builders. Use `ui.Show`, `ui.For` and bindings inside them for what changes, and `ui.OnCleanup` for work to cancel when the content goes. Use the supplied Theme for scoped controls, or capture the app Theme for a callback without an argument.

FormField, FieldGroup and ScrollArea build their children once. FieldGroup items use stable IDs and `Build func(Theme) ui.Element`; publish a new item slice to reorder them. ScrollArea takes a native state made with `ui.NewScrollState()`: read `X()`/`Y()` in bindings and call `ScrollTo` from handlers, instead of assigning raw state fields. Its state binding is fixed at mount.

FormField and Form content and FieldGroup items take a `Theme` argument: the app's theme with the size and position those components give the controls inside them. Show the controls with that theme.

#### Components › Popover (excerpt)

Use `Popover(theme, anchor, openSignal, optionsOrGetter, func() { ... })`. There is no Context argument or returned transient panel. Style Panel through Slots; capture the outer app theme for controls independent of a FormField/FieldGroup. Content is made once per opening and may unmount at close; retain durable data in signals.

#### Components › Form (excerpt)

Call `Form(theme, formState, optionsOrGetter, func(Theme))`. Initialize model state with `nui.NewFormState()`, and publish serialized FormField.Name/Value through a getter. Read `form.Submitting.Get()` and `form.Field(name).Get().Dirty` in bindings; use Peek in handlers. Field returns an immutable snapshot reader: the old mutable Fields map, Register loop and FormFieldState.Handle are removed. `BindFormControl(fieldTheme, element)` associates a custom control during mounting without saving elements in the model.

#### Drawer, Carousel and Marquee › FileUpload (excerpt)

Add, Begin, Report, Cancel, Remove and Dispose remain available. UploadTicket is specific to application transfers, not the removed QueryState/QueryTicket scheduler. Completed, removed, canceled and superseded tickets reject publication. Report belongs in a captured Context.Post or Window.Update; workers must not mutate signals directly. Selecting and inspecting use Context.Post with generation rejection, and component unmount calls Dispose automatically. Plain ancestor Disabled only blocks input; share the flag with FileUpload.Disabled to cancel inspection, or use FormField.Disabled. Disabling does not cancel app uploads by itself.

### Compatibility and known limitations

#### Native date and time boundaries › FileUpload inspection and native disabling (excerpt)

FileUpload retains library-owned metadata inspection and native file selection. FileUpload.Disabled or its nui FormField Disabled cancels pending selection/inspection and rejects late results. Ordinary ancestor Disabled blocks input but does not cancel independent work; share the application flag with FileUpload.Disabled when needed. TestUploadNativeAncestorDisabledOnlyBlocksInteraction guards this boundary and names these documents if it changes. Unmount cancels inspection and app upload contexts; disabling alone does not cancel app uploads. Native file dialogs cannot be forcibly closed through context cancellation, so their eventual results are discarded.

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
	Value *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	nui.FormField(theme, func() nui.FormFieldOptions {
		orientation := nui.Vertical
		var parts nui.Slots
		return nui.FormFieldOptions{Label: "Project", Help: "Use a name your team will recognize.", Orientation: nui.Set(orientation), Decoration: nui.Decoration{Slots: parts}}
	}, func(inner nui.Theme) {
		nui.Input(inner, app.Value, nui.InputOptions{Label: "Project input", Placeholder: "Project name"}).Style(s.Width(240))
	}).Style(s.Width(s.Fill))
	ui.Textf("Value: %s", app.Value)
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal("")
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "FormField · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
