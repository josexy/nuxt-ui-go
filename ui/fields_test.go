package nui_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestFormFieldWithoutHeadingHasNoGap(t *testing.T) {
	for _, required := range []bool{false, true} {
		t.Run(fmt.Sprint(required), func(t *testing.T) {
			value := ui.NewSignal("Value")
			var editor ui.Element
			tt := tester(t, func() {
				nui.FormField(nui.App(nui.AppConfig{}), nui.FormFieldOptions{Required: required}, func(th nui.Theme) {
					editor = nui.Input(th, value, nui.InputOptions{Label: "Editor"}).Style(s.Width(200))
				}).Label("Field root")
			}, 300, 100)
			root, field := bounds(t, tt, "Field root"), editor.Bounds()
			if root.Y != field.Y || root.H != field.H || tt.HasText("*") {
				t.Fatalf("empty heading left a gap: root=%v editor=%v", root, field)
			}
			if a, ok := tt.AccessByRole(ui.RoleTextField, "Editor"); !ok || a.Invalid {
				t.Fatal("a required marker removed the control's name or added validation")
			}
			clean(t, tt)
		})
	}
}

func TestNativeThemeWrappersKeepParentBackground(t *testing.T) {
	for _, kind := range []string{"pin", "calendar", "range-calendar", "time", "scroll", "color"} {
		t.Run(kind, func(t *testing.T) {
			point := ui.Point{X: 410, Y: 2}
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				ui.Column().Style(s.Background(magenta), s.Width(420), s.Height(620)).Children(func() {
					switch kind {
					case "pin":
						nui.PinInput(th, ui.NewSignal(""), nui.PinInputOptions{})
					case "calendar":
						nui.Calendar(th, ui.NewSignal(civil(15)), nui.CalendarOptions{})
					case "range-calendar":
						nui.RangeCalendar(th, ui.NewSignal(ui.DateRange{}), nui.RangeCalendarOptions{Months: 1})
					case "time":
						nui.InputTime(th, ui.NewSignal(civil(15)), nui.InputTimeOptions{Variant: nui.None})
					case "scroll":
						point.X = 2
						nui.ScrollArea(th, nui.ScrollAreaOptions{}, func() { ui.Text("Content") }).Style(s.Width(260), s.Height(60), s.Padding(4))
					case "color":
						point.X = 2
						nui.ColorPicker(th, ui.NewSignal(s.RGB(10, 20, 30)), nui.ColorPickerOptions{}).Style(s.Padding(4))
					}
				})
			}, 440, 650)
			for _, dark := range []bool{false, true} {
				tt.SetDark(dark)
				tt.Frame()
				if got := pixel(tt, point); got != rgba(magenta) {
					t.Fatalf("dark=%v theme wrapper painted over parent: %v", dark, got)
				}
			}
			clean(t, tt)
		})
	}
}

func TestFormFieldChangesPreserveEditingAndFirstControl(t *testing.T) {
	first, second := ui.NewSignal("Original first"), ui.NewSignal("Original second")
	showLabel, horizontal, hideFirst, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	errorText := ui.NewSignal("")
	var firstEditor, secondEditor ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.FormField(th, func() nui.FormFieldOptions {
			o := nui.FormFieldOptions{Help: "Supporting help", Error: errorText.Get(), Disabled: disabled.Get()}
			if showLabel.Get() {
				o.Label, o.Description, o.Required = "Field name", "Field description", true
			}
			if horizontal.Get() {
				o.Orientation = nui.Set(nui.Horizontal)
			}
			return o
		}, func(inner nui.Theme) {
			ui.Show(func() bool { return !hideFirst.Get() }, func() {
				firstEditor = nui.Input(inner, first, nui.InputOptions{Label: "First editor"}).Style(s.Width(180))
			})
			secondEditor = nui.Input(inner, second, nui.InputOptions{Label: "Second editor"}).Style(s.Width(180))
		}).Style(s.Width(380))
	}, 420, 260)
	click(t, tt, "First editor")
	tt.Key(ui.Ctrl, ui.KeyA)
	showLabel.Set(true)
	horizontal.Set(true)
	errorText.Set("Field error")
	tt.SetDark(true)
	tt.Frame()
	if !firstEditor.Focused() || tt.HasText("Supporting help") || !tt.HasText("Field error") {
		t.Fatal("field options reset the editor or broke error precedence")
	}
	checkTextSelection(t, tt, "First editor", 0, "Original first")
	tt.Type("Replacement")
	if first.Peek() != "Replacement" {
		t.Fatal("field options discarded the selected text")
	}
	secondEditor.Focus()
	tt.Frame()
	click(t, tt, "Field name")
	if !firstEditor.Focused() {
		t.Fatal("the field label did not focus its first mounted control")
	}
	hideFirst.Set(true)
	errorText.Set("")
	tt.Frame()
	click(t, tt, "Field name")
	if !secondEditor.Focused() || !tt.HasText("Supporting help") || tt.HasText("Field error") {
		t.Fatal("unmount did not retarget the label or restore help")
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "Field name")
	tt.Type("Blocked")
	if second.Peek() != "Original second" {
		t.Fatal("a disabled field allowed label activation/editing")
	}
	clean(t, tt)
}

