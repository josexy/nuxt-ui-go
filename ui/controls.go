package nui

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// CheckboxOptions are a Checkbox's options.
type CheckboxOptions struct {
	Label, Description, ErrorMessage string
	Disabled, Invalid                bool
	Color                            Color
	Size                             Size
	// CheckedIcon replaces the check mark. With IndicatorHidden it shows
	// above the label instead, whatever the value.
	CheckedIcon *ui.SVG
	Variant     ChoiceVariant
	Indicator   IndicatorPlacement
	Highlight   bool
	OnChange    func(bool)
	Decoration
}

// SwitchOptions are a Switch's options.
type SwitchOptions struct {
	Label, Description, ErrorMessage string
	Disabled, Invalid                bool
	Color                            Color
	Size                             Size
	// Loading turns LoadingIcon in the thumb and blocks the switch.
	Loading                                 bool
	LoadingIcon, CheckedIcon, UncheckedIcon *ui.SVG
	Variant                                 ChoiceVariant
	Indicator                               IndicatorPlacement
	Highlight                               bool
	OnChange                                func(bool)
	Decoration
}
type CheckboxProps interface {
	CheckboxOptions | func() CheckboxOptions
}
type SwitchProps interface {
	SwitchOptions | func() SwitchOptions
}

// choiceOptions is the presentation a checkbox, a switch and a group's item
// share.
type choiceOptions struct {
	mixed                                   bool
	indeterminateIcon                       *ui.SVG
	table                                   choiceTableItem
	Label, Description, ErrorMessage        string
	Invalid                                 bool
	Color                                   Color
	Size                                    Size
	Loading                                 bool
	LoadingIcon, CheckedIcon, UncheckedIcon *ui.SVG
	Variant                                 ChoiceVariant
	Indicator                               IndicatorPlacement
	Highlight                               bool
	Decoration
}

func (o CheckboxOptions) choice() choiceOptions {
	return choiceOptions{
		Label: o.Label, Description: o.Description, ErrorMessage: o.ErrorMessage, Invalid: o.Invalid,
		Color: o.Color, Size: o.Size, CheckedIcon: o.CheckedIcon,
		Variant: o.Variant, Indicator: o.Indicator, Highlight: o.Highlight, Decoration: o.Decoration,
	}
}

func (o SwitchOptions) choice() choiceOptions {
	return choiceOptions{
		Label: o.Label, Description: o.Description, ErrorMessage: o.ErrorMessage, Invalid: o.Invalid,
		Color: o.Color, Size: o.Size,
		Loading: o.Loading, LoadingIcon: o.LoadingIcon, CheckedIcon: o.CheckedIcon, UncheckedIcon: o.UncheckedIcon,
		Variant: o.Variant, Indicator: o.Indicator, Highlight: o.Highlight, Decoration: o.Decoration,
	}
}

type ChoiceVariant uint8

const (
	ChoiceList ChoiceVariant = iota
	ChoiceCard
	ChoiceTable
)

type IndicatorPlacement uint8

const (
	IndicatorStart IndicatorPlacement = iota
	IndicatorEnd
	IndicatorHidden
)

type choiceTableItem struct{ grouped, first, last, horizontal bool }

func Checkbox[P CheckboxProps](t Theme, value *ui.Signal[bool], props P) ui.Element {
	if value == nil {
		panic("nui: Checkbox requires a bool signal")
	}
	opts := options[CheckboxOptions](props)
	e := ui.CheckboxBase(value).Disabled(func() bool { return opts().Disabled })
	e.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(value.Peek())
		}
	})
	return togglePresentation(t, e, value.Get, ComponentCheckbox, false, false, func() choiceOptions { return opts().choice() })
}
func Switch[P SwitchProps](t Theme, value *ui.Signal[bool], props P) ui.Element {
	if value == nil {
		panic("nui: Switch requires a bool signal")
	}
	opts := options[SwitchOptions](props)
	e := ui.SwitchBase(value).Disabled(func() bool { o := opts(); return o.Disabled || o.Loading }).Busy(func() bool { return opts().Loading })
	e.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(value.Peek())
		}
	})
	return togglePresentation(t, e, value.Get, ComponentSwitch, true, false, func() choiceOptions { return opts().choice() })
}

