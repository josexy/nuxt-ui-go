//go:build nui_legacy

package nui

import "github.com/egoist/mygo/ui"

// ToggleButtonOptions configures a pressable two-state button. ToggleOptions
// remains the existing options type for Checkbox and Switch.
type ToggleButtonOptions struct {
	Label, AccessibleLabel string
	Color                  Color
	Variant                Variant
	ActiveColor            Color
	ActiveVariant          Variant
	Size                   Size
	// Neutral selects the inactive neutral palette; Color: Neutral is preferred.
	Neutral, Disabled, Loading, Block, Square bool
	Leading, Trailing                         *ui.SVG
	Avatar                                    *AvatarOptions
	LoadingIcon                               *ui.SVG
	LoadingTrailing                           bool
	Animate                                   Optional[bool]
	OnChange                                  func(bool)
	Decoration
}

// Toggle binds a persistent bool to a button with pressed accessibility state.
// Defaults are Neutral/Ghost when off and Primary/Soft when on, at MD size.
// Click, Space and unclaimed Enter toggle it; programmatic edits do not call
// OnChange. Icon-only toggles require AccessibleLabel.
func Toggle(c *ui.Context, t Theme, value *bool, opts ToggleButtonOptions) ui.Element {
	if value == nil {
		panic("nui: Toggle requires a bool pointer")
	}
	e := toggleButton(c, t, value, opts)
	bindField(c, e, t)
	fieldActivation(c, e, t, func() bool {
		if !e.IsDisabled() {
			*value = !*value
			return true
		}
		return false
	})
	if opts.OnChange != nil {
		e.OnChange(func() { opts.OnChange(*value) })
	}
	return e
}

func toggleButton(c *ui.Context, t Theme, value *bool, opts ToggleButtonOptions) ui.Element {
	if opts.Label == "" && opts.AccessibleLabel == "" {
		panic("nui: icon-only Toggle requires AccessibleLabel")
	}
	fallback := ComponentTheme{Color: Neutral, Variant: Ghost, Size: MD}
	if opts.Variant > LinkVariant || opts.ActiveVariant > LinkVariant || defaults(t, ComponentToggle, fallback).Variant > LinkVariant {
		panic("nui: invalid Toggle variant")
	}
	color, variant := opts.Color, opts.Variant
	if opts.Neutral {
		color = Neutral
	}
	e := ui.ToggleBase(c, value).Center().Disabled(opts.Disabled || opts.Loading || t.field.Disabled).FocusRing(false)
	if *value {
		color, variant = opts.ActiveColor, opts.ActiveVariant
		if color == ColorDefault {
			color = Primary
		}
		if variant == VariantDefault {
			variant = Soft
		}
	}
	if opts.Animate.Set && !opts.Animate.Value {
		t.Motion.Transition = 0
	}
	buttonOpts := ButtonOptions{
		Color: color, Variant: variant, Size: inheritedSize(t, opts.Size),
		Disabled: opts.Disabled, Loading: opts.Loading, Block: opts.Block, Square: opts.Square,
		AccessibleLabel: opts.AccessibleLabel, Leading: opts.Leading, Trailing: opts.Trailing,
		Avatar: opts.Avatar, LoadingIcon: opts.LoadingIcon, LoadingTrailing: opts.LoadingTrailing,
		Animate: opts.Animate, UI: opts.UI,
	}
	if opts.Style != nil {
		buttonOpts.Style = func(root, label, leading, trailing ui.Element) {
			opts.Style(Root, root)
			if label.Valid() {
				opts.Style(Label, label)
			}
			if leading.Valid() {
				opts.Style(Leading, leading)
			}
			if trailing.Valid() {
				opts.Style(Trailing, trailing)
			}
		}
	}
	return buttonPresentation(c, t, e, opts.Label, buttonOpts, ComponentToggle, fallback)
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
	OnChange                func()
	Decoration
}

// ToggleGroup binds a persistent single selection. Activating the selected item
// clears *value to the zero value of T unless PreventDeselect is true (use
// nonzero keys when empty is a distinct state). Programmatic changes never call
// OnChange.
func ToggleGroup[T comparable](c *ui.Context, t Theme, value *T, items []ToggleGroupItem[T], opts ToggleGroupOptions) ui.Element {
	if value == nil {
		panic("nui: ToggleGroup requires a selection pointer")
	}
	checkSelectionKey(*value)
	return toggleGroup(c, t, items, opts, func(key T) bool { return *value == key }, func(key T, pressed bool) bool {
		next := key
		if !pressed {
			if opts.PreventDeselect {
				return false
			}
			var zero T
			next = zero
		}
		if *value == next {
			return false
		}
		*value = next
		return true
	})
}

