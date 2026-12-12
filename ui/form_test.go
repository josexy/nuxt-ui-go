package nui_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestFormReactiveValidationSubmissionAndReset(t *testing.T) {
	form := nui.NewFormState()
	name, email := ui.NewSignal(""), ui.NewSignal("")
	hide, disabled, async, global := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	submits, errors := 0, 0
	var ticket nui.FormTicket
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Form(th, form, func() nui.FormOptions {
			return nui.FormOptions{Disabled: disabled.Get(), Validate: func(values nui.FormValues) nui.FormErrors {
				out := nui.FormErrors{}
				if global.Peek() {
					out[""] = "Unavailable"
				}
				if values["name"] == "" {
					out["name"] = "Required"
				}
				if email, ok := values["email"]; ok && email == values["name"] {
					out["email"] = "Must differ"
				}
				return out
			}, OnError: func(nui.FormErrors) { errors++ }, OnSubmit: func(nui.FormValues) {
				submits++
				form.Submit()
				if async.Peek() {
					ticket = form.BeginAsync()
				}
			}}
		}, func(inner nui.Theme) {
			nui.FormField(inner, func() nui.FormFieldOptions {
				return nui.FormFieldOptions{Name: "name", Value: name.Get(), Label: "Name"}
			}, func(inner nui.Theme) { nui.Input(inner, name, nui.InputOptions{Label: "Name input"}) })
			ui.Show(func() bool { return !hide.Get() }, func() {
				nui.FormField(inner, func() nui.FormFieldOptions {
					return nui.FormFieldOptions{Name: "email", Value: email.Get(), Label: "Email"}
				}, func(inner nui.Theme) { nui.Input(inner, email, nui.InputOptions{}) })
			})
			nui.Button(inner, "Submit", nui.ButtonOptions{}).OnClick(form.Submit)
		})
	}, 500, 400)
	click(t, tt, "Submit")
	tt.Frame()
	if submits != 0 || errors != 1 || !tt.Focused("Name input") || !tt.HasText("Required") {
		t.Fatal("invalid submit/focus", submits, errors, tt.AccessAll())
	}
	tt.Type("Alice")
	if !form.Field("name").Peek().Dirty {
		t.Fatal("dirty did not follow text")
	}
	click(t, tt, "Submit")
	if submits != 1 || form.Field("name").Peek().Dirty {
		t.Fatal("successful synchronous submission not clean", submits)
	}
	old := form.BeginAsync()
	name.Set("Bob")
	tt.Frame()
	if form.CompleteAsync(old, nui.FormErrors{"name": "Old result"}) {
		t.Fatal("stale field value accepted")
	}
	hide.Set(true)
	tt.Frame()
	if _, ok := ui.Untrack(form.Values)["email"]; ok {
		t.Fatal("hidden field submitted")
	}
	hide.Set(false)
	tt.Frame()
	if !form.Field("email").Peek().Visible {
		t.Fatal("field did not reappear")
	}
	async.Set(true)
	form.Submit()
	tt.Frame()
	form.Submit()
	tt.Frame()
	if submits != 2 || !form.Submitting.Peek() || ui.Untrack(form.Values)["name"] != "Bob" {
		t.Fatal("pending request repeated or excluded values", submits, form.Submitting.Peek(), ui.Untrack(form.Values))
	}
	click(t, tt, "Name input")
	tt.Type("blocked")
	if name.Peek() != "Bob" || !form.CompleteAsync(ticket, nil) {
		t.Fatal("loading changed values or invalidated ticket")
	}
	tt.Frame()
	disabled.Set(true)
	form.Submit()
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	if submits != 2 {
		t.Fatal("disabled request replayed")
	}
	global.Set(true)
	form.Submit()
	tt.Frame()
	if errors != 2 || ui.Untrack(form.Errors)[""] != "Unavailable" {
		t.Fatal("global validation", errors, ui.Untrack(form.Errors))
	}
	copy := ui.Untrack(form.Errors)
	copy[""] = "Mutated"
	if ui.Untrack(form.Errors)[""] != "Unavailable" {
		t.Fatal("errors were borrowed")
	}
	form.SetErrors(nui.FormErrors{"name": "Server error", "": "Form error"})
	form.ClearErrors("name")
	tt.Frame()
	if ui.Untrack(form.Errors)["name"] != "" || ui.Untrack(form.Errors)[""] != "Form error" {
		t.Fatal("selective error clearing")
	}
	name.Set("Restored")
	form.Reset()
	tt.Frame()
	if v := form.Field("name").Peek(); v.Initial != "Restored" || v.Dirty || v.Touched {
		t.Fatal("reset baseline", v)
	}
	clean(t, tt)
}