func choiceTableCorners(t Tokens, p choiceTableItem, rtl bool) part {
	if !p.grouped {
		p.first, p.last = true, true
	}
	first, last := float32(0), float32(0)
	if p.first {
		first = t.radius(8)
	}
	if p.last {
		last = t.radius(8)
	}
	if p.horizontal {
		if rtl {
			first, last = last, first
		}
		return part{corners: Set([4]float32{first, last, last, first})}
	}
	return part{corners: Set([4]float32{first, first, last, last})}
}

func togglePresentation(t Theme, e ui.Element, on func() bool, id Component, isSwitch, radio bool, opts func() choiceOptions) ui.Element {
	c := *ui.Current()
	rowSlot := Root
	if id == ComponentCheckboxGroup || id == ComponentRadioGroup {
		rowSlot = Item
	}
	slots := func() Slots { return opts().Slots }
	config := func() ComponentTheme {
		o := opts()
		return configure(t.Get(), id, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: t.sizeIn(o.Size)})
	}
	invalid := func() bool { o := opts(); return o.Invalid || inheritedFieldError(t, o.ErrorMessage) != "" }
	focusColor := func() s.Color {
		tk := t.Get()
		color := config().Color
		if invalid() {
			color = Error
		}
		return tk.focusColor(color)
	}
	metrics := func() (float32, float32) {
		tk := t.Get()
		i := sizeIndex(config().Size)
		return tk.text([5]float32{12, 14, 16, 18, 20}[i]), tk.text([5]float32{16, 16, 20, 20, 24}[i])
	}
	focusOnKeys(e, ui.KeySpace, ui.KeyEnter).FocusRing(false).Group().Label(func() string { return opts().Label }).Description(func() string { return opts().Description })
	bindField(t, e, func() string { return opts().Label })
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
	if id == ComponentCheckboxGroup || id == ComponentRadioGroup {
		// The group announces an error once; each focusable item retains
		// invalid metadata and the explanation without its own live notice.
		e.Invalid(func() bool { return errorText() != "" }).Description(errorText)
	} else {
		e.Error(errorText)
	}
	e.Style(partStyle(t, id, rowSlot, slots, func() (look, s.Attr) {
		tk, o := t.Get(), opts()
		v := config()
		selected := on() && !o.mixed
		if o.Variant > ChoiceTable || o.Indicator > IndicatorHidden {
			panic("nui: invalid choice appearance")
		}
		_, l := resolve(tk, id, ComponentTheme{Color: Primary, Size: MD}, v, interactive, func(v ComponentTheme, st state) parts {
			font := [5]float32{12, 12, 14, 14, 16}[sizeIndex(v.Size)]
			line := [5]float32{16, 16, 20, 20, 24}[sizeIndex(v.Size)]
			p := part{Gap: Set(tk.spacing(8)), Font: Set(tk.Font), FontSize: Set(tk.text(font)), LineHeight: Set(line / font)}
			if o.Variant != ChoiceList {
				padding := tk.spacing([5]float32{10, 12, 14, 16, 18}[sizeIndex(v.Size)])
				p.PaddingX, p.PaddingY, p.BorderWidth, p.BorderColor, p.Radius = Set(padding), Set(padding), Set(float32(1)), Set(tk.Border), Set(tk.radius(8))
				if selected {
					p.BorderColor, p.Background = Set(tk.color(v.Color).Alpha(.5)), Set(tk.color(v.Color).Alpha(.1))
					if v.Color == Neutral {
						p.Background = Set(tk.Elevated)
					}
				} else if st.hover && !st.focus {
					p.Background = Set(tk.Elevated.Alpha(.5))
					if !o.Highlight {
						p.BorderColor = Set(tk.BorderAccented)
					}
				}
				if o.Highlight && o.Indicator == IndicatorHidden || st.focus {
					p.BorderColor = Set(tk.color(v.Color))
					if invalid() {
						p.BorderColor = Set(tk.Error)
					}
				}
			}
			if st.focus && (o.Variant != ChoiceList || o.Indicator == IndicatorHidden) {
				p.ring = Set(focusColor())
			}
			if o.Variant == ChoiceTable {
				p = mergePart(p, choiceTableCorners(tk, o.table, c.Direction() == ui.RightToLeft))
			}
			return parts{rowSlot: p}
		})
		layout := s.Of(s.MinWidth(0), s.Align(s.Start), s.Justify(s.Start), s.Direction(s.Horizontal), s.NoShrink(true))
		if o.Indicator == IndicatorEnd {
			layout = s.Of(layout, s.Reverse(true))
		}
		if o.Variant == ChoiceCard {
			layout = s.Of(layout, tk.fadeColors())
		}
		if o.Variant == ChoiceTable && o.table.grouped && selected {
			// Draw the selected border over the shared seam without moving either row.
			layout = s.Of(layout, s.ZIndex(1))
		}
		return l[rowSlot], layout
	}))
	e.Children(func() {
		ui.Box().Hidden(func() bool { return opts().Indicator == IndicatorHidden }).Style(s.NoShrink(true), s.Justify(s.Center), s.Align(s.Center), s.Dynamic(func() s.Attr {
			box, line := metrics()
			if isSwitch {
				line = max(line, box+4)
			}
			return s.Height(line)
		})).Children(func() {
			indicator := ui.Box().Style(s.Justify(s.Center), s.Align(s.Center), partStyle(t, id, Indicator, slots, func() (look, s.Attr) {
				tk, o, v := t.Get(), opts(), config()
				box, _ := metrics()
				bg, border := tk.Background, tk.BorderAccented
				if isSwitch {
					bg = tk.Accented
				}
				if on() {
					bg = tk.color(v.Color)
					border = bg
				}
				if o.Highlight {
					border = tk.color(v.Color)
				}
				if invalid() {
					border = tk.Error
				}
				p := part{Background: Set(bg), BorderWidth: Set(float32(1)), BorderColor: Set(border), Radius: Set(tk.radius(4))}
				if radio || isSwitch {
					p.Radius = Set(float32(999))
				}
				if isSwitch && !o.Highlight && !invalid() {
					p.BorderWidth = Set(float32(0))
				}
				if e.FocusVisible() && o.Variant == ChoiceList {
					p.ring = Set(focusColor())
				}
				shape := s.Of(s.Width(box), s.Height(box))
				if isSwitch {
					shape = s.Of(s.Width(tk.text([5]float32{28, 32, 36, 40, 44}[sizeIndex(v.Size)])), s.Height(box+4), tk.fadeColors())
				}
				return look{base: p}, shape
			}))
			indicator.Children(func() {
				if isSwitch {
					ui.Box().Style(s.Position(s.Absolute), s.Top(2), s.Left(2), s.Align(s.Center), s.Justify(s.Center), partStyle(t, id, Thumb, slots, func() (look, s.Attr) {
						tk := t.Get()
						box, _ := metrics()
						width := tk.text([5]float32{28, 32, 36, 40, 44}[sizeIndex(config().Size)])
						x := float32(0)
						if on() != (c.Direction() == ui.RightToLeft) {
							x = width - box - 4
						}
						a := s.Of(s.Width(box), s.Height(box), s.Translate(x, 0))
						if d := tk.Motion.Transition; tk.moves() && d > 0 {
							a = s.Of(a, ui.Animate(cachedTransition(transitionKey{d, transitionPose})))
						}
						return look{base: part{Background: Set(tk.Background), Radius: Set(float32(999))}}, a
					})).Children(func() {
						choiceIcon(t, id, opts, func() iconPart {
							o := opts()
							p := iconPart{icon: o.UncheckedIcon}
							if on() {
								p.icon = o.CheckedIcon
							}
							if o.Loading {
								p.icon = cmp.Or(o.LoadingIcon, lucide.LoaderCircle())
								p.spin = true
								if tk := t.Get(); tk.fades() {
									p.period = max(tk.Motion.Spin, 0)
								}
							}
							return p
						}, func() float32 { box, _ := metrics(); return box * 10 / 12 }, func() s.Color {
							tk := t.Get()
							if on() {
								return tk.color(config().Color)
							}
							return tk.Dimmed
						})
					})
				} else {
					ui.Show(on, func() {
						if radio {
							ui.Box().Style(t.Style(func(tk Tokens) s.Attr {
								size := tk.text([5]float32{4, 4, 6, 6, 8}[sizeIndex(config().Size)])
								return s.Of(s.Width(size), s.Height(size), s.Radius(999), s.Background(tk.Background))
							}))
						} else {
							choiceIcon(t, id, opts, func() iconPart {
								o := opts()
								icon := cmp.Or(o.CheckedIcon, lucide.Check())
								if o.mixed {
									icon = cmp.Or(o.indeterminateIcon, lucide.Minus())
								}
								return iconPart{icon: icon}
							}, func() float32 { box, _ := metrics(); return box - 2 }, func() s.Color { return t.Get().Inverted })
						}
					})
				}
			})
		})
		ui.Column().Hidden(func() bool {
			o := opts()
			return o.Label == "" && o.Description == "" && (o.Indicator != IndicatorHidden || o.CheckedIcon == nil)
		}).Style(s.MinWidth(0), s.Grow(1), s.Dynamic(func() s.Attr {
			if opts().Indicator == IndicatorHidden {
				return s.Of(s.Align(s.Center), s.Gap(t.Get().spacing(4)))
			}
			return s.Of(s.Align(s.Stretch), s.Gap(0))
		})).Children(func() {
			ui.Show(func() bool { return opts().Indicator == IndicatorHidden }, func() {
				choiceIcon(t, id, opts, func() iconPart { return iconPart{icon: opts().CheckedIcon} }, func() float32 { box, _ := metrics(); return box }, func() s.Color { return t.Get().Text })
			})
			ui.Text(func() string { return opts().Label }).Hidden(func() bool { return opts().Label == "" }).Style(partStyle(t, id, Label, slots, func() (look, s.Attr) {
				a := s.Attr{}
				if opts().Indicator == IndicatorHidden {
					a = s.Of(s.Width(s.Fill), s.TextAlign(s.Center))
				}
				return look{base: part{Foreground: Set(t.Get().Text), Weight: Set(500)}}, a
			}))
			ui.Text(func() string { return opts().Description }).Hidden(func() bool { return opts().Description == "" }).Style(partStyle(t, id, Description, slots, func() (look, s.Attr) {
				a := s.Attr{}
				if opts().Indicator == IndicatorHidden {
					a = s.Of(s.Width(s.Fill), s.TextAlign(s.Center))
				}
				return look{base: part{Foreground: Set(t.Get().Muted)}}, a
			}))
		})
	})
	return e
}

