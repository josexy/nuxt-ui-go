package nui

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// A press gives a control focus without a ring. A key can then operate it
// without moving focus, so MyGo's focus-visible state stays off. Focus on
// the same element reveals the ring without moving focus or scrolling.
// A bubbled key must never take focus from a nested editor or button.
func showKeyboardFocus(e ui.Element) {
	if e.Focused() && !e.FocusVisible() {
		e.Focus()
	}
}

// Leave activation, repetition and the key's handled result to MyGo.
func focusOnKeys(e ui.Element, keys ...ui.Key) ui.Element {
	return e.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && slices.Contains(keys, k.Key) {
			showKeyboardFocus(e)
		}
		return false
	})
}

// Both native tables and calendar grids handle the keys internally.
func gridKeyboardFocus(e ui.Element) {
	e.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods & ^ui.Shift == 0 {
			switch k.Key {
			case ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyEnter, ui.KeySpace:
				showKeyboardFocus(e)
			}
		}
		return false
	})
}

// MyGo keeps the month buttons and color controls private. When a key
// continues a click on one of them, outline its panel without moving
// focus. Tab and direct grid navigation have their own native indicator.
func childKeyboardFocus(observer, panel ui.Element, keys ...ui.Key) func() bool {
	c := ui.Current()
	pointer := false
	visible := ui.NewSignal(false)
	reset := func() {
		pointer = false
		visible.Set(false)
	}
	observer.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				pointer = true
				visible.Set(false)
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeyTab {
				reset()
			} else if pointer && ev.Mods == 0 && slices.Contains(keys, ev.Key) && !panel.Focused() && !c.FocusTakesText() {
				visible.Set(true)
			}
		}
	})
	ui.Watch(panel.FocusWithin, func(within, _ bool) {
		if !within {
			reset()
		}
	})
	return visible.Get
}

// A panel can disappear during a click on one of its children. Track the
// source on the private panel, so returning focus doesn't take the next
// key away from its trigger or show a keyboard outline for a click.
func panelPointer(panel ui.Element) func() bool {
	pointer := false
	panel.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			pointer = ev.Button == 0
		case ui.InputKeyDown:
			pointer = false
		}
	})
	ui.Watch(panel.FocusWithin, func(within, _ bool) {
		if !within {
			pointer = false
		}
	})
	return func() bool { return pointer }
}

// FocusRing(false) on a private focus target lasts only until the next
// keyboard interaction or blur. Focus itself still goes through MyGo.
func restoreNativeRing(e ui.Element) {
	resetOnKeyOrBlur(e, func() { e.FocusRing(true) })
}

func resetOnKeyOrBlur(e ui.Element, reset func()) {
	e.OnFocus(func(on bool) {
		if !on {
			reset()
		}
	}).OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyUnknown {
			reset()
		}
		return false
	})
}

func actionBase() ui.Element {
	return focusOnKeys(ui.ButtonBase(), ui.KeyEnter, ui.KeySpace)
}

func linkBase() ui.Element {
	return focusOnKeys(ui.ButtonBase().Role(ui.RoleLink), ui.KeyEnter)
}
