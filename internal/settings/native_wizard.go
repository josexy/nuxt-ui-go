package settings

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

type WizardState struct {
	Form                    *nui.FormState
	Step, Name, Key, Status *ui.Signal[string]
	CustomKey, Pending      *ui.Signal[bool]
	Minimum, Maximum        *ui.Signal[nui.Optional[float64]]
	Start, End              *ui.Signal[time.Time]
	Ticket                  nui.FormTicket
}

func newWizard() *WizardState {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return &WizardState{Form: nui.NewFormState(), Step: ui.NewSignal("details"), Name: ui.NewSignal(""), Key: ui.NewSignal(""), Status: ui.NewSignal(""), CustomKey: ui.NewSignal(false), Pending: ui.NewSignal(false), Minimum: ui.NewSignal(nui.Optional[float64]{}), Maximum: ui.NewSignal(nui.Optional[float64]{}), Start: ui.NewSignal(today), End: ui.NewSignal(today)}
}

func (a *State) wizard(t nui.Theme) {
	w := a.Wizard
	c := ui.Current()
	heading(t, "Project setup", "Create a project in two steps. Review errors before confirming.")
	nui.Stepper(t, w.Step, []nui.StepItem{{ID: "details", Title: "Project"}, {ID: "schedule", Title: "Schedule"}}, nui.StepperOptions{CanSelect: func(string) bool { return false }})
	nui.Form(t, w.Form, nui.FormOptions{Label: "Project setup form", Validate: func(v nui.FormValues) nui.FormErrors {
		errors := nui.FormErrors{}
		if w.Step.Peek() == "details" {
			if strings.TrimSpace(v["name"]) == "" {
				errors["name"] = "Enter a project name"
			}
			if key, ok := v["key"]; ok && (key == "" || strings.Contains(key, " ")) {
				errors["key"] = "Use a key without spaces"
			}
		} else {
			start, end := w.Start.Peek(), w.End.Peek()
			if start.IsZero() {
				errors["start"] = "Choose a start date"
			}
			if end.IsZero() || !start.IsZero() && end.Before(start) {
				errors["end"] = "End must be on or after start"
			}
			lo, hi := w.Minimum.Peek(), w.Maximum.Peek()
			if lo.Set && hi.Set && hi.Value < lo.Value {
				errors["maximum"] = "Maximum must be at least the minimum"
			}
		}
		return errors
	}, OnSubmit: func(nui.FormValues) {
		if w.Step.Peek() == "details" {
			w.Step.Set("schedule")
			return
		}
		w.Ticket = w.Form.BeginAsync()
		w.Pending.Set(true)
		w.Status.Set("Review the project before confirming")
	}}, func(t nui.Theme) {
		ui.Show(func() bool { return w.Step.Get() == "details" }, func() {
			nui.FormField(t, func() nui.FormFieldOptions {
				return nui.FormFieldOptions{Name: "name", Value: w.Name.Get(), Label: "Project name", Required: true}
			}, func(t nui.Theme) {
				nui.Input(t, w.Name, nui.InputOptions{Label: "Project name input", Placeholder: "Desktop workspace"})
			})
			nui.Switch(t, w.CustomKey, nui.SwitchOptions{Label: "Custom project key"})
			ui.Show(w.CustomKey.Get, func() {
				nui.FormField(t, func() nui.FormFieldOptions {
					return nui.FormFieldOptions{Name: "key", Value: w.Key.Get(), Label: "Project key"}
				}, func(t nui.Theme) { nui.Input(t, w.Key, nui.InputOptions{Placeholder: "desktop-tools"}) })
			})
		}, func() {
			for i, label := range []string{"Minimum budget", "Maximum budget"} {
				value, name := w.Minimum, "minimum"
				if i == 1 {
					value, name = w.Maximum, "maximum"
				}
				nui.FormField(t, func() nui.FormFieldOptions {
					return nui.FormFieldOptions{Name: name, Value: fmt.Sprint(value.Get()), Label: label}
				}, func(t nui.Theme) {
					nui.InputNumber(t, value, nui.InputNumberOptions{Label: label, Min: nui.Set(float64(0)), Step: 100})
				})
			}
			for i, label := range []string{"Start date", "End date"} {
				value, name := w.Start, "start"
				if i == 1 {
					value, name = w.End, "end"
				}
				nui.FormField(t, func() nui.FormFieldOptions {
					return nui.FormFieldOptions{Name: name, Value: value.Get().Format(time.DateOnly), Label: label, Required: true}
				}, func(t nui.Theme) { nui.InputDate(t, value, nui.InputDateOptions{Label: label}) })
			}
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Show(func() bool { return w.Step.Get() == "schedule" }, func() {
				nui.Button(t, "Back", nui.ButtonOptions{Variant: nui.Outline}).OnClick(func() { w.Form.Cancel(); w.Pending.Set(false); w.Step.Set("details") })
			})
			nui.Button(t, func() string {
				if w.Step.Get() == "schedule" {
					return "Create project"
				}
				return "Continue"
			}, func() nui.ButtonOptions { return nui.ButtonOptions{Loading: w.Form.Submitting.Get()} }).OnClick(w.Form.Submit)
		})
	})
	ui.Show(func() bool { return w.Pending.Get() && w.Form.Submitting.Get() }, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			nui.Button(t, "Confirm project", nui.ButtonOptions{Variant: nui.Soft}).OnClick(func() {
				if w.Form.CompleteAsync(w.Ticket, nil) {
					w.Pending.Set(false)
					w.Status.Set("Project created")
					nui.Toast(c, t, nui.ToastOptions{Title: "Project created", Description: w.Name.Peek(), Color: nui.Success})
				}
			})
			nui.Button(t, "Cancel creation", nui.ButtonOptions{Variant: nui.Ghost}).OnClick(func() { w.Form.Cancel(); w.Pending.Set(false); w.Status.Set("Creation cancelled") })
		})
	})
	ui.Text(w.Status).Role(ui.RoleStatus)
}
