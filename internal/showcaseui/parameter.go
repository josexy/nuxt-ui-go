package showcaseui

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/internal/showcase"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// Parameter binds one of the catalog's scalar controls. Value follows the
// host's effective setting, including any All fields override.
type Parameter struct {
	Control     showcase.Control
	Label       func() string
	Value       func() any
	Set         func(any)
	ChoiceLabel func(string) string
	MaxLength   int
	// SwitchEnd puts a switch after its label, lining it up with the other
	// controls in a list that names each one at the start of its row.
	SwitchEnd bool
}

const Custom = "__custom__"

// EditorValue keeps native typing history, including undo and redo (which
// change the signal silently). An external update is not a new user edit.
func EditorValue[T comparable](read func() T, set func(any)) *ui.Signal[T] {
	v := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(value, _ T) { v.Set(value) })
	if set != nil {
		ui.Watch(v.Get, func(value, _ T) {
			if value != ui.Untrack(read) {
				set(value)
			}
		})
	}
	return v
}

func (p Parameter) selected() string {
	if value := p.Value(); value != nil {
		return fmt.Sprint(value)
	}
	return "default"
}
func (p Parameter) options() []nui.Option[string] {
	values := make([]string, 0, len(p.Control.Choices))
	for _, choice := range p.Control.Choices {
		values = append(values, choice.Value)
	}
	if p.Control.Kind == "optionalBoolean" {
		values = []string{"default", "true", "false"}
	}
	if p.selected() == Custom {
		values = append([]string{Custom}, values...)
	}
	items := Choices(values)
	for i, v := range values {
		if p.ChoiceLabel != nil {
			items[i].Label = p.ChoiceLabel(v)
		}
		items[i].Disabled = v == Custom
	}
	return items
}

func (p Parameter) View(t nui.Theme) ui.Element {
	c := p.Control
	switch c.Kind {
	case "boolean":
		v := EditorValue(func() bool { b, _ := p.Value().(bool); return b }, nil)
		return nui.Switch(t, v, func() nui.SwitchOptions {
			o := nui.SwitchOptions{Label: p.Label(), OnChange: func(value bool) { p.Set(value) }}
			if p.SwitchEnd {
				o.Indicator = nui.IndicatorEnd
			}
			return o
		})
	case "text":
		v := EditorValue(func() string { s, _ := p.Value().(string); return s }, p.Set)
		return nui.Input(t, v, nui.InputOptions{MaxLength: p.MaxLength}).Label(p.Label)
	case "number", "integer":
		v := EditorValue(func() float64 { n, _ := p.Value().(float64); return n }, p.Set)
		return nui.InputNumber(t, v, nui.InputNumberOptions{Min: nui.Set(c.Min), Max: nui.Set(c.Max), Step: 1, StepSnapping: nui.Set(c.Kind == "integer")}).Label(p.Label)
	case "select", "optionalBoolean":
		v := EditorValue(p.selected, nil)
		changed := func() {
			value := v.Peek()
			if c.Kind == "select" {
				p.Set(value)
			} else if value == "default" {
				p.Set(nil)
			} else {
				p.Set(value == "true")
			}
		}
		return nui.Select(t, v, p.options, func() nui.SelectOptions { return nui.SelectOptions{Label: p.Label(), OnChange: changed} })
	default:
		panic("unknown quick parameter kind " + c.Kind)
	}
}