func choiceIcon(t Theme, id Component, opts func() choiceOptions, get func() iconPart, size func() float32, color func() s.Color) {
	ui.DynamicOn(get, func(p iconPart) {
		if p.icon == nil {
			return
		}
		buttonIcon(p).Style(partStyle(t, id, Leading, func() Slots { return opts().Slots }, func() (look, s.Attr) {
			n := size()
			return look{base: part{Foreground: Set(color())}}, s.Of(s.Width(n), s.Height(n), s.NoShrink(true))
		}))
	})
}

// CheckboxGroupOptions are a CheckboxGroup's options.
type CheckboxGroupOptions struct {
	Label, Description, ErrorMessage string
	Disabled, Invalid, Horizontal    bool
	Color                            Color
	Size                             Size
	// Max is the most items the user can check; unset is no limit.
	Max Optional[int]
	// Loop has the arrows wrap around at the ends; it defaults to false.
	Loop      Optional[bool]
	Variant   ChoiceVariant
	Indicator IndicatorPlacement
	Highlight bool
	OnChange  func()
	Decoration
}

// RadioGroupOptions are a RadioGroup's options.
type RadioGroupOptions struct {
	Label, Description, ErrorMessage string
	Disabled, Invalid, Horizontal    bool
	Color                            Color
	Size                             Size
	// Loop has the arrows wrap around at the ends; it defaults to true.
	Loop      Optional[bool]
	Variant   ChoiceVariant
	Indicator IndicatorPlacement
	Highlight bool
	OnChange  func()
	Decoration
}
type CheckboxGroupProps interface {
	CheckboxGroupOptions | func() CheckboxGroupOptions
}
type RadioGroupProps interface {
	RadioGroupOptions | func() RadioGroupOptions
}

