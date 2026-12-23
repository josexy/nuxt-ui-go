package nui

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FormFieldOptions describe the label and supporting text around a control.
type FormFieldOptions struct {
	// Name and Value register a serialized value with an enclosing Form.
	Name, Value                           string
	Label, Description, Help, Hint, Error string
	Required, Disabled                    bool
	Size                                  Size
	Orientation                           Optional[Orientation]
	Decoration
}

type FormFieldProps interface {
	FormFieldOptions | func() FormFieldOptions
}

type fieldControl struct {
	element     ui.Element
	name        func() string
	edit        func() formEdit
	focusTarget func() ui.Element
	activate    func()
}

type fieldScope struct {
	label           ui.Element
	controls        []*fieldControl
	controlsChanged ui.Signal[struct{}]
	opts            func() FormFieldOptions
	post            func(func())
	closed          bool
	rawOpts         func() FormFieldOptions
	disabled        func() bool
	root            ui.Element
	form            *formMount
	formName        string
	formOwner       *byte
	formFocused     bool
}

func (f *fieldScope) first() *fieldControl {
	if len(f.controls) == 0 {
		return nil
	}
	return f.controls[0]
}

// Run after mounting or cleanup so readers see the new first control.
func (f *fieldScope) notifyControls() {
	if !f.closed {
		f.controlsChanged.Notify()
	}
}

// bindField associates the first mounted control with the field's caption.
// Native LabelledBy supplies label focus/toggle behavior and disabled handling.
func bindField(t Theme, e ui.Element, name func() string) *fieldControl {
	return bindFieldAction(t, e, name, nil)
}

func (f *fieldScope) associate(control *fieldControl) {
	control.element.LabelledBy(f.label)
	if control.activate != nil {
		f.label.OnClick(func() {
			control.element.Focus()
			if control.element.Focused() {
				control.activate()
			}
		})
	}
}

func bindFieldAction(t Theme, e ui.Element, name func() string, activate func()) *fieldControl {
	f := t.inScope().field
	if f == nil {
		return nil
	}
	control := &fieldControl{element: e, name: name, activate: activate}
	f.controls = append(f.controls, control)
	if f.first() == control {
		f.associate(control)
	}
	f.post(f.notifyControls)
	required := message("required")
	e.Description(func() string {
		f.controlsChanged.Get()
		if f.first() != control {
			return ""
		}
		o := f.opts()
		parts := []string{o.Description, o.Hint, o.Help}
		if o.Required {
			parts = append(parts, required())
		}
		parts = slices.DeleteFunc(parts, func(part string) bool { return part == "" })
		return strings.Join(parts, "\n")
	})
	ui.OnCleanup(func() {
		if f.closed {
			return
		}
		i := slices.Index(f.controls, control)
		if i < 0 {
			return
		}
		f.controls = slices.Delete(f.controls, i, i+1)
		if i == 0 {
			if first := f.first(); first != nil {
				f.associate(first)
			} else {
				f.label.OnClick(nil)
			}
		}
		f.post(f.notifyControls)
	})
	return control
}

func inheritedFieldError(t Theme, own string) string {
	if own != "" {
		return own
	}
	if f := t.inScope().field; f != nil {
		return f.opts().Error
	}
	return ""
}

