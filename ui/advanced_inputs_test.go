package nui_test

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestTagRemoveHover(t *testing.T) {
	for _, name := range []string{"InputTags", "InputMenuMultiple"} {
		t.Run(name, func(t *testing.T) {
			readOnly := ui.NewSignal(false)
			values := ui.NewSignalFunc([]string{"Go"}, slices.Equal)
			tt := tester(t, func() {
				th := nui.App(nui.AppConfig{DisableAnimations: true})
				if name == "InputTags" {
					nui.InputTags(th, values, func() nui.InputTagsOptions {
						return nui.InputTagsOptions{Label: name, ReadOnly: readOnly.Get()}
					})
				} else {
					nui.InputMenuMultiple(th, values, []nui.Option[string]{{Value: "Go", Label: "Go"}}, func() nui.InputMenuOptions {
						return nui.InputMenuOptions{Label: name, ReadOnly: readOnly.Get()}
					})
				}
			}, 320, 120)
			defer clean(t, tt)
			r := bounds(t, tt, "Remove Go")
			p := ui.Point{X: r.X + 1, Y: r.Center().Y}
			tk := nui.Light()
			tt.MoveTo(r.Center())
			if got, want := pixel(tt, p), over(tk.Accented.Alpha(.75), tk.Elevated); !near(got, rgba(want), 2) {
				t.Errorf("remove button hover %v, want %v", got, want)
			}
			tt.MoveTo(ui.Point{X: 300, Y: 100})
			if got := pixel(tt, p); !near(got, rgba(tk.Elevated), 2) {
				t.Errorf("tag after leave %v, want %v", got, tk.Elevated)
			}
			readOnly.Set(true)
			tt.Frame()
			idle := pixel(tt, p)
			tt.MoveTo(r.Center())
			if pixel(tt, p) != idle || !slices.Equal(values.Peek(), []string{"Go"}) {
				t.Fatal("hover changed a read-only tag")
			}
		})
	}
}

func TestTagsSignalCommitPoliciesAndIdentity(t *testing.T) {
	values := ui.NewSignalFunc([]string{"Go", "Rust"}, slices.Equal)
	paste, tab, blur, disabled, readOnly, upper := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	changes, added, removed, rejected, texts := 0, 0, 0, 0, 0
	var field *nui.InputTagsElement
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Style(s.Gap(12)).Children(func() {
			field = nui.InputTags(th, values, func() nui.InputTagsOptions {
				o := nui.InputTagsOptions{Label: "Tags", Disabled: disabled.Get(), ReadOnly: readOnly.Get(), OnChange: func(string) { texts++ }, MaxTags: 4, AddOnPaste: nui.Set(paste.Get()), AddOnTab: tab.Get(), AddOnBlur: blur.Get(), OnTagsChange: func(v []string) {
					changes++
					if len(v) > 0 {
						v[0] = "callback copy"
					}
				}, OnAddTag: func(string) { added++ }, OnRemoveTag: func(string) { removed++ }, OnInvalid: func(string) { rejected++ }}
				if upper.Get() {
					o.DisplayValue = strings.ToUpper
				}
				return o
			})
			field.Style(s.Width(340))
			nui.Button(th, "Leave", nui.ButtonOptions{})
		})
	}, 400, 200)
	click(t, tt, "Tags")
	tt.Type("draft")
	before := field
	upper.Set(true)
	tt.SetDark(true)
	tt.Frame()
	if field != before || !field.Input.Focused() || numberDraft(tt, "Tags") != "draft" {
		t.Fatal("tag presentation lost editor")
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"Go", "Rust", "draft"}) || changes != 1 || added != 1 {
		t.Fatal("tag submit or callback snapshot", values.Peek(), changes, added)
	}
	tt.Type("x,y")
	if changes != 2 || added != 2 || rejected != 1 || len(values.Peek()) != 4 {
		t.Fatal("separator batch/limit", values.Peek(), changes, added, rejected)
	}
	click(t, tt, "Remove RUST")
	if removed != 1 || changes != 3 || !field.Input.Focused() {
		t.Fatal("remove/focus")
	}
	paste.Set(true)
	tt.Frame()
	tt.SetClipboard("Go,new")
	tt.Command("paste")
	if changes != 4 || added != 3 || rejected != 2 || numberDraft(tt, "Tags") != "" {
		t.Fatal("paste duplicate/limit", values.Peek(), changes, added, rejected)
	}
	values.Set([]string{"Rust", "Go"})
	tt.Frame()
	if changes != 4 {
		t.Fatal("app assignment notified")
	}
	if err := tt.Focus("Remove GO"); err != nil {
		t.Fatal(err)
	}
	values.Set([]string{"Go", "Rust"})
	tt.Frame()
	if !tt.Focused("Remove GO") {
		t.Fatal("reorder lost stable tag focus")
	}
	values.Set([]string{"Rust"})
	tt.Frame()
	if !field.Input.Focused() {
		t.Fatal("removed focused tag did not restore editor")
	}
	tab.Set(true)
	tt.Frame()
	tt.Type("tab")
	tt.Key(0, ui.KeyTab)
	if !field.Input.Focused() || !slices.Equal(values.Peek(), []string{"Rust", "tab"}) {
		t.Fatal("Tab commit lost focus")
	}
	blur.Set(true)
	tt.Frame()
	tt.Type("blur")
	click(t, tt, "Leave")
	if !slices.Equal(values.Peek(), []string{"Rust", "tab", "blur"}) {
		t.Fatal("blur did not commit")
	}
	for _, flag := range []*ui.Signal[bool]{disabled, readOnly} {
		flag.Set(true)
		tt.Frame()
		count := changes
		click(t, tt, "Tags")
		tt.Type("blocked,")
		click(t, tt, "Remove RUST")
		if changes != count {
			t.Fatal("disabled/read-only tag changed")
		}
		flag.Set(false)
		tt.Frame()
	}
	if texts == 0 {
		t.Fatal("text changes not reported")
	}
	clean(t, tt)
}

