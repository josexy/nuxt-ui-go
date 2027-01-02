package nui

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type SelectOptions struct {
	Label, Placeholder, ErrorMessage string
	Disabled, Invalid                bool
	Color                            Color
	Variant                          Variant
	Size                             Size
	Leading, Trailing                *ui.SVG
	Avatar                           *AvatarOptions
	Loading, LoadingTrailing         bool
	LoadingIcon, SelectedIcon        *ui.SVG
	Highlight                        bool
	// Open is borrowed at mount; nil keeps opening local to the instance.
	Open     *ui.Signal[bool]
	Popup    PopoverOptions
	OnChange func()
	Decoration
}
type SelectProps interface {
	SelectOptions | func() SelectOptions
}

// Select chooses a typed value, including its zero. Model absence explicitly
// with Optional[T] or an option; labels are never used as business identities.
func Select[T comparable, I ui.ListValue[Option[T]], P SelectProps](t Theme, selected *ui.Signal[T], items I, props P) ui.Element {
	if selected == nil {
		panic("nui: Select requires a value signal")
	}
	return selectControl(t, selected, nil, items, props)
}

type choiceValues[T comparable] struct {
	keys      []T
	positions map[T]int
}

func choiceSnapshot[T comparable](keys []T) *choiceValues[T] {
	out := &choiceValues[T]{positions: make(map[T]int, len(keys))}
	for _, k := range keys {
		checkSelectionKey(k)
		if _, exists := out.positions[k]; !exists {
			out.positions[k] = len(out.keys)
			out.keys = append(out.keys, k)
		}
	}
	return out
}

// toggle returns the keys with key taken out, or put at the end. The result
// is a new slice: a published one never changes.
func (v *choiceValues[T]) toggle(key T) []T {
	if at, ok := v.positions[key]; ok {
		return slices.Delete(slices.Clone(v.keys), at, at+1)
	}
	return append(slices.Clone(v.keys), key)
}

func checkSelectionKey[T comparable](key T) {
	if key != key {
		panic("nui: selection values must be reflexive")
	}
}

func selectControl[T comparable](t Theme, single *ui.Signal[T], many *ui.Signal[[]T], items, props any) ui.Element {
	opts := options[SelectOptions](props)
	first := ui.Untrack(opts)
	open := first.Open
	if open == nil {
		open = ui.NewSignal(false)
	}
	sourceItems := listOf[Option[T]](items)
	source := ui.NewMemo(func() *optionSource[T] { return newOptionSource(sourceItems()) })
	selection := ui.NewMemo(func() *choiceValues[T] {
		if many != nil {
			return choiceSnapshot(many.Get())
		}
		return choiceSnapshot([]T{single.Get()})
	})
	label := ui.NewSignal("")
	known := map[T]string{}
	type labelUpdate struct {
		data   *optionSource[T]
		values *choiceValues[T]
	}
	ui.Watch(func() labelUpdate { return labelUpdate{source.Get(), selection.Get()} }, func(v, _ labelUpdate) {
		next := make(map[T]string, len(v.values.keys))
		labels := make([]string, 0, len(v.values.keys))
		for _, key := range v.values.keys {
			text, found := known[key]
			if at, ok := v.data.index[key]; ok {
				text, found = v.data.items[at].Label, true
			} else if !found && many != nil {
				text, found = fmt.Sprint(key), true
			}
			if found {
				next[key] = text
				labels = append(labels, text)
			}
		}
		known = next
		label.Set(strings.Join(labels, ", "))
	})
	root := ui.ButtonBase().Role(ui.RolePopUpButton).FocusRing(false).Expanded(open).Busy(func() bool { return opts().Loading })
	shown := func() string {
		if text := label.Get(); text != "" {
			return text
		}
		return opts().Placeholder
	}
	pointer := styleSelectTrigger(t, root, label, shown, opts, props, ComponentSelect, nil)
	root.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn()
		}
	})
	choose := func(key T) {
		o := ui.Untrack(opts)
		if o.Disabled || o.Loading || !root.Focused() {
			return
		}
		if _, ok := source.Peek().enabled(key); !ok {
			return
		}
		changed := false
		if many != nil {
			many.Set(selection.Peek().toggle(key))
			changed = true
		} else if single.Peek() != key {
			single.Set(key)
			changed = true
		}
		if changed {
			root.SetChanged()
		}
		if many == nil {
			open.Set(false)
		}
	}
	chosen := func(key T) bool { _, ok := selection.Get().positions[key]; return ok }
	rows := newOptionRows(t, ComponentSelect, root, source.Get, func() optionRowsOptions {
		o := opts()
		return optionRowsOptions{label: o.Label, size: t.sizeIn(o.Size), disabled: o.Disabled, loading: o.Loading, highlightOnHover: true, selectedIcon: o.SelectedIcon, slots: o.Slots}
	}, chosen, choose)
	preferred := func() Optional[T] {
		data, values := source.Peek(), selection.Peek()
		for _, key := range values.keys {
			if _, ok := data.enabled(key); ok {
				return Set(key)
			}
		}
		return Optional[T]{}
	}
	type popupState struct {
		open    bool
		options *optionSource[T]
	}
	ui.Watch(func() popupState { return popupState{open.Get(), source.Get()} }, func(v, prev popupState) {
		if !v.open {
			return
		}
		if prev.open {
			if active := rows.active.Peek(); active.Set {
				if _, ok := v.options.enabled(active.Value); ok {
					rows.highlight(active.Value)
					return
				}
			}
			rows.start(preferred(), false)
			return
		}
		if !root.Focused() {
			root.Focus()
		}
		if !root.Focused() {
			open.Set(false)
			return
		}
		rows.start(preferred(), false)
	})
	ui.Watch(root.Focused, func(on, was bool) {
		if !on && was && open.Peek() {
			open.Set(false)
		}
	})
	root.OnClick(func() { open.Set(!open.Peek()) })
	typeahead := func(text string) bool {
		if !open.Peek() {
			if single == nil {
				return false
			}
			rows.active.Set(preferred())
		}
		key, ok := rows.typeahead(text)
		if !ok {
			return false
		}
		if open.Peek() {
			rows.highlight(key)
		} else {
			choose(key)
		}
		return true
	}
	observeChoiceText(root, func(text string) {
		if typeahead(text) {
			pointer.Set(false)
			showKeyboardFocus(root)
		}
	})
	handleKey := func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyTab && open.Peek() {
			open.Set(false)
			return false
		}
		if many != nil && open.Peek() && (k.Mods == ui.Ctrl || k.Mods == ui.Super) && k.Key == ui.KeyA {
			if ui.Untrack(opts).Loading {
				return true
			}
			data := source.Peek()
			next := make([]T, 0, data.enabledCount)
			for _, o := range data.items {
				if !o.Disabled {
					next = append(next, o.Value)
				}
			}
			if !slices.Equal(next, selection.Peek().keys) {
				many.Set(next)
				root.SetChanged()
			}
			rows.move(ui.KeyEnd, false)
			return true
		}
		if k.Mods != 0 && k.Mods != ui.Shift {
			return false
		}
		switch k.Key {
		case ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd:
			if !open.Peek() {
				if k.Key == ui.KeyHome || k.Key == ui.KeyEnd {
					return false
				}
				open.Set(true)
			} else {
				rows.move(k.Key, false)
			}
			return true
		case ui.KeyEnter, ui.KeySpace:
			if open.Peek() {
				rows.activate()
				return true
			}
			return false
		}
		if ch := keyRune(k.Key); ch != 0 && k.Mods == 0 {
			return typeahead(string(ch))
		}
		return false
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if !handleKey(k) {
			return false
		}
		pointer.Set(false)
		showKeyboardFocus(root)
		return true
	})
	Popover(t, root, open, func() PopoverOptions {
		o := opts()
		p := o.Popup
		p.Disabled = p.Disabled || o.Disabled
		p.MatchAnchor = true
		if !p.MaxHeight.Set {
			p.MaxHeight = Set(float32(240))
		}
		panel := func() s.Attr { tk := t.Get(); return s.Of(s.Padding(tk.spacing(4)), s.Gap(0), o.Slots[Panel]) }
		p.Slots = mergeSlots(p.Slots, Slots{Panel: panel()})
		return p
	}, func() {
		// The option list keeps focus on the trigger, including when
		// a mouse click follows keyboard navigation.
		rows.make().ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
				pointer.Set(true)
			}
		}).Style(s.MaxHeight(func() float32 {
			p := opts().Popup
			return max(0, valueOr(p.MaxHeight, float32(240))-t.Get().spacing(8))
		}))
	})
	return root
}

