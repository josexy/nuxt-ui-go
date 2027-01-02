package nui

import "github.com/egoist/mygo/ui"

type CheckState = ui.CheckState

const (
	Unchecked     = ui.CheckOff
	Checked       = ui.CheckOn
	Indeterminate = ui.CheckMixed
)

// CheckboxTriOptions are a CheckboxTri's options. The user only ever checks or
// clears the box, so OnChange reports a bool; the app alone makes it mixed.
type CheckboxTriOptions struct {
	CheckboxOptions
	IndeterminateIcon *ui.SVG
}
type CheckboxTriProps interface {
	CheckboxTriOptions | func() CheckboxTriOptions
}

// CheckboxTri binds a native three-state checkbox; activating mixed selects it.
// Parent/child relationships belong to the application.
func CheckboxTri[P CheckboxTriProps](t Theme, value *ui.Signal[CheckState], props P) ui.Element {
	if value == nil {
		panic("nui: CheckboxTri requires a state signal")
	}
	original := options[CheckboxTriOptions](props)
	opts := func() choiceOptions {
		v := value.Get()
		if v > Indeterminate {
			panic("nui: invalid checkbox state")
		}
		o := original()
		p := o.choice()
		p.mixed = v == Indeterminate
		p.indeterminateIcon = o.IndeterminateIcon
		return p
	}
	e := ui.CheckboxStateBase(value).Disabled(func() bool { return original().Disabled })
	e.OnChange(func() {
		if fn := ui.Untrack(original).OnChange; fn != nil {
			fn(value.Peek() == Checked)
		}
	})
	return togglePresentation(t, e, func() bool { return value.Get() != Unchecked }, ComponentCheckbox, false, false, opts)
}