// choiceGroupOptions are the options both groups share.
type choiceGroupOptions struct {
	Label, Description, ErrorMessage string
	Disabled, Invalid, Horizontal    bool
	Color                            Color
	Size                             Size
	Loop                             Optional[bool]
	Variant                          ChoiceVariant
	Indicator                        IndicatorPlacement
	Highlight                        bool
	OnChange                         func()
	Decoration
}

func (o CheckboxGroupOptions) group() choiceGroupOptions {
	return choiceGroupOptions{
		Label: o.Label, Description: o.Description, ErrorMessage: o.ErrorMessage,
		Disabled: o.Disabled, Invalid: o.Invalid, Horizontal: o.Horizontal, Color: o.Color, Size: o.Size, Loop: o.Loop,
		Variant: o.Variant, Indicator: o.Indicator, Highlight: o.Highlight, OnChange: o.OnChange, Decoration: o.Decoration,
	}
}

func CheckboxGroup[T comparable, I ui.ListValue[Option[T]], P CheckboxGroupProps](t Theme, selected *ui.Set[T], items I, props P) ui.Element {
	if selected == nil {
		panic("nui: CheckboxGroup requires a set")
	}
	opts := options[CheckboxGroupOptions](props)
	return choiceGroup(t, items, props, func() choiceGroupOptions { return opts().group() }, ComponentCheckboxGroup, selected.Has, func(v T) bool {
		on := selected.PeekHas(v)
		o := ui.Untrack(opts)
		if !on && o.Max.Set && selected.PeekLen() >= max(0, o.Max.Value) {
			return false
		}
		return selected.Set(v, !on)
	}, func(v T) bool {
		o := opts()
		return o.Max.Set && !selected.Has(v) && selected.Len() >= max(0, o.Max.Value)
	}, nil)
}
func RadioGroup[T comparable, I ui.ListValue[Option[T]], P RadioGroupProps](t Theme, value *ui.Signal[T], items I, props P) ui.Element {
	if value == nil {
		panic("nui: RadioGroup requires a signal")
	}
	opts := options[RadioGroupOptions](props)
	return choiceGroup(t, items, props, func() choiceGroupOptions { return choiceGroupOptions(opts()) }, ComponentRadioGroup, func(v T) bool { return value.Get() == v }, func(v T) bool {
		if value.Peek() == v {
			return false
		}
		value.Set(v)
		return true
	}, func(T) bool { return false }, value)
}

