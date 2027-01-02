package nui

import (
	"cmp"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToggleButtonOptions configures a pressable two-state button. Checkbox and
// Switch have options of their own.
type ToggleButtonOptions struct {
	Label, AccessibleLabel           string
	Color                            Color
	Variant                          Variant
	ActiveColor                      Color
	ActiveVariant                    Variant
	Size                             Size
	Disabled, Loading, Block, Square bool
	Leading, Trailing                *ui.SVG
	Avatar                           *AvatarOptions
	LoadingIcon                      *ui.SVG
	LoadingTrailing                  bool
	Animate                          Optional[bool]
	// OnChange runs once for each press of the user's, with the new value.
	// The app's writes to the value run nothing.
	OnChange func(bool)
	Decoration
}

// ToggleProps is what Toggle takes for its options: options set once, or a
// function giving them.
type ToggleProps interface {
	ToggleButtonOptions | func() ToggleButtonOptions
}

// toggleFallback is a toggle's look where neither the app nor the theme
// sets one: Neutral and Ghost while off, at MD size.
var toggleFallback = ComponentTheme{Color: Neutral, Variant: Ghost, Size: MD}

// checkToggleVariants panics on a variant a toggle does not draw: None,
// or one past LinkVariant.
func checkToggleVariants(name string, variants ...Variant) {
	for _, v := range variants {
		if v > LinkVariant {
			panic("nui: invalid " + name + " variant")
		}
	}
}

// button is the Button a toggle shows, pressed while on: in its active
// color and variant, Primary and Soft unless set.
func (o ToggleButtonOptions) button(on bool) ButtonOptions {
	return ButtonOptions{
		Variant: o.Variant, Color: o.Color, Size: o.Size,
		Disabled: o.Disabled, Loading: o.Loading, Block: o.Block, Square: o.Square,
		AccessibleLabel: o.AccessibleLabel, Leading: o.Leading, Trailing: o.Trailing, Avatar: o.Avatar,
		LoadingIcon: o.LoadingIcon, LoadingTrailing: o.LoadingTrailing,
		Active: on, ActiveColor: cmp.Or(o.ActiveColor, Primary), ActiveVariant: cmp.Or(o.ActiveVariant, Soft),
		Animate: o.Animate, Decoration: o.Decoration,
	}
}

// Toggle binds value to a button that stays pressed while value holds true,
// and that assistive technology knows as a toggle button. A click, Space or
// Enter turns it over; OnChange hears those, not the app's writes. It is
// Neutral and Ghost while off and Primary and Soft while on, at MD size; an
// icon-only toggle needs AccessibleLabel. props are ToggleButtonOptions or
// a function giving them, which the toggle follows.
func Toggle[P ToggleProps](t Theme, value *ui.Signal[bool], props P) ui.Element {
	if value == nil {
		panic("nui: Toggle requires a bool signal")
	}
	opts := options[ToggleButtonOptions](props)
	first := ui.Untrack(opts)
	if first.Label == "" && first.AccessibleLabel == "" {
		panic("nui: icon-only Toggle requires AccessibleLabel")
	}
	e := ui.ToggleBase(value).FocusRing(false).
		Disabled(func() bool { o := opts(); return o.Disabled || o.Loading }).
		Busy(func() bool { return opts().Loading })
	l := label{get: func() string { return opts().Label }}
	if _, static := any(props).(ToggleButtonOptions); static {
		e.Label(cmp.Or(first.AccessibleLabel, first.Label))
		l.text = func() ui.Element { return ui.Text(first.Label) }
	} else {
		e.Label(func() string { o := opts(); return cmp.Or(o.AccessibleLabel, o.Label) })
		l.text = func() ui.Element { return ui.Text(l.get) }
	}
	// Native LabelledBy focuses toggle buttons but only clicks checkboxes,
	// switches and radios. Route caption activation through the same change.
	bindFieldAction(t, e, func() string { o := opts(); return cmp.Or(o.AccessibleLabel, o.Label) }, func() {
		value.Set(!value.Peek())
		e.SetChanged()
	})
	e.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(value.Peek())
		}
	})
	return buttonView(t, e, l, func() ButtonOptions {
		o := opts()
		checkToggleVariants("Toggle", o.Variant, o.ActiveVariant, configure(t.Get(), ComponentToggle, toggleFallback, ComponentTheme{}).Variant)
		return o.button(value.Get())
	}, ComponentToggle, toggleFallback)
}

// ToggleGroupItem identifies a toggle by a unique, reflexive business value.
// Visual options override the group's options; Square inherits when unset.
type ToggleGroupItem[T comparable] struct {
	Value                  T
	Label, AccessibleLabel string
	Leading, Trailing      *ui.SVG
	Avatar                 *AvatarOptions
	Disabled, Loading      bool
	LoadingIcon            *ui.SVG
	LoadingTrailing        bool
	Square                 Optional[bool]
	Color                  Color
	Variant                Variant
	ActiveColor            Color
	ActiveVariant          Variant
	// Slots style this item's toggle (Root, Label, Leading, Trailing), over
	// the group's Item, Label, Leading and Trailing.
	Decoration
}

