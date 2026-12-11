<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Form

Validate multiple form fields together with synchronous or async submission.

- Category: Forms and data
- Functions: `Form`, `NewFormState`, `BindFormControl`
- Types: `FormOptions`, `FormState`, `FormFieldState`, `FormTicket`
- Theme key: `nui.ComponentForm` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Keep `nui.NewFormState()` and value signals in app state and register fields through a FormField options getter that reads `Name` and the serialized `Value`. `Validate` returns errors keyed by field name (use `""` for a form-wide error). Valid submits call `OnSubmit`; invalid submits call `OnError` once. Trigger submission with `form.Submit()`.

## Things to know

- Read `form.Field(name).Get()` and `form.Submitting.Get()` in bindings; use Peek in handlers. Values and Errors return independent snapshots. State stores no controls or window contexts.
- Removing fields with Show excludes them while preserving their model data. LoadingAuto disables interaction without excluding the pending request’s values.
- Deliver asynchronous results through a captured context’s Post or Window.Update. Unmount invalidates tickets automatically; cancel your actual I/O with OnCleanup.
- Required only displays an asterisk. Nested Forms have independent state. Use BindFormControl for a custom control’s error-focus target.

## API

```go
// Form builds its fields once. Mounted scopes own their controls; FormState
// holds only reactive data and rejects obsolete asynchronous results.
func Form[P FormProps](t Theme, state *FormState, props P, content func(Theme)) ui.Element

// BindFormControl associates a custom native control with its enclosing
// FormField, for caption activation, descriptions and validation focus.
func BindFormControl(t Theme, e ui.Element) ui.Element
```

### FormOptions

```go
type FormOptions struct {
	Label    string
	Disabled bool
	// LoadingAuto defaults to true; pending work disables controls, not values.
	LoadingAuto Optional[bool]
	Validate    FormValidator
	OnSubmit    func(FormValues)
	OnError     func(FormErrors)
	Decoration
}
```

### FormState

```go
// FormState belongs to one form in one window. Read Field, Values and Errors
// in bindings; call its action methods from handlers or posted UI callbacks.
// The zero value is usable after mounting; NewFormState initializes it eagerly.
type FormState struct {
	Submitting *ui.Signal[bool]
	// contains filtered or unexported fields
}

func NewFormState() *FormState

// BeginAsync and CompleteAsync run on the UI thread. A worker receives only
// ticket.Values, an independent snapshot, and publishes through c.Post.
func (s *FormState) BeginAsync() FormTicket

// Cancel rejects pending results; the application also cancels its own I/O.
func (s *FormState) Cancel()

func (s *FormState) ClearErrors(names ...string)

func (s *FormState) CompleteAsync(ticket FormTicket, errors FormErrors) bool

func (s *FormState) Errors() FormErrors

// Field returns a reactive reader of the named field's immutable snapshot.
// Read Get in a binding and Peek in a handler. Hidden fields retain their data.
func (s *FormState) Field(name string) ui.Reader[FormFieldState]

// Reset takes the next published field values/drafts as the clean baseline.
// Restore application signals first; Reset does not change their values.
func (s *FormState) Reset()

func (s *FormState) SetErrors(errors FormErrors)

func (s *FormState) Submit()

func (s *FormState) Touch(name string)

func (s *FormState) Validate(validate FormValidator) bool

func (s *FormState) Values() FormValues
```

### FormFieldState

```go
// FormFieldState is a read-only snapshot returned by FormState.Field.
// It contains application data, never a mounted control or window context.
type FormFieldState struct {
	Value, Initial, Error             string
	Dirty, Touched, Visible, Disabled bool
}
```

### FormTicket

```go
type FormTicket struct {
	Values FormValues
	// contains filtered or unexported fields
}
```

### Related types

```go
type FormProps interface {
	FormOptions | func() FormOptions
}
```

```go
type FormValidator func(FormValues) FormErrors
```

```go
// FormValues are explicit serialized values, independent of widget types.
type FormValues map[string]string
```

```go
type FormErrors map[string]string
```

