package nui_test

import (
	"bytes"
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/josexy/nuxt-ui-go/icons/lucide"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

// fieldPixels are a field's border, at the middle of its top edge, and its
// focus ring just above it.
func fieldPixels(t testing.TB, tt *ui.Tester, label string) [2]color.RGBA {
	t.Helper()
	r := bounds(t, tt, label)
	x, y := int(r.X+r.W/2), int(r.Y)
	return [2]color.RGBA{tt.Image().RGBAAt(x, y), tt.Image().RGBAAt(x, y-2)}
}

// magentaBox is where a part a test inked magenta shows.
func magentaBox(t testing.TB, tt *ui.Tester) ui.Rect {
	t.Helper()
	r := colorBox(tt.Image(), magenta, 60)
	if r.W == 0 {
		t.Fatal("no magenta part shows")
	}
	return r
}

// A typed value reaches the bound signal; the app's write shows in the field
// without a change callback, as does a second field bound to it.
func TestInputUserEditsABoundValue(t *testing.T) {
	name := ui.NewSignal("Ada")
	changes := 0
	tt := tester(t, func() {
		th := nui.Fixed(nui.Light())
		ui.Column().Style(s.Gap(8)).Children(func() {
			nui.Input(th, name, nui.InputOptions{Label: "Name", OnChange: func(string) { changes++ }})
			nui.Input(th, name, nui.InputOptions{Label: "Copy"})
		})
	}, 300, 120)
	click(t, tt, "Name")
	tt.Key(0, ui.KeyEnd)
	tt.Type("m")
	if name.Peek() != "Adam" || changes != 1 {
		t.Fatalf("typing m: value %q, changes %d", name.Peek(), changes)
	}
	if a, _ := tt.AccessNamed("Copy"); a.Value != "Adam" {
		t.Fatalf("the second field shows %q", a.Value)
	}
	name.Set("Grace")
	if a, _ := tt.AccessNamed("Name"); a.Value != "Grace" || changes != 1 {
		t.Fatalf("the app's write: field %q, changes %d", a.Value, changes)
	}
	clean(t, tt)
}

// A focused Input holding a draft takes new options in place: it shows its
// invalid look and is reported invalid, keeps the focus and the draft, and
// makes nothing.
func TestInputFollowsItsOptions(t *testing.T) {
	value := ui.NewSignal("")
	invalid := ui.NewSignal(false)
	placeholder := ui.NewSignal("Your name")
	tt := tester(t, func() {
		th := nui.Fixed(nui.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			nui.Input(th, value, func() nui.InputOptions {
				return nui.InputOptions{Label: "Name", Placeholder: placeholder.Get(), Invalid: invalid.Get()}
			}).Style(s.Width(240))
		})
	}, 300, 90)
	click(t, tt, "Name")
	tt.Type("Dra")
	tt.Compose("ft", 2)
	tt.Advance(time.Second)
	focused := fieldPixels(t, tt, "Name")
	if n := made(tt, func() { invalid.Set(true); placeholder.Set("Required") }); n != 0 {
		t.Fatalf("new options made %d nodes", n)
	}
	tt.Advance(time.Second)
	got := fieldPixels(t, tt, "Name")
	a, _ := tt.AccessNamed("Name")
	if !a.Invalid || a.Placeholder != "Required" || !tt.Focused("Name") || value.Peek() != "Dra" {
		t.Fatalf("invalid %v placeholder %q focused %v value %q", a.Invalid, a.Placeholder, tt.Focused("Name"), value.Peek())
	}
	if !shows(got[0], nui.Light().Error) || got == focused {
		t.Fatalf("the invalid look did not show: %v, focused %v", got, focused)
	}
	tt.Type("ft")
	if value.Peek() != "Draft" {
		t.Fatalf("the composition was lost: %q", value.Peek())
	}
	clean(t, tt)
}

func TestCompositionInputEnterAndEscapeDoNotSubmit(t *testing.T) {
	value := ui.NewSignal("")
	submits, changes := 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Input(th, value, nui.InputOptions{Label: "Name", OnChange: func(string) { changes++ }, OnSubmit: func(string) { submits++ }}).Style(s.Width(260))
	}, 400, 150)
	click(t, tt, "Name")
	tt.Compose("lin", 3)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if submits != 0 || value.Peek() != "" || changes != 0 {
		t.Fatalf("composing keys reached the field: submits=%d value=%q changes=%d", submits, value.Peek(), changes)
	}
	tt.Type("林")
	if value.Peek() != "林" || changes != 1 || submits != 0 {
		t.Fatalf("commit: value=%q changes=%d submits=%d", value.Peek(), changes, submits)
	}
	tt.Key(0, ui.KeyEnter)
	if submits != 1 {
		t.Fatalf("Enter after the commit submitted %d times", submits)
	}
	clean(t, tt)
}

func TestInputMethodFollowsNativeEditor(t *testing.T) {
	for _, name := range []string{"Input", "Textarea"} {
		t.Run(name, func(t *testing.T) {
			value, enabled := ui.NewSignal(""), ui.NewSignal(true)
			changes := 0
			var composing func() bool
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				opts := nui.InputOptions{Label: "Code", OnChange: func(string) { changes++ }}
				if name == "Input" {
					composing = nui.Input(th, value, opts).InputMethod(enabled).Composing
				} else {
					composing = nui.Textarea(th, value, nui.TextareaOptions{InputOptions: opts}).InputMethod(enabled).Composing
				}
			}, 360, 200)
			defer clean(t, tt)
			click(t, tt, "Code")
			tt.Compose("ni", 2)
			if !composing() {
				t.Fatal("composition did not start")
			}
			enabled.Set(false)
			tt.Frame()
			if active, off := tt.TextInputActive(); !active || !off || composing() || value.Peek() != "" || changes != 0 {
				t.Fatal("disabling composition should discard preedit without committing or blurring")
			}
			tt.Type("ab")
			enabled.Set(true)
			tt.Frame()
			if active, off := tt.TextInputActive(); !active || off || !tt.Focused("Code") || value.Peek() != "ab" || changes != 1 {
				t.Fatalf("restoring composition: active=%t off=%t text=%q changes=%d", active, off, value.Peek(), changes)
			}
		})
	}
}