type choiceEntries[T comparable] struct {
	keys      []T
	items     map[T]Option[T]
	positions map[T]int
	enabled   []T
}

func choiceGroup[T comparable](t Theme, items, props any, opts func() choiceGroupOptions, id Component, on func(T) bool, change func(T) bool, readOnly func(T) bool, radio *ui.Signal[T]) ui.Element {
	list := listOf[Option[T]](items)
	entries := ui.NewMemoFunc(func() choiceEntries[T] {
		all := list()
		validateOptions(all)
		g := choiceEntries[T]{items: make(map[T]Option[T], len(all)), positions: make(map[T]int, len(all))}
		for i, item := range all {
			g.keys = append(g.keys, item.Value)
			g.items[item.Value] = item
			g.positions[item.Value] = i
			if !item.Disabled {
				g.enabled = append(g.enabled, item.Value)
			}
		}
		return g
	}, nil)
	keys := ui.NewMemoFunc(func() []T { return entries.Get().keys }, slices.Equal)
	root := ui.Column().Role(ui.RoleGroup).Label(func() string { return opts().Label }).Description(func() string { return opts().Description }).Disabled(func() bool { return opts().Disabled })
	if radio != nil {
		root.Role(ui.RoleRadioGroup)
	}
	// Register while empty so LabelledBy addresses the group, whose native
	// label action subsequently focuses its first available control.
	bindField(t, root, func() string { return opts().Label })
	check := message("checkValue")
	root.Error(func() string {
		o := opts()
		if err := inheritedFieldError(t, o.ErrorMessage); err != "" {
			return err
		}
		if o.Invalid {
			return check()
		}
		return ""
	})
	root.Style(partStyle(t, id, Root, func() Slots { return opts().Slots }, func() (look, s.Attr) {
		tk, o := t.Get(), opts()
		v := configure(tk, id, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: t.sizeIn(o.Size)})
		direction := s.Vertical
		if o.Horizontal {
			direction = s.Horizontal
		}
		a := s.Of(s.MinWidth(0), s.Align(s.Stretch), s.Direction(direction), s.Wrap(o.Horizontal && o.Variant != ChoiceTable))
		if o.Variant == ChoiceTable {
			a = s.Of(a, s.Gap(-1))
		} else {
			a = s.Of(a, s.GapX(tk.spacing(8)), s.GapY(tk.spacing([5]float32{2, 2, 4, 4, 6}[sizeIndex(v.Size)])))
		}
		return look{}, a
	}))
	follow(props, func() ui.Orientation {
		if opts().Horizontal {
			return ui.Horizontal
		}
		return ui.Vertical
	}, func(o ui.Orientation) { root.FocusGroup(o) })
	root.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn()
		}
	})
	inner := t.withScope(func(sc *scope) { sc.field = nil; sc.group = nil })
	elements := map[T]ui.Element{}
	c := *ui.Current()
	root.Children(func() {
		ui.For(keys.Get, func(v T) T { return v }, func(key T) {
			item := func() Option[T] { return entries.Get().items[key] }
			var e ui.Element
			if radio != nil {
				e = ui.RadioBase(radio, key)
				e.OnChange(func() { root.SetChanged() })
			} else {
				e = ui.ButtonBase().Role(ui.RoleCheckBox).Checked(func() bool { return on(key) }).ReadOnly(func() bool { return readOnly(key) }).OnClick(func() {
					if change(key) {
						root.SetChanged()
					}
				})
			}
			e.Disabled(func() bool { return item().Disabled })
			elements[key] = e
			ui.OnCleanup(func() { delete(elements, key) })
			togglePresentation(inner, e, func() bool { return on(key) }, id, false, radio != nil, func() choiceOptions {
				o, i, g := opts(), item(), entries.Get()
				at := g.positions[key]
				return choiceOptions{table: choiceTableItem{true, at == 0, at == len(g.keys)-1, o.Horizontal}, Label: i.Label, Description: i.Description, ErrorMessage: inheritedFieldError(t, o.ErrorMessage), Invalid: o.Invalid, Color: o.Color, Size: o.Size, Variant: o.Variant, Indicator: o.Indicator, Highlight: o.Highlight, CheckedIcon: i.Icon, Decoration: o.Decoration}
			})
			e.OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				o := ui.Untrack(opts)
				g := ui.Untrack(entries.Get)
				at := slices.Index(g.enabled, key)
				if at < 0 {
					return false
				}
				back, next := ui.KeyUp, ui.KeyDown
				if o.Horizontal {
					back, next = ui.KeyLeft, ui.KeyRight
					if ui.Untrack(c.Direction) == ui.RightToLeft {
						back, next = next, back
					}
				}
				target := at
				switch k.Key {
				case back:
					target--
				case next:
					target++
				case ui.KeyHome:
					target = 0
				case ui.KeyEnd:
					target = len(g.enabled) - 1
				default:
					return false
				}
				loop := valueOr(o.Loop, radio != nil)
				if !loop && (target < 0 || target >= len(g.enabled)) {
					showKeyboardFocus(e)
					return true
				}
				if radio == nil {
					return false
				}
				target = (target + len(g.enabled)) % len(g.enabled)
				key := g.enabled[target]
				elements[key].Focus(ui.FocusOptions{FocusVisible: true})
				if change(key) {
					root.SetChanged()
				}
				return true
			})
		})
	})
	return root
}

