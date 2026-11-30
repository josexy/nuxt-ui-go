<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# Calendar

Pick a single date or a date range from a calendar grid.

- Category: Forms and data
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `Calendar`
- Types: `CalendarOptions`
- Theme key: `nui.ComponentCalendar` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

`Calendar` binds `DateSelection`, while `CalendarState` tracks the visible month, active date, navigation view, and focus. Clicking the selected date again clears it by default (disable via `PreventDeselect`); `ReadOnly` allows browsing without editing.

## Things to know

- This demo pins today and the initial date to Feb 15, 2024 with Monday as week start; the component defaults to Sunday (`WeekStart`), and week numbers follow it.
- Unavailable dates can be focused but not chosen as endpoints; `AllowNonContiguousRanges` allows crossing unavailable dates, not disabled ones.
- Month/year views are for navigation only—values are always Gregorian dates or ranges, and external updates do not fire `OnChange`.

## API

```go
func Calendar(c *ui.Context, t Theme, value *DateSelection, s *CalendarState, o CalendarOptions) ui.Element
```

### CalendarOptions

```go
type CalendarOptions struct {
	Label                                                            string
	Range, Disabled                                                  bool
	ReadOnly                                                         bool
	Color                                                            Color
	Variant                                                          Variant
	Size                                                             Size
	Min, Max                                                         Optional[Date]
	IsDateDisabled                                                   func(Date) bool
	IsDateUnavailable                                                func(Date) bool
	IsDateHighlightable                                              func(Date) bool
	AllowNonContiguousRanges                                         bool
	PreventDeselect                                                  bool
	MaximumDays                                                      int // Inclusive range length; 0 is unlimited.
	FixedDate                                                        CalendarFixedDate
	WeekStart                                                        time.Weekday
	WeekdayFormat                                                    CalendarWeekdayFormat
	WeekNumbers                                                      bool
	FixedWeeks                                                       Optional[bool]
	NumberOfMonths                                                   int // 0 uses one month; at most 12.
	PagedNavigation                                                  bool
	PreviousPage, NextPage                                           func(Date) Date
	DisableOutsideDays                                               bool
	MonthControls, YearControls                                      Optional[bool]
	ViewControl                                                      Optional[bool]
	ViewControlOptions                                               *ButtonOptions
	YearsPerPage                                                     int // 0 uses 12; at most 120.
	IsMonthDisabled, IsMonthUnavailable                              func(Date) bool
	IsYearDisabled, IsYearUnavailable                                func(Date) bool
	PreviousMonth, NextMonth, PreviousYear, NextYear                 *ButtonOptions
	PreviousMonthIcon, NextMonthIcon, PreviousYearIcon, NextYearIcon *ui.SVG
	Today                                                            Optional[Date]
	OnChange                                                         func(DateSelection)
	OnMonthChange                                                    func(Date)
	OnViewChange                                                     func(CalendarView)
	BuildDay, BuildMonth, BuildYear                                  func(*ui.Context, Theme, Date)
	BuildWeekday                                                     func(*ui.Context, Theme, time.Weekday)
	BuildHeading                                                     func(*ui.Context, Theme, Date, CalendarView)
	Decoration
}
```

### Related types

```go
type DateSelection struct{ Start, End Optional[Date] }

// SelectDate rejects ranges crossing a disabled day; reverse selection is normalized.
func SelectDate(value DateSelection, date Date, o CalendarOptions) (DateSelection, bool)
```

```go
type CalendarState struct {
	Month, Active Date
	View          CalendarView
	Handle        ui.Handle
	// contains filtered or unexported fields
}
```

```go
// Date is a civil Gregorian date; it has no timezone or time of day.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

func DateFromTime(v time.Time) Date

func (d Date) AddDays(n int) Date

func (d Date) AddMonths(n int) Date

func (d Date) Compare(other Date) int

func (d Date) String() string

func (d Date) Valid() bool
```

```go
type CalendarFixedDate uint8

const (
	CalendarNoFixedDate CalendarFixedDate = iota
	CalendarFixedStart
	CalendarFixedEnd
)
```

```go
type CalendarWeekdayFormat uint8

const (
	CalendarWeekdayNarrow CalendarWeekdayFormat = iota
	CalendarWeekdayShort
	CalendarWeekdayLong
)
```

```go
type CalendarView uint8

const (
	CalendarDayView CalendarView = iota
	CalendarMonthView
	CalendarYearView
)
```

Types documented in other references: `ButtonOptions` → [button.md](button.md), `Color` → [theme.md](theme.md), `Decoration` → [theme.md](theme.md), `Optional` → [theme.md](theme.md), `Size` → [theme.md](theme.md), `Theme` → [theme.md](theme.md), `Variant` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Calendar, InputDate, and InputTime

##### Choose a value type

| Type | Represents |
| --- | --- |
| `Date{Year, Month, Day}` | A Gregorian date (years 1–9999) without time zone or time of day |
| `Optional[Date]` | A date that can be empty |
| `DateSelection{Start, End}` | A single date or a range; both ends are Optional[Date] |
| `ClockTime{Hour, Minute, Second}` | A time of day without date or time zone; Hour is 0–23 |

Date has Valid, Compare, AddDays, AddMonths, String, and ParseDate. AddMonths clamps to the last day of a shorter month. `DateFromTime` reads the date in the time's own Location. Your app chooses time zones and handles daylight saving time.

