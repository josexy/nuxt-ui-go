package nui

import (
	"cmp"
	"maps"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type FormOptions struct {
	Label    string
	Disabled bool
	// LoadingAuto defaults to true; pending work disables controls, not values.
	LoadingAuto Optional[bool]
	Validate    FormValidator
	OnSubmit    func(FormValues)
	OnError     func(FormErrors)
	Decoration
}
type FormProps interface {
	FormOptions | func() FormOptions
}

type formMount struct {
	state     *FormState
	c         *ui.Context
	direction func() ui.Direction
	fields    []*fieldScope
	byName    map[string]*fieldScope
	loading   func() bool
	closed    bool
}

type formEdit struct{ draft, error, key string }
type formFieldInput struct {
	name, value, draft, error, key string
	disabled, hasEditor, focused   bool
	reset                          uint64
}

// Form builds its fields once. Mounted scopes own their controls; FormState
// holds only reactive data and rejects obsolete asynchronous results.
func Form[P FormProps](t Theme, state *FormState, props P, content func(Theme)) ui.Element {
	if state == nil {
		panic("nui: Form requires state")
	}
	state.init()
	opts := options[FormOptions](props)
	disabled := func() bool { return t.disabledIn() || opts().Disabled }
	parent := t.inScope().form
	loading := func() bool {
		return state.Submitting.Get() && valueOr(opts().LoadingAuto, true) || parent != nil && parent.loading()
	}
	c := ui.Current()
	direction := *c
	m := &formMount{state: state, c: c, direction: direction.Direction, loading: loading, byName: make(map[string]*fieldScope)}
	root := ui.Column().Role(ui.RoleGroup).Label(func() string { return opts().Label }).Disabled(func() bool { return disabled() || loading() })
	root.Style(partStyle(t, ComponentForm, Root, func() Slots { return opts().Slots }, func() (look, s.Attr) {
		tk := t.Get()
		return look{base: part{Gap: Set(tk.spacing(16)), Font: Set(tk.Font), Foreground: Set(tk.Text)}}, s.MinWidth(0)
	}))
	inner := t.withScope(func(sc *scope) { sc.form = m; sc.field = nil; sc.disabled = disabled })
	root.Children(func() {
		if content != nil {
			content(inner)
		}
	})
	canSubmit := func() bool { return !disabled() && !state.Submitting.Peek() && !state.dispatching }
	ui.Watch(state.requests.Get, func(request, _ uint64) {
		if request == 0 {
			return
		}
		// A Show/For scheduled by this same event can still add or remove
		// fields. Submit the settled membership, even if Submit was called first.
		m.c.Post(func() {
			if m.closed || state.requests.Peek() != request {
				return
			}
			if canSubmit() {
				state.commitInput()
				// An edit handler may cancel the request or remove the form.
				if m.closed || state.requests.Peek() != request {
					return
				}
			}
			state.requests.Set(0)
			if canSubmit() {
				state.submit(ui.Untrack(opts))
			}
		})
	})
	ui.Watch(state.focus.Get, func(request, _ uint64) {
		if request == 0 {
			return
		}
		version := state.version
		m.c.Post(func() {
			if !m.closed && state.version == version {
				m.focusInvalid()
			}
		})
	})
	ui.OnCleanup(func() {
		m.closed = true
		// The window may already be closing and never drain another Post.
		state.Cancel()
	})
	return root
}

// Keep the editor and the window on the mounted side of the form. Only
// the editor composing in this form should lose focus on a shortcut.
func bindFormEditor(t Theme, editor interface {
	Focused() bool
	Composing() bool
}) {
	if m := t.inScope().form; m != nil {
		mounted := m.state.commit.Peek()
		ui.Watch(m.state.commit.Get, func(request, _ uint64) {
			if request != mounted && editor.Focused() && editor.Composing() {
				m.c.Blur()
			}
		})
	}
}

// BindFormControl associates a custom native control with its enclosing
// FormField, for caption activation, descriptions and validation focus.
func BindFormControl(t Theme, e ui.Element) ui.Element { bindField(t, e, nil); return e }

func (t Theme) disabledIn() bool {
	if d := t.inScope().disabled; d != nil {
		return d()
	}
	return false
}

// Popup layers live outside the disabled native subtree. A pending submit
// blocks their input while keeping the field in the submitted values.
func (t Theme) popupDisabled() bool {
	form := t.inScope().form
	return t.disabledIn() || form != nil && form.loading()
}

func (f *fieldScope) formInput() formFieldInput {
	o := f.rawOpts()
	f.controlsChanged.Get()
	v := formFieldInput{name: o.Name, value: o.Value, disabled: f.disabled(), focused: f.root.FocusWithin(), reset: f.form.state.reset.Get()}
	for _, control := range f.controls {
		if control.edit != nil {
			edit := control.edit()
			v.hasEditor = true
			v.draft += strconv.Quote(edit.draft)
			if v.error == "" {
				v.error, v.key = edit.error, edit.key
			}
		}
	}
	return v
}

func (f *fieldScope) formError() string {
	if f.form == nil {
		return ""
	}
	state := f.form.state
	state.membership.Get()
	if model := state.fields[f.rawOpts().Name]; model != nil {
		v := model.data.Get()
		if v.Touched {
			return v.Error
		}
	}
	return ""
}

func (m *formMount) register(f *fieldScope) {
	m.fields = append(m.fields, f)
	ui.Watch(f.formInput, func(value, _ formFieldInput) { m.publish(f, value) })
	ui.OnCleanup(func() {
		m.release(f)
		m.fields = slices.DeleteFunc(m.fields, func(item *fieldScope) bool { return item == f })
	})
}

func (m *formMount) release(f *fieldScope) {
	if f.formName == "" {
		return
	}
	model := m.state.fields[f.formName]
	if m.byName[f.formName] == f {
		delete(m.byName, f.formName)
	}
	f.formName = ""
	if model == nil || model.owner != f.formOwner {
		return
	}
	model.owner = nil
	m.state.version++
	value := model.data.Peek()
	value.Visible = false
	model.data.Set(value)
	m.state.Submitting.Set(false)
	m.state.membership.Notify()
}

func (m *formMount) publish(f *fieldScope, next formFieldInput) {
	state := m.state
	if f.formName != next.name {
		m.release(f)
	}
	if next.name == "" {
		return
	}
	m.byName[next.name] = f
	f.formName = next.name
	model := state.field(next.name)
	v := model.data.Peek()
	joined := model.owner != f.formOwner
	model.owner = f.formOwner
	if joined {
		// DynamicOn constructs a replacement before releasing the old owner.
		// Check uniqueness after that boundary, keeping simultaneous fields invalid.
		name := next.name
		m.c.Post(func() {
			if m.closed || f.closed || f.formName != name {
				return
			}
			for _, other := range m.fields {
				if other != f && !other.closed && other.formName == name {
					panic("nui: duplicate form field: " + name)
				}
			}
		})
	}
	if !model.initialized || model.resetPending {
		v.Initial = next.value
		model.initialDraft = next.draft
		model.initialized = true
		model.resetPending = false
	}
	if next.hasEditor && !model.hasEditor {
		model.initialDraft = next.draft
	}
	// Translating the same built-in error is presentation, not a new edit.
	errorChanged := model.errorKey != next.key || (next.key == "" && model.controlError != next.error)
	changed := joined || v.Value != next.value || v.Disabled != next.disabled || model.draft != next.draft || errorChanged
	if changed {
		state.version++
		state.Submitting.Set(false)
	}
	if unknown := state.unbound.Peek(); unknown[next.name] != "" {
		model.validation = unknown[next.name]
		v.Touched = true
		updated := maps.Clone(unknown)
		delete(updated, next.name)
		state.unbound.Set(updated)
	}
	if f.formFocused && !next.focused {
		v.Touched = true
	}
	f.formFocused = next.focused
	model.draft, model.controlError, model.errorKey, model.hasEditor = next.draft, next.error, next.key, next.hasEditor
	v.Value, v.Visible, v.Disabled = next.value, true, next.disabled
	v.Dirty = v.Value != v.Initial || next.hasEditor && next.draft != model.initialDraft
	v.Error = model.validation
	if model.controlError != "" {
		v.Error = model.controlError
	}
	model.data.Set(v)
	if joined {
		state.membership.Notify()
	}
}

func (m *formMount) focusInvalid() {
	fields := slices.Clone(m.fields)
	rtl := ui.Untrack(m.direction) == ui.RightToLeft
	// Layout order is the user's field order, including keyed reordering.
	slices.SortStableFunc(fields, func(a, b *fieldScope) int {
		ra, rb := a.root.Bounds(), b.root.Bounds()
		if n := cmp.Compare(ra.Y, rb.Y); n != 0 {
			return n
		}
		if rtl {
			return cmp.Compare(rb.X, ra.X)
		}
		return cmp.Compare(ra.X, rb.X)
	})
	for _, f := range fields {
		if f.closed || f.formName == "" {
			continue
		}
		model := m.state.fields[f.formName]
		v := model.data.Peek()
		if !v.Visible || v.Disabled || v.Error == "" {
			continue
		}
		target := f.first()
		for _, control := range f.controls {
			if control.edit != nil && ui.Untrack(control.edit).error != "" {
				target = control
				break
			}
		}
		if target != nil {
			element := target.element
			if target.focusTarget != nil {
				element = target.focusTarget()
			}
			element.Focus()
			element.ScrollIntoView(ui.ScrollIntoViewOptions{})
			return
		}
	}
}
