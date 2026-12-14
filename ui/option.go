package nui

import "github.com/egoist/mygo/ui"

// Option uses its unique, reflexive Value as identity, independently of its
// editable Label. Build optionally supplies content for choice menus, once
// per mounted row: the row stays while Value, Label, Description, Icon and
// Disabled stay the same, whichever Build function is published.
type Option[T comparable] struct {
	Value              T
	Label, Description string
	Disabled           bool
	Icon               *ui.SVG
	Build              func(Theme)
}

func validateOptions[T comparable](options []Option[T]) {
	seen := make(map[T]bool, len(options))
	for _, o := range options {
		if o.Value != o.Value || seen[o.Value] {
			panic("nui: selection values must be unique and reflexive")
		}
		seen[o.Value] = true
	}
}