// ToggleGroupMultiple independently toggles membership in a persistent
// SelectionState. Programmatic mutations never invoke OnChange.
func ToggleGroupMultiple[T comparable](c *ui.Context, t Theme, selected *SelectionState[T], items []ToggleGroupItem[T], opts ToggleGroupOptions) ui.Element {
	if selected == nil {
		panic("nui: ToggleGroupMultiple requires a SelectionState pointer")
	}
	return toggleGroup(c, t, items, opts, selected.Has, func(key T, pressed bool) bool {
		if pressed {
			return selected.Add(key)
		}
		return selected.Remove(key)
	})
}

type toggleGroupKey[T comparable] struct{ value T }

func toggleGroup[T comparable](c *ui.Context, t Theme, items []ToggleGroupItem[T], opts ToggleGroupOptions, isSelected func(T) bool, change func(T, bool) bool) ui.Element {
	isVertical := vertical(opts.Orientation)
	seen := make(map[T]bool, len(items))
	first, last := -1, -1
	for i, item := range items {
		checkSelectionKey(item.Value)
		if seen[item.Value] {
			panic("nui: ToggleGroup requires unique item values")
		}
		seen[item.Value] = true
		if item.Label == "" && item.AccessibleLabel == "" {
			panic("nui: icon-only ToggleGroup item requires AccessibleLabel")
		}
		if !item.Disabled && !item.Loading {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	config := selected(defaults(t, ComponentToggleGroup, ComponentTheme{Color: Neutral, Variant: Ghost, Size: MD}), ComponentTheme{Color: opts.Color, Variant: opts.Variant, Size: inheritedSize(t, opts.Size)})
	if config.Variant > LinkVariant || opts.ActiveVariant > LinkVariant {
		panic("nui: invalid ToggleGroup variant")
	}
	e := ui.Row(c).MinWidth(0).Gap(t.spacing(4)).Role(ui.RoleGroup).Label(opts.Label).Description(opts.Description).Disabled(opts.Disabled || t.field.Disabled)
	if isVertical {
		e.Column()
	}
	if opts.Block || isVertical {
		e.AlignItems(ui.Stretch)
	}
	if opts.Block {
		e.FillWidth()
	}
	roving := valueOr(opts.RovingFocus, true)
	if roving {
		e.FocusGroup(choiceOrientation(!isVertical))
	}
	finish(t, ComponentToggleGroup, Root, e, PartStyle{}, opts.Decoration)
	parts := cloneStyles(mergeStyles(t.components[ComponentToggleGroup].UI, opts.UI))
	parts[Root] = parts[Item]
	delete(parts, Item)
	e.Children(func() {
		for i, item := range items {
			visual := selected(config, ComponentTheme{Color: item.Color, Variant: item.Variant})
			active := selected(ComponentTheme{Color: opts.ActiveColor, Variant: opts.ActiveVariant}, ComponentTheme{Color: item.ActiveColor, Variant: item.ActiveVariant})
			decoration := Decoration{UI: mergeStyles(parts, item.UI)}
			if opts.Style != nil || item.Style != nil {
				decoration.Style = func(slot Slot, part ui.Element) {
					if opts.Style != nil {
						groupSlot := slot
						if slot == Root {
							groupSlot = Item
						}
						opts.Style(groupSlot, part)
					}
					if item.Style != nil {
						item.Style(slot, part)
					}
				}
			}
			pressed := isSelected(item.Value)
			button := toggleButton(c.Key(toggleGroupKey[T]{item.Value}), t, &pressed, ToggleButtonOptions{
				Label: item.Label, AccessibleLabel: item.AccessibleLabel, Leading: item.Leading, Trailing: item.Trailing, Avatar: item.Avatar,
				Color: visual.Color, Variant: visual.Variant, Size: config.Size, ActiveColor: active.Color, ActiveVariant: active.Variant,
				Disabled: opts.Disabled || item.Disabled, Loading: item.Loading, LoadingIcon: item.LoadingIcon, LoadingTrailing: item.LoadingTrailing,
				Block: opts.Block, Square: valueOr(item.Square, opts.Square), Animate: opts.Animate, Decoration: decoration,
			})
			if opts.Block && !isVertical {
				// Split a full-width row among its items instead of assigning
				// the entire group width to every button.
				button.Width(0).MinWidth(0).Grow(1)
			}
			if roving {
				choiceBoundaryKeys(c, button, !isVertical, valueOr(opts.Loop, true), i, first, last)
			}
			if button.Changed() && change(item.Value, pressed) {
				e.SetChanged()
			}
		}
	})
	if opts.OnChange != nil {
		e.OnChange(opts.OnChange)
	}
	return e
}