func TestFormFieldRequiredMarkAndSpacing(t *testing.T) {
	value := ui.NewSignal("")
	var editor ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{Mode: nui.LightMode})
		ui.Column().Style(s.Padding(20)).Children(func() {
			nui.FormField(th, nui.FormFieldOptions{Label: "Name", Required: true, Description: "Shown to others", Error: "Too short"}, func(inner nui.Theme) {
				editor = nui.Input(inner, value, nui.InputOptions{}).Style(s.Width(240))
			})
		})
	}, 400, 260)
	label, star := bounds(t, tt, "Name"), bounds(t, tt, "*")
	if gap := star.X - (label.X + label.W); gap != 2 {
		t.Fatalf("required mark gap=%v", gap)
	}
	if a, ok := tt.AccessByRole(ui.RoleTextField, "Name *"); !ok || !a.Invalid || !strings.Contains(a.Description, "Required") {
		t.Fatalf("required/error semantics missing: %+v", a)
	}
	description, field, errorText := bounds(t, tt, "Shown to others"), editor.Bounds(), bounds(t, tt, "Too short")
	if description.Y != label.Y+label.H || field.Y-description.Y-description.H != 4 || errorText.Y-field.Y-field.H != 8 {
		t.Fatalf("copy placement: label=%v description=%v field=%v error=%v", label, description, field, errorText)
	}
	clean(t, tt)
}

func TestFormFieldHeaderAndBodyStyles(t *testing.T) {
	var editor ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.FormField(th, nui.FormFieldOptions{Label: "Name", Slots: nui.Slots{
			nui.Header: s.Padding(0, 12), nui.Body: s.Padding(0, 16),
		}}, func(inner nui.Theme) {
			editor = nui.Input(inner, ui.NewSignal("Value"), nui.InputOptions{Label: "Editor"}).Style(s.Width(200))
		}).Style(s.Width(300)).Label("Field root")
	}, 360, 140)
	root, label := bounds(t, tt, "Field root"), bounds(t, tt, "Name")
	if label.X-root.X != 12 || editor.Bounds().X-root.X != 16 {
		t.Fatal("Header and Body slot padding did not apply independently")
	}
	clean(t, tt)
}

func TestParityFormFieldHorizontalCopyPlacement(t *testing.T) {
	var editor ui.Element
	tt := tester(t, func() {
		nui.FormField(nui.App(nui.AppConfig{}), nui.FormFieldOptions{Label: "Workspace", Description: "Description", Help: "Help", Hint: "Hint", Orientation: nui.Set(nui.Horizontal)}, func(th nui.Theme) {
			editor = nui.Input(th, ui.NewSignal("abc"), nui.InputOptions{Label: "Editor"}).Style(s.Width(250))
		}).Style(s.Width(450))
	}, 600, 200)
	desc, field, help := bounds(t, tt, "Description"), editor.Bounds(), bounds(t, tt, "Help")
	if desc.X >= field.X || help.Y <= field.Y || help.X != field.X {
		t.Fatal("description belongs under the label and help under the editor")
	}
	clean(t, tt)
}

