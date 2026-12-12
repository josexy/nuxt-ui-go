package nui

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Some platforms send both the named key and its committed text. OnKey
// already handles letters and digits, while InputText also carries IME
// commits, pasted prefixes and characters without a named key.
func observeChoiceText(target ui.Element, match func(string)) {
	c := ui.Current()
	var key rune
	target.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown:
			key = 0
			if ev.Mods == 0 {
				key = keyRune(ev.Key)
			}
		case ui.InputText:
			ch := key
			key = 0
			if ev.Mods&(ui.Ctrl|ui.Alt|ui.Super) != 0 || c.FocusTakesText() {
				return
			}
			text := strings.ToLower(ev.Text)
			if strings.TrimSpace(text) == "" || ch != 0 && text == string(ch) {
				return
			}
			match(text)
		default:
			key = 0
		}
	})
}

type choicePrefix struct {
	text string
	last time.Time
}

func (p *choicePrefix) add(now time.Time, text string) string {
	if now.Sub(p.last) > time.Second {
		p.text = ""
	}
	p.last = now
	p.text += text
	return p.text
}

// typeaheadIndex returns the position of the enabled choice whose label
// starts with prefix, searching from current: repeating one character
// cycles through the labels starting with it, while a longer prefix can
// keep the current match. It returns -1 when none matches.
func typeaheadIndex(prefix string, current, count int, label func(int) (string, bool)) int {
	chars := []rune(prefix)
	if len(chars) == 0 {
		return -1
	}
	repeated := true
	for _, ch := range chars[1:] {
		if ch != chars[0] {
			repeated = false
			break
		}
	}
	start := max(current, 0)
	if repeated {
		prefix = string(chars[0])
		start = current + 1
	}
	for j := range count {
		i := (start + j) % count
		text, enabled := label(i)
		if enabled && strings.HasPrefix(strings.ToLower(text), prefix) {
			return i
		}
	}
	return -1
}

// stepChoice returns the position that Home, End, Up or Down moves a
// highlight to among count choices, from the one at (-1 for none), where
// enabled reports which can be highlighted. Home and End go to the first
// and last enabled choice, and Down and Up to the next and previous one,
// starting at an end when there is no highlight; with loop they wrap
// around at the ends. It returns at when no other choice can be
// highlighted, and for other keys.
//
// MyGo's List moves its own choice only while it has the focus. A list
// whose keys another control takes (KeepFocus), as the options under a
// filter field, has that control move the highlight with this and scroll
// to it.
func stepChoice(at, count int, enabled func(int) bool, key ui.Key, loop bool) int {
	next := func(from, delta int) int {
		for i := from + delta; i >= 0 && i < count; i += delta {
			if enabled(i) {
				return i
			}
		}
		return at
	}
	switch key {
	case ui.KeyHome:
		return next(-1, 1)
	case ui.KeyEnd:
		return next(count, -1)
	case ui.KeyDown:
		if to := next(at, 1); to != at || !loop {
			return to
		}
		return next(-1, 1)
	case ui.KeyUp:
		from := at
		if from < 0 {
			from = count
		}
		if to := next(from, -1); to != at || !loop {
			return to
		}
		return next(count, -1)
	}
	return at
}

// Keep navigation independent of labels and custom row content.
type optionIdentity[T comparable] struct {
	value    T
	disabled bool
}

type optionMetadata[T comparable] struct {
	identities   []optionIdentity[T]
	index        map[T]int
	enabledCount int
}

// newOptionMetadata indexes options. It panics when a value repeats, or is
// not equal to itself (a NaN), which no key could find.
func newOptionMetadata[T comparable](options []optionIdentity[T]) optionMetadata[T] {
	m := optionMetadata[T]{identities: options, index: make(map[T]int, len(options))}
	for i, o := range options {
		if _, exists := m.index[o.value]; o.value != o.value || exists {
			panic("nui: selection values must be unique and reflexive")
		}
		m.index[o.value] = i
		if !o.disabled {
			m.enabledCount++
		}
	}
	return m
}

// enabled returns the position of the option of value, and whether it is
// there and enabled.
func (m *optionMetadata[T]) enabled(value T) (int, bool) {
	i, ok := m.index[value]
	return i, ok && !m.identities[i].disabled
}

// step returns the option that key highlights from active (stepChoice),
// and whether there is one.
func (m *optionMetadata[T]) step(active Optional[T], key ui.Key, loop bool) (T, bool) {
	at := -1
	if i, ok := m.enabled(active.Value); active.Set && ok {
		at = i
	}
	to := stepChoice(at, len(m.identities), func(i int) bool { return !m.identities[i].disabled }, key, loop)
	if to < 0 {
		var none T
		return none, false
	}
	return m.identities[to].value, true
}
