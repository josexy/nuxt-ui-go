<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Form

Validate multiple form fields together with synchronous or async submission.

- Category: Forms and data
- Functions: `Form`
- Types: `FormOptions`, `FormState`
- Theme key: `nui.ComponentForm` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Keep a `FormState` in app state and register fields via `FormField.Name` and `Value`. `Validate` returns errors keyed by field name (use `""` for a form-wide error). Valid submits call `OnSubmit`; invalid submits call `OnError` once. Trigger submission with `form.Submit()`.

## Things to know

- Deliver async results on the UI thread via `CompleteAsync`; stale tickets are rejected if field values or state changed.
- Call `Cancel` before unmounting or closing a window, and cancel your underlying I/O.
- `FormField.Required` only displays an asterisk and does not validate; nested forms do not merge validation automatically.

## API

```go
// Hidden fields retain values/dirty state but do not validate or submit. Reappearing fields retain identity.
func Form(c *ui.Context, t Theme, s *FormState, o FormOptions, content func(Theme)) ui.Element
```

### FormOptions

```go
type FormOptions struct {
	Label    string
	Disabled bool
	// LoadingAuto defaults to true; pending async work disables the form's controls.
	LoadingAuto Optional[bool]
	Validate    FormValidator
	OnSubmit    func(FormValues)
	OnError     func(FormErrors)
	Decoration
}
```

### FormState

```go
type FormState struct {
	Fields map[string]*FormFieldState

	Submitting bool
	// contains filtered or unexported fields
}

// BeginAsync and CompleteAsync run on the UI thread. Workers receive only ticket.Values.
func (s *FormState) BeginAsync() FormTicket

func (s *FormState) Cancel()

// ClearErrors clears all validation errors, or just the named fields.
// It does not make an invalid editor draft valid.
func (s *FormState) ClearErrors(names ...string)

func (s *FormState) CompleteAsync(ticket FormTicket, errors FormErrors) bool

// Errors returns a copy of errors for enabled, visible fields and form-wide errors.
func (s *FormState) Errors() FormErrors

func (s *FormState) Field(name string) *FormFieldState

func (s *FormState) Register(name, value string) *FormFieldState

func (s *FormState) Reset()

// SetErrors replaces validation errors; invalid editor drafts still take precedence.
func (s *FormState) SetErrors(errors FormErrors)

func (s *FormState) Submit()

func (s *FormState) Touch(name string)

func (s *FormState) Validate(validate FormValidator) bool

func (s *FormState) Values() FormValues
```

### Related types

```go
type FormValidator func(FormValues) FormErrors
```

```go
// FormValues are explicit serialized values, independent of widget representation.
type FormValues map[string]string
```

```go
type FormErrors map[string]string
```

```go
type FormFieldState struct {
	Disabled              bool
	Value, Initial, Error string

	Dirty, Touched, Visible bool
	Handle                  ui.Handle
	// contains filtered or unexported fields
}
```