func TestTagsPasteHistoryRestoresDraftWithoutAddingTags(t *testing.T) {
	for _, keyboard := range []bool{false, true} {
		t.Run(fmt.Sprintf("keyboard=%v", keyboard), func(t *testing.T) {
			values := ui.NewSignalFunc([]string{}, slices.Equal)
			var edits []string
			var typed string
			tt := tester(t, func() {
				field := nui.InputTags(nui.App(nui.DefaultApp()), values, nui.InputTagsOptions{
					Label: "Tags", OnChange: func(s string) { edits = append(edits, s) },
				})
				field.Input.ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputText {
						typed = ev.Text
					}
				})
			}, 400, 180)
			click(t, tt, "Tags")
			tt.SetClipboard("go,rust")
			tt.Command("paste")
			if keyboard {
				tt.Key(ui.Cmd, ui.KeyZ)
				tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			} else {
				tt.Command("undo")
				tt.Command("redo")
			}
			if !slices.Equal(edits, []string{"go,rust", "", "go,rust"}) || len(values.Peek()) != 0 || numberDraft(tt, "Tags") != "go,rust" {
				t.Fatalf("edits=%q tags=%q", edits, values.Peek())
			}
			tt.Type(",")
			if typed != "," || !slices.Equal(values.Peek(), []string{"go", "rust"}) {
				t.Fatalf("observed %q, tags after separator %q", typed, values.Peek())
			}
			clean(t, tt)
		})
	}
}

func TestTagsRejectedTabKeepsDraftAndLetsFocusLeave(t *testing.T) {
	for _, blur := range []bool{false, true} {
		values := ui.NewSignalFunc([]string{"Go"}, slices.Equal)
		rejected := 0
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{DisableAnimations: true})
			ui.Column().Children(func() {
				nui.InputTags(th, values, nui.InputTagsOptions{
					Label: "Tags", AddOnTab: true, AddOnBlur: blur,
					OnInvalid: func(string) { rejected++ },
				})
				nui.Button(th, "Leave", nui.ButtonOptions{})
			})
		}, 400, 180)
		click(t, tt, "Tags")
		tt.Type("Go")
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Leave") || numberDraft(tt, "Tags") != "Go" || rejected != 1 || len(values.Peek()) != 1 {
			t.Errorf("blur=%v: focus left=%v, draft=%q, rejected=%d, tags=%v", blur, tt.Focused("Leave"), numberDraft(tt, "Tags"), rejected, values.Peek())
		}
		clean(t, tt)
	}
}