func TestFieldGroupReorderOrientationAndDisabledPreserveDraft(t *testing.T) {
	value, disabled, vertical := ui.NewSignal("Original"), ui.NewSignal(false), ui.NewSignal(false)
	builds, clicks := 0, 0
	var editor ui.Element
	items := ui.NewSignalFunc([]nui.FieldGroupItem{
		{ID: "input", Build: func(th nui.Theme) ui.Element {
			builds++
			editor = nui.Input(th, value, nui.InputOptions{Label: "Draft"}).Style(s.Grow(1))
			return editor
		}},
		{ID: "button", Build: func(th nui.Theme) ui.Element {
			builds++
			return nui.Button(th, "Search", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { clicks++ })
		}},
	}, nil)
	tt := tester(t, func() {
		nui.FieldGroup(nui.App(nui.AppConfig{}), func() nui.FieldGroupOptions {
			return nui.FieldGroupOptions{Disabled: disabled.Get(), Vertical: vertical.Get()}
		}, items).Style(s.Width(320))
	}, 400, 200)
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	next := slices.Clone(items.Peek())
	slices.Reverse(next)
	items.Set(next)
	vertical.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if !editor.Focused() || builds != 2 {
		t.Fatal("group presentation/reorder remounted the controls")
	}
	checkTextSelection(t, tt, "Draft", 0, "Original")
	tt.Type("Replacement")
	if value.Peek() != "Replacement" {
		t.Fatal("group reorder lost the selected text")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Type("blocked")
	click(t, tt, "Search")
	if value.Peek() != "Replacement" || clicks != 0 {
		t.Fatal("a disabled group accepted editing or activation")
	}
	disabled.Set(false)
	tt.Frame()
	click(t, tt, "Search")
	if clicks != 1 || builds != 2 {
		t.Fatal("enabling the group did not preserve its controls")
	}
	clean(t, tt)
}

func TestFieldGroupKeepsFormFieldSize(t *testing.T) {
	var inherited, explicit ui.Element
	groupSize := ui.NewSignal(nui.SizeDefault)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.FormField(th, nui.FormFieldOptions{Size: nui.XL}, func(inner nui.Theme) {
			nui.FieldGroup(inner, func() nui.FieldGroupOptions { return nui.FieldGroupOptions{Vertical: true, Size: groupSize.Get()} }, []nui.FieldGroupItem{
				{ID: "inherited", Build: func(t nui.Theme) ui.Element {
					inherited = nui.Input(t, ui.NewSignal(""), nui.InputOptions{Label: "Large"}).Style(s.Width(120))
					return inherited
				}},
				{ID: "explicit", Build: func(t nui.Theme) ui.Element {
					explicit = nui.Input(t, ui.NewSignal(""), nui.InputOptions{Label: "Small", Size: nui.XS}).Style(s.Width(120))
					return explicit
				}},
			})
		})
	}, 350, 120)
	if inherited.Bounds().H <= explicit.Bounds().H {
		t.Fatal("a group discarded the field size or overrode the child's explicit size")
	}
	large, small := inherited.Bounds().H, explicit.Bounds().H
	groupSize.Set(nui.SM)
	tt.Frame()
	if inherited.Bounds().H >= large || explicit.Bounds().H != small {
		t.Fatal("a group size override failed or replaced the explicit child size")
	}
	groupSize.Set(nui.SizeDefault)
	tt.Frame()
	if inherited.Bounds().H != large {
		t.Fatal("an unset group size did not restore field inheritance")
	}
	clean(t, tt)
}

