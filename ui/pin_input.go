package nui

import (
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type PinInputOptions struct {
	Label                              string
	Length                             int
	Disabled, Mask, Numeric, Highlight bool
	Color                              Color
	Size                               Size
	Separator                          []int
	SeparatorEvery                     int
	OnChange, OnComplete               func(string)
	Decoration
}
type PinInputProps interface {
	PinInputOptions | func() PinInputOptions
}

type pinLayout struct {
	length     int
	separators uint32
}

func pinInputLayout(o PinInputOptions) pinLayout {
	n := o.Length
	if n == 0 {
		n = 5
	}
	if n < 1 || n > 32 {
		panic("nui: PIN length must be 1..32")
	}
	p := pinLayout{length: n}
	for _, at := range o.Separator {
		if at > 0 && at < n {
			p.separators |= 1 << at
		}
	}
	if o.SeparatorEvery > 0 {
		for at := o.SeparatorEvery; at < n; at += o.SeparatorEvery {
			p.separators |= 1 << at
		}
	}
	return p
}
func (p pinLayout) groups() []int {
	var groups []int
	previous := 0
	for at := 1; at < p.length; at++ {
		if p.separators&(1<<at) != 0 {
			groups = append(groups, at-previous)
			previous = at
		}
	}
	return append(groups, p.length-previous)
}

// PinInput uses the native code editor and cell renderer. Root is its style
// part; native cell selection, composition, separators and caret remain native.
// Variant, Placeholder, ReadOnly and separate cell styles are not supported.
func PinInput[P PinInputProps](t Theme, value *ui.Signal[string], props P) *ui.OneTimeCodeElement {
	if value == nil {
		panic("nui: PinInput requires a code signal")
	}
	opts := options[PinInputOptions](props)
	layout := ui.NewMemo(func() pinLayout { return pinInputLayout(opts()) })
	config := func() ComponentTheme {
		o := opts()
		return configure(t.Get(), ComponentPinInput, ComponentTheme{Color: Primary, Size: MD}, ComponentTheme{Color: o.Color, Size: t.sizeIn(o.Size)})
	}
	rootSlots := func() Slots { return opts().Slots }
	native := ui.NewMemoFunc(func() *ui.Theme {
		tk := t.Get()
		n := tk.Native()
		n.Accent = fieldColor(tk, config().Color)
		n.Focus = tk.focusColor(config().Color)
		n.Selection = n.Accent.Alpha(.20)
		return n
	}, nil)
	var input *ui.OneTimeCodeElement
	ui.Themed(native).Style(s.Background(s.Transparent)).Children(func() {
		input = ui.OneTimeCodeInput(value)
		focusOnKeys(input.Element, ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyBackspace, ui.KeyDelete)
		// A closure reads current acceptance options inside each native edit.
		// Full-width Latin input is normalized by the native code editor first.
		if o, fixed := any(props).(PinInputOptions); !fixed || !o.Numeric {
			input.Accept(func(r rune) (rune, bool) {
				o := ui.Untrack(opts)
				return r, !unicode.IsControl(r) && (!o.Numeric || r >= '0' && r <= '9')
			})
		}
		follow(props, layout.Get, func(p pinLayout) {
			g := p.groups()
			if len(g) == 1 {
				input.Length(p.length)
			} else {
				input.Groups(g...)
			}
		})
		input.Masked(func() bool { return opts().Mask }).Disabled(func() bool { return opts().Disabled })
		digits := formatMessage("pinDigits", func() map[string]any { return map[string]any{"count": layout.Get().length} })
		characters := formatMessage("pinCharacters", func() map[string]any { return map[string]any{"count": layout.Get().length} })
		name := func() string {
			o := opts()
			if o.Label != "" {
				return o.Label
			}
			if f := t.inScope().field; f != nil {
				return ""
			}
			if o.Numeric {
				return digits()
			}
			return characters()
		}
		input.Label(name).Error(func() string { return inheritedFieldError(t, "") })
		if control := bindField(t, input.Element, name); control != nil {
			control.edit = func() formEdit { return formEdit{draft: value.Get()} }
		}
		input.Style(partStyle(t, ComponentPinInput, Root, rootSlots, func() (look, s.Attr) {
			tk, o := t.Get(), opts()
			v := config()
			i := sizeIndex(v.Size)
			cell := tk.text([5]float32{24, 28, 32, 36, 40}[i])
			gap := tk.spacing(6)
			p := layout.Get()
			groups := p.groups()
			width := float32(p.length)*cell + float32(p.length-1)*gap + float32(len(groups)-1)*(gap+max(gap, 8))
			border := tk.BorderAccented
			if o.Highlight {
				border = fieldColor(tk, v.Color)
			}
			if inheritedFieldError(t, "") != "" {
				border = tk.Error
			}
			// The native painter reads BorderColor directly for each cell; nui's
			// inset-shadow border recipe would style the overall box instead.
			l := look{base: part{Foreground: Set(tk.Highlighted), Radius: Set(tk.Radius), Font: Set(tk.Font), FontSize: Set(buttonMetrics(tk, v.Size).Font)}, extraStates: []func(...s.Attr) s.Attr{s.Hover, s.Invalid}}
			return l, s.Of(tk.fadeColors(), s.BorderColor(border), s.Hover(s.BorderColor(border)), s.Invalid(s.BorderColor(border)), s.Width(width), s.Height(cell), s.AlignSelf(s.Start), s.Gap(gap), s.NoShrink(true))
		}))
		input.OnChange(func() {
			o := ui.Untrack(opts)
			text := value.Peek()
			if o.OnChange != nil {
				o.OnChange(text)
			}
		})
		input.OnComplete(func(text string) {
			if fn := ui.Untrack(opts).OnComplete; fn != nil {
				fn(text)
			}
		})
	})
	return input
}
