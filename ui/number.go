package nui

import (
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type InputNumberOptions struct {
	InputOptions
	// Horizontal (the default) places minus/plus around centered text.
	// Vertical stacks up/down chevrons at the trailing edge.
	Orientation Orientation
	Min, Max    Optional[float64]
	Step        float64
	// StepSnapping and FocusOnChange default to true.
	StepSnapping, FocusOnChange           Optional[bool]
	StartingValue                         Optional[float64]
	AllowInvalid                          bool
	DisableWheelChange, InvertWheelChange bool
	Increment, Decrement                  Optional[bool]
	IncrementOptions, DecrementOptions    *ButtonOptions
	IncrementIcon, DecrementIcon          *ui.SVG
	IncrementDisabled, DecrementDisabled  bool
	OnValueChange                         func(Optional[float64])
}

func numberBounds(o InputNumberOptions) (float64, float64, float64) {
	lo, hi, step := math.Inf(-1), math.Inf(1), o.Step
	if o.Min.Set {
		lo = o.Min.Value
	}
	if o.Max.Set {
		hi = o.Max.Value
	}
	if step == 0 {
		step = 1
	}
	if math.IsNaN(lo) || math.IsNaN(hi) || o.Min.Set && math.IsInf(lo, 0) || o.Max.Set && math.IsInf(hi, 0) || lo > hi || math.IsNaN(step) || math.IsInf(step, 0) || step <= 0 {
		panic("nui: invalid number bounds or step")
	}
	if o.StartingValue.Set && (math.IsNaN(o.StartingValue.Value) || math.IsInf(o.StartingValue.Value, 0)) {
		panic("nui: number starting value must be finite")
	}
	return lo, hi, step
}
func numberText(v Optional[float64]) string {
	if !v.Set {
		return ""
	}
	return strconv.FormatFloat(v.Value, 'f', -1, 64)
}

// ParseNumber accepts empty input and finite numbers; AllowInvalid bypasses bounds.
func ParseNumber(text string, o InputNumberOptions) (Optional[float64], bool) {
	lo, hi, _ := numberBounds(o)
	v, ok := parseNumberText(text)
	if !ok || v.Set && !o.AllowInvalid && (v.Value < lo || v.Value > hi) {
		return Optional[float64]{}, false
	}
	return v, true
}

func parseNumberText(text string) (Optional[float64], bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Optional[float64]{}, true
	}
	for _, r := range text {
		if (r < '0' || r > '9') && !strings.ContainsRune(".+-eE", r) {
			return Optional[float64]{}, false
		}
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return Optional[float64]{}, false
	}
	return Set(v), true
}

func roundNumber(value, base, step float64) float64 {
	precision := sliderPrecision(base, step)
	if rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'f', precision, 64), 64); err == nil {
		return rounded
	}
	return value
}

func normalizeNumber(value float64, o InputNumberOptions) float64 {
	lo, hi, step := numberBounds(o)
	base := valueOr(o.Min, 0)
	if valueOr(o.StepSnapping, true) {
		index := (value - base) / step
		if !math.IsInf(index, 0) && !math.IsNaN(index) {
			value = roundNumber(base+math.Round(index)*step, base, step)
		}
		if value > hi {
			index = (hi - base) / step
			if !math.IsInf(index, 0) {
				index = math.Floor(index)
				value = roundNumber(base+index*step, base, step)
				// Decimal bounds such as (0.3 - 0.1) / 0.1 can land
				// just below an integer in binary floating point.
				if next := roundNumber(base+(index+1)*step, base, step); next <= hi {
					value = next
				}
			}
		}
	}
	return max(lo, min(hi, value))
}

func numberStep(value Optional[float64], delta float64, o InputNumberOptions) Optional[float64] {
	lo, hi, step := numberBounds(o)
	base := valueOr(o.Min, 0)
	if !value.Set {
		if o.StartingValue.Set {
			return Set(max(lo, min(hi, o.StartingValue.Value)))
		}
		return Set(normalizeNumber(base, o))
	}
	from := value.Value
	next := from + delta*step
	precisionBase := from
	if valueOr(o.StepSnapping, true) {
		precisionBase = base
		index := (from - base) / step
		if !math.IsInf(index, 0) && !math.IsNaN(index) {
			nearest := roundNumber(base+math.Round(index)*step, base, step)
			if nearest != from {
				if delta > 0 {
					next = base + (math.Ceil(index)+delta-1)*step
				} else {
					next = base + (math.Floor(index)+delta+1)*step
				}
			}
		}
	}
	next = roundNumber(next, precisionBase, step)
	next = normalizeNumber(next, o)
	if math.IsNaN(next) || math.IsInf(next, 0) || delta > 0 && next < from || delta < 0 && next > from {
		return value
	}
	return Set(next)
}