func TestInputCompositionCommitsBeforeButtonClick(t *testing.T) {
	for _, tc := range []struct {
		name             string
		multiline, touch bool
	}{
		{"Input/mouse", false, false},
		{"Input/touch", false, true},
		{"Textarea/mouse", true, false},
		{"Textarea/touch", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("")
			var changes []string
			var sent []string
			var send ui.Element
			tt := tester(t, func() {
				th := nui.App(nui.DefaultApp())
				opts := nui.InputOptions{Label: "Message", OnChange: func(s string) { changes = append(changes, s) }}
				if tc.multiline {
					nui.Textarea(th, value, nui.TextareaOptions{InputOptions: opts})
				} else {
					nui.Input(th, value, opts)
				}
				send = nui.Button(th, "Send", nui.ButtonOptions{}).OnClick(func() { sent = append(sent, value.Peek()) })
			}, 400, 240)
			defer clean(t, tt)
			click(t, tt, "Message")
			tt.Compose("你好", 2)
			at := send.Bounds().Center()
			if tc.touch {
				tt.FingerDown(at)
			}
			if value.Peek() != "" || len(changes) != 0 {
				t.Fatalf("composition committed early: value %q, changes %q", value.Peek(), changes)
			}
			if tc.touch {
				tt.FingerUp(at)
			} else {
				click(t, tt, "Send")
			}
			if !slices.Equal(sent, []string{"你好"}) || value.Peek() != "你好" || !slices.Equal(changes, sent) {
				t.Fatalf("sent %q, value %q, changes %q", sent, value.Peek(), changes)
			}
			if !send.Focused() || send.FocusVisible() {
				t.Fatal("pointer activation should leave focus on Send without a ring")
			}
		})
	}
}

func TestInputCompositionRequiresCompletedTap(t *testing.T) {
	for _, gesture := range []string{"cancel", "pan", "disabled", "tap in scroll area"} {
		t.Run(gesture, func(t *testing.T) {
			value := ui.NewSignal("")
			var input *ui.TextInputElement
			var send ui.Element
			var sent []string
			tt := tester(t, func() {
				th := nui.App(nui.DefaultApp())
				input = nui.Input(th, value, nui.InputOptions{Label: "Message"})
				nui.ScrollArea(th, nui.ScrollAreaOptions{}, func() {
					ui.Box().Style(s.Height(60))
					send = nui.Button(th, "Send", nui.ButtonOptions{Disabled: gesture == "disabled"}).
						OnClick(func() { sent = append(sent, value.Peek()) })
					ui.Box().Style(s.Height(500))
				}).Style(s.Width(260), s.Height(140))
			}, 340, 260)
			defer clean(t, tt)
			click(t, tt, "Message")
			tt.Compose("你好", 2)
			at := send.Bounds().Center()
			tt.FingerDown(at)
			if !input.Focused() || !input.Composing() {
				t.Fatal("touch down ended composition")
			}
			switch gesture {
			case "cancel":
				tt.Advance(200 * time.Millisecond)
				tt.FingerCancel()
			case "pan":
				tt.Advance(200 * time.Millisecond)
				at.Y -= 50
				tt.FingerMove(at)
				tt.FingerUp(at)
			default:
				tt.FingerUp(at)
			}
			switch gesture {
			case "tap in scroll area":
				if !slices.Equal(sent, []string{"你好"}) {
					t.Fatalf("sent %q", sent)
				}
			case "disabled":
				// An inert surface can still dismiss the keyboard on release.
				if send.Focused() || len(sent) != 0 {
					t.Fatal("disabled button took focus or sent a message")
				}
			default:
				if !input.Focused() || !input.Composing() || value.Peek() != "" || len(sent) != 0 {
					t.Fatalf("interrupted edit: focus=%t composing=%t value=%q sent=%q", input.Focused(), input.Composing(), value.Peek(), sent)
				}
			}
		})
	}
}

func TestInputCompositionTapStaysInItsWindow(t *testing.T) {
	makeWindow := func() (*ui.Tester, *ui.Signal[string]) {
		value := ui.NewSignal("")
		tt := tester(t, func() {
			th := nui.App(nui.DefaultApp())
			nui.Input(th, value, nui.InputOptions{Label: "Draft"})
			nui.Button(nui.Fixed(nui.Light()), "Send", nui.ButtonOptions{}).OnClick(func() {
				if value.Peek() != "中" {
					t.Error("the tap did not commit this window's edit before OnClick")
				}
			})
		}, 360, 180)
		click(t, tt, "Draft")
		tt.Compose("中", 1)
		return tt, value
	}
	a, first := makeWindow()
	defer clean(t, a)
	b, second := makeWindow()
	defer clean(t, b)
	for _, tt := range []*ui.Tester{a, b} {
		at := bounds(t, tt, "Send").Center()
		tt.FingerDown(at)
		tt.FingerUp(at)
		if first.Peek() != "中" || tt == a && second.Peek() != "" || tt == b && second.Peek() != "中" {
			t.Fatalf("window A=%q B=%q", first.Peek(), second.Peek())
		}
	}
}

func TestInputCompositionTapKeepsFocusAndCaret(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		t.Run(fmt.Sprintf("multiline=%t", multiline), func(t *testing.T) {
			value := ui.NewSignal("ab")
			var sent string
			var send ui.Element
			edits := 0
			tt := tester(t, func() {
				th := nui.App(nui.DefaultApp())
				opts := nui.InputOptions{Label: "Draft", MaxLength: 4, OnChange: func(string) { edits++ }}
				if multiline {
					nui.Textarea(th, value, nui.TextareaOptions{InputOptions: opts})
				} else {
					nui.Input(th, value, opts)
				}
				send = nui.Button(th, "Send", nui.ButtonOptions{}).KeepFocus().OnClick(func() { sent = value.Peek() })
			}, 360, 200)
			defer clean(t, tt)
			click(t, tt, "Draft")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Compose("😀X", 2)
			at := send.Bounds().Center()
			tt.FingerDown(at)
			tt.FingerUp(at)
			if sent != "a😀b" || value.Peek() != sent || edits != 1 || !tt.Focused("Draft") || send.FocusVisible() {
				t.Fatalf("sent=%q value=%q edits=%d focused=%t", sent, value.Peek(), edits, tt.Focused("Draft"))
			}
			checkTextSelection(t, tt, "Draft", 2, "")
			tt.Command("undo")
			if value.Peek() != "ab" || edits != 2 {
				t.Fatalf("undo: value=%q edits=%d", value.Peek(), edits)
			}
		})
	}
}

