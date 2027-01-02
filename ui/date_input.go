package nui

import (
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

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
type InputDateProps interface {
	InputDateOptions | func() InputDateOptions
}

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
type InputDateRangeProps interface {
	InputDateRangeOptions | func() InputDateRangeOptions
}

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
type InputTimeProps interface {
	InputTimeOptions | func() InputTimeOptions
}

// nativeDateField styles a native compound control without replacing its
// handlers or children. The native control owns focus and keyboard behavior.
func nativeDateField(t Theme, e ui.Element, id Component, opts func() InputOptions, draft func() string) {
	c := ui.Current()
	check := message("checkValue")
	errorText := func() string {
		o := opts()
		if err := inheritedFieldError(t, o.ErrorMessage); err != "" {
			return err
		}
		if o.Invalid {
			return check()
		}
		return ""
	}
	name := func() string {
		if label := opts().Label; label != "" {
			return label
		}
		if id == ComponentInputTime {
			if field := t.inScope().field; field != nil {
				return field.opts().Label
			}
		}
		return ""
	}
	e.Label(name).Disabled(func() bool { return opts().Disabled }).Error(errorText)
	if control := bindField(t, e, name); control != nil {
		control.edit = func() formEdit {
			o := opts()
			edit := formEdit{draft: draft(), error: o.ErrorMessage}
			if edit.error == "" && o.Invalid {
				edit.error, edit.key = check(), "checkValue"
			}
			return edit
		}
	}
	f := textField{t: t, e: e, id: id}
	focus := e.FocusWithin
	if id == ComponentInputDate {
		focus = e.FocusVisible
	}
	e.Style(partStyle(t, id, Root, func() Slots { return opts().Slots }, func() (look, s.Attr) {
		tk := t.Get()
		l := f.look(tk, opts(), focus(), false, c.Direction() == ui.RightToLeft)
		l.root.extraStates = append(l.root.extraStates, s.Disabled)
		extra := s.Attr{}
		if id == ComponentInputDate {
			extra = s.Of(s.Justify(s.SpaceBetween), s.MinWidth(150), s.Gap(l.m.Gap))
		}
		return l.root, s.Of(extra, s.BorderWidth(0), s.PaddingStart(l.start), s.PaddingEnd(l.end), s.AlignSelf(s.Start), s.Disabled(s.Opacity(.5)), tk.fadeColors())
	}))
}

// InputDate chooses a required date through a native calendar, without date
// segments. Application writes never call OnValueChange.
func InputDate[P InputDateProps](t Theme, value *ui.Signal[time.Time], props P) ui.Element {
	if value == nil {
		panic("nui: InputDate requires a date signal")
	}
	all := options[InputDateOptions](props)
	opts := func() InputOptions {
		o := all()
		return InputOptions{Label: o.Label, ErrorMessage: o.ErrorMessage, Disabled: o.Disabled, Invalid: o.Invalid, Highlight: o.Highlight, Color: o.Color, Variant: o.Variant, Size: o.Size, Decoration: o.Decoration}
	}
	c := ui.Current()
	text := func() string {
		return i18n.FormatDate(c.Region().Get().FormatLocale(c.Locale()), value.Get(), i18n.DateOptions{Skeleton: "yMd"})
	}
	inner := t.withScope(func(sc *scope) { sc.field = nil })
	return datePopup(t, opts, text, func() string { return value.Get().Format(time.RFC3339Nano) }, func(close func()) ui.Element {
		cal := Calendar(inner, value, func() CalendarOptions {
			return CalendarOptions{Color: configure(t.Get(), ComponentInputDate, ComponentTheme{Color: Primary}, ComponentTheme{Color: opts().Color}).Color, OnChange: func(v time.Time) {
				if fn := ui.Untrack(all).OnValueChange; fn != nil {
					fn(v)
				}
			}}
		})
		cal.OnChoose(func(time.Time) { close() })
		return cal.Element
	})
}

// InputDateRange chooses a native range. A first choice starts a preview;
// the second closes the popup and reports any change. An empty range shows a prompt.
func InputDateRange[P InputDateRangeProps](t Theme, value *ui.Signal[ui.DateRange], props P) ui.Element {
	if value == nil {
		panic("nui: InputDateRange requires a range signal")
	}
	all := options[InputDateRangeOptions](props)
	opts := func() InputOptions {
		o := all()
		return InputOptions{Label: o.Label, ErrorMessage: o.ErrorMessage, Disabled: o.Disabled, Invalid: o.Invalid, Highlight: o.Highlight, Color: o.Color, Variant: o.Variant, Size: o.Size, Decoration: o.Decoration}
	}
	c := ui.Current()
	empty := message("chooseDates")
	text := func() string {
		r := value.Get()
		if r.IsZero() {
			return empty()
		}
		a, b := r.Start, r.End
		if a.IsZero() {
			a = b
		}
		if b.IsZero() {
			b = a
		}
		if a.Format("20060102") > b.Format("20060102") {
			a, b = b, a
		}
		return i18n.FormatDateRange(c.Region().Get().FormatLocale(c.Locale()), a, b, i18n.DateOptions{Skeleton: "yMd"})
	}
	inner := t.withScope(func(sc *scope) { sc.field = nil })
	return datePopup(t, opts, text, func() string {
		r := value.Get()
		if r.IsZero() {
			return ""
		}
		return r.Start.Format(time.RFC3339Nano) + "/" + r.End.Format(time.RFC3339Nano)
	}, func(close func()) ui.Element {
		cal := RangeCalendar(inner, value, func() RangeCalendarOptions {
			return RangeCalendarOptions{Color: configure(t.Get(), ComponentInputDate, ComponentTheme{Color: Primary}, ComponentTheme{Color: opts().Color}).Color, OnChange: func(v ui.DateRange) {
				if fn := ui.Untrack(all).OnValueChange; fn != nil {
					fn(v)
				}
			}}
		})
		cal.OnChoose(func(ui.DateRange) { close() })
		return cal.Element
	})
}

func datePopup(t Theme, opts func() InputOptions, text, draft func() string, content func(func()) ui.Element) ui.Element {
	open := ui.NewSignal(false)
	e := ui.ButtonBase().Role(ui.RolePopUpButton).FocusRing(false).Value(func() string {
		if draft() == "" {
			return ""
		}
		return text()
	})
	nativeDateField(t, e, ComponentInputDate, opts, draft)
	e.Children(func() {
		ui.Text(text).Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
			if draft() == "" {
				return s.TextColor(t.Get().Dimmed)
			}
			return s.Attr{}
		}))
		ui.Icon(lucide.Calendar()).Role(ui.RoleNone).Style(t.Style(func(tk Tokens) s.Attr {
			return s.Of(s.Width(tk.text(16)), s.Height(tk.text(16)), s.TextColor(tk.Dimmed), s.NoShrink(true))
		}))
	})
	focusOnKeys(e, ui.KeyEnter, ui.KeySpace).OnClick(func() { open.Set(!open.Peek()) })
	e.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && k.Key == ui.KeyDown {
			showKeyboardFocus(e)
			open.Set(true)
			return true
		}
		return false
	})
	// Sharing the field flag also closes a popup when Form loading disables it.
	Popover(t, e, open, func() PopoverOptions { return PopoverOptions{Disabled: opts().Disabled} }, func() {
		keyboard := ui.Untrack(e.FocusVisible)
		cal := content(func() { open.Set(false) })
		focusOnKeys(cal, ui.KeyEscape)
		if !keyboard {
			// The popup takes real focus even on click. Restore the native
			// outline on the first key or the next visit via Tab.
			restoreNativeRing(cal)
			cal.FocusRing(false)
		}
		cal.Focus()
	})
	return e
}

