package nui

import "github.com/egoist/mygo/ui"

type CheckState = ui.CheckState

const (
	Unchecked     = ui.CheckOff
	Checked       = ui.CheckOn
	Indeterminate = ui.CheckMixed
)

type CheckboxTriOptions struct {
	CheckboxOptions
	IndeterminateIcon *ui.SVG
	OnStateChange     func(CheckState)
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
	opts := func() ToggleOptions {
		v := value.Get()
		if v > Indeterminate {
			panic("nui: invalid checkbox state")
		}
		o := original()
		p := o.CheckboxOptions
		p.mixed = v == Indeterminate
		p.indeterminateIcon = o.IndeterminateIcon
		return p
	}
	e := ui.CheckboxStateBase(value).Disabled(func() bool { return opts().Disabled })
	e.OnChange(func() {
		o := ui.Untrack(original)
		v := value.Peek()
		if o.OnChange != nil {
			o.OnChange(v == Checked)
		}
		if o.OnStateChange != nil {
			o.OnStateChange(v)
		}
	})
	return togglePresentation(t, e, func() bool { return value.Get() != Unchecked }, ComponentCheckbox, false, false, opts)
}