func TestFormMembershipDraftsAndUnmountRejectTickets(t *testing.T) {
	form := nui.NewFormState()
	shown, fieldDisabled, invalid := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	id, text := ui.NewSignal("one"), ui.NewSignal("2")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		ui.Show(shown.Get, func() {
			nui.Form(th, form, nui.FormOptions{LoadingAuto: nui.Set(false)}, func(inner nui.Theme) {
				nui.FormField(inner, func() nui.FormFieldOptions {
					return nui.FormFieldOptions{Name: id.Get(), Value: "2", Label: "Number", Disabled: fieldDisabled.Get()}
				}, func(inner nui.Theme) {
					nui.Input(inner, text, func() nui.InputOptions { return nui.InputOptions{Label: "Draft", Invalid: invalid.Get()} })
				})
			})
		})
	}, 500, 250)
	ticket := form.BeginAsync()
	tt.Frame()
	if !form.CompleteAsync(ticket, nil) {
		t.Fatal("unchanged form rejected ticket")
	}
	ticket = form.BeginAsync()
	id.Set("two")
	tt.Frame()
	if form.CompleteAsync(ticket, nil) || len(ui.Untrack(form.Values)) != 1 || ui.Untrack(form.Values)["two"] != "2" {
		t.Fatal("equal-count membership change accepted stale result", ui.Untrack(form.Values))
	}
	ticket = form.BeginAsync()
	fieldDisabled.Set(true)
	tt.Frame()
	if form.CompleteAsync(ticket, nil) || len(ui.Untrack(form.Values)) != 0 {
		t.Fatal("disabled membership ignored")
	}
	fieldDisabled.Set(false)
	tt.Frame()
	ticket = form.BeginAsync()
	click(t, tt, "Draft")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("-")
	invalid.Set(true)
	tt.Frame()
	if form.CompleteAsync(ticket, nil) || form.Validate(nil) {
		t.Fatal("invalid editor draft accepted a stale serialized value")
	}
	tt.Frame()
	form.ClearErrors()
	tt.Frame()
	if form.Validate(nil) {
		t.Fatal("ClearErrors erased an invalid draft")
	}
	invalid.Set(false)
	text.Set("3")
	tt.Frame()
	if !form.Field("two").Peek().Dirty {
		t.Fatal("editor draft difference did not mark dirty")
	}
	ticket = form.BeginAsync()
	shown.Set(false)
	tt.Frame()
	if form.CompleteAsync(ticket, nil) || len(ui.Untrack(form.Values)) != 0 {
		t.Fatal("unmounted form accepted result")
	}
	tt.Frame()
	shown.Set(true)
	tt.Frame()
	if !form.Field("two").Peek().Visible {
		t.Fatal("remount did not register retained state")
	}
	clean(t, tt)
}