func TestFieldGroupCornersFollowDirection(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var th nui.Theme
		tt := tester(t, func() {
			th = nui.App(nui.AppConfig{DisableAnimations: true})
			ui.Column().Style(s.Padding(20)).Children(func() {
				nui.Button(th, "Plain", nui.ButtonOptions{Size: nui.LG})
				nui.FieldGroup(th, nui.FieldGroupOptions{Size: nui.LG}, []nui.FieldGroupItem{
					{ID: "own", Build: func(inner nui.Theme) ui.Element { return nui.Button(inner, "Own", nui.ButtonOptions{Size: nui.XS}) }},
				})
				nui.FieldGroup(th, nui.FieldGroupOptions{Size: nui.LG}, []nui.FieldGroupItem{
					{ID: "a", Build: func(inner nui.Theme) ui.Element {
						return nui.Button(inner, "First", nui.ButtonOptions{}).Style(s.Width(80))
					}},
					{ID: "b", Build: func(inner nui.Theme) ui.Element {
						return nui.Button(inner, "Second", nui.ButtonOptions{}).Style(s.Width(80))
					}},
				})
			})
		}, 300, 200, ui.TesterOptions{Dark: dark})
		want := bounds(t, tt, "Plain").H
		if bounds(t, tt, "First").H != want || bounds(t, tt, "Own").H >= want {
			t.Fatal("button lost inherited or explicit size")
		}
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			tt.SetDirection(dir)
			tt.Frame()
			rounded := func(name string) (bool, bool) {
				r := bounds(t, tt, name)
				fill := th.Peek().Primary
				return !shows(pixel(tt, ui.Point{X: r.X + 1, Y: r.Y + 1}), fill), !shows(pixel(tt, ui.Point{X: r.X + r.W - 2, Y: r.Y + 1}), fill)
			}
			fl, fr := rounded("First")
			ll, lr := rounded("Second")
			ltr := dir == ui.LeftToRight
			if fl != ltr || fr == ltr || ll == ltr || lr != ltr {
				t.Fatalf("dark=%v dir=%v: wrong group corners %v/%v %v/%v", dark, dir, fl, fr, ll, lr)
			}
		}
		clean(t, tt)
	}
}

func TestFormFieldHorizontalBaseline(t *testing.T) {
	var editor ui.Element
	tt := tester(t, func() {
		nui.FormField(nui.App(nui.AppConfig{}), nui.FormFieldOptions{Label: "Name", Orientation: nui.Set(nui.Horizontal)}, func(th nui.Theme) {
			editor = nui.Input(th, ui.NewSignal("Same baseline"), nui.InputOptions{Label: "Editor"}).Style(s.Width(200))
		}).Style(s.Width(340))
	}, 400, 100)
	label, field := bounds(t, tt, "Name"), editor.Bounds()
	if math.Abs(float64(label.Y-(field.Y+(field.H-label.H)/2))) > 1 {
		t.Fatalf("label and editor line do not align: %v %v", label, field)
	}
	clean(t, tt)
}

func TestScrollAreaThumbColorWidthAndZeroFallback(t *testing.T) {
	width := ui.NewSignal(float32(14))
	state := ui.NewScrollState()
	marker := s.RGB(255, 0, 255)
	tt := tester(t, func() {
		nui.ScrollArea(nui.App(nui.AppConfig{Mode: nui.LightMode}), func() nui.ScrollAreaOptions {
			return nui.ScrollAreaOptions{State: state, ScrollbarColor: nui.Set(marker), ScrollbarWidth: nui.Set(width.Get())}
		}, func() { ui.Box().Style(s.Height(600)) }).Style(s.Width(240), s.Height(160))
	}, 300, 220)
	tt.MoveTo(ui.Point{X: 220, Y: 20})
	strip := ui.Rect{X: 210, Y: 20, W: 30, H: 1}
	if got := countWhere(tt.Image(), strip, func(c color.RGBA) bool { return c == rgba(marker) }); got != 14 {
		t.Fatalf("custom thumb width/color=%d", got)
	}
	width.Set(0)
	tt.Frame()
	if got := countWhere(tt.Image(), strip, func(c color.RGBA) bool { return c == rgba(marker) }); got != 6 {
		t.Fatalf("zero thumb width=%d, want native 6", got)
	}
	tt.Press(ui.Point{X: 234, Y: 20}, 0)
	tt.MoveTo(ui.Point{X: 234, Y: 120})
	tt.Release(ui.Point{X: 234, Y: 120})
	if ui.Untrack(state.Y) <= 0 {
		t.Fatal("dragging the thumb did not scroll")
	}
	clean(t, tt)
}

func TestScrollAreaRoundRootClipsContent(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{})
			ui.Column().Style(s.Padding(20)).Children(func() {
				nui.ScrollArea(th, nui.ScrollAreaOptions{Slots: nui.Slots{nui.Root: s.Radius(24)}}, func() {
					ui.Box().Style(s.Width(300), s.Height(400), s.Background(s.RGB(255, 0, 0)))
				}).Style(s.Width(200), s.Height(120)).Label("Area")
			})
		}, 260, 180, ui.TesterOptions{Dark: dark})
		r := bounds(t, tt, "Area")
		red := rgba(s.RGB(255, 0, 0))
		if pixel(tt, ui.Point{X: r.X + 1, Y: r.Y + 1}) == red || pixel(tt, ui.Point{X: r.X + r.W/2, Y: r.Y + 6}) != red {
			t.Fatalf("dark=%v: rounded scroll clipping is wrong", dark)
		}
		clean(t, tt)
	}
}

