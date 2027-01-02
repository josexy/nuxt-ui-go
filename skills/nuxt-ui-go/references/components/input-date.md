<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputDate

Choose a date or date range through a native popup calendar.

- Category: Forms and data
- Functions: `InputDate`, `InputDateRange`
- Types: `InputDateOptions`, `InputDateRangeOptions`
- Theme key: `nui.ComponentInputDate` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

InputDate binds a time.Time signal. InputDateRange binds ui.DateRange, including an empty range. Click the field or press Enter, Space or Down to open its native calendar.

## Things to know

- Initialize single dates explicitly. Empty ranges display a localized prompt and expose an empty accessible value. Style the field with Root.
- Single dates retain their time of day and location. The first choice previews a range. The second choice closes the popup and calls OnValueChange once if the range changed. Application writes are silent.
- Each popup uses one native month for a compact layout. Closing destroys local browsing state; application value signals survive. Business rules belong to Form or application validation, not disabled calendar cells.

## API

```go
// InputDate chooses a required date through a native calendar, without date
// segments. Application writes never call OnValueChange.
func InputDate[P InputDateProps](t Theme, value *ui.Signal[time.Time], props P) ui.Element

// InputDateRange chooses a native range. A first choice starts a preview;
// the second closes the popup and reports any change. An empty range shows a prompt.
func InputDateRange[P InputDateRangeProps](t Theme, value *ui.Signal[ui.DateRange], props P) ui.Element
```

### InputDateOptions

```go
// InputDateOptions configure a single date's popup field. Root is the sole part.
type InputDateOptions struct {
	Label, ErrorMessage          string
	Disabled, Invalid, Highlight bool
	Color                        Color
	Variant                      Variant
	Size                         Size
	OnValueChange                func(time.Time)
	Decoration
}
```

### InputDateRangeOptions

```go
// InputDateRangeOptions configure a date range's popup field. Root is the sole
// part, and ComponentInputDate themes both fields.
type InputDateRangeOptions struct {
	Label, ErrorMessage          string
	Disabled, Invalid, Highlight bool
	Color                        Color
	Variant                      Variant
	Size                         Size
	// OnValueChange runs once when the completed range differs from the current value.
	OnValueChange func(ui.DateRange)
	Decoration
}
```

### Related types

```go
type InputDateProps interface {
	InputDateOptions | func() InputDateOptions
}
```

```go
type InputDateRangeProps interface {
	InputDateRangeOptions | func() InputDateRangeOptions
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

InputDateOptions and InputDateRangeOptions keep Label, Disabled, Color, Variant, Size, Highlight, Invalid, ErrorMessage and Root Slots. OnValueChange receives a time.Time from InputDate and a completed ui.DateRange from InputDateRange. Choosing the same range again closes the popup without calling OnValueChange. There is no date text editor, OnChange draft callback or OnSubmit text callback.

##### Date and time scope

Use `time.Parse` and `time.Time` methods to import dates. Initialize single values explicitly and validate business limits in the app or Form.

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

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

On Windows and macOS, InputNumber starts in alphanumeric mode with the IME available and restores the previous mode on blur. Windows password fields suppress composition. InputDate and InputDateRange use a calendar. InputTime accepts numeric keys and touch input.

#### Accessibility and motion › Native date and time boundaries (excerpt)

Date popups restore focus and close when disabled directly or by their enclosing nui field. Validate business rules in the app or Form. See Calendar, InputDate and InputTime.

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
	Date   *ui.Signal[time.Time]
	Range  *ui.Signal[ui.DateRange]
	Form   *nui.FormState
	Result *ui.Signal[string]
}

func (app *model) view(theme nui.Theme) {
	nui.Form(theme, app.Form, nui.FormOptions{Validate: func(values nui.FormValues) nui.FormErrors {
		if values["date"] < "2024-02-20" {
			return nui.FormErrors{"date": "Choose February 20 or later"}
		}
		return nil
	}, OnError: func(nui.FormErrors) { app.Result.Set("") }, OnSubmit: func(nui.FormValues) { app.Result.Set("Booking accepted") }}, func(inner nui.Theme) {
		nui.FormField(inner, func() nui.FormFieldOptions {
			return nui.FormFieldOptions{Name: "date", Value: app.Date.Get().Format("2006-01-02"), Label: "Booking date"}
		}, func(field nui.Theme) {
			nui.InputDate(field, app.Date, nui.InputDateOptions{Label: "Date"})
		})
		nui.InputDateRange(inner, app.Range, nui.InputDateRangeOptions{Label: "Date range"})
		nui.Button(inner, "Validate booking", nui.ButtonOptions{Variant: nui.Outline}).OnClick(app.Form.Submit)
	})
	ui.Text(func() string { return "Date: " + app.Date.Get().Format("2006-01-02") })
	ui.Text(func() string {
		r := app.Range.Get()
		return fmt.Sprintf("Range: %s to %s", r.Start.Format("01-02"), r.End.Format("01-02"))
	})
	ui.Text(app.Result)
	nui.Button(theme, "Set dates externally", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
		app.Date.Set(time.Date(2024, time.February, 22, 0, 0, 0, 0, time.UTC))
		app.Range.Set(ui.DateRange{Start: time.Date(2024, time.February, 20, 0, 0, 0, 0, time.UTC), End: time.Date(2024, time.February, 25, 0, 0, 0, 0, time.UTC)})
	})
}

func main() {
	app := &model{}
	app.Date = ui.NewSignal(time.Date(2024, time.February, 15, 0, 0, 0, 0, time.UTC))
	app.Range = ui.NewSignal(ui.DateRange{Start: time.Date(2024, time.February, 10, 0, 0, 0, 0, time.UTC), End: time.Date(2024, time.February, 12, 0, 0, 0, 0, time.UTC)})
	app.Form = nui.NewFormState()
	app.Result = ui.NewSignal("")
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