type InputNumberProps interface {
	InputNumberOptions | func() InputNumberOptions
}

// NumberValue permits a required number shared with Slider, or an optional one
// whose empty draft clears its value.
type NumberValue interface {
	float64 | Optional[float64]
}

func numberValue[V NumberValue](v V) Optional[float64] {
	if n, ok := any(v).(float64); ok {
		return Set(n)
	}
	return any(v).(Optional[float64])
}

// InputNumber edits a number through a native text editor. Its draft and repeat
// timer belong to this mounted instance; application writes replace the draft
// silently. The returned editor provides focus, selection and text operations.
func InputNumber[V NumberValue, P InputNumberProps](t Theme, value *ui.Signal[V], props P) *ui.TextInputElement {
	e, _ := inputNumber(t, value, props)
	return e
}

func inputNumber[V NumberValue, P InputNumberProps](t Theme, value *ui.Signal[V], props P) (*ui.TextInputElement, func() formEdit) {
	if value == nil {
		panic("nui: InputNumber requires a value signal")
	}
	get := func() Optional[float64] {
		v := numberValue(value.Get())
		if v.Set && (math.IsNaN(v.Value) || math.IsInf(v.Value, 0)) {
			panic("nui: number value must be finite")
		}
		return v
	}
	peek := func() Optional[float64] { return numberValue(value.Peek()) }
	_, required := any(value.Peek()).(float64)
	original := options[InputNumberOptions](props)
	opts := func() InputNumberOptions {
		o := original()
		numberBounds(o)
		if o.Orientation > Vertical {
			panic("nui: invalid InputNumber orientation")
		}
		return o
	}
	seen := peek()
	draft := ui.NewSignal(numberText(seen))
	e := ui.TextInputBase(draft).Keyboard(ui.KeyboardDecimal)
	bindFormEditor(t, e)
	c := ui.Current()
	invalid := message("invalidNumber")
	parse := func(text string, o InputNumberOptions) (Optional[float64], bool) {
		v, ok := ParseNumber(text, o)
		return v, ok && (!required || v.Set)
	}
	write := func(v Optional[float64], notify bool) {
		if v == peek() || required && !v.Set {
			return
		}
		seen = v
		if required {
			value.Set(any(v.Value).(V))
		} else {
			value.Set(any(v).(V))
		}
		if notify {
			if fn := ui.Untrack(opts).OnValueChange; fn != nil {
				fn(v)
			}
		}
	}
	// A callback can restore the old model in the same batch. Observe the
	// draft too, so even that unchanged model takes precedence over the edit.
	// Native history and drafts made valid by new bounds sync silently.
	type edit struct {
		model, parsed Optional[float64]
		text          string
		valid         bool
	}
	ui.Watch(func() edit {
		text := draft.Get()
		parsed, valid := parse(text, opts())
		return edit{get(), parsed, text, valid}
	}, func(v, _ edit) {
		if v.model != seen {
			seen = v.model
			draft.Set(numberText(v.model))
		} else if v.valid {
			write(v.parsed, false)
		}
	})
	input := func() InputOptions {
		o := opts()
		in := o.InputOptions
		if _, ok := parse(draft.Get(), o); !ok {
			in.ErrorMessage = invalid()
		}
		in.OnChange = func(text string) {
			current := ui.Untrack(opts)
			if v, ok := parse(text, current); ok {
				write(v, true)
			}
			if fn := current.OnChange; fn != nil {
				fn(text)
			}
		}
		return in
	}
	metrics := func() controlMetrics {
		o := opts()
		v := configure(t.Get(), ComponentInputNumber, ComponentTheme{Size: MD}, ComponentTheme{Size: t.sizeIn(o.Size)})
		return buttonMetrics(t.Get(), v.Size)
	}
	pointerStep := ui.NewSignal(Slot(""))
	field := textField{t: t, value: draft, opts: input, id: ComponentInputNumber, e: e.Element, pointerStep: pointerStep,
		placeholder: func(v func() string) { e.Placeholder(v) }, readOnly: func(v func() bool) { e.ReadOnly(v) },
		maxLength: func(n int) { e.MaxLength(n) }, clear: func() { e.ReplaceText(0, math.MaxInt, "") },
		padding: func() (start, end float32) {
			o, m := opts(), metrics()
			width := m.Icon + 2*m.Y
			if o.Orientation == Vertical {
				if valueOr(o.Increment, true) || valueOr(o.Decrement, true) {
					end = width
				}
			} else {
				if valueOr(o.Increment, true) {
					end = width
				}
				if valueOr(o.Decrement, true) {
					start = width
				}
			}
			return
		},
		attrs: func() s.Attr {
			if opts().Orientation == Horizontal {
				return s.TextAlign(s.Center)
			}
			return s.TextAlign(s.Start)
		},
		edit: func() formEdit {
			o := opts()
			v := formEdit{draft: draft.Get(), error: o.ErrorMessage}
			if _, ok := parse(v.draft, o); !ok {
				v.error, v.key = invalid(), "invalidNumber"
			}
			if v.error == "" && o.Invalid {
				v.error, v.key = invalid(), "invalidNumber"
			}
			return v
		},
	}
	field.make(input)
	e.Password(func() bool { return opts().Password })
	e.OnSubmit(func() {
		o := ui.Untrack(opts)
		if !o.ReadOnly {
			if v, ok := parse(draft.Peek(), o); ok {
				if v.Set && !o.AllowInvalid {
					v.Value = normalizeNumber(v.Value, o)
				}
				write(v, true)
			}
			draft.Set(numberText(peek()))
		}
		if fn := o.OnSubmit; fn != nil {
			fn(draft.Peek())
		}
	})
	adjust := func(delta float64) {
		o := ui.Untrack(opts)
		if o.ReadOnly || o.Disabled {
			return
		}
		if valueOr(o.FocusOnChange, true) {
			e.Focus()
		}
		v, _ := parseNumberText(draft.Peek())
		next := numberStep(v, delta, o)
		if v.Set && next == v && v != peek() {
			return
		}
		write(next, true)
		draft.Set(numberText(peek()))
	}
	e.OnTextKey(func(k ui.TextKey) bool {
		o := ui.Untrack(opts)
		if k.Mods != 0 || o.ReadOnly {
			return false
		}
		switch k.Key {
		case ui.KeyUp:
			adjust(1)
		case ui.KeyDown:
			adjust(-1)
		case ui.KeyPageUp:
			adjust(10)
		case ui.KeyPageDown:
			adjust(-10)
		case ui.KeyHome, ui.KeyEnd:
			bound := o.Min
			if k.Key == ui.KeyEnd {
				bound = o.Max
			}
			if !bound.Set {
				return false
			}
			write(Set(normalizeNumber(bound.Value, o)), true)
			draft.Set(numberText(peek()))
		default:
			return false
		}
		k.SetText(draft.Peek())
		return true
	})
	e.OnScroll(func(ev ui.ScrollEvent) bool {
		o := ui.Untrack(opts)
		if o.DisableWheelChange || o.ReadOnly || !e.Focused() || math.Abs(float64(ev.DY)) <= math.Abs(float64(ev.DX)) {
			return false
		}
		delta := 1.0
		if (ev.DY < 0) != o.InvertWheelChange {
			delta = -1
		}
		adjust(delta)
		return true
	})
	e.Children(func() {
		for _, increase := range []bool{false, true} {
			numberButton(t, e, get, opts, metrics, increase, adjust, c, pointerStep)
		}
	})
	return e, field.edit
}

