<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Calendar

Choose one date or a date range using the native calendar.

- Category: Forms and data
- Functions: `Calendar`, `RangeCalendar`
- Types: `CalendarOptions`, `RangeCalendarOptions`
- Theme key: `nui.ComponentCalendar` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Calendar binds a time.Time signal; RangeCalendar binds ui.DateRange. The single calendar browses without committing until a click, Enter or Space. A range commits after two choices.

## Things to know

- Native regional formats determine the first weekday and localized names. Root is the only style part; Size changes inherited text sizing, while native cells retain fixed geometry.
- RangeCalendar shows one to three months; Months applies only to the range example, which scrolls horizontally in a narrow window. The two native calendars have separate value signals.
- Validate date limits in the app or Form. Use Disabled to block selection.
- Native dates preserve time of day and location. Single values always have a date, including Go’s zero time; initialize the intended date. An empty ui.DateRange is supported.

## API

```go
// Calendar browses with the native cursor and chooses with a click, Enter
// or Space. App assignments follow silently. Dates retain their time of day
// and location; business limits belong to application/Form validation.
func Calendar[P CalendarProps](t Theme, value *ui.Signal[time.Time], props P) *ui.CalendarElement

// RangeCalendar chooses a native range in either direction. Escape cancels
// an unfinished choice. An empty range is ui.DateRange{}.
func RangeCalendar[P RangeCalendarProps](t Theme, value *ui.Signal[ui.DateRange], props P) *ui.RangeCalendarElement
```

### CalendarOptions

```go
// CalendarOptions configure native single-date selection. Regional formats
// own week starts and date names. Root is the only style part.
type CalendarOptions struct {
	Label    string
	Disabled bool
	Color    Color
	Size     Size
	OnChange func(time.Time)
	Decoration
}
```

### RangeCalendarOptions

```go
// RangeCalendarOptions configure native range selection. Months is 1..3;
// zero means one. A range publishes only when both ends are chosen.
type RangeCalendarOptions struct {
	Label    string
	Disabled bool
	Color    Color
	Size     Size
	Months   int
	OnChange func(ui.DateRange)
	Decoration
}
```

### Related types

```go
type CalendarProps interface {
	CalendarOptions | func() CalendarOptions
}
```

```go
type RangeCalendarProps interface {
	RangeCalendarOptions | func() RangeCalendarOptions
}
```

Types documented in other references: `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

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

##### Calendar and RangeCalendar

Tab indicates the focused control. After a click, arrow keys show focus on the date grid. Activating a month button with Enter or Space after clicking it outlines the calendar panel.

Calendar's arrows move the cursor without choosing. Enter, Space or a click chooses the day. PageUp/PageDown moves by month, with Shift by year; Home/End goes to the beginning/end of the month. Native regional formats determine the first weekday and localized day/month names. RangeCalendar shows one to three months through `Months` (zero means one) and pages by that number. Wrap multiple months in a horizontal ScrollArea when the available width is small. Its first choice previews a range; its second publishes the completed value and calls OnChange once.

Color scopes the native accent palette; Size adjusts inherited text sizing while native cells keep their geometry. Root is the sole style slot. Native calendar roles, cell geometry, cursor and feedback remain native; this is not a claim of verified screen-reader output on every platform.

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
| Calendar / RangeCalendar | Root |

### Options and defaults

#### Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Calendar / RangeCalendar | Primary, MD; native cell geometry and regional week starts. RangeCalendar Months=1 (maximum 3) |

### Compatibility and known limitations

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Calendar | Native single-date and range calendars; native keys and regional week starts; 1–3 months for ranges | Native cells/feedback/roles; no month/year picker views, week numbers, custom cells, ReadOnly or date/range restrictions |

#### Accessibility and motion › Native date and time boundaries (excerpt)

Native Calendar and TimeInput expose `Element.ReadOnly` as metadata only. Use Disabled to block edits. InputTime accepts numeric keys and touch input. It has no text composition, clipboard editing or undo. Regional formats can rebuild time segments. Appearance changes preserve them.

Date popups restore focus and close when disabled directly or by their enclosing nui field. Validate business rules in the app or Form. See Calendar, InputDate and InputTime.

### Internationalization

#### Formats and language coverage › Dates and times (excerpt)

Calendar and date popup fields use MyGo's regional date formatting and week starts. InputTime uses native regional hour/minute formatting, AM/PM order and localized numerals. Time segments accept hardware digit keys or the native touch numeric keyboard; text composition and date/time paste are not supported.

## Complete example

A runnable program. App state lives in signals in the model `app`, made outside the view, and the view runs once.

```go
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type model struct {
	Date    *ui.Signal[time.Time]
	Range   *ui.Signal[ui.DateRange]
	Changes *ui.Signal[int]
}

func (app *model) view(theme nui.Theme) {
	ui.Show(func() bool { return true }, func() {
		nui.Calendar(theme, app.Date, nui.CalendarOptions{Label: "Date", OnChange: func(time.Time) { app.Changes.Set(app.Changes.Peek() + 1) }})
	})
	ui.Show(func() bool { return false }, func() {
		nui.ScrollArea(theme, nui.ScrollAreaOptions{Direction: nui.ScrollHorizontal}, func() {
			nui.RangeCalendar(theme, app.Range, nui.RangeCalendarOptions{Label: "Date range", Months: 1, OnChange: func(ui.DateRange) { app.Changes.Set(app.Changes.Peek() + 1) }})
		}).Style(s.Width(s.Fill), s.Height(232))
	})
	ui.Text(func() string {
		return "Date: " + app.Date.Get().Format("2006-01-02")
	})
	ui.Textf("Changes: %d", app.Changes)
	nui.Button(theme, "Reset example dates", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() {
		app.Date.Set(time.Date(2024, time.February, 15, 11, 55, 42, 0, time.UTC))
		app.Range.Set(ui.DateRange{Start: time.Date(2024, time.February, 10, 0, 0, 0, 0, time.UTC), End: time.Date(2024, time.February, 12, 0, 0, 0, 0, time.UTC)})
	})
}

func main() {
	app := &model{}
	app.Date = ui.NewSignal(time.Date(2024, time.February, 15, 11, 55, 42, 0, time.UTC))
	app.Range = ui.NewSignal(ui.DateRange{Start: time.Date(2024, time.February, 10, 0, 0, 0, 0, time.UTC), End: time.Date(2024, time.February, 12, 0, 0, 0, 0, time.UTC)})
	app.Changes = ui.NewSignal(0)
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTokens(false, palettes), Dark: nui.NewTokens(true, palettes)}

	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Calendar · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func() {
			theme := nui.App(config)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() { app.view(theme) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