##### Calendar: pick a date by clicking

Calendar binds a `*DateSelection`, and CalendarState holds the displayed month, the active date, the view (day, month, or year), and a Handle. With Range, the user picks a start and an end, in either order. Selecting the same date again deselects it unless PreventDeselect is set (enable it to allow one-day ranges).

ReadOnly allows browsing but not changing the value. OnChange, OnMonthChange, and OnViewChange report user changes only.

| Option | Behavior |
| --- | --- |
| Min / Max / IsDateDisabled | Restrict dates; the keyboard skips disabled dates |
| IsDateUnavailable | Struck through; reachable by keyboard but not a valid range end |
| AllowNonContiguousRanges / IsDateHighlightable | Allow a range to span unavailable dates |
| MaximumDays / FixedDate | Limit a range's length (inclusive); fix its start or end |
| Color / Variant / Size | Primary / Solid / MD by default |
| WeekStart / WeekdayFormat / WeekNumbers | Sunday by default; narrow weekday names; optional week numbers |
| FixedWeeks | Default true, always six weeks |
| NumberOfMonths / PagedNavigation | Up to 12 months, wrapping to fit; paging by the number shown |
| MonthControls / YearControls / ViewControl | Month and year buttons and the heading's view switch, all on by default. Month and year views only navigate |
| Today | Pins today's date for examples and tests |

| Key | Behavior in the day view |
| --- | --- |
| ←→ / ↑↓ | By day / by week, following RTL and skipping disabled dates |
| PageUp / PageDown, with Shift | Previous or next month, or year |
| Home / End | Start and end of the week |
| Enter / Space | Select or deselect the active date |

The views are grids for assistive technology, with the active date as the grid's active descendant; real screen reader output is unverified. Week numbers follow the explicit WeekStart: with Sunday, week 1 contains January 1, otherwise January 4 (ISO weeks with Monday). Nuxt UI derives these from the locale instead.

BuildDay, BuildMonth, BuildYear, BuildWeekday, and BuildHeading customize cell and heading content; keep cells non-interactive and never perform I/O in builders or predicates, which run many times. There is no multi-date model, no separate month or year value, and no other calendar systems.

##### Date and time styles and limits

The date and time inputs support Input's avatar, icons, loading, Highlight, and Clearable. Each segment is a stepper for assistive technology, named by field and unit. Root styles the frame, Editor the segment text, and Segment the placeholder and focus background. Segmented input has no text selection API, Placeholder, Password, MaxLength, or undo. For a time range, combine two InputTimes.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| Calendar | Root, Header, HeadingSlot, Body, GridSlot, GridRowSlot, WeekDaySlot, WeekNumberSlot, Item |

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| Calendar | Primary, Solid, MD. FixedWeeks, MonthControls, YearControls, ViewControl true. NumberOfMonths=1, YearsPerPage=12 |

### Compatibility and known limitations

#### Feature scope › Data and files (excerpt)

| Area | Supported | Not provided, or left to the app |
| --- | --- | --- |
| Calendar | Gregorian dates and ranges, day/month/year views, multi-month layout, range limits | No multi-date selection or separate year-month value. WeekStart defaults to Sunday; week numbers follow it, not locale rules |

### Internationalization

#### Formats and language coverage › Dates and times (excerpt)

Calendar uses MyGo's date formatting. InputDate and InputTime use MyGo's CLDR formats for segment order, separators, and AM/PM text. Digits are always ASCII.

## Complete example

A runnable program. App state lives in `example`, outside the view, and the view only builds UI.

```go
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Value                  nui.DateSelection
	Calendar               nui.CalendarState
	Changes, Months, Views int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	o := nui.CalendarOptions{Label: "Date", WeekStart: time.Monday, NumberOfMonths: 1, Today: nui.Set(nui.Date{Year: 2024, Month: time.February, Day: 15}), OnChange: func(nui.DateSelection) { s.Changes++ }, OnMonthChange: func(nui.Date) { s.Months++ }, OnViewChange: func(nui.CalendarView) { s.Views++ }}

	o.IsDateUnavailable = func(date nui.Date) bool { return date.Day == 20 }

	nui.Calendar(c.Key("calendar"), t, &s.Value, &s.Calendar, o)
	ui.Row(c).Wrap().Gap(8).Children(func() {
		nui.Button(c.Key("reset"), t, "Reset example date", nui.ButtonOptions{Variant: nui.Outline}).KeepFocus().OnClick(func() {
			s.Value = nui.DateSelection{Start: nui.Set(nui.Date{Year: 2024, Month: time.February, Day: 15})}
			s.Calendar.Month = nui.Date{Year: 2024, Month: time.February, Day: 1}
			s.Calendar.View = nui.CalendarDayView
		})
		nui.Button(c.Key("clear"), t, "Clear example date", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { s.Value = nui.DateSelection{} })
	})
	ui.Textf(c, "Date: %s to %s · Changes: %d", s.Value.Start.Value.String(), s.Value.End.Value.String(), s.Changes)
	ui.Textf(c, "Month: %s · Month changes: %d · View changes: %d", s.Calendar.Month, s.Months, s.Views)
}

func main() {
	s := &example{}

	s.Value.Start = nui.Set(nui.Date{Year: 2024, Month: time.February, Day: 15})
	s.Calendar.Month = nui.Date{Year: 2024, Month: time.February, Day: 1}
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "Calendar · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
