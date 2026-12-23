package nui

import (
	"maps"

	"github.com/egoist/mygo/ui"
)

// FormValues are explicit serialized values, independent of widget types.
type FormValues map[string]string
type FormErrors map[string]string
type FormValidator func(FormValues) FormErrors

// FormFieldState is a read-only snapshot returned by FormState.Field.
// It contains application data, never a mounted control or window context.
type FormFieldState struct {
	Value, Initial, Error             string
	Dirty, Touched, Visible, Disabled bool
}

type formFieldModel struct {
	data                                                    *ui.Signal[FormFieldState]
	validation, draft, initialDraft, controlError, errorKey string
	initialized, hasEditor, resetPending                    bool
	owner                                                   *byte
}

type FormTicket struct {
	owner   *byte
	version uint64
	Values  FormValues
}

// FormState belongs to one form in one window. Read Field, Values and Errors
// in bindings; call its action methods from handlers or posted UI callbacks.
// The zero value is usable after mounting; NewFormState initializes it eagerly.
type FormState struct {
	Submitting   *ui.Signal[bool]
	fields       map[string]*formFieldModel
	unbound      *ui.Signal[FormErrors]
	membership   ui.Signal[struct{}]
	requests     *ui.Signal[uint64]
	commit       ui.Signal[uint64]
	focus, reset ui.Signal[uint64]
	identity     *byte
	version      uint64
	dispatching  bool
}

func NewFormState() *FormState { s := &FormState{}; s.init(); return s }

func (s *FormState) init() {
	if s.Submitting != nil {
		return
	}
	s.Submitting = ui.NewSignal(false)
	s.fields = make(map[string]*formFieldModel)
	s.unbound = ui.NewSignalFunc(FormErrors{}, maps.Equal[FormErrors, FormErrors])
	s.requests = ui.NewSignal(uint64(0))
	s.identity = new(byte)
}

func (s *FormState) field(name string) *formFieldModel {
	s.init()
	if name == "" {
		panic("nui: empty form field name")
	}
	if f := s.fields[name]; f != nil {
		return f
	}
	f := &formFieldModel{data: ui.NewSignal(FormFieldState{})}
	s.fields[name] = f
	return f
}

// Field returns a reactive reader of the named field's immutable snapshot.
// Read Get in a binding and Peek in a handler. Hidden fields retain their data.
func (s *FormState) Field(name string) ui.Reader[FormFieldState] { return s.field(name).data }

func (s *FormState) Values() FormValues {
	s.init()
	s.membership.Get()
	out := FormValues{}
	for name, f := range s.fields {
		v := f.data.Get()
		if f.owner != nil && v.Visible && !v.Disabled {
			out[name] = v.Value
		}
	}
	return out
}

func (s *FormState) Errors() FormErrors {
	s.init()
	s.membership.Get()
	out := maps.Clone(s.unbound.Get())
	for name, f := range s.fields {
		v := f.data.Get()
		if f.owner != nil && v.Visible && !v.Disabled && v.Error != "" {
			out[name] = v.Error
		}
	}
	return out
}

func (s *FormState) Touch(name string) {
	f := s.field(name)
	v := f.data.Peek()
	v.Touched = true
	f.data.Set(v)
}

// Cancel rejects pending results; the application also cancels its own I/O.
func (s *FormState) Cancel() { s.init(); s.version++; s.Submitting.Set(false); s.requests.Set(0) }

func (s *FormState) Submit() {
	s.init()
	if !s.dispatching && !s.Submitting.Peek() {
		s.requests.Set(s.requests.Peek() + 1)
	}
}

// Ask the mounted editor to finish composing and publish the resulting
// field changes before validation or an async snapshot. LoadingAuto would
// otherwise trigger the edit by disabling the field after the snapshot.
func (s *FormState) commitInput() {
	if !s.dispatching {
		s.commit.Set(s.commit.Peek() + 1)
	}
	// BeginAsync in OnSubmit only needs to publish the handler's edits.
	ui.Flush()
}

func (s *FormState) SetErrors(errors FormErrors) { s.Cancel(); s.apply(errors) }

func (s *FormState) ClearErrors(names ...string) {
	s.Cancel()
	unknown := maps.Clone(s.unbound.Peek())
	clearName := func(name string) {
		delete(unknown, name)
		if f := s.fields[name]; f != nil {
			f.validation = ""
			v := f.data.Peek()
			v.Error = f.controlError
			f.data.Set(v)
		}
	}
	if len(names) == 0 {
		clear(unknown)
		for name := range s.fields {
			clearName(name)
		}
	} else {
		for _, name := range names {
			clearName(name)
		}
	}
	s.unbound.Set(unknown)
}

// Reset takes the next published field values/drafts as the clean baseline.
// Restore application signals first; Reset does not change their values.
func (s *FormState) Reset() {
	s.Cancel()
	for _, f := range s.fields {
		f.resetPending = true
		f.validation = ""
		v := f.data.Peek()
		v.Initial = v.Value
		v.Dirty, v.Touched = false, false
		v.Error = ""
		f.data.Set(v)
	}
	s.unbound.Set(FormErrors{})
	s.reset.Set(s.reset.Peek() + 1)
}

func (s *FormState) apply(errors FormErrors) bool {
	unknown := FormErrors{}
	valid := true
	for name, message := range errors {
		if f := s.fields[name]; (f == nil || !f.initialized) && message != "" {
			unknown[name] = message
			valid = false
		}
	}
	s.unbound.Set(unknown)
	for name, f := range s.fields {
		f.validation = errors[name]
		v := f.data.Peek()
		v.Error = f.validation
		if f.controlError != "" {
			v.Error = f.controlError
		}
		if f.owner != nil && v.Visible && !v.Disabled {
			v.Touched = true
			if v.Error != "" {
				valid = false
			}
		}
		f.data.Set(v)
	}
	if !valid {
		s.focus.Set(s.focus.Peek() + 1)
	}
	return valid
}

func (s *FormState) Validate(validate FormValidator) bool {
	s.Cancel()
	if validate == nil {
		return s.apply(nil)
	}
	return s.apply(validate(ui.Untrack(s.Values)))
}

// BeginAsync and CompleteAsync run on the UI thread. A worker receives only
// ticket.Values, an independent snapshot, and publishes through c.Post.
func (s *FormState) BeginAsync() FormTicket {
	s.init()
	s.commitInput()
	s.version++
	s.Submitting.Set(true)
	return FormTicket{s.identity, s.version, ui.Untrack(s.Values)}
}

func (s *FormState) CompleteAsync(ticket FormTicket, errors FormErrors) bool {
	s.init()
	// Publish edits made in this handler before checking the version.
	ui.Flush()
	if !s.Submitting.Peek() || ticket.owner != s.identity || ticket.version != s.version {
		return false
	}
	s.Submitting.Set(false)
	valid := s.apply(errors)
	if valid {
		s.markClean()
	}
	return valid
}

func (s *FormState) markClean() {
	for _, f := range s.fields {
		v := f.data.Peek()
		if f.owner != nil && v.Visible && !v.Disabled {
			v.Initial = v.Value
			f.initialDraft = f.draft
			v.Dirty = false
			f.data.Set(v)
		}
	}
}

func (s *FormState) submit(o FormOptions) {
	s.dispatching = true
	defer func() { s.dispatching = false }()
	if !s.Validate(o.Validate) {
		if o.OnError != nil {
			o.OnError(ui.Untrack(s.Errors))
		}
		return
	}
	if o.OnSubmit != nil {
		o.OnSubmit(ui.Untrack(s.Values))
		if !s.Submitting.Peek() {
			s.markClean()
		}
	}
}
