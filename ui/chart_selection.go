package nui

import (
	"github.com/egoist/mygo/ui"
	plot "github.com/egoist/mygo/ui/chart"
)

// Interaction uses native event routing, focus and hit coordinates. All writes
// belong to handlers; app assignments and data reconciliation stay silent.
func (b *chartView) interact() {
	keys := false
	choose := func(index int, keyboard bool) {
		p := b.prepared.Peek()
		previous := ui.Untrack(b.selection)
		if chartRadial(p.scene.config.kind) {
			id := ""
			if index >= 0 && index < len(p.scene.wedges) {
				id = p.scene.wedges[index].id
			}
			b.state.SelectedSlice.Set(id)
		} else {
			if index < 0 || index >= len(p.positions) || p.scene.empty {
				index = -1
			}
			b.state.Selected.Set(index)
		}
		next := ui.Untrack(b.selection)
		if next != previous {
			if fn := ui.Untrack(b.opts).OnFocusChange; fn != nil {
				fn(next)
			}
			if keyboard {
				if description := ui.Untrack(b.description); description != "" {
					b.c.Announce(description)
				}
			}
		}
	}
	current := func() (int, int) {
		p := b.prepared.Peek()
		if p.scene.empty {
			return -1, 0
		}
		if chartRadial(p.scene.config.kind) {
			for i, w := range p.scene.wedges {
				if w.id == b.state.SelectedSlice.Peek() {
					return i, len(p.scene.wedges)
				}
			}
			return -1, len(p.scene.wedges)
		}
		return b.state.Selected.Peek(), len(p.positions)
	}
	activate := func() {
		if fn := ui.Untrack(b.opts).OnSelect; fn != nil {
			fn(ui.Untrack(b.selection))
		}
	}
	b.area.OnClick(activate).OnKey(func(e ui.KeyEvent) bool {
		if e.Mods != 0 {
			return false
		}
		if e.Key == ui.KeyEnter || e.Key == ui.KeySpace {
			showKeyboardFocus(b.area)
			activate()
			return true
		}
		index, count := current()
		if count == 0 {
			return false
		}
		radial := chartRadial(ui.Untrack(b.opts).Kind)
		back, next := ui.KeyLeft, ui.KeyRight
		if !radial && ui.Untrack(b.rtl) {
			back, next = next, back
		}
		switch e.Key {
		case next:
			if index < 0 {
				index = 0
			} else {
				index = min(count-1, index+1)
			}
		case back:
			if index < 0 {
				index = count - 1
			} else {
				index = max(0, index-1)
			}
		case ui.KeyDown:
			if !radial {
				return false
			}
			index = min(count-1, index+1)
		case ui.KeyUp:
			if !radial {
				return false
			}
			if index < 0 {
				index = count
			}
			index = max(0, index-1)
		case ui.KeyHome:
			index = 0
		case ui.KeyEnd:
			index = count - 1
		case ui.KeyEscape:
			if index < 0 {
				return false
			}
			index = -1
		default:
			return false
		}
		showKeyboardFocus(b.area)
		keys = true
		choose(index, true)
		return true
	})
	b.area.OnPointerMove(func(x, y float32) {
		keys = false
		p := b.prepared.Peek()
		box := b.area.Bounds()
		if p.scene.empty || box.W <= 0 || box.H <= 0 {
			choose(-1, false)
			return
		}
		if chartRadial(p.scene.config.kind) {
			arcs := make([]plot.Slice, len(p.scene.wedges))
			for i, w := range p.scene.wedges {
				arcs[i] = w.arc
			}
			outer := chartRadius(box)
			index := -1
			if at, ok := plot.SliceAt(arcs, x-box.W/2, y-box.H/2, outer*float32(p.scene.config.inner), outer); ok {
				index = at
			}
			choose(index, false)
		} else {
			position := x / box.W
			if p.scene.config.rtl {
				position = 1 - position
			}
			choose(plot.Nearest(p.positions, position), false)
		}
	}).OnHover(func(over bool) {
		if !over && !keys {
			choose(-1, false)
		}
	})
}
