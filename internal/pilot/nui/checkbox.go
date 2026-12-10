package nui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// ToggleOptions configure a Checkbox or a Switch. The pilot leaves out the
// card and table variants, Highlight, IndicatorHidden and form fields.
type ToggleOptions struct {
	Label, Description, ErrorMessage        string
	Disabled, Invalid                       bool
	Color                                   Color
	Size                                    Size
	Loading                                 bool // Switch only.
	LoadingIcon, CheckedIcon, UncheckedIcon *ui.SVG
	Indicator                               IndicatorPlacement
	// OnChange runs after the user toggles the value, not when the app sets it.
	OnChange func(bool)
	Decoration
}

type (
	CheckboxOptions = ToggleOptions
	SwitchOptions   = ToggleOptions
)

// ToggleProps is what Checkbox and Switch take: options, or a function
// giving them, which they follow.
type ToggleProps interface {
	ToggleOptions | func() ToggleOptions
}

type IndicatorPlacement uint8

const (
	IndicatorStart IndicatorPlacement = iota
	IndicatorEnd
)

// switchMotion is how long a switch's thumb slides and its track fades.
const switchMotion = 200 * time.Millisecond

var (
	switchSlide = ui.Transition{Pose: true, Animation: ui.Animation{Duration: switchMotion, Ease: ui.EaseOut}}
	switchFade  = ui.Transition{Colors: true, Shadow: true, Animation: ui.Animation{Duration: switchMotion, Ease: ui.EaseOut}}
)

// Checkbox toggles value, a signal the app keeps.
func Checkbox[P ToggleProps](t Theme, value *ui.Signal[bool], props P) ui.Element {
	if value == nil {
		panic("nui: Checkbox requires a value signal")
	}
	return toggle(t, ui.CheckboxBase(value), value, options[ToggleOptions](props), false)
}

// Switch toggles value, a signal the app keeps.
func Switch[P ToggleProps](t Theme, value *ui.Signal[bool], props P) ui.Element {
	if value == nil {
		panic("nui: Switch requires a value signal")
	}
	return toggle(t, ui.SwitchBase(value), value, options[ToggleOptions](props), true)
}

// toggleLook is a check box's or a switch's parts' styles for one theme,
// options, value and focus.
type toggleLook struct {
	root, container, indicator, thumb, icon, label, description s.Attr
	thumbX                                                      float32
}

func resolveToggle(t Tokens, o ToggleOptions, on, focus, isSwitch, rtl bool) toggleLook {
	id := ComponentCheckbox
	if isSwitch {
		id = ComponentSwitch
	}
	invalid := o.Invalid || o.ErrorMessage != ""
	config, l := resolve(t, id, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: o.Size, UI: o.UI}, func(v ComponentTheme, _ state) Styles {
		bg, border := t.Background, t.BorderAccented
		if isSwitch {
			bg = t.Accented
		}
		if on {
			bg = t.color(v.Color)
			border = bg
		}
		if invalid {
			border = t.Error
		}
		indicator := PartStyle{Background: Set(bg), BorderWidth: Set(float32(1)), BorderColor: Set(border), Radius: Set(t.radius(4))}
		if isSwitch {
			indicator.Radius = Set(float32(999))
			if !invalid {
				// Nuxt's switch track border is transparent; only errors draw one.
				indicator.BorderWidth = Set(float32(0))
			}
		}
		if focus {
			ring := v.Color
			if invalid {
				ring = Error
			}
			indicator.ring = Set(t.focusColor(ring))
		}
		font := [5]float32{12, 12, 14, 14, 16}[sizeIndex(v.Size)]
		line := [5]float32{16, 16, 20, 20, 24}[sizeIndex(v.Size)]
		root := PartStyle{Gap: Set(t.spacing(8)), Font: Set(t.Font), FontSize: Set(t.text(font)), LineHeight: Set(line / font)}
		return Styles{
			Root: root, Indicator: indicator,
			Leading:     {Foreground: Set(t.Inverted)},
			Label:       {Foreground: Set(t.Text), Weight: Set(500)},
			Description: {Foreground: Set(t.Muted), FontSize: Set(t.text(font))},
			Thumb:       {Background: Set(t.Background)},
		}
	})
	size := sizeIndex(config.Size)
	box := t.text([5]float32{12, 14, 16, 18, 20}[size])
	line := t.text([5]float32{16, 16, 20, 20, 24}[size])
	container := line
	out := toggleLook{
		root:        s.Of(l.attr(Root), s.MinWidth(0), s.Align(s.Start), s.Reverse(o.Indicator == IndicatorEnd)),
		label:       l.attr(Label),
		description: l.attr(Description),
		icon:        s.Of(s.Width(box-2), s.Height(box-2), s.NoShrink(true), l.attr(Leading)),
	}
	indicator := s.Of(s.Width(box), s.Height(box), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), l.attr(Indicator))
	if isSwitch {
		container = max(line, box+4)
		width := t.text([5]float32{28, 32, 36, 40, 44}[size])
		indicator = s.Of(indicator, s.Width(width), s.Height(box+4))
		if t.fades() {
			indicator = s.Of(indicator, ui.Animate(&switchFade))
		}
		// The thumb rests at the start unchecked and at the end checked,
		// mirrored right to left; it slides in frames that only paint.
		start, end := float32(2), width-box-2
		if rtl {
			start, end = end, start
		}
		out.thumbX = 0
		if on {
			out.thumbX = end - start
		}
		out.thumb = s.Of(s.Position(s.Absolute), s.Top(2), s.Left(start), s.Width(box), s.Height(box), s.Radius(999),
			s.Align(s.Center), s.Justify(s.Center), l.attr(Thumb))
		if t.moves() {
			out.thumb = s.Of(out.thumb, ui.Animate(&switchSlide))
		}
		iconColor := t.Dimmed
		if on {
			iconColor = t.color(config.Color)
		}
		out.icon = s.Of(s.Width(box*10/12), s.Height(box*10/12), s.TextColor(iconColor))
	}
	out.indicator = indicator
	out.container = s.Of(s.Height(container), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
	return out
}

