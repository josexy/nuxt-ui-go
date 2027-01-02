package nui

import (
	"math"
	"unicode/utf8"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
)

// InputOptions are an Input's options, and a Textarea's with
// TextareaOptions.
type InputOptions struct {
	// Label names the field for assistive technology; Placeholder shows
	// while it is empty, in Dimmed.
	Label, Placeholder string
	// ErrorMessage marks the field invalid and is read as why; Invalid
	// marks it with a generic message. To show text below the field, use
	// FormField's Error.
	ErrorMessage string
	// ReadOnly keeps the text from being changed: it can still be
	// selected and copied.
	Disabled, ReadOnly, Invalid bool
	// Password hides the text of a one-line field. Textarea and InputMenu do
	// not support it and panic.
	Password bool
	// Clearable shows a button clearing the text while there is any and
	// the field is not read-only; ClearLabel names it.
	Clearable  bool
	ClearLabel string
	Color      Color
	Variant    Variant
	Size       Size
	Leading    *ui.SVG
	Trailing   *ui.SVG
	// Avatar shows when there is no leading icon or leading loading icon.
	Avatar *AvatarOptions
	// Loading shows a turning LoadingIcon at the start, or at the end with
	// LoadingTrailing unless Leading is set. The field stays editable.
	Loading         bool
	LoadingIcon     *ui.SVG
	LoadingTrailing bool
	// Highlight keeps the accent border while the field is not focused;
	// an invalid field's error border wins.
	Highlight bool
	// MaxLength is the most UTF-16 code units the user can insert; 0 or
	// less is no limit. It does not cut a value the app sets.
	MaxLength int
	// OnChange runs with the text after each change of the user's:
	// typing, pasting, cutting, clearing, undoing or redoing an edit.
	// Application writes are silent.
	OnChange func(string)
	// OnSubmit runs with the text as Enter is pressed in an Input, or
	// Cmd+Enter (Ctrl+Enter) in a Textarea.
	OnSubmit func(string)
	// OnClear runs after the clear button empties the field.
	OnClear func()
	Decoration
}

// InputProps is what Input takes for its options: options set once, or a
// function giving them, which the input follows.
type InputProps interface {
	InputOptions | func() InputOptions
}

// TextareaOptions are a Textarea's options: an Input's, and its rows.
type TextareaOptions struct {
	InputOptions
	// Rows is how many lines high the text area is, 3 when 0 or less.
	// With AutoResize it grows with its text up to MaxRows (no limit when
	// 0 or less), past which it scrolls.
	Rows, MaxRows int
	AutoResize    bool
}

// TextareaProps is what Textarea takes for its options: options set once,
// or a function giving them.
type TextareaProps interface {
	TextareaOptions | func() TextareaOptions
}

// Input edits value in a one-line Nuxt UI text field: the field itself,
// which takes the focus, with its icons, avatar, loading icon and clear
// button inside it. Style it, focus it and edit its text through the
// element it returns. props are InputOptions, or a function returning
// them, which it follows in place, keeping the caret, the selection and
// what is being composed.
func Input[P InputProps](t Theme, value *ui.Signal[string], props P) *ui.TextInputElement {
	if value == nil {
		panic("nui: Input requires a value signal")
	}
	opts := options[InputOptions](props)
	e := ui.TextInputBase(value)
	bindFormEditor(t, e)
	trackComposition(e, value)
	_, static := any(props).(InputOptions)
	if static {
		if p := ui.Untrack(opts).Password; p {
			e.Password(true)
		}
	} else {
		e.Password(func() bool { return opts().Password })
	}
	e.OnSubmit(func() {
		if f := ui.Untrack(opts).OnSubmit; f != nil {
			f(value.Peek())
		}
	})
	field := textField{
		t: t, value: value, opts: opts, static: static, id: ComponentInput,
		e: e.Element, placeholder: func(v func() string) { e.Placeholder(v) },
		readOnly: func(v func() bool) { e.ReadOnly(v) }, maxLength: func(n int) { e.MaxLength(n) },
		clear: func() { e.ReplaceText(0, math.MaxInt, "") },
	}
	field.make(props)
	return e
}