// FormField builds its content once. The Theme passed to content carries size,
// error and label association; disabled state is inherited by the native tree.
func FormField[P FormFieldProps](t Theme, props P, content func(Theme)) ui.Element {
	rawOpts := options[FormFieldOptions](props)
	f := &fieldScope{rawOpts: rawOpts, post: ui.Current().Post, form: t.inScope().form, formOwner: new(byte)}
	opts := func() FormFieldOptions {
		o := rawOpts()
		if o.Error == "" {
			o.Error = f.formError()
		}
		return o
	}
	f.opts = opts
	f.disabled = func() bool { return t.disabledIn() || rawOpts().Disabled }
	slots := func() Slots { return opts().Slots }
	size := func() Size {
		return configure(t.Get(), ComponentFormField, ComponentTheme{Size: MD}, ComponentTheme{Size: t.sizeIn(opts().Size)}).Size
	}
	ui.OnCleanup(func() { f.closed = true; f.controls = nil })
	inner := t.withScope(func(sc *scope) { sc.size = size; sc.field = f; sc.disabled = f.disabled })
	headerShown := func() bool { o := opts(); return o.Label != "" || o.Hint != "" || o.Description != "" }
	textStyle := func(slot Slot, strong bool) s.Attr {
		return partStyle(t, ComponentFormField, slot, slots, func() (look, s.Attr) {
			tk := t.Get()
			index := sizeIndex(size())
			font := tk.text([5]float32{12, 12, 14, 14, 16}[index])
			line := [5]float32{16, 16, 20, 20, 24}[index] / [5]float32{12, 12, 14, 14, 16}[index]
			color := tk.Muted
			weight := 400
			if strong {
				color = tk.Text
				weight = 500
			}
			if slot == ErrorSlot {
				color = tk.Error
			}
			return look{base: part{Foreground: Set(color), FontSize: Set(font), LineHeight: Set(line), Weight: Set(weight)}}, s.Attr{}
		})
	}
	root := ui.Column().Role(ui.RoleGroup).Disabled(func() bool { return opts().Disabled })
	root.Style(partStyle(t, ComponentFormField, Root, slots, func() (look, s.Attr) {
		tk := t.Get()
		o := opts()
		direction, align, gap := s.Vertical, s.Stretch, float32(0)
		if headerShown() {
			gap = tk.spacing(4)
		}
		if !vertical(valueOr(o.Orientation, Vertical)) {
			direction, align = s.Horizontal, s.Baseline
			if headerShown() {
				gap = tk.spacing(8)
			}
		}
		return look{base: part{Gap: Set(gap)}}, s.Of(s.MinWidth(0), s.Direction(direction), s.Align(align), s.Justify(s.SpaceBetween))
	}))
	root.Children(func() {
		header := ui.Column().Hidden(func() bool { return !headerShown() }).Style(partStyle(t, ComponentFormField, Header, slots, func() (look, s.Attr) { return look{}, s.MinWidth(0) }))
		header.Children(func() {
			ui.Row().Hidden(func() bool { o := opts(); return o.Label == "" && o.Hint == "" }).Style(s.Align(s.Center), s.Justify(s.SpaceBetween), t.Style(func(tk Tokens) s.Attr { return s.Gap(tk.spacing(4)) })).Children(func() {
				f.label = ui.Row().Hidden(func() bool { return opts().Label == "" }).Style(s.MinWidth(0), s.Align(s.Center), textStyle(Label, true))
				f.label.Children(func() {
					ui.Text(func() string { return opts().Label })
					ui.Text("*").Role(ui.RoleNone).Hidden(func() bool { return !opts().Required }).Style(t.Style(func(tk Tokens) s.Attr { return s.Of(s.TextColor(tk.Error), s.MarginStart(tk.spacing(2))) }))
				})
				ui.Text(func() string { return opts().Hint }).Hidden(func() bool { return opts().Hint == "" }).Style(textStyle(Hint, false))
			})
			ui.Text(func() string { return opts().Description }).Hidden(func() bool { return opts().Description == "" }).Style(textStyle(Description, false))
		})
		ui.Column().Style(partStyle(t, ComponentFormField, Body, slots, func() (look, s.Attr) { return look{base: part{Gap: Set(t.Get().spacing(8))}}, s.MinWidth(0) })).Children(func() {
			if content != nil {
				content(inner)
			}
			ui.Text(func() string { return opts().Error }).Hidden(func() bool { return opts().Error == "" }).Style(textStyle(ErrorSlot, false))
			ui.Text(func() string { return opts().Help }).Hidden(func() bool { o := opts(); return o.Error != "" || o.Help == "" }).Style(textStyle(Help, false))
		})
	})
	f.label.Label(func() string {
		f.controlsChanged.Get()
		if first := f.first(); first != nil && first.name != nil {
			if name := first.name(); name != "" {
				return name
			}
		}
		o := opts()
		name := o.Label
		if name != "" && o.Required {
			name += " *"
		}
		return name
	})
	f.root = root
	if f.form != nil {
		f.form.register(f)
	}
	return root
}

// FieldGroupItem's builder runs once per mounted ID, even as items reorder.
// Change the ID to replace a builder. Use bindings inside it for live content.
type FieldGroupItem struct {
	ID    string
	Build func(Theme) ui.Element
}
type FieldGroupOptions struct {
	Size               Size
	Disabled, Vertical bool
	Decoration
}
type FieldGroupProps interface {
	FieldGroupOptions | func() FieldGroupOptions
}

type fieldGroupEntries struct {
	ids       []string
	entries   map[string]FieldGroupItem
	positions map[string]groupPart
}