// docs/compatibility.md documents that cancelling a composition over selected
// text loses the selection, and that undo restores it. This fails once MyGo
// keeps the selection; update that section with it. (PinInput's case waits
// for PinInput.)
func TestUpstreamSelectedIMECancellationParity(t *testing.T) {
	for _, kind := range []string{"TextInputBase", "Input", "Textarea"} {
		t.Run(kind, func(t *testing.T) {
			value := ui.NewSignal("Draft")
			tt := tester(t, func() {
				th := nui.App(nui.DefaultApp())
				switch kind {
				case "TextInputBase":
					ui.TextInputBase(value).Label("Field")
				case "Input":
					nui.Input(th, value, nui.InputOptions{Label: "Field"})
				case "Textarea":
					nui.Textarea(th, value, nui.TextareaOptions{Label: "Field"})
				}
			}, 400, 200)
			click(t, tt, "Field")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Compose("lin", 3)
			tt.Compose("", 0)
			if value.Peek() != "" {
				t.Fatalf("cancelling a composition over a selection now leaves %q: the known issue is gone, update docs/compatibility.md", value.Peek())
			}
			tt.Command("undo")
			if value.Peek() != "Draft" {
				t.Fatalf("undo restored %q", value.Peek())
			}
			tt.Key(0, ui.KeyEnd)
			tt.Compose("lin", 3)
			if value.Peek() != "Draft" {
				t.Fatalf("composition committed early: %q", value.Peek())
			}
			tt.Compose("", 0)
			if value.Peek() != "Draft" {
				t.Fatalf("cancellation without a selection changed the value to %q", value.Peek())
			}
		})
	}
}

func TestTextareaUnboundedAndLoadingInputEditable(t *testing.T) {
	text := ui.NewSignal(strings.Repeat("line\n", 11) + "last")
	value := ui.NewSignal("")
	observed := ""
	maxRows := ui.NewSignal(0)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Width(320)).Children(func() {
			nui.Textarea(th, text, func() nui.TextareaOptions {
				return nui.TextareaOptions{Label: "Text", AutoResize: true, MaxRows: maxRows.Get()}
			})
			nui.Input(th, value, nui.InputOptions{Label: "Loading", Loading: true, OnChange: func(v string) { observed = v }})
		})
	}, 400, 600)
	full := bounds(t, tt, "Text").H
	maxRows.Set(8)
	tt.Frame()
	if full <= bounds(t, tt, "Text").H {
		t.Fatal("MaxRows 0 still capped the text area at eight lines")
	}
	click(t, tt, "Loading")
	tt.Type("a😀b")
	if value.Peek() != "a😀b" || observed != value.Peek() {
		t.Fatalf("a loading input must remain editable: %q / %q", value.Peek(), observed)
	}
	clean(t, tt)
}

func TestInputCompositionClipboardReadOnlyAndNotices(t *testing.T) {
	value := ui.NewSignal("")
	readOnly := ui.NewSignal(false)
	changes := 0
	tt := tester(t, func() {
		th := nui.Fixed(nui.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			nui.Input(th, value, func() nui.InputOptions {
				return nui.InputOptions{Label: "Name", ReadOnly: readOnly.Get(), Leading: lucide.Search(), Trailing: lucide.Check()}
			}).OnChange(func() { changes++ }).Style(s.Width(300))
		})
	}, 400, 150)
	click(t, tt, "Name")
	tt.Compose("ni", 2)
	if value.Peek() != "" {
		t.Fatalf("composition committed prematurely: %q", value.Peek())
	}
	tt.Type("你好")
	if value.Peek() != "你好" {
		t.Fatalf("composition commit: %q", value.Peek())
	}
	before := changes
	tt.Frame()
	tt.Frame()
	if changes != before {
		t.Fatal("OnChange repeated on a frame")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetClipboard("复制内容")
	tt.Command("paste")
	if value.Peek() != "复制内容" {
		t.Fatalf("paste: %q", value.Peek())
	}
	tt.Command("undo")
	if value.Peek() != "你好" {
		t.Fatalf("undo: %q", value.Peek())
	}
	readOnly.Set(true)
	tt.Frame()
	tt.Type("not allowed")
	tt.SetClipboard("paste")
	tt.Command("paste")
	if value.Peek() != "你好" {
		t.Fatalf("readonly changed: %q", value.Peek())
	}
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("readonly input left the input method active")
	}
	clean(t, tt)
}

// Fields keyed by their row keep their text and focus as the rows reorder,
// and come back with their model after hiding.
func TestKeyedEditorsSurviveReorderAndHide(t *testing.T) {
	type row struct {
		id    string
		value *ui.Signal[string]
	}
	a, b := row{"a", ui.NewSignal("A")}, row{"b", ui.NewSignal("B")}
	rows := ui.NewSignalFunc([]row{a, b}, slices.Equal)
	shown := ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.Fixed(nui.Light())
		ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
			ui.Show(shown.Get, func() {
				ui.For(rows.Get, func(r row) string { return r.id }, func(r row) {
					nui.Input(th, r.value, nui.InputOptions{Label: r.id}).Style(s.Width(250))
				})
			})
		})
	}, 400, 260)
	click(t, tt, "b")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Edited")
	rows.Set([]row{b, a})
	tt.Type(" again")
	if b.value.Peek() != "Edited again" || a.value.Peek() != "A" || !tt.Focused("b") {
		t.Fatalf("reordered values: a %q, b %q", a.value.Peek(), b.value.Peek())
	}
	shown.Set(false)
	tt.Frame()
	shown.Set(true)
	tt.Frame()
	click(t, tt, "a")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Restored")
	if a.value.Peek() != "Restored" {
		t.Fatal("the field that came back lost its model")
	}
	clean(t, tt)
}