func TestFormFocusRevealsInvalidCustomControl(t *testing.T) {
	form := nui.NewFormState()
	scroll := ui.NewScrollState()
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.ScrollArea(th, nui.ScrollAreaOptions{State: scroll}, func() {
			nui.Form(th, form, nui.FormOptions{Validate: func(nui.FormValues) nui.FormErrors { return nui.FormErrors{"custom": "Fix this field"} }}, func(inner nui.Theme) {
				nui.Button(inner, "Validate", nui.ButtonOptions{}).OnClick(form.Submit)
				ui.Box().Style(s.Height(400))
				nui.FormField(inner, nui.FormFieldOptions{Name: "custom", Value: "", Label: "Custom field"}, func(inner nui.Theme) {
					nui.BindFormControl(inner, ui.TextInput(ui.NewSignal("")).Label("Custom editor"))
				})
			})
		}).Style(s.Width(320), s.Height(180))
	}, 500, 300)
	click(t, tt, "Validate")
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.Focused("Custom editor") || ui.Untrack(scroll.Y) <= 0 {
		t.Fatal("invalid custom field was not focused/revealed", ui.Untrack(scroll.Y))
	}
	r := bounds(t, tt, "Custom editor")
	if r.Y < 0 || r.Y+r.H > 180 {
		t.Fatal("error field outside viewport", r)
	}
	clean(t, tt)
}

func TestFormInheritedDisabledNestedStateAndTranslatedDraft(t *testing.T) {
	outer, inner := nui.NewFormState(), nui.NewFormState()
	off, invalid := ui.NewSignal(false), ui.NewSignal(true)
	outerCalls, innerCalls := 0, 0
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.FormField(th, func() nui.FormFieldOptions { return nui.FormFieldOptions{Disabled: off.Get()} }, func(th nui.Theme) {
			nui.Form(th, outer, nui.FormOptions{OnSubmit: func(nui.FormValues) { outerCalls++ }}, func(th nui.Theme) {
				nui.FormField(th, nui.FormFieldOptions{Name: "outer", Value: "", Label: "Outer", Required: true}, func(th nui.Theme) { nui.Input(th, ui.NewSignal(""), nui.InputOptions{}) })
				nui.Form(th, inner, nui.FormOptions{LoadingAuto: nui.Set(false), OnSubmit: func(nui.FormValues) { innerCalls++ }}, func(th nui.Theme) {
					nui.FormField(th, nui.FormFieldOptions{Name: "inner", Value: "2", Label: "Inner"}, func(th nui.Theme) {
						nui.Input(th, ui.NewSignal("-"), func() nui.InputOptions { return nui.InputOptions{Invalid: invalid.Get()} })
					})
				})
			})
		})
	}, 600, 350)
	if len(ui.Untrack(outer.Values)) != 1 || len(ui.Untrack(inner.Values)) != 1 {
		t.Fatal("nested forms shared membership")
	}
	ticket := inner.BeginAsync()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if inner.CompleteAsync(ticket, nui.FormErrors{"": "Server replied"}) {
		t.Fatal("invalid draft was accepted")
	}
	if ui.Untrack(inner.Errors)[""] != "Server replied" {
		t.Fatal("translation incorrectly rejected a current ticket")
	}
	off.Set(true)
	outer.Submit()
	inner.Submit()
	tt.Frame()
	if outerCalls != 0 || innerCalls != 0 || len(ui.Untrack(outer.Values)) != 0 || len(ui.Untrack(inner.Values)) != 0 {
		t.Fatal("inherited disabled form submitted")
	}
	off.Set(false)
	invalid.Set(false)
	inner.ClearErrors()
	tt.Frame()
	outer.Submit()
	inner.Submit()
	tt.Frame()
	if outerCalls != 1 || innerCalls != 1 {
		t.Fatal("nested form submission not independent", outerCalls, innerCalls)
	}
	clean(t, tt)
}

