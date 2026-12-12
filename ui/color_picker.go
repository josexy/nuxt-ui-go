package nui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorPickerOptions configure the native color panel and nui RGBA fields.
type ColorPickerOptions struct {
	Label    string
	Disabled bool
	Size     Size
	// Throttle limits notifications, not value updates. Unset uses 50ms;
	// explicit zero reports every effective change. Unmount drops pending work.
	Throttle Optional[time.Duration]
	OnChange func(s.Color)
	Decoration
}
type ColorPickerProps interface {
	ColorPickerOptions | func() ColorPickerOptions
}

type colorPickerUpdate struct {
	value              s.Color
	disabled, callback bool
	delay              time.Duration
}

func colorRGB(v s.Color) s.Color {
	if v.Themed() {
		panic("nui: ColorPicker requires concrete colors, not palette tokens")
	}
	return s.RGBA(v.R, v.G, v.B, float32(v.A)/255)
}

func colorHex(v s.Color) string { return fmt.Sprintf("#%02X%02X%02X%02X", v.R, v.G, v.B, v.A) }

// ColorPicker combines the native SV, hue/opacity, HEX and swatch controls
// with RGBA number fields. Values are concrete colors, not palette tokens.
// Native internal geometry remains native; Size adjusts width and text.
func ColorPicker[P ColorPickerProps](t Theme, value *ui.Signal[s.Color], props P) ui.Element {
	if value == nil {
		panic("nui: ColorPicker requires a color signal")
	}
	raw := options[ColorPickerOptions](props)
	opts := func() ColorPickerOptions {
		o := raw()
		if o.Throttle.Set && o.Throttle.Value < 0 {
			panic("nui: ColorPicker throttle must be non-negative")
		}
		return o
	}
	c := ui.Current()
	// The native HEX observer canonicalizes non-sRGB and unset colors. Give it
	// a display value so application assignments keep their exact model and
	// never become native user-change notifications.
	nativeValue := ui.NewSignal(colorRGB(value.Peek()))
	ui.Watch(value.Get, func(v, _ s.Color) { nativeValue.Set(colorRGB(v)) })
	size := func() Size {
		return configure(t.Get(), ComponentColorPicker, ComponentTheme{Size: MD}, ComponentTheme{Size: t.sizeIn(opts().Size)}).Size
	}
	label := func() string {
		if name := opts().Label; name != "" {
			return name
		}
		if f := t.inScope().field; f != nil {
			return f.opts().Label
		}
		return ""
	}
	disabled := func() bool { return opts().Disabled || t.disabledIn() }
	native := ui.NewMemoFunc(func() *ui.Theme {
		tk := t.Get()
		n := tk.Native()
		n.FontSize = buttonMetrics(tk, size()).Font
		return n
	}, nil)
	root := ui.Themed(native).Role(ui.RoleGroup).Label(label).Value(func() string { return colorHex(value.Get()) }).Disabled(func() bool { return opts().Disabled })
	errorText := func() string { return inheritedFieldError(t, "") }
	root.Error(errorText)
	var channelEdits [4]func() formEdit
	var editors [4]ui.Element
	if control := bindField(t, root, label); control != nil {
		control.focusTarget = func() ui.Element {
			for i, read := range channelEdits {
				if ui.Untrack(read).error != "" {
					return editors[i]
				}
			}
			return editors[0]
		}
		control.edit = func() formEdit {
			v := formEdit{draft: colorHex(value.Get())}
			for _, read := range channelEdits {
				if read != nil {
					channel := read()
					v.draft += strconv.Quote(channel.draft)
					if v.error == "" {
						v.error, v.key = channel.error, channel.key
					}
				}
			}
			return v
		}
	}
	channelsTheme := t.withScope(func(sc *scope) { sc.field = nil; sc.group = nil })
	slots := func() Slots { return opts().Slots }
	root.Style(partStyle(t, ComponentColorPicker, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		width := tk.spacing(tk.text([5]float32{152, 160, 168, 176, 184}[sizeIndex(size())]))
		return look{base: part{Background: Set(s.Transparent), Gap: Set(tk.spacing(10))}, extraStates: []func(...s.Attr) s.Attr{s.Disabled}}, s.Of(s.MinWidth(0), s.Width(width), s.MaxWidth(s.Percent(100)), s.AlignSelf(s.Start), s.Disabled(s.Opacity(.5)))
	}))

	seen, notified := value.Peek(), value.Peek()
	var last time.Time
	var cancel func()
	pending, closed := false, false
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		pending = false
	}
	reset := func(v s.Color) { stop(); seen, notified = v, v }
	emit := func() {
		stop()
		v := value.Peek()
		if closed || ui.Untrack(disabled) || v != seen {
			return
		}
		fn := ui.Untrack(opts).OnChange
		if fn == nil || v == notified {
			return
		}
		notified, last = v, c.Now()
		fn(v)
		if next := value.Peek(); next != v {
			reset(next)
		}
	}
	schedule := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		delay := valueOr(ui.Untrack(opts).Throttle, 50*time.Millisecond)
		remaining := delay - c.Now().Sub(last)
		if last.IsZero() || remaining <= 0 {
			emit()
			return
		}
		pending = true
		cancel = c.After(remaining, emit)
	}
	notify := func() {
		if closed || ui.Untrack(disabled) {
			return
		}
		seen = value.Peek()
		if seen == notified || ui.Untrack(opts).OnChange == nil {
			stop()
			return
		}
		pending = true
		schedule()
	}
	ui.Watch(func() colorPickerUpdate {
		o := opts()
		return colorPickerUpdate{value.Get(), disabled(), o.OnChange != nil, valueOr(o.Throttle, 50*time.Millisecond)}
	}, func(next, _ colorPickerUpdate) {
		if next.value != seen || next.disabled || !next.callback {
			reset(next.value)
		} else if pending {
			schedule()
		}
	})
	ui.OnCleanup(func() { closed = true; stop() })

	initial := value.Peek()
	bytes := func(v s.Color) [4]uint8 { return [4]uint8{v.R, v.G, v.B, v.A} }
	var channels [4]*ui.Signal[float64]
	for i, n := range bytes(initial) {
		channels[i] = ui.NewSignal(float64(n))
	}
	channelsSeen := initial
	ui.Watch(value.Get, func(v, _ s.Color) {
		channelsSeen = v
		for i, n := range bytes(v) {
			channels[i].Set(float64(n))
		}
	})
	setChannel := func(i int, n float64) {
		before := value.Peek()
		parts := bytes(before)
		next := uint8(n)
		if parts[i] == next {
			return
		}
		parts[i] = next
		// A channel edit produces sRGB, without retaining stale wide-gamut data.
		value.Set(s.RGBA(parts[0], parts[1], parts[2], float32(parts[3])/255))
	}
	root.Children(func() {
		ui.Column().Direction(ui.LeftToRight).Style(s.Width(s.Fill)).Children(func() {
			panel := ui.ColorPicker(nativeValue).OnChange(func() {
				next := nativeValue.Peek()
				if next == colorRGB(value.Peek()) {
					return
				}
				value.Set(next)
				notify()
			})
			keyboard := childKeyboardFocus(panel, panel, ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeySpace, ui.KeyEnter)
			panel.Style(partStyle(t, ComponentColorPicker, Panel, slots, func() (look, s.Attr) {
				p := part{}
				if keyboard() {
					p.ring = Set(t.Get().focusColor(Primary))
				}
				return look{base: p}, s.Width(s.Fill)
			}))
		})
		body := ui.Column().Style(partStyle(t, ComponentColorPicker, Body, slots, func() (look, s.Attr) { return look{base: part{Gap: Set(t.Get().spacing(6))}}, s.MinWidth(0) }))
		body.Children(func() {
			for i, unit := range []string{"R", "G", "B", "A"} {
				row := ui.Row().Style(partStyle(t, ComponentColorPicker, Item, slots, func() (look, s.Attr) {
					return look{base: part{Gap: Set(t.Get().spacing(8))}}, s.Of(s.MinWidth(0), s.Align(s.Center))
				}))
				row.Children(func() {
					ui.Text(unit).Style(partStyle(t, ComponentColorPicker, Label, slots, func() (look, s.Attr) {
						tk := t.Get()
						return look{base: part{Foreground: Set(tk.Text), FontSize: Set(buttonMetrics(tk, size()).Font)}}, s.Of(s.Width(tk.text(18)), s.NoShrink(true))
					}))
					editor, edit := inputNumber(channelsTheme, channels[i], func() InputNumberOptions {
						return InputNumberOptions{Label: strings.TrimSpace(label() + " " + unit), Size: size(), Min: Set(0.0), Max: Set(255.0), Step: 1, OnValueChange: func(v Optional[float64]) {
							if v.Set {
								before := value.Peek()
								setChannel(i, v.Value)
								if value.Peek() != before {
									notify()
								}
							}
						}}
					})
					channelEdits[i], editors[i] = edit, editor.Element
					editor.Invalid(func() bool { return errorText() != "" }).Description(errorText).Style(s.Grow(1), s.MinWidth(0))
					// Native number undo/redo updates its value without OnValueChange.
					// Keep the color consistent while preserving that callback silence.
					ui.Watch(channels[i].Get, func(n, _ float64) {
						// An application write (including an OnChange rewrite) wins over
						// an already queued channel update from the preceding edit.
						if value.Peek() != channelsSeen || n != channels[i].Peek() {
							return
						}
						setChannel(i, n)
					})
				})
			}
		})
	})
	return root
}