func TestTextareaWrapGrowthAndBounds(t *testing.T) {
	value := ui.NewSignal("Short")
	readonly := ui.NewSignal(false)
	tt := tester(t, func() {
		theme := nui.App(nui.DefaultApp())
		ui.Column().Style(s.Padding(12)).Children(func() {
			nui.Textarea(theme, value, func() nui.TextareaOptions {
				return nui.TextareaOptions{Label: "Notes", ReadOnly: readonly.Get(), Rows: 2, MaxRows: 4, AutoResize: true}
			}).Style(s.Width(240))
		})
	}, 320, 220)
	short := bounds(t, tt, "Notes")
	click(t, tt, "Notes")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type(strings.Repeat("很长的中文说明与 English content。", 25))
	tall := bounds(t, tt, "Notes")
	if tall.H <= short.H || tall.H > 94 {
		t.Fatalf("autoresize bounds short=%v tall=%v", short, tall)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("末尾")
	if !strings.HasSuffix(value.Peek(), "末尾") {
		t.Fatal("capped editor lost input")
	}
	readonly.Set(true)
	tt.Frame()
	tt.Type("blocked")
	if strings.HasSuffix(value.Peek(), "blocked") {
		t.Fatal("readonly textarea mutated")
	}
	clean(t, tt)
}

// The loading icon takes its part's colour: the Leading slot's.
func TestInputLoaderColorAndDirection(t *testing.T) {
	for _, trailing := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("trailing=%t/rtl=%t", trailing, rtl), func(t *testing.T) {
				tt := tester(t, func() {
					th := nui.App(nui.AppConfig{Mode: nui.LightMode})
					slot := nui.Leading
					var avatar *nui.AvatarOptions
					if trailing {
						slot = nui.Trailing
						avatar = &nui.AvatarOptions{Text: "AL", Alt: "Input avatar"}
					}
					nui.Input(th, ui.NewSignal("Draft"), nui.InputOptions{Label: "Account", Avatar: avatar, Loading: true, LoadingTrailing: trailing, LoadingIcon: lucide.Square(), Slots: nui.Slots{slot: s.TextColor(magenta)}}).Style(s.Width(260))
				}, 320, 90, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				field, load := bounds(t, tt, "Account"), magentaBox(t, tt)
				mid := field.X + field.W/2
				if (load.X > mid) != (trailing != rtl) {
					t.Errorf("loader %v on wrong side of %v", load, field)
				}
				if trailing && (bounds(t, tt, "Input avatar").X > mid) != rtl {
					t.Error("avatar lost its leading position")
				}
				clean(t, tt)
			})
		}
	}
}

func TestInputNeutralRingAndNoneHighlight(t *testing.T) {
	for _, variant := range []nui.Variant{nui.Outline, nui.None} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			accent := s.RGB(126, 34, 206)
			highlight := variant == nui.None
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{Mode: nui.LightMode}).Derive(func(tk nui.Tokens) nui.Tokens {
					tk.InvertedBackground = accent
					return tk
				})
				ui.Column().Style(s.Padding(16)).Children(func() {
					nui.Input(th, ui.NewSignal("Text"), nui.InputOptions{Label: "Field", Color: nui.Neutral, Variant: variant, Highlight: highlight}).Style(s.Width(240))
				})
			}, 300, 90)
			if !highlight {
				click(t, tt, "Field")
				tt.Advance(200 * time.Millisecond) // the colour transition
			}
			r := bounds(t, tt, "Field")
			if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)); got != rgba(accent) {
				t.Fatalf("variant=%v highlight=%v border=%v, want %v", variant, highlight, got, rgba(accent))
			}
			clean(t, tt)
		})
	}
}

// The avatar takes the icon's size at each size, unless it has its own; a
// trailing loading icon leaves it and the focus; a leading icon moves the
// loading icon to the start, in the avatar's place.
func TestInputAvatarAndLoadingPriority(t *testing.T) {
	for i, size := range []nui.Size{nui.XS, nui.SM, nui.MD, nui.LG, nui.XL} {
		value := ui.NewSignal("Draft")
		av := ui.NewSignalFunc(nui.AvatarOptions{Alt: "Input avatar", Text: "AL"}, func(a, b nui.AvatarOptions) bool { return a.Size == b.Size })
		loading := ui.NewSignal(false)
		leading := ui.NewSignal[*ui.SVG](nil)
		tt := tester(t, func() {
			th := nui.App(nui.DefaultApp())
			nui.Input(th, value, func() nui.InputOptions {
				a := av.Get()
				return nui.InputOptions{Label: "Account", Size: size, Avatar: &a, Clearable: true, Trailing: lucide.Check(),
					Loading: loading.Get(), LoadingTrailing: true, Leading: leading.Get()}
			}).Style(s.Width(260))
		}, 320, 90, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		want := []float32{16, 16, 20, 20, 24}[i]
		if r := bounds(t, tt, "Input avatar"); r.W != want || r.H != want {
			t.Fatalf("size %d: avatar=%+v, want %g", size, r, want)
		}
		click(t, tt, "Account")
		tt.Key(ui.Ctrl, ui.KeyA)
		loading.Set(true)
		tt.Frame()
		if !tt.HasText("Input avatar") || !tt.Focused("Account") {
			t.Fatal("trailing loading removed the avatar or the focus")
		}
		leading.Set(lucide.Search())
		tt.Frame()
		if tt.HasText("Input avatar") {
			t.Fatal("an explicit leading icon did not move the loading icon to the start")
		}
		tt.Type("Edited while loading")
		if value.Peek() != "Edited while loading" {
			t.Fatal("loading changed editing or selection")
		}
		loading.Set(false)
		leading.Set(nil)
		av.Set(nui.AvatarOptions{Alt: "Input avatar", Text: "AL", Size: nui.XS})
		tt.Frame()
		if r := bounds(t, tt, "Input avatar"); r.W != 24 || r.H != 24 {
			t.Fatalf("the avatar's own size was overridden: %+v", r)
		}
		clean(t, tt)
	}
}

// A trailing loading icon takes the Trailing slot's colour and sits at the
// end, the avatar at the start, mirrored right to left.
// The app's writes reach the field silently and keep its focus; a disabled
// field's clear button does nothing, a read-only one shows none; a clear
// reports once and keeps the focus in the field.
func TestInputControlledUpdatesAndDisabledClear(t *testing.T) {
	value := ui.NewSignal("Original")
	changes, submits, clears := 0, 0, 0
	disabled, readonly := ui.NewSignal(false), ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		ui.Box().Disabled(disabled.Get).Children(func() {
			nui.Input(th, value, func() nui.InputOptions {
				return nui.InputOptions{Label: "Account", ReadOnly: readonly.Get(), Clearable: true, ClearLabel: "Clear account",
					OnChange: func(string) { changes++ }, OnSubmit: func(string) { submits++ }, OnClear: func() { clears++ }}
			}).Style(s.Width(260))
		})
	}, 320, 90)
	click(t, tt, "Account")
	value.Set("External")
	tt.Frame()
	if changes != 0 || submits != 0 || clears != 0 || !tt.Focused("Account") {
		t.Fatal("an update of the app's reported a change or lost the focus")
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "Clear account")
	if value.Peek() != "External" || changes != 0 || clears != 0 {
		t.Fatal("a disabled clear changed the value")
	}
	disabled.Set(false)
	readonly.Set(true)
	tt.Frame()
	if _, ok := tt.Find("Clear account"); ok {
		t.Fatal("a read-only input showed a clear button")
	}
	readonly.Set(false)
	tt.Frame()
	click(t, tt, "Clear account")
	if value.Peek() != "" || changes != 1 || clears != 1 || !tt.Focused("Account") {
		t.Fatalf("clear value=%q callbacks=%d/%d", value.Peek(), changes, clears)
	}
	tt.Type("Updated")
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "Updated" || changes != 2 || submits != 1 {
		t.Fatalf("input or submit value=%q callbacks=%d/%d", value.Peek(), changes, submits)
	}
	clean(t, tt)
}

