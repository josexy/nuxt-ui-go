<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputDate

Choose a date or date range through a native popup calendar.

- Category: Forms and data
- Functions: `InputDate`, `InputDateRange`
- Types: `InputDateOptions`
- Theme key: `nui.ComponentInputDate` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

InputDate binds a time.Time signal. InputDateRange binds ui.DateRange, including an empty range. Click the field or press Enter, Space or Down to open its native calendar.

## Things to know

- Dates are selected, not typed. Date segments, step configuration, date-paste parsing, ReadOnly, optional single-date values, custom parts and calendar restrictions are removed. Root styling, field colors/sizes/variants, errors and Highlight remain.
- Single dates retain their time of day and location. Ranges publish once on the second choice; the first choice only previews. Application writes are silent.
- Each popup uses one native month for a compact layout. Closing destroys local browsing state; application value signals survive. Business rules belong to Form or application validation, not disabled calendar cells.

## API

```go
// InputDate chooses a required date through a native calendar, without date
// segments. Application writes never call OnValueChange.
func InputDate[P InputDateProps](t Theme, value *ui.Signal[time.Time], props P) ui.Element

// InputDateRange chooses a native range. A first choice starts a preview;
// the second publishes once and closes. An empty range shows a prompt.
func InputDateRange[P InputDateProps](t Theme, value *ui.Signal[ui.DateRange], props P) ui.Element
```

### InputDateOptions

```go
// InputDateOptions configure date and range popup fields. Root is the sole
// part. OnValueChange belongs to InputDate; OnRangeChange to InputDateRange.
type InputDateOptions struct {
	Label, ErrorMessage          string
	Disabled, Invalid, Highlight bool
	Color                        Color
	Variant                      Variant
	Size                         Size
	OnValueChange                func(time.Time)
	OnRangeChange                func(ui.DateRange)
	Decoration
}
```

### Related types