func TestTagsCompositionLimitsAndUnmount(t *testing.T) {
	values := ui.NewSignalFunc([]string{"Kept"}, slices.Equal)
	mounted := ui.NewSignal(true)
	changes := 0
	var field *nui.InputTagsElement
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		ui.Show(mounted, func() {
			field = nui.InputTags(th, values, nui.InputTagsOptions{Label: "Tags", Clearable: true, ClearLabel: "Discard draft", MaxLength: 4, AddOnTab: true, AddOnBlur: true, OnTagsChange: func([]string) { changes++ }})
			field.Style(s.Width(300))
		})
	}, 360, 130)
	click(t, tt, "Tags")
	tt.Compose("lin", 3)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyBackspace)
	if changes != 0 || !slices.Equal(values.Peek(), []string{"Kept"}) {
		t.Fatal("composition keys edited tags")
	}
	tt.Type("林")
	tt.Key(0, ui.KeyEnter)
	if changes != 1 || len(values.Peek()) != 2 {
		t.Fatal("composition commit did not submit")
	}
	tt.Type("abcdef")
	if numberDraft(tt, "Tags") != "abcd" {
		t.Fatal("draft limit")
	}
	click(t, tt, "Discard draft")
	if numberDraft(tt, "Tags") != "" || !field.Input.Focused() {
		t.Fatal("clear lost focus or draft")
	}
	tt.Type("abcd")
	mounted.Set(false)
	tt.Frame()
	mounted.Set(true)
	tt.Frame()
	if changes != 1 || numberDraft(tt, "Tags") != "" {
		t.Fatal("unmount committed/retained draft", changes, values.Peek())
	}
	click(t, tt, "Tags")
	tt.Key(0, ui.KeyBackspace)
	if changes != 1 {
		t.Fatal("first Backspace must only select last tag")
	}
	tt.Key(0, ui.KeyBackspace)
	if changes != 2 || len(values.Peek()) != 1 {
		t.Fatal("second Backspace did not remove")
	}
	clean(t, tt)
}

func TestAddTagsPreservesOrderAndExistingDuplicates(t *testing.T) {
	before := []string{"a", "a", "b"}
	next := nui.AddTags(before, "b,c,d,c", ",", 5)
	if !slices.Equal(next, []string{"a", "a", "b", "c", "d"}) || !slices.Equal(before, []string{"a", "a", "b"}) {
		t.Fatal("tag admission/order/copy")
	}
}

func TestPinInputAutofillIndependentOfMask(t *testing.T) {
	for _, tc := range []struct {
		name string
		want ui.AutofillKind
	}{
		{"verification code", ui.AutofillOneTimeCode},
		{"personal PIN", ui.AutofillNone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, mask := ui.NewSignal(""), ui.NewSignal(false)
			completed := 0
			tt := tester(t, func() {
				code := nui.PinInput(nui.App(nui.AppConfig{}), value, func() nui.PinInputOptions {
					return nui.PinInputOptions{Label: "Code", Numeric: true, Length: 4, Mask: mask.Get(), OnComplete: func(string) { completed++ }}
				})
				if tc.want == ui.AutofillNone {
					code.Autofill(ui.AutofillNone)
				}
			}, 300, 120)
			defer clean(t, tt)
			click(t, tt, "Code")
			for _, masked := range []bool{false, true} {
				mask.Set(masked)
				tt.Frame()
				traits := tt.TextInputState().Traits
				if traits.Autofill != tc.want || traits.Secure != masked {
					t.Fatalf("masked=%t: autofill=%v secure=%t", masked, traits.Autofill, traits.Secure)
				}
			}
			tt.Type("１２３４")
			if value.Peek() != "1234" || completed != 1 {
				t.Fatalf("code=%q completions=%d", value.Peek(), completed)
			}
		})
	}
}