// The clear button is no stop of Tab, as MyGo's SearchField's: Tab goes from
// the field to what follows it. Undo brings the cleared text back.
func TestInputClearIsNoTabStopAndUndoes(t *testing.T) {
	value := ui.NewSignal("Draft")
	tt := tester(t, func() {
		th := nui.Fixed(nui.Light())
		ui.Column().Children(func() {
			nui.Input(th, value, nui.InputOptions{Label: "Name", Clearable: true})
			nui.Button(th, "After", nui.ButtonOptions{})
		})
	}, 320, 120)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab stopped on the clear button")
	}
	if a, _ := tt.AccessNamed("Clear Name"); a.Role != ui.RoleButton || a.Focusable {
		t.Fatalf("the clear button is %+v", a)
	}
	click(t, tt, "Clear Name")
	tt.Command("undo")
	if value.Peek() != "Draft" || !tt.Focused("Name") {
		t.Fatalf("undo after the clear: %q", value.Peek())
	}
	clean(t, tt)
}

func TestTextareaScrollbarDragKeepsEditorFocus(t *testing.T) {
	text := strings.Repeat("First line\n", 8) + strings.Repeat("\n", 80) + "End"
	value := ui.NewSignal(text)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Input(th, ui.NewSignal(""), nui.InputOptions{Label: "Other"})
		nui.Textarea(th, value, nui.TextareaOptions{Label: "Notes", Rows: 6}).Style(s.Width(260))
	}, 340, 280)
	click(t, tt, "Other")
	r := bounds(t, tt, "Notes")
	inside := ui.Rect{X: r.X + 8, Y: r.Y + 10, W: r.W / 2, H: r.H - 20}
	textPixels := func() int {
		return countWhere(tt.Image(), inside, func(c color.RGBA) bool { return c.R < 128 })
	}
	before := textPixels()
	p := ui.Point{X: r.X + r.W - 5, Y: r.Y + 10}
	tt.MoveTo(p)
	tt.Press(p, 0)
	p.Y += r.H / 2
	p.X -= 30
	tt.MoveTo(p)
	tt.Release(p)
	if after := textPixels(); before == 0 || after != 0 || !tt.Focused("Other") || value.Peek() != text {
		t.Fatalf("scrollbar drag: text pixels %d -> %d, retained focus=%v", before, after, tt.Focused("Other"))
	}
	clean(t, tt)
}

func TestTextareaRowsAndControlledGrowth(t *testing.T) {
	for _, tc := range []struct {
		rows, maxRows int
		auto          bool
		want          float32
	}{{0, 0, false, 72}, {2, 8, false, 52}, {3, 1, true, 72}, {2, 4, true, 92}, {2, 0, true, 212}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			value := ui.NewSignal(strings.Repeat("Line\n", 9) + "Last")
			tt := tester(t, func() {
				nui.Textarea(nui.App(nui.DefaultApp()), value, nui.TextareaOptions{Label: "Notes", Rows: tc.rows, MaxRows: tc.maxRows, AutoResize: tc.auto}).Style(s.Width(240))
			}, 300, 320)
			if r := bounds(t, tt, "Notes"); r.H != tc.want {
				t.Fatalf("rows=%d max=%d auto=%v height=%g, want %g", tc.rows, tc.maxRows, tc.auto, r.H, tc.want)
			}
			value.Set("Short")
			tt.Frame()
			want := float32(max(tc.rows, 1)*20 + 12)
			if tc.rows <= 0 {
				want = 72
			}
			if r := bounds(t, tt, "Notes"); r.H != want {
				t.Fatalf("controlled shrinking height=%g, want %g", r.H, want)
			}
			clean(t, tt)
		})
	}
}