Types documented in other references: `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Form

##### Register fields and submit

Form builds once and manages validation, error display and native focus reveal. Keep a `*FormState` from `NewFormState()` and value signals in the window model. Its `Field(name)` returns a reader of an immutable FormFieldState snapshot; `Submitting` is a boolean signal. State never stores an Element or Context.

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

FormValues and FormErrors are `map[string]string`. Values and Errors return independent snapshots; read them and `form.Field(name).Get()` in bindings, and use `ui.Untrack(form.Values)`, `ui.Untrack(form.Errors)` or `form.Field(name).Peek()` in handlers. An invalid submission calls OnError once; a valid submission calls OnSubmit once. Errors for unknown names, including `""` for a global error, also block submission. Explicit Validate, SetErrors and CompleteAsync do not call these notifications.

##### Validating, hiding, and resetting

| Action or state | Behavior |
| --- | --- |
| First registration | Current serialized value and editor draft become the clean baseline |
| Blur or Touch(name) | Marks the field Touched |
| Submit / Validate | Validates mounted enabled fields, marks them Touched, and focuses/reveals the first invalid control |
| Field removed with Show | Keeps data but is excluded from Values, validation and focus; offscreen mounted fields remain included |
| FormField.Disabled or enclosing nui disabled scope | Excludes the field; native tree inheritance also blocks interaction |
| Reset | Cancels work, clears validation/interaction state, and takes the next published values/drafts as the baseline; does not change app data |
| Errors / SetErrors / ClearErrors | Read a copy of, replace or clear validation errors; invalid editor drafts still block submission |

Validation runs on Submit or explicit Validate. A built-in input's invalid draft blocks submission even when the serialized value still holds an earlier valid value. Locale-only presentation changes do not count as edits. Restore bound application signals before calling Reset. Dirty clears after a synchronous OnSubmit returns without beginning async work, or after CompleteAsync succeeds. Nested Forms use separate state.

Pass the same disabled application flag to FormOptions.Disabled when submissions requested from outside the native subtree must also be blocked. LoadingAuto defaults to true: pending work disables controls without removing their values or invalidating its own ticket. False allows edits that invalidate the ticket. Duplicate Submit calls are ignored while pending; put cancellation controls outside the Form.

Built-in controls register their mounted focus targets automatically. For a custom native control, call `nui.BindFormControl(fieldTheme, element)` while building the FormField content. References stay with the mounted field. Form uses native Focus and ScrollIntoView; it does not maintain its own scroll engine or HTML submission behavior.

##### Async validation

1. On the UI thread, call `ticket := form.BeginAsync()` to copy the current values.
2. A background operation reads only `ticket.Values`.
3. Publish through a captured `c.Post` or `Window.Update`, calling `form.CompleteAsync(ticket, errors)` on the UI thread.
4. True means the ticket is current and validation succeeded; the application can then save.

Field value, draft, name, membership or semantic disabled changes invalidate the ticket, as do Cancel, Validate, SetErrors, ClearErrors, Reset and a newer request. Unmounting invalidates tickets automatically. Ticket rejection does not cancel actual I/O: register OnCleanup to cancel your operation, and never put Context or Element values in the app model. Do not submit, validate or start work from a binding.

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

In the enclosing Form's Validate callback, compare the parsed date (or a fixed-width ISO date in the same calendar/time-zone policy) and return `nui.FormErrors{"date": "Choose a later date"}`.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| Form | Root |

### Inputs, selection, and fields

#### FormField and FieldGroup › FormField: labels, descriptions, and errors (excerpt)

`Required` shows an asterisk and adds a "required" description to the control. **It does not validate**; your app or Form does.

The label area (Label, Hint, Description) sits above the control, or beside it with `Orientation: nui.Set(nui.Horizontal)`. Help or Error appears below the control, and Error takes precedence. When Error is empty, a Form error for a touched field is shown instead.

### Migrating to the run-once API

#### Content callbacks (excerpt)

Content callbacks run once each time their region is mounted. Card, Container and ScrollArea use `func()`; Modal, Slideover, Form and FormField use `func(Theme)`. Consult the component signature for other builders. Use `ui.Show`, `ui.For` and bindings inside them for what changes, and `ui.OnCleanup` for work to cancel when the content goes. Use the supplied Theme for scoped controls, or capture the app Theme for a callback without an argument.

FormField and Form content and FieldGroup items take a `Theme` argument: the app's theme with the size and position those components give the controls inside them. Show the controls with that theme.

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Form | `NewFormState()` stores data; FormField binds serialized values and mounted focus targets. Async validation tickets invalidate on data changes and unmount; application I/O cancellation remains explicit |

#### Components › Form

Call `Form(theme, formState, optionsOrGetter, func(Theme))`. Initialize model state with `nui.NewFormState()`, and publish serialized FormField.Name/Value through a getter. Read `form.Submitting.Get()` and `form.Field(name).Get().Dirty` in bindings; use Peek in handlers. Field returns an immutable snapshot reader: the old mutable Fields map, Register loop and FormFieldState.Handle are removed. `BindFormControl(fieldTheme, element)` associates a custom control during mounting without saving elements in the model.

BeginAsync/CompleteAsync/Cancel remain UI-thread actions, with independent ticket values and stale-result rejection. Removing fields or unmounting invalidates pending work. LoadingAuto disables interaction without removing submitted values. Reset takes the next published values/drafts as the clean baseline; restore app signals before calling it. UI/Style are replaced by Slots.

#### Native Calendar, InputDate and InputTime (excerpt)

Remove ReadOnly, optional single values, date text/paste and draft callbacks, seconds editing, TwelveHour/Granularity, custom steps/snapping, min/max and unavailable-date/time predicates, range-length/fixed-end constraints, week numbers, custom month/year views/builders and individual cell/segment/adornment styles. Native regional formats own week starts and the hour cycle. Native cells keep their geometry. RangeCalendar Months supports one to three; popup fields use one month. Use Form/application validation for booking rules rather than disabled date cells.

### Compatibility and known limitations

#### Native date and time boundaries (excerpt)

Date popup choice keeps native focus restoration and closes when its explicit or enclosing nui disabled flag changes. Business date/time restrictions belong to application/Form validation; no unsupported restriction is accepted as an ignored option. See [forms and data](calendar.md) and the bilingual examples for the retained API and migration alternatives. No upstream patch or replacement calendar/editor is used.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Form                  *nui.FormState
	Ticket                nui.FormTicket
	Name, Status          *ui.Signal[string]
	Requests, ErrorEvents *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.Form(theme, app.Form, func() nui.FormOptions {
		asynchronous, globalError := false, false
		return nui.FormOptions{Label: "Project form", LoadingAuto: nui.Set(true), Validate: func(values nui.FormValues) nui.FormErrors {
			if globalError {
				return nui.FormErrors{"": "Project is unavailable"}
			}
			if strings.TrimSpace(values["name"]) == "" {
				return nui.FormErrors{"name": "Enter a project name"}
			}
			return nil
		}, OnError: func(nui.FormErrors) {
			app.ErrorEvents.Set(app.ErrorEvents.Peek() + 1)
			app.Status.Set("Validation failed")
		}, OnSubmit: func(values nui.FormValues) {
			app.Requests.Set(app.Requests.Peek() + 1)
			if asynchronous {
				app.Ticket = app.Form.BeginAsync()
				app.Status.Set("Request pending")
			} else {
				app.Status.Set("Saved: " + values["name"])
			}
		}}
	}, func(inner nui.Theme) {
		nui.FormField(inner, func() nui.FormFieldOptions {
			return nui.FormFieldOptions{Name: "name", Value: app.Name.Get(), Label: "Project name", Required: true}
		}, func(field nui.Theme) { nui.Input(field, app.Name, nui.InputOptions{Placeholder: "A new project"}) })
		nui.Button(inner, "Save project", nui.ButtonOptions{}).OnClick(app.Form.Submit)
	})
	ui.Show(func() bool { return app.Form.Submitting.Get() }, func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
			nui.Button(theme, "Complete request", nui.ButtonOptions{}).OnClick(func() {
				if app.Form.CompleteAsync(app.Ticket, nil) {
					app.Status.Set("Saved: " + app.Ticket.Values["name"])
				} else {
					app.Status.Set("Stale result rejected")
				}
			})
			nui.Button(theme, "Cancel request", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Form.Cancel(); app.Status.Set("Request cancelled") })
			nui.Button(theme, "Repeat submit", nui.ButtonOptions{Variant: nui.Outline}).OnClick(app.Form.Submit)
		})
	})
	ui.Text(func() string { return app.Form.Errors()[""] }).Hidden(func() bool { return app.Form.Errors()[""] == "" }).Style(theme.Style(func(tk nui.Tokens) s.Attr { return s.TextColor(tk.Error) }))
	nui.Button(theme, "Restore project name", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Name.Set("Restored project"); app.Form.Reset(); app.Status.Set("Form reset") })
	ui.Text(app.Status)
	ui.Text(func() string {
		return fmt.Sprintf("Requests: %d · Errors: %d · Dirty: %t", app.Requests.Get(), app.ErrorEvents.Get(), app.Form.Field("name").Get().Dirty)
	})
}

func main() {
	app := &model{}
	app.Form = nui.NewFormState()
	app.Name, app.Status = ui.NewSignal(""), ui.NewSignal("")
	app.Requests, app.ErrorEvents = ui.NewSignal(0), ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Form · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