```go
type InputDateProps interface {
	InputDateOptions | func() InputDateOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Lifecycle and themes (excerpt)

InputNumber shares Input's editing options. InputDate and InputTime retain field sizes, variants, colors, disabled state and errors, with native date/time interaction. Styles are listed in the style part index.

#### Calendar, InputDate, and InputTime

These controls use native calendars and time segments. They bind application-owned signals and accept Options values or getters. Application writes are silent; effective user changes notify once.

| Component | Value signal | Interaction |
| --- | --- | --- |
| Calendar | `*ui.Signal[time.Time]` | Browse with keys; click, Enter or Space chooses |
| RangeCalendar | `*ui.Signal[ui.DateRange]` | Two choices complete a range in either direction; Escape cancels an unfinished choice |
| InputDate | `*ui.Signal[time.Time]` | A field button opens a single-month native calendar |
| InputDateRange | `*ui.Signal[ui.DateRange]` | A field button opens a single-month native range calendar |
| InputTime | `*ui.Signal[time.Time]` | Native hours/minutes and, with a 12-hour clock, an AM/PM segment |

Initialize single-date/time signals to the intended value. They always have a value; Go's zero time is a real date, not an empty field. An empty range is `ui.DateRange{}`. Native choices preserve the existing time of day and location; time editing also retains seconds and subseconds. The application owns time-zone and business rules.

##### InputDate and InputDateRange

Click or press Enter, Space or Down to open the calendar. Choosing closes it and returns focus; Escape follows native cancellation/dismissal. Both popup types show one month to fit compact layouts. Closing discards the local browsing cursor; application signals survive. Theme and supported field presentation changes retain an open calendar. Bind Disabled to the application flag; the enclosing nui Form/FormField disabled scope also closes the popup.

InputDateOptions keeps Label, Disabled, Color, Variant, Size, Highlight, Invalid, ErrorMessage and Root Slots. InputDate calls OnValueChange(time.Time); InputDateRange calls OnRangeChange(ui.DateRange). There is no date text editor, OnChange draft callback or OnSubmit text callback.

##### Date and time scope

Removed APIs include Date/ClockTime/DateSelection and their parsing/selection helpers, CalendarState and date/time input states, optional single values, ReadOnly, custom date segments, seconds editing, TwelveHour/Granularity, custom steps/snapping, date/time predicates, min/max and range limits, fixed endpoints, week numbers, month/year picker views, custom builders and independent cell/segment/leading/trailing styles. Use time.Time methods and time.Parse, native regional formats, and application validation instead. Calendar inputs no longer embed InputOptions; text-specific options, adornment overrides and Clearable are not accepted.

Native Calendar and TimeInput treat Element.ReadOnly as accessibility metadata, not an editing lock. Use Disabled to prevent editing. For selectable, copyable read-only text, format the value and use ordinary Input with ReadOnly.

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
| InputDate / InputDateRange / InputTime | Root |

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| InputDate / InputTime | Primary, Outline, MD. Date opens a single-month native calendar; time edits hours/minutes in the regional hour cycle |

### Migrating to the run-once API

#### Components (excerpt)

| Component | Changes |
| --- | --- |
| Calendar / InputDate / InputTime | time.Time or ui.DateRange signals; native calendars, date popups and regional time segments replace custom date/time states, segments and constraints; use Form for business validation |

#### Native Calendar, InputDate and InputTime

Use `ui.NewSignal(time.Time)` for Calendar, InputDate and InputTime and `ui.NewSignal(ui.DateRange{})` for RangeCalendar and InputDateRange. Remove CalendarState/DateInputState/DateRangeInputState/TimeInputState and the old Date/ClockTime/DateSelection helpers. Native single date/time fields always hold a value; initialize the intended time. Use `time.Parse`, time.Time methods and application-owned time zones. Replace Calendar's Range option with RangeCalendar.

InputDate and InputDateRange now open native calendars instead of editing date segments. InputTime edits hours/minutes and the regional AM/PM period, retaining the value's other fields. Options are direct fields, no longer embedded InputOptions. Root is the only style slot. Color, Size, field Variant/Highlight/errors, Disabled and effective user callbacks remain; application writes are silent.

Remove ReadOnly, optional single values, date text/paste and draft callbacks, seconds editing, TwelveHour/Granularity, custom steps/snapping, min/max and unavailable-date/time predicates, range-length/fixed-end constraints, week numbers, custom month/year views/builders and individual cell/segment/adornment styles. Native regional formats own week starts and the hour cycle. Native cells keep their geometry. RangeCalendar Months supports one to three; popup fields use one month. Use Form/application validation for booking rules rather than disabled date cells.

Native Calendar/TimeInput ReadOnly metadata does not prevent editing; use Disabled, or format the value in a regular read-only Input for selectable text. The native time editor has numeric key/touch input, without text composition, clipboard editing, clearing or undo. Regional layout changes follow native segment lifetime.

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

InputNumber and PinInput retain native text composition. InputDate/InputDateRange select from a calendar and have no text editor. InputTime uses native numeric keys/touch input and ignores text composition.

#### Native date and time boundaries (excerpt)

Calendar, RangeCalendar, InputDate, InputDateRange and InputTime use native date/range/time interaction with Root styling. Native Calendar and TimeInput do not enforce Element.ReadOnly; their current read-only metadata behavior is guarded by TestNativeDateTimeReadOnlyMetadataBoundary. nui removes that option and uses Disabled for interaction blocking. InputTime uses numeric keys and touch input, ignores text composition and does not offer clipboard editing or undo. Regional format changes can rebuild native time segments; ordinary appearance changes keep them mounted.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Date                                   *ui.Signal[time.Time]
	Range                                  *ui.Signal[ui.DateRange]
	Changes, RangeChanges, Submits, Errors *ui.Signal[int]
	Form                                   *nui.FormState
}

func (app *model) view(theme nui.Theme) {
	nui.Form(theme, app.Form, nui.FormOptions{Validate: func(values nui.FormValues) nui.FormErrors {
		if values["date"] < "2024-02-20" {
			return nui.FormErrors{"date": "Choose February 20 or later"}
		}
		return nil
	}, OnError: func(nui.FormErrors) { app.Errors.Set(app.Errors.Peek() + 1) }, OnSubmit: func(nui.FormValues) { app.Submits.Set(app.Submits.Peek() + 1) }}, func(inner nui.Theme) {
		nui.FormField(inner, func() nui.FormFieldOptions {
			return nui.FormFieldOptions{Name: "date", Value: app.Date.Get().Format("2006-01-02"), Label: "Booking date"}
		}, func(field nui.Theme) {
			nui.InputDate(field, app.Date, nui.InputDateOptions{Label: "Date", OnValueChange: func(time.Time) { app.Changes.Set(app.Changes.Peek() + 1) }})
		})
		nui.InputDateRange(inner, app.Range, nui.InputDateOptions{Label: "Date range", OnRangeChange: func(ui.DateRange) { app.RangeChanges.Set(app.RangeChanges.Peek() + 1) }})
		nui.Button(inner, "Validate booking", nui.ButtonOptions{Variant: nui.Outline}).OnClick(app.Form.Submit)
	})
	ui.Text(func() string {
		return fmt.Sprintf("Date: %s · Changes: %d", app.Date.Get().Format("2006-01-02"), app.Changes.Get())
	})
	ui.Text(func() string {
		r := app.Range.Get()
		return fmt.Sprintf("Range: %s to %s · Changes: %d", r.Start.Format("01-02"), r.End.Format("01-02"), app.RangeChanges.Get())
	})
	ui.Text(func() string { return fmt.Sprintf("Submits: %d · Errors: %d", app.Submits.Get(), app.Errors.Get()) })
	nui.Button(theme, "Set dates externally", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
		app.Date.Set(time.Date(2024, time.February, 22, 0, 0, 0, 0, time.UTC))
		app.Range.Set(ui.DateRange{Start: time.Date(2024, time.February, 20, 0, 0, 0, 0, time.UTC), End: time.Date(2024, time.February, 25, 0, 0, 0, 0, time.UTC)})
	})
}

func main() {
	app := &model{}
	app.Date = ui.NewSignal(time.Date(2024, time.February, 15, 0, 0, 0, 0, time.UTC))
	app.Range = ui.NewSignal(ui.DateRange{Start: time.Date(2024, time.February, 10, 0, 0, 0, 0, time.UTC), End: time.Date(2024, time.February, 12, 0, 0, 0, 0, time.UTC)})
	app.Changes, app.RangeChanges, app.Submits, app.Errors = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	app.Form = nui.NewFormState()
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputDate · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