// FieldGroup joins keyed controls without remounting them as layout changes.
func FieldGroup[I ui.ListValue[FieldGroupItem], P FieldGroupProps](t Theme, props P, items I) ui.Element {
	opts := options[FieldGroupOptions](props)
	read := listOf[FieldGroupItem](items)
	entries := ui.NewMemoFunc(func() fieldGroupEntries {
		all := read()
		out := fieldGroupEntries{entries: make(map[string]FieldGroupItem, len(all)), positions: make(map[string]groupPart, len(all))}
		for i, item := range all {
			if _, exists := out.entries[item.ID]; item.ID == "" || exists || item.Build == nil {
				panic("nui: FieldGroup needs unique non-empty IDs and builders")
			}
			out.ids = append(out.ids, item.ID)
			out.entries[item.ID] = item
			out.positions[item.ID] = groupPart{first: i == 0, last: i == len(all)-1}
		}
		return out
	}, nil)
	size := func() Size {
		size := t.sizeIn(SizeDefault)
		if global := t.Get().components[ComponentFieldGroup].Size; global != SizeDefault {
			size = global
		}
		if own := opts().Size; own != SizeDefault {
			size = own
		}
		return size
	}
	root := ui.Row().Disabled(func() bool { return opts().Disabled }).Style(partStyle(t, ComponentFieldGroup, Root, func() Slots { return opts().Slots }, func() (look, s.Attr) {
		direction := s.Horizontal
		if opts().Vertical {
			direction = s.Vertical
		}
		return look{base: part{Gap: Set(float32(-1))}}, s.Of(s.MinWidth(0), s.Direction(direction), s.Align(s.Stretch))
	}))
	root.Children(func() {
		ui.For(func() []string { return entries.Get().ids }, func(id string) string { return id }, func(id string) {
			inner := t.withScope(func(sc *scope) {
				sc.size = size
				sc.disabled = func() bool { return t.disabledIn() || opts().Disabled }
				sc.group = func() groupPart { g := entries.Get().positions[id]; g.vertical = opts().Vertical; return g }
			})
			ui.Untrack(entries.Get).entries[id].Build(inner)
		})
	})
	return root
}

type ScrollDirection uint8

const (
	ScrollVertical ScrollDirection = iota
	ScrollHorizontal
	ScrollBoth
)

type ScrollAreaOptions struct {
	Direction      ScrollDirection
	ScrollbarColor Optional[s.Color]
	ScrollbarWidth Optional[float32]
	// State is an optional native state created with ui.NewScrollState.
	// Its binding is chosen at mount; its values remain reactive.
	State *ui.ScrollState
	Decoration
}
type ScrollAreaProps interface {
	ScrollAreaOptions | func() ScrollAreaOptions
}

// ScrollArea sizes a themed wrapper around a native scroll container.
// State can inspect/control scrolling; nil keeps it local to this instance.
func ScrollArea[P ScrollAreaProps](t Theme, props P, content func()) ui.Element {
	opts := options[ScrollAreaOptions](props)
	slots := func() Slots { return opts().Slots }
	theme := ui.NewMemo(func() *ui.Theme {
		tk := t.Get()
		o := opts()
		native := tk.Native()
		native.Scrollbar = tk.BorderAccented
		if o.ScrollbarColor.Set {
			native.Scrollbar = o.ScrollbarColor.Value
		}
		if o.ScrollbarWidth.Set {
			native.ScrollbarWidth = o.ScrollbarWidth.Value
		}
		return native
	})
	root := ui.Themed(theme).Style(partStyle(t, ComponentScrollArea, Root, slots, func() (look, s.Attr) {
		return look{base: part{Background: Set(s.Transparent)}}, s.Of(s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip))
	}))
	state := ui.Untrack(opts).State
	root.Children(func() {
		scroll := ui.ScrollView().Style(partStyle(t, ComponentScrollArea, Body, slots, func() (look, s.Attr) {
			direction, overflow := s.Vertical, s.Scroll
			switch opts().Direction {
			case ScrollVertical:
			case ScrollHorizontal:
				direction, overflow = s.Horizontal, s.ScrollX
			case ScrollBoth:
				overflow = s.ScrollBoth
			default:
				panic("nui: invalid scroll direction")
			}
			return look{}, s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Direction(direction), s.Overflow(overflow))
		}))
		if state != nil {
			scroll.TrackScroll(state)
		}
		if content != nil {
			scroll.Children(content)
		}
	})
	return root
}
