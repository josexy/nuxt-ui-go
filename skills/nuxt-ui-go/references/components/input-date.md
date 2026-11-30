<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputDate

Edit year, month, and day segments directly or pick from a popup calendar.

- Category: Forms and data
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `InputDate`, `InputDateRange`
- Types: `InputDateOptions`
- Theme key: `nui.ComponentInputDate` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind `Optional[Date]` + `DateInputState` for a single date, or `DateSelection` + `DateRangeInputState` for a range. Incomplete or rejected drafts keep the last valid value. Use `OnValueChange` for single dates and `OnRangeChange` for ranges.

## Things to know

- `ShowCalendar` defaults to `false` and `HideCalendar` takes precedence; `Calendar` bounds and predicates also govern segment edits.
- `PlaceholderValue` seeds empty segments when stepping; string `Placeholder`, `Password`, and `MaxLength` do not apply.
- Represents Gregorian calendar dates only, without time of day or time zone.

## API

```go
func InputDate(c *ui.Context, t Theme, value *Optional[Date], s *DateInputState, o InputDateOptions) ui.Element

func InputDateRange(c *ui.Context, t Theme, value *DateSelection, s *DateRangeInputState, o InputDateOptions) ui.Element
```

### InputDateOptions

```go
type InputDateOptions struct {
	InputOptions
	Step             DateStep
	PlaceholderValue Optional[Date]
	SeparatorIcon    *ui.SVG
	BuildSeparator   func(*ui.Context, Theme)
	// ShowCalendar adds a calendar button and popup. The default is a date field.
	ShowCalendar bool
	// HideCalendar overrides ShowCalendar; retained for existing callers.
	HideCalendar  bool
	Calendar      CalendarOptions
	OnValueChange func(Optional[Date])
	OnRangeChange func(DateSelection)
}
```

### Related types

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
type DateInputState struct {
	// Text is the canonical ISO draft (or rejected pasted text), independent
	// of the locale's visual segment order. Incomplete drafts retain the value.
	Text, Error string
	Calendar    CalendarState
	Open        bool
}
```

```go
type DateSelection struct{ Start, End Optional[Date] }