// Textarea edits value in a Nuxt UI text area of Rows lines, which grows
// with AutoResize, as Input edits a line. Enter starts a new line.
func Textarea[P TextareaProps](t Theme, value *ui.Signal[string], props P) *ui.TextAreaElement {
	if value == nil {
		panic("nui: Textarea requires a value signal")
	}
	all := options[TextareaOptions](props)
	opts := func() InputOptions {
		o := all().InputOptions
		if o.Password {
			panic("nui: Textarea does not support Password")
		}
		return o
	}
	e := ui.TextAreaBase(value)
	bindFormEditor(t, e)
	trackComposition(e, value)
	e.OnSubmit(func() {
		if f := ui.Untrack(opts).OnSubmit; f != nil {
			f(value.Peek())
		}
	})
	follow(props, func() [2]int {
		o := all()
		rows := o.Rows
		if rows <= 0 {
			rows = 3
		}
		most := rows
		if o.AutoResize {
			most = o.MaxRows
			if most <= 0 {
				// MyGo takes a maximum of 0 as no bounds at all, the
				// minimum too.
				most = math.MaxInt32
			}
			most = max(most, rows)
		}
		return [2]int{rows, most}
	}, func(l [2]int) { e.Lines(l[0], l[1]) })
	_, static := any(props).(TextareaOptions)
	field := textField{
		t: t, value: value, opts: opts, static: static, id: ComponentTextarea, multi: true,
		e: e.Element, placeholder: func(v func() string) { e.Placeholder(v) },
		readOnly: func(v func() bool) { e.ReadOnly(v) }, maxLength: func(n int) { e.MaxLength(n) },
		clear: func() { e.ReplaceText(0, math.MaxInt, "") },
	}
	field.make(props)
	return e
}

// A button and an editor can have unrelated themes. Look up only the
// current composition of their window, without owning either lifetime.
// All reads and writes run on MyGo's UI thread.
var composingEditors = map[weak.Pointer[ui.Context]]weak.Pointer[pendingEdit]{}

type pendingEdit struct{ commit func() }

func commitComposition(c *ui.Context) {
	if edit := composingEditors[weak.Make(c)].Value(); edit != nil {
		edit.commit()
	}
}

func trackComposition[T interface {
	Composing() bool
	Focused() bool
	TextSelection() (int, int)
	SetTextSelection(int, int) T
}](editor T, value *ui.Signal[string]) {
	c := ui.Current()
	ui.Watch(editor.Composing, func(on, _ bool) {
		if !on {
			return
		}
		window := weak.Make(c)
		edit := &pendingEdit{}
		edit.commit = func() {
			if !editor.Focused() || !editor.Composing() {
				return
			}
			// MyGo commits before moving the caret. Keep the caret after
			// the accepted runes, including when MaxLength cuts the edit.
			at, _ := editor.TextSelection()
			suffix := utf8.RuneCountInString(value.Peek()) - at
			editor.SetTextSelection(at, at)
			// OnChange can remove this editor or start a new edit.
			if composingEditors[window].Value() != edit {
				return
			}
			if end := utf8.RuneCountInString(value.Peek()) - suffix; end > at {
				editor.SetTextSelection(end, end)
			}
		}
		composingEditors[window] = weak.Make(edit)
		ui.OnCleanup(func() {
			if composingEditors[window].Value() == edit {
				delete(composingEditors, window)
			}
		})
	})
}

// textField gives a text input or a text area the look, the parts and
// the behaviour of a Nuxt UI field. The element is the field: the
// leading and trailing parts are inside it, placed over its padding, as
// in Nuxt's input and MyGo's SearchField.
type textField struct {
	t      Theme
	value  *ui.Signal[string]
	opts   func() InputOptions
	static bool
	id     Component
	multi  bool
	e      ui.Element
	// The editing calls of the element's own type.
	placeholder func(func() string)
	readOnly    func(func() bool)
	maxLength   func(int)
	clear       func()
	// Choice fields can clear a selection even while the query is empty,
	// and give the trailing part a native action opening their options.
	extraClear func() bool
	freeText   func() bool
	clearIcon  func() *ui.SVG
	toggle     func()
	// Popup buttons use keyboard visibility while editable fields show focus within.
	focusVisible func() bool
	// An embedded step button can hold pointer focus without editing text.
	pointerStep *ui.Signal[Slot]
	// Compound editors reserve space for mounted controls inside the field.
	padding func() (start, end float32)
	attrs   func() s.Attr
	edit    func() formEdit
}

// fieldLook is a field's look for some tokens and options.
type fieldLook struct {
	root, leading, trailing look
	m                       controlMetrics
	// start and end are the padding before and after the text, which
	// leaves room for the parts at either end; clear is the inset of the
	// clear button from the end.
	start, end, clear    float32
	startExtra, endExtra float32
}