// ToggleGroupOptions styles single and multiple selection groups. RovingFocus
// and Loop default to true; Orientation defaults to Horizontal.
type ToggleGroupOptions struct {
	Color             Color
	Variant           Variant
	ActiveColor       Color
	ActiveVariant     Variant
	Size              Size
	Orientation       Orientation
	RovingFocus, Loop Optional[bool]
	// PreventDeselect keeps the selected item on in ToggleGroup only.
	// ToggleGroupMultiple ignores it.
	PreventDeselect         bool
	Disabled, Block, Square bool
	Animate                 Optional[bool]
	Label, Description      string
	// OnChange runs once for each change of the user's to the selection.
	// The app's writes to it run nothing.
	OnChange func()
	Decoration
}

// ToggleGroupProps is what ToggleGroup and ToggleGroupMultiple take for
// their options: options set once, or a function giving them.
type ToggleGroupProps interface {
	ToggleGroupOptions | func() ToggleGroupOptions
}

// ToggleGroup binds value to a group of toggles, one pressed at a time: the
// item whose Value it holds. Pressing the pressed item sets value to T's
// zero value, unless PreventDeselect (give items nonzero values when none
// pressed is a state of its own). items are a slice, or a function, signal
// or memo giving one; each item keeps its toggle, and its focus, by its
// Value as the items change. OnChange hears the user's changes only.
func ToggleGroup[T comparable, I ui.ListValue[ToggleGroupItem[T]], P ToggleGroupProps](t Theme, value *ui.Signal[T], items I, props P) ui.Element {
	if value == nil {
		panic("nui: ToggleGroup requires a selection signal")
	}
	checkSelectionKey(value.Peek())
	opts := options[ToggleGroupOptions](props)
	return toggleGroup(t, items, props, opts, func(key T) bool { return value.Get() == key }, func(key T, pressed bool) bool {
		next := key
		if !pressed {
			if ui.Untrack(opts).PreventDeselect {
				return false
			}
			var zero T
			next = zero
		}
		if value.Peek() == next {
			return false
		}
		value.Set(next)
		return true
	})
}

// ToggleGroupMultiple binds selected to a group of toggles that each add
// their item's Value to it or take it out, in the order the user presses
// them. As ToggleGroup, it keeps each item by its Value, and OnChange hears
// the user's changes only. A press publishes a new slice, without the
// repeated keys the app's may hold.
func ToggleGroupMultiple[T comparable, I ui.ListValue[ToggleGroupItem[T]], P ToggleGroupProps](t Theme, selected *ui.Signal[[]T], items I, props P) ui.Element {
	if selected == nil {
		panic("nui: ToggleGroupMultiple requires a selection signal")
	}
	selection := ui.NewMemo(func() *choiceValues[T] { return choiceSnapshot(selected.Get()) })
	return toggleGroup(t, items, props, options[ToggleGroupOptions](props), func(key T) bool {
		_, on := selection.Get().positions[key]
		return on
	}, func(key T, _ bool) bool {
		selected.Set(selection.Peek().toggle(key))
		return true
	})
}

// toggleItems are a group's items as it shows them: their values in order,
// where each is, and the first and last that take the focus.
type toggleItems[T comparable] struct {
	all         []ToggleGroupItem[T]
	keys        []T
	at          map[T]int
	first, last int
}

