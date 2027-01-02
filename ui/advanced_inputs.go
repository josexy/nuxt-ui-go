package nui

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

type tagKey struct {
	value      string
	occurrence int
}

func tagKeys(values []string) []tagKey {
	keys := make([]tagKey, len(values))
	counts := map[string]int{}
	for i, value := range values {
		keys[i] = tagKey{value, counts[value]}
		counts[value]++
	}
	return keys
}

// InputTagsOptions are an InputTags' options. The InputOptions configure the
// field typing a tag: MaxLength limits that draft, not the tags pasted.
type InputTagsOptions struct {
	InputOptions
	MaxTags                          int
	Separators                       string
	AddOnTab, AddOnBlur, Duplicate   bool
	AddOnPaste                       Optional[bool]
	OnTagsChange                     func([]string)
	DeleteIcon                       *ui.SVG
	ConvertValue, DisplayValue       func(string) string
	OnAddTag, OnRemoveTag, OnInvalid func(string)
}

// AddTags trims and deduplicates without changing the order of existing tags.
func AddTags(tags []string, text, separators string, limit int) []string {
	return appendTags(tags, text, InputTagsOptions{Separators: separators, MaxTags: limit})
}

func (o InputTagsOptions) separators() string {
	if o.Separators == "" {
		return ","
	}
	return o.Separators
}

func appendTags(tags []string, text string, o InputTagsOptions) []string {
	out := slices.Clone(tags)
	var members map[string]bool
	if !o.Duplicate {
		members = make(map[string]bool, len(tags))
		for _, tag := range tags {
			members[tag] = true
		}
	}
	separators := o.separators()
	for _, v := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(separators, r) }) {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if o.ConvertValue != nil {
			v = o.ConvertValue(v)
		}
		if v == "" || members[v] || o.MaxTags > 0 && len(out) >= o.MaxTags {
			if o.OnInvalid != nil {
				o.OnInvalid(v)
			}
			continue
		}
		out = append(out, v)
		if members != nil {
			members[v] = true
		}
	}
	return out
}

func insertedSeparator(before, after, separators string) bool {
	a, b := []rune(before), []rune(after)
	start := 0
	for start < len(a) && start < len(b) && a[start] == b[start] {
		start++
	}
	endA, endB := len(a), len(b)
	for endA > start && endB > start && a[endA-1] == b[endB-1] {
		endA--
		endB--
	}
	return strings.ContainsAny(string(b[start:endB]), separators)
}

type InputTagsProps interface {
	InputTagsOptions | func() InputTagsOptions
}

// InputTagsElement is a mounted tag field. Input owns native text editing;
// style Element to size the complete field. Neither belongs in an app model.
type InputTagsElement struct {
	ui.Element
	Input *ui.TextInputElement
}

func (e *InputTagsElement) Focus(options ...ui.FocusOptions) { e.Input.Focus(options...) }

type tagSnapshot struct {
	keys  []tagKey
	index map[tagKey]int
}

// tagRemoveStyle is shared by the inline tags and InputMenu's selected tags.
func tagRemoveStyle(tk Tokens, size float32) s.Attr {
	return s.Of(s.Width(size), s.Height(size), s.Padding(0), s.Radius(tk.radius(2)),
		s.Background(s.Transparent), s.TextColor(tk.Dimmed), tk.fadeColors(),
		s.Hover(s.Background(tk.Accented.Alpha(.75)), s.TextColor(tk.Text)))
}