func TestPinInputNativeEditingAndReactiveOptions(t *testing.T) {
	value := ui.NewSignal("")
	large, mask, numeric, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	groups := ui.NewSignal(0)
	changes, complete := 0, 0
	var field *ui.OneTimeCodeElement
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		field = nui.PinInput(th, value, func() nui.PinInputOptions {
			size := nui.MD
			if large.Get() {
				size = nui.XL
			}
			return nui.PinInputOptions{Label: "Code", Length: 5, Size: size, Mask: mask.Get(), Numeric: numeric.Get(), Disabled: disabled.Get(), SeparatorEvery: groups.Get(), OnChange: func(string) { changes++ }, OnComplete: func(string) { complete++ }}
		})
	}, 430, 130)
	click(t, tt, "Code")
	tt.Type("12")
	before := field
	large.Set(true)
	groups.Set(2)
	tt.SetDark(true)
	tt.Frame()
	if got := field.Bounds(); got.W != 252 || got.H != 40 {
		t.Errorf("five XL cells with two separators: %+v", got)
	}
	if field != before || !field.Focused() || value.Peek() != "12" {
		t.Fatal("native code remounted")
	}
	tt.Type("345")
	if value.Peek() != "12345" || changes != 2 || complete != 1 {
		t.Fatal("completion count", value.Peek(), changes, complete)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetClipboard("ABCDE")
	tt.Command("paste")
	if value.Peek() != "ABCDE" || changes != 3 || complete != 2 {
		t.Fatal("native whole-code paste")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value.Peek() != "12345" || changes != 4 || complete != 2 {
		t.Fatal("PIN undo", value.Peek(), changes, complete)
	}
	tt.Command("redo")
	if value.Peek() != "ABCDE" || changes != 5 || complete != 2 {
		t.Fatal("PIN redo", value.Peek(), changes, complete)
	}
	numeric.Set(true)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Ａ１２３４５")
	if value.Peek() != "12345" {
		t.Fatal("native full-width normalization")
	}
	mask.Set(true)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetClipboard("sentinel")
	tt.Command("copy")
	if tt.Clipboard() != "sentinel" {
		t.Fatal("masked code copied")
	}
	disabled.Set(true)
	tt.Frame()
	count := changes
	value.Set("54321")
	tt.Frame()
	click(t, tt, "Code")
	tt.Type("0")
	if value.Peek() != "54321" || changes != count {
		t.Fatal("disabled editing or app-write silence")
	}
	clean(t, tt)
}

// Native Element.ReadOnly is accessibility metadata on OneTimeCodeInput, not an
// editing lock. Update compatibility, forms-data and migration docs when native
// code inputs gain a genuine read-only API; do not re-add an ineffective option.
func TestPinNativeReadOnlyMetadataDoesNotBlockEdits(t *testing.T) {
	value := ui.NewSignal("12345")
	tt := tester(t, func() { ui.OneTimeCodeInput(value).Length(5).ReadOnly(true).Label("Native code") }, 360, 100)
	click(t, tt, "Native code")
	tt.Type("9")
	if value.Peek() == "12345" {
		t.Fatal("native read-only behavior changed; revisit docs/compatibility.md, docs/forms-data.md, docs/migration.md")
	}
	clean(t, tt)
}

func TestPinInputCompositionAndFieldError(t *testing.T) {
	value := ui.NewSignal("ab")
	invalid := ui.NewSignal(false)
	changes := 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.FormField(th, func() nui.FormFieldOptions {
			err := ""
			if invalid.Get() {
				err = "Bad code"
			}
			return nui.FormFieldOptions{Label: "Verification", Error: err}
		}, func(th nui.Theme) {
			nui.PinInput(th, value, nui.PinInputOptions{Length: 5, OnChange: func(string) { changes++ }})
		})
	}, 400, 160)
	click(t, tt, "Verification")
	tt.Key(0, ui.KeyEnd)
	tt.Compose("lin", 3)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyBackspace)
	if value.Peek() != "ab" || changes != 0 {
		t.Fatal("composition changed code prematurely")
	}
	tt.Type("林")
	if value.Peek() != "ab林" || changes != 1 {
		t.Fatal("text code failed Unicode composition", value.Peek(), changes)
	}
	invalid.Set(true)
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleTextField, "Verification")
	if !ok || !a.Invalid || !a.Focused || !tt.HasText("Bad code") {
		t.Fatal("field error/name/focus", a)
	}
	clean(t, tt)
}

