<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputTime

Edit hours and minutes with native time segments.

- Category: Forms and data
- Functions: `InputTime`
- Types: `InputTimeOptions`
- Theme key: `nui.ComponentInputTime` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

InputTime binds a required time.Time signal. Native regional formats choose the hour cycle and AM/PM placement. Up/Down steps the focused unit, digits replace it, and Left/Right or Tab moves between units.

## Things to know

- Root is the only style part. ReadOnly, empty values, seconds editing, TwelveHour, Granularity, custom steps/snapping, limits and unavailable-time predicates are removed. Use regional formats for the hour cycle and application/Form validation for business rules.
- Native time editing retains the date, seconds, subseconds and location. It skips nonexistent daylight-saving times; a 12-hour segment wraps within its current half-day, and AM/PM changes separately.
- Native time segments use numeric keys and a touch numeric keyboard. Text composition, date/time paste, copy/cut, clearing and undo are not provided. Disabled prevents edits; ReadOnly metadata on the native widget does not. Regional layout changes follow native segment lifetime.

## API

```go
// InputTime uses native hour/minute segments and the numeric touch keyboard.
// ReadOnly, empty values, clipboard editing and text IME are not supported.
func InputTime[P InputTimeProps](t Theme, value *ui.Signal[time.Time], props P) ui.Element
```

### InputTimeOptions

```go
// InputTimeOptions configure native hours/minutes editing. The hour cycle
// follows regional formats. Seconds, date and location stay in the value.
type InputTimeOptions struct {
	Label, ErrorMessage          string
	Disabled, Invalid, Highlight bool
	Color                        Color
	Variant                      Variant
	Size                         Size
	OnValueChange                func(time.Time)
	Decoration
}
```

### Related types

```go
type InputTimeProps interface {
	InputTimeOptions | func() InputTimeOptions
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

##### InputTime

Up/Down changes the focused unit; numeric keys set it and move on after its digits. Left/Right or Tab moves among units. Regional settings determine the 12/24-hour clock and AM/PM placement. In 12-hour mode, stepping hours wraps within the current half-day; AM/PM changes separately. Native editing skips nonexistent daylight-saving times and preserves other fields of the time value.

InputTimeOptions keeps the same field presentation options and OnValueChange(time.Time). Its returned Element is the compound group: programmatic/Form error focus lands on the group, and Tab enters a segment. Clicking its FormField label focuses a native segment directly. The native segments support hardware numeric keys and a touch numeric keyboard, not text composition, clipboard editing, clearing or undo. Changing regional formats follows native segment lifetime; ordinary theme/size/variant changes retain the focused segment.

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

### Internationalization

#### Formats and language coverage › Dates and times (excerpt)

Calendar and date popup fields use MyGo's regional date formatting and week starts. InputTime uses native regional hour/minute formatting, AM/PM order and localized numerals. Time segments accept hardware digit keys or the native touch numeric keyboard; text composition and date/time paste are not supported.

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
	Value   *ui.Signal[time.Time]
	Changes *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	nui.InputTime(theme, app.Value, nui.InputTimeOptions{Label: "Time", OnValueChange: func(time.Time) { app.Changes.Set(app.Changes.Peek() + 1) }})
	ui.Text(func() string {
		return fmt.Sprintf("Time: %s · Changes: %d", app.Value.Get().Format("15:04:05"), app.Changes.Get())
	})
	nui.Button(theme, "Set time externally", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { app.Value.Set(time.Date(2024, time.February, 15, 18, 30, 42, 0, time.UTC)) })
}

func main() {
	app := &model{}
	app.Value = ui.NewSignal(time.Date(2024, time.February, 15, 11, 55, 42, 0, time.UTC))
	app.Changes = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputTime · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