func InputTags[P InputTagsProps](t Theme, value *ui.Signal[[]string], props P) *InputTagsElement {
	if value == nil {
		panic("nui: InputTags requires a value signal")
	}
	opts := options[InputTagsOptions](props)
	query := ui.NewSignal("")
	active := ui.NewSignal(Optional[tagKey]{})
	data := ui.NewMemo(func() *tagSnapshot {
		keys := tagKeys(value.Get())
		m := make(map[tagKey]int, len(keys))
		for i, key := range keys {
			m[key] = i
		}
		return &tagSnapshot{keys, m}
	})
	root := ui.Row().Role(ui.RoleGroup).Disabled(func() bool { return opts().Disabled })
	var editor *ui.TextInputElement
	c := ui.Current()
	direction := *c
	messageCheck := message("checkValue")
	closed := false
	ui.OnCleanup(func() { closed = true })
	mutable := func() bool { o := ui.Untrack(opts); return !o.Disabled && !o.ReadOnly && !ui.Untrack(t.disabledIn) }
	emit := func(next []string) {
		if !slices.Equal(value.Peek(), next) {
			value.Set(next)
			if fn := ui.Untrack(opts).OnTagsChange; fn != nil {
				fn(slices.Clone(next))
			}
		}
	}
	add := func(text string, clearDraft bool) bool {
		if !mutable() {
			return false
		}
		o := ui.Untrack(opts)
		before := value.Peek()
		next := appendTags(before, text, o)
		added := next[len(before):]
		if len(added) == 0 {
			return false
		}
		emit(next)
		if clearDraft {
			query.Set("")
		}
		active.Set(Optional[tagKey]{})
		if o.OnAddTag != nil {
			for _, v := range added {
				o.OnAddTag(v)
			}
		}
		return true
	}
	remove := func(key tagKey) {
		if !mutable() {
			return
		}
		i, ok := data.Peek().index[key]
		if !ok {
			return
		}
		removed := value.Peek()[i]
		emit(slices.Delete(slices.Clone(value.Peek()), i, i+1))
		active.Set(Optional[tagKey]{})
		if fn := ui.Untrack(opts).OnRemoveTag; fn != nil {
			fn(removed)
		}
		editor.Focus()
	}
	inputOpts := func() InputOptions { return opts().InputOptions }
	field := textField{t: t, id: ComponentInputTags, opts: inputOpts}
	lk := ui.NewMemoFunc(func() fieldLook {
		return field.look(t.Get(), inputOpts(), root.FocusWithin(), false, direction.Direction() == ui.RightToLeft)
	}, nil)
	slots := func() Slots { return opts().Slots }
	root.Style(partStyle(t, ComponentInputTags, Root, slots, func() (look, s.Attr) {
		l := lk.Get()
		return l.root, s.Of(t.Get().fadeColors(), s.MinWidth(0), s.PaddingX(l.m.X), s.Gap(l.m.Gap), s.Align(s.Center))
	}))
	var tagFocused Optional[tagKey]
	typing := false
	root.Children(func() {
		adornment := func(leading bool) {
			slot := Trailing
			if leading {
				slot = Leading
			}
			iconSpec := func() iconPart {
				p := field.parts(t.Get(), inputOpts())
				if leading {
					return p.leading
				}
				return p.trailing
			}
			ui.DynamicOn(iconSpec, func(p iconPart) {
				if p.icon != nil {
					buttonIcon(p).Style(partStyle(t, ComponentInputTags, slot, slots, func() (look, s.Attr) {
						l := lk.Get()
						return look{base: part{Foreground: Set(t.Get().Dimmed)}}, s.Of(s.Width(l.m.Icon), s.Height(l.m.Icon), s.NoShrink(true))
					}))
				}
			})
			if leading {
				ui.Show(func() bool { return field.parts(t.Get(), inputOpts()).avatarShown }, func() {
					avatar(t, avatarIn(func() *AvatarOptions { return opts().Avatar }), func() float32 { return lk.Get().m.Icon }, false).
						Style(partStyle(t, ComponentInputTags, Leading, slots, func() (look, s.Attr) { return look{}, s.Attr{} }))
				})
			}
		}
		adornment(true)
		// Observe the private row so callers can observe the editor too.
		// History can restore pasted separators without typing them.
		ui.Row().ObserveInput(func(ev ui.InputEvent) {
			typing = ev.Kind == ui.InputText || ev.Kind == ui.InputCompose
		}).Style(partStyle(t, ComponentInputTags, Body, slots, func() (look, s.Attr) {
			return look{}, s.Of(s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(lk.Get().m.Gap))
		})).Children(func() {
			ui.For(func() []tagKey { return data.Get().keys }, func(key tagKey) tagKey { return key }, func(key tagKey) {
				label := func() string {
					if f := opts().DisplayValue; f != nil {
						return f(key.value)
					}
					return key.value
				}
				chip := ui.Row().Role(ui.RoleGroup).Label(label).Style(partStyle(t, ComponentInputTags, Item, slots, func() (look, s.Attr) {
					tk, l := t.Get(), lk.Get()
					background := tk.Elevated
					if a := active.Get(); a.Set && a.Value == key {
						background = tk.Accented
					}
					return look{base: part{Background: Set(background), Foreground: Set(tk.Text), Radius: Set(tk.radius(4))}}, s.Of(s.MinWidth(0), s.Padding(2, 6), s.Gap(4), s.Align(s.Center), s.FontSize(l.m.Font))
				}))
				chip.Children(func() {
					ui.Text(label).Style(partStyle(t, ComponentInputTags, Label, slots, func() (look, s.Attr) { return look{}, s.MinWidth(0) }))
					del := ui.ButtonBase().Label(namedMessage("removeNamed", label)).Disabled(func() bool { return opts().ReadOnly }).Style(partStyle(t, ComponentInputTags, Close, slots, func() (look, s.Attr) {
						return look{extraStates: []func(...s.Attr) s.Attr{s.Hover}}, tagRemoveStyle(t.Get(), lk.Get().m.Icon)
					})).OnClick(func() { remove(key) })
					del.OnFocus(func(in bool) {
						if in {
							tagFocused = Set(key)
						} else if _, exists := data.Peek().index[key]; exists && tagFocused == Set(key) {
							tagFocused = Optional[tagKey]{}
						}
					})
					del.Children(func() {
						ui.DynamicOn(func() *ui.SVG {
							if icon := opts().DeleteIcon; icon != nil {
								return icon
							}
							return lucide.X()
						}, func(icon *ui.SVG) {
							ui.Icon(icon).Style(partStyle(t, ComponentInputTags, Indicator, slots, func() (look, s.Attr) { return look{}, s.Of(s.Width(s.Fill), s.Height(s.Fill)) }))
						})
					})
					del.OnKey(func(k ui.KeyEvent) bool {
						if k.Mods == 0 && (k.Key == ui.KeyBackspace || k.Key == ui.KeyDelete) {
							remove(key)
							return true
						}
						return false
					})
				})
			})
			editor = ui.TextInputBase(query).Placeholder(func() string { return opts().Placeholder }).ReadOnly(func() bool { return opts().ReadOnly }).Password(func() bool { return opts().Password })
			bindFormEditor(t, editor)
			editor.Label(func() string { return opts().Label }).FocusRing(false).Error(func() string {
				o := opts()
				if err := inheritedFieldError(t, o.ErrorMessage); err != "" {
					return err
				}
				if o.Invalid {
					return messageCheck()
				}
				return ""
			})
			editor.Style(partStyle(t, ComponentInputTags, Editor, slots, func() (look, s.Attr) {
				l := lk.Get()
				return look{}, s.Of(s.MinWidth(40), s.Basis(80), s.Grow(1), s.Height(l.m.Line), s.Padding(0), s.Background(s.Transparent), s.BorderWidth(0), s.FontSize(l.m.Font), s.TextColor(t.Get().Highlighted), s.PlaceholderColor(t.Get().Dimmed))
			}))
			follow(props, func() int { return opts().MaxLength }, func(n int) { editor.MaxLength(n) })
			if control := bindField(t, editor.Element, func() string { return opts().Label }); control != nil {
				check := message("checkValue")
				control.edit = func() formEdit {
					o := opts()
					v := formEdit{draft: query.Get(), error: o.ErrorMessage}
					if v.error == "" && o.Invalid {
						v.error, v.key = check(), "checkValue"
					}
					return v
				}
			}
		})
		ui.Show(func() bool { return clearable(inputOpts()) && query.Get() != "" }, func() {
			name := namedMessage("clearNamed", func() string { return opts().Label })
			ui.ButtonBase().Label(func() string {
				if label := opts().ClearLabel; label != "" {
					return label
				}
				return name()
			}).TabStop(false).KeepFocus().Style(s.Padding(0), s.Background(s.Transparent)).OnClick(func() {
				editor.ReplaceText(0, len([]rune(query.Peek())), "")
				editor.Focus()
				if fn := ui.Untrack(opts).OnClear; fn != nil {
					fn()
				}
			}).Children(func() {
				ui.Icon(lucide.X()).Style(s.Dynamic(func() s.Attr {
					tk, d := t.Get(), lk.Get().m.Icon
					return s.Of(s.Width(d), s.Height(d), s.TextColor(tk.Muted))
				}))
			})
		})
		adornment(false)
	})
	previous := ""
	root.OnClick(func() { editor.Focus() })
	editor.OnChange(func() {
		text := query.Peek()
		o := ui.Untrack(opts)
		active.Set(Optional[tagKey]{})
		if typing && insertedSeparator(previous, text, o.separators()) {
			if !add(text, true) {
				query.Set(strings.TrimFunc(text, func(r rune) bool { return strings.ContainsRune(o.separators(), r) }))
			}
		}
		previous, typing = query.Peek(), false
		if o.OnChange != nil {
			o.OnChange(text)
		}
	})
	ui.Watch(query.Get, func(text, _ string) { previous = text })
	editor.OnSubmit(func() {
		text := query.Peek()
		add(text, true)
		if fn := ui.Untrack(opts).OnSubmit; fn != nil {
			fn(text)
		}
	})
	editor.OnPaste(func(text string) bool {
		if !valueOr(ui.Untrack(opts).AddOnPaste, false) {
			return false
		}
		if !mutable() {
			return false
		}
		add(text, false)
		return true
	})
	rejectedTab := false
	editor.OnTextKey(func(k ui.TextKey) bool {
		o := ui.Untrack(opts)
		if !mutable() {
			return false
		}
		if o.AddOnTab && k.Key == ui.KeyTab && (k.Mods == 0 || k.Mods == ui.Shift) && k.Text() != "" {
			if add(k.Text(), true) {
				return true
			}
			// Let MyGo move focus. Blur must not retry the same rejected batch.
			rejectedTab = true
			c.Post(func() { rejectedTab = false })
			return false
		}
		if k.Mods != 0 {
			active.Set(Optional[tagKey]{})
			return false
		}
		start, end := editor.TextSelection()
		if start != 0 || end != 0 {
			active.Set(Optional[tagKey]{})
			return false
		}
		d := data.Peek()
		if len(d.keys) == 0 {
			return false
		}
		at := -1
		if a := active.Peek(); a.Set {
			if i, ok := d.index[a.Value]; ok {
				at = i
			}
		}
		switch k.Key {
		case ui.KeyBackspace, ui.KeyDelete:
			if at >= 0 {
				remove(d.keys[at])
				return true
			}
			if k.Key == ui.KeyBackspace {
				active.Set(Set(d.keys[len(d.keys)-1]))
				return true
			}
		case ui.KeyLeft, ui.KeyRight:
			back := (k.Key == ui.KeyLeft) != (ui.Untrack(direction.Direction) == ui.RightToLeft)
			if at < 0 {
				if !back {
					return false
				}
				at = len(d.keys)
			}
			if back {
				at = max(0, at-1)
			} else {
				at++
			}
			if at >= len(d.keys) {
				active.Set(Optional[tagKey]{})
			} else {
				active.Set(Set(d.keys[at]))
			}
			return true
		case ui.KeyHome, ui.KeyEnd:
			if at >= 0 {
				at = 0
				if k.Key == ui.KeyEnd {
					at = len(d.keys) - 1
				}
				active.Set(Set(d.keys[at]))
				return true
			}
		default:
			active.Set(Optional[tagKey]{})
		}
		return false
	})
	editor.OnFocus(func(in bool) {
		if !in && !closed {
			active.Set(Optional[tagKey]{})
			if !rejectedTab && ui.Untrack(opts).AddOnBlur {
				add(query.Peek(), true)
			}
		}
	})
	ui.Watch(data.Get, func(d, _ *tagSnapshot) {
		if a := active.Peek(); a.Set {
			if _, ok := d.index[a.Value]; !ok {
				active.Set(Optional[tagKey]{})
			}
		}
		if tagFocused.Set {
			if _, ok := d.index[tagFocused.Value]; !ok {
				tagFocused = Optional[tagKey]{}
				editor.Focus()
			}
		}
	})
	return &InputTagsElement{root, editor}
}