type SliderOptions struct {
	Label, Description string
	Min, Max           Optional[float64]
	Step               float64
	Color              Color
	Size               Size
	Disabled, Vertical bool
	Inverted, Tooltip  bool
	OnChange           func(float64)
	OnCommit           func(float64)
	Decoration
}
type SliderProps interface {
	SliderOptions | func() SliderOptions
}
type sliderRange struct {
	lo, hi, step float64
	precision    int
}

func sliderLimits(o SliderOptions) sliderRange {
	lo, hi, step := valueOr(o.Min, 0), valueOr(o.Max, 100), o.Step
	if math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) || hi <= lo || math.IsNaN(step) || math.IsInf(step, 0) || step < 0 {
		panic("nui: invalid Slider range or step")
	}
	if step == 0 {
		step = 1
	}
	return sliderRange{lo, hi, step, sliderPrecision(lo, step)}
}
func sliderPrecision(minimum, step float64) int {
	precision := 0
	for _, v := range []float64{minimum, step} {
		text := strconv.FormatFloat(v, 'f', -1, 64)
		if dot := strings.IndexByte(text, '.'); dot >= 0 {
			precision = max(precision, len(text)-dot-1)
		}
	}
	return precision
}
func snapSliderValue(value, minimum, maximum, step float64, precision int) float64 {
	value = minimum + math.Round((value-minimum)/step)*step
	if precision > 0 {
		if rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'f', precision, 64), 64); err == nil {
			value = rounded
		}
	}
	return max(minimum, min(maximum, value))
}
func sliderKeyValue(key ui.Key, shift bool, value, lo, hi, step float64, vert, inverted, rtl bool) float64 {
	if key == ui.KeyHome {
		return lo
	}
	if key == ui.KeyEnd {
		return hi
	}
	delta := step
	if shift || key == ui.KeyPageUp || key == ui.KeyPageDown {
		delta *= 10
	}
	back := false
	switch key {
	case ui.KeyUp, ui.KeyPageUp:
		back = vert && inverted
	case ui.KeyDown, ui.KeyPageDown:
		back = !vert || !inverted
	case ui.KeyRight:
		back = !vert && (rtl != inverted)
	case ui.KeyLeft:
		back = vert || (rtl == inverted)
	}
	if back {
		delta = -delta
	}
	return value + delta
}