func TestFormReplacingAFieldKeepsOnlyItsNewControl(t *testing.T) {
	form := nui.NewFormState()
	generation := ui.NewSignal(0)
	draft := ui.NewSignal("Kept")
	tt := tester(t, func() {
		th := nui.App(nui.AppConfig{DisableAnimations: true})
		nui.Form(th, form, nui.FormOptions{LoadingAuto: nui.Set(false), Validate: func(nui.FormValues) nui.FormErrors { return nui.FormErrors{"name": "Review"} }}, func(inner nui.Theme) {
			ui.DynamicOn(generation.Get, func(generation int) {
				nui.FormField(inner, func() nui.FormFieldOptions {
					return nui.FormFieldOptions{Name: "name", Value: draft.Get(), Label: "Name"}
				}, func(inner nui.Theme) {
					nui.Input(inner, draft, nui.InputOptions{Label: fmt.Sprintf("Editor %d", generation)})
				})
			})
		})
	}, 500, 250)
	ticket := form.BeginAsync()
	generation.Set(1)
	tt.Frame()
	tt.Frame()
	if form.CompleteAsync(ticket, nil) || len(ui.Untrack(form.Values)) != 1 || ui.Untrack(form.Values)["name"] != "Kept" {
		t.Fatal("replacement lost membership or kept old ticket")
	}
	form.Submit()
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Editor 1") {
		t.Fatal("validation used the retired focus target")
	}
	clean(t, tt)
}

func TestFormRejectsDuplicateFields(t *testing.T) {
	for _, mode := range []string{"initial", "later", "rename"} {
		t.Run(mode, func(t *testing.T) {
			shown, rename := ui.NewSignal(mode != "later"), ui.NewSignal(mode == "rename")
			defer func() {
				if got := recover(); got != "nui: duplicate form field: same" {
					t.Errorf("expected duplicate field rejection, got %v", got)
				}
			}()
			tt := tester(t, func() {
				nui.Form(nui.App(nui.AppConfig{}), nui.NewFormState(), nui.FormOptions{}, func(th nui.Theme) {
					control := func(th nui.Theme) { nui.Input(th, ui.NewSignal(""), nui.InputOptions{}) }
					nui.FormField(th, nui.FormFieldOptions{Name: "same"}, control)
					ui.Show(shown, func() {
						nui.FormField(th, func() nui.FormFieldOptions {
							if rename.Get() {
								return nui.FormFieldOptions{Name: "other"}
							}
							return nui.FormFieldOptions{Name: "same"}
						}, control)
					})
				})
			}, 400, 240)
			shown.Set(true)
			rename.Set(false)
			tt.Frame()
		})
	}
}

func TestFormInvalidFocusFollowsReorderedFieldsAndDirection(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		form := nui.NewFormState()
		keys := ui.NewSignalFunc([]string{"one", "two"}, nil)
		tt := tester(t, func() {
			th := nui.App(nui.AppConfig{DisableAnimations: true})
			nui.Form(th, form, nui.FormOptions{Validate: func(nui.FormValues) nui.FormErrors { return nui.FormErrors{"one": "Required", "two": "Required"} }}, func(inner nui.Theme) {
				ui.Row().Style(s.Width(500)).Children(func() {
					ui.For(keys, func(id string) string { return id }, func(id string) {
						nui.FormField(inner, nui.FormFieldOptions{Name: id, Label: id}, func(inner nui.Theme) {
							nui.Input(inner, ui.NewSignal(""), nui.InputOptions{Label: "Editor " + id}).Style(s.Width(200))
						})
					})
				})
			})
		}, 600, 300)
		tt.SetDirection(direction)
		form.Submit()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("Editor one") {
			t.Fatal("first invalid field lost logical direction", direction)
		}
		keys.Set([]string{"two", "one"})
		tt.Frame()
		form.Submit()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("Editor two") {
			t.Fatal("validation followed old mount order", direction)
		}
		clean(t, tt)
	}
}

func TestTicketsBelongToTheirState(t *testing.T) {
	a, b := nui.NewFormState(), nui.NewFormState()
	ta, tb := a.BeginAsync(), b.BeginAsync()
	if b.CompleteAsync(ta, nil) || a.CompleteAsync(tb, nil) {
		t.Fatal("foreign form ticket accepted")
	}
	if !a.CompleteAsync(ta, nil) || !b.CompleteAsync(tb, nil) {
		t.Fatal("foreign ticket attempt consumed an owned request")
	}
}
