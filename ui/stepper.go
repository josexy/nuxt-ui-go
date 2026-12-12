package nui

import (
	"cmp"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type StepItem struct {
	ID, Title, Description string
	Icon                   *ui.SVG
	Disabled               bool
	Content                func(Theme)
	Decoration
}
type StepperOptions struct {
	Label              string
	Vertical, Disabled bool
	Linear             Optional[bool]
	Color              Color
	Size               Size
	CanSelect          func(string) bool
	OnChange           func(string)
	Decoration
}
type StepperProps interface {
	StepperOptions | func() StepperOptions
}
type stepMetrics struct{ diameter, icon, font, text, line, gap, inset float32 }

func stepsMetrics(t Tokens, size Size) stepMetrics {
	i := sizeIndex(size)
	return stepMetrics{t.spacing([5]float32{24, 32, 40, 48, 56}[i]), t.spacing([5]float32{12, 16, 20, 24, 28}[i]), t.text([5]float32{12, 14, 16, 18, 20}[i]), t.text([5]float32{12, 12, 14, 16, 18}[i]), [5]float32{16.0 / 12, 16.0 / 12, 20.0 / 14, 24.0 / 16, 28.0 / 18}[i], t.spacing([5]float32{6, 8, 10, 12, 14}[i]), t.spacing([5]float32{16, 20, 28, 32, 36}[i])}
}
func navigationAccent(t Tokens, color Color) s.Color {
	if color == Neutral {
		return t.InvertedBackground
	}
	return t.color(color)
}

func Stepper[I ui.ListValue[StepItem], P StepperProps](t Theme, value *ui.Signal[string], items I, props P) ui.Element {
	if value == nil {
		panic("nui: Stepper requires a selected-ID signal")
	}
	opts := options[StepperOptions](props)
	c := ui.Current()
	label := message("stepperLabel")
	data := navigationData[StepItem](items, func(it StepItem) string { return it.ID }, "Stepper")
	keys := navigationKeys(data)
	current := ui.NewMemo(func() int {
		if i, ok := data.Get().positions[value.Get()]; ok {
			return i
		}
		return -1
	})
	blocked := func(id string) bool {
		o, d := opts(), data.Get()
		it, ok := d.byID[id]
		return !ok || o.Disabled || it.Disabled || valueOr(o.Linear, true) && d.positions[id] > current.Get()+1
	}
	config := func() ComponentTheme {
		o := opts()
		return configure(t.Get(), ComponentStepper, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: o.Size})
	}
	metrics := func() stepMetrics { return stepsMetrics(t.Get(), config().Size) }
	slots := func() Slots { return opts().Slots }
	root := ui.Column().Role(ui.RoleGroup).Label(func() string { return cmp.Or(opts().Label, label()) }).Style(partStyle(t, ComponentStepper, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		axis := s.Vertical
		if opts().Vertical {
			axis = s.Horizontal
		}
		return look{base: part{Gap: Set(tk.spacing(16)), Font: Set(tk.Font), Foreground: Set(tk.Text)}}, s.Of(s.MinWidth(0), s.Direction(axis), s.Align(s.Start))
	}))
	root.OnChange(func() {
		if fn := ui.Untrack(opts).OnChange; fn != nil {
			fn(value.Peek())
		}
	})
	elements := map[string]ui.Element{}
	var body ui.Element
	var bodyPointer func() bool
	bodyID := ""
	mounted := false
	alive := true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(func() struct {
		id               string
		data             *navigationItems[StepItem]
		disabled, linear bool
	} {
		o := opts()
		return struct {
			id               string
			data             *navigationItems[StepItem]
			disabled, linear bool
		}{value.Get(), data.Get(), o.Disabled, valueOr(o.Linear, true)}
	}, func(v, _ struct {
		id               string
		data             *navigationItems[StepItem]
		disabled, linear bool
	}) {
		restore := mounted && body.FocusWithin() && (bodyID != v.id || v.data.byID[bodyID].Content == nil)
		pointer := restore && bodyPointer()
		for id, e := range elements {
			if e.Focused() && ui.Untrack(func() bool { return blocked(id) }) {
				pointer = !e.FocusVisible()
				restore = true
				break
			}
		}
		if !restore || v.disabled {
			return
		}
		target := v.id
		if ui.Untrack(func() bool { return blocked(target) }) {
			target = ""
			for _, id := range v.data.keys {
				if !ui.Untrack(func() bool { return blocked(id) }) {
					target = id
					break
				}
			}
		}
		if target == "" {
			return
		}
		if e, ok := elements[target]; ok {
			e.FocusRing(!pointer).Focus()
			return
		}
		c.Post(func() {
			if alive && !ui.Untrack(func() bool { return blocked(target) }) {
				if e, ok := elements[target]; ok {
					e.FocusRing(!pointer).Focus()
				}
			}
		})
	})
	root.Children(func() {
		list := ui.Row().Disabled(func() bool { return opts().Disabled }).Style(partStyle(t, ComponentStepper, List, slots, func() (look, s.Attr) {
			tk := t.Get()
			layout := s.Of(s.Width(s.Fill), s.MinWidth(0), s.Direction(s.Horizontal), s.Align(s.Start))
			gap := float32(0)
			if opts().Vertical {
				layout = s.Of(s.MinWidth(0), s.NoShrink(true), s.Direction(s.Vertical), s.Align(s.Stretch))
				gap = tk.spacing(16)
			}
			return look{base: part{Gap: Set(gap)}}, layout
		}))
		navigationGroupDirection(list, func() bool { return opts().Vertical })
		list.Children(func() {
			ui.For(keys, func(id string) string { return id }, func(id string) {
				item := func() StepItem { return data.Get().byID[id] }
				position := func() int { return data.Get().positions[id] }
				partSlots := func() Slots { return mergeSlots(opts().Slots, item().Slots) }
				ui.Column().Style(partStyle(t, ComponentStepper, Item, partSlots, func() (look, s.Attr) {
					m := metrics()
					axis := s.Vertical
					gap := float32(0)
					extra := s.Of(s.MinWidth(0), s.Grow(1), s.Basis(0), s.TextAlign(s.Center))
					if opts().Vertical {
						axis = s.Horizontal
						gap = m.gap
						extra = s.Of(s.MinWidth(0), s.Align(s.Stretch))
					}
					return look{base: part{Gap: Set(gap)}}, s.Of(extra, s.Direction(axis))
				})).Children(func() {
					ui.Column().Style(partStyle(t, ComponentStepper, Header, partSlots, func() (look, s.Attr) {
						m := metrics()
						a := s.Of(s.MinWidth(0), s.Align(s.Center), s.Width(s.Fill))
						if opts().Vertical {
							a = s.Of(s.MinWidth(0), s.Align(s.Center), s.Width(m.diameter), s.NoShrink(true))
						}
						return look{}, a
					})).Children(func() {
						e := actionBase().Label(func() string { return item().Title }).Description(func() string { return item().Description }).Disabled(func() bool { return blocked(id) }).Checked(func() bool { return value.Get() == id }).FocusRing(true)
						restoreNativeRing(e)
						elements[id] = e
						ui.OnCleanup(func() { delete(elements, id) })
						e.OnClick(func() {
							o := ui.Untrack(opts)
							if o.CanSelect != nil && !o.CanSelect(id) {
								return
							}
							if value.Peek() != id {
								value.Set(id)
								root.SetChanged()
							}
						})
						e.Style(partStyle(t, ComponentStepper, Trigger, partSlots, func() (look, s.Attr) {
							tk, m := t.Get(), metrics()
							bg, fg := tk.Elevated, tk.Muted
							if position() <= current.Get() {
								bg, fg = navigationAccent(tk, config().Color), tk.Inverted
							}
							return look{base: part{Background: Set(bg), Foreground: Set(fg), Radius: Set(float32(999)), FontSize: Set(m.font), Weight: Set(600)}}, s.Of(s.Width(m.diameter), s.Height(m.diameter), s.Align(s.Center), s.Justify(s.Center))
						}))
						e.Children(func() {
							ui.Box().Style(partStyle(t, ComponentStepper, Indicator, partSlots, func() (look, s.Attr) {
								return look{}, s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
							})).Children(func() {
								ui.DynamicOn(func() *ui.SVG { return item().Icon }, func(icon *ui.SVG) {
									if icon != nil {
										ui.Icon(icon).Style(partStyle(t, ComponentStepper, Leading, partSlots, func() (look, s.Attr) { size := metrics().icon; return look{}, s.Of(s.Width(size), s.Height(size)) }))
									} else {
										ui.Text(func() string { return fmt.Sprint(position() + 1) })
									}
								})
							})
						})
						ui.Show(func() bool { return position() < len(data.Get().keys)-1 }, func() {
							connector := ui.Box().IgnoreInput(true).Style(t.Style(func(tk Tokens) s.Attr {
								m := metrics()
								if opts().Vertical {
									return s.Of(s.Position(s.Absolute), s.Top(m.diameter+tk.spacing(6)), s.Bottom(-tk.spacing(10)), s.InsetStart(m.diameter/2-1), s.Width(2))
								}
								return s.Of(s.Position(s.Absolute), s.InsetStart(s.Percent(50)), s.Width(s.Percent(100)), s.Top(m.diameter/2-1), s.Height(2), s.PaddingX(m.inset))
							}))
							connector.Children(func() {
								line := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
								styleLine(t, ComponentStepper, SeparatorSlot, line, partSlots, func() (part, lineMaterial) {
									tk := t.Get()
									color := tk.Accented
									if position() < current.Get() {
										color = navigationAccent(tk, config().Color)
									}
									opacity := float32(1)
									if item().Disabled || opts().Disabled {
										opacity = .5
									}
									return part{Background: Set(color), Radius: Set(float32(999)), Opacity: Set(opacity)}, lineMaterial{vertical: opts().Vertical}
								})
							})
						})
					})
					ui.Column().Style(partStyle(t, ComponentStepper, Body, partSlots, func() (look, s.Attr) {
						m := metrics()
						layout := s.Of(s.MinWidth(0), s.MarginTop(m.gap))
						if opts().Vertical {
							layout = s.Of(s.MinWidth(0), s.Grow(1))
						}
						return look{base: part{FontSize: Set(m.text), LineHeight: Set(m.line)}}, layout
					})).Children(func() {
						ui.Show(func() bool { return item().Title != "" }, func() {
							ui.Text(func() string { return item().Title }).Style(partStyle(t, ComponentStepper, Label, partSlots, func() (look, s.Attr) {
								return look{base: part{Foreground: Set(t.Get().Text), Weight: Set(500)}}, s.MinWidth(0)
							}))
						})
						ui.Show(func() bool { return item().Description != "" }, func() {
							ui.Text(func() string { return item().Description }).Style(partStyle(t, ComponentStepper, Description, partSlots, func() (look, s.Attr) { return look{base: part{Foreground: Set(t.Get().Muted)}}, s.MinWidth(0) }))
						})
					})
				})
			})
		})
		ui.DynamicOn(func() string {
			id := value.Get()
			if data.Get().byID[id].Content != nil {
				return id
			}
			return ""
		}, func(id string) {
			if id == "" {
				return
			}
			bodyID = id
			body = ui.Column()
			bodyPointer = panelPointer(body)
			mounted = true
			thisBody := body
			ui.OnCleanup(func() {
				if body == thisBody {
					mounted = false
				}
			})
			body.Style(partStyle(t, ComponentStepper, Panel, slots, func() (look, s.Attr) {
				a := s.Of(s.MinWidth(0), s.Width(s.Fill))
				if opts().Vertical {
					a = s.Of(s.MinWidth(0), s.Grow(1))
				}
				return look{base: part{Gap: Set(t.Get().spacing(12))}}, a
			})).Children(func() { ui.Untrack(data.Get).byID[id].Content(t) })
		})
	})
	return root
}