var sliderKeys = []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown, ui.KeyHome, ui.KeyEnd}

// Slider's signal is app-owned. Rendering clamps the position, while only
// user edits snap and write a value; application writes never notify.
func Slider[P SliderProps](t Theme, value *ui.Signal[float64], props P) ui.Element {
	if value == nil {
		panic("nui: Slider requires a signal")
	}
	opts := options[SliderOptions](props)
	limits := ui.NewMemo(func() sliderRange { return sliderLimits(opts()) })
	c := *ui.Current()
	fallback := message("sliderThumb")
	root := ui.Box().Focusable().Role(ui.RoleSlider).FocusRing(false).Disabled(func() bool { return opts().Disabled }).Label(func() string {
		o := opts()
		if o.Label != "" {
			return o.Label
		}
		if f := t.inScope().field; f != nil && f.opts().Label != "" {
			return f.opts().Label
		}
		return fallback()
	}).Description(func() string { return opts().Description })
	bindField(t, root, func() string { return opts().Label })
	root.Error(func() string { return inheritedFieldError(t, "") })
	ui.Watch(func() struct {
		limits   sliderRange
		vertical bool
	} {
		return struct {
			limits   sliderRange
			vertical bool
		}{limits.Get(), opts().Vertical}
	}, func(v, _ struct {
		limits   sliderRange
		vertical bool
	}) {
		root.Range(v.limits.lo, v.limits.hi, value).Step(v.limits.step)
		direction := ui.Horizontal
		if v.vertical {
			direction = ui.Vertical
		}
		root.Orientation(direction)
	})
	root.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(value.Peek())
		}
	})
	set := func(v float64) bool {
		r := ui.Untrack(limits.Get)
		v = snapSliderValue(v, r.lo, r.hi, r.step, r.precision)
		if v == value.Peek() {
			return false
		}
		value.Set(v)
		root.SetChanged()
		return true
	}
	commit := func() {
		if fn := ui.Untrack(opts).OnCommit; fn != nil {
			fn(value.Peek())
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 && k.Mods != ui.Shift || !slices.Contains(sliderKeys, k.Key) {
			return false
		}
		showKeyboardFocus(root)
		o, r := ui.Untrack(opts), ui.Untrack(limits.Get)
		if set(sliderKeyValue(k.Key, k.Mods == ui.Shift, finite(value.Peek()), r.lo, r.hi, r.step, o.Vertical, o.Inverted, ui.Untrack(c.Direction) == ui.RightToLeft)) {
			commit()
		}
		return true
	})
	var track ui.Element
	dragging, start := false, float64(0)
	// Native disabling moves focus out of the subtree; end the gesture then.
	ui.Watch(root.Focused, func(focused, _ bool) {
		if !focused {
			dragging = false
		}
	})
	root.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerCancel {
			dragging = false
			return
		}
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			dragging = true
			start = value.Peek()
		case ui.PointerMove:
			if !dragging {
				return
			}
		case ui.PointerRelease:
			if dragging && value.Peek() != start {
				commit()
			}
			dragging = false
			return
		default:
			return
		}
		o := ui.Untrack(opts)
		r := track.Bounds()
		f := (ev.Window.X - r.X) / max(r.W, 1)
		if o.Vertical {
			f = (ev.Window.Y - r.Y) / max(r.H, 1)
		}
		if (o.Vertical || ui.Untrack(c.Direction) == ui.RightToLeft) != o.Inverted {
			f = 1 - f
		}
		lim := ui.Untrack(limits.Get)
		set(lim.lo + float64(max(0, min(f, 1)))*(lim.hi-lim.lo))
	})
	metrics := func() (float32, float32) {
		tk, o := t.Get(), opts()
		v := configure(tk, ComponentSlider, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: t.sizeIn(o.Size)})
		i := sizeIndex(v.Size)
		return tk.text([5]float32{12, 14, 16, 18, 20}[i]), tk.spacing([5]float32{6, 7, 8, 9, 10}[i])
	}
	fill := func() s.Color {
		tk, o := t.Get(), opts()
		v := configure(tk, ComponentSlider, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color})
		if inheritedFieldError(t, "") != "" {
			v.Color = Error
		}
		if v.Color == Neutral {
			return tk.InvertedBackground
		}
		return tk.color(v.Color)
	}
	slots := func() Slots { return opts().Slots }
	root.Style(partStyle(t, ComponentSlider, Root, slots, func() (look, s.Attr) {
		thumb, _ := metrics()
		o := opts()
		a := s.Of(s.Width(s.Fill), s.MinWidth(64), s.Height(max(24, thumb)), s.Align(s.Center), s.Justify(s.Center))
		p := part{PaddingX: Set(thumb / 2)}
		if o.Vertical {
			a = s.Of(s.Width(max(24, thumb)), s.Height(160), s.Align(s.Center), s.Justify(s.Center))
			p = part{PaddingY: Set(thumb / 2)}
		}
		return look{base: p}, a
	}))
	root.Children(func() {
		track = ui.Box().IgnoreInput(true).Style(s.Radius(999), s.Dynamic(func() s.Attr {
			_, thickness := metrics()
			if opts().Vertical {
				return s.Of(s.Width(thickness), s.Height(s.Fill))
			}
			return s.Of(s.Width(s.Fill), s.Height(thickness))
		}), t.Style(func(tk Tokens) s.Attr { return s.Background(tk.Accented) }))
		ratio := func() float32 {
			r := limits.Get()
			return float32(max(0, min((finite(value.Get())-r.lo)/(r.hi-r.lo), 1)))
		}
		reverse := func() bool { return (opts().Vertical || c.Direction() == ui.RightToLeft) != opts().Inverted }
		track.Children(func() {
			ui.Box().Style(s.Position(s.Absolute), partStyle(t, ComponentSlider, Indicator, slots, func() (look, s.Attr) {
				f := ratio()
				a := s.Of(s.Top(0), s.Left(0), s.Width(s.Percent(f*100)), s.Height(s.Fill))
				if reverse() {
					a = s.Of(a, s.Left(s.Percent((1-f)*100)))
				}
				if opts().Vertical {
					a = s.Of(s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Percent(f*100)))
					if reverse() {
						a = s.Of(a, s.Top(s.Percent((1-f)*100)))
					}
				}
				return look{base: part{Background: Set(fill()), Radius: Set(float32(999))}}, a
			}))
			ui.Box().Style(s.Position(s.Absolute), s.TranslatePercent(-50, -50), partStyle(t, ComponentSlider, Thumb, slots, func() (look, s.Attr) {
				thumb, _ := metrics()
				f := ratio()
				if reverse() {
					f = 1 - f
				}
				a := s.Of(s.Width(thumb+4), s.Height(thumb+4), s.Left(s.Percent(f*100)), s.Top(s.Percent(50)))
				if opts().Vertical {
					a = s.Of(s.Width(thumb+4), s.Height(thumb+4), s.Left(s.Percent(50)), s.Top(s.Percent(f*100)))
				}
				p := part{Background: Set(t.Get().Background), BorderColor: Set(fill()), BorderWidth: Set(float32(2)), Radius: Set(float32(999))}
				if root.FocusVisible() {
					p.ring = Set(fill().Alpha(.25))
				}
				return look{base: p}, a
			}))
		})
	})
	ui.TooltipBase(root, func() string {
		v := value.Get()
		if !opts().Tooltip {
			return ""
		}
		return fmt.Sprint(v)
	}, func(tip ui.Element) {
		tip.Style(t.Style(func(tk Tokens) s.Attr {
			return s.Of(s.Padding(4, 8), s.Background(tk.Background), s.TextColor(tk.Text), s.Radius(tk.radius(4)))
		}))
		ui.Text(func() string { return fmt.Sprint(value.Get()) })
	})
	return root
}