func toggle(t Theme, e ui.Element, value *ui.Signal[bool], opts func() ToggleOptions, isSwitch bool) ui.Element {
	c := ui.Current()
	first := ui.Untrack(opts)
	look := ui.NewMemoFunc(func() toggleLook {
		return resolveToggle(t.Get(), opts(), value.Get(), e.FocusVisible(), isSwitch, c.Direction() == ui.RightToLeft)
	}, nil)
	checkValue := message("checkValue")
	e.FocusRing(false).
		Disabled(func() bool { o := opts(); return o.Disabled || (isSwitch && o.Loading) }).
		Invalid(func() bool { o := opts(); return o.Invalid || o.ErrorMessage != "" }).
		Label(func() string { return opts().Label }).
		Description(func() string { return opts().Description }).
		Error(func() string {
			o := opts()
			if o.ErrorMessage != "" {
				return o.ErrorMessage
			}
			if o.Invalid {
				return checkValue()
			}
			return ""
		}).
		OnChange(func() {
			if fn := opts().OnChange; fn != nil {
				fn(value.Peek())
			}
		}).
		Style(first.slot(Root, func() s.Attr { return look.Get().root }))
	e.Children(func() {
		ui.Box().Style(s.Dynamic(func() s.Attr { return look.Get().container })).Children(func() {
			ui.Box().Style(first.slot(Indicator, func() s.Attr { return look.Get().indicator })).Children(func() {
				if isSwitch {
					switchThumb(t, value, opts, look, first)
				} else {
					checkMark(value, opts, look, first)
				}
			})
		})
		ui.Show(func() bool { o := opts(); return o.Label != "" || o.Description != "" }, func() {
			ui.Column().Style(s.MinWidth(0), s.Grow(1)).Children(func() {
				ui.Show(func() bool { return opts().Label != "" }, func() {
					ui.Text(func() string { return opts().Label }).Style(first.slot(Label, func() s.Attr { return look.Get().label }))
				})
				ui.Show(func() bool { return opts().Description != "" }, func() {
					ui.Text(func() string { return opts().Description }).Style(first.slot(Description, func() s.Attr { return look.Get().description }))
				})
			})
		})
	})
	return e
}

// checkMark shows the checked icon while value is true.
func checkMark(value *ui.Signal[bool], opts func() ToggleOptions, look *ui.Memo[toggleLook], first ToggleOptions) {
	ui.DynamicOn(func() *ui.SVG {
		if !value.Get() {
			return nil
		}
		if icon := opts().CheckedIcon; icon != nil {
			return icon
		}
		return lucide.Check()
	}, func(icon *ui.SVG) {
		if icon != nil {
			ui.Icon(icon).Style(first.slot(Leading, func() s.Attr { return look.Get().icon }))
		}
	})
}

// switchThumb is the switch's thumb, which slides to the end while value is
// true, with its icon: the loading icon while loading.
func switchThumb(t Theme, value *ui.Signal[bool], opts func() ToggleOptions, look *ui.Memo[toggleLook], first ToggleOptions) {
	thumb := ui.Box().Style(first.slot(Thumb, func() s.Attr { return look.Get().thumb }), s.X(func() float32 { return look.Get().thumbX }))
	thumb.Children(func() {
		ui.DynamicOn(func() iconPart {
			o := opts()
			if o.Loading {
				icon := o.LoadingIcon
				if icon == nil {
					icon = lucide.LoaderCircle()
				}
				tk := t.Get()
				return iconPart{icon: icon, spin: true, animated: tk.fades(), period: tk.Motion.Spin, visible: true}
			}
			icon := o.UncheckedIcon
			if value.Get() {
				icon = o.CheckedIcon
			}
			return iconPart{icon: icon, visible: icon != nil}
		}, func(p iconPart) {
			if p.visible {
				buttonIcon(p).Style(s.Dynamic(func() s.Attr { return look.Get().icon }))
			}
		})
	})
}
