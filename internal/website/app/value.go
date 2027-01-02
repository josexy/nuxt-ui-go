package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	"github.com/josexy/nuxt-ui-go/internal/showcaseui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// initial distinguishes the Go zero value from a useful starting sample
// when explicitly adding an item or switching a pointer on.
func initial(sc showcase.ValueSchema, sample bool) any {
	if sc.Kind == "array" && sc.Length > 0 {
		values := make([]any, sc.Length)
		for i := range values {
			values[i] = initial(schemas()[sc.Item], sample)
		}
		return values
	}
	if sc.Kind == "object" {
		obj := map[string]any{}
		if sample {
			for _, f := range sc.Fields {
				switch f.Name {
				case "Label", "Title", "Value":
					if schemas()[f.Type].Kind == "text" {
						obj[f.Name] = "Example"
					}
				case "Build":
					if schemas()[f.Type].Kind == "function" {
						obj[f.Name] = map[string]any{"mode": "content", "text": "Example"}
					}
				}
			}
		}
		return obj
	}
	if !sample {
		switch sc.Kind {
		case "color":
			return "#00000000"
		case "icon", "image", "optional", "pointer", "window", "function", "reference":
			return nil
		case "number", "integer", "duration":
			return float64(0)
		}
	}
	return sc.Sample
}
func (n fieldNode) stringValue() string {
	if v := n.value(); v != nil {
		return fmt.Sprint(v)
	}
	return ""
}
func (n fieldNode) selectValue(t nui.Theme, choices []string, read func() string, set func(string), label func(string) string) {
	selected := showcaseui.EditorValue(read, nil)
	el := nui.Select(t, selected, func() []nui.Option[string] {
		items := showcaseui.Choices(choices)
		for i, v := range choices {
			if label != nil {
				items[i].Label = label(v)
			} else {
				items[i].Label = strings.TrimPrefix(strings.TrimPrefix(v, "nui."), "ui.")
			}
		}
		return items
	}, func() nui.SelectOptions {
		return nui.SelectOptions{Label: n.path, Size: nui.SM, Disabled: n.disabled(), OnChange: func() { set(selected.Peek()) }}
	}).Style(s.MinWidth(0), s.Width(s.Fill))
	n.focusName(el, func() string { return n.path })
}
func (n fieldNode) textInput(t nui.Theme, rows, limit int) {
	v := showcaseui.EditorValue(n.stringValue, n.set)
	opts := func() nui.InputOptions {
		return nui.InputOptions{Label: n.path, Size: nui.SM, Disabled: n.disabled(), MaxLength: limit}
	}
	var el ui.Element
	if rows > 0 {
		el = nui.Textarea(t, v, func() nui.TextareaOptions { return nui.TextareaOptions{Rows: rows, InputOptions: opts()} }).Element
	} else {
		el = nui.Input(t, v, opts).Element
	}
	n.focusName(el, func() string { return n.path })
}
func (n fieldNode) control(t nui.Theme) {
	sc := n.schema
	switch sc.Kind {
	case "text", "date", "enum":
		if len(sc.Choices) > 0 {
			n.selectValue(t, sc.Choices, n.stringValue, func(v string) { n.set(v) }, nil)
		} else {
			n.textInput(t, 0, 500)
		}
	case "boolean":
		n.selectValue(t, []string{"true", "false"}, n.stringValue, func(v string) { n.set(v == "true") }, n.choice)
	case "number", "integer", "duration":
		v := showcaseui.EditorValue(func() float64 { v, _ := n.value().(float64); return v }, n.set)
		el := nui.InputNumber(t, v, func() nui.InputNumberOptions {
			return nui.InputNumberOptions{InputOptions: nui.InputOptions{Label: n.path, Disabled: n.disabled(), Size: nui.SM}, Step: 1, StepSnapping: nui.Set(sc.Kind == "integer"), DisableWheelChange: true}
		})
		n.focusName(el.Element, func() string { return n.path })
	case "window":
		n.selectValue(t, []string{"", "current"}, n.stringValue, func(v string) {
			if v == "" {
				n.set(nil)
			} else {
				n.set(v)
			}
		}, func(v string) string {
			if v == "" {
				return n.text("none")
			}
			return n.text("currentWindow")
		})
	case "array":
		n.array(t)
	case "map", "slots":
		n.mapping(t)
	case "flags":
		n.flags(t)
	case "pointer", "optional":
		empty := "none"
		if sc.Kind == "optional" {
			empty = "inherit"
		}
		inner := n
		inner.schema = schemas()[sc.Item]
		inner.depth++
		if len(sc.Choices) > 0 {
			inner.schema.Choices = sc.Choices
		}
		n.selectValue(t, []string{empty, "setValue"}, func() string {
			if n.value() == nil {
				return empty
			}
			return "setValue"
		}, func(v string) {
			if v == empty {
				n.set(nil)
			} else {
				n.set(initial(inner.schema, true))
			}
		}, n.text)
		ui.Show(func() bool { return n.value() != nil }, func() { inner.control(t) })
	case "object":
		n.group(t, func() string { return strings.TrimPrefix(sc.Type, "nui.") }, func(t nui.Theme) { n.fields(t, sc.Fields) })
	case "color":
		n.color(t)
	case "function":
		n.callback(t)
	case "image":
		n.image(t)
	case "icon":
		n.icon(t)
	case "reference":
		note(t, n.label("configuredInGo")).Style(s.FontSize(13))
	default:
		note(t, n.label("configuredInGo"))
	}
}

