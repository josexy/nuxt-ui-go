<!-- Generated from the nuxt-ui-go source. DO NOT EDIT. -->

# InputTime

Edit hours, minutes, and seconds by segment in 12- or 24-hour format.

- Category: Forms and data
- Version: nuxt-ui-go v0.2.0 (MyGo v0.10.0)
- Functions: `InputTime`
- Types: `InputTimeOptions`
- Theme key: `nui.ComponentInputTime` (for `Theme.WithComponent`)
- Sections: Usage · Things to know · API · Documentation excerpts · Complete example

## Usage

Bind `Optional[ClockTime]` and `TimeInputState`. Unset `TwelveHour` follows the locale hour cycle (`false` forces 24-hour). `Granularity` picks hour, minute, or second precision (otherwise follows `Seconds`).

## Things to know

- Out-of-range (`Min`/`Max` are inclusive) or unavailable edits stay as drafts without replacing the valid value; bounds compare the full time including hidden units.
- Represents a single time of day without date, milliseconds, or time zone; combine two `InputTime` controls for a range.

## API

```go
func InputTime(c *ui.Context, t Theme, value *Optional[ClockTime], s *TimeInputState, o InputTimeOptions) ui.Element
```

### InputTimeOptions

```go
type InputTimeOptions struct {
	InputOptions
	// TwelveHour defaults to the locale and the user's regional hour cycle.
	TwelveHour Optional[bool]
	Seconds    bool
	// Granularity overrides Seconds when set. Hidden units retain their value.
	Granularity       TimeGranularity
	Min, Max          Optional[ClockTime]
	PlaceholderValue  Optional[ClockTime]
	Step              TimeStep
	StepSnapping      bool
	IsTimeUnavailable func(ClockTime) bool
	OnValueChange     func(Optional[ClockTime])
}
```

### Related types

```go
// ClockTime is a wall-clock value, not an instant. Conversion to a timezone is application-owned.
type ClockTime struct{ Hour, Minute, Second int }

func (v ClockTime) String() string

func (v ClockTime) Valid() bool
```

```go
type TimeInputState struct {
	Text, Error string
	// contains filtered or unexported fields
}
```

```go
type TimeGranularity uint8

const (
	TimeGranularityDefault TimeGranularity = iota
	TimeHour
	TimeMinute
	TimeSecond
)
```

```go
// TimeStep configures segment cycling. Zero uses one; negative steps are invalid.
type TimeStep struct{ Hour, Minute, Second int }
```

Types documented in other references: `InputOptions` → [input.md](input.md), `Optional` → [theme.md](theme.md), `Theme` → [theme.md](theme.md).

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

##### InputTime: type a time

InputTime binds an `*Optional[ClockTime]` with a TimeInputState. TwelveHour follows the locale unless set; in 12-hour mode, crossing noon or midnight updates AM/PM, and A or P selects it directly. Granularity is TimeHour, TimeMinute (default), or TimeSecond (also via `Seconds: true`); changing it keeps hidden units.

TimeStep sets a step per unit. With StepSnapping, leaving a segment rounds it to the nearest step. Min and Max are inclusive bounds on the full time; ranges across midnight are not supported, and IsTimeUnavailable rejects specific times. Text and paste use `HH` or `HH:MM[:SS]`, with ` AM`/` PM` in 12-hour mode; localized AM/PM words are not parsed.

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

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type example struct {
	Value           nui.Optional[nui.ClockTime]
	Time            nui.TimeInputState
	Changes, Clears int
}

func (s *example) view(c *ui.Context, t nui.Theme) {
	var avatar *nui.AvatarOptions

	avatar = &nui.AvatarOptions{Text: "Ada"}

	var minimum, maximum nui.Optional[nui.ClockTime]

	o := nui.InputTimeOptions{Min: minimum, Max: maximum, InputOptions: nui.InputOptions{Avatar: avatar, Label: "Time", LoadingTrailing: true, Clearable: true, OnClear: func() { s.Clears++ }}, Granularity: nui.TimeGranularityDefault, Step: nui.TimeStep{Minute: 5}, StepSnapping: true, OnValueChange: func(nui.Optional[nui.ClockTime]) { s.Changes++ }}
	nui.InputTime(c.Key("time"), t, &s.Value, &s.Time, o)
	ui.Textf(c, "Time: %s · Set: %t · Changes: %d · Clears: %d", s.Value.Value.String(), s.Value.Set, s.Changes, s.Clears)
	ui.Textf(c, "Draft: %s · Error: %s", s.Time.Text, s.Time.Error)
}

func main() {
	s := &example{}

	s.Value = nui.Set(nui.ClockTime{Hour: 11, Minute: 55, Second: 42})
	palettes := nui.DefaultPalettes()
	palettes.Primary, _ = nui.PaletteByName("green")
	palettes.Neutral, _ = nui.PaletteByName("slate")
	config := nui.AppConfig{Mode: nui.LightMode, Light: nui.NewTheme(false, palettes), Dark: nui.NewTheme(true, palettes)}
	mygo.App.SetLanguages(nui.SupportedLocales()...)
	mygo.App.WhenReady(func() {
		mygo.App.SetLocale("en")
		mygo.NewWindow(mygo.WindowOptions{Title: "InputTime · NuxtUI Go", Width: 760, Height: 560, Content: ui.View(func(c *ui.Context) {
			t := nui.App(c, config)
			ui.Column(c).Fill().Padding(24).Gap(16).Children(func() { s.view(c, t) })
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