func TestScrollAreaRevealsNewKeyboardFocus(t *testing.T) {
	state := ui.NewScrollState()
	var last ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.ScrollArea(th, nui.ScrollAreaOptions{State: state}, func() {
			nui.Input(th, ui.NewSignal(""), nui.InputOptions{Label: "First"})
			ui.Box().Style(s.Height(400))
			last = nui.Input(th, ui.NewSignal(""), nui.InputOptions{Label: "Last"}).Element
		}).Style(s.Width(260), s.Height(120))
	}, 300, 160)
	lastField := accessByRole(t, tt, ui.RoleTextField, "Last")
	if !lastField.Offscreen || !lastField.Bounds.Empty() || lastField.UnclippedBounds.Empty() {
		t.Fatalf("last field should start below the viewport: %+v", lastField)
	}
	click(t, tt, "First")
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	// The caret must be visible even if the viewport clips the field's padding.
	lastField = accessByRole(t, tt, ui.RoleTextField, "Last")
	visible := lastField.Bounds
	caret, active := tt.TextCaret()
	if !last.Focused() || !active || ui.Untrack(state.Y) <= 0 || lastField.Offscreen || visible.Empty() ||
		caret.Y < visible.Y || caret.Y+caret.H > visible.Y+visible.H || visible.Y+visible.H > 120 {
		t.Fatalf("keyboard focus was not revealed: focused=%v y=%v caret=%v visible=%v", last.Focused(), ui.Untrack(state.Y), caret, visible)
	}
	clean(t, tt)
}

func TestScrollAreaTargetUntilSettled(t *testing.T) {
	state, shown := ui.NewScrollState(), ui.NewSignal(false)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Show(shown, func() {
			nui.ScrollArea(th, nui.ScrollAreaOptions{State: state}, func() {
				ui.Box().Style(s.Height(800))
			}).Style(s.Width(240), s.Height(160))
		})
	}, 320, 240)
	defer clean(t, tt)
	state.ScrollTo(0, 240)
	tt.Frame()
	if x, y, ok := state.Target(); !ok || x != 0 || y != 240 || state.Y() != 0 {
		t.Fatalf("pending scroll before mount: target=%v/%v ok=%t", x, y, ok)
	}
	shown.Set(true)
	tt.Frame()
	if _, _, ok := state.Target(); ok || state.Y() != 240 {
		t.Fatal("mount did not consume the pending scroll")
	}
	state.ScrollTo(0, 400, ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.Linear})
	tt.Frame()
	tt.Advance(48 * time.Millisecond)
	if _, y, ok := state.Target(); !ok || y != 400 || state.Y() <= 240 || state.Y() >= y {
		t.Fatalf("scroll in progress: position=%v target=%v ok=%t", state.Y(), y, ok)
	}
	tt.Advance(time.Second)
	if _, _, ok := state.Target(); ok || state.Y() != 400 {
		t.Fatal("settled scroll retained a pending target")
	}
}

func TestScrollAreaKeyboardDismissOnPan(t *testing.T) {
	for _, dismiss := range []bool{false, true} {
		t.Run(fmt.Sprintf("dismiss=%t", dismiss), func(t *testing.T) {
			draft := ui.NewSignal("draft")
			state := ui.NewScrollState()
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				ui.Column().Children(func() {
					area := nui.ScrollArea(th, nui.ScrollAreaOptions{State: state}, func() {
						ui.Box().Style(s.Height(800))
					}).Style(s.Width(260), s.Height(160))
					if dismiss {
						area.KeyboardDismiss()
					}
					nui.Input(th, draft, nui.InputOptions{Label: "Draft"})
				})
			}, 320, 260)
			defer clean(t, tt)
			click(t, tt, "Draft")
			at := ui.Point{X: 80, Y: 120}
			tt.FingerDown(at)
			if !tt.Focused("Draft") {
				t.Fatal("finger down dismissed the editor before a pan")
			}
			at.Y -= 60
			tt.FingerMove(at)
			tt.FingerUp(at)
			if state.Y() <= 0 || tt.Focused("Draft") == dismiss || draft.Peek() != "draft" {
				t.Fatalf("after pan: y=%g focus=%t draft=%q", state.Y(), tt.Focused("Draft"), draft.Peek())
			}
		})
	}
}