// A Textarea's parts sit at its first line; Enter breaks the line and
// Cmd+Enter (Ctrl+Enter) submits; a clear reports once; MaxLength rejects what
// does not fit, reporting nothing for an edit it rejects whole.
func TestTextareaSharedAccessoriesAndEditing(t *testing.T) {
	value := ui.NewSignal("Original\nNotes")
	changes, submits, clears := 0, 0, 0
	avatar, auto := ui.NewSignal(false), ui.NewSignal(false)
	tt := tester(t, func() {
		// Off keeps the loading icon still, for the comparison of frames.
		th := nui.App(nui.AppConfig{Mode: nui.LightMode, DisableAnimations: true})
		nui.Textarea(th, value, func() nui.TextareaOptions {
			var av *nui.AvatarOptions
			if avatar.Get() {
				av = &nui.AvatarOptions{Alt: "Notes avatar", Text: "AL"}
			}
			return nui.TextareaOptions{Label: "Notes", Avatar: av, Loading: true, LoadingTrailing: true, LoadingIcon: lucide.Square(),
				Clearable: true, ClearLabel: "Clear notes", MaxLength: 20, Slots: nui.Slots{nui.Trailing: s.TextColor(magenta)},
				OnChange: func(string) { changes++ }, OnSubmit: func(string) { submits++ }, OnClear: func() { clears++ }, Rows: 2, AutoResize: auto.Get(), MaxRows: 4}
		}).Style(s.Width(260))
	}, 320, 180)
	click(t, tt, "Notes")
	tt.Key(ui.Ctrl, ui.KeyA)
	avatar.Set(true)
	auto.Set(true)
	tt.Frame()
	if !tt.Focused("Notes") || !tt.HasText("Notes avatar") {
		t.Fatal("new parts or rows lost the focus")
	}
	av, field, load := bounds(t, tt, "Notes avatar"), bounds(t, tt, "Notes"), magentaBox(t, tt)
	if av.Y != field.Y+6 || load.Y < field.Y+6 || load.Y > field.Y+8 || av.W != 20 {
		t.Fatalf("the parts are not at the first line: avatar %+v loader %+v field %+v", av, load, field)
	}
	tt.Type("Replacement")
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	if value.Peek() != "Replacement\n\n" || changes != 3 || submits != 0 {
		t.Fatalf("editing value=%q changes=%d submits=%d", value.Peek(), changes, submits)
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if submits != 1 || value.Peek() != "Replacement\n\n" {
		t.Fatalf("Ctrl+Enter: submits=%d value=%q", submits, value.Peek())
	}
	click(t, tt, "Clear notes")
	if value.Peek() != "" || changes != 4 || clears != 1 || !tt.Focused("Notes") {
		t.Fatalf("the clear: value %q changes %d clears %d", value.Peek(), changes, clears)
	}
	tt.Type(strings.Repeat("界", 30))
	tt.Type("拒绝")
	if value.Peek() != strings.Repeat("界", 20) || changes != 5 {
		t.Fatalf("MaxLength: value %q changes %d", value.Peek(), changes)
	}
	clean(t, tt)
}

// The border fades to the accent as the field takes the focus, over
// Motion.Transition, also at Reduced; at Off it shows at once.
func TestInputBorderFadesOnFocus(t *testing.T) {
	for _, level := range []string{"full", "reduced", "off"} {
		t.Run(level, func(t *testing.T) {
			a := nui.DefaultApp()
			a.Mode, a.DisableAnimations = nui.LightMode, level == "off"
			tt := tester(t, func() {
				nui.Input(nui.App(a), ui.NewSignal(""), nui.InputOptions{Label: "Name"}).Style(s.Width(240))
			}, 400, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: level == "reduced"}})
			r := bounds(t, tt, "Name")
			p := ui.Point{X: r.X, Y: r.Y + r.H/2}
			idle, focused := rgba(nui.Light().BorderAccented), rgba(nui.Light().Primary)
			if got := pixel(tt, p); got != idle {
				t.Fatalf("idle border %v, want %v", got, idle)
			}
			tt.Key(0, ui.KeyTab)
			if level == "off" {
				if got := pixel(tt, p); got != focused {
					t.Fatalf("at Off the focused border did not show in the next frame: %v", got)
				}
				return
			}
			tt.Advance(75 * time.Millisecond)
			if mid := pixel(tt, p); !between(mid, nui.Light().BorderAccented, nui.Light().Primary) {
				t.Fatalf("at 75 ms the border was %v", mid)
			}
			tt.Advance(75 * time.Millisecond)
			if got := pixel(tt, p); got != focused {
				t.Fatalf("at 150 ms the border was %v, want %v", got, focused)
			}
		})
	}
}

// At Off a loading icon stands still and asks for no frames.
func TestSpinnerStillAtOff(t *testing.T) {
	a := nui.DefaultApp()
	a.DisableAnimations = true
	tt := tester(t, func() {
		nui.Input(nui.App(a), ui.NewSignal(""), nui.InputOptions{Label: "Search", Loading: true, LoadingIcon: lucide.Square(),
			Slots: nui.Slots{nui.Leading: s.TextColor(magenta)}})
	}, 300, 100)
	r := magentaBox(t, tt)
	before := slices.Clone(tt.Image().Pix)
	for range 8 { // 2 s
		tt.Advance(250 * time.Millisecond)
		if tt.FrameRequested() || !bytes.Equal(before, tt.Image().Pix) {
			t.Fatalf("a loading Input at Off moved or asked for a frame (%+v)", r)
		}
	}
	clean(t, tt)
}

func TestInputRebuildKeepsSelectionAndUndoHistory(t *testing.T) {
	for _, kind := range []string{"Input", "Textarea"} {
		t.Run(kind, func(t *testing.T) {
			value, key := ui.NewSignal("abc"), ui.NewSignal(0)
			changes := 0
			var editor ui.Element
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				ui.DynamicOn(key.Get, func(int) {
					opts := nui.InputOptions{Label: "Draft", OnChange: func(string) { changes++ }}
					if kind == "Input" {
						editor = nui.Input(th, value, opts).Element
					} else {
						editor = nui.Textarea(th, value, nui.TextareaOptions{InputOptions: opts}).Element
					}
				})
			}, 360, 180)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnd)
			tt.Type("d")
			tt.Key(ui.Shift, ui.KeyLeft)
			if made(tt, func() { key.Set(1) }) == 0 {
				t.Fatal("the editor did not rebuild")
			}
			tt.Frame()
			if !tt.Focused("Draft") || !editor.FocusVisible() {
				t.Fatal("the replacement editor lost keyboard focus or its ring")
			}
			checkTextSelection(t, tt, "Draft", 3, "d")
			if value.Peek() != "abcd" || changes != 1 {
				t.Fatalf("after rebuild: value=%q changes=%d", value.Peek(), changes)
			}
			tt.Command("undo")
			if value.Peek() != "abc" || changes != 2 {
				t.Fatalf("undo after rebuild: value=%q changes=%d", value.Peek(), changes)
			}
			clean(t, tt)
		})
	}
}

