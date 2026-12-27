package nui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// navigationItems indexes one immutable publication. Reordering changes the
// key list, while presentation reads the latest row by its business ID.
type navigationItems[T any] struct {
	keys      []string
	byID      map[string]T
	positions map[string]int
}

func navigationData[T any](items any, id func(T) string, component string) *ui.Memo[*navigationItems[T]] {
	list := listOf[T](items)
	return ui.NewMemo(func() *navigationItems[T] {
		all := list()
		data := &navigationItems[T]{byID: make(map[string]T, len(all)), positions: make(map[string]int, len(all))}
		seen := map[string]bool{}
		for i, item := range all {
			key := id(item)
			checkID(seen, key, component)
			data.keys = append(data.keys, key)
			data.byID[key] = item
			data.positions[key] = i
		}
		return data
	})
}
func navigationKeys[T any](data *ui.Memo[*navigationItems[T]]) *ui.Memo[[]string] {
	return ui.NewMemoFunc(func() []string { return data.Get().keys }, slices.Equal)
}

// navigationLeading keeps a changing icon or avatar in its own keyed region.
func navigationLeading(t Theme, id Component, slot Slot, slots func() Slots, icon func() *ui.SVG, avatarOptions func() *AvatarOptions, size func() float32) {
	style := partStyle(t, id, slot, slots, func() (look, s.Attr) { return look{}, s.Of(s.Width(size()), s.Height(size()), s.NoShrink(true)) })
	ui.DynamicOn(func() iconPart { return iconPart{icon: icon(), avatar: avatarOptions() != nil} }, func(p iconPart) {
		if p.icon != nil {
			ui.Icon(p.icon).Style(style)
		} else if p.avatar {
			avatar(t, avatarIn(avatarOptions), size, true).
				Style(partStyle(t, id, slot, slots, func() (look, s.Attr) { return look{}, s.NoShrink(true) }))
		}
	})
}

func navigationGroupDirection(e ui.Element, vertical func() bool) {
	axisValue := ui.NewMemo(vertical)
	ui.Watch(axisValue.Get, func(on, _ bool) {
		axis := ui.Horizontal
		if on {
			axis = ui.Vertical
		}
		e.FocusGroup(axis)
	})
}