func TestPinCompleteUsesNativeWholeCodeBoundary(t *testing.T) {
	value := ui.NewSignal("")
	completed := 0
	tt := tester(t, func() {
		nui.PinInput(nui.App(nui.AppConfig{}), value, nui.PinInputOptions{Label: "Code", Length: 4, Numeric: true, OnComplete: func(string) { completed++ }})
	}, 320, 100)
	click(t, tt, "Code")
	if got := tt.TextInputState().Traits.Keyboard; got != ui.KeyboardNumber {
		t.Fatalf("numeric PIN keyboard: %v", got)
	}
	tt.Type("1234")
	tt.Key(0, ui.KeyHome)
	tt.Type("9")
	if value.Peek() != "9234" || completed != 1 {
		t.Fatalf("single-cell replacement reported completion: %q, %d", value.Peek(), completed)
	}
	tt.SetClipboard("5678")
	tt.Command("paste")
	if value.Peek() != "5678" || completed != 2 {
		t.Fatal("whole-code paste did not report completion once")
	}
	value.Set("1111")
	tt.Frame()
	if completed != 2 {
		t.Fatal("application value reported completion")
	}
	clean(t, tt)
}

func TestRatingSignalsKeyboardAndDisabling(t *testing.T) {
	value := ui.NewSignal(2)
	vert, readOnly, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	maximum := ui.NewSignal(5)
	changes := 0
	var field ui.Element
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		field = nui.InputRating(th, value, func() nui.InputRatingOptions {
			orientation := nui.Horizontal
			if vert.Get() {
				orientation = nui.Vertical
			}
			return nui.InputRatingOptions{Label: "Rating", Max: maximum.Get(), Orientation: orientation, Clearable: true, Hoverable: nui.Set(true), ReadOnly: readOnly.Get(), Disabled: disabled.Get(), OnChange: func(int) { changes++ }}
		})
	}, 300, 220)
	field.Focus()
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if value.Peek() != 3 || changes != 1 {
		t.Fatal("horizontal key")
	}
	vert.Set(true)
	tt.SetDark(true)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if value.Peek() != 4 || changes != 2 || !field.Focused() {
		t.Fatal("vertical change lost focus/key")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyUp)
	if value.Peek() != 1 || changes != 3 {
		t.Fatal("lower keyboard limit")
	}
	tt.Key(0, ui.KeySpace)
	if value.Peek() != 0 || changes != 4 {
		t.Fatal("clear key")
	}
	value.Set(10)
	maximum.Set(3)
	tt.Frame()
	a, _ := tt.AccessByRole(ui.RoleSlider, "Rating")
	if value.Peek() != 10 || changes != 4 || a.Value != "3" {
		t.Fatal("app value normalized/notified", value.Peek(), changes, a.Value)
	}
	readOnly.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	click(t, tt, "Rating 1")
	if value.Peek() != 10 || changes != 4 {
		t.Fatal("read-only changed rating")
	}
	readOnly.Set(false)
	vert.Set(false)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	field.Focus()
	tt.Key(0, ui.KeyRight)
	if value.Peek() != 2 || changes != 5 {
		t.Fatal("RTL decrement")
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "Rating 1")
	tt.Key(0, ui.KeyEnd)
	if value.Peek() != 2 || changes != 5 {
		t.Fatal("disabled rating changed")
	}
	disabled.Set(false)
	tt.Frame()
	field.Focus()
	for _, tc := range []struct {
		key  ui.Key
		want int
	}{{ui.KeyPageUp, 3}, {ui.KeyPageDown, 1}} {
		tt.Key(0, tc.key)
		if value.Peek() != tc.want {
			t.Errorf("rating page key %v: got %d, want %d", tc.key, value.Peek(), tc.want)
		}
	}
	clean(t, tt)
}

func TestCheckboxTriNativeStateAndCallbacks(t *testing.T) {
	value := ui.NewSignal(nui.Indeterminate)
	disabled := ui.NewSignal(false)
	var changes []bool
	var states []nui.CheckState
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{})
		nui.FormField(th, nui.FormFieldOptions{Label: "All items"}, func(th nui.Theme) {
			nui.CheckboxTri(th, value, func() nui.CheckboxTriOptions {
				return nui.CheckboxTriOptions{CheckboxOptions: nui.CheckboxOptions{
					Disabled: disabled.Get(), Variant: nui.ChoiceCard,
					OnChange: func(on bool) {
						changes = append(changes, on)
						states = append(states, value.Peek())
					},
				}}
			})
		})
	}, 360, 140)
	click(t, tt, "All items")
	if value.Peek() != nui.Checked || !slices.Equal(changes, []bool{true}) {
		t.Fatal("mixed activation")
	}
	tt.Key(0, ui.KeySpace)
	if value.Peek() != nui.Unchecked || !slices.Equal(changes, []bool{true, false}) || !slices.Equal(states, []nui.CheckState{nui.Checked, nui.Unchecked}) {
		t.Fatalf("toggle callbacks saw %v and %v", changes, states)
	}
	value.Set(nui.Indeterminate)
	tt.Frame()
	a, _ := tt.AccessByRole(ui.RoleCheckBox, "All items")
	if !a.Mixed || len(changes) != 2 {
		t.Fatal("app mixed state or silent write", a)
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "All items")
	if value.Peek() != nui.Indeterminate || len(changes) != 2 {
		t.Fatal("disabled mixed state changed")
	}
	clean(t, tt)
}