func TestLocaleSwitchPreservesInputFocusAndSelection(t *testing.T) {
	value := ui.NewSignal("中文 draft")
	changes := 0
	tt := tester(t, func() {
		th := nui.App(nui.DefaultApp())
		nui.Input(th, value, nui.InputOptions{Label: "Name", Clearable: true, OnChange: func(string) { changes++ }})
	}, 400, 120)
	click(t, tt, "Name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetLocale("zh-Hans")
	_, zh := tt.Find("清空Name")
	_, en := tt.Find("Clear Name")
	if !tt.Focused("Name") || !zh || en {
		t.Fatal("the input lost the focus or kept its English clear button")
	}
	checkTextSelection(t, tt, "Name", 0, "中文 draft")
	if value.Peek() != "中文 draft" || changes != 0 {
		t.Fatal("the language change modified the value or triggered a callback")
	}
	tt.SetLocale("en")
	click(t, tt, "Clear Name")
	if value.Peek() != "" || changes != 1 || !tt.Focused("Name") {
		t.Fatal("the clear button stopped working after changing languages")
	}
	clean(t, tt)
}

// Tab and a click focus a field alike, lighting its border and ring; a
// disabled field takes no focus, and one shown again takes it as before.
func TestTextFieldPointerAndKeyboardFocus(t *testing.T) {
	for _, kind := range []string{"input", "textarea"} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dark=%v", kind, dark), func(t *testing.T) {
				text := ui.NewSignal("")
				shown, disabled := ui.NewSignal(true), ui.NewSignal(false)
				tt := tester(t, func() {
					tk := nui.Light()
					if dark {
						tk = nui.Dark()
					}
					th := nui.Fixed(tk)
					ui.Column().Style(s.Padding(24), s.Gap(16)).Children(func() {
						nui.Button(th, "Before", nui.ButtonOptions{})
						ui.Show(shown.Get, func() {
							o := func() nui.InputOptions { return nui.InputOptions{Label: "Field", Disabled: disabled.Get()} }
							if kind == "input" {
								nui.Input(th, text, o)
							} else {
								nui.Textarea(th, text, func() nui.TextareaOptions { return nui.TextareaOptions{InputOptions: o()} })
							}
						})
						nui.Button(th, "After", nui.ButtonOptions{})
					})
				}, 420, 360)
				settle := func() { tt.Advance(200 * time.Millisecond) }
				idle := fieldPixels(t, tt, "Field")
				click(t, tt, "Before")
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Field") {
					t.Fatal("Tab did not focus the field")
				}
				settle()
				keyboard := fieldPixels(t, tt, "Field")
				if keyboard[0] == idle[0] || keyboard[1] == idle[1] {
					t.Fatalf("keyboard focus did not light the border and ring: idle=%v focused=%v", idle, keyboard)
				}
				click(t, tt, "After")
				click(t, tt, "Field")
				settle()
				if !tt.Focused("Field") || fieldPixels(t, tt, "Field") != keyboard {
					t.Fatalf("pointer focus should look as keyboard focus: pointer=%v keyboard=%v", fieldPixels(t, tt, "Field"), keyboard)
				}
				disabled.Set(true)
				tt.Frame()
				click(t, tt, "Field")
				if tt.Focused("Field") {
					t.Fatal("a disabled field kept the focus")
				}
				shown.Set(false)
				tt.Frame()
				shown.Set(true)
				disabled.Set(false)
				tt.Frame()
				click(t, tt, "Field")
				settle()
				if !tt.Focused("Field") || fieldPixels(t, tt, "Field") != keyboard {
					t.Fatal("a field shown again lost its focus look")
				}
				clean(t, tt)
			})
		}
	}
}

// A read-only input accepts focus and copying, keeps its error border and
// rejects edits. Every variant except None shows a focus ring.
func TestFieldFocusVariantsAndReadOnly(t *testing.T) {
	for _, variant := range []nui.Variant{nui.Outline, nui.Subtle, nui.Soft, nui.Ghost, nui.None} {
		for _, invalid := range []bool{false, true} {
			t.Run(fmt.Sprintf("variant=%d/invalid=%v", variant, invalid), func(t *testing.T) {
				value := ui.NewSignal("Draft")
				tt := tester(t, func() {
					th := nui.App(nui.DefaultApp())
					ui.Column().Style(s.Padding(24), s.Gap(16)).Children(func() {
						nui.Input(th, value, nui.InputOptions{Label: "Field", ReadOnly: true, Invalid: invalid, Variant: variant})
						nui.Button(th, "After", nui.ButtonOptions{})
					})
				}, 420, 240)
				idle := fieldPixels(t, tt, "Field")
				click(t, tt, "Field")
				tt.MoveTo(ui.Point{X: 410, Y: 230}) // The focus look holds without hover.
				if !tt.Focused("Field") {
					t.Fatal("a read-only field must take the focus")
				}
				tt.Advance(200 * time.Millisecond) // the colour transition
				focused := fieldPixels(t, tt, "Field")
				if invalid && focused[0] != idle[0] {
					t.Fatal("the focus replaced the error border")
				}
				if (focused[1] == idle[1]) != (variant == nui.None) {
					t.Fatalf("unexpected focus ring for variant %d: idle=%v focused=%v", variant, idle, focused)
				}
				tt.Key(ui.Ctrl, ui.KeyA)
				tt.Command("copy")
				if tt.Clipboard() != "Draft" {
					t.Fatal("a read-only field lost selection or copy")
				}
				tt.Type("blocked")
				tt.Key(0, ui.KeyBackspace)
				if value.Peek() != "Draft" {
					t.Fatal("editing a read-only field changed the value")
				}
				click(t, tt, "After")
				tt.Advance(200 * time.Millisecond)
				if fieldPixels(t, tt, "Field") != idle {
					t.Fatal("leaving the field did not bring back its idle border and ring")
				}
				clean(t, tt)
			})
		}
	}
}