```go
type FormTicket struct {
	Values FormValues
	// contains filtered or unexported fields
}
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Form

##### Register fields and submit

Form manages validation, error display, and focusing the first invalid field. FormState records each field's initial value, Dirty and Touched state, visibility, error, and Handle.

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

FormValues and FormErrors are `map[string]string` types, so cross-field validation reads Values directly. Your app provides `save`; run slow saves in the background.

An invalid submission calls `OnError` once and a valid one `OnSubmit` once, each with its own snapshot. Errors for unregistered names also block submission; read them with `form.Errors()` to show global errors. Explicit Validate, SetErrors, and CompleteAsync calls trigger neither callback.

##### Validating, hiding, and resetting

| Action or state | Behavior |
| --- | --- |
| First registration | The current value becomes the initial value for Dirty |
| Blur or `Touch(name)` | Marks the field Touched |
| `Submit()` / `Validate(...)` | Validates, marks fields Touched, and focuses the first invalid field |
| Hidden or disabled field | Keeps its state but is left out of Values, validation, and error focus |
| `Reset()` | Cancels pending work, clears errors and interaction state, and takes the next build's values as the new baseline. It does not change your data |
| `Errors()` / `SetErrors(errors)` / `ClearErrors(names...)` | Read a copy of, replace, or clear validation errors |

Validation runs on Submit or an explicit Validate, not on every keystroke. An invalid number, date, or other draft always blocks submission, so a stale value is never submitted.

To restore initial values, restore your bound data first and then reset the form. Dirty clears when a synchronous OnSubmit returns without starting async work, or when CompleteAsync succeeds. Nested Forms are independent; your app coordinates them.

##### Async validation

1. On the UI thread, call `ticket := form.BeginAsync()` to snapshot the fields.
2. The background task reads only `ticket.Values`.
3. In `Window.Update`, call `form.CompleteAsync(ticket, errors)`.
4. A true result means the result is current and has no errors; your app then saves.

A change to a field, its draft, or its visibility invalidates the ticket, as do Cancel, Validate, SetErrors, ClearErrors, Reset, and a new request. `Cancel()` only makes the form reject old results; cancel the actual I/O yourself. Call Cancel before unmounting the form or closing the window.

`LoadingAuto` defaults to true: after BeginAsync, controls inside the form are disabled. With `LoadingAuto: nui.Set(false)`, editing stays possible and invalidates the ticket. Repeated Submit calls are ignored while waiting. Put cancel buttons outside the Form.

Built-in inputs are associated with the field Handle automatically. For a custom control, bind `form.Field(name).Handle` to its focusable element. There is no HTML form submission, schema conversion, or automatic debounced validation.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| Form | Root |

### Inputs, selection, and fields

#### State, themes, and events › Focus and callbacks (excerpt)

Focus moved by the keyboard or by a component scrolls the surrounding scroll containers as little as needed to show the target and its focus ring. If the viewport cannot fit the full ring, showing the control takes priority. This covers roving focus in Tabs and menus, Form focusing its first invalid field, and focus returning to a trigger when an overlay closes. A pointer press focuses a control without scrolling, and unchanged rebuilds preserve the user's scroll position. To move focus from app code without scrolling, pass `ui.FocusOptions` to the element's Focus:

```go
cell := ui.Box(c.Key(id)).Focusable()
if app.restoreFocus == id {
	cell.Focus(ui.FocusOptions{PreventScroll: true})
}
```

#### FormField and FieldGroup › FormField: labels, descriptions, and errors (excerpt)

`Required` shows an asterisk and adds a "required" description to the control. **It does not validate**; your app or Form does.

The label area (Label, Hint, Description) sits above the control, or beside it with `Orientation: nui.Set(nui.Horizontal)`. Help or Error appears below the control, and Error takes precedence. When Error is empty, a Form error for a touched field is shown instead.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Form                  nui.FormState
	Ticket                nui.FormTicket
	Name, Status          string
	Requests, ErrorEvents int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	nui.Form(c.Key("form"), t, &s.Form, nui.FormOptions{Label: "Project form", LoadingAuto: nui.Set(true), Validate: func(values nui.FormValues) nui.FormErrors {
		if strings.TrimSpace(values["name"]) == "" {
			return nui.FormErrors{"name": "Enter a project name"}
		}
		return nil
	}, OnError: func(nui.FormErrors) { s.ErrorEvents++; s.Status = "Validation failed" }, OnSubmit: func(values nui.FormValues) {
		s.Requests++

		s.Status = "Saved: " + values["name"]
	}}, func(t nui.Theme) {
		nui.FormField(c.Key("field"), t, nui.FormFieldOptions{Name: "name", Value: s.Name, Label: "Project name", Required: true}, func(t nui.Theme) {
			nui.Input(c.Key("name"), t, &s.Name, nui.InputOptions{Placeholder: "A new project"})
		})
		nui.Button(c.Key("submit"), t, "Save project", nui.ButtonOptions{}).OnClick(s.Form.Submit)
	})
	if s.Form.Submitting {
		ui.Row(c.Key("async-actions")).Wrap().Gap(8).Children(func() {
			nui.Button(c.Key("complete"), t, "Complete request", nui.ButtonOptions{}).OnClick(func() {
				if s.Form.CompleteAsync(s.Ticket, nil) {
					s.Status = "Saved: " + s.Ticket.Values["name"]
				} else {
					s.Status = "Stale result rejected"
				}
			})
			nui.Button(c.Key("cancel"), t, "Cancel request", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Form.Cancel(); s.Status = "Request cancelled" })
			nui.Button(c.Key("repeat"), t, "Repeat submit", nui.ButtonOptions{Variant: nui.Outline}).OnClick(s.Form.Submit)
		})
	}
	if message := s.Form.Errors()[""]; message != "" {
		ui.Text(c.Key("global-error"), message).TextColor(t.Error)
	}
	nui.Button(c.Key("reset"), t, "Restore project name", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Name = "Restored project"; s.Form.Reset(); s.Status = "Form reset" })
	ui.Text(c.Key("status"), s.Status)
	ui.Textf(c, "Requests: %d · Errors: %d · Dirty: %t", s.Requests, s.ErrorEvents, s.Form.Field("name").Dirty)
}

func main() {
	s := &example{}

	defer s.Form.Cancel()
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Form · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