// MaxLength is InputOptions' own, so it also limits the draft given there.
func TestTagsDraftLimitFromInputOptions(t *testing.T) {
	values := ui.NewSignalFunc([]string(nil), slices.Equal)
	tt := tester(t, func() {
		nui.InputTags(nui.App(nui.AppConfig{}), values, nui.InputTagsOptions{InputOptions: nui.InputOptions{Label: "Tags", MaxLength: 2}})
	}, 380, 120)
	click(t, tt, "Tags")
	tt.Type("abcd")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"ab"}) {
		t.Fatalf("the draft ignored MaxLength: %v", values.Peek())
	}
	clean(t, tt)
}

func TestTagsReadOnlySelectionAndRejectedPaste(t *testing.T) {
	values := ui.NewSignalFunc([]string{"Keep"}, slices.Equal)
	readOnly := ui.NewSignal(false)
	changes := 0
	tt := tester(t, func() {
		nui.InputTags(nui.App(nui.AppConfig{}), values, func() nui.InputTagsOptions {
			return nui.InputTagsOptions{Label: "Tags", ReadOnly: readOnly.Get(), MaxLength: 3, OnTagsChange: func([]string) { changes++ }}
		}).Style(s.Width(320))
	}, 380, 120)
	click(t, tt, "Tags")
	tt.Type("abc")
	tt.SetClipboard(",")
	tt.Command("paste")
	tt.Key(0, ui.KeyBackspace)
	tt.Type(",")
	if !slices.Equal(values.Peek(), []string{"Keep", "ab"}) || changes != 1 {
		t.Fatal("rejected plain paste suppressed the next separator")
	}
	tt.Type("abc")
	readOnly.Set(true)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Command("copy")
	if tt.Clipboard() != "abc" {
		t.Fatal("read-only tag draft cannot be copied")
	}
	tt.Type("z")
	tt.Key(0, ui.KeyBackspace)
	if numberDraft(tt, "Tags") != "abc" || changes != 1 {
		t.Fatal("read-only draft edited")
	}
	clean(t, tt)
}

func TestPinInputNativeSelectedCompositionCancellation(t *testing.T) {
	for _, numeric := range []bool{false, true} {
		value := ui.NewSignal("12345")
		changes := 0
		tt := tester(t, func() {
			nui.PinInput(nui.App(nui.AppConfig{}), value, nui.PinInputOptions{Label: "Code", Numeric: numeric, OnChange: func(string) { changes++ }})
		}, 360, 100)
		click(t, tt, "Code")
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Compose("１２", 2)
		tt.Key(0, ui.KeyEscape)
		if value.Peek() != "" {
			t.Fatal("native selected-composition cancellation changed; revisit docs/compatibility.md and docs/forms-data.md")
		}
		beforeUndo := changes
		tt.Key(ui.Ctrl, ui.KeyZ)
		if value.Peek() != "12345" || changes != beforeUndo+1 {
			t.Fatal("undo should restore and report the selected code once", value.Peek(), changes)
		}
		clean(t, tt)
	}
}