func numberButton(t Theme, editor *ui.TextInputElement, value func() Optional[float64], opts func() InputNumberOptions, metrics func() controlMetrics, increase bool, adjust func(float64), c *ui.Context, pointerStep *ui.Signal[Slot]) {
	delta, slot, key := -1.0, DecrementSlot, "decreaseNamed"
	if increase {
		delta, slot, key = 1, IncrementSlot, "increaseNamed"
	}
	name := namedMessage(key, func() string { return opts().Label })
	part := partAttrs(t, ComponentInputNumber, slot, func() Slots { return opts().Slots }, func() (look, s.Attr) { return look{}, s.Attr{} })
	shown := func() bool {
		o := opts()
		if increase {
			return valueOr(o.Increment, true)
		}
		return valueOr(o.Decrement, true)
	}
	buttonOpts := func() ButtonOptions {
		o := opts()
		config := configure(t.Get(), ComponentInputNumber, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: t.sizeIn(o.Size)})
		custom, icon, disabled := o.DecrementOptions, o.DecrementIcon, o.DecrementDisabled
		if increase {
			custom, icon, disabled = o.IncrementOptions, o.IncrementIcon, o.IncrementDisabled
		}
		b := ButtonOptions{}
		if custom != nil {
			b = *custom
		}
		if b.AccessibleLabel == "" {
			b.AccessibleLabel = name()
		}
		if icon == nil {
			if o.Orientation == Vertical {
				icon = lucide.ChevronDown()
				if increase {
					icon = lucide.ChevronUp()
				}
			} else {
				icon = lucide.Minus()
				if increase {
					icon = lucide.Plus()
				}
			}
		}
		if b.Leading == nil {
			b.Leading = icon
		}
		if b.Color == ColorDefault {
			b.Color = config.Color
		}
		if b.Size == SizeDefault {
			b.Size = config.Size
		}
		if b.Variant == VariantDefault {
			b.Variant = LinkVariant
		}
		v := value()
		atBound := v.Set && numberStep(v, delta, o) == v
		b.Disabled = b.Disabled || o.ReadOnly || disabled || atBound
		m := metrics()
		position := s.Of(s.Position(s.Absolute), s.Width(m.Icon+2*m.Y), s.Padding(0), s.Align(s.Center), s.Justify(s.Center))
		atEnd := o.Orientation == Vertical || increase
		inset := s.InsetStart(t.Get().spacing(4))
		if atEnd {
			inset = s.InsetEnd(t.Get().spacing(4))
		}
		position = s.Of(position, inset)
		if o.Orientation == Vertical {
			position = s.Of(position, s.Height(s.Percent(50)))
			if increase {
				position = s.Of(position, s.Top(0), s.Bottom(s.Auto))
			} else {
				position = s.Of(position, s.Top(s.Auto), s.Bottom(0))
			}
		} else {
			position = s.Of(position, s.Top(0), s.Bottom(0), s.Height(s.Auto))
		}
		// Put number and custom button slots in the same binding as Button's
		// recipe; separate dynamic Style calls would overwrite each other.
		numberSlot := part()
		b.Slots = mergeSlots(Slots{Root: s.Of(position, numberSlot)}, b.Slots)
		return b
	}
	button := makeButton(t, "", buttonOpts, func() bool { return pointerStep.Get() == slot }).KeepFocus().Hidden(func() bool { return !shown() })
	// KeepFocus preserves an editor draft during a press. With FocusOnChange
	// off we explicitly focus the step button, including on a held Space.
	// Distinguish a pointer press before the shared OnPress callback runs.
	button.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 && !valueOr(ui.Untrack(opts).FocusOnChange, true) {
				pointerStep.Set(slot)
			}
		case ui.InputKeyDown:
			pointerStep.Set("")
		}
	})
	button.OnFocus(func(focused bool) {
		if !focused {
			if pointerStep.Peek() == slot {
				pointerStep.Set("")
			}
			b := ui.Untrack(buttonOpts)
			if !ui.Untrack(shown) || b.Disabled || b.Loading {
				editor.Focus()
			}
		}
	})
	var cancel func()
	handled := false
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	var repeat func()
	repeat = func() { adjust(delta); cancel = c.After(60*time.Millisecond, repeat) }
	button.OnPress(func(down bool) {
		stop()
		if down {
			handled = true
			if !valueOr(ui.Untrack(opts).FocusOnChange, true) {
				button.Focus()
			}
			adjust(delta)
			cancel = c.After(400*time.Millisecond, repeat)
		} else {
			c.Post(func() { handled = false })
		}
	}).OnClick(func() {
		if !handled {
			// A subtree can become disabled between its press and release.
			// Native focus refuses that activation; do not edit on the late click.
			button.Focus()
			if button.Focused() {
				adjust(delta)
			}
		}
	})
	ui.Watch(func() bool {
		b := buttonOpts()
		return shown() && !opts().Disabled && !b.Disabled && !b.Loading && editor.FocusWithin()
	}, func(enabled, _ bool) {
		if !enabled {
			stop()
			if button.Focused() {
				editor.Focus()
			}
		}
	})
	ui.OnCleanup(stop)
}