// Input placeholders use Dimmed in both light and dark themes.
func TestTextInputPlaceholdersUseDimmed(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tk := nui.Light()
		mode := nui.LightMode
		if dark {
			tk, mode = nui.Dark(), nui.DarkMode
		}
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{Mode: mode})
			ui.Column().Style(s.Padding(16)).Children(func() {
				nui.Input(th, ui.NewSignal(""), nui.InputOptions{Label: "Plain", Placeholder: "Search everything"}).Style(s.Width(260))
			})
		}, 320, 100)
		r := bounds(t, tt, "Plain")
		if countWhere(tt.Image(), r, func(c color.RGBA) bool { return c == rgba(tk.Dimmed) }) == 0 ||
			countWhere(tt.Image(), r, func(c color.RGBA) bool { return c == rgba(tk.Muted) }) != 0 {
			t.Errorf("dark=%v: the placeholder is not drawn in Dimmed", dark)
		}
		clean(t, tt)
	}
}

// A field scrolled out of view by the user keeps the focus, and the scroll
// container stays where the user left it as the field's options, the theme
// and its value change.
func TestFocusedInputLeavesUserScrolling(t *testing.T) {
	value := ui.NewSignal("Draft")
	color := ui.NewSignal(nui.Primary)
	dark := ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(func() nui.AppConfig {
			a := nui.DefaultApp()
			if dark.Get() {
				a.Mode = nui.DarkMode
			}
			return a
		})
		nui.ScrollArea(th, nui.ScrollAreaOptions{}, func() {
			ui.Column().Children(func() {
				nui.Input(th, value, func() nui.InputOptions { return nui.InputOptions{Label: "Name", Color: color.Get()} })
				ui.Box().Style(s.Height(600))
			})
		}).Style(s.Height(120), s.Width(300))
	}, 320, 140)
	click(t, tt, "Name")
	r := bounds(t, tt, "Name")
	tt.Scroll(ui.Point{X: 150, Y: 60}, 0, 400)
	moved := bounds(t, tt, "Name")
	if moved.Y >= r.Y {
		t.Fatal("the scroll container did not scroll")
	}
	color.Set(nui.Error)
	dark.Set(true)
	value.Set("Changed")
	tt.Frame()
	if got := bounds(t, tt, "Name"); got.Y != moved.Y || !tt.Focused("Name") {
		t.Fatalf("the field moved to %+v from %+v, focused %v", got, moved, tt.Focused("Name"))
	}
	clean(t, tt)
}

func TestInputPanics(t *testing.T) {
	for name, fn := range map[string]func(th nui.Theme){
		"nil value":     func(th nui.Theme) { nui.Input(th, nil, nui.InputOptions{}) },
		"nil text area": func(th nui.Theme) { nui.Textarea(th, nil, nui.TextareaOptions{}) },
		"solid variant": func(th nui.Theme) { nui.Input(th, ui.NewSignal(""), nui.InputOptions{Variant: nui.Solid}) },
		// These fields cannot hide their text: failing beats showing it.
		"password text area": func(th nui.Theme) { nui.Textarea(th, ui.NewSignal(""), nui.TextareaOptions{Password: true}) },
		"password menu": func(th nui.Theme) {
			nui.InputMenu(th, ui.NewSignal(""), []nui.Option[string](nil), nui.InputMenuOptions{Password: true})
		},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("no panic")
				}
			}()
			tester(t, func() { fn(nui.Fixed(nui.Light())) }, 200, 80)
		})
	}
}

func TestUnsupportedPasswordAfterMount(t *testing.T) {
	for _, name := range []string{"Textarea", "InputMenu", "InputMenuMultiple"} {
		t.Run(name, func(t *testing.T) {
			password := ui.NewSignal(false)
			tt := tester(t, func() {
				th := nui.Fixed(nui.Light())
				opts := func() nui.InputMenuOptions { return nui.InputMenuOptions{Password: password.Get()} }
				items := []nui.Option[string]{}
				switch name {
				case "Textarea":
					nui.Textarea(th, ui.NewSignal("Draft"), func() nui.TextareaOptions {
						return nui.TextareaOptions{Password: password.Get()}
					})
				case "InputMenu":
					nui.InputMenu(th, ui.NewSignal(""), items, opts)
				case "InputMenuMultiple":
					nui.InputMenuMultiple(th, ui.NewSignalFunc([]string(nil), slices.Equal), items, opts)
				}
			}, 320, 160)
			clean(t, tt)
			defer func() {
				want := "nui: " + strings.TrimSuffix(name, "Multiple") + " does not support Password"
				if got := recover(); got != want {
					t.Fatalf("panic = %v, want %q", got, want)
				}
			}()
			password.Set(true)
			tt.Frame()
		})
	}
}

func TestReadOnlyControlsReportReadOnly(t *testing.T) {
	text := ui.NewSignal("Retained")
	number := ui.NewSignal(2.0)
	tags := ui.NewSignalFunc([]string{"Go"}, slices.Equal)
	rating := ui.NewSignal(3)
	readOnly := ui.NewSignal(true)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Children(func() {
			nui.Input(th, text, func() nui.InputOptions { return nui.InputOptions{Label: "Input", ReadOnly: readOnly.Get()} })
			nui.Textarea(th, text, func() nui.TextareaOptions { return nui.TextareaOptions{Label: "Textarea", ReadOnly: readOnly.Get()} })
			nui.InputNumber(th, number, func() nui.InputNumberOptions {
				return nui.InputNumberOptions{Label: "Number", ReadOnly: readOnly.Get()}
			})
			nui.InputTags(th, tags, func() nui.InputTagsOptions { return nui.InputTagsOptions{Label: "Tags", ReadOnly: readOnly.Get()} })
			nui.InputMenu(th, text, []nui.Option[string]{{Value: "Retained", Label: "Retained"}}, func() nui.InputMenuOptions { return nui.InputMenuOptions{Label: "Menu", ReadOnly: readOnly.Get()} })
			nui.InputRating(th, rating, func() nui.InputRatingOptions {
				return nui.InputRatingOptions{Label: "Rating", ReadOnly: readOnly.Get()}
			})
		})
	}, 500, 600)
	for _, locked := range []bool{true, false} {
		readOnly.Set(locked)
		tt.Frame()
		for _, name := range []string{"Input", "Textarea", "Number", "Tags", "Menu", "Rating"} {
			a, ok := tt.AccessNamed(name)
			if !ok || a.ReadOnly != locked || !a.Focusable || a.Disabled {
				t.Fatalf("%s read-only=%v: %+v", name, locked, a)
			}
		}
	}
	clean(t, tt)
}