// styleSelectTrigger reuses the text-field recipe and stable adornments, while
// its native ButtonBase retains activation and focus semantics.
func styleSelectTrigger(t Theme, root ui.Element, label *ui.Signal[string], shown func() string, opts func() SelectOptions, props any, id Component, showTrailing func() bool) *ui.Signal[bool] {
	input := func() InputOptions {
		o := opts()
		trailing := o.Trailing
		if trailing == nil {
			trailing = lucide.ChevronDown()
		}
		if showTrailing != nil && !showTrailing() {
			trailing = nil
			if o.LoadingTrailing && o.Leading == nil {
				o.Loading = false
			}
		}
		return InputOptions{Label: o.Label, Disabled: o.Disabled, Invalid: o.Invalid, ErrorMessage: o.ErrorMessage, Color: o.Color, Variant: o.Variant, Size: o.Size, Leading: o.Leading, Trailing: trailing, Avatar: o.Avatar, Loading: o.Loading, LoadingTrailing: o.LoadingTrailing, LoadingIcon: o.LoadingIcon, Highlight: o.Highlight, Decoration: o.Decoration}
	}
	_, static := props.(SelectOptions)
	field := textField{t: t, value: label, opts: input, static: static, id: id, e: root, placeholder: func(func() string) {}, readOnly: func(func() bool) {}, maxLength: func(int) {}}
	pointer := ui.NewSignal(false)
	field.focusVisible = func() bool { return root.FocusVisible() && !pointer.Get() }
	ui.Watch(root.Focused, func(on, _ bool) {
		if !on {
			pointer.Set(false)
		}
	})
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace || k.Key == ui.KeyEscape) {
			pointer.Set(false)
			showKeyboardFocus(root)
		}
		return false
	})
	field.make(props)
	root.Value(shown).Children(func() {
		ui.Text(shown).Style(partStyle(t, id, Label, func() Slots { return opts().Slots }, func() (look, s.Attr) {
			foreground := t.Get().Highlighted
			if label.Get() == "" {
				foreground = t.Get().Dimmed
			}
			return look{base: part{Foreground: Set(foreground)}}, s.Of(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		}))
	})
	return pointer
}