// InputTime uses native hour/minute segments and the numeric touch keyboard.
// ReadOnly, empty values, clipboard editing and text IME are not supported.
func InputTime[P InputTimeProps](t Theme, value *ui.Signal[time.Time], props P) ui.Element {
	if value == nil {
		panic("nui: InputTime requires a time signal")
	}
	all := options[InputTimeOptions](props)
	opts := func() InputOptions {
		o := all()
		return InputOptions{Label: o.Label, ErrorMessage: o.ErrorMessage, Disabled: o.Disabled, Invalid: o.Invalid, Highlight: o.Highlight, Color: o.Color, Variant: o.Variant, Size: o.Size, Decoration: o.Decoration}
	}
	color := func() Color {
		return configure(t.Get(), ComponentInputTime, ComponentTheme{Color: Primary}, ComponentTheme{Color: opts().Color}).Color
	}
	var e ui.Element
	ui.Themed(dateTheme(t, color)).Style(s.Background(s.Transparent)).Children(func() {
		e = ui.TimeInput(value).Element
		nativeDateField(t, e, ComponentInputTime, opts, func() string { return value.Get().Format(time.RFC3339Nano) })
		e.OnChange(func() {
			if fn := ui.Untrack(all).OnValueChange; fn != nil {
				fn(value.Peek())
			}
		})
	})
	return e
}