func toggleGroup[T comparable](t Theme, items, props any, opts func() ToggleGroupOptions, isSelected func(T) bool, change func(T, bool) bool) ui.Element {
	list := listOf[ToggleGroupItem[T]](items)
	group := ui.NewMemoFunc(func() toggleItems[T] {
		all := list()
		g := toggleItems[T]{all: all, keys: make([]T, len(all)), at: make(map[T]int, len(all)), first: -1, last: -1}
		for i, item := range all {
			checkSelectionKey(item.Value)
			if _, seen := g.at[item.Value]; seen {
				panic("nui: ToggleGroup requires unique item values")
			}
			if item.Label == "" && item.AccessibleLabel == "" {
				panic("nui: icon-only ToggleGroup item requires AccessibleLabel")
			}
			g.keys[i], g.at[item.Value] = item.Value, i
			if !item.Disabled && !item.Loading {
				if g.first < 0 {
					g.first = i
				}
				g.last = i
			}
		}
		return g
	}, nil)
	keys := ui.NewMemoFunc(func() []T { return group.Get().keys }, slices.Equal)
	item := func(key T) ToggleGroupItem[T] {
		g := group.Get()
		if at, ok := g.at[key]; ok {
			return g.all[at]
		}
		return ToggleGroupItem[T]{Value: key}
	}
	isVertical := func() bool { return vertical(opts().Orientation) }
	slots := func() Slots { return opts().Slots }
	e := ui.Row().Role(ui.RoleGroup).
		Label(func() string { return opts().Label }).
		Description(func() string { return opts().Description }).
		Disabled(func() bool { return opts().Disabled }).
		Style(partStyle(t, ComponentToggleGroup, Root, slots, func() (look, s.Attr) {
			tk, o := t.Get(), opts()
			layout := s.Of(s.MinWidth(0), s.Direction(s.Horizontal))
			if isVertical() {
				layout = s.Of(layout, s.Direction(s.Vertical), s.Align(s.Stretch))
			}
			if o.Block {
				layout = s.Of(layout, s.Width(s.Fill), s.Align(s.Stretch))
			}
			return look{base: part{Gap: Set(tk.spacing(4))}}, layout
		}))
	// The items are one stop of Tab, among which the arrows of the
	// orientation move the focus, unless RovingFocus is false.
	follow(props, func() ui.Orientation {
		o := opts()
		switch {
		case !valueOr(o.RovingFocus, true):
			return 0
		case vertical(o.Orientation):
			return ui.Vertical
		}
		return ui.Horizontal
	}, func(o ui.Orientation) { e.FocusGroup(o) })
	e.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn()
		}
	})
	c := *ui.Current()
	// The items' toggles are toggles of their own, not parts of a FieldGroup
	// the group is in; they take its size.
	itemTheme := t.withScope(func(sc *scope) { sc.group = nil })
	e.Children(func() {
		ui.For(keys.Get, func(key T) T { return key }, func(key T) {
			it := func() ToggleGroupItem[T] { return item(key) }
			b := ui.ButtonBase().Role(ui.RoleToggleButton).FocusRing(false).
				Checked(func() bool { return isSelected(key) }).
				Disabled(func() bool { i := it(); return i.Disabled || i.Loading }).
				Busy(func() bool { return it().Loading }).
				Label(func() string { i := it(); return cmp.Or(i.AccessibleLabel, i.Label) })
			b.OnClick(func() {
				if change(key, !ui.Untrack(func() bool { return isSelected(key) })) {
					e.SetChanged()
				}
			})
			// Without Loop, the arrows stop at the first and the last item.
			b.OnKey(func(k ui.KeyEvent) bool {
				o := ui.Untrack(opts)
				if k.Mods != 0 || valueOr(o.Loop, true) || !valueOr(o.RovingFocus, true) {
					return false
				}
				back, next := ui.KeyUp, ui.KeyDown
				if !vertical(o.Orientation) {
					back, next = ui.KeyLeft, ui.KeyRight
					if ui.Untrack(c.Direction) == ui.RightToLeft {
						back, next = next, back
					}
				}
				g := ui.Untrack(group.Get)
				at, ok := g.at[key]
				boundary := ok && (k.Key == back && at == g.first || k.Key == next && at == g.last)
				if boundary {
					showKeyboardFocus(b)
				}
				return boundary
			})
			l := label{get: func() string { return it().Label }}
			l.text = func() ui.Element { return ui.Text(l.get) }
			buttonView(itemTheme, b, l, func() ButtonOptions {
				o, i, tk := opts(), it(), t.Get()
				config := configure(tk, ComponentToggleGroup, toggleFallback, ComponentTheme{Color: o.Color, Variant: o.Variant, Size: t.sizeIn(o.Size)})
				color, variant := cmp.Or(i.Color, config.Color), cmp.Or(i.Variant, config.Variant)
				activeVariant := cmp.Or(i.ActiveVariant, o.ActiveVariant)
				checkToggleVariants("ToggleGroup", config.Variant, variant, activeVariant)
				// The group's Item slot styles each toggle's root, and its
				// Label, Leading and Trailing the toggle's; the item's own
				// slots go over them. A block row shares its width.
				group := tk.components[ComponentToggleGroup].Slots
				layout := s.Attr{}
				if o.Block && !vertical(o.Orientation) {
					layout = s.Of(s.Width(0), s.MinWidth(0), s.Grow(1))
				}
				own := Slots{Root: s.Of(layout, group[Item], o.Slots[Item], i.Slots[Root])}
				for _, slot := range []Slot{Label, Leading, Trailing} {
					if a := s.Of(group[slot], o.Slots[slot], i.Slots[slot]); a != (s.Attr{}) {
						own[slot] = a
					}
				}
				return ToggleButtonOptions{
					Color: color, Variant: variant, Size: config.Size,
					ActiveColor: cmp.Or(i.ActiveColor, o.ActiveColor), ActiveVariant: activeVariant,
					Disabled: o.Disabled || i.Disabled, Loading: i.Loading, Block: o.Block, Square: valueOr(i.Square, o.Square),
					AccessibleLabel: i.AccessibleLabel, Leading: i.Leading, Trailing: i.Trailing, Avatar: i.Avatar,
					LoadingIcon: i.LoadingIcon, LoadingTrailing: i.LoadingTrailing, Animate: o.Animate,
					Slots: own,
				}.button(isSelected(key))
			}, ComponentToggle, toggleFallback)
		})
	})
	return e
}