// fieldParts says what shows at each end of a field.
type fieldParts struct {
	leading, trailing iconPart
	// avatar is the explicit size of the avatar shown at the start, if
	// any; avatarShown says whether one shows.
	avatar      Size
	avatarShown bool
}

func (f textField) parts(tk Tokens, o InputOptions) fieldParts {
	var p fieldParts
	loadingLeading := o.Loading && (!o.LoadingTrailing || o.Leading != nil)
	loader := func() iconPart {
		icon := o.LoadingIcon
		if icon == nil {
			icon = lucide.LoaderCircle()
		}
		lp := iconPart{icon: icon, spin: true}
		if tk.fades() {
			lp.period = max(tk.Motion.Spin, 0)
		}
		return lp
	}
	switch {
	case loadingLeading:
		p.leading = loader()
	case o.Leading != nil:
		p.leading = iconPart{icon: o.Leading}
	case o.Avatar != nil:
		p.avatarShown, p.avatar = true, o.Avatar.Size
	}
	switch {
	case o.Loading && !loadingLeading:
		p.trailing = loader()
	case o.Trailing != nil:
		p.trailing = iconPart{icon: o.Trailing}
	}
	return p
}

func checkFieldVariant(v Variant) {
	switch v {
	case Outline, Soft, Subtle, Ghost, None:
	default:
		panic("nui: fields support outline, soft, subtle, ghost and none")
	}
}

// fieldColor is a field's accent: its colour, or the inverted background
// for Neutral.
func fieldColor(tk Tokens, c Color) s.Color {
	if c == Neutral {
		return tk.InvertedBackground
	}
	return tk.color(c)
}

func (f textField) isSelectTrigger() bool {
	return f.id == ComponentSelect || f.id == ComponentSelectMenu
}

func fieldHover(id Component) func(...s.Attr) s.Attr {
	// SelectMenu's clear button sits over the trigger as a sibling.
	if id == ComponentSelectMenu {
		return s.GroupHover
	}
	return s.Hover
}

// Editor and Trigger are styled on the same element as Root. Their constant
// slot overrides must also win over the field's hover background.
func fieldOverlay(id Component) look {
	return look{extraStates: []func(...s.Attr) s.Attr{fieldHover(id)}}
}

func (f textField) look(tk Tokens, o InputOptions, focused, cleared bool, rtl bool) fieldLook {
	invalid := o.Invalid || inheritedFieldError(f.t, o.ErrorMessage) != ""
	sc := f.t.inScope()
	config, l := resolve(tk, f.id, ComponentTheme{Color: Primary, Size: MD, Variant: Outline}, ComponentTheme{Color: o.Color, Size: f.t.sizeIn(o.Size), Variant: o.Variant}, []layer{{fieldHover(f.id), state{hover: true}}}, func(v ComponentTheme, st state) parts {
		checkFieldVariant(v.Variant)
		m := buttonMetrics(tk, v.Size)
		root := controlStyle(tk, m)
		root.PaddingX, root.Gap = Optional[float32]{}, Optional[float32]{}
		root.Weight = Set(400)
		root.Foreground = Set(tk.Highlighted)
		root.Background = Set(s.Transparent)
		root.BorderWidth = Set(float32(0))
		root.BorderColor = Set(tk.BorderAccented)
		lit := focused || st.hover
		// Nuxt's Select and SelectMenu add hover fills to the two bordered
		// variants they inherit from Input. Focus alone leaves that fill unchanged.
		triggerHover := st.hover && f.isSelectTrigger()
		switch v.Variant {
		case Outline:
			root.Background = Set(tk.Background)
			if triggerHover {
				root.Background = Set(tk.Elevated)
			}
			root.BorderWidth = Set(float32(1))
		case Soft:
			root.Background = Set(tk.Elevated.Alpha(.5))
			if lit {
				root.Background = Set(tk.Elevated)
			}
		case Subtle:
			root.Background = Set(tk.Elevated)
			if triggerHover {
				root.Background = Set(tk.Accented.Alpha(.75))
			}
			root.BorderWidth = Set(float32(1))
		case Ghost:
			if lit {
				root.Background = Set(tk.Elevated)
			}
		}
		accent := fieldColor(tk, v.Color)
		switch {
		case invalid:
			root.BorderWidth, root.BorderColor = Set(float32(1)), Set(tk.Error)
		case o.Highlight:
			root.BorderWidth, root.BorderColor = Set(float32(1)), Set(accent)
		case focused && root.BorderWidth.Value > 0:
			root.BorderColor = Set(accent)
		}
		if focused && v.Variant != None {
			ring := v.Color
			if invalid {
				ring = Error
			}
			c := fieldColor(tk, ring)
			if !tk.HighContrast {
				c = c.Alpha(.25)
			}
			root.ring = Set(c)
		}
		if sc.group != nil {
			root = grouped(root, sc.group(), rtl)
		}
		return parts{Root: root, Leading: {Foreground: Set(tk.Dimmed)}, Trailing: {Foreground: Set(tk.Dimmed)}}
	})
	m := buttonMetrics(tk, config.Size)
	p := f.parts(tk, o)
	step := m.Icon + m.Gap
	start, end := m.X, m.X
	switch {
	case p.leading.icon != nil:
		start += step
	case p.avatarShown:
		d := m.Icon
		if p.avatar != SizeDefault {
			d = avatarSize(tk, p.avatar)
		}
		start += d + m.Gap
	}
	if p.trailing.icon != nil && (!cleared || f.toggle == nil) {
		end += step
	}
	var startExtra, endExtra float32
	if f.padding != nil {
		startExtra, endExtra = f.padding()
		start += startExtra
		end += endExtra
	}
	clear := end
	if cleared {
		end += step
	}
	return fieldLook{root: l[Root], leading: l[Leading], trailing: l[Trailing], m: m, start: start, end: end, clear: clear, startExtra: startExtra, endExtra: endExtra}
}