func (n fieldNode) flags(t nui.Theme) {
	ui.Row().Style(s.Wrap(true), s.Gap(10), s.MinWidth(0)).Children(func() {
		for _, flag := range n.schema.Choices {
			on := showcaseui.EditorValue(func() bool { return slices.Contains(list(n.value()), any(flag)) }, nil)
			nui.Checkbox(t, on, func() nui.CheckboxOptions {
				return nui.CheckboxOptions{
					Label: strings.TrimPrefix(flag, "ui."), Disabled: n.disabled(), OnChange: func(checked bool) {
						values := slices.Clone(list(ui.Untrack(n.value)))
						values = slices.DeleteFunc(values, func(v any) bool { return v == flag })
						if checked {
							values = append(values, flag)
						}
						n.set(values)
					},
				}
			})
		}
	})
}

func (n fieldNode) color(t nui.Theme) {
	choices := n.schema.Choices
	custom := func() bool { return !slices.Contains(choices, n.stringValue()) }
	if len(choices) > 0 {
		n.selectValue(t, append([]string{""}, choices...), func() string {
			if custom() {
				return ""
			}
			return n.stringValue()
		}, func(v string) {
			if v == "" {
				v = "#000000"
			}
			n.set(v)
		}, func(v string) string {
			if v == "" {
				return n.text("customColor")
			}
			return v
		})
	}
	ui.Show(custom, func() {
		open := ui.NewSignal(false)
		color := showcaseui.EditorValue(func() s.Color {
			c, err := s.ParseHex(n.stringValue())
			if err != nil {
				return s.Transparent
			}
			return c
		}, nil)
		ui.Row().Style(s.Align(s.Center), s.MinWidth(0), s.Gap(8)).Children(func() {
			button := nui.Button(t, "", func() nui.ButtonOptions {
				return nui.ButtonOptions{
					AccessibleLabel: n.text("customColor") + " " + n.path, Disabled: n.disabled(), Square: true, Size: nui.SM, Variant: nui.Outline,
					Decoration: nui.Decoration{Slots: nui.Slots{nui.Root: s.Background(color.Get())}},
				}
			}).OnClick(func() { open.Set(!open.Peek()) })
			nui.Popover(t, button, open, func() nui.PopoverOptions {
				return nui.PopoverOptions{Label: n.path, Width: nui.Set(float32(280)), Disabled: n.disabled()}
			}, func() {
				nui.ColorPicker(t, color, nui.ColorPickerOptions{Label: n.path, Size: nui.SM, Throttle: nui.Set(time.Duration(0)), OnChange: func(v s.Color) { n.set(fmt.Sprintf("#%02x%02x%02x%02x", v.R, v.G, v.B, v.A)) }})
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() { n.textInput(t, 0, 9) })
		})
	})
}
func (n fieldNode) icon(t nui.Theme) {
	const svg = `<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="8"/></svg>`
	choices := n.schema.Choices
	custom := func() bool { return n.value() != nil && !slices.Contains(choices, n.stringValue()) }
	n.selectValue(t, append(append([]string{""}, choices...), "SVG"), func() string {
		if custom() {
			return "SVG"
		}
		return n.stringValue()
	}, func(v string) {
		switch v {
		case "":
			n.set(nil)
		case "SVG":
			n.set(svg)
		default:
			n.set(v)
		}
	}, func(v string) string {
		if v == "" {
			return n.text("none")
		}
		return v
	})
	ui.Show(custom, func() { n.textInput(t, 4, 65536) })
}
