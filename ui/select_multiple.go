package nui

import "github.com/egoist/mygo/ui"

// SelectMultiple binds an ordered selection signal to immutable typed options.
// Effective user toggles notify once; publishing items or values stays silent.
func SelectMultiple[T comparable, I ui.ListValue[Option[T]], P SelectProps](t Theme, selected *ui.Signal[[]T], items I, props P) ui.Element {
	if selected == nil {
		panic("nui: SelectMultiple requires a selection signal")
	}
	return selectControl[T](t, nil, selected, items, props)
}