// SelectDate rejects ranges crossing a disabled day; reverse selection is normalized.
func SelectDate(value DateSelection, date Date, o CalendarOptions) (DateSelection, bool)
```

```go
// DateRangeInputState owns two segmented endpoints and an optional shared calendar.
type DateRangeInputState struct {
	Start, End DateInputState
	Calendar   CalendarState
	Open       bool
}
```

```go
// DateStep configures segment cycling. Zero uses one; negative steps are invalid.
type DateStep struct{ Year, Month, Day int }
```

```go
type CalendarState struct {
	Month, Active Date
	View          CalendarView
	Handle        ui.Handle
	// contains filtered or unexported fields
}
```

Types documented in other references: `CalendarOptions` → [calendar.md](calendar.md), `InputOptions` → [input.md](input.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

## Documentation excerpts

From the library documentation. Links point to other component references in this folder.

### Forms, dates, and data components

#### Lifecycle and themes (excerpt)

InputNumber, InputDate, and InputTime share Input's sizes, variants, colors, read-only and disabled states, icons, and error settings. Styles are listed in the style part index.

#### Calendar, InputDate, and InputTime

##### Choose a value type

| Type | Represents |
| --- | --- |
| `Date{Year, Month, Day}` | A Gregorian date (years 1–9999) without time zone or time of day |
| `Optional[Date]` | A date that can be empty |
| `DateSelection{Start, End}` | A single date or a range; both ends are Optional[Date] |
| `ClockTime{Hour, Minute, Second}` | A time of day without date or time zone; Hour is 0–23 |

Date has Valid, Compare, AddDays, AddMonths, String, and ParseDate. AddMonths clamps to the last day of a shorter month. `DateFromTime` reads the date in the time's own Location. Your app chooses time zones and handles daylight saving time.

##### InputDate: type a date

InputDate binds an `*Optional[Date]` with a DateInputState. Segment order and separators follow the window's locale. PlaceholderValue sets the reference date for the first adjustment of an empty segment.

| Action | Behavior |
| --- | --- |
| ←→, Tab / Shift+Tab | Move between segments (arrows follow RTL) |
| Digits | Fill the segment and move on; years take four digits |
| ↑↓, Home / End | Step by DateStep, or go to the segment's limits, without carrying into neighbors |
| Backspace / Delete | Clear the segment |
| Ctrl/Cmd+C/X/V | Copy, cut, or paste the date; paste accepts ISO or locale-ordered dates |

Calendar.Min/Max and the date predicates restrict typing as well as the calendar. An invalid value keeps the last valid one and shows an error; the value is cleared only when every segment is empty. OnChange reports the draft and OnValueChange the valid value; app assignments are silent. `ShowCalendar` adds a calendar button and popover that closes after a choice.

##### InputDateRange: type a start and end date

InputDateRange binds a `*DateSelection` with a DateRangeInputState. Both ends share one frame, and range rules such as MaximumDays apply to typing. Moving the start past the end clears the end. OnRangeChange reports each range change once, and Clearable clears both ends with one notification. Inside one FormField, an error focuses the start date; for separate errors per end, use two InputDates.

##### Date and time styles and limits

The date and time inputs support Input's avatar, icons, loading, Highlight, and Clearable. Each segment is a stepper for assistive technology, named by field and unit. Root styles the frame, Editor the segment text, and Segment the placeholder and focus background. Segmented input has no text selection API, Placeholder, Password, MaxLength, or undo. For a time range, combine two InputTimes.

#### Style part index (excerpt)

| Component | Parts |
| --- | --- |
| InputDate / InputDateRange / InputTime | Root, Editor, Segment, Leading, Trailing; the range also has SeparatorSlot |

### Options and defaults

#### Unset, zero, and default values › Frequently checked defaults (excerpt)

| Component | Defaults |
| --- | --- |
| InputDate / InputTime | ShowCalendar=false / clock from the locale, minute granularity. Step fields treat 0 as 1 |

### Compatibility and known limitations

#### Canceling IME composition (excerpt)

Numeric PinInput, InputNumber, InputDate, and InputTime do not enable IME.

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
	Value                         nui.Optional[nui.Date]
	Date                          nui.DateInputState
	Range                         nui.DateSelection
	RangeInput                    nui.DateRangeInputState
	Changes, RangeChanges, Clears int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var avatar *nui.AvatarOptions

	avatar = &nui.AvatarOptions{Text: "Ada"}

	calendar := nui.CalendarOptions{}

	o := nui.InputDateOptions{InputOptions: nui.InputOptions{Avatar: avatar, Label: "Date", LoadingTrailing: true, Clearable: true, OnClear: func() { s.Clears++ }}, Calendar: calendar, Step: nui.DateStep{Day: 1}, OnValueChange: func(nui.Optional[nui.Date]) { s.Changes++ }}
	r := nui.InputDateOptions{InputOptions: nui.InputOptions{Avatar: avatar, Label: "Date range", LoadingTrailing: true, Clearable: true, OnClear: func() { s.Clears++ }}, Calendar: calendar, Step: nui.DateStep{Day: 1}, OnRangeChange: func(nui.DateSelection) { s.RangeChanges++ }}
	nui.InputDate(c.Key("date"), t, &s.Value, &s.Date, o)
	nui.InputDateRange(c.Key("range"), t, &s.Range, &s.RangeInput, r)
	ui.Textf(c, "Date: %s · Changes: %d", s.Value.Value.String(), s.Changes)
	ui.Textf(c, "Range: %s to %s · Changes: %d · Clears: %d", s.Range.Start.Value.String(), s.Range.End.Value.String(), s.RangeChanges, s.Clears)
}

func main() {
	s := &example{}

	s.Value = nui.Set(nui.Date{Year: 2024, Month: time.February, Day: 15})
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputDate · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