func TestPinInputHighlightAndScopedTheme(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tk := nui.Light()
		if dark {
			tk = nui.Dark()
		}
		color := ui.NewSignal(nui.Warning)
		override := ui.NewSignal(false)
		var field *ui.OneTimeCodeElement
		var native *ui.Context
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{DisableAnimations: true})
			ui.Column().Style(s.Padding(24)).Children(func() {
				field = nui.PinInput(th, ui.NewSignal(""), func() nui.PinInputOptions {
					o := nui.PinInputOptions{Label: "Code", Color: color.Get(), Highlight: true}
					if override.Get() {
						o.Slots = nui.Slots{nui.Root: s.BorderColor(s.RGB(255, 0, 255))}
					}
					return o
				})
				native = ui.Current()
				ui.Button("Sibling")
			})
		}, 400, 180, ui.TesterOptions{Dark: dark})
		if ui.Untrack(native.Theme).Accent != tk.Primary {
			t.Fatal("PIN changed sibling native theme")
		}
		r := field.Bounds()
		p := ui.Point{X: r.X + r.W/2, Y: r.Y + .5}
		if !shows(pixel(tt, p), tk.Warning) {
			t.Fatal("PIN highlight missing", pixel(tt, p), tk.Warning)
		}
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if !shows(pixel(tt, p), tk.Warning) {
			t.Fatal("native hover replaced PIN highlight", pixel(tt, p), tk.Warning)
		}
		color.Set(nui.Error)
		tt.Frame()
		if !shows(pixel(tt, p), tk.Error) {
			t.Fatal("PIN color getter did not update")
		}
		override.Set(true)
		tt.Frame()
		if !shows(pixel(tt, p), s.RGB(255, 0, 255)) {
			t.Fatal("constant Root border override lost on native hover")
		}
		clean(t, tt)
	}
}

func TestRatingNativeHoverAndMotionSettlement(t *testing.T) {
	for _, off := range []bool{false, true} {
		value := ui.NewSignal(1)
		disableMotion := ui.NewSignal(off)
		hoverable := ui.NewSignal(true)
		changes := 0
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{}).Derive(func(tk nui.Tokens) nui.Tokens { tk.Motion.Disabled = disableMotion.Get(); return tk })
			ui.Column().Style(s.Padding(24)).Children(func() {
				nui.InputRating(th, value, func() nui.InputRatingOptions {
					return nui.InputRatingOptions{Label: "Rating", Hoverable: nui.Set(hoverable.Get()), Clearable: true, OnChange: func(int) { changes++ }}
				})
			})
		}, 350, 160)
		r := bounds(t, tt, "Rating 4")
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Advance(time.Second)
		if value.Peek() != 1 || changes != 0 {
			t.Fatal("hover changed rating")
		}
		disableMotion.Set(true)
		tt.Frame()
		click(t, tt, "Rating 4")
		if value.Peek() != 4 || changes != 1 {
			t.Fatal("turning Off lost activation")
		}
		click(t, tt, "Rating 4")
		if value.Peek() != 0 || changes != 2 {
			t.Fatal("clearable hover action")
		}
		tt.MoveTo(ui.Point{X: 330, Y: 150})
		tt.Advance(time.Second)
		clean(t, tt)
	}
}

func TestRatingConstantItemSlotWinsHoverScale(t *testing.T) {
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Column().Style(s.Padding(24)).Children(func() {
			nui.InputRating(th, ui.NewSignal(2), nui.InputRatingOptions{Label: "Rating", Slots: nui.Slots{nui.Item: s.Scale(.6)}})
		})
	}, 300, 120)
	before := slices.Clone(tt.Image().Pix)
	r := bounds(t, tt, "Rating 4")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("constant Item slot lost to native hover scale")
	}
	clean(t, tt)
}

func TestPinLocaleNamePreservesSelection(t *testing.T) {
	for _, numeric := range []bool{false, true} {
		initial, english, chinese := "中A", "5 characters", "5 个字符"
		if numeric {
			initial, english, chinese = "12", "5 digits", "5 位数字"
		}
		value := ui.NewSignal(initial)
		changes := 0
		tt := tester(t, func() {
			nui.PinInput(nui.App(nui.AppConfig{}), value, nui.PinInputOptions{Numeric: numeric, OnChange: func(string) { changes++ }})
		}, 400, 130)
		click(t, tt, english)
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		checkTextSelection(t, tt, chinese, 0, initial)
		if !tt.Focused(chinese) || value.Peek() != initial || changes != 0 {
			t.Fatal("PIN locale changed focus, value or callbacks")
		}
		tt.Type("3")
		if value.Peek() != "3" || changes != 1 {
			t.Fatal("PIN locale lost selected text")
		}
		clean(t, tt)
	}
}