func TestScrollAreaAxesAndStableState(t *testing.T) {
	state := ui.NewScrollState()
	direction, width := ui.NewSignal(nui.ScrollBoth), ui.NewSignal(float32(6))
	tt := tester(t, func() {
		nui.ScrollArea(nui.App(nui.AppConfig{}), func() nui.ScrollAreaOptions {
			return nui.ScrollAreaOptions{Direction: direction.Get(), State: state, ScrollbarWidth: nui.Set(width.Get())}
		}, func() { ui.Box().Style(s.Width(800), s.Height(800)) }).Style(s.Width(240), s.Height(160)).Label("Area")
	}, 320, 240)
	tt.Scroll(ui.Point{X: 80, Y: 80}, 100, 120)
	tt.Advance(time.Second)
	x, y := ui.Untrack(state.X), ui.Untrack(state.Y)
	if x <= 0 || y <= 0 {
		t.Fatalf("both axes did not scroll: %v/%v", x, y)
	}
	width.Set(14)
	tt.SetDark(true)
	tt.Frame()
	if ui.Untrack(state.X) != x || ui.Untrack(state.Y) != y {
		t.Fatal("scroll styling/theme reset the position")
	}
	direction.Set(nui.ScrollHorizontal)
	tt.Frame()
	if ui.Untrack(state.X) != x || ui.Untrack(state.Y) != 0 {
		t.Fatal("horizontal scrolling retained a vertical offset or reset X")
	}
	direction.Set(nui.ScrollBoth)
	state.ScrollTo(math.MaxFloat32, math.MaxFloat32)
	tt.Frame()
	if ui.Untrack(state.X) != ui.Untrack(state.MaxX) || ui.Untrack(state.Y) != ui.Untrack(state.MaxY) {
		t.Fatal("programmatic scroll was not clamped to the end")
	}
	state.ScrollTo(0, 0)
	tt.Frame()
	if ui.Untrack(state.X) != 0 || ui.Untrack(state.Y) != 0 {
		t.Fatal("programmatic scrolling to the start failed")
	}
	clean(t, tt)
}

func TestScrollAreaNestedBoundaryPassesWheel(t *testing.T) {
	outer, inner := ui.NewScrollState(), ui.NewScrollState()
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.ScrollArea(th, nui.ScrollAreaOptions{State: outer}, func() {
			nui.ScrollArea(th, nui.ScrollAreaOptions{State: inner}, func() { ui.Box().Style(s.Height(500)) }).Style(s.Height(100)).Label("Inner")
			ui.Box().Style(s.Height(800))
		}).Style(s.Width(240), s.Height(220))
	}, 300, 280)
	tt.Scroll(ui.Point{X: 70, Y: 50}, 0, 60)
	tt.Advance(time.Second)
	if ui.Untrack(inner.Y) <= 0 || ui.Untrack(outer.Y) != 0 {
		t.Fatal("the inner wheel leaked before its boundary")
	}
	inner.ScrollTo(0, math.MaxFloat32)
	tt.Frame()
	tt.Scroll(ui.Point{X: 70, Y: 50}, 0, 60)
	tt.Advance(time.Second)
	if ui.Untrack(outer.Y) <= 0 {
		t.Fatal("the inner boundary swallowed the wheel")
	}
	clean(t, tt)
}

func TestScrollAreaDirectionKeepsEditorIdentity(t *testing.T) {
	value, direction := ui.NewSignal("Original"), ui.NewSignal(nui.ScrollBoth)
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.ScrollArea(th, func() nui.ScrollAreaOptions { return nui.ScrollAreaOptions{Direction: direction.Get()} }, func() {
			nui.Input(th, value, nui.InputOptions{Label: "Draft"}).Style(s.Width(200))
			ui.Box().Style(s.Width(800), s.Height(600))
		}).Style(s.Width(260), s.Height(180))
	}, 340, 240)
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	direction.Set(nui.ScrollHorizontal)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if !tt.Focused("Draft") {
		t.Fatal("scroll direction change lost focus")
	}
	checkTextSelection(t, tt, "Draft", 0, "Original")
	tt.Type("Replaced")
	if value.Peek() != "Replaced" {
		t.Fatal("scroll direction change lost the selection")
	}
	clean(t, tt)
}

