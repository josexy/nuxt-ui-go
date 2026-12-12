package nui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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
type CalendarProps interface {
	CalendarOptions | func() CalendarOptions
}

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
type RangeCalendarProps interface {
	RangeCalendarOptions | func() RangeCalendarOptions
}

// dateTheme scopes native palette changes to this control.
func dateTheme(t Theme, color func() Color) *ui.Memo[*ui.Theme] {
	return ui.NewMemoFunc(func() *ui.Theme {
		tk := t.Get()
		n := tk.Native()
		n.Accent = fieldColor(tk, color())
		n.Focus = tk.focusColor(color())
		n.Selection = n.Accent.Alpha(.20)
		return n
	}, nil)
}

func calendarLook(t Theme, scope, e ui.Element, opts func() CalendarOptions, draft func() string) {
	fallback := message("calendar")
	name := func() string {
		if label := opts().Label; label != "" {
			return label
		}
		if t.inScope().field != nil {
			return ""
		}
		return fallback()
	}
	gridKeyboardFocus(e)
	monthFocus := childKeyboardFocus(scope, e, ui.KeySpace, ui.KeyEnter)
	e.Label(name).Disabled(func() bool { return opts().Disabled })
	e.Error(func() string { return inheritedFieldError(t, "") })
	if control := bindField(t, e, name); control != nil {
		control.edit = func() formEdit { return formEdit{draft: draft()} }
	}
	e.Style(partStyle(t, ComponentCalendar, Root, func() Slots { return opts().Slots }, func() (look, s.Attr) {
		tk, o := t.Get(), opts()
		v := configure(tk, ComponentCalendar, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: t.sizeIn(o.Size)})
		m := buttonMetrics(tk, v.Size)
		p := part{Font: Set(tk.Font), FontSize: Set(m.Font), Foreground: Set(tk.Text), Radius: Set(tk.radius(6))}
		if monthFocus() {
			p.ring = Set(tk.focusColor(v.Color))
		}
		return look{base: p, extraStates: []func(...s.Attr) s.Attr{s.Disabled}}, s.Of(s.AlignSelf(s.Start), s.Disabled(s.Opacity(.5)))
	}))
}

// Calendar browses with the native cursor and chooses with a click, Enter
// or Space. App assignments follow silently. Dates retain their time of day
// and location; business limits belong to application/Form validation.
func Calendar[P CalendarProps](t Theme, value *ui.Signal[time.Time], props P) *ui.CalendarElement {
	if value == nil {
		panic("nui: Calendar requires a date signal")
	}
	opts := options[CalendarOptions](props)
	color := func() Color {
		return configure(t.Get(), ComponentCalendar, ComponentTheme{Color: Primary}, ComponentTheme{Color: opts().Color}).Color
	}
	var e *ui.CalendarElement
	scope := ui.Themed(dateTheme(t, color)).Style(s.Background(s.Transparent))
	scope.Children(func() {
		e = ui.Calendar(value).Browse()
		calendarLook(t, scope, e.Element, opts, func() string { return value.Get().Format(time.RFC3339Nano) })
		e.OnChange(func() {
			if fn := ui.Untrack(opts).OnChange; fn != nil {
				fn(value.Peek())
			}
		})
	})
	return e
}

// RangeCalendar chooses a native range in either direction. Escape cancels
// an unfinished choice. An empty range is ui.DateRange{}.
func RangeCalendar[P RangeCalendarProps](t Theme, value *ui.Signal[ui.DateRange], props P) *ui.RangeCalendarElement {
	if value == nil {
		panic("nui: RangeCalendar requires a range signal")
	}
	opts := options[RangeCalendarOptions](props)
	base := func() CalendarOptions {
		o := opts()
		return CalendarOptions{Label: o.Label, Disabled: o.Disabled, Color: o.Color, Size: o.Size, Decoration: o.Decoration}
	}
	color := func() Color {
		return configure(t.Get(), ComponentCalendar, ComponentTheme{Color: Primary}, ComponentTheme{Color: opts().Color}).Color
	}
	var e *ui.RangeCalendarElement
	scope := ui.Themed(dateTheme(t, color)).Style(s.Background(s.Transparent))
	scope.Children(func() {
		e = ui.RangeCalendar(value)
		// Months writes a native signal, even for a constant configuration.
		months := ui.NewMemo(func() int {
			n := opts().Months
			if n < 0 || n > 3 {
				panic("nui: range calendar supports one to three months")
			}
			return max(1, n)
		})
		ui.Watch(months.Get, func(n, _ int) { e.Months(n) })
		calendarLook(t, scope, e.Element, base, func() string {
			r := value.Get()
			return r.Start.Format(time.RFC3339Nano) + "/" + r.End.Format(time.RFC3339Nano)
		})
		e.OnChange(func() {
			if fn := ui.Untrack(opts).OnChange; fn != nil {
				fn(value.Peek())
			}
		})
	})
	return e
}
