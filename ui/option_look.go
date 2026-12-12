package nui

import (
	s "github.com/egoist/mygo/style"
)

// optionMetrics is Nuxt's item recipe shared by Select, InputMenu,
// SelectMenu, Listbox, menus and CommandPalette: p-1…p-2 with a matching
// gap, text-xs…text-base, and size-4…size-6 icons, which are as tall as
// the text line.
type optionMetrics struct{ Pad, Gap, Font, Line, Icon float32 }

func optionRecipe(t Tokens, size Size) optionMetrics {
	i := sizeIndex(size)
	return optionMetrics{
		Pad:  t.spacing([5]float32{4, 6, 6, 8, 8}[i]),
		Gap:  t.spacing([5]float32{4, 6, 6, 8, 8}[i]),
		Font: t.text([5]float32{12, 12, 14, 14, 16}[i]),
		Line: t.text([5]float32{16, 16, 20, 20, 24}[i]),
		Icon: t.text([5]float32{16, 16, 20, 20, 24}[i]),
	}
}

// optionItem is a row: rounded-md; a highlighted row has an elevated/50
// surface and highlighted text, which its icons follow. The surface is
// always set, as a selected row shows only by its trailing check.
func optionItem(t Tokens, m optionMetrics, highlighted bool) part {
	p := part{Background: Set(s.Transparent), PaddingX: Set(m.Pad), PaddingY: Set(m.Pad), Gap: Set(m.Gap), Radius: Set(t.radius(6)), Foreground: Set(t.Text), FontSize: Set(m.Font), LineHeight: Set(m.Line / m.Font)}
	if highlighted {
		p.Background = Set(t.Elevated.Alpha(.5))
		p.Foreground = Set(t.Highlighted)
	}
	return p
}

// optionLeadingColor dims a leading icon until its row is highlighted.
func optionLeadingColor(t Tokens, highlighted bool) s.Color {
	if highlighted {
		return t.Text
	}
	return t.Dimmed
}

// optionHeading is a group heading: semibold highlighted text, one step
// smaller.
func optionHeading(t Tokens, size Size) part {
	m := optionRecipe(t, size)
	font := t.text([5]float32{10, 10, 12, 12, 14}[sizeIndex(size)])
	return part{PaddingX: Set(m.Pad), PaddingY: Set(m.Pad), FontSize: Set(font), LineHeight: Set(float32(12.0 / 10)), Weight: Set(600), Foreground: Set(t.Highlighted)}
}