// clearable reports whether o shows a clear button while there is text.
func clearable(o InputOptions) bool { return o.Clearable && !o.ReadOnly }

func (f textField) make(props any) {
	t, e, opts := f.t, f.e, f.opts
	c := *ui.Current()
	rtl := func() bool { return c.Direction() == ui.RightToLeft }
	first := ui.Untrack(opts)
	if f.static {
		if first.Label != "" {
			e.Label(first.Label)
		}
		if first.Placeholder != "" {
			f.placeholder(func() string { return first.Placeholder })
		}
		if first.ReadOnly {
			f.readOnly(func() bool { return true })
		}
		if first.Disabled {
			e.Disabled(true)
		}
	} else {
		e.Label(func() string { return opts().Label })
		f.placeholder(func() string { return opts().Placeholder })
		f.readOnly(func() bool { return opts().ReadOnly })
		e.Disabled(func() bool { return opts().Disabled })
	}
	follow(props, func() int { return opts().MaxLength }, f.maxLength)
	check := message("checkValue")
	e.Error(func() string {
		o := opts()
		if err := inheritedFieldError(t, o.ErrorMessage); err != "" {
			return err
		}
		if o.Invalid {
			return check()
		}
		return ""
	})
	focusOnKeys(e, ui.KeyEscape).FocusRing(false)
	if control := bindField(t, e, func() string { return opts().Label }); control != nil {
		control.edit = func() formEdit {
			if f.edit != nil {
				return f.edit()
			}
			o := opts()
			edit := formEdit{error: o.ErrorMessage}
			// Selection labels may change with the locale or a new option
			// snapshot. FormField.Value already tracks the selected ID.
			if !f.isSelectTrigger() && (f.freeText == nil || f.freeText()) {
				edit.draft = f.value.Get()
			}
			if edit.error == "" && o.Invalid {
				edit.error, edit.key = check(), "checkValue"
			}
			return edit
		}
	}
	e.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(f.value.Peek())
		}
	})
	// The clear button shows while there is text: its room in the padding
	// changes as the text empties and fills, not as each key is typed.
	hasText := ui.NewMemo(func() bool { return f.value.Get() != "" })
	canClear := func() bool { return hasText.Get() || f.extraClear != nil && f.extraClear() }
	cleared := func() bool { return clearable(opts()) && canClear() }
	focus := f.focusVisible
	if focus == nil {
		focus = e.FocusWithin
	}
	lk := ui.NewMemoFunc(func() fieldLook {
		focused := focus() && (f.pointerStep == nil || f.pointerStep.Get() == "")
		return f.look(t.Get(), opts(), focused, cleared(), rtl())
	}, nil)
	slots := func() Slots { return opts().Slots }
	root := partAttrs(t, f.id, Root, slots, func() (look, s.Attr) {
		l := lk.Get()
		extra := s.Attr{}
		if f.attrs != nil {
			extra = f.attrs()
		}
		return l.root, s.Of(t.Get().fadeColors(), s.PaddingStart(l.start), s.PaddingEnd(l.end), s.PlaceholderColor(t.Get().Dimmed), s.MinWidth(0), extra)
	})
	editor := partAttrs(t, f.id, Editor, slots, func() (look, s.Attr) { return fieldOverlay(f.id), s.Attr{} })
	e.Style(s.Dynamic(func() s.Attr { return s.Of(root(), editor()) }))

	// at places a part at an end of the field, over its padding: centred
	// across a line, or at the first line of a text area.
	at := func(inset func(fieldLook) float32, end bool) s.Attr {
		return s.Dynamic(func() s.Attr {
			l := lk.Get()
			side := s.InsetStart(inset(l))
			if end {
				side = s.InsetEnd(inset(l))
			}
			if f.multi {
				return s.Of(s.Position(s.Absolute), s.Top(l.m.Y), side)
			}
			return s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Justify(s.Center), side)
		})
	}
	iconStyle := func(slot Slot, part func(fieldLook) look) s.Attr {
		return partStyle(t, f.id, slot, slots, func() (look, s.Attr) {
			l := lk.Get()
			return part(l), s.Of(s.Width(l.m.Icon), s.Height(l.m.Icon), s.NoShrink(true))
		})
	}
	partsOf := ui.NewMemo(func() fieldParts { return f.parts(t.Get(), opts()) })
	e.Children(func() {
		ui.Box().Style(at(func(l fieldLook) float32 { return l.m.X + l.startExtra }, false)).Children(func() {
			ui.DynamicOn(func() iconPart {
				p := partsOf.Get()
				if p.leading.icon != nil {
					return p.leading
				}
				return iconPart{avatar: p.avatarShown}
			}, func(p iconPart) {
				switch {
				case p.icon != nil:
					buttonIcon(p).Style(iconStyle(Leading, func(l fieldLook) look { return l.leading }))
				case p.avatar:
					avatar(t, avatarIn(func() *AvatarOptions { return opts().Avatar }), func() float32 { return lk.Get().m.Icon }, false).
						Style(partStyle(t, f.id, Leading, slots, func() (look, s.Attr) { return lk.Get().leading, s.Attr{} }))
				}
			})
		})
		ui.Show(cleared, func() {
			name := namedMessage("clearNamed", func() string { return opts().Label })
			plain := message("clear")
			ui.Box().Style(at(func(l fieldLook) float32 { return l.clear }, true)).Children(func() {
				// The clear button is no stop of Tab and leaves the focus in
				// the field, as MyGo's SearchField's.
				ui.Box().Role(ui.RoleButton).
					Label(func() string {
						o := opts()
						switch {
						case o.ClearLabel != "":
							return o.ClearLabel
						case o.Label != "":
							return name()
						}
						return plain()
					}).
					OnClick(func() {
						if ui.Untrack(canClear) {
							f.clear()
						}
						e.Focus()
						if fn := ui.Untrack(opts).OnClear; fn != nil {
							fn()
						}
					}).
					Style(s.Dynamic(func() s.Attr {
						l := lk.Get()
						return s.Of(s.Width(l.m.Icon), s.Height(l.m.Icon), s.Cursor(s.CursorDefault), s.TextColor(t.Get().Muted))
					})).
					Children(func() {
						ui.DynamicOn(func() *ui.SVG {
							if f.clearIcon != nil {
								if icon := f.clearIcon(); icon != nil {
									return icon
								}
							}
							return lucide.X()
						}, func(icon *ui.SVG) { ui.Icon(icon).Style(s.Width(s.Fill), s.Height(s.Fill)) })
					})
			})
		})
		trailing := ui.Box().Style(at(func(l fieldLook) float32 { return l.m.X + l.endExtra }, true))
		if f.toggle != nil {
			trailing.Role(ui.RoleButton).Label(message("showOptions")).KeepFocus().Hidden(cleared).
				Disabled(func() bool { return opts().ReadOnly }).OnClick(f.toggle)
		}
		trailing.Children(func() {
			ui.DynamicOn(func() iconPart { return partsOf.Get().trailing }, func(p iconPart) {
				if p.icon != nil {
					buttonIcon(p).Style(iconStyle(Trailing, func(l fieldLook) look { return l.trailing }))
				}
			})
		})
	})
}