// This is the mounted-element example in docs/inputs.md. Keep its focus
// behavior and docs/compatibility.md aligned if the native contract changes.
func TestElementFocusPreventScrollAndOrdinaryReveal(t *testing.T) {
	for _, options := range []ui.FocusOptions{{}, {PreventScroll: true}, {FocusVisible: true}, {FocusVisible: true, PreventScroll: true}} {
		t.Run(fmt.Sprintf("prevent=%v/visible=%v", options.PreventScroll, options.FocusVisible), func(t *testing.T) {
			var target ui.Element
			scroll := ui.NewScrollState()
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{})
				nui.ScrollArea(th, nui.ScrollAreaOptions{State: scroll}, func() {
					ui.Box().Style(s.Height(40)).Focusable().Label("Cell").Ref(&target)
					ui.Box().Style(s.Height(900))
				}).Style(s.Height(200), s.Width(300))
			}, 400, 300)
			scroll.ScrollTo(0, 300)
			tt.Frame()
			target.Focus(options)
			tt.Frame()
			want := float32(0)
			if options.PreventScroll {
				want = 300
			}
			if !tt.Focused("Cell") || ui.Untrack(target.FocusVisible) != options.FocusVisible || ui.Untrack(scroll.Y) != want {
				t.Fatalf("focus=%v visible=%v offset=%v want %v; update docs/inputs.md and docs/compatibility.md", tt.Focused("Cell"), ui.Untrack(target.FocusVisible), ui.Untrack(scroll.Y), want)
			}
			target.Focus(ui.FocusOptions{FocusVisible: true})
			tt.Frame()
			if !ui.Untrack(target.FocusVisible) || ui.Untrack(scroll.Y) != want {
				t.Fatal("requesting the indicator on the focused cell moved the viewport or left focus invisible")
			}
			clean(t, tt)
		})
	}
}

func TestDisabledFieldClosesDetachedPopups(t *testing.T) {
	for _, kind := range []string{"SelectMenu", "DropdownMenu", "ContextMenu", "Popover"} {
		t.Run(kind, func(t *testing.T) {
			disabled, open, value := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("")
			events := 0
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				nui.FormField(th, func() nui.FormFieldOptions {
					return nui.FormFieldOptions{Disabled: disabled.Get()}
				}, func(inner nui.Theme) {
					notify := func(bool) { events++ }
					if kind == "SelectMenu" {
						nui.SelectMenu(inner, value, []nui.ListboxItem{{ID: "a", Label: "Alpha"}}, nui.SelectMenuOptions{
							Label: "Choice", Open: open, OnOpenChange: notify,
						})
						return
					}
					anchor := nui.Button(inner, "Choice", nui.ButtonOptions{})
					choose := func() { value.Set("a") }
					items := []nui.MenuItem{{ID: "a", Label: "Alpha", OnSelect: choose}}
					opts := nui.MenuOptions{OnOpenChange: notify}
					switch kind {
					case "DropdownMenu":
						nui.DropdownMenu(inner, anchor, open, items, opts)
					case "ContextMenu":
						nui.ContextMenu(inner, anchor, open, items, opts)
					case "Popover":
						nui.Popover(inner, anchor, open, nui.PopoverOptions{Dismissible: nui.Set(false)}, func() {
							nui.Button(inner, "Alpha", nui.ButtonOptions{}).OnClick(choose)
						})
					}
				})
			}, 420, 340)
			open.Set(true)
			tt.Frame()
			if !tt.HasText("Alpha") || kind == "SelectMenu" && !tt.Focused("Search Choice") {
				t.Fatal("popup did not open", tt.Texts())
			}
			disabled.Set(true)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			open.Set(true)
			tt.Frame()
			if open.Peek() || tt.HasText("Alpha") || events != 0 || value.Peek() != "" {
				t.Fatalf("disabled field: open=%v events=%d value=%q texts=%v", open.Peek(), events, value.Peek(), tt.Texts())
			}
			clean(t, tt)
		})
	}
}
